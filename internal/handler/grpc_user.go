package handler

import (
	"context"
	"fmt"

	"github.com/arjun/go-gRPC/pb"
	"github.com/rs/zerolog"
)

// UserGRPCServer is the concrete gRPC server implementation.
type UserGRPCServer struct {
	pb.UnimplementedUserServiceServer
	log zerolog.Logger

	// In a real service, inject a repository here:
	// repo user.Repository
}

func NewUserGRPCServer(log zerolog.Logger) *UserGRPCServer {
	return &UserGRPCServer{log: log}
}

func (s *UserGRPCServer) GetUser(_ context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	s.log.Info().Str("user_id", req.Id).Msg("gRPC GetUser")

	// TODO: replace with real DB lookup
	return &pb.GetUserResponse{
		User: &pb.User{
			Id:    req.Id,
			Name:  "Arjun",
			Email: "arjun@example.com",
			Role:  "admin",
		},
	}, nil
}

func (s *UserGRPCServer) CreateUser(_ context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	s.log.Info().Str("email", req.Email).Msg("gRPC CreateUser")

	user := &pb.User{
		Id:    fmt.Sprintf("usr_%d", 42), // replace with uuid / DB-generated ID
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	}
	return &pb.CreateUserResponse{User: user}, nil
}

func (s *UserGRPCServer) ListUsers(_ context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	s.log.Info().Int32("page", req.Page).Msg("gRPC ListUsers")

	// TODO: replace with real paginated DB query
	users := []*pb.User{
		{Id: "usr_1", Name: "Alice", Email: "alice@example.com", Role: "admin"},
		{Id: "usr_2", Name: "Bob", Email: "bob@example.com", Role: "editor"},
	}
	return &pb.ListUsersResponse{Users: users, Total: int32(len(users))}, nil
}
