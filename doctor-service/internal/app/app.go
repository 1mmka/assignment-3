package app

import (
	"fmt"
	"log"
	"net"

	"github.com/1mmka/ap2/doctor-service/internal/repository"
	doctorgrpc "github.com/1mmka/ap2/doctor-service/internal/transport/grpc"
	"github.com/1mmka/ap2/doctor-service/internal/usecase"
	"github.com/1mmka/ap2/doctor-service/proto"
	"google.golang.org/grpc"
)

type App struct {
	grpcServer *grpc.Server
}

func NewApp() *App {
	repo := repository.NewMemoryDoctorRepository()
	uc := usecase.NewDoctorUsecase(repo)

	server := grpc.NewServer()
	h := doctorgrpc.NewDoctorHandler(uc)

	doctorpb.RegisterDoctorServiceServer(server, h)

	return &App{grpcServer: server}
}

func (a *App) Run(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	log.Printf("gRPC doctor service is running on port %s", port)
	return a.grpcServer.Serve(lis)
}
