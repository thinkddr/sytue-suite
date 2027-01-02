/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El tamaño de letra que no es uno de los siete peldaños de `execCommand('fontSize')`:
 * se pone a mano sobre el texto elegido. Sin selección se guarda para lo siguiente que se
 * escriba, como en un procesador de textos.
 */

/** Entre estos elementos los espacios son sangría del HTML, no texto. */
const SIN_TEXTO = 'ul,ol,table,thead,tbody,tfoot,tr,colgroup';

/** Los trozos de texto de `rango`, partiendo los nodos de los extremos. */
function textosDe(rango: Range): Text[] {
  const comun = rango.commonAncestorContainer;
  const pasea = document.createTreeWalker(
    comun instanceof Text ? (comun.parentNode ?? comun) : comun,
    NodeFilter.SHOW_TEXT,
  );
  const tramos: { n: Text; desde: number; hasta: number }[] = [];
  for (let n = pasea.nextNode(); n; n = pasea.nextNode()) {
    if (!(n instanceof Text) || !rango.intersectsNode(n)) continue;
    const padre = n.parentElement;
    if (!padre || padre.closest('[contenteditable="false"]')) continue;
    if (n.data.trim() === '' && padre.matches(SIN_TEXTO)) continue;
    const desde = n === rango.startContainer ? rango.startOffset : 0;
    const hasta = n === rango.endContainer ? rango.endOffset : n.length;
    if (desde < hasta) tramos.push({ n, desde, hasta });
  }
  return tramos.map(({ n, desde, hasta }) => {
    if (hasta < n.length) n.splitText(hasta);
    return desde > 0 ? n.splitText(desde) : n;
  });
}

/**
 * Pone `tamano` (un `font-size`) en el texto de `rango` y devuelve el rango de lo cambiado,
 * o null si no había texto. El tamaño va pegado a la letra, así que gana a cualquier otro
 * que venga de fuera.
 */
export function ponerTamano(rango: Range, tamano: string): Range | null {
  const textos = textosDe(rango);
  for (const n of textos) {
    const padre = n.parentElement!;
    if (padre.matches('span,font') && padre.childNodes.length === 1) {
      padre.style.fontSize = tamano;
      continue;
    }
    const span = document.createElement('span');
    span.style.fontSize = tamano;
    n.replaceWith(span);
    span.append(n);
  }
  const [primero, ultimo] = [textos[0], textos[textos.length - 1]];
  if (!primero || !ultimo) return null;
  const r = document.createRange();
  r.setStart(primero, 0);
  r.setEnd(ultimo, ultimo.length);
  return r;
}

/** Lo elegido sin selección, a la espera de la próxima letra. */
let espera: { tamano: string; quitar: () => void } | null = null;

export const tamanoEnEspera = (): string | null => espera?.tamano ?? null;

export function olvidarEspera(): void {
  espera?.quitar();
  espera = null;
}

/** Teclas que llevan el cursor a otro sitio o parten el párrafo: lo elegido ya no vale. */
const SE_VA = /^(?:Arrow|Home|End|Page|Enter|Backspace|Delete|Escape|Tab)/;

/**
 * Guarda `tamano` para lo próximo que se escriba en `root`. `aplicar` recibe el rango de lo
 * recién escrito. Una tilde muerta o un método de entrada llegan por composición: se espera
 * a que acabe.
 */
export function esperarLetra(
  root: HTMLElement,
  tamano: string,
  aplicar: (escrito: Range, tamano: string) => void,
): void {
  olvidarEspera();
  const llega = (texto: string | null): void => {
    olvidarEspera();
    const sel = document.getSelection();
    const cursor = sel && sel.rangeCount > 0 ? sel.getRangeAt(0) : null;
    const n = cursor?.startContainer;
    if (!texto || !cursor || !(n instanceof Text) || !root.contains(n)) return;
    if (cursor.startOffset < texto.length) return;
    const escrito = document.createRange();
    escrito.setStart(n, cursor.startOffset - texto.length);
    escrito.setEnd(n, cursor.startOffset);
    aplicar(escrito, tamano);
  };
  const alEscribir = (e: Event): void => {
    const { inputType, data, isComposing } = e as InputEvent;
    if (isComposing || inputType === 'insertCompositionText') return;
    llega(inputType === 'insertText' ? data : null);
  };
  const alComponer = (e: Event): void => llega((e as CompositionEvent).data);
  const alTeclear = (e: KeyboardEvent): void => {
    if (SE_VA.test(e.key)) olvidarEspera();
  };
  root.addEventListener('input', alEscribir);
  root.addEventListener('compositionend', alComponer);
  root.addEventListener('keydown', alTeclear);
  root.addEventListener('pointerdown', olvidarEspera);
  espera = {
    tamano,
    quitar: () => {
      root.removeEventListener('input', alEscribir);
      root.removeEventListener('compositionend', alComponer);
      root.removeEventListener('keydown', alTeclear);
      root.removeEventListener('pointerdown', olvidarEspera);
    },
  };
}
