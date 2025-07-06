package dtos

import "time"

type Test struct {
	Id            string    `json:"id"`
	Title         string    `json:"title"`
	Quests        []int64   `json:"quests_ids"`
	SchoolSubject int       `json:"school_subject_id"`
	CreatedAt     time.Time `json:"created_at"`
}
