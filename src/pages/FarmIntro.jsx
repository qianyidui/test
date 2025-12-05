import { useEffect, useState } from 'react'

const FARM_INFO_ENDPOINT = new URL('api/farm.json', import.meta.env.BASE_URL).toString()

function FarmIntro() {
  const [info, setInfo] = useState(null)
  const [status, setStatus] = useState('loading')
  const [errorMessage, setErrorMessage] = useState('')
  const [refreshKey, setRefreshKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()

    async function loadFarmInfo() {
      setStatus('loading')
      setErrorMessage('')

      try {
        const response = await fetch(FARM_INFO_ENDPOINT, { signal: controller.signal })

        if (!response.ok) {
          throw new Error('The farm profile is not available right now.')
        }

        const data = await response.json()
        setInfo(data)
        setStatus('ready')
      } catch (error) {
        if (controller.signal.aborted) return
        setStatus('error')
        setErrorMessage(error.message || 'Something went wrong while loading the farm profile.')
      }
    }

    loadFarmInfo()

    return () => controller.abort()
  }, [refreshKey])

  const handleRetry = () => {
    setRefreshKey((prev) => prev + 1)
  }

  if (status === 'loading') {
    return (
      <section className="panel state-panel">
        <p className="eyebrow">Gathering the latest updates…</p>
        <h2>Loading the farm profile</h2>
        <p className="muted">This only takes a moment.</p>
      </section>
    )
  }

  if (status === 'error') {
    return (
      <section className="panel state-panel error">
        <h2>We ran into a bump</h2>
        <p>{errorMessage}</p>
        <button className="button" type="button" onClick={handleRetry}>
          Try again
        </button>
      </section>
    )
  }

  if (!info) {
    return null
  }

  return (
    <article className="farm-intro">
      <section className="farm-hero" style={{ backgroundImage: `linear-gradient(180deg, rgba(8, 24, 32, 0.25), rgba(8, 24, 32, 0.85)), url(${info.heroImage})` }}>
        <div className="wrap">
          <p className="eyebrow">{info.location}</p>
          <h1>{info.name}</h1>
          <p className="tagline">{info.tagline}</p>
        </div>
      </section>

      <section className="panel two-column">
        <div>
          <p className="eyebrow">History</p>
          <p>{info.history}</p>
        </div>
        <div>
          <p className="eyebrow">Mission</p>
          <p>{info.mission}</p>
        </div>
      </section>

      {Array.isArray(info.stats) && info.stats.length > 0 && (
        <section className="panel stats-panel">
          <div className="section-heading">
            <p className="eyebrow">Key stats</p>
            <h2>How we measure impact</h2>
          </div>
          <ul className="stats-grid">
            {info.stats.map((stat) => (
              <li key={stat.label}>
                <span className="stat-value">{stat.value}</span>
                <span className="stat-label">{stat.label}</span>
              </li>
            ))}
          </ul>
        </section>
      )}

      {Array.isArray(info.highlights) && info.highlights.length > 0 && (
        <section className="panel highlights-panel">
          <div className="section-heading">
            <p className="eyebrow">Highlights</p>
            <h2>What makes {info.name} special</h2>
          </div>
          <div className="highlight-list">
            {info.highlights.map((highlight) => (
              <article key={highlight.title} className="highlight-card">
                <h3>{highlight.title}</h3>
                <p>{highlight.description}</p>
              </article>
            ))}
          </div>
        </section>
      )}

      {Array.isArray(info.timeline) && info.timeline.length > 0 && (
        <section className="panel timeline-panel">
          <div className="section-heading">
            <p className="eyebrow">Growing season after season</p>
            <h2>Milestones we are proud of</h2>
          </div>
          <ol className="timeline">
            {info.timeline.map((entry) => (
              <li key={`${entry.year}-${entry.milestone}`}>
                <span className="timeline-year">{entry.year}</span>
                <p>{entry.milestone}</p>
              </li>
            ))}
          </ol>
        </section>
      )}

      {info.visit && (
        <section className="panel cta-panel">
          <div className="cta-content">
            <p className="eyebrow">Visit us</p>
            <h2>{info.visit.title}</h2>
            <p>{info.visit.description}</p>
          </div>
          <a className="button" href={info.visit.link} target="_blank" rel="noreferrer">
            Plan your visit
          </a>
        </section>
      )}
    </article>
  )
}

export default FarmIntro
