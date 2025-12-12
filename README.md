# AccountManager

[![CI](https://github.com/paxeer-network/account-manager/actions/workflows/ci.yml/badge.svg)](https://github.com/paxeer-network/account-manager/actions/workflows/ci.yml)
[![Security](https://github.com/paxeer-network/account-manager/actions/workflows/security.yml/badge.svg)](https://github.com/paxeer-network/account-manager/actions/workflows/security.yml)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE.md)
[![codecov](https://codecov.io/gh/paxeer-network/account-manager/branch/main/graph/badge.svg)](https://codecov.io/gh/paxeer-network/account-manager)

User authentication, profile management, wallet linking, KYC integration, and program enrollment for the ChainFlow PropDAO trading platform.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Key Features](#key-features)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Configuration](#configuration)
- [Testing](#testing)
- [Deployment](#deployment)
- [Security](#security)
- [Monitoring](#monitoring)
- [Contributing](#contributing)
- [License](#license)

## Overview

AccountManager is a user-facing service providing identity and access management capabilities:

| Feature | Description |
|---------|-------------|
| **Multi-Provider Authentication** | Email/password (via Clerk), OAuth (Google, Discord, Twitter), Web3 wallet (SIWE) |
| **User Management** | Profile, preferences, roles, and status management |
| **Wallet Linking** | Connect multiple wallet addresses across chains |
| **KYC Integration** | External KYC provider integration via webhooks |
| **Program Enrollment** | EVAL and FUNDED program participation |
| **Promotion Flow** | EVAL to FUNDED state machine with KYC/risk verification |
| **WebSocket Support** | Real-time account updates and notifications |

## Architecture

```
AccountManager/
├── cmd/
│   ├── server/         # HTTP + WebSocket server entrypoint
│   └── migrate/        # Database migration runner
├── internal/
│   ├── api/            # REST API handlers, middleware, routes
│   ├── websocket/      # WebSocket server & connection management
│   ├── domain/         # Business logic (models, services, repositories)
│   ├── infrastructure/ # Postgres implementations
│   └── config/         # Configuration management
├── migrations/         # SQL schema migrations
├── pkg/errors/         # RFC 7807 error handling
└── scripts/            # Migration & utility scripts
```

## Key Features

### Authentication
- **Clerk Integration**: Managed authentication with email/password, OAuth providers
- **Web3 Wallet Auth**: Sign-In with Ethereum (SIWE) for decentralized users
- **JWT Tokens**: Stateless authentication with refresh tokens
- **Multi-Factor**: Support for multiple auth methods per user

### User Management
- **User Profiles**: Username, email, role, status management
- **Preferences**: Theme, language, timezone, notifications
- **Audit Logging**: All user actions tracked in `internal_events`

### Wallet Management
- **Multi-Chain**: Support for multiple chains (Paxeer, Ethereum, etc.)
- **Primary Wallet**: Designate primary wallet for payouts
- **SIWE Verification**: Cryptographic proof of wallet ownership

### KYC Integration
- **External Provider**: ChainFlow Advanced User Protection
- **Webhook Updates**: Real-time status updates from KYC provider
- **Risk Levels**: LOW, MEDIUM, HIGH, BANNED
- **Verification Levels**: None (0), Basic (1), Enhanced (2)

### Program Enrollment
- **EVAL Programs**: No-fee synthetic trading evaluation
- **FUNDED Programs**: Real capital on-chain trading
- **Version Management**: Program rules versioned with effective dates
- **Status Tracking**: ACTIVE, COMPLETED, FAILED, CANCELLED, PROMOTED

### Promotion Flow
- **EVAL→FUNDED**: Multi-step promotion from evaluation to funded account
- **KYC Verification**: Automated KYC check before promotion
- **Risk Approval**: Risk team review and approval
- **Smart Wallet Issuance**: Restricted smart wallet creation on Paxeer
- **Capital Allocation**: On-chain capital deposit to smart wallet
- **Status Machine**: PENDING → APPROVED → WALLET_ISSUED → CAPITAL_ALLOCATED → COMPLETED

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 16+
- Clerk Account (for authentication)
- Paxeer Network Access (for smart wallet issuance)

### 1. Setup Environment
```bash
cp .env.example .env
# Edit .env with your:
# - Database URL
# - Clerk API keys
# - Paxeer deployer private key
```

### 2. Run Migrations
```bash
make migrate-up
```

### 3. Build & Run
```bash
make build
./build/server
```

Server starts on `http://localhost:8001`

## API Documentation

### Base URL
```
http://localhost:8001/api/v1
```

### Authentication Endpoints

**Register User:**
```bash
POST /auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "username": "trader123",
  "password": "SecurePass123!",
  "referral_code": "FRIEND2024"
}
```

**Login:**
```bash
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Wallet Challenge (SIWE):**
```bash
POST /auth/wallet/challenge
Content-Type: application/json

{
  "wallet_address": "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
  "chain_id": 229
}
```

**Verify Wallet Signature:**
```bash
POST /auth/wallet/verify
Content-Type: application/json

{
  "wallet_address": "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
  "signature": "0x...",
  "message": "chainflow.com wants you to sign in..."
}
```

### User Endpoints

**Get Current User:**
```bash
GET /users/me
Authorization: Bearer <token>
```

**Update Profile:**
```bash
PUT /users/me
Authorization: Bearer <token>
Content-Type: application/json

{
  "username": "newusername",
  "email": "newemail@example.com"
}
```

### Wallet Endpoints

**Link Wallet:**
```bash
POST /wallets
Authorization: Bearer <token>
Content-Type: application/json

{
  "chain_id": 229,
  "wallet_address": "0x...",
  "signature": "0x...",
  "message": "..."
}
```

**List Wallets:**
```bash
GET /wallets
Authorization: Bearer <token>
```

### KYC Endpoints

**Initiate KYC:**
```bash
POST /kyc/initiate
Authorization: Bearer <token>
```

**KYC Status:**
```bash
GET /kyc/status
Authorization: Bearer <token>
```

**KYC Webhook (External Provider):**
```bash
POST /kyc/webhook
X-KYC-Signature: <hmac-signature>
Content-Type: application/json

{
  "external_ref": "kyc_123456",
  "status": "APPROVED",
  "risk_level": "LOW",
  "verification_level": 2
}
```

### Program Endpoints

**List Programs:**
```bash
GET /programs
```

**Enroll in Program:**
```bash
POST /programs/{program_id}/enroll
Authorization: Bearer <token>
Idempotency-Key: <uuid>
```

### Promotion Endpoints

**Request Promotion:**
```bash
POST /promotions/request
Authorization: Bearer <token>
Idempotency-Key: <uuid>
Content-Type: application/json

{
  "from_enrollment_id": "uuid",
  "to_program_id": "uuid"
}
```

**Approve Promotion (Admin):**
```bash
POST /promotions/{id}/approve
Authorization: Bearer <admin-token>
```

## Database Schema

11 tables across 10 domains:

1. **users** - Core user identity
2. **auth_providers** - Supported auth methods
3. **user_auth_providers** - User→Auth method links
4. **user_wallets** - Linked wallet addresses
5. **user_trader_accounts** - Links to public ledger trader accounts
6. **kyc_providers** - Supported KYC providers
7. **external_kyc_profiles** - KYC status per user
8. **prop_programs** - Available programs (EVAL, FUNDED)
9. **prop_program_versions** - Versioned program rules
10. **user_program_enrollments** - User enrollments
11. **promotion_requests** - EVAL→FUNDED promotions
12. **risk_profiles** - User-specific risk settings
13. **risk_overrides** - Temporary risk adjustments
14. **user_flags** - Moderation & abuse reports
15. **internal_events** - Audit log
16. **user_preferences** - User settings

## Configuration

See `.env.example` for all configuration options.

**Critical Settings:**
- `CLERK_SECRET_KEY` - Required for Clerk authentication
- `PAXEER_DEPLOYER_PRIVATE_KEY` - Required for smart wallet issuance
- `KYC_WEBHOOK_SECRET` - Validates KYC webhook signatures
- `JWT_SECRET` - Signs JWT tokens (rotate regularly)

## Testing

```bash
# Run all tests
make test

# Integration tests
make test-integration

# With coverage
go test -v -race -coverprofile=coverage.out ./...
```

## Deployment

### Build for Production
```bash
CGO_ENABLED=0 GOOS=linux go build -o build/server ./cmd/server
```

### Docker
```bash
docker build -t chainflow/accountmanager:latest .
docker run -p 8001:8001 --env-file .env chainflow/accountmanager:latest
```

## Security

- **Clerk Auth**: Managed authentication with industry-standard security
- **JWT Tokens**: Short-lived access tokens (24h), long-lived refresh (7d)
- **SIWE**: Cryptographic wallet verification via ECDSA signatures
- **KYC Integration**: External provider for identity verification
- **Webhook Signatures**: HMAC validation for KYC webhooks
- **Rate Limiting**: 100 req/s default (configurable)
- **CORS**: Whitelist-based origin validation
- **Audit Logging**: All user actions logged to `internal_events`

## Monitoring

### Health Check
```bash
GET /health
```

### WebSocket Connection
```bash
ws://localhost:8001/ws?token=<jwt>
```

### Metrics
(TODO: Implement Prometheus metrics)

## Service Integration

### SystemManager
- Reads feature flags for gradual rollouts
- Registers itself for health monitoring

### PublicLedger
- Reads trader account data for display
- Links private users to public trading accounts

### TradingEngine
- Provides user context for order validation
- Enrollments determine available markets/leverage

### RiskEngine
- Risk profiles inform position limits
- KYC status affects risk tier

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE.md](LICENSE.md) file for details.

## Related Documentation

| Document | Description |
|----------|-------------|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Contribution guidelines |
| [SECURITY.md](SECURITY.md) | Security policy and vulnerability reporting |
| [CHANGELOG.md](CHANGELOG.md) | Version history and release notes |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Community guidelines |
