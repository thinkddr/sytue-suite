/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Deshacer el envío» y «Lectura» (a dónde ir tras archivar y qué hace deslizar una
 * fila) con el correo EN LA BÓVEDA: se guardan en este dispositivo, no en la cuenta.
 *
 * Sin la bóveda viven en el servicio de correo, por cuenta, y son las mismas en el
 * portátil y en el móvil (`/api/undo-send`, `/api/reading-prefs`). Con el correo en la
 * bóveda el servicio contesta «congelado» a todo lo del buzón personal
 * (`guardLegacyPrivateMail`, services/mail), así que esas filas de Ajustes se veían y no
 * hacían nada: el selector se quedaba deshabilitado esperando una lectura que nunca
 * llegaba, y el envío usaba siempre los 10 s de por defecto.
 *
 * Guardarlas cifradas en la bóveda pediría un tipo de documento nuevo en el núcleo, y su
 * lista es cerrada (`decodeHeader`, apps/nucleo/mail/mail.go): una app más vieja que se
 * encontrase un documento que no conoce dejaría de leer el buzón ENTERO, no solo el
 * ajuste. Por eso se quedan en el dispositivo (decidido el 2026-12-06): se pierde que
 * viajen de un equipo a otro, y la página lo dice en esas filas («En este dispositivo»).
 * Sincronizarlas espera a que el núcleo sepa versionar sus tipos (docs/roadmap.md,
 * «Mail, bóveda y cifrado»).
 *
 * La clave es por persona y organización, como la marca del traspaso
 * (`almacenCorreo.ts`): en un navegador donde entran dos cuentas, lo que elige una no se
 * lo encuentra puesto la otra. El nombre base y el valor son los mismos que guarda la
 * app de Fyne en sus ajustes locales (`apps/fyne/apps/mail/preferencias.go`). Lo leído se
 * normaliza igual que lo que llega del servicio: un valor viejo o tocado a mano se queda
 * en el de por defecto, nunca en uno que el selector no sabe enseñar.
 */
import { almacenDelNavegador } from './almacenCorreo.js';
import {
  getReadingPrefs,
  getUndoSend,
  normalizarReadingPrefs,
  normalizarUndoSend,
  saveReadingPrefs,
  saveUndoSend,
  type ReadingPrefs,
  type UndoSendSeconds,
} from './mailApi.js';

/** Lo que MailApp lee y guarda de las dos filas, venga de la cuenta o del dispositivo. */
export interface AjustesDeEnvioYLectura {
  /** Se guardan en este dispositivo y no en la cuenta. */
  readonly enEsteDispositivo: boolean;
  getUndoSend: () => Promise<UndoSendSeconds>;
  /** Lanza si no se guarda: quien llama vuelve al valor de antes y avisa. */
  saveUndoSend: (seconds: UndoSendSeconds) => Promise<{ ok: boolean }>;
  getReadingPrefs: () => Promise<ReadingPrefs>;
  /** Lanza si no se guarda: quien llama vuelve a las de antes y avisa. */
  saveReadingPrefs: (prefs: ReadingPrefs) => Promise<{ ok: boolean }>;
}

/** Los nombres base de las claves; la de cada cuenta les añade organización y persona. */
export const CLAVE_UNDO_SEND = 'sytue.mail.undoSend';
export const CLAVE_LECTURA = 'sytue.mail.lectura';

type Almacen = Pick<Storage, 'getItem' | 'setItem'>;

/** Sin la bóveda: las de la cuenta, en el servicio (las de siempre). */
export const AJUSTES_DE_LA_CUENTA: AjustesDeEnvioYLectura = {
  enEsteDispositivo: false,
  getUndoSend,
  saveUndoSend,
  getReadingPrefs,
  saveReadingPrefs,
};

/**
 * Las de este dispositivo para esa persona y organización. Sin almacén (el navegador lo
 * niega) leer da las de por defecto y guardar falla: el selector vuelve atrás con el
 * aviso de siempre, en vez de dar por guardado algo que se olvidará al recargar.
 */
export function ajustesDelDispositivo(
  almacen: Almacen | undefined,
  actor: string,
  tenant: string | undefined,
): AjustesDeEnvioYLectura {
  const clave = (base: string) => `${base}:${tenant ?? ''}:${actor}`;
  const leer = (base: string): string | null => {
    try {
      return almacen?.getItem(clave(base)) ?? null;
    } catch {
      return null;
    }
  };
  const guardar = (base: string, valor: string): Promise<{ ok: boolean }> =>
    new Promise((resolve) => {
      if (!almacen) throw new Error('mail_device_storage_unavailable');
      // Si el navegador lo rechaza (cuota, modo privado), `setItem` lanza y la promesa
      // sale rechazada, que es lo que espera quien llama.
      almacen.setItem(clave(base), valor);
      resolve({ ok: true });
    });
  return {
    enEsteDispositivo: true,
    getUndoSend: () => {
      const guardado = leer(CLAVE_UNDO_SEND);
      return Promise.resolve(normalizarUndoSend(guardado === null ? null : Number(guardado)));
    },
    saveUndoSend: (seconds) => guardar(CLAVE_UNDO_SEND, String(seconds)),
    getReadingPrefs: () => {
      const guardado = leer(CLAVE_LECTURA);
      let valor: unknown = null;
      try {
        valor = guardado === null ? null : JSON.parse(guardado);
      } catch {
        valor = null;
      }
      return Promise.resolve(normalizarReadingPrefs(valor));
    },
    saveReadingPrefs: (prefs) => guardar(CLAVE_LECTURA, JSON.stringify(prefs)),
  };
}

/** Las que tocan: con el correo en la bóveda, las del dispositivo; sin ella, las de la cuenta. */
export function ajustesDeEnvioYLectura(
  enBoveda: boolean,
  actor: string,
  tenant: string | undefined,
): AjustesDeEnvioYLectura {
  return enBoveda
    ? ajustesDelDispositivo(almacenDelNavegador(), actor, tenant)
    : AJUSTES_DE_LA_CUENTA;
}
