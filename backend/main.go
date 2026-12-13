package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const weth = "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"
const usdc = "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
const dai = "0x6b175474e89094c44da98b954eedeac495271d0f"

var tokens = map[string]string{"WETH": weth, "USDC": usdc, "DAI": dai}

type Venue struct {
	Name   string `json:"name"`
	Router string `json:"router"`
}

var venues = []Venue{{"Uniswap V2", "0x7a250d5630b4cf539739df2c5dacb4c659f2488d"}, {"Sushi V2", "0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f"}}
var decimal = regexp.MustCompile(`^[1-9][0-9]{0,77}$`)
var hexword = regexp.MustCompile(`^[0-9a-fA-F]+$`)

type RPC struct {
	URL  string
	HTTP *http.Client
}

func (r RPC) call(ctx context.Context, method string, params any, out any) error {
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	req, e := http.NewRequestWithContext(ctx, "POST", r.URL, bytes.NewReader(payload))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := r.HTTP.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("RPC unavailable")
	}
	var body struct {
		Result json.RawMessage
		Error  json.RawMessage
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); e != nil {
		return e
	}
	if len(body.Error) > 0 && string(body.Error) != "null" || len(body.Result) == 0 || string(body.Result) == "null" {
		return errors.New("RPC rejected")
	}
	return json.Unmarshal(body.Result, out)
}
func word(n *big.Int) string { return fmt.Sprintf("%064x", n) }
func quoteData(amount *big.Int, path []string) string {
	d := "0xd06ca61f" + word(amount) + word(big.NewInt(64)) + word(big.NewInt(int64(len(path))))
	for _, a := range path {
		d += strings.Repeat("0", 24) + a[2:]
	}
	return d
}
func parseAmounts(s string, n int, input *big.Int) (*big.Int, error) {
	if !strings.HasPrefix(s, "0x") || len(s) != 2+(2+n)*64 || !hexword.MatchString(s[2:]) {
		return nil, errors.New("invalid ABI result")
	}
	w := func(i int) *big.Int { x, _ := new(big.Int).SetString(s[2+i*64:2+(i+1)*64], 16); return x }
	if w(0).Cmp(big.NewInt(32)) != 0 || w(1).Cmp(big.NewInt(int64(n))) != 0 || w(2).Cmp(input) != 0 {
		return nil, errors.New("invalid ABI response")
	}
	for i := 2; i < 2+n; i++ {
		if w(i).Sign() <= 0 {
			return nil, errors.New("zero output")
		}
	}
	return w(n + 1), nil
}

type Route struct {
	Venue  string   `json:"venue"`
	Router string   `json:"router"`
	Path   []string `json:"path"`
	Out    string   `json:"amountOut"`
	Min    string   `json:"minOut"`
}
type Quote struct {
	Chain     int     `json:"chainId"`
	Block     string  `json:"block"`
	BlockHash string  `json:"blockHash"`
	At        int64   `json:"observedAt"`
	Expires   int64   `json:"expiresAt"`
	Input     string  `json:"input"`
	Output    string  `json:"output"`
	Amount    string  `json:"amountIn"`
	Slippage  int     `json:"slippageBps"`
	Routes    []Route `json:"routes"`
	Attempted int     `json:"attempted"`
	Failed    int     `json:"failed"`
	Latency   int64   `json:"latencyMs"`
}

func routeQuote(ctx context.Context, r RPC, in, out, amount string, bps int, now time.Time) (Quote, error) {
	start := time.Now()
	a, ok := new(big.Int).SetString(amount, 10)
	if !decimal.MatchString(amount) || !ok || a.Sign() <= 0 || a.BitLen() > 256 || tokens[in] == "" || tokens[out] == "" || in == out || bps < 1 || bps > 100 {
		return Quote{}, errors.New("invalid quote parameters")
	}
	var chain string
	if e := r.call(ctx, "eth_chainId", []any{}, &chain); e != nil || chain != "0x1" {
		return Quote{}, errors.New("Ethereum mainnet RPC required")
	}
	var block struct{ Number, Hash, Timestamp string }
	if e := r.call(ctx, "eth_getBlockByNumber", []any{"latest", false}, &block); e != nil {
		return Quote{}, e
	}
	stamp, e := strconv.ParseInt(strings.TrimPrefix(block.Timestamp, "0x"), 16, 64)
	if e != nil || stamp < now.Unix()-45 || stamp > now.Unix()+5 || !regexp.MustCompile(`^0x(?:0|[1-9a-fA-F][0-9a-fA-F]{0,15})package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const weth = "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"
const usdc = "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
const dai = "0x6b175474e89094c44da98b954eedeac495271d0f"

var tokens = map[string]string{"WETH": weth, "USDC": usdc, "DAI": dai}

type Venue struct {
	Name   string `json:"name"`
	Router string `json:"router"`
}

var venues = []Venue{{"Uniswap V2", "0x7a250d5630b4cf539739df2c5dacb4c659f2488d"}, {"Sushi V2", "0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f"}}
var decimal = regexp.MustCompile(`^[1-9][0-9]{0,77}$`)
var hexword = regexp.MustCompile(`^[0-9a-fA-F]+$`)

type RPC struct {
	URL  string
	HTTP *http.Client
}

func (r RPC) call(ctx context.Context, method string, params any, out any) error {
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	req, e := http.NewRequestWithContext(ctx, "POST", r.URL, bytes.NewReader(payload))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := r.HTTP.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("RPC unavailable")
	}
	var body struct {
		Result json.RawMessage
		Error  json.RawMessage
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); e != nil {
		return e
	}
	if len(body.Error) > 0 && string(body.Error) != "null" || len(body.Result) == 0 || string(body.Result) == "null" {
		return errors.New("RPC rejected")
	}
	return json.Unmarshal(body.Result, out)
}
func word(n *big.Int) string { return fmt.Sprintf("%064x", n) }
func quoteData(amount *big.Int, path []string) string {
	d := "0xd06ca61f" + word(amount) + word(big.NewInt(64)) + word(big.NewInt(int64(len(path))))
	for _, a := range path {
		d += strings.Repeat("0", 24) + a[2:]
	}
	return d
}
func parseAmounts(s string, n int, input *big.Int) (*big.Int, error) {
	if !strings.HasPrefix(s, "0x") || len(s) != 2+(2+n)*64 || !hexword.MatchString(s[2:]) {
		return nil, errors.New("invalid ABI result")
	}
	w := func(i int) *big.Int { x, _ := new(big.Int).SetString(s[2+i*64:2+(i+1)*64], 16); return x }
	if w(0).Cmp(big.NewInt(32)) != 0 || w(1).Cmp(big.NewInt(int64(n))) != 0 || w(2).Cmp(input) != 0 {
		return nil, errors.New("invalid ABI response")
	}
	for i := 2; i < 2+n; i++ {
		if w(i).Sign() <= 0 {
			return nil, errors.New("zero output")
		}
	}
	return w(n + 1), nil
}

type Route struct {
	Venue  string   `json:"venue"`
	Router string   `json:"router"`
	Path   []string `json:"path"`
	Out    string   `json:"amountOut"`
	Min    string   `json:"minOut"`
}
type Quote struct {
	Chain     int     `json:"chainId"`
	Block     string  `json:"block"`
	BlockHash string  `json:"blockHash"`
	At        int64   `json:"observedAt"`
	Expires   int64   `json:"expiresAt"`
	Input     string  `json:"input"`
	Output    string  `json:"output"`
	Amount    string  `json:"amountIn"`
	Slippage  int     `json:"slippageBps"`
	Routes    []Route `json:"routes"`
	Attempted int     `json:"attempted"`
	Failed    int     `json:"failed"`
	Latency   int64   `json:"latencyMs"`
}

func routeQuote(ctx context.Context, r RPC, in, out, amount string, bps int, now time.Time) (Quote, error) {
	start := time.Now()
	a, ok := new(big.Int).SetString(amount, 10)
	if !decimal.MatchString(amount) || !ok || a.Sign() <= 0 || a.BitLen() > 256 || tokens[in] == "" || tokens[out] == "" || in == out || bps < 1 || bps > 100 {
		return Quote{}, errors.New("invalid quote parameters")
	}
	var chain string
	if e := r.call(ctx, "eth_chainId", []any{}, &chain); e != nil || chain != "0x1" {
		return Quote{}, errors.New("Ethereum mainnet RPC required")
	}
	var block struct{ Number, Hash, Timestamp string }
	if e := r.call(ctx, "eth_getBlockByNumber", []any{"latest", false}, &block); e != nil {
		return Quote{}, e
	}
	stamp, e := strconv.ParseInt(strings.TrimPrefix(block.Timestamp, "0x"), 16, 64)
	if e != nil || stamp < now.Unix()-45 || stamp > now.Unix()+5 || ).MatchString(block.Number) || !regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`).MatchString(block.Hash) {
		return Quote{}, errors.New("stale or malformed block")
	}
	paths := [][]string{{tokens[in], tokens[out]}}
	for _, mid := range []string{weth, usdc, dai} {
		if mid != tokens[in] && mid != tokens[out] {
			paths = append(paths, []string{tokens[in], mid, tokens[out]})
		}
	}
	q := Quote{Chain: 1, Block: block.Number, BlockHash: block.Hash, At: now.Unix(), Expires: now.Unix() + 20, Input: in, Output: out, Amount: amount, Slippage: bps, Routes: []Route{}, Attempted: len(paths) * len(venues)}
	var wg sync.WaitGroup
	ch := make(chan Route, q.Attempted)
	for _, v := range venues {
		for _, p := range paths {
			wg.Add(1)
			go func(v Venue, p []string) {
				defer wg.Done()
				var raw string
				err := r.call(ctx, "eth_call", []any{map[string]string{"to": v.Router, "data": quoteData(a, p)}, map[string]any{"blockHash": block.Hash, "requireCanonical": true}}, &raw)
				if err != nil {
					return
				}
				out, err := parseAmounts(raw, len(p), a)
				if err != nil {
					return
				}
				min := new(big.Int).Mul(out, big.NewInt(int64(10000-bps)))
				min.Div(min, big.NewInt(10000))
				if min.Sign() == 0 {
					return
				}
				ch <- Route{v.Name, v.Router, p, out.String(), min.String()}
			}(v, p)
		}
	}
	wg.Wait()
	close(ch)
	for x := range ch {
		q.Routes = append(q.Routes, x)
	}
	q.Failed = q.Attempted - len(q.Routes)
	q.Latency = time.Since(start).Milliseconds()
	if len(q.Routes) == 0 {
		return Quote{}, errors.New("no successful route")
	}
	sort.Slice(q.Routes, func(i, j int) bool {
		a, _ := new(big.Int).SetString(q.Routes[i].Out, 10)
		b, _ := new(big.Int).SetString(q.Routes[j].Out, 10)
		if a.Cmp(b) == 0 {
			return q.Routes[i].Router+strings.Join(q.Routes[i].Path, "") < q.Routes[j].Router+strings.Join(q.Routes[j].Path, "")
		}
		return a.Cmp(b) > 0
	})
	return q, nil
}

type Level struct {
	Price  string `json:"px"`
	Size   string `json:"sz"`
	Orders int    `json:"n"`
}
type Book struct {
	Coin   string    `json:"coin"`
	Time   int64     `json:"time"`
	Levels [][]Level `json:"levels"`
	Venue  string    `json:"venue"`
}

var dec = regexp.MustCompile(`^[0-9]{1,24}(\.[0-9]{1,18})?$`)

func readBook(ctx context.Context, client *http.Client, url, coin string, now time.Time) (Book, error) {
	if coin != "ETH" && coin != "BTC" && coin != "SOL" {
		return Book{}, errors.New("invalid symbol")
	}
	payload, _ := json.Marshal(map[string]string{"type": "l2Book", "coin": coin})
	req, e := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if e != nil {
		return Book{}, e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return Book{}, e
	}
	defer res.Body.Close()
	var b Book
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&b) != nil || b.Coin != coin || b.Time < now.UnixMilli()-30000 || b.Time > now.UnixMilli()+5000 || len(b.Levels) != 2 {
		return Book{}, errors.New("invalid or stale book")
	}
	for _, side := range b.Levels {
		if len(side) > 20 {
			return Book{}, errors.New("invalid depth")
		}
		for _, l := range side {
			if !dec.MatchString(l.Price) || !dec.MatchString(l.Size) || l.Orders < 1 {
				return Book{}, errors.New("invalid level")
			}
			p, _ := new(big.Rat).SetString(l.Price)
			s, _ := new(big.Rat).SetString(l.Size)
			if p.Sign() <= 0 || s.Sign() <= 0 {
				return Book{}, errors.New("invalid level")
			}
		}
	}
	b.Venue = "Hyperliquid perpetuals (reference only)"
	return b, nil
}
func handler(r RPC, bookURL string) http.Handler {
	mux := http.NewServeMux()
	sem := make(chan struct{}, 16)
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, req *http.Request) {
		reply(w, 200, map[string]any{"status": "process-ready", "rpcConfigured": r.URL != ""})
	})
	mux.HandleFunc("GET /v1/quote", func(w http.ResponseWriter, req *http.Request) {
		if r.URL == "" {
			reply(w, 503, map[string]string{"error": "Ethereum RPC not configured"})
			return
		}
		p := req.URL.Query()
		bps, e := strconv.Atoi(p.Get("slippageBps"))
		if e != nil {
			reply(w, 400, map[string]string{"error": "invalid slippage"})
			return
		}
		ctx, cancel := context.WithTimeout(req.Context(), 4*time.Second)
		defer cancel()
		q, e := routeQuote(ctx, r, p.Get("input"), p.Get("output"), p.Get("amount"), bps, time.Now())
		if e != nil {
			reply(w, 503, map[string]string{"error": "quote unavailable or invalid request"})
			return
		}
		reply(w, 200, q)
	})
	mux.HandleFunc("GET /v1/split", func(w http.ResponseWriter, req *http.Request) {
		if r.URL == "" {
			reply(w, 503, map[string]string{"error": "Ethereum RPC not configured"})
			return
		}
		p := req.URL.Query()
		bps, e := strconv.Atoi(p.Get("slippageBps"))
		if e != nil {
			reply(w, 400, map[string]string{"error": "invalid slippage"})
			return
		}
		ctx, cancel := context.WithTimeout(req.Context(), 6*time.Second)
		defer cancel()
		q, e := splitQuote(ctx, r, p.Get("input"), p.Get("output"), p.Get("amount"), bps, p.Get("gasPriceWei"), time.Now())
		if e != nil {
			reply(w, 503, map[string]string{"error": "quote unavailable or invalid request"})
			return
		}
		reply(w, 200, q)
	})
	mux.HandleFunc("GET /v1/book", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
		defer cancel()
		b, e := readBook(ctx, r.HTTP, bookURL, req.URL.Query().Get("coin"), time.Now())
		if e != nil {
			reply(w, 503, map[string]string{"error": "reference book unavailable"})
			return
		}
		reply(w, 200, b)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			mux.ServeHTTP(w, req)
		default:
			reply(w, 503, map[string]string{"error": "gateway busy"})
		}
	})
}
func main() {
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	addr := os.Getenv("CYBER_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8081"
	}
	key := os.Getenv("CYBER_API_KEY")
	if key == "" && !strings.HasPrefix(addr, "127.0.0.1:") && !strings.HasPrefix(addr, "[::1]:") {
		log.Fatal("CYBER_API_KEY required for non-loopback listener")
	}
	srv := &http.Server{Addr: addr, Handler: protectAPI(handler(RPC{os.Getenv("ETH_RPC_URL"), client}, "https://api.hyperliquid.xyz/info"), key), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
