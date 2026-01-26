package events

import (
	"encoding/json"
	"forleha/internal/notification/dto"
	"log"

	"github.com/IBM/sarama"
)

type ConsumerHandler struct {
}

func (h *ConsumerHandler) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}
func (h *ConsumerHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}
func (h *ConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var params dto.UserRegisteredParams
		if err := json.Unmarshal(msg.Value, &params); err != nil {
			log.Println(err)
			continue
		}
		session.MarkMessage(msg, "")
	}
	return nil
}
