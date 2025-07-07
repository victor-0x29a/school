package dtos

import "time"

type Test struct {
	Id            string    `json:"id"`
	Title         string    `json:"title" validate:"maxlength=100,minlength=4,required"`
	Quests        []int64   `json:"quests_ids"`
	SchoolSubject int       `json:"school_subject_id" validate:"required,min=0"`
	CreatedAt     time.Time `json:"created_at"`
}
