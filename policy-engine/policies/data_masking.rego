package agent_gateway.data_masking

import future.keywords.in

# Data masking rules for different field types
mask_data(row, entity, user_role) = masked_row if {
    # Apply field-level masking based on entity and user role
    masked_row := {field: mask_value(value, field, entity, user_role) |
        some field, value
        row[field] = value
    }
}

# Mask value based on field name and user role
mask_value(value, field, entity, user_role) = masked if {
    # Never mask for admin users
    user_role == "admin"
    masked := value
} else = masked if {
    # Email addresses - mask everything except domain
    contains(field, "email")
    masked := mask_email(value)
} else = masked if {
    # Phone numbers - mask middle digits
    contains(field, "phone")
    masked := mask_phone(value)
} else = masked if {
    # Credit card numbers - mask all but last 4 digits
    contains(field, "card") or contains(field, "credit")
    masked := mask_credit_card(value)
} else = masked if {
    # SSN - mask all but last 4 digits
    contains(field, "ssn") or contains(field, "social")
    masked := mask_ssn(value)
} else = masked if {
    # Password hashes - always mask completely
    contains(field, "password") or contains(field, "hash")
    masked := "********"
} else = masked if {
    # IP addresses - mask last octet
    contains(field, "ip")
    masked := mask_ip(value)
} else = masked if {
    # Dates - keep only year for non-admins (for privacy)
    user_role != "admin"
    is_date_field(field, entity)
    masked := mask_date(value)
} else = value

# Helper functions for specific masking patterns
mask_email(email) = masked if {
    parts := split(email, "@")
    count(parts) == 2
    local := parts[0]
    domain := parts[1]
    
    # Mask local part (e.g., j***@example.com)
    masked_local := concat("", [substring(local, 0, 1), "***"])
    masked := concat("@", [masked_local, domain])
} else = "***@***"

mask_phone(phone) = masked if {
    # Remove all non-digit characters
    digits := regex.replace("[^0-9]", phone, "")
    
    # Format: (***) ***-**** for US numbers
    count(digits) == 10
    area_code := substring(digits, 0, 3)
    prefix := substring(digits, 3, 6)
    line := substring(digits, 6, 10)
    
    masked := concat("", ["(", "***", ") ", "***", "-", line])
} else = "***-***-****"

mask_credit_card(card) = masked if {
    # Remove all non-digit characters
    digits := regex.replace("[^0-9]", card, "")
    
    # Show only last 4 digits
    count(digits) >= 4
    last_four := substring(digits, count(digits)-4, count(digits))
    masked := concat("", ["************", last_four])
} else = "************"

mask_ssn(ssn) = masked if {
    # Format: ***-**-1234
    digits := regex.replace("[^0-9]", ssn, "")
    
    count(digits) == 9
    last_four := substring(digits, 5, 9)
    masked := concat("", ["***-**-", last_four])
} else = "***-**-****"

mask_ip(ip) = masked if {
    parts := split(ip, ".")
    count(parts) == 4
    masked := concat(".", [parts[0], parts[1], parts[2], "***"])
} else = "***.***.***.***"

mask_date(date_str) = masked if {
    # Extract just the year from date
    year_match := regex.find_n("\\d{4}", date_str, 1)
    count(year_match) > 0
    masked := concat("-", [year_match[0], "**", "**"])
} else = "****-**-**"

# Determine if a field contains date information
is_date_field(field, entity) if {
    date_fields := date_field_mapping[entity]
    field in date_fields
}

date_field_mapping := {
    "users": {"created_at", "updated_at", "birth_date", "last_login"},
    "orders": {"created_at", "updated_at", "shipped_date", "delivery_date"},
    "patients": {"birth_date", "admission_date", "discharge_date", "last_visit"},
    "audit_logs": {"timestamp", "created_at"}
}

# Field-level access control for sensitive data
has_field_access(field, entity, user_role) if {
    # Admin can access all fields
    user_role == "admin"
} else if {
    # Check if field is allowed for this user role
    allowed_fields := field_access_rules[entity][user_role]
    field in allowed_fields
}

field_access_rules := {
    "users": {
        "ai_agent": {"id", "name", "email", "created_at"},
        "analyst": {"id", "name", "email", "created_at", "last_login"},
        "viewer": {"id", "name"}
    },
    "orders": {
        "ai_agent": {"id", "user_id", "amount", "status", "created_at"},
        "analyst": {"id", "user_id", "amount", "status", "created_at", "updated_at"},
        "viewer": {"id", "amount", "status"}
    },
    "patients": {
        "ai_agent": {"id", "name", "age", "gender"},
        "analyst": {"id", "name", "age", "gender", "admission_date"},
        "viewer": {"id", "name"}
    }
}

# Compliance check for data exports
validate_data_export(intent, user_role) = violations if {
    violations := [
        msg |
        msg := export_violations[intent.entity][_]
        not has_export_permission(intent, user_role)
    ]
}

has_export_permission(intent, user_role) if {
    # Large data exports require admin approval
    intent.limit <= max_export_limit[user_role]
    intent.fields == allowed_export_fields[intent.entity]
}

max_export_limit := {
    "admin": 10000,
    "ai_agent": 1000,
    "analyst": 5000,
    "viewer": 100
}

export_violations := {
    "users": [
        "Bulk user data export requires admin approval",
        "Cannot export sensitive user fields without proper authorization"
    ],
    "patients": [
        "PHI data export requires HIPAA compliance check",
        "Medical record exports require clinical authorization"
    ],
    "orders": [
        "Bulk order data export requires finance department approval"
    ]
}