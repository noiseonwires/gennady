// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires

const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const path = require('node:path');
const { test } = require('node:test');
const vm = require('node:vm');

const source = readFileSync(path.join(__dirname, 'static', 'js', 'page-messages.js'), 'utf8');

function setup(apiJSON) {
    const routes = [];
    const context = vm.createContext({
        Alpine: { store: () => ({ setRoute: params => routes.push({ ...params }) }) },
        queueMicrotask,
        apiJSON,
    });
    vm.runInContext(source, context);
    return { page: context.messagesPage(), routes };
}

test('message search restores from the route and combines with chat and author filters', async () => {
    const requests = [];
    const { page, routes } = setup(async url => {
        requests.push(url);
        return { messages: [], total: 0 };
    });
    const text = ' Привет & +% ';
    page.syncRoute({ chat: '-100', user: 'alice', text, offset: '50' });
    await Promise.resolve();

    assert.equal(page.textFilter, text);
    assert.equal(page.offset, 50);
    assert.deepEqual(requests, ['/api/messages?limit=50&offset=50&chat_id=-100&user=alice&text=' + encodeURIComponent(text)]);

    page.goToPage(3);
    page.textFilter = 'other';
    page.applyFilters();
    page.clearFilters();
    assert.deepEqual(routes, [
        { offset: 100, chat: '-100', user: 'alice', text },
        { chat: '-100', user: 'alice', text: 'other' },
        {},
    ]);
    assert.equal(page.textFilter, '');
    page.textFilter = 'text alone';
    page.clearFilters();
    assert.deepEqual(routes.at(-1), {});
    assert.equal(page.textFilter, '');
});

test('a slower previous search cannot overwrite the latest results', async () => {
    const pending = [];
    const { page } = setup(() => new Promise(resolve => pending.push(resolve)));
    page.textFilter = 'old';
    const older = page.fetch();
    page.textFilter = 'new';
    const newer = page.fetch();

    pending[1]({ messages: [{ message_id: 2 }], total: 1 });
    await newer;
    pending[0]({ messages: [{ message_id: 1 }], total: 8 });
    await older;

    assert.deepEqual(page.messages, [{ message_id: 2 }]);
    assert.equal(page.total, 1);
    assert.equal(page.loading, false);
});
