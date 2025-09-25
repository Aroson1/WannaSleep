'use client';

import { useState } from 'react';
import Timetable from '@/components/Timetable';
import ZoomConfigModal from '@/components/ZoomConfigModal';

export default function Home() {
  const [isConfigOpen, setIsConfigOpen] = useState(false);

  return (
    <div className="min-h-screen bg-gray-50">
      <Timetable onConfigOpen={() => setIsConfigOpen(true)} />
      <ZoomConfigModal 
        isOpen={isConfigOpen} 
        onClose={() => setIsConfigOpen(false)} 
      />
    </div>
  );
}
