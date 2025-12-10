-- Agentic Gateway Database Schema
-- Version: 1.0.0

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    full_name VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    tenant_id VARCHAR(36) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_users_tenant (tenant_id),
    INDEX idx_users_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS entities (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    allowed_roles JSON NOT NULL,
    allowed_fields JSON NOT NULL,
    max_query_limit INT DEFAULT 1000,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_entities_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS audit_logs (
    id VARCHAR(36) PRIMARY KEY,
    event_id VARCHAR(100) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    session_id VARCHAR(100),
    intent JSON NOT NULL,
    sql_hash VARCHAR(64) NOT NULL,
    sql_query TEXT,
    parameters JSON,
    rows_affected INT DEFAULT 0,
    duration_ms INT NOT NULL,
    success BOOLEAN DEFAULT FALSE,
    error_message TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_audit_user (user_id),
    INDEX idx_audit_created (created_at),
    INDEX idx_audit_success (success),
    INDEX idx_audit_sql_hash (sql_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS query_cache (
    cache_key VARCHAR(255) PRIMARY KEY,
    query_hash VARCHAR(64) NOT NULL,
    result JSON NOT NULL,
    entity VARCHAR(100) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    hit_count INT DEFAULT 0,
    INDEX idx_cache_expires (expires_at),
    INDEX idx_cache_entity (entity),
    INDEX idx_cache_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS rate_limits (
    user_id VARCHAR(36) NOT NULL,
    endpoint VARCHAR(100) NOT NULL,
    request_count INT DEFAULT 0,
    last_request TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    reset_time TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, endpoint),
    INDEX idx_rate_reset (reset_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS policies (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    policy_type VARCHAR(50) NOT NULL,
    rego_policy TEXT NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    version INT DEFAULT 1,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_policies_type (policy_type),
    INDEX idx_policies_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS compliance_reports (
    id VARCHAR(36) PRIMARY KEY,
    report_type VARCHAR(50) NOT NULL,
    period_start TIMESTAMP NOT NULL,
    period_end TIMESTAMP NOT NULL,
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    data JSON NOT NULL,
    summary TEXT,
    violations INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'generated',
    INDEX idx_compliance_type (report_type),
    INDEX idx_compliance_period (period_start, period_end),
    INDEX idx_compliance_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Initial Data
INSERT INTO entities (id, name, description, allowed_roles, allowed_fields, max_query_limit) VALUES
('users_entity', 'users', 'User information', '["admin", "ai_agent", "analyst"]', '["id", "email", "username", "full_name", "role", "created_at", "is_active"]', 1000),
('orders_entity', 'orders', 'Order information', '["admin", "ai_agent", "analyst"]', '["id", "user_id", "amount", "status", "created_at", "updated_at"]', 5000),
('products_entity', 'products', 'Product catalog', '["admin", "ai_agent", "analyst", "viewer"]', '["id", "name", "description", "price", "category", "stock", "created_at"]', 10000),
('audit_logs_entity', 'audit_logs', 'System audit logs', '["admin"]', '["id", "user_id", "intent", "sql_hash", "duration_ms", "success", "created_at"]', 100);

INSERT INTO policies (id, name, policy_type, rego_policy, description) VALUES
('intent_auth', 'Intent Authorization', 'authorization', 'package agent_gateway.intent_auth

default allow := false

allow if {
    input.intent.action == "query"
    input.intent.entity in {"users", "orders", "products", "audit_logs"}
    input.intent.limit <= 1000
    count(input.intent.fields) <= 20
}', 'Basic intent authorization policy'),
('rate_limit', 'Rate Limiting', 'rate_limit', 'package agent_gateway.rate_limit

default allow := true

allow if {
    input.request_count < 100
}', 'Default rate limiting policy');