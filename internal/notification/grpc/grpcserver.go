package grpcServer

import (
	"context"
	pb "forleha/pkg/gen/notification"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type Server struct {
	notificationService NotificationService
	pb.UnimplementedNotificationServiceServer

}
type NotificationService interface {
	SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error
}
func NewServer( notificationService NotificationService) *Server{
	return &Server{notificationService: notificationService}
}
func (s *Server) RegisterServer (gRPCServer *grpc.Server){
	pb.RegisterNotificationServiceServer(gRPCServer, s)
}
func (s *Server) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationResponse, error){
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &pb.SendNotificationResponse{
			Success: false,
			ErrorMessage: "Неверный формат UUID",
		}, nil
	}
	if err := s.notificationService.SendWelcomeEmail(ctx, uid, req.GetEmail(), req.GetFullName()); err != nil {
		return &pb.SendNotificationResponse{
			Success: false,
			ErrorMessage: err.Error(),
		}, nil
	}
	return &pb.SendNotificationResponse{
		Success: true,
	}, nil
}