// SPDX-License-Identifier: Apache-2.0
// Análisis de la vista. Los ceros cuentan, las celdas vacías no se convierten en cero.
// Espejo de apps/fyne/apps/bases/analisis.go.
import { plegar } from '@sytue/i18n';
import type { BasesField, BasesRecord } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { efectivo } from './formulas.js';

export function opciones(t: T) {
  const promedio = t('summary.calc.avg'),
    suma = t('summary.calc.sum'),
    meta = t('chart.target'),
    anterior = t('chart.prev');
  return {
    comun: {
      count: t('chart.count'),
      filled: t('summary.calc.filled'),
      empty: t('view.op.empty'),
      coverage: t('summary.calc.filled') + ' %',
      distinct: t('report.calc.distinct'),
      unique: t('report.calc.distinct') + ' %',
      repeat: 'N − ' + t('report.calc.distinct'),
    },
    numeros: {
      sum: suma,
      avg: promedio,
      min: t('summary.calc.min'),
      max: t('summary.calc.max'),
      median: t('chart.median'),
      mode: t('chart.mode'),
      range: t('chart.range'),
      variance: t('chart.variance') + ' σ²',
      sd: t('chart.deviation') + ' σ',
      cv: 'CV %',
      sem: 'SE (' + promedio + ')',
      rms: 'RMS',
      mad: 'MAD',
      iqr: 'IQR (Q3 − Q1)',
      percentile: 'P (0–100)',
      outliers: t('chart.outliers') + ' · 1.5 IQR',
      positive: 'N > 0',
      negative: 'N < 0',
      zero: 'N = 0',
      above: 'N ≥ ' + meta,
      below: 'N < ' + meta,
      rate: '% ≥ ' + meta,
      first: 'X₁',
      last: 'Xₙ',
      change: 'Δ (Xₙ − X₁)',
      growth: 'Δ % (Xₙ / X₁)',
      trimmed: promedio + ' (P10–P90)',
      abs: suma + ' |x|',
    },
    pares: {
      corr: 'r (X, Y)',
      r2: 'R² (X, Y)',
      cov: 'Cov (X, Y)',
      slope: 'β (Y = α + βX)',
      intercept: 'α (Y = α + βX)',
      weighted: 'Σ(X × Y) / ΣY',
      product: 'Σ(X × Y)',
      ratio: 'ΣX / ΣY',
      diff: 'Σ(X − Y)',
      mae: 'MAE (X, Y)',
      rmse: 'RMSE (X, Y)',
    },
    grupo: {
      exact: t('view.none'),
      month: t('report.bucket.month'),
      quarter: t('report.bucket.quarter'),
      year: t('report.bucket.year'),
      bins: t('chart.range'),
      domain: '@ · ' + t('field.kind.email'),
      host: t('field.kind.url'),
      length: t('field.kind.text') + ' · N',
      prefix: 'ABC…',
    },
    orden: {
      original: t('view.none'),
      az: 'A → Z',
      za: 'Z → A',
      asc: t('view.asc'),
      desc: t('view.desc'),
      size: t('chart.count') + ' ↓',
    },
    modo: {
      raw: t('view.none'),
      share: '% · ' + t('report.total'),
      running: t('chart.running'),
      pareto: t('chart.running') + ' %',
      delta: 'Δ · ' + anterior,
      relative: 'Δ % · ' + anterior,
      moving: promedio + ' (3)',
      rank: '# · ' + t('view.desc'),
      z: 'Z (σ)',
      index: '1 = 100',
      target: 'Δ · ' + meta,
      attain: '% · ' + meta,
      center: 'Δ · ' + promedio,
      normalize: '0 → 100',
      abs: '|x|',
    },
    filtro: {
      all: t('view.none'),
      empty: t('view.op.empty'),
      filled: t('view.op.notempty'),
      gt: '> ' + meta,
      lt: '< ' + meta,
      eq: '= ' + meta,
      mean: '> ' + promedio,
      low: '< ' + promedio,
      outliers: t('chart.outliers'),
      repeat: 'N > 1',
      single: 'N = 1',
    },
  };
}
export type Opciones = ReturnType<typeof opciones>;
export type Medida = keyof Opciones['comun'] | keyof Opciones['numeros'] | keyof Opciones['pares'];
export interface Plan {
  x: BasesField;
  y?: BasesField | undefined;
  grupo?: BasesField | undefined;
  tramo: keyof Opciones['grupo'];
  medida: Medida;
  orden: keyof Opciones['orden'];
  modo: keyof Opciones['modo'];
  filtro: keyof Opciones['filtro'];
  meta: number;
  paso: number;
  percentil: number;
  busca: string;
  limite: number;
}
export interface Resultado {
  nombre: string;
  n: number;
  valor: number | null;
  resultado: number | null;
}
const sumar = (xs: number[]) => xs.reduce((a, x) => a + x, 0);
const media = (xs: number[]) => sumar(xs) / xs.length;
const dividir = (x: number, y: number) => (y === 0 ? NaN : x / y);
function percentil(xs: number[], p: number) {
  const i = ((xs.length - 1) * p) / 100;
  const a = xs[Math.floor(i)]!,
    b = xs[Math.ceil(i)]!;
  return a + (b - a) * (i - Math.floor(i));
}
function limites(xs: number[]) {
  const q1 = percentil(xs, 25),
    q3 = percentil(xs, 75),
    iqr = q3 - q1;
  return { iqr, min: q1 - 1.5 * iqr, max: q3 + 1.5 * iqr };
}
const finito = (x: number) => (Number.isFinite(x) ? x : null);
export function estadistico(m: Medida, xs: number[], meta: number, p: number): number | null {
  const n = xs.length;
  if (
    m === 'zero' ||
    m === 'positive' ||
    m === 'negative' ||
    m === 'above' ||
    m === 'below' ||
    m === 'rate'
  ) {
    const k = xs.filter((x) =>
      m === 'zero'
        ? x === 0
        : m === 'positive'
          ? x > 0
          : m === 'negative'
            ? x < 0
            : m === 'below'
              ? x < meta
              : x >= meta,
    ).length;
    return m === 'rate' ? finito(dividir(100 * k, n)) : k;
  }
  if (!n) return null;
  const a = media(xs),
    primero = xs[0]!,
    ultimo = xs[n - 1]!;
  const s = xs.toSorted((x, y) => x - y);
  const varianza = media(xs.map((x) => (x - a) ** 2));
  const { min, max, iqr } = limites(s);
  switch (m) {
    case 'sum':
      return sumar(xs);
    case 'avg':
      return a;
    case 'min':
      return s[0]!;
    case 'max':
      return s[n - 1]!;
    case 'median':
      return percentil(s, 50);
    case 'mode': {
      const cuentas = new Map<number, number>();
      let moda: number | null = null,
        veces = 1;
      for (const x of s) {
        const k = (cuentas.get(x) ?? 0) + 1;
        cuentas.set(x, k);
        if (k > veces) {
          veces = k;
          moda = x;
        }
      }
      return moda;
    }
    case 'range':
      return s[n - 1]! - s[0]!;
    case 'variance':
      return varianza;
    case 'sd':
      return Math.sqrt(varianza);
    case 'cv':
      return finito(dividir(100 * Math.sqrt(varianza), Math.abs(a)));
    case 'sem':
      return Math.sqrt(varianza / n);
    case 'rms':
      return Math.sqrt(media(xs.map((x) => x * x)));
    case 'mad': {
      const med = percentil(s, 50);
      return percentil(
        xs.map((x) => Math.abs(x - med)).sort((x, y) => x - y),
        50,
      );
    }
    case 'iqr':
      return iqr;
    case 'percentile':
      return percentil(s, p);
    case 'outliers':
      return xs.filter((x) => x < min || x > max).length;
    case 'first':
      return primero;
    case 'last':
      return ultimo;
    case 'change':
      return ultimo - primero;
    case 'growth':
      return finito(dividir(100 * (ultimo - primero), Math.abs(primero)));
    case 'trimmed':
      return media(s.slice(Math.floor(n / 10), n - Math.floor(n / 10)));
    case 'abs':
      return sumar(xs.map(Math.abs));
    default:
      return null;
  }
}

export function parejas(m: Medida, xs: number[], ys: number[]): number | null {
  if (!xs.length || xs.length !== ys.length) return null;
  const x = media(xs),
    y = media(ys);
  const vx = media(xs.map((a) => (a - x) ** 2)),
    vy = media(ys.map((b) => (b - y) ** 2));
  const cov = media(xs.map((a, i) => (a - x) * (ys[i]! - y)));
  const prod = sumar(xs.map((a, i) => a * ys[i]!));
  switch (m) {
    case 'corr':
      return finito(dividir(cov, Math.sqrt(vx * vy)));
    case 'r2':
      return finito(dividir(cov ** 2, vx * vy));
    case 'cov':
      return cov;
    case 'slope':
      return finito(dividir(cov, vx));
    case 'intercept':
      return finito(y - x * dividir(cov, vx));
    case 'weighted':
      return ys.some((b) => b < 0) ? null : finito(dividir(prod, sumar(ys)));
    case 'product':
      return prod;
    case 'ratio':
      return finito(dividir(sumar(xs), sumar(ys)));
    case 'diff':
      return sumar(xs) - sumar(ys);
    case 'mae':
      return media(xs.map((a, i) => Math.abs(a - ys[i]!)));
    case 'rmse':
      return Math.sqrt(media(xs.map((a, i) => (a - ys[i]!) ** 2)));
    default:
      return null;
  }
}

function dato(r: BasesRecord, c: BasesField) {
  if (c.kind === 'attachment') return r.attachments?.[c.id]?.map((a) => a.name);
  if (c.kind === 'link') return r.links?.[c.id];
  return r.data[c.id];
}
function medir(rs: BasesRecord[], p: Plan) {
  if (p.medida === 'count') return rs.length;
  const distintos = ['distinct', 'unique', 'repeat'].includes(p.medida);
  const valores = new Set<string>(),
    xs: number[] = [],
    px: number[] = [],
    py: number[] = [];
  let llenas = 0;
  for (const r of rs) {
    const v = dato(r, p.x);
    if (v == null || v === '' || (Array.isArray(v) && v.length === 0)) continue;
    llenas++;
    if (distintos) valores.add(JSON.stringify(Array.isArray(v) ? v.toSorted() : v));
    if (typeof v === 'number' && Number.isFinite(v)) {
      xs.push(v);
      const y = p.y && dato(r, p.y);
      if (typeof y === 'number' && Number.isFinite(y)) {
        px.push(v);
        py.push(y);
      }
    }
  }
  switch (p.medida) {
    case 'filled':
      return llenas;
    case 'empty':
      return rs.length - llenas;
    case 'coverage':
      return finito(dividir(100 * llenas, rs.length));
    case 'distinct':
      return valores.size;
    case 'unique':
      return finito(dividir(100 * valores.size, llenas));
    case 'repeat':
      return llenas - valores.size;
    default:
      return [
        'corr',
        'r2',
        'cov',
        'slope',
        'intercept',
        'weighted',
        'product',
        'ratio',
        'diff',
        'mae',
        'rmse',
      ].includes(p.medida)
        ? parejas(p.medida, px, py)
        : estadistico(p.medida, xs, p.meta, p.percentil);
  }
}
export function tramos(c: BasesField | undefined): (keyof Opciones['grupo'])[] {
  if (!c) return ['exact'];
  switch (efectivo(c).kind) {
    case 'date':
      return ['exact', 'month', 'quarter', 'year'];
    case 'number':
      return ['exact', 'bins'];
    case 'text':
      return [
        'exact',
        'prefix',
        'length',
        ...(c.kind === 'email' ? ['domain' as const] : c.kind === 'url' ? ['host' as const] : []),
      ];
    default:
      return ['exact'];
  }
}
function claves(r: BasesRecord, p: Plan, t: T): string[] {
  if (!p.grupo) return [t('report.total')];
  const v = dato(r, p.grupo);
  if (Array.isArray(v)) return [...new Set(v)];
  if (v == null || v === '') return [];
  if (typeof v === 'boolean') return [t(v ? 'view.checked' : 'view.unchecked')];
  const s = String(v);
  switch (p.tramo) {
    case 'month':
      return [s.slice(0, 7)];
    case 'year':
      return [s.slice(0, 4)];
    case 'quarter':
      return [
        s.slice(0, 4) + ' · ' + t('report.quarter', { n: Math.ceil(Number(s.slice(5, 7)) / 3) }),
      ];
    case 'bins': {
      const a = Math.floor(Number(v) / p.paso) * p.paso;
      return ['[' + a + ', ' + (a + p.paso) + ')'];
    }
    case 'length':
      return [String(Array.from(s).length)];
    case 'prefix':
      return [Array.from(s).slice(0, p.paso).join('')];
    case 'domain':
      return [s.slice(s.lastIndexOf('@') + 1).toLowerCase()];
    case 'host':
      try {
        return [new URL(s).hostname];
      } catch {
        return [s];
      }
    default:
      return [s];
  }
}

export function agruparAnalisis(rs: BasesRecord[], p: Plan, t: T): Resultado[] {
  const grupos = new Map<string | null, BasesRecord[]>();
  for (const r of rs) {
    const keys = claves(r, p, t);
    for (const k of keys.length ? keys : [null]) {
      const g = grupos.get(k);
      if (g) g.push(r);
      else grupos.set(k, [r]);
    }
  }
  return Array.from(grupos, ([k, g]) => ({
    nombre: k ?? t('board.noValue'),
    n: g.length,
    valor: finito(medir(g, p) ?? NaN),
    resultado: null,
  }));
}
export function presentar(grupos: Resultado[], p: Plan): Resultado[] {
  const q = plegar(p.busca.trim());
  const buscados = q ? grupos.filter((g) => plegar(g.nombre).includes(q)) : grupos;
  const validos = buscados.flatMap((g) => g.valor ?? []).sort((a, b) => a - b);
  const lim = limites(validos),
    prom = media(validos);
  const filas = buscados.filter(({ valor: x, n }) => {
    switch (p.filtro) {
      case 'empty':
        return x === null;
      case 'filled':
        return x !== null;
      case 'repeat':
        return n > 1;
      case 'single':
        return n === 1;
      case 'all':
        return true;
      default:
        if (x === null) return false;
    }
    switch (p.filtro) {
      case 'gt':
        return x > p.meta;
      case 'lt':
        return x < p.meta;
      case 'eq':
        return x === p.meta;
      case 'mean':
        return x > prom;
      case 'low':
        return x < prom;
      case 'outliers':
        return x < lim.min || x > lim.max;
    }
  });
  const comparar = (a: string, b: string) => {
    const x = plegar(a),
      y = plegar(b);
    return x < y ? -1 : x > y ? 1 : 0;
  };
  filas.sort((a, b) => {
    switch (p.orden) {
      case 'az':
      case 'za':
        return comparar(a.nombre, b.nombre) * (p.orden === 'az' ? 1 : -1);
      case 'asc':
      case 'desc':
        return a.valor === null
          ? Number(b.valor !== null)
          : b.valor === null
            ? -1
            : (a.valor - b.valor) * (p.orden === 'asc' ? 1 : -1);
      case 'size':
        return b.n - a.n;
      default:
        return 0;
    }
  });
  const valores = filas.flatMap((g) => g.valor ?? []);
  const total = sumar(valores),
    avg = media(valores),
    sd = Math.sqrt(media(valores.map((x) => (x - avg) ** 2)));
  const ranks = new Map<number, number>();
  const porValor = valores.toSorted((a, b) => b - a);
  porValor.forEach((v, i) => {
    if (!ranks.has(v)) ranks.set(v, i + 1);
  });
  let acumulado = 0;
  return filas.slice(0, p.limite || filas.length).map((g, i) => {
    const x = g.valor;
    if (x === null) return g;
    acumulado += x;
    const anterior = filas[i - 1]?.valor ?? NaN;
    const calcular = () => {
      switch (p.modo) {
        case 'share':
          return dividir(100 * x, total);
        case 'running':
          return acumulado;
        case 'pareto':
          return dividir(100 * acumulado, total);
        case 'delta':
          return x - anterior;
        case 'relative':
          return dividir(100 * (x - anterior), Math.abs(anterior));
        case 'moving':
          return media(filas.slice(Math.max(0, i - 2), i + 1).flatMap((a) => a.valor ?? []));
        case 'rank':
          return ranks.get(x)!;
        case 'z':
          return dividir(x - avg, sd);
        case 'index':
          return dividir(100 * x, valores[0]!);
        case 'target':
          return x - p.meta;
        case 'attain':
          return dividir(100 * x, p.meta);
        case 'center':
          return x - avg;
        case 'normalize':
          return dividir(100 * (x - porValor.at(-1)!), porValor[0]! - porValor.at(-1)!);
        case 'abs':
          return Math.abs(x);
        default:
          return x;
      }
    };
    return { ...g, resultado: finito(calcular()) };
  });
}
