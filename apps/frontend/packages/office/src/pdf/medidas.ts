/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Medición en planos: herencia de escala desde `/VP` (ISO 32000-1 §12.9), calibración por
 * segmento de longitud conocida, lectura en vivo al arrastrar o marcar puntos y formato de
 * decimales según el idioma activo. Espejo de `apps/nucleo/pdf/pdfescala.go` y
 * `apps/nucleo/pdf/pdfannotmedidas.go`.
 */
import type { Pagina, ViewportDeMedida } from './api';
import type { Herramienta } from './Barra';
import { circuloPor, escalaDe, type Punto } from './porPuntos';

/** Lo que mide un punto tipográfico (1/72 de pulgada) en milímetros. */
export const MM_POR_PUNTO = 25.4 / 72;

/** Tope de escala razonable (1:1 000 000 000), alineado con `maxEscalaPagina` en Go. */
export const ESCALA_MAXIMA = 1e9;

export type UnidadCalibracion = 'mm' | 'cm' | 'm' | 'in' | 'ft' | 'pt';

export const UNIDADES_CALIBRACION: readonly {
  id: UnidadCalibracion;
  enMm: number;
  rotulo: string;
}[] = [
  { id: 'mm', enMm: 1, rotulo: 'mm' },
  { id: 'cm', enMm: 10, rotulo: 'cm' },
  { id: 'm', enMm: 1000, rotulo: 'm' },
  { id: 'in', enMm: 25.4, rotulo: 'in' },
  { id: 'ft', enMm: 304.8, rotulo: 'ft' },
  { id: 'pt', enMm: MM_POR_PUNTO, rotulo: 'pt' },
];

/** Separador decimal del idioma activo (`','` o `'.'`), como lo espera el motor. */
export function separadorDecimal(locale: string): ',' | '.' {
  try {
    const sep = new Intl.NumberFormat(locale)
      .formatToParts(1.1)
      .find((p) => p.type === 'decimal')?.value;
    return sep === ',' ? ',' : '.';
  } catch {
    return '.';
  }
}

/** Número con `decimales` fijos y el separador decimal del idioma (sin miles). */
export function formatearNumeroMedida(n: number, locale: string, decimales: number): string {
  const s = n.toFixed(decimales);
  return separadorDecimal(locale) === ',' ? s.replace('.', ',') : s;
}

/**
 * Quita el ruido binario de coma flotante cuando el resultado está a milmillonésimas de un
 * número exacto (p. ej. `100.00000000000001` → `100`). Espejo de `limpiarRuidoEscala` en Go.
 */
export function limpiarRuidoEscala(v: number): number {
  const r = Math.round(v * 1e6) / 1e6;
  return r > 0 && Math.abs(v - r) <= 1e-12 * Math.max(1, v) ? r : v;
}

/** Formatea una escala `1:N` para la interfaz, recortando ceros finales y respetando el idioma. */
export function formatearEscala(escala: number, locale: string): string {
  if (!Number.isFinite(escala) || escala <= 0) return '1';
  const limpia = limpiarRuidoEscala(escala);
  const texto = Number.isInteger(limpia) ? String(limpia) : limpia.toFixed(4).replace(/\.?0+$/, '');
  return separadorDecimal(locale) === ',' ? texto.replace('.', ',') : texto;
}

/** Lee un número positivo escrito con coma o punto decimal; `0` si no vale. */
export function parsearNumeroMedida(texto: string): number {
  const n = Number(texto.trim().replace(',', '.'));
  return Number.isFinite(n) && n > 0 ? n : 0;
}

function areaBBox(b: readonly [number, number, number, number]): number {
  return Math.max(Math.abs(b[2] - b[0]), 0) * Math.max(Math.abs(b[3] - b[1]), 0);
}

/** Escala principal declarada en el `/VP` de la página (`pagina.escala` o mayor viewport). */
export function escalaDelPlano(pagina: Pagina | undefined): number | undefined {
  if (!pagina) return undefined;
  if (typeof pagina.escala === 'number' && Number.isFinite(pagina.escala) && pagina.escala > 0) {
    return limpiarRuidoEscala(pagina.escala);
  }
  const vps = pagina.escalas;
  if (!vps || vps.length === 0) return undefined;
  let mejor: ViewportDeMedida | undefined;
  let areaMejor = -1;
  for (const vp of vps) {
    if (!(vp.escala > 0) || !Number.isFinite(vp.escala)) continue;
    const a = areaBBox(vp.bbox);
    if (!mejor || a > areaMejor) {
      mejor = vp;
      areaMejor = a;
    }
  }
  return mejor ? limpiarRuidoEscala(mejor.escala) : undefined;
}

/**
 * Escala aplicable en `puntoPdf` (coordenadas PDF) según ISO 32000-1 §12.9 (`/VP`): cuando
 * varios viewports se solapan gana el ÚLTIMO del array `pagina.escalas`. Si el punto no cae
 * en ninguno o no se indica, cae a la escala principal de la página.
 */
export function escalaEnPunto(
  pagina: Pagina | undefined,
  puntoPdf?: readonly [number, number],
): number | undefined {
  if (!pagina) return undefined;
  const vps = pagina.escalas;
  if (vps && vps.length > 0 && puntoPdf) {
    const [x, y] = puntoPdf;
    for (let i = vps.length - 1; i >= 0; i--) {
      const vp = vps[i]!;
      if (!(vp.escala > 0) || !Number.isFinite(vp.escala)) continue;
      const [x0, y0, x1, y1] = vp.bbox;
      const minX = Math.min(x0, x1);
      const maxX = Math.max(x0, x1);
      const minY = Math.min(y0, y1);
      const maxY = Math.max(y0, y1);
      if (x >= minX && x <= maxX && y >= minY && y <= maxY) {
        return limpiarRuidoEscala(vp.escala);
      }
    }
  }
  return escalaDelPlano(pagina);
}

/**
 * Escala numérica efectiva para una página (y opcionalmente un punto PDF de inicio):
 * 1. Cambio manual de esa página;
 * 2. Cambio manual para todas las páginas;
 * 3. Escala `/VP` del plano en ese punto (o principal de la página);
 * 4. 1 (tamaño real del papel).
 */
export function escalaEfectivaDePagina(
  pagina: Pagina | undefined,
  sobrescritas: Readonly<Record<number, string>>,
  escalaGlobal: string | null,
  puntoPdf?: readonly [number, number],
): number {
  if (pagina && pagina.numero in sobrescritas) {
    return escalaDe(sobrescritas[pagina.numero]!);
  }
  if (escalaGlobal !== null) {
    return escalaDe(escalaGlobal);
  }
  return escalaEnPunto(pagina, puntoPdf) ?? 1;
}

/** Texto mostrado en el campo `1 : N` para la página activa. */
export function textoDeEscalaDePagina(
  pagina: Pagina | undefined,
  sobrescritas: Readonly<Record<number, string>>,
  escalaGlobal: string | null,
  locale: string,
): string {
  if (pagina && pagina.numero in sobrescritas) return sobrescritas[pagina.numero]!;
  if (escalaGlobal !== null) return escalaGlobal;
  const delPlano = escalaDelPlano(pagina);
  return delPlano !== undefined ? formatearEscala(delPlano, locale) : '1';
}

/**
 * Calcula la escala `1:N` a partir de la distancia en puntos PDF de un segmento de calibración
 * y su longitud real conocida en `unidad`. Devuelve `0` si algún dato no es válido.
 */
export function calibrarEscala(
  distPt: number,
  longitudConocida: number,
  unidad: UnidadCalibracion,
): number {
  if (!Number.isFinite(distPt) || !(distPt > 0)) return 0;
  if (!Number.isFinite(longitudConocida) || !(longitudConocida > 0)) return 0;
  const factor = UNIDADES_CALIBRACION.find((u) => u.id === unidad)?.enMm;
  if (!factor) return 0;
  const escala = limpiarRuidoEscala((longitudConocida * factor) / (distPt * MM_POR_PUNTO));
  return Number.isFinite(escala) && escala > 0 && escala <= ESCALA_MAXIMA ? escala : 0;
}

/* --- Geometría y formato en vivo (espejo de `pdfannotmedidas.go`) --------- */

/** Longitud del camino abierto por esos puntos (en puntos). */
export function largoDe(puntos: readonly Punto[]): number {
  let largo = 0;
  for (let i = 1; i < puntos.length; i++) {
    largo += Math.hypot(puntos[i]![0] - puntos[i - 1]![0], puntos[i]![1] - puntos[i - 1]![1]);
  }
  return largo;
}

/** Área del polígono cerrado por esos vértices (en puntos²). */
export function areaDe(puntos: readonly Punto[]): number {
  if (puntos.length < 3) return 0;
  let doble = 0;
  for (let i = 0; i < puntos.length; i++) {
    const p = puntos[i]!;
    const q = puntos[(i + 1) % puntos.length]!;
    doble += p[0] * q[1] - q[0] * p[1];
  }
  return Math.abs(doble) / 2;
}

/** Ángulo en grados (0..180) formado en el segundo punto de un trío. */
export function anguloDe(puntos: readonly Punto[]): number {
  if (puntos.length !== 3) return 0;
  const [a, v, b] = puntos as [Punto, Punto, Punto];
  const [ax, ay, bx, by] = [a[0] - v[0], a[1] - v[1], b[0] - v[0], b[1] - v[1]];
  return (Math.atan2(Math.abs(ax * by - ay * bx), ax * bx + ay * by) * 180) / Math.PI;
}

export function enLongitud(mm: number, locale: string): string {
  const v = limpiarRuidoEscala(mm);
  return v < 1000
    ? `${formatearNumeroMedida(v, locale, 1)} mm`
    : `${formatearNumeroMedida(v / 1000, locale, 2)} m`;
}

export function enArea(mm2: number, locale: string): string {
  const v = limpiarRuidoEscala(mm2);
  return v < 1e6
    ? `${formatearNumeroMedida(v / 100, locale, 1)} cm²`
    : `${formatearNumeroMedida(v / 1e6, locale, 2)} m²`;
}

export function enVolumen(mm3: number, locale: string): string {
  const v = limpiarRuidoEscala(mm3);
  return v < 1e6
    ? `${formatearNumeroMedida(v / 1000, locale, 1)} cm³`
    : `${formatearNumeroMedida(v / 1e9, locale, 3)} m³`;
}

/**
 * Lectura en vivo mientras se arrastra o se pulsan esquinas con cualquier herramienta de medida
 * (o al trazar la línea de calibración). Devuelve `''` si aún no hay suficientes puntos.
 */
export function medidaViva(
  herramienta: Herramienta,
  puntos: readonly Punto[],
  escala: number,
  locale: string,
  alturaMetros = 0,
): string {
  const esc = Number.isFinite(escala) && escala > 0 ? escala : 1;
  const mm = MM_POR_PUNTO * esc;
  switch (herramienta) {
    case 'calibrar':
      return puntos.length >= 2 ? enLongitud(largoDe(puntos) * MM_POR_PUNTO, locale) : '';
    case 'medida':
    case 'perimetro':
      return puntos.length >= 2 ? enLongitud(largoDe(puntos) * mm, locale) : '';
    case 'diametro':
      return puntos.length >= 2 ? `Ø ${enLongitud(largoDe(puntos) * mm, locale)}` : '';
    case 'radio':
      return puntos.length >= 2 ? `R ${enLongitud(largoDe(puntos) * mm, locale)}` : '';
    case 'circulo': {
      if (puntos.length < 2) return '';
      const r = largoDe(puntos) * mm;
      return enArea(Math.PI * r * r, locale);
    }
    case 'angulo':
      return puntos.length === 3 ? `${formatearNumeroMedida(anguloDe(puntos), locale, 1)}°` : '';
    case 'arco': {
      if (puntos.length !== 3) return '';
      const c = circuloPor(puntos);
      return c ? `R ${enLongitud(c.radio * mm, locale)}` : '';
    }
    case 'area':
      return puntos.length >= 3 ? enArea(areaDe(puntos) * mm * mm, locale) : '';
    case 'volumen': {
      if (puntos.length < 3) return '';
      const baseMm2 = areaDe(puntos) * mm * mm;
      return alturaMetros > 0
        ? enVolumen(baseMm2 * alturaMetros * 1000, locale)
        : enArea(baseMm2, locale);
    }
    default:
      return '';
  }
}
