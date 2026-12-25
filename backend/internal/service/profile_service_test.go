package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"renluyen-dlu-backend/internal/dto"
)

func TestUpdateProfileRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		birthDay  string
	}{
		{name: "invalid date", firstName: "An", lastName: "Nguyễn Văn", birthDay: "not-a-date"},
		{name: "digits and symbols in name", firstName: "An123!", lastName: "Nguyễn Văn", birthDay: "2000-01-01"},
		{name: "name contains no letters", firstName: "!!!", lastName: "Nguyễn Văn", birthDay: "2000-01-01"},
		{name: "name exceeds limit", firstName: strings.Repeat("A", 101), lastName: "Nguyễn Văn", birthDay: "2000-01-01"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := &authService{}
			_, err := svc.UpdateProfile(context.Background(), 1, dto.ProfileMutation{
				FirstName: test.firstName,
				LastName:  test.lastName,
				Gender:    "Nam",
				BirthDay:  test.birthDay,
				Phone:     "0900000000",
			})
			if !errors.Is(err, ErrInvalidProfile) {
				t.Fatalf("expected ErrInvalidProfile, got %v", err)
			}
		})
	}
}

func TestValidProfileName(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "Vietnamese full name", value: "Nguyễn Văn", valid: true},
		{name: "hyphenated name", value: "Jean-Luc", valid: true},
		{name: "apostrophe name", value: "O’Connor", valid: true},
		{name: "combining marks", value: "A\u0301nh", valid: true},
		{name: "maximum multibyte name", value: strings.Repeat("王", 100), valid: true},
		{name: "name exceeds character limit", value: strings.Repeat("王", 101), valid: false},
		{name: "numeric alias", value: "123456", valid: false},
		{name: "symbol-only alias", value: "!!!", valid: false},
		{name: "emoji", value: "🙂", valid: false},
		{name: "repeated separators", value: "An--Bình", valid: false},
		{name: "leading separator", value: "-An", valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := validProfileName(test.value); got != test.valid {
				t.Fatalf("validProfileName(%q) = %v, want %v", test.value, got, test.valid)
			}
		})
	}
}
