package service

import (
	"MCQGENERATOR/internal/dto"
	"MCQGENERATOR/internal/models"
	"MCQGENERATOR/internal/repository"
	"errors"
)

type QuestionService struct {
	repo *repository.QuestionRepository
}

func NewQuestionService(repo *repository.QuestionRepository) *QuestionService {
	return &QuestionService{repo: repo}
}

func (s *QuestionService) GetAll() ([]models.QuestionRes, error) {
	return s.repo.Load()
}

func (s *QuestionService) Create(data dto.QuestionDto) error {
	qs, _ := s.repo.Load()

	q := models.QuestionRes{
		ID:      len(qs) + 1,
		Text:    data.Text,
		Options: data.Options,
		Answer:  data.Answer,
		Tags:    data.Tags,
	}

	if q.Text == "" {
		return errors.New("text cannot be empty")
	}

	qs = append(qs, q)
	return s.repo.Save(qs)
}
