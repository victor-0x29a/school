package validators

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func MinLength(fl validator.FieldLevel) bool {
	param := fl.Param()

	field := fl.Field().String()

	var min int

	fmt.Sscanf(param, "%d", &min)

	return len(field) >= min
}

func MaxLength(fl validator.FieldLevel) bool {
	param := fl.Param()

	field := fl.Field().String()

	var max int

	fmt.Sscanf(param, "%d", &max)

	return len(field) <= max
}
