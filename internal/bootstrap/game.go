package bootstrap

import (
	"context"
	"github.com/redyc123/casino_edu/config"
	api "github.com/redyc123/casino_edu/internal/api/game_service_api"
	"github.com/redyc123/casino_edu/internal/clients/bank_client"
	"github.com/redyc123/casino_edu/internal/consumer"
	"github.com/redyc123/casino_edu/internal/lib/auth"
	"github.com/redyc123/casino_edu/internal/producer"
	"github.com/redyc123/casino_edu/internal/services/gameService"
	"github.com/redyc123/casino_edu/internal/storage/pgstorage"
	"github.com/redyc123/casino_edu/internal/storage/redisstorage"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

func Game(ctx context.Context, c config.Config) error {
	db, err := pgstorage.New(ctx, c.DB, "game")
	if err != nil {
		return err
	}
	defer db.Close()
	cache := redisstorage.New(c.Redis)
	service := gameService.NewGameService(db, cache)
	client, err := bank_client.New(ctx, c.Bank, c.Realm, c.Secret)
	if err != nil {
		return err
	}
	writer := producer.New(c.Kafka, producer.Commands, "game")
	defer writer.Close()
	go dispatch(ctx, service, writer)
	go consumer.Consume(ctx, c.Kafka, producer.Results, "game", service.Handle)
	handler := api.API{Service: service, Bank: client, Cache: cache, Auth: auth.New(ctx, c.Issuer, c.Realm, "game-api")}
	mux := http.NewServeMux()
	mux.Handle("/api/", handler.Routes())
	target, _ := url.Parse(c.Realm)
	target.Path = ""
	proxy := &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		p.SetXForwarded()
		p.Out.Header.Set("X-Forwarded-Port", "8443")
	}}
	mux.Handle("/realms/Casino/", proxy)
	mux.Handle("/resources/", proxy)
	mux.Handle("/", http.FileServer(http.Dir("frontend")))
	server := http.Server{Addr: ":8443", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); server.Shutdown(context.Background()) }()
	return server.ListenAndServeTLS("cert.pem", "key.pem")
}
func dispatch(ctx context.Context, g *gameService.GameService, p *producer.Producer) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			rows, err := g.Pending(ctx)
			if err != nil {
				log.Print(err)
				continue
			}
			for _, r := range rows {
				if err = p.Produce(ctx, r.Command()); err != nil {
					log.Print(err)
					break
				}
			}
		}
	}
}
