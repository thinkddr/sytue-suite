/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una capa de objetos sobre una página de mentira, para las pruebas de las dos: la que elige
 * imágenes y la que elige también formas. Lo elegido se queda en `elegidos` hasta el siguiente
 * `pintar`, y lo que se mandaría al motor, en `cambios`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach } from 'bun:test';
import { render, type ComponentType } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../src/i18n';
import type { Pagina } from '../src/pdf/api';
import type { Elegidos } from '../src/pdf/dePagina';
import type { PropsDeCapa } from '../src/pdf/ElegidosEnPagina';
import type { CambioDeObjeto, ObjetoDePagina } from '../src/pdf/objetosDePagina';
import { VistaContext } from '../src/pdf/vista';
import { vistaConGuias } from './guias-de-prueba';

if (typeof document === 'undefined') GlobalRegistrator.register();

export function capaDePrueba(
  Capa: ComponentType<PropsDeCapa>,
  /** La segunda del documento. */
  pagina: Pagina,
  suyos: ObjetoDePagina[],
) {
  const c = {
    host: document.body as HTMLElement,
    suyos,
    elegidos: null as Elegidos | null,
    cambios: [] as { ids: readonly string[]; cambio: CambioDeObjeto; fichero?: string }[],
    sale: Promise.resolve(true),
    trabajando: false,
    zoom: 1,
    viejos: false,
    enTodas: false,
    recortando: false,
    hayOtras: true,
    /** Las guías verticales de la página. */
    guias: [] as number[],
    /** «Elegir varios» puesto. */
    varios: false,
    pintar(): void {
      void act(() => {
        render(
          <VistaContext.Provider value={vistaConGuias(() => c.guias, { varios: c.varios })}>
            <Capa
              pagina={pagina}
              zoom={c.zoom}
              objetos={{
                de: (n) => (n === 1 ? c.suyos : undefined),
                viejos: c.viejos,
                elegidos: c.elegidos,
                hayOtras: c.hayOtras,
                elegir: (e) => {
                  c.elegidos = e;
                },
                enTodas: c.enTodas,
                setEnTodas: (si) => {
                  c.enTodas = si;
                },
                recortando: c.recortando,
                setRecortando: (si) => {
                  c.recortando = si;
                },
                cambiar: (cambio, fichero) => {
                  c.cambios.push({
                    ids: c.elegidos?.ids ?? [],
                    cambio,
                    ...(fichero ? { fichero: fichero.name } : {}),
                  });
                  return c.sale;
                },
                poner: () => Promise.resolve(true),
              }}
              trabajando={c.trabajando}
              t={docsT('es')}
            />
          </VistaContext.Provider>,
          c.host,
        );
      });
    },
    quitar(): void {
      act(() => render(null, c.host));
    },
    el: <T extends Element = HTMLElement>(q: string): T => c.host.querySelector<T>(q)!,
    /** Se mira así, y no con el nodo: al fallar se imprimiría entero. */
    hay: (q: string): boolean => c.host.querySelector(q) !== null,
    con(...ids: string[]): void {
      c.elegidos = ids.length > 0 ? { pagina: 1, ids } : null;
      c.pintar();
    },
    /** Dónde se ve el recuadro de lo elegido. */
    caja: (): number[] =>
      ['x', 'y', 'width', 'height'].map((k) => Number(c.el('[data-lo-elegido]').getAttribute(k))),
    tecla(e: Element, key: string, mas: KeyboardEventInit = {}): void {
      act(() => {
        e.dispatchEvent(
          new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas }),
        );
      });
    },
    /** Devuelve si el navegador haría lo suyo. */
    puntero(e: Element, tipo: string, x: number, y: number, mas: PointerEventInit = {}): boolean {
      let suyo = true;
      act(() => {
        suyo = e.dispatchEvent(
          new PointerEvent(`pointer${tipo}`, {
            bubbles: true,
            cancelable: true,
            pointerId: 1,
            isPrimary: true,
            pointerType: 'mouse',
            clientX: x,
            clientY: y,
            ...mas,
          }),
        );
      });
      return suyo;
    },
    arrastrar(e: Element, dx: number, dy: number, mas: PointerEventInit = {}): void {
      c.puntero(e, 'down', 50, 90, mas);
      c.puntero(e, 'move', 50 + dx, 90 + dy, mas);
      c.puntero(e, 'up', 50 + dx, 90 + dy, mas);
    },
    /** Un toque con el dedo: el navegador remata con su clic. */
    tocar(e: Element): void {
      for (const tipo of ['down', 'up']) c.puntero(e, tipo, 50, 90, { pointerType: 'touch' });
      act(() => void e.dispatchEvent(new MouseEvent('click', { bubbles: true })));
      c.pintar();
    },
    boton(texto: string): HTMLButtonElement {
      const b = [...c.host.querySelectorAll('button')].find(
        (x) => (x.getAttribute('aria-label') ?? x.textContent) === texto,
      );
      if (!b) throw new Error(`no hay «${texto}»`);
      return b;
    },
    /** Un campo de la barra, por el principio de su nombre. */
    campo: (nombre: string) =>
      c.el<HTMLInputElement>(`[role="toolbar"] input[aria-label^="${nombre}"]`),
    poner(e: HTMLInputElement, valor: string): void {
      act(() => {
        e.value = valor;
        e.dispatchEvent(new Event('change', { bubbles: true }));
      });
    },
    tiradores: () => c.host.querySelectorAll('[data-tirador]').length,
  };
  beforeEach(() => {
    c.host = document.createElement('div');
    document.body.appendChild(c.host);
    Object.assign(c, {
      suyos,
      elegidos: null,
      cambios: [],
      sale: Promise.resolve(true),
      trabajando: false,
      zoom: 1,
      viejos: false,
      enTodas: false,
      recortando: false,
      hayOtras: true,
      guias: [],
      varios: false,
    });
  });
  afterEach(() => {
    c.quitar();
    c.host.remove();
  });
  return c;
}
