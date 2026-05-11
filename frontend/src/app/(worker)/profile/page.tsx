'use client';

import React from 'react';
import { useAuth } from '@/context/AuthContext';
import styles from '../worker.module.css';

export default function ProfilePage() {
  const { user, logout } = useAuth();

  if (!user) return null;

  return (
    <div style={{ padding: 'var(--space-6)' }}>
      <h1 style={{ fontSize: '2rem', marginBottom: 'var(--space-8)' }}>My Profile</h1>
      
      <div className="card" style={{ marginBottom: 'var(--space-8)' }}>
        <div style={{ marginBottom: 'var(--space-4)' }}>
          <label style={{ fontSize: '0.8rem', color: 'var(--text-muted)', display: 'block' }}>Full Name</label>
          <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>{user.name}</div>
        </div>
        
        <div style={{ marginBottom: 'var(--space-4)' }}>
          <label style={{ fontSize: '0.8rem', color: 'var(--text-muted)', display: 'block' }}>Email Address</label>
          <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>{user.email}</div>
        </div>
        
        <div>
          <label style={{ fontSize: '0.8rem', color: 'var(--text-muted)', display: 'block' }}>Role</label>
          <div style={{ 
            fontSize: '0.9rem', 
            fontWeight: 700, 
            textTransform: 'uppercase', 
            color: 'var(--primary)',
            background: 'rgba(230, 0, 126, 0.1)',
            display: 'inline-block',
            padding: '4px 12px',
            borderRadius: '100px',
            marginTop: '4px'
          }}>
            {user.role}
          </div>
        </div>
      </div>

      <button 
        onClick={logout} 
        className="btn-worker" 
        style={{ background: 'var(--danger)', color: 'white' }}
      >
        Log Out
      </button>

      <div style={{ marginTop: 'var(--space-12)', textAlign: 'center', color: 'var(--text-muted)', fontSize: '0.8rem' }}>
        <p>SOP Runs v1.0.0</p>
        <p>Organization ID: {user.orgId}</p>
      </div>
    </div>
  );
}
