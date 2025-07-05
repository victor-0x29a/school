package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/serializers"
	"github.com/victor-0x29a/school/services"
	"github.com/victor-0x29a/school/validators"
)

type UserController struct {
	Service services.UserService
}

func (controller UserController) CreateUser(c *gin.Context) {
	userData := &dtos.User{}

	if err := c.ShouldBindJSON(userData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	err := validators.Validate.Struct(userData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	_, err = controller.Service.CreateUser(userData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.ValidationErrorResponse{
			Errors: []string{
				"Failed to create",
			},
		})
		return
	}

	c.Status(http.StatusCreated)
}
