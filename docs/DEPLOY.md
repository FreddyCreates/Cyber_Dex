# Deploy CYBER quote service

This deploys a read-only Ethereum quote service, not a wallet or settlement service. The container listens on port 8081 and requires a private API key for a non-loopback listener. Use a secret manager for CYBER_API_KEY and ETH_RPC_URL. Put it behind authenticated rate-limited HTTPS ingress. Do not embed either secret in an image or browser bundle. The /health endpoint checks process readiness only.

Build from repository root: docker build -t cyber-dex .
Run with CYBER_API_KEY and ETH_RPC_URL injected from the deployment environment. For local testing bind port 8081 to 127.0.0.1 only. Configure the Senda backend with SENDA_CYBER_ORIGIN, SENDA_CYBER_KEY, and SENDA_CYBER_ENABLED=true after the service is reviewed.

Validate GET /health then an authenticated GET /v1/split?input=USDC&output=WETH&amount=1000000&slippageBps=50&gasPriceWei=auto. Require chainId=1 in baseline, a fresh canonical block reference, executable=false, gasSource=eth_gasPrice, and consistent route sums. Check unauthenticated /v1/split returns 401. Quote success requires actual RPC access; a healthy process alone proves nothing about Ethereum connectivity.

Release gates: exact-source local Go checks passed for commit 74e38b8212a7e98bc747a86f9838d04c0b2be511; container build, remote provider connectivity and Senda application build remain to be certified. No transaction is submitted by these checks. No deployment or paid service provisioning was performed.
