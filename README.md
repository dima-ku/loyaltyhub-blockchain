# LoyaltyHub Blockchain

A local Ethereum MVP for a shared loyalty program. Partners award whole LT for purchases. To redeem LT, an active partner submits the customer's signed authorization on-chain. The contract burns the LT and records the gross amount each issuer owes the partner that granted the discount. Each LT is worth a discount of 1 RUB.

## Quick start

You need Node.js 22 or later and npm. The lockfile pins the Anvil version.

```sh
npm ci
npm test
npm run demo
```

The demo deploys the contracts to a temporary network. Partners A, B, and C award the customer 80, 40, and 20 LT respectively. The customer redeems 100 LT at B using 70 LT from A, 15 LT from B, and 15 LT from C. The customer has 40 LT left. A owes B 70 RUB, C owes B 15 RUB, and B owes itself zero.

To connect the Go backend, start the network and leave it running.

```sh
npm run chain
```

In a second terminal, run the deployment from the same directory.

```sh
npm run deploy
```

The default RPC endpoint is `http://127.0.0.1:8545` and the chain ID is `31337`. If the port is in use, set the same `LOYALTYHUB_PORT` in both terminals. The deployment script writes contract addresses and deployment transaction hashes to `deployments/local.json`. Anvil keeps state in memory and provides test accounts. Use this network for local development.

The integration guide covers the ABI, signatures, workflows, and transaction reconciliation. [Go backend integration guide](BACKEND.md)
