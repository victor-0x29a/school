package dtos

type SchoolSubject struct {
	Id   int    `json:"id"`
	Name string `json:"name" validate:"maxlength=100,minlength=4,required"`
}

type CreateSchoolSubjectRequest struct {
	Name string `json:"name" validate:"maxlength=100,minlength=4,required"`
}
