/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel de repaso: que se pueda hacer entero con el teclado, que lo dicho se guarde junto y
 * que no se pierda nada si guardar falla o el documento cambia por el camino.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, describe, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { api, ErrorPDF, type Contenido } from './api';
import type { Zona } from './censurarBusqueda';
import { PanelDeRepaso } from './PanelDeRepaso';
import type { Correccion, RepasoDeOCR } from './repaso';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const doc = (total = 3) =>
  ({
    total,
    paginas: Array.from({ length: total }, (_, i) => ({
      numero: i + 1,
      ancho: 600,
      alto: 800,
      rotacion: 0,
      caja: [0, 0, 600, 800],
    })),
  }) as unknown as Contenido;

/** El texto reconocido del documento, página a página, y cuáles de sus palabras son dudosas. */
let texto: { texto: string; duda: boolean; x: number }[][];
let contenido: Contenido;
let lecturas: string[];
let mandado: Correccion[][];
let falla: (() => unknown) | null;
let siguiente: number;
let vistas: string[];
let pendiente: boolean;
let dibujos: number[];
let paginaActual: number;
let respiro: number;
const guardar: { current: (() => Promise<boolean>) | null } = { current: null };
let host: HTMLDivElement;
const espia = spyOn(api, 'repasar');
// Todos los ficheros corren en el mismo proceso: el siguiente quiere el de verdad.
afterAll(() => espia.mockRestore());

const dudosas = (desde: number): RepasoDeOCR => ({
  paginas: texto.flatMap((palabras, pagina) => {
    const suyas = palabras.flatMap(({ texto: s, duda, x }, n) =>
      duda ? [{ n, texto: s, rect: [x, 700, x + 30, 712] as Zona }] : [],
    );
    return pagina >= desde && suyas.length > 0 ? [{ pagina, palabras: suyas }] : [];
  }),
  siguiente,
});

function Estudio() {
  return (
    <PanelDeRepaso
      t={t}
      path="/a.pdf"
      clave=""
      contenido={contenido}
      svgs={{ 1: '<svg xmlns="http://www.w3.org/2000/svg"/>' }}
      paginaActual={paginaActual}
      respiro={respiro}
      guardar={guardar}
      onPendiente={(x) => (pendiente = x)}
      onDibujar={(n) => dibujos.push(n)}
      onVer={(n, rect) => vistas.push(`${n}:${rect[0]}`)}
      aplicar={async (cuerpo, _mensaje, alFallar) => {
        const cambios = cuerpo.datos as Correccion[];
        mandado.push(cambios);
        if (falla) {
          const e = falla();
          if (e) alFallar(e);
          return null;
        }
        for (const c of [...cambios].reverse()) {
          expect(texto[c.pagina]![c.n]!.texto).toBe(c.era);
          if (c.texto === '') texto[c.pagina]!.splice(c.n, 1);
          else texto[c.pagina]![c.n] = { ...texto[c.pagina]![c.n]!, texto: c.texto, duda: false };
        }
        contenido = doc(contenido.total);
        pintar();
        return contenido;
      }}
    />
  );
}
const pintar = () => render(<Estudio />, host);
const quieto = (ms = 15) => act(async () => new Promise((r) => setTimeout(r, ms)));
const abrir = async () => {
  await act(pintar);
  await quieto();
};
const campo = () => host.querySelector('input')!;
const boton = (rotulo: string) =>
  [...host.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent)?.trim() === rotulo,
  )!;
const estado = () => host.querySelector('[role=status]')!.textContent;
const pulsar = async (rotulo: string) => {
  await act(() => boton(rotulo).click());
  await quieto();
};
const escribir = async (s: string) => {
  await act(() => {
    campo().value = s;
    campo().dispatchEvent(new Event('input', { bubbles: true }));
  });
};
/** Lo que hace Intro en un campo: manda su formulario. */
const intro = async () => {
  await act(() => campo().form!.requestSubmit());
  await quieto();
};
const tecla = async (key: string) => {
  await act(() => {
    campo().dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
  });
  await quieto();
};

beforeEach(() => {
  const p = (s: string, x: number, duda = false) => ({ texto: s, x, duda });
  texto = [
    [p('En', 0), p('Zaragqza,', 40, true), p('~', 80, true), p('a', 120), p('cl', 160, true)],
    [p('limpia', 0)],
    [p('nnoble', 40, true)],
  ];
  contenido = doc();
  [lecturas, mandado, vistas, dibujos] = [[], [], [], []];
  falla = null;
  siguiente = -1;
  pendiente = false;
  paginaActual = 1;
  respiro = 60_000;
  espia.mockImplementation(async (_path, paginas) => {
    lecturas.push(paginas);
    return dudosas(paginas ? Number.parseInt(paginas) - 1 : 0);
  });
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  await quieto();
  host.remove();
});

describe('de una a otra', () => {
  test('empieza por la página que se mira, y dice dónde está y cuántas quedan', async () => {
    paginaActual = 2;
    await abrir();
    expect(campo().value).toBe('nnoble');
    expect(estado()).toBe('Página 3 · Palabras dudosas: 4');
    expect(lecturas).toEqual(['']);
  });

  test('al abrirlo se puede escribir; con el dedo, sin sacar el teclado', async () => {
    const mirar = window.matchMedia;
    try {
      window.matchMedia = () => ({ matches: true }) as MediaQueryList;
      await abrir();
      expect(document.activeElement === campo()).toBe(true);
      await act(() => render(null, host));
      window.matchMedia = () => ({ matches: false }) as MediaQueryList;
      await abrir();
      expect(document.activeElement?.getAttribute('role')).toBe('group');
    } finally {
      window.matchMedia = mirar;
    }
  });

  test('Intro da por buena la que no se ha tocado y cambia la que sí', async () => {
    await abrir();
    expect(boton('Es correcta')).toBeDefined();
    await escribir('Zaragoza,');
    expect(boton('Es correcta')).toBeUndefined();
    expect(boton('Cambiar')).toBeDefined();
    await intro();
    expect(campo().value).toBe('~');
    await pulsar('No es texto');
    expect(campo().value).toBe('cl');
    await intro();
    expect(estado()).toBe('Página 3 · Palabras dudosas: 1');
    expect(mandado).toEqual([]);
    await act(() => guardar.current!().then(() => undefined));
    expect(mandado).toEqual([
      [
        { pagina: 0, n: 1, era: 'Zaragqza,', texto: 'Zaragoza,' },
        { pagina: 0, n: 2, era: '~', texto: '' },
        { pagina: 0, n: 4, era: 'cl', texto: 'cl' },
      ],
    ]);
  });

  test('sin nada escrito no se manda: para quitarla está «No es texto»', async () => {
    await abrir();
    await escribir('  ');
    expect((boton('Cambiar') as HTMLButtonElement).disabled).toBe(true);
    await intro();
    expect(estado()).toBe('Página 1 · Palabras dudosas: 4');
  });

  test('con las flechas se pasa sin decir nada, y lo que se deja escrito vale', async () => {
    await abrir();
    await tecla('ArrowDown');
    expect(campo().value).toBe('~');
    expect(pendiente).toBe(false);
    await escribir('—');
    expect(pendiente).toBe(true);
    await tecla('ArrowUp');
    expect(campo().value).toBe('Zaragqza,');
    expect(estado()).toBe('Página 1 · Palabras dudosas: 3');
    await tecla('ArrowUp');
    expect(campo().value).toBe('Zaragqza,');
    await pulsar('Siguiente');
    expect(campo().value).toBe('—');
  });

  test('dar por buena la página deja las suyas como están y pasa a la siguiente', async () => {
    await abrir();
    await escribir('Zaragoza,');
    await pulsar('Dar por buena toda la página');
    expect(campo().value).toBe('nnoble');
    await act(() => guardar.current!().then(() => undefined));
    expect(mandado[0]!.map((c) => c.texto)).toEqual(['Zaragoza,', '~', 'cl']);
  });

  test('el recorte lleva a la palabra en su página, y se piden las páginas que faltan', async () => {
    await abrir();
    await act(() => host.querySelector<HTMLElement>('form > button')!.click());
    expect(vistas).toEqual(['1:40']);
    expect(host.querySelector('form img')).not.toBeNull();
    await pulsar('Dar por buena toda la página');
    expect(dibujos).toContain(3);
  });

  test('al acabar lo dice, y el teclado se queda en el panel', async () => {
    paginaActual = 3;
    texto[0] = [];
    await abrir();
    await act(() => campo().focus());
    await intro();
    expect(estado()).toBe('No queda ninguna palabra dudosa.');
    expect(document.activeElement?.getAttribute('aria-label')).toBe('Repasar el texto reconocido');
    // Se puede volver a la última.
    await pulsar('Anterior');
    expect(campo().value).toBe('nnoble');
  });
});

describe('guardar', () => {
  test('tras un respiro, todo junto, y sin volver a leer ni moverse', async () => {
    respiro = 40;
    await abrir();
    await intro();
    await intro();
    await escribir('e');
    await quieto(80);
    expect(mandado).toHaveLength(1);
    expect(mandado[0]).toHaveLength(2);
    expect(lecturas).toEqual(['']);
    expect(campo().value).toBe('e');
    // Lo que queda sigue valiendo.
    await escribir('el');
    await intro();
    await quieto(80);
    expect(mandado[1]).toEqual([{ pagina: 0, n: 4, era: 'cl', texto: 'el' }]);
  });

  test('en cuanto no queda ninguna', async () => {
    await abrir();
    await pulsar('Dar por buena toda la página');
    await pulsar('Dar por buena toda la página');
    await quieto(30);
    expect(mandado).toHaveLength(1);
    expect(pendiente).toBe(false);
  });

  test('al salir del panel, con lo que se estaba escribiendo', async () => {
    await abrir();
    await escribir('Zaragoza,');
    await act(() => render(null, host));
    await quieto();
    expect(mandado).toEqual([[{ pagina: 0, n: 1, era: 'Zaragqza,', texto: 'Zaragoza,' }]]);
    expect(guardar.current).toBeNull();
  });

  test('si falla, lo dicho sigue ahí para la siguiente vez', async () => {
    await abrir();
    await intro();
    falla = () => new Error('sin red');
    let bien: boolean | undefined;
    await act(async () => {
      bien = await guardar.current!();
    });
    expect(bien).toBe(false);
    expect(pendiente).toBe(true);
    falla = null;
    await act(async () => {
      bien = await guardar.current!();
    });
    expect(bien).toBe(true);
    expect(mandado).toHaveLength(2);
  });

  test('si el texto ya no es el mismo, se vuelve a leer y se conserva lo demás', async () => {
    await abrir();
    await escribir('Zaragoza,');
    await intro();
    await pulsar('No es texto');
    texto[0]![1]!.texto = 'Huesca';
    falla = () => new ErrorPDF('cambió', 'pdf_ocr_changed', 409);
    await act(() => guardar.current!().then(() => undefined));
    expect(lecturas).toEqual(['', '']);
    falla = null;
    await act(() => guardar.current!().then(() => undefined));
    expect(mandado[1]).toEqual([{ pagina: 0, n: 2, era: '~', texto: '' }]);
  });

  test('si no se quieren perder las firmas, no se insiste', async () => {
    await abrir();
    await intro();
    falla = () => null;
    await act(() => guardar.current!().then(() => undefined));
    expect(pendiente).toBe(false);
    expect(estado()).toContain('Palabras dudosas: 4');
  });
});

describe('el documento', () => {
  test('si lo cambia otra cosa, se lee de nuevo y se sigue por donde se iba', async () => {
    await abrir();
    await tecla('ArrowDown');
    await tecla('ArrowDown');
    texto[0]!.splice(0, 1);
    contenido = doc();
    await abrir();
    expect(lecturas).toEqual(['', '']);
    expect(campo().value).toBe('cl');
  });

  test('las que no cupieron se leen al acabar con las primeras', async () => {
    siguiente = 1;
    const todas = texto;
    texto = [todas[0]!, [], []];
    await abrir();
    expect(estado()).toBe('Página 1 · Palabras dudosas: 3+');
    texto = todas;
    siguiente = -1;
    await pulsar('Dar por buena toda la página');
    await quieto(30);
    expect(lecturas).toEqual(['', '2-3']);
    expect(campo().value).toBe('nnoble');
  });

  test('si no se puede leer, lo dice y se vuelve a intentar', async () => {
    espia.mockImplementation(async () => {
      throw new Error('sin red');
    });
    await abrir();
    expect(host.querySelector('[role=alert]')).not.toBeNull();
    espia.mockImplementation(async () => dudosas(0));
    await pulsar('Reintentar');
    expect(campo().value).toBe('Zaragqza,');
  });

  test('sin dudas, solo lo dice', async () => {
    texto = [[]];
    await abrir();
    expect(estado()).toBe('No queda ninguna palabra dudosa.');
    expect(host.querySelector('button')).toBeNull();
  });
});
