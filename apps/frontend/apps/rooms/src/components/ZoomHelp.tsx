/* SPDX-License-Identifier: Apache-2.0 */
import type { T } from '../i18n/index.js';

const provider = { provider: 'Zoom' };
export function zoomGuideSteps(t: T) {
  return [
    [
      t('appConnection.authorize'),
      t('external.zoom.start'),
      t('appConnection.authorizeBody', provider),
    ],
    [
      t('appConnection.channels'),
      [
        t('external.allChannels'),
        t('action.edit'),
        t('appConnection.channels'),
        t('action.save'),
      ].join(' › '),
    ],
    [t('external.open'), t('external.zoom.use'), t('external.protection', provider)],
    [t('external.meet.title'), t('external.zoom.body')],
    [
      t('integrations.bridgeDisconnect'),
      [
        t('external.title'),
        t('sidebar.directMessages'),
        'Zoom',
        t('integrations.bridgeDisconnect'),
      ].join(' › '),
      t('external.disconnectBody', provider),
    ],
  ] as const;
}

/** Keep the wizard and its current account in the tab that owns the Matrix device. */
export function ZoomHelp({ t }: { t: T }) {
  return (
    <details class="group px-1 text-sm">
      <summary class="text-primary-text min-h-11 cursor-pointer py-3 font-medium hover:underline">
        {t('external.zoom.help')}
      </summary>
      <div class="border-border mb-3 rounded-xl border p-4">
        <ol class="ms-4 list-decimal space-y-3">
          {zoomGuideSteps(t).map(([title, body, note]) => (
            <li key={title}>
              <strong class="text-text font-semibold">{title}</strong>
              <p class="mt-1 leading-relaxed">{body}</p>
              {note && <p class="text-text-muted mt-1 leading-relaxed">{note}</p>}
            </li>
          ))}
        </ol>
        <div class="border-border mt-4 space-y-2 border-t pt-4">
          <strong class="font-semibold">{t('external.zoom.assistance')}</strong>
          <p>{t('external.chatUnavailable', provider)}</p>
          <p class="text-text-muted">{t('external.zoom.support')}</p>
          <a
            href="mailto:soporte@sytue.eu"
            class="text-primary-text inline-flex min-h-11 items-center font-medium hover:underline"
          >
            soporte@sytue.eu
          </a>
        </div>
      </div>
    </details>
  );
}
