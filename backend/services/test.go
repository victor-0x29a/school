package services

import (
	"fmt"
	"time"

	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
)

type TestService struct {
	Repository           repositories.TestRepository
	ServiceSchoolSubject SchoolSubjectService
	ServiceQuest         QuestService
}

func (testService TestService) CreateTest(testData *dtos.Test) (string, error, error) {
	schoolSubject, err := testService.ServiceSchoolSubject.GetSchoolSubjectById(int64(testData.SchoolSubject))

	if err != nil {
		return "", nil, fmt.Errorf("failed to get school subject")
	}

	if schoolSubject == nil {
		return "", nil, fmt.Errorf("school subject not found")
	}

	for _, questId := range testData.Quests {
		quest, err := testService.ServiceQuest.GetQuestById(questId)

		if err != nil {
			return "", nil, fmt.Errorf("failed to get quest with id %d", questId)
		}

		if quest == nil {
			return "", nil, fmt.Errorf("quest with id %d not found", questId)
		}
	}

	testData.CreatedAt = time.Now()

	id, err := testService.Repository.CreateTest(testData)

	if err != nil {
		return "", err, nil
	}

	return id, nil, nil
}
