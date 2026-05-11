'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './checklists.module.css';

interface Checklist {
  id: string;
  title: string;
  steps: any[];
  updatedAt: string;
}

export default function ChecklistsPage() {
  const { user } = useAuth();
  const [checklists, setChecklists] = useState<Checklist[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    if (!user) return;

    async function loadChecklists() {
      try {
        const data = await fetchAPI(`/orgs/${user.orgId}/checklists`);
        setChecklists(data);
      } catch (err) {
        console.error('Failed to load checklists:', err);
      } finally {
        setIsLoading(false);
      }
    }

    loadChecklists();
  }, [user]);

  const handleDelete = async (id: string) => {
    if (!confirm('Are you sure you want to delete this checklist?')) return;

    try {
      await fetchAPI(`/orgs/${user!.orgId}/checklists/${id}`, { method: 'DELETE' });
      setChecklists(checklists.filter(cl => cl.id !== id));
    } catch (err) {
      alert('Failed to delete checklist.');
    }
  };

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Checklists</h1>
        <Link href="/checklists/new" className="btn-primary">
          Create Checklist
        </Link>
      </div>

      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Title</th>
              <th>Steps</th>
              <th>Last Updated</th>
              <th style={{ textAlign: 'right' }}>Actions</th>
            </tr>
          </thead>
          <tbody>
            {checklists.map((cl) => (
              <tr key={cl.id}>
                <td style={{ fontWeight: 600 }}>{cl.title}</td>
                <td>{cl.steps?.length || 0} steps</td>
                <td>{new Date(cl.updatedAt).toLocaleDateString()}</td>
                <td style={{ textAlign: 'right' }}>
                  <div className={styles.actions}>
                    <Link href={`/checklists/${cl.id}`} className={styles.editBtn}>
                      Edit
                    </Link>
                    <button onClick={() => handleDelete(cl.id)} className={styles.deleteBtn}>
                      Delete
                    </button>
                  </div>
                </td>
              </tr>
            ))}
            {checklists.length === 0 && !isLoading && (
              <tr>
                <td colSpan={4} style={{ textAlign: 'center', padding: 'var(--space-12)', color: 'var(--text-muted)' }}>
                  No checklists created yet.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
