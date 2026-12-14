import { Link, Navigate, useParams } from 'react-router-dom'
import { getRecipe } from '../services/content'

// 配方详情四段：目标 / 本单接入 / 步骤 / 验收标准，字段缺省时整段不渲染。
// 本单接入读配方里的 deployment，槽位名取 slots，缺省给通用词——与 studio 同一口径。
export default function RecipeDetail() {
  const { slug } = useParams()
  const recipe = slug ? getRecipe(slug) : undefined
  if (!recipe) return <Navigate to="/" replace />

  const slots = recipe.slots
  const deployment = recipe.deployment

  return (
    <section className="liteCard">
      <Link to="/" className="liteBack">
        ← Recipes
      </Link>
      <p className="liteItemTag">{recipe.belongsTo}</p>
      <h1>{recipe.name}</h1>
      <p>{recipe.summary}</p>
      {recipe.goal && (
        <section className="liteSection">
          <h2>目标</h2>
          <p>{recipe.goal}</p>
        </section>
      )}
      {deployment && (
        <section className="liteSection">
          <h2>本单接入</h2>
          <dl className="liteDeployment">
            <div>
              <dt>{slots?.source ?? '来源'}</dt>
              <dd>{deployment.source}</dd>
            </div>
            <div>
              <dt>{slots?.compute ?? '算力'}</dt>
              <dd>{deployment.compute}</dd>
            </div>
            <div>
              <dt>{slots?.output ?? '产出'}</dt>
              <dd>{deployment.output}</dd>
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
