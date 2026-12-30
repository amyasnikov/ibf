import { expect, test } from '@playwright/test';

const baseURL = 'http://127.0.0.1:5173';

test.use({ actionTimeout: 15_000, navigationTimeout: 30_000 });

test('REST data source create, sync, edit, and validation', async ({
  page,
}) => {
  test.setTimeout(120_000);
  const suffix = Date.now();
  const teamName = `rest-e2e-${suffix}`;
  const sourceName = `rest-e2e-source-${suffix}`;
  let teamId: number | undefined;
  let sourceId: number | undefined;

  try {
    await page.goto(baseURL);
    await page.getByLabel('Username').fill(process.env.REST_E2E_USERNAME!);
    await page
      .getByLabel('Password', { exact: true })
      .fill(process.env.REST_E2E_PASSWORD!);
    await page.getByRole('button', { name: 'Sign in', exact: true }).click();
    await expect(
      page.getByRole('link', { name: 'Data Sources', exact: true }),
    ).toBeVisible();

    const teamResponse = await page.request.post(`${baseURL}/api/teams`, {
      data: {
        short_name: teamName,
        full_name: `REST browser verification ${suffix}`,
        allow_create_infra: false,
      },
    });
    expect(teamResponse.status(), await teamResponse.text()).toBe(201);
    teamId = (await teamResponse.json()).id;

    await page.goto(`${baseURL}/datasources`);
    await page
      .getByRole('link', { name: 'Create data source', exact: true })
      .click();
    await expect(page).toHaveURL(/\/datasources\/new$/);
    await expect(page.getByRole('dialog')).toHaveCount(0);

    await page.locator('.ts-control').click();
    await page
      .locator('.ts-dropdown .option')
      .filter({ hasText: teamName })
      .click();
    await page.locator('input[name="name"]').fill(sourceName);
    await page.locator('select[name="type"]').selectOption('rest');
    await page
      .getByRole('textbox', { name: 'Base URL', exact: true })
      .fill('http://frontend:18080');
    await page
      .getByRole('spinbutton', { name: 'Parallel requests', exact: true })
      .fill('2');

    await page.getByRole('button', { name: 'Add header', exact: true }).click();
    const secretHeader = page.getByRole('group', { name: 'Header 1' });
    await secretHeader
      .getByRole('textbox', { name: 'Name', exact: true })
      .fill('Authorization');
    await secretHeader
      .getByLabel('Value', { exact: true })
      .fill('Token rest-e2e-secret');
    await secretHeader.getByLabel('Secret value', { exact: true }).check();

    await page.getByRole('button', { name: 'Add header', exact: true }).click();
    const publicHeader = page.getByRole('group', { name: 'Header 2' });
    await publicHeader
      .getByRole('textbox', { name: 'Name', exact: true })
      .fill('X-Public');
    await publicHeader
      .getByLabel('Value', { exact: true })
      .fill('rest-e2e-public');

    await page
      .getByRole('button', { name: 'Add endpoint', exact: true })
      .click();
    const devices = page.getByRole('group', { name: 'Endpoint 1' });
    await devices
      .getByRole('textbox', { name: 'Relative path', exact: true })
      .fill('/devices');
    await devices
      .getByRole('textbox', { name: 'Output file path', exact: true })
      .fill('netbox/devices.json');
    await devices
      .getByLabel('JQ filter (optional)', { exact: true })
      .fill('.results');
    await devices.getByLabel('Paginate responses', { exact: true }).check();
    await devices
      .getByRole('textbox', { name: 'Query parameter', exact: true })
      .fill('page');
    await devices
      .getByRole('combobox', { name: 'Start from', exact: true })
      .selectOption('1');
    await devices
      .getByRole('spinbutton', { name: 'Increment by', exact: true })
      .fill('1');

    await page
      .getByRole('button', { name: 'Add endpoint', exact: true })
      .click();
    const sites = page.getByRole('group', { name: 'Endpoint 2' });
    await sites
      .getByRole('textbox', { name: 'Relative path', exact: true })
      .fill('/sites');
    await sites
      .getByRole('textbox', { name: 'Output file path', exact: true })
      .fill('netbox/sites.json');
    await sites
      .getByLabel('JQ filter (optional)', { exact: true })
      .fill('.results');

    await page
      .getByRole('button', { name: 'Create data source', exact: true })
      .click();
    await expect(page).toHaveURL(/\/datasources\/\d+\/files$/);
    sourceId = Number(page.url().match(/\/datasources\/(\d+)\/files$/)![1]);

    const tabs = page.locator('nav[aria-label="Data source sections"]');
    await expect(
      tabs.getByRole('link', { name: 'Settings', exact: true }),
    ).toBeVisible();

    await page.getByRole('button', { name: 'Sync', exact: true }).click();
    const devicesLink = page.getByRole('link', {
      name: 'netbox/devices.json',
      exact: true,
    });
    await expect(devicesLink).toBeVisible({ timeout: 60_000 });
    await expect(
      page.getByRole('link', { name: 'netbox/sites.json', exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole('button', { name: 'Create file', exact: true }),
    ).toBeDisabled();
    await expect(
      page.getByRole('button', { name: 'Delete netbox/devices.json' }),
    ).toBeDisabled();

    await devicesLink.click();
    await expect(page.locator('.cm-content')).toContainText('"id": 1');
    await expect(page.locator('.cm-content')).toContainText('"id": 2');
    await expect(page.getByRole('button', { name: /^json$/i })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await page.getByRole('button', { name: /^yaml$/i }).click();
    await expect(page.locator('.cm-content')).toContainText('id: 1');
    await expect(
      page.getByRole('button', { name: 'Save', exact: true }),
    ).toBeDisabled();
    await expect(
      page.getByRole('button', { name: 'Delete', exact: true }),
    ).toBeDisabled();

    await page.goto(`${baseURL}/datasources/${sourceId}/files`);
    await page
      .locator('nav[aria-label="Data source sections"]')
      .getByRole('link', { name: 'Settings', exact: true })
      .click();
    await expect(page).toHaveURL(
      new RegExp(`/datasources/${sourceId}/settings$`),
    );
    await expect(
      page.getByRole('button', { name: 'Save settings', exact: true }),
    ).toHaveCount(0);
    await expect(page.locator('input[name="name"]')).toHaveValue(sourceName);
    await expect(page.locator('input[name="name"]')).toBeDisabled();
    const baseUrlInput = page.getByRole('textbox', {
      name: 'Base URL',
      exact: true,
    });
    await expect(baseUrlInput).toHaveValue('http://frontend:18080');
    await expect(baseUrlInput).toBeDisabled();
    await expect(
      page
        .getByRole('group', { name: 'Header 1' })
        .getByLabel('Value', { exact: true }),
    ).toHaveValue('');
    await expect(
      page
        .getByRole('group', { name: 'Header 2' })
        .getByLabel('Value', { exact: true }),
    ).toHaveValue('rest-e2e-public');

    await page.getByRole('button', { name: 'Edit', exact: true }).click();
    const storedSecret = page.getByRole('group', { name: 'Header 1' });
    await expect(storedSecret.getByLabel('Value', { exact: true })).toHaveValue(
      '',
    );
    await expect(
      storedSecret.getByLabel('Value', { exact: true }),
    ).toBeEnabled();
    await page
      .getByRole('button', { name: 'Remove endpoint 2', exact: true })
      .click();
    await page
      .getByRole('button', { name: 'Save settings', exact: true })
      .click();
    await expect(
      page.getByRole('button', { name: 'Save settings', exact: true }),
    ).toHaveCount(0);
    await expect(page.locator('input[name="name"]')).toBeDisabled();
    await expect(
      page.getByText('Settings saved.', { exact: true }),
    ).toBeVisible();

    await page
      .locator('nav[aria-label="Data source sections"]')
      .getByRole('link', { name: 'Files', exact: true })
      .click();
    await page.getByRole('button', { name: 'Sync', exact: true }).click();
    await expect(
      page.getByRole('link', { name: 'netbox/devices.json', exact: true }),
    ).toBeVisible({ timeout: 60_000 });
    await expect(
      page.getByRole('link', { name: 'netbox/sites.json', exact: true }),
    ).toHaveCount(0, { timeout: 60_000 });

    await page.getByRole('button', { name: 'Edit', exact: true }).click();
    await expect(page).toHaveURL(
      new RegExp(`/datasources/${sourceId}/settings$`),
    );
    await expect(
      page.getByRole('button', { name: 'Save settings', exact: true }),
    ).toBeVisible();
    const invalidEndpoint = page.getByRole('group', {
      name: 'Endpoint 1',
    });
    const queryParam = invalidEndpoint.getByRole('textbox', {
      name: /^Query parameter/,
    });
    await queryParam.fill('');
    await page
      .getByRole('button', { name: 'Save settings', exact: true })
      .click();
    await expect(queryParam).toHaveAttribute('aria-invalid', 'true');
    await expect(invalidEndpoint.getByRole('alert')).toBeVisible();
    await page.getByRole('button', { name: 'Cancel' }).click();
    await expect(queryParam).toHaveValue('page');
    await expect(queryParam).toBeDisabled();
  } finally {
    if (sourceId) {
      const response = await page.request.delete(
        `${baseURL}/api/datasources/${sourceId}`,
        { timeout: 5_000 },
      );
      expect([204, 404]).toContain(response.status());
    }
    if (teamId) {
      const response = await page.request.delete(
        `${baseURL}/api/teams/${teamId}`,
        { timeout: 5_000 },
      );
      expect([204, 404]).toContain(response.status());
    }
  }
});
