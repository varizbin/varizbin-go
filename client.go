// Package varizbin is the official zero-dependency Go SDK for Varizbin (https://varizbin.ir)
// — automated card-to-card payment verification for Telegram and Bale bots.
package varizbin

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://varizbin.ir"

var (
	digitsOnlyRe = regexp.MustCompile(`^\d+$`)
	hex64Re      = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Client communicates with the Varizbin Bot API v1 using HMAC-SHA256 authentication.
type Client struct {
	BaseURL    string
	APIKey     string
	APISecret  string
	HTTPClient *http.Client
}

// NewClient initializes a new Varizbin API client with sensible defaults.
func NewClient(baseURL, apiKey, apiSecret string) *Client {
	bu := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if bu == "" {
		bu = DefaultBaseURL
	}
	return &Client{
		BaseURL:   bu,
		APIKey:    strings.TrimSpace(apiKey),
		APISecret: strings.TrimSpace(apiSecret),
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// CreateOrderRequest holds parameters for POST /api/v1/orders.
type CreateOrderRequest struct {
	OrderID          string `json:"order_id"`
	AmountToman      int64  `json:"amount_toman"`
	CustomerRef      string `json:"customer_ref,omitempty"`
	Description      string `json:"description,omitempty"`
	ExpiresInMinutes int    `json:"expires_in_minutes,omitempty"`
}

// APIError represents an error object returned by the Varizbin API.
type APIError struct {
	Code               string `json:"code"`
	Message            string `json:"message"`
	RetryAfterSeconds  int    `json:"retry_after_seconds,omitempty"`
}

// APIResponse represents the standard envelope returned by Varizbin API v1.
type APIResponse struct {
	OK         bool            `json:"ok"`
	Data       json.RawMessage `json:"data,omitempty"`
	Error      *APIError       `json:"error,omitempty"`
	HTTPStatus int             `json:"-"`
}

// Sign computes the hex-encoded HMAC-SHA256 signature for a Varizbin API request.
// Canonical format: METHOD\nPATH_WITH_QUERY\nTIMESTAMP\nNONCE\nRAW_BODY_OR_SHA256
func (c *Client) Sign(method, pathWithQuery, timestamp, nonce, rawBodyOrHash string) string {
	canonical := fmt.Sprintf("%s\n%s\n%s\n%s\n%s",
		strings.ToUpper(method),
		pathWithQuery,
		timestamp,
		nonce,
		rawBodyOrHash,
	)
	mac := hmac.New(sha256.New, []byte(c.APISecret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func randomNonce() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func parseResponse(resp *http.Response) (*APIResponse, error) {
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}
	out := &APIResponse{HTTPStatus: resp.StatusCode}
	if len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			out.OK = false
			out.Error = &APIError{
				Code:    "INVALID_JSON",
				Message: string(body),
			}
		}
	}
	return out, nil
}

// Request sends a signed JSON request to the Varizbin API.
func (c *Client) Request(ctx context.Context, method, pathWithQuery string, body any) (*APIResponse, error) {
	upperMethod := strings.ToUpper(method)
	var rawBody []byte
	var err error
	if body != nil && upperMethod != http.MethodGet {
		rawBody, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}

	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce, err := randomNonce()
	if err != nil {
		return nil, err
	}
	sig := c.Sign(upperMethod, pathWithQuery, ts, nonce, string(rawBody))

	var bodyReader io.Reader
	if len(rawBody) > 0 {
		bodyReader = bytes.NewReader(rawBody)
	}
	req, err := http.NewRequestWithContext(ctx, upperMethod, c.BaseURL+pathWithQuery, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-API-Key", c.APIKey)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Signature", sig)
	if len(rawBody) > 0 {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	return parseResponse(resp)
}

// CreateOrder creates a new card-to-card payment order with a unique payable amount.
func (c *Client) CreateOrder(ctx context.Context, params CreateOrderRequest) (*APIResponse, error) {
	return c.Request(ctx, http.MethodPost, "/api/v1/orders", params)
}

// GetOrder fetches an order status by Varizbin order ID (or merchant order_id when byMerchantID is true).
func (c *Client) GetOrder(ctx context.Context, orderID string, byMerchantID bool) (*APIResponse, error) {
	q := ""
	if byMerchantID {
		q = "?by=merchant"
	}
	return c.Request(ctx, http.MethodGet, "/api/v1/orders/"+url.PathEscape(orderID)+q, nil)
}

// ClaimOrder marks a pending order as manual_review ("I paid") and optionally uploads a receipt file
// using multipart/form-data signed with X-Content-SHA256.
func (c *Client) ClaimOrder(ctx context.Context, orderID, receiptFilePath string, byMerchantID bool) (*APIResponse, error) {
	q := ""
	if byMerchantID {
		q = "?by=merchant"
	}
	pathWithQuery := "/api/v1/orders/" + url.PathEscape(orderID) + "/claim" + q
	if strings.TrimSpace(receiptFilePath) == "" {
		return c.Request(ctx, http.MethodPost, pathWithQuery, map[string]any{})
	}

	fileBytes, err := os.ReadFile(receiptFilePath)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(fileBytes)
	bodyHash := hex.EncodeToString(sum[:])

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("receipt", filepath.Base(receiptFilePath))
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(fileBytes); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce, err := randomNonce()
	if err != nil {
		return nil, err
	}
	sig := c.Sign(http.MethodPost, pathWithQuery, ts, nonce, bodyHash)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+pathWithQuery, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-API-Key", c.APIKey)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Content-SHA256", bodyHash)
	req.Header.Set("X-Signature", sig)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	return parseResponse(resp)
}

// CancelOrder cancels a pending order and releases its unique amount lock after cooldown.
func (c *Client) CancelOrder(ctx context.Context, orderID string, byMerchantID bool) (*APIResponse, error) {
	q := ""
	if byMerchantID {
		q = "?by=merchant"
	}
	return c.Request(ctx, http.MethodPost, "/api/v1/orders/"+url.PathEscape(orderID)+"/cancel"+q, map[string]any{})
}

// SimulatePay marks a TEST-mode order as paid and triggers signed webhook delivery.
func (c *Client) SimulatePay(ctx context.Context, orderID string, byMerchantID bool) (*APIResponse, error) {
	q := ""
	if byMerchantID {
		q = "?by=merchant"
	}
	return c.Request(ctx, http.MethodPost, "/api/v1/orders/"+url.PathEscape(orderID)+"/simulate-pay"+q, map[string]any{})
}

// VerifyWebhook verifies a Varizbin webhook signature using X-Varizbin-* headers.
func (c *Client) VerifyWebhook(rawBody []byte, headers http.Header, maxAgeSeconds int64) bool {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 300
	}
	ts := strings.TrimSpace(headers.Get("X-Varizbin-Timestamp"))
	sig := strings.ToLower(strings.TrimSpace(headers.Get("X-Varizbin-Signature")))
	if !digitsOnlyRe.MatchString(ts) || !hex64Re.MatchString(sig) {
		return false
	}
	tsInt, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}
	if math.Abs(float64(time.Now().Unix()-tsInt)) > float64(maxAgeSeconds) {
		return false
	}

	mac := hmac.New(sha256.New, []byte(c.APISecret))
	_, _ = mac.Write([]byte(ts))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(rawBody)
	expected := mac.Sum(nil)

	got, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	return hmac.Equal(expected, got)
}
