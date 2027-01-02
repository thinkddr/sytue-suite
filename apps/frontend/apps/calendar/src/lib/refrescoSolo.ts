/**
 * EL CALENDARIO SE PONE AL DÍA SOLO: lo que se crea, se cambia o se borra en otro
 * aparato, o lo hace otra persona, sale en la vista abierta sin recargar ni tirar de
 * nada. Lo dispara la señal de cambios del Hub (`alCambiarDatos` de @sytue/shell) y, por
 * si alguna no llega (es «best effort»), volver a la pestaña y un latido.
 *
 * Se lee POR DETRÁS: sin esqueleto ni aviso si falla, y solo se cambia lo que haya
 * cambiado. Oculta no pide nada: lo apunta y lo hace al volver. Es el mismo trato que
 * `App.Actualizar` en apps/fyne/calendario/actualizar.go.
 */

/** Cada cuánto se relee aunque nadie avise, y cada cuánto se mira si toca. */
export const LATIDO_DATOS_MS = 5 * 60_000;
const MIRAR_CADA_MS = 60_000;
/** Al volver a la pestaña, desde qué edad se releen los datos. */
export const DATOS_AL_VOLVER_MS = 60_000;
/** Lo que se espera si había algo a medias. */
export const REINTENTO_MS = 1000;

export interface FuenteRefresco {
  /**
   * Relee y pone lo que haya cambiado. `false` si lo leído ya no vale (entretanto se
   * cambió de rango, se guardó algo…): se vuelve a leer. Si rechaza, se queda lo que había.
   */
  leer: () => Promise<boolean>;
  /** Hay otra carga o un guardado a medias: unos datos de antes lo pisarían. */
  ocupada: () => boolean;
  /** Cuándo se leyó lo que se ve (`Date.now()`); 0 si aún no se ha leído nada. */
  leidoEn: () => number;
}

/** Lo que se usa de `document`. */
type Pagina = Pick<Document, 'hidden' | 'addEventListener' | 'removeEventListener'>;

export interface RefrescoSolo {
  pedir: () => void;
  parar: () => void;
}

export function refrescarSolo(fuente: FuenteRefresco, pagina: Pagina = document): RefrescoSolo {
  let parado = false;
  let pendiente = false;
  let enVuelo = false;
  let espera: ReturnType<typeof setTimeout> | null = null;

  // Una sola espera a la vez, lleguen las señales que lleguen.
  const aplazar = () => {
    if (parado) return;
    espera ??= setTimeout(() => {
      espera = null;
      pedir();
    }, REINTENTO_MS);
  };
  const pedir = () => {
    if (parado) return;
    if (pagina.hidden) {
      pendiente = true;
      return;
    }
    if (enVuelo || fuente.ocupada()) {
      aplazar();
      return;
    }
    pendiente = false;
    enVuelo = true;
    void fuente
      .leer()
      // Un fallo se calla: lo vuelve a intentar la señal siguiente o el latido.
      .catch(() => true)
      .then((vale) => {
        enVuelo = false;
        if (!vale) aplazar();
      });
  };
  const siHace = (ms: number) => {
    // Con una carga en marcha ya viene lo de ahora.
    if (!fuente.ocupada() && Date.now() - fuente.leidoEn() >= ms) pedir();
  };
  const alVolver = () => {
    if (pagina.hidden) return;
    if (pendiente) pedir();
    else siHace(DATOS_AL_VOLVER_MS);
  };

  pagina.addEventListener('visibilitychange', alVolver);
  const latido = setInterval(() => {
    if (!pagina.hidden) siHace(LATIDO_DATOS_MS);
  }, MIRAR_CADA_MS);

  return {
    pedir,
    parar: () => {
      parado = true;
      pagina.removeEventListener('visibilitychange', alVolver);
      clearInterval(latido);
      if (espera) clearTimeout(espera);
    },
  };
}

/** `nuevo`, o el MISMO `antes` si dicen lo mismo: así no se repinta por nada. */
export function siCambia<T>(antes: T, nuevo: T): T {
  return JSON.stringify(antes) === JSON.stringify(nuevo) ? antes : nuevo;
}

/**
 * Los eventos recién leídos, conservando la lista de cada calendario que no ha cambiado
 * (y el conjunto entero, si no lo ha hecho ninguno).
 */
export function conservarIguales<T>(
  antes: Record<string, T[]>,
  nuevo: Record<string, T[]>,
): Record<string, T[]> {
  const out: Record<string, T[]> = {};
  let cambia = Object.keys(antes).length !== Object.keys(nuevo).length;
  for (const [url, lista] of Object.entries(nuevo)) {
    const vieja = antes[url];
    out[url] = vieja ? siCambia(vieja, lista) : lista;
    if (out[url] !== vieja) cambia = true;
  }
  return cambia ? out : antes;
}
