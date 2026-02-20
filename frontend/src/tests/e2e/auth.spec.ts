import { test, expect } from '@playwright/test';

const TEST_EMAIL = `e2e-${Date.now()}@example.com`;
const TEST_PASSWORD = 'Password123!';

test.describe('Authentication', () => {
  test('register new user and land on goals page', async ({ page }) => {
    await page.goto('/register');
    await page.waitForLoadState('networkidle');

    await page.fill('input[type="email"]', TEST_EMAIL);
    await page.fill('input[type="password"]', TEST_PASSWORD);
    // Fill confirm password
    const passwordInputs = await page.locator('input[type="password"]').all();
    if (passwordInputs.length >= 2) {
      await passwordInputs[1].fill(TEST_PASSWORD);
    }

    await page.click('button[type="submit"]');
    await page.waitForURL('/login');
  });

  test('login with correct credentials navigates to /goals', async ({ page }) => {
    // Register first
    await page.goto('/register');
    await page.waitForLoadState('networkidle');
    const email = `login-${Date.now()}@example.com`;
    await page.fill('input[type="email"]', email);
    const pwInputs = await page.locator('input[type="password"]').all();
    await pwInputs[0].fill(TEST_PASSWORD);
    if (pwInputs.length >= 2) await pwInputs[1].fill(TEST_PASSWORD);
    await page.click('button[type="submit"]');
    await page.waitForURL('/login');
    await page.waitForLoadState('networkidle');

    // Login
    await page.fill('input[type="email"]', email);
    await page.fill('input[type="password"]', TEST_PASSWORD);
    await page.click('button[type="submit"]');

    await page.waitForURL('/goals');
    await expect(page.locator('h5, h4, h6').filter({ hasText: 'Goals' })).toBeVisible();
  });

  test('login with wrong password shows error', async ({ page }) => {
    await page.goto('/login');
    await page.waitForLoadState('networkidle');
    await page.fill('input[type="email"]', 'nonexistent@example.com');
    await page.fill('input[type="password"]', 'WrongPassword!');
    await page.click('button[type="submit"]');

    await expect(page.locator('[role="alert"]')).toBeVisible();
  });

  test('logout redirects to /login', async ({ page }) => {
    // Register & login
    const email = `logout-${Date.now()}@example.com`;
    await page.goto('/register');
    await page.waitForLoadState('networkidle');
    await page.fill('input[type="email"]', email);
    const pwInputs = await page.locator('input[type="password"]').all();
    await pwInputs[0].fill(TEST_PASSWORD);
    if (pwInputs.length >= 2) await pwInputs[1].fill(TEST_PASSWORD);
    await page.click('button[type="submit"]');
    await page.waitForURL('/login');
    await page.waitForLoadState('networkidle');
    await page.fill('input[type="email"]', email);
    await page.fill('input[type="password"]', TEST_PASSWORD);
    await page.click('button[type="submit"]');
    await page.waitForURL('/goals');
    await page.waitForLoadState('networkidle');

    // Click avatar to open user menu
    await page.locator('button').filter({ has: page.locator('[class*="Avatar"]') }).click();
    await page.getByText('Sign Out').click();

    await page.waitForURL('/login');
  });
});
