package grpcserver

import (
	"context"
	"forleha/internal/auth/models"
	pb "forleha/pkg/gen/auth"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)
type Server struct {
	pb.UnimplementedAuthServiceServer
	authService AuthService
}
type AuthService interface {
	Register(ctx context.Context, email string, password string, fullName string) error
	Login(ctx context.Context, email string, password string) (string, string, error)
	Logout(ctx context.Context, refreshToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)
	ValidateToken(ctx context.Context, token string) (*models.User,time.Time, error)
	GetUserInfoById(ctx context.Context, userId uuid.UUID) (*models.User, error)
}
func NewServer(authService AuthService) *Server {
	return &Server{
		authService: authService,
	}
}
func (s *Server) RegisterServer(gRPCServer *grpc.Server) {
	pb.RegisterAuthServiceServer(gRPCServer, s)	
}
func (s *Server) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	user, expiresAt, err := s.authService.ValidateToken(ctx, req.AccessToken)
	if err != nil {
		return &pb.ValidateTokenResponse{
			Valid: false,
			ErrorMessage: err.Error(), // Можно отдавать просто базовую ошибку "токен невалиден", чтобы не дать злоумышленнику понять, что конкретно пошло не так
		}, nil
	}
	return &pb.ValidateTokenResponse{
		Valid: true,
		UserId: user.Id.String(),
		ExpiresAt: timestamppb.New(expiresAt),
		Email: user.Email,
	}, nil
}
func (s *Server) GetUserInfo(ctx context.Context, req *pb.GetUserInfoRequest)(*pb.GetUserInfoResponse, error){
	if req.UserId != "" {
		uid, err := uuid.Parse(req.UserId)
		if err != nil {
			return &pb.GetUserInfoResponse{
				Found: false,
				ErrorMessage: "Неверный формат UUID",
			}, nil
		}
		user, err := s.authService.GetUserInfoById(ctx, uid)
		if err != nil {
			return &pb.GetUserInfoResponse{
				Found: false,
				ErrorMessage: err.Error(),
			}, nil
		} 
		if user == nil {
			return &pb.GetUserInfoResponse{
				Found: false,
				ErrorMessage: "Пользователь не найден",
			}, nil
		}
		return &pb.GetUserInfoResponse{
			Found: true,
			User : &pb.User{
				Id: user.Id.String(),
				Email: user.Email,
				FullName: user.FullName,
				CreatedAt: timestamppb.New(user.CreatedAt),
				UpdatedAt: timestamppb.New(user.UpdatedAt),
			},
		}, nil	
	}
	if req.AccessToken != "" {
		user, _, err := s.authService.ValidateToken(ctx, req.AccessToken)
		if err != nil {
			return &pb.GetUserInfoResponse{
				Found: false,
				ErrorMessage: err.Error(),
			}, nil
		} 
		if user == nil {
			return &pb.GetUserInfoResponse{
				Found: false,
				ErrorMessage: "Пользователь не найден",
			}, nil
		}
		return &pb.GetUserInfoResponse{
			Found: true,
			User : &pb.User{
				Id: user.Id.String(),
				Email: user.Email,
				FullName: user.FullName,
				CreatedAt: timestamppb.New(user.CreatedAt),
				UpdatedAt: timestamppb.New(user.UpdatedAt),
			},
		}, nil	
	}
	return &pb.GetUserInfoResponse{
		Found: false,
		ErrorMessage: "Пользователь не найден",
	}, nil
}
