package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"renluyen-dlu-backend/internal/dto"

	"gorm.io/gorm"
)

const defaultPassword = "DLU@2026"

var (
	ErrInvalidCredentials  = errors.New("tên đăng nhập hoặc mật khẩu không đúng")
	ErrInvalidGoogleUser   = errors.New("chỉ chấp nhận tài khoản Google @dlu.edu.vn")
	ErrGoogleNotConfigured = errors.New("Google OAuth chưa được cấu hình")
	ErrInvalidPassword     = errors.New("mật khẩu hiện tại không đúng")
	ErrWeakPassword        = errors.New("mật khẩu mới phải có ít nhất 8 ký tự")
	ErrSamePassword        = errors.New("mật khẩu mới phải khác mật khẩu hiện tại")
	ErrInvalidProfile      = errors.New("thông tin hồ sơ không hợp lệ")
)

type AuthUser struct {
	ID          int64    `json:"id" gorm:"column:id"`
	Name        string   `json:"name" gorm:"column:name"`
	Username    string   `json:"username" gorm:"column:username"`
	Email       string   `json:"email" gorm:"column:email"`
	Role        string   `json:"role" gorm:"column:role"`
	RoleLabel   string   `json:"roleLabel" gorm:"column:role_label"`
	Subtitle    string   `json:"subtitle" gorm:"column:subtitle"`
	StudentID   string   `json:"studentId" gorm:"column:student_id"`
	ClassCode   string   `json:"classCode" gorm:"column:class_code"`
	Faculty     string   `json:"faculty" gorm:"column:faculty"`
	Position    string   `json:"position" gorm:"column:position"`
	FirstName   string   `json:"firstName" gorm:"column:first_name"`
	LastName    string   `json:"lastName" gorm:"column:last_name"`
	Gender      string   `json:"gender" gorm:"column:gender"`
	BirthDay    string   `json:"birthDay" gorm:"column:birth_day"`
	BirthPlace  string   `json:"birthPlace" gorm:"column:birth_place"`
	Phone       string   `json:"phone" gorm:"column:phone"`
	Permissions []string `json:"permissions" gorm:"-"`
}

type AuthResult struct {
	Token string   `json:"token"`
	User  AuthUser `json:"user"`
}

type tokenClaims struct {
	UserID int64  `json:"sub"`
	Role   string `json:"role"`
	Expiry int64  `json:"exp"`
}

type authService struct {
	db             *gorm.DB
	jwtSecret      []byte
	jwtExpireHours int
	googleClientID string
}

func NewAuthService(db *gorm.DB, jwtSecret string, jwtExpireHours int, googleClientID string) AuthService {
	return &authService{
		db:             db,
		jwtSecret:      []byte(jwtSecret),
		jwtExpireHours: jwtExpireHours,
		googleClientID: googleClientID,
	}
}

type AuthService interface {
	Login(context.Context, string, string) (AuthResult, error)
	LoginWithGoogle(context.Context, string) (AuthResult, error)
	ChangePassword(context.Context, int64, string, string) error
	GetProfile(context.Context, int64) (Profile, error)
	UpdateProfile(context.Context, int64, dto.ProfileMutation) (Profile, error)
	ValidateToken(string) (int64, string, error)
}

func (s *authService) Login(ctx context.Context, username, password string) (AuthResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return AuthResult{}, ErrInvalidCredentials
	}

	var userID int64
	err := s.db.WithContext(ctx).
		Table(`"User" u`).
		Select("u.id").
		Where(`(
			lower(split_part(u.email, '@', 1)) = lower(?)
			OR EXISTS (
				SELECT 1 FROM student s
				WHERE s.iduser = u.id AND s.student_code = ?
			)
		)`, username, username).
		Where(`COALESCE(u.status, 1) <> 0`).
		Limit(1).
		Scan(&userID).Error
	if err != nil {
		return AuthResult{}, err
	}
	if userID == 0 {
		var dummyHash string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT crypt(?, gen_salt('bf', 10))",
			password,
		).Scan(&dummyHash).Error; err != nil {
			return AuthResult{}, err
		}
		return AuthResult{}, ErrInvalidCredentials
	}

	var passwordMatches bool
	err = s.db.WithContext(ctx).Raw(`
		SELECT password = crypt(?, password)
		FROM "User"
		WHERE id = ? AND COALESCE(status, 1) <> 0
	`, password, userID).Scan(&passwordMatches).Error
	if err != nil {
		return AuthResult{}, err
	}
	if !passwordMatches {
		return AuthResult{}, ErrInvalidCredentials
	}

	var user AuthUser
	err = s.userQuery(ctx).
		Where("u.id = ?", userID).
		Where(`COALESCE(u.status, 1) <> 0`).
		Limit(1).
		Scan(&user).Error
	if err != nil {
		return AuthResult{}, err
	}
	if user.ID == 0 {
		return AuthResult{}, ErrInvalidCredentials
	}
	user.Permissions = s.permissionsForUser(ctx, user.ID)
	return s.result(user)
}

func (s *authService) LoginWithGoogle(ctx context.Context, credential string) (AuthResult, error) {
	if s.googleClientID == "" {
		return AuthResult{}, ErrGoogleNotConfigured
	}
	if credential == "" {
		return AuthResult{}, ErrInvalidGoogleUser
	}

	var googleClaims struct {
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Audience      string `json:"aud"`
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(credential), nil)
	if err != nil {
		return AuthResult{}, err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return AuthResult{}, fmt.Errorf("không thể xác minh Google token: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return AuthResult{}, ErrInvalidGoogleUser
	}
	if err := json.NewDecoder(response.Body).Decode(&googleClaims); err != nil {
		return AuthResult{}, fmt.Errorf("phản hồi xác minh Google không hợp lệ: %w", err)
	}
	email := strings.ToLower(strings.TrimSpace(googleClaims.Email))
	if googleClaims.Audience != s.googleClientID ||
		googleClaims.EmailVerified != "true" ||
		!strings.HasSuffix(email, "@dlu.edu.vn") {
		return AuthResult{}, ErrInvalidGoogleUser
	}

	var user AuthUser
	err = s.userQuery(ctx).
		Where(`lower(u.email) = ?`, email).
		Where(`COALESCE(u.status, 1) <> 0`).
		Limit(1).
		Scan(&user).Error
	if err != nil {
		return AuthResult{}, err
	}
	if user.ID == 0 {
		return AuthResult{}, ErrInvalidGoogleUser
	}
	user.Permissions = s.permissionsForUser(ctx, user.ID)
	return s.result(user)
}

func (s *authService) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	if oldPassword == "" || len(newPassword) < 8 {
		return ErrWeakPassword
	}
	if oldPassword == newPassword {
		return ErrSamePassword
	}
	result := s.db.WithContext(ctx).Exec(`
		UPDATE "User"
		SET password = crypt(?, gen_salt('bf', 10)), password_changed = TRUE
		WHERE id = ? AND password = crypt(?, password) AND COALESCE(status, 1) <> 0
	`, newPassword, userID, oldPassword)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvalidPassword
	}
	return nil
}

func (s *authService) userQuery(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Table(`"User" u`).Select(`
		u.id,
		CONCAT_WS(' ', u.firstname, u.lastname) AS name,
		COALESCE(s.student_code, split_part(u.email, '@', 1)) AS username,
		u.email,
		CASE
			WHEN u.idrole = 1 THEN 'ADMIN'
			WHEN u.idrole = 2 THEN 'STUDENT_AFFAIRS_ASSISTANT'
			WHEN u.idrole = 3 AND lecturer.iduser IS NOT NULL THEN 'HOMEROOM_TEACHER'
			WHEN s.iduser IS NOT NULL AND (user_position.name IS NOT NULL OR COALESCE(s.class_role_id,0) IN (1,2)) THEN 'CLASS_OFFICER'
			WHEN s.iduser IS NOT NULL THEN 'STUDENT'
			WHEN u.idrole = 3 THEN 'STUDENT'
			ELSE 'STUDENT'
		END AS role,
		COALESCE(s.student_code, '') AS student_id,
		COALESCE(student_class.class_code, teacher_class.class_code, '') AS class_code,
		COALESCE(
			NULLIF(u.responsiblefaculty, ''),
			student_faculty.name,
			teacher_faculty.name,
			''
		) AS faculty,
		COALESCE(user_position.name, '') AS position,
		CASE
			WHEN u.idrole = 1 THEN 'Admin'
			WHEN u.idrole = 2 THEN 'Trợ lý công tác sinh viên'
			WHEN u.idrole = 3 AND lecturer.iduser IS NOT NULL THEN 'Giảng viên'
			WHEN u.idrole = 3 AND user_position.name IS NOT NULL THEN user_position.name
			WHEN u.idrole = 3 AND COALESCE(s.class_role_id,0) IN (1,2) THEN 'Ban cán sự'
			ELSE 'Sinh viên'
		END AS role_label,
		CASE
			WHEN u.idrole = 1 THEN 'Admin'
			WHEN u.idrole = 2 THEN CONCAT('Trợ lý công tác sinh viên - ', COALESCE(NULLIF(u.responsiblefaculty, ''), teacher_faculty.name, 'Chưa phân khoa'))
			WHEN u.idrole = 3 AND lecturer.iduser IS NOT NULL THEN CONCAT('Giảng viên - ', COALESCE(teacher_class.class_code, 'Chưa phân lớp'))
			WHEN u.idrole = 3 AND user_position.name IS NOT NULL THEN CONCAT(user_position.name, ' - ', COALESCE(student_class.class_code, student_faculty.name, ''))
			WHEN u.idrole = 3 AND COALESCE(s.class_role_id,0) IN (1,2) THEN CONCAT('Ban cán sự - ', COALESCE(student_class.class_code, ''))
			ELSE CONCAT(COALESCE(s.student_code, ''), ' - ', COALESCE(student_class.class_code, ''))
		END AS subtitle
	`).
		Joins(`LEFT JOIN student s ON s.iduser = u.id`).
		Joins(`LEFT JOIN class student_class ON student_class.id = s.idclass`).
		Joins(`LEFT JOIN major student_major ON student_major.id = student_class.idmajor`).
		Joins(`LEFT JOIN faculty student_faculty ON student_faculty.id = student_major.idfaculty`).
		Joins(`LEFT JOIN lecturer ON lecturer.iduser = u.id`).
		Joins(`LEFT JOIN faculty teacher_faculty ON teacher_faculty.id = lecturer.idfaculty`).
		Joins(`
			LEFT JOIN LATERAL (
				SELECT c.class_code
				FROM class c
				WHERE c.idlecturer = lecturer.id
				ORDER BY c.class_code
				LIMIT 1
			) teacher_class ON TRUE
		`).
		Joins(`
			LEFT JOIN LATERAL (
				SELECT p.name
				FROM user_post up
				JOIN post p ON p.id = up.idpost
				WHERE up.iduser = u.id AND p.status = 1
				ORDER BY CASE WHEN lower(p.name) = 'lớp trưởng' THEN 0 ELSE 1 END, p.id
				LIMIT 1
			) user_position ON TRUE
		`)
}

func (s *authService) result(user AuthUser) (AuthResult, error) {
	token, err := s.issueToken(user.ID, user.Role)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{Token: token, User: user}, nil
}

func permissionsForRole(role string) []string {
	switch role {
	case "ADMIN":
		return []string{"*"}
	case "STUDENT_AFFAIRS_ASSISTANT":
		return []string{"DASHBOARD", "ACTIVITY_VIEW", "ACTIVITY_MANAGE", "EVIDENCE_REVIEW", "REPORT_VIEW", "MANAGER"}
	case "HOMEROOM_TEACHER":
		return []string{"DASHBOARD", "ACTIVITY_VIEW", "EVIDENCE_VIEW", "REPORT_VIEW"}
	case "CLASS_OFFICER":
		return []string{"DASHBOARD", "ACTIVITY_VIEW", "EVIDENCE_VIEW", "REPORT_VIEW"}
	default:
		return []string{"DASHBOARD", "ACTIVITY_VIEW", "EVIDENCE_SELF"}
	}
}

func (s *authService) permissionsForUser(ctx context.Context, userID int64) []string {
	var permissions []string
	err := s.db.WithContext(ctx).Table(`permissions p`).
		Distinct().
		Select(`p.code`).
		Joins(`JOIN role_permissions rp ON rp.permission_id=p.id`).
		Joins(`JOIN user_roles ur ON ur.role_id=rp.role_id`).
		Where(`ur.user_id=?`, userID).
		Where(`COALESCE(p.status,'active')='active'`).
		Pluck(`p.code`, &permissions).Error
	if err == nil && len(permissions) > 0 {
		return permissions
	}
	var role string
	_ = s.db.WithContext(ctx).Table(`"User"`).
		Select(`CASE
			WHEN idrole=1 THEN 'ADMIN'
			WHEN idrole=2 THEN 'STUDENT_AFFAIRS_ASSISTANT'
			WHEN idrole=3 THEN 'HOMEROOM_TEACHER'
			ELSE 'STUDENT' END`).
		Where(`id=?`, userID).Scan(&role).Error
	return permissionsForRole(role)
}

func (s *authService) issueToken(userID int64, role string) (string, error) {
	expiry := time.Now().Add(time.Duration(s.jwtExpireHours) * time.Hour).Unix()
	payload, err := json.Marshal(tokenClaims{UserID: userID, Role: role, Expiry: expiry})
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(payload)
	signature := s.sign(body)
	return body + "." + signature, nil
}

func (s *authService) ValidateToken(token string) (int64, string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(s.sign(parts[0]))) {
		return 0, "", errors.New("token không hợp lệ")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, "", errors.New("token không hợp lệ")
	}
	var claims tokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.UserID == 0 || claims.Expiry <= time.Now().Unix() {
		return 0, "", errors.New("token hết hạn hoặc không hợp lệ")
	}
	return claims.UserID, claims.Role, nil
}

func (s *authService) sign(value string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	_, _ = mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
