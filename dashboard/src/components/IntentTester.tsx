import React, { useState } from 'react';
import { IntentRequest } from '../services/api';
import ApiService from '../services/api';

const IntentTester: React.FC = () => {
  const [intent, setIntent] = useState<IntentRequest>({
    action: 'query',
    entity: 'users',
    filters: {},
    fields: ['id', 'name', 'email'],
    limit: 10,
  });

  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<any>(null);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async () => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await ApiService.submitIntent(intent);
      setResult(response);
      
      // Poll for completion if async
      if (response.status === 'processing') {
        pollIntentStatus(response.id);
      }
    } catch (err: any) {
      setError(err.message || 'Failed to submit intent');
    } finally {
      setLoading(false);
    }
  };

  const pollIntentStatus = async (id: string) => {
    const interval = setInterval(async () => {
      try {
        const status = await ApiService.getIntentStatus(id);
        setResult(status);
        
        if (status.status !== 'processing') {
          clearInterval(interval);
        }
      } catch (err) {
        console.error('Failed to poll intent status:', err);
        clearInterval(interval);
      }
    }, 1000);
  };

  const updateFilter = (key: string, value: string) => {
    setIntent(prev => ({
      ...prev,
      filters: { ...prev.filters, [key]: value },
    }));
  };

  const updateFields = (fields: string) => {
    setIntent(prev => ({
      ...prev,
      fields: fields.split(',').map(f => f.trim()),
    }));
  };

  return (
    <div className="bg-white shadow rounded-lg p-6">
      <h2 className="text-xl font-semibold mb-4">Intent Tester</h2>
      
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Entity
          </label>
          <select
            value={intent.entity}
            onChange={(e) => setIntent({ ...intent, entity: e.target.value })}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <option value="users">Users</option>
            <option value="orders">Orders</option>
            <option value="products">Products</option>
            <option value="audit_logs">Audit Logs</option>
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Fields (comma-separated)
          </label>
          <input
            type="text"
            value={intent.fields.join(', ')}
            onChange={(e) => updateFields(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="id, name, email"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Filters (JSON)
          </label>
          <textarea
            value={JSON.stringify(intent.filters, null, 2)}
            onChange={(e) => {
              try {
                const filters = JSON.parse(e.target.value);
                setIntent({ ...intent, filters });
              } catch (err) {
                // Invalid JSON, keep current
              }
            }}
            className="w-full px-3 py-2 border border-gray-300 rounded-md font-mono text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            rows={3}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Limit
          </label>
          <input
            type="number"
            value={intent.limit}
            onChange={(e) => setIntent({ ...intent, limit: parseInt(e.target.value) })}
            min="1"
            max="1000"
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <button
          onClick={handleSubmit}
          disabled={loading}
          className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50"
        >
          {loading ? 'Processing...' : 'Submit Intent'}
        </button>

        {error && (
          <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
            {error}
          </div>
        )}

        {result && (
          <div className="mt-4">
            <h3 className="font-medium text-gray-900 mb-2">Result</h3>
            <div className="bg-gray-50 p-4 rounded-md">
              <pre className="text-sm overflow-auto">
                {JSON.stringify(result, null, 2)}
              </pre>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default IntentTester;