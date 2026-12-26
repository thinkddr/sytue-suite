/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL CUERPO DE UNA NOTA COMO MARKDOWN, para «Copiar como Markdown»: títulos, listas con su
 * sangría, tareas, citas, código con su lenguaje, tablas, negrita, cursiva, tachado y
 * enlaces. Es la vuelta de `markdownAHtml`: lo que sale de aquí y se pega en otra nota
 * entra con su formato. Se hace en el cliente porque la nota puede estar cifrada.
 *
 * Lo que Markdown no tiene pierde solo el adorno: un panel es una cita, una sección que se
 * pliega su título en negrita y su contenido, una etiqueta de estado su texto. Una imagen
 * de la nota no tiene dirección fuera de ella: queda su texto alternativo.
 *
 * Espejo de `apps/fyne/apps/notes/a_markdown.go`, con los casos de `testdata/a_markdown.json`.
 */
import type { DefaultTreeAdapterMap } from 'parse5';
import { parseFragment } from './html.js';

type Nodo = DefaultTreeAdapterMap['childNode'];
type Elemento = DefaultTreeAdapterMap['element'];

const esElemento = (n: Nodo): n is Elemento => 'tagName' in n;
const attr = (e: Elemento, k: string): string | undefined =>
  e.attrs.find((a) => a.name === k)?.value;

/** Los elementos que van en bloques propios; el resto es texto de una línea. */
const DE_BLOQUE = new Set(
  'p div h1 h2 h3 h4 h5 h6 blockquote pre ul ol li table details summary hr'.split(' '),
);
const esBloque = (n: Nodo) => esElemento(n) && DE_BLOQUE.has(n.tagName);

const MARCA: Record<string, string | undefined> = {
  b: '**',
  strong: '**',
  i: '*',
  em: '*',
  s: '~~',
  strike: '~~',
  del: '~~',
};

const ES_PALABRA = /[\p{L}\p{N}]/u;

/** Lo que en Markdown se leería como una marca lleva delante la barra; «snake_case», no. */
function escaparTexto(s: string): string {
  const cs = Array.from(s);
  const palabra = (c: string | undefined) => c !== undefined && ES_PALABRA.test(c);
  return cs
    .map((c, i) =>
      '\\`*[]<'.includes(c) || (c === '_' && !(palabra(cs[i - 1]) && palabra(cs[i + 1])))
        ? `\\${c}`
        : c,
    )
    .join('');
}

/** El texto llano de un nodo, con sus saltos (el de un bloque de código). */
function llano(n: Nodo): string {
  if ('value' in n) return n.value;
  if (!esElemento(n)) return '';
  return n.tagName === 'br' ? '\n' : n.childNodes.map(llano).join('');
}

/** Pone la marca alrededor dejando fuera los blancos: `** a**` no es negrita. */
function envolver(marca: string, s: string): string {
  const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(s)!;
  return m[2] ? `${m[1]}${marca}${m[2]}${marca}${m[3]}` : s;
}

function enLinea(nodos: readonly Nodo[]): string {
  return nodos
    .map((n) => {
      if ('value' in n) return escaparTexto(n.value.replace(/[\u00a0\s]+/g, ' '));
      if (!esElemento(n)) return '';
      const dentro = () => enLinea(n.childNodes);
      switch (n.tagName) {
        case 'br':
          return '\n';
        case 'code': {
          const t = llano(n);
          return t ? '`' + t + '`' : '';
        }
        case 'a': {
          const href = attr(n, 'href') ?? '';
          const t = dentro();
          return /^(https?:|mailto:)/i.test(href) && t.trim() ? `[${t.trim()}](${href})` : t;
        }
        case 'img': {
          const alt = (attr(n, 'alt') ?? '').trim();
          return alt ? escaparTexto(`[${alt}]`) : '';
        }
        case 'input':
          return '';
      }
      const marca = MARCA[n.tagName];
      return marca ? envolver(marca, dentro()) : dentro();
    })
    .join('');
}

/** Una línea de texto: sin blancos en las puntas ni alrededor de sus saltos. */
const linea = (nodos: readonly Nodo[]): string =>
  enLinea(nodos)
    .replace(/ *\n */g, '\n')
    .trim();

/** Lo que al principio de una línea sería un título, una lista o una cita, escapado. */
const sinMarcaInicial = (s: string): string =>
  s
    .split('\n')
    .map((l) =>
      l
        .replace(/^(?:#{1,6} |>|[-+] |-{3,}$)/, '\\$&')
        .replace(/^(\d{1,9})([.)] )/, (_, n: string, resto: string) => `${n}\\${resto}`),
    )
    .join('\n');

const sangrar = (s: string, con: string): string =>
  s
    .split('\n')
    .map((l) => (l ? con + l : l))
    .join('\n');

const citar = (s: string): string =>
  s
    .split('\n')
    .map((l) => (l ? `> ${l}` : '>'))
    .join('\n');

/** Las líneas de una lista: cada elemento con su marca y lo de dentro sangrado. */
function lista(ul: Elemento): string {
  const out: string[] = [];
  let n = 0;
  for (const h of ul.childNodes) {
    if (!esElemento(h)) continue;
    if (h.tagName === 'ul' || h.tagName === 'ol') {
      // Una sublista suelta entre elementos, que es como la anida el navegador.
      out.push(sangrar(lista(h), '  '));
      continue;
    }
    if (h.tagName !== 'li') continue;
    n++;
    const marca = ul.tagName === 'ol' ? `${n}. ` : '- ';
    const propio = h.childNodes.filter((x) => !(esElemento(x) && /^(ul|ol)$/.test(x.tagName)));
    const cuerpo = propio.some(esBloque) ? bloques(propio).join('\n') : linea(propio);
    out.push(marca + sangrar(cuerpo, ' '.repeat(marca.length)).trimStart());
    for (const x of h.childNodes)
      if (esElemento(x) && /^(ul|ol)$/.test(x.tagName))
        out.push(sangrar(lista(x), ' '.repeat(marca.length)));
  }
  return out.join('\n');
}

function filasDe(e: Elemento): Elemento[] {
  return e.childNodes.flatMap((h) =>
    !esElemento(h) ? [] : h.tagName === 'tr' ? [h] : h.tagName === 'table' ? [] : filasDe(h),
  );
}

/**
 * Cada `|` de una celda, escapado. En código o en una dirección puede venir ya con una `\`
 * suelta delante, que se comería la nuestra y partiría la celda: se dobla también.
 */
const barrasDeCelda = (s: string): string =>
  s.replace(/(\\*)\|/g, (_, b: string) => b + (b.length % 2 ? '\\\\|' : '\\|'));

/** Una tabla con barras. La primera fila hace de cabecera: Markdown exige una. */
function tabla(e: Elemento): string {
  const filas = filasDe(e).map((f) =>
    f.childNodes
      .filter((c): c is Elemento => esElemento(c) && /^(td|th)$/.test(c.tagName))
      .map((c) => {
        const texto = c.childNodes.some(esBloque)
          ? bloques(c.childNodes).join('\n')
          : linea(c.childNodes);
        return barrasDeCelda(texto).replace(/\n+/g, ' ');
      }),
  );
  const ancho = Math.max(0, ...filas.map((f) => f.length));
  if (!ancho) return '';
  const fila = (f: readonly string[]) =>
    `| ${Array.from({ length: ancho }, (_, i) => f[i] ?? '').join(' | ')} |`;
  return [fila(filas[0]!), `|${' --- |'.repeat(ancho)}`, ...filas.slice(1).map(fila)].join('\n');
}

/** Un bloque de código, con la valla más larga que lo que lleve dentro. */
function codigo(pre: Elemento): string {
  const code = pre.childNodes.find((h): h is Elemento => esElemento(h) && h.tagName === 'code');
  const lenguaje = (code && attr(code, 'data-lenguaje')) ?? '';
  const texto = llano(pre).replace(/\n$/, '');
  let valla = '```';
  while (texto.includes(valla)) valla += '`';
  return `${valla}${lenguaje === 'texto' ? '' : lenguaje}\n${texto}\n${valla}`;
}

function tarea(e: Elemento): string {
  const casilla = e.childNodes.find((h): h is Elemento => esElemento(h) && h.tagName === 'input');
  const hecha = casilla && attr(casilla, 'checked') !== undefined;
  return `- [${hecha ? 'x' : ' '}] ${linea(e.childNodes).replace(/\n/g, ' ')}`.trimEnd();
}

function bloque(e: Elemento): string {
  if (/^h[1-6]$/.test(e.tagName)) {
    const t = linea(e.childNodes).replace(/\n/g, ' ');
    return t && `${'#'.repeat(Number(e.tagName[1]))} ${t}`;
  }
  switch (e.tagName) {
    case 'hr':
      return '---';
    case 'pre':
      return codigo(e);
    case 'ul':
    case 'ol':
      return lista(e);
    case 'table':
      return tabla(e);
    case 'blockquote':
      return citar(bloques(e.childNodes).join('\n\n'));
    case 'summary':
      return envolver('**', linea(e.childNodes));
  }
  if (attr(e, 'class') === 'task-row') return tarea(e);
  if (attr(e, 'data-panel') !== undefined) return citar(bloques(e.childNodes).join('\n\n'));
  return bloques(e.childNodes).join('\n\n');
}

/** Los bloques de unos nodos: lo suelto entre dos bloques es un párrafo. */
function bloques(nodos: readonly Nodo[]): string[] {
  const out: { md: string; tarea: boolean }[] = [];
  let suelto: Nodo[] = [];
  const poner = (md: string, esTarea = false) => {
    if (!md) return;
    const ultimo = out[out.length - 1];
    // Las tareas seguidas son una lista: van en líneas, no en párrafos.
    if (esTarea && ultimo?.tarea) ultimo.md += `\n${md}`;
    else out.push({ md, tarea: esTarea });
  };
  const cerrar = () => {
    poner(sinMarcaInicial(linea(suelto)));
    suelto = [];
  };
  for (const n of nodos) {
    if (!esBloque(n)) {
      suelto.push(n);
      continue;
    }
    cerrar();
    poner(bloque(n as Elemento), attr(n as Elemento, 'class') === 'task-row');
  }
  cerrar();
  return out.map((b) => b.md);
}

/** El HTML de una nota en Markdown. */
export function htmlAMarkdown(html: string): string {
  return bloques(parseFragment(html).childNodes).join('\n\n');
}
