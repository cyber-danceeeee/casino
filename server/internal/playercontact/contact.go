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
