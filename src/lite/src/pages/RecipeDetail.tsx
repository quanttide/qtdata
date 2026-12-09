import { useState } from 'react'
import { Link, Navigate, useParams } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import { getRecipe } from '../services/content'
import { useClaims } from '../services/claimContextValue'

// 配方详情：槽位与产品分开——槽位固定三个，产品写在「本单接入」；
// 验收标准带「怎么判」与「留什么证据」，换客户只改本单接入那一段。
export default function RecipeDetail() {
  const { slug } = useParams()
  const { token } = useAuth()
  const { claimOf, claim } = useClaims()
  const [form, setForm] = useState({ org: '', source: '', compute: '', output: '' })
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState<string | null>(null)

  const recipe = slug ? getRecipe(slug) : undefined
  if (!recipe) return <Navigate to="/" replace />

  const row = claimOf(recipe.slug)
  const status = row ? (row.verified ? '已验证' : `待验证 ${row.progress}`) : '未认领'

  const onClaim = async () => {
    setNotice(null)
    if (!token) {
      setNotice('登录后才能认领')
      return
    }
    setBusy(true)
    try {
      await claim({ recipe: recipe.slug, ...form })
    } catch (err) {
      setNotice(err instanceof Error ? err.message : '认领没成功')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="liteCard">
      <Link to="/" className="liteBack">
        ← Recipes
      </Link>
      <p className="liteTag">recipes/{recipe.slug}</p>
      <p className="liteItemTag">{recipe.belongsTo}</p>
      <h1>{recipe.name}</h1>
      <p>{recipe.summary}</p>
      <div className="liteBadge">{status}</div>
      {recipe.goal && (
        <section className="liteSection">
          <h2>目标</h2>
          <p>{recipe.goal}</p>
        </section>
      )}
      {recipe.slots && (
        <section className="liteSection">
          <h2>本单接入</h2>
          {row ? (
            <dl className="liteDeployment">
              <div>
                <dt>{recipe.slots.source}</dt>
                <dd>{row.claim.source}</dd>
              </div>
              <div>
                <dt>{recipe.slots.compute}</dt>
                <dd>{row.claim.compute}</dd>
              </div>
              <div>
                <dt>{recipe.slots.output}</dt>
                <dd>{row.claim.output}</dd>
              </div>
            </dl>
          ) : (
            <div className="liteClaimBox">
              {(['org', 'source', 'compute', 'output'] as const).map((field) => (
                <label key={field}>
                  {field === 'org' ? '企业名' : recipe.slots![field]}
                  <input
                    value={form[field]}
                    onChange={(event) => setForm({ ...form, [field]: event.target.value })}
                  />
                </label>
              ))}
              <button type="button" onClick={() => void onClaim()} disabled={busy}>
                {token ? '认领这份配方' : '登录后认领'}
              </button>
            </div>
          )}
          {row && (
            <p className="liteMarkBy">
              已认领：{row.claim.org || '未填企业'} · 认领人 {row.claim.username}
            </p>
          )}
          {notice && <p className="liteError">{notice}</p>}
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
          <p className="liteNote">结论由量潮数据云跑出来，这里只读展示，不提供人工勾选。</p>
          <ul className="liteCheckList">
            {recipe.acceptance.map((item) => {
              const mark = row?.claim.marks?.[item.id]
              return (
                <li key={item.id} className="liteCheck">
                  <p>{item.standard}</p>
                  <p className="liteMarkBy">怎么判：{item.check}</p>
                  {mark ? (
                    <p className={mark.passed ? 'liteVerdict passed' : 'liteVerdict'}>
                      {mark.passed ? '通过' : '不通过'} · {mark.by} · {mark.at}
                      {mark.evidence ? ` · 证据：${mark.evidence}` : ''}
                    </p>
                  ) : (
                    <p className="liteVerdict">{row ? '等待验证' : '认领后由量潮数据云验证'}</p>
                  )}
                </li>
              )
            })}
          </ul>
        </section>
      )}
    </section>
  )
}
