package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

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

func (controller QuestController) GetQuestFile(c *gin.Context) {
	fileIndex := c.Query("file_index")
	questId := c.Query("quest_id")

	dto := dtos.GetQuestFile{
		FileIndex: fileIndex,
		QuestId:   questId,
	}

	err := validators.Validate.Struct(&dto)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	parsedFileIndex, err := strconv.Atoi(fileIndex)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(fmt.Errorf("file_index must be a number")))
		return
	}

	parsedQuestId, err := strconv.Atoi(questId)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(fmt.Errorf("quest_id must be a number")))
		return
	}

	file, err := controller.Service.GetFileByQuest(int64(parsedQuestId), parsedFileIndex)

	if err == nil && file == nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err != nil {
		log.Print(err)
		c.Status(http.StatusInternalServerError)
		return
	}

	contentType := http.DetectContentType(file)

	c.Data(http.StatusOK, contentType, file)
}

func (controller QuestController) ShowQuest(c *gin.Context) {
	questId := c.Query("quest_id")

	dto := dtos.GetQuest{
		QuestId: questId,
	}

	err := validators.Validate.Struct(&dto)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(err))
		return
	}

	parsedQuestId, err := strconv.Atoi(questId)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, serializers.SerializeValidatorError(fmt.Errorf("quest_id must be a number")))
		return
	}

	quest, err := controller.Service.GetQuestById(int64(parsedQuestId))

	if err == nil && quest == nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err != nil {
		log.Print(err)
		c.Status(http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusFound, quest)
}
