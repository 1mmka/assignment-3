package repository

import (
	"doctor-service/internal/model"
	"errors"
	"sync"
)

type DoctorRepository interface {
	Create(doc model.Doctor) error
	GetByID(id string) (model.Doctor, error)
	GetByEmail(email string) (model.Doctor, error)
	ListAll() []model.Doctor
}

type MemoryDoctorRepository struct {
	mu      sync.RWMutex
	doctors map[string]model.Doctor
}

func NewMemoryDoctorRepository() *MemoryDoctorRepository {
	return &MemoryDoctorRepository{
		doctors: make(map[string]model.Doctor),
	}
}

func (r *MemoryDoctorRepository) Create(doc model.Doctor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.doctors[doc.ID] = doc
	return nil
}

func (r *MemoryDoctorRepository) GetByID(id string) (model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	doc, ok := r.doctors[id]
	if !ok {
		return model.Doctor{}, errors.New("doctor not found")
	}
	return doc, nil
}

func (r *MemoryDoctorRepository) GetByEmail(email string) (model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, d := range r.doctors {
		if d.Email == email {
			return d, nil
		}
	}
	return model.Doctor{}, errors.New("doctor not found")
}

func (r *MemoryDoctorRepository) ListAll() []model.Doctor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]model.Doctor, 0, len(r.doctors))
	for _, d := range r.doctors {
		list = append(list, d)
	}
	return list
}
