/**
 * PARIDAD CON GO. Los vectores de referencia los imprimió el propio
 * services/syphotos/internal/domain (huella y forma canónica) el 2026-09-08. Si
 * alguno cambia, cliente y servidor están nombrando derivadas distintas y el
 * editor enseña una foto y descarga otra. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/model/testdata/recetas.json';
import esquema from '../../../../../nucleo/photos/model/testdata/esquema.json';
import {
  ENTEROS,
  MAX_EFECTOS,
  MAX_ESTADOS,
  MAX_ETIQUETA,
  MAX_NIVELES,
  MAX_NOMBRE,
  MAX_PARADAS,
  MAX_PARTES,
  OPCIONALES_EFECTO,
  RANGOS_EFECTO,
  type Limites,
} from './compuestas.js';
import { MAX_CAPTURAS, MAX_MOMENTOS, MAX_PASOS_DE_HISTORIA } from './archivo.js';
import {
  MAX_GUIAS,
  MAX_MUESTRAS,
  MAX_VISTAS,
  RANGOS_DE_AYUDAS,
  RANGOS_DE_MUESTRA,
  RANGOS_DE_VISTA,
} from './ayudas.js';
import { NUMEROS_DE_PASO } from './filtros-de-go.js';
import { MAX_FOTOS, MAX_FOTOS_DENTRO } from './otras.js';
import {
  CAMBIA_DE_PUNTA,
  CANALES_DE_TRAZO,
  DE_PINTURA,
  DE_TRAZO,
  MANDAN_EN_PUNTA,
  MAX_BYTES_PUNTA,
  MAX_DIBUJOS,
  MAX_LADO_PUNTA,
  MAX_OTRAS,
  MAX_PUNTAS,
  RANGOS_DE_PUNTA,
  RANGOS_DE_PUNTA_DENTRO,
  SI_FALTA_EN_PUNTA,
} from './pintura.js';
import { MAX_HONDO_MASCARA, MAX_SELECCIONES } from './selecciones.js';
import {
  canonica,
  huella,
  MAX_PASOS,
  MAX_PUNTOS_CURVA,
  MAX_PUNTOS_PINCEL,
  MAX_TEXTO,
  MEZCLAS,
  opcionalesDe,
  opcionalesDeMascara,
  RANGOS,
  RANGOS_MASCARA,
  recetaVacia,
  validaReceta,
  type Paso,
  type Receta,
} from './receta.js';
import { FIGURAS, MAX_ANCLA, MAX_CURVAS, MAX_NUDOS_DE_CURVA, MAX_TEXTO_QR } from './trazado.js';

const completa: Receta = {
  version: 1,
  pasos: [
    { tipo: 'recorte', params: { x: 0.1, y: 0.2, ancho: 0.5, alto: 0.25 } },
    { tipo: 'giro', params: { grados: 90 } },
    { tipo: 'espejo', eje: 'h' },
    { tipo: 'temperatura', params: { valor: -0.333333333 } },
  ],
};

test('la forma canónica es byte a byte la de Go', () => {
  expect(canonica(recetaVacia())).toBe('{"pasos":[],"version":1}');
  expect(canonica({ version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0.5 } }] })).toBe(
    '{"pasos":[{"params":{"valor":"0.500000"},"tipo":"exposicion"}],"version":1}',
  );
  expect(canonica(completa)).toBe(
    '{"pasos":[{"params":{"alto":"0.250000","ancho":"0.500000","x":"0.100000","y":"0.200000"},"tipo":"recorte"},{"params":{"grados":"90.000000"},"tipo":"giro"},{"eje":"h","tipo":"espejo"},{"params":{"valor":"-0.333333"},"tipo":"temperatura"}],"version":1}',
  );
});

test('la huella es la que calcula Go', async () => {
  expect(await huella(recetaVacia())).toBe('ec5adbfaaa1f');
  expect(
    await huella({ version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0.5 } }] }),
  ).toBe('53600d98c18e');
  expect(await huella(completa)).toBe('1119c7c11660');
});

// El ruido del último bit de un deslizador no puede ser una derivada nueva.
test('el ruido de los flotantes no cambia la huella; un ajuste real sí', async () => {
  const a = await huella({ version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0.5 } }] });
  const b = await huella({
    version: 1,
    // Un valor que el doble no distingue de 0,5: sumar un cuarto de épsilon
    // se redondea a 0,5 exacto (la separación entre dobles ahí es ≈1,1e-16).
    pasos: [{ tipo: 'exposicion', params: { valor: 0.5 + Number.EPSILON / 4 } }],
  });
  const c = await huella({ version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0.51 } }] });
  expect(a).toBe(b);
  expect(a).not.toBe(c);
});

test('el orden de los pasos cuenta', async () => {
  const giro = { tipo: 'giro', params: { grados: 90 } } as const;
  const recorte = { tipo: 'recorte', params: { x: 0, y: 0, ancho: 0.5, alto: 0.5 } } as const;
  expect(await huella({ version: 1, pasos: [giro, recorte] })).not.toBe(
    await huella({ version: 1, pasos: [recorte, giro] }),
  );
});

test('rechaza lo que Go rechaza', () => {
  const malas: Receta[] = [
    { version: 1, pasos: [{ tipo: 'psicodelia' as never }] },
    { version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 42 } }] },
    { version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0, gamma: 1 } }] },
    { version: 1, pasos: [{ tipo: 'exposicion' }] },
    { version: 1, pasos: [{ tipo: 'espejo' }] },
    { version: 1, pasos: [{ tipo: 'recorte', params: { x: 0.8, y: 0, ancho: 0.5, alto: 0.5 } }] },
    { version: 1, pasos: [{ tipo: 'recorte', params: { x: 0, y: 0, ancho: 0, alto: 0.5 } }] },
    { version: 1, pasos: [{ tipo: 'contraste', params: { valor: Number.NaN } }] },
    { version: 1, pasos: [{ tipo: 'contraste', params: { valor: Number.POSITIVE_INFINITY } }] },
    { version: 2, pasos: [] },
    { version: 0, pasos: [] },
  ];
  for (const r of malas) expect(validaReceta(r)).not.toBeNull();
  expect(validaReceta(completa)).toBeNull();
  expect(validaReceta(recetaVacia())).toBeNull();
});

// Las mismas recetas que lee `apps/nucleo/photos/model/receta_test.go`: una que aquí valiera
// y allí no sería una edición que no se puede guardar.
test('acepta y rechaza lo mismo que Go, con las mismas huellas', async () => {
  for (const pasos of casos.validas) {
    expect(validaReceta({ version: 1, pasos: pasos as Paso[] })).toBeNull();
  }
  expect(
    await Promise.all(casos.validas.map((x) => huella({ version: 1, pasos: x as Paso[] }))),
  ).toEqual([
    '53600d98c18e',
    '4ee843aa6349',
    'f8ff76bef696',
    'a8b3f43010fc',
    '1333b1b7c509',
    'b87994efbdaf',
    'de1c1bd56dd0',
    '738ed28fc55c',
    '47925a9ecf23',
    'a918831b25b3',
    'aa2cbbf777b8',
    '2390b6513683',
    '7290db935c2b',
    '35dfda24c734',
    'b03eae39abc8',
    'ef54b296ee4b',
    'db5aaf3e44e5',
    '6d4ccfd8a8dd',
    'ebf888dcca3d',
    'a82cc514a983',
    '2ef65c7c5f6a',
    '165c887706d3',
    'bf9125b88829',
    '4f85ba05f919',
    '5ed6fc69923f',
    '6b03135e308f',
    '53aa53a2d090',
    '65a1343842cb',
    '487ba507ea8e',
    '2bfad13ec53c',
    '996e180ccea1',
    '40a5bbf6e4b7',
    '2d93231fa4b0',
    '55480116a53a',
    '5003efe9ca11',
    '903629e230cb',
    '256efeeae363',
    'dbabbfe6dab6',
    '6f21de9dfdca',
    '541b7a541d80',
    '617128d4a597',
    '8f7b719bcb02',
    '8a6b673d3ac8',
    'c393cdad1a10',
    '875db214e541',
    'cb0724f93a7b',
    'b6df6c13c0f5',
    '059dbac5aeba',
    '4b1d7612d64d',
    '336b8d4e6b96',
    '908179c7a210',
    '6d518b54aac1',
    'a9a35aa5d5fc',
    '38c29eb1c762',
    '6eedcc6692d5',
    'f8e66fc3d970',
    '993dfefef62e',
    '394b8be1f8bb',
    'cda2ae7fbd49',
    '5f1453b88b01',
    'd291fac294d1',
    '743b63241aaa',
    '9ea0ff4e6561',
    '65d9df649f9e',
  ]);
  for (const pasos of casos.invalidas) {
    expect({ pasos, mal: validaReceta({ version: 1, pasos: pasos as Paso[] }) !== null }).toEqual({
      pasos,
      mal: true,
    });
  }
});

test('los documentos con capas, igual', async () => {
  const huellas: string[] = [];
  for (const { vale, receta } of casos.documentos) {
    expect({ receta, vale: validaReceta(receta as Receta) === null }).toEqual({ receta, vale });
    if (vale) huellas.push(await huella(receta as Receta));
  }
  expect(huellas).toEqual([
    'fcc0446adfa0',
    '8bc2480b7681',
    'be15d5b03e06',
    'f829e705a497',
    'e51daa92d8be',
    'fa8f14634e86',
    '75ee33184991',
    '51de28e25ddb',
    'ec5adbfaaa1f',
    'ec5adbfaaa1f',
    'ec5adbfaaa1f',
  ]);
});

// `esquema.json` lo escribe Go (`receta_test.go`). Aquí los rangos van a mano porque su orden
// es el de los mandos.
test('los rangos, los modos y los topes son los de Go', () => {
  const tabla = <T extends string>(
    de: Record<T, Limites>,
    opcionales: (tipo: T) => Limites,
  ): Record<string, unknown> =>
    Object.fromEntries(
      Object.entries(de).map(([tipo, params]) => [
        tipo,
        { params, opcionales: opcionales(tipo as T) },
      ]),
    );
  const pintura = {
    punta: RANGOS_DE_PUNTA,
    dentro: RANGOS_DE_PUNTA_DENTRO,
    sifalta: SI_FALTA_EN_PUNTA,
    trazo: DE_TRAZO,
    pincelada: DE_PINTURA,
    cambia: CAMBIA_DE_PUNTA,
    mandan: MANDAN_EN_PUNTA,
    canales: CANALES_DE_TRAZO,
  };
  expect({
    pasos: tabla(RANGOS, (tipo) => opcionalesDe({ tipo })),
    mascaras: tabla(RANGOS_MASCARA, opcionalesDeMascara),
    efectos: tabla(RANGOS_EFECTO, (tipo) => OPCIONALES_EFECTO[tipo]),
    mezclas: [...MEZCLAS],
    enteros: ENTEROS.toSorted(),
    puntos: NUMEROS_DE_PASO as Record<string, unknown>,
    topes: {
      pasos: MAX_PASOS,
      puntos: MAX_PUNTOS_PINCEL,
      texto: MAX_TEXTO,
      curva: MAX_PUNTOS_CURVA,
      nombre: MAX_NOMBRE,
      etiqueta: MAX_ETIQUETA,
      niveles: MAX_NIVELES,
      efectos: MAX_EFECTOS,
      partes: MAX_PARTES,
      paradas: MAX_PARADAS,
      estados: MAX_ESTADOS,
      fotos: MAX_FOTOS,
      fotosdentro: MAX_FOTOS_DENTRO,
      selecciones: MAX_SELECCIONES,
      mascarasdentro: MAX_HONDO_MASCARA,
      puntas: MAX_PUNTAS,
      dibujos: MAX_DIBUJOS,
      otras: MAX_OTRAS,
      ladopunta: MAX_LADO_PUNTA,
      bytespunta: MAX_BYTES_PUNTA,
      curvas: MAX_CURVAS,
      nudos: MAX_NUDOS_DE_CURVA,
      ancla: MAX_ANCLA,
      textoqr: MAX_TEXTO_QR,
      guias: MAX_GUIAS,
      vistas: MAX_VISTAS,
      muestras: MAX_MUESTRAS,
      capturas: MAX_CAPTURAS,
      momentos: MAX_MOMENTOS,
      pasosdehistoria: MAX_PASOS_DE_HISTORIA,
    },
    pintura,
    ayudas: RANGOS_DE_AYUDAS,
    vista: RANGOS_DE_VISTA,
    figuras: FIGURAS as Record<string, unknown>,
    muestra: RANGOS_DE_MUESTRA,
  }).toEqual({
    ...esquema,
    mezclas: esquema.mezclas as unknown as (typeof MEZCLAS)[number][],
    enteros: esquema.enteros.toSorted(),
    pintura: esquema.pintura as unknown as typeof pintura,
    ayudas: esquema.ayudas as unknown as Limites,
    vista: esquema.vista as unknown as typeof RANGOS_DE_VISTA,
    muestra: esquema.muestra as unknown as typeof RANGOS_DE_MUESTRA,
  });
});

test('el tope de puntos del pincel es de la receta entera', () => {
  const pintado = (n: number): Paso => ({
    tipo: 'invertir',
    mascara: { tipo: 'pincel', trazos: [{ radio: 0.1, dureza: 0, puntos: Array(2 * n).fill(0) }] },
  });
  const mitad = pintado(MAX_PUNTOS_PINCEL / 2);
  expect(validaReceta({ version: 1, pasos: [mitad, mitad] })).toBeNull();
  expect(validaReceta({ version: 1, pasos: [mitad, mitad, pintado(1)] })).not.toBeNull();
});
