import {expect, test} from '@playwright/test';
import {readFile} from 'fs/promises';

import {adminState, defaultTeam, baseURL} from '../support/constants';
import PlaywrightDevPage from '../support/page';
import type {DesktopAPICalls} from '../support/types';
import {
  acquireLock, releaseLock, resizeAndScreenshot, wait,
  getChannelNamesForTest,
  getUserStoragesForTest,
} from '../support/utils';

const userStorages = getUserStoragesForTest();

test.beforeEach(async ({page}, info) => {
});

test.describe('hashtag plugin', () => {
    test.use({storageState: userStorages[0]});

    test.beforeEach(async ({page}) => {
        // if (test.info().title === 'config sections') {
            test.setTimeout(200000);

            // We acquire a file system lock so that we don't cause a conflict with other
            // tests that update the config.
            await acquireLock('hashtag-plugin-lock');
        // }
      const devPage = new PlaywrightDevPage(page);
      await devPage.gotoHome();
    });

    test.afterEach(() => {
        // if (test.info().title === 'config sections') {
            releaseLock('hashtag-plugin-lock');
        // }
    });
    test('should render hashtag plugin in right siderbar', async ({page}) => {
        // Verify the hashtag plugin is rendered
        // Playwright의 CSS 선택자는 점(.)을 클래스 선택자의 구분자로 사용하므로 id의 점은 \\를 사용하여 이스케이프해야 합니다.
        //  > com.tnitech.plugins.hashtag => com\\.tnitech\\.plugins\\.hashtag
        await expect(page.locator('#app-bar-icon-com\\.tnitech\\.plugins\\.hashtag')).toBeVisible();
        await expect(await page.locator('.app-bar').screenshot()).toMatchSnapshot(`${test.info().title}-app-bar.png`, {maxDiffPixels: 0});

        // Click on a hashtag plugin app bar icon
        // Click the button inside the hashtag plugin app bar icon
        const button  = page.locator('#app-bar-icon-com\\.tnitech\\.plugins\\.hashtag [role="button"]');
        // 버튼이 보이는지 확인
        await expect(button).toBeVisible();
        // 버튼이 클릭 가능한지 확인
        await expect(button).toBeEnabled();

        // plugin click 전 스크린샷을 찍기 전에 현재 상태를 저장
        await expect(await page.locator('.main-wrapper').screenshot()).toMatchSnapshot(`${test.info().title}-hashtag-plugin.png`);
        // 클릭 이벤트 실행
        await button.click();

        // plugin이 열렸는지 확인
        await expect(await page.locator('#rhsPanelTitle').screenshot()).toMatchSnapshot(`${test.info().title}-hashtag-plugin-click.png`);
        await expect(await page.locator('#rhsPanelTitle')).toContainText('Hash Tag');
    });

    // test('should display hashtags in posts', async ({page}) => {
    //     const devPage = new PlaywrightDevPage(page);
    //     await devPage.openWidget(getChannelNamesForTest()[0]);

    //     // Verify that hashtags are displayed in posts
    //     const post = page.locator('.post__body').first();
    //     await expect(post).toContainText('#exampleHashtag');
    // });

    // test('should allow clicking on hashtags to search', async ({page}) => {
    //     const devPage = new PlaywrightDevPage(page);
    //     await devPage.openWidget(getChannelNamesForTest()[0]);

    //     // Click on a hashtag
    //     const hashtag = page.locator('.post__body').first().getByText('#exampleHashtag');
    //     await hashtag.click();

    //     // Verify that the search results are displayed
    //     await expect(page.locator('.search-results')).toBeVisible();
    //     await expect(page.locator('.search-results')).toContainText('#exampleHashtag');
    // });

    // test('should handle hashtag search API calls', async ({page}) => {
    //     const devPage = new PlaywrightDevPage(page);
    //     await devPage.openWidget(getChannelNamesForTest()[0]);

    //     // Mock API call for hashtag search
    //     const apiCalls: DesktopAPICalls[] = [];
    //     page.on('request', (request) => {
    //         if (request.url().includes('/api/v4/plugins/com.tnitech.plugins.hashtag/search')) {
    //             apiCalls.push({
    //                 method: request.method(),
    //                 url: request.url(),
    //                 postData: request.postData(),
    //             });
    //         }
    //     });

    //     // Click on a hashtag to trigger the search
    //     const hashtag = page.locator('.post__body').first().getByText('#exampleHashtag');
    //     await hashtag.click();

    //     // Wait for the API call to complete
    //     await page.waitForResponse(response => response.url().includes('/api/v4/plugins/com.tnitech.plugins.hashtag/search'));

    //     // Verify the API call was made
    //     expect(apiCalls.length).toBeGreaterThan(0);
    //     expect(apiCalls[0].method).toBe('POST');
    //     expect(apiCalls[0].url).toContain('/api/v4/plugins/com.tnitech.plugins.hashtag/search');
    // });
});
