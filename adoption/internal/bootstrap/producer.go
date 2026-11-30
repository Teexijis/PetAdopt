package bootstrap

import (
    "fmt"
    "github.com/Teexijis/PetAdopt/adoption/config"
    "github.com/Teexijis/PetAdopt/adoption/internal/producer"
)

func InitKafkaProducer(cfg *config.Config) *producer.KafkaProducer {
    addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
    err := producer.InitTopics(addr, cfg.Kafka.AdoptionTopicName, cfg.Kafka.AnimalTopicName)
    if err != nil {
        panic(fmt.Sprintf("ошибка инициализации топиков kafka: %v", err))
    }

    return producer.NewKafkaProducer(addr)
}