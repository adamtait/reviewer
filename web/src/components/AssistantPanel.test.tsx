// SPDX-License-Identifier: MIT

import { cleanup, render } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it } from 'vitest';

import type { Conversation, Exchange } from '../nav/conversation';
import { AssistantPanel } from './AssistantPanel';

afterEach(cleanup);

// jsdom lays nothing out, so it has no scrolling to do.
beforeAll(() => {
  Element.prototype.scrollIntoView = () => undefined;
});

const layerHead = '2'.repeat(40);
const tip = '3'.repeat(40);

const exchange: Exchange = {
  id: 1, sha: layerHead, question: 'Where is it used?', selection: null, answer: 'In use.ts, which #23 adds.',
  excerpts: [
    { sha: layerHead, path: 'src/lib.ts', startLine: 0, endLine: 3 },
    { sha: tip, path: 'src/use.ts', startLine: 1, endLine: 2 },
  ],
  withheld: [], waits: [], state: 'done',
};

function panel(props: { paused?: string; commitName?: (sha: string) => string | null }) {
  const conversation: Conversation = { exchanges: [exchange], busy: false, ask: () => undefined, stop: () => undefined };
  return render(
    <AssistantPanel owner="example" repo="alpha" sha={layerHead} pull={22} conversation={conversation} selection={null}
      onClearSelection={() => undefined} onClose={() => undefined} {...props} />,
  );
}

describe('the assistant panel in a stack', () => {
  it('names each excerpt’s layer and commit, and links it there', () => {
    const { container } = panel({ commitName: (sha) => (sha === tip ? 'the stack tip, #23' : sha === layerHead ? '#22' : null) });
    const rows = [...container.querySelectorAll('.excerpts li')].map((li) => li.textContent);
    expect(rows[0]).toContain('src/lib.ts (at #22 2222222)');
    expect(rows[1]).toContain('src/use.ts (at the stack tip, #23 3333333)');
    expect(container.querySelector(`a[href*="/blob/${tip}/src/use.ts"]`)).not.toBeNull();
  });

  it('says questions are paused, and will not send one', () => {
    const { getByTestId, getByRole } = panel({ paused: 'This stack changed on GitHub. Questions are paused until you reload the stack.' });
    expect(getByTestId('questions-paused').textContent).toContain('Questions are paused');
    expect(getByRole('button', { name: 'Ask' }).hasAttribute('disabled')).toBe(true);
  });

  it('outside a stack, shows excerpts as before', () => {
    const { container } = panel({});
    expect(container.querySelector('.excerpt-commit')).toBeNull();
  });
});
