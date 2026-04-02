package app

import (
	"appointment-service/internal/client"
	"appointment-service/internal/repository"
	"appointment-service/internal/transport/http"
	"appointment-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

type App struct {
	router *gin.Engine
}

func NewApp() *App {
	repo := repository.NewMemoryAppointmentRepository()
	docClient := client.NewDoctorClient("http://localhost:8084")
	uc := usecase.NewAppointmentUseCase(repo, docClient)
	h := http.NewAppointmentHandler(uc)

	r := gin.Default()

	r.POST("/appointments", h.Create)
	r.GET("/appointments/:id", h.Get)
	r.GET("/appointments", h.List)
	r.PATCH("/appointments/:id/status", h.UpdateStatus)

	return &App{router: r}
}

func (a *App) Run(addr string) error {
	return a.router.Run(addr)
}
