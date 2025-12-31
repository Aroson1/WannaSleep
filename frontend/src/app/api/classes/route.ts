import { NextRequest, NextResponse } from 'next/server';
import { getAllClasses, getClassesByDeviceId, createClass, updateClass, deleteClass } from '@/lib/database';
import { ClassSchedule } from '@/types/schedule';

export async function GET(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const deviceId = searchParams.get('deviceId');
    
    let classes;
    if (deviceId) {
      classes = await getClassesByDeviceId(deviceId);
    } else {
      classes = await getAllClasses();
    }
    return NextResponse.json(classes);
  } catch (error) {
    console.error('Error fetching classes:', error);
    return NextResponse.json(
      { error: 'Failed to fetch classes' },
      { status: 500 }
    );
  }
}

export async function POST(request: NextRequest) {
  try {
    const classData: Omit<ClassSchedule, '_id'> & { deviceId?: string } = await request.json();
    
    // Validate required fields
    if (!classData.day || !classData.time || !classData.subject) {
      return NextResponse.json(
        { error: 'Missing required fields: day, time, subject' },
        { status: 400 }
      );
    }
    
    const newClass = await createClass(classData);
    return NextResponse.json(newClass);
  } catch (error) {
    console.error('Error creating class:', error);
    return NextResponse.json(
      { error: 'Failed to create class' },
      { status: 500 }
    );
  }
}

export async function PUT(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const id = searchParams.get('id');
    
    if (!id) {
      return NextResponse.json(
        { error: 'Class ID is required' },
        { status: 400 }
      );
    }
    
    const classData: Partial<ClassSchedule> = await request.json();
    const updatedClass = await updateClass(id, classData);
    
    if (!updatedClass) {
      return NextResponse.json(
        { error: 'Class not found' },
        { status: 404 }
      );
    }
    
    return NextResponse.json(updatedClass);
  } catch (error) {
    console.error('Error updating class:', error);
    return NextResponse.json(
      { error: 'Failed to update class' },
      { status: 500 }
    );
  }
}

export async function DELETE(request: NextRequest) {
  try {
    const { searchParams } = new URL(request.url);
    const id = searchParams.get('id');
    
    if (!id) {
      return NextResponse.json(
        { error: 'Class ID is required' },
        { status: 400 }
      );
    }
    
    const deleted = await deleteClass(id);
    
    if (!deleted) {
      return NextResponse.json(
        { error: 'Class not found' },
        { status: 404 }
      );
    }
    
    return NextResponse.json({ success: true });
  } catch (error) {
    console.error('Error deleting class:', error);
    return NextResponse.json(
      { error: 'Failed to delete class' },
      { status: 500 }
    );
  }
}