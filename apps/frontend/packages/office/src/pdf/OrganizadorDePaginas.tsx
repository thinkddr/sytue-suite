/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas en una cuadrícula para moverlas, duplicarlas, girarlas y quitarlas, y
 * aplicarlo todo de una vez: un solo cambio y una sola copia, en vez de una por paso.
 * Arrastrar es del ratón; con el dedo y con el teclado se eligen y se mueven con los
 * botones o con Alt y las flechas. Fyne: `organizador.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { Icon, InlineHelp, Toolbar, moverFocoEnRejilla, useUltimo, type IconName } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { Contenido, Pagina } from './api';
import { DialogoDePaginas, useAplicarYCerrar } from './camposDeDialogo';
import { CopiaDePagina } from './CopiaDePagina';
import type { Aplicar } from './Paneles';
import {
  camposDeCartas,
  cartasCambiadas,
  cartasDe,
  duplicarCartas,
  girarCartas,
  invertirCartas,
  moverCartas,
  quitarCartas,
  type Carta,
} from './visor';

const TACTIL = 'pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]';

export function OrganizadorDePaginas({
  t,
  contenido,
  svgs,
  onPedir,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  contenido: Contenido;
  svgs: Record<number, string>;
  /** Que se dibuje esta página, si no lo está. */
  onPedir: (n: number) => void;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const { paginas, total } = contenido;
  const [cartas, setCartas] = useState(() => cartasDe(paginas.length));
  const [elegidas, setElegidas] = useState<ReadonlySet<number>>(new Set());
  /** Delante de cuál caería lo que se arrastra. */
  const [hueco, setHueco] = useState<number | null>(null);
  const arrastrando = useRef<ReadonlySet<number>>(new Set());
  const rejilla = useRef<HTMLDivElement>(null);
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);

  /** Un paso antes o después, todas juntas. */
  const correr = (paso: number, cuales: ReadonlySet<number> = elegidas) => {
    const sitios = cartas.flatMap((c, i) => (cuales.has(c.id) ? [i] : []));
    if (sitios.length === 0) return;
    const hasta = paso < 0 ? sitios[0]! - 1 : sitios.at(-1)! + 2;
    setCartas(moverCartas(cartas, cuales, Math.min(Math.max(hasta, 0), cartas.length)));
  };
  const quitar = () => {
    setCartas(quitarCartas(cartas, elegidas));
    setElegidas(new Set());
  };
  const alternar = (id: number) =>
    setElegidas((antes) => {
      const s = new Set(antes);
      if (!s.delete(id)) s.add(id);
      return s;
    });
  const ninguna = elegidas.size === 0;
  const todas = !ninguna && elegidas.size === cartas.length;

  const botones: {
    clave: DocsKey;
    icono: IconName;
    hacer: () => void;
    class?: string;
    /** Cuántas hay que elegir al menos; sin decirlo, una. */
    desde?: number;
  }[] = [
    { clave: 'pdf.organizer.left', icono: 'chevronLeft', hacer: () => correr(-1) },
    { clave: 'pdf.organizer.right', icono: 'chevronRight', hacer: () => correr(1) },
    {
      clave: elegidas.size > 2 ? 'pdf.op.invertir' : 'pdf.organizer.swap',
      icono: 'swap',
      hacer: () => setCartas(invertirCartas(cartas, elegidas)),
      desde: 2,
    },
    {
      clave: 'pdf.view.rotateLeft',
      icono: 'rotate',
      hacer: () => setCartas(girarCartas(cartas, elegidas, -90)),
      class: '-scale-x-100',
    },
    {
      clave: 'pdf.view.rotateRight',
      icono: 'rotate',
      hacer: () => setCartas(girarCartas(cartas, elegidas, 90)),
    },
    {
      clave: 'slides.layout.duplicate',
      icono: 'copies',
      hacer: () => setCartas(duplicarCartas(cartas, elegidas)),
    },
    { clave: 'pdf.op.borrar', icono: 'trash', hacer: quitar },
  ];

  const alPulsar = (e: KeyboardEvent, c: Carta) => {
    if (e.altKey && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
      e.preventDefault();
      correr(e.key === 'ArrowLeft' ? -1 : 1, elegidas.has(c.id) ? elegidas : new Set([c.id]));
    } else if (e.key === 'Delete' && !ninguna) {
      e.preventDefault();
      quitar();
    } else
      moverFocoEnRejilla(e, [
        ...(rejilla.current?.querySelectorAll<HTMLElement>('[data-carta]') ?? []),
      ]);
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.menu.pages')}
      size="xl"
      fallo={fallo}
      // Sin ninguna página no hay documento.
      apagado={
        trabajando ||
        !cartasCambiadas(cartas, paginas.length) ||
        cartas.length + total - paginas.length === 0
      }
      onEnviar={() =>
        void aplicar({
          op: 'paginas',
          campos: camposDeCartas(cartas, paginas.length, total),
          sufijo: t('pdf.suffix.organized'),
        })
      }
      onCerrar={onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.organizer.help')}</p>
      <Toolbar
        aria-label={t('pdf.menu.pages')}
        class="sticky top-0 z-10 flex flex-wrap items-center gap-1 bg-[var(--sytue-panel-surface,var(--sytue-surface))] py-1"
      >
        <button
          type="button"
          aria-pressed={todas}
          onClick={() => setElegidas(todas ? new Set() : new Set(cartas.map((c) => c.id)))}
          class={`sytue-focus-ring border-border text-text rounded-control hover:bg-bg-subtle min-h-8 border px-2 text-xs ${TACTIL}`}
        >
          {t('pdf.organizer.all')}
        </button>
        {botones.map((b) => (
          <button
            key={b.clave}
            type="button"
            title={t(b.clave)}
            aria-label={t(b.clave)}
            disabled={elegidas.size < (b.desde ?? 1)}
            onClick={b.hacer}
            class={`sytue-focus-ring text-text rounded-control hover:bg-bg-subtle grid min-h-8 min-w-8 place-items-center disabled:opacity-40 ${TACTIL}`}
          >
            <span class={b.class}>
              <Icon name={b.icono} size={16} />
            </span>
          </button>
        ))}
        <span class="text-text-muted ml-auto text-xs tabular-nums" role="status">
          {t('pdf.organizer.count', { n: elegidas.size, total: cartas.length })}
        </span>
      </Toolbar>
      {/* eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- soltar aquí
          es arrastrar con el ratón: con el teclado se ordena en cada carta */}
      <div
        ref={rejilla}
        role="group"
        aria-label={t('pdf.panel.pages')}
        class="grid grid-cols-[repeat(auto-fill,minmax(6.5rem,1fr))] gap-2"
        onDragOver={(e) => {
          if (arrastrando.current.size === 0) return;
          e.preventDefault();
          const carta = (e.target as Element).closest<HTMLElement>('[data-carta]');
          if (!carta) return setHueco(cartas.length);
          const caja = carta.getBoundingClientRect();
          const i = Number(carta.dataset.sitio);
          setHueco(e.clientX > caja.left + caja.width / 2 ? i + 1 : i);
        }}
        onDrop={(e) => {
          e.preventDefault();
          if (hueco !== null) setCartas(moverCartas(cartas, arrastrando.current, hueco));
          setHueco(null);
        }}
      >
        {cartas.map((c, i) => (
          <button
            key={c.id}
            type="button"
            data-carta={c.id}
            data-sitio={i}
            draggable
            aria-pressed={elegidas.has(c.id)}
            aria-label={`${t('pdf.page.n', { n: c.pagina })}${c.giro ? ` · ${c.giro}°` : ''}`}
            onClick={() => alternar(c.id)}
            onKeyDown={(e) => alPulsar(e, c)}
            onDragStart={(e) => {
              arrastrando.current = elegidas.has(c.id) ? elegidas : new Set([c.id]);
              // Sin datos, Firefox no empieza el arrastre.
              e.dataTransfer?.setData('text/plain', String(c.pagina));
            }}
            onDragEnd={() => {
              arrastrando.current = new Set();
              setHueco(null);
            }}
            class={`sytue-focus-ring relative flex flex-col items-center gap-1 rounded-md p-1.5 ${
              elegidas.has(c.id) ? 'bg-selected ring-border-strong ring-1' : 'hover:bg-bg-subtle'
            } ${
              hueco === i
                ? 'shadow-[-3px_0_0_var(--color-primary)]'
                : hueco === cartas.length && i === hueco - 1
                  ? 'shadow-[3px_0_0_var(--color-primary)]'
                  : ''
            }`}
          >
            <Miniatura
              pagina={paginas[c.pagina - 1]!}
              giro={c.giro}
              svg={svgs[c.pagina]}
              onVista={onPedir}
            />
            <span class="text-text text-xs tabular-nums">{c.pagina}</span>
          </button>
        ))}
      </div>
      {total > paginas.length && (
        <InlineHelp tone="warning">{t('pdf.organizer.rest', { n: paginas.length })}</InlineHelp>
      )}
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
    </DialogoDePaginas>
  );
}

/** En un cuadro, para que girarla no mueva a las demás; se pide su dibujo al verse. */
function Miniatura({
  pagina,
  giro,
  svg,
  onVista,
}: {
  pagina: Pagina;
  giro: number;
  svg: string | undefined;
  onVista: (n: number) => void;
}) {
  const caja = useRef<HTMLSpanElement>(null);
  const avisar = useUltimo(onVista);
  const falta = svg === undefined;
  const { numero } = pagina;
  useEffect(() => {
    const el = caja.current;
    if (!el || !falta) return;
    const mira = new IntersectionObserver((vistas) => {
      if (vistas.some((v) => v.isIntersecting)) avisar.current(numero);
    });
    mira.observe(el);
    return () => mira.disconnect();
  }, [falta, numero, avisar]);
  return (
    <span ref={caja} class="relative block aspect-square w-full">
      <span
        class="border-border absolute inset-0 m-auto block overflow-hidden border bg-white transition-transform motion-reduce:transition-none"
        style={{
          width: `${Math.min(pagina.ancho / pagina.alto, 1) * 100}%`,
          height: `${Math.min(pagina.alto / pagina.ancho, 1) * 100}%`,
          transform: `rotate(${giro}deg)`,
        }}
      >
        {svg ? <CopiaDePagina sitio="orden" svg={svg} /> : null}
      </span>
    </span>
  );
}
