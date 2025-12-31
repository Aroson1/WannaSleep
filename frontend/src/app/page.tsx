'use client';

import { useState } from 'react';
import Timetable from '@/components/Timetable';
import ZoomConfigModal from '@/components/ZoomConfigModal';
import RequestQueueStatus from '@/components/RequestQueueStatus';
import DeviceSetup from '@/components/DeviceSetup';
import { DeviceProvider, useDevice } from '@/contexts/DeviceContext';

function MainApp() {
  const [isConfigOpen, setIsConfigOpen] = useState(false);
  const { deviceId, clearDeviceId, isLoading } = useDevice();

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-white text-xl">Loading...</div>
      </div>
    );
  }

  if (!deviceId) {
    return <DeviceSetup onDeviceIdSet={(id) => {
      // This will be handled by the DeviceContext
      // We need to access setDeviceId from context
    }} />;
  }

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      {/* Header with device info */}
      <div className="bg-gray-900 border-b border-gray-800 py-3 px-4">
        <div className="max-w-7xl mx-auto flex flex-col sm:flex-row justify-between items-start sm:items-center gap-2">
          <div className="flex flex-col sm:flex-row sm:items-center gap-2 sm:gap-4">
            <h1 className="text-xl font-bold text-white">WannaSleep</h1>
            <span className="text-sm text-gray-400">
              Device: <code className="bg-gray-800 px-2 py-0.5 rounded font-mono text-cyan-400">{deviceId}</code>
            </span>
          </div>
          <button
            onClick={clearDeviceId}
            className="text-sm text-gray-400 hover:text-white transition-colors flex items-center space-x-1"
          >
            <span>Switch Device</span>
            <svg xmlns="http://www.w3.org/2000/svg" className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4" />
            </svg>
          </button>
        </div>
      </div>

      <div className="max-w-7xl mx-auto p-4 md:p-6 space-y-6">
        <Timetable onConfigOpen={() => setIsConfigOpen(true)} deviceId={deviceId} />
        <RequestQueueStatus deviceId={deviceId} />
      </div>
      <ZoomConfigModal 
        isOpen={isConfigOpen} 
        onClose={() => setIsConfigOpen(false)}
        deviceId={deviceId}
      />
    </div>
  );
}

function MainAppWrapper() {
  const { deviceId, setDeviceId, isLoading } = useDevice();

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-white text-xl">Loading...</div>
      </div>
    );
  }

  if (!deviceId) {
    return <DeviceSetup onDeviceIdSet={setDeviceId} />;
  }

  return <MainApp />;
}

export default function Home() {
  return (
    <DeviceProvider>
      <MainAppWrapper />
    </DeviceProvider>
  );
}
