import { create } from 'zustand';

interface Intent {
  id: string;
  action: string;
  entity: string;
  fields: string[];
  filters: Record<string, string>;
  limit: number;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  result?: any;
  error?: string;
  duration?: number;
  timestamp: string;
}

interface IntentStore {
  intents: Intent[];
  currentIntent: Intent | null;
  isLoading: boolean;
  
  // Actions
  addIntent: (intent: Omit<Intent, 'id' | 'timestamp' | 'status'>) => void;
  updateIntent: (id: string, updates: Partial<Intent>) => void;
  removeIntent: (id: string) => void;
  clearIntents: () => void;
  setCurrentIntent: (intent: Intent | null) => void;
}

const useIntentStore = create<IntentStore>((set) => ({
  intents: [],
  currentIntent: null,
  isLoading: false,

  addIntent: (intentData) => {
    const newIntent: Intent = {
      ...intentData,
      id: `intent_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
      timestamp: new Date().toISOString(),
      status: 'pending',
    };
    
    set((state) => ({
      intents: [newIntent, ...state.intents],
    }));
  },

  updateIntent: (id, updates) => {
    set((state) => ({
      intents: state.intents.map((intent) =>
        intent.id === id ? { ...intent, ...updates } : intent
      ),
    }));
  },

  removeIntent: (id) => {
    set((state) => ({
      intents: state.intents.filter((intent) => intent.id !== id),
    }));
  },

  clearIntents: () => {
    set({ intents: [] });
  },

  setCurrentIntent: (intent) => {
    set({ currentIntent: intent });
  },
}));

export default useIntentStore;