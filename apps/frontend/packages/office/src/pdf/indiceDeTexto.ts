/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Índice invertido de texto completo sobre varios PDF, espejo exacto de `IndiceDeTexto`
 * (`apps/nucleo/pdf/pdfindicetexto.go`):
 *
 * - Plegado NFD sin diacríticos y en minúsculas vía `plegar` y `rangos` de `@sytue/i18n`
 *   (misma regla que `apps/nucleo/buscar`).
 * - Consultas con varios términos (AND), frases entre comillas (`"…"`), distinción de
 *   mayúsculas (`distinguirMayusculas`) y palabra completa (`palabraCompleta`).
 * - Actualización incremental por `(ruta, huella)` omitiendo los ficheros que no cambiaron,
 *   y purga de los ausentes.
 * - Serialización JSON compatible byte a byte con Go (`version: 1`) y persistencia en
 *   IndexedDB (con respaldo en memoria; en modo bóveda, solo memoria para que ningún texto
 *   descifrado toque el disco del navegador).
 */
import { plegar, rangos } from '@sytue/i18n';

/** Versión vigente del formato serializado (`VersionIndiceDeTexto` en Go). */
export const VERSION_INDICE_DE_TEXTO = 1;

/** Longitud máxima de un extracto devuelto por `buscar` (`maxRunasExtractoIndice`). */
export const MAX_RUNAS_EXTRACTO_INDICE = 140;

export interface DocIndexado {
  ruta: string;
  nombre: string;
  huella: string;
  paginas: number;
  textos: string[];
}

export interface PosteoIndice {
  /** Índice del documento en `documentos`. */
  d: number;
  /** Número de página 0-based. */
  p: number;
  /** Frecuencia del término en esa página. */
  f: number;
}

export interface IndiceSerializado {
  version: number;
  documentos: DocIndexado[];
  terminos: Record<string, PosteoIndice[]>;
}

export interface OpcionesBusquedaIndice {
  distinguirMayusculas?: boolean;
  palabraCompleta?: boolean;
  limite?: number;
}

export interface CoincidenciaIndice {
  /** Página 0-based. */
  pagina: number;
  ocurrencias: number;
  extracto: string;
}

export interface ResultadoIndice {
  ruta: string;
  nombre: string;
  total: number;
  coincidencias: CoincidenciaIndice[];
}

export interface TrozosDeExtracto {
  antes: string;
  texto: string;
  despues: string;
}

interface ClausulaIndice {
  texto: string;
  frase: boolean;
  tokens: string[];
}

type ModoToken = 'exacto' | 'contiene' | 'sufijo' | 'prefijo';

const ES_PALABRA = /[\p{L}\p{N}]/u;
const TOKENS_RE = /[\p{L}\p{N}]+/gu;

/** Pliega a minúsculas sin diacríticos y separa en secuencias contiguas de letras y dígitos. */
export function tokenizarPlegado(texto: string): string[] {
  const plegado = plegar(texto);
  return plegado.match(TOKENS_RE) ?? [];
}

/** Normaliza saltos y espacios de una página, conservando las líneas no vacías. */
export function limpiarTextoDePagina(s: string): string {
  const lineas = s.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n');
  const out: string[] = [];
  for (const l of lineas) {
    const limpia = l.trim().split(/\s+/).filter(Boolean).join(' ');
    if (limpia !== '') out.push(limpia);
  }
  return out.join('\n');
}

function parsearConsultaIndice(consulta: string): ClausulaIndice[] {
  const rs = Array.from(consulta.trim());
  const out: ClausulaIndice[] = [];
  for (let i = 0; i < rs.length;) {
    while (i < rs.length && /\s/.test(rs[i]!)) i++;
    if (i >= rs.length) break;
    const frase = rs[i] === '"';
    if (frase) i++;
    const ini = i;
    while (i < rs.length) {
      if (frase && rs[i] === '"') break;
      if (!frase && (/\s/.test(rs[i]!) || rs[i] === '"')) break;
      i++;
    }
    const trozo = rs.slice(ini, i).join('').trim().split(/\s+/).filter(Boolean).join(' ');
    if (frase && i < rs.length && rs[i] === '"') i++;
    if (trozo !== '') {
      out.push({ texto: trozo, frase, tokens: tokenizarPlegado(trozo) });
    }
  }
  return out;
}

function esPalabraEntera(texto: string, inicio: number, fin: number): boolean {
  if (inicio > 0) {
    const prev = Array.from(texto.slice(Math.max(0, inicio - 2), inicio)).at(-1);
    if (prev && ES_PALABRA.test(prev)) return false;
  }
  if (fin < texto.length) {
    const next = Array.from(texto.slice(fin, fin + 2))[0];
    if (next && ES_PALABRA.test(next)) return false;
  }
  return true;
}

function rangosExactos(texto: string, aguja: string): [number, number][] {
  if (aguja === '') return [];
  const out: [number, number][] = [];
  for (let pos = texto.indexOf(aguja); pos !== -1; pos = texto.indexOf(aguja, pos + aguja.length)) {
    out.push([pos, pos + aguja.length]);
  }
  return out;
}

function rangosEnPaginaIndice(
  texto: string,
  aguja: string,
  op: OpcionesBusquedaIndice,
): [number, number][] {
  const encontrados = op.distinguirMayusculas ? rangosExactos(texto, aguja) : rangos(texto, aguja);
  if (!op.palabraCompleta || encontrados.length === 0) return encontrados;
  return encontrados.filter(([a, b]) => esPalabraEntera(texto, a, b));
}

function convertirARunas(texto: string): { runas: string[]; aRuna: (utf16: number) => number } {
  const runas = Array.from(texto);
  const mapa = new Map<number, number>();
  let u = 0;
  for (let i = 0; i < runas.length; i++) {
    mapa.set(u, i);
    u += runas[i]!.length;
  }
  mapa.set(u, runas.length);
  return { runas, aRuna: (utf16) => mapa.get(utf16) ?? runas.length };
}

function extractoAlrededor(
  texto: string,
  desdeUtf16: number,
  hastaUtf16: number,
  limite = MAX_RUNAS_EXTRACTO_INDICE,
): { extracto: string; trozos: TrozosDeExtracto } {
  const { runas, aRuna } = convertirARunas(texto);
  const desde = aRuna(desdeUtf16);
  const hasta = aRuna(hastaUtf16);
  if (runas.length <= limite) {
    return {
      extracto: texto,
      trozos: {
        antes: runas.slice(0, desde).join(''),
        texto: runas.slice(desde, hasta).join(''),
        despues: runas.slice(hasta).join(''),
      },
    };
  }
  let inicio = Math.max(0, desde - Math.floor(limite / 3));
  inicio = Math.min(inicio, runas.length - limite);
  if (inicio > 0) {
    const tope = Math.min(inicio + 15, desde);
    const k = runas.slice(inicio, tope).indexOf(' ');
    if (k >= 0) inicio += k + 1;
  }
  let fin = Math.min(runas.length, Math.max(inicio + limite, hasta));
  if (fin - inicio > limite) fin = inicio + limite;
  if (fin < runas.length) {
    for (let k = fin; k > Math.max(inicio, fin - 15) && k > hasta; k--) {
      if (runas[k] === ' ') {
        fin = k;
        break;
      }
    }
  }
  const prefijo = inicio > 0 ? '…' : '';
  const sufijo = fin < runas.length ? '…' : '';
  const antes = prefijo + runas.slice(inicio, Math.max(inicio, desde)).join('');
  const hallado = runas.slice(Math.max(inicio, desde), Math.min(fin, hasta)).join('');
  const despues = runas.slice(Math.min(fin, hasta), fin).join('') + sufijo;
  return {
    extracto: antes + hallado + despues,
    trozos: { antes, texto: hallado, despues },
  };
}

/** Parte el extracto de una página indexada en `{ antes, texto, despues }` para resaltarlo. */
export function trozosDeCoincidencia(
  textoPagina: string,
  consulta: string,
  op: OpcionesBusquedaIndice = {},
): TrozosDeExtracto {
  const plano = textoPagina.trim().split(/\s+/).filter(Boolean).join(' ');
  const clausulas = parsearConsultaIndice(consulta);
  let primerInicio = -1;
  let primerFin = -1;
  for (const c of clausulas) {
    const rs = rangosEnPaginaIndice(plano, c.texto, op);
    if (rs.length === 0) continue;
    if (primerInicio < 0 || rs[0]![0] < primerInicio) {
      [primerInicio, primerFin] = rs[0]!;
    }
  }
  if (primerInicio < 0)
    return { antes: '', texto: plano.slice(0, MAX_RUNAS_EXTRACTO_INDICE), despues: '' };
  return extractoAlrededor(plano, primerInicio, primerFin).trozos;
}

function tokensUnicosDePaginas(paginas: readonly string[]): Set<string> {
  const vistos = new Set<string>();
  for (const p of paginas) {
    for (const tok of tokenizarPlegado(p)) vistos.add(tok);
  }
  return vistos;
}

function contarTokensPlegados(texto: string): Map<string, number> {
  const freqs = new Map<string, number>();
  for (const tok of tokenizarPlegado(texto)) {
    freqs.set(tok, (freqs.get(tok) ?? 0) + 1);
  }
  return freqs;
}

/** Índice invertido de texto completo sobre varios documentos PDF. */
export class IndiceDeTexto {
  version = VERSION_INDICE_DE_TEXTO;
  documentos: DocIndexado[] = [];
  terminos: Record<string, PosteoIndice[]> = Object.create(null) as Record<string, PosteoIndice[]>;
  private porRuta = new Map<string, number>();

  /** Reconstruye un índice previamente serializado con `guardarJSON` / `serializar`. */
  static cargar(datos: string | IndiceSerializado): IndiceDeTexto {
    const crudo: unknown = typeof datos === 'string' ? JSON.parse(datos) : datos;
    if (!crudo || typeof crudo !== 'object') {
      throw new Error('The text index is not valid JSON.');
    }
    const obj = crudo as Partial<IndiceSerializado>;
    if (obj.version !== VERSION_INDICE_DE_TEXTO) {
      throw new Error(`Unsupported text index version ${String(obj.version)}.`);
    }
    const idx = new IndiceDeTexto();
    idx.documentos = Array.isArray(obj.documentos)
      ? obj.documentos.map((d) => ({
          ruta: String(d.ruta ?? ''),
          nombre: String(d.nombre ?? ''),
          huella: String(d.huella ?? ''),
          paginas: Number(d.paginas ?? 0),
          textos: Array.isArray(d.textos) ? d.textos.map(String) : [],
        }))
      : [];
    const terminos = obj.terminos && typeof obj.terminos === 'object' ? obj.terminos : {};
    for (const [termino, posteos] of Object.entries(terminos)) {
      if (!Array.isArray(posteos)) continue;
      for (const p of posteos) {
        if (
          typeof p?.d !== 'number' ||
          typeof p?.p !== 'number' ||
          p.d < 0 ||
          p.d >= idx.documentos.length ||
          p.p < 0 ||
          p.p >= idx.documentos[p.d]!.textos.length
        ) {
          throw new Error(`The text index has an out-of-range posting for "${termino}".`);
        }
      }
      idx.terminos[termino] = posteos.map((p) => ({ d: p.d, p: p.p, f: p.f }));
    }
    idx.reconstruirRutas();
    return idx;
  }

  /** Cuántos documentos hay indexados ahora mismo. */
  get totalDocumentos(): number {
    return this.documentos.length;
  }

  /** Devuelve el documento indexado para esa ruta, si existe. */
  documentoDe(ruta: string): DocIndexado | undefined {
    const pos = this.porRuta.get(ruta);
    return pos === undefined ? undefined : this.documentos[pos];
  }

  /** ¿Está ya indexada `ruta` con la misma `huella` no vacía? */
  estaVigente(ruta: string, huella: string): boolean {
    if (huella === '') return false;
    const pos = this.porRuta.get(ruta);
    return pos !== undefined && this.documentos[pos]!.huella === huella;
  }

  /**
   * Actualiza el índice con el texto de cada página de `ruta`.
   * Omite el trabajo y devuelve `false` si `ruta` ya está indexada con la misma `huella` no vacía.
   */
  indexarPaginas(
    ruta: string,
    nombre: string,
    huella: string,
    paginas: readonly string[],
  ): boolean {
    const existente = this.porRuta.get(ruta);
    if (existente !== undefined && huella !== '' && this.documentos[existente]!.huella === huella) {
      if (nombre !== '' && this.documentos[existente]!.nombre !== nombre) {
        this.documentos[existente]!.nombre = nombre;
        return true;
      }
      return false;
    }
    const limpias = paginas.map(limpiarTextoDePagina);
    const nuevo: DocIndexado = {
      ruta,
      nombre,
      huella,
      paginas: limpias.length,
      textos: limpias,
    };
    let pos: number;
    if (existente !== undefined) {
      pos = existente;
      this.borrarPosteosDe(pos, this.documentos[pos]!.textos);
      this.documentos[pos] = nuevo;
    } else {
      pos = this.documentos.length;
      this.documentos.push(nuevo);
      this.porRuta.set(ruta, pos);
    }
    this.anadirPosteosDe(pos, limpias);
    return true;
  }

  /** Elimina `ruta` y todos sus posteos del índice. Devuelve `true` si existía. */
  quitar(ruta: string): boolean {
    const pos = this.porRuta.get(ruta);
    if (pos === undefined) return false;
    const ultimo = this.documentos.length - 1;
    this.borrarPosteosDe(pos, this.documentos[pos]!.textos);
    this.porRuta.delete(ruta);
    if (pos !== ultimo) {
      const movido = this.documentos[ultimo]!;
      this.documentos[pos] = movido;
      this.porRuta.set(movido.ruta, pos);
      this.renumerarPosteosDe(ultimo, pos, movido.textos);
    }
    this.documentos.pop();
    return true;
  }

  /** Elimina todos los documentos cuya ruta no está en `presentes` y devuelve cuántos se quitaron. */
  purgarAusentes(presentes: ReadonlySet<string>): number {
    let quitados = 0;
    for (let i = this.documentos.length - 1; i >= 0; i--) {
      const ruta = this.documentos[i]!.ruta;
      if (!presentes.has(ruta) && this.quitar(ruta)) quitados++;
    }
    return quitados;
  }

  /** Vacía completamente el índice. */
  vaciar(): void {
    this.documentos = [];
    this.terminos = Object.create(null) as Record<string, PosteoIndice[]>;
    this.porRuta.clear();
  }

  /** Serializa el índice al mismo esquema JSON que Go (`IndiceDeTexto`). */
  serializar(): IndiceSerializado {
    const terminos: Record<string, PosteoIndice[]> = {};
    for (const [k, v] of Object.entries(this.terminos)) {
      terminos[k] = v.map((p) => ({ d: p.d, p: p.p, f: p.f }));
    }
    return {
      version: this.version,
      documentos: this.documentos.map((d) => ({ ...d, textos: [...d.textos] })),
      terminos,
    };
  }

  guardarJSON(): string {
    return JSON.stringify(this.serializar());
  }

  /**
   * Consulta el índice admitiendo varios términos (AND), frases entre comillas,
   * distinción de mayúsculas, palabra completa y límite de resultados.
   */
  buscar(consulta: string, op: OpcionesBusquedaIndice = {}): ResultadoIndice[] {
    if (this.documentos.length === 0) return [];
    const clausulas = parsearConsultaIndice(consulta);
    if (clausulas.length === 0) return [];
    const candidatos = this.candidatosDe(clausulas, op);
    if (candidatos.size === 0) return [];

    const puntuados: { res: ResultadoIndice; mismaPagina: boolean; maxPorPagina: number }[] = [];
    for (const docIdx of candidatos) {
      const evaluado = evaluarDocEnIndice(this.documentos[docIdx]!, clausulas, op);
      if (evaluado) puntuados.push(evaluado);
    }
    puntuados.sort((a, b) => {
      if (a.mismaPagina !== b.mismaPagina) return a.mismaPagina ? -1 : 1;
      if (b.res.total !== a.res.total) return b.res.total - a.res.total;
      if (b.maxPorPagina !== a.maxPorPagina) return b.maxPorPagina - a.maxPorPagina;
      return a.res.ruta < b.res.ruta ? -1 : a.res.ruta > b.res.ruta ? 1 : 0;
    });
    const acotados =
      op.limite && op.limite > 0 && puntuados.length > op.limite
        ? puntuados.slice(0, op.limite)
        : puntuados;
    return acotados.map((p) => p.res);
  }

  private reconstruirRutas(): void {
    this.porRuta.clear();
    for (let i = 0; i < this.documentos.length; i++) {
      this.porRuta.set(this.documentos[i]!.ruta, i);
    }
  }

  private anadirPosteosDe(docIdx: number, paginas: readonly string[]): void {
    for (let pag = 0; pag < paginas.length; pag++) {
      const freqs = contarTokensPlegados(paginas[pag]!);
      for (const [tok, f] of freqs) {
        const lista = this.terminos[tok];
        if (lista) lista.push({ d: docIdx, p: pag, f });
        else this.terminos[tok] = [{ d: docIdx, p: pag, f }];
      }
    }
  }

  private borrarPosteosDe(docIdx: number, paginas: readonly string[]): void {
    for (const tok of tokensUnicosDePaginas(paginas)) {
      const actual = this.terminos[tok];
      if (!actual) continue;
      const lista = actual.filter((p) => p.d !== docIdx);
      if (lista.length === 0) delete this.terminos[tok];
      else this.terminos[tok] = lista;
    }
  }

  private renumerarPosteosDe(desde: number, hacia: number, paginas: readonly string[]): void {
    for (const tok of tokensUnicosDePaginas(paginas)) {
      const lista = this.terminos[tok];
      if (!lista) continue;
      for (const p of lista) {
        if (p.d === desde) p.d = hacia;
      }
    }
  }

  private posteosParaToken(tok: string, modo: ModoToken): PosteoIndice[] {
    if (modo === 'exacto') return this.terminos[tok] ?? [];
    const out: PosteoIndice[] = [];
    for (const [k, lista] of Object.entries(this.terminos)) {
      const ok =
        modo === 'sufijo'
          ? k.endsWith(tok)
          : modo === 'prefijo'
            ? k.startsWith(tok)
            : k.includes(tok);
      if (ok) out.push(...lista);
    }
    return out;
  }

  private docsDeClausula(c: ClausulaIndice, op: OpcionesBusquedaIndice): Set<number> {
    if (c.tokens.length === 0) {
      return new Set(this.documentos.map((_, i) => i));
    }
    if (c.tokens.length === 1) {
      const modo: ModoToken = op.palabraCompleta ? 'exacto' : 'contiene';
      const docs = new Set<number>();
      for (const p of this.posteosParaToken(c.tokens[0]!, modo)) docs.add(p.d);
      return docs;
    }
    let paginas: Set<string> | null = null;
    for (let i = 0; i < c.tokens.length; i++) {
      let modo: ModoToken = 'exacto';
      if (!op.palabraCompleta) {
        if (i === 0) modo = 'sufijo';
        else if (i === c.tokens.length - 1) modo = 'prefijo';
      }
      const actual = new Set<string>();
      for (const p of this.posteosParaToken(c.tokens[i]!, modo)) {
        const clave = `${p.d}:${p.p}`;
        if (paginas === null || paginas.has(clave)) actual.add(clave);
      }
      paginas = actual;
      if (paginas.size === 0) return new Set();
    }
    const docs = new Set<number>();
    for (const cp of paginas ?? []) docs.add(Number(cp.slice(0, cp.indexOf(':'))));
    return docs;
  }

  private candidatosDe(
    clausulas: readonly ClausulaIndice[],
    op: OpcionesBusquedaIndice,
  ): Set<number> {
    let comun: Set<number> | null = null;
    for (const c of clausulas) {
      const docs = this.docsDeClausula(c, op);
      if (docs.size === 0) return new Set();
      if (comun === null) {
        comun = docs;
        continue;
      }
      for (const d of comun) {
        if (!docs.has(d)) comun.delete(d);
      }
      if (comun.size === 0) return new Set();
    }
    return comun ?? new Set();
  }
}

function evaluarDocEnIndice(
  doc: DocIndexado,
  clausulas: readonly ClausulaIndice[],
  op: OpcionesBusquedaIndice,
): { res: ResultadoIndice; mismaPagina: boolean; maxPorPagina: number } | null {
  const cumplidas = new Array<boolean>(clausulas.length).fill(false);
  const coincidencias: CoincidenciaIndice[] = [];
  let total = 0;
  let mismaPagina = false;
  let maxPorPagina = 0;

  for (let pag = 0; pag < doc.textos.length; pag++) {
    const texto = doc.textos[pag]!;
    if (texto === '') continue;
    const plano = texto.trim().split(/\s+/).filter(Boolean).join(' ');
    let ocurrenciasPag = 0;
    let clausulasEnPag = 0;
    let primerInicio = -1;
    let primerFin = -1;

    for (let i = 0; i < clausulas.length; i++) {
      const rs = rangosEnPaginaIndice(plano, clausulas[i]!.texto, op);
      if (rs.length === 0) continue;
      cumplidas[i] = true;
      clausulasEnPag++;
      ocurrenciasPag += rs.length;
      if (primerInicio < 0 || rs[0]![0] < primerInicio) {
        [primerInicio, primerFin] = rs[0]!;
      }
    }
    if (ocurrenciasPag === 0) continue;
    if (clausulasEnPag === clausulas.length) mismaPagina = true;
    if (ocurrenciasPag > maxPorPagina) maxPorPagina = ocurrenciasPag;
    total += ocurrenciasPag;
    coincidencias.push({
      pagina: pag,
      ocurrencias: ocurrenciasPag,
      extracto: extractoAlrededor(plano, primerInicio, primerFin).extracto,
    });
  }

  if (cumplidas.some((ok) => !ok) || coincidencias.length === 0) return null;
  return {
    res: { ruta: doc.ruta, nombre: doc.nombre, total, coincidencias },
    mismaPagina,
    maxPorPagina,
  };
}

/* --------------------------------------------------------------------------
 * Persistencia por ámbito (IndexedDB con respaldo en memoria; en la bóveda,
 * solo memoria para no dejar texto descifrado en el disco del navegador).
 * ------------------------------------------------------------------------ */

const DB_NOMBRE = 'sytue-pdf-indice';
const STORE_NOMBRE = 'indices';
const cacheMemoria = new Map<string, string>();

/** Clave de ámbito normalizada para un conjunto de rutas/carpetas. */
export function alcanceDeIndice(escritas: string, local: boolean): string {
  const lineas = escritas
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
    .sort()
    .join('\n');
  return `${local ? 'local' : 'servidor'}:${lineas || '/'}`;
}

/** Limpia la caché en memoria (útil en pruebas). */
export function limpiarIndicesEnMemoria(): void {
  cacheMemoria.clear();
}

function abrirBD(): Promise<IDBDatabase | null> {
  if (typeof indexedDB === 'undefined') return Promise.resolve(null);
  return new Promise((resolve) => {
    try {
      const req = indexedDB.open(DB_NOMBRE, 1);
      req.onupgradeneeded = () => {
        if (!req.result.objectStoreNames.contains(STORE_NOMBRE)) {
          req.result.createObjectStore(STORE_NOMBRE);
        }
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

async function idbLeer(clave: string): Promise<string | null> {
  const db = await abrirBD();
  if (!db) return null;
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NOMBRE, 'readonly');
      const req = tx.objectStore(STORE_NOMBRE).get(clave);
      req.onsuccess = () => resolve(typeof req.result === 'string' ? req.result : null);
      req.onerror = () => resolve(null);
      tx.oncomplete = () => db.close();
      tx.onabort = () => db.close();
    } catch {
      db.close();
      resolve(null);
    }
  });
}

async function idbEscribir(clave: string, valor: string): Promise<void> {
  const db = await abrirBD();
  if (!db) return;
  await new Promise<void>((resolve) => {
    try {
      const tx = db.transaction(STORE_NOMBRE, 'readwrite');
      tx.objectStore(STORE_NOMBRE).put(valor, clave);
      tx.oncomplete = () => {
        db.close();
        resolve();
      };
      tx.onerror = () => {
        db.close();
        resolve();
      };
      tx.onabort = () => {
        db.close();
        resolve();
      };
    } catch {
      db.close();
      resolve();
    }
  });
}

async function idbBorrar(clave: string): Promise<void> {
  const db = await abrirBD();
  if (!db) return;
  await new Promise<void>((resolve) => {
    try {
      const tx = db.transaction(STORE_NOMBRE, 'readwrite');
      tx.objectStore(STORE_NOMBRE).delete(clave);
      tx.oncomplete = () => {
        db.close();
        resolve();
      };
      tx.onerror = () => {
        db.close();
        resolve();
      };
      tx.onabort = () => {
        db.close();
        resolve();
      };
    } catch {
      db.close();
      resolve();
    }
  });
}

/** Carga el índice guardado para `clave` (o uno nuevo vacío si no existe o está dañado). */
export async function leerIndice(clave: string, persistir: boolean): Promise<IndiceDeTexto> {
  const enMemoria = cacheMemoria.get(clave);
  const raw = enMemoria ?? (persistir ? await idbLeer(clave) : null);
  if (!raw) return new IndiceDeTexto();
  try {
    const idx = IndiceDeTexto.cargar(raw);
    cacheMemoria.set(clave, raw);
    return idx;
  } catch {
    return new IndiceDeTexto();
  }
}

/** Guarda `indice` en memoria y, si `persistir`, en IndexedDB. */
export async function guardarIndice(
  clave: string,
  indice: IndiceDeTexto,
  persistir: boolean,
): Promise<void> {
  const raw = indice.guardarJSON();
  cacheMemoria.set(clave, raw);
  if (persistir) await idbEscribir(clave, raw);
}

/** Borra el índice guardado para `clave`. */
export async function borrarIndice(clave: string, persistir: boolean): Promise<void> {
  cacheMemoria.delete(clave);
  if (persistir) await idbBorrar(clave);
}
