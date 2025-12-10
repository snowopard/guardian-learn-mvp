#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
GATEWAY_URL=${GATEWAY_URL:-"http://localhost:8080"}
API_TOKEN=${API_TOKEN:-""}
TEST_DURATION=${TEST_DURATION:-"60s"}
CONCURRENT_USERS=${CONCURRENT_USERS:-10}
RAMP_UP_TIME=${RAMP_UP_TIME:-"10s"}
REQUESTS_PER_SECOND=${REQUESTS_PER_SECOND:-100}

# Test scenarios
SCENARIOS=(
  "simple_query"
  "complex_query"
  "multi_entity"
  "rate_limit"
  "error_cases"
)

# Output directory
OUTPUT_DIR="load-test-results/$(date +%Y%m%d_%H%M%S)"
mkdir -p "$OUTPUT_DIR"

echo -e "${GREEN}Starting load tests for Agentic Gateway${NC}"
echo -e "Gateway URL: ${GATEWAY_URL}"
echo -e "Duration: ${TEST_DURATION}"
echo -e "Concurrent Users: ${CONCURRENT_USERS}"
echo -e "Output Directory: ${OUTPUT_DIR}"

# Check if k6 is installed
if ! command -v k6 &> /dev/null; then
    echo -e "${YELLOW}k6 not found. Installing...${NC}"
    # Install k6 (Linux/macOS)
    if [[ "$OSTYPE" == "linux-gnu"* ]]; then
        sudo apt-get update
        sudo apt-get install -y k6
    elif [[ "$OSTYPE" == "darwin"* ]]; then
        brew install k6
    else
        echo -e "${RED}Please install k6 manually: https://k6.io/docs/getting-started/installation/${NC}"
        exit 1
    fi
fi

# Generate test token if not provided
if [[ -z "$API_TOKEN" ]]; then
    echo -e "${YELLOW}No API token provided. Generating test token...${NC}"
    # This would call your authentication endpoint
    # For now, using a placeholder
    API_TOKEN="test-token-$(date +%s)"
fi

# Create test scenarios
create_test_scenarios() {
    echo -e "${GREEN}Creating test scenarios...${NC}"
    
    # Scenario 1: Simple query
    cat > "$OUTPUT_DIR/simple_query.js" << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

export let errorRate = new Rate('errors');

export const options = {
    stages: [
        { duration: '30s', target: 10 },
        { duration: '1m', target: 50 },
        { duration: '30s', target: 10 },
    ],
    thresholds: {
        'http_req_duration': ['p(95)<200'],
        'errors': ['rate<0.1'],
    },
};

export default function () {
    const url = `${__ENV.GATEWAY_URL}/api/v1/intent`;
    const payload = JSON.stringify({
        action: 'query',
        entity: 'users',
        fields: ['id', 'name', 'email'],
        filters: { status: 'active' },
        limit: 10,
    });
    
    const params = {
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${__ENV.API_TOKEN}`,
        },
    };
    
    const res = http.post(url, payload, params);
    
    check(res, {
        'status is 200': (r) => r.status === 200,
        'response time < 200ms': (r) => r.timings.duration < 200,
        'has intent id': (r) => JSON.parse(r.body).id !== undefined,
    });
    
    errorRate.add(res.status !== 200);
    
    sleep(0.1);
}
EOF

    # Scenario 2: Complex query with joins
    cat > "$OUTPUT_DIR/complex_query.js" << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

export let errorRate = new Rate('errors');

export const options = {
    stages: [
        { duration: '30s', target: 5 },
        { duration: '1m', target: 20 },
        { duration: '30s', target: 5 },
    ],
    thresholds: {
        'http_req_duration': ['p(95)<500'],
        'errors': ['rate<0.05'],
    },
};

export default function () {
    const url = `${__ENV.GATEWAY_URL}/api/v1/intent`;
    const payload = JSON.stringify({
        action: 'query',
        entity: 'orders',
        fields: ['id', 'user_id', 'amount', 'status', 'created_at'],
        filters: { 
            status: 'completed',
            created_at: '2024-01-01',
        },
        limit: 50,
    });
    
    const params = {
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${__ENV.API_TOKEN}`,
        },
        timeout: '10s',
    };
    
    const res = http.post(url, payload, params);
    
    check(res, {
        'status is 200': (r) => r.status === 200,
        'response time < 500ms': (r) => r.timings.duration < 500,
        'has rows': (r) => JSON.parse(r.body).rows_affected >= 0,
    });
    
    errorRate.add(res.status !== 200);
    
    sleep(0.5);
}
EOF

    # Scenario 3: Rate limiting test
    cat > "$OUTPUT_DIR/rate_limit.js" << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

export let errorRate = new Rate('errors');
export let rateLimitRate = new Rate('rate_limits');

export const options = {
    stages: [
        { duration: '10s', target: 100 },
        { duration: '20s', target: 200 },
        { duration: '10s', target: 100 },
    ],
    thresholds: {
        'http_req_duration': ['p(95)<100'],
        'rate_limits': ['rate<0.01'],
    },
};

export default function () {
    const url = `${__ENV.GATEWAY_URL}/api/v1/intent`;
    const payload = JSON.stringify({
        action: 'query',
        entity: 'products',
        fields: ['id', 'name', 'price'],
        limit: 1,
    });
    
    const params = {
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${__ENV.API_TOKEN}`,
        },
    };
    
    const res = http.post(url, payload, params);
    
    check(res, {
        'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    });
    
    errorRate.add(res.status >= 500);
    rateLimitRate.add(res.status === 429);
    
    sleep(0.05);
}
EOF
}

# Run load tests
run_load_tests() {
    echo -e "${GREEN}Running load tests...${NC}"
    
    for scenario in "${SCENARIOS[@]}"; do
        echo -e "\n${YELLOW}Testing scenario: $scenario${NC}"
        
        if [[ ! -f "$OUTPUT_DIR/$scenario.js" ]]; then
            echo -e "${RED}Test file not found: $scenario.js${NC}"
            continue
        fi
        
        # Run k6 test
        k6 run \
            --out json="$OUTPUT_DIR/$scenario.json" \
            --out csv="$OUTPUT_DIR/$scenario.csv" \
            --out influxdb=http://localhost:8086/k6 \
            --env GATEWAY_URL="$GATEWAY_URL" \
            --env API_TOKEN="$API_TOKEN" \
            "$OUTPUT_DIR/$scenario.js" \
            | tee "$OUTPUT_DIR/$scenario.log"
        
        # Generate HTML report
        if command -v k6 &> /dev/null && [[ -f "$OUTPUT_DIR/$scenario.json" ]]; then
            k6 convert "$OUTPUT_DIR/$scenario.json" --output "$OUTPUT_DIR/$scenario.html"
        fi
    done
}

# Generate summary report
generate_report() {
    echo -e "${GREEN}Generating test report...${NC}"
    
    cat > "$OUTPUT_DIR/summary.md" << EOF
# Load Test Results
Date: $(date)

## Test Configuration
- Gateway URL: $GATEWAY_URL
- Test Duration: $TEST_DURATION
- Concurrent Users: $CONCURRENT_USERS
- Requests per Second: $REQUESTS_PER_SECOND

## Scenarios Tested
$(for scenario in "${SCENARIOS[@]}"; do echo "- $scenario"; done)

## Results Summary

EOF
    
    # Parse results from logs
    for scenario in "${SCENARIOS[@]}"; do
        if [[ -f "$OUTPUT_DIR/$scenario.log" ]]; then
            echo -e "\n### $scenario" >> "$OUTPUT_DIR/summary.md"
            
            # Extract key metrics
            grep -A5 "http_req_duration" "$OUTPUT_DIR/$scenario.log" | head -10 >> "$OUTPUT_DIR/summary.md"
            grep -A5 "http_reqs" "$OUTPUT_DIR/$scenario.log" | head -5 >> "$OUTPUT_DIR/summary.md"
            grep -A5 "errors" "$OUTPUT_DIR/$scenario.log" | head -5 >> "$OUTPUT_DIR/summary.md"
        fi
    done
    
    # Add recommendations
    cat >> "$OUTPUT_DIR/summary.md" << EOF

## Recommendations

1. **Performance Improvements**:
   - Consider implementing query result caching
   - Optimize database indexes for frequent queries
   - Implement connection pooling for external services

2. **Scalability**:
   - Ensure horizontal scaling is properly configured
   - Monitor database connection limits
   - Implement auto-scaling based on request rate

3. **Reliability**:
   - Add circuit breakers for external service calls
   - Implement retry logic with exponential backoff
   - Set appropriate timeouts for all operations

4. **Security**:
   - Ensure rate limiting is properly configured
   - Monitor for unusual query patterns
   - Implement request validation and sanitization

## Next Steps

1. Review detailed metrics in individual scenario files
2. Address any performance bottlenecks identified
3. Run stress tests with higher load
4. Implement monitoring alerts for performance degradation
5. Schedule regular load testing as part of CI/CD pipeline
EOF
    
    echo -e "${GREEN}Report generated: $OUTPUT_DIR/summary.md${NC}"
}

# Monitor system resources during tests
monitor_resources() {
    echo -e "${GREEN}Starting resource monitoring...${NC}"
    
    # Monitor CPU, memory, and network
    if command -v docker &> /dev/null; then
        docker stats --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}" \
            --no-stream > "$OUTPUT_DIR/docker_stats_before.txt" &
        DOCKER_STATS_PID=$!
    fi
    
    # Monitor system metrics
    if command -v vmstat &> /dev/null; then
        vmstat 1 > "$OUTPUT_DIR/vmstat.log" &
        VMSTAT_PID=$!
    fi
    
    # Wait for tests to complete
    sleep $(echo $TEST_DURATION | sed 's/s//')
    
    # Stop monitoring
    if [[ -n "$DOCKER_STATS_PID" ]]; then
        kill $DOCKER_STATS_PID 2>/dev/null || true
        docker stats --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}" \
            --no-stream > "$OUTPUT_DIR/docker_stats_after.txt"
    fi
    
    if [[ -n "$VMSTAT_PID" ]]; then
        kill $VMSTAT_PID 2>/dev/null || true
    fi
}

# Cleanup function
cleanup() {
    echo -e "${GREEN}Cleaning up...${NC}"
    
    # Stop any running monitoring processes
    pkill -f "vmstat" 2>/dev/null || true
    pkill -f "docker stats" 2>/dev/null || true
    
    echo -e "${GREEN}Load testing completed. Results saved to: $OUTPUT_DIR${NC}"
}

# Main execution
main() {
    trap cleanup EXIT
    
    create_test_scenarios
    monitor_resources &
    MONITOR_PID=$!
    
    run_load_tests
    
    wait $MONITOR_PID 2>/dev/null || true
    
    generate_report
    
    # Display quick summary
    echo -e "\n${GREEN}=== QUICK SUMMARY ===${NC}"
    echo -e "Results directory: $OUTPUT_DIR"
    echo -e "View HTML reports:"
    for scenario in "${SCENARIOS[@]}"; do
        if [[ -f "$OUTPUT_DIR/$scenario.html" ]]; then
            echo -e "  - $OUTPUT_DIR/$scenario.html"
        fi
    done
    echo -e "Full report: $OUTPUT_DIR/summary.md"
}

# Run main function
main