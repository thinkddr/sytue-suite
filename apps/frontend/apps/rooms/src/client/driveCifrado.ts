/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Guardar en mi Drive» con un adjunto cifrado: el fichero solo existe en claro en este
 * navegador, así que se cifra AQUÍ para la bóveda de Drive y se sube ya cifrado, como hacen
 * Mail y Photos (`@sytue/offline/vault/drive`). A ningún servidor le llega nada en claro.
 *
 * Trae el motor de Drive entero: se baja con `import()` al pulsar el botón.
 */
import { guardarAdjuntoPrivado, motivoDeDrive } from '@sytue/offline/vault/drive';
import { abrirRepositorioCifrado } from '@sytue/shell/drive-boveda';

/** El nombre con que quedó, o la clave de la frase que dice qué falta para poder guardar. */
export type Guardado =
  { nombre: string; motivo?: undefined } | { motivo: 'drive.vaultSignIn' | 'drive.vaultPending' };

export async function guardarEnDriveCifrado(
  duena: { actor: string; tenant: string | undefined },
  datos: Blob,
  nombre: string,
  tipo: string,
  /** Sustituible en pruebas. */
  abrir: typeof abrirRepositorioCifrado = abrirRepositorioCifrado,
): Promise<Guardado> {
  try {
    const drive = await abrir(duena);
    try {
      return {
        nombre: await guardarAdjuntoPrivado(drive.repository, datos, nombre, tipo, drive.signal),
      };
    } finally {
      await drive.close();
    }
  } catch (error) {
    const motivo = motivoDeDrive(error);
    if (motivo === 'entrar') return { motivo: 'drive.vaultSignIn' };
    if (motivo === 'pendiente') return { motivo: 'drive.vaultPending' };
    throw error;
  }
}
