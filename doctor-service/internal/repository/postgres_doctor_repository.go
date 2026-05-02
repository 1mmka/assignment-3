package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/1mmka/ap2/doctor-service/internal/model"
	_ "github.com/lib/pq"
)

type PostgresDoctorRepository struct {
	db *sql.DB
}

func NewPostgresDoctorRepository(db *sql.DB) *PostgresDoctorRepository {
	return &PostgresDoctorRepository{db: db}
}

func (r *PostgresDoctorRepository) Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error) {
	query := `
		INSERT INTO doctors (id, full_name, specialization, email)
		VALUES ($1, $2, $3, $4)
		RETURNING id, full_name, specialization, email
	`
	row := r.db.QueryRowContext(ctx, query, d.ID, d.FullName, d.Specialization, d.Email)

	result := &model.Doctor{}
	err := row.Scan(&result.ID, &result.FullName, &result.Specialization, &result.Email)
	if err != nil {
		if err.Error() == `pq: duplicate key value violates unique constraint "doctors_email_key"` {
			return nil, errors.New("email already exists")
		}
		return nil, err
	}
	return result, nil
}

func (r *PostgresDoctorRepository) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	query := `SELECT id, full_name, specialization, email FROM doctors WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	d := &model.Doctor{}
	err := row.Scan(&d.ID, &d.FullName, &d.Specialization, &d.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("doctor not found")
		}
		return nil, err
	}
	return d, nil
}

func (r *PostgresDoctorRepository) ListAll(ctx context.Context) ([]*model.Doctor, error) {
	query := `SELECT id, full_name, specialization, email FROM doctors`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Doctor
	for rows.Next() {
		d := &model.Doctor{}
		if err := rows.Scan(&d.ID, &d.FullName, &d.Specialization, &d.Email); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, nil
}
