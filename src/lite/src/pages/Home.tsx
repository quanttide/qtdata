// 首个内容切片：获取麦肯锡官网的营销案例（market-management 营销管理）
import { dataSolution } from '../data/mckinsey'

export default function Home() {
  return (
    <section className="liteCard">
      <p className="liteTag">{dataSolution.belongsTo}</p>
      <h1>{dataSolution.name}</h1>
      <p>{dataSolution.summary}</p>
      <span className="liteBadge">待分解</span>
      <ol className="liteSteps">
        {dataSolution.steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>
    </section>
  )
}
