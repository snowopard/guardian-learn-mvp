package agent_gateway.field_security

import future.keywords.in

# Field masking based on user role and sensitivity
mask_fields(input) = output if {
    entity_fields := allowed_fields_for_entity[input.intent.entity]
    user_role := input.user.role
    
    # Get sensitive fields for this entity
    sensitive_fields := sensitive_fields_for_entity[input.intent.entity]
    
    # Filter out sensitive fields for non-admin roles
    output_fields := [field | 
        field := input.intent.fields[_]
        field in entity_fields
        not (user_role != "admin" and field in sensitive_fields)
    ]
    
    output := {"fields": output_fields}
}

# Sensitive fields per entity (should be masked for non-admins)
sensitive_fields_for_entity := {
    "users": {"password_hash", "ssn", "credit_card", "phone_number", "address"},
    "orders": {"credit_card_number", "cvv", "billing_address"},
    "patients": {"ssn", "medical_record_number", "diagnosis_codes", "treatment_history"},
    "employees": {"salary", "social_security", "home_address", "bank_account"}
}

# Data redaction policies
redact_data(row, entity, user_role) = redacted_row if {
    # Apply field-level redaction
    redacted_row := {field: value |
        some field, value
        row[field] = value
        not should_redact(field, entity, user_role)
    }
    
    # Apply pattern-based redaction
    redacted_row := {k: redact_value(v, k, entity) | 
        some k, v
        redacted_row[k] = v
    }
}

should_redact(field, entity, user_role) if {
    user_role != "admin"
    field in sensitive_fields_for_entity[entity]
}

# Pattern-based redaction
redact_value(value, field, entity) = masked if {
    # Email addresses
    contains(field, "email")
    masked := regex.replace("^([^@]+)@", value, "***@")
} else = masked if {
    # Phone numbers
    contains(field, "phone")
    masked := regex.replace("\\d(?:\\d{4})$", value, "****$1")
} else = masked if {
    # Credit cards
    contains(field, "card") or contains(field, "credit")
    masked := regex.replace("\\b\\d{12}(\\d{4})\\b", value, "************$1")
} else = masked if {
    # SSN
    contains(field, "ssn") or contains(field, "social")
    masked := regex.replace("\\b\\d{3}-\\d{2}-(\\d{4})\\b", value, "***-**-$1")
} else = value

# Field validation for compliance
validate_compliance_fields(intent) = compliance_errors if {
    entity := intent.entity
    
    # HIPAA compliance for medical data
    compliance_errors := [
        "PHI field access requires audit logging"
        | intent.entity in {"patients", "medical_records"}
          some field
          field := intent.fields[_]
          field in phi_fields[entity]
    ] if {
        intent.entity in {"patients", "medical_records"}
    }
    
    # PCI DSS compliance
    compliance_errors := [
        "PCI DSS: Full credit card number access requires encryption"
        | some field
          field := intent.fields[_]
          field in {"credit_card_number", "card_number"}
    ] if {
        some field
        field := intent.fields[_]
        field in {"credit_card_number", "card_number"}
    }
}

phi_fields := {
    "patients": {"ssn", "medical_record_number", "diagnosis", "treatment", "insurance_id"},
    "medical_records": {"patient_ssn", "diagnosis_codes", "lab_results", "prescriptions"}
}