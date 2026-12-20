package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"renluyen-dlu-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRequireAuthPreservesClassOfficerRole(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL authentication middleware tests")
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
		`CREATE TEMP TABLE roles (id BIGINT, code TEXT)`,
		`CREATE TEMP TABLE user_roles (user_id BIGINT, role_id BIGINT)`,
		`INSERT INTO roles VALUES (4, 'student')`,
		`INSERT INTO user_roles VALUES (91004, 4)`,
		`INSERT INTO post VALUES (1, 'Class officer', 1)`,
		`INSERT INTO user_post VALUES (91004, 1)`,
		`INSERT INTO student VALUES (1, 91004, 'QA-OFFICER', 1)`,
		`INSERT INTO "User" (
			id, firstname, lastname, gender, dob, email, password, status, idrole
		) VALUES (
			91004, 'QA', 'Officer', 'Other', '2000-01-01', 'qa-officer@example.invalid',
			crypt('qa-officer-password', gen_salt('bf', 10)), 1, 3
		)`,
	}
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}

	auth := service.NewAuthService(tx, "test-secret-with-more-than-thirty-two-characters", 1, "")
	result, err := auth.Login(t.Context(), "qa-officer", "qa-officer-password")
	if err != nil {
		t.Fatal(err)
	}
	if result.User.Role != "CLASS_OFFICER" {
		t.Fatalf("login role = %q, want CLASS_OFFICER", result.User.Role)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/profile", RequireAuth(auth, tx), func(c *gin.Context) {
		c.String(http.StatusOK, c.GetString("role"))
	})
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/profile", nil)
	request.Header.Set("Authorization", "Bearer "+result.Token)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != "CLASS_OFFICER" {
		t.Fatalf("middleware response = %d %q, want 200 CLASS_OFFICER", response.Code, response.Body.String())
	}
}
