package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// ValidateStruct validates a struct using go-playground/validator and returns
// a human-readable aggregated error, or nil when valid.
func ValidateStruct(s interface{}) error {
	if err := validate.Struct(s); err != nil {
		var sb strings.Builder
		for i, e := range err.(validator.ValidationErrors) {
			if i > 0 {
				sb.WriteString("; ")
			}
			sb.WriteString(fmt.Sprintf("%s failed on '%s'", e.Field(), e.Tag()))
		}
		return fmt.Errorf("%s", sb.String())
	}
	return nil
}
