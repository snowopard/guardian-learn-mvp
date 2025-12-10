import React, { useState, useEffect } from 'react';
import { Card, Title, Text, TextInput, Textarea, Button, Select, SelectItem, Badge, Tabs, TabList, Tab, TabPanels, TabPanel } from '@tremor/react';
import { PlayIcon, DocumentTextIcon, CodeIcon, CheckCircleIcon, ExclamationCircleIcon } from '@heroicons/react/24/outline';
import ApiService from '../services/api';
import useWebSocket from '../hooks/useWebSocket';

interface Policy {
  id: string;
  name: string;
  policy_type: string;
  rego_policy: string;
  description: string;
  is_active: boolean;
  version: number;
  created_at: string;
  updated_at: string;
}

interface TestResult {
  input: any;
  expected: boolean;
  actual: boolean;
  passed: boolean;
  reason?: string;
}

const PolicyEditor: React.FC = () => {
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [selectedPolicy, setSelectedPolicy] = useState<Policy | null>(null);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testResults, setTestResults] = useState<TestResult[]>([]);
  const [newPolicy, setNewPolicy] = useState({
    name: '',
    policy_type: 'authorization',
    rego_policy: '',
    description: '',
  });
  
  const { sendMessage, lastMessage } = useWebSocket('/ws/policies');
  
  useEffect(() => {
    loadPolicies();
  }, []);
  
  useEffect(() => {
    if (lastMessage) {
      const data = JSON.parse(lastMessage.data);
      if (data.type === 'policy_update') {
        loadPolicies();
      }
    }
  }, [lastMessage]);
  
  const loadPolicies = async () => {
    setLoading(true);
    try {
      const data = await ApiService.getPolicies();
      setPolicies(data);
      if (data.length > 0 && !selectedPolicy) {
        setSelectedPolicy(data[0]);
      }
    } catch (error) {
      console.error('Failed to load policies:', error);
    } finally {
      setLoading(false);
    }
  };
  
  const handleSave = async () => {
    if (!selectedPolicy) return;
    
    setSaving(true);
    try {
      await ApiService.updatePolicy(selectedPolicy.id, {
        ...selectedPolicy,
        updated_at: new Date().toISOString(),
      });
      
      // Notify via WebSocket
      sendMessage({
        type: 'policy_updated',
        policy_id: selectedPolicy.id,
      });
      
      alert('Policy saved successfully!');
      loadPolicies();
    } catch (error) {
      console.error('Failed to save policy:', error);
      alert('Failed to save policy');
    } finally {
      setSaving(false);
    }
  };
  
  const handleCreate = async () => {
    if (!newPolicy.name || !newPolicy.rego_policy) {
      alert('Policy name and content are required');
      return;
    }
    
    setSaving(true);
    try {
      await ApiService.updatePolicy('new', newPolicy);
      alert('Policy created successfully!');
      setNewPolicy({
        name: '',
        policy_type: 'authorization',
        rego_policy: '',
        description: '',
      });
      loadPolicies();
    } catch (error) {
      console.error('Failed to create policy:', error);
      alert('Failed to create policy');
    } finally {
      setSaving(false);
    }
  };
  
  const handleTest = async () => {
    if (!selectedPolicy) return;
    
    setTesting(true);
    try {
      const testCases = [
        {
          input: {
            intent: { action: 'query', entity: 'users', limit: 10 },
            user: { role: 'admin' }
          },
          expected: true
        },
        {
          input: {
            intent: { action: 'query', entity: 'users', limit: 1001 },
            user: { role: 'admin' }
          },
          expected: false
        },
        {
          input: {
            intent: { action: 'query', entity: 'users', limit: 10 },
            user: { role: 'ai_agent' }
          },
          expected: true
        },
        {
          input: {
            intent: { action: 'delete', entity: 'users' },
            user: { role: 'ai_agent' }
          },
          expected: false
        }
      ];
      
      const results = await Promise.all(
        testCases.map(async (testCase) => {
          try {
            const response = await ApiService.testPolicy(selectedPolicy.id, testCase.input);
            return {
              ...testCase,
              actual: response.allowed,
              passed: response.allowed === testCase.expected,
              reason: response.reason
            };
          } catch (error) {
            return {
              ...testCase,
              actual: false,
              passed: false,
              reason: 'Test failed'
            };
          }
        })
      );
      
      setTestResults(results);
    } catch (error) {
      console.error('Failed to test policy:', error);
      alert('Failed to test policy');
    } finally {
      setTesting(false);
    }
  };
  
  const handleDeploy = async () => {
    if (!selectedPolicy) return;
    
    if (!confirm('Deploy this policy to production?')) {
      return;
    }
    
    setSaving(true);
    try {
      await ApiService.updatePolicy(selectedPolicy.id, {
        ...selectedPolicy,
        is_active: true,
      });
      
      sendMessage({
        type: 'policy_deployed',
        policy_id: selectedPolicy.id,
      });
      
      alert('Policy deployed successfully!');
      loadPolicies();
    } catch (error) {
      console.error('Failed to deploy policy:', error);
      alert('Failed to deploy policy');
    } finally {
      setSaving(false);
    }
  };
  
  const policyTypes = [
    { value: 'authorization', label: 'Authorization' },
    { value: 'rate_limit', label: 'Rate Limiting' },
    { value: 'data_masking', label: 'Data Masking' },
    { value: 'validation', label: 'Validation' },
    { value: 'compliance', label: 'Compliance' },
  ];
  
  const regoTemplate = `package agent_gateway

import future.keywords.in

# Default decision
default allow := false

# Add your rules here
allow if {
    # Example: Allow query actions on users entity
    input.intent.action == "query"
    input.intent.entity == "users"
    input.intent.limit <= 1000
}

# Helper functions
is_admin if {
    input.user.role == "admin"
}

within_limits if {
    input.intent.limit <= 1000
    count(input.intent.fields) <= 20
}`;
  
  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <Title>Policy Management</Title>
        <div className="flex space-x-2">
          <Button variant="light" onClick={loadPolicies}>
            Refresh
          </Button>
          <Button onClick={() => setSelectedPolicy(null)}>
            New Policy
          </Button>
        </div>
      </div>
      
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Policy List */}
        <Card className="lg:col-span-1">
          <Title>Policies</Title>
          <div className="mt-4 space-y-2 max-h-96 overflow-y-auto">
            {policies.map((policy) => (
              <div
                key={policy.id}
                className={`p-3 rounded-lg cursor-pointer transition-colors ${
                  selectedPolicy?.id === policy.id
                    ? 'bg-blue-50 border border-blue-200'
                    : 'hover:bg-gray-50'
                }`}
                onClick={() => setSelectedPolicy(policy)}
              >
                <div className="flex justify-between items-start">
                  <div>
                    <Text className="font-medium">{policy.name}</Text>
                    <div className="flex items-center space-x-2 mt-1">
                      <Badge color="blue" size="xs">
                        {policy.policy_type}
                      </Badge>
                      {policy.is_active && (
                        <Badge color="green" size="xs">
                          Active
                        </Badge>
                      )}
                      <Text className="text-xs text-gray-500">
                        v{policy.version}
                      </Text>
                    </div>
                  </div>
                </div>
                {policy.description && (
                  <Text className="text-sm text-gray-600 mt-1">
                    {policy.description}
                  </Text>
                )}
              </div>
            ))}
          </div>
        </Card>
        
        {/* Policy Editor */}
        <Card className="lg:col-span-2">
          {selectedPolicy ? (
            <div className="space-y-4">
              <div className="flex justify-between items-center">
                <Title>Edit Policy: {selectedPolicy.name}</Title>
                <div className="flex space-x-2">
                  <Button
                    size="xs"
                    variant="light"
                    icon={PlayIcon}
                    loading={testing}
                    onClick={handleTest}
                  >
                    Test
                  </Button>
                  <Button
                    size="xs"
                    variant="light"
                    loading={saving}
                    onClick={handleSave}
                  >
                    Save
                  </Button>
                  <Button
                    size="xs"
                    loading={saving}
                    onClick={handleDeploy}
                    disabled={selectedPolicy.is_active}
                  >
                    {selectedPolicy.is_active ? 'Deployed' : 'Deploy'}
                  </Button>
                </div>
              </div>
              
              <Tabs>
                <TabList>
                  <Tab icon={DocumentTextIcon}>Details</Tab>
                  <Tab icon={CodeIcon}>Rego Code</Tab>
                  <Tab icon={PlayIcon}>Test Results</Tab>
                </TabList>
                <TabPanels>
                  <TabPanel>
                    <div className="space-y-4">
                      <div>
                        <Text>Policy Name</Text>
                        <TextInput
                          value={selectedPolicy.name}
                          onChange={(e) => setSelectedPolicy({
                            ...selectedPolicy,
                            name: e.target.value
                          })}
                          placeholder="Enter policy name"
                        />
                      </div>
                      <div>
                        <Text>Policy Type</Text>
                        <Select
                          value={selectedPolicy.policy_type}
                          onValueChange={(value) => setSelectedPolicy({
                            ...selectedPolicy,
                            policy_type: value
                          })}
                        >
                          {policyTypes.map((type) => (
                            <SelectItem key={type.value} value={type.value}>
                              {type.label}
                            </SelectItem>
                          ))}
                        </Select>
                      </div>
                      <div>
                        <Text>Description</Text>
                        <Textarea
                          value={selectedPolicy.description}
                          onChange={(e) => setSelectedPolicy({
                            ...selectedPolicy,
                            description: e.target.value
                          })}
                          placeholder="Describe what this policy does"
                          rows={3}
                        />
                      </div>
                    </div>
                  </TabPanel>
                  
                  <TabPanel>
                    <div className="space-y-2">
                      <Text>Rego Policy Code</Text>
                      <Textarea
                        value={selectedPolicy.rego_policy}
                        onChange={(e) => setSelectedPolicy({
                          ...selectedPolicy,
                          rego_policy: e.target.value
                        })}
                        placeholder="Enter Rego policy code"
                        rows={20}
                        className="font-mono text-sm"
                      />
                    </div>
                  </TabPanel>
                  
                  <TabPanel>
                    <div className="space-y-4">
                      <Title>Test Results</Title>
                      {testResults.length === 0 ? (
                        <Text>No test results yet. Click "Test" to run tests.</Text>
                      ) : (
                        <div className="space-y-2">
                          {testResults.map((result, index) => (
                            <div
                              key={index}
                              className={`p-3 rounded-lg ${
                                result.passed
                                  ? 'bg-green-50 border border-green-200'
                                  : 'bg-red-50 border border-red-200'
                              }`}
                            >
                              <div className="flex items-center space-x-2">
                                {result.passed ? (
                                  <CheckCircleIcon className="h-5 w-5 text-green-500" />
                                ) : (
                                  <ExclamationCircleIcon className="h-5 w-5 text-red-500" />
                                )}
                                <Text className="font-medium">
                                  Test Case {index + 1}: {result.passed ? 'PASSED' : 'FAILED'}
                                </Text>
                              </div>
                              {result.reason && (
                                <Text className="text-sm text-gray-600 mt-1">
                                  Reason: {result.reason}
                                </Text>
                              )}
                              <div className="mt-2 text-xs text-gray-500">
                                Expected: {result.expected ? 'Allowed' : 'Denied'} | 
                                Actual: {result.actual ? 'Allowed' : 'Denied'}
                              </div>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  </TabPanel>
                </TabPanels>
              </Tabs>
            </div>
          ) : (
            <div className="space-y-4">
              <Title>Create New Policy</Title>
              
              <div className="space-y-4">
                <div>
                  <Text>Policy Name *</Text>
                  <TextInput
                    value={newPolicy.name}
                    onChange={(e) => setNewPolicy({
                      ...newPolicy,
                      name: e.target.value
                    })}
                    placeholder="e.g., user_access_policy"
                  />
                </div>
                
                <div>
                  <Text>Policy Type *</Text>
                  <Select
                    value={newPolicy.policy_type}
                    onValueChange={(value) => setNewPolicy({
                      ...newPolicy,
                      policy_type: value
                    })}
                  >
                    {policyTypes.map((type) => (
                      <SelectItem key={type.value} value={type.value}>
                        {type.label}
                      </SelectItem>
                    ))}
                  </Select>
                </div>
                
                <div>
                  <Text>Description</Text>
                  <Textarea
                    value={newPolicy.description}
                    onChange={(e) => setNewPolicy({
                      ...newPolicy,
                      description: e.target.value
                    })}
                    placeholder="Describe what this policy does"
                    rows={3}
                  />
                </div>
                
                <div>
                  <Text>Rego Policy Code *</Text>
                  <Textarea
                    value={newPolicy.rego_policy}
                    onChange={(e) => setNewPolicy({
                      ...newPolicy,
                      rego_policy: e.target.value
                    })}
                    placeholder="Enter Rego policy code"
                    rows={15}
                    className="font-mono text-sm"
                    defaultValue={regoTemplate}
                  />
                  <Text className="text-xs text-gray-500 mt-1">
                    Use the template above or write your own Rego policy
                  </Text>
                </div>
                
                <div className="flex space-x-2">
                  <Button
                    variant="light"
                    onClick={() => setNewPolicy({
                      name: '',
                      policy_type: 'authorization',
                      rego_policy: regoTemplate,
                      description: '',
                    })}
                  >
                    Reset
                  </Button>
                  <Button
                    loading={saving}
                    onClick={handleCreate}
                    disabled={!newPolicy.name || !newPolicy.rego_policy}
                  >
                    Create Policy
                  </Button>
                </div>
              </div>
            </div>
          )}
        </Card>
      </div>
    </div>
  );
};

export default PolicyEditor;