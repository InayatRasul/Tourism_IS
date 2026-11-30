package auth

import (
	"strings"
	"testing"

	"tourism-is/backend/internal/user"
)

// reportValidInput returns a registration payload that passes validation.
func reportValidInput() RegisterInput {
	return RegisterInput{
		Email:    "tourist@example.com",
		Password: "Secret123",
		FullName: "Aigerim Nurova",
		Phone:    "+77011234567",
		Role:     user.RoleTourist,
	}
}

// TC-01: a correct registration payload produces no validation errors.
func TestTC01_RegisterValidInputHasNoErrors(t *testing.T) {
	if errs := reportValidInput().Validate(); len(errs) != 0 {
		t.Fatalf("expected no validation errors, got %v", errs)
	}
}

// TC-02: malformed or oversized emails are rejected, a normal one is accepted.
func TestTC02_RegisterRejectsInvalidEmail(t *testing.T) {
	bad := []string{
		"",
		"plainaddress",
		"user@",
		"@example.com",
		"user name@example.com",
		"Name <a@example.com>",
		strings.Repeat("a", 250) + "@x.com",
	}
	for _, e := range bad {
		in := reportValidInput()
		in.Email = e
		if _, ok := in.Validate()["email"]; !ok {
			t.Errorf("email %q should be rejected", e)
		}
	}

	good := reportValidInput()
	good.Email = "a.b+tag@example.co"
	if _, ok := good.Validate()["email"]; ok {
		t.Errorf("email %q should be accepted", good.Email)
	}
}

// TC-03: passwords shorter than 8 or longer than 72 characters are rejected.
func TestTC03_PasswordLengthLimits(t *testing.T) {
	cases := map[string]string{
		"empty":               "",
		"too short (7 chars)": "Abcde12",
		"too long (73 chars)": strings.Repeat("a", 72) + "1",
	}
	for name, pw := range cases {
		if msg := ValidatePassword(pw); !strings.Contains(msg, "Password must be") {
			t.Errorf("%s: expected a length error, got %q", name, msg)
		}
	}

	in := reportValidInput()
	in.Password = "Ab1"
	if _, ok := in.Validate()["password"]; !ok {
		t.Error("Validate() should report an error for a 3-character password")
	}
}

// TC-04: a password must contain at least one letter and one digit.
func TestTC04_PasswordNeedsLetterAndDigit(t *testing.T) {
	cases := map[string]string{
		"letters only": "abcdefgh",
		"digits only":  "12345678",
		"symbols only": "!!!!!!!!",
	}
	for name, pw := range cases {
		if msg := ValidatePassword(pw); !strings.Contains(msg, "one letter and one digit") {
			t.Errorf("%s: expected a letter/digit error, got %q", name, msg)
		}
	}
}

// TC-05: boundary values (8 and 72 characters) and non-Latin letters are valid.
func TestTC05_PasswordBoundaryValuesAreValid(t *testing.T) {
	cases := map[string]string{
		"exactly 8 chars":  "abcdefg1",
		"exactly 72 chars": strings.Repeat("a", 71) + "1",
		"cyrillic letters": "Пароль123",
	}
	for name, pw := range cases {
		if msg := ValidatePassword(pw); msg != "" {
			t.Errorf("%s: expected valid password, got error %q", name, msg)
		}
	}
}

// TC-06: phone numbers must be 10-15 digits with an optional leading plus.
func TestTC06_PhoneFormat(t *testing.T) {
	valid := []string{"+77011234567", "87011234567", "1234567890", "+123456789012345"}
	invalid := []string{
		"",
		"123456789",
		"+1234567890123456",
		"+7701abc4567",
		"++77011234567",
		"+7 701 123 45 67",
	}
	for _, p := range valid {
		in := reportValidInput()
		in.Phone = p
		if _, ok := in.Validate()["phone"]; ok {
			t.Errorf("phone %q should be accepted", p)
		}
	}
	for _, p := range invalid {
		in := reportValidInput()
		in.Phone = p
		if _, ok := in.Validate()["phone"]; !ok {
			t.Errorf("phone %q should be rejected", p)
		}
	}
}

// TC-07: only tourist, guide and agency_manager can self-register
// (an admin account cannot be created through the public form).
func TestTC07_RoleWhitelist(t *testing.T) {
	valid := []string{user.RoleTourist, user.RoleGuide, user.RoleAgencyManager}
	invalid := []string{"admin", "", "superuser", "root"}
	for _, r := range valid {
		in := reportValidInput()
		in.Role = r
		if _, ok := in.Validate()["role"]; ok {
			t.Errorf("role %q should be accepted", r)
		}
	}
	for _, r := range invalid {
		in := reportValidInput()
		in.Role = r
		if _, ok := in.Validate()["role"]; !ok {
			t.Errorf("role %q should be rejected", r)
		}
	}
}

// TC-08: full name must be 2-100 characters, counted in runes (not bytes).
func TestTC08_FullNameLengthCountsRunes(t *testing.T) {
	valid := []string{"Al", strings.Repeat("a", 100), "Аи", strings.Repeat("Я", 100)}
	invalid := []string{"", "A", strings.Repeat("a", 101)}
	for _, n := range valid {
		in := reportValidInput()
		in.FullName = n
		if _, ok := in.Validate()["full_name"]; ok {
			t.Errorf("full name of %d runes should be accepted", len([]rune(n)))
		}
	}
	for _, n := range invalid {
		in := reportValidInput()
		in.FullName = n
		if _, ok := in.Validate()["full_name"]; !ok {
			t.Errorf("full name of %d runes should be rejected", len([]rune(n)))
		}
	}
}

// TC-09: Normalize trims spaces, lowercases the email, strips spaces from the
// phone and leaves the password untouched.
func TestTC09_NormalizeCleansInput(t *testing.T) {
	in := RegisterInput{
		Email:    "  User@Example.COM ",
		Password: "  Secret123 ",
		FullName: "  Aigerim  ",
		Phone:    " +7 701 123 45 67 ",
		Role:     " " + user.RoleTourist + " ",
	}
	in.Normalize()

	if in.Email != "user@example.com" {
		t.Errorf("email = %q, want user@example.com", in.Email)
	}
	if in.FullName != "Aigerim" {
		t.Errorf("full name = %q, want Aigerim", in.FullName)
	}
	if in.Phone != "+77011234567" {
		t.Errorf("phone = %q, want +77011234567", in.Phone)
	}
	if in.Role != user.RoleTourist {
		t.Errorf("role = %q, want %q", in.Role, user.RoleTourist)
	}
	if in.Password != "  Secret123 " {
		t.Errorf("password must not be modified, got %q", in.Password)
	}
}

// TC-10: an empty form reports an error for every required field at once.
func TestTC10_EmptyInputReportsAllFields(t *testing.T) {
	errs := RegisterInput{}.Validate()
	for _, field := range []string{"email", "password", "full_name", "phone", "role"} {
		if _, ok := errs[field]; !ok {
			t.Errorf("missing validation error for field %q", field)
		}
	}
	if len(errs) != 5 {
		t.Errorf("expected exactly 5 errors, got %d: %v", len(errs), errs)
	}
}
