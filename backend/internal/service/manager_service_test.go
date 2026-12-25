package service

import (
	"context"
	"testing"

	"renluyen-dlu-backend/internal/dto"
	"renluyen-dlu-backend/internal/repository"
)

type managerRepositoryStub struct {
	repository.ManagerRepository
	account dto.ManagerAccountMutation
}

func (s *managerRepositoryStub) UpsertAccount(_ context.Context, _ int64, account dto.ManagerAccountMutation, _ string) error {
	s.account = account
	return nil
}

func TestManagerFieldValidation(t *testing.T) {
	tests := []struct {
		name  string
		email string
		phone string
		valid bool
	}{
		{name: "DLU email and ten digits", email: "student@dlu.edu.vn", phone: "0901234567", valid: true},
		{name: "wrong email domain", email: "student@example.com", phone: "0901234567"},
		{name: "phone contains letters", email: "student@dlu.edu.vn", phone: "09012abc67"},
		{name: "phone has wrong length", email: "student@dlu.edu.vn", phone: "090123456"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			isValid := validUniversityEmail(test.email) && managerPhonePattern.MatchString(test.phone)
			if isValid != test.valid {
				t.Fatalf("validation returned %t, want %t", isValid, test.valid)
			}
		})
	}
}

func TestStudentCodeMustContainEightAlphanumericCharacters(t *testing.T) {
	for _, test := range []struct {
		code  string
		valid bool
	}{
		{code: "2346A001", valid: true},
		{code: "2346a001", valid: true},
		{code: "23460001", valid: false},
		{code: "ABCDEFGH", valid: false},
		{code: "2346A01", valid: false},
		{code: "2346A001!", valid: false},
	} {
		if got := validStudentID(test.code); got != test.valid {
			t.Errorf("student code %q validation=%t, want %t", test.code, got, test.valid)
		}
	}
}

func TestManagerClassCodesAreLimitedToSeededCNTTClasses(t *testing.T) {
	for _, test := range []struct {
		code  string
		valid bool
	}{
		{code: "ITK46A", valid: true},
		{code: "ITK46B", valid: true},
		{code: "ITK47A", valid: true},
		{code: "ITK47B", valid: true},
		{code: "ITK47C", valid: true},
		{code: "ITK48A", valid: true},
		{code: "ITK48B", valid: true},
		{code: "ITK49A", valid: true},
		{code: "ITK49B", valid: true},
		{code: "ITK49C", valid: true},
		{code: "CTK47A", valid: false},
		{code: "ITK50A", valid: false},
		{code: "ITK46", valid: false},
	} {
		if got := managerClassPattern.MatchString(test.code); got != test.valid {
			t.Errorf("class code %q validation=%t, want %t", test.code, got, test.valid)
		}
	}
}

func TestSaveAccountAllowsOptionalPhone(t *testing.T) {
	repo := &managerRepositoryStub{}
	manager := NewManagerService(repo)
	err := manager.SaveAccount(context.Background(), 2, dto.ManagerAccountMutation{
		Name:     "Nguyễn Trọng Hiếu",
		Email:    "hieunt@dlu.edu.vn",
		RoleCode: "STUDENT_AFFAIRS_ASSISTANT",
		Gender:   "Nam",
		BirthDay: "1980-01-15",
		Unit:     "Công nghệ thông tin",
		Phone:    "",
		Active:   true,
	})
	if err != nil {
		t.Fatalf("SaveAccount rejected an empty optional phone: %v", err)
	}
	if repo.account.Phone != "" {
		t.Fatalf("SaveAccount changed empty phone to %q", repo.account.Phone)
	}
}

func TestSaveStudentRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	manager := &managerService{}
	err := manager.SaveStudent(context.Background(), "", dto.ManagerStudentMutation{
		StudentID:   "12A45678",
		Email:       "student@example.com",
		Phone:       "0901234567",
		ClassCode:   "ITK46A",
		BirthDay:    "2005-01-15",
		StudentName: "Nguyễn Văn An",
	})
	if err == nil {
		t.Fatal("SaveStudent accepted an invalid student code")
	}
}

func TestSplitStudentName(t *testing.T) {
	firstName, lastName := splitStudentName("Nguyễn Văn An")
	if firstName != "Nguyễn Văn" || lastName != "An" {
		t.Fatalf("unexpected name split: firstName=%q lastName=%q", firstName, lastName)
	}
}
