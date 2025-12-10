import { useEffect, useRef, useState, useCallback } from 'react';

interface WebSocketMessage {
  type: string;
  [key: string]: any;
}

interface UseWebSocketOptions {
  onOpen?: () => void;
  onClose?: () => void;
  onError?: (error: Event) => void;
  onMessage?: (message: WebSocketMessage) => void;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
}

const useWebSocket = (
  endpoint: string,
  options: UseWebSocketOptions = {}
) => {
  const {
    onOpen,
    onClose,
    onError,
    onMessage,
    reconnectInterval = 3000,
    maxReconnectAttempts = 5,
  } = options;

  const [isConnected, setIsConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState<MessageEvent | null>(null);
  const [reconnectAttempts, setReconnectAttempts] = useState(0);
  
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimerRef = useRef<NodeJS.Timeout | null>(null);

  // Build WebSocket URL
  const buildWebSocketUrl = useCallback(() => {
    const baseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080';
    return `${baseUrl}${endpoint}`;
  }, [endpoint]);

  // Connect to WebSocket
  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      return;
    }

    const url = buildWebSocketUrl();
    const ws = new WebSocket(url);

    ws.onopen = () => {
      console.log(`WebSocket connected to ${endpoint}`);
      setIsConnected(true);
      setReconnectAttempts(0);
      onOpen?.();
    };

    ws.onclose = (event) => {
      console.log(`WebSocket disconnected from ${endpoint}`, event);
      setIsConnected(false);
      onClose?.();

      // Attempt reconnection
      if (reconnectAttempts < maxReconnectAttempts) {
        console.log(`Attempting to reconnect... (${reconnectAttempts + 1}/${maxReconnectAttempts})`);
        
        reconnectTimerRef.current = setTimeout(() => {
          setReconnectAttempts(prev => prev + 1);
          connect();
        }, reconnectInterval);
      } else {
        console.error('Max reconnection attempts reached');
      }
    };

    ws.onerror = (error) => {
      console.error(`WebSocket error on ${endpoint}:`, error);
      onError?.(error);
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        setLastMessage(event);
        onMessage?.(data);
        
        // Handle specific message types
        switch (data.type) {
          case 'ping':
            // Respond to ping with pong
            sendMessage({ type: 'pong' });
            break;
            
          case 'audit_event':
            // New audit event received
            console.log('New audit event:', data.event);
            break;
            
          case 'policy_update':
            // Policy was updated
            console.log('Policy updated:', data.policy_id);
            break;
            
          case 'system_alert':
            // System alert received
            console.warn('System alert:', data.message);
            break;
        }
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    wsRef.current = ws;
  }, [
    endpoint,
    buildWebSocketUrl,
    onOpen,
    onClose,
    onError,
    onMessage,
    reconnectInterval,
    maxReconnectAttempts,
    reconnectAttempts,
  ]);

  // Send message
  const sendMessage = useCallback((message: WebSocketMessage) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message));
      return true;
    } else {
      console.warn('WebSocket is not connected');
      return false;
    }
  }, []);

  // Close connection
  const close = useCallback((code?: number, reason?: string) => {
    if (reconnectTimerRef.current) {
      clearTimeout(reconnectTimerRef.current);
      reconnectTimerRef.current = null;
    }

    if (wsRef.current) {
      wsRef.current.close(code, reason);
      wsRef.current = null;
    }
  }, []);

  // Subscribe to topic
  const subscribe = useCallback((topic: string) => {
    return sendMessage({
      type: 'subscribe',
      topic,
    });
  }, [sendMessage]);

  // Unsubscribe from topic
  const unsubscribe = useCallback((topic: string) => {
    return sendMessage({
      type: 'unsubscribe',
      topic,
    });
  }, [sendMessage]);

  // Heartbeat
  const startHeartbeat = useCallback((interval: number = 30000) => {
    const heartbeatInterval = setInterval(() => {
      if (isConnected) {
        sendMessage({ type: 'heartbeat' });
      }
    }, interval);

    return () => clearInterval(heartbeatInterval);
  }, [isConnected, sendMessage]);

  // Effects
  useEffect(() => {
    connect();

    return () => {
      close();
    };
  }, [connect, close]);

  // Auto-reconnect when component mounts
  useEffect(() => {
    if (!isConnected && reconnectAttempts < maxReconnectAttempts) {
      const timer = setTimeout(() => {
        connect();
      }, reconnectInterval);

      return () => clearTimeout(timer);
    }
  }, [isConnected, reconnectAttempts, maxReconnectAttempts, reconnectInterval, connect]);

  return {
    isConnected,
    lastMessage,
    sendMessage,
    subscribe,
    unsubscribe,
    close,
    startHeartbeat,
    reconnectAttempts,
  };
};

export default useWebSocket;