import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { join } from 'node:path'
import { chromium } from 'playwright'

const baseURL = process.env.TALVEX_PORTAL_URL || 'http://127.0.0.1:3000'
const api = process.env.TALVEX_API_URL || 'http://talvex.test'
const shots = process.env.TALVEX_BROWSER_SCREENSHOTS
if (shots) await mkdir(shots, {recursive:true})
const browser = await chromium.launch({
  headless:true,
  ...(process.env.TALVEX_CHROME ? {executablePath:process.env.TALVEX_CHROME} : {}),
})
let issued
try {
  const page = await browser.newPage({baseURL,viewport:{width:1440,height:900},reducedMotion:'reduce',colorScheme:'light'})
  page.setDefaultTimeout(20000)
  const errors = []
  page.on('pageerror', error => errors.push(error.message))

  async function heading(name) { await page.getByRole('heading', {level:1,name,exact:true}).waitFor() }
  async function draw(width, height, name) {
    await page.setViewportSize({width,height})
    await page.evaluate(async()=>{await document.fonts.ready})
    assert(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth), `Viewport overflow at ${width}px`)
    if (shots) await page.screenshot({path:join(shots,name),animations:'disabled'})
  }

  for (const path of ['/', '/docs', '/docs/quickstart', '/docs/authentication', '/docs/rate-limits', '/docs/errors',
    '/docs/data-quality', '/docs/endpoints', '/playground', '/api-key', '/market-insights', '/pricing', '/status', '/changelog', '/terms', '/privacy',
    '/robots.txt', '/sitemap.xml', '/api/openapi']) {
    const response = await page.request.get(path)
    assert.equal(response.status(),200,`Public route failed: ${path}`)
  }

  await page.goto('/')
  await heading('Moroccan labor market API')
  await page.keyboard.press('Tab')
  assert.equal(await page.evaluate(()=>document.activeElement?.textContent?.trim()),'Skip to content')
  await page.keyboard.press('Enter')
  assert.equal(await page.evaluate(()=>document.activeElement?.id),'main-content')
  await page.locator('#main-content').evaluate(element=>element.blur())
  await draw(1440,900,'talvex-portal-desktop.png')

  await page.goto('/docs/quickstart')
  await heading('Quickstart')
  await page.getByRole('heading',{name:'Python',exact:true}).waitFor()
  await page.getByRole('button',{name:'Copy code'}).first().waitFor()
  await page.getByRole('button',{name:'Search docs'}).filter({visible:true}).click()
  await page.getByRole('searchbox',{name:'Search documentation'}).fill('bearer')
  await page.getByRole('dialog').getByRole('link').first().waitFor()
  await page.keyboard.press('Escape')
  await page.getByRole('button',{name:'Switch to dark theme'}).click()
  await page.waitForFunction(()=>document.documentElement.dataset.theme==='dark')
  await page.reload()
  await heading('Quickstart')
  assert.equal(await page.locator('html').getAttribute('data-theme'),'dark')
  assert(await page.locator('.code-frame pre').first().evaluate(element =>
    new Set(Array.from(element.querySelectorAll('code span[class]'), token => getComputedStyle(token).color)).size > 1
  ),'Code syntax must use distinct token colors')
  await draw(1024,820,'talvex-docs-tablet-dark.png')

  await page.goto('/docs/endpoints')
  await heading('API reference')
  await page.getByRole('button',{name:'Open Group - Market'}).click()
  await page.getByText('Get fixture snapshot counts',{exact:true}).first().waitFor()

  await page.goto('/api-key')
  await heading('Get a sandbox API key')
  await page.getByRole('button',{name:'Generate API key',exact:true}).click()
  const displayed = page.getByRole('status',{name:'New sandbox key'})
  await displayed.waitFor()
  issued = (await displayed.innerText()).trim()
  assert(/^tvx_test_[a-f0-9]{24}_[a-f0-9]{64}$/.test(issued),'Unexpected sandbox key format')
  await page.getByText(/10 requests per minute and 100/).waitFor()

  await page.goto('/playground')
  await heading('API playground')
  await page.getByText('Send a request to see its status, duration, headers and JSON.').waitFor()
  await page.getByLabel('Sandbox API key').fill('invalid')
  await page.getByRole('button',{name:'Send request'}).click()
  await page.getByRole('status').filter({hasText:'401'}).waitFor()
  await page.getByText(/invalid_key/).waitFor()
  await page.getByLabel('Sandbox API key').fill(issued)
  await page.getByRole('button',{name:'Send request'}).click()
  await page.getByRole('status').filter({hasText:'200'}).waitFor()
  await page.getByText(/"synthetic": true/).waitFor()
  await page.getByRole('tab',{name:'Headers'}).click()
  await page.getByText('x-ratelimit-remaining',{exact:true}).waitFor()
  await page.getByRole('tab',{name:'JSON'}).click()
  await page.getByRole('button',{name:'Switch to light theme'}).click()
  await draw(390,844,'talvex-playground-mobile.png')

  await page.goto('/market-insights')
  await heading('Market insights')
  await page.getByText('Synthetic sandbox',{exact:true}).waitFor()
  await page.getByText('Market overview',{exact:true}).waitFor()
  await page.getByText('Morocco coverage',{exact:true}).waitFor()
  const blockedProxyPath = await page.request.get('/api/sandbox/admin')
  assert.equal(blockedProxyPath.status(),405,'Sandbox proxy must reject unallowlisted paths')
  await page.getByRole('button',{name:'Open navigation'}).click()
  await page.getByRole('navigation',{name:'Mobile navigation'}).getByRole('link',{name:'Pricing'}).click()
  await heading('Pricing')
  await page.getByText('Free Sandbox',{exact:true}).waitFor()

  await page.goto('/status')
  await heading('Status')
  await page.getByText('Available',{exact:true}).first().waitFor()
  assert.match(await page.getByText('Checked',{exact:false}).innerText(),/UTC/)
  await page.goto('/api-key')
  await page.getByLabel('Key to revoke').fill(issued)
  await page.getByRole('button',{name:'Revoke key',exact:true}).click()
  await page.getByText('Key revoked.',{exact:true}).waitFor()
  const revoked = await page.request.get(api+'/api/v1/sandbox/sources',{headers:{Authorization:`Bearer ${issued}`}})
  assert.equal(revoked.status(),401)
  assert.equal((await revoked.json()).error.code,'revoked_key')
  issued = undefined
  assert.deepEqual(errors,[])
  console.log('Chromium passed public routes, both themes, three widths, docs search, Scalar, key issuance, playground, status and revocation.')
} finally {
  if (issued) await fetch(api+'/api/v1/sandbox/keys/revoke',{method:'POST',headers:{Authorization:`Bearer ${issued}`}}).catch(()=>{})
  await browser.close()
}
