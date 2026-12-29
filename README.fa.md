# SDK رسمی Go واریزبین (`varizbin-go`)

کتابخانهٔ رسمی Go (نسخهٔ ۱.۲۱ به بالا، بدون وابستگی خارجی) برای اتصال ربات‌های تلگرام و بله به **[واریزبین](https://varizbin.ir)** و تأیید خودکار پرداخت کارت‌به‌کارت.

- پول مستقیم به کارت فروشنده واریز می‌شود (صفر کارمزد)
- امضای امن `HMAC-SHA256` به‌همراه `X-Nonce` و `X-Content-SHA256` در آپلود رسید
- پشتیبانی از **Webhook** و **Long Polling** (بدون نیاز به دامنه عمومی)
- مستندات کامل آنلاین: [https://varizbin.ir/docs](https://varizbin.ir/docs)

## نصب

```bash
go get github.com/varizbin/varizbin-go
```

## شروع سریع

```go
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
```

## اجرای مثال‌ها و تست‌ها

```bash
go test -v ./...
VARIZBIN_API_KEY=pk_test_... VARIZBIN_API_SECRET=sk_test_... go run ./examples/bot
VARIZBIN_API_SECRET=sk_test_... go run ./examples/webhook
```

## سایر SDKهای رسمی واریزبین

- PHP SDK: [varizbin/varizbin-php](https://github.com/varizbin/varizbin-php)
- Node.js SDK: [varizbin/varizbin-node](https://github.com/varizbin/varizbin-node)
- Python SDK: [varizbin/varizbin-python](https://github.com/varizbin/varizbin-python)
- C# / .NET SDK: [varizbin/varizbin-csharp](https://github.com/varizbin/varizbin-csharp)
