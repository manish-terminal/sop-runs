'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import styles from './onboarding.module.css';
import { fetchAPI } from '@/lib/api';

export default function OnboardingPage() {
  const [step, setStep] = useState(1);
  const [formData, setFormData] = useState({
    adminName: '',
    adminEmail: '',
    name: '',
  });
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const router = useRouter();

  const handleNext = () => {
    if (step === 1 && formData.adminName && formData.adminEmail) {
      setStep(2);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      await fetchAPI('/orgs', {
        method: 'POST',
        body: JSON.stringify(formData),
      });
      router.push('/login?msg=org_created');
    } catch (err: any) {
      setError(err.message || 'Failed to create organization.');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className={styles.container}>
      <div className={styles.card}>
        <div className={styles.progress}>
          <div className={`${styles.dot} ${step >= 1 ? styles.active : ''}`}></div>
          <div className={styles.line}></div>
          <div className={`${styles.dot} ${step >= 2 ? styles.active : ''}`}></div>
        </div>

        <h1 className={styles.title}>
          {step === 1 ? 'Start with your details' : 'About your company'}
        </h1>
        
        <form onSubmit={handleSubmit} className={styles.form}>
          {step === 1 ? (
            <>
              <div>
                <label className={styles.label}>Your Full Name</label>
                <input
                  className="input-field"
                  placeholder="John Doe"
                  value={formData.adminName}
                  onChange={(e) => setFormData({...formData, adminName: e.target.value})}
                  required
                />
              </div>
              <div>
                <label className={styles.label}>Work Email</label>
                <input
                  type="email"
                  className="input-field"
                  placeholder="john@company.com"
                  value={formData.adminEmail}
                  onChange={(e) => setFormData({...formData, adminEmail: e.target.value})}
                  required
                />
              </div>
              <button 
                type="button" 
                onClick={handleNext} 
                className="btn-primary" 
                style={{ width: '100%', marginTop: 'var(--space-4)' }}
                disabled={!formData.adminName || !formData.adminEmail}
              >
                Continue
              </button>
            </>
          ) : (
            <>
              <div>
                <label className={styles.label}>Organization Name</label>
                <input
                  className="input-field"
                  placeholder="Acme Corp"
                  value={formData.name}
                  onChange={(e) => setFormData({...formData, name: e.target.value})}
                  required
                  autoFocus
                />
              </div>
              <div className={styles.buttonGroup}>
                <button 
                  type="button" 
                  onClick={() => setStep(1)} 
                  className={styles.backBtn}
                >
                  Back
                </button>
                <button 
                  type="submit" 
                  className="btn-primary" 
                  style={{ flex: 1 }}
                  disabled={isLoading || !formData.name}
                >
                  {isLoading ? 'Creating...' : 'Create Account'}
                </button>
              </div>
            </>
          )}
        </form>

        {error && <div className={styles.error}>{error}</div>}
      </div>
    </div>
  );
}
