'use client';

import { useState } from 'react';
import Timetable from '@/components/Timetable';
import ZoomConfigModal from '@/components/ZoomConfigModal';
import RequestQueueStatus from '@/components/RequestQueueStatus';

export default function Home() {
  const [isConfigOpen, setIsConfigOpen] = useState(false);

  return (
    <div className="min-h-screen bg-gray-50 text-black">
      <div className="max-w-7xl mx-auto p-4 md:p-6 space-y-6">
        <Timetable onConfigOpen={() => setIsConfigOpen(true)} />
        <RequestQueueStatus />
      </div>
      <ZoomConfigModal 
        isOpen={isConfigOpen} 
        onClose={() => setIsConfigOpen(false)} 
      />
    </div>
  );
}
