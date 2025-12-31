import { NextRequest, NextResponse } from 'next/server';
import { getZoomConfig, saveZoomConfig } from '@/lib/database';
import { ZoomApiConfig } from '@/types/schedule';

export async function GET(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const deviceId = searchParams.get('deviceId') || undefined;
    
    const config = await getZoomConfig(deviceId);
    return NextResponse.json(config);
  } catch (error) {
    console.error('Error fetching zoom config:', error);
    return NextResponse.json(
      { error: 'Failed to fetch zoom config' },
      { status: 500 }
    );
  }
}

export async function POST(request: NextRequest) {
  try {
    const configData: Omit<ZoomApiConfig, '_id'> & { deviceId?: string } = await request.json();
    
    // Validate required fields if enabled
    if (configData.enabled && (!configData.clientId || !configData.clientSecret || !configData.accountId)) {
      return NextResponse.json(
        { error: 'Missing required fields: clientId, clientSecret, accountId' },
        { status: 400 }
      );
    }
    
    const savedConfig = await saveZoomConfig(configData);
    return NextResponse.json(savedConfig);
  } catch (error) {
    console.error('Error saving zoom config:', error);
    return NextResponse.json(
      { error: 'Failed to save zoom config' },
      { status: 500 }
    );
  }
}