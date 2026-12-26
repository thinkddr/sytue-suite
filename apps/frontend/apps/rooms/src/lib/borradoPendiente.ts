/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Deshacer» un borrado: el mensaje espera unos segundos antes de borrarse de verdad.
 *
 * Mientras espera, su sitio dice que SE VA A BORRAR —no que se ha borrado— y ofrece
 * deshacerlo. El plazo corre aunque se cambie de canal. Si se cierra la pestaña antes, el
 * borrado se manda en ese momento (`vaciar`); si ni así sale, al volver el mensaje está en su
 * sitio: nunca se guarda como borrado algo que el servicio no ha borrado.
 *
 * Gemelo en Fyne: borradopendiente.go.
 */
export const PLAZO_BORRADO_MS = 6000;

export interface BorradosPendientes {
  /** Empieza la cuenta atrás de un mensaje; repetirlo no la reinicia. */
  pedir: (id: string) => void;
  /** Lo deja como estaba. Devuelve false si ya había salido. */
  deshacer: (id: string) => boolean;
  /** Manda ya todos los que esperan (se cierra la pestaña). */
  vaciar: () => void;
}

export function borradosPendientes(
  borrar: (id: string) => void,
  alCambiar: (ids: ReadonlySet<string>) => void,
  plazo = PLAZO_BORRADO_MS,
): BorradosPendientes {
  const relojes = new Map<string, ReturnType<typeof setTimeout>>();
  const quitar = (id: string): boolean => {
    const r = relojes.get(id);
    if (r === undefined) return false;
    clearTimeout(r);
    relojes.delete(id);
    return true;
  };
  const cambia = (): void => alCambiar(new Set(relojes.keys()));
  const enviar = (id: string): void => {
    if (!quitar(id)) return;
    // Primero sale y luego se quita de los pendientes: al revés habría un instante en que
    // el mensaje volvería a verse entero.
    borrar(id);
    cambia();
  };
  return {
    pedir(id) {
      if (relojes.has(id)) return;
      relojes.set(
        id,
        setTimeout(() => enviar(id), plazo),
      );
      cambia();
    },
    deshacer(id) {
      const si = quitar(id);
      if (si) cambia();
      return si;
    },
    vaciar() {
      relojes.forEach((_, id) => enviar(id));
    },
  };
}
