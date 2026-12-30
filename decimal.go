package zugferd

import (
	"errors"
	"strings"
)

// ErrDecimal indicates an invalid fixed-point amount, quantity or rate.
var ErrDecimal = errors.New("zugferd: use decimal digits and a point, for example 12.50")

// FormatDecimal applies ZugferdSettings' default two decimal places. It rounds
// the supplied digits half away from zero without a binary floating-point conversion.
func FormatDecimal(value string) (string, error) {
	return decimalPlaces(value, 2)
}
func decimalPlaces(value string, n int) (string, error) {
	value = strings.Trim(value, " \t\n\r")
	if len(value) > maxBytes {
		return "", ErrDocumentTooLarge
	}
	negative := strings.HasPrefix(value, "-")
	if negative || strings.HasPrefix(value, "+") {
		value = value[1:]
	}
	whole, fraction, _ := strings.Cut(value, ".")
	if whole == "" && fraction == "" {
		return "", ErrDecimal
	}
	for _, part := range []string{whole, fraction} {
		for i := range len(part) {
			if part[i] < '0' || part[i] > '9' {
				return "", ErrDecimal
			}
		}
	}
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	digits := []byte("0" + whole + (fraction + strings.Repeat("0", n))[:n])
	if len(fraction) > n && fraction[n] >= '5' {
		for i := len(digits) - 1; i >= 0; i-- {
			if digits[i] != '9' {
				digits[i]++
				break
			}
			digits[i] = '0'
		}
	}
	if digits[0] == '0' {
		digits = digits[1:]
	}
	sign := ""
	if negative && strings.Trim(string(digits), "0") != "" {
		sign = "-"
	}
	if n == 0 {
		return sign + string(digits), nil
	}
	split := len(digits) - n
	return sign + string(digits[:split]) + "." + string(digits[split:]), nil
}
