/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas que se pueden dibujar, con qué empieza cada una, y sus mandos: los suyos, los de su relleno
 * y los de su línea. Lo lee también la app nativa.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import type { Accion, Mando, Medida, Si } from './catalogo.js';
import type { Paso } from './receta.js';
import { esRecta, NUMEROS_POR_NUDO_DE_CURVA, type Figura } from './trazado.js';

type Params = Readonly<Record<string, number>>;

/** Una de las que se eligen para dibujar. Sin figura, lleva sus curvas. */
export interface FormaNueva {
  rotulo: Clave;
  figura?: Exclude<Figura, ''>;
  params: Params;
  curvas?: Paso['curvas'];
  texto?: string;
}

const PICO = 0;
/** Un nudo sin asas. */
const nudo = (x: number, y: number): number[] => [
  PICO,
  x,
  y,
  ...Array.from({ length: NUMEROS_POR_NUDO_DE_CURVA - 3 }, () => 0),
];

/** Un código nuevo lleva algo, que vacío no se puede dibujar. */
export const TEXTO_DE_QR = 'https://sytue.eu';

export const FORMAS = {
  rectangulo: { rotulo: 'editor.rectangle', figura: 'rectangulo', params: { esquina1: 0 } },
  elipse: { rotulo: 'editor.ellipse', figura: 'elipse', params: {} },
  linea: {
    rotulo: 'editor.line',
    params: { estirar: 0.01 },
    curvas: [{ nudos: [...nudo(0, 0.5), ...nudo(1, 0.5)] }],
  },
  flecha: {
    rotulo: 'editor.arrow',
    figura: 'flecha',
    params: {
      cuerpo: 0.4,
      extremo1: 0,
      largo1: 0.75,
      hondo1: 0,
      extremo2: 1,
      largo2: 0.75,
      hondo2: 0,
      proporcion: 1,
    },
  },
  redondeado: {
    rotulo: 'editor.roundedRectangle',
    figura: 'rectangulo',
    params: { esquina1: 0.25 },
  },
  triangulo: { rotulo: 'editor.triangle', figura: 'triangulo', params: { punta: 0.5 } },
  rombo: { rotulo: 'editor.diamond', figura: 'rombo', params: { medio: 0.5 } },
  trapecio: {
    rotulo: 'editor.trapezoid',
    figura: 'trapecio',
    params: { izquierda: 0.25, derecha: 0.75 },
  },
  poligono: { rotulo: 'editor.polygon', figura: 'poligono', params: { lados: 5, curva: 0 } },
  estrella: {
    rotulo: 'editor.star',
    figura: 'estrella',
    params: { lados: 5, radio: 0.45, redondeo: 0, redondeo2: 0, izquierda: 0, derecha: 0 },
  },
  estrelladoble: {
    rotulo: 'editor.doubleStar',
    figura: 'estrelladoble',
    params: { lados: 8, radio: 0.5, radio2: 0.75 },
  },
  estrellacuadrada: {
    rotulo: 'editor.squareStar',
    figura: 'estrellacuadrada',
    params: { lados: 5, corte: 0.35 },
  },
  rosquilla: {
    rotulo: 'editor.donut',
    figura: 'rosquilla',
    params: { radio: 0.5, inicio: 0, fin: 0 },
  },
  tarta: { rotulo: 'editor.pie', figura: 'tarta', params: { radio: 0, inicio: 90, fin: 0 } },
  segmento: {
    rotulo: 'editor.segment',
    figura: 'segmento',
    params: { giro: 0, arriba: 0.35, abajo: 0 },
  },
  luna: { rotulo: 'editor.crescent', figura: 'luna', params: { izquierda: -1, derecha: -0.4 } },
  engranaje: {
    rotulo: 'editor.cog',
    figura: 'engranaje',
    params: { lados: 8, radio: 0.72, agujero: 0.35, diente: 0.4, base: 0.6, curva: 0 },
  },
  nube: { rotulo: 'editor.cloud', figura: 'nube', params: { lados: 9, radio: 0.8 } },
  bocadillo: {
    rotulo: 'editor.callout',
    figura: 'bocadillo',
    params: { esquina1: 0.3, cola: 0.25, colax: 0.3, colaancho: 0.2, colafin: 0.15 },
  },
  bocadilloelipse: {
    rotulo: 'editor.calloutEllipse',
    figura: 'bocadilloelipse',
    params: { cola: 0.2, colafin: 0.1, colaancho: 30, colagiro: -30 },
  },
  gota: {
    rotulo: 'editor.tear',
    figura: 'gota',
    params: { bola: 0.35, curva: 0.5, punta: 0.5, doblez: 0 },
  },
  corazon: { rotulo: 'editor.heart', figura: 'corazon', params: { lobulos: 0.5 } },
  espiral: {
    rotulo: 'editor.spiral',
    figura: 'espiral',
    params: {
      estilo: 0,
      vueltas: 4,
      arco: 90,
      radio: 0,
      caida: 0.3,
      divisiones: 12,
      sesgo: 0,
    },
  },
  qr: { rotulo: 'editor.qrCode', figura: 'qr', params: { nivel: 1 }, texto: TEXTO_DE_QR },
  gato: { rotulo: 'editor.cat', figura: 'gato', params: {} },
} as const satisfies Record<string, FormaNueva>;
export type Forma = keyof typeof FORMAS;

/** Con qué se dibuja la primera: después, con lo de la última. */
export const ESTILO_DE_FORMA: Params = {
  tinta: 1,
  r: 1,
  g: 1,
  b: 1,
  tapa: 1,
  lineatinta: 0,
  lr: 0,
  lg: 0,
  lb: 0,
  ltapa: 1,
  grosor: 0.005,
};

// ── Lo que dice un código QR ────────────────────────────────────────────────

/** Uno de los campos de los que sale: cómo se rellena, y con qué teclado en un teléfono. */
export interface CampoDeQR {
  id: string;
  rotulo: Clave;
  que?: 'largo' | 'siono' | 'lista';
  teclado?: 'tel' | 'email' | 'url' | 'decimal';
  opciones?: readonly NombreDeQR[];
}
/** Un nombre propio no se traduce. */
export type NombreDeQR = { id: string } & ({ rotulo: Clave } | { nombre: string });
export type TipoDeQR = NombreDeQR & { campos: readonly CampoDeQR[] };

const campo = (id: string, rotulo: Clave, mas: Omit<CampoDeQR, 'id' | 'rotulo'> = {}) => ({
  id,
  rotulo,
  ...mas,
});
const TELEFONO = campo('telefono', 'editor.qrPhone', { teclado: 'tel' });
const CORREO = campo('correo', 'editor.qrEmail', { teclado: 'email' });
const MENSAJE = campo('mensaje', 'editor.qrMessage', { que: 'largo' });

/** De qué puede ser, con los campos que lee y escribe `trazado/datosqr.go`. */
export const TIPOS_DE_QR: readonly TipoDeQR[] = [
  { id: 'texto', rotulo: 'editor.text', campos: [campo('texto', 'editor.text', { que: 'largo' })] },
  {
    id: 'enlace',
    rotulo: 'editor.qrLink',
    campos: [campo('enlace', 'editor.qrLink', { teclado: 'url' })],
  },
  { id: 'telefono', rotulo: 'editor.qrPhone', campos: [TELEFONO] },
  { id: 'sms', rotulo: 'editor.qrSms', campos: [TELEFONO, MENSAJE] },
  {
    id: 'correo',
    rotulo: 'editor.qrEmail',
    campos: [CORREO, campo('asunto', 'editor.qrSubject'), MENSAJE],
  },
  { id: 'whatsapp', nombre: 'WhatsApp', campos: [TELEFONO, MENSAJE] },
  {
    id: 'facetime',
    nombre: 'FaceTime',
    campos: [
      campo('quien', 'editor.qrWho', { teclado: 'email' }),
      campo('solovoz', 'editor.qrAudioOnly', { que: 'siono' }),
    ],
  },
  {
    id: 'sitio',
    rotulo: 'editor.qrLocation',
    campos: [
      campo('latitud', 'editor.qrLatitude', { teclado: 'decimal' }),
      campo('longitud', 'editor.qrLongitude', { teclado: 'decimal' }),
      campo('altitud', 'editor.qrAltitude', { teclado: 'decimal' }),
    ],
  },
  {
    id: 'wifi',
    rotulo: 'editor.qrWifi',
    campos: [
      campo('red', 'editor.qrNetwork'),
      campo('seguridad', 'editor.qrSecurity', {
        que: 'lista',
        opciones: [
          { id: 'WPA', nombre: 'WPA' },
          { id: 'WEP', nombre: 'WEP' },
          { id: 'nopass', rotulo: 'editor.qrNoPassword' },
        ],
      }),
      campo('clave', 'editor.qrPassword'),
      campo('oculta', 'editor.qrHidden', { que: 'siono' }),
    ],
  },
  {
    id: 'contacto',
    rotulo: 'editor.qrContact',
    campos: [
      campo('nombre', 'editor.qrFirstName'),
      campo('apellidos', 'editor.qrLastName'),
      campo('empresa', 'editor.qrCompany'),
      campo('cargo', 'editor.qrJob'),
      campo('movil', 'editor.qrMobile', { teclado: 'tel' }),
      TELEFONO,
      CORREO,
      campo('web', 'editor.qrWeb', { teclado: 'url' }),
      campo('calle', 'editor.qrStreet'),
      campo('ciudad', 'editor.qrCity'),
      campo('region', 'editor.qrRegion'),
      campo('postal', 'editor.qrPostal'),
      campo('pais', 'editor.qrCountry'),
      campo('nota', 'editor.qrNote', { que: 'largo' }),
    ],
  },
];

// ── Los mandos ──────────────────────────────────────────────────────────────

type Limites = readonly [number, number];
type Mas = { si?: readonly Si[]; de?: Clave; n?: number; medida?: Medida };

const barra =
  (formato: 'porciento' | 'grados' | 'entero' | 'suelto' | 'largo') =>
  (p: string, rotulo: Clave, limites: Limites, mas: Mas = {}): Mando => ({
    que: 'deslizador',
    p,
    rotulo,
    formato,
    limites,
    ...mas,
  });
const parte = (p: string, rotulo: Clave, limites: Limites = [0, 1], mas: Mas = {}): Mando =>
  barra('porciento')(p, rotulo, limites, mas);
const grados = barra('grados');
const cuantos = barra('entero');
const largo = barra('largo');
const si = (p: string, rotulo: Clave, mas: Mas = {}): Mando => ({
  que: 'interruptor',
  p,
  rotulo,
  ...mas,
});
const lista = (p: string, rotulo: Clave, opciones: readonly Clave[], mas: Mas = {}): Mando => ({
  que: 'lista',
  p,
  rotulo,
  opciones,
  desde: 0,
  ...mas,
});
const botones = (
  acciones: readonly Accion[],
  mas: Mas & { rotulo?: Clave; elegible?: true } = {},
): Mando => ({
  que: 'acciones',
  acciones,
  ...mas,
});
const es = (p: string, ...vale: number[]): Si => ({ p, vale });
const noEs = (p: string, ...no: number[]): Si => ({ p, no });

const A_LAS = [
  'editor.anchorNW',
  'editor.anchorNE',
  'editor.anchorSE',
  'editor.anchorSW',
] as const satisfies readonly Clave[];
const DE_ESQUINA: readonly Clave[] = [
  'editor.round',
  'editor.straight',
  'editor.concave',
  'editor.cutout',
];
/** Las cuatro a la vez, o cada una por su lado. */
const ESQUINAS: readonly Mando[] = [
  lista('clase1', 'editor.shapeCorners', DE_ESQUINA, { si: [es('sueltas', 0)] }),
  parte('esquina1', 'editor.radius', [0, 1], { si: [es('sueltas', 0), es('fijas', 0)] }),
  largo('esquina1', 'editor.radius', [0, 0.5], { si: [es('sueltas', 0), es('fijas', 1)] }),
  ...A_LAS.flatMap((de, i) => [
    lista(`clase${i + 1}`, 'editor.shapeCorners', DE_ESQUINA, { de, si: [es('sueltas', 1)] }),
    parte(`esquina${i + 1}`, 'editor.radius', [0, 1], {
      de,
      si: [es('sueltas', 1), es('fijas', 0)],
    }),
    largo(`esquina${i + 1}`, 'editor.radius', [0, 0.5], {
      de,
      si: [es('sueltas', 1), es('fijas', 1)],
    }),
  ]),
  si('sueltas', 'editor.separateCorners'),
  si('fijas', 'editor.fixedSizes'),
];

const EXTREMOS: readonly Clave[] = [
  'editor.selNone',
  'editor.arrow',
  'editor.tail',
  'editor.circle',
  'editor.square',
  'editor.diamond',
  'editor.round',
];
const deExtremo = (n: 1 | 2, de: Clave): Mando[] => [
  lista(`extremo${n}`, 'editor.shape', EXTREMOS, { de }),
  parte(`largo${n}`, 'editor.length', [0, 2], { de, si: [noEs(`extremo${n}`, 0)] }),
  parte(`hondo${n}`, 'editor.depth', [-1, 1], { de, si: [es(`extremo${n}`, 1, 2)] }),
];

/** Copia uno tal cual. */
const el = (p: string) => [p, 1, 0] as const;
const siempre = (v: number) => ['', 0, v] as const;
const alReves = (p: string, mas: number) => [p, -1, mas] as const;

const DE_TARTA: readonly Mando[] = [
  parte('radio', 'editor.holeRadius'),
  grados('inicio', 'editor.startAngle', [0, 360]),
  grados('fin', 'editor.endAngle', [0, 360]),
  grados('fin', 'editor.totalAngle', [1, 360], { medida: 'total' }),
  botones([
    { rotulo: 'editor.invertAngles', pone: { inicio: el('fin'), fin: el('inicio') } },
    { rotulo: 'editor.closeCircle', pone: { fin: el('inicio') } },
  ]),
];

const DIBUJADAS = [0, 1, 5];

/** Los de cada figura. El `p` de una que gira o que cuenta vueltas puede salir en dos: uno por medida. */
export const MANDOS_DE_FIGURA: Record<Figura, readonly Mando[]> = {
  '': [si('parimpar', 'editor.alternateFill')],
  // Lo que la hace son las que lleva dentro.
  compuesta: [],
  rectangulo: ESQUINAS,
  elipse: [
    botones(
      [
        {
          rotulo: 'editor.donut',
          figura: 'rosquilla',
          pone: { radio: siempre(0.5), inicio: siempre(0), fin: siempre(0) },
        },
        {
          rotulo: 'editor.pie',
          figura: 'tarta',
          pone: { radio: siempre(0), inicio: siempre(90), fin: siempre(0) },
        },
      ],
      { rotulo: 'editor.convertTo' },
    ),
  ],
  triangulo: [
    parte('punta', 'editor.topPoint'),
    botones([{ rotulo: 'editor.symmetryMirror', pone: { punta: alReves('punta', 1) } }]),
  ],
  rombo: [
    parte('medio', 'editor.midPoint'),
    botones([{ rotulo: 'editor.symmetryMirror', pone: { medio: alReves('medio', 1) } }]),
  ],
  trapecio: [
    parte('izquierda', 'editor.leftPoint'),
    parte('derecha', 'editor.rightPoint'),
    botones([
      {
        rotulo: 'editor.symmetryMirror',
        pone: { izquierda: alReves('derecha', 1), derecha: alReves('izquierda', 1) },
      },
      { rotulo: 'editor.shapeOpposite', pone: { espejov: alReves('espejov', 1) } },
    ]),
  ],
  poligono: [
    cuantos('lados', 'editor.sides', [3, 40]),
    parte('curva', 'editor.curve', [-1, 1]),
    si('suave', 'editor.smoothPoints'),
  ],
  estrella: [
    cuantos('lados', 'editor.starPoints', [3, 40]),
    parte('radio', 'editor.innerRadius'),
    parte('redondeo', 'editor.outerRound'),
    parte('redondeo2', 'editor.innerRound'),
    parte('izquierda', 'editor.leftCurve', [-1, 1]),
    parte('derecha', 'editor.rightCurve', [-1, 1]),
  ],
  estrelladoble: [
    cuantos('lados', 'editor.starPoints', [3, 40]),
    parte('radio', 'editor.innerRadius'),
    parte('radio2', 'editor.pointRadius'),
  ],
  estrellacuadrada: [cuantos('lados', 'editor.sides', [3, 40]), parte('corte', 'editor.cutout')],
  flecha: [
    parte('cuerpo', 'editor.bodyThickness'),
    ...deExtremo(1, 'editor.start'),
    ...deExtremo(2, 'editor.end'),
    si('proporcion', 'editor.keepHeads'),
    botones([
      {
        rotulo: 'editor.endsSwap',
        pone: {
          extremo1: el('extremo2'),
          largo1: el('largo2'),
          hondo1: el('hondo2'),
          extremo2: el('extremo1'),
          largo2: el('largo1'),
          hondo2: el('hondo1'),
        },
      },
    ]),
  ],
  rosquilla: DE_TARTA,
  tarta: DE_TARTA,
  segmento: [
    grados('giro', 'editor.angle', [-180, 180]),
    parte('arriba', 'editor.upperLine'),
    parte('abajo', 'editor.lowerLine'),
    botones([
      { rotulo: 'editor.symmetryMirror', pone: { arriba: el('abajo'), abajo: el('arriba') } },
      // Lo que falta del círculo, si solo le falta un trozo.
      {
        rotulo: 'editor.shapeOpposite',
        si: [es('abajo', 0), noEs('arriba', 0)],
        pone: { arriba: siempre(0), abajo: alReves('arriba', 1) },
      },
      {
        rotulo: 'editor.shapeOpposite',
        si: [es('arriba', 0), noEs('abajo', 0)],
        pone: { abajo: siempre(0), arriba: alReves('abajo', 1) },
      },
    ]),
  ],
  luna: [
    parte('izquierda', 'editor.leftCurve', [-1, 1]),
    parte('derecha', 'editor.rightCurve', [-1, 1]),
    botones([
      {
        rotulo: 'editor.symmetryMirror',
        pone: { izquierda: alReves('derecha', 0), derecha: alReves('izquierda', 0) },
      },
      {
        rotulo: 'editor.shapeOpposite',
        si: [es('izquierda', -1), noEs('derecha', 1)],
        pone: { izquierda: el('derecha'), derecha: siempre(1) },
      },
      {
        rotulo: 'editor.shapeOpposite',
        si: [es('derecha', 1), noEs('izquierda', -1)],
        pone: { izquierda: siempre(-1), derecha: el('izquierda') },
      },
    ]),
  ],
  engranaje: [
    cuantos('lados', 'editor.teeth', [3, 60]),
    parte('radio', 'editor.innerRadius'),
    parte('agujero', 'editor.holeRadius'),
    parte('diente', 'editor.toothSize'),
    parte('base', 'editor.notchSize'),
    parte('curva', 'editor.curve', [-1, 1]),
  ],
  nube: [cuantos('lados', 'editor.bubbles', [3, 40]), parte('radio', 'editor.innerRadius')],
  bocadillo: [
    ...ESQUINAS,
    parte('cola', 'editor.length', [0, 1], { de: 'editor.tail' }),
    parte('colax', 'editor.position', [0, 1], { de: 'editor.tail' }),
    parte('colaancho', 'editor.width', [0, 1], { de: 'editor.tail' }),
    parte('colafin', 'editor.end', [-1, 2], { de: 'editor.tail' }),
  ],
  bocadilloelipse: [
    parte('cola', 'editor.length', [0, 1], { de: 'editor.tail', si: [es('fijas', 0)] }),
    largo('cola', 'editor.length', [0, 0.5], { de: 'editor.tail', si: [es('fijas', 1)] }),
    grados('colagiro', 'editor.position', [-90, 90], { de: 'editor.tail' }),
    grados('colaancho', 'editor.width', [0, 180], { de: 'editor.tail' }),
    parte('colafin', 'editor.end', [-1, 2], { de: 'editor.tail' }),
    si('fijas', 'editor.fixedSizes'),
  ],
  gota: [
    parte('bola', 'editor.ballSize', [0, 1], { si: [es('fijas', 0)] }),
    largo('bola', 'editor.ballSize', [0, 0.5], { si: [es('fijas', 1)] }),
    parte('curva', 'editor.curve'),
    parte('punta', 'editor.topPoint'),
    parte('doblez', 'editor.bend', [-1, 1]),
    si('fijas', 'editor.fixedSizes'),
  ],
  corazon: [parte('lobulos', 'editor.lobes')],
  espiral: [
    lista('estilo', 'editor.layerKind', [
      'editor.linear',
      'editor.spiralDecay',
      'editor.spiralSemi',
      'editor.spiralDouble',
      'editor.guideSpiral',
      'editor.spiralExact',
    ]),
    cuantos('vueltas', 'editor.turns', [0, 50], { medida: 'enteras' }),
    grados('vueltas', 'editor.partialTurn', [0, 359], { medida: 'resto' }),
    parte('radio', 'editor.innerRadius', [0, 1], { si: [es('estilo', ...DIBUJADAS)] }),
    grados('arco', 'editor.arcAngle', [5, 270], { si: [es('estilo', 0, 1)] }),
    parte('caida', 'editor.decay', [0, 0.95], { si: [es('estilo', 1)] }),
    si('porarco', 'editor.decayPerArc', { si: [es('estilo', 1)] }),
    si('tapon', 'editor.spiralCap', { si: [es('estilo', 1)] }),
    cuantos('divisiones', 'editor.gridDivisions', [3, 100], { si: [es('estilo', 5)] }),
    parte('sesgo', 'editor.bias', [-1, 1], { si: [es('estilo', 5)] }),
    si('picos', 'editor.straightSegments'),
    si('izquierdas', 'editor.counterclockwise'),
  ],
  qr: [{ que: 'qr' }, cuantos('nivel', 'editor.qrLevel', [0, 3])],
  gato: [],
};

const TINTAS: readonly Clave[] = [
  'editor.selNone',
  'editor.color',
  'editor.linear',
  'editor.elliptical',
  'editor.radial',
  'editor.conical',
];
export const LISA = 1;
export const LINEAL = 2;
export const ELIPTICA = 3;
const DE_DEGRADADO = [2, 3, 4, 5];

/** Los de una de las dos tintas: la del relleno o la de la línea. */
const deTinta = (p: 'tinta' | 'lineatinta', de: Clave): Mando[] => {
  const l = p === 'tinta' ? '' : 'l';
  const conDegradado = [es(p, ...DE_DEGRADADO)];
  const cual = p === 'tinta' ? 'paradas' : 'paradaslinea';
  return [
    lista(p, de, TINTAS),
    {
      que: 'color',
      p: [`${l}r`, `${l}g`, `${l}b`],
      rotulo: 'editor.color',
      de,
      si: [es(p, LISA)],
    },
    { que: 'degradado', colores: 2, cual, si: conDegradado },
    parte(`${l}grueso`, 'editor.stretch', [0.1, 4], { de, si: [es(p, ELIPTICA)] }),
    botones(
      [
        {
          rotulo: 'editor.rotate',
          pone: {
            [`${l}x0`]: alReves(`${l}y0`, 1),
            [`${l}y0`]: el(`${l}x0`),
            [`${l}x1`]: alReves(`${l}y1`, 1),
            [`${l}y1`]: el(`${l}x1`),
          },
        },
        { rotulo: 'editor.gradientReverse', pone: {}, invierte: cual },
      ],
      { si: conDegradado },
    ),
    parte(`${l}tapa`, 'editor.opacity', [0, 1], { de, si: [noEs(p, 0)] }),
  ];
};

const RAYAS = ['raya1', 'hueco1', 'raya2', 'hueco2', 'raya3', 'hueco3'] as const;
/** Unas rayas puestas: las que no se dicen se quitan. */
const rayas = (r: readonly number[], remate?: number): Accion['pone'] => ({
  ...Object.fromEntries(RAYAS.map((p, i) => [p, siempre(r[i] ?? 0)])),
  ...(remate === undefined ? {} : { remate: siempre(remate) }),
});
const REDONDO = 1;

const CABEZAS: readonly Clave[] = [
  'editor.selNone',
  'editor.arrow',
  'editor.headOpen',
  'editor.headSharp',
  'editor.headDouble',
  'editor.circle',
  'editor.square',
  'editor.diamond',
  'editor.headBar',
  'editor.headArrowHollow',
  'editor.headCircleHollow',
  'editor.headSquareHollow',
  'editor.headDiamondHollow',
  'editor.tail',
];

export interface GrupoDeForma {
  /** Sin él, va a la vista; con él, plegado. */
  rotulo?: Clave;
  si?: readonly Si[];
  /** Solo si alguna de sus curvas tiene cabos. */
  conCabos?: true;
  /** Solo si encierra algo. */
  conArea?: true;
  /** Dónde está y lo que mide: de una sin dibujar no se sabe. */
  deSitio?: true;
  mandos: readonly Mando[];
}

const CON_LINEA = [noEs('lineatinta', 0)];

/** Lo que lleva cualquier forma, además de lo de su figura. */
export const GRUPOS_DE_FORMA: readonly GrupoDeForma[] = [
  { conArea: true, mandos: deTinta('tinta', 'editor.shapeFill') },
  {
    mandos: [
      ...deTinta('lineatinta', 'editor.line'),
      largo('grosor', 'editor.lineWidth', [0, 0.05], { si: CON_LINEA }),
    ],
  },
  {
    rotulo: 'editor.lineEnds',
    si: CON_LINEA,
    mandos: [
      lista('lado', 'editor.position', ['editor.fxCenter', 'editor.fxInside', 'editor.fxOutside']),
      si('detras', 'editor.lineBehind'),
      lista('remate', 'editor.lineCap', ['editor.capButt', 'editor.round', 'editor.square']),
      lista('union', 'editor.shapeCorners', [
        'editor.joinMiter',
        'editor.round',
        'editor.joinBevel',
      ]),
      barra('suelto')('inglete', 'editor.miterLimit', [1, 20], { si: [es('union', 0)] }),
      si('conescala', 'editor.lineScales'),
    ],
  },
  {
    rotulo: 'editor.dashes',
    si: CON_LINEA,
    mandos: [
      botones(
        [
          { rotulo: 'editor.dashSolid', pone: rayas([]) },
          { rotulo: 'editor.dashes', pone: rayas([3, 2], 0) },
          { rotulo: 'editor.dots', pone: rayas([0, 2], REDONDO) },
          { rotulo: 'editor.dashDot', pone: rayas([4, 2, 0, 2], REDONDO) },
        ],
        { elegible: true },
      ),
      ...RAYAS.map((p, i) =>
        barra('suelto')(p, i % 2 ? 'editor.gap' : 'editor.dash', [0, 20], {
          n: Math.floor(i / 2) + 1,
        }),
      ),
      si('cuadra', 'editor.dashBalanced'),
      barra('suelto')('fase', 'editor.dashPhase', [-20, 20], { si: [es('cuadra', 0)] }),
    ],
  },
  {
    rotulo: 'editor.arrowheads',
    si: CON_LINEA,
    conCabos: true,
    mandos: [
      lista('punta1', 'editor.shape', CABEZAS, { de: 'editor.start' }),
      parte('talla1', 'editor.size', [0.1, 5], { de: 'editor.start', si: [noEs('punta1', 0)] }),
      lista('punta2', 'editor.shape', CABEZAS, { de: 'editor.end' }),
      parte('talla2', 'editor.size', [0.1, 5], { de: 'editor.end', si: [noEs('punta2', 0)] }),
      si('puntafuera', 'editor.headsOutside'),
      botones([
        {
          rotulo: 'editor.endsSwap',
          pone: {
            punta1: el('punta2'),
            punta2: el('punta1'),
            talla1: el('talla2'),
            talla2: el('talla1'),
          },
        },
      ]),
    ],
  },
  {
    rotulo: 'editor.linePressure',
    si: CON_LINEA,
    // Sin apretar menos en ningún sitio, no la lleva.
    mandos: [{ que: 'curva', opcional: true, plana: [0, 1, 1, 1] }],
  },
  {
    rotulo: 'editor.positionAndSize',
    deSitio: true,
    mandos: [
      parte('x', 'editor.posX'),
      parte('y', 'editor.posY'),
      largo('ancho', 'editor.width', [0.001, 1.5], { medida: 'ancho' }),
      largo('ancho', 'editor.height', [0.001, 1.5], { medida: 'alto' }),
      grados('angulo', 'editor.angle', [-180, 180]),
      grados('inclinar', 'editor.shear', [-60, 60]),
      si('espejoh', 'editor.flipH'),
      si('espejov', 'editor.flipV'),
    ],
  },
];

/** Lo que vale uno que no se lleva: lo mismo que en Go. */
export const DE_UNO_EN_FORMA = [
  'tapa',
  'ltapa',
  'talla1',
  'talla2',
  'estirar',
  'grueso',
  'lgrueso',
];
export const INGLETE_DE_SIEMPRE = 4;
export const deOficioDeForma = (p: string): number =>
  p === 'opacidad' || p === 'interior' || DE_UNO_EN_FORMA.includes(p)
    ? 1
    : p === 'inglete'
      ? INGLETE_DE_SIEMPRE
      : 0;

const conCabos = (p: Paso): boolean =>
  p.figura === 'espiral' || !!p.curvas?.some((c) => !c.cerrada);

/** Una línea no tiene alto, y un código es cuadrado: solo se ensanchan. */
const enSuMedida = (m: Mando): Mando[] => {
  if (m.que !== 'deslizador' || !m.medida) return [m];
  const { medida, ...suelto } = m;
  return medida === 'ancho' ? [suelto] : [];
};

/**
 * Los de UNA forma: su figura y los demás grupos, sin los que, tal como está, no harían nada. Las tintas y la
 * línea de una que va `dentro` de una compuesta son las de la compuesta.
 */
export function gruposDeForma(paso: Paso, dentro = false): GrupoDeForma[] {
  const q = paso.params ?? {};
  const vale = ({ si: todos = [] }: { si?: readonly Si[] }): boolean =>
    todos.every(({ p, vale: v, no }) => {
      const x = q[p] ?? deOficioDeForma(p);
      return v ? v.includes(x) : !no?.includes(x);
    });
  const recta = esRecta(paso);
  const suyos = ({ mandos, deSitio }: GrupoDeForma): Mando[] =>
    (deSitio && (recta || paso.figura === 'qr') ? mandos.flatMap(enSuMedida) : mandos)
      .filter(vale)
      .map((m) => (m.que === 'acciones' ? { ...m, acciones: m.acciones.filter(vale) } : m))
      .filter((m) => m.que !== 'acciones' || m.acciones.length > 0);
  return [
    { conArea: true as const, mandos: MANDOS_DE_FIGURA[(paso.figura ?? '') as Figura] },
    ...GRUPOS_DE_FORMA.filter((g) => !dentro || g.deSitio),
  ]
    .filter((g) => vale(g) && !(g.conArea && recta) && !(g.conCabos && !conCabos(paso)))
    .map((g) => ({ ...g, mandos: suyos(g) }))
    .filter((g) => g.mandos.length > 0);
}

/**
 * Los que cambian juntos si se quiere: todos salen de un mismo número `t`, y cada uno vale `por · t + mas`.
 */
export type Pareja = readonly (readonly [p: string, por: number, mas: number])[];
const igual = (...p: string[]): Pareja => p.map((x) => [x, 1, 0]);
export const PAREJAS: Partial<Record<Figura, readonly Pareja[]>> = {
  rectangulo: [igual('esquina1', 'esquina2', 'esquina3', 'esquina4')],
  bocadillo: [igual('esquina1', 'esquina2', 'esquina3', 'esquina4'), igual('colax', 'colafin')],
  trapecio: [
    [
      ['izquierda', 1, 0],
      ['derecha', -1, 1],
    ],
  ],
  estrella: [igual('redondeo', 'redondeo2'), igual('izquierda', 'derecha')],
  estrelladoble: [igual('radio', 'radio2')],
  flecha: [igual('largo1', 'largo2'), igual('hondo1', 'hondo2')],
  rosquilla: [
    [
      ['inicio', 1, 0],
      ['fin', -1, 360],
    ],
  ],
  tarta: [
    [
      ['inicio', 1, 0],
      ['fin', -1, 360],
    ],
  ],
  segmento: [igual('arriba', 'abajo')],
  luna: [
    [
      ['izquierda', 1, 0],
      ['derecha', -1, 0],
    ],
  ],
  engranaje: [igual('diente', 'base')],
};

/** De qué forma nueva es una figura: con qué vuelve un asa a su sitio. */
export const formaDe = (figura: string | undefined): FormaNueva =>
  Object.values(FORMAS as Record<string, FormaNueva>).find((f) => f.figura === figura) ??
  FORMAS.linea;
