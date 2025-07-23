package services

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"

	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
)

type QuestService struct {
	Repository repositories.QuestRepository
}

func (questService QuestService) GetQuestById(id int64) (*dtos.ShowQuest, error) {
	quest, err := questService.Repository.GetQuestById(id)
	if err != nil {
		return nil, err
	}
	return quest, nil
}

func (questService QuestService) CreateQuest(questData *dtos.CreateQuestRequest) (int64, error, error) {
	var parsedFiles [][]byte

	for fileIndex, file := range questData.Files {
		decodedFile, err := base64.StdEncoding.DecodeString(file)

		if err != nil {
			return 0, nil, fmt.Errorf("failed to decode base64 file: %d", fileIndex)
		}

		reader := bytes.NewReader(decodedFile)

		_, format, err := image.Decode(reader)

		if err != nil {
			log.Print(err)
			return 0, nil, fmt.Errorf("failed to decode image: %d", fileIndex)
		}

		if format != "png" && format != "jpeg" && format != "jpg" {
			return 0, nil, fmt.Errorf("unsupported image format: %s for file: %d", format, fileIndex)
		}

		parsedFiles = append(parsedFiles, decodedFile)
	}

	if questData.IsCheckable && len(questData.Options) == 0 {
		return 0, nil, fmt.Errorf("options cannot be empty for checkable quests")
	}

	if questData.IsCheckable && len(questData.CorrectOptionsIndex) == 0 {
		return 0, nil, fmt.Errorf("correct options index cannot be empty for checkable quests")
	}

	quest := &dtos.Quest{
		IsCheckable:         questData.IsCheckable,
		Question:            questData.Question,
		Result:              questData.Result,
		Options:             questData.Options,
		CorrectOptionsIndex: questData.CorrectOptionsIndex,
		Files:               parsedFiles,
	}

	id, err := questService.Repository.CreateQuest(quest)

	if err != nil {
		return 0, err, nil
	}

	return id, nil, nil
}

func (questService QuestService) GetFileByQuest(questId int64, fileIndex int) ([]byte, error) {
	files, err := questService.Repository.GetFilesByQuestId(questId)
	if err != nil {
		return nil, err
	}

	if files == nil || len(files) <= (fileIndex) {
		return nil, nil
	}

	return files[fileIndex], nil
}
