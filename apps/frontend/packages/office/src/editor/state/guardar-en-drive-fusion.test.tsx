/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Guardar en Drive» con el Drive en la bóveda, durante una fusión de la organización:
 * la bóveda no admite escrituras hasta que acaba. No es un fallo del documento (sigue
 * guardado en el servicio): se dice con el texto común de la puerta, en tono de aviso,
 * no con «No se pudo guardar en Drive». Aquí se monta `useDocument` de verdad, con el
 * servicio simulado por `fetch` y el guardado en la bóveda rechazado por la valla.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, mock, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { ToastProvider } from '@sytue/ui';
import { PqVaultError } from '@sytue/offline/vault';
import { catalogs } from '@sytue/i18n';
import { EditorI18nCtx } from '../context';
import { docsT } from '../../i18n';
import type { UseDocumentResult } from './useDocument';

if (typeof document === 'undefined') GlobalRegistrator.register();

/**
 * El guardado en la bóveda, rechazado por la valla solo mientras corre esta prueba. El
 * mock de un módulo vale para todo el proceso de `bun test`: fuera de ella delega en el
 * de verdad, que es lo que prueba driveCifrado.test.ts.
 */
const real = await import('./driveCifrado');
// La función de verdad se guarda ANTES de simular el módulo: `mock.module` cambia también
// lo ya importado, y `real.guardarDocumentoEnBoveda` pasaría a ser la simulada.
const guardarDeVerdad = real.guardarDocumentoEnBoveda;
let enFusion = false;
// El error con que choca el guardado en la fusión (por defecto, el de la valla).
let errorDeFusion: () => unknown = () => new PqVaultError('merging');
// Lo que recibió cada guardado en la bóveda.
const llamadas: Parameters<typeof guardarDeVerdad>[0][] = [];
// Lo que la reanudación de abrir el Drive deja en su diario, si la prueba lo pide.
let diarioSimulado:
  Parameters<NonNullable<Parameters<typeof guardarDeVerdad>[0]['alDiario']>>[0] | null = null;
mock.module('./driveCifrado', () => ({
  ...real,
  guardarDocumentoEnBoveda: (...args: Parameters<typeof guardarDeVerdad>) => {
    llamadas.push(args[0]);
    if (diarioSimulado) args[0].alDiario?.(diarioSimulado);
    return enFusion ? Promise.reject(errorDeFusion()) : guardarDeVerdad(...args);
  },
}));
const { useDocument } = await import('./useDocument');

const FUSION = catalogs.es['vault.releaseMerging'] as string;
const fetchOriginal = globalThis.fetch;
afterEach(() => {
  render(null, document.body);
  globalThis.fetch = fetchOriginal;
  enFusion = false;
  diarioSimulado = null;
  errorDeFusion = () => new PqVaultError('merging');
  llamadas.length = 0;
});

async function hasta(cond: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (cond()) return;
    await new Promise((r) => setTimeout(r, 5));
  }
  throw new Error(`no ha pasado: ${que}`);
}

const avisos = (): { tono: string; texto: string }[] =>
  [...document.querySelectorAll<HTMLElement>('[data-toast]')].map((a) => ({
    tono: a.dataset.toast ?? '',
    texto: a.textContent ?? '',
  }));

/** Abre el documento «Acta», anclado en la bóveda, con `useDocument` de verdad. */
async function abrirActa(): Promise<UseDocumentResult> {
  globalThis.fetch = ((input: RequestInfo | URL): Promise<Response> => {
    const url = String(input);
    if (url.startsWith('/api/documents?'))
      return Promise.resolve(
        Response.json({
          document: {
            id: 'd1',
            kind: 'document',
            title: 'Acta',
            source_ref: 'vault:0b6f3f1e-5d1c-4c8a-9a51-2f7f3a0e8c11',
          },
          role: 'owner',
        }),
      );
    if (url.startsWith('/api/state?'))
      return Promise.resolve(
        Response.json({ seq: 1, state: { lamport: 1, registers: {}, elements: null } }),
      );
    if (url.startsWith('/api/collab?')) return Promise.resolve(new Response('', { status: 404 }));
    return Promise.resolve(Response.json({}));
  }) as typeof fetch;

  const sonda: { actual: UseDocumentResult | null } = { actual: null };
  function Sonda(): null {
    const resultado = useDocument('d1', 'u1');
    useLayoutEffect(() => {
      sonda.actual = resultado;
    });
    return null;
  }
  render(
    <EditorI18nCtx.Provider value={docsT('es')}>
      <ToastProvider>
        <Sonda />
      </ToastProvider>
    </EditorI18nCtx.Provider>,
    document.body,
  );
  await hasta(() => sonda.actual?.status === 'ready', 'el documento se abre');
  return sonda.actual!;
}

// VISTO EN ROJO (2026-12-14), con la rama `'fusion'` de `guardarCifrado` quitada: el
// aviso `warning` «Tu Drive está cifrado de extremo a extremo / No se ha podido guardar
// en él desde aquí. Descarga el documento y súbelo desde Sytue Drive.», falso: basta
// con esperar a que acabe la fusión.
test('guardar en el Drive de la bóveda durante una fusión se dice como la puerta', async () => {
  enFusion = true;
  await (await abrirActa()).saveToDrive();
  await hasta(() => avisos().length > 0, 'un aviso');
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
});

// Abrir el Drive de la bóveda para guardar reanuda su diario en el dispositivo, y lo
// que dejaba sin subir no se decía: la ofimática lo reanudaba en silencio. Ahora va
// después del aviso del guardado, con los textos de la franja de Drive: lo que espera a
// la fusión, sin error, y lo que no terminó, como subida ANTERIOR, cada uno con sus
// nombres.
// VISTO EN ROJO (2026-12-14), sin `alDiario` en `guardarCifrado`: «no ha pasado: los
// avisos del diario»; solo salía el de la fusión.
test('lo que el diario de Drive deja sin subir se dice después del guardado', async () => {
  enFusion = true;
  diarioSimulado = {
    pendientes: [
      { nombre: 'foto.jpg', tamano: 5, fusion: true },
      { nombre: 'informe.pdf', tamano: 9, fusion: false },
    ],
    uploadFailed: true,
  };
  await (await abrirActa()).saveToDrive();
  await hasta(() => avisos().length >= 3, 'los avisos del diario');
  const es = catalogs.es;
  expect(avisos()).toEqual([
    { tono: 'info', texto: expect.stringContaining(FUSION) },
    {
      tono: 'info',
      texto: expect.stringContaining(
        (es['vault.driveUploadsPending'] as string).replace('{names}', 'foto.jpg'),
      ),
    },
    {
      tono: 'warning',
      texto: expect.stringMatching(
        new RegExp(`${es['vault.driveEarlierUploadFailed'] as string}.*informe\\.pdf`),
      ),
    },
  ]);
});

// Lo que no terminó en el diario es una subida ANTERIOR (la reanudación de abrir corre
// antes que el guardado), pero salía en rojo con «No se pudo subir a Drive.», sin nombre
// si la entrada no se deja leer: justo detrás de «Guardado en tu Drive cifrado», se leía
// como que el documento no se había guardado. Y en cada guardado, mientras la entrada
// siguiera en el diario, que es para siempre si no termina nunca.
// VISTO EN ROJO (2026-12-14), con los avisos de antes: el segundo era «danger» con «No se
// pudo subir a Drive.»; y, ya con el texto nuevo, el segundo guardado lo repetía.
test('lo que no terminó en el diario se dice como subida anterior, sin rojo, y una vez', async () => {
  enFusion = true;
  diarioSimulado = { pendientes: [{ nombre: '', fusion: false }], uploadFailed: true };
  const doc = await abrirActa();
  await doc.saveToDrive();
  await hasta(() => avisos().length >= 2, 'el guardado y el diario');
  const es = catalogs.es;
  expect(avisos()).toEqual([
    { tono: 'info', texto: expect.stringContaining(FUSION) },
    {
      tono: 'warning',
      texto: expect.stringContaining(es['vault.driveEarlierUploadFailed'] as string),
    },
  ]);
  // Otro guardado con el diario igual: solo el aviso del guardado.
  for (const b of document.querySelectorAll<HTMLButtonElement>('[data-toast] button')) b.click();
  await hasta(() => avisos().length === 0, 'sin avisos de antes');
  await doc.saveToDrive();
  await hasta(() => avisos().length >= 1, 'el segundo guardado');
  await new Promise((r) => setTimeout(r, 100));
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
  // Y si deja de fallar algo y falla otra cosa, se dice otra vez.
  for (const b of document.querySelectorAll<HTMLButtonElement>('[data-toast] button')) b.click();
  await hasta(() => avisos().length === 0, 'sin avisos de antes');
  diarioSimulado = {
    pendientes: [{ nombre: 'informe.pdf', tamano: 9, fusion: false }],
    uploadFailed: true,
  };
  await doc.saveToDrive();
  await hasta(() => avisos().length >= 2, 'el tercer guardado y el diario');
  expect(avisos()[1]).toEqual({
    tono: 'warning',
    texto: expect.stringContaining('informe.pdf'),
  });
});

// Si el guardado chocó con la fusión pero el documento ya quedó en el diario de Drive del
// dispositivo, pedir «Inténtalo cuando termine» era falso: se sube solo con la próxima
// reanudación, y volver a guardar después sacaba otra versión o, sin ancla, un
// «Acta (2).odt». Se dice que se subirá sin volver a guardar, y el siguiente guardado va
// al mismo fichero (`pendiente`).
// VISTO EN ROJO (2026-12-14), sin la rama `'diario'` en `guardarCifrado`: el aviso era
// «warning» con «Tu Drive está cifrado de extremo a extremo», y el segundo guardado no
// llevaba `pendiente`.
test('un guardado que quedó en el diario se dice que se subirá, y el siguiente va al mismo fichero', async () => {
  enFusion = true;
  const destino = { carpeta: 'carpeta-docs', nombre: 'Acta.odt' };
  errorDeFusion = () => new real.GuardadoEnElDiario(destino, true);
  const doc = await abrirActa();
  await doc.saveToDrive();
  await hasta(() => avisos().length > 0, 'un aviso');
  const docs = docsT('es');
  expect(avisos()).toEqual([
    {
      tono: 'info',
      texto: expect.stringContaining(docs('doc.msg.saveToDriveVaultRetained')),
    },
  ]);
  expect(avisos()[0]!.texto).toContain(
    docs('doc.msg.saveToDriveVaultRetained.detail', { name: 'Acta.odt' }),
  );
  expect(llamadas[0]!.pendiente).toBeUndefined();
  enFusion = false;
  // El siguiente guardado (aquí, contra el de verdad, que falla sin Drive: da igual) lleva
  // el destino de lo que quedó en el diario.
  await doc.saveToDrive();
  await hasta(() => llamadas.length === 2, 'el segundo guardado');
  expect(llamadas[1]!.pendiente).toEqual(destino);
});
