package router

import (
	"MCQGENERATOR/internal/controller"
	"MCQGENERATOR/internal/repository"
	"MCQGENERATOR/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	repo := repository.NewQuestionRepository()
	qService := service.NewQuestionService(repo)
	qController := controller.NewQuestionController(qService)

	api := r.Group("/api/v1")
	{
		api.GET("/questions", qController.GetAll)
		api.POST("/questions", qController.Create)
	}

	return r
}
