package playercontact

import (
	"net/mail"
	"regexp"
	"strings"
)

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var callingCodePattern = regexp.MustCompile(`^[1-9][0-9]{0,3}$`)

func Email(value string) (string, bool) {
	value = strings.TrimSpace(value)
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 190 || !strings.Contains(strings.SplitN(value, "@", 2)[1], ".") {
		return "", false
	}
	return value, true
}

// ProviderEmail uses an existing address or a stable phone-based upstream alias.
// The alias is sent to the supplier only; it does not change the member record.
func ProviderEmail(email, internationalPhone string) (string, bool) {
	if value, ok := Email(email); ok {
		return value, true
	}
	if !e164.MatchString(internationalPhone) {
		return "", false
	}
	return strings.TrimPrefix(internationalPhone, "+") + "@soranopro.com", true
}

// InternationalPhone preserves explicit international numbers. National numbers
// use the member's stored calling code; an Indonesian trunk zero is removed.
func InternationalPhone(callingCode, number string) (string, bool) {
	clean := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	number = clean.Replace(strings.TrimSpace(number))
	if strings.HasPrefix(number, "00") {
		number = "+" + strings.TrimPrefix(number, "00")
	}
	if strings.HasPrefix(number, "+") {
		return number, e164.MatchString(number)
	}
	code := strings.TrimPrefix(strings.TrimSpace(callingCode), "+")
	if code == "" || !callingCodePattern.MatchString(code) {
		return "", false
	}
	// Indonesian registered numbers can already include 62 or a national 0.
	if code == "62" {
		number = strings.TrimPrefix(number, "0")
		if strings.HasPrefix(number, code) {
			number = strings.TrimPrefix(number, code)
		}
	}
	number = "+" + code + number
	return number, e164.MatchString(number)
}
