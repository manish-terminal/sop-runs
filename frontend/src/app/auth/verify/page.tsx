'use client';

import React, { useEffect, useState, useRef } from 'react';
import { useSearchParams } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { fetchAPI } from '@/lib/api';
import styles from './verify.module.css';

export default function VerifyPage() {
  const searchParams = useSearchParams();
  const { login } = useAuth();
  const [error, setError] = useState<string | null>(null);
  const verifying = useRef(false);

  useEffect(() => {
    const token = searchParams.get('token');
    if (!token) {
      setError('Missing token in URL.');
      return;
    }

    if (verifying.current) return;
    verifying.current = true;

    async function verifyToken() {
      try {
        const data = await fetchAPI('/auth/verify', {
          method: 'POST',
          body: JSON.stringify({ token }),
        });
        
        const { sessionToken, ...user } = data;
        login(sessionToken, user);
      } catch (err: any) {
        setError(err.message || 'Verification failed. The link may be expired.');
      }
    }

    verifyToken();
  }, [searchParams, login]);

  return (
    <div className={styles.container}>
      {!error ? (
        <div className={styles.loader}>
          <div className={styles.spinner}></div>
          <p>Verifying your link...</p>
        </div>
      ) : (
        <div className={styles.errorCard}>
          <h1 style={{ color: 'var(--danger)', marginBottom: 'var(--space-4)' }}>Authentication Failed</h1>
          <p style={{ color: 'var(--text-secondary)', marginBottom: 'var(--space-6)' }}>{error}</p>
          <a href="/login" className="btn-primary">Back to Login</a>
        </div>
      )}
    </div>
  );
}
