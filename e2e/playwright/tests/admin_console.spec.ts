import {expect, Response, test} from '@playwright/test';

import {apiSetEnableLiveCaptions, apiSetEnableTranscriptions} from '../support/config';
import {adminState, baseURL} from '../support/constants';
import {acquireLock, releaseLock, resizeAndScreenshot, wait} from '../support/utils';

test.describe('admin console', () => {
    test.use({storageState: adminState.storageStatePath});

    test.beforeEach(async () => {
        if (test.info().title === 'config sections') {
            test.setTimeout(200000);

            // We acquire a file system lock so that we don't cause a conflict with other
            // tests that update the config.
            await acquireLock('hashtag-config-lock');
        }
    });

    test.afterEach(() => {
        if (test.info().title === 'config sections') {
            releaseLock('hashtag-config-lock');
        }
    });

    test('config sections', async ({page}) => {
        await apiSetEnableTranscriptions(true);
        await apiSetEnableLiveCaptions(true);

        // Go to the plugin settings page.
        await page.goto(`${baseURL}/admin_console/plugins/plugin_com.tnitech.plugins.hashtag`);

        // Verify page header is present.
        await expect(page.locator('.admin-console__header')).toContainText('Hashtag');

    });

    test('config settings', async ({page}) => {
        // Go to the plugin settings page.
        await page.goto(`${baseURL}/admin_console/plugins/plugin_com.tnitech.plugins.hashtag`);

        // Check radio input
        await page.getByTestId('PluginSettings.PluginStates.com+tnitech+plugins+hashtag.Enablefalse').click();

        // wait for any animation to complete
        await wait(1000);
        await expect(await resizeAndScreenshot(page, 'PluginSettings.PluginStates.com+tnitech+plugins+hashtag.Enable')).toMatchSnapshot('hashtag-system-console-enable-plugin-false.png', {maxDiffPixels: 0});

        await page.getByTestId('PluginSettings.PluginStates.com+tnitech+plugins+hashtag.Enabletrue').click();

        // wait for any animation to complete
        await wait(1000);
        await expect(await resizeAndScreenshot(page, 'PluginSettings.PluginStates.com+tnitech+plugins+hashtag.Enable')).toMatchSnapshot('hashtag-system-console-enable-plugin-true.png', {maxDiffPixels: 0});
    });
});
