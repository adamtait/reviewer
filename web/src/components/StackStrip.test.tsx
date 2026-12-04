// SPDX-License-Identifier: MIT

import { cleanup, fireEvent, render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import stackView from '../../../internal/workspace/api/testdata/examples/stack_view.json';
import type { StackView } from '../api/types';
import type { StackState } from '../nav/stack';
import { StackStrip } from './StackStrip';

afterEach(cleanup);

const snapshot = stackView as StackView;
const web = 'https://github.example/example/alpha/pull/22';

function strip(state: StackState, onReload = vi.fn(), extra: { current?: number; reach?: string } = {}) {
  return render(
    <StackStrip owner="example" repo="alpha" current={extra.current ?? 22} state={state} webUrl={web} onReload={onReload} reach={extra.reach} />,
  );
}

/** The recorded stack with a third layer, #23, on top. */
function threeLayers(): StackView {
  const top = snapshot.layers[1];
  if (!top) throw new Error('the recorded stack has two layers');
  return { ...snapshot, layers: [...snapshot.layers, { ...top, number: 23, title: 'Ship an order' }] };
}

describe('the stack strip', () => {
  it('lists the layers bottom to top, the current one marked and the others linked', () => {
    const { container, getByText } = strip({ phase: 'ready', snapshot, notice: null });
    const items = [...container.querySelectorAll('li')].map((li) => li.querySelector('.stack-number')?.textContent);
    expect(items).toEqual(['#21', '#22']);
    expect(container.querySelector('[aria-current="page"]')?.textContent).toContain('#22');
    expect(getByText('#21').closest('a')?.getAttribute('href')).toBe('/example/alpha/pull/21');
  });

  it('says which layers are merged, out of date, or need a rebase', () => {
    const layers = snapshot.layers.map((l) =>
      l.number === 21
        ? { ...l, state: 'closed', merged: true, leftBehind: true, readable: false }
        : { ...l, needsRebase: true, upToDate: true },
    );
    const { container, getByText } = strip({ phase: 'ready', snapshot: { ...snapshot, layers }, notice: null });
    expect(getByText('Already merged')).toBeTruthy();
    const rebase = getByText('Needs a rebase');
    expect(rebase.getAttribute('href')).toBe(web);
    expect(rebase.getAttribute('rel')).toContain('noopener');
    expect(container.querySelector('.stack-layer.merged')).not.toBeNull();

    const stale = snapshot.layers.map((l) => (l.number === 22 ? { ...l, upToDate: false } : l));
    cleanup();
    expect(strip({ phase: 'ready', snapshot: { ...snapshot, layers: stale }, notice: null }).getByText('Out of date')).toBeTruthy();
  });

  it('names the layers that moved, and reloads the stack when asked', () => {
    const onReload = vi.fn();
    const { getByRole } = strip({ phase: 'ready', snapshot, notice: { kind: 'changed', moved: [22], reloadPage: false } }, onReload);
    expect(getByRole('status').textContent).toContain('#22 moved');
    fireEvent.click(getByRole('button', { name: 'Reload stack' }));
    expect(onReload).toHaveBeenCalledTimes(1);
  });

  it('offers to reload the page after a second mismatch, not the stack again', () => {
    const { getByRole, queryByRole } = strip({ phase: 'ready', snapshot, notice: { kind: 'changed', moved: [22], reloadPage: true } });
    expect(getByRole('button', { name: 'Reload page' })).toBeTruthy();
    expect(queryByRole('button', { name: 'Reload stack' })).toBeNull();
  });

  it('gives the rate limit’s wait', () => {
    const { getByRole } = strip({ phase: 'ready', snapshot, notice: { kind: 'rateLimited', seconds: 90 } });
    expect(getByRole('status').textContent).toContain('90 seconds');
  });

  it('says why there is no stack view', () => {
    const { getByTestId } = strip({ phase: 'unavailable', reason: 'This stack has more layers than the workspace shows.' });
    expect(getByTestId('stack-unavailable').textContent).toBe('No stack view: This stack has more layers than the workspace shows.');
  });

  it('draws nothing outside a stack', () => {
    expect(strip({ phase: 'none' }).container.innerHTML).toBe('');
  });

  it('steps to the layers either side, with the position between the arrows', () => {
    const { getByRole, getByText } = strip({ phase: 'ready', snapshot: threeLayers(), notice: null });
    expect(getByText('2 of 3')).toBeTruthy();
    expect(getByRole('link', { name: /^Previous layer, #21/ }).getAttribute('href')).toBe('/example/alpha/pull/21');
    expect(getByRole('link', { name: /^Next layer, #23/ }).getAttribute('href')).toBe('/example/alpha/pull/23');
  });

  it('dims the arrow at either end instead of linking it', () => {
    const { container, queryByRole, getByText } = strip({ phase: 'ready', snapshot: threeLayers(), notice: null }, vi.fn(), { current: 23 });
    expect(getByText('3 of 3')).toBeTruthy();
    expect(queryByRole('link', { name: /^Next layer/ })).toBeNull();
    expect(container.querySelectorAll('.stack-arrow[aria-disabled="true"]')).toHaveLength(1);
    cleanup();
    expect(strip({ phase: 'ready', snapshot: threeLayers(), notice: null }, vi.fn(), { current: 21 }).queryByRole('link', { name: /^Previous layer/ })).toBeNull();
  });

  it('draws the reach line only when it is given one', () => {
    const reach = 'Definitions reach this layer and the layers below it.';
    expect(strip({ phase: 'ready', snapshot, notice: null }, vi.fn(), { reach }).getByTestId('stack-reach').textContent).toBe(reach);
    cleanup();
    expect(strip({ phase: 'ready', snapshot, notice: null }).queryByTestId('stack-reach')).toBeNull();
  });
});
