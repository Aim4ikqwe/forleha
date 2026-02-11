package grpcserver

import (
	"context"
	"notification/internal/notification/grpc/client"
	"notification/internal/notification/models"
	pb "notification/pkg/gen/notification"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	notificationService NotificationSender
	notificationGetter  NotificationGetter
	pb.UnimplementedNotificationServiceServer
	authClient *client.AuthClient
}

type NotificationSender interface {
	SendWelcomeEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error
}

type NotificationGetter interface {
	GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (*models.Notification, error)
	GetNotificationHistory(ctx context.Context, userID uuid.UUID, limit int32, offset int32) (notifications []models.Notification, totalCount int32, err error)
}

func NewServer(notificationService NotificationSender, notificationGetter NotificationGetter, authClient *client.AuthClient) *Server {
	return &Server{
		notificationService: notificationService,
		notificationGetter:  notificationGetter,
		authClient:          authClient,
	}
}

func (s *Server) RegisterServer(gRPCServer *grpc.Server) {
	pb.RegisterNotificationServiceServer(gRPCServer, s)
}

func (s *Server) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationResponse, error) {
	if s.authClient == nil {
		return &pb.SendNotificationResponse{
			Success:      false,
			ErrorMessage: "auth client is not initialized",
		}, nil
	}

	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &pb.SendNotificationResponse{
			Success:      false,
			ErrorMessage: "Неверный формат UUID",
		}, nil
	}
	email, fullName, err := s.authClient.GetUserInfo(ctx, uid)
	if err != nil {
		return &pb.SendNotificationResponse{
			Success:      false,
			ErrorMessage: err.Error(),
		}, nil
	}
	if err := s.notificationService.SendWelcomeEmail(ctx, uid, email, fullName); err != nil {
		return &pb.SendNotificationResponse{
			Success:      false,
			ErrorMessage: err.Error(),
		}, nil
	}
	return &pb.SendNotificationResponse{
		Success: true,
	}, nil
}

func (s *Server) GetNotificationHistory(ctx context.Context, req *pb.GetNotificationHistoryRequest) (*pb.GetNotificationHistoryResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &pb.GetNotificationHistoryResponse{
			ErrorMessage: "Неверный формат UUID",
		}, nil
	}
	notifications, totalCount, err := s.notificationGetter.GetNotificationHistory(ctx, uid, req.GetLimit(), req.GetOffset())
	if err != nil {
		return &pb.GetNotificationHistoryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	var pbNotifications []*pb.Notification
	for _, n := range notifications {
		pbNotifications = append(pbNotifications, mapNotificationToProto(n))
	}

	return &pb.GetNotificationHistoryResponse{
		TotalCount:    totalCount,
		Notifications: pbNotifications,
	}, nil
}

func (s *Server) GetNotificationStatus(ctx context.Context, req *pb.GetNotificationStatusRequest) (*pb.GetNotificationStatusResponse, error) {
	uid, err := uuid.Parse(req.GetNotificationId())
	if err != nil {
		return &pb.GetNotificationStatusResponse{
			ErrorMessage: "Неверный формат UUID",
		}, nil
	}
	notification, err := s.notificationGetter.GetNotificationStatus(ctx, uid)
	if err != nil {
		return &pb.GetNotificationStatusResponse{
			Found:        false,
			ErrorMessage: err.Error(),
		}, nil
	}

	if notification == nil {
		return &pb.GetNotificationStatusResponse{
			Found: false,
		}, nil
	}

	return &pb.GetNotificationStatusResponse{
		Found:        true,
		Notification: mapNotificationToProto(*notification),
	}, nil
}

func mapNotificationToProto(n models.Notification) *pb.Notification {
	return &pb.Notification{
		Id:        n.ID.String(),
		UserId:    n.UserID.String(),
		Type:      mapTypeToProto(n.Type),
		Subject:   n.Subject,
		Body:      n.Body,
		Status:    mapStatusToProto(n.Status),
		SentAt:    timestamppb.New(n.SentAt),
		CreatedAt: timestamppb.New(n.CreatedAt),
	}
}

func mapTypeToProto(t string) pb.NotificationType {
	switch t {
	case "email":
		return pb.NotificationType_NOTIFICATION_TYPE_EMAIL
	case "push":
		return pb.NotificationType_NOTIFICATION_TYPE_PUSH
	case "sms":
		return pb.NotificationType_NOTIFICATION_TYPE_SMS
	default:
		return pb.NotificationType_NOTIFICATION_TYPE_UNSPECIFIED
	}
}

func mapStatusToProto(s string) pb.NotificationStatus {
	switch s {
	case "pending":
		return pb.NotificationStatus_NOTIFICATION_STATUS_PENDING
	case "processing":
		return pb.NotificationStatus_NOTIFICATION_STATUS_PROCESSING
	case "sent":
		return pb.NotificationStatus_NOTIFICATION_STATUS_SENT
	case "failed":
		return pb.NotificationStatus_NOTIFICATION_STATUS_FAILED
	case "delivered":
		return pb.NotificationStatus_NOTIFICATION_STATUS_DELIVERED
	default:
		return pb.NotificationStatus_NOTIFICATION_STATUS_UNSPECIFIED
	}
}
