package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/1mmka/ap2/appointment-service/internal/model"
	_ "github.com/lib/pq"
)

type PostgresAppointmentRepository struct {
	db *sql.DB
}

func NewPostgresAppointmentRepository(db *sql.DB) *PostgresAppointmentRepository {
	return &PostgresAppointmentRepository{db: db}
}

func (r *PostgresAppointmentRepository) Create(ctx context.Context, app *model.Appointment) error {
	query := `
		INSERT INTO appointments (id, title, description, doctor_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		app.ID, app.Title, app.Description,
		app.DoctorID, string(app.Status),
		app.CreatedAt, app.UpdatedAt,
	)
	return err
}

func (r *PostgresAppointmentRepository) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	query := `
		SELECT id, title, description, doctor_id, status, created_at, updated_at
		FROM appointments WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	app := &model.Appointment{}
	var status string
	var createdAt, updatedAt time.Time

	err := row.Scan(&app.ID, &app.Title, &app.Description,
		&app.DoctorID, &status, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("appointment not found")
		}
		return nil, err
	}

	app.Status = model.Status(status)
	app.CreatedAt = createdAt
	app.UpdatedAt = updatedAt
	return app, nil
}

func (r *PostgresAppointmentRepository) Update(ctx context.Context, app *model.Appointment) error {
	query := `
		UPDATE appointments
		SET status = $1, updated_at = $2
		WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, query, string(app.Status), app.UpdatedAt, app.ID)
	return err
}

func (r *PostgresAppointmentRepository) ListAll(ctx context.Context) ([]*model.Appointment, error) {
	query := `
		SELECT id, title, description, doctor_id, status, created_at, updated_at
		FROM appointments
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Appointment
	for rows.Next() {
		app := &model.Appointment{}
		var status string
		var createdAt, updatedAt time.Time

		if err := rows.Scan(&app.ID, &app.Title, &app.Description,
			&app.DoctorID, &status, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		app.Status = model.Status(status)
		app.CreatedAt = createdAt
		app.UpdatedAt = updatedAt
		list = append(list, app)
	}
	return list, nil
}
