/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El catálogo de capas es uno: el de aquí. La app nativa lleva una copia generada, y esto
 * comprueba que es la última. Para rehacerla: `ACTUALIZAR_CATALOGO=1 bun test catalogo`.
 */
import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { expect, test } from 'bun:test';
import {
  capaDePincel,
  capaNueva,
  CAPAS_NUEVAS,
  conOtraLuz,
  DE_UNO,
  deOficio,
  deOficioDeEfecto,
  EFECTOS_DE_ELEMENTO,
  efectoNuevo,
  ETIQUETAS,
  INTERIOR,
  MANDO_DE_MALLA,
  mandosDe,
  mandosDeAfinar,
  mandosDeEfecto,
  mandosDeMascara,
  MEZCLAS_EN_ORDEN,
  MODELOS_DE_MUESTRA,
  MODOS_DE_LICUAR,
  OPERACION,
  PINCELES,
  ROTULO,
  ROTULO_COMPARTIDO,
  ROTULO_EFECTO,
  ROTULO_MASCARA,
  ROTULO_MEZCLA,
  rotuloDe,
  SOMBRA_NUEVA,
  TONOS_DE_PINCEL,
  type Mando,
} from './catalogo.js';
import {
  AYUDAS_A_LA_VISTA,
  CANDIDATAS,
  CLASES_DE_REJILLA,
  IMAN,
  IMANES_HECHOS,
  OPCIONES_DE_CANDIDATAS,
  OPCIONES_DE_IMAN,
  OPCIONES_DE_PIXEL,
  PLANOS_DE_REJILLA,
  REJILLAS_HECHAS,
  TINTAS,
  VELOS,
} from './catalogo-ayudas.js';
import {
  DE_UNO_EN_FORMA,
  deOficioDeForma,
  ESTILO_DE_FORMA,
  FORMAS as FORMAS_NUEVAS,
  GRUPOS_DE_FORMA,
  MANDOS_DE_FIGURA,
  PAREJAS,
  TIPOS_DE_QR,
} from './catalogo-formas.js';
import { CAMBIOS, PARTES } from './catalogo-historial.js';
import {
  ACCIONES_DE_NUDOS,
  CLASES_DE_NUDO,
  IMANES_DE_NUDOS,
  JUNTAS,
  MODOS_DE_PLUMA,
  SITIOS_DE_ALINEAR,
} from './catalogo-nudos.js';
import { USOS_DE_PINTAR } from './catalogo-pintar.js';
import { PINCELES_DE_SERIE } from './catalogo-pinceles.js';
import {
  BORDE_MOJADO,
  CUAL_FORMA,
  DINAMICA,
  FORMAS,
  MANDOS_DE_PUNTA,
  PAPELES,
  ROTULO_CON,
  ROTULO_MANDA,
} from './catalogo-punta.js';
import { CORRECTORES, mandosDeCopiar, PARCHES } from './catalogo-retoque.js';
import {
  BROCHAS,
  DE_UNA_VEZ,
  LAZOS,
  MANDOS_DE_SITIO,
  MARCOS,
  ROTULO_MODO,
  VISTAS_DE_SELECCION,
} from './catalogo-seleccion.js';
import { CANALES, VISORES } from './catalogo-visores.js';
import { DE_LENTE } from './ajustes.js';
import { OPCIONALES_EFECTO, RANGOS_EFECTO, type Efecto, type TipoEfecto } from './compuestas.js';
import { LETRAS } from './encima.js';
import { RANGOS_DE_LIENZO } from './lienzo.js';
import { MEDIDAS_REALES } from './medidas.js';
import { DE_ENTRADA } from './pintando.js';
import {
  CAMBIA_DE_PUNTA,
  MANDAN_EN_PUNTA,
  RANGOS_DE_PUNTA,
  RANGOS_DE_PUNTA_DENTRO,
  validaPunta,
} from './pintura.js';
import { MEZCLAS, RANGOS, validaReceta, type Paso, type TipoPaso } from './receta.js';
import { COMPARTIDO } from './sueltas.js';
import { MODELOS } from './valores.js';
import { VER } from '../lib/ayudas.js';
import { deTrazado, type Figura, limiteDeTrazado } from './trazado.js';

const NATIVO = fileURLToPath(
  new URL('../../../../../fyne/apps/photos/catalogo.json', import.meta.url),
);

/** Los de un color llevan tres parámetros, y en Go un campo no puede ser uno o tres. */
const enJson = (m: Mando): unknown =>
  m.que === 'color'
    ? { ...m, p: undefined, tres: m.p }
    : m.que === 'fichas'
      ? { ...m, mandos: m.mandos.map(enJson) }
      : m.que === 'acciones'
        ? { ...m, acciones: m.acciones.map((a) => ({ ...a, pone: cadaUno(a.pone, deUn) })) }
        : m;
const deUn = ([de, por, mas]: readonly [string, number, number]) => ({ de, por, mas });
const cadaUno = <V, S>(de: Readonly<Record<string, V>>, como: (v: V) => S) =>
  Object.fromEntries(Object.entries(de).map(([k, v]) => [k, como(v)]));
const deTodos = <V>(tipos: readonly TipoPaso[], f: (t: TipoPaso) => V) =>
  Object.fromEntries(tipos.map((t) => [t, f(t)]));

/**
 * Los mandos de un efecto dependen de lo que lleve puesto: los de un contorno, de con qué se
 * rellena; los de un relieve, de cuántas luces tiene. Aquí van todas las formas, en ese orden.
 */
function formasDe(tipo: TipoEfecto): Efecto[] {
  const e = efectoNuevo(tipo);
  if (tipo === 'contorno') {
    return [0, 1, 2].map((relleno) => ({ ...e, params: { ...e.params, relleno } }));
  }
  return tipo === 'tresd' ? [e, conOtraLuz(e)!, conOtraLuz(conOtraLuz(e)!)!] : [e];
}

const porId = (de: Record<string, string>) =>
  Object.entries(de).map(([id, rotulo]) => ({ id, rotulo }));

test('la app nativa lleva el mismo catálogo de capas', () => {
  const tipos = Object.keys(RANGOS) as TipoPaso[];
  const sueltos = CAPAS_NUEVAS.flatMap((g) => g.tipos);
  const catalogo = {
    capas: CAPAS_NUEVAS,
    historial: { cambios: CAMBIOS, partes: PARTES },
    seleccion: {
      modos: porId(ROTULO_MODO),
      marcos: porId(MARCOS),
      lazos: porId(LAZOS),
      brochas: porId(BROCHAS),
      vistas: porId(VISTAS_DE_SELECCION),
      deunavez: DE_UNA_VEZ,
      modelos: MODELOS_DE_MUESTRA,
      sitio: MANDOS_DE_SITIO,
    },
    rotulos: ROTULO,
    nuevas: deTodos(sueltos, (t) => capaNueva(t)),
    mandos: Object.fromEntries(
      tipos
        // El tamaño y el lienzo tienen su diálogo.
        .filter((t) => !(t in RANGOS_DE_LIENZO))
        .map((t) => [t, mandosDe(t).map(enJson)])
        .filter(([, m]) => m!.length > 0),
    ),
    efectos: EFECTOS_DE_ELEMENTO.map((e) => ({ ...e, mandos: e.mandos.map(enJson) })),
    sombra: SOMBRA_NUEVA,
    mezclas: (['normal', ...MEZCLAS_EN_ORDEN] as const).map((m) => ({
      id: m,
      rotulo: ROTULO_MEZCLA[m],
    })),
    efectosdecapa: (Object.keys(RANGOS_EFECTO) as TipoEfecto[]).map((id) => ({
      id,
      rotulo: ROTULO_EFECTO[id],
      nuevo: efectoNuevo(id),
      formas: formasDe(id).map((e) => mandosDeEfecto(id, e.params ?? {}).map(enJson)),
    })),
    // Lo que pone cada luz de más en un relieve.
    luces: formasDe('tresd')
      .slice(1)
      .map((e, i) =>
        Object.fromEntries(Object.entries(e.params!).filter(([p]) => p.endsWith(String(i + 1)))),
      ),
    interior: INTERIOR,
    afinar: mandosDeAfinar({ tipo: 'luces', params: { contorno: 1 } }),
    operaciones: Object.entries(OPERACION).map(([id, x]) => ({ id, ...x })),
    etiquetas: ETIQUETAS,
    compartido: COMPARTIDO.map((id) => ({ id, rotulo: ROTULO_COMPARTIDO[id] })),
    // Lo que vale un parámetro que no se lleva, si no es cero.
    deoficio: Object.fromEntries(DE_UNO.map((p) => [p, deOficio(p)])),
    deoficiodeefecto: Object.fromEntries(
      [...Object.values(RANGOS_EFECTO), ...Object.values(OPCIONALES_EFECTO)]
        .flatMap((x) => Object.keys(x))
        .map((p) => [p, deOficioDeEfecto(p)] as const)
        .filter(([, v]) => v !== 0),
    ),
    mascaras: Object.entries(ROTULO_MASCARA).map(([id, rotulo]) => ({
      id,
      rotulo,
      ...(id === 'ninguna' ? {} : { mandos: mandosDeMascara(id as 'pincel').map(enJson) }),
    })),
    pinceles: PINCELES.map((p) => ({
      id: p.id,
      rotulo: p.rotulo,
      paso: capaDePincel(p.id),
    })),
    pintar: {
      usos: Object.fromEntries(
        Object.entries(USOS_DE_PINTAR).map(([h, usos]) => [
          h,
          usos.map((u) => ({
            ...u,
            grupos: u.grupos.map((g) => ({ ...g, mandos: g.mandos.map(enJson) })),
          })),
        ]),
      ),
      clases: PINCELES_DE_SERIE,
      punta: {
        ...Object.fromEntries(
          Object.entries(MANDOS_DE_PUNTA).map(([g, mandos]) => [g, mandos.map(enJson)]),
        ),
        dinamica: DINAMICA,
        cualforma: CUAL_FORMA,
        mandan: MANDAN_EN_PUNTA.map((id) => ({ id, rotulo: ROTULO_MANDA[id] })),
        series: porId(FORMAS),
        papeles: porId(PAPELES),
        con: porId(ROTULO_CON),
        bordemojado: BORDE_MOJADO,
      },
    },
    licuar: MODOS_DE_LICUAR,
    malla: MANDO_DE_MALLA,
    retoque: {
      correctores: Object.entries(CORRECTORES).map(([id, x]) => ({ id, ...x })),
      parches: porId(PARCHES),
      clonar: mandosDeCopiar('clonar'),
      corregir: mandosDeCopiar('corregir'),
      tonos: TONOS_DE_PINCEL,
    },
    lente: DE_LENTE.map((p) => ({ id: p, rotulo: rotuloDe(p) })),
    ayudas: {
      vista: porId(AYUDAS_A_LA_VISTA),
      ver: VER,
      tintas: { ...TINTAS },
      velos: VELOS,
      clases: CLASES_DE_REJILLA,
      planos: PLANOS_DE_REJILLA,
      hechas: REJILLAS_HECHAS,
      iman: IMAN,
      opciones: OPCIONES_DE_IMAN,
      pixel: OPCIONES_DE_PIXEL,
      opcionescandidatas: OPCIONES_DE_CANDIDATAS,
      candidatas: porId(CANDIDATAS),
      imanes: IMANES_HECHOS,
      medidas: MEDIDAS_REALES.map((x) => x.id),
    },
    visores: {
      cuales: porId(VISORES),
      canales: Object.entries(CANALES).map(([id, [rotulo, son]]) => ({ id, rotulo, son })),
      modelos: MODELOS,
    },
    letras: LETRAS.map((l) => l.nombre),
    formas: {
      cuales: Object.entries(FORMAS_NUEVAS).map(([id, f]) => ({ id, ...f })),
      figuras: cadaUno(MANDOS_DE_FIGURA, (mandos) => mandos.map(enJson)),
      grupos: GRUPOS_DE_FORMA.map((g) => ({ ...g, mandos: g.mandos.map(enJson) })),
      parejas: cadaUno(PAREJAS, (todas) => todas.map((x) => x.map(deUn))),
      estilo: ESTILO_DE_FORMA,
      deoficio: Object.fromEntries(
        [...DE_UNO_EN_FORMA, 'inglete'].map((p) => [p, deOficioDeForma(p)]),
      ),
      qr: TIPOS_DE_QR,
    },
    nudos: {
      modos: MODOS_DE_PLUMA,
      clases: CLASES_DE_NUDO,
      acciones: ACCIONES_DE_NUDOS,
      sitios: SITIOS_DE_ALINEAR,
      imanes: IMANES_DE_NUDOS,
      juntas: JUNTAS,
    },
  };
  const hecho = `${JSON.stringify(catalogo, null, 1)}\n`;
  if (process.env.ACTUALIZAR_CATALOGO) writeFileSync(NATIVO, hecho);
  expect(JSON.parse(readFileSync(NATIVO, 'utf8'))).toEqual(JSON.parse(hecho));
});

test('lo que se elige al pintar cabe en la receta', () => {
  const vistas = new Set<string>();
  for (const [h, usos] of Object.entries(USOS_DE_PINTAR)) {
    expect(usos.length).toBe({ pintar: 4, borrar: 4, bote: 1, pincel: 1 }[h]!);
    for (const { grupos } of usos) {
      for (const m of grupos.flatMap((g) => g.mandos)) {
        const p = (m as { p: string }).p;
        vistas.add(p);
        expect([p, DE_ENTRADA[p]]).toEqual([p, expect.any(Number)]);
        if (m.que === 'lista') expect(m.opciones[DE_ENTRADA[p]! - m.desde]).toBeDefined();
      }
    }
  }
  // Lo que no se toca con un mando: el modo tiene su lista, y el centro se arrastra en la foto.
  expect(Object.keys(DE_ENTRADA).filter((p) => !vistas.has(p))).toEqual(['modo', 'sx', 'sy']);

  const todos = PINCELES_DE_SERIE.flatMap((c) => c.pinceles);
  expect(new Set(todos.map((p) => p.id)).size).toBe(todos.length);
  for (const { id, radio, dureza, punta } of todos) {
    const trazo = { radio, dureza, puntos: [0.5, 0.5], punta: 1 };
    const paso: Paso = { tipo: 'pintura', trazos: [trazo], puntas: [punta] };
    expect([id, validaReceta({ version: 1, pasos: [paso] })]).toEqual([id, null]);
  }
});

test('los mandos de un pincel llegan a todo lo que lleva una punta, y no se pasan', () => {
  const { dentro, ...demas } = MANDOS_DE_PUNTA;
  const de = (m: object) => (m as { p: string }).p;
  const nombres = Object.values(demas).flat().map(de);
  // Lo de píxeles es de la herramienta, y no del pincel.
  expect([...nombres, 'pixel'].toSorted()).toEqual(Object.keys(RANGOS_DE_PUNTA).toSorted());
  expect([...nombres, ...dentro.map(de), 'pixel'].toSorted()).toEqual(
    Object.keys(RANGOS_DE_PUNTA_DENTRO).toSorted(),
  );
  for (const m of Object.values(MANDOS_DE_PUNTA).flat() as Mando[]) {
    const extremos =
      m.que === 'deslizador'
        ? m.limites!
        : m.que === 'lista'
          ? [m.desde, m.desde + m.opciones.length - 1]
          : [0, 1];
    for (const v of extremos) {
      const punta = { otras: [{ params: { [de(m)]: v } }] };
      expect([de(m), validaPunta(punta, MEZCLAS)]).toEqual([de(m), null]);
    }
  }
  expect([...DINAMICA, CUAL_FORMA].map((x) => x.que).toSorted()).toEqual(
    CAMBIA_DE_PUNTA.toSorted(),
  );
  for (const punta of [
    {
      dibujos: Object.keys(FORMAS)
        .slice(0, 12)
        .map((serie) => ({ serie })),
    },
    {
      dibujos: Object.keys(FORMAS)
        .slice(12)
        .map((serie) => ({ serie })),
    },
    ...Object.keys(PAPELES).map((serie) => ({ textura: { serie } })),
    { mojado: BORDE_MOJADO },
  ]) {
    expect(validaPunta(punta, MEZCLAS)).toBeNull();
  }
});

test('cada parámetro de una forma tiene su mando, y ninguno se pasa de lo que admite', () => {
  const parametros = (mandos: readonly Mando[]): string[] =>
    mandos.flatMap((m) => ('p' in m ? m.p : []));
  const comunes = GRUPOS_DE_FORMA.flatMap((g) => g.mandos);
  // Los colores y las puntas de un degradado van en su mando y encima de la foto; la opacidad, en la capa.
  const enOtroSitio = /^l?([rgb]|[xy][01])$|^(opacidad|interior|estirar|op)$/;
  for (const figura of Object.keys(MANDOS_DE_FIGURA) as Figura[]) {
    const mandos = [...MANDOS_DE_FIGURA[figura], ...comunes];
    const suyos = parametros(mandos);
    const faltan = Object.keys(deTrazado(figura)).filter(
      (p) => !suyos.includes(p) && !enOtroSitio.test(p),
    );
    expect([figura, faltan]).toEqual([figura, []]);
    for (const m of mandos) {
      if (m.que !== 'deslizador' || m.medida) continue;
      const [desde, hasta] = limiteDeTrazado(figura, m.p);
      const [d, h] = m.limites ?? [desde, hasta];
      expect([figura, m.p, d >= desde && h <= hasta]).toEqual([figura, m.p, true]);
    }
  }
});

test('la lista de fusión las lleva todas, y una sola vez', () => {
  expect(MEZCLAS_EN_ORDEN.toSorted()).toEqual(MEZCLAS.toSorted());
});
