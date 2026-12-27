/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Lector diferido de recientes de la bóveda de Drive en el portal (`client/driveReciente.ts`):
 * - abre con `reanudar: false` (nunca reanuda el diario ni escribe);
 * - compone enlaces con el prefijo de organización (ADR 0056) e identificador opaco (`?file=`),
 *   sin sacar nombres ni rutas en claro a la URL;
 * - cierra siempre la bóveda al acabar, al fallar, al abortar o al cerrar sesión.
 */
import type {
  ConsumerPrivateDrive,
  OpenConsumerPrivateDriveOptions,
} from '@sytue/offline/vault/drive';
import { expect, test } from 'bun:test';
import {
  cerrarLecturasDriveReciente,
  leerRecientesDriveBoveda,
  mapearRecientesDeDrive,
} from './driveReciente.js';

test('mapearRecientesDeDrive compone SearchResult con prefijo de org y sin filtrar la ruta en claro', () => {
  const salida = mapearRecientesDeDrive(
    [
      {
        row: {
          id: 'file-1',
          name: 'Nómina secreta.pdf',
          size_bytes: 12_345,
          content_type: 'application/pdf',
          updated_at: '2026-12-26T10:30:00Z',
        },
        path: '/Confidencial/Nómina secreta.pdf',
      },
      {
        row: {
          id: 'file-sin-fecha',
          name: 'Notas.txt',
          updated_at: '0001-01-01T00:00:00Z',
        },
        path: '/Notas.txt',
      },
      {
        row: {
          id: 'file-borrado',
          name: 'Viejo.txt',
          deleted_at: '2026-12-20T00:00:00Z',
          updated_at: '2026-12-20T00:00:00Z',
        },
        path: '/Viejo.txt',
      },
      {
        row: { id: '', name: 'Sin id' },
        path: '/Sin id',
      },
    ],
    'acme',
    10,
  );

  expect(salida).toEqual([
    {
      id: 'file-1',
      source: 'drive',
      title: 'Nómina secreta.pdf',
      url: 'https://drive.sytue.eu/drive/acme/?file=file-1',
      sizeBytes: 12_345,
      icon: 'application/pdf',
      timestamp: Date.parse('2026-12-26T10:30:00Z'),
    },
    {
      id: 'file-sin-fecha',
      source: 'drive',
      title: 'Notas.txt',
      url: 'https://drive.sytue.eu/drive/acme/?file=file-sin-fecha',
    },
  ]);
  expect(salida[0]!.url).not.toContain('Confidencial');
  expect(salida[0]!.url).not.toContain('secreta');
});

test('mapearRecientesDeDrive respeta el límite y funciona sin organización', () => {
  const filas = [1, 2, 3].map((n) => ({
    row: { id: `f-${n}`, name: `doc-${n}.pdf`, updated_at: `2026-12-2${n}T10:00:00Z` },
    path: `/doc-${n}.pdf`,
  }));
  const salida = mapearRecientesDeDrive(filas, null, 2);
  expect(salida).toHaveLength(2);
  expect(salida[0]!.url).toBe('https://drive.sytue.eu/drive/?file=f-1');
});

test('leerRecientesDriveBoveda abre con reanudar: false, lee recientes y cierra la bóveda siempre', async () => {
  const vistas: OpenConsumerPrivateDriveOptions[] = [];
  let cerradas = 0;

  const resultado = await leerRecientesDriveBoveda({
    actor: 'u-1',
    tenant: 'acme',
    basePath: '/one/api/drive-cifrado',
    origin: 'https://one.sytue.test',
    limit: 5,
    abrir: async (opts) => {
      vistas.push(opts);
      const life = new AbortController();
      return {
        repository: {
          recent: async () => ({
            items: [
              {
                row: {
                  id: 'f1',
                  name: 'Contrato.pdf',
                  size_bytes: 2048,
                  content_type: 'application/pdf',
                  updated_at: '2026-12-26T18:00:00Z',
                },
                path: '/Contrato.pdf',
              },
            ],
            next_cursor: '',
          }),
        } as unknown as ConsumerPrivateDrive['repository'],
        signal: life.signal,
        diario: {
          pendientes: [],
          uploadFailed: false,
          events: new EventTarget(),
          resume: async () => {},
        },
        reanudado: Promise.resolve(),
        close: async () => {
          cerradas++;
          life.abort();
        },
      };
    },
  });

  expect(vistas).toHaveLength(1);
  expect(vistas[0]!.actor).toBe('u-1');
  expect(vistas[0]!.tenant).toBe('acme');
  expect(vistas[0]!.basePath).toBe('/one/api/drive-cifrado');
  expect(vistas[0]!.reanudar).toBe(false);
  expect(cerradas).toBe(1);
  expect(resultado).toEqual([
    {
      id: 'f1',
      source: 'drive',
      title: 'Contrato.pdf',
      url: 'https://drive.sytue.eu/drive/acme/?file=f1',
      sizeBytes: 2048,
      icon: 'application/pdf',
      timestamp: Date.parse('2026-12-26T18:00:00Z'),
    },
  ]);
});

test('leerRecientesDriveBoveda cierra la bóveda si recent() falla y propaga el fallo al llamante', async () => {
  let cerradas = 0;
  await expect(
    leerRecientesDriveBoveda({
      actor: 'u-1',
      tenant: 'acme',
      basePath: '/one/api/drive-cifrado',
      origin: 'https://one.sytue.test',
      abrir: async () => {
        const life = new AbortController();
        return {
          repository: {
            recent: async () => {
              throw new Error('vault_read_failed');
            },
          } as unknown as ConsumerPrivateDrive['repository'],
          signal: life.signal,
          diario: {
            pendientes: [],
            uploadFailed: false,
            events: new EventTarget(),
            resume: async () => {},
          },
          reanudado: Promise.resolve(),
          close: async () => {
            cerradas++;
            life.abort();
          },
        };
      },
    }),
  ).rejects.toThrow('vault_read_failed');
  expect(cerradas).toBe(1);
});

test('leerRecientesDriveBoveda no llama a abrir sin identidad ni con señal ya abortada', async () => {
  let llamadas = 0;
  const abrir = async () => {
    llamadas++;
    throw new Error('no debe abrir');
  };
  expect(
    await leerRecientesDriveBoveda({
      actor: '',
      tenant: 'acme',
      origin: 'https://one.sytue.test',
      abrir,
    }),
  ).toBeNull();
  expect(
    await leerRecientesDriveBoveda({
      actor: 'u-1',
      tenant: null,
      origin: 'https://one.sytue.test',
      abrir,
    }),
  ).toBeNull();
  const ac = new AbortController();
  ac.abort();
  expect(
    await leerRecientesDriveBoveda({
      actor: 'u-1',
      tenant: 'acme',
      origin: 'https://one.sytue.test',
      signal: ac.signal,
      abrir,
    }),
  ).toBeNull();
  expect(llamadas).toBe(0);
});

test('cerrarLecturasDriveReciente aborta una lectura en curso y espera a que cierre la bóveda', async () => {
  let cerradas = 0;
  let inicioLectura!: () => void;
  const leyendo = new Promise<void>((r) => {
    inicioLectura = r;
  });

  const tarea = leerRecientesDriveBoveda({
    actor: 'u-1',
    tenant: 'acme',
    basePath: '/one/api/drive-cifrado',
    origin: 'https://one.sytue.test',
    abrir: async (opts) => {
      const life = new AbortController();
      const signal = opts.signal ? AbortSignal.any([life.signal, opts.signal]) : life.signal;
      return {
        repository: {
          recent: (_cursor: string, s?: AbortSignal) =>
            new Promise((_resolve, reject) => {
              inicioLectura();
              s?.addEventListener(
                'abort',
                () => reject(new DOMException('Aborted', 'AbortError')),
                {
                  once: true,
                },
              );
            }),
        } as unknown as ConsumerPrivateDrive['repository'],
        signal,
        diario: {
          pendientes: [],
          uploadFailed: false,
          events: new EventTarget(),
          resume: async () => {},
        },
        reanudado: Promise.resolve(),
        close: async () => {
          await new Promise((r) => setTimeout(r, 5));
          cerradas++;
          life.abort();
        },
      };
    },
  });

  await leyendo;
  await cerrarLecturasDriveReciente();
  expect(cerradas).toBe(1);
  expect(await tarea).toBeNull();
});
