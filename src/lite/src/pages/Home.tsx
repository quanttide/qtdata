import { Link } from 'react-router-dom'
import { allRecipes } from '../services/content'

export default function Home() {
  return (
    <section className="liteList">
      <h1>Recipes</h1>
      <ul>
        {allRecipes().map((r) => (
          <li key={r.slug} className="liteItem">
            <Link to={`/recipes/${r.slug}`}>
              <p className="liteItemTag">{r.belongsTo}</p>
              <h2>{r.name}</h2>
              <p>{r.summary}</p>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
