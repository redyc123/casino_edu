package gameService

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
)

type Storage interface {
	Create(context.Context, models.Round) (models.Round, error)
	Get(context.Context, string, string) (models.Round, error)
	History(context.Context, string, int) ([]models.Round, error)
	Pending(context.Context) ([]models.Round, error)
	Save(context.Context, models.Round, string) error
}
type Cache interface{ Delete(context.Context, string) }
type GameService struct {
	Storage
	cache Cache
}

func NewGameService(s Storage, c Cache) *GameService { return &GameService{s, c} }
func (g *GameService) Start(ctx context.Context, user string, b models.Bet) (models.Round, error) {
	r, err := g.Create(ctx, models.Round{Bet: b, ID: uuid.NewString(), User: user})
	if err == nil {
		g.cache.Delete(ctx, "history:"+user)
	}
	return r, err
}
func (g *GameService) Handle(ctx context.Context, e models.Event) error {
	r, err := g.Get(ctx, e.User, e.Round)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	cmd := r.Command()
	if cmd.ID != e.ID || cmd.Kind != e.Kind || cmd.Amount != e.Amount || (e.Status != "OK" && e.Status != "REJECTED") {
		return nil
	}
	settle(&r, e, flip)
	if err = g.Save(ctx, r, e.Kind); err == nil {
		g.cache.Delete(ctx, "history:"+r.User)
	}
	return err
}
