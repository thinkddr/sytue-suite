/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué página cae cada renglón de un documento. PURO: recibe lo que mide el folio de corrido, sin
 * cortes, y dice qué renglones empiezan página, cuánto bajan y dónde queda cada hoja. El lienzo
 * (paginacion.ts) mide y pinta. En la app nativa es `folio.Paginar`, con los mismos vectores
 * (test/vectores/paginado.json).
 *
 * Las reglas son las de Word: un párrafo no deja un renglón suelto ni al pie ni en cabeza, un título
 * va con lo que titula, una fila cambia de página entera si cabe en una, y las notas al pie van en la
 * página de su llamada, donde por eso cabe menos texto. Lo que no se puede partir y no cabe en una
 * hoja, la alarga.
 */

/** Los márgenes de arriba y de abajo de una página, en px. */
export interface Margenes {
  arriba: number;
  abajo: number;
}

/** El papel de una sección: su alto y sus márgenes. */
export interface HojaDePapel extends Margenes {
  alto: number;
  /** Los de su primera página y los de las pares, si su encabezado o su pie abultan otra cosa. */
  primera?: Margenes;
  par?: Margenes;
  /** El número con el que empieza; sin él, sigue la cuenta de la anterior. */
  desde?: number;
}

/** Un renglón, con las notas al pie que se citan en él (por su índice). */
export interface Renglon {
  y: number;
  y2: number;
  notas?: readonly number[];
}

/** Lo que se reparte, de arriba abajo: un párrafo, un título, una imagen, una fila… */
export interface Tramo {
  y: number;
  y2: number;
  /** Las notas que se citan en él. */
  notas?: readonly number[];
  /** Sus renglones; sin ellos no se parte. Medirlos cuesta: se piden solo si no cabe entero. */
  renglones?: () => readonly Renglon[];
  /** Las celdas de una fila, cada una con sus tramos: se parte si no cabe en una página. */
  celdas?: readonly (readonly Tramo[])[];
  /** Empieza página: la que toque, o la siguiente impar o par. */
  salto?: 'pagina' | 'impar' | 'par';
  /** La sección que empieza (índice en `hojas`). Va con un salto. */
  hoja?: number;
  /** No se queda al pie sin lo que le sigue: un título. */
  unido?: boolean;
  /** Si se parte, puede dejar un renglón solo al pie o en cabeza. */
  sueltas?: boolean;
  /** Lo que ocupan las filas de título que se repiten encima, si empieza página. */
  cabecera?: number;
}

/** Un renglón que empieza página. */
export interface Corte {
  /** El tramo; dentro de una fila partida, la fila, la celda y el tramo. */
  ruta: number[];
  renglon: number;
  /** Lo que baja, y con él todo lo que va detrás. */
  baja: number;
  /** La página que empieza; la primera es la 0. */
  pagina: number;
}

export interface Pagina extends Margenes {
  y: number;
  alto: number;
  hoja: number;
  /** El número que le toca. */
  numero: number;
  /** Es la primera de su sección. */
  primera: boolean;
  /** Se salta, para que la siguiente sea impar o par: no lleva nada. */
  blanca?: true;
  /** Sus notas al pie, y dónde empieza la primera. */
  notas: number[];
  yNotas: number;
}

export interface Paginado {
  cortes: Corte[];
  paginas: Pagina[];
  /** Las filas partidas, por su ruta, y lo que crecen al partirse. */
  filas: { ruta: number[]; crece: number }[];
}

/** La raya que separa las notas del texto, con su aire. */
export const RAYA_DE_NOTAS = 17;
/** Lo que puede asomar un renglón sin que cuente: los redondeos del navegador. */
const HOLGURA = 0.5;

/** Por dónde va un hilo de texto: el del documento o el de una celda. */
interface Hilo {
  pagina: number;
  /** Lo que ha bajado hasta aquí. */
  baja: number;
  /** Si en la página ya hay algo suyo: lo que no cabe solo cambia de página si lo hay. */
  algo: boolean;
}

export function paginar(
  tramos: readonly Tramo[],
  hojas: readonly HojaDePapel[],
  altoDeNota: readonly number[],
  hueco: number,
): Paginado {
  const cortes: Corte[] = [];
  const filas: Paginado['filas'] = [];
  const vestir = (antes: Pagina | undefined, hoja: number, y: number): Pagina => {
    const h = hojas[hoja]!;
    // Detrás de una en blanco que ya era de la suya (el documento empieza en par), también.
    const primera = !antes || antes.hoja !== hoja || (antes.blanca === true && antes.primera);
    const numero = (primera ? h.desde : undefined) ?? (antes?.numero ?? 0) + 1;
    const { arriba, abajo } = (primera && h.primera) || (numero % 2 === 0 && h.par) || h;
    return { y, alto: h.alto, hoja, numero, primera, arriba, abajo, notas: [], yNotas: 0 };
  };
  const paginas: Pagina[] = [vestir(undefined, 0, 0)];
  const suma = (notas: readonly number[]): number =>
    notas.length === 0 ? 0 : notas.reduce((s, n) => s + (altoDeNota[n] ?? 0), RAYA_DE_NOTAS);
  /** Hasta dónde llega el texto de una página que además llevara esas notas. */
  const fondo = (p: Pagina, mas: readonly number[] = []): number =>
    p.y + p.alto - p.abajo - suma([...p.notas, ...mas]);
  const cabe = (h: Hilo, r: Renglon): boolean =>
    r.y2 + h.baja <= fondo(paginas[h.pagina]!, r.notas) + HOLGURA;

  const pasar = (h: Hilo, hoja: number): void => {
    h.pagina++;
    h.algo = false;
    if (h.pagina < paginas.length) return; // la abrió otra celda de la misma fila
    const p = paginas[h.pagina - 1]!;
    paginas.push(vestir(p, hoja, p.y + p.alto + hueco));
  };
  /** Empieza página, en la sección que toque; si hace falta, se salta una. */
  const saltar = (h: Hilo, salto: NonNullable<Tramo['salto']>, hoja: number): void => {
    const antes = h.algo ? paginas[h.pagina]! : paginas[h.pagina - 1];
    if (h.algo) pasar(h, hoja);
    else paginas[h.pagina] = vestir(antes, hoja, paginas[h.pagina]!.y);
    if (salto === 'pagina') return;
    const p = paginas[h.pagina]!;
    // Una sección que vuelve a contar elige su número: lo que manda es la cara de la hoja.
    const par = hojas[hoja]!.desde === undefined ? p.numero % 2 === 0 : h.pagina % 2 === 1;
    if (par === (salto === 'par')) return;
    paginas[h.pagina] = { ...vestir(antes, antes?.hoja ?? hoja, p.y), blanca: true };
    pasar(h, hoja);
  };
  const poner = (h: Hilo, r: Renglon): void => {
    const p = paginas[h.pagina]!;
    const falta = r.y2 + h.baja - fondo(p, r.notas);
    p.notas.push(...(r.notas ?? []));
    h.algo = true;
    if (falta > HOLGURA && h.pagina === paginas.length - 1) p.alto += falta;
  };
  /** El renglón pasa a la cabeza de la página del hilo. */
  const cortar = (h: Hilo, ruta: number[], renglon: number, y: number, cabecera = 0): void => {
    const p = paginas[h.pagina]!;
    const baja = p.y + p.arriba + cabecera - y - h.baja;
    if (Math.abs(baja) < 0.01) return;
    cortes.push({ ruta, renglon, baja, pagina: h.pagina });
    h.baja += baja;
  };

  const fluir = (lista: readonly Tramo[], h: Hilo, ruta: readonly number[]): void => {
    let primero = 0; // el tramo con el que empieza la página
    for (let i = 0; i < lista.length; i++) {
      const t = lista[i]!;
      const suya = [...ruta, i];
      if (t.salto) {
        saltar(h, t.salto, t.hoja ?? paginas[h.pagina]!.hoja);
        cortar(h, suya, 0, t.y);
        primero = i;
      }
      if (cabe(h, t)) {
        poner(h, t);
        continue;
      }
      const actual = paginas[h.pagina]!;
      const util = hojas[actual.hoja]!.alto - actual.arriba - actual.abajo - (t.cabecera ?? 0);
      if (t.celdas && t.y2 - t.y > util) {
        partirFila(t, t.celdas, h, suya);
        primero = i;
        continue;
      }
      const rs = t.renglones?.() ?? [];
      let de = 0;
      const minimo = t.sueltas ? 1 : 2; // los que deja juntos a cada lado de un corte
      let n = quedan(rs, 0, minimo, h);
      if (n < minimo) {
        // Entero a la página siguiente, con los títulos que lo encabezan; si ya la empieza, se queda.
        let j = i;
        while (j - 1 > primero && lista[j - 1]!.unido) j--;
        if (h.algo && !(j === i && primero === i)) {
          const p = paginas[h.pagina]!;
          const vueltas = lista.slice(j, i).flatMap((x) => x.notas ?? []);
          if (vueltas.length > 0) p.notas.splice(p.notas.length - vueltas.length);
          pasar(h, p.hoja);
          cortar(h, [...ruta, j], 0, lista[j]!.y, lista[j]!.cabecera);
          primero = j;
          i = j - 1;
          continue;
        }
        n = Math.max(1, n);
      }
      if (rs.length === 0) {
        poner(h, t);
        continue;
      }
      for (;;) {
        for (const r of rs.slice(de, de + n)) poner(h, r);
        de += n;
        if (de >= rs.length) break;
        pasar(h, paginas[h.pagina]!.hoja);
        cortar(h, suya, de, rs[de]!.y);
        primero = i;
        n = Math.max(1, quedan(rs, de, minimo, h));
      }
    }
  };
  /** Cuántos renglones desde `de` se quedan en la página, con al menos `minimo` para la que sigue. */
  const quedan = (rs: readonly Renglon[], de: number, minimo: number, h: Hilo): number => {
    const notas: number[] = [];
    let k = de;
    for (; k < rs.length; k++) {
      notas.push(...(rs[k]!.notas ?? []));
      if (!cabe(h, { ...rs[k]!, notas })) break;
    }
    return k === rs.length ? k - de : Math.min(k, rs.length - minimo) - de;
  };
  /** Una fila que no cabe en ninguna página: cada celda sigue por su cuenta, y crece la más larga. */
  const partirFila = (
    t: Tramo,
    celdas: readonly (readonly Tramo[])[],
    h: Hilo,
    ruta: readonly number[],
  ): void => {
    const pie = (c: readonly Tramo[]): number => c.at(-1)?.y2 ?? t.y;
    const relleno = t.y2 - Math.max(...celdas.map(pie));
    let y2 = t.y2 + h.baja;
    let { pagina } = h;
    celdas.forEach((c, j) => {
      const suyo = { ...h };
      fluir(c, suyo, [...ruta, j]);
      y2 = Math.max(y2, pie(c) + suyo.baja + relleno);
      pagina = Math.max(pagina, suyo.pagina);
    });
    filas.push({ ruta: [...ruta], crece: y2 - t.y2 - h.baja });
    Object.assign(h, { pagina, baja: y2 - t.y2, algo: true });
  };

  fluir(tramos, { pagina: 0, baja: 0, algo: false }, []);
  for (const p of paginas) p.yNotas = fondo(p) + (p.notas.length > 0 ? RAYA_DE_NOTAS : 0);
  return { cortes, paginas, filas };
}
