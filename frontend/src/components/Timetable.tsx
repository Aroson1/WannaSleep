'use client';

import React, { useState, useEffect } from 'react';
import { ClassSchedule, DAYS_OF_WEEK, TIME_SLOTS, DayOfWeek, TimeSlot } from '@/types/schedule';
import { Plus, Edit, Trash2, Save, X, Settings, Clock, Calendar, ExternalLink } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
// Removed unused import

interface TimetableProps {
  onConfigOpen: () => void;
}

export default function Timetable({ onConfigOpen }: TimetableProps) {
  const [classes, setClasses] = useState<ClassSchedule[]>([]);
  const [loading, setLoading] = useState(true);
  const [editingCell, setEditingCell] = useState<{ day: DayOfWeek; time: TimeSlot } | null>(null);
  const [allClassSubjects, setAllClassSubjects] = useState<string[]>([]);
  const [formData, setFormData] = useState({
    subject: '',
    link: '',
    duration: 60,
    isEnabled: true,
  });

  useEffect(() => {
    fetchClasses();
  }, []);

  const fetchClasses = async () => {
    try {
      const response = await fetch('/api/classes');
      if (response.ok) {
        const data = await response.json();
        setClasses(data);
        
        // Extract unique subjects for dropdown
        const subjects = [...new Set(data.map((cls: ClassSchedule) => cls.subject))].filter(Boolean) as string[];
        setAllClassSubjects(subjects);
      }
    } catch (error) {
      console.error('Error fetching classes:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleSaveClass = async () => {
    if (!editingCell) return;

    const existingClass = classes.find(
      cls => cls.day === editingCell.day && cls.time === editingCell.time
    );

    try {
      if (existingClass) {
        // Update existing class
        const response = await fetch(`/api/classes?id=${existingClass._id}`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(formData),
        });

        if (response.ok) {
          await fetchClasses(); // Refresh the classes list
        } else {
          console.error('Failed to update class');
        }
      } else {
        // Create new class
        const newClassData = {
          day: editingCell.day,
          time: editingCell.time,
          ...formData,
        };

        const response = await fetch('/api/classes', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(newClassData),
        });

        if (response.ok) {
          await fetchClasses(); // Refresh the classes list
        } else {
          console.error('Failed to create class');
        }
      }
      
      setEditingCell(null);
      setFormData({ subject: '', link: '', duration: 60, isEnabled: true });
    } catch (error) {
      console.error('Error saving class:', error);
    }
  };

  const handleDeleteClass = async (classToDelete: ClassSchedule) => {
    if (!classToDelete._id) return;

    try {
      const response = await fetch(`/api/classes?id=${classToDelete._id}`, {
        method: 'DELETE',
      });

      if (response.ok) {
        await fetchClasses(); // Refresh the classes list
      } else {
        console.error('Failed to delete class');
      }
    } catch (error) {
      console.error('Error deleting class:', error);
    }
  };

  const addRequestToQueue = async (requestType: string) => {
    try {
      const response = await fetch('/api/request-queue', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ requestType }),
      });

      if (response.ok) {
        const result = await response.json();
        console.log(`Request "${requestType}" added to queue:`, result);
        // You could add a toast notification here
        alert(`✅ Request "${requestType.replace('_', ' ')}" added to queue successfully!`);
      } else {
        console.error('Failed to add request to queue');
        alert('❌ Failed to add request to queue');
      }
    } catch (error) {
      console.error('Error adding request to queue:', error);
      alert('❌ Error adding request to queue');
    }
  };

  const handleEditClass = (day: DayOfWeek, time: TimeSlot) => {
    const existingClass = classes.find(cls => cls.day === day && cls.time === time);
    
    if (existingClass) {
      setFormData({
        subject: existingClass.subject,
        link: existingClass.link,
        duration: existingClass.duration || 60,
        isEnabled: existingClass.isEnabled,
      });
    } else {
      setFormData({ subject: '', link: '', duration: 60, isEnabled: true });
    }
    
    setEditingCell({ day, time });
  };

  const getClassForSlot = (day: DayOfWeek, time: TimeSlot) => {
    return classes.find(cls => cls.day === day && cls.time === time);
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <span className="ml-2 text-gray-600">Loading timetable...</span>
      </div>
    );
  }

  return (
    <div>
      {/* Header */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 gap-4">
        <div>
          <h1 className="text-2xl md:text-3xl font-bold text-gray-900 flex items-center gap-2">
            <Calendar className="w-6 h-6 md:w-8 md:h-8 text-blue-600" />
            Class Timetable
          </h1>
          <p className="text-gray-600 mt-1">Manage your weekly class schedule (8 AM - 6 PM, Weekdays only)</p>
        </div>
        <div className="flex gap-2 flex-wrap">
          <Button onClick={() => addRequestToQueue('close_zoom_windows')} variant="destructive" className="flex items-center gap-2">
            <X className="w-4 h-4" />
            Queue: Close Zoom
          </Button>
          <Button onClick={() => addRequestToQueue('join_current_class')} variant="default" className="flex items-center gap-2">
            <ExternalLink className="w-4 h-4" />
            Queue: Join Current Class
          </Button>
          <Button onClick={() => onConfigOpen()} variant="outline" className="flex items-center gap-2">
            <Settings className="w-4 h-4" />
            Zoom Settings
          </Button>
        </div>
      </div>

      {/* Mobile View - Card Layout */}
      <div className="block lg:hidden space-y-4">
        {DAYS_OF_WEEK.map(day => {
          const dayClasses = classes.filter(cls => cls.day === day);
          return (
            <div key={day} className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
              <div className="bg-gradient-to-r from-blue-500 to-purple-600 text-white p-4">
                <h3 className="font-semibold text-lg">{day}</h3>
              </div>
              <div className="p-4 space-y-3">
                {dayClasses.length > 0 ? (
                  dayClasses.map(cls => (
                    <div key={`${cls.day}-${cls.time}`} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                      <div className="flex-1">
                        <div className="flex items-center gap-2 text-sm font-medium text-gray-900">
                          <Clock className="w-4 h-4 text-blue-600" />
                          {cls.time}
                        </div>
                        <div className="text-gray-700 font-medium mt-1">{cls.subject}</div>
                        {cls.link && (
                          <a href={cls.link} target="_blank" rel="noopener noreferrer" 
                             className="inline-flex items-center gap-1 text-blue-600 text-sm hover:underline mt-1">
                            <ExternalLink className="w-3 h-3" />
                            Join Class
                          </a>
                        )}
                      </div>
                      <div className="flex gap-2">
                        <Button size="sm" variant="outline" onClick={() => handleEditClass(cls.day as DayOfWeek, cls.time as TimeSlot)}>
                          <Edit className="w-3 h-3" />
                        </Button>
                        <Button size="sm" variant="destructive" onClick={() => handleDeleteClass(cls)}>
                          <Trash2 className="w-3 h-3" />
                        </Button>
                      </div>
                    </div>
                  ))
                ) : (
                  <div className="text-center py-6 text-gray-500">
                    <p>No classes scheduled</p>
                    <Button size="sm" variant="outline" className="mt-2" onClick={() => handleEditClass(day as DayOfWeek, '09:00' as TimeSlot)}>
                      <Plus className="w-4 h-4 mr-1" />
                      Add Class
                    </Button>
                  </div>
                )}
              </div>
            </div>
          );
        })}
      </div>

      {/* Desktop View - Table Layout */}
      <div className="hidden lg:block">
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gradient-to-r from-blue-500 to-purple-600 text-white">
                <tr>
                  <th className="p-4 text-left font-semibold min-w-[120px]">Time</th>
                  {DAYS_OF_WEEK.map(day => (
                    <th key={day} className="p-4 text-left font-semibold min-w-[180px]">{day}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {TIME_SLOTS.map((time) => (
                  <tr key={time} className="border-b border-gray-100 hover:bg-gray-50">
                    <td className="p-4 font-medium text-gray-700 bg-gray-50 border-r border-gray-200">
                      <div className="flex items-center gap-2">
                        <Clock className="w-4 h-4 text-blue-600" />
                        {time}
                      </div>
                    </td>
                    {DAYS_OF_WEEK.map((day) => {
                      const classData = getClassForSlot(day, time);
                      return (
                        <td key={`${day}-${time}`} className="p-2 relative group">
                          {classData ? (
                            <div className="bg-gradient-to-br from-blue-50 to-purple-50 border border-blue-200 rounded-lg p-3 hover:shadow-md transition-shadow">
                              <div className="font-medium text-gray-900 mb-1">{classData.subject}</div>
                              {classData.link && (
                                <a href={classData.link} target="_blank" rel="noopener noreferrer" 
                                   className="inline-flex items-center gap-1 text-blue-600 text-sm hover:underline">
                                  <ExternalLink className="w-3 h-3" />
                                  Join
                                </a>
                              )}
                              <div className="flex gap-1 mt-2 opacity-0 group-hover:opacity-100 transition-opacity">
                                <Button size="sm" variant="outline" onClick={() => handleEditClass(day, time)}>
                                  <Edit className="w-3 h-3" />
                                </Button>
                                <Button size="sm" variant="destructive" onClick={() => handleDeleteClass(classData)}>
                                  <Trash2 className="w-3 h-3" />
                                </Button>
                              </div>
                            </div>
                          ) : (
                            <Button
                              variant="ghost"
                              className="w-full h-full min-h-[60px] text-gray-400 hover:text-gray-600 hover:bg-blue-50 border-2 border-dashed border-transparent hover:border-blue-200 rounded-lg transition-all flex flex-col items-center justify-center gap-1"
                              onClick={() => handleEditClass(day, time)}
                            >
                              <Plus className="w-4 h-4" />
                              <span className="text-xs">Add Class</span>
                            </Button>
                          )}
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {/* Edit Modal */}
      {editingCell && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-lg shadow-xl w-full max-w-md">
            <div className="p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-lg font-semibold text-gray-900">
                  {getClassForSlot(editingCell.day, editingCell.time) ? 'Edit Class' : 'Add Class'}
                </h3>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => setEditingCell(null)}
                >
                  <X className="w-4 h-4" />
                </Button>
              </div>
              
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Day & Time
                  </label>
                  <div className="text-sm text-gray-600 bg-gray-50 p-2 rounded">
                    {editingCell.day} at {editingCell.time}
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Subject
                  </label>
                  {allClassSubjects.length > 0 ? (
                    <Select value={formData.subject} onValueChange={(value) => setFormData({...formData, subject: value})}>
                      <SelectTrigger>
                        <SelectValue placeholder="Select or type a subject" />
                      </SelectTrigger>
                      <SelectContent>
                        {allClassSubjects.map(subject => (
                          <SelectItem key={subject} value={subject}>{subject}</SelectItem>
                        ))}
                        <SelectItem value="custom">+ Add New Subject</SelectItem>
                      </SelectContent>
                    </Select>
                  ) : (
                    <Input
                      value={formData.subject}
                      onChange={(e) => setFormData({...formData, subject: e.target.value})}
                      placeholder="Enter subject name"
                    />
                  )}
                </div>

                {formData.subject === 'custom' && (
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">
                      Custom Subject
                    </label>
                    <Input
                      value=""
                      onChange={(e) => setFormData({...formData, subject: e.target.value})}
                      placeholder="Enter custom subject name"
                    />
                  </div>
                )}

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Zoom Link (optional)
                  </label>
                  <Input
                    value={formData.link}
                    onChange={(e) => setFormData({...formData, link: e.target.value})}
                    placeholder="Leave empty to use default link"
                  />
                  <p className="text-xs text-gray-500 mt-1">
                    If empty, the system will use the default link from config
                  </p>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Duration (minutes)
                  </label>
                  <Input
                    type="number"
                    value={formData.duration}
                    onChange={(e) => setFormData({...formData, duration: parseInt(e.target.value) || 60})}
                    min="15"
                    max="180"
                  />
                </div>
              </div>

              <div className="flex gap-3 mt-6">
                <Button
                  onClick={handleSaveClass}
                  className="flex-1"
                >
                  <Save className="w-4 h-4 mr-2" />
                  Save Class
                </Button>
                <Button
                  variant="outline"
                  onClick={() => setEditingCell(null)}
                >
                  Cancel
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}