# Varizbin Go SDK

[![CI](https://github.com/varizbin/varizbin-go/actions/workflows/ci.yml/badge.svg)](https://github.com/varizbin/varizbin-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-black.svg)](LICENSE)

Official, zero-dependency Go 1.21+ SDK for **[Varizbin (واریزبین)](https://varizbin.ir)** — automated card-to-card payment verification for Telegram and Bale bots.

- Direct deposit to seller bank card (zero commission, non-custodial)
- HMAC-SHA256 request signing with mandatory `X-Nonce` and `X-Content-SHA256` on receipt uploads
- Supports both **Webhook** (`X-Varizbin-Signature`) and **Long Polling** (`GET /api/v1/orders/{id}`)
- Full documentation: [https://varizbin.ir/docs](https://varizbin.ir/docs)
- Persian guide: [README.fa.md](README.fa.md)

## Installation

```bash
go get github.com/varizbin/varizbin-go
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/varizbin/varizbin-go"
)

func main() {
	client := varizbin.NewClient(
		"https://varizbin.ir",
		os.Getenv("VARIZBIN_API_KEY"),
		os.Getenv("VARIZBIN_API_SECRET"),
	)

	res, err := client.CreateOrder(context.Background(), varizbin.CreateOrderRequest{
		OrderID:     "inv-1001",
		AmountToman: 150000,
		CustomerRef: "tg:123456789",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(res.Data))
}
```

## Included Files

- `client.go` — Primary client (`CreateOrder`, `GetOrder`, `ClaimOrder`, `CancelOrder`, `SimulatePay`, `VerifyWebhook`)
- `examples/bot/main.go` — Telegram & Bale long-polling bot example
- `examples/webhook/main.go` — Signed webhook receiver example (`net/http`)
- `examples/telebot/main.go` — Telebot v4 integration example (`//go:build ignore`)
- `.env.example` — Environment variable template (never commit real secrets)
- `client_test.go` — Offline unit tests (`httptest`)

## Run Tests

```bash
go vet ./...
go test -v ./...
```

## Links

- Website: [https://varizbin.ir](https://varizbin.ir)
- API Docs: [https://varizbin.ir/docs](https://varizbin.ir/docs)
- Guides: [https://varizbin.ir/guides](https://varizbin.ir/guides)
- PHP SDK: [varizbin/varizbin-php](https://github.com/varizbin/varizbin-php)
- Node.js SDK: [varizbin/varizbin-node](https://github.com/varizbin/varizbin-node)
- Python SDK: [varizbin/varizbin-python](https://github.com/varizbin/varizbin-python)
- C# SDK: [varizbin/varizbin-csharp](https://github.com/varizbin/varizbin-csharp)
