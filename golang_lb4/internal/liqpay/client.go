package liqpay

import (
	"context"
	"crypto/sha3"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang_lb4/internal/model"
)

const CheckoutURL = "https://www.liqpay.ua/api/3/checkout"
const statusURL = "https://www.liqpay.ua/api/request"
const maxResponse = 64 << 10

var ErrUnavailable = errors.New("для оплати потрібні тестові ключі LiqPay")
var ErrGateway = errors.New("LiqPay поки не підтвердив стан цієї спроби")

type Form struct{ Data, Signature string }

type Client struct {
	public, private, base string
	http                  *http.Client
}

func NewClient(public, private, base string) *Client {
	return &Client{public: public, private: private, base: strings.TrimRight(base, "/"),
		http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}}
}

func (c *Client) Ready() bool {
	for _, key := range []string{c.public, c.private} {
		if !strings.HasPrefix(key, "sandbox_") || len(key) <= len("sandbox_") {
			return false
		}
	}
	return true
}

func (c *Client) signature(data string) string {
	sum := sha3.Sum256([]byte(c.private + data + c.private))
	return base64.StdEncoding.EncodeToString(sum[:])
}

type request struct {
	Version     int    `json:"version"`
	PublicKey   string `json:"public_key"`
	Action      string `json:"action"`
	OrderID     string `json:"order_id"`
	Amount      string `json:"amount,omitempty"`
	Currency    string `json:"currency,omitempty"`
	Description string `json:"description,omitempty"`
	Language    string `json:"language,omitempty"`
	ServerURL   string `json:"server_url,omitempty"`
	ResultURL   string `json:"result_url,omitempty"`
}

func (c *Client) form(r request) (Form, error) {
	if !c.Ready() {
		return Form{}, ErrUnavailable
	}
	r.PublicKey, r.Version = c.public, 7
	raw, err := json.Marshal(r)
	if err != nil {
		return Form{}, err
	}
	data := base64.StdEncoding.EncodeToString(raw)
	return Form{Data: data, Signature: c.signature(data)}, nil
}

func (c *Client) Checkout(order uint64, a model.PaymentAttempt) (Form, error) {
	return c.form(request{Action: "pay", OrderID: a.Reference, Amount: a.Amount.String(), Currency: "UAH",
		Description: fmt.Sprintf("Книги за замовленням №%d", order), Language: "uk",
		ServerURL: c.base + "/payments/callback", ResultURL: fmt.Sprintf("%s/orders/%d", c.base, order)})
}

func (c *Client) Verify(data, signature string) (model.PaymentNotice, error) {
	if !c.Ready() {
		return model.PaymentNotice{}, ErrUnavailable
	}
	if len(data) > maxResponse || subtle.ConstantTimeCompare([]byte(c.signature(data)), []byte(signature)) != 1 {
		return model.PaymentNotice{}, model.ErrPaymentInvalid
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return model.PaymentNotice{}, model.ErrPaymentInvalid
	}
	return c.parse(raw)
}

func (c *Client) parse(raw []byte) (model.PaymentNotice, error) {
	var reply struct {
		PublicKey string      `json:"public_key"`
		Action    string      `json:"action"`
		OrderID   string      `json:"order_id"`
		Status    string      `json:"status"`
		Result    string      `json:"result"`
		Currency  string      `json:"currency"`
		Amount    json.Number `json:"amount"`
		PaymentID json.Number `json:"payment_id"`
		EndDate   json.Number `json:"end_date"`
	}
	invalid := model.ErrPaymentInvalid
	if json.Unmarshal(raw, &reply) != nil || reply.PublicKey != c.public || reply.Action != "pay" ||
		reply.OrderID == "" || len(reply.OrderID) > 100 || reply.Currency != "UAH" ||
		reply.Status == "" || len(reply.Status) > 50 {
		return model.PaymentNotice{}, invalid
	}
	amount, err := model.ParseMoney(string(reply.Amount))
	if err != nil || amount <= 0 {
		return model.PaymentNotice{}, invalid
	}
	id := reply.PaymentID.String()
	if id != "" {
		for _, ch := range id {
			if ch < '0' || ch > '9' {
				return model.PaymentNotice{}, invalid
			}
		}
		if len(id) > 100 || strings.Trim(id, "0") == "" {
			return model.PaymentNotice{}, invalid
		}
	}
	if reply.Status == "success" && (id == "" || (reply.Result != "" && reply.Result != "ok")) {
		return model.PaymentNotice{}, invalid
	}
	var completed time.Time
	if reply.Status == "success" && reply.EndDate != "" {
		ms, err := reply.EndDate.Int64()
		if err != nil || ms <= 0 {
			return model.PaymentNotice{}, invalid
		}
		completed = time.UnixMilli(ms).UTC()
		if completed.Year() > 9999 {
			return model.PaymentNotice{}, invalid
		}
	}
	return model.PaymentNotice{PaymentAttempt: model.PaymentAttempt{Reference: reply.OrderID, Amount: amount},
		Status: reply.Status, Currency: reply.Currency, PaymentID: id, CompletedAt: completed}, nil
}

func (c *Client) Status(ctx context.Context, reference string) (model.PaymentNotice, error) {
	f, err := c.form(request{Action: "status", OrderID: reference})
	if err != nil {
		return model.PaymentNotice{}, err
	}
	values := url.Values{"data": {f.Data}, "signature": {f.Signature}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, statusURL, strings.NewReader(values.Encode()))
	if err != nil {
		return model.PaymentNotice{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return model.PaymentNotice{}, ErrGateway
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.PaymentNotice{}, ErrGateway
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil || len(body) > maxResponse {
		return model.PaymentNotice{}, ErrGateway
	}
	notice, err := c.parse(body)
	if err != nil || notice.Reference != reference {
		return model.PaymentNotice{}, ErrGateway
	}
	return notice, nil
}
