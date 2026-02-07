package signaling

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Firebase struct {
	baseURL string
	client  *http.Client
}

func NewFirebase(databaseURL string) *Firebase {
	return &Firebase{
		baseURL: databaseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (f *Firebase) CreateRoom(room *Room) error {
	room.CreatedAt = time.Now().Unix()
	data, _ := json.Marshal(room)
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, room.Code)
	req, _ := http.NewRequest("PUT", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("firebase error: %s", body)
	}
	return nil
}

func (f *Firebase) GetRoom(code string) (*Room, error) {
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("room not found")
	}
	var room Room
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		return nil, err
	}
	if room.Code == "" {
		return nil, fmt.Errorf("room not found")
	}
	return &room, nil
}

func (f *Firebase) UpdatePlayerCount(code string, count int) error {
	data, _ := json.Marshal(map[string]int{"players": count})
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	req, _ := http.NewRequest("PATCH", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (f *Firebase) DeleteRoom(code string) error {
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	req, _ := http.NewRequest("DELETE", url, nil)
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (f *Firebase) ListRooms() ([]Room, error) {
	url := fmt.Sprintf("%s/rooms.json", f.baseURL)
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var roomMap map[string]Room
	if err := json.NewDecoder(resp.Body).Decode(&roomMap); err != nil {
		return nil, err
	}
	rooms := make([]Room, 0)
	now := time.Now().Unix()
	for _, room := range roomMap {
		if now-room.CreatedAt < 3600 {
			rooms = append(rooms, room)
		}
	}
	return rooms, nil
}
