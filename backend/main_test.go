package main

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRouteQuote(t *testing.T) {
	now := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Method string
			Params []json.RawMessage
		}
		json.NewDecoder(r.Body).Decode(&q)
		var v any
		switch q.Method {
		case "eth_chainId":
			v = "0x1"
		case "eth_getBlockByNumber":
			v = map[string]string{"number": "0x1", "hash": "0x" + strings.Repeat("a", 64), "timestamp": "0x" + big.NewInt(now.Unix()).Text(16)}
		case "eth_call":
			var call map[string]string
			json.Unmarshal(q.Params[0], &call)
			var tag map[string]any
			json.Unmarshal(q.Params[1], &tag)
			if tag["requireCanonical"] != true {
				t.Error("unbound block")
			}
			n := (len(call["data"])-10)/64 - 3
			a := big.NewInt(1000)
			out := int64(2000)
			if call["to"] == venues[1].Router {
				out = 2100
			}
			v = "0x" + word(big.NewInt(32)) + word(big.NewInt(int64(n))) + word(a)
			for i := 1; i < n; i++ {
				v = v.(string) + word(big.NewInt(out))
			}
		default:
			t.Error(q.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"result": v})
	}))
	defer srv.Close()
	q, e := routeQuote(context.Background(), RPC{srv.URL, srv.Client()}, "WETH", "USDC", "1000", 50, now)
	if e != nil {
		t.Fatal(e)
	}
	if len(q.Routes) != 4 || q.Routes[0].Venue != "Sushi V2" || q.Routes[0].Min != "2089" || q.Failed != 0 {
		t.Fatalf("unexpected %+v", q)
	}
}
func TestReject(t *testing.T) {
	for _, s := range []string{"0x", "0x" + strings.Repeat("0", 256)} {
		if _, e := parseAmounts(s, 2, big.NewInt(1)); e == nil {
			t.Fatal("accepted bad response")
		}
	}
	if _, e := routeQuote(context.Background(), RPC{}, "WETH", "WETH", "1000", 50, time.Now()); e == nil {
		t.Fatal("accepted same asset")
	}
}
func TestBook(t *testing.T) {
	now := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Book{Coin: "ETH", Time: now.UnixMilli(), Levels: [][]Level{{{"1.01", "2", 1}}, {{"1.02", "3", 2}}}})
	}))
	defer srv.Close()
	b, e := readBook(context.Background(), srv.Client(), srv.URL, "ETH", now)
	if e != nil || b.Coin != "ETH" {
		t.Fatal(b, e)
	}
	if _, e = readBook(context.Background(), srv.Client(), srv.URL, "ETH", now.Add(time.Minute)); e == nil {
		t.Fatal("accepted stale data")
	}
}
func TestUnavailable(t *testing.T) {
	h := handler(RPC{HTTP: http.DefaultClient}, "")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/quote?input=WETH&output=USDC&amount=1&slippageBps=50", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
