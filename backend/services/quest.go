package services

import (
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
)

type QuestService struct {
	Repository repositories.QuestRepository
}

func (questService QuestService) GetQuestById(id int64) (*dtos.Quest, error) {
	quest, err := questService.Repository.GetQuestById(id)
	if err != nil {
		return nil, err
	}
	return quest, nil
}
