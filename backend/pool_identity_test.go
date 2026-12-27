package main

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var fixturePairs = []string{"0x00000000000000000000000000000000000000a1", "0x00000000000000000000000000000000000000b2"}

func abiAddress(a string) string { return "0x" + addressWord(a) }

// These are deliberately synthetic pair addresses for deterministic transport
// tests, not a runtime source of liquidity or deployment evidence.
func identityFixture(to, data, mode string) (string, bool) {
	if strings.HasPrefix(data, "0xd06ca61f") {
		return "", false
	}
	for i, v := range venues {
		factory := expectedFactories[v.Router]
		if to == v.Router && data == "0xc45a0155" {
			if i == 1 && mode == "wrong-factory" {
				return abiAddress(expectedFactories[venues[0].Router]), true
			}
			return abiAddress(factory), true
		}
		if to == factory && strings.HasPrefix(data, "0xe6a43905") {
			if len(data) != 10+128 {
				return "0x", true
			}
			a, b := "0x"+data[34:74], "0x"+data[98:138]
			if !(a == weth && b == usdc || a == usdc && b == weth) {
				return "0x", true
			}
			if i == 1 && mode == "zero-pair" {
				return abiAddress(zeroAddress), true
			}
			if i == 1 && mode == "same-pair" {
				return abiAddress(fixturePairs[0]), true
			}
			return abiAddress(fixturePairs[i]), true
		}
		if to == fixturePairs[i] {
			switch data {
			case "0xc45a0155":
				if mode == "bad-pair-factory" && i == 1 {
					return abiAddress(expectedFactories[venues[0].Router]), true
				}
				return abiAddress(factory), true
			case "0x0dfe1681":
				if mode == "bad-token" && i == 1 {
					return abiAddress(dai), true
				}
				return abiAddress(usdc), true
			case "0xd21220a7":
				if mode == "malformed" && i == 1 {
					return "0x", true
				}
				return abiAddress(weth), true
			}
		}
	}
	return "0x", true
}

func TestAddressWordStrict(t *testing.T) {
	if got, err := parseAddressWord(abiAddress(fixturePairs[0])); err != nil || got != fixturePairs[0] {
		t.Fatal(got, err)
	}
	for _, v := range []string{"0x", abiAddress(zeroAddress), "0x" + strings.Repeat("f", 64), "0x" + strings.Repeat("0", 63) + "z", abiAddress(fixturePairs[0]) + "00"} {
		if _, err := parseAddressWord(v); err == nil {
			t.Fatalf("accepted malformed or zero ABI address")
		}
	}
}

func TestSplitPoolAdmission(t *testing.T) {
	for _, mode := range []string{"", "wrong-factory", "zero-pair", "same-pair", "bad-pair-factory", "bad-token", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			now := time.Now()
			hash := "0x" + strings.Repeat("a", 64)
			var splitReads atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var q struct {
					Method string
					Params []json.RawMessage
				}
				if json.NewDecoder(r.Body).Decode(&q) != nil {
					w.WriteHeader(400)
					return
				}
				var value any
				switch q.Method {
				case "eth_chainId":
					value = "0x1"
				case "eth_getBlockByNumber":
					value = map[string]string{"number": "0x1", "hash": hash, "timestamp": "0x" + big.NewInt(now.Unix()).Text(16)}
				case "eth_call":
					var call map[string]string
					var tag map[string]any
					json.Unmarshal(q.Params[0], &call)
					json.Unmarshal(q.Params[1], &tag)
					if tag["blockHash"] != hash || tag["requireCanonical"] != true {
						t.Errorf("read not bound to canonical hash")
					}
					if v, ok := identityFixture(call["to"], call["data"], mode); ok {
						value = v
						break
					}
					data := call["data"]
					n := (len(data)-10)/64 - 3
					a, _ := new(big.Int).SetString(data[10:74], 16)
					if a.Cmp(big.NewInt(1000)) < 0 {
						splitReads.Add(1)
					}
					out := new(big.Int).Mul(a, big.NewInt(2))
					value = "0x" + word(big.NewInt(32)) + word(big.NewInt(int64(n))) + word(a)
					for i := 1; i < n; i++ {
						value = value.(string) + word(out)
					}
				default:
					t.Errorf("unexpected method %s", q.Method)
				}
				json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": value})
			}))
			defer srv.Close()
			api := protectAPI(handler(RPC{srv.URL, srv.Client()}, ""), "fixture-only-key")
			query := httptest.NewRequest("GET", "/v1/split?input=WETH&output=USDC&amount=1000&slippageBps=50&gasPriceWei=1000000000", nil)
			query.Header.Set("X-Cyber-Key", "fixture-only-key")
			response := httptest.NewRecorder()
			api.ServeHTTP(response, query)
			if response.Code != 200 {
				t.Fatalf("single routes must remain available: %d %s", response.Code, response.Body.String())
			}
			var got SplitQuote
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Executable || got.Baseline.BlockHash != hash || got.PoolProof.BlockHash != hash || got.Analytics.SinglePlans != 4 {
				t.Fatalf("bad invariant %+v", got)
			}
			if mode == "" {
				if got.PoolProof.Status != "verified-distinct" || got.Analytics.SplitPlans != 3 || got.Attempted != 6 || splitReads.Load() != 6 || got.PoolProof.IdentityReads != 10 {
					t.Fatalf("verified distinct pools not admitted %+v", got)
				}
				for i, p := range got.PoolProof.Pools {
					if p.Status != "verified" || p.Pool != fixturePairs[i] || p.Token0 != usdc || p.Token1 != weth {
						t.Fatalf("wrong proof %+v", p)
					}
				}
			} else {
				if got.PoolProof.Status == "verified-distinct" || got.Analytics.SplitPlans != 0 || got.Analytics.BestSplitGross != "" || got.Analytics.GrossDelta != "" || got.Attempted != 0 || splitReads.Load() != 0 {
					t.Fatalf("unverified split was admitted %+v", got)
				}
			}
		})
	}
}

func TestSplitInvalidCanonicalBlock(t *testing.T) {
	now := time.Now()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Method string }
		json.NewDecoder(r.Body).Decode(&q)
		var value any
		switch q.Method {
		case "eth_chainId":
			value = "0x1"
		case "eth_getBlockByNumber":
			value = map[string]string{"number": "0x1", "hash": "0x" + strings.Repeat("a", 64), "timestamp": "0x" + big.NewInt(now.Add(-time.Minute).Unix()).Text(16)}
		default:
			calls.Add(1)
		}
		json.NewEncoder(w).Encode(map[string]any{"result": value})
	}))
	defer srv.Close()
	if _, err := splitQuote(context.Background(), RPC{srv.URL, srv.Client()}, "WETH", "USDC", "1000", 50, "1", now); err == nil || calls.Load() != 0 {
		t.Fatal("stale block was used")
	}
}
