package usecase

import (
	"appointment-service/internal/client"
	"appointment-service/internal/model"
	"appointment-service/internal/repository"
	"errors"
	"time"

	"github.com/google/uuid"
)

type AppointmentUseCase struct {
	repo         repository.AppointmentRepository
	doctorClient *client.DoctorClient
}

func NewAppointmentUseCase(r repository.AppointmentRepository, c *client.DoctorClient) *AppointmentUseCase {
	return &AppointmentUseCase{repo: r, doctorClient: c}
}

func (u *AppointmentUseCase) Create(title, desc, doctorID string) (model.Appointment, error) {
	exists, err := u.doctorClient.CheckDoctorExists(doctorID)
	if err != nil {
		return model.Appointment{}, err
	}
	if !exists {
		return model.Appointment{}, errors.New("doctor not found: cannot create appointment")
	}

	app := model.Appointment{
		ID:          uuid.New().String(),
		Title:       title,
		Description: desc,
		DoctorID:    doctorID,
		Status:      model.StatusNew,
		CreatedAt:   time.Now(),
	}

	if err := u.repo.Create(app); err != nil {
		return model.Appointment{}, err
	}
	return app, nil
}

func (u *AppointmentUseCase) GetByID(id string) (model.Appointment, error) {
	return u.repo.GetByID(id)
}

func (u *AppointmentUseCase) GetAll() []model.Appointment {
	return u.repo.ListAll()
}

func (u *AppointmentUseCase) UpdateStatus(id string, newStatus model.Status) (model.Appointment, error) {
	app, err := u.repo.GetByID(id)
	if err != nil {
		return model.Appointment{}, err
	}

	if app.Status == model.StatusDone && newStatus == model.StatusNew {
		return model.Appointment{}, errors.New("cannot revert status from done to new")
	}

	app.Status = newStatus
	if err := u.repo.Update(app); err != nil {
		return model.Appointment{}, err
	}
	return app, nil
}
