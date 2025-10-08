package validate

import (
	"fmt"
	"regexp"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New()
	base58Re := regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,64}$`)
	_ = Validate.RegisterValidation("base58", func(fl validator.FieldLevel) bool {
		s := fl.Field().String()
		if s == "" {
			return false
		}
		return base58Re.MatchString(s)
	})
}
func FormatValidationError(err error) map[string]string {
	out := map[string]string{}
	if err == nil {
		return out
	}
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			out[fe.Field()] = fmt.Sprintf("validation failed on '%s' tag", fe.Tag())
		}
	} else {
		out["error"] = err.Error()
	}
	return out
}
