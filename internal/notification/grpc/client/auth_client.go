package client

import (
	"context"
	pb "forleha/pkg/gen/auth"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)
type AuthClient struct{
	client pb.AuthServiceClient

}
func NewAuthClient(authServiceAddr string) (*AuthClient, error) {
	conn, err := grpc.NewClient(authServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AuthClient{
		client: pb.NewAuthServiceClient(conn),
	}, nil
}
func (c *AuthClient) GetUserInfo(ctx context.Context, userId uuid.UUID )(email string, fullName string, err error) {
	ctx, cancel := context.WithTimeout(ctx,5* time.Second)
	defer cancel()
	resp, err := c.client.GetUserInfo(ctx, &pb.GetUserInfoRequest{UserId: userId.String()})
	if err != nil {
		return "", "", err
	}
	return resp.User.GetEmail(), resp.User.GetFullName(), nil
}
