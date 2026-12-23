/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El campo en que se escribe un texto de la página, encima de donde estaba pintado y tan
 * parecido como se pueda: el cuerpo, el interlineado, la alineación, el giro y por dónde se
 * parten los renglones.
 */
import type { CSSProperties } from 'preact';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import { executeEditingCommand } from '@sytue/ui/browser/editing';
import type { docsT } from '../i18n';
import type { Pagina } from './api';
import {
  baseDelRenglon,
  esconder,
  familiaDe,
  fondoPara,
  hastaElBorde,
  medidasDe,
  renglonesDe,
  SIN_MEDIR,
  sitioDe,
  vaSuelto,
} from './letraDePagina';
import {
  cuantos,
  letrasEn,
  SOBRE_LA_BASE,
  type Alinear,
  type Borrador,
  type Textos,
} from './textosDePagina';
import { leerEscrito, ponerEscrito, seleccionar, seleccionDe } from './textoEscrito';
import { useVista } from './vista';
import { enPapel } from './visor';

const LADO: Record<Alinear, { texto: 'left' | 'center' | 'right' | 'justify'; caja: string }> = {
  izquierda: { texto: 'left', caja: 'flex-start' },
  centro: { texto: 'center', caja: 'center' },
  derecha: { texto: 'right', caja: 'flex-end' },
  justificado: { texto: 'justify', caja: 'flex-start' },
};

/** La sangría de cada párrafo; donde no se sabe hacer, la del primero. */
const CADA_PARRAFO =
  typeof CSS !== 'undefined' && CSS.supports?.('text-indent', '1px each-line') ? ' each-line' : '';

export function EditorDeTexto(p: {
  pagina: Pagina;
  zoom: number;
  /** El dibujo de la página, que se vuelve a pintar tras guardar. */
  svg: string | undefined;
  borrador: Borrador;
  textos: Textos;
  onSeleccion: (parte: [number, number]) => void;
  /** Negrita o cursiva, con el teclado. */
  onAlternar: (cual: 'negrita' | 'cursiva') => void;
  /** Lo que mide ahora, en puntos. */
  onMedir: (ancho: number, alto: number) => void;
  t: ReturnType<typeof docsT>;
}) {
  const { pagina, zoom, borrador, textos, onSeleccion, t } = p;
  const { bloque, clave, version } = borrador;
  const fuera = useRef<HTMLDivElement>(null);
  const campo = useRef<HTMLDivElement>(null);
  const [medidas, setMedidas] = useState(SIN_MEDIR);
  const [tapa, setTapa] = useState(false);
  const modo = useVista()?.modo ?? 'normal';

  const dibujo = () =>
    fuera.current?.closest('[data-pagina]')?.querySelector('[data-dibujo] > svg') ?? null;
  const medir = () => {
    const el = campo.current;
    if (el) p.onMedir(el.offsetWidth / zoom, el.offsetHeight / zoom);
  };

  // Lo pintado no se ve mientras se escribe encima, tampoco al volver a pintarse.
  useLayoutEffect(() => {
    const d = dibujo();
    if (!d || !bloque.id) return;
    const { bien, volver } = esconder(d, pagina, bloque);
    setTapa(!bien);
    return volver;
  }, [p.svg, bloque, pagina]);

  useLayoutEffect(() => {
    const el = campo.current!;
    // Donde no hay «solo texto», el valor no vale y no se podría escribir.
    if (el.contentEditable !== 'plaintext-only') el.contentEditable = 'true';
    const d = dibujo();
    let suyas = medidas;
    if (version === 0 && d && bloque.id) {
      suyas = medidasDe(d, pagina, bloque);
      setMedidas(suyas);
    }
    const escrito = textos.escrito();
    ponerEscrito(el, escrito, suyas, (c) => enPapel(c, modo));
    medir();
    // Con el teclado en la barra se sigue en ella: puede venir otro cambio.
    if (document.activeElement?.closest('[data-opciones-en-pagina]')) return;
    el.focus({ preventScroll: bloque.id !== '' });
    if (version > 0) seleccionar(el, ...ultima.current);
    else if (!alPunto(el, borrador.punto)) seleccionar(el, Infinity, Infinity);
    // Al abrirlo y cada vez que cambia sin teclear: el texto es del campo, no de Preact, y
    // volver a ponerlo por otra cosa se llevaría lo que se está escribiendo.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [clave, version]);

  // Los renglones se parten por donde estaban partidos: si salen más o menos, se aprieta o se
  // separa un poco hasta que son los mismos.
  useLayoutEffect(() => {
    if (version === 0 && bloque.id && !vaSuelto(bloque))
      cuadrar(campo.current!, renglonesDe(bloque), bloque.interlineado * zoom);
    medir();
    // Una vez, al abrirlo: después los renglones son los que salgan de lo que se escriba.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [medidas]);

  const ultima = useRef<[number, number]>([0, 0]);
  useLayoutEffect(() => {
    const mirar = () => {
      // La que cuenta es la que se hizo al escribir, también cuando el foco va a la barra.
      const s = document.activeElement === campo.current && seleccionDe(campo.current!);
      if (!s) return;
      ultima.current = s;
      onSeleccion(s);
    };
    document.addEventListener('selectionchange', mirar);
    return () => document.removeEventListener('selectionchange', mirar);
  }, [onSeleccion]);

  const alEscribir = () => {
    textos.anotar(leerEscrito(campo.current!, bloque));
    medir();
  };
  const insertar = (texto: string) => {
    executeEditingCommand('insertText', texto);
  };

  /** Intro en una lista empieza el siguiente punto; en uno vacío, la acaba. */
  const otroPunto = (e: InputEvent) => {
    if (e.inputType !== 'insertParagraph' && e.inputType !== 'insertLineBreak') return;
    const el = campo.current!;
    const [desde] = seleccionDe(el) ?? [0];
    const hasta = letrasEn(leerEscrito(el, bloque).texto).slice(0, desde).join('');
    const parrafo = hasta.slice(hasta.lastIndexOf('\n') + 1);
    const marca = /^(\S{1,6})\t/.exec(parrafo);
    if (!marca) return;
    e.preventDefault();
    if (parrafo === marca[0]) {
      seleccionar(el, desde - cuantos(parrafo), desde);
      executeEditingCommand('delete');
    } else insertar(`\n${siguiente(marca[1]!)}\t`);
  };

  // `onBeforeInput` de Preact solo vale donde el elemento tiene `onbeforeinput`.
  useLayoutEffect(() => {
    const el = campo.current!;
    el.addEventListener('beforeinput', otroPunto);
    return () => el.removeEventListener('beforeinput', otroPunto);
  });

  const alPulsarTecla = (e: KeyboardEvent) => {
    if (e.isComposing) return;
    const con = e.ctrlKey || e.metaKey;
    if (e.key === 'Escape') textos.cancelar();
    else if (con && e.key === 'Enter') void textos.cerrar();
    else if (con && e.key.toLowerCase() === 'b') p.onAlternar('negrita');
    else if (con && e.key.toLowerCase() === 'i') p.onAlternar('cursiva');
    else return;
    e.preventDefault();
    e.stopPropagation(); // Escape soltaría además la herramienta
  };

  const s = sitioDe(pagina, bloque);
  const nuevo = bloque.id === '';
  const suelto = vaSuelto(bloque);
  const cabe = hastaElBorde(pagina, s, bloque.tamano);
  const lado = LADO[bloque.alinear];
  const px = (puntos: number) => `${puntos * zoom}px`;
  const columna = s.ancho || (Number.isFinite(cabe) ? cabe : 4 * bloque.tamano);
  // Un pelo más: el renglón más largo de los que ya están mide justo lo que la columna.
  const ancho = px(columna + (nuevo ? 0 : 0.3));
  const { primero, resto } = medidas;
  const deCampo: CSSProperties = {
    '--punto': px(1),
    marginTop: px(SOBRE_LA_BASE * bloque.tamano - baseDelRenglon(bloque, bloque.interlineado)),
    ...(suelto
      ? {
          width: 'max-content',
          minWidth: nuevo ? px(bloque.tamano) : ancho,
          ...(Number.isFinite(cabe) ? { maxWidth: px(Math.max(cabe, s.ancho + 0.3)) } : {}),
        }
      : { width: ancho }),
    fontFamily: familiaDe(bloque),
    fontSize: px(bloque.tamano),
    fontWeight: bloque.negrita ? 700 : 400,
    fontStyle: bloque.cursiva ? 'italic' : 'normal',
    lineHeight: px(bloque.interlineado),
    color: enPapel(bloque.color ?? '#000000', modo),
    textAlign: lado.texto,
    paddingLeft: px(resto),
    textIndent: `${(primero - resto) * zoom}px${CADA_PARRAFO}`,
    // El texto de una lista empieza donde los renglones que siguen.
    ...(resto > primero ? { tabSize: px(resto - primero) } : {}),
    ...(tapa ? { backgroundColor: enPapel(fondoPara(bloque.color), modo) } : {}),
  };

  return (
    <div
      ref={fuera}
      class="absolute z-10 flex items-start"
      data-se-elige
      style={{
        left: px(s.x),
        top: px(s.y),
        width: px(s.ancho),
        justifyContent: lado.caja,
        transformOrigin: '0 0',
        transform: `matrix(${s.cos},${s.sen},${-s.sen},${s.cos},0,0)`,
      }}
    >
      <div
        ref={campo}
        contentEditable="plaintext-only"
        role="textbox"
        tabIndex={0}
        aria-multiline="true"
        aria-label={nuevo ? t('pdf.block.new') : t('pdf.block.name', { text: bloque.texto })}
        dir="ltr"
        translate={false}
        spellcheck
        data-escribiendo
        class="outline-accent box-border flex-none [overflow-wrap:break-word] whitespace-pre-wrap outline-1 outline-dashed [text-rendering:geometricPrecision]"
        style={deCampo}
        onInput={alEscribir}
        // Pegado entra el texto, sin la letra que trajera.
        onPaste={(e) => {
          e.preventDefault();
          insertar(e.clipboardData?.getData('text/plain').replace(/\r\n?/g, '\n') ?? '');
        }}
        onKeyDown={alPulsarTecla}
      />
    </div>
  );
}

/** Pone el cursor donde se ha pulsado; falso si no cae en el campo. */
function alPunto(el: HTMLElement, punto: Borrador['punto']): boolean {
  if (!punto) return false;
  const p = document.caretPositionFromPoint?.(punto.x, punto.y);
  const r = p ? null : document.caretRangeFromPoint?.(punto.x, punto.y);
  const nodo = p?.offsetNode ?? r?.startContainer;
  if (!nodo || !el.contains(nodo)) return false;
  document.getSelection()?.collapse(nodo, p?.offset ?? r?.startOffset ?? 0);
  return true;
}

/** El punto que sigue a ese en una lista: «3.» tras «2.», y el mismo si no lleva número. */
export const siguiente = (marca: string): string =>
  marca.replace(/\d+(?=\D*$)/, (n) => String(Number(n) + 1));

function cuadrar(el: HTMLElement, renglones: number, alto: number): void {
  el.style.removeProperty('word-spacing');
  el.style.removeProperty('--junto');
  const salen = () => Math.round(el.offsetHeight / alto);
  const sobran = salen() - renglones;
  if (sobran === 0 || el.offsetHeight === 0) return;
  const hacia = sobran > 0 ? -1 : 1;
  // Primero los espacios, que es lo que encoge el motor en un renglón justificado.
  for (const [espacio, letra] of [
    [0.03, 0],
    [0.06, 0],
    [0.08, 0.004],
    [0.08, 0.008],
    [0.08, 0.014],
    [0.08, 0.02],
  ] as const) {
    el.style.wordSpacing = `${hacia * espacio}em`;
    el.style.setProperty('--junto', `${hacia * letra}em`);
    if (salen() === renglones) return;
  }
  el.style.removeProperty('word-spacing');
  el.style.removeProperty('--junto');
}
