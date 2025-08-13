package controllers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/serializers"
	"github.com/victor-0x29a/school/services"
	"github.com/victor-0x29a/school/validators"
)

type TestController struct {
	Service services.TestService
}

func (controller TestController) CreateTest(c *gin.Context) {
	var creationQuestData dtos.CreateTest

	if err := c.ShouldBindJSON(&creationQuestData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	err := validators.Validate.Struct(&creationQuestData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	internalErr, externalErr := controller.Service.CreateTestValidations(&creationQuestData)

	if internalErr != nil {
		log.Printf("failed to create a test: %v", err)
		c.JSON(http.StatusInternalServerError, serializers.SerializeInternalError(fmt.Errorf("failed to create test, try again later")))
		return
	}

	if externalErr != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeInternalError(externalErr))
		return
	}

	// TO DO: add a go routine to create

	c.Status(http.StatusProcessing)
}
