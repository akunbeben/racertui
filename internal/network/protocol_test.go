package network

import (
	"encoding/json"
	"net"
	"testing"
)

func TestWriteReadMessage(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	// Create a test message
	payloadMap := map[string]interface{}{
		"player_name": "test_player",
	}
	payloadBytes, err := json.Marshal(payloadMap)
	if err != nil {
		t.Fatalf("Marshal payload failed: %v", err)
	}

	originalMsg := &Message{
		Type:    MsgJoinRoom,
		Payload: payloadBytes,
	}

	// Channel to signal completion or error
	done := make(chan error)

	// Goroutine to write message
	go func() {
		err := WriteMessage(client, originalMsg)
		done <- err
	}()

	// Read message
	readMsg, err := ReadMessage(server)
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	// Check write error
	if err := <-done; err != nil {
		t.Fatalf("WriteMessage failed: %v", err)
	}

	if readMsg.Type != originalMsg.Type {
		t.Errorf("Expected message type %s, got %s", originalMsg.Type, readMsg.Type)
	}

	// Verify payload
	var payload map[string]interface{}
	if err := json.Unmarshal(readMsg.Payload, &payload); err != nil {
		t.Fatalf("Unmarshal payload failed: %v", err)
	}

	originalPayloadMap := map[string]interface{}{}
	json.Unmarshal(originalMsg.Payload, &originalPayloadMap)

	if payload["player_name"] != originalPayloadMap["player_name"] {
		t.Errorf("Expected player_name %s, got %v", originalPayloadMap["player_name"], payload["player_name"])
	}
}
