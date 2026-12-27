package main

import (
	"context"
	"errors"
	"math/big"
	"sort"
	"sync"
	"time"
)

// Split only across independently identified V2 pools, with direct paths.
// Gas budgets are explicit estimates, not measured execution gas.
type SplitLeg struct {
	Venue     string   `json:"venue"`
	Router    string   `json:"router"`
	Path      []string `json:"path"`
	AmountIn  string   `json:"amountIn"`
	AmountOut string   `json:"amountOut"`
	MinOut    string   `json:"minOut"`
}
type SplitPlan struct {
	Legs       []SplitLeg `json:"legs"`
	AmountOut  string     `json:"amountOut"`
	MinOut     string     `json:"minOut"`
	GasUnits   uint64     `json:"estimatedGasUnits"`
	GasCostWei string     `json:"estimatedGasCostWei"`
	NetWETH    string     `json:"estimatedNetWeth,omitempty"`
}
type SplitQuote struct {
	PoolProof   SplitPoolProof `json:"poolProof"`
	Analytics   RouteAnalytics `json:"analytics"`
	Baseline    Quote          `json:"baseline"`
	Plans       []SplitPlan    `json:"plans"`
	GasPriceWei string         `json:"assumedGasPriceWei"`
	GasSource   string         `json:"gasSource"`
	Ranking     string         `json:"ranking"`
	Attempted   int            `json:"attemptedSplitReads"`
	Failed      int            `json:"failedSplitReads"`
	LatencyMs   int64          `json:"latencyMs"`
	Executable  bool           `json:"executable"`
}

func splitQuote(ctx context.Context, r RPC, in, out, amount string, bps int, gasPrice string, now time.Time) (SplitQuote, error) {
	started := time.Now()
	gasSource := "caller-assumption"
	if gasPrice == "auto" {
		var err error
		gasPrice, err = readGasPrice(ctx, r)
		if err != nil {
			return SplitQuote{}, err
		}
		gasSource = "eth_gasPrice"
	}
	gp, ok := new(big.Int).SetString(gasPrice, 10)
	if !ok || !decimal.MatchString(gasPrice) || gp.BitLen() > 64 {
		return SplitQuote{}, errors.New("invalid assumed gas price")
	}
	q, e := routeQuote(ctx, r, in, out, amount, bps, now)
	if e != nil {
		return SplitQuote{}, e
	}
	a, _ := new(big.Int).SetString(amount, 10)
	result := SplitQuote{Baseline: q, Plans: []SplitPlan{}, GasPriceWei: gasPrice, GasSource: gasSource, Ranking: "gross-output; gas in ETH separate", Executable: false}
	add := func(legs []SplitLeg, gas uint64) {
		total, min := new(big.Int), new(big.Int)
		for _, l := range legs {
			v, _ := new(big.Int).SetString(l.AmountOut, 10)
			m, _ := new(big.Int).SetString(l.MinOut, 10)
			total.Add(total, v)
			min.Add(min, m)
		}
		if total.BitLen() > 256 || min.Sign() <= 0 {
			return
		}
		cost := new(big.Int).Mul(gp, new(big.Int).SetUint64(gas))
		p := SplitPlan{Legs: legs, AmountOut: total.String(), MinOut: min.String(), GasUnits: gas, GasCostWei: cost.String()}
		if out == "WETH" {
			p.NetWETH = new(big.Int).Sub(total, cost).String()
		}
		result.Plans = append(result.Plans, p)
	}
	for _, route := range q.Routes {
		add([]SplitLeg{{route.Venue, route.Router, route.Path, amount, route.Out, route.Min}}, 150000+uint64(len(route.Path)-2)*65000)
	}
	type pair struct {
		index int
		side  int
		leg   SplitLeg
		ok    bool
	}
	ch := make(chan pair, 6)
	var wg sync.WaitGroup
	path := []string{tokens[in], tokens[out]}
	result.PoolProof = verifySplitPools(ctx, r, path, q.BlockHash)
	allocations := []int64{}
	if result.PoolProof.Status == "verified-distinct" {
		allocations = []int64{25, 50, 75}
	}
	for i, b := range allocations {
		left := new(big.Int).Div(new(big.Int).Mul(a, big.NewInt(b)), big.NewInt(100))
		right := new(big.Int).Sub(a, left)
		if left.Sign() == 0 || right.Sign() == 0 {
			continue
		}
		for side, n := range []*big.Int{left, right} {
			result.Attempted++
			wg.Add(1)
			go func(i, side int, n *big.Int) {
				defer wg.Done()
				p := pair{index: i, side: side}
				v := venues[side]
				var raw string
				if r.call(ctx, "eth_call", []any{map[string]string{"to": v.Router, "data": quoteData(n, path)}, map[string]any{"blockHash": q.BlockHash, "requireCanonical": true}}, &raw) == nil {
					o, err := parseAmounts(raw, 2, n)
					if err == nil {
						m := new(big.Int).Div(new(big.Int).Mul(o, big.NewInt(int64(10000-bps))), big.NewInt(10000))
						if m.Sign() > 0 {
							p.leg = SplitLeg{v.Name, v.Router, path, n.String(), o.String(), m.String()}
							p.ok = true
						}
					}
				}
				ch <- p
			}(i, side, n)
		}
	}
	wg.Wait()
	close(ch)
	var pairs [3][2]pair
	for p := range ch {
		pairs[p.index][p.side] = p
		if !p.ok {
			result.Failed++
		}
	}
	for _, p := range pairs {
		if p[0].ok && p[1].ok {
			add([]SplitLeg{p[0].leg, p[1].leg}, 340000)
		}
	}
	if out == "WETH" {
		result.Ranking = "estimated-net-WETH; assumed gas price and gas units, excludes approvals"
	}
	sort.SliceStable(result.Plans, func(i, j int) bool {
		a, b := result.Plans[i].AmountOut, result.Plans[j].AmountOut
		if out == "WETH" {
			a, b = result.Plans[i].NetWETH, result.Plans[j].NetWETH
		}
		x, _ := new(big.Int).SetString(a, 10)
		y, _ := new(big.Int).SetString(b, 10)
		return x.Cmp(y) > 0
	})
	if time.Since(started) > 20*time.Second {
		return SplitQuote{}, errors.New("quote expired during routing")
	}
	result.Analytics = summarizePlans(result.Plans)
	result.LatencyMs = time.Since(started).Milliseconds()
	return result, nil
}
