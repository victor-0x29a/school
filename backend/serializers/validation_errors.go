package serializers

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func SerializeValidatorError(err error) *gin.H {
	return &gin.H{
		"errors": strings.Split(err.Error(), "\n"),
	}
}

func SerializeInternalError(err error) *gin.H {
	return &gin.H{
		"errors": err.Error(),
	}
}
