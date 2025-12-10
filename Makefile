.PHONY: help build test deploy clean

# Variables
GO=go
DOCKER=docker
DOCKER_COMPOSE=docker-compose
KUBECTL=kubectl
HELM=helm
TF=terraform

# Colors
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

help:
	@echo "Available targets:"
	@echo "  build           - Build all services"
	@echo "  test            - Run tests"
	@echo "  lint            - Run linters"
	@echo "  security        - Run security scans"
	@echo "  dev-up          - Start development environment"
	@echo "  dev-down        - Stop development environment"
	@echo "  deploy-dev      - Deploy to development"
	@echo "  deploy-staging  - Deploy to staging"
	@echo "  deploy-prod     - Deploy to production"
	@echo "  clean           - Clean build artifacts"

build:
	@echo "${GREEN}Building all services...${NC}"
	$(MAKE) -C gateway-api build
	$(MAKE) -C policy-engine build
	$(MAKE) -C audit-logger build
	cd dashboard && npm run build

test:
	@echo "${GREEN}Running tests...${NC}"
	$(MAKE) -C gateway-api test
	$(MAKE) -C policy-engine test
	$(MAKE) -C audit-logger test
	cd dashboard && npm test

lint:
	@echo "${GREEN}Running linters...${NC}"
	cd gateway-api && golangci-lint run
	cd policy-engine && golangci-lint run
	cd audit-logger && golangci-lint run
	cd dashboard && npm run lint

security:
	@echo "${GREEN}Running security scans...${NC}"
	cd gateway-api && gosec ./...
	cd policy-engine && gosec ./...
	cd audit-logger && gosec ./...
	cd dashboard && npm audit

dev-up:
	@echo "${GREEN}Starting development environment...${NC}"
	$(DOCKER_COMPOSE) -f docker-compose.dev.yml up -d

dev-down:
	@echo "${YELLOW}Stopping development environment...${NC}"
	$(DOCKER_COMPOSE) -f docker-compose.dev.yml down

dev-logs:
	@echo "${GREEN}Showing development logs...${NC}"
	$(DOCKER_COMPOSE) -f docker-compose.dev.yml logs -f

deploy-dev:
	@echo "${GREEN}Deploying to development...${NC}"
	./scripts/deploy.sh development

deploy-staging:
	@echo "${YELLOW}Deploying to staging...${NC}"
	./scripts/deploy.sh staging

deploy-prod:
	@echo "${RED}Deploying to production...${NC}"
	./scripts/deploy.sh production

migrate:
	@echo "${GREEN}Running database migrations...${NC}"
	cd gateway-api && $(GO) run cmd/migrate/main.go

seed:
	@echo "${GREEN}Seeding database...${NC}"
	cd gateway-api && $(GO) run cmd/seed/main.go

load-test:
	@echo "${GREEN}Running load tests...${NC}"
	./scripts/load-test.sh

monitor:
	@echo "${GREEN}Starting monitoring...${NC}"
	$(KUBECTL) port-forward svc/grafana 3000:3000 -n monitoring &
	$(KUBECTL) port-forward svc/prometheus 9090:9090 -n monitoring &
	@echo "Grafana: http://localhost:3000"
	@echo "Prometheus: http://localhost:9090"

clean:
	@echo "${YELLOW}Cleaning build artifacts...${NC}"
	$(MAKE) -C gateway-api clean
	$(MAKE) -C policy-engine clean
	$(MAKE) -C audit-logger clean
	cd dashboard && rm -rf node_modules dist .next
	$(DOCKER) system prune -f

# Database operations
db-backup:
	@echo "${GREEN}Backing up database...${NC}"
	./scripts/backup-database.sh

db-restore:
	@echo "${YELLOW}Restoring database...${NC}"
	./scripts/restore-database.sh

# Certificate generation
certs:
	@echo "${GREEN}Generating SSL certificates...${NC}"
	./scripts/generate-certs.sh

# Documentation
docs:
	@echo "${GREEN}Generating documentation...${NC}"
	cd docs-mvp && make html

# Release
release:
	@echo "${GREEN}Creating release...${NC}"
	./scripts/create-release.sh

# Quick setup
setup:
	@echo "${GREEN}Setting up development environment...${NC}"
	$(GO) mod download
	cd dashboard && npm install
	$(DOCKER_COMPOSE) -f docker-compose.dev.yml up -d mysql-dev redis-dev
	@echo "${GREEN}Setup complete!${NC}"
	@echo "Run 'make dev-up' to start all services"

# Health check
health:
	@echo "${GREEN}Checking system health...${NC}"
	curl -f http://localhost:8080/health || echo "${RED}Gateway API is down${NC}"
	curl -f http://localhost:8181/health || echo "${RED}Policy engine is down${NC}"
	curl -f http://localhost:8081/health || echo "${RED}Audit logger is down${NC}"
	@echo "${GREEN}Health check complete${NC}"