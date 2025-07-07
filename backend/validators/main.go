package validators

import "github.com/go-playground/validator/v10"

var Validate *validator.Validate

func Init() {
	Validate = validator.New()

	Validate.RegisterValidation("minlength", MinLength)
	Validate.RegisterValidation("maxlength", MaxLength)
	Validate.RegisterValidation("minyear", MinYear)
	Validate.RegisterValidation("maxlengthstringchilds", MaxLengthStringChilds)
	Validate.RegisterValidation("maxsize", MaxSize)
}
