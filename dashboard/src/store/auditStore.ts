import { create } from 'zustand';

interface AuditEvent {
  id: string;
  timestamp: string;
  user_id: string;
  session_id?: string;
  intent: any;
  sql_hash: string;
  sql_query?: string;
  rows_affected: number;
  duration_ms: number;
  success: boolean;
  error_message?: string;
  ip_address?: string;
  user_agent?: string;
}

interface AuditFilter {
  startDate?: Date;
  endDate?: Date;
  userId?: string;
  entity?: string;
  success?: boolean;
  page?: number;
  limit?: number;
}

interface AuditStore {
  events: AuditEvent[];
  totalEvents: number;
  filters: AuditFilter;
  isLoading: boolean;
  
  // Actions
  setEvents: (events: AuditEvent[], total: number) => void;
  addEvent: (event: AuditEvent) => void;
  setFilters: (filters: Partial<AuditFilter>) => void;
  clearFilters: () => void;
  setLoading: (loading: boolean) => void;
}

const useAuditStore = create<AuditStore>((set) => ({
  events: [],
  totalEvents: 0,
  filters: {
    startDate: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000), // Last 7 days
    endDate: new Date(),
    page: 1,
    limit: 50,
  },
  isLoading: false,

  setEvents: (events, total) => {
    set({ events, totalEvents: total });
  },

  addEvent: (event) => {
    set((state) => ({
      events: [event, ...state.events].slice(0, 100), // Keep last 100 events
      totalEvents: state.totalEvents + 1,
    }));
  },

  setFilters: (filters) => {
    set((state) => ({
      filters: { ...state.filters, ...filters },
    }));
  },

  clearFilters: () => {
    set({
      filters: {
        startDate: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
        endDate: new Date(),
        page: 1,
        limit: 50,
      },
    });
  },

  setLoading: (loading) => {
    set({ isLoading: loading });
  },
}));

export default useAuditStore;