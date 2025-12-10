import React from 'react';
import { BellIcon, UserCircleIcon, Cog6ToothIcon } from '@heroicons/react/24/outline';
import useAuthStore from '../store/authStore';

const Header: React.FC = () => {
  const { user, logout } = useAuthStore();

  return (
    <header className="bg-white shadow">
      <div className="px-6 py-4 flex items-center justify-between">
        {/* Left side - Logo and title */}
        <div className="flex items-center space-x-4">
          <div className="flex items-center space-x-2">
            <div className="h-8 w-8 bg-blue-600 rounded-lg flex items-center justify-center">
              <span className="text-white font-bold">AG</span>
            </div>
            <h1 className="text-xl font-semibold text-gray-900">
              Agentic Gateway
            </h1>
          </div>
          
          {/* Environment badge */}
          <span className="px-2 py-1 text-xs font-medium bg-blue-100 text-blue-800 rounded">
            Production
          </span>
        </div>

        {/* Right side - User actions */}
        <div className="flex items-center space-x-4">
          {/* Notifications */}
          <button className="relative p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-lg">
            <BellIcon className="h-5 w-5" />
            <span className="absolute top-1 right-1 h-2 w-2 bg-red-500 rounded-full"></span>
          </button>

          {/* Settings */}
          <button className="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-lg">
            <Cog6ToothIcon className="h-5 w-5" />
          </button>

          {/* User profile dropdown */}
          <div className="relative">
            <button className="flex items-center space-x-2 p-2 hover:bg-gray-100 rounded-lg">
              <UserCircleIcon className="h-8 w-8 text-gray-600" />
              <div className="text-left">
                <p className="text-sm font-medium text-gray-900">
                  {user?.name || 'User'}
                </p>
                <p className="text-xs text-gray-500">
                  {user?.role || 'Role'}
                </p>
              </div>
            </button>

            {/* Dropdown menu */}
            <div className="absolute right-0 mt-2 w-48 bg-white rounded-lg shadow-lg border border-gray-200 hidden group-hover:block">
              <div className="py-1">
                <a
                  href="#"
                  className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  Your Profile
                </a>
                <a
                  href="#"
                  className="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  Settings
                </a>
                <div className="border-t border-gray-200"></div>
                <button
                  onClick={logout}
                  className="block w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-gray-100"
                >
                  Sign out
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Stats bar */}
      <div className="bg-gray-50 border-t border-gray-200">
        <div className="px-6 py-2">
          <div className="flex items-center space-x-6 text-sm">
            <div>
              <span className="text-gray-600">Gateway Status: </span>
              <span className="font-medium text-green-600">Healthy</span>
            </div>
            <div>
              <span className="text-gray-600">Response Time: </span>
              <span className="font-medium">45ms</span>
            </div>
            <div>
              <span className="text-gray-600">Active Users: </span>
              <span className="font-medium">24</span>
            </div>
            <div>
              <span className="text-gray-600">Uptime: </span>
              <span className="font-medium">99.95%</span>
            </div>
          </div>
        </div>
      </div>
    </header>
  );
};

export default Header;