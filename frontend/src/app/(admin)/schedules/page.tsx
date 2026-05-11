'use client';

import React, { useEffect, useState } from 'react';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './schedules.module.css';

interface Schedule {
  id: string;
  checklistId: string;
  assignedTo: string[];
  frequency: string;
  active: boolean;
}

interface Checklist {
  id: string;
  title: string;
}

interface User {
  id: string;
  name: string;
}

export default function SchedulesPage() {
  const { user } = useAuth();
  const [schedules, setSchedules] = useState<Schedule[]>([]);
  const [checklists, setChecklists] = useState<Checklist[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [newSched, setNewSched] = useState({ checklistId: '', assignedTo: [] as string[], frequency: 'daily' });
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    if (!user) return;
    loadData();
  }, [user]);

  async function loadData() {
    try {
      const [sData, cData, uData] = await Promise.all([
        fetchAPI(`/orgs/${user!.orgId}/schedules`),
        fetchAPI(`/orgs/${user!.orgId}/checklists`),
        fetchAPI(`/orgs/${user!.orgId}/users`)
      ]);
      setSchedules(sData);
      setChecklists(cData);
      setUsers(uData.filter((u: any) => u.role === 'field-worker' || u.role === 'ops-admin'));
      if (cData.length > 0) setNewSched(prev => ({ ...prev, checklistId: cData[0].id }));
    } catch (err) {
      console.error('Failed to load schedule data:', err);
    } finally {
      setIsLoading(false);
    }
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newSched.checklistId || newSched.assignedTo.length === 0) {
      alert('Please select a checklist and at least one person.');
      return;
    }
    setIsSaving(true);
    try {
      await fetchAPI(`/orgs/${user!.orgId}/schedules`, {
        method: 'POST',
        body: JSON.stringify(newSched),
      });
      setShowModal(false);
      setNewSched({ checklistId: checklists[0]?.id || '', assignedTo: [], frequency: 'daily' });
      loadData();
    } catch (err) {
      alert('Failed to create schedule.');
    } finally {
      setIsSaving(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this schedule?')) return;
    try {
      await fetchAPI(`/orgs/${user!.orgId}/schedules/${id}`, { method: 'DELETE' });
      setSchedules(schedules.filter(s => s.id !== id));
    } catch (err) {
      alert('Failed to delete.');
    }
  };

  const getChecklistTitle = (id: string) => checklists.find(c => c.id === id)?.title || 'Unknown';
  const getUserNames = (ids: string[]) => ids.map(id => users.find(u => u.id === id)?.name).filter(Boolean).join(', ');

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Execution Schedules</h1>
        <button onClick={() => setShowModal(true)} className="btn-primary">
          Create Schedule
        </button>
      </div>

      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Checklist</th>
              <th>Assigned To</th>
              <th>Frequency</th>
              <th>Status</th>
              <th style={{ textAlign: 'right' }}>Actions</th>
            </tr>
          </thead>
          <tbody>
            {schedules.map((s) => (
              <tr key={s.id}>
                <td style={{ fontWeight: 600 }}>{getChecklistTitle(s.checklistId)}</td>
                <td>{getUserNames(s.assignedTo)}</td>
                <td style={{ textTransform: 'capitalize' }}>{s.frequency}</td>
                <td>
                  <span style={{ color: s.active ? 'var(--success)' : 'var(--text-muted)', fontWeight: 600 }}>
                    {s.active ? 'Active' : 'Paused'}
                  </span>
                </td>
                <td style={{ textAlign: 'right' }}>
                  <button onClick={() => handleDelete(s.id)} className={styles.deleteBtn}>Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showModal && (
        <div className={styles.modalOverlay}>
          <div className={styles.modal}>
            <h2 className={styles.modalTitle}>New Schedule</h2>
            <form onSubmit={handleCreate} className={styles.form}>
              <div>
                <label className={styles.label}>Select Checklist</label>
                <select 
                  className="input-field"
                  value={newSched.checklistId}
                  onChange={(e) => setNewSched({...newSched, checklistId: e.target.value})}
                >
                  {checklists.map(c => <option key={c.id} value={c.id}>{c.title}</option>)}
                </select>
              </div>
              <div>
                <label className={styles.label}>Assign To (Multi-select)</label>
                <select 
                  multiple
                  className="input-field"
                  style={{ height: 'auto', minHeight: '120px', padding: 'var(--space-2)' }}
                  value={newSched.assignedTo}
                  onChange={(e) => {
                    const values = Array.from(e.target.selectedOptions, option => option.value);
                    setNewSched({...newSched, assignedTo: values});
                  }}
                >
                  {users.map(u => <option key={u.id} value={u.id}>{u.name}</option>)}
                </select>
              </div>
              <div>
                <label className={styles.label}>Frequency</label>
                <select 
                  className="input-field"
                  value={newSched.frequency}
                  onChange={(e) => setNewSched({...newSched, frequency: e.target.value})}
                >
                  <option value="daily">Daily</option>
                  <option value="weekly">Weekly</option>
                  <option value="monthly">Monthly</option>
                </select>
              </div>
              <div className={styles.modalFooter}>
                <button type="button" onClick={() => setShowModal(false)} className={styles.cancelBtn}>Cancel</button>
                <button type="submit" className="btn-primary" disabled={isSaving}>
                  {isSaving ? 'Saving...' : 'Save Schedule'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
