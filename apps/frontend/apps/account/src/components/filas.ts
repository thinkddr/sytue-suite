/*
 * La receta de las listas de Mi cuenta, una vez: sesiones, dispositivos, actividad,
 * llaves de acceso y contraseñas de aplicación son la misma lista de datos —un
 * nombre, una línea de detalle y, a la derecha, lo que se puede hacer con ella—.
 *
 * Iban separadas solo por aire (`gap-2` en unas, `gap-3` en otras) y, sin puntero
 * que las recorra, dos filas de dos líneas se leían como cuatro líneas sueltas. Son
 * listas de datos: llevan filete entre filas (design.md §2.5.1).
 */

/** La lista: una columna con un filete entre fila y fila. */
export const LISTA = 'divide-border-subtle flex flex-col divide-y';

/** Una fila: el aire lo pone ella (el filete va pegado a la caja), sin sobrante en los extremos. */
export const FILA = 'py-2.5 first:pt-0 last:pb-0';

/**
 * Fila con acciones a la derecha. `flex-wrap`: en un teléfono el texto y dos botones
 * no caben en una línea, y encogiendo el texto la fecha se partía en cinco renglones
 * de 90 px; así las acciones bajan a su renglón y el texto usa el ancho entero.
 */
export const FILA_CON_ACCIONES = `${FILA} flex flex-wrap items-center justify-between gap-x-3 gap-y-1`;

/** El texto de una fila con acciones: no baja de 12rem antes de mandar las acciones abajo. */
export const TEXTO_DE_FILA = 'min-w-0 flex-1 basis-48';

/**
 * El título de una parte de una tarjeta («Contraseña», «Verificación en dos pasos»).
 * Pesa más que los rótulos de los campos que agrupa (`sm`/600) y menos que el título
 * de la tarjeta (`lg`/600): iba en `text-sm font-medium`, por debajo de sus campos.
 */
export const SUBTITULO = 'text-base font-semibold';
