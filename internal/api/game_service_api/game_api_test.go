package game_service_api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	game "github.com/redyc123/casino_edu/internal/services/gameService"
	"google.golang.org/grpc"
)

type memoryCache map[string][]byte

func (c memoryCache) Get(_ context.Context, k string) []byte                     { return c[k] }
func (c memoryCache) Set(_ context.Context, k string, b []byte, _ time.Duration) { c[k] = b }
func (c memoryCache) Delete(_ context.Context, k string)                         { delete(c, k) }

type players struct{}

func (players) Player(_ context.Context, h string) (string, bool) { return h, h != "" }

type repository struct {
	game.Storage
	round  models.Round
	offset int
	err    error
}

func (s *repository) Create(_ context.Context, r models.Round) (models.Round, error) {
	r.Status = "DEBIT"
	s.round = r
	return r, s.err
}
func (s *repository) Get(_ context.Context, user, id string) (models.Round, error) {
	if user != s.round.User || id != s.round.ID {
		return models.Round{}, pgx.ErrNoRows
	}
	return s.round, s.err
}
func (s *repository) History(_ context.Context, user string, offset int) ([]models.Round, error) {
	s.offset = offset
	if user != s.round.User || offset > 0 {
		return []models.Round{}, s.err
	}
	return []models.Round{s.round}, s.err
}

type bank struct{ pb.BankServiceClient }

func (bank) GetBalance(_ context.Context, a *pb.Account, _ ...grpc.CallOption) (*pb.Balance, error) {
	if a.UserId != "alice" {
		return nil, errors.New("unavailable")
	}
	return &pb.Balance{Balance: 75}, nil
}

func TestRoutes(t *testing.T) {
	db := new(repository)
	cache := memoryCache{}
	api := API{Service: game.NewGameService(db, cache), Cache: cache, Auth: players{}, Bank: bank{}}
	router := api.Routes()
	request := func(user, path, body string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", user)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want || !json.Valid(w.Body.Bytes()) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: %d %s", user, path, w.Code, w.Body.String())
		}
		return strings.TrimSpace(w.Body.String())
	}
	request("", "players/me/balance", "", 401)
	if got := request("alice", "players/me/balance", "", 200); got != `{"balance":75}` {
		t.Fatal(got)
	}
	request("bob", "players/me/balance", "", 503)
	request("alice", "games/unknown/rules", "", 404)
	rules := request("alice", "games/coin/rules", "", 200)
	if !strings.Contains(rules, `"maxBet":100`) || rules != request("alice", "games/coin/rules", "", 200) {
		t.Fatal(rules)
	}
	const bet = `{"gameId":"coin","choice":"tails","bet":25}`
	for _, bad := range []string{"{", "{}", bet + bet, strings.Replace(bet, "25", "101", 1), strings.Replace(bet, "25", `25,"userId":"bob"`, 1)} {
		request("alice", "rounds", bad, 400)
	}
	var started models.Round
	if err := json.Unmarshal([]byte(request("alice", "rounds", bet, 202)), &started); err != nil || started.ID == "" || started.Amount != 25 || started.Status != "DEBIT" || db.round.User != "alice" {
		t.Fatal(started, err)
	}
	path := "rounds/" + started.ID
	request("alice", "rounds/bad", "", 404)
	request("alice", path, "", 200)
	if len(cache) != 1 {
		t.Fatal("cached pending round")
	}
	db.round.Status = "FINISHED"
	final := request("alice", path, "", 200)
	if !strings.Contains(final, "FINISHED") {
		t.Fatal(final)
	}
	request("bob", path, "", 404)
	const history = "players/me/rounds"
	request("alice", history+"?page=0", "", 400)
	if got := request("alice", history+"?page=2", "", 200); got != "[]" || db.offset != 20 {
		t.Fatal(got, db.offset)
	}
	first := request("alice", history, "", 200)
	if first != "["+final+"]" {
		t.Fatal(first)
	}
	if got := request("bob", history, "", 200); got != "[]" {
		t.Fatal(got)
	}
	db.err = errors.New("db down")
	if request("alice", path, "", 200) != final || request("alice", history, "", 200) != first {
		t.Fatal("cache mismatch")
	}
	request("alice", history+"?page=2", "", 503)
	delete(cache, "round:alice:"+started.ID)
	request("alice", path, "", 503)
	request("alice", "rounds", bet, 503)
}
