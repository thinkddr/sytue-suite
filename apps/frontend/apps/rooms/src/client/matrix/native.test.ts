/* SPDX-License-Identifier: Apache-2.0 */
import { readFileSync } from 'node:fs';
import { expect, test } from 'bun:test';
import { matrixNativeReturn, matrixNativeReturnTargets, opaqueMatrixNative } from './native.js';
const state = 'A'.repeat(43),
  ticket = 'B'.repeat(43);
test('native return contains only one-use opaque ticket and original state on the fixed app route', () => {
  const redirect_url = `sytue-rooms://matrix/callback?state=${state}&ticket=${ticket}`;
  expect(matrixNativeReturn({ ticket, redirect_url }, state)).toBe(redirect_url);
  for (const url of [
    redirect_url.replace('sytue-rooms:', 'https:'),
    redirect_url.replace('matrix/callback', 'evil/callback'),
    redirect_url + '&loginToken=private',
    redirect_url + '&state=' + state,
    redirect_url + '#secret',
    redirect_url.replace(state, 'C'.repeat(43)),
  ])
    expect(() => matrixNativeReturn({ ticket, redirect_url: url }, state)).toThrow();
  expect(opaqueMatrixNative('token')).toBe(false);
});

test('native storage return follows the product fixed before authorization', () => {
  for (const [product, native] of [
    ['hub', 'one'],
    ['mail', 'mail'],
    ['drive', 'drive'],
    ['docs', 'docs'],
    ['sheets', 'sheets'],
    ['slides', 'slides'],
    ['pdf', 'pdf'],
    ['calendar', 'calendar'],
    ['contacts', 'contacts'],
    ['notes', 'notes'],
    ['photos', 'photos'],
    ['rooms', 'rooms'],
    ['cast', 'cast'],
    ['erp', 'erp'],
    ['bases', 'bases'],
  ]) {
    const redirect_url = `sytue-${native}://matrix/callback?state=${state}&ticket=${ticket}`;
    expect(matrixNativeReturn({ product, ticket, redirect_url }, state)).toBe(redirect_url);
    expect(() =>
      matrixNativeReturn({ product: 'unregistered', ticket, redirect_url }, state),
    ).toThrow();
    expect(() =>
      matrixNativeReturn(
        { product: native === 'drive' ? 'mail' : 'drive', ticket, redirect_url },
        state,
      ),
    ).toThrow();
  }
});

test('Drive data consent returns to its fixed native consumer', () => {
  const redirect_url = `sytue-pdf://matrix/callback?state=${state}&ticket=${ticket}`;
  const response = { product: 'drive', native_consumer: 'pdf', ticket, redirect_url };
  expect(matrixNativeReturn(response, state)).toBe(redirect_url);
  for (const changed of [
    { ...response, native_consumer: 'docs' },
    { ...response, native_consumer: 'drive' },
    { ...response, native_consumer: 'unregistered' },
    { ...response, native_consumer: 123 },
    { ...response, product: 'mail' },
    { ...response, redirect_url: redirect_url.replace('sytue-pdf:', 'sytue-drive:') },
  ])
    expect(() => matrixNativeReturn(changed, state)).toThrow();
});

test('Android native Matrix callback auto-redirects via intent:// while keeping custom scheme for manual link', () => {
  const android =
    'Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Mobile Safari/537.36';
  const iphone =
    'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1';
  const redirect_url = `sytue-rooms://matrix/callback?state=${state}&ticket=${ticket}`;

  expect(matrixNativeReturnTargets(redirect_url, android)).toEqual({
    auto: `intent://matrix/callback?state=${state}&ticket=${ticket}#Intent;scheme=sytue-rooms;end`,
    manual: redirect_url,
  });
  expect(matrixNativeReturnTargets(redirect_url, iphone)).toEqual({
    auto: redirect_url,
    manual: redirect_url,
  });
  expect(matrixNativeReturnTargets('https://rooms.sytue.eu/rooms/', android)).toEqual({
    auto: 'https://rooms.sytue.eu/rooms/',
    manual: 'https://rooms.sytue.eu/rooms/',
  });

  const page = readFileSync(
    new URL('../../pages/matrix/native/callback.astro', import.meta.url),
    'utf8',
  );
  expect(page).toContain('matrixNativeReturnTargets(');
  expect(page).toContain('link.href = target.manual');
  expect(page).toContain('window.location.replace(target.auto)');
  expect(page).toContain("t('meet.inApp.open')");
});
