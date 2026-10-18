/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import test from 'node:test';
import vm from 'node:vm';

function loadPollHelpers() {
    const raw = readFileSync(new URL('../js/messages.ts', import.meta.url), 'utf8');
    const stripped = stripTypeScriptTypes(raw)
        .replace(/^import[\s\S]*?;\r?\n/gm, '')
        .replace(/^export\s+/gm, '');
    const source = stripped.slice(0, stripped.indexOf('const actionHandlers ='));

    const ctx = vm.createContext({
        window: {},
        document: {},
        Math,
        Number,
        Date,
        Map,
    });
    vm.runInContext(source, ctx);
    return ctx;
}

test('unread message polling steps through AFK backoff stages when unread count is 0 or unchanged', () => {
    const ctx = loadPollHelpers();
    const state = ctx.createUnreadPollState(1000);
    assert.equal(state.stage, 0);
    assert.equal(ctx.getUnreadPollIntervalMs(state.stage), 60_000);

    // Initial poll observes 0 -> streak = 1, still stage 0.
    ctx.advanceUnreadPollState(state, 0, true, 61_000);
    assert.equal(state.stage, 0);

    // Second consecutive unchanged 0 poll -> advances to stage 1 (120s).
    ctx.advanceUnreadPollState(state, 0, true, 121_000);
    assert.equal(state.stage, 1);
    assert.equal(ctx.getUnreadPollIntervalMs(state.stage), 120_000);

    // Further unchanged polls advance through stages 2 -> 3 -> 4 and clamp at max stage.
    ctx.advanceUnreadPollState(state, 0, true, 241_000);
    assert.equal(state.stage, 2);
    ctx.advanceUnreadPollState(state, 0, true, 541_000);
    assert.equal(state.stage, 3);
    ctx.advanceUnreadPollState(state, 0, true, 1_141_000);
    assert.equal(state.stage, 4);
    ctx.advanceUnreadPollState(state, 0, true, 2_341_000);
    assert.equal(state.stage, 4);

    // A change in unread count immediately resets AFK stage back to 0.
    const res = ctx.advanceUnreadPollState(state, 3, true, 2_400_000);
    assert.equal(res.changed, true);
    assert.equal(state.stage, 0);
    assert.equal(ctx.getUnreadPollIntervalMs(state.stage), 60_000);

    // Non-zero unchanged count also enters AFK stages gradually.
    ctx.advanceUnreadPollState(state, 3, true, 2_460_000);
    assert.equal(state.stage, 0);
    ctx.advanceUnreadPollState(state, 3, true, 2_520_000);
    assert.equal(state.stage, 1);
});

test('page navigation recovers one AFK polling stage and never drops below 0', () => {
    const ctx = loadPollHelpers();
    const state = ctx.createUnreadPollState(0);
    state.stage = 3;

    let step = ctx.recoverUnreadPollStageOnNavigation(state);
    assert.deepEqual({prevStage: step.prevStage, nextStage: step.nextStage}, {prevStage: 3, nextStage: 2});

    step = ctx.recoverUnreadPollStageOnNavigation(state);
    assert.deepEqual({prevStage: step.prevStage, nextStage: step.nextStage}, {prevStage: 2, nextStage: 1});

    step = ctx.recoverUnreadPollStageOnNavigation(state);
    assert.deepEqual({prevStage: step.prevStage, nextStage: step.nextStage}, {prevStage: 1, nextStage: 0});

    // Repeated navigations at stage 0 must clamp to 0 and never produce a negative stage.
    for (let i = 0; i < 5; i++) {
        step = ctx.recoverUnreadPollStageOnNavigation(state);
        assert.equal(state.stage, 0);
        assert.equal(step.nextStage, 0);
        assert.ok(ctx.getUnreadPollIntervalMs(state.stage) === 60_000);
    }

    const src = readFileSync(new URL('../js/messages.ts', import.meta.url), 'utf8');
    assert.match(src, /addEventListener\('appNavigation',\s*handlePageNavigation\)/);
    assert.match(src, /addEventListener\('popstate',\s*handlePageNavigation\)/);
    assert.doesNotMatch(src, /window\.setInterval\(refreshMessageUnreadCount/);
});
