import React from 'react';
import { NavLink } from 'react-router-dom';
import {
  HomeIcon,
  ShieldCheckIcon,
  BeakerIcon,
  ChartBarIcon,
  DocumentCheckIcon,
  Cog6ToothIcon,
  UserGroupIcon,
} from '@heroicons/react/24/outline';

const Sidebar: React.FC = () => {
  const navigation = [
    { name: 'Dashboard', href: '/', icon: HomeIcon },
    { name: 'Intent Testing', href: '/testing', icon: BeakerIcon },
    { name: 'Policy Management', href: '/policies', icon: ShieldCheckIcon },
    { name: 'Compliance Reports', href: '/compliance', icon: DocumentCheckIcon },
    { name: 'Metrics & Analytics', href: '/metrics', icon: ChartBarIcon },
    { name: 'Admin', href: '/admin', icon: Cog6ToothIcon },
  ];

  const secondaryNavigation = [
    { name: 'Documentation', href: 'https://docs.agentic.example.com', icon: null },
    { name: 'API Reference', href: 'https://api.agentic.example.com/docs', icon: null },
    { name: 'Support', href: 'mailto:support@agentic.example.com', icon: null },
  ];

  return (
    <aside className="w-64 bg-white border-r border-gray-200">
      <div className="h-full flex flex-col">
        {/* Logo */}
        <div className="p-6 border-b border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="h-10 w-10 bg-blue-600 rounded-lg flex items-center justify-center">
              <span className="text-white font-bold text-lg">AG</span>
            </div>
            <div>
              <h2 className="text-lg font-semibold text-gray-900">
                Agentic Gateway
              </h2>
              <p className="text-sm text-gray-500">Secure AI Data Access</p>
            </div>
          </div>
        </div>

        {/* Main Navigation */}
        <nav className="flex-1 p-4 space-y-1">
          {navigation.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.name}
                to={item.href}
                className={({ isActive }) =>
                  `group flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors ${
                    isActive
                      ? 'bg-blue-50 text-blue-700'
                      : 'text-gray-700 hover:bg-gray-100 hover:text-gray-900'
                  }`
                }
              >
                {Icon && <Icon className="mr-3 h-5 w-5 flex-shrink-0" />}
                {item.name}
              </NavLink>
            );
          })}
        </nav>

        {/* User info */}
        <div className="p-4 border-t border-gray-200">
          <div className="flex items-center space-x-3">
            <div className="h-10 w-10 bg-gray-200 rounded-full flex items-center justify-center">
              <UserGroupIcon className="h-5 w-5 text-gray-600" />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium text-gray-900 truncate">
                System Administrator
              </p>
              <p className="text-xs text-gray-500 truncate">
                admin@agentic.example.com
              </p>
            </div>
          </div>
        </div>

        {/* Secondary Navigation */}
        <div className="p-4 border-t border-gray-200">
          <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
            Resources
          </h3>
          <ul className="space-y-2">
            {secondaryNavigation.map((item) => (
              <li key={item.name}>
                <a
                  href={item.href}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-sm text-gray-600 hover:text-gray-900 hover:underline"
                >
                  {item.name}
                </a>
              </li>
            ))}
          </ul>
        </div>

        {/* Version info */}
        <div className="p-4 border-t border-gray-200">
          <p className="text-xs text-gray-500">
            Version 1.0.0
            <br />
            © {new Date().getFullYear()} Agentic Gateway
          </p>
        </div>
      </div>
    </aside>
  );
};

export default Sidebar;