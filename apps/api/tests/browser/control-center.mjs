import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { join } from 'node:path'
import { chromium } from 'playwright'

const baseURL = process.env.TALVEX_BROWSER_URL || 'http://127.0.0.1:18081'
const email = process.env.TALVEX_BROWSER_EMAIL
const password = process.env.TALVEX_BROWSER_PASSWORD
const images = process.env.TALVEX_BROWSER_SCREENSHOTS
assert(email && password, 'An administrator email and password are required in the environment.')
if (images) await mkdir(images, { recursive: true })

const browser = await chromium.launch({
  headless: true,
  ...(process.env.TALVEX_CHROME ? { executablePath: process.env.TALVEX_CHROME } : {}),
})
try {
  const page = await browser.newPage({ baseURL, viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce', colorScheme: 'light' })
  page.setDefaultTimeout(12000)
  const jsErrors = []
  page.on('pageerror', error => jsErrors.push(error.message))
  async function title(name) {
    await page.getByRole('heading', { level: 1, name, exact: true }).waitFor()
  }
  async function layout(width, height, shot) {
    await page.setViewportSize({ width, height })
    await page.evaluate(async () => { await document.fonts.ready })
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'Page has horizontal overflow')
    await page.locator('#nprogress').waitFor({ state: 'hidden' })
    if (images && shot) await page.screenshot({ path: join(images, shot), animations: 'disabled' })
  }

  await page.goto('/admin')
  await title('Sign in')
  const noCsrf = await page.request.post('/login', { form: {} })
  assert.equal(noCsrf.status(), 419)
  await page.getByLabel('Email address').fill(email)
  await page.getByLabel('Password').fill('invalid-password')
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await page.getByRole('alert').filter({ hasText: 'incorrect' }).waitFor()
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await title('Overview')
  await page.locator('.chart svg').waitFor()
  assert(await page.evaluate(() => document.fonts.check('14px Geist')))
  await page.keyboard.press('Tab')
  await page.getByRole('link', { name: 'Skip to content' }).focus()
  assert(await page.getByRole('link', { name: 'Skip to content' }).evaluate(el => el === document.activeElement))
  await page.getByRole('heading', { level: 1 }).click()
  await layout(1440, 900, 'talvex-overview-desktop.png')

  await page.getByRole('button', { name: 'Collapse sidebar' }).click()
  await page.getByRole('button', { name: 'Expand sidebar' }).click()
  await page.getByRole('navigation', { name: 'Control Center' }).getByRole('link', { name: 'Sources' }).click()
  await title('Sources')
  await page.getByRole('link', { name: 'Next page' }).click()
  await page.waitForURL(url => url.searchParams.get('page') === '2')
  await page.getByRole('searchbox').fill('No matching source')
  await page.getByRole('button', { name: 'Apply filters' }).click()
  await page.getByText('No records match these filters.', { exact: true }).waitFor()
  await page.getByRole('button', { name: 'Reset', exact: true }).click()
  await page.waitForURL(url => url.search === '')
  await page.getByRole('link', { name: 'Emploi.ma', exact: true }).click()
  await page.getByRole('heading', { name: 'Access assessment' }).waitFor()

  await page.getByRole('navigation', { name: 'Control Center' }).getByRole('link', { name: 'Data Explorer' }).click()
  await title('Data Explorer')
  await page.getByRole('searchbox').fill('Analyste')
  await page.getByRole('button', { name: 'Apply filters' }).click()
  await page.getByRole('table').getByRole('link', { name: 'Analyste de données' }).click()
  await page.getByRole('heading', { name: 'Field provenance' }).waitFor()
  await page.goto('/admin/explorer/999999999')
  await title('Record not found')

  await page.goto('/admin/quality')
  await title('Data Quality')
  await page.getByRole('button', { name: 'Switch to dark theme' }).click()
  await page.reload()
  await title('Data Quality')
  assert.equal(await page.locator('html').getAttribute('data-theme'), 'dark')
  await page.locator('.chart svg').waitFor()
  await layout(1024, 768, 'talvex-quality-tablet-dark.png')

  await layout(390, 844)
  await page.getByRole('button', { name: 'Open navigation' }).click()
  await page.getByRole('dialog').getByRole('link', { name: 'Quarantine' }).click()
  await title('Quarantine')
  await page.getByRole('table').getByRole('link', { name: 'bad-title', exact: true }).first().click()
  await title('Quarantined record')
  await page.getByRole('link', { name: /View related ingestion run/ }).click()
  await page.getByRole('heading', { name: 'Recorded diagnostics' }).waitFor()
  await page.getByRole('button', { name: 'Open navigation' }).click()
  await page.keyboard.press('Escape')
  assert.equal(await page.getByRole('dialog').count(), 0)
  await page.getByRole('button', { name: 'Open navigation' }).click()
  await page.getByRole('dialog').getByRole('link', { name: 'Overview' }).click()
  await title('Overview')
  await page.getByRole('button', { name: 'Switch to light theme' }).click()
  await page.locator('.chart svg').waitFor()
  await layout(390, 844, 'talvex-overview-mobile.png')
  await page.goto('/admin/storage')
  await title('Storage')
  await page.getByRole('cell', { name: 'market-silver' }).waitFor()
  await layout(390, 844)
  await page.goto('/admin/health')
  await title('System Health')
  await page.getByRole('heading', {name: 'Go engine execution'}).waitFor()
  await layout(390, 844)
  await page.getByRole('button', { name: 'Account menu' }).click()
  await page.getByRole('menuitem', { name: 'Log out' }).click()
  await title('Sign in')
  assert.deepEqual(jsErrors, [])
  console.log('Chromium passed desktop, tablet and mobile layouts, both themes, login/logout, navigation and data flows.')
} finally {
  await browser.close()
}
