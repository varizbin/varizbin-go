package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/varizbin/varizbin-go"
)

// Signed webhook receiver example for Varizbin.
// Store processed event_id values in your database in production.
func main() {
	apiSecret := os.Getenv("VARIZBIN_API_SECRET")
	if apiSecret == "" {
		log.Fatal("Set VARIZBIN_API_SECRET")
	}

	client := varizbin.NewClient(varizbin.DefaultBaseURL, "", apiSecret)
	var mu sync.Mutex
	seenEvents := map[string]bool{}

	http.HandleFunc("/varizbin/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1024*1024))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		if !client.VerifyWebhook(rawBody, r.Header, 300) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		var payload struct {
			Event   string `json:"event"`
			EventID string `json:"event_id"`
			Order   struct {
				ID            string `json:"id"`
				OrderID       string `json:"order_id"`
				Status        string `json:"status"`
				DeliveredOnce bool   `json:"delivered_once"`
			} `json:"order"`
		}
		if err := json.Unmarshal(rawBody, &payload); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		mu.Lock()
		already := seenEvents[payload.EventID]
		if !already && payload.EventID != "" {
			seenEvents[payload.EventID] = true
		}
		mu.Unlock()
		if already {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"duplicate":true}`))
			return
		}

		if payload.Event == "order.paid" && payload.Order.DeliveredOnce {
			log.Printf("PAID order=%s merchant=%s", payload.Order.ID, payload.Order.OrderID)
			// Deliver the product exactly once here
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	addr := ":8080"
	log.Printf("Listening on %s/varizbin/webhook", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
