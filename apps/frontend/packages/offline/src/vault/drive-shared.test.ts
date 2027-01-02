/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Pool de sesión para apps consumidoras de Drive cifrado (ADR 0095):
 * - reutiliza la bóveda ya abierta para `(actor, tenant, basePath)` y no la cierra al
 *   soltar un préstamo individual;
 * - agrupa aperturas concurrentes en una sola apertura real;
 * - se recupera tras un fallo sin quedarse envenenado;
 * - expulsa y reabre si la bóveda subyacente se cierra o aborta;
 * - aísla estrictamente identidades distintas y cierra todo al cerrar sesión (`closeAll`).
 */
import { describe, expect, test } from 'bun:test';
import type { PrivateDriveRepository } from '../matrix/index.js';
import {
  SharedConsumerPrivateDrive,
  type ConsumerPrivateDrive,
  type OpenConsumerPrivateDriveOptions,
  type PrivateDriveSource,
} from './drive.js';
import { PqVaultError } from './pq-vault.js';

interface FakeDrive {
  drive: ConsumerPrivateDrive;
  abortExternally: () => void;
  closedCount: () => number;
  /** Veces que se pidió reanudar el diario con la bóveda ya abierta. */
  resumedCount: () => number;
}

function makeFakeDrive(tag: string): FakeDrive {
  const life = new AbortController();
  let closed = 0;
  let resumed = 0;
  const repo = { tag } as unknown as PrivateDriveRepository;
  const drive: ConsumerPrivateDrive = {
    repository: repo,
    signal: life.signal,
    diario: {
      pendientes: [],
      uploadFailed: false,
      events: new EventTarget(),
      resume: async () => {
        resumed++;
      },
    },
    reanudado: Promise.resolve(),
    close: async () => {
      closed++;
      life.abort();
    },
  };
  return {
    drive,
    abortExternally: () => life.abort(),
    closedCount: () => closed,
    resumedCount: () => resumed,
  };
}

const dummySource = (): PrivateDriveSource => ({}) as PrivateDriveSource;

describe('SharedConsumerPrivateDrive (ADR 0095)', () => {
  test('reutiliza la sesión abierta entre acciones repetidas y normaliza basePath', async () => {
    const created: FakeDrive[] = [];
    const pool = new SharedConsumerPrivateDrive(async () => {
      const fake = makeFakeDrive(`v${created.length + 1}`);
      created.push(fake);
      return fake.drive;
    });

    const first = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado/',
      source: dummySource,
    });
    await first.close();
    // Soltar el préstamo aborta solo su señal, NO cierra la bóveda compartida.
    expect(first.signal.aborted).toBe(true);
    expect(created).toHaveLength(1);
    expect(created[0]!.closedCount()).toBe(0);

    const second = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    expect(created).toHaveLength(1);
    expect(second.repository).toBe(first.repository);
    expect(second.signal.aborted).toBe(false);

    await pool.closeAll();
    expect(created[0]!.closedCount()).toBe(1);
    expect(second.signal.aborted).toBe(true);
    expect(pool.size).toBe(0);
  });

  // Abrir el Drive reanuda el diario del dispositivo. Reutilizar la bóveda abierta se
  // saltaba ese paso, y lo que chocó con una fusión no se reintentaba hasta recargar.
  test('reutilizar la bóveda abierta reanuda el diario, y el préstamo lo trae', async () => {
    const fake = makeFakeDrive('v1');
    const pool = new SharedConsumerPrivateDrive(() => Promise.resolve(fake.drive));
    const abrir = () =>
      pool.open({
        actor: 'user-1',
        tenant: 'acme',
        basePath: '/api/drive-cifrado',
        source: dummySource,
      });
    const primera = await abrir();
    expect(primera.diario).toBe(fake.drive.diario);
    // La primera ya la reanudó la apertura de verdad: aquí no se repite.
    expect(fake.resumedCount()).toBe(0);
    await primera.close();
    const segunda = await abrir();
    await segunda.reanudado;
    expect(segunda.diario).toBe(fake.drive.diario);
    expect(fake.resumedCount()).toBe(1);
    await pool.closeAll();
  });

  test('agrupa aperturas concurrentes en una sola llamada subyacente', async () => {
    let calls = 0;
    let resolveOpen!: (drive: ConsumerPrivateDrive) => void;
    const fake = makeFakeDrive('shared');
    const pool = new SharedConsumerPrivateDrive(() => {
      calls++;
      return new Promise<ConsumerPrivateDrive>((res) => {
        resolveOpen = res;
      });
    });

    const p1 = pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    const p2 = pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    expect(calls).toBe(1);

    resolveOpen(fake.drive);
    const [d1, d2] = await Promise.all([p1, p2]);
    expect(d1.repository).toBe(fake.drive.repository);
    expect(d2.repository).toBe(fake.drive.repository);

    await d1.close();
    expect(d1.signal.aborted).toBe(true);
    expect(d2.signal.aborted).toBe(false);
    expect(fake.closedCount()).toBe(0);

    await pool.closeAll();
    expect(fake.closedCount()).toBe(1);
    expect(d2.signal.aborted).toBe(true);
  });

  test('se recupera tras un fallo de apertura y reabre si la bóveda se cierra externamente', async () => {
    let attempt = 0;
    const fakes: FakeDrive[] = [];
    const pool = new SharedConsumerPrivateDrive(async () => {
      attempt++;
      if (attempt === 1) throw new PqVaultError('signin');
      const fake = makeFakeDrive(`v${attempt}`);
      fakes.push(fake);
      return fake.drive;
    });

    await expect(
      pool.open({
        actor: 'user-1',
        tenant: 'acme',
        basePath: '/api/drive-cifrado',
        source: dummySource,
      }),
    ).rejects.toThrow('pq_vault_signin');
    expect(pool.size).toBe(0);

    const ok = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    expect(fakes).toHaveLength(1);
    expect(ok.repository).toBe(fakes[0]!.drive.repository);

    // Si la bóveda subyacente se cierra o aborta, el pool la expulsa y la siguiente abre otra.
    fakes[0]!.abortExternally();
    await Promise.resolve();
    expect(ok.signal.aborted).toBe(true);

    const reopened = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    expect(fakes).toHaveLength(2);
    expect(reopened.repository).toBe(fakes[1]!.drive.repository);
    expect(fakes[0]!.closedCount()).toBeGreaterThanOrEqual(1);

    await pool.closeAll();
    expect(fakes[1]!.closedCount()).toBe(1);
  });

  test('cambiar de identidad cierra y expulsa de inmediato las sesiones de la cuenta anterior', async () => {
    const byActor = new Map<string, FakeDrive>();
    const pool = new SharedConsumerPrivateDrive(async (opts: OpenConsumerPrivateDriveOptions) => {
      const fake = makeFakeDrive(opts.actor);
      byActor.set(opts.actor, fake);
      return fake.drive;
    });

    const alice = await pool.open({
      actor: 'alice',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    const bob = await pool.open({
      actor: 'bob',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });

    expect(bob.repository).toBe(byActor.get('bob')!.drive.repository);
    expect(alice.signal.aborted).toBe(true);
    expect(byActor.get('alice')!.closedCount()).toBe(1);
    expect(pool.size).toBe(1);

    await pool.closeAll();
    expect(byActor.get('bob')!.closedCount()).toBe(1);
  });

  test('con reanudar: false no reanuda el diario ni al abrir ni al reutilizar, y una apertura normal sí lo reanuda', async () => {
    const seen: (boolean | undefined)[] = [];
    const fake = makeFakeDrive('ro');
    const pool = new SharedConsumerPrivateDrive(async (opts: OpenConsumerPrivateDriveOptions) => {
      seen.push(opts.reanudar);
      return fake.drive;
    });

    const primera = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
      reanudar: false,
    });
    await primera.reanudado;
    expect(seen).toEqual([false]);
    expect(fake.resumedCount()).toBe(0);
    await primera.close();

    const segunda = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
      reanudar: false,
    });
    await segunda.reanudado;
    expect(fake.resumedCount()).toBe(0);
    await segunda.close();

    // Una app que sí escribe reutiliza la bóveda y entonces sí reanuda el diario.
    const tercera = await pool.open({
      actor: 'user-1',
      tenant: 'acme',
      basePath: '/api/drive-cifrado',
      source: dummySource,
    });
    await tercera.reanudado;
    expect(fake.resumedCount()).toBe(1);
    await pool.closeAll();
  });
});
