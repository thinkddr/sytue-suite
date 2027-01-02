/* SPDX-License-Identifier: Apache-2.0 */

import type { ExternalChatAccount, ExternalMeetingAccount } from '@sytue/api-clients';

// Keep drafts in the OAuth return lookup, never in the account picker.
export function externalAccountsFor<T extends ExternalChatAccount | ExternalMeetingAccount>(
  items: readonly T[],
  provider: T['provider'],
) {
  return items.filter((a) => a.provider === provider && a.instance_id && !a.pending_consent);
}

// OAuth consent alone says nothing about the account's Chat licence. Keep
// observations in this dialog only, keyed by connection, never by provider.
export function externalAccess(ids: string[], checks: ReadonlyMap<string, boolean>) {
  if (ids.length === 0) return null;
  if (ids.some((id) => checks.get(id) === false)) return 'review';
  return ids.every((id) => checks.get(id) === true) ? 'ready' : 'linked';
}
