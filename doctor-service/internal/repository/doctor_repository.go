package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/1mmka/ap2/doctor-service/internal/model"
	"github.com/google/uuid"
)

type DoctorRepository interface {
	Create(doc model.Doctor) error
	GetByID(id string) (model.Doctor, error)
	GetByEmail(email string) (model.Doctor, error)
	ListAll() []model.Doctor
}

type MemoryDoctorRepository struct {
	mu      sync.RWMutex
	doctors map[string]*model.Doctor
}

func NewMemoryDoctorRepository() *MemoryDoctorRepository {
	return &MemoryDoctorRepository{
		doctors: make(map[string]*model.Doctor),
	}
}

func (r *MemoryDoctorRepository) Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, doc := range r.doctors {
		if doc.Email == d.Email {
			return nil, errors.New("email already exists")
		}
	}

	if d.ID == "" {
		d.ID = uuid.New().String()
	}

	r.doctors[d.ID] = d
	return d, nil
}

func (r *MemoryDoctorRepository) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	d, ok := r.doctors[id]
	if !ok {
		return nil, errors.New("doctor not found")
	}
	return d, nil
}

func (r *MemoryDoctorRepository) GetByEmail(ctx context.Context, email string) (*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, d := range r.doctors {
		if d.Email == email {
			return d, nil
		}
	}
	return nil, errors.New("doctor not found")
}

func (r *MemoryDoctorRepository) ListAll(ctx context.Context) ([]*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*model.Doctor, 0, len(r.doctors))
	for _, d := range r.doctors {
		list = append(list, d)
	}
	return list, nil
}
