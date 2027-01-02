/* SPDX-License-Identifier: Apache-2.0 */
import { eraseOwnedBytes } from './owned-bytes.js';
import { withBase } from '@sytue/config/base-path';
import {
  isClientCoreModule,
  vaultCoreModule,
  type ClientCoreModule,
} from '@sytue/config/client-core';
export type { ClientCoreModule } from '@sytue/config/client-core';
import {
  PqcHostPorts,
  checkedHostBinding,
  type HostBinding,
  type HostCall,
  type HostPortHandle,
  type HostPortOptions,
  type HostDelegationResolver,
} from './host-port.js';
export interface PqcEnvelope {
  v: 1;
  profile: string;
  key_id: string;
  ciphertext: Uint8Array;
}
export interface PqcIdentityMaterial {
  profile: string;
  recipient: string;
  key_id: string;
  identity: Uint8Array;
}
export interface PqcLease {
  readonly binding?: Readonly<HostBinding>;
  signal: AbortSignal;
  assertOpen: () => void;
}
interface Pending {
  port?: string;
  resolve: (value: unknown) => void;
  reject: (error: Error) => void;
  cleanup: () => void;
}

/**
 * Los resúmenes del núcleo que el servidor escribió en la página
 * (`<meta name="sytue-client-core" content="<wasm_sha256> <runtime_sha256>">`,
 * `clientCoreHead`). Con ellos el worker no pide antes `manifest.json`: baja
 * `wasm_exec.js` y `core.wasm` a la vez, y las mismas URL que la página ya precargó.
 * Son una pista, no una confianza nueva: el worker sigue comprobando el sha256 del
 * wasm, el servidor contesta 412 a un resumen que no es el suyo, y entonces el
 * worker vuelve al manifiesto. Cada módulo precargado lleva sus propios resúmenes.
 */
export interface ClientCoreDigests {
  wasm_sha256: string;
  runtime_sha256: string;
}
const hex64 = /^[0-9a-f]{64}$/;
export function pageClientCoreDigests(
  module: ClientCoreModule = vaultCoreModule,
): ClientCoreDigests | null {
  if (typeof document === 'undefined') return null;
  const metaName = module === vaultCoreModule ? 'sytue-client-core' : `sytue-client-core-${module}`;
  const content = document
    .querySelector(`meta[name="${metaName}"]`)
    ?.getAttribute('content')
    ?.trim();
  const [wasm, runtime, ...rest] = content ? content.split(/\s+/u) : [];
  if (!wasm || !runtime || rest.length || !hex64.test(wasm) || !hex64.test(runtime)) return null;
  return { wasm_sha256: wasm, runtime_sha256: runtime };
}

/**
 * Un worker del núcleo arrancado ANTES de que exista su arrendamiento: solo ha bajado
 * los artefactos públicos del compilador, sin cuenta, sin claves y sin puertos. Lo que
 * conteste mientras nadie lo adopta se guarda y se entrega al adoptarlo.
 */
interface WorkerReply {
  type?: string;
  id?: number;
  ok?: boolean;
  value?: unknown;
  module_id?: unknown;
  /** Por qué dijo «no» el núcleo, con palabras fijas (paquete `fallo` de Go). */
  motivo?: unknown;
}
interface SpawnedWorker {
  readonly worker: Worker;
  readonly module: ClientCoreModule;
  readonly queue: MessageEvent<WorkerReply>[];
  errored: boolean;
}

function spawnCoreWorker(module: ClientCoreModule): SpawnedWorker {
  const worker = new Worker(new URL('./worker.ts', import.meta.url), {
    type: 'module',
    name: module === 'core' || module === vaultCoreModule ? 'sytue-crypto' : 'sytue-' + module,
  });
  const spawned: SpawnedWorker = { worker, module, queue: [], errored: false };
  worker.onmessage = (event: MessageEvent<WorkerReply>) => {
    spawned.queue.push(event);
  };
  worker.onerror = worker.onmessageerror = () => {
    spawned.errored = true;
  };
  const base = (import.meta as { env?: { BASE_URL?: string } }).env?.BASE_URL ?? '/';
  const assetBaseURL = new URL(withBase(base, '/api/client-core/'), globalThis.location.origin);
  const digests = pageClientCoreDigests(module);
  worker.postMessage({
    type: 'initialize',
    assetBaseURL: assetBaseURL.href,
    module,
    ...(digests ? { digests } : {}),
  });
  return spawned;
}

/** Como mucho uno por módulo, y se suelta solo si nadie lo adopta a tiempo. */
const warmWorkers = new Map<
  ClientCoreModule,
  { spawned: SpawnedWorker; timer: ReturnType<typeof setTimeout> }
>();

function dropWarm(module: ClientCoreModule): void {
  const entry = warmWorkers.get(module);
  if (!entry) return;
  warmWorkers.delete(module);
  clearTimeout(entry.timer);
  entry.spawned.worker.terminate();
}

/**
 * Empieza a bajar y compilar el núcleo YA, en paralelo con el bootstrap de la bóveda
 * (antes, el worker nacía con el primer `invoke`, tras bootstrap, claves y puente). El
 * primer `PqcRuntime` de ese módulo que lo necesite lo adopta en vez de crear otro, y
 * sigue siendo SUYO: un worker por arrendamiento, que se termina al cerrarlo. Devuelve
 * cómo soltarlo (p. ej. si el despliegue no cifra). Sin `Worker`, no hace nada.
 */
export function prewarmClientCore(
  module: ClientCoreModule = vaultCoreModule,
  ttlMs = 60_000,
): () => void {
  if (!isClientCoreModule(module) || typeof Worker === 'undefined') return () => {};
  if (!warmWorkers.has(module)) {
    try {
      const spawned = spawnCoreWorker(module);
      const timer = setTimeout(() => dropWarm(module), ttlMs);
      warmWorkers.set(module, { spawned, timer });
    } catch {
      return () => {};
    }
  }
  const mine = warmWorkers.get(module)?.spawned;
  return () => {
    if (warmWorkers.get(module)?.spawned === mine) dropWarm(module);
  };
}

function adoptWarm(module: ClientCoreModule): SpawnedWorker | null {
  const entry = warmWorkers.get(module);
  if (!entry) return null;
  warmWorkers.delete(module);
  clearTimeout(entry.timer);
  // La precarga es opcional. Si falló antes de recibir una cuenta o una petición,
  // descartarla permite que el primer uso arranque en frío sin revocar sus puertos.
  const { spawned } = entry;
  if (spawned.errored || spawned.queue.some(({ data }) => data.type === 'failed')) {
    spawned.worker.terminate();
    return null;
  }
  return spawned;
}

/** Sin noticias del worker en este tiempo (ni progreso de la descarga), se da por caído. */
const readyStallMs = 15_000;

/** One worker per authorized account/product lease. It contains no network
 * credentials or persistence, and all algorithms execute in the shared Go core. */
export class PqcRuntime {
  private worker: Worker | null = null;
  private readiness: Promise<void> | null = null;
  private next = 0;
  private readonly pending = new Map<number, Pending>();
  private readonly binding: Readonly<HostBinding> | undefined;
  private readonly ports = new PqcHostPorts(
    () => this.assertOpen(),
    (port) => this.retirePort(port),
    () => this.binding,
    (capability) => {
      if (!this.delegationResolver) throw new Error('host_port_rejected');
      return this.delegationResolver(capability);
    },
  );
  private readonly retirements = new Map<
    string,
    { worker: Worker; resolve: () => void; reject: (error: Error) => void }
  >();
  private closed = false;
  /**
   * El último puerto del anfitrión que falló, con su error. El núcleo solo ve «no» y
   * contesta `crypto_rejected`; sin esto se perdía POR QUÉ (una petición al servicio
   * que dio 409, una caché que no abrió…) y Mail quedaba en `prepare/error.Error`.
   */
  private ultimoFalloAnfitrion: { method: string; error: unknown } | undefined;
  private readyReject: ((error: Error) => void) | null = null;
  private readyTimer: ReturnType<typeof setTimeout> | null = null;
  private readonly logout = (): void => {
    this.close();
  };
  constructor(
    private readonly lease: PqcLease,
    /** Sin módulo, el núcleo ligero de la bóveda (`vault`). Quien necesite Matrix,
     * recursos o la búsqueda de Rooms pide `core` explícitamente. */
    private readonly module: ClientCoreModule = vaultCoreModule,
    private readonly delegationResolver?: HostDelegationResolver,
  ) {
    if (!isClientCoreModule(module)) throw new Error('crypto_runtime_unavailable');
    this.binding = lease.binding ? checkedHostBinding(lease.binding) : undefined;
    lease.signal.addEventListener('abort', this.logout, { once: true });
    if (lease.signal.aborted) this.close();
  }

  close(): void {
    if (this.closed) return;
    this.closed = true;
    this.lease.signal.removeEventListener('abort', this.logout);
    this.reset(new DOMException('Aborted', 'AbortError'));
  }

  registerHostPort(options: HostPortOptions): HostPortHandle {
    return this.ports.register(options);
  }
  /** Only an opaque token minted by the runtime's SuiteMatrix owner can select
   * a different verified SDK binding. JSON objects and foreign tokens reject. */
  registerDelegatedHostPort(capability: object): HostPortHandle {
    return this.ports.registerDelegated(capability);
  }

  /** Owners await this boundary before erasing SDK keys or the encrypted cache. */
  async closeAndDrain(): Promise<void> {
    this.close();
    await this.ports.drainAll();
  }

  private retirePort(port: string): Promise<void> {
    const worker = this.worker;
    for (const [id, entry] of this.pending) {
      if (entry.port !== port) continue;
      this.pending.delete(id);
      entry.cleanup();
      entry.reject(new DOMException('Aborted', 'AbortError'));
      try {
        worker?.postMessage({ type: 'cancel', id });
      } catch {
        /* Retired. */
      }
    }
    if (!worker) return Promise.resolve();
    return new Promise<void>((resolve, reject) => {
      this.retirements.set(port, { worker, resolve, reject });
      try {
        worker.postMessage({ type: 'host.revoke', port });
      } catch {
        this.reset(new Error('crypto_runtime_unavailable'));
      }
    });
  }
  private assertOpen(): void {
    if (this.closed || this.lease.signal.aborted) throw new DOMException('Aborted', 'AbortError');
    this.lease.assertOpen();
  }

  private reset(error: Error): void {
    this.ports.revokeAll();
    const worker = this.worker;
    this.worker = null;
    this.readiness = null;
    worker?.terminate();
    // Termination destroys all Go memory. Actual host IO is still joined by
    // PqcHostPorts before cleanup; no worker ACK can arrive after termination.
    for (const [port, entry] of this.retirements) {
      if (entry.worker === worker) {
        this.retirements.delete(port);
        entry.resolve();
      }
    }
    const rejectReady = this.readyReject;
    this.readyReject = null;
    if (this.readyTimer) clearTimeout(this.readyTimer);
    this.readyTimer = null;
    rejectReady?.(error);
    for (const entry of this.pending.values()) {
      entry.cleanup();
      entry.reject(error);
    }
    this.pending.clear();
  }

  /** Arranca el worker (y la descarga del núcleo) sin pedirle nada todavía. */
  warm(): void {
    try {
      void this.ensureWorker().catch(() => {});
    } catch {
      // Cerrado: nada que calentar.
    }
  }

  private ensureWorker(): Promise<void> {
    this.assertOpen();
    if (this.readiness) return this.readiness;
    // La bóveda adopta también un `core` precalentado: lleva sus mismas operaciones
    // (es el caso de un Rooms que no conoce `vault`) y así no baja un segundo núcleo.
    const spawned =
      adoptWarm(this.module) ??
      (this.module === vaultCoreModule ? adoptWarm('core') : null) ??
      spawnCoreWorker(this.module);
    const worker = spawned.worker;
    this.worker = worker;
    this.readiness = new Promise<void>((resolve, reject) => {
      this.readyReject = reject;
      const failed = (): void => {
        reject(new Error('crypto_runtime_unavailable'));
        if (this.worker === worker) this.reset(new Error('crypto_runtime_unavailable'));
      };
      // Un plazo sin noticias, no un plazo total: en 1,6 Mbps los 2 MB del núcleo
      // tardan más de 15 s, y el worker avisa de cada tramo que le llega.
      const stalled = (): void => {
        if (this.readyTimer) clearTimeout(this.readyTimer);
        this.readyTimer = setTimeout(failed, readyStallMs);
      };
      stalled();
      worker.onerror = failed;
      worker.onmessageerror = failed;
      const onMessage = (event: MessageEvent<WorkerReply>): void => {
        if (this.worker !== worker) return;
        const message = event.data;
        if (message.type === 'host.revoked') {
          const port = (message as { port?: unknown }).port;
          if (typeof port !== 'string') return;
          const entry = this.retirements.get(port);
          if (!entry || entry.worker !== worker) return;
          this.retirements.delete(port);
          if (message.ok === true) entry.resolve();
          else {
            entry.reject(new Error('crypto_runtime_unavailable'));
            this.reset(new Error('crypto_runtime_unavailable'));
          }
          return;
        }
        if (message.type === 'host.call') {
          const call = message as unknown as HostCall;
          const currentWorker = (): void => {
            if (this.worker !== worker) throw new DOMException('Aborted', 'AbortError');
            this.assertOpen();
          };
          void this.ports
            .dispatch(call, currentWorker)
            .then(
              (value) => {
                try {
                  currentWorker();
                  worker.postMessage(
                    { type: 'host.result', id: call.id, port: call.port, ok: true, value },
                    [value.buffer],
                  );
                } catch {
                  value.fill(0);
                }
              },
              (error: unknown) => {
                if (this.worker !== worker) return;
                this.ultimoFalloAnfitrion = { method: String(call.method), error };
                try {
                  worker.postMessage({
                    type: 'host.result',
                    id: call.id,
                    port: call.port,
                    ok: false,
                  });
                } catch {
                  /* Retired. */
                }
              },
            )
            .finally(() => {
              if (call.payload instanceof Uint8Array) call.payload.fill(0);
            });
          return;
        }
        if (message.type === 'failed') {
          failed();
          return;
        }
        if (message.type === 'progress') {
          if (this.readyReject) stalled();
          return;
        }
        if (message.type === 'ready') {
          // `vault` puede arrancar sobre `core` con un servidor anterior (worker.ts).
          const served = message.module_id;
          if (served !== this.module && !(this.module === vaultCoreModule && served === 'core')) {
            failed();
            return;
          }
          this.readyReject = null;
          if (this.readyTimer) clearTimeout(this.readyTimer);
          this.readyTimer = null;
          resolve();
          return;
        }
        if (message.type !== 'result' || !Number.isSafeInteger(message.id)) return;
        const entry = this.pending.get(message.id!);
        if (!entry) {
          eraseOwnedBytes(message.value);
          return;
        }
        this.pending.delete(message.id!);
        entry.cleanup();
        try {
          this.assertOpen();
          if (entry.port) this.ports.assertLive(entry.port);
          if (message.ok !== true) {
            const rechazo = new Error('crypto_rejected');
            // Para «Más información»: qué puerto del anfitrión falló antes (ver
            // `ultimoFalloAnfitrion`). Va aparte y no en el mensaje.
            if (this.ultimoFalloAnfitrion) {
              Object.defineProperty(rechazo, 'hostFailure', { value: this.ultimoFalloAnfitrion });
              this.ultimoFalloAnfitrion = undefined;
            }
            // Y en qué paso del núcleo (`abrir.preparar.entrada_no_lista.no_listo`): lo
            // filtra `vaultFailureCode` antes de enseñarlo.
            if (typeof message.motivo === 'string')
              Object.defineProperty(rechazo, 'coreReason', { value: message.motivo });
            throw rechazo;
          }
          entry.resolve(message.value);
        } catch (error) {
          eraseOwnedBytes(message.value);
          entry.reject(error instanceof Error ? error : new Error('crypto_rejected'));
        }
      };
      worker.onmessage = onMessage;
      // Lo que el worker contestó antes de que este arrendamiento lo adoptara.
      for (const event of spawned.queue.splice(0)) onMessage(event);
    });
    return this.readiness;
  }

  /** Requests carry byte arrays, preserving precise JSON and keeping private
   * material out of URLs, logs, strings and browser storage. Cancellation retires
   * this worker's memory; a later request starts a fresh one using sealed keys. */
  async invoke<T>(request: Record<string, unknown>, signal?: AbortSignal): Promise<T> {
    this.assertOpen();
    const port = typeof request.port === 'string' ? request.port : undefined;
    if (port) this.ports.assertLive(port);
    signal?.throwIfAborted();
    const abortStarting = (): void => this.reset(new DOMException('Aborted', 'AbortError'));
    signal?.addEventListener('abort', abortStarting, { once: true });
    try {
      await this.ensureWorker();
    } finally {
      signal?.removeEventListener('abort', abortStarting);
    }
    this.assertOpen();
    signal?.throwIfAborted();
    if (port) this.ports.assertLive(port);
    const worker = this.worker;
    if (!worker) throw new Error('crypto_runtime_unavailable');
    const id = ++this.next;
    return new Promise<T>((resolve, reject) => {
      const abort = (): void => {
        if (this.worker === worker) this.reset(new DOMException('Aborted', 'AbortError'));
      };
      const cleanup = (): void => signal?.removeEventListener('abort', abort);
      this.pending.set(id, {
        ...(port ? { port } : {}),
        resolve: (value) => resolve(value as T),
        reject,
        cleanup,
      });
      signal?.addEventListener('abort', abort, { once: true });
      if (signal?.aborted) {
        abort();
        return;
      }
      try {
        worker.postMessage({ id, request });
      } catch {
        this.reset(new Error('crypto_runtime_unavailable'));
      }
    });
  }
}
