package grpc_client

import (
	"context"
	"fmt"
	"gitlab.com/amankhys/shop2/common/grpc/dto"
	prodpb "gitlab.com/amankhys/shop2/common/grpc/infrastructure/grpc/genproto/product"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
)

type ProductClient struct {
	gc prodpb.ProductServiceClient
}

func NewProductClient(productAddr string) *ProductClient {
	productConn, err := grpc.Dial(productAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to user service: %v", err)
	}
	return &ProductClient{
		gc: prodpb.NewProductServiceClient(productConn),
	}
}

// product service wrapper
func (c *ProductClient) GetProductByID(ctx context.Context, productID int64) (dto.Product, error) {
	req := &prodpb.GetProductByIDRequest{Id: productID}
	res, err := c.gc.GetProductByID(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.DeadlineExceeded:
				return dto.Product{}, dto.InternalDBError
			case codes.InvalidArgument:
				return dto.Product{}, dto.ErrInvalidProductID
			case codes.NotFound:
				return dto.Product{}, dto.ErrInvalidProductID
			case codes.Unimplemented:
				log.Printf("Product service method not implemented. Check if product_service is running correctly.")
				return dto.Product{}, fmt.Errorf("product service unavailable: %v", err)
			case codes.Unavailable:
				log.Printf("Cannot connect to product service at the configured address")
				return dto.Product{}, fmt.Errorf("product service unavailable: %v", err)
			default:
				log.Printf("Unknown gRPC error code: %v, message: %s", st.Code(), st.Message())
				return dto.Product{}, fmt.Errorf("unknown GRPC error: %v", err)
			}
		}
		log.Print("get product client ivide aa pani kittiye")
		return dto.Product{}, fmt.Errorf("failed to fetch product by id")
	}
	return dto.Product{
		ID:    res.Id,
		Name:  res.Name,
		Price: float64(res.Price),
		Stock: res.Stock,
	}, nil
}
