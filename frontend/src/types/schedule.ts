export interface ClassSchedule {
  _id?: string;
  day: string;
  time: string;
  subject: string;
  link: string;
  isEnabled: boolean;
  duration?: number; // in minutes
  createdAt?: Date;
  updatedAt?: Date;
}

export interface ZoomApiConfig {
  _id?: string;
  enabled: boolean;
  clientId: string;
  clientSecret: string;
  accountId: string;
  userId?: string;
  accessToken?: string;
  tokenExpiry?: string;
  createdAt?: Date;
  updatedAt?: Date;
}

// Define the days of the week for the timetable (weekdays only)
export const DAYS_OF_WEEK = [
  'Monday',
  'Tuesday', 
  'Wednesday',
  'Thursday',
  'Friday'
] as const;

// Define time slots for the timetable (8 AM to 6 PM)
export const TIME_SLOTS = [
  '08:00', '09:00', '10:00',
  '11:05', '12:05', '13:00',
  '14:00', '15:00', '16:00',
  '17:00', '18:00'
] as const;

export type DayOfWeek = typeof DAYS_OF_WEEK[number];
export type TimeSlot = typeof TIME_SLOTS[number];