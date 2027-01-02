/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de esquema de Diapos: el texto de cada diapositiva, uno debajo de otro, en lugar de
 * las miniaturas. Aquí van el teclado y el cursor; qué le pasa al HTML de cada caja, en
 * esquema.ts.
 *
 * El tabulador sube y baja de nivel, así que para salir del campo con el teclado hay que pulsar
 * antes Esc: lo dice la nota de arriba, que además describe cada campo a un lector de pantalla.
 */
import type { JSX } from 'preact';
import { useId, useLayoutEffect, useRef } from 'preact/hooks';
import { useT } from '../context';
import type { Slide, SlideBox } from '../types';
import { textoDeHtml } from './buscar';
import { tituloDeDiapositiva } from './cast';
import {
  ascender,
  borrarSiVacia,
  cajasDeEsquema,
  degradar,
  escribirEnEsquema,
  leerValor,
  MAX_NIVEL,
  partirDiapo,
  renglonesDe,
  SALTO,
  valorDe,
} from './esquema';

const CAMPO =
  'field-sizing-content text-text placeholder:text-text-subtle hover:bg-bg-subtle sytue-focus-ring block w-full resize-none leading-normal rounded-sm bg-transparent px-1.5 py-1 break-words [tab-size:3] transition-colors motion-reduce:transition-none pointer-coarse:min-h-[max(44px,2.75rem)]';

/** Escribe en el campo como si se tecleara, para que Ctrl+Z del navegador lo deshaga. */
function teclear(campo: HTMLTextAreaElement, texto: string): void {
  if (typeof document.execCommand === 'function') {
    if (document.execCommand(texto === '' ? 'delete' : 'insertText', false, texto)) return;
  }
  campo.setRangeText(texto, campo.selectionStart, campo.selectionEnd, 'end');
  campo.dispatchEvent(new Event('input', { bubbles: true }));
}

const lineaEn = (valor: string, pos: number): number => valor.slice(0, pos).split('\n').length - 1;

/** Baja (`+1`) o sube (`-1`) de nivel los renglones elegidos. */
function cambiarNivel(campo: HTMLTextAreaElement, paso: 1 | -1): void {
  const { value, selectionStart: a, selectionEnd: b } = campo;
  const rs = leerValor(value);
  const [desde, hasta] = [lineaEn(value, a), lineaEn(value, b)];
  const inicio = value.lastIndexOf('\n', a - 1) + 1;
  const fin = value.indexOf('\n', b) < 0 ? value.length : value.indexOf('\n', b);
  let primero = 0;
  let total = 0;
  const lineas = value.slice(inicio, fin).split('\n');
  const nuevas = lineas.map((l, k) => {
    const i = desde + k;
    const r = rs[i]!;
    // Nadie baja más de un nivel por debajo del de arriba.
    const tope = Math.min(MAX_NIVEL, (rs[i - 1]?.nivel ?? 0) + 1);
    const nivel =
      paso > 0 ? Math.max(r.nivel, Math.min(tope, r.nivel + 1)) : Math.max(0, r.nivel - 1);
    const d = nivel - r.nivel;
    if (d === 0) return l;
    r.nivel = nivel;
    if (i === desde) primero = d;
    total += d;
    return d > 0 ? `\t${l}` : l.slice(1);
  });
  if (total === 0) return;
  campo.setSelectionRange(inicio, fin);
  teclear(campo, nuevas.join('\n'));
  const nuevoA = Math.max(inicio, a + primero);
  campo.setSelectionRange(nuevoA, hasta === desde ? Math.max(nuevoA, b + primero) : b + total);
}

interface Foco {
  slide: string;
  /** La caja; sin ella, el primer campo de la diapositiva. */
  caja?: string | undefined;
  pos: 'inicio' | 'fin';
}

export function EsquemaPanel(p: {
  slides: readonly Slide[];
  activa: number;
  soloLectura: boolean;
  /** Una diapositiva recién creada, con el diseño que le toca detrás de la `i`. */
  nuevaTras: (i: number) => Slide;
  onCambio: (slides: Slide[], activa: number, grupo?: string) => void;
  onIr: (i: number) => void;
  onMover: (de: number, a: number) => void;
}): JSX.Element {
  const t = useT();
  const nota = useId();
  const panel = useRef<HTMLDivElement>(null);
  const foco = useRef<Foco | null>(null);
  // Esc: el siguiente Tabulador es el del navegador y sale del campo.
  const suelto = useRef(false);
  const { slides } = p;

  const enfocar = (f: Foco): boolean => {
    const de = [...(panel.current?.querySelectorAll('textarea') ?? [])].filter(
      (x) => x.dataset['slide'] === f.slide,
    );
    const campo = de.find((x) => x.dataset['caja'] === f.caja) ?? de[0];
    if (!campo) return false;
    campo.focus();
    const pos = f.pos === 'inicio' ? 0 : campo.value.length;
    campo.setSelectionRange(pos, pos);
    return true;
  };
  // El campo de una diapositiva nueva no existe hasta que se pinta.
  useLayoutEffect(() => {
    if (foco.current && enfocar(foco.current)) foco.current = null;
  });

  const cambiar = (nuevas: Slide[] | null, f: Foco): void => {
    if (!nuevas) return;
    foco.current = f;
    p.onCambio(
      nuevas,
      nuevas.findIndex((s) => s.id === f.slide),
    );
  };

  const alPulsar = (e: KeyboardEvent, i: number, caja: SlideBox, esTitulo: boolean): void => {
    const campo = e.currentTarget as HTMLTextAreaElement;
    const { value, selectionStart: a, selectionEnd: b } = campo;
    const libre = suelto.current;
    suelto.current = e.key === 'Escape' || (libre && e.key === 'Shift');
    if (e.isComposing || p.soloLectura) return;
    const nuevaCon = (crear: (nueva: Slide) => Slide[] | null, enLaNueva = true): void => {
      const nueva = p.nuevaTras(i);
      cambiar(crear(nueva), { slide: enLaNueva ? nueva.id : slides[i]!.id, pos: 'inicio' });
    };
    if (e.key === 'Enter') {
      e.preventDefault();
      const cuerpo = cajasDeEsquema(slides[i]!).resto[0];
      if (e.shiftKey) teclear(campo, SALTO);
      else if (e.ctrlKey || e.metaKey) {
        // Del título al texto, y del texto a una diapositiva nueva, como en PowerPoint.
        if (esTitulo && cuerpo) enfocar({ slide: slides[i]!.id, caja: cuerpo.id, pos: 'fin' });
        else nuevaCon((n) => partirDiapo(slides, i, caja.id, value, '', n));
      } else if (esTitulo) {
        const [antes, despues] = [value.slice(0, a), value.slice(b)];
        nuevaCon(
          (n) => partirDiapo(slides, i, caja.id, antes, despues, n),
          antes !== '' || despues === '',
        );
      } else teclear(campo, `\n${'\t'.repeat(leerValor(value)[lineaEn(value, a)]!.nivel)}`);
      return;
    }
    if (e.key === 'Tab' && !libre && !e.ctrlKey && !e.metaKey && !e.altKey) {
      if (esTitulo && e.shiftKey) return;
      e.preventDefault();
      const linea = lineaEn(value, a);
      const previa = slides[i - 1];
      if (!esTitulo && !e.shiftKey) cambiarNivel(campo, 1);
      else if (!esTitulo && leerValor(value)[linea]!.nivel > 0) cambiarNivel(campo, -1);
      else if (!esTitulo) nuevaCon((n) => ascender(slides, i, caja.id, linea, n));
      else if (previa) {
        const destino = cajasDeEsquema(previa).resto.at(-1)?.id;
        cambiar(degradar(slides, i), { slide: previa.id, caja: destino, pos: 'fin' });
      }
      return;
    }
    if (e.key === 'Backspace' && esTitulo && value === '') {
      const out = borrarSiVacia(slides, i);
      if (!out) return;
      e.preventDefault();
      const otra = out[Math.max(0, i - 1)]!;
      const { titulo, resto } = cajasDeEsquema(otra);
      cambiar(
        out,
        i > 0
          ? { slide: otra.id, caja: (resto.at(-1) ?? titulo)?.id, pos: 'fin' }
          : { slide: otra.id, pos: 'inicio' },
      );
      return;
    }
    // Las flechas siguen por el campo de al lado cuando este se acaba.
    const paso =
      e.key === 'ArrowDown' && a === value.length ? 1 : e.key === 'ArrowUp' && b === 0 ? -1 : 0;
    if (paso === 0 || e.shiftKey || e.ctrlKey || e.metaKey || e.altKey) return;
    const campos = [...panel.current!.querySelectorAll('textarea')];
    const otro = campos[campos.indexOf(campo) + paso];
    if (!otro) return;
    e.preventDefault();
    otro.focus();
    const pos = paso > 0 ? 0 : otro.value.length;
    otro.setSelectionRange(pos, pos);
  };

  const campo = (i: number, b: SlideBox, esTitulo: boolean): JSX.Element => {
    const rs = renglonesDe(b.html);
    // Una caja con una tabla o una cita se lee aquí y se escribe en la diapositiva.
    if (!rs)
      return (
        <p key={b.id} class="text-text-muted px-1.5 py-1 text-xs whitespace-pre-line">
          {textoDeHtml(b.html).trim()}
        </p>
      );
    const valor = valorDe(rs);
    return (
      <textarea
        key={b.id}
        data-slide={slides[i]!.id}
        data-caja={b.id}
        rows={Math.max(1, rs.length)}
        class={`${CAMPO} ${esTitulo ? 'text-sm font-semibold' : 'text-xs'}`}
        value={valor}
        readOnly={p.soloLectura}
        placeholder={t(esTitulo ? 'slides.placeholder.title' : 'slides.placeholder.body')}
        aria-label={`${t('slides.number', { n: i + 1 })}: ${t(esTitulo ? 'slides.layout.title' : 'slides.textBox')}`}
        aria-describedby={p.soloLectura ? undefined : nota}
        onFocus={() => {
          suelto.current = false;
          if (i !== p.activa) p.onIr(i);
        }}
        onKeyDown={(e) => alPulsar(e, i, b, esTitulo)}
        onInput={(e) =>
          p.onCambio(
            escribirEnEsquema(slides, i, b.id, e.currentTarget.value),
            i,
            `esquema:${slides[i]!.id}:${b.id}`,
          )
        }
      />
    );
  };

  return (
    <div ref={panel} class="w-full" data-esquema>
      {!p.soloLectura && (
        <p id={nota} class="text-text-muted text-2xs px-1.5 pb-2 max-md:hidden">
          {t('slides.outline.hint')}
        </p>
      )}
      <ol class="flex flex-col gap-1" aria-label={t('slides.outline.view')}>
        {slides.map((s, i) => {
          const { titulo, resto } = cajasDeEsquema(s);
          return (
            <li
              key={s.id}
              class={`flex gap-1 rounded-sm border-s-2 ps-1 ${i === p.activa ? 'border-accent' : 'border-transparent'}`}
            >
              <button
                type="button"
                class={`text-text-muted hover:text-text sytue-focus-ring h-7 min-w-7 shrink-0 rounded-sm text-xs tabular-nums pointer-coarse:min-h-[max(44px,2.75rem)] ${s.hidden ? 'line-through' : ''}`}
                aria-label={[
                  t(s.hidden ? 'slides.aria.slideOfHidden' : 'slides.aria.slideOf', {
                    n: i + 1,
                    total: slides.length,
                  }),
                  tituloDeDiapositiva(s),
                ]
                  .filter(Boolean)
                  .join('. ')}
                aria-current={i === p.activa ? 'true' : undefined}
                onClick={() => p.onIr(i)}
                onKeyDown={(e) => {
                  if (!(e.ctrlKey || e.metaKey) || !e.shiftKey || p.soloLectura) return;
                  const a = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1;
                  if (a < 0 || a >= slides.length) return;
                  e.preventDefault();
                  p.onMover(i, a);
                }}
              >
                {i + 1}
              </button>
              <div class="min-w-0 flex-1">
                {titulo && campo(i, titulo, true)}
                {resto.map((b) => campo(i, b, false))}
              </div>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
