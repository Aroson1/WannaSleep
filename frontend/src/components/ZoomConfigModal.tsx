'use client';

import React, { useState, useEffect } from 'react';
import { ZoomApiConfig } from '@/types/schedule';
import { X, Save, Eye, EyeOff } from 'lucide-react';

interface ZoomConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export default function ZoomConfigModal({ isOpen, onClose }: ZoomConfigModalProps) {
  const [config, setConfig] = useState<Omit<ZoomApiConfig, '_id'>>({
    enabled: false,
    clientId: '',
    clientSecret: '',
    accountId: '',
    userId: '',
    accessToken: '',
    tokenExpiry: '',
  });
  const [loading, setLoading] = useState(false);
  const [showSecrets, setShowSecrets] = useState(false);

  useEffect(() => {
    if (isOpen) {
      fetchConfig();
    }
  }, [isOpen]);

  const fetchConfig = async () => {
    try {
      const response = await fetch('/api/zoom-config');
      if (response.ok) {
        const data = await response.json();
        if (data) {
          setConfig(data);
        }
      }
    } catch (error) {
      console.error('Error fetching zoom config:', error);
    }
  };

  const handleSave = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/zoom-config', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });

      if (response.ok) {
        onClose();
      } else {
        const error = await response.json();
        alert(`Error saving config: ${error.error}`);
      }
    } catch (error) {
      console.error('Error saving zoom config:', error);
      alert('Error saving configuration');
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  return (
    // add a glassmorphic effect background
    <div className="fixed inset-0 flex items-center justify-center z-50 backdrop-blur-sm bg-black bg-opacity-30">
      <div className="bg-white rounded-lg p-6 w-full max-w-md mx-4">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-xl font-bold">Zoom API Configuration</h2>
          <button
            onClick={onClose}
            className="p-1 hover:bg-gray-100 rounded"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <div className="space-y-4">
          <div className="flex items-center">
            <input
              type="checkbox"
              id="enabled"
              checked={config.enabled}
              onChange={(e) => setConfig({ ...config, enabled: e.target.checked })}
              className="mr-2"
            />
            <label htmlFor="enabled" className="font-medium">
              Enable Zoom API Integration
            </label>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Client ID
            </label>
            <input
              type="text"
              value={config.clientId}
              onChange={(e) => setConfig({ ...config, clientId: e.target.value })}
              className="w-full p-2 border border-gray-300 rounded-md"
              placeholder="Your Zoom OAuth Client ID"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Client Secret
            </label>
            <div className="relative">
              <input
                type={showSecrets ? 'text' : 'password'}
                value={config.clientSecret}
                onChange={(e) => setConfig({ ...config, clientSecret: e.target.value })}
                className="w-full p-2 border border-gray-300 rounded-md pr-10"
                placeholder="Your Zoom OAuth Client Secret"
              />
              <button
                type="button"
                onClick={() => setShowSecrets(!showSecrets)}
                className="absolute right-2 top-2 p-1 hover:bg-gray-100 rounded"
              >
                {showSecrets ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Account ID
            </label>
            <input
              type="text"
              value={config.accountId}
              onChange={(e) => setConfig({ ...config, accountId: e.target.value })}
              className="w-full p-2 border border-gray-300 rounded-md"
              placeholder="Your Zoom Account ID"
            />
          </div>

          {config.userId && (
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                User ID (Auto-populated)
              </label>
              <input
                type="text"
                value={config.userId}
                disabled
                className="w-full p-2 bg-gray-100 border border-gray-300 rounded-md"
              />
            </div>
          )}

          {config.accessToken && (
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Access Token Status
              </label>
              <div className="p-2 bg-green-50 border border-green-200 rounded-md">
                <span className="text-green-700 text-sm">
                  ✓ Token available {config.tokenExpiry && `(expires: ${new Date(config.tokenExpiry).toLocaleString()})`}
                </span>
              </div>
            </div>
          )}

          <div className="bg-blue-50 border border-blue-200 rounded-md p-3">
            <h3 className="font-medium text-blue-800 mb-2">Setup Instructions:</h3>
            <ol className="text-sm text-blue-700 space-y-1">
              <li>1. Go to Zoom App Marketplace</li>
              <li>2. Create a Server-to-Server OAuth app</li>
              <li>3. Copy Client ID, Client Secret, and Account ID</li>
              <li>4. Add required scopes: user:read, meeting:read</li>
            </ol>
          </div>
        </div>

        <div className="flex space-x-3 mt-6">
          <button
            onClick={handleSave}
            disabled={loading}
            className="flex-1 flex items-center justify-center px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50"
          >
            <Save className="w-4 h-4 mr-2" />
            {loading ? 'Saving...' : 'Save Configuration'}
          </button>
          <button
            onClick={onClose}
            className="px-4 py-2 border border-gray-300 text-gray-700 rounded-md hover:bg-gray-50"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}