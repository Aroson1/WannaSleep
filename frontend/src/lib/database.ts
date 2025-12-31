import { getDatabase } from '@/lib/mongodb';
import { ClassSchedule, ZoomApiConfig } from '@/types/schedule';
import { ObjectId } from 'mongodb';

const COLLECTION_CLASSES = 'classes';
const COLLECTION_ZOOM_CONFIG = 'zoom_config';

// Class Schedule operations
export async function getAllClasses(): Promise<ClassSchedule[]> {
  const db = await getDatabase();
  const classes = await db.collection(COLLECTION_CLASSES)
    .find({})
    .sort({ day: 1, time: 1 })
    .toArray();
  
  return classes.map(cls => ({
    ...cls,
    _id: cls._id.toString(),
  })) as ClassSchedule[];
}

export async function getClassesByDeviceId(deviceId: string): Promise<ClassSchedule[]> {
  const db = await getDatabase();
  const classes = await db.collection(COLLECTION_CLASSES)
    .find({ deviceId })
    .sort({ day: 1, time: 1 })
    .toArray();
  
  return classes.map(cls => ({
    ...cls,
    _id: cls._id.toString(),
  })) as ClassSchedule[];
}

export async function createClass(classData: Omit<ClassSchedule, '_id'> & { deviceId?: string }): Promise<ClassSchedule> {
  const db = await getDatabase();
  const now = new Date();
  
  const result = await db.collection(COLLECTION_CLASSES).insertOne({
    ...classData,
    createdAt: now,
    updatedAt: now,
  });
  
  const newClass = await db.collection(COLLECTION_CLASSES).findOne({ _id: result.insertedId });
  
  if (!newClass) {
    throw new Error('Failed to create class');
  }
  
  return {
    ...newClass,
    _id: newClass._id.toString(),
  } as ClassSchedule;
}

export async function updateClass(id: string, classData: Partial<ClassSchedule>): Promise<ClassSchedule | null> {
  const db = await getDatabase();
  const now = new Date();
  
  const result = await db.collection(COLLECTION_CLASSES).findOneAndUpdate(
    { _id: new ObjectId(id) },
    { 
      $set: { 
        ...classData, 
        updatedAt: now 
      } 
    },
    { returnDocument: 'after' }
  );
  
  if (!result) return null;
  
  return {
    ...result,
    _id: result._id.toString(),
  } as ClassSchedule;
}

export async function deleteClass(id: string): Promise<boolean> {
  const db = await getDatabase();
  const result = await db.collection(COLLECTION_CLASSES).deleteOne({ _id: new ObjectId(id) });
  return result.deletedCount === 1;
}

// Zoom API Config operations
export async function getZoomConfig(deviceId?: string): Promise<ZoomApiConfig | null> {
  const db = await getDatabase();
  const query = deviceId ? { deviceId } : {};
  const config = await db.collection(COLLECTION_ZOOM_CONFIG).findOne(query);
  
  if (!config) return null;
  
  return {
    ...config,
    _id: config._id.toString(),
  } as ZoomApiConfig;
}

export async function saveZoomConfig(configData: Omit<ZoomApiConfig, '_id'> & { deviceId?: string }): Promise<ZoomApiConfig> {
  const db = await getDatabase();
  const now = new Date();
  
  const query = configData.deviceId ? { deviceId: configData.deviceId } : {};
  const existingConfig = await db.collection(COLLECTION_ZOOM_CONFIG).findOne(query);
  
  if (existingConfig) {
    const result = await db.collection(COLLECTION_ZOOM_CONFIG).findOneAndUpdate(
      { _id: existingConfig._id },
      { 
        $set: { 
          ...configData, 
          updatedAt: now 
        } 
      },
      { returnDocument: 'after' }
    );
    
    if (!result) {
      throw new Error('Failed to update zoom config');
    }
    
    return {
      ...result,
      _id: result._id.toString(),
    } as ZoomApiConfig;
  } else {
    const result = await db.collection(COLLECTION_ZOOM_CONFIG).insertOne({
      ...configData,
      createdAt: now,
      updatedAt: now,
    });
    
    const newConfig = await db.collection(COLLECTION_ZOOM_CONFIG).findOne({ _id: result.insertedId });
    
    if (!newConfig) {
      throw new Error('Failed to create zoom config');
    }
    
    return {
      ...newConfig,
      _id: newConfig._id.toString(),
    } as ZoomApiConfig;
  }
}