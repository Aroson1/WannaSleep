'use client';

import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';

interface DeviceContextType {
  deviceId: string | null;
  setDeviceId: (id: string) => void;
  clearDeviceId: () => void;
  isLoading: boolean;
}

const DeviceContext = createContext<DeviceContextType | undefined>(undefined);

const DEVICE_ID_KEY = 'wannasleep_device_id';

export function DeviceProvider({ children }: { children: ReactNode }) {
  const [deviceId, setDeviceIdState] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // Load device ID from localStorage on mount
    const storedId = localStorage.getItem(DEVICE_ID_KEY);
    if (storedId) {
      setDeviceIdState(storedId);
    }
    setIsLoading(false);
  }, []);

  const setDeviceId = (id: string) => {
    localStorage.setItem(DEVICE_ID_KEY, id);
    setDeviceIdState(id);
  };

  const clearDeviceId = () => {
    localStorage.removeItem(DEVICE_ID_KEY);
    setDeviceIdState(null);
  };

  return (
    <DeviceContext.Provider value={{ deviceId, setDeviceId, clearDeviceId, isLoading }}>
      {children}
    </DeviceContext.Provider>
  );
}

export function useDevice() {
  const context = useContext(DeviceContext);
  if (context === undefined) {
    throw new Error('useDevice must be used within a DeviceProvider');
  }
  return context;
}
