'use client';

import React, { useEffect, useState } from 'react';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './users.module.css';

interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  active: boolean;
}

export default function UsersPage() {
  const { user } = useAuth();
  const [users, setUsers] = useState<User[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [inviteData, setInviteData] = useState({ email: '', name: '', role: 'field-worker' });
  const [isInviting, setIsInviting] = useState(false);

  useEffect(() => {
    if (!user) return;
    loadUsers();
  }, [user]);

  async function loadUsers() {
    try {
      const data = await fetchAPI(`/orgs/${user!.orgId}/users`);
      setUsers(data);
    } catch (err) {
      console.error('Failed to load users:', err);
    } finally {
      setIsLoading(false);
    }
  }

  const handleInvite = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsInviting(true);
    try {
      await fetchAPI(`/orgs/${user!.orgId}/users`, {
        method: 'POST',
        body: JSON.stringify(inviteData),
      });
      setShowModal(false);
      setInviteData({ email: '', name: '', role: 'field-worker' });
      loadUsers();
    } catch (err) {
      alert('Failed to invite user.');
    } finally {
      setIsInviting(false);
    }
  };

  const handleDelete = async (userId: string) => {
    if (!confirm('Are you sure you want to remove this user?')) return;
    try {
      await fetchAPI(`/orgs/${user!.orgId}/users/${userId}`, { method: 'DELETE' });
      setUsers(users.filter(u => u.id !== userId));
    } catch (err) {
      alert('Failed to remove user.');
    }
  };

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Team Members</h1>
        <button onClick={() => setShowModal(true)} className="btn-primary">
          Invite User
        </button>
      </div>

      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Email</th>
              <th>Role</th>
              <th>Status</th>
              <th style={{ textAlign: 'right' }}>Actions</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id}>
                <td style={{ fontWeight: 600 }}>{u.name}</td>
                <td>{u.email}</td>
                <td>
                  <span className={`${styles.badge} ${u.role === 'ops-admin' ? styles.badgeAdmin : styles.badgeWorker}`}>
                    {u.role === 'ops-admin' ? 'Admin' : 'Worker'}
                  </span>
                </td>
                <td>
                  <span style={{ color: u.active ? 'var(--success)' : 'var(--text-muted)', fontWeight: 600 }}>
                    {u.active ? 'Active' : 'Invited'}
                  </span>
                </td>
                <td style={{ textAlign: 'right' }}>
                  <button 
                    onClick={() => handleDelete(u.id)} 
                    className={styles.deleteBtn}
                    disabled={u.id === user?.id}
                  >
                    Remove
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showModal && (
        <div className={styles.modalOverlay}>
          <div className={styles.modal}>
            <h2 className={styles.modalTitle}>Invite New Member</h2>
            <form onSubmit={handleInvite} className={styles.form}>
              <div>
                <label className={styles.label}>Full Name</label>
                <input
                  className="input-field"
                  placeholder="Rahul Kumar"
                  value={inviteData.name}
                  onChange={(e) => setInviteData({...inviteData, name: e.target.value})}
                  required
                />
              </div>
              <div>
                <label className={styles.label}>Email Address</label>
                <input
                  type="email"
                  className="input-field"
                  placeholder="rahul@company.com"
                  value={inviteData.email}
                  onChange={(e) => setInviteData({...inviteData, email: e.target.value})}
                  required
                />
              </div>
              <div>
                <label className={styles.label}>Role</label>
                <select 
                  className="input-field"
                  value={inviteData.role}
                  onChange={(e) => setInviteData({...inviteData, role: e.target.value})}
                >
                  <option value="field-worker">Field Worker</option>
                  <option value="ops-admin">Ops Admin</option>
                </select>
              </div>
              <div className={styles.modalFooter}>
                <button type="button" onClick={() => setShowModal(false)} className={styles.cancelBtn}>
                  Cancel
                </button>
                <button type="submit" className="btn-primary" disabled={isInviting}>
                  {isInviting ? 'Inviting...' : 'Send Invitation'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
