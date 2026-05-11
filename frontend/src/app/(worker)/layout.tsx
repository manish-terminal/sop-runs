'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import styles from './worker.module.css';

export default function WorkerLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { user, isLoading } = useAuth();

  if (isLoading) return null;

  if (!user || (user.role !== 'field-worker' && user.role !== 'ops-admin')) {
    if (typeof window !== 'undefined') window.location.href = '/login';
    return null;
  }

  return (
    <div className={styles.container}>
      <header className={styles.header}>
        <div className={styles.orgName}>SOP RUNS</div>
        <div className={styles.userName}>{user.name}</div>
      </header>

      <main className={styles.main}>
        {children}
      </main>

      <nav className={styles.bottomNav}>
        <Link 
          href="/feed" 
          className={`${styles.navItem} ${pathname === '/feed' ? styles.navItemActive : ''}`}
        >
          <span className={styles.navIcon}>📋</span>
          <span className={styles.navLabel}>Today</span>
        </Link>
        <Link 
          href="/history" 
          className={`${styles.navItem} ${pathname === '/history' ? styles.navItemActive : ''}`}
        >
          <span className={styles.navIcon}>🕒</span>
          <span className={styles.navLabel}>History</span>
        </Link>
        <Link 
          href="/profile" 
          className={`${styles.navItem} ${pathname === '/profile' ? styles.navItemActive : ''}`}
        >
          <span className={styles.navIcon}>👤</span>
          <span className={styles.navLabel}>Profile</span>
        </Link>
      </nav>
    </div>
  );
}
