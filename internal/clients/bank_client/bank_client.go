package bank_client

import (
	"context"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"net/http"
	"time"
)

func New(ctx context.Context, addr, realm, secret string) (pb.BankServiceClient, error) {
	cfg := clientcredentials.Config{ClientID: "game-api", ClientSecret: secret, TokenURL: realm + "/protocol/openid-connect/token"}
	source := cfg.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 4 * time.Second}))
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		token, err := source.Token()
		if err != nil {
			return err
		}
		return invoke(metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token.AccessToken), method, req, reply, cc, opts...)
	}))
	if err != nil {
		return nil, err
	}
	return pb.NewBankServiceClient(conn), nil
}
