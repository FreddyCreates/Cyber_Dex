# CYBER_DEX_V3

A new EVM exchange engineering release, not a reconstruction of verified 2023 source. Go routing, Next.js / Ethers v6 wallet desk, optional Solidity exact-in executor, and an owner-operated Flashbots submission tool.

## Run locally

Requirements: Go 1.23+, Node 22, npm, trusted Ethereum mainnet JSON-RPC. Set `ETH_RPC_URL` in the backend shell. Without it the quote route returns 503. The frontend defaults to **read only**; enabling wallet writes requires explicitly setting `NEXT_PUBLIC_ENABLE_EXECUTION=YES` before building. Do not enable for customer funds before independent audit and testnet/fork verification. No backend wallet or seed required.

```bash
cd backend
go test -race ./...
go run .
# separate terminal
cd web
npm install
npm run dev
```

Open http://localhost:3000. For a remote deployment set `CYBER_BACKEND_URL` to the private Go service URL. No RPC credential goes into the browser. `go build ./...` compiles the backend. `forge test` at the project root runs the optional Solidity contract fixture tests when Foundry is installed. The web desk uses direct established router calls, not the optional undeployed CyberRouter contract.

## APIs
- `GET /v1/quote?input=WETH&output=USDC&amount=100000000000000000&slippageBps=50`: raw integer input, 1–100 bps slippage. Ethereum chain 1 only, direct and one-hop V2 paths across Uniswap V2 and Sushi V2. Every read is pinned to the same canonical block hash (EIP-1898 required). Rank by gross output, not gas-adjusted value. Report all candidate failures, 20-second quote expiry and measured request latency. See /v1/split for split routing. V3/V4 pools are not supported yet.
- `GET /v1/book?coin=ETH`: Hyperliquid L2 snapshots, distinct read-only perpetuals reference, not spot execution liquidity. Reject stale/malformed data. Frontend refreshes every four seconds; not a streaming CLOB.
- `GET /health`: process status only, not upstream readiness.

## Security and execution
Exact token approvals; partial preexisting approval must be cleared separately. Wallet signs every approval and swap. Requote after approval. Validate chain, route, amount, minimum output, token balance, account identity and expiry; simulate and estimate gas; track transaction hash and distinguish mined from finality. The optional immutable Solidity executor has allowlisted routers/tokens, no privileged withdrawal, exact allowance reset, balance-delta checks and reentrancy guard. It is not audited or deployed. Native ETH, fee-on-transfer tokens and arbitrary assets are intentionally excluded. The UI cannot verify injected wallet RPC privacy. Flashbots Protect is an optional wallet setup, not a guarantee. The owner-only `web/scripts/private-submit.mjs` accepts an externally signed exact-in swap, validates chain/router/recipient/deadline/gas, simulates via trusted read RPC (which sees calldata), and forwards only to Flashbots Protect, never a public broadcast fallback. Requires explicit matching `CYBER_CONFIRM_PRIVATE_HASH`. A relay acceptance is not execution. No automated trading.

## Evidence
See docs/RELEASE.md for exact verification and blockers. No real funds moved. No deployment or historical 2023 performance claim.

## Routing expansion — 0.2
`GET /v1/split` accepts the same inputs as `/v1/quote` plus `gasPriceWei` (positive integer, caller assumption). It compares single-venue paths and direct two-venue allocations of 25/75, 50/50 and 75/25 at the baseline canonical block. Two-venue candidates are admitted only when both known routers report their expected factories, the factories resolve distinct nonzero direct pools, and each pair reports its exact factory and sorted token addresses, all at the same canonical block hash. Otherwise only single-route comparisons survive. The additive poolProof object reports the evidence schema, status, blockHash, read count and per-pool identity; it is provider evidence, not an execution guarantee. It exposes per-leg amount/minimum and conserves integer input exactly. For WETH output it ranks by estimated net WETH after estimated ETH gas, otherwise gross output with separate gas. Assumed gas budgets exclude approvals and are not measured execution fees. The Next desk includes a separate comparison panel, never sends split orders. An optional atomic two-leg executor is in Solidity source, with per-leg and combined minimums; it must be independently compiled, tested, deployed and verified before use. No frontend activation or funds moved.

## Commercial routing analytics

Split responses now include best single versus best split gross output, signed improvement in raw output units and basis points, and WETH net-output deltas after estimated gas. Missing split candidates remain absent, not zero. These are comparisons of quoted plans, not realized savings or guaranteed execution. SENDA can consume this service through its commercial gateway. See [deployment](docs/DEPLOY.md) and [SENDA integration](docs/SENDA.md).
