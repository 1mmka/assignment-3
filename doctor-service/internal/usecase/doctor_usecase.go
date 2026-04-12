package usecase

import (
	"context"

	"github.com/1mmka/ap2/doctor-service/internal/model"
)

type DoctorRepository interface {
	Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error)
	GetByID(ctx context.Context, id string) (*model.Doctor, error)
	ListAll(ctx context.Context) ([]*model.Doctor, error)
}

type DoctorUsecase interface {
	Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error)
	GetByID(ctx context.Context, id string) (*model.Doctor, error)
	ListAll(ctx context.Context) ([]*model.Doctor, error)
}

type doctorUsecase struct {
	repo DoctorRepository
}

func NewDoctorUsecase(r DoctorRepository) DoctorUsecase {
	return &doctorUsecase{repo: r}
}

func (u *doctorUsecase) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *doctorUsecase) Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error) {
	return u.repo.Create(ctx, d)
}

func (u *doctorUsecase) ListAll(ctx context.Context) ([]*model.Doctor, error) {
	return u.repo.ListAll(ctx)
}
