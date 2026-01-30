package kafka

import "github.com/IBM/sarama"

type Producer struct {
	syncProducer sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true // для получения ошибок
	config.Producer.RequiredAcks = sarama.WaitForAll
	p, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}
	return &Producer{syncProducer: p}, nil

}
func (p *Producer) SendMessage(topic string, message []byte) error {
	_, _, err := p.syncProducer.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(message),
	})
	return err
}
func (p *Producer) Close() error {
	return p.syncProducer.Close()
}
