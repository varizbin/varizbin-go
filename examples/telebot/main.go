//go:build ignore

// Telebot (gopkg.in/telebot.v4) integration example for Varizbin Go SDK.
//
// In your bot module:
//   go get gopkg.in/telebot.v4
//   go get github.com/varizbin/varizbin-go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/varizbin/varizbin-go"
	tele "gopkg.in/telebot.v4"
)

func main() {
	baseURL := os.Getenv("VARIZBIN_BASE_URL")
	if baseURL == "" {
		baseURL = "https://varizbin.ir"
	}
	client := varizbin.NewClient(
		baseURL,
		os.Getenv("VARIZBIN_API_KEY"),
		os.Getenv("VARIZBIN_API_SECRET"),
	)

	pref := tele.Settings{
		Token:  os.Getenv("BOT_TOKEN"),
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}
	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	bot.Handle("/buy", func(c tele.Context) error {
		orderID := fmt.Sprintf("inv-%d-%d", time.Now().Unix(), c.Sender().ID)
		res, err := client.CreateOrder(context.Background(), varizbin.CreateOrderRequest{
			OrderID:     orderID,
			AmountToman: 150000,
			CustomerRef: fmt.Sprintf("tg:%d", c.Sender().ID),
			Description: "Order from Telebot",
		})
		if err != nil {
			return c.Send("Failed to create payment order.")
		}
		var data struct {
			PayableAmountToman int64  `json:"payable_amount_toman"`
			PaymentURL         string `json:"payment_url"`
		}
		_ = json.Unmarshal(res.Data, &data)
		return c.Send(fmt.Sprintf("Order #%s\nPayable: %d Toman\nLink: %s", orderID, data.PayableAmountToman, data.PaymentURL))
	})

	bot.Start()
}
