import { Link } from 'react-router-dom'
import { useCorrelations } from '@/api/hooks'
import styles from './correlations.module.scss'

export function CorrelationsPage() {
  const { data, isLoading, isError } = useCorrelations()

  return (
    <div className={styles.page}>
      <header>
        <h1 className={styles.title}>Cross-service activity</h1>
        <p className={styles.note}>
          Events are grouped only when they share a source IP and the configured
          UTC time window. This is a technical relationship, not proof of a single
          person or operator.
        </p>
      </header>
      {isLoading ? (
        <div className={styles.loading}>LOADING ...</div>
      ) : isError ? (
        <div className={styles.empty}>Unable to load correlation groups.</div>
      ) : data?.data.length ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Source IP</th>
              <th>Observed services</th>
              <th>Events</th>
              <th>First seen</th>
              <th>Last seen</th>
            </tr>
          </thead>
          <tbody>
            {data.data.map((group) => (
              <tr key={group.id}>
                <td>
                  <Link className={styles.link} to={`/correlations/${group.id}`}>
                    {group.source_ip}
                  </Link>
                </td>
                <td>
                  {group.services
                    .map((service) => service.toUpperCase())
                    .join(', ')}
                </td>
                <td>{group.event_count}</td>
                <td>{new Date(group.first_seen).toLocaleString()}</td>
                <td>{new Date(group.last_seen).toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <div className={styles.empty}>No multi-service groups observed yet.</div>
      )}
    </div>
  )
}
