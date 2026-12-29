package varizbin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSignCanonical(t *testing.T) {
	c := NewClient("https://varizbin.ir/", "pk_test_123", "sk_test_secret")
	body := `{"order_id":"inv-1","amount_toman":150000}`
	ts := "1798268400"
	nonce := "abcdef1234567890abcdef12"

	got := c.Sign("post", "/api/v1/orders", ts, nonce, body)
	canonical := "POST\n/api/v1/orders\n" + ts + "\n" + nonce + "\n" + body
	mac := hmac.New(sha256.New, []byte("sk_test_secret"))
	mac.Write([]byte(canonical))
	want := hex.EncodeToString(mac.Sum(nil))

	if got != want {
		t.Fatalf("unexpected signature: got %s want %s", got, want)
	}
}

func TestEndpointsAndHeaders(t *testing.T) {
	var seenMethod, seenPath, seenKey, seenNonce, seenContentHash, seenSig string
	var seenBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method
		seenPath = r.URL.RequestURI()
		seenKey = r.Header.Get("X-API-Key")
		seenNonce = r.Header.Get("X-Nonce")
		seenContentHash = r.Header.Get("X-Content-SHA256")
		seenSig = r.Header.Get("X-Signature")
		seenBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"data":{"id":"ord_123","status":"pending"}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "pk_test_abc", "sk_test_xyz")
	ctx := context.Background()

	// CreateOrder
	res, err := c.CreateOrder(ctx, CreateOrderRequest{
		OrderID:     "inv-1001",
		AmountToman: 150000,
		CustomerRef: "tg:123456",
	})
	if err != nil {
		t.Fatalf("CreateOrder error: %v", err)
	}
	if !res.OK || res.HTTPStatus != 200 {
		t.Fatalf("unexpected CreateOrder response: %+v", res)
	}
	if seenMethod != "POST" || seenPath != "/api/v1/orders" || seenKey != "pk_test_abc" || len(seenNonce) < 12 || len(seenSig) != 64 {
		t.Fatalf("missing required headers: method=%s path=%s key=%s nonce=%s sig=%s", seenMethod, seenPath, seenKey, seenNonce, seenSig)
	}
	if !strings.Contains(string(seenBody), `"order_id":"inv-1001"`) {
		t.Fatalf("unexpected JSON body: %s", string(seenBody))
	}

	// GetOrder with ?by=merchant
	if _, err := c.GetOrder(ctx, "inv-1001", true); err != nil {
		t.Fatalf("GetOrder error: %v", err)
	}
	if seenMethod != "GET" || seenPath != "/api/v1/orders/inv-1001?by=merchant" {
		t.Fatalf("unexpected GetOrder request: %s %s", seenMethod, seenPath)
	}

	// ClaimOrder with multipart receipt + X-Content-SHA256
	tmpDir := t.TempDir()
	receiptPath := filepath.Join(tmpDir, "receipt.png")
	receiptBytes := []byte("fake-receipt-binary-content")
	if err := os.WriteFile(receiptPath, receiptBytes, 0o600); err != nil {
		t.Fatalf("write temp receipt: %v", err)
	}
	sum := sha256.Sum256(receiptBytes)
	wantHash := hex.EncodeToString(sum[:])

	if _, err := c.ClaimOrder(ctx, "ord_123", receiptPath, false); err != nil {
		t.Fatalf("ClaimOrder error: %v", err)
	}
	if seenPath != "/api/v1/orders/ord_123/claim" || seenContentHash != wantHash {
		t.Fatalf("unexpected ClaimOrder hash: path=%s got=%s want=%s", seenPath, seenContentHash, wantHash)
	}

	// CancelOrder & SimulatePay
	if _, err := c.CancelOrder(ctx, "ord_123", false); err != nil {
		t.Fatalf("CancelOrder error: %v", err)
	}
	if seenPath != "/api/v1/orders/ord_123/cancel" {
		t.Fatalf("unexpected CancelOrder path: %s", seenPath)
	}
	if _, err := c.SimulatePay(ctx, "ord_123", false); err != nil {
		t.Fatalf("SimulatePay error: %v", err)
	}
	if seenPath != "/api/v1/orders/ord_123/simulate-pay" {
		t.Fatalf("unexpected SimulatePay path: %s", seenPath)
	}
}

func TestVerifyWebhook(t *testing.T) {
	c := NewClient(DefaultBaseURL, "pk_test_1", "wh_secret")
	raw := []byte(`{"event":"order.paid","event_id":"evt_1","order":{"id":"ord_1"}}`)
	ts := strconv.FormatInt(time.Now().Unix(), 10)

	sign := func(timestamp string, body []byte) string {
		mac := hmac.New(sha256.New, []byte("wh_secret"))
		mac.Write([]byte(timestamp + "."))
		mac.Write(body)
		return hex.EncodeToString(mac.Sum(nil))
	}

	// Valid X-Varizbin-* headers
	h := http.Header{}
	h.Set("X-Varizbin-Timestamp", ts)
	h.Set("X-Varizbin-Signature", sign(ts, raw))
	if !c.VerifyWebhook(raw, h, 300) {
		t.Fatal("expected valid X-Varizbin-* webhook to verify")
	}

	// Reject unknown webhook headers
	legacy := http.Header{}
	legacy.Set("X-Unknown-Timestamp", ts)
	legacy.Set("X-Unknown-Signature", sign(ts, raw))
	if c.VerifyWebhook(raw, legacy, 300) {
		t.Fatal("expected unknown webhook headers to be rejected")
	}

	// Tampered body
	if c.VerifyWebhook([]byte(`{"event":"order.paid","tampered":true}`), h, 300) {
		t.Fatal("expected tampered body to fail verification")
	}

	// Expired timestamp
	oldTs := strconv.FormatInt(time.Now().Unix()-600, 10)
	expired := http.Header{}
	expired.Set("X-Varizbin-Timestamp", oldTs)
	expired.Set("X-Varizbin-Signature", sign(oldTs, raw))
	if c.VerifyWebhook(raw, expired, 300) {
		t.Fatal("expected expired webhook to fail verification")
	}
}
