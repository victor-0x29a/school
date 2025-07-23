package dtos

type CreateQuestRequest struct {
	IsCheckable         bool     `json:"is_checkable"`
	Question            string   `json:"question" validate:"minlength=1,maxlength=256"`
	Result              string   `json:"result" validate:"maxlength=128"`
	Options             []string `json:"options"`
	CorrectOptionsIndex []int    `json:"correct_options_index"`
	Files               []string `json:"files_base64" validate:"maxlengthstringchilds=4500000,maxsize=5"` // Base64 encoded files, max size 4.5MB each
}

type Quest struct {
	Id                  int64    `json:"id"`
	IsCheckable         bool     `json:"is_checkable"`
	Question            string   `json:"question" validate:"minlength=1,maxlength=256"`
	Result              string   `json:"result" validate:"maxlength=128"`
	Options             []string `json:"options"`
	CorrectOptionsIndex []int    `json:"correct_options_index"`
	Files               [][]byte `json:"files,omitempty"`
}

type ShowQuest struct {
	Id                  int64    `json:"id"`
	IsCheckable         bool     `json:"is_checkable"`
	Question            string   `json:"question" validate:"minlength=1,maxlength=256"`
	Result              string   `json:"result" validate:"maxlength=128"`
	Options             []string `json:"options"`
	CorrectOptionsIndex []int64  `json:"correct_options_index"`
	Files               int      `json:"files"`
}

type GetQuestFile struct {
	FileIndex string `validate:"maxlength=1,minlength=1"`
	QuestId   string `validate:"maxlength=10,minlength=1"`
}

type GetQuest struct {
	QuestId string `validate:"maxlength=10,minlength=1"`
}
