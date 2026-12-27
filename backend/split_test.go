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

func TestSplitQuote(t *testing.T) {
	now := time.Now()
	hash := "0x" + strings.Repeat("a", 64)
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
			v = map[string]string{"number": "0x1", "hash": hash, "timestamp": "0x" + big.NewInt(now.Unix()).Text(16)}
		case "eth_call":
			var call map[string]string
			json.Unmarshal(q.Params[0], &call)
			var tag map[string]any
			json.Unmarshal(q.Params[1], &tag)
			if tag["blockHash"] != hash || tag["requireCanonical"] != true {
				t.Error("unbound block")
			}
			if value, ok := identityFixture(call["to"], call["data"], ""); ok {
				v = value
				break
			}
			data := call["data"]
			n := (len(data)-10)/64 - 3
			a, _ := new(big.Int).SetString(data[10:74], 16)
			out := new(big.Int).Mul(a, big.NewInt(3))
			out.Sub(out, new(big.Int).Div(new(big.Int).Mul(a, a), big.NewInt(1000)))
			v = "0x" + word(big.NewInt(32)) + word(big.NewInt(int64(n))) + word(a)
			for i := 1; i < n; i++ {
				v = v.(string) + word(out)
			}
		default:
			t.Error(q.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"result": v})
	}))
	defer srv.Close()
	q, e := splitQuote(context.Background(), RPC{srv.URL, srv.Client()}, "WETH", "USDC", "1000", 50, "1000000000", now)
	if e != nil {
		t.Fatal(e)
	}
	if q.PoolProof.Status != "verified-distinct" || q.PoolProof.IdentityReads != 10 || len(q.Plans) != 7 || q.Attempted != 6 || q.Failed != 0 || q.Executable || len(q.Plans[0].Legs) != 2 || q.Plans[0].AmountOut != "2500" {
		t.Fatalf("bad plans %+v", q)
	}
	for _, p := range q.Plans {
		sum := new(big.Int)
		for _, l := range p.Legs {
			x, _ := new(big.Int).SetString(l.AmountIn, 10)
			sum.Add(sum, x)
		}
		if sum.String() != "1000" {
			t.Fatal("input not conserved")
		}
	}
	q, e = splitQuote(context.Background(), RPC{srv.URL, srv.Client()}, "USDC", "WETH", "1000", 50, "1", now)
	if e != nil || len(q.Plans[0].Legs) != 1 || q.Plans[0].NetWETH == "" {
		t.Fatalf("gas rank %+v %v", q, e)
	}
	if _, e = splitQuote(context.Background(), RPC{}, "USDC", "WETH", "1000", 50, "0", now); e == nil {
		t.Fatal("accepted zero gas assumption")
	}
}
