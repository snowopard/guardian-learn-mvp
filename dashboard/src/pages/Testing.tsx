import React from 'react';
import { Card, Title, Text } from '@tremor/react';
import IntentTester from '../components/IntentTester';

const TestingPage: React.FC = () => {
  return (
    <div className="space-y-6">
      <div>
        <Title>Intent Testing</Title>
        <Text>Test and validate intents before deploying to production</Text>
      </div>

      <IntentTester />

      <Card>
        <Title>Testing Scenarios</Title>
        <div className="mt-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Basic Query</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test simple SELECT queries with basic filters
            </Text>
          </div>
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Complex Query</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test queries with joins, aggregations, and complex filters
            </Text>
          </div>
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Security Test</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test security policies and access controls
            </Text>
          </div>
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Performance Test</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test query performance and response times
            </Text>
          </div>
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Compliance Test</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test compliance with regulations (HIPAA, GDPR, PCI DSS)
            </Text>
          </div>
          <div className="p-4 border rounded-lg">
            <Text className="font-medium">Error Handling</Text>
            <Text className="text-sm text-gray-500 mt-1">
              Test error scenarios and error messages
            </Text>
          </div>
        </div>
      </Card>

      <Card>
        <Title>Test Results History</Title>
        <div className="mt-4">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead>
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Timestamp
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Intent
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Status
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Duration
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {[
                  { id: 1, timestamp: '2024-01-15 10:30:00', intent: 'Query users with status=active', status: 'Success', duration: '45ms' },
                  { id: 2, timestamp: '2024-01-15 10:25:00', intent: 'Aggregate order amounts', status: 'Success', duration: '120ms' },
                  { id: 3, timestamp: '2024-01-15 10:20:00', intent: 'Join users with orders', status: 'Failed', duration: '250ms' },
                  { id: 4, timestamp: '2024-01-15 10:15:00', intent: 'Query audit logs', status: 'Success', duration: '85ms' },
                  { id: 5, timestamp: '2024-01-15 10:10:00', intent: 'Export product data', status: 'Success', duration: '200ms' },
                ].map((test) => (
                  <tr key={test.id}>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {test.timestamp}
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {test.intent}
                    </td>
                    <td className="px-4 py-3">
                      <span
                        className={`px-2 py-1 text-xs font-semibold rounded-full ${
                          test.status === 'Success'
                            ? 'bg-green-100 text-green-800'
                            : 'bg-red-100 text-red-800'
                        }`}
                      >
                        {test.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {test.duration}
                    </td>
                    <td className="px-4 py-3 text-sm">
                      <button className="text-blue-600 hover:text-blue-900">
                        View Details
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </Card>
    </div>
  );
};

export default TestingPage;