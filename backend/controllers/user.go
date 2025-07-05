package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/services"
	"github.com/victor-0x29a/school/validators"
)

type UserController struct {
	Service services.UserService
}

func (controller UserController) CreateUser(c *gin.Context) {
	userData := &dtos.User{}

	if err := c.ShouldBindJSON(userData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	err := validators.Validate.Struct(userData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	_, err = controller.Service.CreateUser(userData)

	if err != nil {
		c.JSON(422, gin.H{"error": "Failed to create user"})
		return
	}

	c.Status(201)
}
