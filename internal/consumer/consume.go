package consumer

import (
	"context"
	"encoding/json"
	"github.com/redyc123/casino_edu/internal/models"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"log"
	"time"
)

func Consume(ctx context.Context, addr, topic, user string, handle func(context.Context, models.Event) error) {
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{addr}, Topic: topic, GroupID: user, Dialer: &kafka.Dialer{SASLMechanism: plain.Mechanism{Username: user, Password: user + "-local"}}})
	defer reader.Close()
	for ctx.Err() == nil {
		m, err := reader.FetchMessage(ctx)
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		var e models.Event
		if err = json.Unmarshal(m.Value, &e); err != nil {
			log.Print(err)
		} else {
			for ctx.Err() == nil {
				if err = handle(ctx, e); err == nil {
					break
				}
				log.Print(err)
				time.Sleep(time.Second)
			}
		}
		if ctx.Err() != nil {
			return
		}
		if err = reader.CommitMessages(ctx, m); err != nil {
			log.Print(err)
		}
	}
}
