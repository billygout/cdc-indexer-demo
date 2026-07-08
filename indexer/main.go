package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/IBM/sarama"
)

func main() {
	broker := flag.String("broker", "localhost:9092", "Kafka broker address")
	topic := flag.String("topic", "cdc.public.products", "Kafka topic to consume")
	group := flag.String("group", "search-indexer", "Consumer group ID")
	esURL := flag.String("es-url", "http://localhost:9200", "Elasticsearch base URL")
	verbose := flag.Bool("verbose", false, "Enable Sarama logging")
	flag.Parse()

	esBaseURL = *esURL

	if *verbose {
		sarama.Logger = log.New(os.Stderr, "[sarama] ", log.LstdFlags)
	}

	config := sarama.NewConfig()
	config.Version = sarama.V4_3_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	client, err := sarama.NewConsumerGroup([]string{*broker}, *group, config)
	if err != nil {
		log.Fatalf("failed to create consumer group: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	handler := &consumerHandler{ready: make(chan struct{})}

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			if err := client.Consume(ctx, []string{*topic}, handler); err != nil {
				if errors.Is(err, sarama.ErrClosedConsumerGroup) {
					return
				}
				log.Printf("consumer error: %v", err)
			}
			if ctx.Err() != nil {
				return
			}
			handler.ready = make(chan struct{})
		}
	}()

	<-handler.ready
	log.Printf("consumer up and running, topic=%s group=%s", *topic, *group)

	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, os.Interrupt, syscall.SIGTERM)
	<-sigterm

	log.Println("shutting down consumer...")
	cancel()
	wg.Wait()
}

type consumerHandler struct {
	ready chan struct{}
}

func (h *consumerHandler) Setup(_ sarama.ConsumerGroupSession) error {
	close(h.ready)
	return nil
}

func (h *consumerHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case msg, ok := <-claim.Messages():
			if !ok {
				return nil
			}
			for {
				if err := processMessage(msg.Value); err != nil {
					log.Printf("error processing message offset=%d: %v", msg.Offset, err)
					select {
					case <-time.After(5 * time.Second):
						continue
					case <-session.Context().Done():
						return nil
					}
				}
				break
			}
			session.MarkMessage(msg, "")
		case <-session.Context().Done():
			return nil
		}
	}
}
