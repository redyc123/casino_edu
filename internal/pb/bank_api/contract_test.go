package bank_api_test

import (
	"context"
	"net"
	"testing"
	"time"

	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
)

type testBank struct {
	pb.UnimplementedBankServiceServer
}

func (testBank) GetBalance(_ context.Context, a *pb.Account) (*pb.Balance, error) {
	if a.GetUserId() != "u" {
		return nil, status.Error(codes.NotFound, "unknown account")
	}
	return &pb.Balance{Balance: 1000}, nil
}
func (testBank) GetOperation(_ context.Context, q *pb.OperationRequest) (*pb.Operation, error) {
	if q.GetUserId() != "u" || q.GetOperationId() != "r-DEBIT" {
		return nil, status.Error(codes.NotFound, "unknown operation")
	}
	return &pb.Operation{OperationId: "r-DEBIT", RoundId: "r", Type: "DEBIT", Amount: 10, Status: "REJECTED", Reason: "insufficient funds", CreatedAt: "2026-01-01T00:00:00Z"}, nil
}
func (b testBank) ListTransactions(ctx context.Context, a *pb.Account) (*pb.Transactions, error) {
	op, err := b.GetOperation(ctx, &pb.OperationRequest{UserId: a.GetUserId(), OperationId: "r-DEBIT"})
	if err != nil {
		return nil, err
	}
	return &pb.Transactions{Items: []*pb.Operation{op}}, nil
}

func TestBankWireContract(t *testing.T) {
	for _, intercept := range []bool{false, true} {
		name := "direct"
		var opts []grpc.ServerOption
		if intercept {
			name = "intercepted"
			opts = append(opts, grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
				if info.FullMethod != pb.BankService_GetBalance_FullMethodName && info.FullMethod != pb.BankService_GetOperation_FullMethodName && info.FullMethod != pb.BankService_ListTransactions_FullMethodName {
					return nil, status.Error(codes.PermissionDenied, "unknown method")
				}
				return next(ctx, req)
			}))
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			listener := bufconn.Listen(1 << 20)
			server := grpc.NewServer(opts...)
			pb.RegisterBankServiceServer(server, testBank{})
			go server.Serve(listener)
			defer server.Stop()
			conn, err := grpc.NewClient("passthrough:///bank", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			c := pb.NewBankServiceClient(conn)
			account := &pb.Account{UserId: "u"}
			balance, err := c.GetBalance(ctx, account)
			if err != nil || balance.GetBalance() != 1000 {
				t.Fatal(balance, err)
			}
			op, err := c.GetOperation(ctx, &pb.OperationRequest{UserId: "u", OperationId: "r-DEBIT"})
			if err != nil || op.GetOperationId() != "r-DEBIT" || op.GetRoundId() != "r" || op.GetType() != "DEBIT" || op.GetAmount() != 10 || op.GetStatus() != "REJECTED" || op.GetReason() != "insufficient funds" || op.GetCreatedAt() != "2026-01-01T00:00:00Z" {
				t.Fatal(op, err)
			}
			history, err := c.ListTransactions(ctx, account)
			if err != nil || len(history.GetItems()) != 1 || !proto.Equal(op, history.GetItems()[0]) {
				t.Fatal(history, err)
			}
			_, err = c.GetBalance(ctx, &pb.Account{})
			if status.Code(err) != codes.NotFound {
				t.Fatal(err)
			}
			_, err = c.GetOperation(ctx, &pb.OperationRequest{})
			if status.Code(err) != codes.NotFound {
				t.Fatal(err)
			}
			_, err = c.ListTransactions(ctx, &pb.Account{})
			if status.Code(err) != codes.NotFound {
				t.Fatal(err)
			}
		})
	}
}
