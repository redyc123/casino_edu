package main

import (
	"context"
	"github.com/redyc123/casino_edu/config"
	"github.com/redyc123/casino_edu/internal/bootstrap"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := bootstrap.Game(ctx, config.Load()); err != nil {
		log.Fatal(err)
	}
}
