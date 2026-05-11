'use client';

import React, { useEffect, useState } from 'react';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from '../worker.module.css';

interface Run {
  id: string;
  checklistId: string;
  status: string;
  dueDate: string;
  totalSteps: number;
  doneSteps: number;
  completedAt?: string;
}

export default function HistoryPage() {
  const { user } = useAuth();
  const [runs, setRuns] = useState<Run[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    if (!user) return;
    async function loadHistory() {
      try {
        const data = await fetchAPI('/me/history');
        // Sort by date descending
        const sorted = data.sort((a: Run, b: Run) => 
          new Date(b.dueDate).getTime() - new Date(a.dueDate).getTime()
        );
        setRuns(sorted);
      } catch (err) {
        console.error('Failed to load history:', err);
      } finally {
        setIsLoading(false);
      }
    }
    loadHistory();
  }, [user]);

  if (isLoading) return <div className={styles.loader}>Loading history...</div>;

  return (
    <div style={{ padding: 'var(--space-6)' }}>
      <h1 className={styles.title}>Your History</h1>
      <p className={styles.date}>Past SOP executions</p>

      <div className={styles.feedList} style={{ marginTop: 'var(--space-8)' }}>
        {runs.map((run) => (
          <div 
            key={run.id} 
            className={`${styles.runCard} card`}
            style={{ opacity: run.status === 'completed' ? 1 : 0.7 }}
          >
            <div className={styles.runInfo}>
              <h2 className={styles.runTitle}>
                {run.status === 'completed' ? '✅ COMPLETED' : '⭕ MISSED'}
              </h2>
              <p className={styles.runDetail}>
                {new Date(run.dueDate).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })}
              </p>
            </div>
            
            <div className={styles.runStatus}>
              <div className={styles.progressRing} style={{ borderColor: run.status === 'completed' ? 'var(--success)' : 'var(--danger)' }}>
                {run.doneSteps}/{run.totalSteps}
              </div>
            </div>
          </div>
        ))}

        {runs.length === 0 && (
          <div className={styles.emptyState}>
            <div className={styles.emptyIcon}>📭</div>
            <h2>No history yet</h2>
            <p>Your completed checklists will appear here.</p>
          </div>
        )}
      </div>
    </div>
  );
}
