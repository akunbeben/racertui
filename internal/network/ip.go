package network

import (
	"io"
	"net/http"
	"strings"
	"time"
)

func GetPublicIP() (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	services := []string{
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
	}
	for _, url := range services {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		ip, err := io.ReadAll(resp.Body)
		if err == nil {
			return strings.TrimSpace(string(ip)), nil
		}
	}
	return "127.0.0.1", nil
}
