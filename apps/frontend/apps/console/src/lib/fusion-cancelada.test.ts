/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una fusión cancelada con `id cancel-merge` (Sytue ID, migración 0136) en la
 * lista de fusiones. Sytue ID conserva en `error` el texto de la parada, que pide
 * reanudarla; pero una cancelada ya no se reanuda (el botón solo sale con `failed`
 * y la API contesta 409). Lo que se vigila es que diga que se canceló, por qué y
 * cuándo, en el idioma de quien mira, y no mande a reanudar.
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { motivoDeFusion } from './fusion.js';

const { useT: traductor } = await import('../i18n/index.js');

const guardado =
  'merge preflight: choque en hub\nla fusión ya ha movido datos y queda detenida con la admisión cerrada: hay que reanudarla';
const cancelada = {
  status: 'aborted' as const,
  error: guardado,
  cancel_reason: 'las dos empresas al final no se juntan',
  cancelled_at: '2026-12-14T09:30:00Z',
};

// Cómo se dice «reanudar» en cada idioma, y la etiqueta que tenía `aborted`.
const IDIOMAS = [
  { idioma: 'es', reanudar: 'reanud', antes: 'Detenida' },
  { idioma: 'en', reanudar: 'resume', antes: 'Stopped' },
  { idioma: 'de', reanudar: 'fortsetz', antes: '' },
  { idioma: 'fr', reanudar: 'repren', antes: 'Interrompue' },
  { idioma: 'it', reanudar: 'riprend', antes: 'Interrotta' },
] as const;

// VISTO EN ROJO (2026-12-14): con la lista enseñando `motivoDeFusionParada` en
// toda fusión con `error`, la cancelada decía «…queda detenida con la admisión
// cerrada: hay que reanudarla» sin motivo ni fecha; y la etiqueta de `aborted`
// era «Detenida», «Stopped», «Interrompue» o «Interrotta».
test('una fusión cancelada dice que se canceló, por qué y cuándo, y no manda a reanudarla', () => {
  for (const { idioma, reanudar, antes } of IDIOMAS) {
    const t = traductor(idioma);
    const texto = motivoDeFusion(cancelada, t, idioma);
    expect(texto).toContain(cancelada.cancel_reason);
    expect(texto).toContain(new Date(cancelada.cancelled_at).toLocaleString(idioma));
    expect(texto.toLowerCase()).not.toContain(reanudar);
    expect(texto).not.toContain(guardado);
    const etiqueta = t('platform.merge.state.aborted');
    if (antes) expect(etiqueta).not.toBe(antes);
    expect(etiqueta.toLowerCase()).not.toContain(reanudar);
  }
  expect(traductor('es')('platform.merge.state.aborted')).toBe('Cancelada');
});

// Sin motivo ni fecha (un Sytue ID anterior a la 0136 no los manda), se dice que
// se canceló igual, sin inventarse ninguno. Y lo que no está cancelado sigue
// diciendo lo de siempre.
test('sin motivo ni fecha también dice que se canceló, y lo demás no cambia', () => {
  const t = traductor('es');
  const sinDatos = motivoDeFusion({ status: 'aborted', error: guardado }, t, 'es');
  expect(sinDatos).toBe(t('platform.merge.cancelledNoReason'));
  expect(sinDatos).not.toContain('reanud');
  expect(motivoDeFusion({ status: 'failed', error: guardado }, t, 'es')).toBe(guardado);
});
