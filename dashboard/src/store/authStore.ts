import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import ApiService from '../services/api';

interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  tenantId: string;
  avatar?: string;
}

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  error: string | null;
  
  // Actions
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  setUser: (user: User) => void;
  setToken: (token: string) => void;
  clearError: () => void;
  refreshToken: () => Promise<void>;
  checkAuth: () => Promise<boolean>;
}

const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      isLoading: false,
      error: null,

      login: async (email: string, password: string) => {
        set({ isLoading: true, error: null });
        
        try {
          const token = await ApiService.login(email, password);
          
          // Set token in API service
          ApiService.setAuthToken(token);
          
          // Fetch user profile
          // TODO: Implement user profile endpoint
          const user: User = {
            id: '1',
            email,
            name: email.split('@')[0],
            role: 'admin', // Default role
            tenantId: 'default-tenant',
          };
          
          set({
            user,
            token,
            isAuthenticated: true,
            isLoading: false,
          });
          
          // Store in localStorage for persistence
          localStorage.setItem('auth_token', token);
          
        } catch (error: any) {
          set({
            error: error.message || 'Login failed',
            isLoading: false,
            isAuthenticated: false,
          });
          throw error;
        }
      },

      logout: () => {
        ApiService.logout();
        set({
          user: null,
          token: null,
          isAuthenticated: false,
          error: null,
        });
        localStorage.removeItem('auth_token');
      },

      setUser: (user: User) => {
        set({ user });
      },

      setToken: (token: string) => {
        ApiService.setAuthToken(token);
        set({ token });
      },

      clearError: () => {
        set({ error: null });
      },

      refreshToken: async () => {
        const { token } = get();
        if (!token) return;

        try {
          // TODO: Implement token refresh endpoint
          // const newToken = await ApiService.refreshToken(token);
          // set({ token: newToken });
          // ApiService.setAuthToken(newToken);
          // localStorage.setItem('auth_token', newToken);
        } catch (error) {
          console.error('Token refresh failed:', error);
          get().logout();
        }
      },

      checkAuth: async (): Promise<boolean> => {
        const token = localStorage.getItem('auth_token');
        if (!token) {
          set({ isAuthenticated: false });
          return false;
        }

        try {
          // Validate token
          ApiService.setAuthToken(token);
          
          // Try to fetch user profile
          // TODO: Implement auth check endpoint
          // await ApiService.getProfile();
          
          set({
            token,
            isAuthenticated: true,
          });
          
          return true;
        } catch (error) {
          console.error('Auth check failed:', error);
          set({
            token: null,
            isAuthenticated: false,
          });
          localStorage.removeItem('auth_token');
          return false;
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);

export default useAuthStore;