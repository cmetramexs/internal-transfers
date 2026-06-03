package model

import (
	"fmt"
	"regexp"
	"strings"
)

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,5})?$`)

const MaxAmount = "1000000000000" // 1 trillion

func ValidateAmount(amount string, fieldName string) error {
	if strings.TrimSpace(amount) == "" {
		return fmt.Errorf("%s is required", fieldName)
	}
	if amount != strings.TrimSpace(amount) {
		return fmt.Errorf("%s must not have leading or trailing whitespace", fieldName)
	}
	if !amountPattern.MatchString(amount) {
		return fmt.Errorf("%s must be a positive decimal with at most 5 decimal places", fieldName)
	}
	if exceedsMax(amount) {
		return fmt.Errorf("%s must not exceed %s", fieldName, MaxAmount)
	}
	return nil
}

func ValidatePositiveAmount(amount string, fieldName string) error {
	if err := ValidateAmount(amount, fieldName); err != nil {
		return err
	}
	if isZero(amount) {
		return fmt.Errorf("%s must be greater than zero", fieldName)
	}
	return nil
}

func ValidateNonNegativeAmount(amount string, fieldName string) error {
	return ValidateAmount(amount, fieldName)
}

func ValidateAccountID(id int64, fieldName string) error {
	if id <= 0 {
		return fmt.Errorf("%s must be a positive integer", fieldName)
	}
	return nil
}

func exceedsMax(amount string) bool {
	parts := strings.SplitN(amount, ".", 2)
	intPart := strings.TrimLeft(parts[0], "0")
	if intPart == "" {
		intPart = "0"
	}
	maxParts := strings.SplitN(MaxAmount, ".", 2)
	maxIntPart := strings.TrimLeft(maxParts[0], "0")
	if maxIntPart == "" {
		maxIntPart = "0"
	}

	if len(intPart) != len(maxIntPart) {
		return len(intPart) > len(maxIntPart)
	}
	if intPart != maxIntPart {
		return intPart > maxIntPart
	}

	frac := ""
	if len(parts) > 1 {
		frac = parts[1]
	}
	maxFrac := ""
	if len(maxParts) > 1 {
		maxFrac = maxParts[1]
	}

	for len(frac) < len(maxFrac) {
		maxFrac = maxParts[1]
	}
	for len(maxFrac) < len(frac) {
		maxFrac += "0"
	}

	return frac > maxFrac
}

func isZero(amount string) bool {
	parts := strings.SplitN(amount, ".", 2)
	intPart := strings.TrimLeft(parts[0], "0")
	if intPart != "" {
		return false
	}
	if len(parts) > 1 {
		return strings.TrimRight(parts[1], "0") == ""
	}
	return true
}
