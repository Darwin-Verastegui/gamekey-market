import { Link, Outlet } from 'react-router-dom';

import styles from './AppLayout.module.css';

export function AppLayout() {
  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <Link to="/" className={styles.brand}>
          gamekey<span className={styles.brandAccent}>market</span>
        </Link>
      </header>

      <main className={styles.main}>
        <Outlet />
      </main>

      <footer className={styles.footer}>
        <p>Fictional products and simulated payments. Not affiliated with Eneba.</p>
      </footer>
    </div>
  );
}
