package playercontact

import "testing"

func TestInternationalPhone(t *testing.T) {
	for _, tc := range []struct {
		code, number, want string
		ok                 bool
	}{
		{"+62", "08123456789", "+628123456789", true}, {"+62", "8123456789", "+628123456789", true},
		{"+62", "628123456789", "+628123456789", true}, {"+62", "+62 812-3456-789", "+628123456789", true},
		{"+62", "00628123456789", "+628123456789", true}, {"+92", "3001234567", "+923001234567", true},
		{"", "+628123456789", "+628123456789", true}, {"", "8123456789", "", false}, {"+62", "", "", false},
		{"+62", "123ABC", "", false}, {"+62", "81234567890123456", "", false},
	} {
		value, ok := InternationalPhone(tc.code, tc.number)
		if ok != tc.ok || (ok && value != tc.want) {
			t.Errorf("phone(%s,%s)=(%s,%v)", tc.code, tc.number, value, ok)
		}
	}
}
func TestRealEmailIsRequired(t *testing.T) {
	for _, value := range []string{"", "invalid", "Name <player@example.test>", "player@localhost", "a\n@example.test"} {
		if _, ok := Email(value); ok {
			t.Errorf("accepted %q", value)
		}
	}
	if value, ok := Email(" player@example.test "); !ok || value != "player@example.test" {
		t.Fatal("valid email rejected")
	}
}

func TestProviderEmailUsesPhoneAliasOnlyWhenNeeded(t *testing.T) {
	for _, email := range []string{"", "   ", "invalid"} {
		got, ok := ProviderEmail(email, "+628123456789")
		if !ok || got != "628123456789@soranopro.com" {
			t.Fatalf("bad fallback: %q, %v", got, ok)
		}
	}
	got, ok := ProviderEmail(" member@example.test ", "+628123456789")
	if !ok || got != "member@example.test" {
		t.Fatal("existing email was changed")
	}
	if _, ok := ProviderEmail("", "not-a-phone"); ok {
		t.Fatal("invalid phone must not create an alias")
	}
}
