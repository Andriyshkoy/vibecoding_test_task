package services

import (
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

var (
	providerNameRe  = regexp.MustCompile(`^[A-Za-z0-9 _-]{2,64}$`)
	credentialKeyRe = regexp.MustCompile(`^[A-Z0-9_]{3,64}$`)
)

// RegisterValidations augments validator with domain-specific rules.
func RegisterValidations(v *validator.Validate) error {
	if err := v.RegisterValidation("provider_name", func(fl validator.FieldLevel) bool {
		return providerNameRe.MatchString(fl.Field().String())
	}); err != nil {
		return err
	}

	if err := v.RegisterValidation("credential_key", func(fl validator.FieldLevel) bool {
		return credentialKeyRe.MatchString(fl.Field().String())
	}); err != nil {
		return err
	}

	if err := v.RegisterValidation("env", func(fl validator.FieldLevel) bool {
		switch fl.Field().String() {
		case "dev", "staging", "prod":
			return true
		default:
			return false
		}
	}); err != nil {
		return err
	}

	if err := v.RegisterValidation("notpast", func(fl validator.FieldLevel) bool {
		value, ok := fl.Field().Interface().(time.Time)
		if !ok {
			return true
		}
		return value.After(time.Now())
	}); err != nil {
		return err
	}

	return nil
}

// NormalizeTags sanitises tag slices.
func NormalizeTags(tags []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.TrimSpace(strings.ToLower(tag))
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}
