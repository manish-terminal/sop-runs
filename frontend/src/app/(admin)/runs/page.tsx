'use client';

import React, { useEffect, useState } from 'react';
import { fetchAPI, BASE_URL } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './runs.module.css';

interface Run {
  id: string;
  checklistId: string;
  assignedTo: string;
  status: string;
  dueDate: string;
  totalSteps: number;
  doneSteps: number;
  startedAt?: string;
  completedAt?: string;
}

export default function RunsPage() {
  const { user } = useAuth();
  const [runs, setRuns] = useState<Run[]>([]);
  const [date, setDate] = useState(new Date().toISOString().split('T')[0]);
  const [isLoading, setIsLoading] = useState(true);
  const [selectedRun, setSelectedRun] = useState<any>(null);
  const [evidence, setEvidence] = useState<any[]>([]);
  const [isModalLoading, setIsModalLoading] = useState(false);

  useEffect(() => {
    if (!user) return;
    loadRuns();
  }, [user, date]);

  async function loadRuns() {
    setIsLoading(true);
    try {
      const data = await fetchAPI(`/orgs/${user!.orgId}/runs?date=${date}`);
      setRuns(data);
    } catch (err) {
      console.error('Failed to load runs:', err);
    } finally {
      setIsLoading(false);
    }
  }

  async function handleViewEvidence(run: Run) {
    setSelectedRun(run);
    setIsModalLoading(true);
    try {
      const data = await fetchAPI(`/runs/${run.id}`);
      // data contains { run, evidence, checklist }
      setEvidence(data.evidence || []);
    } catch (err) {
      console.error('Failed to load evidence:', err);
      alert('Failed to load evidence for this run.');
    } finally {
      setIsModalLoading(false);
    }
  }

  const handleExport = () => {
    const token = localStorage.getItem('sessionToken');
    const url = `${BASE_URL}/orgs/${user!.orgId}/runs/export.csv?date=${date}`;
    
    // Trigger download with token in query for simplicity in this case, 
    // or better, fetch and create blob.
    window.open(`${url}&token=${token}`, '_blank');
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'completed': return 'var(--success)';
      case 'in-progress': return 'var(--warning)';
      case 'missed': return 'var(--danger)';
      default: return 'var(--text-muted)';
    }
  };

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Audit Log & Runs</h1>
        <div className={styles.actions}>
          <input 
            type="date" 
            className="input-field" 
            style={{ width: 'auto' }}
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
          <button onClick={handleExport} className="btn-primary">
            Export CSV
          </button>
        </div>
      </div>

      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Run ID</th>
              <th>Status</th>
              <th>Progress</th>
              <th>Started</th>
              <th>Completed</th>
              <th style={{ textAlign: 'right' }}>Action</th>
            </tr>
          </thead>
          <tbody>
            {runs.map((r) => (
              <tr key={r.id}>
                <td style={{ fontSize: '0.85rem', color: 'var(--text-muted)' }}>{r.id.substring(0, 8)}...</td>
                <td>
                  <span style={{ 
                    color: getStatusColor(r.status), 
                    fontWeight: 700, 
                    textTransform: 'uppercase',
                    fontSize: '0.75rem' 
                  }}>
                    {r.status}
                  </span>
                </td>
                <td>
                  <div className={styles.progressContainer}>
                    <div className={styles.progressBar} style={{ width: `${(r.doneSteps / r.totalSteps) * 100}%` }}></div>
                    <span className={styles.progressText}>{r.doneSteps}/{r.totalSteps}</span>
                  </div>
                </td>
                <td>{r.startedAt ? new Date(r.startedAt).toLocaleTimeString() : '-'}</td>
                <td>{r.completedAt ? new Date(r.completedAt).toLocaleTimeString() : '-'}</td>
                <td style={{ textAlign: 'right' }}>
                  <button 
                    className={styles.viewBtn}
                    onClick={() => handleViewEvidence(r)}
                  >
                    View Evidence
                  </button>
                </td>
              </tr>
            ))}
            {runs.length === 0 && !isLoading && (
              <tr>
                <td colSpan={6} style={{ textAlign: 'center', padding: 'var(--space-12)', color: 'var(--text-muted)' }}>
                  No runs found for this date.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {selectedRun && (
        <div className={styles.modalOverlay} onClick={() => setSelectedRun(null)}>
          <div className={styles.modalContent} onClick={e => e.stopPropagation()}>
            <div className={styles.modalHeader}>
              <h2>Evidence Trail: {selectedRun.id.substring(0, 8)}</h2>
              <button className={styles.closeBtn} onClick={() => setSelectedRun(null)}>&times;</button>
            </div>
            
            <div className={styles.modalBody}>
              {isModalLoading ? (
                <div style={{ textAlign: 'center', padding: 'var(--space-24)' }}>Loading evidence...</div>
              ) : evidence.length === 0 ? (
                <div style={{ textAlign: 'center', padding: 'var(--space-24)', color: 'var(--text-muted)' }}>
                  No evidence found for this run.
                </div>
              ) : (
                <div className={styles.evidenceList}>
                  {evidence.map((ev, i) => (
                    <div key={i} className={styles.evidenceCard}>
                      <div className={styles.evidenceMeta}>
                        <h3>Step {ev.stepNum}</h3>
                        <p>{new Date(ev.checkedAt).toLocaleString()}</p>
                      </div>
                      
                      {ev.photoKey && (
                        <div className={styles.evidencePhoto}>
                          <img 
                            src={`${BASE_URL}/photos/${ev.photoKey}`} 
                            alt={`Step ${ev.stepNum} Evidence`} 
                            onError={(e) => {
                              (e.target as HTMLImageElement).src = 'https://via.placeholder.com/400x300?text=Photo+Not+Found';
                            }}
                          />
                        </div>
                      )}
                      
                      <div className={styles.evidenceDetails}>
                        {ev.latitude !== undefined && ev.latitude !== 0 && (
                          <p><strong>📍 Location:</strong> {ev.latitude.toFixed(6)}, {ev.longitude.toFixed(6)}</p>
                        )}
                        {ev.notes && (
                          <p><strong>📝 Notes:</strong> {ev.notes}</p>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
