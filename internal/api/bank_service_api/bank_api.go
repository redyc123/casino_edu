package bank_service_api

import (
	"context"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"github.com/redyc123/casino_edu/internal/services/bankService"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type API struct {
	pb.UnimplementedBankServiceServer
	Service *bankService.BankService
}

func (a *API) GetBalance(ctx context.Context, q *pb.Account) (*pb.Balance, error) {
	n, err := a.Service.Balance(ctx, q.UserId)
	return &pb.Balance{Balance: n}, err
}
func (a *API) GetOperation(ctx context.Context, q *pb.OperationRequest) (*pb.Operation, error) {
	if q.OperationId == "" {
		return nil, status.Error(codes.InvalidArgument, "operationId required")
	}
	list, err := a.Service.Transactions(ctx, q.UserId, q.OperationId)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, status.Error(codes.NotFound, "unknown operation")
	}
	return list[0], nil
}
func (a *API) ListTransactions(ctx context.Context, q *pb.Account) (*pb.Transactions, error) {
	list, err := a.Service.Transactions(ctx, q.UserId, "")
	return &pb.Transactions{Items: list}, err
}
