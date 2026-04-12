package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/1mmka/ap2/appointment-service/internal/model"
)

type AppointmentRepository interface {
	Create(ctx context.Context, app *model.Appointment) error
	GetByID(ctx context.Context, id string) (*model.Appointment, error)
	Update(ctx context.Context, app *model.Appointment) error
	ListAll(ctx context.Context) ([]*model.Appointment, error)
}

type MemoryAppointmentRepository struct {
	mu           sync.RWMutex
	appointments map[string]*model.Appointment
}

func NewMemoryAppointmentRepository() *MemoryAppointmentRepository {
	return &MemoryAppointmentRepository{
		appointments: make(map[string]*model.Appointment),
	}
}

func (r *MemoryAppointmentRepository) Create(ctx context.Context, app *model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[app.ID] = app
	return nil
}

func (r *MemoryAppointmentRepository) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	app, ok := r.appointments[id]
	if !ok {
		return nil, errors.New("appointment not found")
	}
	return app, nil
}

func (r *MemoryAppointmentRepository) Update(ctx context.Context, app *model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[app.ID] = app
	return nil
}

func (r *MemoryAppointmentRepository) ListAll(ctx context.Context) ([]*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*model.Appointment, 0, len(r.appointments))
	for _, app := range r.appointments {
		list = append(list, app)
	}
	return list, nil
}
