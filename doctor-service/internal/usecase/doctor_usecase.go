package usecase

import (
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"errors"

	"github.com/google/uuid"
)

type DoctorUseCase struct {
	repo repository.DoctorRepository
}

func NewDoctorUseCase(repo repository.DoctorRepository) *DoctorUseCase {
	return &DoctorUseCase{repo: repo}
}

func (u *DoctorUseCase) CreateDoctor(fullName, specialization, email string) (model.Doctor, error) {
	if fullName == "" || email == "" {
		return model.Doctor{}, errors.New("full_name and email are required")
	}

	_, err := u.repo.GetByEmail(email)
	if err == nil {
		return model.Doctor{}, errors.New("doctor with this email already exists")
	}

	newDoctor := model.Doctor{
		ID:             uuid.New().String(),
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}

	err = u.repo.Create(newDoctor)
	if err != nil {
		return model.Doctor{}, err
	}

	return newDoctor, nil
}

func (u *DoctorUseCase) GetDoctor(id string) (model.Doctor, error) {
	return u.repo.GetByID(id)
}

func (u *DoctorUseCase) GetAllDoctors() []model.Doctor {
	return u.repo.ListAll()
}
