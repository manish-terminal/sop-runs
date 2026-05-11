'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import styles from './admin.module.css';

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { user, logout, isLoading } = useAuth();

  if (isLoading) return null; // Or a full page loader

  if (!user || user.role !== 'ops-admin') {
    if (typeof window !== 'undefined') window.location.href = '/login';
    return null;
  }

  const navItems = [
    { label: 'Overview', path: '/dashboard' },
    { label: 'Checklists', path: '/checklists' },
    { label: 'Schedules', path: '/schedules' },
    { label: 'Runs', path: '/runs' },
    { label: 'Users', path: '/users' },
  ];

  return (
    <div className={styles.container}>
      <aside className={styles.sidebar}>
        <div className={styles.sidebarHeader}>
          <div className={styles.logo}>SOP RUNS</div>
        </div>
        
        <nav className={styles.nav}>
          {navItems.map((item) => (
            <Link 
              key={item.path} 
              href={item.path} 
              className={`${styles.navLink} ${pathname === item.path ? styles.navLinkActive : ''}`}
            >
              {item.label}
            </Link>
          ))}
        </nav>

        <div className={styles.sidebarFooter}>
          <div style={{ fontSize: '0.8rem', color: 'rgba(255,255,255,0.4)' }}>
            Logged in as
          </div>
          <div style={{ fontSize: '0.9rem', fontWeight: 600 }}>
            {user.name}
          </div>
        </div>
      </aside>

      <main className={styles.main}>
        <header className={styles.header}>
          <div style={{ fontWeight: 600, color: 'var(--text-secondary)' }}>
            Admin Control Panel
          </div>
          <button onClick={logout} className={styles.logoutBtn}>
            Logout
          </button>
        </header>
        
        <div className={styles.content}>
          {children}
        </div>
      </main>
    </div>
  );
}
