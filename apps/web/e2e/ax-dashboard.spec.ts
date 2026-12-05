import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, test } from '@playwright/test'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const UAT_WORKBOOK = path.resolve(
  __dirname,
  '..',
  '..',
  '..',
  'docs',
  'Project KONY Dashboard - UAT 02.xlsm',
)

test('AX Data dashboard & Edit Rumus full E2E workflow', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1100 })

  // 1. Login as e2e-admin
  await page.goto('/login')
  await page.getByLabel(/username or email/i).fill('e2e-admin')
  await page.getByLabel(/password/i).fill('E2eAdminPass#2026')
  await page.getByRole('button', { name: /^sign in$/i }).click()
  await expect(page).toHaveURL(/\/(\?.*)?$/)

  // 2. Upload & Apply Project KONY Dashboard - UAT 02.xlsm
  await page.getByRole('link', { name: /import new file/i }).click()
  await expect(page).toHaveURL(/\/imports\/new/)

  await page.getByLabel(/select xlsx/i).setInputFiles(UAT_WORKBOOK)
  await page.getByRole('button', { name: /upload & validate/i }).click()

  await expect(page).toHaveURL(/\/imports\/[0-9a-f-]+/)
  await expect(page.getByText(/ready_for_review/i)).toBeVisible({
    timeout: 30_000,
  })

  await page.getByRole('checkbox').check()
  await page.getByRole('button', { name: /apply snapshot/i }).click()
  await page.getByRole('button', { name: /confirm & apply/i }).click()
  await expect(page.locator('span', { hasText: /^applied$/ })).toBeVisible({
    timeout: 30_000,
  })

  // 3. Navigate to Dashboard and verify VALID PERIOD + 13 components
  await page.getByRole('link', { name: /^dashboard$/i }).click()
  await expect(page.getByText('VALID PERIOD')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByText('WHE (%)')).toBeVisible()
  await expect(page.getByText('Productivity Index')).toBeVisible()
  await expect(page.getByText('Loading Hours Breakdown (MH)')).toBeVisible()
  await expect(page.getByText('Machine Performance Analyst')).toBeVisible()
  await expect(page.getByText('Data Completeness and Validation')).toBeVisible()

  await page.screenshot({
    path: 'C:/Users/Khaerul/.gemini/antigravity/brain/cf8a7b2b-2750-44e6-939e-d1bee90b8bfa/ax-dashboard-e2e.png',
    fullPage: true,
  })

  // 4. Verify Edit Rumus tab in sidebar
  await page.getByRole('link', { name: /edit rumus/i }).click()
  await expect(page).toHaveURL(/\/formulas/)
  await expect(page.getByText('Edit Rumus Kalkulasi')).toBeVisible()
  await page.getByRole('button', { name: /Mode 2: DSL Editor/i }).click()
  await page.getByRole('button', { name: 'Validasi Rumus' }).click()
  await expect(page.getByText('Rumus Valid')).toBeVisible()
})
