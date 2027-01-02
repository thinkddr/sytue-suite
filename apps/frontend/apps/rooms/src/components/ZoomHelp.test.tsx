/* SPDX-License-Identifier: Apache-2.0 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { roomsT } from '../i18n/index.js';
import { ZoomHelp } from './ZoomHelp.js';

const registered = typeof document === 'undefined';
if (registered) GlobalRegistrator.register();
afterAll(async () => {
  if (registered) await GlobalRegistrator.unregister();
});

test('la ayuda de Zoom se despliega en la pestaña que ya tiene abierto Rooms', () => {
  const root = document.createElement('div');
  const t = roomsT('es');
  render(<ZoomHelp t={t} />, root);
  const guide = root.querySelector('details')!;
  expect(guide.open).toBe(false);
  expect(guide.querySelector('summary')?.textContent).toBe(t('external.zoom.help'));
  guide.open = true;
  const items = guide.querySelectorAll('li');
  expect(items).toHaveLength(5);
  expect(items[1]?.textContent).toContain(t('external.allChannels'));
  expect(items[4]?.textContent).toContain(t('integrations.bridgeDisconnect'));
  expect(guide.querySelector('[target="_blank"]')).toBeNull();
  expect(Array.from(guide.querySelectorAll('a'), (a) => a.getAttribute('href'))).toEqual([
    'mailto:soporte@sytue.eu',
  ]);
  render(null, root);
});
