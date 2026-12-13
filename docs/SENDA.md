# SENDA integration
Senda's Liquify module consumes GET /v1/split via a server-side authenticated HTTPS connection. Set CYBER_API_KEY to a strong private secret, ETH_RPC_URL to a trusted Ethereum mainnet RPC, and CYBER_LISTEN as appropriate behind TLS ingress. Never publish the API without a key and rate-limited TLS ingress. With no key the server is intended only for loopback local development. Health is process-only and does not prove provider availability. Set matching SENDA_CYBER_KEY, SENDA_CYBER_ORIGIN and SENDA_CYBER_ENABLED=true in Senda's server environment. The quote service has no signing keys and does not execute trades. Senda's Solana execution remains independent.

Senda integration: https://github.com/ItsNotAILABS/Senda/pull/85

GET /v1/split supports gasPriceWei=auto (Ethereum eth_gasPrice, validated chain ID) or a positive decimal wei assumption. Responses add gasSource and assumedGasPriceWei. Gas units remain estimates, and fees for approval transactions are excluded. No fallback on unavailable gas or RPC. Raw provider errors are not returned to callers.
