import Link from 'next/link';
import styles from './landing.module.css';

export default function LandingPage() {
  return (
    <div className={styles.container}>
      <header className={styles.header}>
        <div className={styles.logo}>SOP RUNS</div>
        <nav className={styles.nav}>
          <Link href="/login" className={styles.navLink}>Login</Link>
          <Link href="/onboarding" className="btn-primary">Get Started</Link>
        </nav>
      </header>

      <main className={styles.hero}>
        <div className={styles.heroContent}>
          <h1 className={styles.title}>
            Operational Excellence, <br />
            <span>Audit-Ready Always.</span>
          </h1>
          <p className={styles.subtitle}>
            The premium execution layer for SMB operations. Geotagged photo evidence, 
            real-time compliance tracking, and automated audit logs for your team.
          </p>
          <div className={styles.ctaGroup}>
            <Link href="/onboarding" className="btn-primary" style={{ height: '56px', padding: '0 var(--space-8)', fontSize: '1.1rem' }}>
              Create Organization
            </Link>
            <Link href="/login" className={styles.secondaryCta}>
              Sign In to Your Org →
            </Link>
          </div>
        </div>
        
        <div className={styles.heroVisual}>
          <div className={styles.mockDashboard}>
            <div className={styles.mockSidebar}></div>
            <div className={styles.mockContent}>
              <div className={styles.mockHeader}></div>
              <div className={styles.mockGrid}>
                <div className={styles.mockCard}></div>
                <div className={styles.mockCard}></div>
                <div className={styles.mockCard}></div>
              </div>
            </div>
          </div>
        </div>
      </main>

      <footer className={styles.footer}>
        <p>&copy; {new Date().getFullYear()} SOP Runs. Built for high-performance operations.</p>
      </footer>
    </div>
  );
}
