package main

import (
 "context"
 "errors"
 "math/big"
 "regexp"
)

var gasHex = regexp.MustCompile(`^0x[1-9a-fA-F][0-9a-fA-F]{0,15}$`)

// Gas is a node estimate, not a guaranteed execution price.
func readGasPrice(ctx context.Context, r RPC) (string, error) {
 var chain, raw string
 if r.call(ctx, "eth_chainId", []any{}, &chain) != nil || chain != "0x1" {
  return "", errors.New("Ethereum mainnet RPC required")
 }
 if r.call(ctx, "eth_gasPrice", []any{}, &raw) != nil || !gasHex.MatchString(raw) {
  return "", errors.New("gas estimate unavailable")
 }
 price, ok := new(big.Int).SetString(raw[2:],16)
 if !ok || price.Sign() <= 0 || price.BitLen() > 64 {
  return "", errors.New("invalid gas estimate")
 }
 return price.String(),nil
}
