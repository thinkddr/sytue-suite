/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué calcula la web para cada caso de `diapos-funciones.json`, por secciones. Lo recorre
 * slides-funciones.test.ts; `apps/fyne/diapos/funciones_test.go` calcula lo mismo en Go. Lo
 * que no está (`undefined`) se dice `null`, que es como lo escribe Go.
 */
import type { Slide, SlideBox, SlideChart, SlidesModel, SlideAnim } from '../../src/editor/types';
import type { ImageCrop } from '../../src/editor/images';
import type { MatchOptions } from '../../src/editor/canvas/exec';
import {
  avanceDe,
  copiarFormato,
  duracionDe,
  encuadre,
  enlaceEscrito,
  enlaceWeb,
  fondoImagen,
  grosorDe,
  grosorDeSerie,
  igualarTamano,
  margenDe,
  margenDeTrazo,
  opacidadDe,
  pegarFormato,
  rayasDe,
  recortarCaja,
  recorteDe,
  retardoDe,
  transicionMsDe,
  verticalDe,
  voltearCajas,
} from '../../src/editor/slides/estilo';
import { slidePlan } from '../../src/editor/slides/anim';
import {
  aplicarEnsayo,
  caminoDeTrazo,
  pasarEnsayo,
  pasoAutomatico,
  tiemposPorDiapo,
  type Ensayo,
  type TrazoLapiz,
} from '../../src/editor/slides/presentar';
import {
  anotarPaso,
  diapositivaDelCambio,
  historialVacio,
  moverPaso,
} from '../../src/editor/slides/deshacer';
import { buscarEnDiapos, reemplazarEnDiapos } from '../../src/editor/slides/buscar';
import { escenaDeGrafico } from '../../src/editor/slides/grafico';

const nulo = <T>(v: T | undefined): T | null => v ?? null;

/* eslint-disable @typescript-eslint/no-explicit-any -- la entrada es la del JSON */
const SECCIONES: Record<string, (en: any) => unknown> = {
  trazo: (e: { forma?: string; strokeWidth?: number; dash?: string }) => {
    const grosor = grosorDe(e.strokeWidth, grosorDeSerie(e.forma));
    return { grosor, rayas: nulo(rayasDe(e.dash, grosor)), margen: margenDeTrazo(grosor) };
  },
  texto: (e: SlideBox) => ({ pad: nulo(margenDe(e)), valign: nulo(verticalDe(e.valign)) }),
  opacidad: (e: SlideBox) => opacidadDe(e),
  enlace: (e: string) => ({ web: nulo(enlaceWeb(e)), escrito: nulo(enlaceEscrito(e)) }),
  fondo: (e: string) => fondoImagen({ bgImage: e }) !== undefined,
  recorte: (e: {
    nat: { w: number; h: number };
    caja: { w: number; h: number };
    crop?: ImageCrop;
  }) => encuadre(e.nat, e.caja, recorteDe(e)),
  recortar: (e: { box: SlideBox; nat: { w: number; h: number }; crop: ImageCrop; sh: number }) =>
    recortarCaja(e.box, e.nat, e.crop, 960, e.sh),
  voltear: (e: { boxes: SlideBox[]; ids: string[]; eje: 'h' | 'v' }) =>
    voltearCajas(e.boxes, e.ids, e.eje),
  igualar: (e: { boxes: SlideBox[]; ids: string[]; ref: string; que: 'w' | 'h' | 'wh' }) =>
    igualarTamano(e.boxes, e.ids, e.ref, e.que),
  formato: (e: { de: SlideBox; a: SlideBox }) => pegarFormato(e.a, copiarFormato(e.de)),
  tiempos: (e: SlideAnim & Slide) => ({
    dur: nulo(duracionDe(e)),
    delay: retardoDe(e),
    transitionMs: nulo(transicionMsDe(e)),
    advance: nulo(avanceDe(e)),
  }),
  plan: (e: SlideBox[]) =>
    slidePlan({ id: 's', boxes: e }).map((p) => ({
      boxId: p.boxId,
      index: p.index,
      step: p.step,
      delayMs: p.delayMs,
    })),
  automatico: (e: { slides: Slide[]; slide: number; step: number; avance: number }) =>
    pasoAutomatico(e.slides, e.slide, e.step, e.avance),
  ensayo: (e: { slides: Slide[]; pasos: { id: string; ahora: number }[] }) => {
    const [uno, ...resto] = e.pasos;
    let en: Ensayo = { id: uno!.id, desde: uno!.ahora, ms: {} };
    for (const p of resto) en = pasarEnsayo(en, p.id, p.ahora);
    return { ms: en.ms, slides: aplicarEnsayo(e.slides, tiemposPorDiapo(en.ms)) };
  },
  lapiz: (e: TrazoLapiz) => caminoDeTrazo(e),
  deshacer: (e: { antes: SlidesModel; despues: SlidesModel; actual: SlidesModel }) => {
    const h = anotarPaso(historialVacio(), { antes: e.antes, despues: e.despues, hora: 0 });
    const atras = moverPaso(h, e.actual, false)!;
    return {
      deshecho: atras.modelo,
      activa: diapositivaDelCambio(e.actual, atras.modelo, 0),
      rehecho: moverPaso(atras.historial, atras.modelo, true)?.modelo ?? null,
    };
  },
  buscar: (e: { slides: Slide[]; consulta: string; opts?: MatchOptions; por: string }) => {
    const hallazgos = buscarEnDiapos(e.slides, e.consulta, e.opts);
    return { hallazgos, slides: reemplazarEnDiapos(e.slides, hallazgos, e.por) };
  },
  grafico: (e: { chart: SlideChart; w: number; h: number }) => escenaDeGrafico(e.chart, e.w, e.h),
};

export const calcular = (seccion: string, en: unknown): unknown => SECCIONES[seccion]!(en);
export const secciones = Object.keys(SECCIONES);
