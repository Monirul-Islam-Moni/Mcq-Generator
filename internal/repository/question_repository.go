package repository

import (
	"MCQGENERATOR/internal/models"
	"encoding/json"
	"io/ioutil"
	"os"
)

const dataFile = "internal/storage/questions.json"

type QuestionRepository struct{}

func NewQuestionRepository() *QuestionRepository {
	return &QuestionRepository{}
}

func (r *QuestionRepository) Load() ([]models.QuestionRes, error) {
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return []models.QuestionRes{}, nil
	}

	b, err := ioutil.ReadFile(dataFile)
	if err != nil {
		return nil, err
	}

	var qs []models.QuestionRes
	json.Unmarshal(b, &qs)

	return qs, nil
}

func (r *QuestionRepository) Save(qs []models.QuestionRes) error {
	b, _ := json.MarshalIndent(qs, "", "  ")
	return ioutil.WriteFile(dataFile, b, 0644)
}
