import React, { useState, useEffect } from 'react';
import {
  Card,
  Title,
  Table,
  TableHead,
  TableRow,
  TableHeaderCell,
  TableBody,
  TableCell,
  Badge,
  Button,
  TextInput,
  Select,
  SelectItem,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  Metric,
  Text,
  Grid,
  Col,
  BarChart,
  DonutChart,
  AreaChart,
} from '@tremor/react';
import ApiService from '../services/api';

const AdminDashboard: React.FC = () => {
  const [auditEvents, setAuditEvents] = useState<any[]>([]);
  const [policies, setPolicies] = useState<any[]>([]);
  const [users, setUsers] = useState<any[]>([]);
  const [loading, setLoading] = useState({
    audit: true,
    policies: true,
    users: true,
  });
  const [metrics, setMetrics] = useState<any>(null);

  useEffect(() => {
    loadData();
    loadMetrics();
    const interval = setInterval(loadMetrics, 30000); // Refresh every 30 seconds
    return () => clearInterval(interval);
  }, []);

  const loadData = async () => {
    try {
      const [auditData, policiesData, usersData] = await Promise.all([
        ApiService.getAuditEvents(1, 50),
        ApiService.getPolicies(),
        getUsers(),
      ]);

      setAuditEvents(auditData.events);
      setPolicies(policiesData);
      setUsers(usersData);
      
      setLoading({
        audit: false,
        policies: false,
        users: false,
      });
    } catch (error) {
      console.error('Failed to load admin data:', error);
    }
  };

  const loadMetrics = async () => {
    try {
      const metricsData = await ApiService.getMetrics('24h');
      setMetrics(metricsData);
    } catch (error) {
      console.error('Failed to load metrics:', error);
    }
  };

  const getUsers = async () => {
    // Mock data - replace with actual API call
    return [
      { id: '1', email: 'admin@example.com', role: 'admin', status: 'active', last_login: '2024-01-15T10:30:00Z' },
      { id: '2', email: 'agent@example.com', role: 'ai_agent', status: 'active', last_login: '2024-01-15T09:15:00Z' },
      { id: '3', email: 'analyst@example.com', role: 'analyst', status: 'inactive', last_login: '2024-01-14T14:20:00Z' },
    ];
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active': return 'emerald';
      case 'inactive': return 'gray';
      case 'suspended': return 'red';
      default: return 'gray';
    }
  };

  const getSuccessColor = (success: boolean) => {
    return success ? 'emerald' : 'red';
  };

  return (
    <div className="p-6 space-y-6">
      <Title>Admin Dashboard</Title>

      {/* Metrics Overview */}
      <Grid numCols={1} numColsSm={2} numColsLg={4} className="gap-6">
        <Card>
          <Text>Total Queries (24h)</Text>
          <Metric>{metrics?.total_queries || 0}</Metric>
        </Card>
        <Card>
          <Text>Success Rate</Text>
          <Metric>{metrics?.success_rate ? `${metrics.success_rate}%` : '0%'}</Metric>
        </Card>
        <Card>
          <Text>Avg Response Time</Text>
          <Metric>{metrics?.avg_response_time ? `${metrics.avg_response_time}ms` : '0ms'}</Metric>
        </Card>
        <Card>
          <Text>Active Users</Text>
          <Metric>{users.filter(u => u.status === 'active').length}</Metric>
        </Card>
      </Grid>

      {/* Charts */}
      <Grid numCols={1} numColsLg={2} className="gap-6">
        <Card>
          <Title>Query Volume (Last 24h)</Title>
          {metrics?.query_volume && (
            <AreaChart
              data={metrics.query_volume}
              categories={["count"]}
              index="timestamp"
              colors={["blue"]}
              valueFormatter={(value) => `${value} queries`}
              showLegend={false}
              showYAxis={true}
              startEndOnly={false}
              showGridLines={true}
            />
          )}
        </Card>
        <Card>
          <Title>Query Distribution by Entity</Title>
          {metrics?.entity_distribution && (
            <DonutChart
              data={metrics.entity_distribution}
              category="count"
              index="entity"
              valueFormatter={(value) => `${value} queries`}
              colors={["blue", "cyan", "indigo", "violet", "fuchsia"]}
            />
          )}
        </Card>
      </Grid>

      <Tabs>
        <TabList>
          <Tab>Audit Logs</Tab>
          <Tab>Policies</Tab>
          <Tab>Users</Tab>
          <Tab>System</Tab>
        </TabList>
        <TabPanels>
          {/* Audit Logs Tab */}
          <TabPanel>
            <Card>
              <div className="flex justify-between items-center mb-4">
                <Title>Recent Audit Events</Title>
                <Button size="xs" variant="light">
                  Export CSV
                </Button>
              </div>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableHeaderCell>Timestamp</TableHeaderCell>
                    <TableHeaderCell>User</TableHeaderCell>
                    <TableHeaderCell>Entity</TableHeaderCell>
                    <TableHeaderCell>Status</TableHeaderCell>
                    <TableHeaderCell>Duration</TableHeaderCell>
                    <TableHeaderCell>Actions</TableHeaderCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {auditEvents.slice(0, 10).map((event) => (
                    <TableRow key={event.id}>
                      <TableCell>
                        {new Date(event.timestamp).toLocaleString()}
                      </TableCell>
                      <TableCell>{event.user_id}</TableCell>
                      <TableCell>{event.intent?.entity}</TableCell>
                      <TableCell>
                        <Badge color={getSuccessColor(event.success)}>
                          {event.success ? 'Success' : 'Failed'}
                        </Badge>
                      </TableCell>
                      <TableCell>{event.duration_ms}ms</TableCell>
                      <TableCell>
                        <Button size="xs" variant="light">
                          View Details
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Card>
          </TabPanel>

          {/* Policies Tab */}
          <TabPanel>
            <Card>
              <div className="flex justify-between items-center mb-4">
                <Title>Security Policies</Title>
                <Button size="xs">Add Policy</Button>
              </div>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableHeaderCell>Name</TableHeaderCell>
                    <TableHeaderCell>Type</TableHeaderCell>
                    <TableHeaderCell>Status</TableHeaderCell>
                    <TableHeaderCell>Version</TableHeaderCell>
                    <TableHeaderCell>Last Updated</TableHeaderCell>
                    <TableHeaderCell>Actions</TableHeaderCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {policies.map((policy) => (
                    <TableRow key={policy.id}>
                      <TableCell className="font-medium">{policy.name}</TableCell>
                      <TableCell>
                        <Badge color="blue">{policy.policy_type}</Badge>
                      </TableCell>
                      <TableCell>
                        <Badge color={policy.is_active ? 'emerald' : 'gray'}>
                          {policy.is_active ? 'Active' : 'Inactive'}
                        </Badge>
                      </TableCell>
                      <TableCell>v{policy.version}</TableCell>
                      <TableCell>
                        {new Date(policy.updated_at).toLocaleDateString()}
                      </TableCell>
                      <TableCell>
                        <div className="flex space-x-2">
                          <Button size="xs" variant="light">
                            Edit
                          </Button>
                          <Button size="xs" variant="light" color="red">
                            Delete
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Card>
          </TabPanel>

          {/* Users Tab */}
          <TabPanel>
            <Card>
              <div className="flex justify-between items-center mb-4">
                <Title>User Management</Title>
                <Button size="xs">Add User</Button>
              </div>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableHeaderCell>Email</TableHeaderCell>
                    <TableHeaderCell>Role</TableHeaderCell>
                    <TableHeaderCell>Status</TableHeaderCell>
                    <TableHeaderCell>Last Login</TableHeaderCell>
                    <TableHeaderCell>Actions</TableHeaderCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {users.map((user) => (
                    <TableRow key={user.id}>
                      <TableCell>{user.email}</TableCell>
                      <TableCell>
                        <Badge color="blue">{user.role}</Badge>
                      </TableCell>
                      <TableCell>
                        <Badge color={getStatusColor(user.status)}>
                          {user.status}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        {new Date(user.last_login).toLocaleString()}
                      </TableCell>
                      <TableCell>
                        <div className="flex space-x-2">
                          <Button size="xs" variant="light">
                            Edit
                          </Button>
                          <Button
                            size="xs"
                            variant="light"
                            color={user.status === 'active' ? 'red' : 'emerald'}
                          >
                            {user.status === 'active' ? 'Deactivate' : 'Activate'}
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Card>
          </TabPanel>

          {/* System Tab */}
          <TabPanel>
            <Grid numCols={1} numColsLg={2} className="gap-6">
              <Card>
                <Title>System Health</Title>
                <div className="space-y-4 mt-4">
                  <div className="flex justify-between">
                    <Text>API Gateway</Text>
                    <Badge color="emerald">Healthy</Badge>
                  </div>
                  <div className="flex justify-between">
                    <Text>Policy Engine</Text>
                    <Badge color="emerald">Healthy</Badge>
                  </div>
                  <div className="flex justify-between">
                    <Text>Database</Text>
                    <Badge color="emerald">Healthy</Badge>
                  </div>
                  <div className="flex justify-between">
                    <Text>Cache</Text>
                    <Badge color="emerald">Healthy</Badge>
                  </div>
                  <div className="flex justify-between">
                    <Text>Audit Logger</Text>
                    <Badge color="emerald">Healthy</Badge>
                  </div>
                </div>
              </Card>
              <Card>
                <Title>System Configuration</Title>
                <div className="space-y-4 mt-4">
                  <div>
                    <Text>Rate Limit</Text>
                    <TextInput placeholder="100 requests/second" />
                  </div>
                  <div>
                    <Text>Cache TTL</Text>
                    <TextInput placeholder="300 seconds" />
                  </div>
                  <div>
                    <Text>Log Level</Text>
                    <Select placeholder="Select log level">
                      <SelectItem value="debug">Debug</SelectItem>
                      <SelectItem value="info">Info</SelectItem>
                      <SelectItem value="warn">Warn</SelectItem>
                      <SelectItem value="error">Error</SelectItem>
                    </Select>
                  </div>
                  <Button>Save Configuration</Button>
                </div>
              </Card>
            </Grid>
          </TabPanel>
        </TabPanels>
      </Tabs>
    </div>
  );
};

export default AdminDashboard;