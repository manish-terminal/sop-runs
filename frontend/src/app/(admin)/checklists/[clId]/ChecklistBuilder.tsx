'use client';

import React, { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './builder.module.css';

interface Step {
  title: string;
  requirePhoto: boolean;
  requireGeo: boolean;
  requireSignature: boolean;
}

interface ChecklistBuilderProps {
  clId?: string;
}

export default function ChecklistBuilder({ clId }: ChecklistBuilderProps) {
  const { user } = useAuth();
  const router = useRouter();
  const isEditing = !!clId;

  const [title, setTitle] = useState('');
  const [steps, setSteps] = useState<Step[]>([
    { title: '', requirePhoto: false, requireGeo: false, requireSignature: false }
  ]);
  const [isLoading, setIsLoading] = useState(isEditing);
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    if (isEditing && user) {
      async function loadChecklist() {
        try {
          const cl = await fetchAPI(`/orgs/${user!.orgId}/checklists/${clId}`);
          setTitle(cl.title);
          setSteps(cl.steps);
        } catch (err) {
          console.error('Failed to load checklist:', err);
          router.push('/checklists');
        } finally {
          setIsLoading(false);
        }
      }
      loadChecklist();
    }
  }, [isEditing, clId, user, router]);

  const addStep = () => {
    setSteps([...steps, { title: '', requirePhoto: false, requireGeo: false, requireSignature: false }]);
  };

  const updateStep = (index: number, field: keyof Step, value: any) => {
    const newSteps = [...steps];
    newSteps[index] = { ...newSteps[index], [field]: value };
    setSteps(newSteps);
  };

  const removeStep = (index: number) => {
    if (steps.length === 1) return;
    setSteps(steps.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title || steps.some(s => !s.title)) {
      alert('Please fill in all titles.');
      return;
    }

    setIsSaving(true);
    try {
      const url = isEditing 
        ? `/orgs/${user!.orgId}/checklists/${clId}` 
        : `/orgs/${user!.orgId}/checklists`;
      
      await fetchAPI(url, {
        method: isEditing ? 'PUT' : 'POST',
        body: JSON.stringify({ title, steps }),
      });
      router.push('/checklists');
    } catch (err) {
      alert('Failed to save checklist.');
    } finally {
      setIsSaving(false);
    }
  };

  if (isLoading) return <div>Loading checklist...</div>;

  return (
    <div className={styles.container}>
      <header className={styles.header}>
        <button onClick={() => router.back()} className={styles.backBtn}>← Back</button>
        <h1 className={styles.pageTitle}>{isEditing ? 'Edit Checklist' : 'New Checklist'}</h1>
      </header>

      <form onSubmit={handleSubmit} className={styles.form}>
        <div className="card">
          <label className={styles.label}>Checklist Title</label>
          <input
            className="input-field"
            placeholder="e.g. Daily Kitchen Opening"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
          />
        </div>

        <div className={styles.stepsContainer}>
          <h2 className={styles.sectionTitle}>Execution Steps</h2>
          {steps.map((step, index) => (
            <div key={index} className={`${styles.stepCard} card`}>
              <div className={styles.stepHeader}>
                <span className={styles.stepNumber}>Step {index + 1}</span>
                <button type="button" onClick={() => removeStep(index)} className={styles.removeBtn}>Remove</button>
              </div>
              
              <input
                className="input-field"
                placeholder="What needs to be done?"
                value={step.title}
                onChange={(e) => updateStep(index, 'title', e.target.value)}
                required
              />

              <div className={styles.toggles}>
                <label className={styles.toggle}>
                  <input
                    type="checkbox"
                    checked={step.requirePhoto}
                    onChange={(e) => updateStep(index, 'requirePhoto', e.target.checked)}
                  />
                  Require Photo
                </label>
                <label className={styles.toggle}>
                  <input
                    type="checkbox"
                    checked={step.requireGeo}
                    onChange={(e) => updateStep(index, 'requireGeo', e.target.checked)}
                  />
                  Require Location (GPS)
                </label>
                <label className={styles.toggle}>
                  <input
                    type="checkbox"
                    checked={step.requireSignature}
                    onChange={(e) => updateStep(index, 'requireSignature', e.target.checked)}
                  />
                  Require Signature
                </label>
              </div>
            </div>
          ))}

          <button type="button" onClick={addStep} className={styles.addBtn}>
            + Add Step
          </button>
        </div>

        <div className={styles.footer}>
          <button type="submit" className="btn-primary" disabled={isSaving}>
            {isSaving ? 'Saving...' : 'Save Checklist'}
          </button>
        </div>
      </form>
    </div>
  );
}
