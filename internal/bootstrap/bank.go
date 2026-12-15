package bootstrap

import (
	"context"
	"github.com/redyc123/casino_edu/config"
	api "github.com/redyc123/casino_edu/internal/api/bank_service_api"
	"github.com/redyc123/casino_edu/internal/consumer"
	"github.com/redyc123/casino_edu/internal/lib/auth"
	"github.com/redyc123/casino_edu/internal/models"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"github.com/redyc123/casino_edu/internal/producer"
	"github.com/redyc123/casino_edu/internal/services/bankService"
	"github.com/redyc123/casino_edu/internal/storage/pgstorage"
	"google.golang.org/grpc"
	"net"
)

func Bank(ctx context.Context, c config.Config) error {
	db, err := pgstorage.New(ctx, c.DB, "bank")
	if err != nil {
		return err
	}
	defer db.Close()
	service := bankService.NewBankService(db)
	writer := producer.New(c.Kafka, producer.Results, "bank")
	defer writer.Close()
	go consumer.Consume(ctx, c.Kafka, producer.Commands, "bank", func(ctx context.Context, e models.Event) error {
		result, err := service.Execute(ctx, e)
		if err != nil {
			return err
		}
		return writer.Produce(ctx, result)
	})
	server := grpc.NewServer(grpc.UnaryInterceptor(auth.New(ctx, c.Issuer, c.Realm, "bank-api").Bank))
	pb.RegisterBankServiceServer(server, &api.API{Service: service})
	l, err := net.Listen("tcp", ":9000")
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); server.GracefulStop() }()
	return server.Serve(l)
}
