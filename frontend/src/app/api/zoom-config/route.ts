import { NextRequest, NextResponse } from 'next/server';
import { getZoomConfig, saveZoomConfig } from '@/lib/database';
import { ZoomApiConfig } from '@/types/schedule';

export async function GET() {
  try {
    const config = await getZoomConfig();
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
    const configData: Omit<ZoomApiConfig, '_id'> = await request.json();
    
    // Validate required fields
    if (!configData.clientId || !configData.clientSecret || !configData.accountId) {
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