package agent_gateway.intent_auth

import future.keywords.in

# Default decision
default allow := false

# Allow rules based on user role and intent
allow if {
    input.intent.action == "query"
    input.intent.entity in allowed_entities_for_role[input.user.role]
    within_query_limits(input.intent)
    safe_fields_only(input.intent)
}

# Entity allow-list per role
allowed_entities_for_role := {
    "ai_agent": ["users", "orders", "products"],
    "admin": ["users", "orders", "products", "audit_logs", "system_metrics"],
    "analyst": ["orders", "products", "sales_aggregates"],
    "viewer": ["products", "public_data"]
}

# Query limit enforcement
within_query_limits(intent) if {
    intent.limit <= 1000
    count(intent.fields) <= 20
    # Time range restriction for time-series data
    not has_time_range_violation(intent)
}

has_time_range_violation(intent) if {
    intent.entity == "audit_logs"
    intent.filters["timestamp_start"] != ""
    intent.filters["timestamp_end"] != ""
    # Limit to last 90 days for non-admins
    input.user.role != "admin"
    time.parse_rfc3339_ns(intent.filters["timestamp_start"]) < time.add_date(time.now_ns(), 0, -90, 0)
}

# Field-level security
safe_fields_only(intent) if {
    all_fields_allowed := {field | field := intent.fields[_]}
    all_fields_allowed - allowed_fields_for_entity[intent.entity] == set()
}

allowed_fields_for_entity := {
    "users": {"id", "name", "email", "created_at", "status"},
    "orders": {"id", "user_id", "amount", "status", "created_at", "product_id"},
    "products": {"id", "name", "price", "category", "stock", "created_at"},
    "audit_logs": {"id", "user_id", "action", "entity", "timestamp", "success"}
}