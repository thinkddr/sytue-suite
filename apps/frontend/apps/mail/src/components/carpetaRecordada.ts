/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Mail se abre en la última carpeta que eligió la persona, y no siempre en Recibidos.
 *
 * Se recuerda lo que se elige en el lateral (o con «g» y una letra): una carpeta de
 * Sytue, la carpeta de una cuenta externa o un buzón unificado. Una etiqueta o un buzón
 * compartido no son carpetas tuyas y no se recuerdan: se vuelve a la última que sí lo era.
 *
 * Se guarda en este dispositivo, como la ventana de deshacer con la bóveda
 * (`ajustesDelDispositivo.ts`): con el correo en la bóveda el servicio no guarda nada
 * del buzón personal, y es lo que hace un cliente de correo de escritorio. La clave es
 * por persona y organización; Fyne guarda lo mismo en sus ajustes por persona
 * (`apps/fyne/apps/mail/carpeta_recordada.go`), y las dos pasan los mismos casos
 * (`apps/fyne/apps/mail/testdata/carpeta-recordada.json`).
 *
 * Lo que ya no se puede abrir —una carpeta borrada, una cuenta desconectada o que pide
 * volver a iniciar sesión, el resumen de las cuentas que no contesta— abre Recibidos SIN
 * borrar lo guardado: la próxima vez, si vuelve, se abre otra vez.
 */
import { CUENTA_SYTUE, type ArbolDeBuzones } from './buzones.js';
import { esMezclado, type VistaExterna } from './vistaExterna.js';

/** El nombre base de la clave; la de cada cuenta le añade organización y persona. */
export const CLAVE_CARPETA = 'sytue.mail.carpeta';

/**
 * Una carpeta de Sytue (por su id y, si es del sistema, su rol: el id cambia al pasar el
 * correo a la bóveda), o una vista externa tal cual.
 */
export type CarpetaRecordada = { tipo: 'buzon'; id: string; rol?: string } | VistaExterna;

/** Lo que se abre: una carpeta de Sytue por su id, o una vista externa. */
export type AperturaCorreo = { tipo: 'buzon'; id: string } | VistaExterna;

type Almacen = Pick<Storage, 'getItem' | 'setItem'>;

const clave = (actor: string, tenant: string | undefined): string =>
  `${CLAVE_CARPETA}:${tenant ?? ''}:${actor}`;

/**
 * Lo guardado, si se entiende. Un campo que está y no es texto lo invalida entero, como
 * en Fyne (`json.Unmarshal` falla): nunca se abre a medias una carpeta mal guardada.
 */
export function normalizarCarpetaRecordada(crudo: unknown): CarpetaRecordada | null {
  if (!crudo || typeof crudo !== 'object') return null;
  const o = crudo as Record<string, unknown>;
  const campos = ['tipo', 'id', 'rol', 'cuenta', 'carpeta'] as const;
  if (campos.some((k) => o[k] !== undefined && typeof o[k] !== 'string')) return null;
  const texto = (k: (typeof campos)[number]): string => (o[k] as string | undefined) ?? '';
  switch (o.tipo) {
    case 'buzon': {
      const id = texto('id');
      const rol = texto('rol');
      if (!id && !rol) return null;
      return rol ? { tipo: 'buzon', id, rol } : { tipo: 'buzon', id };
    }
    case 'carpeta': {
      const cuenta = texto('cuenta');
      return cuenta ? { tipo: 'carpeta', cuenta, carpeta: texto('carpeta') } : null;
    }
    case 'unificado': {
      const rol = texto('rol');
      return esMezclado(rol) ? { tipo: 'unificado', rol } : null;
    }
    default:
      return null;
  }
}

/** Lo guardado para esa persona y organización; sin almacén, o ilegible, nada. */
export function leerCarpetaRecordada(
  almacen: Almacen | undefined,
  actor: string,
  tenant: string | undefined,
): CarpetaRecordada | null {
  try {
    const crudo = almacen?.getItem(clave(actor, tenant));
    return crudo == null ? null : normalizarCarpetaRecordada(JSON.parse(crudo));
  } catch {
    return null;
  }
}

/** Guarda la carpeta elegida. Sin almacén vale lo que dure la página. */
export function recordarCarpeta(
  almacen: Almacen | undefined,
  actor: string,
  tenant: string | undefined,
  carpeta: CarpetaRecordada,
): void {
  try {
    almacen?.setItem(clave(actor, tenant), JSON.stringify(carpeta));
  } catch {
    /* Sin almacén (el navegador lo niega): se abrirá en Recibidos. */
  }
}

/** Si lo guardado es de las cuentas externas: hay que esperar a su resumen para abrirlo. */
export function esperaALasCuentas(r: CarpetaRecordada | null): boolean {
  return r?.tipo === 'carpeta' || r?.tipo === 'unificado';
}

/**
 * Dónde se abre Mail con lo guardado, las carpetas de Sytue en el orden del lateral y el
 * árbol de buzones (null si el resumen de las cuentas no contestó). Lo que no se puede
 * abrir cae en Recibidos; sin Recibidos, en la primera carpeta; sin carpetas, en nada.
 */
export function aperturaRecordada(
  r: CarpetaRecordada | null,
  buzones: readonly { id: string; role?: string | undefined }[],
  arbol: ArbolDeBuzones | null,
): AperturaCorreo | null {
  if (arbol && r?.tipo === 'unificado') {
    const u = arbol.unificados.find((x) => x.rol === r.rol);
    if (u?.fuentes.some((f) => f.cuenta !== CUENTA_SYTUE)) return r;
  }
  if (arbol && r?.tipo === 'carpeta') {
    const cuenta = arbol.cuentas.find((c) => c.id === r.cuenta);
    if (cuenta?.estado === 'ok' && (!r.carpeta || cuenta.carpetas.some((f) => f.id === r.carpeta)))
      return r;
  }
  // Sin cuentas externas, «Todos los enviados» es la carpeta de Enviados de Sytue.
  const rol = r?.tipo === 'buzon' || r?.tipo === 'unificado' ? r.rol : undefined;
  const propia =
    (r?.tipo === 'buzon' ? buzones.find((b) => b.id === r.id) : undefined) ??
    (rol ? buzones.find((b) => b.role === rol) : undefined) ??
    buzones.find((b) => b.role === 'inbox') ??
    buzones[0];
  return propia ? { tipo: 'buzon', id: propia.id } : null;
}
