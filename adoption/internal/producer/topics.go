package producer

import (
    "fmt"
    "github.com/segmentio/kafka-go"
)

func InitTopics(broker string, adoptionTopic string, animalTopic string) error {
    conn, err := kafka.Dial("tcp", broker)
    if err != nil {
        return fmt.Errorf("ошибка подключения к kafka: %w", err)
    }
    defer conn.Close()

    err = conn.CreateTopics(
        kafka.TopicConfig{Topic: adoptionTopic, NumPartitions: 1, ReplicationFactor: 1},
        kafka.TopicConfig{Topic: animalTopic, NumPartitions: 1, ReplicationFactor: 1})
    if err != nil {
        return fmt.Errorf("ошибка создания топиков: %w", err)
    }
    return nil
}