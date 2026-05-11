'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './feed.module.css';

interface Run {
  id: string;
  checklistId: string;
  status: string;
  dueDate: string;
  totalSteps: number;
  doneSteps: number;
}

export default function WorkerFeed() {
  const { user } = useAuth();
  const [runs, setRuns] = useState<Run[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    if (!user) return;
    async function loadFeed() {
      try {
        const data = await fetchAPI('/me/feed');
        setRuns(data);
      } catch (err) {
        console.error('Failed to load feed:', err);
      } finally {
        setIsLoading(false);
      }
    }
    loadFeed();
  }, [user]);

  if (isLoading) return <div>Loading today's tasks...</div>;

  return (
    <div>
      <h1 className={styles.title}>Today's Tasks</h1>
      <p className={styles.date}>{new Date().toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' })}</p>

      <div className={styles.feedList}>
        {runs.map((run) => (
          <Link 
            key={run.id} 
            href={`/run/${run.id}`}
            className={`${styles.runCard} card`}
          >
            <div className={styles.runInfo}>
              <h2 className={styles.runTitle}>Checklist Run</h2>
              <p className={styles.runDetail}>{run.totalSteps} steps • {run.id.substring(0, 6).toUpperCase()}</p>
            </div>
            
            <div className={styles.runStatus}>
              {run.status === 'completed' ? (
                <span className={styles.statusCompleted}>✅ Done</span>
              ) : (
                <div className={styles.statusPending}>
                  <div className={styles.progressRing}>
                    {run.doneSteps}/{run.totalSteps}
                  </div>
                  <span>{run.status === 'in-progress' ? 'Resume' : 'Start'}</span>
                </div>
              )}
            </div>
          </Link>
        ))}

        {runs.length === 0 && (
          <div className={styles.emptyState}>
            <div className={styles.emptyIcon}>🎉</div>
            <h2>All caught up!</h2>
            <p>No more checklists assigned for today.</p>
          </div>
        )}
      </div>
    </div>
  );
}
