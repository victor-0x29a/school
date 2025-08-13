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

	// TODO: When JWT is role as admin, allow setting the role
	userData.Role = "student" // Default role for new users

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

func (controller UserController) Login(c *gin.Context) {
	loginData := &dtos.LoginRequest{}

	if err := c.ShouldBindJSON(loginData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	err := validators.Validate.Struct(loginData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	userData, token, err := controller.Service.Login(*loginData)

	defaultErrorResponse := serializers.ValidationErrorResponse{
		Errors: []string{
			"Try again later",
		},
	}

	if userData == nil || err != nil || token == "" {
		c.JSON(http.StatusUnprocessableEntity, defaultErrorResponse)
		return
	}

	c.Header("Authorization", token)
	c.Status(http.StatusNoContent)
}
