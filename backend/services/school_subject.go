package services

import (
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
)

type SchoolSubjectService struct {
	Repository repositories.SchoolSubjectRepository
}

func (service SchoolSubjectService) GetSchoolSubjectById(id int64) (*dtos.SchoolSubject, error) {
	schoolSubject, err := service.Repository.GetSchoolSubjectById(id)
	if err != nil {
		return nil, err
	}

	if schoolSubject == nil {
		return nil, nil
	}

	return schoolSubject, nil
}
