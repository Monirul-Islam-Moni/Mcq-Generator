package dto

type QuestionDto struct {
	Text    string   `json:"text"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Tags    []string `json:"tags"`
}
