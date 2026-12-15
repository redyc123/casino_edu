package bank_service_api

import (
	"context"
	"errors"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"github.com/redyc123/casino_edu/internal/services/bankService"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

type store struct{ bankService.Storage }

func (store) Balance(_ context.Context, u string) (int64, error) {
	if u == "a" {
		return 42, nil
	}
	return 0, nil
}
func (store) Transactions(_ context.Context, u, id string) ([]*pb.Operation, error) {
	if u == "down" {
		return nil, errors.New("unavailable")
	}
	if u != "a" || id != "" && id != "one" {
		return nil, nil
	}
	return []*pb.Operation{{OperationId: "one"}}, nil
}
func TestBankAPI(t *testing.T) {
	a := API{Service: bankService.NewBankService(store{})}
	ctx := t.Context()
	account := &pb.Account{UserId: "a"}
	balance, err := a.GetBalance(ctx, account)
	if err != nil || balance.Balance != 42 {
		t.Fatal(balance, err)
	}
	list, err := a.ListTransactions(ctx, account)
	if err != nil || len(list.Items) != 1 || list.Items[0].OperationId != "one" {
		t.Fatal(list, err)
	}
	for _, tc := range []struct {
		user, id string
		code     codes.Code
	}{
		{"a", "one", codes.OK}, {"a", "", codes.InvalidArgument}, {"b", "one", codes.NotFound}, {"a", "missing", codes.NotFound}, {"down", "one", codes.Unknown},
	} {
		op, err := a.GetOperation(ctx, &pb.OperationRequest{UserId: tc.user, OperationId: tc.id})
		if status.Code(err) != tc.code || err == nil && op.OperationId != tc.id {
			t.Fatal(tc, op, err)
		}
	}
}
