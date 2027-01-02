/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Leer en voz alta» de Docus (Revisar): desde el cursor hasta el final, marcando la frase que se
 * oye, con sus mandos en una franja. La voz es la de CertiPDF (`voz/lectura.tsx`). No se leen los
 * encabezados, las notas ni lo tachado del control de cambios. Fyne: `editor/docus/voz.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import { useToast, useUltimo } from '@sytue/ui';
import { FranjaDeLectura, useLectura } from '../voz/lectura';
import { getEditorRoot } from './canvas/exec';
import { FUERA_DEL_TEXTO } from './canvas/lineas';
import { parrafosDe, rangoDe, type Parrafo } from './canvas/parrafos';
import { setEditorHighlight } from './resaltado';
import { HIT_BG, HIT_INK } from './sheets/search';
import type { EditorContext } from './types';

const MARCA = 'sytue-voz';
const FUERA = `del[data-track],svg,${FUERA_DEL_TEXTO}`;

/** Los párrafos que se leen, y el del cursor con su letra; sin nada detrás de él, el primero. */
export function loQueSeLee(root: HTMLElement): {
  parrafos: Parrafo[];
  desde: number;
  letra: number;
} {
  const parrafos = [...parrafosDe(root, FUERA)].filter((p) => p.texto.trim() !== '');
  const sel = document.getSelection();
  const cursor = sel?.rangeCount ? sel.getRangeAt(0).cloneRange() : null;
  if (!cursor || !root.contains(cursor.startContainer)) return { parrafos, desde: 0, letra: 0 };
  cursor.collapse(true);
  // El primero que acaba detrás del cursor.
  const desde = parrafos.findIndex((p) => {
    const { n, largo } = p.piezas.at(-1)!;
    return cursor.comparePoint(n, n instanceof Text ? largo : 0) > 0;
  });
  const suya = parrafos[desde]?.piezas.find((x) => x.n === cursor.startContainer);
  return { parrafos, desde: Math.max(desde, 0), letra: suya ? suya.en + cursor.startOffset : 0 };
}

/** Marca el trozo que se dice y lo deja a la vista; si el párrafo ya no es el que se leyó, nada. */
function marcar(p: Parrafo | undefined, desde: number, hasta: number): void {
  const igual = p?.piezas.every(
    ({ n, en, largo }) =>
      n.isConnected && (!(n instanceof Text) || n.data === p.texto.slice(en, en + largo)),
  );
  if (!p || !igual) {
    setEditorHighlight(MARCA, []);
    return;
  }
  const rango = rangoDe(p, desde, hasta);
  setEditorHighlight(MARCA, [rango]);
  const el = rango.startContainer.parentElement;
  let vista = el;
  while (vista && !/auto|scroll/.test(getComputedStyle(vista).overflowY))
    vista = vista.parentElement;
  const [caja, hueco] = [rango.getBoundingClientRect(), vista?.getBoundingClientRect()];
  if (hueco && caja.top >= hueco.top && caja.bottom <= hueco.bottom) return;
  el?.scrollIntoView({
    block: 'center',
    behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
  });
}

/** Está puesta mientras se lee: empieza al montarse y se quita sola al acabar. */
export function LecturaDeDocus({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t, locale } = ctx;
  const toast = useToast();
  const parrafos = useRef<Parrafo[]>([]);
  const lectura = useLectura({
    t,
    locale,
    declarado: ctx.pageSetup.lang,
    onTextos: () => {
      const root = getEditorRoot();
      if (!root) return Promise.resolve({ textos: [], desde: 0 });
      const lo = loQueSeLee(root);
      parrafos.current = lo.parrafos;
      return Promise.resolve({ ...lo, textos: lo.parrafos.map((p) => p.texto) });
    },
    onDice: (n, trozo) => marcar(parrafos.current[n], trozo.desde, trozo.hasta),
    onAviso: (title) => {
      toast.notify({ tone: 'danger', title });
      ctx.setUi({ leyendo: false });
    },
  });
  const { leyendo } = lectura;
  const empezar = useUltimo(lectura.alternar);
  const cerrar = useUltimo(() => ctx.setUi({ leyendo: false }));
  const empezada = useRef(false);
  useEffect(() => {
    if (!empezada.current) empezar.current();
    else if (!leyendo) cerrar.current();
    empezada.current = true;
  }, [leyendo, empezar, cerrar]);
  useEffect(() => () => void setEditorHighlight(MARCA, []), []);
  return (
    <>
      <style>{`::highlight(${MARCA}) { background-color: ${HIT_BG}; color: ${HIT_INK}; }`}</style>
      {leyendo && (
        <FranjaDeLectura
          t={t}
          locale={locale}
          lectura={lectura}
          saltos={[t('speak.previous'), t('speak.next')]}
        />
      )}
    </>
  );
}
