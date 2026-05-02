package app

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"

	"github.com/1mmka/ap2/doctor-service/internal/event"
	"github.com/1mmka/ap2/doctor-service/internal/repository"
	doctorgrpc "github.com/1mmka/ap2/doctor-service/internal/transport/grpc"
	"github.com/1mmka/ap2/doctor-service/internal/usecase"
	doctorpb "github.com/1mmka/ap2/doctor-service/proto"
	"google.golang.org/grpc"
)

type App struct {
	grpcServer *grpc.Server
}

func NewApp() *App {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	runMigrations(db)

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	var publisher event.EventPublisher
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Printf("WARNING: failed to connect to NATS: %v — events will not be published", err)
		publisher = &event.NoopPublisher{}
	} else {
		publisher = event.NewNatsPublisher(nc)
		log.Println("connected to NATS")
	}

	repo := repository.NewPostgresDoctorRepository(db)
	uc := usecase.NewDoctorUsecase(repo, publisher)

	server := grpc.NewServer()
	h := doctorgrpc.NewDoctorHandler(uc)
	doctorpb.RegisterDoctorServiceServer(server, h)

	return &App{grpcServer: server}
}

func runMigrations(db *sql.DB) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("failed to create migrate driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatalf("failed to create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("failed to run migrations: %v", err)
	}

	log.Println("migrations applied successfully")
}

func (a *App) Run(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	log.Printf("gRPC doctor service is running on port %s", port)
	return a.grpcServer.Serve(lis)
}
