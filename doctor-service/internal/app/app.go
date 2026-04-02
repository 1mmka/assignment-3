package app

import (
	"doctor-service/internal/repository"
	"doctor-service/internal/transport/http"
	"doctor-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

type App struct {
	router *gin.Engine
}

func NewApp() *App {
	repo := repository.NewMemoryDoctorRepository()
	uc := usecase.NewDoctorUseCase(repo)
	h := http.NewDoctorHandler(uc)

	r := gin.Default()

	r.POST("/doctors", h.Create)
	r.GET("/doctors", h.List)
	r.GET("/doctors/:id", h.GetByID)

	return &App{router: r}
}

func (a *App) Run(addr string) error {
	return a.router.Run(addr)
}
