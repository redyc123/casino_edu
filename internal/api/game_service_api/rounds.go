package game_service_api

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	game "github.com/redyc123/casino_edu/internal/services/gameService"
	"io"
	"net/http"
	"strconv"
	"time"
)

func (a *API) start(w http.ResponseWriter, r *http.Request, user string) {
	var b models.Bet
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&b) != nil || d.Decode(new(any)) != io.EOF || !game.Valid(b) {
		reply(w, 400, map[string]string{"error": "invalid bet"})
		return
	}
	round, err := a.Service.Start(r.Context(), user, b)
	if !failed(w, err) {
		reply(w, 202, round)
	}
}
func (a *API) round(w http.ResponseWriter, r *http.Request, user string) {
	id := r.PathValue("roundId")
	if uuid.Validate(id) != nil {
		failed(w, pgx.ErrNoRows)
		return
	}
	key := "round:" + user + ":" + id
	if a.cached(w, r, key) {
		return
	}
	round, err := a.Service.Get(r.Context(), user, id)
	if failed(w, err) {
		return
	}
	switch round.Status {
	case "FINISHED", "REJECTED", "REFUNDED":
		a.store(w, r, key, round, time.Hour)
	default:
		reply(w, 200, round)
	}
}
func (a *API) history(w http.ResponseWriter, r *http.Request, user string) {
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		page, _ = strconv.Atoi(raw)
	}
	if page < 1 || page > 1000000 {
		reply(w, 400, map[string]string{"error": "invalid page"})
		return
	}
	key := "history:" + user
	if page == 1 && a.cached(w, r, key) {
		return
	}
	items, err := a.Service.History(r.Context(), user, (page-1)*20)
	if failed(w, err) {
		return
	}
	if page == 1 {
		a.store(w, r, key, items, 3*time.Second)
	} else {
		reply(w, 200, items)
	}
}
func (a *API) balance(w http.ResponseWriter, r *http.Request, user string) {
	b, err := a.Bank.GetBalance(r.Context(), &pb.Account{UserId: user})
	if !failed(w, err) {
		reply(w, 200, map[string]int64{"balance": b.Balance})
	}
}
func (a *API) rules(w http.ResponseWriter, r *http.Request, user string) {
	if r.PathValue("gameId") != game.Game {
		failed(w, pgx.ErrNoRows)
		return
	}
	if !a.cached(w, r, "rules:coin") {
		a.store(w, r, "rules:coin", map[string]any{"gameId": game.Game, "minBet": game.Min, "maxBet": game.Max, "multiplier": 2, "choices": []string{"heads", "tails"}}, time.Minute)
	}
}
