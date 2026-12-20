package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAuthTokenValidationRejectsTamperingAndExpiry(t *testing.T) {
	auth := &authService{
		jwtSecret:      []byte("test-secret-with-more-than-thirty-two-characters"),
		jwtExpireHours: 1,
	}
	token, err := auth.issueToken(42, "STUDENT")
	if err != nil {
		t.Fatalf("issueToken returned an error: %v", err)
	}
	userID, role, err := auth.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken rejected a valid token: %v", err)
	}
	if userID != 42 || role != "STUDENT" {
		t.Fatalf("unexpected token claims: userID=%d role=%q", userID, role)
	}

	replacement := byte('A')
	if token[0] == replacement {
		replacement = 'B'
	}
	tampered := string(replacement) + token[1:]
	if _, _, err := auth.ValidateToken(tampered); err == nil {
		t.Fatal("ValidateToken accepted a tampered token")
	}

	expiredClaims, err := json.Marshal(tokenClaims{
		UserID: 42,
		Role:   "STUDENT",
		Expiry: time.Now().Add(-time.Minute).Unix(),
	})
	if err != nil {
		t.Fatalf("could not create expired claims: %v", err)
	}
	payload := base64.RawURLEncoding.EncodeToString(expiredClaims)
	expiredToken := payload + "." + auth.sign(payload)
	if _, _, err := auth.ValidateToken(expiredToken); err == nil {
		t.Fatal("ValidateToken accepted an expired token")
	}
}

func TestPermissionsAreRoleSpecific(t *testing.T) {
	tests := []struct {
		role     string
		contains string
		excludes string
	}{
		{role: "ADMIN", contains: "*"},
		{role: "STUDENT_AFFAIRS_ASSISTANT", contains: "MANAGER", excludes: "EVIDENCE_SELF"},
		{role: "HOMEROOM_TEACHER", contains: "REPORT_VIEW", excludes: "MANAGER"},
		{role: "CLASS_OFFICER", contains: "REPORT_VIEW", excludes: "MANAGER"},
		{role: "STUDENT", contains: "EVIDENCE_SELF", excludes: "REPORT_VIEW"},
	}

	for _, test := range tests {
		t.Run(test.role, func(t *testing.T) {
			permissions := permissionsForRole(test.role)
			found := false
			for _, permission := range permissions {
				if permission == test.contains {
					found = true
				}
				if test.excludes != "" && permission == test.excludes {
					t.Errorf("role %s must not have permission %s", test.role, test.excludes)
				}
			}
			if !found {
				t.Errorf("role %s is missing permission %s", test.role, test.contains)
			}
		})
	}
}

func TestLoginUsesSingleAccountPasswordCheck(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL authentication integration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()

	statements := []string{
		`CREATE TEMP TABLE "User" (
			id BIGINT PRIMARY KEY, firstname TEXT, lastname TEXT, gender TEXT, dob DATE,
			birthplace TEXT, phone TEXT, email TEXT, password TEXT, status INTEGER,
			idrole BIGINT, responsiblefaculty TEXT
		)`,
		`CREATE TEMP TABLE student (id BIGINT, iduser BIGINT, student_code TEXT, idclass BIGINT)`,
		`CREATE TEMP TABLE class (id BIGINT, class_code TEXT, idmajor BIGINT, idlecturer BIGINT)`,
		`CREATE TEMP TABLE major (id BIGINT, idfaculty BIGINT)`,
		`CREATE TEMP TABLE faculty (id BIGINT, name TEXT)`,
		`CREATE TEMP TABLE lecturer (id BIGINT, iduser BIGINT, idfaculty BIGINT)`,
		`CREATE TEMP TABLE user_post (iduser BIGINT, idpost BIGINT)`,
		`CREATE TEMP TABLE post (id BIGINT, name TEXT, status INTEGER)`,
		`CREATE TEMP TABLE permissions (id BIGINT, code TEXT, status TEXT)`,
		`CREATE TEMP TABLE role_permissions (permission_id BIGINT, role_id BIGINT)`,
		`CREATE TEMP TABLE user_roles (user_id BIGINT, role_id BIGINT)`,
		`INSERT INTO "User" (
			id, firstname, lastname, gender, dob, birthplace, phone, email,
			password, status, idrole, responsiblefaculty
		) VALUES (
			901, 'QA', 'Admin', 'Khác', '2000-01-01', '', '', 'qa-login@dlu.edu.vn',
			crypt('correct-password', gen_salt('bf', 10)), 1, 1, ''
		)`,
	}
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}

	auth := NewAuthService(tx, "test-secret-with-more-than-thirty-two-characters", 1, "")
	for _, test := range []struct {
		name     string
		username string
		password string
		wantErr  error
	}{
		{name: "unknown username", username: "missing-user", password: "wrong-password", wantErr: ErrInvalidCredentials},
		{name: "wrong password", username: "qa-login", password: "wrong-password", wantErr: ErrInvalidCredentials},
	} {
		t.Run(test.name, func(t *testing.T) {
			start := time.Now()
			_, err := auth.Login(t.Context(), test.username, test.password)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Login() error = %v, want %v", err, test.wantErr)
			}
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("Login() took %s, want under 3 seconds", elapsed)
			}
		})
	}

	result, err := auth.Login(t.Context(), "qa-login", "correct-password")
	if err != nil {
		t.Fatalf("Login() rejected valid credentials: %v", err)
	}
	userID, role, err := auth.ValidateToken(result.Token)
	if err != nil {
		t.Fatalf("ValidateToken() rejected login token: %v", err)
	}
	if userID != 901 || role != "ADMIN" || result.User.Email != "qa-login@dlu.edu.vn" {
		t.Fatalf("unexpected login result: user=%+v token userID=%d role=%q", result.User, userID, role)
	}
}
