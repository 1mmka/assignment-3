package http

import (
	"doctor-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DoctorHandler struct {
	uc *usecase.DoctorUseCase
}

func NewDoctorHandler(uc *usecase.DoctorUseCase) *DoctorHandler {
	return &DoctorHandler{uc: uc}
}

func (h *DoctorHandler) Create(c *gin.Context) {
	var req struct {
		FullName       string `json:"full_name"`
		Specialization string `json:"specialization"`
		Email          string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.uc.CreateDoctor(req.FullName, req.Specialization, req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *DoctorHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	res, err := h.uc.GetDoctor(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *DoctorHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.uc.GetAllDoctors())
}
