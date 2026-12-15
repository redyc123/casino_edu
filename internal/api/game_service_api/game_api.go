package game_service_api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"

	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	game "github.com/redyc123/casino_edu/internal/services/gameService"

	"net/http"
	"time"
)

type Cache interface {
	Get(context.Context, string) []byte
	Set(context.Context, string, []byte, time.Duration)
}
type PlayerVerifier interface {
	Player(context.Context, string) (string, bool)
}

type API struct {
	Service *game.GameService
	Bank    pb.BankServiceClient
	Cache   Cache
	Auth    PlayerVerifier
}
type handler func(http.ResponseWriter, *http.Request, string)

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	for path, h := range map[string]handler{
		"POST /api/v1/rounds":              a.start,
		"GET /api/v1/rounds/{roundId}":     a.round,
		"GET /api/v1/players/me/rounds":    a.history,
		"GET /api/v1/players/me/balance":   a.balance,
		"GET /api/v1/games/{gameId}/rules": a.rules,
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
			defer cancel()
			user, ok := a.Auth.Player(ctx, r.Header.Get("Authorization"))
			if !ok {
				reply(w, 401, map[string]string{"error": "unauthorized"})
				return
			}
			h(w, r.WithContext(ctx), user)
		})
	}
	return mux
}
func reply(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func failed(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		reply(w, 404, map[string]string{"error": "not found"})
	} else {
		reply(w, 503, map[string]string{"error": "service unavailable"})
	}
	return true
}
func (a *API) cached(w http.ResponseWriter, r *http.Request, key string) bool {
	if v := a.Cache.Get(r.Context(), key); len(v) > 0 {
		w.Write(v)
		return true
	}
	return false
}
func (a *API) store(w http.ResponseWriter, r *http.Request, key string, v any, ttl time.Duration) {
	data, _ := json.Marshal(v)
	a.Cache.Set(r.Context(), key, data, ttl)
	w.Write(data)
}
