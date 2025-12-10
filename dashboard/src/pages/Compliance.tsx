import React, { useState } from 'react';
import {
  Card,
  Title,
  Text,
  Button,
  Select,
  SelectItem,
  DatePicker,
  BarChart,
  DonutChart,
} from '@tremor/react';
import {
  DocumentArrowDownIcon,
  ExclamationTriangleIcon,
  ShieldCheckIcon,
} from '@heroicons/react/24/outline';

const CompliancePage: React.FC = () => {
  const [reportType, setReportType] = useState('hipaa');
  const [startDate, setStartDate] = useState(new Date(Date.now() - 30 * 24 * 60 * 60 * 1000));
  const [endDate, setEndDate] = useState(new Date());

  const complianceData = {
    hipaa: {
      totalChecks: 1250,
      passed: 1187,
      failed: 63,
      violations: [
        { type: 'PHI Access Without Authorization', count: 24 },
        { type: 'Excessive Data Export', count: 18 },
        { type: 'Missing Audit Trail', count: 12 },
        { type: 'Unencrypted Data Transmission', count: 9 },
      ],
    },
    gdpr: {
      totalChecks: 980,
      passed: 945,
      failed: 35,
      violations: [
        { type: 'Data Retention Violation', count: 15 },
        { type: 'Right to Erasure Not Honored', count: 10 },
        { type: 'Data Processing Without Consent', count: 7 },
        { type: 'International Data Transfer', count: 3 },
      ],
    },
    pci_dss: {
      totalChecks: 750,
      passed: 735,
      failed: 15,
      violations: [
        { type: 'Card Data Storage', count: 8 },
        { type: 'Encryption Violation', count: 4 },
        { type: 'Access Control Failure', count: 3 },
      ],
    },
  };

  const currentData = complianceData[reportType as keyof typeof complianceData];

  const generateReport = () => {
    alert(`Generating ${reportType.toUpperCase()} compliance report...`);
  };

  return (
    <div className="space-y-6">
      <div>
        <Title>Compliance Reporting</Title>
        <Text>Generate and view compliance reports for various regulations</Text>
      </div>

      <Card>
        <div className="flex justify-between items-center">
          <Title>Generate Report</Title>
          <Button
            icon={DocumentArrowDownIcon}
            onClick={generateReport}
          >
            Generate Report
          </Button>
        </div>

        <div className="mt-4 grid grid-cols-1 md:grid-cols-3 gap-4">
          <div>
            <Text>Report Type</Text>
            <Select value={reportType} onValueChange={setReportType}>
              <SelectItem value="hipaa">HIPAA Compliance</SelectItem>
              <SelectItem value="gdpr">GDPR Compliance</SelectItem>
              <SelectItem value="pci_dss">PCI DSS Compliance</SelectItem>
              <SelectItem value="security">Security Audit</SelectItem>
              <SelectItem value="custom">Custom Report</SelectItem>
            </Select>
          </div>

          <div>
            <Text>Start Date</Text>
            <input
              type="date"
              value={startDate.toISOString().split('T')[0]}
              onChange={(e) => setStartDate(new Date(e.target.value))}
              className="w-full px-3 py-2 border border-gray-300 rounded-md"
            />
          </div>

          <div>
            <Text>End Date</Text>
            <input
              type="date"
              value={endDate.toISOString().split('T')[0]}
              onChange={(e) => setEndDate(new Date(e.target.value))}
              className="w-full px-3 py-2 border border-gray-300 rounded-md"
            />
          </div>
        </div>
      </Card>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <Card>
          <div className="flex items-center space-x-3">
            <ShieldCheckIcon className="h-8 w-8 text-green-500" />
            <div>
              <Text>Passed Checks</Text>
              <Title>{currentData.passed.toLocaleString()}</Title>
            </div>
          </div>
        </Card>

        <Card>
          <div className="flex items-center space-x-3">
            <ExclamationTriangleIcon className="h-8 w-8 text-red-500" />
            <div>
              <Text>Failed Checks</Text>
              <Title>{currentData.failed.toLocaleString()}</Title>
            </div>
          </div>
        </Card>

        <Card>
          <div className="flex items-center space-x-3">
            <div className="h-8 w-8 bg-blue-500 rounded-lg flex items-center justify-center">
              <span className="text-white font-bold">C</span>
            </div>
            <div>
              <Text>Compliance Score</Text>
              <Title>
                {((currentData.passed / currentData.totalChecks) * 100).toFixed(1)}%
              </Title>
            </div>
          </div>
        </Card>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <Title>Compliance Overview</Title>
          <DonutChart
            data={[
              { name: 'Passed', value: currentData.passed },
              { name: 'Failed', value: currentData.failed },
            ]}
            category="value"
            index="name"
            colors={['green', 'red']}
            valueFormatter={(value) => `${value} checks`}
            className="mt-6"
          />
        </Card>

        <Card>
          <Title>Violations by Type</Title>
          <BarChart
            data={currentData.violations}
            categories={['count']}
            index="type"
            colors={['red']}
            valueFormatter={(value) => `${value} violations`}
            showLegend={false}
            className="mt-6"
          />
        </Card>
      </div>

      <Card>
        <Title>Recent Compliance Events</Title>
        <div className="mt-4">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead>
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Timestamp
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    User
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Event
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Regulation
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                    Severity
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {[
                  {
                    timestamp: '2024-01-15 10:45:00',
                    user: 'ai-agent-1',
                    event: 'Bulk PHI data export (1500 records)',
                    regulation: 'HIPAA',
                    severity: 'High',
                  },
                  {
                    timestamp: '2024-01-15 10:30:00',
                    user: 'analyst-3',
                    event: 'GDPR right to erasure request processed',
                    regulation: 'GDPR',
                    severity: 'Low',
                  },
                  {
                    timestamp: '2024-01-15 10:15:00',
                    user: 'admin',
                    event: 'Card data accessed without encryption',
                    regulation: 'PCI DSS',
                    severity: 'Critical',
                  },
                  {
                    timestamp: '2024-01-15 10:00:00',
                    user: 'ai-agent-2',
                    event: 'Data retention policy violation',
                    regulation: 'GDPR',
                    severity: 'Medium',
                  },
                  {
                    timestamp: '2024-01-15 09:45:00',
                    user: 'analyst-1',
                    event: 'Successful compliance audit',
                    regulation: 'HIPAA',
                    severity: 'Info',
                  },
                ].map((event, idx) => (
                  <tr key={idx}>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {event.timestamp}
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {event.user}
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-900">
                      {event.event}
                    </td>
                    <td className="px-4 py-3">
                      <span className="px-2 py-1 text-xs font-semibold bg-blue-100 text-blue-800 rounded-full">
                        {event.regulation}
                      </span>
                    </td>
                    <td className="px-4 py-3">
                      <span
                        className={`px-2 py-1 text-xs font-semibold rounded-full ${
                          event.severity === 'Critical'
                            ? 'bg-red-100 text-red-800'
                            : event.severity === 'High'
                            ? 'bg-orange-100 text-orange-800'
                            : event.severity === 'Medium'
                            ? 'bg-yellow-100 text-yellow-800'
                            : event.severity === 'Low'
                            ? 'bg-green-100 text-green-800'
                            : 'bg-gray-100 text-gray-800'
                        }`}
                      >
                        {event.severity}
                      </span>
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

export default CompliancePage;