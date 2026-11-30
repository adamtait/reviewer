// SPDX-License-Identifier: MIT

import { cleanup, render, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import stackReferences from '../../../internal/workspace/api/testdata/examples/stack_references.json';
import type { StackReferences } from '../api/types';
import { LookupResults } from './References';

afterEach(cleanup);

const recorded = stackReferences as StackReferences;
const layerHead = 'b100000000000000000000000000000000000000';
const tip = 'b200000000000000000000000000000000000000';
const context = { owner: 'example', repo: 'alpha', sha: layerHead, pull: 31 };
const origin = { side: 'new' as const, path: 'src/order.ts', line: 0, character: 18 };

function show(result: StackReferences) {
  return render(
    <LookupResults
      context={context}
      origin={origin}
      lookup={{ kind: 'references', stack: true, result, layer: 31, tip }}
      onClose={() => undefined}
    />,
  );
}

describe('references across a stack', () => {
  it('lists this layer’s uses, then the uses above it by layer, each opening at the tip', () => {
    const { getByRole } = show(recorded);
    const here = getByRole('region', { name: 'At #31' });
    expect(within(here).getAllByRole('link')[0]?.getAttribute('href')).toContain(`/blob/${layerHead}/`);

    const above = getByRole('region', { name: 'Above this layer' });
    expect(above.textContent).toContain('From the CI-built index at the stack’s tip.');
    expect(above.textContent).toContain('2 places in 1 layer.');
    const group = within(above).getByRole('region', { name: '#32' });
    const links = within(group).getAllByRole('link');
    expect(links).toHaveLength(2);
    for (const link of links) expect(link.getAttribute('href')).toContain(`/blob/${tip}/src/pricing.ts`);
  });

  it('says when the match ignored the package version, and when layers above are out of date', () => {
    const { getByRole } = show({ ...recorded, aboveFrom: 'index_without_version', outOfDateAbove: [32, 33] });
    const above = getByRole('region', { name: 'Above this layer' });
    expect(above.textContent).toContain('matched without the package version');
    expect(above.textContent).toContain('#32, #33 are out of date with the layer below');
  });

  it('gives the tip’s text matches, at the tip, when there is no index there yet', () => {
    const { getByRole } = show({
      ...recorded,
      above: [],
      aboveFrom: 'no_index_yet',
      aboveMatches: [{ path: 'src/pricing.ts', line: 2, text: 'export const order = makeOrder("a");' }],
    });
    const above = getByRole('region', { name: 'Above this layer' });
    expect(above.textContent).toContain('has no index yet');
    expect(within(above).getByRole('link').getAttribute('href')).toContain(`/blob/${tip}/src/pricing.ts`);
  });

  it('never says there are no uses above when nothing was found', () => {
    const { getByRole } = show({ ...recorded, above: [], aboveFrom: 'text_search', aboveMatches: [] });
    const above = getByRole('region', { name: 'Above this layer' });
    expect(above.textContent).toContain('not known to use it');
    expect(above.textContent).toContain('No line changed above this layer contains the word.');
    expect(above.textContent).not.toMatch(/no uses/i);
  });

  it('offers nothing above for a local name', () => {
    const { getByRole } = show({ ...recorded, above: [], aboveFrom: 'local_symbol' });
    expect(getByRole('region', { name: 'Above this layer' }).textContent).toContain('local to its file');
  });
});
