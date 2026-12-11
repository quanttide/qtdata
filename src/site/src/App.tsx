import './App.css'

const audiences = [
  {
    name: '科研团队',
    description:
      '高校经管专业的研究者，需要把原始数据清洗加工为可直接用于论文分析的数据集。交付附带完整处理日志，论文评审时可溯源。',
  },
  {
    name: '企业研发团队',
    description:
      '生物科技等高新科技公司，需要从大规模非结构化数据中提取结构化信息，用于构建知识库或模型训练。',
  },
]

const routes: {
  name: string
  description: string
  link?: { text: string; href: string }
}[] = [
  {
    name: '平台上有现成配方',
    description:
      '配方写清数据从哪取、交付哪几列、什么样的结果算合格。照着执行，成本与周期可预期，报价按配方计。',
    link: { text: '看现成配方', href: 'https://lite.data.quanttide.com' },
  },
  {
    name: '平台上没有对应配方',
    description:
      '照样承接。按需求从零设计处理方案，沟通与试错都更费工，报价高于按配方执行，交付标准不变。',
  },
]

const steps = [
  { name: '需求沟通', description: '你告诉我们数据现状与期望结果，我们评估可行性并给出技术方案概要。' },
  { name: '方案确认', description: '细化处理方案，明确交付物清单与周期，签订合同后启动。' },
  { name: '执行与同步', description: '按计划执行，定期发送进度报告，过程中可随时查看处理日志与中间结果。' },
  { name: '交付与验收', description: '交付最终数据集及配套文档（数据字典、处理报告等），确认无误后结清尾款。' },
  { name: '后续支持', description: '交付后如有数据理解或使用上的问题，提供一定期限的答疑支持。' },
]

const deliverables = [
  {
    name: '数据蓝图',
    description: '设计阶段交付，描述从原始到目标状态的处理方案与链路设计。',
  },
  {
    name: '数据集',
    description: '实施阶段交付，清洗后的结构化数据，附数据字典与字段说明。',
  },
  {
    name: '数据报告',
    description: '交付阶段交付，记录每步处理逻辑、参数与中间结果，可复现、可审计。',
  },
]

const scale = [
  { name: '服务规模', description: '已为多所高校课题组与高新科技企业提供数据处理服务。' },
  { name: '数据条目', description: '平均在 100 万以上，最大数十亿。' },
  { name: '单项目数据量', description: '平均在 50 GB 以上，最大 10 TB。' },
  { name: '项目周期', description: '一般一周到三个月，具体按项目规模定。' },
]

const caseStudy = {
  scene: '一位高校研究者拿到合作工厂的问卷与工序产量数据，字段格式不一、编码混用，直接建模跑不起来。',
  action: '我们逐列做分布检查、核对计分方向、建立工序别名映射，把三块模块清洗对齐后交付，并附处理日志。',
  quote: '多亏你们帮忙处理这些混乱，让我可以专注于自己的研究，不用天天跟 Excel 打架。',
}

const faqs = [
  {
    question: '适合多大的项目？',
    answer: '数据条目百万到数十亿、单项目数据量 1 GB 到 10 TB 均可承接。',
  },
  {
    question: '交付周期多久？',
    answer: '一般一周到三个月；按平台现成配方执行的部分通常更快。',
  },
  {
    question: '怎么计价？',
    answer:
      '平台上有现成配方的按配方执行计；没有对应配方的按定制计，费用更高。两种方式都分阶段付款。',
  },
  {
    question: '数据安全怎么保障？',
    answer: '可签署保密协议，数据集归客户所有。',
  },
]

export default function App() {
  return (
    <main className="app">
      <section className="hero">
        <h1>量潮数据</h1>
        <p className="tagline">通过平台提供数据处理服务</p>
        <p className="intro">
          服务国内外高校科研团队与高新科技企业，把原始数据变成可靠、可用的结构化数据。
        </p>
        <a className="primaryAction" href="mailto:data@quanttide.com">
          描述你的需求
        </a>
      </section>

      <section className="block">
        <h2>两种交付路径</h2>
        <div className="cardGrid">
          {routes.map((item) => (
            <div key={item.name} className="card">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
              {item.link && (
                <a className="cardLink" href={item.link.href} target="_blank" rel="noreferrer">
                  {item.link.text}
                </a>
              )}
            </div>
          ))}
        </div>
      </section>

      <section className="block">
        <h2>我们为谁服务</h2>
        <div className="cardGrid">
          {audiences.map((item) => (
            <div key={item.name} className="card">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="block">
        <h2>你会经历什么</h2>
        <ol className="stepList">
          {steps.map((item) => (
            <li key={item.name} className="step">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
            </li>
          ))}
        </ol>
      </section>

      <section className="block">
        <h2>交付什么</h2>
        <div className="cardGrid">
          {deliverables.map((item) => (
            <div key={item.name} className="card">
              <h3>{item.name}</h3>
              <p className="cardText">{item.description}</p>
            </div>
          ))}
        </div>
        <p className="note">数据集归客户。数据报告与数据蓝图知识产权双方共有。</p>
      </section>

      <section className="block">
        <h2>服务规模</h2>
        <dl className="factList">
          {scale.map((item) => (
            <div key={item.name} className="fact">
              <dt>{item.name}</dt>
              <dd>{item.description}</dd>
            </div>
          ))}
        </dl>
      </section>

      <section className="block">
        <h2>项目案例</h2>
        <div className="card">
          <p className="cardText">{caseStudy.scene}</p>
          <p className="cardText">{caseStudy.action}</p>
          <blockquote className="quote">{caseStudy.quote}</blockquote>
        </div>
      </section>

      <section className="block">
        <h2>常见问题</h2>
        <dl className="faqList">
          {faqs.map((item) => (
            <div key={item.question} className="faq">
              <dt>{item.question}</dt>
              <dd>{item.answer}</dd>
            </div>
          ))}
        </dl>
      </section>

      <footer className="footer">
        <p>
          邮件联系 <a href="mailto:data@quanttide.com">data@quanttide.com</a>，1 个工作日内回复。
        </p>
        <p>
          投诉邮箱 <a href="mailto:we@quanttide.com">we@quanttide.com</a>
        </p>
        <p className="note">
          2016 年以课题组形式承接数据项目，2018 年成立量潮科技；核心团队在浙江理工大学计算机系承担专业课教学。
        </p>
      </footer>
    </main>
  )
}
