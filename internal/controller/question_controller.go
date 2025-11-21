package controller

import (
	"MCQGENERATOR/internal/dto"
	"MCQGENERATOR/internal/service"
	"MCQGENERATOR/internal/utils"

	"github.com/gin-gonic/gin"
)

type QuestionController struct {
	service *service.QuestionService
}

func NewQuestionController(s *service.QuestionService) *QuestionController {
	return &QuestionController{service: s}
}

func (c *QuestionController) GetAll(ctx *gin.Context) {
	data, _ := c.service.GetAll()
	utils.Success(ctx, data)
}

func (c *QuestionController) Create(ctx *gin.Context) {
	var body dto.QuestionDto

	if err := ctx.ShouldBindJSON(&body); err != nil {
		utils.Error(ctx, "Invalid input")
		return
	}

	if err := c.service.Create(body); err != nil {
		utils.Error(ctx, err.Error())
		return
	}

	utils.Success(ctx, "Question saved")
}
