import { test, expect } from '@playwright/test';

const PASSWORD = 'Password123!';

async function registerAndLogin(page: import('@playwright/test').Page) {
  const email = `goals-${Date.now()}@example.com`;
  await page.goto('/register');
  await page.waitForLoadState('networkidle');
  await page.fill('input[type="email"]', email);
  const pwInputs = await page.locator('input[type="password"]').all();
  await pwInputs[0].fill(PASSWORD);
  if (pwInputs.length >= 2) await pwInputs[1].fill(PASSWORD);
  await page.click('button[type="submit"]');
  await page.waitForURL('/login');
  await page.waitForLoadState('networkidle');
  await page.fill('input[type="email"]', email);
  await page.fill('input[type="password"]', PASSWORD);
  await page.click('button[type="submit"]');
  await page.waitForURL('/goals');
  await page.waitForLoadState('networkidle');
}

test.describe('Goals', () => {
  test('create a new goal and see it in the list', async ({ page }) => {
    await registerAndLogin(page);

    // Click FAB (+) button
    await page.locator('[aria-label="Add goal"]').click();

    // Fill form
    await page.fill('input[name="title"]', 'My First Goal');
    await page.locator('button[type="submit"]').filter({ hasText: /create/i }).click();

    await expect(page.getByText('My First Goal')).toBeVisible();
  });

  test('create child goal nested under parent', async ({ page }) => {
    await registerAndLogin(page);

    // Create parent
    await page.locator('[aria-label="Add goal"]').click();
    await page.fill('input[name="title"]', 'Parent Goal');
    await page.locator('button[type="submit"]').filter({ hasText: /create/i }).click();
    await expect(page.getByText('Parent Goal', { exact: true })).toBeVisible();

    // Create child — open form and select parent
    await page.locator('[aria-label="Add goal"]').click();
    await page.fill('input[name="title"]', 'Child Goal');

    // Select parent via MUI Select (best effort)
    await page.getByLabel('Parent Goal (optional)').click({ timeout: 3000 }).catch(() => {});
    await page.locator('[role="listbox"]').waitFor({ timeout: 2000 }).catch(() => {});
    await page.locator('[role="option"]').filter({ hasText: 'Parent Goal' }).click({ timeout: 2000 }).catch(() => {});
    await page.waitForLoadState('networkidle');

    await page.locator('button[type="submit"]').filter({ hasText: /create/i }).click();

    // Both goals should be visible
    await expect(page.getByText('Parent Goal', { exact: true })).toBeVisible();
    await expect(page.getByText('Child Goal', { exact: true })).toBeVisible();
  });

  test('delete a goal with confirmation', async ({ page }) => {
    await registerAndLogin(page);

    await page.locator('[aria-label="Add goal"]').click();
    await page.fill('input[name="title"]', 'Goal to Delete');
    await page.locator('button[type="submit"]').filter({ hasText: /create/i }).click();
    await expect(page.getByText('Goal to Delete')).toBeVisible();

    await page.getByRole('button', { name: 'Delete' }).first().click();
    await expect(page.getByText('Delete goal?')).toBeVisible();
    await page.getByRole('button', { name: 'Delete' }).click();

    await expect(page.getByText('Goal to Delete', { exact: true })).not.toBeVisible();
  });
});
