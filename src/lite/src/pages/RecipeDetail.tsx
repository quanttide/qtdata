import { Link, Navigate, useParams } from 'react-router-dom'
import { getRecipe } from '../services/content'

// 配方详情：槽位与产品分开——槽位固定三个，产品写在「本单接入」；
// 验收标准带「怎么判」与「留什么证据」，换客户只改本单接入那一段。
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
      {recipe.goal && (
        <section className="liteSection">
          <h2>目标</h2>
          <p>{recipe.goal}</p>
        </section>
      )}
      {recipe.slots && recipe.deployment && (
        <section className="liteSection">
          <h2>本单接入</h2>
          <dl className="liteDeployment">
            <div>
              <dt>{recipe.slots.source}</dt>
              <dd>{recipe.deployment.source}</dd>
            </div>
            <div>
              <dt>{recipe.slots.compute}</dt>
              <dd>{recipe.deployment.compute}</dd>
            </div>
            <div>
              <dt>{recipe.slots.output}</dt>
              <dd>{recipe.deployment.output}</dd>
            </div>
          </dl>
        </section>
      )}
      <section className="liteSection">
        <h2>步骤</h2>
        <ol className="liteSteps">
          {recipe.steps.map((step) => (
            <li key={step}>{step}</li>
          ))}
        </ol>
      </section>
      {recipe.acceptance && recipe.acceptance.length > 0 && (
        <section className="liteSection">
          <h2>验收标准</h2>
          <ul className="liteCheckList">
            {recipe.acceptance.map((item) => (
              <li key={item.id} className="liteCheck">
                <p>{item.standard}</p>
                <p className="liteMarkBy">怎么判：{item.check}</p>
                <p className="liteMarkBy">留证据：{item.evidence}</p>
              </li>
            ))}
          </ul>
        </section>
      )}
    </section>
  )
}
