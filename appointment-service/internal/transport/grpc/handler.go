package grpc

import (
	"context"

	"github.com/1mmka/ap2/appointment-service/internal/model"
	appointmentpb "github.com/1mmka/ap2/appointment-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AppointmentUseCase interface {
	Create(ctx context.Context, title, desc, doctorID string) (*model.Appointment, error)
	GetByID(ctx context.Context, id string) (*model.Appointment, error)
	GetAll(ctx context.Context) ([]*model.Appointment, error)
	UpdateStatus(ctx context.Context, id string, newStatus model.Status) (*model.Appointment, error)
}

type AppointmentHandler struct {
	appointmentpb.UnimplementedAppointmentServiceServer
	usecase AppointmentUseCase
}

func NewAppointmentHandler(uc AppointmentUseCase) *AppointmentHandler {
	return &AppointmentHandler{usecase: uc}
}

func (h *AppointmentHandler) CreateAppointment(ctx context.Context, req *appointmentpb.CreateAppointmentRequest) (*appointmentpb.AppointmentResponse, error) {
	app, err := h.usecase.Create(ctx, req.GetTitle(), req.GetDescription(), req.GetDoctorId())
	if err != nil {
		if err.Error() == "doctor not found: cannot create appointment" {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return h.mapToResponse(app), nil
}

func (h *AppointmentHandler) GetAppointment(ctx context.Context, req *appointmentpb.GetAppointmentRequest) (*appointmentpb.AppointmentResponse, error) {
	app, err := h.usecase.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "appointment not found")
	}

	return h.mapToResponse(app), nil
}

func (h *AppointmentHandler) ListAppointments(ctx context.Context, req *appointmentpb.ListAppointmentsRequest) (*appointmentpb.ListAppointmentsResponse, error) {
	apps, err := h.usecase.GetAll(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list appointments")
	}

	var pbApps []*appointmentpb.AppointmentResponse
	for _, a := range apps {
		pbApps = append(pbApps, h.mapToResponse(a))
	}

	return &appointmentpb.ListAppointmentsResponse{Appointments: pbApps}, nil
}

func (h *AppointmentHandler) UpdateAppointmentStatus(ctx context.Context, req *appointmentpb.UpdateStatusRequest) (*appointmentpb.AppointmentResponse, error) {
	newStatus := model.Status(req.GetStatus())

	app, err := h.usecase.UpdateStatus(ctx, req.GetId(), newStatus)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return h.mapToResponse(app), nil
}

func (h *AppointmentHandler) mapToResponse(a *model.Appointment) *appointmentpb.AppointmentResponse {
	return &appointmentpb.AppointmentResponse{
		Id:          a.ID,
		Title:       a.Title,
		Description: a.Description,
		DoctorId:    a.DoctorID,
		Status:      string(a.Status),
		CreatedAt:   a.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   a.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
