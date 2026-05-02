package usecase

import (
	"context"

	"github.com/1mmka/ap2/doctor-service/internal/model"
	"github.com/google/uuid"
)

type DoctorRepository interface {
	Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error)
	GetByID(ctx context.Context, id string) (*model.Doctor, error)
	ListAll(ctx context.Context) ([]*model.Doctor, error)
}

type EventPublisher interface {
	PublishDoctorCreated(id, fullName, specialization, email string)
}

type DoctorUsecase interface {
	Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error)
	GetByID(ctx context.Context, id string) (*model.Doctor, error)
	ListAll(ctx context.Context) ([]*model.Doctor, error)
}

type doctorUsecase struct {
	repo      DoctorRepository
	publisher EventPublisher
}

func NewDoctorUsecase(r DoctorRepository, p EventPublisher) DoctorUsecase {
	return &doctorUsecase{repo: r, publisher: p}
}

func (u *doctorUsecase) Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error) {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}

	created, err := u.repo.Create(ctx, d)
	if err != nil {
		return nil, err
	}

	u.publisher.PublishDoctorCreated(created.ID, created.FullName, created.Specialization, created.Email)

	return created, nil
}

func (u *doctorUsecase) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *doctorUsecase) ListAll(ctx context.Context) ([]*model.Doctor, error) {
	return u.repo.ListAll(ctx)
}
