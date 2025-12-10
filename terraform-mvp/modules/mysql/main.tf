resource "aws_db_subnet_group" "agentic_db" {
  name       = "${var.environment}-agentic-db-subnet-group"
  subnet_ids = var.subnets
  
  tags = merge(var.tags, {
    Name = "${var.environment}-agentic-db-subnet-group"
  })
}

resource "aws_db_instance" "main" {
  identifier = "${var.environment}-agentic-db"
  
  engine         = "mysql"
  engine_version = "8.0.33"
  instance_class = var.instance_class
  
  allocated_storage     = var.allocated_storage
  storage_type         = "gp3"
  storage_encrypted    = true
  kms_key_id          = var.kms_key_arn
  
  db_name  = var.database_name
  username = var.username
  password = random_password.db_password.result
  
  vpc_security_group_ids = [aws_security_group.db.id]
  db_subnet_group_name   = aws_db_subnet_group.agentic_db.name
  
  parameter_group_name = aws_db_parameter_group.agentic_db.name
  option_group_name    = aws_db_option_group.agentic_db.name
  
  backup_retention_period = var.backup_retention_period
  backup_window          = "03:00-04:00"
  maintenance_window     = "sun:04:00-sun:05:00"
  
  multi_az               = var.multi_az
  publicly_accessible    = false
  deletion_protection    = var.deletion_protection
  
  enabled_cloudwatch_logs_exports = ["audit", "error", "general", "slowquery"]
  
  performance_insights_enabled = true
  performance_insights_retention_period = 7
  
  monitoring_interval = 60
  monitoring_role_arn = aws_iam_role.rds_monitoring.arn
  
  skip_final_snapshot = var.skip_final_snapshot
  final_snapshot_identifier = "${var.environment}-agentic-db-final-snapshot"
  
  apply_immediately = false
  
  tags = merge(var.tags, {
    Name = "${var.environment}-agentic-db"
  })
}

resource "aws_db_parameter_group" "agentic_db" {
  name   = "${var.environment}-agentic-db-params"
  family = "mysql8.0"
  
  parameter {
    name  = "character_set_server"
    value = "utf8mb4"
  }
  
  parameter {
    name  = "collation_server"
    value = "utf8mb4_unicode_ci"
  }
  
  parameter {
    name  = "log_bin_trust_function_creators"
    value = "1"
  }
  
  parameter {
    name  = "slow_query_log"
    value = "1"
  }
  
  parameter {
    name  = "long_query_time"
    value = "2"
  }
  
  tags = merge(var.tags, {
    Name = "${var.environment}-agentic-db-params"
  })
}

resource "aws_security_group" "db" {
  name        = "${var.environment}-agentic-db-sg"
  description = "Security group for Agentic Gateway database"
  vpc_id      = var.vpc_id
  
  ingress {
    description = "MySQL from gateway"
    from_port   = 3306
    to_port     = 3306
    protocol    = "tcp"
    security_groups = [var.gateway_security_group_id]
  }
  
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
  
  tags = merge(var.tags, {
    Name = "${var.environment}-agentic-db-sg"
  })
}

resource "random_password" "db_password" {
  length           = 32
  special          = true
  override_special = "!#$%&*()-_=+[]{}<>:?"
}

resource "aws_ssm_parameter" "db_password" {
  name        = "/${var.environment}/agentic-gateway/db/password"
  description = "Agentic Gateway database password"
  type        = "SecureString"
  value       = random_password.db_password.result
  
  tags = merge(var.tags, {
    Name = "${var.environment}-agentic-db-password"
  })
}