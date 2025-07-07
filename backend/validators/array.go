package validators

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func MaxLengthStringChilds(fl validator.FieldLevel) bool {
	param := fl.Param()

	var max int

	fmt.Sscanf(param, "%d", &max)

	for _, child := range fl.Field().Interface().([]string) {
		if len(child) > max {
			return false
		}
	}

	return true
}

func MaxSize(fl validator.FieldLevel) bool {
	param := fl.Param()

	var max int

	fmt.Sscanf(param, "%d", &max)

	return fl.Field().Len() <= max
}
