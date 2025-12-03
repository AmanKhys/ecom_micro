package grpc_client

import (
	"context"
	"fmt"
	"gitlab.com/amankhys/shop2/common/grpc/dto"
	userpb "gitlab.com/amankhys/shop2/common/grpc/infrastructure/grpc/genproto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
)

type UserClient struct {
	gc userpb.UserServiceClient
}

func NewUserClient(userAddr string) *UserClient {
	userConn, err := grpc.Dial(userAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to user service: %v", err)
	}
	return &UserClient{
		gc: userpb.NewUserServiceClient(userConn),
	}
}

// user service wrapper
func (c *UserClient) GetUserByID(ctx context.Context, userID int64) (*dto.User, error) {
	req := &userpb.GetUserByIDRequest{Id: userID}
	res, err := c.gc.GetUserByID(ctx, req)
	log.Println("response kitt from user client")
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.DeadlineExceeded:
				return nil, dto.InternalDBError
			case codes.InvalidArgument:
				return nil, dto.ErrInvalidUserID
			case codes.NotFound:
				return nil, dto.ErrInvalidUserID
			case codes.Unimplemented:
				// This means the service/method doesn't exist on the server
				log.Printf("User service method not implemented. Check if user_service is running correctly.")
				return nil, fmt.Errorf("user service unavailable: %v", err)
			case codes.Unavailable:
				log.Printf("Cannot connect to user service at the configured address")
				return nil, fmt.Errorf("user service unavailable: %v", err)
			default:
				log.Printf("Unknown gRPC error code: %v, message: %s", st.Code(), st.Message())
				return nil, fmt.Errorf("unknown GRPC error: %v", err)
			}
		}
		// Only hit this if it's *not* a gRPC error
		log.Print("get user client ivide aa pani kittiye (non-gRPC error)")
		return nil, fmt.Errorf("failed to fetch user by id: %v", err)
	}
	return &dto.User{
		ID:    res.Id,
		Email: res.Email,
		Role:  res.Role,
	}, nil
}
