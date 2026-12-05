import { expect, test } from '@playwright/test'

test('Repacking module E2E workflow: sidebar, masters CRUD, orders edit, and WHE dashboard', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 1000 })

  // 1. Login
  await page.goto('/login')
  await page.getByLabel(/username or email/i).fill('e2e-admin')
  await page.getByLabel(/password/i).fill('E2eAdminPass#2026')
  await page.getByRole('button', { name: /^sign in$/i }).click()
  await expect(page).toHaveURL(/\/(\?.*)?$/)

  // 2. Expand Repacking master sidebar & verify sub-items
  await page.getByRole('button', { name: /repacking/i }).click()
  await expect(
    page.getByRole('link', { name: /repacking orders/i }),
  ).toBeVisible()
  await expect(page.getByRole('link', { name: /^employee$/i })).toBeVisible()
  await expect(page.getByRole('link', { name: /^work center$/i })).toBeVisible()
  await expect(page.getByRole('link', { name: /^cycle time$/i })).toBeVisible()
  await expect(page.getByRole('link', { name: /import file/i })).toBeVisible()

  // 3. Navigate to Employee master & add an employee
  await page.getByRole('link', { name: /^employee$/i }).click()
  await expect(page).toHaveURL(/\/repacking\/employees/)
  await page.getByPlaceholder('Employee ID *').fill('EMP-E2E-1')
  await page.getByPlaceholder('Nama Employee *').fill('Siti E2E')
  await page.getByPlaceholder('Position').fill('Operator')
  await page.getByRole('button', { name: /simpan master/i }).click()
  await expect(page.getByText('EMP-E2E-1')).toBeVisible()

  // 4. Navigate to Work Center master & add a packing work center
  await page.getByRole('link', { name: /^work center$/i }).click()
  await expect(page).toHaveURL(/\/repacking\/work-centers/)
  await page.getByPlaceholder('Work Center *').fill('PACK-E2E-1')
  await page.getByRole('button', { name: /simpan master/i }).click()
  await expect(page.getByText('PACK-E2E-1')).toBeVisible()

  // 5. Navigate to Cycle Time master & add cycle time + MP + weight
  await page.getByRole('link', { name: /^cycle time$/i }).click()
  await expect(page).toHaveURL(/\/repacking\/cycle-times/)
  await page.getByPlaceholder('Item Number *').fill('ITM-E2E-1')
  await page.getByPlaceholder('Work Center *').fill('PACK-E2E-1')
  await page.getByPlaceholder('Cycle Time (detik) *').fill('18')
  await page.getByPlaceholder('MP (Man Power) *').fill('2')
  await page.getByPlaceholder('Berat / Kemasan (Kg) *').fill('0.5')
  await page.getByRole('button', { name: /simpan master/i }).click()
  await expect(page.getByText('ITM-E2E-1')).toBeVisible()

  // 6. Navigate to Repacking Orders & add a repacking order inside web
  await page.getByRole('link', { name: /repacking orders/i }).click()
  await expect(page).toHaveURL(/\/repacking\/orders/)
  await page.getByRole('button', { name: /tambah data/i }).click()
  await page.getByLabel('Production Order').fill('PRO-E2E-001')
  await page.getByLabel('Work Center').fill('PACK-E2E-1')
  await page.getByLabel('Item Number').fill('ITM-E2E-1')
  await page.getByLabel('Quantity').fill('1000')
  await page.getByLabel(/employee/i).selectOption('EMP-E2E-1')
  await page.getByLabel(/man power/i).fill('2')
  await page.getByLabel(/aktual qty kemasan/i).fill('960')
  await page.getByRole('button', { name: /^simpan$/i }).click()

  await expect(page.getByText('PRO-E2E-001')).toBeVisible()

  // 7. Verify Repacking Efficiency Dashboard
  await page
    .getByRole('link', { name: /^dashboard$/i })
    .last()
    .click()
  await expect(page).toHaveURL(/\/repacking$/)
  await expect(
    page.getByText(/Working Hours Efficiency \(WHE\)/i),
  ).toBeVisible()
})
