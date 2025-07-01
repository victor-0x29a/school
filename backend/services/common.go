package services

import (
	"github.com/victor-0x29a/school/repositories"
)

type CommonService struct {
	Repository repositories.CommonRepository
}

func (service CommonService) Ping() (float64, error) {
	return service.Repository.Ping()
}
