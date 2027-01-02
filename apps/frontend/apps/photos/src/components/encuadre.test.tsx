/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar el marco de una foto: su tamaño, su lienzo, el recorte que se sale de ella y enderezarla
 * con una línea. Lo que hace el núcleo con cada orden lo prueba `apps/nucleo/photos/encuadrar`.
 */
import { expect, test } from 'bun:test';
import type { JSX } from 'preact';
import { useLayoutEffect, useMemo, useRef } from 'preact/hooks';
import { ToastProvider } from '@sytue/ui';
import { conGrados } from '../editor/ajustes.js';
import { medidasDelMarco } from '../editor/cambioDeMarco.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Cobertura } from '../editor/nucleo.js';
import type { Mascara, Paso, Receta } from '../editor/receta.js';
import {
  arrastrar,
  enPantalla,
  escribir,
  hayMando,
  lienzoDePrueba,
  mando,
  pantallaDePrueba,
  pulsar,
  t,
  tecla,
} from './enPruebas.js';
import { VISORES_DE_ENTRADA } from './Histograma.js';
import { SobreElLienzo, useNivel, useRecorte } from './MarcoDelRecorte.js';
import {
  BotonDeRecorte,
  MandosDeHistorial,
  OpcionesDeRecorte,
  PanelDeAjustes,
  useAtajosDeEdicion,
} from './PanelDeAjustes.js';
import { useHistorial, type HistorialVivo } from './useHistorial.js';
import { useMarco } from './useMarco.js';

const { montar } = pantallaDePrueba();
const motor = motorDePrueba();
lienzoDePrueba();

/** La foto de verdad; en pantalla se edita una copia diez veces menor. */
const REAL = [4000, 2000] as const;
const COPIA = [400, 200] as const;

let h: HistorialVivo;
let avisos: string[] = [];
let cobertura: Cobertura | null = null;

function Banco(): JSX.Element {
  const vivo = useHistorial();
  useLayoutEffect(() => {
    h = vivo;
  });
  const { receta } = vivo;
  const caja = useRef<HTMLDivElement>(null);
  const [ancho, alto] = medidasDelMarco(COPIA, receta);
  const fuente = useMemo(() => {
    const foto = document.createElement('canvas');
    [foto.width, foto.height] = [ancho, alto];
    return Object.assign(foto, { origen: COPIA, real: REAL });
  }, [ancho, alto]);
  const alAvisar = (x: string) => void avisos.push(x);
  const marco = useMarco({ t, h: vivo, fuente, alAvisar });
  const recorte = useRecorte(caja, fuente, marco);
  const nivel = useNivel(caja, receta, marco.mide, (g) => vivo.cambiar((r) => conGrados(r, g)));
  useAtajosDeEdicion(vivo, recorte, { guardar: () => undefined, girar: marco.girar });
  const { recortando, gestos } = recorte;
  return (
    <>
      <div
        ref={(el) => {
          caja.current = el;
          if (el) el.getBoundingClientRect = () => new DOMRect(0, 0, 400, 200);
        }}
        data-lienzo=""
        {...(recortando ? gestos : nivel.gestos)}
      >
        <SobreElLienzo {...{ t, recorte, nivel }} cuadricula={false} />
      </div>
      <MandosDeHistorial t={t} h={vivo} abierto={false} alAbrir={() => undefined} />
      <BotonDeRecorte t={t} recorte={recorte} />
      <OpcionesDeRecorte {...{ t, recorte, cobertura }} locale="es" />
      <PanelDeAjustes
        {...{ t, marco, nivel, fuente }}
        locale="es"
        persona="u1"
        h={vivo}
        vista={receta}
        visores={{
          estado: VISORES_DE_ENTRADA,
          alCambiar: () => undefined,
          capa: null,
          cobertura: null,
        }}
        alSeleccionar={() => undefined}
        alEnderezar={() => undefined}
      />
    </>
  );
}

const banco = () => {
  avisos = [];
  cobertura = null;
  return montar(
    <ToastProvider>
      <Banco />
    </ToastProvider>,
  );
};
const dialogo = () => document.querySelector<HTMLElement>('[role="dialog"]')!;
const campo = (rotulo: string, dentro: ParentNode = document) => {
  const suyo = [...dentro.querySelectorAll('label')].find((x) => x.textContent === rotulo);
  return document.getElementById(suyo!.htmlFor) as HTMLInputElement;
};
const elegir = async (rotulo: string, valor: string, dentro: ParentNode = document) => {
  const s = campo(rotulo, dentro);
  s.value = valor;
  s.dispatchEvent(new Event('change', { bubbles: true }));
  await tecla('Shift');
};
const apagado = (rotulo: string) => mando(rotulo).hasAttribute('disabled');
/** Las órdenes que ha recibido el núcleo, sin lo que las acompaña. */
const ordenes = () =>
  motor.pedidos
    .filter((p) => p.operation === 'photos.marco')
    .map((p) => JSON.parse(new TextDecoder().decode(p.orden as Uint8Array)) as unknown);
const contesta = (receta: Receta, seleccion?: Mascara) => {
  motor.contesta['photos.marco'] = JSON.stringify({ receta, seleccion });
};
const CON_TAMANYO: Receta = {
  version: 1,
  pasos: [{ tipo: 'tamanyo', params: { ancho: 0.5, alto: 0.5, modo: 3 } }],
};
const marco = () =>
  document.querySelector<HTMLElement>(`[role="group"][aria-label="${t('editor.cropFrame')}"]`)!;
const caja = () => {
  const { left, top, width, height } = marco().style;
  return [left, top, width, height].map((v) => Math.round(Number.parseFloat(v)));
};
const lienzo = () => document.querySelector('[data-lienzo]')!;

test('se gira a los dos lados, también con la tecla', async () => {
  await banco();
  await pulsar(t('editor.rotateLeft'));
  expect(h.receta.pasos).toEqual([{ tipo: 'giro', params: { grados: 270 } }]);
  await tecla('R', { shiftKey: true });
  expect(h.receta.pasos).toEqual([{ tipo: 'giro', params: { grados: 180 } }]);
  await tecla('r');
  await pulsar(t('editor.flipV'));
  expect(h.receta.pasos.map((p) => p.tipo)).toEqual(['giro', 'espejo']);
  // Nada de esto necesita el núcleo.
  expect(motor.pedidos).toHaveLength(0);
});

test('tamaño de la imagen: con su proporción, lo hace el núcleo y se deshace de una vez', async () => {
  contesta(CON_TAMANYO);
  await banco();
  await pulsar(t('editor.imageSize'));
  expect(apagado(t('editor.apply'))).toBe(true);
  await escribir(campo(t('editor.width'), dialogo()), '2000');
  expect(campo(t('editor.height'), dialogo()).value).toBe('1000');
  expect(dialogo().textContent).toContain('De 4000 × 2000 a 2000 × 1000 píxeles');
  await pulsar(t('editor.keepRatio'));
  await escribir(campo(t('editor.height'), dialogo()), '1500');
  expect(campo(t('editor.width'), dialogo()).value).toBe('2000');
  await pulsar(t('editor.apply'));
  expect(ordenes()).toEqual([{ que: 'tamanyo', ancho: 2000, alto: 1500, modo: 3, ppp: 0 }]);
  expect(h.receta).toEqual(CON_TAMANYO);
  expect(document.querySelectorAll('[role="dialog"]')).toHaveLength(0);
  await pulsar(t('editor.undo'));
  expect(h.receta.pasos).toEqual([]);
});

test('sin tocar los píxeles, la medida de papel cambia los puntos por pulgada', async () => {
  contesta(CON_TAMANYO);
  await banco();
  await pulsar(t('editor.imageSize'));
  await escribir(campo(t('editor.width'), dialogo()), '10'); // vuelve a los que tiene
  await pulsar(t('editor.resample'));
  // Diez pulgadas de ancho son 25,4 cm.
  await escribir(campo(t('editor.width'), dialogo()), '25.4');
  expect(campo(t('editor.resolution'), dialogo()).value).toBe('400');
  expect(campo(t('editor.height'), dialogo()).value).toBe('12.7');
  await pulsar(t('editor.apply'));
  expect(ordenes()).toEqual([{ que: 'tamanyo', ancho: 4000, alto: 2000, modo: 3, ppp: 400 }]);
});

test('con los píxeles cambiando, otra resolución es otra cantidad de píxeles', async () => {
  contesta(CON_TAMANYO);
  await banco();
  await pulsar(t('editor.imageSize'));
  await elegir(t('editor.unit'), 'cm', dialogo());
  const antes = campo(t('editor.width'), dialogo()).value;
  await escribir(campo(t('editor.resolution'), dialogo()), '150');
  expect(campo(t('editor.width'), dialogo()).value).toBe(antes);
  await pulsar(t('editor.apply'));
  expect(ordenes()).toEqual([{ que: 'tamanyo', ancho: 2000, alto: 1000, modo: 3, ppp: 150 }]);
});

test('un dibujo a píxeles crece por veces enteras, y lo que no cabe lo dice', async () => {
  contesta(CON_TAMANYO);
  await banco();
  await pulsar(t('editor.imageSize'));
  await elegir(t('editor.resampleMethod'), '5', dialogo());
  expect(campo(t('editor.width'), dialogo()).disabled).toBe(true);
  expect(dialogo().textContent).toContain('a 8000 × 4000');
  await pulsar('× 4');
  expect(dialogo().textContent).toContain('16.384 píxeles de lado y 40 megapíxeles');
  expect(apagado(t('editor.apply'))).toBe(true);
  await pulsar('× 2');
  await pulsar(t('editor.apply'));
  expect(ordenes()).toEqual([{ que: 'tamanyo', ancho: 8000, alto: 4000, modo: 5, ppp: 0 }]);
});

test('tamaño del lienzo: crece desde donde se ancla, y lo nuevo es de un color', async () => {
  contesta({ version: 1, pasos: [] });
  await banco();
  await pulsar(t('editor.canvasSize'));
  expect(hayMando(t('editor.newAreaColor'))).toBe(false);
  await escribir(campo(t('editor.width'), dialogo()), '5000');
  await escribir(campo(t('editor.height'), dialogo()), '2600');
  await pulsar(t('editor.anchorNW'));
  await pulsar(t('editor.newAreaColor'));
  await pulsar(t('editor.apply'));
  await pulsar(t('editor.canvasSize'));
  await escribir(campo(t('editor.width'), dialogo()), '5000');
  expect(hayMando(t('editor.newAreaColor'))).toBe(true);
  await pulsar(t('editor.anchorE'));
  await pulsar(t('editor.apply'));
  expect(ordenes()).toEqual([
    { que: 'ventana', x: 0, y: 0, ancho: 5000, alto: 2600, relleno: [1, 1, 1] },
    { que: 'ventana', x: -1000, y: 0, ancho: 5000, alto: 2000 },
  ]);
});

test('lo recortado se vuelve a enseñar, y lo vacío de alrededor se quita', async () => {
  await banco();
  expect(apagado(t('editor.revealAll'))).toBe(true);
  motor.contesta['photos.visible'] = [1000, 0, 2000, 2000];
  await pulsar(t('editor.trimCanvas'));
  expect(h.receta.pasos).toEqual([
    { tipo: 'recorte', params: { x: 0.25, y: 0, ancho: 0.5, alto: 1 } },
  ]);
  motor.contesta['photos.visible'] = [0, 0, 2000, 2000];
  await pulsar(t('editor.trimCanvas'));
  expect(avisos).toEqual([t('editor.trimNothing')]);
  contesta({ version: 1, pasos: [] });
  await pulsar(t('editor.revealAll'));
  expect(ordenes()).toEqual([{ que: 'revelar' }]);
  expect(h.receta.pasos).toEqual([]);
});

test('si el núcleo no puede, lo dice y la foto se queda como estaba', async () => {
  motor.falla = 'photos.marco';
  await banco();
  await pulsar(t('editor.flipH'));
  await pulsar(t('editor.imageSize'));
  await escribir(campo(t('editor.width'), dialogo()), '100');
  await pulsar(t('editor.apply'));
  expect(avisos).toEqual([t('editor.engineFailed')]);
  expect(h.receta.pasos.map((p) => p.tipo)).toEqual(['espejo']);
  // Y no se queda esperando: se puede seguir.
  expect(apagado(t('editor.trimCanvas'))).toBe(false);
});

test('lo seleccionado con la forma de una capa va con el marco', async () => {
  await banco();
  const forma: Mascara = { tipo: 'silueta', capa: { tipo: 'texto', texto: 'A' } } as never;
  const otra: Mascara = { tipo: 'silueta', capa: { tipo: 'texto', texto: 'B' } } as never;
  h.seleccionar(forma);
  await tecla('Shift');
  contesta({ version: 1, pasos: [{ tipo: 'giro', params: { grados: 90 } }] }, otra);
  await tecla('r');
  expect(ordenes()).toEqual([{ que: 'girar', grados: 90, seleccion: forma }]);
  expect(h.seleccion).toEqual(otra);
  await pulsar(t('editor.undo'));
  expect([h.receta.pasos, h.seleccion]).toEqual([[], forma]);
});

test('lo que se cambia mientras el núcleo trabaja no se pierde', async () => {
  await banco();
  h.seleccionar({ tipo: 'silueta', pasos: [{ tipo: 'texto', texto: 'A' }] });
  await tecla('Shift');
  const giro: Paso = { tipo: 'giro', params: { grados: 90 } };
  Object.defineProperty(motor.contesta, 'photos.marco', {
    get: () => {
      const pedido = motor.pedidos.at(-1)!.receta as Uint8Array;
      const { pasos } = JSON.parse(new TextDecoder().decode(pedido)) as Receta;
      return JSON.stringify({ receta: { version: 1, pasos: [giro, ...pasos] } });
    },
  });
  const { promise: hecho, resolve: hacer } = Promise.withResolvers<void>();
  motor.espera = hecho;
  await tecla('r');
  h.cambiar((r) => ({ ...r, pasos: [{ tipo: 'invertir' }] }));
  await tecla('Shift');
  hacer();
  await tecla('Shift');
  expect(h.receta.pasos.map((p) => p.tipo)).toEqual(['giro', 'invertir']);
});

test('se endereza trazando una línea sobre lo que tiene que quedar recto', async () => {
  await banco();
  await pulsar(t('editor.straightenLine'));
  expect(enPantalla()).toContain(t('editor.straightenHint'));
  // Un toque no dice hacia dónde.
  await arrastrar([100, 100], [101, 100], lienzo());
  expect(h.receta.pasos).toEqual([]);
  // Baja 20 en 200: hay que darle la vuelta a esa cuesta.
  await arrastrar([100, 100], [300, 120], lienzo(), () => {
    expect(document.querySelectorAll('[data-nivel]')).toHaveLength(1);
  });
  expect(h.receta.pasos).toEqual([{ tipo: 'enderezar', params: { grados: -5.7 } }]);
  expect(enPantalla()).not.toContain(t('editor.straightenHint'));
});

test('el recorte se sale de la foto, y lo que asoma lo añade el núcleo', async () => {
  contesta({ version: 1, pasos: [] });
  await banco();
  await pulsar(t('editor.crop'));
  await arrastrar([400, 100], [600, 100], document.querySelector('[data-asa="e"]')!);
  expect(caja()).toEqual([0, 0, 100, 100]);
  await pulsar(t('editor.cropOutside'));
  await arrastrar([400, 100], [600, 100], document.querySelector('[data-asa="e"]')!);
  expect(caja()).toEqual([0, 0, 150, 100]);
  await pulsar(t('editor.cropApply'));
  expect(ordenes()).toEqual([{ que: 'ventana', x: 0, y: 0, ancho: 6000, alto: 2000 }]);
  // Y al quitarlo, lo que asomaba vuelve dentro.
  await pulsar(t('editor.crop'));
  await arrastrar([0, 100], [-200, 100], document.querySelector('[data-asa="o"]')!);
  expect(caja()).toEqual([-50, 0, 150, 100]);
  await pulsar(t('editor.cropOutside'));
  expect(caja()).toEqual([0, 0, 100, 100]);
});

test('recortar a una medida: fija la forma, y la foto sale con esos píxeles', async () => {
  contesta(CON_TAMANYO);
  await banco();
  await pulsar(t('editor.crop'));
  const opciones = document.querySelector<HTMLElement>(`[aria-label="${t('editor.cropSize')}"]`)!;
  await escribir(campo(t('editor.width'), opciones), '2000');
  expect(caja()).toEqual([25, 0, 50, 100]);
  await pulsar(t('editor.cropResample'));
  await escribir(campo(t('editor.width'), opciones), '500');
  await escribir(campo(t('editor.height'), opciones), '1000');
  expect(caja()).toEqual([38, 0, 25, 100]);
  await pulsar(t('editor.cropSwap'));
  expect(caja()).toEqual([25, 25, 50, 50]);
  await pulsar(t('editor.cropApply'));
  expect(ordenes()).toEqual([
    { que: 'ventana', x: 1000, y: 500, ancho: 2000, alto: 1000 },
    { que: 'tamanyo', ancho: 1000, alto: 500, modo: 3, ppp: 0 },
  ]);
  // Los dos juntos son un solo cambio.
  await pulsar(t('editor.undo'));
  expect(h.receta.pasos).toEqual([]);
});

test('proporciones: la de la foto, una propia y dándole la vuelta', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  const propia = document.querySelector<HTMLElement>(
    '[aria-labelledby="editor-proporcion-propia"]',
  )!;
  await escribir(campo(t('editor.width'), propia), '4');
  // 4:4
  expect(caja()).toEqual([25, 0, 50, 100]);
  await pulsar(t('editor.cropOriginal'));
  expect(caja()).toEqual([0, 0, 100, 100]);
  await pulsar(t('editor.cropSwap'));
  expect(caja()).toEqual([38, 0, 25, 100]);
});

test('las guías se cambian con la O, y el marco se ajusta a lo seleccionado', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  const guia = () => document.querySelector<SVGElement>('[data-guia]')!.dataset.guia;
  expect(guia()).toBe('tercios');
  await tecla('o');
  expect(guia()).toBe('aurea');
  expect(hayMando(t('editor.cropToSelection'))).toBe(false);
  // Diez por diez casillas, y cogidas las cuatro del centro.
  const data = Uint8Array.from({ length: 100 }, (_, i) =>
    [4, 5].includes(i % 10) && [4, 5].includes(Math.floor(i / 10)) ? 255 : 0,
  );
  cobertura = { width: 10, height: 10, data };
  await tecla('o');
  await pulsar('1:1'); // deja de mandar: lo seleccionado tiene la suya
  await pulsar(t('editor.cropToSelection'));
  expect(caja()).toEqual([40, 40, 20, 20]);
  expect(mando('1:1').getAttribute('aria-pressed')).toBe('false');
});
