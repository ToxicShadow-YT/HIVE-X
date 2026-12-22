import { Link, useParams } from 'react-router-dom'
import { useCorrelation } from '@/api/hooks'
import styles from './correlations.module.scss'

export function CorrelationDetailPage() {
  const { id } = useParams<{ id: string }>()
  const { data, isLoading, isError } = useCorrelation(Number(id))

  if (isLoading) return <div className={styles.loading}>LOADING ...</div>
  if (isError || !data)
    return <div className={styles.empty}>Correlation group not found.</div>

  const { group, events } = data
  return (
    <div className={styles.page}>
      <Link className={styles.link} to="/correlations">
        ← CORRELATIONS
      </Link>
      <header>
        <h1 className={styles.title}>Activity from {group.source_ip}</h1>
        <p className={styles.note}>{group.correlation_basis}</p>
      </header>
      <section className={styles.evidence}>
        <h2>Correlation evidence</h2>
        <ul>
          {group.evidence.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
        <p>
          Window:{' '}
          {new Date(group.window_start).toLocaleString(undefined, {
            timeZone: 'UTC',
          })}{' '}
          UTC · {group.window_seconds}s
        </p>
      </section>
      <section>
        <h2>Event timeline</h2>
        {!events.length ? (
          <p className={styles.empty}>No events in this window.</p>
        ) : (
          <ol className={styles.timeline}>
            {events.map((event) => (
              <li key={`${event.id}-${event.timestamp}`}>
                <time dateTime={event.timestamp}>
                  {new Date(event.timestamp).toLocaleString()}
                </time>
                <strong>
                  {event.service_type.toUpperCase()} · {event.event_type}
                </strong>
                <span>
                  Risk {event.risk_score} · {event.severity.toUpperCase()}
                </span>
                {event.risk_reasons?.length ? (
                  <ul>
                    {event.risk_reasons.map((reason) => (
                      <li key={reason}>{reason}</li>
                    ))}
                  </ul>
                ) : null}
                <code>{JSON.stringify(event.service_data ?? {})}</code>
              </li>
            ))}
          </ol>
        )}
      </section>
    </div>
  )
}
