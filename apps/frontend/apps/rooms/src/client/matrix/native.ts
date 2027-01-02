/* SPDX-License-Identifier: Apache-2.0 */
import { withBase } from '@sytue/ui';
import { productColor } from '@sytue/config';
import { MatrixSecurityError } from './types.js';
export function opaqueMatrixNative(value: unknown): value is string {
  return typeof value === 'string' && /^[A-Za-z0-9_-]{43}$/.test(value);
}
function nativeCatalogApp(product: string): string {
  const native = product === 'hub' ? 'one' : product;
  if (!Object.hasOwn(productColor, native)) throw new MatrixSecurityError('identity');
  return native;
}
export function matrixNativeReturn(input: unknown, state: string): string {
  if (!input || typeof input !== 'object') throw new MatrixSecurityError('identity');
  const result = input as {
    ticket?: unknown;
    redirect_url?: unknown;
    product?: unknown;
    native_consumer?: unknown;
  };
  if (!opaqueMatrixNative(result.ticket) || typeof result.redirect_url !== 'string')
    throw new MatrixSecurityError('identity');
  const url = new URL(result.redirect_url);
  // The server fixes the product in the actor/tenant/PKCE grant. Reuse the
  // suite catalog to narrow the custom scheme; never accept a return_to URL.
  const product = result.product ?? 'rooms';
  if (typeof product !== 'string') throw new MatrixSecurityError('identity');
  nativeCatalogApp(product);
  const consumer = result.native_consumer === undefined ? '' : result.native_consumer;
  if (
    typeof consumer !== 'string' ||
    (consumer !== '' && (product !== 'drive' || consumer === product))
  )
    throw new MatrixSecurityError('identity');
  const native = nativeCatalogApp(consumer || product);
  if (
    url.protocol !== `sytue-${native}:` ||
    url.host !== 'matrix' ||
    url.pathname !== '/callback' ||
    url.username ||
    url.password ||
    url.hash ||
    url.searchParams.get('state') !== state ||
    url.searchParams.get('ticket') !== result.ticket ||
    [...url.searchParams.keys()].sort().join(',') !== 'state,ticket'
  )
    throw new MatrixSecurityError('identity');
  return url.href;
}
/**
 * Targets for returning from the browser to a native app after completing the
 * async accept POST. On Android, Chrome blocks automatic `location.replace` to
 * custom schemes (`sytue-rooms://…`) without a recent user gesture, so `auto`
 * uses the `intent://…#Intent;scheme=…;end` form (matching Sytue ID's relay),
 * while `manual` keeps the custom-scheme URL for the explicit fallback link.
 */
export function matrixNativeReturnTargets(
  destination: string,
  userAgent = '',
): { auto: string; manual: string } {
  const match = /^([a-z][a-z0-9+.-]*):\/\/([^#]*)$/i.exec(destination);
  const scheme = match?.[1];
  const rest = match?.[2];
  if (!scheme || rest === undefined || /^https?$/i.test(scheme) || !/\bAndroid\b/.test(userAgent)) {
    return { auto: destination, manual: destination };
  }
  return {
    auto: `intent://${rest}#Intent;scheme=${scheme};end`,
    manual: destination,
  };
}
/** Browser session is established before Synapse issues this one-use token. */
export async function completeMatrixNative(): Promise<string> {
  const url = new URL(window.location.href);
  let loginToken = url.searchParams.get('loginToken') ?? '';
  const state = url.searchParams.get('state');
  window.history.replaceState(null, '', window.location.pathname);
  if (
    !opaqueMatrixNative(state) ||
    url.searchParams.getAll('state').length !== 1 ||
    url.searchParams.getAll('loginToken').length !== 1 ||
    loginToken.length < 16 ||
    loginToken.length > 8192 ||
    /[\r\n\0]/.test(loginToken)
  )
    throw new MatrixSecurityError('login');
  const response = await fetch(
    withBase(import.meta.env.BASE_URL ?? '/rooms', '/api/matrix/native/accept'),
    {
      method: 'POST',
      credentials: 'include',
      cache: 'no-store',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ state, login_token: loginToken }),
    },
  );
  loginToken = '';
  if (!response.ok) throw new MatrixSecurityError('identity');
  return matrixNativeReturn(await response.json(), state);
}
