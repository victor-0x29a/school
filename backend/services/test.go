package services

import (
	"fmt"

	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
)

type TestService struct {
	Repository           repositories.TestRepository
	ServiceSchoolSubject SchoolSubjectService
	ServiceQuest         QuestService
}

func (testService TestService) CreateTestValidations(testData *dtos.Test) (error, error) {
	schoolSubject, err := testService.ServiceSchoolSubject.GetSchoolSubjectById(int64(testData.SchoolSubject))

	if err != nil {
		return nil, fmt.Errorf("failed to get school subject")
	}

	if schoolSubject == nil {
		return nil, fmt.Errorf("school subject not found")
	}

	return nil, nil
}
