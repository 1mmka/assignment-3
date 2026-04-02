package repository

import (
	"appointment-service/internal/model"
	"errors"
	"sync"
)

type AppointmentRepository interface {
	Create(app model.Appointment) error
	GetByID(id string) (model.Appointment, error)
	Update(app model.Appointment) error
	ListAll() []model.Appointment
}

type MemoryAppointmentRepository struct {
	mu           sync.RWMutex
	appointments map[string]model.Appointment
}

func NewMemoryAppointmentRepository() *MemoryAppointmentRepository {
	return &MemoryAppointmentRepository{
		appointments: make(map[string]model.Appointment),
	}
}

func (r *MemoryAppointmentRepository) Create(app model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[app.ID] = app
	return nil
}

func (r *MemoryAppointmentRepository) GetByID(id string) (model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	app, ok := r.appointments[id]
	if !ok {
		return model.Appointment{}, errors.New("appointment not found")
	}
	return app, nil
}

func (r *MemoryAppointmentRepository) Update(app model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[app.ID] = app
	return nil
}

func (r *MemoryAppointmentRepository) ListAll() []model.Appointment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]model.Appointment, 0, len(r.appointments))
	for _, app := range r.appointments {
		list = append(list, app)
	}
	return list
}
