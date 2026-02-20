## x402 basic-go

Reference: https://github.com/coinbase/x402

## Usage

```bash
go mod tidy
```

## Environment

```
// .env
FACILITATOR_URL=https://www.x402.org/facilitator
EVM_PAYEE_ADDRESS=<your-wallet-address>
```

Notes: use www not a non-www

```bash
// Correct
FACILITATOR_URL=https://www.x402.org/facilitator

// Wrong
FACILITATOR_URL=https://x402.org/facilitator
```
