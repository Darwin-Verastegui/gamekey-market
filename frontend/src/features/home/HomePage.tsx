import { useQuery } from '@tanstack/react-query';

import { fetchHealth } from '@/shared/api/health';

import styles from './HomePage.module.css';

export function HomePage() {
  const health = useQuery({ queryKey: ['health'], queryFn: fetchHealth });

  return (
    <section className={styles.page}>
      <h1 className={styles.title}>Hello World!</h1>
      <p className={styles.subtitle}>
        An Eneba-style marketplace for digital game keys. The catalog arrives in the next
        slice.
      </p>

      <div className={styles.statusCard}>
        <h2 className={styles.statusTitle}>API status</h2>
        {health.isPending && <p>Checking the API...</p>}
        {health.isError && (
          <p className={styles.error}>
            Could not reach the API. Is the backend running on port 8080?
          </p>
        )}
        {health.isSuccess && (
          <p>
            API: <strong>{health.data.status}</strong> · database:{' '}
            <strong>{health.data.db}</strong>
          </p>
        )}
      </div>
    </section>
  );
}
