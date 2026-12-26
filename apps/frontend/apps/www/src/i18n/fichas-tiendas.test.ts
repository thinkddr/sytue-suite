/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las fichas de Google Play y de la App Store (`apps/fyne/play/<app>/<idioma>/*.txt` y
 * `apps/fyne/appstore/<app>/<locale>/*.txt`) salen de los textos de producto de este
 * catálogo con `apps/fyne/play/generar.ts`, para que las tiendas digan lo mismo que la web.
 * Cambiar un texto aquí sin regenerarlas deja publicado lo de antes, y nada lo notaba:
 * al unificar el trato, las fichas siguieron tuteando en alemán, estonio, húngaro y
 * rumano («Verschiebe eine Notiz…», «Partajezi cu organizația ta…») con la web ya de
 * usted.
 *
 * VISTO EN ROJO (2026-12-14): con las fichas de 47e683432 y el catálogo de www ya
 * corregido, el generador en `--comprobar` dice que 18 ficheros no son lo que generaría
 * (las descripciones de Notes, Mail, Contacts, Calendar, Docus y el Hub en alemán, y las de
 * Bases en estonio, húngaro y rumano, en las dos tiendas) y sale con 1.
 */
import { expect, test } from 'bun:test';
import { spawnSync } from 'node:child_process';
import { join } from 'node:path';

const RAIZ = join(import.meta.dir, '..', '..', '..', '..', '..', '..');

test('las fichas de las tiendas son las que salen del catálogo de www', () => {
  const r = spawnSync(process.execPath, [join(RAIZ, 'apps/fyne/play/generar.ts'), '--comprobar'], {
    cwd: RAIZ,
    encoding: 'utf8',
  });
  expect(r.stderr).toBe('');
  expect(r.status).toBe(0);
});
