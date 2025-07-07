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

type QuestController struct {
	Service services.QuestService
}

func (controller QuestController) CreateQuest(c *gin.Context) {
	var creationQuestData dtos.CreateQuestRequest

	if err := c.ShouldBindJSON(&creationQuestData); err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	err := validators.Validate.Struct(&creationQuestData)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	questId, err, externalError := controller.Service.CreateQuest(&creationQuestData)

	if err != nil {
		log.Printf("failed to create a quest: %v", err)
		c.JSON(http.StatusInternalServerError, serializers.SerializeInternalError(fmt.Errorf("failed to create quest, try again later")))
		return
	}

	if externalError != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeInternalError(externalError))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"quest_id": questId,
	})
}
