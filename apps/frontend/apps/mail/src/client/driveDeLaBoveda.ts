/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL DRIVE DE LA BÓVEDA, ABIERTO SOLO, para Mail con el correo en la bóveda.
 *
 * Con el correo en la bóveda, «Guardar en Drive» y «Adjuntar de Drive» van contra el
 * Drive de la bóveda (`driveCifrado.ts`). La persona no tiene que desbloquearlo: la
 * puerta del correo, en cuanto el correo abre, lo pide en segundo plano
 * (`calentar`) y queda abierto mientras dure el correo; quien lo necesita espera a que
 * termine de abrir (`usar`). La bóveda de Drive abre con la clave de Sytue ID, como
 * la del correo, sin preguntar nada; si no puede (hay que volver a entrar, Drive aún
 * no terminó de pasar a la bóveda), quien lo usa dice por qué (`MotivoDrive`).
 *
 * Ligero a propósito: el motor de Drive (`driveCifrado.ts`) se baja con `import()` al
 * abrir, no con el correo.
 */
import { createContext } from 'preact';
import { useContext } from 'preact/hooks';
import { DriveClient } from '@sytue/api-clients';
import type { MatrixStorageScope } from '@sytue/config/matrix';
import { withBase } from '@sytue/ui';
import type { RepositorioMail } from './driveCifrado.js';

/** El prefijo de las rutas del BFF de Mail para la bóveda de Drive. */
export const RUTA_DRIVE_CIFRADO = '/api/drive-cifrado';

export const baseDelBffDrive = (): string =>
  withBase(import.meta.env.BASE_URL ?? '/', RUTA_DRIVE_CIFRADO);

/**
 * Por qué no se pudo usar el Drive de la bóveda: `entrar`, volver a entrar para
 * desbloquearlo; `pendiente`, Drive aún no ha terminado de pasar a la bóveda (o no la
 * tiene); `fallo`, cualquier otra cosa.
 */
export type MotivoDrive = 'entrar' | 'pendiente' | 'fallo';

/** El motivo de un fallo del Drive de la bóveda (el motor se baja aquí si aún no estaba). */
export async function motivoDe(error: unknown): Promise<MotivoDrive> {
  try {
    return (await import('./driveCifrado.js')).motivoDrive(error);
  } catch {
    return 'fallo';
  }
}

/** La frase que explica el motivo; con un fallo cualquiera, la de cada sitio. */
export const claveDelMotivo = (
  motivo: MotivoDrive,
): 'drive.vaultSignIn' | 'drive.vaultPending' | null =>
  motivo === 'entrar' ? 'drive.vaultSignIn' : motivo === 'pendiente' ? 'drive.vaultPending' : null;

/** El Drive de la bóveda abierto. `cerrar` lo suelta todo. */
export interface DriveAbierto<R = RepositorioMail> {
  readonly repositorio: R;
  readonly signal: AbortSignal;
  cerrar: () => Promise<void>;
}

export interface DepsDriveDeLaBoveda {
  /** ¿El Drive de esta persona está en la bóveda? Ante la duda, no. */
  enBoveda: (actor: string, tenant: string | undefined) => Promise<boolean>;
  abrir: (actor: string, tenant: string | undefined) => Promise<DriveAbierto>;
}

async function driveEnBoveda(actor: string, tenant: string | undefined): Promise<boolean> {
  if (!tenant || !actor) return false;
  const scope: MatrixStorageScope = { tenant, subject: actor, product: 'drive' };
  try {
    const fuente = new DriveClient({ baseUrl: window.location.origin + baseDelBffDrive() });
    return (await fuente.privateStorageState(scope)).mode !== 'legacy';
  } catch {
    return false;
  }
}

const DEPS: DepsDriveDeLaBoveda = {
  enBoveda: driveEnBoveda,
  abrir: async (actor, tenant) =>
    (await import('./driveCifrado.js')).abrirDriveCifrado({ actor, tenant }),
};

/** El Drive de la bóveda de UNA cuenta, abierto una sola vez y compartido. */
export class DriveDeLaBoveda {
  private abriendo: Promise<DriveAbierto> | null = null;
  private estado: Promise<boolean> | null = null;
  private cerrado = false;

  constructor(
    private readonly actor: string,
    private readonly tenant: string | undefined,
    private readonly deps: DepsDriveDeLaBoveda = DEPS,
  ) {}

  /** ¿Está el Drive de la persona en la bóveda? Se pregunta una vez. */
  enBoveda(): Promise<boolean> {
    this.estado ??= this.deps.enBoveda(this.actor, this.tenant).catch(() => false);
    return this.estado;
  }

  /**
   * El Drive abierto: lo abre si nadie lo ha hecho y, si ya se está abriendo, espera.
   * Si falla, la siguiente llamada lo vuelve a intentar.
   */
  usar(): Promise<DriveAbierto> {
    if (this.cerrado) return Promise.reject(new Error('closed'));
    if (this.abriendo) return this.abriendo;
    const pendiente = this.deps.abrir(this.actor, this.tenant).then(
      async (drive) => {
        if (this.cerrado) {
          await drive.cerrar().catch(() => {});
          throw new Error('closed');
        }
        return drive;
      },
      (error: unknown) => {
        if (this.abriendo === pendiente) this.abriendo = null;
        throw error;
      },
    );
    this.abriendo = pendiente;
    return pendiente;
  }

  /** Lo abre en segundo plano si el Drive está en la bóveda; un fallo se cuenta al usarlo. */
  calentar(): void {
    void this.enBoveda()
      .then((si) => (si && !this.cerrado ? this.usar() : undefined))
      .catch(() => {});
  }

  async cerrar(): Promise<void> {
    this.cerrado = true;
    const abriendo = this.abriendo;
    this.abriendo = null;
    const drive = await abriendo?.catch(() => null);
    await drive?.cerrar().catch(() => {});
  }
}

/** El Drive de la bóveda de la cuenta del correo; `null` si el correo no está en la bóveda. */
export const DriveDeLaBovedaContext = createContext<DriveDeLaBoveda | null>(null);
export function useDriveDeLaBoveda(): DriveDeLaBoveda | null {
  return useContext(DriveDeLaBovedaContext);
}
