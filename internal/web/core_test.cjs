// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires

const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const path = require('node:path');
const { test } = require('node:test');
const vm = require('node:vm');

const source = readFileSync(path.join(__dirname, 'static', 'js', 'core.js'), 'utf8');

function setup(prompts, confirmations) {
    const calls = [];
    const alerts = [];
    const context = vm.createContext({
        location: { pathname: '/admin' },
        Alpine: { store: () => ({ t: key => key, err: data => data.error }) },
        prompt: () => {
            assert.ok(prompts.length, 'unexpected prompt');
            return prompts.shift();
        },
        confirm: () => {
            assert.ok(confirmations.length, 'unexpected confirmation');
            return confirmations.shift();
        },
        alert: text => alerts.push(text),
        console,
        fetch: async (url, opts) => {
            calls.push({ url, body: JSON.parse(opts.body) });
            return { ok: true, status: 200, json: async () => ({ deleted: 2 }) };
        },
    });
    vm.runInContext(source, context);
    return { context, calls, alerts };
}

for (const type of ['mute', 'cmute']) {
    for (const duration of [60, 0]) {
        test(`${type} for ${duration} minutes can keep existing messages`, async () => {
            const prompts = [String(duration)];
            const confirmations = [true, false];
            const { context, calls, alerts } = setup(prompts, confirmations);

            assert.equal(await context.modAction({ user_id: 7, chat_id: -100, message_id: 55 }, type), true);

            assert.deepEqual(calls, [{
                url: '/admin/api/moderation/mute',
                body: { user_id: 7, chat_id: -100, message_id: 55, duration, cruel: type === 'cmute' },
            }]);
            assert.deepEqual(alerts, []);
            assert.deepEqual(prompts, []);
            assert.deepEqual(confirmations, []);
        });
    }

    test(`${type} deletes past messages only after opting in and choosing a period`, async () => {
        const { context, calls, alerts } = setup(['60', '1d'], [true, true]);

        assert.equal(await context.modAction({ user_id: 7, chat_id: -100 }, type), true);

        assert.equal(calls.length, 2);
        assert.equal(calls[0].url, '/admin/api/moderation/mute');
        assert.deepEqual(calls[1], {
            url: '/admin/api/moderation/delete-messages',
            body: { user_id: 7, chat_id: -100, period: '1d' },
        });
        assert.deepEqual(alerts, ['mod_delmsg_done']);
    });
}

for (const period of [null, '']) {
    test(`cancelling the deletion period (${JSON.stringify(period)}) preserves a successful mute`, async () => {
        const { context, calls, alerts } = setup(['60', period], [true, true]);

        assert.equal(await context.modAction({ user_id: 7, chat_id: -100 }, 'cmute'), true);

        assert.equal(calls.length, 1);
        assert.deepEqual(alerts, []);
    });
}
