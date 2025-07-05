package validators

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

func MinYear(fl validator.FieldLevel) bool {
	param := fl.Param()
	date, ok := fl.Field().Interface().(time.Time)
	if !ok {
		return false
	}

	var minYears int
	if _, err := fmt.Sscanf(param, "%d", &minYears); err != nil {
		return false
	}

	limit := time.Now().AddDate(-minYears, 0, 0)
	return date.Before(limit) || date.Equal(limit)
}
