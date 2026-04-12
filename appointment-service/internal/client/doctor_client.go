package client

import (
	"context"
	"time"

	doctorpb "github.com/1mmka/ap2-assignment-2/doctor-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DoctorClient struct {
	client doctorpb.DoctorServiceClient
}

func NewDoctorClient(conn *grpc.ClientConn) *DoctorClient {
	return &DoctorClient{
		client: doctorpb.NewDoctorServiceClient(conn),
	}
}

func (c *DoctorClient) CheckDoctorExists(ctx context.Context, doctorID string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	_, err := c.client.GetDoctor(ctx, &doctorpb.GetDoctorRequest{Id: doctorID})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return false, nil
		}
		return false, status.Error(codes.Unavailable, "doctor service unavailable")
	}

	return true, nil
}
