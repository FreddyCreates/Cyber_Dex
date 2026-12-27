# Release ledger

| Surface | Status | Evidence / limitation |
|---|---|---|
| Go route engine | PARTIAL | Local race-enabled tests use in-process HTTP RPC fixtures; real chain responses unverified. |
| Wallet swap flow | PARTIAL | Source only; npm dependencies unavailable in build environment. Read-only by default. |
| Solidity executor | PARTIAL | Contract and three fixture tests written; compiler/Foundry absent. |
| MEV protection | PARTIAL | Bounded execution and private submission source; no live relay proof. Wallet RPC cannot be verified. |
| Order book | PARTIAL | Hyperliquid documented REST adapter; local fixture tests; no live feed proof. |
| Sub-second routing | PARTIAL | Parallel quote engine and measured latency output; no real network p50/p95 evidence. |
| Deployment | PARTIAL | Local launch instructions; no hosted service or deployed contract. |

Go tests validate canonical block binding, ranking, integer minimum-output rounding, malformed ABI rejection, same-asset rejection, stale reference book and missing RPC. All fixtures are tests only, no runtime fallback. No live funds or transactions. The first version uses V2 exact-in, not Uniswap V3 despite CYBER_DEX_V3 product name. Future work: V3/v4/Curve adapters and gas-adjusted split optimization; websocket depth and trades; signed intent orderbook; dedicated Sepolia/fork tests; independent contract audit; private relay certification; receipt persistence and reconciliation; deployment rate limits, metrics and load tests. No assurance of profits, safety or MEV prevention.

Official integration references:
- https://developers.uniswap.org/docs/protocols/v2/deployments
- https://docs.flashbots.net/flashbots-protect/overview
- https://hyperliquid.gitbook.io/Hyperliquid-docs/for-developers/api/info-endpoint
- Sushi V2 router address: https://etherscan.io/address/0xd9e1ce17f2641f24ae83637ab66a2cca9c378b9f (verify deployed bytecode and router behavior before enablement).

## 0.2 evidence
Go 1.23.2: `go test -race ./...`, `go vet ./...` and `go build` passed after the split routing changes. Five top-level Go tests include split input conservation, same-block binding, expected gross-output improvement in a fixture and gas-aware rank reversal for WETH. Tests use local HTTP fixtures only. Solidity atomic split and three additional contract tests are source-only: no compiler/Foundry. Next split comparison panel source-only: dependency build not certified. Split route is explicitly non-executable in the UI. No private relay, testnet or mainnet transactions executed. No GitHub repository was discoverable via the connected app, and repository creation is unavailable there; standalone source remains the canonical working copy.

## Canonical Cyber_Dex main ad495fd1 review candidate (2026-12-27)

Go race tests, vet and build passed; Node split-proof tests and Next production build passed with wallet execution disabled. The tests use synthetic fixtures only and verify that wrong factory, absent pair, overlapping pairs, mismatching token identity, stale block and malformed wire data never yield split comparisons. Separate read-only Ethereum public RPC calls observed each configured router returning its expected factory at its own canonical block. They were not a shared-block full quote. The actual local health endpoint returned process-ready; the public trial RPC full /v1/split request returned HTTP 503, so live liquidity/routing remains PARTIAL, not certified. No wallet, approval, relay, fund transfer, deployment, or GitHub write. V3/V4 remain unsupported.

Independent presentation review: split responses are projected into validated safe display fields; malformed provider ranking objects cannot become React children, non-WETH plans never carry net-WETH fields, telemetry is bounded, and analytics/ranking are recomputed. Four Node tests pass. The final production build was exercised at both 390×844 and 1280×844 with a local synthetic backend: valid proof admits both routes, hostile display metadata cannot crash the desk, legacy proof removes split rows, and Review & sign remains disabled. These browser checks are not live-provider certification.
