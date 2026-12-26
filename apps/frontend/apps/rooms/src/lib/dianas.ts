/**
 * Las dianas de 44 px con el dedo de lo que no se ensancha a la vista. El control se ve
 * igual y crece por fuera, sobre lo que no se pulsa: así un enlace en mitad de un aviso
 * o una reacción bajo un mensaje no abren hueco en la línea que los contiene.
 */

/** Un botón que parece un enlace («Reintentar», «Ver el hilo»), en `text-xs` o `text-sm`. */
export const DIANA_DE_ENLACE =
  "pointer-coarse:relative pointer-coarse:after:absolute pointer-coarse:after:-inset-x-1.5 pointer-coarse:after:-inset-y-3.5 pointer-coarse:after:content-['']";

/**
 * La tira bajo el texto de un mensaje —reacciones, «N respuestas», «Siguiendo»— y lo que
 * se pulsa en ella: cada pieza se VE de 36 y llega a 44 con el aire de la propia tira. Por
 * eso ahí los renglones se separan 8: con menos, dos dianas se pisarían.
 */
export const TIRA_BAJO_EL_TEXTO =
  'mt-1 flex flex-wrap items-center gap-1 pointer-coarse:my-1 pointer-coarse:min-h-[max(36px,2.25rem)] pointer-coarse:gap-y-[max(8px,0.5rem)]';
export const DIANA_DE_LA_TIRA =
  "pointer-coarse:relative pointer-coarse:min-h-[max(36px,2.25rem)] pointer-coarse:after:absolute pointer-coarse:after:inset-x-0 pointer-coarse:after:-inset-y-[max(4px,0.25rem)] pointer-coarse:after:content-['']";

/**
 * Los iconos de la cabecera del canal. El ancho de 44 se guarda para donde hay sitio: en
 * una tableta en vertical son ocho en fila y dejarían el nombre del canal en nada.
 */
export const DIANA_DE_CABECERA =
  'pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:max-md:min-w-[max(44px,2.75rem)] pointer-coarse:lg:min-w-[max(44px,2.75rem)]';
