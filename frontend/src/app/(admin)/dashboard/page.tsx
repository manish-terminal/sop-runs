'use client';

import React, { useEffect, useState } from 'react';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './dashboard.module.css';

interface DashboardData {
  totalRuns: number;
  completedRuns: number;
  missedRuns: number;
  inProgressRuns: number;
  compliancePct: number;
  trend: Array<{
    date: string;
    total: number;
    completed: number;
    pct: number;
  }>;
}

export default function AdminDashboard() {
  const { user } = useAuth();
  const [data, setData] = useState<DashboardData | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    if (!user) return;

    async function loadDashboard() {
      try {
        const dashboardData = await fetchAPI(`/orgs/${user.orgId}/dashboard`);
        setData(dashboardData);
      } catch (err) {
        console.error('Failed to load dashboard:', err);
      } finally {
        setIsLoading(false);
      }
    }

    loadDashboard();
  }, [user]);

  if (isLoading) return <div>Loading dashboard...</div>;
  if (!data) return <div>Failed to load metrics.</div>;

  const stats = [
    { label: 'Total Runs', value: data.totalRuns, color: 'var(--text-primary)' },
    { label: 'Completed', value: data.completedRuns, color: 'var(--success)' },
    { label: 'In Progress', value: data.inProgressRuns, color: 'var(--warning)' },
    { label: 'Missed', value: data.missedRuns, color: 'var(--danger)' },
  ];

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Dashboard Overview</h1>
        <div className={styles.complianceBadge}>
          <span className={styles.complianceLabel}>Compliance Rate</span>
          <span className={styles.complianceValue}>{data.compliancePct.toFixed(1)}%</span>
        </div>
      </div>

      <div className={styles.statsGrid}>
        {stats.map((stat) => (
          <div key={stat.label} className="card">
            <div className={styles.statLabel}>{stat.label}</div>
            <div className={styles.statValue} style={{ color: stat.color }}>{stat.value}</div>
          </div>
        ))}
      </div>

      <div className="card" style={{ marginTop: 'var(--space-8)' }}>
        <h2 className={styles.cardTitle}>30-Day Compliance Trend</h2>
        <div className={styles.chartPlaceholder}>
          {/* In a real app, integrate a chart library like Recharts here */}
          <div className={styles.mockChart}>
            {data.trend.map((day, i) => (
              <div 
                key={day.date} 
                className={styles.chartBar} 
                style={{ 
                  height: `${Math.max(day.pct, 5)}%`,
                  opacity: 0.3 + (day.pct / 100) * 0.7
                }}
                title={`${day.date}: ${day.pct.toFixed(1)}%`}
              ></div>
            ))}
          </div>
          <div className={styles.chartLabels}>
            <span>{data.trend[0]?.date}</span>
            <span>{data.trend[data.trend.length - 1]?.date}</span>
          </div>
        </div>
      </div>
    </div>
  );
}
