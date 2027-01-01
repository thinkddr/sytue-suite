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
 * no terminó de pasar a la bóveda), quien lo usa dice por qué (`motivoDe`).
 *
 * Ligero a propósito: el motor de Drive se baja con `import()` al abrir, no con el
 * correo (`@sytue/shell/drive-boveda`).
 */
import { createContext } from 'preact';
import { useContext } from 'preact/hooks';
import type { MotivoDeDrive } from '@sytue/offline/vault/drive';
import { abrirDriveCifrado, driveEnBoveda } from '@sytue/shell/drive-boveda';
import type { RepositorioMail } from './driveCifrado.js';

/** El motivo de un fallo del Drive de la bóveda (el motor se baja aquí si aún no estaba). */
export async function motivoDe(error: unknown): Promise<MotivoDeDrive> {
  try {
    return (await import('@sytue/offline/vault/drive')).motivoDeDrive(error);
  } catch {
    return 'fallo';
  }
}

/** La frase que explica el motivo; con un fallo cualquiera, la de cada sitio. */
export const claveDelMotivo = (
  motivo: MotivoDeDrive,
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

const DEPS: DepsDriveDeLaBoveda = {
  enBoveda: driveEnBoveda,
  // El calentamiento de fondo no reanuda el diario de subidas hasta que la persona actúa.
  abrir: (actor, tenant) => abrirDriveCifrado({ actor, tenant, reanudar: false }),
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
