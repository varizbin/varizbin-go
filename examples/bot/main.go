package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/varizbin/varizbin-go"
)

// Minimal long-polling example for Telegram/Bale bots without a public webhook URL.
func main() {
	apiKey := os.Getenv("VARIZBIN_API_KEY")
	apiSecret := os.Getenv("VARIZBIN_API_SECRET")
	if apiKey == "" || apiSecret == "" {
		log.Fatal("Set VARIZBIN_API_KEY and VARIZBIN_API_SECRET")
	}

	client := varizbin.NewClient(varizbin.DefaultBaseURL, apiKey, apiSecret)
	ctx := context.Background()

	res, err := client.CreateOrder(ctx, varizbin.CreateOrderRequest{
		OrderID:     fmt.Sprintf("inv-%d", time.Now().Unix()),
		AmountToman: 150000,
		CustomerRef: "tg:123456789",
		Description: "Sample Go bot order",
	})
	if err != nil {
		log.Fatalf("create order failed: %v", err)
	}
	if !res.OK {
		log.Fatalf("api error (%d): %+v", res.HTTPStatus, res.Error)
	}

	var order struct {
		ID                 string `json:"id"`
		PayableAmountToman int64  `json:"payable_amount_toman"`
		PaymentURL         string `json:"payment_url"`
	}
	if err := json.Unmarshal(res.Data, &order); err != nil {
		log.Fatalf("decode order: %v", err)
	}
	fmt.Printf("Created %s | Pay %d Toman | %s\n", order.ID, order.PayableAmountToman, order.PaymentURL)

	// Poll every 5 seconds until paid/expired/rejected
	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)
		st, err := client.GetOrder(ctx, order.ID, false)
		if err != nil || !st.OK {
			continue
		}
		var detail struct {
			Status        string `json:"status"`
			DeliveredOnce bool   `json:"delivered_once"`
		}
		if err := json.Unmarshal(st.Data, &detail); err != nil {
			continue
		}
		fmt.Printf("Status: %s\n", detail.Status)
		if detail.Status == "paid" && detail.DeliveredOnce {
			fmt.Println("Payment confirmed! Deliver product once.")
			return
		}
		if detail.Status == "expired" || detail.Status == "rejected" || detail.Status == "canceled" {
			fmt.Printf("Order ended with status: %s\n", detail.Status)
			return
		}
	}
}
