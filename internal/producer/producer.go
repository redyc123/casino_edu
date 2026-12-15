package producer

import (
	"context"
	"encoding/json"
	"github.com/redyc123/casino_edu/internal/models"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"time"
)

const Commands = "bank.operations.commands.v1"
const Results = "bank.operations.results.v1"

type Producer struct{ *kafka.Writer }

func New(addr, topic, user string) *Producer {
	return &Producer{&kafka.Writer{Addr: kafka.TCP(addr), Topic: topic, RequiredAcks: kafka.RequireAll, BatchTimeout: 10 * time.Millisecond, Transport: &kafka.Transport{SASL: plain.Mechanism{Username: user, Password: user + "-local"}}}}
}
func (p *Producer) Produce(ctx context.Context, e models.Event) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return p.WriteMessages(ctx, kafka.Message{Key: []byte(e.Round), Value: data})
}
