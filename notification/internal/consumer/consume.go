package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/Teexijis/PetAdopt/notification/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *NotificationConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "NotificationService_group",
		GroupTopics:       []string{c.adoptionTopic, c.animalTopic},
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("ошибка чтения сообщения", "error", err.Error())
			continue
		}

		switch msg.Topic {
		case c.adoptionTopic:
			var event models.AdoptionEvent

			err = json.Unmarshal(msg.Value, &event)
			if err != nil {
				slog.Error("ошибка десериализации события заявки", "error", err)
				continue
			}

			err = c.notificationProcessor.HandleAdoption(ctx, &event)
			if err != nil {
				slog.Error("ошибка обработки события заявки", "error", err)
			}

		case c.animalTopic:
			var event models.AnimalEvent

			err = json.Unmarshal(msg.Value, &event)
			if err != nil {
				slog.Error("ошибка десериализации события животного", "error", err)
				continue
			}
			err = c.notificationProcessor.HandleAnimal(ctx, &event)
			if err != nil {
				slog.Error("ошибка обработки события животного", "error", err)
			}
		}
	}
}
