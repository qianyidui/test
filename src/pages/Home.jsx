import { Link } from 'react-router-dom'

const highlights = [
  {
    title: 'Regenerative practices',
    description:
      'Cover crops, rotational grazing, and composting keep our soil thriving all season long.',
  },
  {
    title: 'Flavor-first harvests',
    description:
      'We focus on heritage varietals that balance nutrition, flavor, and resilience in the field.',
  },
  {
    title: 'Open farm events',
    description:
      'Community tours, tasting flights, and volunteer days connect neighbors with the land.',
  },
]

function Home() {
  return (
    <>
      <section className="panel home-hero">
        <p className="eyebrow">Skagit Valley, Washington</p>
        <h1>Greenfield Collective</h1>
        <p className="lede">
          A biodiverse farm dedicated to transparent food systems and restoring the health of the soil we
          depend on.
        </p>
        <div className="actions">
          <Link className="button" to="/farm">
            Meet the farm
          </Link>
          <a className="ghost-link" href="mailto:hello@greenfield.farm">
            Volunteer with us
          </a>
        </div>
      </section>

      <section className="panel home-highlights">
        <div className="section-heading">
          <p className="eyebrow">What to expect</p>
          <h2>Stewardship you can see in every row</h2>
        </div>
        <div className="feature-grid">
          {highlights.map((highlight) => (
            <article key={highlight.title} className="feature-card">
              <h3>{highlight.title}</h3>
              <p>{highlight.description}</p>
            </article>
          ))}
        </div>
      </section>
    </>
  )
}

export default Home
