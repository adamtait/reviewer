// SPDX-License-Identifier: MIT

import { type Page, expect, test } from '@playwright/test';

import type { PullList, PullSummary, PullView, StackLayer, StackView } from '../src/api/types';
import { fakeApi, indexReady, pullList, pullListStacked, pullView, pullViewStacked, recordedRefusal, stackLabels, stackView, stream } from './fake-api';

// The journeys the design names for the first version of the web application,
// each run at a desktop size and at 390 points wide (see playwright.config.ts).

const pull = `/example/alpha/pull/${pullView.number}`;
const narrow = (page: Page) => (page.viewportSize()?.width ?? 1280) < 900;

// The page is served under the service's content security policy. Anything
// the policy stops is reported by the browser, and fails the journey it
// happened in: a page that only works with the policy off does not work.
const refused = new WeakMap<Page, string[]>();
const policies = new WeakMap<Page, string[]>();

test.beforeEach(({ page }) => {
  const seen: string[] = [];
  const sent: string[] = [];
  refused.set(page, seen);
  policies.set(page, sent);
  page.on('console', (message) => {
    if (message.type() === 'error' && /content security policy/i.test(message.text())) seen.push(message.text());
  });
  page.on('pageerror', (error) => {
    seen.push(error.message);
  });
  page.on('response', (response) => {
    const request = response.request();
    if (request.isNavigationRequest() && request.frame() === page.mainFrame()) {
      sent.push(response.headers()['content-security-policy'] ?? '');
    }
  });
});

test.afterEach(({ page }, info) => {
  // A journey skipped for the wrong screen size loaded nothing.
  if (info.status === 'skipped') return;
  const sent = policies.get(page) ?? [];
  expect(sent.length, 'the journey loaded the page at least once').toBeGreaterThan(0);
  for (const policy of sent) {
    expect(policy, 'every load of the page carries the policy').toContain("default-src 'none'");
  }
  expect(refused.get(page) ?? [], 'errors and policy refusals in the browser').toEqual([]);
});

test.describe('journey 1: read the description, then the diff', () => {
  test('the title and description come first, then the files, then the diff', async ({ page }) => {
    await fakeApi(page);
    await page.goto('/');

    // From the list of open pull requests.
    await page.getByRole('link', { name: /Rename total to sum/ }).click();
    await expect(page).toHaveURL(pull);

    await expect(page.getByRole('heading', { level: 1 })).toContainText('Rename total to sum');
    await expect(page.getByTestId('description')).toContainText('returned a sum of line prices');

    const files = page.getByRole('navigation', { name: 'Changed files' });
    await expect(files.getByRole('link')).toHaveCount(pullView.files.length);
    await expect(files).toContainText('src/sum.ts');

    // The order on the page is the order the journey gives.
    const order = await page.evaluate(() => {
      const top = (selector: string) => document.querySelector(selector)?.getBoundingClientRect().top ?? -1;
      return [top('h1'), top('[data-testid=description]'), top('.file-list'), top('.diffs')];
    });
    expect([...order].sort((a, b) => a - b)).toEqual(order);

    // The diff: the old name is on the removed side and the new name on the added.
    const cart = page.locator('[data-path="src/cart.ts"]');
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await expect(cart).toContainText('return sum(prices);');
    await expect(cart).toContainText('return total(prices);');
  });

  test('the description is drawn under the allowlist, and nothing in it runs or loads', async ({ page }) => {
    await fakeApi(page);
    const body = [
      '<img src=x onerror="document.title=\'pwned\'"><b>bold</b>',
      '<img src="https://elsewhere.example/pixel.png" alt="a pixel"> <picture><source srcset="https://elsewhere.example/p.webp"></picture>',
      '<details><summary>Release notes</summary><p onclick="document.title=\'pwned\'">Inside</p></details>',
      '<script>document.title = \'pwned\'</script>',
      // A bogus comment holding `<!--`, which a hand-written scanner once read differently from the browser.
      '<div>\n<?x <!-- ?><b onclick="document.title=\'pwned\'">bogus</b>-->\n</div>',
    ].join('\n\n');
    await page.route(`**/api/v1/repos/example/alpha/pulls/${pullView.number}`, (route) =>
      route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ...pullView, body }) }),
    );
    // Every request the page makes while the description is drawn, wherever it was going.
    const requested: string[] = [];
    page.on('request', (request) => requested.push(request.url()));

    await page.goto(pull);
    const description = page.getByTestId('description');
    await expect(description.locator('b').first()).toHaveText('bold');
    await expect(description.locator('b', { hasText: 'bogus' })).toHaveCount(1);
    await expect(description.locator('[onclick]')).toHaveCount(0);
    await expect(description.locator('details summary')).toHaveText('Release notes');
    await description.locator('summary').click();
    await description.getByText('Inside').click();
    // Tags GitHub filters are shown as the characters they are.
    await expect(description).toContainText("<script>document.title = 'pwned'</script>");
    // Images are described, not loaded.
    await expect(description.locator('img, picture, source, script')).toHaveCount(0);
    await expect(description).toContainText('[image: a pixel] (https://elsewhere.example/pixel.png)');
    await expect(page).toHaveTitle('Review workspace');

    const origin = new URL(page.url()).origin;
    expect(requested.filter((url) => new URL(url).origin !== origin)).toEqual([]);
    expect(requested.filter((url) => /\/x$|pixel|\.webp/.test(url))).toEqual([]);
  });

  test('a renamed file is compared with its old path, and added and deleted files are shown whole', async ({ page }) => {
    await fakeApi(page);
    await page.goto(pull);

    const renamed = page.locator('[data-path="src/sum.ts"]');
    await expect(renamed).toContainText('src/total.ts →');
    await expect(renamed).toContainText('export function sum(');
    await expect(renamed).toContainText('export function total(');

    await expect(page.locator('[data-path="src/tax.ts"]')).toContainText('export const rate = 0.2;');
    await expect(page.locator('[data-path="docs/old.md"]')).toContainText('Notes nobody reads.');
  });

  test('a file closes and opens again from a tap on its name', async ({ page }) => {
    await fakeApi(page);
    await page.goto(pull);

    const cart = page.locator('[data-path="src/cart.ts"]');
    const name = cart.getByRole('button', { name: /src\/cart\.ts/ });
    const press = () => (narrow(page) ? name.tap() : name.click());
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await expect(name).toHaveAttribute('aria-expanded', 'true');

    await press();
    await expect(name).toHaveAttribute('aria-expanded', 'false');
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);
    await expect(cart).not.toContainText('return sum(prices);');
    // The other files are left as they were.
    await expect(page.locator('[data-path="src/tax.ts"]')).toContainText('export const rate = 0.2;');

    await press();
    await expect(name).toHaveAttribute('aria-expanded', 'true');
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await expect(cart).toContainText('return sum(prices);');
  });

  test('a closed file stays closed after leaving the page and coming back, and after a reload', async ({ page }) => {
    await fakeApi(page);
    await page.goto(pull);

    const cart = page.locator('[data-path="src/cart.ts"]');
    const name = cart.getByRole('button', { name: /src\/cart\.ts/ });
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await (narrow(page) ? name.tap() : name.click());
    await expect(name).toHaveAttribute('aria-expanded', 'false');

    // Away to the list of pull requests and back.
    if (narrow(page)) {
      await page.getByRole('link', { name: 'Pull requests' }).tap();
    } else {
      await page.keyboard.press('g');
      await page.keyboard.press('p');
    }
    await expect(page).toHaveURL('/');
    await page.goBack();
    await expect(page.locator('[data-path="src/tax.ts"]')).toContainText('export const rate = 0.2;');
    await expect(name).toHaveAttribute('aria-expanded', 'false');
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);

    await page.reload();
    await expect(page.locator('[data-path="src/tax.ts"]')).toContainText('export const rate = 0.2;');
    await expect(name).toHaveAttribute('aria-expanded', 'false');

    // Opened again, it stays open.
    await (narrow(page) ? name.tap() : name.click());
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await page.reload();
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
  });

  test('going to a closed file from the list opens it', async ({ page }) => {
    test.skip(narrow(page), 'the keyboard focus is checked');
    await fakeApi(page);
    await page.goto(pull);

    const cart = page.locator('[data-path="src/cart.ts"]');
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await cart.getByRole('button', { name: /src\/cart\.ts/ }).click();
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);

    await page.getByRole('navigation', { name: 'Changed files' }).getByRole('link', { name: /src\/cart\.ts/ }).click();
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    // The keyboard acts on the file gone to, once its code is on the page.
    await expect(page.locator('[data-path="src/cart.ts"] .cm-editor.cm-focused')).toHaveCount(1);
  });

  test('every place has an address, and back returns to the diff', async ({ page }) => {
    await fakeApi(page);
    await page.goto(`${pull}#file=src%2Ftax.ts`);
    await expect(page.getByRole('navigation', { name: 'Changed files' }).locator('li.active')).toContainText('src/tax.ts');

    await page.goto(`/example/alpha/blob/${pullView.headSha}/src/receipt.ts?pull=${pullView.number}#L3`);
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('src/receipt.ts');
    await expect(page.getByText('Outside this pull request’s changes')).toBeVisible();
    await expect(page.locator('.cm-target-line')).toContainText('receipt');

    await page.getByRole('link', { name: /Back to diff/ }).click();
    await expect(page).toHaveURL(pull);
    await page.goBack();
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('src/receipt.ts');
  });
});

/**
 * Clicks or taps a word in the code: the nth occurrence of `word` on a line of
 * one editor. The point is found from the text itself, so it does not depend
 * on how the editor splits a line into coloured spans.
 */
async function pressWord(
  page: Page,
  editor: string,
  line: number,
  word: string,
  how: 'click' | 'alt-click' | 'tap' = 'click',
): Promise<void> {
  const lineText = page.locator(`${editor} .cm-content .cm-line`).filter({ hasText: word });
  await lineText.first().waitFor();
  const point = await page.evaluate(
    ([selector, lineNumber, text]) => {
      // Lines the editor has drawn, matched to their numbers by the gutter.
      const root = document.querySelector(selector);
      if (!root) return null;
      // The gutter's first element is a hidden one the editor sizes itself by.
      const numbers = Array.from(root.querySelectorAll('.cm-lineNumbers .cm-gutterElement'))
        .filter((e) => getComputedStyle(e).visibility !== 'hidden')
        .map((e) => e.textContent)
        .filter((n) => n !== '' && !Number.isNaN(Number(n)));
      const lines = Array.from(root.querySelectorAll('.cm-content .cm-line'));
      const wanted = numbers.indexOf(String(lineNumber));
      // The numbered line and no other: a word can be on several lines.
      const target = lines.find((l, i) => i === wanted && l.textContent.includes(text));
      if (!target) return null;
      // To the middle of the screen, clear of the bar fixed to its bottom edge.
      target.scrollIntoView({ block: 'center' });
      const walker = document.createTreeWalker(target, NodeFilter.SHOW_TEXT);
      let offset = target.textContent.indexOf(text);
      for (let node = walker.nextNode(); node; node = walker.nextNode()) {
        const length = node.textContent?.length ?? 0;
        if (offset < length) {
          const range = document.createRange();
          range.setStart(node, offset);
          range.setEnd(node, Math.min(length, offset + 2));
          const box = range.getBoundingClientRect();
          return { x: box.left + box.width / 2, y: box.top + box.height / 2 };
        }
        offset -= length;
      }
      return null;
    },
    [editor, line, word] as const,
  );
  if (!point) throw new Error(`"${word}" is not on line ${line} of ${editor}`);
  if (how === 'tap') {
    await page.touchscreen.tap(point.x, point.y);
  } else if (how === 'alt-click') {
    await page.keyboard.down('Alt');
    await page.mouse.click(point.x, point.y);
    await page.keyboard.up('Alt');
  } else {
    await page.mouse.click(point.x, point.y);
  }
}

const round = `/example/alpha/blob/${pullView.headSha}/src/round.ts?pull=${pullView.number}#L1`;
const taxEditor = '[data-path="src/tax.ts"]';

test.describe('journey 2: follow a symbol into unchanged code and return', () => {
  test('go to definition lands outside the change, says where the result came from, and one action returns', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto(pull);
    await expect(page.getByTestId('index-status')).toContainText('Navigation uses the index CI built for this commit');
    await page.locator(taxEditor).scrollIntoViewIfNeeded();

    // `round(...)` on line 4 of the added file src/tax.ts.
    if (narrow(page)) {
      await pressWord(page, taxEditor, 4, 'round(cents', 'tap');
      const sheet = page.getByRole('dialog', { name: 'src/tax.ts, line 4' });
      await sheet.getByRole('button', { name: /Definition/ }).tap();
    } else {
      await pressWord(page, taxEditor, 4, 'round(cents');
      await page.keyboard.press('g');
      await page.keyboard.press('d');
    }

    await expect(page).toHaveURL(round);
    // The lookup was made where the reader pointed: on `round`, line 4, at the head commit.
    expect(world.lookups).toEqual([
      expect.objectContaining({ kind: 'definition', sha: pullView.headSha, path: 'src/tax.ts', line: 3, word: 'round' }),
    ]);
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('src/round.ts');
    await expect(page.getByText('Outside this pull request’s changes')).toBeVisible();
    const arrival = page.getByTestId('arrival');
    await expect(arrival).toContainText('From the CI-built index');
    await expect(arrival).toContainText('It is not checked.');
    await expect(page.locator('.cm-target-line')).toContainText('export function round');

    // One action, back to the same file and line of the diff.
    await page.getByRole('link', { name: /Back to where you were/ }).click();
    await expect(page).toHaveURL(`${pull}#file=src%2Ftax.ts&line=4`);
    await expect(page.getByRole('navigation', { name: 'Changed files' }).locator('li.active')).toContainText('src/tax.ts');
    await expect(page.locator(`${taxEditor} .cm-target-line`)).toContainText('withTax');

    // And forward again: the page still knows how it was reached.
    await page.goForward();
    await expect(page.getByTestId('arrival')).toContainText('From the CI-built index');
  });

  test('a click with Alt held goes straight to the definition', async ({ page }) => {
    test.skip(narrow(page), 'a mouse');
    await fakeApi(page);
    await page.goto(pull);
    await page.locator(taxEditor).scrollIntoViewIfNeeded();
    await pressWord(page, taxEditor, 4, 'round(cents', 'alt-click');
    await expect(page).toHaveURL(round);
    await page.keyboard.press('Escape');
    await expect(page).toHaveURL(`${pull}#file=src%2Ftax.ts&line=4`);
  });

  test('a result can be reported as wrong, and the report names the lookup and nothing else', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    const world = await fakeApi(page);
    await page.goto(pull);
    await page.locator(taxEditor).scrollIntoViewIfNeeded();
    await pressWord(page, taxEditor, 4, 'round(cents', 'alt-click');
    await expect(page).toHaveURL(round);

    await page.getByRole('button', { name: 'This was wrong' }).click();
    await expect(page.getByText('Reported.')).toBeVisible();
    expect(world.reports).toHaveLength(1);
    const [report] = world.reports;
    expect(report).toMatchObject({ sha: pullView.headSha, path: 'src/tax.ts', line: 3, kind: 'definition', label: 'index' });
    expect(Object.keys(report ?? {}).sort()).toEqual(['character', 'kind', 'label', 'line', 'path', 'sha']);
  });

  test('references are listed from the index beside the text matches', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    const world = await fakeApi(page);
    await page.goto(pull);
    await page.locator(taxEditor).scrollIntoViewIfNeeded();
    await pressWord(page, taxEditor, 4, 'round(cents');
    await page.keyboard.press('g');
    await page.keyboard.press('r');

    const panel = page.getByRole('region', { name: 'References' });
    const fromIndex = panel.getByRole('region', { name: 'From the CI-built index' });
    const fromSearch = panel.getByRole('region', { name: 'From text search' });
    await expect(panel).toBeVisible();
    expect(world.lookups).toEqual([expect.objectContaining({ kind: 'references', path: 'src/tax.ts', line: 3, word: 'round' })]);
    await expect(fromIndex.getByRole('listitem')).toHaveCount(3);
    await expect(fromSearch.getByRole('listitem')).not.toHaveCount(0);
    await expect(fromSearch).toContainText('whatever the index says');
    // The address has not changed: a list is shown, not followed.
    await expect(page).toHaveURL(new RegExp(`${pull}($|#)`));

    await fromIndex.getByRole('link', { name: /src\/round\.ts:1/ }).click();
    await expect(page).toHaveURL(round);
    await expect(page.getByTestId('arrival')).toContainText('From the CI-built index');
  });
});

test.describe('journey 3: a lookup the index could not resolve', () => {
  test.beforeEach(({ page }) => {
    test.skip(narrow(page), 'a keyboard');
  });

  const lookUp = async (page: Page, editor: string, line: number, word: string) => {
    await pressWord(page, editor, line, word);
    await page.keyboard.press('g');
    await page.keyboard.press('d');
  };

  test('a symbol from a dependency is named as outside the repository, with nothing to jump to', async ({ page }) => {
    const world = await fakeApi(page);
    const address = `/example/alpha/blob/${pullView.headSha}/src/round.ts`;
    await page.goto(address);
    await lookUp(page, '.code-view', 2, 'Math');
    await expect(page.getByRole('region', { name: 'Definition' })).toBeVisible();
    expect(world.lookups).toEqual([expect.objectContaining({ path: 'src/round.ts', line: 1, word: 'Math' })]);

    const panel = page.getByRole('region', { name: 'Definition' });
    await expect(panel.getByRole('region', { name: 'Defined outside the repository' })).toContainText('typescript');
    await expect(panel).toContainText('there is nothing to open');
    await expect(panel.getByRole('link')).toHaveCount(0);
    await expect(page).toHaveURL(address);
  });

  test('text search results are labelled as such and never as a definition', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto(pull);
    await page.locator(taxEditor).scrollIntoViewIfNeeded();
    await lookUp(page, taxEditor, 3, 'rate');
    await expect(page.getByRole('region', { name: 'Definition' })).toBeVisible();
    expect(world.lookups).toEqual([expect.objectContaining({ kind: 'definition', path: 'src/tax.ts', line: 2, word: 'rate' })]);

    const panel = page.getByRole('region', { name: 'Definition' });
    const search = panel.getByRole('region', { name: 'From text search' });
    await expect(search).toContainText('they are not known to define it');
    await expect(search.getByRole('listitem')).not.toHaveCount(0);
    await expect(panel.getByText('From the CI-built index')).toHaveCount(0);
    // Nothing was followed.
    await expect(page).toHaveURL(new RegExp(`${pull}($|#)`));

    // Choosing a line goes there under the text-search label.
    await search.getByRole('link').first().click();
    await expect(page.getByTestId('arrival')).toContainText('From text search');
  });

  test('nothing found says so', async ({ page }) => {
    await fakeApi(page);
    await page.goto(`/example/alpha/blob/${pullView.headSha}/src/round.ts`);
    await lookUp(page, '.code-view', 1, 'number');
    const panel = page.getByRole('region', { name: 'Definition' });
    await expect(panel.getByRole('region', { name: 'Not found' })).toContainText('Nothing was found');
    await expect(panel.getByRole('link')).toHaveCount(0);
  });

  test('a lookup from a removed line is made at the merge base', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto(pull);
    const cart = '[data-path="src/cart.ts"]';
    await expect(page.locator(`${cart} .cm-mergeView .cm-editor`)).toHaveCount(2);
    // `total` on the old side, which the pull request removes.
    await lookUp(page, `${cart} .cm-mergeView .cm-editor:first-child`, 4, 'total(prices)');
    await expect(page.getByRole('region', { name: 'Definition' })).toBeVisible();
    // Asked at the merge base, at the old file's path, on the word that was removed.
    expect(world.lookups).toEqual([
      expect.objectContaining({ kind: 'definition', sha: pullView.mergeBaseSha, path: 'src/cart.ts', line: 3, word: 'total' }),
    ]);
  });
});

/**
 * A side panel is never taller than the window: what does not fit scrolls
 * inside it. On a narrow screen a panel covers the window, and one that grew
 * with its contents ran off the foot of the screen, out of reach.
 */
async function expectPanelWithinWindow(page: Page): Promise<void> {
  const fits = await page.evaluate(() => {
    const panel = document.querySelector('.side-panel');
    if (!panel) return 'no panel is open';
    const box = panel.getBoundingClientRect();
    return box.top >= -1 && box.bottom <= window.innerHeight + 1 ? 'fits' : `from ${String(box.top)} to ${String(box.bottom)} in a window ${String(window.innerHeight)} tall`;
  });
  expect(fits).toBe('fits');
}

const model = 'the-configured-model';
const done = { event: 'done', data: { model, inputTokens: 900, outputTokens: 40, reasoningTokens: 60, modelCalls: 2 } } as const;

test.describe('journey 5: ask about selected code, then follow up', () => {
  test('each answer names its model and lists what the model was given, and the follow-up carries the first exchange', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    const first = 'It applies the tax rate to an amount, rounding with `round`.';
    const world = await fakeApi(page, {
      answers: [
        stream(
          { event: 'excerpt', data: { sha: pullView.headSha, path: 'src/tax.ts', startLine: 3, endLine: 4 } },
          { event: 'excerpt', data: { sha: pullView.headSha, path: 'src/round.ts', startLine: 0, endLine: 3 } },
          { event: 'delta', data: { text: 'It applies the tax rate to an amount, ' } },
          { event: 'delta', data: { text: 'rounding with `round`.' } },
          done,
        ),
        stream({ event: 'delta', data: { text: 'Only `withTax` calls it.' } }, done),
      ],
    });
    await page.goto(pull);
    await page.locator(taxEditor).scrollIntoViewIfNeeded();

    // Put the cursor on line 4 of the added file and ask about it.
    await pressWord(page, taxEditor, 4, 'withTax');
    await page.keyboard.press('a');
    const panel = page.getByRole('region', { name: 'Assistant' });
    const quoted = panel.getByTestId('quoted');
    await expect(quoted).toContainText('src/tax.ts, line 4');
    await expect(quoted).toContainText('export const withTax');

    const box = panel.getByLabel('Your question');
    await expect(box).toBeFocused();
    // Typing a question is typing, not shortcuts: none of these letters does anything else.
    await box.fill('What does this do, and what calls it? jkd');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();

    // The two pieces arrive as one answer, drawn as Markdown: `round` is code.
    const answer = panel.getByTestId('answer').first();
    await expect(answer).toHaveText('It applies the tax rate to an amount, rounding with round.');
    await expect(answer.locator('code')).toHaveText('round');
    await expect(panel.getByTestId('answered-by').first()).toContainText(`Answered by ${model}`);

    // Every excerpt the model was given, each a link to those lines.
    const excerpts = panel.locator('.excerpts').first();
    await expect(excerpts).toContainText('The model was given lines from 2 files');
    await expect(excerpts.getByRole('link', { name: 'src/tax.ts, line 4' })).toHaveAttribute(
      'href', `/example/alpha/blob/${pullView.headSha}/src/tax.ts?pull=${pullView.number}#L4`);
    await expect(excerpts.getByRole('link', { name: 'src/round.ts, lines 1–3' })).toBeVisible();

    // The question went in the body, about the head commit, with the selected lines and no history.
    expect(world.asked).toHaveLength(1);
    expect(world.asked[0]).toEqual({
      sha: pullView.headSha,
      ask: {
        text: 'What does this do, and what calls it? jkd',
        pullNumber: pullView.number,
        history: [],
        selection: { sha: pullView.headSha, path: 'src/tax.ts', startLine: 3, endLine: 4 },
        // A pull request shows many files, so no one file is named as open.
        path: '',
      },
    });

    // A second question: it carries the first question and its answer, and no selection.
    await box.fill('What else calls round?');
    await box.press('Control+Enter');
    await expect(panel.getByTestId('answer').nth(1)).toHaveText('Only withTax calls it.');
    expect(world.asked[1]?.ask).toEqual({
      text: 'What else calls round?',
      pullNumber: pullView.number,
      history: [
        { role: 'user', text: 'What does this do, and what calls it? jkd' },
        { role: 'assistant', text: first },
      ],
      selection: null,
      path: '',
    });

    // The conversation is still there after the panel is closed and opened again.
    await panel.getByRole('button', { name: 'Close' }).click();
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(page.getByRole('region', { name: 'Assistant' }).getByTestId('answer')).toHaveCount(2);

    // An excerpt leads to the code it names.
    await page.getByRole('region', { name: 'Assistant' }).getByRole('link', { name: 'src/round.ts, lines 1–3' }).click();
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('src/round.ts');

    // Asked from a file, with nothing selected, the question says which file
    // is open: "this file" has to mean something to the model.
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const here = page.getByRole('region', { name: 'Assistant' });
    await here.getByLabel('Your question').fill('What does this file do?');
    await here.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(here.getByTestId('answer')).toHaveCount(1);
    expect(world.asked[2]).toEqual({
      sha: pullView.headSha,
      ask: { text: 'What does this file do?', pullNumber: pullView.number, history: [], selection: null, path: 'src/round.ts' },
    });
  });

  test('a long list of what the model was given is put together by file, and stays out of the way', async ({ page }) => {
    // Sixty single lines from a dozen files, as two broad searches return
    // them, and then one file read whole.
    const paths = Array.from({ length: 12 }, (_, i) => `src/found/file-${String(i + 1).padStart(2, '0')}.ts`);
    const hits = Array.from({ length: 60 }, (_, i) => ({
      event: 'excerpt' as const,
      data: { sha: pullView.headSha, path: paths[i % 12] ?? '', startLine: 10 * Math.floor(i / 12), endLine: 10 * Math.floor(i / 12) + 1 },
    }));
    await fakeApi(page, {
      answers: [
        stream(
          ...hits,
          { event: 'excerpt', data: { sha: pullView.headSha, path: 'src/round.ts', startLine: 0, endLine: 3 } },
          { event: 'delta', data: { text: `${'A long answer. '.repeat(120)}The end.` } },
          done,
        ),
      ],
    });
    await page.goto(pull);
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const panel = page.getByRole('region', { name: 'Assistant' });
    await panel.getByLabel('Your question').fill('Where is rounding done?');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(panel.getByTestId('answered-by')).toBeVisible();

    // Thirteen files, not sixty-one lines, and closed until asked for.
    const excerpts = panel.locator('.excerpts');
    await expect(excerpts.locator('summary')).toHaveText('The model was given lines from 13 files');
    await expect(excerpts).not.toHaveAttribute('open');
    await excerpts.locator('summary').click();
    const rows = excerpts.getByRole('listitem');
    await expect(rows).toHaveCount(13);
    // The file that was read comes first, then the ones a search touched, each with its lines on one row.
    await expect(rows.first()).toHaveText('src/round.ts 1–3');
    await expect(rows.nth(1)).toHaveText('src/found/file-01.ts 1, 11, 21, 31, 41');
    await expect(excerpts.getByRole('link', { name: 'src/found/file-01.ts, line 21' })).toHaveAttribute(
      'href', `/example/alpha/blob/${pullView.headSha}/src/found/file-01.ts?pull=${pullView.number}#L21`);

    // The question box is on screen below the conversation, and nothing of
    // the conversation is underneath it: the last line of the answer's
    // footing ends above where the box begins.
    const box = panel.getByLabel('Your question');
    await expect(box).toBeInViewport();
    await panel.getByTestId('answered-by').scrollIntoViewIfNeeded();
    const formTop = await panel.locator('.ask-form').evaluate((el) => el.getBoundingClientRect().top);
    const lastBottom = await panel.getByTestId('answered-by').evaluate((el) => el.getBoundingClientRect().bottom);
    expect(lastBottom).toBeLessThanOrEqual(formTop);
    // The page behind did not grow sideways or scroll away with it.
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expectPanelWithinWindow(page);
  });

  test('an answer is drawn as text: nothing in it runs, loads or leads away', async ({ page }) => {
    test.skip(narrow(page), 'one size is enough');
    await fakeApi(page, {
      answers: [
        stream(
          {
            event: 'delta',
            data: {
              text: 'See <img src=x onerror="document.title=\'pwned\'"> and [the docs](https://elsewhere.example/steal?c=1) and ![x](https://elsewhere.example/p.png).',
            },
          },
          done,
        ),
      ],
    });
    await page.goto(pull);
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const panel = page.getByRole('region', { name: 'Assistant' });
    await panel.getByLabel('Your question').fill('q');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();
    const answer = panel.getByTestId('answer');
    await expect(answer).toContainText('(https://elsewhere.example/steal?c=1)');
    await expect(answer.locator('img, a, script')).toHaveCount(0);
    await expect(page).toHaveTitle('Review workspace');
  });

  test('a repository with no assistant offers no way to ask', async ({ page }) => {
    await fakeApi(page, { assistant: false });
    await page.goto(pull);
    await expect(page.getByRole('button', { name: 'Search code' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Ask', exact: true })).toHaveCount(0);
    if (!narrow(page)) {
      await page.keyboard.press('a');
      await expect(page.getByRole('region', { name: 'Assistant' })).toHaveCount(0);
    }
  });
});

test.describe('journey 6: quota is exhausted, or the provider is limiting requests', () => {
  const askSomething = async (page: Page) => {
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const panel = page.getByRole('region', { name: 'Assistant' });
    await panel.getByLabel('Your question').fill('What does this pull request change?');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();
    return panel;
  };

  test('an exhausted quota says so and when it resets, and the rest of the page is unaffected', async ({ page }) => {
    await fakeApi(page, {
      answers: [
        stream({
          event: 'stopped',
          data: {
            outcome: 'quota_exhausted',
            message: 'The model provider’s quota is exhausted. It resets at 20:39 UTC on 24 November.',
            retryAfterSeconds: 31174,
            resetAt: '2026-11-24T20:39:34Z',
          },
        }),
      ],
    });
    await page.goto(pull);
    const panel = await askSomething(page);
    const stopped = panel.getByRole('alert');
    await expect(stopped).toContainText('The model provider’s quota is exhausted');
    await expect(stopped).toContainText('It resets at 20:39 UTC on 24 November');
    await expect(stopped).toHaveAttribute('data-outcome', 'quota_exhausted');
    await expect(panel.getByTestId('answer')).toHaveCount(0);

    // The diff and search need no model.
    await panel.getByRole('button', { name: 'Close' }).click();
    await expect(page.locator('[data-path="src/cart.ts"]')).toContainText('return sum(prices);');
    await page.getByRole('button', { name: 'Search code' }).click();
    await page.getByRole('searchbox').fill('sum(');
    await page.getByRole('region', { name: 'Search code' }).getByRole('button', { name: 'Search', exact: true }).click();
    await expect(page.getByRole('region', { name: 'Search code' })).toContainText('3 matching lines');
  });

  test('a short wait is shown, and then the answer', async ({ page }) => {
    await fakeApi(page, {
      answers: [
        stream(
          { event: 'waiting', data: { seconds: 13, reason: 'The model provider is limiting requests.' } },
          { event: 'delta', data: { text: 'It renames a function.' } },
          done,
        ),
      ],
    });
    await page.goto(pull);
    const panel = await askSomething(page);
    await expect(panel.getByText('The model provider is limiting requests. Waiting 13 seconds, then trying once more.')).toBeVisible();
    await expect(panel.getByTestId('answer')).toHaveText('It renames a function.');
  });

  test('a rate limit too long to sit out says when to try again', async ({ page }) => {
    await fakeApi(page, {
      answers: [
        stream({
          event: 'stopped',
          data: { outcome: 'rate_limited', message: 'The model provider is limiting requests. Try again in about a minute.', retryAfterSeconds: 90, resetAt: '' },
        }),
      ],
    });
    await page.goto(pull);
    const panel = await askSomething(page);
    await expect(panel.getByRole('alert')).toContainText('Try again in about a minute');
  });
});

test.describe('journey 7: a secret is found', () => {
  test('a file the scan flags is withheld from the model, and the reader is told which and why', async ({ page }) => {
    await fakeApi(page, {
      answers: [
        stream(
          {
            event: 'withheld',
            data: { what: 'src/config.ts', reason: 'The secrets scan found what looks like a credential there, so it was not sent to the model provider.' },
          },
          { event: 'delta', data: { text: 'I could not read src/config.ts, so I cannot say how it is configured.' } },
          done,
        ),
      ],
    });
    await page.goto(pull);
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const panel = page.getByRole('region', { name: 'Assistant' });
    await panel.getByLabel('Your question').fill('How is this configured?');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();

    const held = panel.locator('.withheld');
    await expect(held).toContainText('Withheld from the model: src/config.ts.');
    await expect(held).toContainText('was not sent to the model provider');
    // The answer went on without it.
    await expect(panel.getByTestId('answer')).toContainText('I could not read src/config.ts');
  });

  test('a credential in the question itself: nothing is sent, and the reader is told why', async ({ page }) => {
    await fakeApi(page, { answers: [recordedRefusal] });
    await page.goto(pull);
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const panel = page.getByRole('region', { name: 'Assistant' });
    await panel.getByLabel('Your question').fill('Is this key still valid?');
    await panel.getByRole('button', { name: 'Ask', exact: true }).click();

    const stopped = panel.getByRole('alert');
    await expect(stopped).toContainText('Not sent: the secrets scan found a credential');
    await expect(stopped).toContainText('Nothing was sent to the model provider');
    await expect(stopped).toHaveAttribute('data-outcome', 'secret_blocked');
    await expect(panel.getByTestId('answer')).toHaveCount(0);
  });
});

test.describe('journey 8: ask on a phone', () => {
  test('tapping a line asks about it, and the code stays in view above the question', async ({ page }) => {
    test.skip(!narrow(page), 'the narrow layout');
    const world = await fakeApi(page, {
      answers: [stream({ event: 'delta', data: { text: 'It is the tax rate, as a fraction.' } }, done)],
    });
    await page.goto(pull);

    const tax = page.locator(taxEditor);
    await tax.scrollIntoViewIfNeeded();
    await tax.locator('.cm-lineNumbers .cm-gutterElement', { hasText: /^3$/ }).tap();
    await page.getByRole('dialog', { name: 'src/tax.ts, line 3' }).getByRole('button', { name: /^Ask/ }).tap();

    const panel = page.getByRole('region', { name: 'Assistant' });
    const quoted = panel.getByTestId('quoted');
    const box = panel.getByLabel('Your question');
    await expect(quoted).toContainText('export const rate = 0.2;');
    await box.fill('What is this number?');

    // With the question box in use, the code being asked about is on screen with it.
    await expect(quoted).toBeInViewport();
    await expect(box).toBeInViewport();
    const order = await page.evaluate(() => {
      const top = (selector: string) => document.querySelector(selector)?.getBoundingClientRect().top ?? -1;
      return [top('[data-testid=quoted]'), top('.ask-form textarea')];
    });
    expect(order[0]).toBeLessThan(order[1] ?? 0);

    await panel.getByRole('button', { name: 'Ask', exact: true }).tap();
    await expect(panel.getByTestId('answer')).toHaveText('It is the tax rate, as a fraction.');
    expect(world.asked[0]?.ask.selection).toEqual({ sha: pullView.headSha, path: 'src/tax.ts', startLine: 2, endLine: 3 });

    // The page itself still does not scroll sideways with the panel open.
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow).toBeLessThanOrEqual(0);
  });
});

test.describe('journey 4: the diff and search need no index', () => {
  test('the page says CI is still building the index, and picks it up without a reload', async ({ page }) => {
    const running = { state: 'running', reason: '', runUrl: 'https://github.example/example/alpha/actions/runs/7001', toolVersion: '', documents: 0 } as const;
    const world = await fakeApi(page, { index: running });
    await page.clock.install();
    await page.goto(pull);

    const status = page.getByTestId('index-status');
    await expect(status).toContainText('CI is still building the index for this commit');
    await expect(status.getByRole('link', { name: 'the run on GitHub' })).toHaveAttribute('href', running.runUrl);
    // The diff is there all the same: it comes from the commit's source.
    await expect(page.locator('[data-path="src/cart.ts"]')).toContainText('return sum(prices);');

    // Nothing is answered from an index that is not there: a lookup is a text search.
    if (!narrow(page)) {
      await page.locator(taxEditor).scrollIntoViewIfNeeded();
      await pressWord(page, taxEditor, 4, 'round(cents');
      await page.keyboard.press('g');
      await page.keyboard.press('d');
      const panel = page.getByRole('region', { name: 'Definition' });
      await expect(panel.getByRole('region', { name: 'From text search' })).toBeVisible();
      await expect(panel.getByText('From the CI-built index')).toHaveCount(0);
    }

    // The job finishes. The page asks again within 15 seconds.
    world.index = indexReady;
    await page.clock.fastForward(16_000);
    await expect(status).toContainText('Navigation uses the index CI built for this commit');
    expect(world.requests.filter((r) => r.endsWith(`/commits/${pullView.headSha}/index`)).length).toBeGreaterThanOrEqual(2);
  });

  test('a failed index job and a missing index are each said plainly', async ({ page }) => {
    const world = await fakeApi(page, {
      index: { state: 'failed', reason: '', runUrl: 'https://github.example/example/alpha/actions/runs/7002', toolVersion: '', documents: 0 },
    });
    await page.goto(pull);
    const status = page.getByTestId('index-status');
    await expect(status).toContainText('The index job failed for this commit');
    await expect(status.getByRole('link')).toHaveAttribute('href', /actions\/runs\/7002$/);

    world.index = { state: 'none', reason: 'the index has expired on GitHub', runUrl: '', toolVersion: '', documents: 0 };
    await page.reload();
    await expect(status).toContainText('No index for this commit. Lookups use text search. The index has expired on GitHub.');
  });

  test('search finds a caller in a file the pull request does not change', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto(pull);
    await expect(page.locator('[data-path="src/cart.ts"]').getByTestId('merge-pane')).toBeVisible();

    await page.getByRole('button', { name: 'Search code' }).click();
    const search = page.getByRole('region', { name: 'Search code' });
    await search.getByRole('searchbox').fill('sum(');
    await search.getByRole('button', { name: 'Search', exact: true }).click();

    await expect(search).toContainText('3 matching lines, from text search.');
    await expectPanelWithinWindow(page);
    const outside = search.getByRole('link', { name: /src\/receipt\.ts:3/ });
    await expect(outside).toBeVisible();

    // The query went in the request body, to the head commit, and not in an address.
    expect(world.searches).toEqual([{ query: 'sum(', pathPrefix: '', caseSensitive: false }]);
    expect(world.requests).toContain(`POST /api/v1/repos/example/alpha/commits/${pullView.headSha}/search`);
    expect(world.requests.some((r) => r.includes('sum'))).toBe(false);

    await outside.click();
    await expect(page).toHaveURL(new RegExp(`/example/alpha/blob/${pullView.headSha}/src/receipt\\.ts\\?pull=${pullView.number}#L3$`));
    await expect(page.getByText('Outside this pull request’s changes')).toBeVisible();
    await expect(page.locator('.cm-target-line')).toContainText('sum(prices)');
  });

  test('a search under two characters is not sent', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto(pull);
    await page.getByRole('button', { name: 'Search code' }).click();
    const search = page.getByRole('region', { name: 'Search code' });
    await search.getByRole('searchbox').fill('s');
    await expect(search.getByRole('button', { name: 'Search', exact: true })).toBeDisabled();
    expect(world.searches).toHaveLength(0);
  });
});

test.describe('journey 8: read on a phone', () => {
  test('the description and a single-column diff fit the screen', async ({ page }) => {
    test.skip(!narrow(page), 'the narrow layout');
    await fakeApi(page);
    await page.goto(pull);

    await expect(page.getByTestId('description')).toBeVisible();
    const cart = page.locator('[data-path="src/cart.ts"]');
    await expect(cart.locator('.merge-unified')).toBeVisible();
    await expect(cart.locator('.cm-mergeView')).toHaveCount(0);
    // Removed and added lines are both there, one above the other.
    await expect(cart).toContainText('return total(prices);');
    await expect(cart).toContainText('return sum(prices);');

    // The page itself does not scroll sideways.
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow).toBeLessThanOrEqual(0);

    // The touch route for moving through changes.
    await expect(page.getByRole('navigation', { name: 'Move through the changes' })).toBeVisible();
    await page.getByRole('button', { name: 'Next change' }).tap();
  });

  test('tapping a line number lists what can be done there', async ({ page }) => {
    test.skip(!narrow(page), 'the narrow layout');
    await fakeApi(page);
    await page.goto(pull);

    const tax = page.locator('[data-path="src/tax.ts"]');
    await tax.locator('.cm-lineNumbers .cm-gutterElement', { hasText: /^1$/ }).tap();
    const sheet = page.getByRole('dialog', { name: 'src/tax.ts, line 1' });
    await expect(sheet.getByRole('button', { name: /Comment on GitHub/ })).toBeVisible();
    await expect(sheet.getByRole('button', { name: 'Open this file' })).toBeVisible();
    await sheet.getByRole('button', { name: 'Cancel' }).tap();
    await expect(sheet).toHaveCount(0);
  });

  test('the wide layout has two columns', async ({ page }) => {
    test.skip(narrow(page), 'the wide layout');
    await fakeApi(page);
    await page.goto(pull);
    const cart = page.locator('[data-path="src/cart.ts"]');
    await expect(cart.locator('.cm-mergeView .cm-editor')).toHaveCount(2);
    await expect(page.getByRole('navigation', { name: 'Move through the changes' })).toBeHidden();
  });
});

test.describe('journey 9: a user without access', () => {
  test('sees the same page whether or not the pull request exists', async ({ page }) => {
    // This user can read example/beta and not example/alpha.
    await fakeApi(page, { readable: new Set(['example/beta']) });

    const seen: string[] = [];
    for (const address of [
      pull, // exists, in a repository this user cannot read
      '/example/alpha/pull/99999', // does not exist, in that repository
      '/example/nowhere/pull/1', // a repository that is not connected
      `/example/alpha/blob/${pullView.headSha}/src/sum.ts`, // a file in the one they cannot read
    ]) {
      await page.goto(address);
      await expect(page.getByRole('heading', { name: 'Not found' })).toBeVisible();
      seen.push(await page.locator('main').innerText());
    }
    expect(new Set(seen).size).toBe(1);

    // Nothing of the repository reached the page.
    await page.goto(pull);
    await expect(page.locator('body')).not.toContainText('Rename total to sum');
    await expect(page.locator('body')).not.toContainText('src/sum.ts');
  });

  test('with no session, sign-in is shown and then the link is honoured', async ({ page }) => {
    const world = await fakeApi(page, { signedIn: false });
    await page.goto(pull);
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
    await expect(page.locator('body')).not.toContainText('Rename total to sum');
    for (const permission of ['Contents', 'Pull requests', 'Metadata', 'Actions']) {
      await expect(page.getByRole('listitem').filter({ hasText: new RegExp(`^${permission},`) })).toBeVisible();
    }

    // A classic token is refused, with the reason and the fix.
    await page.getByLabel('Fine-grained personal access token').fill('ghp_classic');
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page.getByRole('alert')).toContainText('not a fine-grained token');

    await page.getByLabel('Fine-grained personal access token').fill('github_pat_example');
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Rename total to sum');
    await expect(page).toHaveURL(pull);
    expect(world.requests).toContain('POST /auth/token');
  });

  test('a session that ends mid-visit returns to sign-in', async ({ page }) => {
    const world = await fakeApi(page);
    await page.goto('/');
    await expect(page.getByRole('link', { name: /Rename total to sum/ })).toBeVisible();
    world.signedIn = false;
    await page.getByRole('link', { name: /Rename total to sum/ }).click();
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
  });
});

test.describe('journey 10: leave a comment', () => {
  test("GitHub's page opens at that file and line", async ({ page, context }) => {
    await fakeApi(page);
    await context.route('https://github.example/**', (route) => route.fulfill({ status: 200, contentType: 'text/html', body: 'GitHub' }));
    await page.goto(pull);

    const tax = page.locator('[data-path="src/tax.ts"]');
    await tax.locator('.cm-lineNumbers .cm-gutterElement', { hasText: /^1$/ }).click();
    const [popup] = await Promise.all([
      page.waitForEvent('popup'),
      page.getByRole('dialog').getByRole('button', { name: /Comment on GitHub/ }).click(),
    ]);
    // The anchor is the SHA-256 of the path, then R and the line, counted from 1.
    const anchor = await page.evaluate(async (path) => {
      const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(path));
      return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
    }, 'src/tax.ts');
    expect(popup.url()).toBe(`${pullView.webUrl}/files#diff-${anchor}R1`);
    // The page that opened it cannot be reached from the one opened.
    expect(await popup.evaluate(() => window.opener === null)).toBe(true);
  });

  test('a removed line is addressed on the old side, at its old path', async ({ page, context }) => {
    test.skip(narrow(page), 'removed lines have their own column in the wide layout');
    await fakeApi(page);
    await context.route('https://github.example/**', (route) => route.fulfill({ status: 200, contentType: 'text/html', body: 'GitHub' }));
    await page.goto(pull);

    const renamed = page.locator('[data-path="src/sum.ts"]');
    await renamed.locator('.cm-mergeView .cm-editor').first().locator('.cm-lineNumbers .cm-gutterElement', { hasText: /^1$/ }).click();
    const sheet = page.getByRole('dialog', { name: 'src/total.ts, line 1 (before)' });
    const [popup] = await Promise.all([page.waitForEvent('popup'), sheet.getByRole('button', { name: /Comment on GitHub/ }).click()]);
    expect(popup.url()).toMatch(/\/files#diff-[0-9a-f]{64}L1$/);
  });
});

test.describe('shortcuts', () => {
  test('the keyboard moves through the page', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    await fakeApi(page);
    await page.goto(pull);
    await expect(page.locator('[data-path="src/cart.ts"]').getByTestId('merge-pane')).toBeVisible();

    await page.keyboard.press('?');
    const help = page.getByRole('dialog', { name: 'Shortcuts' });
    await expect(help).toContainText('Next change');
    await page.keyboard.press('Escape');
    await expect(help).toHaveCount(0);

    // ] and [ move between files, and the address follows.
    await page.keyboard.press(']');
    await expect(page).toHaveURL(new RegExp('#file=src%2Fcart\\.ts$'));
    await page.keyboard.press('[');
    await expect(page).toHaveURL(new RegExp('#file=docs%2Fold\\.md$'));

    // d shows only the new code, and d again brings the diff back.
    await page.keyboard.press('d');
    await expect(page.locator('[data-path="src/cart.ts"]')).not.toContainText('return total(prices);');
    await page.keyboard.press('d');
    await expect(page.locator('[data-path="src/cart.ts"]')).toContainText('return total(prices);');

    // / opens search with the field ready, and typing there is text, not shortcuts.
    await page.keyboard.press('/');
    const box = page.getByRole('searchbox');
    await expect(box).toBeFocused();
    await page.keyboard.type('jd');
    await expect(box).toHaveValue('jd');
    await page.keyboard.press('Escape');
    await expect(page.getByRole('region', { name: 'Search code' })).toHaveCount(0);

    // g then p goes to the list of pull requests.
    await page.locator('body').click({ position: { x: 5, y: 5 } });
    await page.keyboard.press('g');
    await page.keyboard.press('p');
    await expect(page).toHaveURL('/');
  });

  test('j moves to the next change', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    await fakeApi(page);
    await page.goto(pull);
    await expect(page.locator('[data-path="src/cart.ts"]').getByTestId('merge-pane')).toBeVisible();

    await page.keyboard.press('j');
    // The first file with a change to step through is src/cart.ts.
    await expect(page.getByRole('navigation', { name: 'Changed files' }).locator('li.active')).toContainText('src/cart.ts');
    await expect(page.locator('[data-path="src/cart.ts"] .cm-editor.cm-focused')).toHaveCount(1);
  });

  test('o closes the file the keyboard is in, and opens it again', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    await fakeApi(page);
    await page.goto(pull);
    const cart = page.locator('[data-path="src/cart.ts"]');
    const name = cart.getByRole('button', { name: /src\/cart\.ts/ });
    await expect(cart.getByTestId('merge-pane')).toBeVisible();

    await page.keyboard.press(']');
    await expect(cart.locator('.cm-editor.cm-focused')).toHaveCount(1);

    await page.keyboard.press('o');
    await expect(name).toHaveAttribute('aria-expanded', 'false');
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);
    // The keyboard stays on this file, at its name.
    await expect(name).toBeFocused();

    await page.keyboard.press('o');
    await expect(name).toHaveAttribute('aria-expanded', 'true');
    await expect(cart.locator('.cm-editor.cm-focused')).toHaveCount(1);
  });

  test('j and k pass a closed file by', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    await fakeApi(page);
    await page.goto(pull);
    const cart = page.locator('[data-path="src/cart.ts"]');
    await expect(cart.getByTestId('merge-pane')).toBeVisible();
    await cart.getByRole('button', { name: /src\/cart\.ts/ }).click();
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);
    const active = page.getByRole('navigation', { name: 'Changed files' }).locator('li.active');

    // src/cart.ts is closed, so the first change to step to is in src/sum.ts.
    await page.keyboard.press('j');
    await expect(active).toContainText('src/sum.ts');
    await expect(page.locator('[data-path="src/sum.ts"] .cm-editor.cm-focused')).toHaveCount(1);

    // Back past it again: to the file before, and src/cart.ts stays closed.
    await page.keyboard.press('k');
    await expect(active).toContainText('docs/old.md');
    await expect(cart.getByTestId('merge-pane')).toHaveCount(0);
  });
});

// The stack journeys (docs/designs/pr-stacks.md, S2). The recorded stack 5 has
// #21 at the bottom and #22 on top; #22's pull request view is recorded too.

/** A layer's pull request view, made from the recorded #22 for another layer of the stack. */
function layerPull(view: StackView, number: number): PullView {
  const at = view.layers.findIndex((l) => l.number === number);
  const layer = view.layers[at];
  if (!layer) throw new Error(`no layer ${String(number)}`);
  return {
    ...pullViewStacked,
    number,
    title: layer.title,
    state: layer.state,
    headSha: layer.headSha,
    mergeBaseSha: layer.layerBaseSha ?? pullViewStacked.mergeBaseSha,
    webUrl: pullViewStacked.webUrl.replace(/\d+$/, String(number)),
    stack: { number: view.number, position: at + 1, size: view.layers.length, trunk: view.trunk },
  };
}

function stackWorld(view: StackView = stackView) {
  const pulls = Object.fromEntries(view.layers.map((l) => [l.number, l.number === 22 ? pullViewStacked : layerPull(view, l.number)]));
  return { view, pulls };
}

const strip = (page: Page) => page.getByRole('navigation', { name: /^Stack 5/ });

test.describe('stacks: journey 1, open a layer and move along the stack', () => {
  test('the strip lists the layers with this one marked, and leads to the next', async ({ page }) => {
    await fakeApi(page, { stack: stackWorld() });
    await page.goto('/example/alpha/pull/22');
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Price an order');
    await expect(strip(page).locator('[aria-current="page"]')).toContainText('#22');

    // The layer's own entry, not the arrow that also leads there.
    await strip(page).locator('li').getByRole('link', { name: /#21/ }).click();
    await expect(page).toHaveURL('/example/alpha/pull/21');
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Add the order type');
    await expect(strip(page).locator('[aria-current="page"]')).toContainText('#21');
  });

  test('a long stack scrolls inside the strip, never the page', async ({ page }) => {
    const layers: StackLayer[] = Array.from({ length: 30 }, (_, i) => ({
      ...(stackView.layers[1] as StackLayer),
      number: i === 29 ? 22 : 100 + i,
      title: `Layer ${String(i + 1)} with a long title that would not fit on a phone`,
    }));
    await fakeApi(page, { stack: stackWorld({ ...stackView, layers }) });
    await page.goto('/example/alpha/pull/22');
    await expect(strip(page).locator('li')).toHaveCount(30);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(overflow).toBeLessThanOrEqual(0);
  });
});

test.describe('stacks: finding a stack and moving between its layers', () => {
  // The recorded stack with a third layer, #23, on #22: a middle layer to
  // move from in both directions.
  const top = stackView.layers[1] as StackLayer;
  const head23 = '2'.repeat(39) + '3';
  const three: StackView = {
    ...stackView,
    tip: head23,
    layers: [...stackView.layers, { ...top, number: 23, title: 'Ship an order', headSha: head23, layerBaseSha: top.headSha }],
  };
  /** The list as the service sends it: newest first, the stack's rows naming it, and #12 in no stack. */
  function listOf(view: StackView): PullList {
    const row = pullListStacked.pulls[0] as PullSummary;
    const rows = [...view.layers].reverse().map((l, i) => ({
      ...row,
      number: l.number,
      title: l.title,
      headSha: l.headSha,
      updatedAt: `2026-11-20T09:0${String(9 - i)}:00Z`,
      stack: { number: view.number, position: view.layers.indexOf(l) + 1, size: view.layers.length, trunk: view.trunk },
    }));
    return { pulls: [...rows, ...pullList.pulls], truncated: false };
  }

  test('the list groups the stack, and { } and the arrows step through it', async ({ page }) => {
    const labels = { 21: stackLabels, 22: stackLabels, 23: stackLabels };
    await fakeApi(page, { stack: { ...stackWorld(three), list: listOf(three), labels } });
    await page.goto('/');
    const group = page.locator('.stack-group');
    await expect(group).toContainText('Stack 5 into main, 3 listed of 3 layers');
    await expect(group.locator('.pull-title')).toHaveText([/#21$/, /#22$/, /#23$/]);
    await expect(group.locator('.stack-place')).toHaveText(['1 of 3', '2 of 3', '3 of 3']);
    // A pull request in no stack stays a row of its own.
    await expect(page.locator('.pull-list > li:not(.stack-group)')).toContainText(['Rename total to sum']);

    await group.getByRole('link', { name: /Price an order/ }).click();
    await expect(page).toHaveURL('/example/alpha/pull/22');
    await expect(strip(page).getByText('2 of 3')).toBeVisible();
    await expect(page.getByTestId('stack-reach')).toContainText('References and questions also reach the layers above, #23, through the stack tip');

    await page.keyboard.press('}');
    await expect(page).toHaveURL('/example/alpha/pull/23');
    await expect(strip(page).locator('[aria-current="page"]')).toContainText('#23');
    await expect(page.getByTestId('stack-reach')).toContainText('This layer is the stack tip');

    await strip(page).getByRole('link', { name: /^Previous layer, #22/ }).click();
    await expect(page).toHaveURL('/example/alpha/pull/22');
    // { and } are bound once the stack has loaded; wait for the strip first.
    await expect(strip(page).locator('[aria-current="page"]')).toContainText('#22');
    await page.keyboard.press('{');
    await expect(page).toHaveURL('/example/alpha/pull/21');
    await expect(strip(page).getByText('1 of 3')).toBeVisible();
  });

  test('a long stack brings the current layer into the strip, and a file from the address stays put', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 320 });
    const layers: StackLayer[] = Array.from({ length: 30 }, (_, i) => ({
      ...top,
      number: i === 29 ? 22 : 100 + i,
      title: `Layer ${String(i + 1)} with a long title`,
    }));
    await fakeApi(page, { stack: stackWorld({ ...stackView, layers }) });
    // Hold the snapshot back until the page has scrolled to the file the
    // address names, as it does once the file list is in.
    let release = () => {};
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    await page.route('**/api/v1/repos/example/alpha/stacks/5', async (route) => {
      await held;
      await route.fallback();
    });
    await page.goto('/example/alpha/pull/22#file=src/pricing.ts');
    const file = page.locator('[data-path="src/pricing.ts"]');
    await expect(file).toBeVisible();
    await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(0);
    const before = await file.evaluate((el) => el.getBoundingClientRect().top);

    release();
    await expect(strip(page).locator('li')).toHaveCount(30);
    await expect(page.getByTestId('stack-reach')).toBeAttached();
    await expect.poll(() => strip(page).locator('ol').evaluate((ol) => ol.scrollLeft)).toBeGreaterThan(0);
    // The strip, its arrows and the reach line arrive above the file; the
    // file the reader was taken to stays where it was on the screen.
    expect(Math.abs((await file.evaluate((el) => el.getBoundingClientRect().top)) - before)).toBeLessThanOrEqual(4);
    expect(await strip(page).evaluate((nav) => nav.getBoundingClientRect().bottom)).toBeLessThanOrEqual(0);
  });

  test('the code view shows the strip but claims no reach across the stack', async ({ page }) => {
    const text = 'export const tax = 0.2;\n';
    await fakeApi(page, {
      stack: { ...stackWorld(three), files: { [pullViewStacked.headSha]: { 'src/pricing.ts': { path: 'src/pricing.ts', kind: 'text', text } } } },
    });
    await page.goto(`/example/alpha/blob/${pullViewStacked.headSha}/src/pricing.ts?pull=22`);
    await expect(strip(page).locator('[aria-current="page"]')).toContainText('#22');
    await expect(strip(page).getByRole('link', { name: /^Next layer, #23/ })).toBeVisible();
    await expect(page.getByTestId('stack-reach')).toHaveCount(0);
  });
});

test.describe('stacks: journey 4, the author pushes during the review', () => {
  test('the minute check says which layer moved, and reloading the stack keeps the page', async ({ page }) => {
    await page.clock.install();
    const world = await fakeApi(page, { stack: stackWorld() });
    await page.goto('/example/alpha/pull/22');
    await expect(strip(page)).toBeVisible();

    const pushed = {
      ...stackView,
      identity: 'f'.repeat(64),
      layers: stackView.layers.map((l) => (l.number === 21 ? { ...l, headSha: 'f'.repeat(40) } : l)),
    };
    if (world.stack) world.stack.moved = pushed;
    const notice = page.getByRole('status').filter({ hasText: 'This stack changed on GitHub' });
    // The page starts its minute timer once its snapshot is in; under load
    // that can be after a first jump of the clock, so keep the clock moving
    // until the check has run.
    await expect(async () => {
      await page.clock.fastForward(61_000);
      await expect(notice).toContainText('#21 moved', { timeout: 1000 });
    }).toPass({ timeout: 20_000 });

    await notice.getByRole('button', { name: 'Reload stack' }).click();
    await expect(notice).toHaveCount(0);
    await expect(page).toHaveURL('/example/alpha/pull/22');
    expect(world.requests.filter((r) => r === 'GET /api/v1/repos/example/alpha/stacks/5').length).toBeGreaterThanOrEqual(2);
  });
});

test.describe('stacks: journey 8, a merged layer’s page', () => {
  test('shows the strip with its own entry marked as already merged', async ({ page }) => {
    const merged: StackLayer = {
      ...(stackView.layers[0] as StackLayer),
      number: 20,
      title: 'Set up the shop',
      state: 'closed',
      merged: true,
      readable: false,
      upToDate: false,
      headSha: '9'.repeat(40),
      changedFiles: 0,
    };
    delete merged.layerBaseSha;
    const view = { ...stackView, layers: [merged, ...stackView.layers] };
    const world = stackWorld(view);
    world.pulls[20] = { ...layerPull(view, 20), state: 'closed' };
    await fakeApi(page, { stack: world });
    await page.goto('/example/alpha/pull/20');
    const here = strip(page).locator('li', { has: page.locator('[aria-current="page"]') });
    await expect(here).toContainText('#20');
    await expect(here).toContainText('Already merged');
  });
});

test.describe('stacks: journey 10, a pull request outside any stack', () => {
  test('has no strip and asks for no stack', async ({ page }) => {
    const world = await fakeApi(page, { stack: stackWorld() });
    await page.goto(pull);
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Rename total to sum');
    await expect(page.getByRole('navigation', { name: /^Stack/ })).toHaveCount(0);
    expect(world.requests.filter((r) => r.includes('/stacks/'))).toEqual([]);
  });
});

test.describe('stacks: layer labels', () => {
  test('every line of the layer’s change says which layer it came from', async ({ page }) => {
    const world = stackWorld();
    const pricing = 'export const tax = 0.2;\nexport const rate = tax;\n';
    await fakeApi(page, {
      stack: {
        ...world,
        labels: {
          22: {
            ...stackLabels,
            files: [
              {
                path: 'src/pricing.ts',
                default: { kind: 'trunk' },
                runs: [
                  { startLine: 0, endLine: 1, label: { kind: 'layer', number: 22 } },
                  { startLine: 1, endLine: 2, label: { kind: 'unknown', reason: 'out_of_date', layers: [22, 21] } },
                ],
              },
            ],
          },
        },
        files: { [pullViewStacked.headSha]: { 'src/pricing.ts': { path: 'src/pricing.ts', kind: 'text', text: pricing } } },
      },
    });
    await page.goto('/example/alpha/pull/22');
    const gutter = page.locator('[data-path="src/pricing.ts"] .cm-layer-labels .cm-gutterElement:not([style*="hidden"])');
    await expect(gutter.nth(0)).toHaveText('#22');
    await expect(gutter.nth(1)).toHaveText('?');
    await expect(gutter.nth(1).locator('.layer-label')).toHaveAttribute('title', '#22 is out of date with #21, which changed this file since.');
    // No gutter cell is empty once the labels are in.
    for (const text of await gutter.allTextContents()) expect(text.trim()).not.toBe('');
  });
});

test.describe('stacks: journey 2, follow a type into the layers that use it', () => {
  test('find-references on a lower layer lists the uses above it by layer, and opens one at the tip', async ({ page }) => {
    test.skip(narrow(page), 'a keyboard');
    const [bottom, top] = stackView.layers;
    if (!bottom || !top) throw new Error('the recorded stack has two layers');
    const order = 'export type Order = {};\n';
    const pricingText = 'import type { Order } from "./order";\n\nexport const tax = (o: Order) => 0.2;\n';
    const world = stackWorld();
    const lower = world.pulls[21];
    if (lower) world.pulls[21] = { ...lower, files: [{ path: 'src/order.ts', previousPath: '', status: 'added' }] };
    const fake = await fakeApi(page, {
      stack: {
        ...world,
        files: {
          [bottom.headSha]: { 'src/order.ts': { path: 'src/order.ts', kind: 'text', text: order } },
          [top.headSha]: {
            'src/order.ts': { path: 'src/order.ts', kind: 'text', text: order },
            'src/pricing.ts': { path: 'src/pricing.ts', kind: 'text', text: pricingText },
          },
        },
        labels: { 21: { default: { kind: 'trunk' }, files: [{ path: 'src/order.ts', default: { kind: 'trunk' }, runs: [{ startLine: 0, endLine: 1, label: { kind: 'layer', number: 21 } }] }] } },
        references: {
          21: {
            atLayer: { label: 'index', references: [{ path: 'src/order.ts', line: 0, character: 12, endLine: 0, endCharacter: 17 }], truncated: false, matches: [], matchesTruncated: false },
            above: [
              {
                number: 22,
                references: [
                  { path: 'src/pricing.ts', line: 0, character: 14, endLine: 0, endCharacter: 19, sha: top.headSha, layer: { kind: 'layer', number: 22 } },
                  { path: 'src/pricing.ts', line: 2, character: 23, endLine: 2, endCharacter: 28, sha: top.headSha, layer: { kind: 'layer', number: 22 } },
                ],
              },
            ],
            aboveFrom: 'index',
          },
        },
      },
    });
    await page.goto('/example/alpha/pull/21');
    const editor = '[data-path="src/order.ts"]';
    await page.locator(`${editor} .cm-layer-labels`).waitFor();
    await pressWord(page, editor, 1, 'Order');
    await page.keyboard.press('g');
    await page.keyboard.press('r');

    const panel = page.getByRole('region', { name: 'References' });
    await expect(panel.getByRole('region', { name: 'At #21' })).toBeVisible();
    const above = panel.getByRole('region', { name: 'Above this layer' });
    await expect(above).toContainText('2 places in 1 layer.');
    expect(fake.lookups).toEqual([expect.objectContaining({ kind: 'stack_references', path: 'src/order.ts', line: 0 })]);

    await above.getByRole('region', { name: '#22' }).getByRole('link', { name: /src\/pricing\.ts:3/ }).click();
    await expect(page).toHaveURL(new RegExp(`/blob/${top.headSha}/src/pricing\\.ts\\?pull=21#L3$`));
    await expect(page.getByText(/At the stack tip, the head of #22, commit/)).toBeVisible();
    await expect(page.getByTestId('arrival-layer')).toContainText('This line: #22');
  });
});
