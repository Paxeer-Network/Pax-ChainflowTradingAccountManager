-- =============================================================================
-- AccountManager: Views for Common Queries
-- =============================================================================

-- Active users summary
CREATE VIEW active_users_summary AS
SELECT 
    u.id AS user_id,
    u.username,
    u.email,
    u.role,
    uw.wallet_address AS primary_wallet,
    uw.chain_id AS primary_chain_id,
    ekp.status AS kyc_status,
    ekp.risk_level AS kyc_risk_level,
    COUNT(DISTINCT uta.trader_account_id) AS trader_account_count,
    u.created_at,
    u.last_login_at
FROM users u
LEFT JOIN user_wallets uw ON uw.user_id = u.id AND uw.is_primary = TRUE
LEFT JOIN external_kyc_profiles ekp ON ekp.user_id = u.id
LEFT JOIN user_trader_accounts uta ON uta.user_id = u.id
WHERE u.status = 'ACTIVE'
GROUP BY u.id, u.username, u.email, u.role, uw.wallet_address, uw.chain_id, 
         ekp.status, ekp.risk_level, u.created_at, u.last_login_at;

-- Promotion pipeline
CREATE VIEW promotion_pipeline AS
SELECT 
    pr.id AS promotion_request_id,
    u.username,
    u.email,
    pp_from.display_name AS from_program,
    pp_to.display_name AS to_program,
    pr.from_trader_account_id,
    pr.status,
    pr.kyc_verified,
    pr.risk_approved,
    pr.smart_wallet_address,
    pr.capital_allocated_amount,
    pr.created_at,
    pr.approved_at,
    pr.completed_at
FROM promotion_requests pr
JOIN users u ON u.id = pr.user_id
JOIN user_program_enrollments upe ON upe.id = pr.from_enrollment_id
JOIN prop_programs pp_from ON pp_from.id = upe.prop_program_id
JOIN prop_programs pp_to ON pp_to.id = pr.to_program_id
WHERE pr.status NOT IN ('COMPLETED', 'REJECTED')
ORDER BY pr.created_at DESC;
