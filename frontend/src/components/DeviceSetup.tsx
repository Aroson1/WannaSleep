'use client';

import { useState } from 'react';

interface DeviceSetupProps {
  onDeviceIdSet: (id: string) => void;
}

export default function DeviceSetup({ onDeviceIdSet }: DeviceSetupProps) {
  const [deviceId, setDeviceId] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    const trimmedId = deviceId.trim();
    if (!trimmedId) {
      setError('Please enter a device ID');
      return;
    }

    if (trimmedId.length < 6) {
      setError('Device ID must be at least 6 characters');
      return;
    }

    setIsLoading(true);
    setError('');

    // Validate the device ID exists in the database (optional)
    try {
      const response = await fetch(`/api/classes?deviceId=${encodeURIComponent(trimmedId)}`);
      if (response.ok) {
        onDeviceIdSet(trimmedId);
      } else {
        // Even if no config exists, allow the device ID (it will create a new entry)
        onDeviceIdSet(trimmedId);
      }
    } catch {
      // Allow connection even if API fails (offline support)
      onDeviceIdSet(trimmedId);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-950 flex items-center justify-center p-4">
      <div className="w-full max-w-md">
        {/* Logo/Banner */}
        <div className="text-center mb-8">
          <h1 className="text-5xl font-bold text-white mb-2">
            WannaSleep
          </h1>
          <p className="text-gray-400 text-lg italic">
            When waking up for classes is just too much...
          </p>
        </div>

        {/* Device ID Form */}
        <div className="bg-gray-900 rounded-2xl p-8 shadow-2xl border border-gray-800">
          <div className="text-center mb-6">
            <h2 className="text-2xl font-semibold text-white mb-2">Connect Your Device</h2>
            <p className="text-gray-400 text-sm">
              Enter the Device ID shown in your WannaSleep terminal app
            </p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-6">
            <div>
              <label htmlFor="deviceId" className="block text-sm font-medium text-gray-300 mb-2">
                Device ID
              </label>
              <input
                type="text"
                id="deviceId"
                value={deviceId}
                onChange={(e) => setDeviceId(e.target.value.toUpperCase())}
                placeholder="e.g., WANNA-XXXXXX"
                className="w-full px-4 py-3 bg-gray-800 border border-gray-700 rounded-lg text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-cyan-500 focus:border-transparent font-mono text-center text-lg tracking-wider"
                disabled={isLoading}
              />
              {error && (
                <p className="mt-2 text-sm text-red-400">{error}</p>
              )}
            </div>

            <button
              type="submit"
              disabled={isLoading}
              className="w-full py-3 px-4 bg-cyan-600 text-white font-semibold rounded-lg hover:bg-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-500 focus:ring-offset-2 focus:ring-offset-gray-900 transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isLoading ? (
                <span className="flex items-center justify-center">
                  <svg className="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  Connecting...
                </span>
              ) : (
                'Connect'
              )}
            </button>
          </form>

          <div className="mt-6 pt-6 border-t border-gray-800">
            <p className="text-xs text-gray-500 text-center">
              Don't have a Device ID?<br />
              Run <code className="bg-gray-800 px-2 py-1 rounded text-cyan-400">./wannasleep --id</code> on your device
            </p>
          </div>
        </div>

        {/* Footer */}
        <div className="text-center mt-8">
          <p className="text-gray-500 text-sm">
            Automatic Zoom class scheduler
          </p>
        </div>
      </div>
    </div>
  );
}
