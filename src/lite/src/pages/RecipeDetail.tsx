import { Link, Navigate, useParams } from 'react-router-dom'
import { getRecipe } from '../services/content'

export default function RecipeDetail() {
  const { slug } = useParams()
  const recipe = slug ? getRecipe(slug) : undefined
  if (!recipe) return <Navigate to="/" replace />

  return (
    <section className="liteCard">
      <Link to="/" className="liteBack">
        ← Recipes
      </Link>
      <p className="liteTag">recipes/{recipe.slug}</p>
      <p className="liteItemTag">{recipe.belongsTo}</p>
      <h1>{recipe.name}</h1>
      <p>{recipe.summary}</p>
      <ol className="liteSteps">
        {recipe.steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>
    </section>
  )
}
