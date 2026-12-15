package bankService

import (
	"context"
	"github.com/redyc123/casino_edu/internal/models"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
)

type Storage interface {
	Apply(context.Context, models.Event) (models.Event, error)
	Balance(context.Context, string) (int64, error)
	Transactions(context.Context, string, string) ([]*pb.Operation, error)
}
type BankService struct{ Storage }

func NewBankService(s Storage) *BankService { return &BankService{s} }
func (b *BankService) Execute(ctx context.Context, e models.Event) (models.Event, error) {
	if e.ID != e.Round+"-"+e.Kind || e.User == "" || e.Round == "" || e.Amount <= 0 || e.Status != "" || e.Reason != "" || (e.Kind != "CREDIT" && e.Kind != "DEBIT" && e.Kind != "REFUND") {
		e.Status = "REJECTED"
		e.Reason = "invalid command"
		return e, nil
	}
	return b.Apply(ctx, e)
}
