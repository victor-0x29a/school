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

type SchoolSubjectController struct {
	Service services.SchoolSubjectService
}

func (controller SchoolSubjectController) ListSchoolSubjects(c *gin.Context) {
	schoolSubjects, err := controller.Service.GetSchoolSubjects()
	if err != nil {
		log.Fatal("Failed to get school subjects:", err)
		c.JSON(http.StatusInternalServerError, serializers.SerializeInternalError(fmt.Errorf("failed to get school subjects, try again later")))
		return
	}

	if schoolSubjects == nil {
		c.JSON(http.StatusOK, []dtos.SchoolSubject{})
		return
	}

	c.JSON(http.StatusOK, schoolSubjects)
}

func (controller SchoolSubjectController) CreateSchoolSubject(c *gin.Context) {
	var requestData dtos.CreateSchoolSubjectRequest

	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	err := validators.Validate.Struct(requestData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	id, err := controller.Service.CreateSchoolSubject(requestData)
	if err != nil {
		log.Fatal("Failed to create school subject:", err)
		c.JSON(http.StatusInternalServerError, serializers.SerializeInternalError(fmt.Errorf("failed to create school subject, try again later")))
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}
