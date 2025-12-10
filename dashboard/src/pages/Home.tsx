import React from 'react';
import { Card, Title, Text, Metric, Grid, Col, BarChart, DonutChart, AreaChart } from '@tremor/react';
import { 
  ChartBarIcon, 
  UsersIcon, 
  ShieldCheckIcon, 
  ClockIcon,
  ArrowTrendingUpIcon,
  DocumentCheckIcon
} from '@heroicons/react/24/outline';
import IntentTester from '../components/IntentTester';

const HomePage: React.FC = () => {
  const metrics = {
    totalQueries: 12543,
    successRate: 98.7,
    avgResponseTime: 45,
    activeUsers: 24,
    cacheHitRate: 62.3,
    policyViolations: 12,
  };

  const queryData = [
    { date: 'Jan', count: 1200 },
    { date: 'Feb', count: 1450 },
    { date: 'Mar', count: 1800 },
    { date: 'Apr', count: 2100 },
    { date: 'May', count: 2400 },
    { date: 'Jun', count: 3000 },
  ];

  const entityDistribution = [
    { entity: 'users', count: 4500 },
    { entity: 'orders', count: 3500 },
    { entity: 'products', count: 2500 },
    { entity: 'audit_logs', count: 2000 },
  ];

  const performanceData = [
    { time: '00:00', latency: 45 },
    { time: '04:00', latency: 42 },
    { time: '08:00', latency: 65 },
    { time: '12:00', latency: 85 },
    { time: '16:00', latency: 72 },
    { time: '20:00', latency: 48 },
  ];

  return (
    <div className="space-y-6">
      <div>
        <Title>Agentic Gateway Dashboard</Title>
        <Text>Secure, intent-based API gateway for AI agent data access</Text>
      </div>

      {/* Key Metrics */}
      <Grid numCols={1} numColsSm={2} numColsLg={3} className="gap-6">
        <Card decoration="top" decorationColor="blue">
          <div className="flex items-center space-x-3">
            <ChartBarIcon className="h-8 w-8 text-blue-500" />
            <div>
              <Text>Total Queries</Text>
              <Metric>{metrics.totalQueries.toLocaleString()}</Metric>
            </div>
          </div>
        </Card>

        <Card decoration="top" decorationColor="green">
          <div className="flex items-center space-x-3">
            <ShieldCheckIcon className="h-8 w-8 text-green-500" />
            <div>
              <Text>Success Rate</Text>
              <Metric>{metrics.successRate}%</Metric>
            </div>
          </div>
        </Card>

        <Card decoration="top" decorationColor="purple">
          <div className="flex items-center space-x-3">
            <ClockIcon className="h-8 w-8 text-purple-500" />
            <div>
              <Text>Avg Response Time</Text>
              <Metric>{metrics.avgResponseTime}ms</Metric>
            </div>
          </div>
        </Card>

        <Card decoration="top" decorationColor="orange">
          <div className="flex items-center space-x-3">
            <UsersIcon className="h-8 w-8 text-orange-500" />
            <div>
              <Text>Active Users</Text>
              <Metric>{metrics.activeUsers}</Metric>
            </div>
          </div>
        </Card>

        <Card decoration="top" decorationColor="cyan">
          <div className="flex items-center space-x-3">
            <ArrowTrendingUpIcon className="h-8 w-8 text-cyan-500" />
            <div>
              <Text>Cache Hit Rate</Text>
              <Metric>{metrics.cacheHitRate}%</Metric>
            </div>
          </div>
        </Card>

        <Card decoration="top" decorationColor="red">
          <div className="flex items-center space-x-3">
            <DocumentCheckIcon className="h-8 w-8 text-red-500" />
            <div>
              <Text>Policy Violations</Text>
              <Metric>{metrics.policyViolations}</Metric>
            </div>
          </div>
        </Card>
      </Grid>

      {/* Charts */}
      <Grid numCols={1} numColsLg={2} className="gap-6">
        <Card>
          <Title>Query Volume Trend</Title>
          <AreaChart
            data={queryData}
            categories={["count"]}
            index="date"
            colors={["blue"]}
            valueFormatter={(value) => `${value} queries`}
            showLegend={false}
            showYAxis={true}
            startEndOnly={false}
            showGridLines={true}
          />
        </Card>

        <Card>
          <Title>Query Distribution by Entity</Title>
          <DonutChart
            data={entityDistribution}
            category="count"
            index="entity"
            valueFormatter={(value) => `${value} queries`}
            colors={["blue", "cyan", "indigo", "violet"]}
          />
        </Card>
      </Grid>

      {/* Performance Metrics */}
      <Card>
        <Title>Performance Metrics (Last 24h)</Title>
        <BarChart
          data={performanceData}
          categories={["latency"]}
          index="time"
          colors={["blue"]}
          valueFormatter={(value) => `${value}ms`}
          showLegend={false}
          showYAxis={true}
          startEndOnly={false}
        />
      </Card>

      {/* Quick Actions */}
      <Grid numCols={1} numColsLg={2} className="gap-6">
        <Card>
          <Title>Quick Actions</Title>
          <div className="space-y-4 mt-4">
            <div className="grid grid-cols-2 gap-4">
              <button className="p-4 bg-blue-50 hover:bg-blue-100 rounded-lg text-center">
                <Text className="font-medium">Test Query</Text>
                <Text className="text-sm text-gray-500">Execute sample intent</Text>
              </button>
              <button className="p-4 bg-green-50 hover:bg-green-100 rounded-lg text-center">
                <Text className="font-medium">View Audit Logs</Text>
                <Text className="text-sm text-gray-500">Check recent activity</Text>
              </button>
              <button className="p-4 bg-purple-50 hover:bg-purple-100 rounded-lg text-center">
                <Text className="font-medium">Manage Policies</Text>
                <Text className="text-sm text-gray-500">Edit security rules</Text>
              </button>
              <button className="p-4 bg-orange-50 hover:bg-orange-100 rounded-lg text-center">
                <Text className="font-medium">Generate Report</Text>
                <Text className="text-sm text-gray-500">Compliance reports</Text>
              </button>
            </div>
          </div>
        </Card>

        {/* System Status */}
        <Card>
          <Title>System Status</Title>
          <div className="space-y-3 mt-4">
            <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
              <Text>API Gateway</Text>
              <span className="px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                Healthy
              </span>
            </div>
            <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
              <Text>Policy Engine</Text>
              <span className="px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                Healthy
              </span>
            </div>
            <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
              <Text>Database</Text>
              <span className="px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                Healthy
              </span>
            </div>
            <div className="flex justify-between items-center p-3 bg-gray-50 rounded">
              <Text>Cache</Text>
              <span className="px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">
                Healthy
              </span>
            </div>
          </div>
        </Card>
      </Grid>

      {/* Intent Tester */}
      <Card>
        <IntentTester />
      </Card>

      {/* Recent Activity */}
      <Card>
        <Title>Recent Activity</Title>
        <div className="space-y-3 mt-4">
          {[
            { user: 'ai-agent-1', action: 'Query users', time: '2 min ago', success: true },
            { user: 'admin', action: 'Updated policy', time: '5 min ago', success: true },
            { user: 'ai-agent-2', action: 'Query orders', time: '10 min ago', success: true },
            { user: 'analyst-1', action: 'Export report', time: '15 min ago', success: false },
            { user: 'ai-agent-3', action: 'Query products', time: '20 min ago', success: true },
          ].map((activity, idx) => (
            <div key={idx} className="flex items-center justify-between p-3 hover:bg-gray-50 rounded">
              <div className="flex items-center space-x-3">
                <div className={`h-2 w-2 rounded-full ${activity.success ? 'bg-green-500' : 'bg-red-500'}`} />
                <div>
                  <Text className="font-medium">{activity.user}</Text>
                  <Text className="text-sm text-gray-500">{activity.action}</Text>
                </div>
              </div>
              <Text className="text-sm text-gray-500">{activity.time}</Text>
            </div>
          ))}
        </div>
      </Card>
    </div>
  );
};

export default HomePage;