/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Integración diferida de la bóveda de Drive en «Reciente» y `/actividad`:
 * - no se dispara cuando `enDispositivo` no incluye `'drive'`;
 * - cuando lo incluye, carga DESPUÉS del primer pintado, mezcla por fecha respetando
 *   fijados y quitados (`RecientesMios`) y saca `'drive'` del aviso de productos faltantes;
 * - si la bóveda está bloqueada o falla, calla y deja `'drive'` en el aviso;
 * - al desmontar o cambiar de sesión aborta la carga y no filtra datos entre cuentas;
 * - el paquete inicial del portal no importa estáticamente `@sytue/offline`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import type { SearchResult } from '@sytue/api-clients';
import { ToastProvider } from '@sytue/ui';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import type { OpcionesDriveReciente } from '../client/driveReciente.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://one.sytue.test/one/acme/' });
process.env.BASE_URL ??= '/one/';

const { Reciente } = await import('./Reciente.js');
const { ActividadLista } = await import('./ActividadLista.js');
const { guardarRecientes } = await import('../lib/personal.js');

const dueno = { sujeto: 'ana', org: 'acme' };
const fetchOriginal = globalThis.fetch;
let host: HTMLElement;

beforeEach(() => {
  localStorage.clear();
  host = document.createElement('div');
  document.body.append(host);
});

afterEach(async () => {
  await act(async () => render(null, host));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function pintar(v: JSX.Element): Promise<void> {
  await act(async () => render(<ToastProvider>{v}</ToastProvider>, host));
}

async function esperarHasta(condicion: () => boolean, limiteMs = 500): Promise<void> {
  const fin = Date.now() + limiteMs;
  while (Date.now() < fin) {
    if (condicion()) return;
    await act(async () => void (await new Promise((r) => setTimeout(r, 10))));
  }
  expect(condicion()).toBe(true);
}

function responderRecent(payload: { items: SearchResult[]; enDispositivo?: string[] }): void {
  globalThis.fetch = (async () => Response.json(payload)) as unknown as typeof fetch;
}

test('Reciente no dispara la carga de Drive si enDispositivo no incluye drive', async () => {
  responderRecent({
    items: [
      {
        id: 'm1',
        source: 'mail',
        title: 'Correo de prueba',
        url: 'https://mail.sytue.test/m1',
        timestamp: Date.parse('2026-12-26T12:00:00Z'),
      },
    ],
    enDispositivo: ['notes'],
  });
  let llamadas = 0;
  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={dueno}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={async () => {
        llamadas++;
        return [];
      }}
    />,
  );
  await esperarHasta(() => (host.textContent ?? '').includes('Correo de prueba'));
  await act(async () => void (await new Promise((r) => setTimeout(r, 40))));
  expect(llamadas).toBe(0);
  expect(host.textContent).toContain('Notepads');
});

test('Reciente mezcla los ficheros de la bóveda por fecha, respeta fijados/quitados y quita Drive del aviso', async () => {
  responderRecent({
    items: [
      {
        id: 'm1',
        source: 'mail',
        title: 'Correo intermedio',
        url: 'https://mail.sytue.test/m1',
        timestamp: Date.parse('2026-12-26T11:00:00Z'),
      },
      {
        id: 'f-congelado',
        source: 'drive',
        title: 'Congelado del servidor',
        url: 'https://drive.sytue.test/old',
        timestamp: Date.parse('2026-12-26T15:00:00Z'),
      },
    ],
    enDispositivo: ['drive', 'notes'],
  });
  guardarRecientes(dueno, {
    fijados: [
      {
        id: 'f-fijado',
        source: 'drive',
        title: 'Título viejo fijado',
        url: 'https://drive.sytue.eu/drive/acme/?file=f-fijado',
      },
    ],
    quitados: ['drive:f-quitado'],
  });

  let recibidas: OpcionesDriveReciente | undefined;
  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={dueno}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={async (o) => {
        recibidas = o;
        return [
          {
            id: 'f-nuevo',
            source: 'drive',
            title: 'Presupuesto 2027.pdf',
            url: 'https://drive.sytue.eu/drive/acme/?file=f-nuevo',
            sizeBytes: 4096,
            timestamp: Date.parse('2026-12-26T14:00:00Z'),
          },
          {
            id: 'f-quitado',
            source: 'drive',
            title: 'Oculto.pdf',
            url: 'https://drive.sytue.eu/drive/acme/?file=f-quitado',
            timestamp: Date.parse('2026-12-26T13:00:00Z'),
          },
          {
            id: 'f-fijado',
            source: 'drive',
            title: 'Acta fijada actualizada.pdf',
            url: 'https://drive.sytue.eu/drive/acme/?file=f-fijado',
            timestamp: Date.parse('2026-12-26T09:00:00Z'),
          },
        ];
      }}
    />,
  );
  await esperarHasta(() => (host.textContent ?? '').includes('Presupuesto 2027.pdf'));

  expect(recibidas?.actor).toBe('ana');
  expect(recibidas?.tenant).toBe('acme');

  const enlaces = [...host.querySelectorAll('ul a')].map((a) => ({
    href: a.getAttribute('href'),
    texto: a.textContent ?? '',
  }));
  // Fijado primero (con su título actualizado desde la bóveda), luego por fecha: f-nuevo, m1.
  // Ni el congelado del servidor ni el quitado salen.
  expect(enlaces.map((e) => e.href)).toEqual([
    'https://drive.sytue.eu/drive/acme/?file=f-fijado',
    'https://drive.sytue.eu/drive/acme/?file=f-nuevo',
    'https://mail.sytue.test/m1',
  ]);
  expect(enlaces[0]!.texto).toContain('Acta fijada actualizada.pdf');
  expect(host.textContent).not.toContain('Congelado del servidor');
  expect(host.textContent).not.toContain('Oculto.pdf');

  // El aviso de productos faltantes conserva Notepads pero ya no nombra Drive.
  const aviso = host.querySelector('[role="status"]')?.textContent ?? '';
  expect(aviso).toContain('Notepads');
  expect(aviso).not.toContain('Drive');
});

test('Reciente oculta el aviso entero cuando Drive era el único producto pendiente (incluso sin ficheros)', async () => {
  responderRecent({ items: [], enDispositivo: ['drive'] });
  let llamado = false;
  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={dueno}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={async () => {
        llamado = true;
        return [];
      }}
    />,
  );
  await esperarHasta(() => llamado && host.querySelector('[role="status"]') === null);
  expect(host.querySelector('[role="status"]')).toBeNull();
});

test('Reciente calla si la bóveda está bloqueada o falla y mantiene Drive en el aviso', async () => {
  responderRecent({
    items: [
      {
        id: 'm1',
        source: 'mail',
        title: 'Correo normal',
        url: 'https://mail.sytue.test/m1',
        timestamp: Date.parse('2026-12-26T11:00:00Z'),
      },
    ],
    enDispositivo: ['drive'],
  });
  let falloLanzado = false;
  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={dueno}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={async () => {
        falloLanzado = true;
        throw new Error('pq_vault_signin');
      }}
    />,
  );
  await esperarHasta(() => falloLanzado);
  await act(async () => void (await new Promise((r) => setTimeout(r, 15))));
  expect(host.textContent).toContain('Correo normal');
  const aviso = host.querySelector('[role="status"]')?.textContent ?? '';
  expect(aviso).toContain('Drive');
});

test('Reciente aborta la lectura al desmontar o cambiar de sesión y limpia los ficheros anteriores', async () => {
  responderRecent({ items: [], enDispositivo: ['drive'] });
  let primeraSenal: AbortSignal | undefined;
  let resolverPrimera!: (items: SearchResult[]) => void;

  const cargador = (o: OpcionesDriveReciente): Promise<SearchResult[] | null> => {
    if (o.actor === 'ana') {
      primeraSenal = o.signal;
      return new Promise((resolve) => {
        resolverPrimera = resolve;
      });
    }
    return Promise.resolve([
      {
        id: 'b1',
        source: 'drive',
        title: 'Fichero de Luis.pdf',
        url: 'https://drive.sytue.eu/drive/beta/?file=b1',
        timestamp: Date.parse('2026-12-26T16:00:00Z'),
      },
    ]);
  };

  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={{ sujeto: 'ana', org: 'acme' }}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={cargador}
    />,
  );
  await esperarHasta(() => primeraSenal !== undefined);
  expect(primeraSenal!.aborted).toBe(false);

  // Cambio de cuenta: la primera lectura se aborta y sus resultados tardíos se ignoran.
  await pintar(
    <Reciente
      locale="es"
      forma="carril"
      dueno={{ sujeto: 'luis', org: 'beta' }}
      hrefDrive="https://drive.sytue.test"
      cargarDriveBoveda={cargador}
    />,
  );
  expect(primeraSenal!.aborted).toBe(true);
  resolverPrimera([
    {
      id: 'a1',
      source: 'drive',
      title: 'Secreto de Ana.pdf',
      url: 'https://drive.sytue.eu/drive/acme/?file=a1',
      timestamp: Date.parse('2026-12-26T17:00:00Z'),
    },
  ]);
  await esperarHasta(() => (host.textContent ?? '').includes('Fichero de Luis.pdf'));

  expect(host.textContent).toContain('Fichero de Luis.pdf');
  expect(host.textContent).not.toContain('Secreto de Ana.pdf');
});

test('ActividadLista mezcla los ficheros de Drive tras pintar, respeta filtros y quita Drive del aviso', async () => {
  const ahora = Date.parse('2026-12-26T18:00:00Z');
  await pintar(
    <ActividadLista
      hidratada
      locale="es"
      iniciales={[
        {
          id: 'm1',
          source: 'mail',
          title: 'Factura de luz',
          url: 'https://mail.sytue.test/m1',
          timestamp: Date.parse('2026-12-26T10:00:00Z'),
        },
      ]}
      enDispositivoInicial={['drive', 'notes']}
      q="factura"
      org="acme"
      sujeto="ana"
      tenant="acme"
      ahoraMs={ahora}
      cargarDriveBoveda={async () => [
        {
          id: 'f1',
          source: 'drive',
          title: 'Factura 2026.pdf',
          url: 'https://drive.sytue.eu/drive/acme/?file=f1',
          sizeBytes: 2048,
          timestamp: Date.parse('2026-12-26T15:00:00Z'),
        },
        {
          id: 'f2',
          source: 'drive',
          title: 'Otro documento.pdf',
          url: 'https://drive.sytue.eu/drive/acme/?file=f2',
          timestamp: Date.parse('2026-12-26T16:00:00Z'),
        },
      ]}
    />,
  );
  await esperarHasta(() => (host.textContent ?? '').includes('Factura 2026.pdf'));

  const items = [...host.querySelectorAll('ul a')].map((a) => a.getAttribute('href'));
  expect(items).toEqual([
    'https://drive.sytue.eu/drive/acme/?file=f1',
    'https://mail.sytue.test/m1',
  ]);
  expect(host.textContent).toContain('Factura 2026.pdf');
  expect(host.textContent).not.toContain('Otro documento.pdf');
  // Los filtros de producto ya ofrecen Drive al haberse mezclado.
  expect(host.querySelector('nav a[href*="source=drive"]')).not.toBeNull();
  // El aviso conserva Notepads y quita Drive.
  const aviso = host.querySelector('p[role="status"]:not(.sr-only)')?.textContent ?? '';
  expect(aviso).toContain('Notepads');
  expect(aviso).not.toContain('Drive');
});

test('el paquete inicial del portal no importa estáticamente @sytue/offline ni driveReciente', () => {
  const raiz = join(import.meta.dir, '..');
  const iniciales = [
    'components/Launcher.tsx',
    'components/Reciente.tsx',
    'components/ActividadLista.tsx',
    'components/Shell.tsx',
    'lib/reciente.ts',
    'pages/index.astro',
    'pages/actividad.astro',
  ];
  for (const rel of iniciales) {
    const src = readFileSync(join(raiz, rel), 'utf8');
    // Ningún import estático de `@sytue/offline` en el arranque.
    expect(src, `${rel} no debe importar @sytue/offline`).not.toMatch(
      /^\s*import\s+(?!type\b)[^;]*['"]@sytue\/offline/m,
    );
    // Ningún import estático de valor de `driveReciente` (solo `import type` o dinámico `import()`).
    expect(src, `${rel} no debe importar driveReciente estáticamente`).not.toMatch(
      /^\s*import\s+(?!type\b)[^;]*driveReciente/m,
    );
  }
});
