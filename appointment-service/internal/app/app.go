package app

import (
	"log"
	"net"

	"github.com/1mmka/ap2/appointment-service/internal/client"
	"github.com/1mmka/ap2/appointment-service/internal/repository"
	appgrpc "github.com/1mmka/ap2/appointment-service/internal/transport/grpc"
	"github.com/1mmka/ap2/appointment-service/internal/usecase"
	appointmentpb "github.com/1mmka/ap2/appointment-service/proto"
	"google.golang.org/grpc"
)

type App struct {
	grpcServer *grpc.Server
}

func NewApp(conn *grpc.ClientConn) *App {
	docClient := client.NewDoctorClient(conn)

	repo := repository.NewMemoryAppointmentRepository()
	uc := usecase.NewAppointmentUseCase(repo, docClient)
	handler := appgrpc.NewAppointmentHandler(uc)
	
	server := grpc.NewServer()
	appointmentpb.RegisterAppointmentServiceServer(server, handler)

	return &App{
		grpcServer: server,
	}
}

func (a *App) Run(port string) error {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		return err
	}
	log.Printf("Appointment Service is running on gRPC port %s", port)
	return a.grpcServer.Serve(lis)
}
