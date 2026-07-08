package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

var esBaseURL string

type DebeziumMessage struct {
	Payload DebeziumPayload `json:"payload"`
}

type DebeziumPayload struct {
	Before map[string]any `json:"before"`
	After  map[string]any `json:"after"`
	Op     string         `json:"op"`
	TsMs   int64          `json:"ts_ms"`
}

func getAs[T any](m map[string]any, key string) (T, error) {
	var zero T

	v, ok := m[key]
	if !ok {
		return zero, fmt.Errorf("missing key %q", key)
	}

	x, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("wrong type %T for key %q", v, key)
	}

	return x, nil
}

// processMessage handles a raw Kafka message value from Debezium.
func processMessage(value []byte) error {
	if value == nil {
		log.Printf("skipping tombstone")
		return nil
	}

	var msg DebeziumMessage
	if err := json.Unmarshal(value, &msg); err != nil {
		return fmt.Errorf("failed to decode message: %w", err)
	}

	payload := &msg.Payload
	switch payload.Op {
	case "r", "c", "u":
		row := payload.After

		id, err := getAs[string](row, "id")
		if err != nil {
			return err
		}

		name, err := getAs[string](row, "name")
		if err != nil {
			return err
		}

		desc, err := getAs[string](row, "description")
		if err != nil {
			return err
		}

		doc := map[string]string{
			"name":        name,
			"description": desc,
		}

		if err := esPutDoc(id, doc); err != nil {
			return fmt.Errorf("es put %s: %w", id, err)
		}
		log.Printf("indexed %s op=%s", id, payload.Op)

	case "d":
		row := payload.Before

		id, err := getAs[string](row, "id")
		if err != nil {
			return err
		}

		if err := esDeleteDoc(id); err != nil {
			return fmt.Errorf("es delete %s: %w", id, err)
		}
		log.Printf("deleted %s", id)

	default:
		return fmt.Errorf("unrecognized op value: %q", payload.Op)
	}

	return nil
}

func esPutDoc(id string, doc any) error {
	body, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/products/_doc/%s", esBaseURL, id), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, respBody)
	}
	return nil
}

func esDeleteDoc(id string) error {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/products/_doc/%s", esBaseURL, id), nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil // already gone, not an error
	}
	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, respBody)
	}
	return nil
}
