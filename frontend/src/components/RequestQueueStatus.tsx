'use client';

import React, { useState, useEffect } from 'react';
import { Clock, CheckCircle, XCircle, Loader } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface QueueRequest {
  _id: string;
  requestType: string;
  status: string;
  createdAt: string;
  processedAt?: string;
  errorMsg?: string;
}

interface RequestQueueStatusProps {
  deviceId: string;
}

export default function RequestQueueStatus({ deviceId }: RequestQueueStatusProps) {
  const [requests, setRequests] = useState<QueueRequest[]>([]);
  const [loading, setLoading] = useState(true);

  const fetchRequests = async () => {
    try {
      const response = await fetch(`/api/request-queue?deviceId=${encodeURIComponent(deviceId)}`);
      if (response.ok) {
        const data = await response.json();
        setRequests(data);
      }
    } catch (error) {
      console.error('Error fetching request queue:', error);
    } finally {
      setLoading(false);
    }
  };

  const clearRequest = async (id: string) => {
    try {
      const response = await fetch(`/api/request-queue?id=${id}&deviceId=${encodeURIComponent(deviceId)}`, {
        method: 'DELETE',
      });
      if (response.ok) {
        await fetchRequests(); // Refresh the list
      }
    } catch (error) {
      console.error('Error clearing request:', error);
    }
  };

  useEffect(() => {
    fetchRequests();
    // Auto-refresh every 10 seconds
    const interval = setInterval(fetchRequests, 10000);
    return () => clearInterval(interval);
  }, [deviceId]);

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'pending':
        return <Clock className="w-4 h-4 text-yellow-500" />;
      case 'processing':
        return <Loader className="w-4 h-4 text-blue-500 animate-spin" />;
      case 'completed':
        return <CheckCircle className="w-4 h-4 text-green-500" />;
      case 'failed':
        return <XCircle className="w-4 h-4 text-red-500" />;
      default:
        return <Clock className="w-4 h-4 text-gray-500" />;
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'pending':
        return 'bg-yellow-900/30 text-yellow-400 border-yellow-800';
      case 'processing':
        return 'bg-cyan-900/30 text-cyan-400 border-cyan-800';
      case 'completed':
        return 'bg-green-900/30 text-green-400 border-green-800';
      case 'failed':
        return 'bg-red-900/30 text-red-400 border-red-800';
      default:
        return 'bg-gray-800 text-gray-400 border-gray-700';
    }
  };

  const formatRequestType = (type: string) => {
    return type.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase());
  };

  if (loading) {
    return (
      <div className="bg-gray-900 rounded-lg shadow-sm border border-gray-800 p-4">
        <h3 className="text-lg font-semibold text-white mb-4">Request Queue Status</h3>
        <div className="flex items-center justify-center py-4">
          <Loader className="w-6 h-6 animate-spin text-cyan-500" />
          <span className="ml-2 text-gray-400">Loading...</span>
        </div>
      </div>
    );
  }

  return (
    <div className="bg-gray-900 rounded-lg shadow-sm border border-gray-800 p-4">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-white">Request Queue Status</h3>
        <Button onClick={fetchRequests} variant="outline" size="sm" className="border-gray-700 text-gray-300 hover:text-white hover:bg-gray-800">
          Refresh
        </Button>
      </div>
      
      {requests.length === 0 ? (
        <div className="py-6 text-center text-gray-500">
          <Clock className="w-8 h-8 mx-auto mb-2 text-gray-600" />
          <p>No requests in queue</p>
        </div>
      ) : (
        <div className="space-y-3">
          {requests.map((request) => (
            <div 
              key={request._id} 
              className={`flex flex-col sm:flex-row sm:items-center justify-between p-3 rounded-lg border gap-2 ${getStatusColor(request.status)}`}
            >
              <div className="flex items-center gap-3">
                {getStatusIcon(request.status)}
                <div>
                  <p className="font-medium">{formatRequestType(request.requestType)}</p>
                  <p className="text-sm opacity-75">
                    {new Date(request.createdAt).toLocaleString()}
                  </p>
                  {request.errorMsg && (
                    <p className="text-sm text-red-400 mt-1">{request.errorMsg}</p>
                  )}
                </div>
              </div>
              <div className="flex items-center gap-2">
                <span className="text-xs font-medium uppercase tracking-wide">
                  {request.status}
                </span>
                {(request.status === 'completed' || request.status === 'failed') && (
                  <Button
                    onClick={() => clearRequest(request._id)}
                    variant="ghost"
                    size="sm"
                    className="text-xs text-gray-400 hover:text-white hover:bg-gray-800"
                  >
                    Clear
                  </Button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}