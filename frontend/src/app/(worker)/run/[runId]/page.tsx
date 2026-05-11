'use client';

import React, { useEffect, useState, useRef } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { fetchAPI } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import styles from './run.module.css';

interface Step {
  number: number;
  title: string;
  requirePhoto: boolean;
  requireGeo: boolean;
  requireSignature: boolean;
}

interface RunData {
  run: {
    id: string;
    checklistId: string;
    status: string;
    totalSteps: number;
    doneSteps: number;
  };
  checklist: {
    title: string;
    steps: Step[];
  };
}

export default function RunExecutionPage() {
  const { user } = useAuth();
  const router = useRouter();
  const { runId } = useParams();
  
  const [data, setData] = useState<any>(null);
  const [currentStepIndex, setCurrentStepIndex] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  
  // Step interaction state
  const [photo, setPhoto] = useState<string | null>(null);
  const [location, setLocation] = useState<{lat: number, lng: number} | null>(null);
  const [notes, setNotes] = useState('');
  const [gpsLoading, setGpsLoading] = useState(false);
  
  const fileInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!user) return;
    loadRun();
  }, [user, runId]);

  async function loadRun() {
    try {
      const runData = await fetchAPI(`/runs/${runId}`);
      // The backend returns { run, evidence, checklist } - adjusting based on actual API
      // Since I know my backend, I'll adapt to what I implemented
      setData(runData);
      
      // If run hasn't started, start it
      if (runData.run.status === 'pending') {
        await fetchAPI(`/runs/${runId}/start`, { method: 'POST' });
      }
      
      setCurrentStepIndex(runData.run.doneSteps);
    } catch (err) {
      console.error('Failed to load run:', err);
    } finally {
      setIsLoading(false);
    }
  }

  const handlePhotoCapture = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      const reader = new FileReader();
      reader.onloadend = () => {
        setPhoto(reader.result as string);
      };
      reader.readAsDataURL(file);
    }
  };

  const captureGPS = () => {
    setGpsLoading(true);
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setLocation({ lat: pos.coords.latitude, lng: pos.coords.longitude });
        setGpsLoading(false);
      },
      (err) => {
        console.error('GPS failed:', err);
        setGpsLoading(false);
        alert('Failed to get location. Please ensure GPS is enabled.');
      },
      { timeout: 10000 }
    );
  };

  const handleCompleteStep = async () => {
    const step = data.checklist.steps[currentStepIndex];
    
    // Validations
    if (step.requirePhoto && !photo) return alert('Photo required for this step.');
    if (step.requireGeo && !location) return alert('GPS location required.');

    setIsSubmitting(true);
    try {
      // Step number is 1-indexed in API
      const stepNum = currentStepIndex + 1;
      
      await fetchAPI(`/runs/${runId}/steps/${stepNum}/check`, {
        method: 'POST',
        body: JSON.stringify({
          latitude: location?.lat || 0,
          longitude: location?.lng || 0,
          notes: notes,
          photoBase64: photo ? photo.split(',')[1] : undefined
        }),
      });

      // Reset step state
      setPhoto(null);
      setLocation(null);
      setNotes('');

      if (currentStepIndex + 1 < data.checklist.steps.length) {
        setCurrentStepIndex(currentStepIndex + 1);
      } else {
        // Run finished
        router.push('/feed?completed=true');
      }
    } catch (err) {
      alert('Failed to save step. Please try again.');
    } finally {
      setIsSubmitting(false);
    }
  };

  if (isLoading || !data) return <div className={styles.loader}>Loading run...</div>;

  const currentStep = data.checklist.steps[currentStepIndex];
  const progress = ((currentStepIndex) / data.checklist.steps.length) * 100;

  return (
    <div className={styles.runContainer}>
      <div className={styles.progressBar}>
        <div className={styles.progressFill} style={{ width: `${progress}%` }}></div>
      </div>

      <div className={styles.header}>
        <span className={styles.stepCounter}>Step {currentStepIndex + 1} of {data.checklist.steps.length}</span>
        <h1 className={styles.stepTitle}>{currentStep.title}</h1>
      </div>

      <div className={styles.interactionArea}>
        {currentStep.requirePhoto && (
          <div className={styles.interactionBlock}>
            <label className={styles.blockLabel}>Photo Evidence Required</label>
            {photo ? (
              <div className={styles.photoPreview} onClick={() => fileInputRef.current?.click()}>
                <img src={photo} alt="Evidence" />
                <div className={styles.photoOverlay}>Change Photo</div>
              </div>
            ) : (
              <button className={styles.photoBtn} onClick={() => fileInputRef.current?.click()}>
                <span className={styles.icon}>📷</span>
                Take Photo
              </button>
            )}
            <input 
              type="file" 
              ref={fileInputRef} 
              style={{ display: 'none' }} 
              accept="image/*" 
              capture="environment" 
              onChange={handlePhotoCapture}
            />
          </div>
        )}

        {currentStep.requireGeo && (
          <div className={styles.interactionBlock}>
            <label className={styles.blockLabel}>GPS Verification</label>
            <button 
              className={`${styles.geoBtn} ${location ? styles.geoBtnSuccess : ''}`} 
              onClick={captureGPS}
              disabled={gpsLoading}
            >
              <span className={styles.icon}>{location ? '📍' : '📡'}</span>
              {gpsLoading ? 'Fetching GPS...' : location ? 'Location Captured' : 'Get My Location'}
            </button>
            {location && <p className={styles.geoText}>{location.lat.toFixed(6)}, {location.lng.toFixed(6)}</p>}
          </div>
        )}

        <div className={styles.interactionBlock}>
          <label className={styles.blockLabel}>Notes (Optional)</label>
          <textarea 
            className={styles.notesArea}
            placeholder="Add any observations..."
            value={notes}
            onChange={(e) => setNotes(e.target.value)}
          />
        </div>
      </div>

      <div className={styles.footer}>
        <button 
          className="btn-worker" 
          onClick={handleCompleteStep}
          disabled={isSubmitting || (currentStep.requirePhoto && !photo) || (currentStep.requireGeo && !location)}
        >
          {isSubmitting ? 'Saving...' : currentStepIndex + 1 === data.checklist.steps.length ? 'Finish Run' : 'Complete Step'}
        </button>
      </div>
    </div>
  );
}
