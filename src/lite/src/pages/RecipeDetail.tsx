import { Link, Navigate, useParams } from 'react-router-dom'
import { findRecipe, marketManagement } from '../data/recipes'

export default function RecipeDetail() {
  const { slug } = useParams()
  const meta = slug ? findRecipe(slug) : undefined
  if (!meta || meta.slug !== 'market-management') return <Navigate to="/" replace />

  return (
    <section className="liteCard">
      <Link to="/" className="liteBack">
        ← Recipes
      </Link>
      <p className="liteTag">recipes/market-management</p>
      <p className="liteItemTag">{marketManagement.belongsTo}</p>
      <h1>{marketManagement.name}</h1>
      <p>{marketManagement.summary}</p>
      <span className="liteBadge">研发中</span>
      <ol className="liteSteps">
        {marketManagement.steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>
    </section>
  )
}
