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

func (service SchoolSubjectService) GetSchoolSubjects() ([]*dtos.SchoolSubject, error) {
	schoolSubjects, err := service.Repository.GetSchoolSubjects()
	if err != nil {
		return nil, err
	}

	if schoolSubjects == nil {
		return []*dtos.SchoolSubject{}, nil
	}

	return schoolSubjects, nil
}

func (service SchoolSubjectService) CreateSchoolSubject(requestData dtos.CreateSchoolSubjectRequest) (int64, error) {
	id, err := service.Repository.CreateSchoolSubject(requestData)
	if err != nil {
		return 0, err
	}

	return id, nil
}
