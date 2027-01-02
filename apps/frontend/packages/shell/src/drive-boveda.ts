/* SPDX-License-Identifier: Apache-2.0 */
/**
 * `@sytue/shell/drive-boveda`: EL DRIVE CIFRADO DE LA PERSONA, IGUAL EN TODAS LAS APPS QUE
 * LO USAN sin ser Drive (Photos, Mail, la ofimática, CertiPDF, Rooms y la portada; ADR 0105).
 *
 * Cada una llevaba su copia de lo mismo —la ruta del BFF, la pregunta de si el Drive está en
 * la bóveda, abrirlo, el motivo de no poder y cómo volver a entrar— y ya no hacían lo mismo:
 * Photos abría una bóveda aparte, Rooms no la cerraba al cerrar sesión y solo Drive y Mail
 * iban solas a Sytue ID a por la clave. Aquí hay UNA sesión por página, y se abre, se
 * precalienta, se cierra y se recupera de una sola manera.
 *
 * Ligero a propósito: el motor de Drive se baja con `import()` al abrir. Una app que no
 * llega a tocar el Drive cifrado no lo paga.
 */
import { DriveClient } from '@sytue/api-clients';
import { registerLogoutCleanup } from '@sytue/auth/client';
import type { MatrixStorageScope } from '@sytue/config/matrix';
import { closeUnlockBridge, takeUnlockSkip } from '@sytue/offline/matrix/unlock-bridge';
import type { PqVault, PqVaultOpenOptions } from '@sytue/offline/vault';
import type {
  ConsumerPrivateDrive,
  DiarioDeDrive,
  PrivateDriveSource,
} from '@sytue/offline/vault/drive';
import { withBase } from '@sytue/ui';
import { forgetAutoSignIn, holdAutoSignIn, takeAutoSignIn } from './matrix/auto-sign-in.js';
import { buildSignInUrl } from './matrix/entrar-para-desbloquear.js';

/** El prefijo de las rutas del BFF de cada app para la bóveda de Drive. */
const RUTA_DRIVE_CIFRADO = '/api/drive-cifrado';
/** La cuenta de viajes automáticos es la de Drive: es la misma bóveda y la misma clave. */
const PRODUCTO = 'drive';

// `import.meta.env` no está tipado en este paquete (sin Vite); lo pone el build de cada app.
const conBase = (ruta: string): string =>
  withBase((import.meta as { env?: { BASE_URL?: string } }).env?.BASE_URL ?? '/', ruta);

/** Las rutas de la bóveda de Drive en el BFF de esta app. */
export const baseDelBffDrive = (): string => conBase(RUTA_DRIVE_CIFRADO);

/** El cliente de Drive del navegador sobre esas rutas. */
export function fuenteDeDrive(): PrivateDriveSource {
  return new DriveClient({ baseUrl: window.location.origin + baseDelBffDrive() });
}

type EstadoFuenteDrive = Awaited<ReturnType<PrivateDriveSource['privateStorageState']>>;
const estadoReciente = new Map<string, { estado: EstadoFuenteDrive; hasta: number }>();
const vigenciaEstadoMs = 30_000;

function claveEstado(actor: string, tenant: string): string {
  return JSON.stringify([actor, tenant]);
}

function estadoGuardado(actor: string, tenant: string | undefined): EstadoFuenteDrive | undefined {
  if (!tenant || !actor) return undefined;
  const hit = estadoReciente.get(claveEstado(actor, tenant));
  if (!hit || Date.now() > hit.hasta) return undefined;
  return hit.estado;
}

/**
 * ¿El Drive del servidor de esta persona ya no admite escrituras (está, o está pasando, a la
 * bóveda)? Solo lee el estado de la fuente, sin claves ni motor. Ante la duda (sin
 * organización, error de red) contesta que no: la app sigue como siempre.
 */
export async function driveEnBoveda(
  actor: string,
  tenant: string | undefined,
  fuente: () => Pick<PrivateDriveSource, 'privateStorageState'> = fuenteDeDrive,
  signal?: AbortSignal,
): Promise<boolean> {
  if (!tenant || !actor) return false;
  const scope: MatrixStorageScope = { tenant, subject: actor, product: 'drive' };
  try {
    const estado = await fuente().privateStorageState(scope, signal);
    if (fuente === fuenteDeDrive) {
      estadoReciente.set(claveEstado(actor, tenant), {
        estado,
        hasta: Date.now() + vigenciaEstadoMs,
      });
    }
    return estado.mode !== 'legacy';
  } catch {
    return false;
  }
}

export interface AbrirDriveOpciones {
  actor: string;
  tenant?: string | undefined;
  signal?: AbortSignal | undefined;
  /** Con `false`, no reanuda el diario de este dispositivo al abrir (solo lectura). */
  reanudar?: boolean | undefined;
  /** Sustituibles en pruebas: con cualquiera de los dos, la apertura es aislada. */
  abrir?: ((options: PqVaultOpenOptions) => Promise<PqVault>) | undefined;
  fuente?: (() => PrivateDriveSource) | undefined;
  base?: string | undefined;
}

let limpiezaRegistrada = false;

/**
 * El Drive de la bóveda: solo si ya existe y tiene el recibo de la migración (nunca se crea
 * ni se migra desde aquí). Es la sesión compartida de la página (ADR 0095): la segunda vez
 * no arranca nada, y `close` suelta el préstamo, no la bóveda. Cerrar sesión la cierra.
 * Lanza lo que haya que contar (`motivoDeDrive` de `@sytue/offline/vault/drive`).
 */
export async function abrirRepositorioCifrado(
  options: AbrirDriveOpciones,
): Promise<ConsumerPrivateDrive> {
  const motor = await import('@sytue/offline/vault/drive');
  options.signal?.throwIfAborted();
  const aislada = options.abrir !== undefined || options.fuente !== undefined;
  if (!aislada && !limpiezaRegistrada) {
    limpiezaRegistrada = true;
    registerLogoutCleanup(() => {
      estadoReciente.clear();
      closeUnlockBridge();
      return motor.closeSharedConsumerPrivateDrives();
    });
  }
  const abrir = aislada ? motor.openConsumerPrivateDrive : motor.openSharedConsumerPrivateDrive;
  const initialState = aislada ? undefined : estadoGuardado(options.actor, options.tenant);
  const drive = await abrir({
    actor: options.actor,
    tenant: options.tenant,
    basePath: options.base ?? baseDelBffDrive(),
    source: options.fuente ?? fuenteDeDrive,
    signal: options.signal,
    open: options.abrir,
    ...(initialState ? { initialState } : {}),
    ...(options.reanudar === undefined ? {} : { reanudar: options.reanudar }),
  });
  // Con la clave puesta, el próximo viaje automático vuelve a estar disponible.
  if (!aislada) forgetAutoSignIn(PRODUCTO);
  return drive;
}

/** El Drive cifrado abierto, con los nombres que usan las apps. `cerrar` lo suelta. */
export interface DriveCifradoAbierto {
  readonly repositorio: ConsumerPrivateDrive['repository'];
  readonly signal: AbortSignal;
  /** Lo que la reanudación del diario de Drive de este dispositivo dejó sin subir. */
  readonly diario: DiarioDeDrive;
  /** Termina cuando acaba la reanudación que lanzó abrirlo. */
  readonly reanudado: Promise<void>;
  cerrar: () => Promise<void>;
}

export async function abrirDriveCifrado(options: AbrirDriveOpciones): Promise<DriveCifradoAbierto> {
  const drive = await abrirRepositorioCifrado(options);
  return {
    repositorio: drive.repository,
    signal: drive.signal,
    diario: drive.diario,
    reanudado: drive.reanudado,
    cerrar: drive.close,
  };
}

/**
 * Deja el Drive cifrado abierto antes de que haga falta (al pasar por encima del botón, al
 * enfocarlo): cuando la persona pulsa, ya está. No escribe nada (no reanuda el diario: eso
 * lo hace quien lo abre para trabajar), y si no puede no dice nada: lo dirá la acción.
 */
export function calentarDriveCifrado(actor: string, tenant: string | undefined): void {
  void abrirRepositorioCifrado({ actor, tenant, reanudar: false })
    .then((drive) => drive.close())
    .catch(() => {});
}

/** A Sytue ID a por la clave de desbloqueo y de vuelta a esta misma página. */
export function urlDeDesbloqueo(): string {
  return buildSignInUrl(conBase('/'), window.location.pathname + window.location.search);
}

/**
 * Va sola a Sytue ID a por la clave, como Drive y Mail, y dice si se ha ido. Una vez por
 * pestaña cada pocos minutos, y nunca tras «Seguir sin desbloquear»: si devuelve `false`,
 * la app enseña su aviso con el botón. Solo para lo que se abre al CARGAR la página: con
 * una acción de la persona a medias se perdería lo que estaba haciendo.
 */
export function entrarSolo(
  navegar: (url: string) => void = (url) => window.location.assign(url),
): boolean {
  if (takeUnlockSkip()) holdAutoSignIn(PRODUCTO);
  if (!takeAutoSignIn(PRODUCTO, Date.now())) return false;
  navegar(urlDeDesbloqueo());
  return true;
}
