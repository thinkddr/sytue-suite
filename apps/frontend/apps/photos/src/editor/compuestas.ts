/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hace de una lista de ajustes un DOCUMENTO con capas: efectos, rangos de fusión y
 * estados guardados. El contrato es el de `apps/nucleo/photos/model/compuestas.go`, con los
 * mismos rangos (`model/testdata/esquema.json`) y los mismos casos.
 *
 * Aquí se comprueba y se nombra, no se pinta: eso lo hace el motor de Go (`nucleo.ts`).
 */
import type { Mezcla, TipoPaso } from './receta.js';

export type Limites = Readonly<Record<string, readonly [number, number]>>;
export const limites = <T extends Record<string, Limites>>(
  x: T,
): { readonly [K in keyof T]: Limites } => x;

export const COLOR = { r: [0, 1], g: [0, 1], b: [0, 1] } as const;
const DOS_COLORES = {
  r0: [0, 1],
  g0: [0, 1],
  b0: [0, 1],
  o0: [0, 1],
  r1: [0, 1],
  g1: [0, 1],
  b1: [0, 1],
  o1: [0, 1],
} as const;
const OPACO = { opacidad: [0, 1] } as const;
/**
 * Dónde puede estar lo que va en partes del marco: al recortar la foto, lo que lleva encima puede
 * quedarse muy lejos. Los mandos se quedan mucho más cerca.
 */
export const EN_EL_MARCO = [-40, 41] as const;
// Van en partes del lado largo del marco, que al recortarlo puede quedarse en muy poco.
const RADIO = { radio: [0, 2] } as const;
const LEJOS = { ...RADIO, distancia: [0, 4], angulo: [-180, 180] } as const;
const LUZ = { angulo: [-180, 180], elevacion: [0, 90] } as const;

/** Lo que se calcula de la silueta de una capa; las distancias, del lado largo del marco. */
export const RANGOS_EFECTO = limites({
  sombra: { ...LEJOS, ...COLOR, ...OPACO },
  resplandor: { ...RADIO, ...COLOR, ...OPACO },
  contorno: { ...RADIO, alineacion: [0, 2], ...COLOR, ...OPACO },
  colorencima: { ...COLOR, ...OPACO },
  degradadoencima: { modo: [0, 3], angulo: [-180, 180], ...DOS_COLORES, ...OPACO },
  sombrainterior: { ...LEJOS, ...COLOR, ...OPACO },
  resplandorinterior: { ...RADIO, ...COLOR, ...OPACO },
  bisel: { modo: [0, 3], ...RADIO, profundidad: [0, 5], ...LUZ, ...DOS_COLORES, ...OPACO },
  tresd: {
    ...RADIO,
    profundidad: [0, 5],
    ...LUZ,
    ...COLOR,
    ambiente: [0, 1],
    difusa: [0, 2],
    especular: [0, 2],
    brillo: [1, 128],
    ...OPACO,
  },
  desenfoque: RADIO,
});
export type TipoEfecto = keyof typeof RANGOS_EFECTO;

/** Los que pueden faltar en cada uno. */
export const OPCIONALES_EFECTO = limites({
  sombra: { intensidad: [0, 1], calado: [0, 1] },
  resplandor: { intensidad: [0, 1] },
  contorno: { relleno: [0, 2], angulo: [-180, 180], ...DOS_COLORES },
  colorencima: {},
  degradadoencima: { dx: [-1, 1], dy: [-1, 1], escala: [0.05, 5], escalay: [0.05, 5] },
  sombrainterior: { intensidad: [0, 1] },
  resplandorinterior: { intensidad: [0, 1], centro: [0, 1] },
  bisel: { suavizado: [0, 1], invertir: [0, 1], mezcla0: [0, 40], mezcla1: [0, 40] },
  tresd: {
    suavizado: [0, 1],
    ra: [0, 1],
    ga: [0, 1],
    ba: [0, 1],
    rs: [0, 1],
    gs: [0, 1],
    bs: [0, 1],
    angulo1: [-180, 180],
    elevacion1: [0, 90],
    r1: [0, 1],
    g1: [0, 1],
    b1: [0, 1],
    angulo2: [-180, 180],
    elevacion2: [0, 90],
    r2: [0, 1],
    g2: [0, 1],
    b2: [0, 1],
  },
  desenfoque: { conserva: [0, 1] },
} satisfies Record<TipoEfecto, Limites>);

export interface Efecto {
  tipo: TipoEfecto;
  params?: Record<string, number>;
  /** El perfil de un bisel, por parejas x, y. */
  puntos?: readonly number[];
  /** Los colores de un degradado, como los de un paso. */
  paradas?: readonly number[];
  mezcla?: Mezcla;
  oculto?: boolean;
}

/** Cuánto se nota una capa según el tono: el suyo y el de lo que tapa. */
export interface Rango {
  /** 0 es la luminancia; 1, 2 y 3, el rojo, el verde y el azul. */
  canal: number;
  capa?: readonly number[];
  fondo?: readonly number[];
  suave?: boolean;
}

export interface Fusion {
  /** En la que se mezcla: sin ella, 2,2; en 1, luz lineal. */
  gamma?: number;
  /** De lo que tapa un borde a lo que tapará. */
  cobertura?: readonly number[];
  rangos?: readonly Rango[];
}

export interface Consulta {
  etiqueta?: number;
  tipo?: TipoPaso;
  nombre?: string;
  bloqueo?: boolean;
  /** Hace lo contrario con las que no la cumplen. */
  resto?: boolean;
}

/** Una combinación guardada de capas a la vista; cada capa lleva en `vistas` la suya. */
export interface Estado {
  nombre: string;
  consulta?: Consulta;
}

export const MAX_NOMBRE = 80;
export const MAX_ETIQUETA = 7;
export const MAX_NIVELES = 8;
export const MAX_EFECTOS = 24;
export const MAX_PARTES = 16;
export const MAX_PARADAS = 24;
export const MAX_ESTADOS = 32;
export const MAX_PUNTOS_CURVA = 16;
/** Sitio, rojo, verde, azul y opacidad. */
export const NUMEROS_POR_PARADA = 5;

/** Los que eligen de una lista: con decimales, cada motor los redondearía a su manera. */
export const ENTEROS: readonly string[] = [
  'canal',
  'banda',
  'rango',
  'figura',
  'fuente',
  'niveles',
  'modo',
  'gama',
  'alineacion',
  'relleno',
  'calado',
  'centro',
  'conserva',
  'invertir',
  'mezcla0',
  'mezcla1',
  'fuera',
  'numero',
  'octavas',
  'semilla',
  'redondo',
  'encolor',
  'invertirx',
  'invertiry',
  'motivo',
  'espejoh',
  'espejov',
  'encaje',
  'espacio',
  'modelo',
  'luz',
  'canales',
  'original',
  'metodo',
  'alta',
  'ver',
  'perfil',
  'hueco',
  'solotextura',
  'columnas',
  'filas',
  'caras',
  'corta',
  'cuartos',
  'transparente',
  'cuadrada',
  'pixel',
  'texmodo',
  'texinvertida',
  'interpola',
  'mismopaso',
  'detras',
  'simetria',
  'espejo',
  'continuo',
  'suelto',
  'protege',
  'brocha',
  'ryb',
  'debajo',
  'fijas',
  'rejilla',
  'plano',
  'medios',
  'partes1',
  'partes2',
  'partes3',
  'tintaguias',
  'tintacolumnas',
  'tintamargenes',
  'tintalineas',
  'tintapartes',
  'medida',
  'clase1',
  'clase2',
  'clase3',
  'clase4',
  'cuadra',
  'conescala',
  'divisiones',
  'estilo',
  'extremo1',
  'extremo2',
  'izquierdas',
  'lado',
  'lados',
  'lineatinta',
  'nivel',
  'parimpar',
  'picos',
  'porarco',
  'proporcion',
  'punta1',
  'punta2',
  'puntafuera',
  'remate',
  'suave',
  'sueltas',
  'tapon',
  'tinta',
  'union',
];

// ── Comprobar ───────────────────────────────────────────────────────────────
// Todas devuelven el motivo, o `null` si vale.

/** NaN e infinito aparte: no son «fuera de rango», toda comparación con NaN es falsa. */
export function numero(
  nombre: string,
  v: unknown,
  [min, max]: readonly [number, number],
): string | null {
  if (!Number.isFinite(v)) return `${nombre} no es un número`;
  const n = v as number;
  return n < min || n > max ? `${nombre} = ${n}, fuera de [${min}, ${max}]` : null;
}

/** El primer motivo de una lista, sin mirar los que vienen detrás. */
export function primero<V>(lista: Iterable<V>, mal: (x: V) => string | null): string | null {
  for (const x of lista) {
    const m = mal(x);
    if (m) return m;
  }
  return null;
}

export function validaParams(
  tipo: string,
  params: Record<string, number>,
  esperados: Limites,
  opcionales: Limites = {},
): string | null {
  for (const [nombre, v] of Object.entries(params)) {
    const lim = esperados[nombre] ?? opcionales[nombre];
    if (!lim) return `${tipo} no admite el parámetro «${nombre}»`;
    const m = numero(`${tipo}.${nombre}`, v, lim);
    if (m) return m;
    if (ENTEROS.includes(nombre) && !Number.isInteger(v))
      return `${tipo}.${nombre} es de una lista`;
  }
  const falta = Object.keys(esperados).find((nombre) => !(nombre in params));
  return falta ? `a ${tipo} le falta el parámetro «${falta}»` : null;
}

/** Una curva de tono a cantidad. Sin puntos es que no hay. */
export function curva(nombre: string, puntos: readonly number[] = []): string | null {
  const n = puntos.length;
  if (n === 0) return null;
  if (n % 2 !== 0 || n < 4 || n > 2 * MAX_PUNTOS_CURVA) {
    return `${nombre} son de 2 a ${MAX_PUNTOS_CURVA} puntos`;
  }
  return primero(
    puntos.entries(),
    ([i, v]) =>
      numero(nombre, v, [0, 1]) ??
      (i % 2 === 0 && i > 0 && v <= puntos[i - 2]!
        ? 'los puntos van de izquierda a derecha'
        : null),
  );
}

export function validaParadas(paradas: readonly number[] = []): string | null {
  const n = paradas.length;
  if (n === 0) return null;
  const N = NUMEROS_POR_PARADA;
  if (n % N !== 0 || n < 2 * N || n > MAX_PARADAS * N) {
    return `un degradado son de 2 a ${MAX_PARADAS} colores`;
  }
  return primero(
    paradas.entries(),
    ([i, v]) =>
      numero('paradas', v, [0, 1]) ??
      (i % N === 0 && i > 0 && v < paradas[i - N]! ? 'los colores van en orden' : null),
  );
}

/** Tampoco una mitad suelta de un carácter: Go no la escribiría igual en la huella. */
export const conControl = (s: string): boolean =>
  /\p{Cs}/u.test(s) || Array.from(s).some((c) => c < ' ' && c !== '\n');

/** Lo escrito, como nombre de una capa. */
export const nombreLimpio = (s: string): string =>
  Array.from(
    s
      .trim()
      .replaceAll(/\p{Cc}/gu, ' ')
      .replaceAll(/\p{Cs}/gu, ''),
  )
    .slice(0, MAX_NOMBRE)
    .join('');

export const letrero = (que: string, s = '', max = MAX_NOMBRE): string | null =>
  Array.from(s).length > max || conControl(s) || s.includes('\n')
    ? `${que}: hasta ${max} caracteres, y ninguno de control`
    : null;

export const etiquetaMala = (n: unknown): string | null =>
  n === undefined || (Number.isInteger(n) && (n as number) >= 0 && (n as number) <= MAX_ETIQUETA)
    ? null
    : `no hay etiqueta ${JSON.stringify(n)}`;

export function validaEfecto(e: Efecto, mezclas: readonly string[]): string | null {
  const esperados = RANGOS_EFECTO[e.tipo] as Limites | undefined;
  if (!esperados) return `efecto desconocido «${e.tipo}»`;
  return (
    validaParams(`efecto ${e.tipo}`, e.params ?? {}, esperados, OPCIONALES_EFECTO[e.tipo]) ??
    (e.mezcla && ((e.mezcla as string) === 'borrar' || !mezclas.includes(e.mezcla))
      ? `modo de fusión «${e.mezcla}»`
      : null) ??
    (e.puntos && e.tipo !== 'bisel' && e.tipo !== 'tresd' ? 'ese efecto no lleva perfil' : null) ??
    (e.paradas && e.tipo !== 'degradadoencima' && e.tipo !== 'contorno'
      ? 'ese efecto no lleva degradado'
      : null) ??
    curva('el perfil', e.puntos) ??
    validaParadas(e.paradas)
  );
}

export function validaFusion(f: Fusion): string | null {
  const rangos = f.rangos ?? [];
  return (
    (f.gamma ? numero('fusion.gamma', f.gamma, [0.5, 3]) : null) ??
    curva('la cobertura', f.cobertura) ??
    primero(rangos.entries(), ([i, r]) =>
      ![0, 1, 2, 3].includes(r.canal) || rangos.slice(0, i).some((o) => o.canal === r.canal)
        ? 'los rangos de fusión son uno por canal'
        : (curva('un rango', r.capa) ?? curva('un rango', r.fondo)),
    )
  );
}

export const validaEstado = (e: Estado, hayTipo: (t: string) => boolean): string | null =>
  (e.nombre ? null : 'un estado de capas necesita nombre') ??
  letrero('un estado', e.nombre) ??
  etiquetaMala(e.consulta?.etiqueta) ??
  (e.consulta?.tipo && !hayTipo(e.consulta.tipo)
    ? `paso desconocido «${e.consulta.tipo}»`
    : null) ??
  letrero('lo que se busca', e.consulta?.nombre);

// ── Escribir, byte a byte como Go ───────────────────────────────────────────

/**
 * Seis decimales como CADENA, igual que `fmt.Sprintf("%.6f")`.
 *
 * `toFixed` y `%.6f` redondean el mismo valor binario, así que coinciden en
 * todo lo que sale de un deslizador. La única diferencia conocida es el cero
 * negativo: Go imprime «-0.000000» y JS «0.000000». Se conserva el signo aquí
 * para que la huella no cambie por un `0 * -1`.
 */
export function fijo6(v: number): string {
  const s = v.toFixed(6);
  return Object.is(v, -0) || (v < 0 && s === '0.000000') ? '-0.000000' : s;
}

/** Como `json.Marshal`: Go escapa además estos cinco. */
export const cadena = (s: string): string =>
  JSON.stringify(s).replace(
    /[<>&\u2028\u2029]/g,
    (c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`,
  );

/** Un objeto con sus claves en orden; las vacías no salen. */
export const objeto = (claves: Record<string, string | false | 0 | undefined>): string =>
  `{${Object.entries(claves)
    .filter(([, v]) => v)
    .sort(([a], [b]) => (a < b ? -1 : 1))
    .map(([k, v]) => `${cadena(k)}:${v}`)
    .join(',')}}`;

export const varios = <V>(v: readonly V[] | undefined, como: (x: V) => string): string | false =>
  !!v?.length && `[${v.map(como).join(',')}]`;
export const numerosDe = (v: readonly number[] | undefined): string | false =>
  varios(v, (x) => `"${fijo6(x)}"`);
export const paramsDe = (params: Record<string, number> | undefined): string | false =>
  Object.keys(params ?? {}).length > 0 &&
  objeto(Object.fromEntries(Object.entries(params!).map(([n, v]) => [n, `"${fijo6(v)}"`])));

export const efectoCanonico = (e: Efecto): string =>
  objeto({
    tipo: cadena(e.tipo),
    params: paramsDe(e.params),
    puntos: numerosDe(e.puntos),
    paradas: numerosDe(e.paradas),
    mezcla: e.mezcla && cadena(e.mezcla),
    oculto: e.oculto && 'true',
  });

export const fusionCanonica = (f: Fusion): string =>
  objeto({
    gamma: !!f.gamma && `"${fijo6(f.gamma)}"`,
    cobertura: numerosDe(f.cobertura),
    rangos: varios(f.rangos, (r) =>
      objeto({
        canal: String(r.canal),
        capa: numerosDe(r.capa),
        fondo: numerosDe(r.fondo),
        suave: r.suave && 'true',
      }),
    ),
  });

export const estadoCanonico = ({ nombre, consulta: c }: Estado): string =>
  objeto({
    nombre: cadena(nombre),
    consulta:
      c &&
      objeto({
        etiqueta: c.etiqueta !== undefined && String(c.etiqueta),
        tipo: c.tipo && cadena(c.tipo),
        nombre: c.nombre && cadena(c.nombre),
        bloqueo: c.bloqueo !== undefined && String(c.bloqueo),
        resto: c.resto && 'true',
      }),
  });
