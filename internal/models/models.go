package models

import "time"

type Bet struct {
	Game   string `json:"gameId"`
	Choice string `json:"choice"`
	Amount int64  `json:"bet"`
}
type Round struct {
	Bet
	ID      string    `json:"roundId"`
	User    string    `json:"-"`
	Status  string    `json:"status"`
	Outcome string    `json:"outcome,omitempty"`
	Payout  int64     `json:"payout"`
	Reason  string    `json:"reason,omitempty"`
	Created time.Time `json:"createdAt"`
}
type Event struct {
	ID     string `json:"operationId"`
	Round  string `json:"roundId"`
	User   string `json:"userId"`
	Kind   string `json:"type"`
	Amount int64  `json:"amount"`
	Status string `json:"status,omitempty"`
	Reason string `json:"reason,omitempty"`
}

func (r Round) Command() Event {
	amount := r.Amount
	if r.Status == "CREDIT" {
		amount = r.Payout
	}
	return Event{ID: r.ID + "-" + r.Status, Round: r.ID, User: r.User, Kind: r.Status, Amount: amount}
}
