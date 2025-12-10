-- Migration: Create audit logs tables
-- Version: 2
-- Description: Add audit logs and compliance tables

-- Create audit_logs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id VARCHAR(36) PRIMARY KEY,
    event_id VARCHAR(100) NOT NULL UNIQUE,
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
    
    INDEX idx_audit_user_id (user_id),
    INDEX idx_audit_created_at (created_at),
    INDEX idx_audit_success (success),
    INDEX idx_audit_sql_hash (sql_hash),
    INDEX idx_audit_event_id (event_id),
    INDEX idx_audit_session_id (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create compliance_reports table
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
    INDEX idx_compliance_status (status),
    INDEX idx_compliance_generated (generated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create query_cache table
CREATE TABLE IF NOT EXISTS query_cache (
    cache_key VARCHAR(255) PRIMARY KEY,
    query_hash VARCHAR(64) NOT NULL,
    result JSON NOT NULL,
    entity VARCHAR(100) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    hit_count INT DEFAULT 0,
    last_accessed TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_cache_expires (expires_at),
    INDEX idx_cache_entity (entity),
    INDEX idx_cache_user (user_id),
    INDEX idx_cache_query_hash (query_hash),
    INDEX idx_cache_last_accessed (last_accessed)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create rate_limits table
CREATE TABLE IF NOT EXISTS rate_limits (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    endpoint VARCHAR(100) NOT NULL,
    request_count INT DEFAULT 0,
    last_request TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    reset_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE KEY idx_rate_limit_unique (user_id, endpoint),
    INDEX idx_rate_limit_reset (reset_time),
    INDEX idx_rate_limit_user (user_id),
    INDEX idx_rate_limit_endpoint (endpoint)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create policies table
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
    INDEX idx_policies_active (is_active),
    INDEX idx_policies_version (version),
    INDEX idx_policies_created_by (created_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create schema_migrations table to track migrations
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(50) PRIMARY KEY,
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert initial policies
INSERT INTO policies (id, name, policy_type, rego_policy, description) VALUES
(
    UUID(),
    'intent_authorization',
    'authorization',
    'package agent_gateway.intent_auth

import future.keywords.in

default allow := false

allow if {
    input.intent.action == "query"
    input.intent.entity in {"users", "orders", "products", "audit_logs"}
    input.intent.limit <= 1000
    count(input.intent.fields) <= 20
}

allow if {
    input.intent.action == "aggregate"
    input.user.role == "admin"
    input.intent.entity in {"orders", "products"}
}',
    'Basic intent authorization policy'
),
(
    UUID(),
    'rate_limiting',
    'rate_limit',
    'package agent_gateway.rate_limit

default allow := false

allow if {
    input.user.role == "admin"
    input.request_count < 1000
}

allow if {
    input.user.role == "ai_agent"
    input.request_count < 100
}

allow if {
    input.user.role == "analyst"
    input.request_count < 500
}',
    'Rate limiting based on user role'
);

-- Insert migration record
INSERT INTO schema_migrations (version) VALUES ('002_create_audit_logs');