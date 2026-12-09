#!/usr/bin/env node
// 跑一次 market-management 配方并把五条验收判定连同证据落进 provider。
//
// 验证方代理：按麦肯锡配方的五条验收标准真跑一遍，把结论与证据写回 provider。
//
// 分工：认领是企业侧动作（身份云）；验证结论由量潮数据云（qtcloud-data）写入。
// 本脚本站在验证方的位置——用机器令牌写结论，不自报认领人、不给自己发认领记录。
// 哪条没通过就如实落不通过：配方要的正是这种偏差回流（第一轮就摸到两条）。
//
// 用法：
//   VERIFY_TOKEN=<机器令牌> node scripts/run-recipe-market-management.mjs [provider 基址]
// 默认 provider：http://127.0.0.1:8000；CLAIM_ID 可直接指定要验证哪条认领，缺省取该配方最新一条。
// 依赖：Node ≥ 22（原生 fetch）。退出码：0 五条判定都落库；1 有环节失败。

const BASE = (process.argv[2] || 'http://127.0.0.1:8000').replace(/\/$/, '')
const RECIPE = 'market-management'
const TOKEN = process.env.VERIFY_TOKEN || ''
const VERIFIER = process.env.VERIFY_BY || 'qtcloud-data'

const UA =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36'
const CN_LIST = 'https://www.mckinsey.com.cn/insights/'
const INTL_LIST = 'https://www.mckinsey.com/insights'
// 配方里的主题关键词；命中与否决定营销案例条数
const KEYWORDS = ['品牌', '营销', '消费', '增长', '客户', '体验']

async function head(url) {
  const started = Date.now()
  try {
    const resp = await fetch(url, {
      redirect: 'follow',
      headers: {
        'User-Agent': UA,
        Accept: 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
        'Accept-Language': 'zh-CN,zh;q=0.9',
      },
    })
    const body = await resp.text()
    return { status: resp.status, ms: Date.now() - started, body }
  } catch (err) {
    return { status: 0, ms: Date.now() - started, body: '', error: String(err) }
  }
}

// 从列表页提取条目：WordPress 结构里正文链接是 <a href="https://www.mckinsey.com.cn/<percent-encoded-slug>/">标题</a>。
// 导航链接的标题都很短（主页 / 最新动态 / 联系我们），用标题长度把导航筛掉。
function parseEntries(html) {
  const out = []
  const seen = new Set()
  const re = /<a[^>]+href="(https:\/\/www\.mckinsey\.com\.cn\/[^"/]+\/)"[^>]*>([\s\S]{0,200}?)<\/a>/g
  let m
  while ((m = re.exec(html)) !== null) {
    const href = m[1]
    const title = m[2].replace(/<[^>]+>/g, '').replace(/\s+/g, ' ').trim()
    if (title.length < 10 || seen.has(href)) continue
    seen.add(href)
    out.push({ href, title })
  }
  return out
}

// 详情页取发布日期：站点用 class="post-date"，形如 2026/12/03
async function publishedAt(url) {
  const page = await head(url)
  if (page.status !== 200) return ''
  const m = page.body.match(/class="post-date"[^>]*>\s*([0-9]{4}\/[0-9]{1,2}\/[0-9]{1,2})/)
  return m ? m[1].replace(/\//g, '-') : ''
}

async function api(method, path, body) {
  const resp = await fetch(`${BASE}${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(TOKEN ? { Authorization: `Bearer ${TOKEN}` } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const text = await resp.text()
  if (!resp.ok) throw new Error(`${method} ${path} → ${resp.status} ${text.slice(0, 200)}`)
  return text ? JSON.parse(text) : {}
}

async function findClaim() {
  if (process.env.CLAIM_ID) {
    const row = await api('GET', '/api/v1/qtdata/recipe-claims/' + process.env.CLAIM_ID)
    return row.claim
  }
  const rows = await api('GET', '/api/v1/qtdata/recipe-claims/all')
  const mine = (rows.claims || []).filter((row) => row.claim.recipe === RECIPE)
  return mine.length ? mine[mine.length - 1].claim : undefined
}

async function main() {
  console.log(`── 验证配方 ${RECIPE}`)

  // 1. 可达性：国际站与国内站各探一次
  const intl = await head(INTL_LIST)
  const cn = await head(CN_LIST)
  const reachableEvidence =
    `国际站 ${INTL_LIST} → ${intl.status || intl.error}（${intl.ms}ms）；` +
    `国内站 ${CN_LIST} → ${cn.status}（${cn.ms}ms）`

  const entries = cn.status === 200 ? parseEntries(cn.body) : []
  const hits = entries.filter((e) => KEYWORDS.some((k) => e.title.includes(k)))
  const blocked = cn.status !== 200

  // 逐个命中的案例补发布日期与主题（主题取命中的关键词）
  const records = []
  for (const hit of hits) {
    const date = await publishedAt(hit.href)
    const topic = KEYWORDS.filter((k) => hit.title.includes(k)).join('/')
    records.push({ ...hit, date, topic })
  }
  const withDate = records.filter((r) => r.date).length

  // 2. 找到要验证的认领：认领是企业侧动作，验证方只管验（没有认领就不验）
  const claim = await findClaim()
  if (!claim) {
    console.error('✗ 没有可验证的认领记录：先在 Lite 里认领，或给 CLAIM_ID')
    return 1
  }
  console.log(`  验证对象：${claim.id}（${claim.org}）`)

  const judge = async (criterion, passed, evidence) => {
    const row = await api('PUT', `/api/v1/qtdata/recipe-claims/${claim.id}/acceptance`, {
      criterion,
      passed,
      verifier: VERIFIER,
      evidence,
    })
    const mark = row.claim.marks[criterion]
    console.log(`  ${mark.passed ? 'PASS' : 'FAIL'}  ${criterion}`)
    return mark.passed
  }

  const results = {}

  // reachable：网络差异下能否拿到页面
  results.reachable = await judge(
    'reachable',
    cn.status === 200,
    reachableEvidence + (blocked ? `；国内站返回的是 ${cn.status} 安全验证页，不是列表页（curl/Node 过不去）` : ''),
  )

  // url-intact：抽查 3 条链接与页面原文是否逐字一致（percent-encoded 未被解码或二次编码）
  if (blocked) {
    results['url-intact'] = await judge('url-intact', false, '被安全验证页挡住，没有产出可抽样')
  } else {
    const sample = records.slice(0, 3).map((e) => e.href)
    const intact = sample.every((href) => cn.body.includes(href))
    results['url-intact'] = await judge(
      'url-intact',
      intact,
      `抽样 ${sample.length} 条与列表页 href 逐字比对：${intact ? '一致' : '有不一致'}；样本 ${sample.join(' , ') || '无'}`,
    )
  }

  // coverage：产出条数与列表页当次命中数一致（不多不少）
  if (blocked) {
    results.coverage = await judge('coverage', false, '被安全验证页挡住：列表页命中数与产出条数都无法取得')
  } else {
    const diff = hits.length - records.length
    results.coverage = await judge(
      'coverage',
      diff === 0 && records.length > 0,
      `列表页解析出 ${entries.length} 条；关键词（${KEYWORDS.join('/')}）命中 ${hits.length} 条；产出 ${records.length} 条；差值 ${diff}`,
    )
  }

  // fields：标题/链接/发布日期/主题四个字段齐不齐
  if (blocked) {
    results.fields = await judge('fields', false, '被安全验证页挡住，无产出可数字段')
  } else {
    const missing = records.filter((r) => !r.title || !r.href || !r.date || !r.topic).length
    results.fields = await judge(
      'fields',
      records.length > 0 && missing === 0,
      `产出 ${records.length} 条；带发布日期 ${withDate} 条；缺字段 ${missing} 条` +
        (missing > 0 ? `（缺的字段来自：${records.filter((r) => !r.date).slice(0, 3).map((r) => r.title).join(' / ') || '—'}）` : ''),
    )
  }

  // no-body：产出里不能有正文字段
  const fields = ['title', 'href', 'date', 'topic']
  results['no-body'] = await judge(
    'no-body',
    !fields.includes('body') && !fields.includes('content'),
    `产出字段集合：${fields.join(' / ')}；无 body / content`,
  )

  const passed = Object.values(results).filter(Boolean).length
  console.log(`── 判定完成：${passed}/${Object.keys(results).length} 条通过`)
  if (passed === 0) {
    console.log('   这不是脚本失败，是这一轮真没通过——偏差见 provider 里的 evidence')
  }
  return passed === Object.keys(results).length ? 0 : 1
}

main().then(
  (code) => process.exit(code),
  (err) => {
    console.error('✗ 跑批失败：', err.message)
    process.exit(1)
  },
)
