import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export interface IntentRequest {
  action: string;
  entity: string;
  filters: Record<string, string>;
  fields: string[];
  limit?: number;
}

export interface IntentResponse {
  id: string;
  status: string;
  query?: {
    sql: string;
    parameters: any[];
    query_type: string;
  };
  error?: string;
  rows_affected?: number;
  duration_ms: number;
  cached: boolean;
}

export interface AuditEvent {
  id: string;
  timestamp: string;
  user_id: string;
  intent: IntentRequest;
  sql_hash: string;
  rows_affected: number;
  duration_ms: number;
  success: boolean;
  error_msg?: string;
}

class ApiService {
  private client = axios.create({
    baseURL: API_BASE_URL,
    timeout: 30000,
    headers: {
      'Content-Type': 'application/json',
    },
  });

  // Auth methods
  async login(email: string, password: string): Promise<string> {
    const response = await this.client.post('/auth/login', { email, password });
    const token = response.data.token;
    localStorage.setItem('auth_token', token);
    return token;
  }

  async logout(): Promise<void> {
    localStorage.removeItem('auth_token');
  }

  // Intent methods
  async submitIntent(intent: IntentRequest): Promise<IntentResponse> {
    const response = await this.client.post('/api/v1/intent', intent);
    return response.data;
  }

  async getIntentStatus(id: string): Promise<IntentResponse> {
    const response = await this.client.get(`/api/v1/intent/${id}`);
    return response.data;
  }

  // Audit methods
  async getAuditEvents(
    page: number = 1,
    limit: number = 50,
    filters?: Record<string, any>
  ): Promise<{ events: AuditEvent[]; total: number }> {
    const params = { page, limit, ...filters };
    const response = await this.client.get('/api/v1/audit', { params });
    return response.data;
  }

  // Metrics methods
  async getMetrics(timeRange: string = '1h'): Promise<any> {
    const response = await this.client.get('/api/v1/metrics', {
      params: { range: timeRange },
    });
    return response.data;
  }

  // Policy methods
  async getPolicies(): Promise<any[]> {
    const response = await this.client.get('/api/v1/policies');
    return response.data;
  }

  async updatePolicy(id: string, policy: any): Promise<any> {
    const response = await this.client.put(`/api/v1/policies/${id}`, policy);
    return response.data;
  }

  // Set auth token for requests
  setAuthToken(token: string): void {
    this.client.defaults.headers.common['Authorization'] = `Bearer ${token}`;
  }
}

export default new ApiService();