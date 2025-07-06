package dtos

type Quest struct {
	Id                  int64    `json:"id"`
	IsCheckable         bool     `json:"is_checkable"`
	Question            string   `json:"question"`
	Result              string   `json:"result"`
	Options             []string `json:"options"`
	CorrectOptionsIndex []int    `json:"correct_options_index"`
	Files               []byte   `json:"files,omitempty"`
}
