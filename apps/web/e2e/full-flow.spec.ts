import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, test } from '@playwright/test'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const SAMPLE_WORKBOOK = path.resolve(
  __dirname,
  '..',
  '..',
  '..',
  'Data Ax Sistem.xlsx',
)

test('full authenticated production monitoring workflow', async ({ page }) => {
  // 1. Unauthenticated visit redirects to /login
  await page.goto('/')
  await expect(page).toHaveURL(/\/login/)

  // 2. Sign in as bootstrapped admin
  await page.getByLabel(/username or email/i).fill('e2e-admin')
  await page.getByLabel(/password/i).fill('E2eAdminPass#2026')
  await page.getByRole('button', { name: /^sign in$/i }).click()

  await expect(page).toHaveURL(/\/(\?.*)?$/)
  await expect(
    page.getByRole('heading', { name: /production dashboard/i }),
  ).toBeVisible()

  // 3. Upload real Data Ax Sistem.xlsx -> Worker validates -> Preview -> Apply
  await page.getByRole('link', { name: /import new file/i }).click()
  await expect(page).toHaveURL(/\/imports\/new/)

  await page.getByLabel(/select xlsx workbook/i).setInputFiles(SAMPLE_WORKBOOK)
  await page.getByRole('button', { name: /upload & validate/i }).click()

  await expect(page).toHaveURL(/\/imports\/[0-9a-f-]+/)
  await expect(page.getByText(/ready_for_review/i)).toBeVisible({
    timeout: 30_000,
  })
  await expect(
    page.getByText('16,377').or(page.getByText('16.377')).first(),
  ).toBeVisible()

  await page.getByRole('checkbox').check()
  await page.getByRole('button', { name: /apply snapshot/i }).click()
  await page.getByRole('button', { name: /confirm & apply/i }).click()
  await expect(page.locator('span', { hasText: /^applied$/ })).toBeVisible({
    timeout: 30_000,
  })

  // 4. Dashboard reflects 16,377 orders and 80 Open / Active Orders
  await page.getByRole('link', { name: /^dashboard$/i }).click()
  await expect(
    page.getByText('Open / Active Orders', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByText('16,377').or(page.getByText('16.377')).first(),
  ).toBeVisible()
  await expect(
    page.getByText('Quantity (unit not supplied)', { exact: true }).first(),
  ).toBeVisible()

  // Toggle Open / Active Orders Only lens
  await page
    .getByRole('button', { name: /open \/ active orders only/i })
    .click()
  await expect(page).toHaveURL(/activeOnly=true/)

  // 5. Production Orders list + Order Detail + Change History
  await page.getByRole('link', { name: /production orders/i }).click()
  await expect(page).toHaveURL(/\/orders/)
  const firstOrderLink = page.locator('tbody tr a').first()
  await expect(firstOrderLink).toBeVisible()
  await firstOrderLink.click()
  await expect(page.getByText(/order change history/i)).toBeVisible()

  // 6. Admin Users & Audit Logs & Settings
  await page.getByRole('link', { name: /^users$/i }).click()
  await expect(
    page.getByRole('heading', { name: /user management/i }),
  ).toBeVisible()
  await page.getByLabel(/^email$/i).fill('viewer.e2e@kony.local')
  await page.getByLabel(/display name/i).fill('E2E Viewer')
  await page.getByLabel(/initial password/i).fill('ViewerPass#2026')
  await page.getByRole('button', { name: /create user/i }).click()
  await expect(
    page.getByText('viewer.e2e@kony.local', { exact: true }),
  ).toBeVisible()

  await page.getByRole('link', { name: /audit logs/i }).click()
  await expect(page.getByText(/admin\.user\.create/i).first()).toBeVisible()

  // 7. Sign out returns to /login
  await page.getByRole('button', { name: /account menu/i }).click()
  await page.getByRole('menuitem', { name: /sign out/i }).click()
  await expect(page).toHaveURL(/\/login/)
})
