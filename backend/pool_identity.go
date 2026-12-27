package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
)

// Factories are anchored to the configured mainnet V2 routers. Uniswap's
// official deployment registry and the fixed routers' factory() calls agree.
// Sushi router's factory() was separately observed on Ethereum chain 1.
// These are identity allowlists, not guarantees of liquidity or execution.
var expectedFactories = map[string]string{
	"0x7a250d5630b4cf539739df2c5dacb4c659f2488d": "0x5c69bee701ef814a2b6a3edd4b1652cb9cc5aa6f",
	"0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f": "0xc0aee478e3658e2610c5f7a4a2e1777ce9e4f2ac",
}

const zeroAddress = "0x0000000000000000000000000000000000000000"

var exactAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

type PoolIdentity struct {
	Venue   string `json:"venue"`
	Router  string `json:"router"`
	Factory string `json:"factory,omitempty"`
	Pool    string `json:"pool,omitempty"`
	Token0  string `json:"token0,omitempty"`
	Token1  string `json:"token1,omitempty"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
}

type SplitPoolProof struct {
	Schema        string         `json:"schema"`
	BlockHash     string         `json:"blockHash"`
	Status        string         `json:"status"`
	Reason        string         `json:"reason,omitempty"`
	IdentityReads int            `json:"identityReads"`
	Pools         []PoolIdentity `json:"pools"`
}

// V2 address outputs are exactly one 32-byte ABI word, with high padding
// zero. A missing factory/pair (zero address) is never accepted.
func parseAddressWord(raw string) (string, error) {
	if len(raw) != 66 || !strings.HasPrefix(raw, "0x") || !hexword.MatchString(raw[2:]) ||
		raw[2:26] != strings.Repeat("0", 24) {
		return "", errors.New("invalid address ABI")
	}
	a := "0x" + strings.ToLower(raw[26:])
	if a == zeroAddress {
		return "", errors.New("zero address")
	}
	return a, nil
}

func addressWord(a string) string { return strings.Repeat("0", 24) + a[2:] }

func pinnedAddressCall(ctx context.Context, r RPC, to, data, hash string) (string, error) {
	var raw string
	if err := r.call(ctx, "eth_call", []any{map[string]string{"to": to, "data": data}, map[string]any{"blockHash": hash, "requireCanonical": true}}, &raw); err != nil {
		return "", err
	}
	return parseAddressWord(raw)
}

// Every identity call has exactly the same canonical block hash used for the
// route quotes. Never substitute latest, block number, or a different venue.
func verifyPoolIdentity(ctx context.Context, r RPC, v Venue, path []string, hash string) (p PoolIdentity, reads int) {
	p = PoolIdentity{Venue: v.Name, Router: v.Router, Status: "unavailable"}
	expected, exists := expectedFactories[v.Router]
	if !exists || len(path) != 2 || !exactAddress.MatchString(path[0]) || !exactAddress.MatchString(path[1]) || path[0] == path[1] {
		p.Status, p.Reason = "invalid", "unknown-router-or-token-pair"
		return
	}
	reads++
	factory, err := pinnedAddressCall(ctx, r, v.Router, "0xc45a0155", hash) // factory()
	if err != nil {
		p.Reason = "router-factory-unavailable"
		return
	}
	p.Factory = factory
	if factory != expected {
		p.Status, p.Reason = "invalid", "router-factory-mismatch"
		return
	}
	reads++
	pair, err := pinnedAddressCall(ctx, r, factory, "0xe6a43905"+addressWord(path[0])+addressWord(path[1]), hash) // getPair(address,address)
	if err != nil {
		p.Reason = "factory-pair-unavailable"
		return
	}
	p.Pool = pair
	if pair == factory || pair == v.Router || pair == path[0] || pair == path[1] {
		p.Status, p.Reason = "invalid", "invalid-pair-identity"
		return
	}
	// Three independent reads of the same pair and block. Bound concurrency to
	// the two configured venues and three exact ABI selectors.
	selectors := []string{"0xc45a0155", "0x0dfe1681", "0xd21220a7"} // factory(), token0(), token1()
	results := make([]string, len(selectors))
	errs := make([]error, len(selectors))
	var wg sync.WaitGroup
	reads += len(selectors)
	for i, selector := range selectors {
		wg.Add(1)
		go func(i int, selector string) {
			defer wg.Done()
			results[i], errs[i] = pinnedAddressCall(ctx, r, pair, selector, hash)
		}(i, selector)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			p.Reason = "pair-metadata-unavailable"
			return
		}
	}
	p.Token0, p.Token1 = results[1], results[2]
	first, second := path[0], path[1]
	if first > second {
		first, second = second, first
	}
	if results[0] != factory || p.Token0 != first || p.Token1 != second {
		p.Status, p.Reason = "invalid", "pair-factory-or-token-mismatch"
		return
	}
	p.Status, p.Reason = "verified", ""
	return
}

func verifySplitPools(ctx context.Context, r RPC, path []string, hash string) SplitPoolProof {
	proof := SplitPoolProof{Schema: "cyber.v2.split-pool-proof.v1", BlockHash: hash, Status: "unavailable", Pools: make([]PoolIdentity, len(venues))}
	counts := make([]int, len(venues))
	var wg sync.WaitGroup
	for i, v := range venues {
		wg.Add(1)
		go func(i int, v Venue) {
			defer wg.Done()
			proof.Pools[i], counts[i] = verifyPoolIdentity(ctx, r, v, path, hash)
		}(i, v)
	}
	wg.Wait()
	for _, n := range counts {
		proof.IdentityReads += n
	}
	if len(proof.Pools) != 2 {
		proof.Reason = "unsupported-venue-set"
		return proof
	}
	left, right := proof.Pools[0], proof.Pools[1]
	if left.Status != "verified" || right.Status != "verified" {
		proof.Reason = "both-pool-identities-required"
		if left.Status == "invalid" || right.Status == "invalid" {
			proof.Status = "invalid"
		}
		return proof
	}
	if left.Factory == right.Factory || left.Pool == right.Pool {
		proof.Status, proof.Reason = "overlap", "shared-factory-or-pool"
		return proof
	}
	proof.Status = "verified-distinct"
	return proof
}
