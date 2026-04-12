package grpc

import (
	"context"

	"github.com/1mmka/ap2/doctor-service/internal/model"
	doctorpb "github.com/1mmka/ap2/doctor-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DoctorUsecase interface {
	Create(ctx context.Context, d *model.Doctor) (*model.Doctor, error)
	GetByID(ctx context.Context, id string) (*model.Doctor, error)
	ListAll(ctx context.Context) ([]*model.Doctor, error)
}

type DoctorHandler struct {
	doctorpb.UnimplementedDoctorServiceServer
	usecase DoctorUsecase
}

func NewDoctorHandler(uc DoctorUsecase) *DoctorHandler {
	return &DoctorHandler{usecase: uc}
}

func (h *DoctorHandler) CreateDoctor(ctx context.Context, req *doctorpb.CreateDoctorRequest) (*doctorpb.DoctorResponse, error) {
	if req.GetFullName() == "" || req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "full_name and email are required")
	}

	d := &model.Doctor{
		FullName:       req.GetFullName(),
		Specialization: req.GetSpecialization(),
		Email:          req.GetEmail(),
	}

	created, err := h.usecase.Create(ctx, d)
	if err != nil {
		if err.Error() == "email already exists" {
			return nil, status.Error(codes.AlreadyExists, "email already in use")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &doctorpb.DoctorResponse{
		Id:             created.ID,
		FullName:       created.FullName,
		Specialization: created.Specialization,
		Email:          created.Email,
	}, nil
}

func (h *DoctorHandler) GetDoctor(ctx context.Context, req *doctorpb.GetDoctorRequest) (*doctorpb.DoctorResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "ID is required")
	}

	doctor, err := h.usecase.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "doctor not found")
	}

	return &doctorpb.DoctorResponse{
		Id:             doctor.ID,
		FullName:       doctor.FullName,
		Specialization: doctor.Specialization,
		Email:          doctor.Email,
	}, nil
}

func (h *DoctorHandler) ListDoctors(ctx context.Context, req *doctorpb.ListDoctorsRequest) (*doctorpb.ListDoctorsResponse, error) {
	doctors, err := h.usecase.ListAll(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list doctors")
	}

	var pbDoctors []*doctorpb.DoctorResponse
	for _, d := range doctors {
		pbDoctors = append(pbDoctors, &doctorpb.DoctorResponse{
			Id:             d.ID,
			FullName:       d.FullName,
			Specialization: d.Specialization,
			Email:          d.Email,
		})
	}

	return &doctorpb.ListDoctorsResponse{Doctors: pbDoctors}, nil
}
