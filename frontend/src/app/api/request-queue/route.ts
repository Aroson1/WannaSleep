import { NextRequest, NextResponse } from 'next/server';
import { getDatabase } from '@/lib/mongodb';
import { ObjectId } from 'mongodb';

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const { requestType, deviceId } = body;

    if (!requestType) {
      return NextResponse.json({ error: 'Request type is required' }, { status: 400 });
    }

    if (!['close_zoom_windows', 'join_current_class'].includes(requestType)) {
      return NextResponse.json({ error: 'Invalid request type' }, { status: 400 });
    }

    const db = await getDatabase();
    
    const result = await db.collection('request_queue').insertOne({
      requestType,
      deviceId: deviceId || null,
      status: 'pending',
      createdAt: new Date(),
    });

    return NextResponse.json({ 
      success: true, 
      id: result.insertedId,
      message: `Request "${requestType}" added to queue successfully`
    });

  } catch (error) {
    console.error('Error adding request to queue:', error);
    return NextResponse.json({ error: 'Failed to add request to queue' }, { status: 500 });
  }
}

export async function GET(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const deviceId = searchParams.get('deviceId');
    
    const db = await getDatabase();
    
    const query = deviceId ? { deviceId } : {};
    const requests = await db.collection('request_queue')
      .find(query)
      .sort({ createdAt: -1 })
      .limit(50)
      .toArray();

    return NextResponse.json(requests);

  } catch (error) {
    console.error('Error fetching request queue:', error);
    return NextResponse.json({ error: 'Failed to fetch request queue' }, { status: 500 });
  }
}

export async function DELETE(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const id = searchParams.get('id');

    if (!id) {
      return NextResponse.json({ error: 'Request ID is required' }, { status: 400 });
    }

    const db = await getDatabase();
    
    const result = await db.collection('request_queue').deleteOne({
      _id: new ObjectId(id)
    });

    if (result.deletedCount === 0) {
      return NextResponse.json({ error: 'Request not found' }, { status: 404 });
    }

    return NextResponse.json({ success: true, message: 'Request removed from queue' });

  } catch (error) {
    console.error('Error removing request from queue:', error);
    return NextResponse.json({ error: 'Failed to remove request from queue' }, { status: 500 });
  }
}