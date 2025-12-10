terraform {
  required_version = ">= 1.5.0"
  
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.23.0"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.11.0"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "~> 3.20.0"
    }
  }

  backend "s3" {
    bucket         = "agentic-gateway-tf-state"
    key            = "production/terraform.tfstate"
    region         = "us-east-1"
    encrypt        = true
    dynamodb_table = "terraform-state-lock"
  }
}

provider "aws" {
  region = var.aws_region
}

provider "kubernetes" {
  host                   = module.eks.cluster_endpoint
  cluster_ca_certificate = base64decode(module.eks.cluster_certificate_authority_data)
  token                  = data.aws_eks_cluster_auth.this.token
}

provider "helm" {
  kubernetes {
    host                   = module.eks.cluster_endpoint
    cluster_ca_certificate = base64decode(module.eks.cluster_certificate_authority_data)
    token                  = data.aws_eks_cluster_auth.this.token
  }
}

# VPC and Networking
module "vpc" {
  source = "./modules/network"

  vpc_cidr            = var.vpc_cidr
  azs                 = var.availability_zones
  private_subnet_cidr = var.private_subnet_cidr
  public_subnet_cidr  = var.public_subnet_cidr
}

# EKS Cluster
module "eks" {
  source = "./modules/k8s"

  cluster_name    = var.cluster_name
  vpc_id          = module.vpc.vpc_id
  private_subnets = module.vpc.private_subnets
  public_subnets  = module.vpc.public_subnets
  node_groups     = var.node_groups
}

# Database
module "mysql" {
  source = "./modules/mysql"

  vpc_id          = module.vpc.vpc_id
  subnets         = module.vpc.private_subnets
  instance_class  = var.db_instance_class
  allocated_storage = var.db_allocated_storage
  database_name   = var.database_name
  username        = var.db_username
  backup_retention_period = var.db_backup_retention
  multi_az        = var.db_multi_az
}

# Redis Cache
module "redis" {
  source = "./modules/redis"

  vpc_id         = module.vpc.vpc_id
  subnets        = module.vpc.private_subnets
  node_type      = var.redis_node_type
  num_cache_nodes = var.redis_num_nodes
  engine_version = var.redis_version
}

# Monitoring
module "monitoring" {
  source = "./modules/monitoring"

  cluster_name = var.cluster_name
  vpc_id       = module.vpc.vpc_id
  subnets      = module.vpc.private_subnets
}

# Vault for secrets management
module "vault" {
  source = "./modules/vault"

  vpc_id     = module.vpc.vpc_id
  subnets    = module.vpc.private_subnets
  cluster_id = module.eks.cluster_id
}