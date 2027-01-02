/* SPDX-License-Identifier: Apache-2.0 */
import { RE_SLUG_ORG, rutaConOrg } from '@sytue/config';
import { useEffect, useRef } from 'preact/hooks';
import { registerLogoutCleanup } from '@sytue/auth/client';
import { EXTERNAL_CHAT_PROVIDERS, type ExternalChatProvider, HttpError } from '@sytue/api-clients';
import { externalConversations as api } from '../client/externalConversations.js';

export function externalAlertService(
  value: unknown,
  tenant?: string,
): ExternalChatProvider | undefined {
  if (
    !value ||
    typeof value !== 'object' ||
    !('type' in value) ||
    value.type !== 'rooms:open-external' ||
    ('org' in value && (!tenant || value.org !== tenant)) ||
    !('service' in value)
  )
    return;
  const service = value.service;
  if (typeof service === 'string' && Object.hasOwn(EXTERNAL_CHAT_PROVIDERS, service))
    return service as ExternalChatProvider;
}

// A tap on an external alert is a navigation request, never permission to
// connect an account or overwrite an active conversation.
export function useExternalNotificationClick(
  tenant: string,
  open: (service: ExternalChatProvider) => void,
) {
  const action = useRef(open);
  action.current = open;
  useEffect(() => {
    const worker = navigator.serviceWorker;
    if (!worker) return;
    const receive = (event: MessageEvent) => {
      if (
        !worker.controller ||
        event.source !== worker.controller ||
        event.origin !== window.location.origin
      )
        return;
      const service = externalAlertService(event.data, tenant);
      if (service) action.current(service);
    };
    worker.addEventListener('message', receive);
    return () => worker.removeEventListener('message', receive);
  }, [tenant]);
}

export function externalAlertTarget(service: ExternalChatProvider, tenant: string, base: string) {
  const org = RE_SLUG_ORG.test(tenant) ? tenant : '';
  return {
    tag: 'rooms-external-' + service + (org ? '-' + org : ''),
    url: rutaConOrg(base, org, '/?connect-external=1&service=' + service),
  };
}

export async function showExternalAlert(
  tenant: string,
  service: ExternalChatProvider,
  title: string,
  current: () => boolean,
  open: () => void,
): Promise<boolean> {
  if (typeof Notification === 'undefined' || Notification.permission !== 'granted') return false;
  const { tag, url } = externalAlertTarget(service, tenant, import.meta.env.BASE_URL);
  try {
    const worker = navigator.serviceWorker;
    const registration = worker?.controller && (await worker.getRegistration());
    if (registration?.active && current()) {
      // The server push and the reader replace the same notification, including
      // on mobile browsers that do not support the Notification constructor.
      await registration.showNotification(title, { tag, data: { url } });
      return true;
    }
  } catch {
    // Desktop browsers may still support page notifications.
  }
  if (!current()) return false;
  try {
    const alert = new Notification(title, { tag });
    alert.onclick = () => {
      alert.close();
      window.focus();
      open();
    };
    return true;
  } catch {
    return false;
  }
}

type Snapshot = Awaited<ReturnType<typeof api.activity>>;
export function updateCounters(counts: Map<string, number>, snapshot: Snapshot) {
  let increased = false;
  for (const [id, n] of Object.entries(snapshot.unread ?? {})) {
    const prior = counts.get(id);
    if (prior !== undefined && n > prior) increased = true;
    counts.set(id, n);
  }
  return increased || snapshot.incoming;
}

// No message bodies or names in the background. Reset the baseline on every
// foreground transition and account change. Keep watching other accounts while the wizard is open.
export function useExternalAlerts(
  user: string,
  tenant: string,
  enabled: boolean,
  notify: (service: ExternalChatProvider) => void,
  quiet: () => boolean,
) {
  const callbacks = useRef({ notify, quiet });
  callbacks.current = { notify, quiet };
  useEffect(() => {
    if (!enabled || !user || typeof document === 'undefined') return;
    let active: AbortController | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const background = () => document.visibilityState === 'hidden' || !document.hasFocus();
    function stop() {
      active?.abort();
      active = undefined;
      clearTimeout(timer);
    }
    async function watch(signal: AbortSignal) {
      const state = new Map<string, { at: number; offset: number; counts: Map<string, number> }>();
      async function tick() {
        let delay = 30000;
        try {
          if (signal.aborted) return;
          if (callbacks.current.quiet()) {
            state.clear();
            return;
          }
          const data = await api.accounts(signal);
          const valid = new Set<string>();
          for (const a of data.items) {
            if (signal.aborted) return;
            if (
              !a.connected ||
              data.providers.some((p) => p.provider === a.provider && p.disabled_by_org)
            )
              continue;
            const key = JSON.stringify([a.instance_id, a.account_id]);
            valid.add(key);
            const prev = state.get(key) ?? { at: 0, offset: 0, counts: new Map<string, number>() };
            try {
              const result = await api.activity(a.instance_id, prev.at, prev.offset, signal);
              if (signal.aborted) return;
              if (result.at - prev.at > 300000) prev.counts.clear();
              const changed = updateCounters(prev.counts, result);
              if (prev.at && changed && background()) callbacks.current.notify(a.provider);
              state.set(key, { at: result.at, offset: result.offset ?? 0, counts: prev.counts });
            } catch (error) {
              delay = Math.max(delay, 60000, error instanceof HttpError ? error.retryAfterMs : 0);
            }
          }
          for (const key of state.keys()) if (!valid.has(key)) state.delete(key);
          if (!valid.size) delay = 300000;
        } catch (error) {
          delay = Math.max(60000, error instanceof HttpError ? error.retryAfterMs : 0);
        } finally {
          if (!signal.aborted) timer = setTimeout(() => void tick(), delay);
        }
      }
      await tick();
    }
    function change() {
      if (!background()) {
        stop();
        return;
      }
      if (active) return;
      active = new AbortController();
      void watch(active.signal);
    }
    const unregister = registerLogoutCleanup(() => {
      stop();
      return Promise.resolve();
    });
    document.addEventListener('visibilitychange', change);
    window.addEventListener('blur', change);
    window.addEventListener('focus', change);
    change();
    return () => {
      stop();
      unregister();
      document.removeEventListener('visibilitychange', change);
      window.removeEventListener('blur', change);
      window.removeEventListener('focus', change);
    };
  }, [user, tenant, enabled]);
}
