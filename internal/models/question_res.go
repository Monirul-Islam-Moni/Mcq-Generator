package models

type QuestionRes struct {
	ID      int      `json:"id"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Tags    []string `json:"tags"`
}
