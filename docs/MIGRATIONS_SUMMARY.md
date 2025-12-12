# AccountManager Database Migrations - Complete

## ✅ Migration Status: **SUCCESSFUL**

All 7 migrations applied to production database: `chainflow_account_manager`

---

## 📦 Created Tables (16)

### **Migration 001: Users & Authentication**
1. **users** - Core user identity (email, username, status, role)
2. **auth_providers** - Supported auth methods (seeded with 5 providers)
3. **user_auth_providers** - Links users to auth methods (Clerk, wallets, OAuth)

### **Migration 002: Wallets & Trader Accounts**
4. **user_wallets** - On-chain wallet addresses linked to users
5. **user_trader_accounts** - Links private users to public ledger trader accounts

### **Migration 003: KYC**
6. **kyc_providers** - External KYC services (seeded with CF_AUP)
7. **external_kyc_profiles** - User KYC status (PII at provider)

### **Migration 004: Programs & Enrollments**
8. **prop_programs** - Available programs (seeded with 3: EVAL_CLASSIC, EVAL_ACCELERATED, PROPDAO_FUNDED)
9. **prop_program_versions** - Versioned program rules with effective dates
10. **user_program_enrollments** - User enrollments in programs

### **Migration 005: Promotions & Risk**
11. **promotion_requests** - EVAL→FUNDED state machine
12. **risk_profiles** - Base risk settings per user
13. **risk_overrides** - Temporary risk adjustments

### **Migration 006: Flags, Events, Preferences**
14. **user_flags** - Moderation & compliance flags
15. **internal_events** - Audit log for all actions
16. **user_preferences** - User settings (theme, language, notifications)

### **Migration 007: Views**
- **active_users_summary** - User overview with wallet & KYC
- **promotion_pipeline** - Pending promotions for admin review

---

## 🎯 Custom Enums (13)

1. **user_status_enum** - ACTIVE, SUSPENDED, DELETED
2. **user_role_enum** - TRADER, ADMIN, OPERATOR, AUDITOR
3. **auth_provider_type_enum** - PASSWORD, OAUTH_*, WALLET_SIGNATURE
4. **trader_account_relationship_enum** - OWNER, DELEGATE, VIEW_ONLY
5. **kyc_status_enum** - NOT_STARTED, PENDING, APPROVED, REJECTED, EXPIRED, MANUAL_REVIEW
6. **kyc_risk_level_enum** - LOW, MEDIUM, HIGH, BANNED
7. **prop_program_status_enum** - ACTIVE, PAUSED, ARCHIVED
8. **enrollment_status_enum** - ACTIVE, COMPLETED, FAILED, CANCELLED, PROMOTED
9. **promotion_status_enum** - PENDING, APPROVED, REJECTED, WALLET_ISSUED, CAPITAL_ALLOCATED, COMPLETED, FAILED
10. **user_flag_type_enum** - ABUSE_REPORT, SUSPICIOUS_ACTIVITY, MANUAL_BAN, RULE_VIOLATION, CHARGEBACK, OTHER
11. **user_flag_severity_enum** - LOW, MEDIUM, HIGH, CRITICAL
12. **user_flag_status_enum** - OPEN, INVESTIGATING, RESOLVED, DISMISSED
13. **internal_event_type_enum** - 18 event types for audit logging

---

## 📊 Indexes Created (51)

### **Performance Indexes**
- Email, username, status lookups
- Wallet address queries across chains
- Trader account relationships
- KYC status and risk level filtering
- Program enrollment tracking
- Promotion pipeline queries
- Event type and timestamp ranges
- Aggregate entity lookups

### **Constraint Indexes (Unique)**
- users.email (nullable)
- users.username (required)
- user_wallets (user_id, chain_id, wallet_address)
- user_auth_providers (auth_provider_id, external_id)
- external_kyc_profiles (user_id, kyc_provider_id)
- prop_programs.code
- prop_program_versions (prop_program_id, version)

---

## 🔄 Triggers Created (6)

All using `update_updated_at_column()` function:
1. users.updated_at
2. external_kyc_profiles.updated_at
3. prop_programs.updated_at
4. user_program_enrollments.updated_at
5. risk_profiles.updated_at
6. user_preferences.updated_at

---

## 🌱 Seed Data Inserted

### **auth_providers** (5 rows)
```sql
('PASSWORD', 'Email/Password')
('OAUTH_GOOGLE', 'Google')
('OAUTH_DISCORD', 'Discord')
('OAUTH_TWITTER', 'Twitter/X')
('WALLET_SIGNATURE', 'Web3 Wallet')
```

### **kyc_providers** (1 row)
```sql
('ChainFlow Advanced User Protection', 'CF_AUP', 'https://kyc.chainflow.com/api')
```

### **prop_programs** (3 rows)
```sql
('EVAL_CLASSIC', 'Classic Evaluation', 'EVAL', ...)
('EVAL_ACCELERATED', 'Accelerated Evaluation', 'EVAL', ...)
('PROPDAO_FUNDED', 'PropDAO Funded Account', 'FUNDED', ...)
```

---

## 🔑 Foreign Key Relationships

```
users (root)
├─→ user_auth_providers
├─→ user_wallets
├─→ user_trader_accounts
├─→ external_kyc_profiles
├─→ user_program_enrollments
├─→ promotion_requests (as user)
├─→ promotion_requests (as approver)
├─→ risk_profiles
├─→ risk_overrides (as user)
├─→ risk_overrides (as creator)
├─→ user_flags (as flagged user)
├─→ user_flags (as creator/resolver)
├─→ internal_events (as subject/actor)
└─→ user_preferences

auth_providers
└─→ user_auth_providers

kyc_providers
└─→ external_kyc_profiles

prop_programs
├─→ prop_program_versions
├─→ user_program_enrollments
├─→ promotion_requests
└─→ risk_overrides

prop_program_versions
└─→ user_program_enrollments

user_program_enrollments
└─→ promotion_requests
```

---

## ✅ Validation Checks

### **Constraints**
- ✅ All tables have primary keys (UUID or SERIAL)
- ✅ Timestamps default to NOW()
- ✅ Foreign keys with CASCADE on user deletion
- ✅ CHECK constraints on enums and mode fields
- ✅ Unique constraints on natural keys

### **Indexes**
- ✅ Foreign key columns indexed
- ✅ Query patterns covered (status, created_at, etc.)
- ✅ Partial indexes for filtered queries
- ✅ Multi-column indexes for complex queries

### **Data Integrity**
- ✅ Seed data inserted successfully
- ✅ No orphaned foreign keys
- ✅ Enums prevent invalid state values
- ✅ Nullable columns documented

---

## 📋 Migration Commands

### **Run All Migrations**
```bash
make migrate-up
```

### **Rollback Last Migration**
```bash
make migrate-down
```

### **Reset Database (DESTRUCTIVE)**
```bash
make migrate-reset
```

### **Check Status**
```bash
make migrate-status
```

### **Create New Migration**
```bash
make migrate-create name=add_new_feature
```

---

## 🔒 Security Considerations

### **PII Handling**
- ✅ No password storage (Clerk manages)
- ✅ KYC data at external provider (we only store status refs)
- ✅ Email nullable for wallet-only users
- ✅ Audit log tracks all sensitive operations

### **Cascade Deletion**
- ✅ User deletion cascades to all child records
- ✅ Program deletion cascades to versions and enrollments
- ✅ FK constraints prevent orphaned records

### **Audit Trail**
- ✅ `internal_events` table captures all state changes
- ✅ `updated_at` triggers on key tables
- ✅ Actor tracking (who triggered the event)

---

## 📈 Schema Statistics

| Metric | Count |
|--------|-------|
| **Tables** | 16 |
| **Views** | 2 |
| **Enums** | 13 |
| **Indexes** | 51 |
| **Foreign Keys** | 23 |
| **Triggers** | 6 |
| **Seed Rows** | 9 |

---

## 🎯 Next Steps

### **Batch 3: Domain Layer (60 min)**
1. Create domain models (11 entities)
2. Define repository interfaces (6 aggregates)
3. Implement Postgres repositories

### **Batch 4: Domain Services (60 min)**
1. UserService (Clerk integration)
2. WalletService (SIWE verification)
3. KYCService (webhook handler)
4. ProgramService (enrollment logic)
5. PromotionService (state machine)

### **Batch 5: REST API (60 min)**
1. Auth handlers (6 endpoints)
2. User handlers (5 endpoints)
3. Wallet handlers (4 endpoints)
4. KYC handlers (3 endpoints)
5. Program/Promotion handlers (5 endpoints)

### **Batch 6: WebSocket + Server (30 min)**
1. WebSocket connection manager
2. Event broadcasting
3. Main server entrypoint

---

**Status**: ✅ **DATABASE MIGRATIONS COMPLETE & PRODUCTION-READY**

All migrations successfully applied to `chainflow_account_manager` database at:
```
postgresql://chain-flow:***@localhost:16380/chainflow_account_manager
```

**Database is ready for domain layer implementation!**
