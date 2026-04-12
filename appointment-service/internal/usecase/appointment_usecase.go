package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/1mmka/ap2/appointment-service/internal/model"
	"github.com/1mmka/ap2/appointment-service/internal/repository"
	"github.com/google/uuid"
)

type DoctorClient interface {
	CheckDoctorExists(ctx context.Context, doctorID string) (bool, error)
}

type AppointmentUseCase struct {
	repo         repository.AppointmentRepository
	doctorClient DoctorClient
}

func NewAppointmentUseCase(r repository.AppointmentRepository, c DoctorClient) *AppointmentUseCase {
	return &AppointmentUseCase{repo: r, doctorClient: c}
}

func (u *AppointmentUseCase) Create(ctx context.Context, title, desc, doctorID string) (*model.Appointment, error) {
	exists, err := u.doctorClient.CheckDoctorExists(ctx, doctorID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("doctor not found: cannot create appointment")
	}

	app := &model.Appointment{
		ID:          uuid.New().String(),
		Title:       title,
		Description: desc,
		DoctorID:    doctorID,
		Status:      model.StatusNew,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.repo.Create(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (u *AppointmentUseCase) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *AppointmentUseCase) GetAll(ctx context.Context) ([]*model.Appointment, error) {
	return u.repo.ListAll(ctx)
}

func (u *AppointmentUseCase) UpdateStatus(ctx context.Context, id string, newStatus model.Status) (*model.Appointment, error) {
	app, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if app.Status == model.StatusDone && newStatus == model.StatusNew {
		return nil, errors.New("cannot revert status from done to new")
	}

	app.Status = newStatus
	app.UpdatedAt = time.Now()

	if err := u.repo.Update(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}
