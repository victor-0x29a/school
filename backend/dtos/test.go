package dtos

import "time"

type Test struct {
	Id            string    `json:"id"`
	Title         string    `json:"title" validate:"maxlength=100,minlength=4,required"`
	Quests        []int64   `json:"quests_ids"`
	SchoolSubject int       `json:"school_subject_id" validate:"min=0"`
	SchoolYear    string    `json:"school_year" validate:"maxlength=64,minlength=2,required"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateTest = Test
