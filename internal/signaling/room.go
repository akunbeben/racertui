package signaling

import (
	"math/rand"
	"strings"
	"time"
)

const (
	codeLength = 6
	codeChars  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func GenerateRoomCode() string {
	var b strings.Builder
	for i := 0; i < codeLength; i++ {
		b.WriteByte(codeChars[rand.Intn(len(codeChars))])
	}
	return b.String()
}

type Room struct {
	Code       string `json:"code"`
	MasterIP   string `json:"master_ip"`
	MasterName string `json:"master_name"`
	RoomName   string `json:"room_name"`
	Players    int    `json:"players"`
	MaxPlayers int    `json:"max_players"`
	CreatedAt  int64  `json:"created_at"`
}
