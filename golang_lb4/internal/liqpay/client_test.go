package liqpay

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"golang_lb4/internal/model"
)

func testClient() *Client { return NewClient("sandbox_test", "sandbox_unit", "https://shop.example") }

func TestSignatureAndTampering(t *testing.T) {
	c := testClient()
	if got := c.signature("data-sample"); got != "9NKySniMwnhay34sunTIDoHabk133ikNoajgFIodfpA=" {
		t.Fatal(got)
	}
	data := base64.StdEncoding.EncodeToString([]byte(successJSON))
	n, err := c.Verify(data, c.signature(data))
	if err != nil || n.PaymentID != "9007199254740993" || n.Amount != 1234 || n.CompletedAt.UnixMilli() != 1715598023416 {
		t.Fatalf("%+v %v", n, err)
	}
	if _, err = c.Verify(data+"A", c.signature(data)); !errors.Is(err, model.ErrPaymentInvalid) {
		t.Fatal("змінені дані пройшли перевірку")
	}
}

const successJSON = `{"public_key":"sandbox_test","action":"pay","order_id":"ref-1","status":"success","result":"ok","amount":"12.34","currency":"UAH","payment_id":9007199254740993,"end_date":"1715598023416"}`

func TestCheckoutPayload(t *testing.T) {
	c := testClient()
	f, err := c.Checkout(42, model.PaymentAttempt{Reference: "attempt", Amount: 199})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(f.Data)
	if err != nil {
		t.Fatal(err)
	}
	var r request
	if err = json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	if r.Amount != "1.99" || r.Version != 7 || r.Action != "pay" || r.OrderID != "attempt" || r.PublicKey != c.public || r.Currency != "UAH" ||
		r.ServerURL != "https://shop.example/payments/callback" || r.ResultURL != "https://shop.example/orders/42" || c.signature(f.Data) != f.Signature {
		t.Fatal(r)
	}
	for _, keys := range [][2]string{{"", ""}, {"live", "sandbox_x"}, {"sandbox_x", "live"}} {
		c = NewClient(keys[0], keys[1], "http://localhost")
		if _, err = c.Checkout(42, model.PaymentAttempt{}); !errors.Is(err, ErrUnavailable) {
			t.Fatal("дозволено нетестову пару ключів")
		}
	}
}

func TestInvalidNoticeFields(t *testing.T) {
	c := testClient()
	for _, replace := range [][2]string{
		{"sandbox_test", "sandbox_other"}, {`"pay"`, `"hold"`}, {"UAH", "USD"}, {"12.34", "12.345"}, {"12.34", "0"}, {"9007199254740993", "null"}, {`"ok"`, `"error"`},
	} {
		data := base64.StdEncoding.EncodeToString([]byte(strings.Replace(successJSON, replace[0], replace[1], 1)))
		if _, err := c.Verify(data, c.signature(data)); !errors.Is(err, model.ErrPaymentInvalid) {
			t.Fatal(replace, err)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStatusChecksRequestedAttempt(t *testing.T) {
	c := testClient()
	c.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != "POST" || req.URL.String() != statusURL {
			t.Fatal(req.Method, req.URL)
		}
		if err := req.ParseForm(); err != nil {
			t.Fatal(err)
		}
		data := req.PostForm.Get("data")
		if c.signature(data) != req.PostForm.Get("signature") {
			t.Fatal("помилка підпису запиту")
		}
		raw, _ := base64.StdEncoding.DecodeString(data)
		var payload request
		if json.Unmarshal(raw, &payload) != nil || payload.Action != "status" || payload.Version != 7 {
			t.Fatal(string(raw))
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(successJSON))}, nil
	})
	if _, err := c.Status(context.Background(), "ref-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Status(context.Background(), "ref-2"); !errors.Is(err, ErrGateway) {
		t.Fatal("прийнято статус іншої спроби")
	}
}
