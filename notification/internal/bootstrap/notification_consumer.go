package bootstrap

import (
    "fmt"
    "github.com/Teexijis/PetAdopt/notification/config"
    "github.com/Teexijis/PetAdopt/notification/internal/consumer"
    "github.com/Teexijis/PetAdopt/notification/internal/services/processors/notification_processor"
)

func InitNotificationConsumer(cfg *config.Config, processor *notification_processor.NotificationProcessor) *consumer.NotificationConsumer {
    kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return consumer.NewNotificationConsumer(processor, kafkaBrokers, cfg.Kafka.AdoptionTopicName, cfg.Kafka.AnimalTopicName)
}