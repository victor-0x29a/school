package serializers

import (
	"strings"
)

type ValidationErrorResponse struct {
	Errors []string `json:"errors"`
}

func SerializeValidatorError(err error) *ValidationErrorResponse {
	return &ValidationErrorResponse{
		Errors: strings.Split(err.Error(), "\n"),
	}
}

func SerializeInternalError(err error) *ValidationErrorResponse {
	return &ValidationErrorResponse{
		Errors: strings.Split(err.Error(), "\n"),
	}
}
