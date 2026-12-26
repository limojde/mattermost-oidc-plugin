import {test} from 'node:test';
import assert from 'node:assert/strict';

import {connectQuery, inviteIdOf} from '../src/invite.js';

test('the invite ID is only read on the signup page', () => {
    assert.equal(inviteIdOf({pathname: '/signup_user_complete/', search: '?id=abc&sbr=fa'}), 'abc');
    assert.equal(inviteIdOf({pathname: '/signup_user_complete/', search: ''}), '');
    assert.equal(inviteIdOf({pathname: '/login', search: '?id=abc'}), '');
});

test('connect carries the invite ID only when there is one', () => {
    assert.equal(connectQuery({returnTo: '/a b', inviteId: ''}), 'return_to=%2Fa%20b');
    assert.equal(connectQuery({returnTo: '/', inviteId: 'a&b'}), 'return_to=%2F&invite_id=a%26b');
});
