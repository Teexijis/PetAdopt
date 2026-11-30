package producer

import (
    "github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
    writer *kafka.Writer
}


func NewKafkaProducer(addr string) *KafkaProducer {
    writer := &kafka.Writer{Addr: kafka.TCP(addr)}
    return &KafkaProducer{writer: writer}
}

func (p *KafkaProducer) Close() error {
    return p.writer.Close()
}