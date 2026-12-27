/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los comentarios de una página, para elegirlos, moverlos, estirarlos y cambiarlos con la
 * mano, como en Foxit. Antes había que borrarlos y ponerlos otra vez.
 *
 * Lo que se pulsa de una figura es su borde: dentro hay texto que se selecciona y enlaces
 * que se siguen.
 */
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import { cx } from '@sytue/ui';
import type { docsT } from '../i18n';
import { acomodar, ACOMODOS_SIN_IGUALAR, envolvente, type Acomodo } from './acomodar';
import { aSVG, aPDF, colorARGB, rectEnSVG, type AnotacionLeida, type Pagina } from './api';
import {
  alAgrupar,
  alDesagrupar,
  COLORES,
  estirar,
  gruposDe,
  mover,
  rectEnPDF,
  seEligeEnLaPagina,
  tiradoresDe,
  vaConSuTexto,
  type CambioDeComentario,
  type Caja,
} from './comentarios';
import {
  BOTON_EN_PAGINA,
  ElegirVarios,
  esquinasDe,
  JuntoALaCaja,
  Tiradores,
  useCajaMovil,
  type Arrastre,
} from './cajaMovil';
import { esTexto, llevaLinea } from './aspectoDeComentario';
import { MenuDeAcomodo } from './MenuDeAcomodo';
import { PropiedadesDeComentarios } from './PropiedadesDeComentarios';
import { claveDeTipo } from './tipos';
import { useVista } from './vista';

export type ComentarioDePagina = AnotacionLeida & {
  /** Su número en `contenido.anotaciones`, que es como se le pide al motor cambiarlo. */
  cual: number;
};

interface Props {
  pagina: Pagina;
  zoom: number;
  comentarios: ComentarioDePagina[];
  /** Los de esta página, en el orden en que se eligieron. */
  elegidos: readonly number[];
  /** Solo ese o, `conOtros`, sumarlo a los que ya hay o quitarlo; nulo, ninguno. */
  onElegir: (cual: number | null, conOtros?: boolean) => void;
  onCambiar: (cambios: ({ indice: number } & CambioDeComentario)[]) => Promise<boolean>;
  onBorrar: (cuales: readonly number[]) => void;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}

/** El párrafo que dice con qué teclas se mueve. */
const TECLAS = 'pdf-comentario-teclas';

/** Los elegidos cuando son varios: se arrastran todos a la vez, cogiendo cualquiera. */
type Juntos = Pick<ReturnType<typeof useCajaMovil>, 'arrastre' | 'agarre' | 'conFlechas'>;

export function ComentariosEnPagina(p: Props) {
  const { pagina, zoom, elegidos } = p;
  const vistos = elegidos.flatMap((n) => p.comentarios.find((a) => a.cual === n) ?? []);
  const cajas = vistos.map((a) => rectEnSVG(pagina, a.rect));
  const todas = vistos.length > 0 ? envolvente(cajas) : null;
  // Cuál se está escribiendo; al elegir otro, ninguno.
  const [escribiendo, setEscribiendo] = useState<number | null>(null);
  const guardar = (quedan: readonly Caja[]) =>
    p.onCambiar(vistos.map((a, i) => ({ indice: a.cual, rect: rectEnPDF(pagina, quedan[i]!) })));
  /** Se han arrastrado a la vez: hasta donde llega el que está más cerca del borde. */
  const llevados = (x: Arrastre): Arrastre => {
    if (!todas) return x;
    const m = mover(pagina, todas, x.dx, x.dy);
    return { tirador: -1, dx: m.x - todas.x, dy: m.y - todas.y };
  };
  const varios = useVista()?.varios === true;
  const pulsado = useRef<number | null>(null);
  const grupos = useMemo(() => {
    const lista: ComentarioDePagina[] = [];
    for (const a of p.comentarios) lista[a.cual] = a;
    return gruposDe(lista).map((g) => g.map((n) => lista[n]!));
  }, [p.comentarios]);
  const juntos = useCajaMovil({
    zoom,
    elegido: true,
    quieto: p.trabajando || vistos.some(noSeMueve),
    seEstira: false,
    seAjusta: { pagina: pagina.numero, entero: todas ? esquinasDe(todas) : [], tiradores: [] },
    onElegir: () => undefined,
    onSoltar: (x) => {
      const { dx, dy } = llevados(x);
      return guardar(cajas.map((c) => ({ ...c, x: c.x + dx, y: c.y + dy })));
    },
    // Pulsar en uno sin arrastrarlo deja solo ese.
    onClic: () => !varios && p.onElegir(pulsado.current),
  });
  const enGrupo: Juntos | null =
    vistos.length > 1
      ? { ...juntos, arrastre: juntos.arrastre && llevados(juntos.arrastre) }
      : null;
  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        data-comentarios-en-pagina
        onPointerDownCapture={(e) => {
          const n = (e.target as Element).closest('[data-comentario]');
          pulsado.current = n ? Number(n.getAttribute('data-comentario')) : null;
        }}
      >
        {/* En su orden, también el elegido: cambiarlo de sitio en el árbol con el puntero
            encima cortaría el arrastre que empieza al pulsarlo. */}
        {p.comentarios
          .filter((a) => seEligeEnLaPagina(a) || elegidos.includes(a.cual))
          .map((a) => (
            <Comentario
              key={a.cual}
              {...p}
              a={a}
              juntos={elegidos.includes(a.cual) ? enGrupo : null}
              grupo={grupos[a.cual]!}
              onCogerGrupo={juntos.llevarDesde}
              onEscribir={() => setEscribiendo(a.cual)}
            />
          ))}
      </svg>
      {todas && (
        <Opciones
          {...p}
          vistos={vistos}
          caja={todas}
          grupo={grupos[vistos[0]!.cual]!}
          escribiendo={vistos.length === 1 && escribiendo === vistos[0]!.cual}
          onEscribir={(si) => setEscribiendo(si ? vistos[0]!.cual : null)}
          onAcomodar={(como) => void guardar(acomodar(pagina, cajas, como))}
        />
      )}
    </>
  );
}

/** Ni con la mano ni con el menú: está bloqueado, o va con el texto que marca. */
const noSeMueve = (a: ComentarioDePagina): boolean => a.bloqueado === true || vaConSuTexto(a);

function Comentario(
  p: Props & {
    a: ComentarioDePagina;
    juntos: Juntos | null;
    /** Los que van con él, y él. */
    grupo: readonly ComentarioDePagina[];
    onCogerGrupo: (e: PointerEvent) => void;
    onEscribir: () => void;
  },
) {
  const { a, pagina, zoom, t, juntos } = p;
  const elegido = p.elegidos.includes(a.cual);
  const caja = rectEnSVG(pagina, a.rect);
  const puntos = (a.puntos ?? []).map(([x, y]) => aSVG(pagina, x, y));
  const tiradores = tiradoresDe(a);
  const conPuntos = puntos.length > 0 && tiradores !== 'esquinas';
  const nodo = useRef<SVGGElement>(null);
  // Elegido desde la lista, o recién vuelto a cargar: el teclado sigue en él, o en el que ya
  // estaba si los han elegido a la vez.
  useEffect(() => {
    if (elegido && !document.activeElement?.closest('[data-comentario][aria-pressed="true"]'))
      nodo.current?.focus({ preventScroll: true });
  }, [elegido]);
  /** Cómo queda con lo arrastrado. */
  const conArrastre = (x: Arrastre | null): { caja: Caja; puntos: [number, number][] } => {
    if (!x) return { caja, puntos };
    if (x.tirador >= 0 && conPuntos)
      return {
        caja,
        puntos: puntos.map(([px, py], i) => (i === x.tirador ? [px + x.dx, py + x.dy] : [px, py])),
      };
    const nueva =
      x.tirador >= 0
        ? estirar(caja, x.tirador, x.dx, x.dy, a.tipo === 'Stamp')
        : mover(pagina, caja, x.dx, x.dy);
    const [ddx, ddy] = [nueva.x - caja.x, nueva.y - caja.y];
    return { caja: nueva, puntos: puntos.map(([px, py]) => [px + ddx, py + ddy]) };
  };
  const fijo = a.bloqueado === true || p.trabajando;
  const quieto = fijo || vaConSuTexto(a);
  const suyo = useCajaMovil({
    zoom,
    elegido,
    quieto,
    seEstira: tiradores === 'esquinas',
    seAjusta: {
      pagina: pagina.numero,
      entero: conPuntos ? puntos : esquinasDe(caja),
      tiradores: conPuntos ? puntos : esquinasDe(caja),
    },
    onElegir: () => p.onElegir(a.cual),
    onSoltar: (x) => {
      const q = conArrastre(x);
      return p.onCambiar([
        x.tirador >= 0 && conPuntos
          ? { indice: a.cual, puntos: q.puntos.map(([px, py]) => aPDF(pagina, px, py)) }
          : { indice: a.cual, rect: rectEnPDF(pagina, q.caja) },
      ]);
    },
  });
  const { arrastre, agarre, conFlechas } = juntos ?? suyo;
  const varios = useVista()?.varios === true;
  const alPulsar = (e: KeyboardEvent) => {
    if (conFlechas(e)) {
      // Ya se ha movido.
    } else if (e.key === 'Enter' || e.key === ' ') {
      const suma = e.shiftKey || varios;
      if (elegido && !juntos && !suma) p.onEscribir();
      else p.onElegir(a.cual, suma);
    } else if ((e.key === 'Delete' || e.key === 'Backspace') && elegido && !fijo) {
      p.onBorrar(p.elegidos);
    } else if (e.key === 'Escape' && elegido) {
      p.onElegir(null);
    } else return;
    e.preventDefault();
    e.stopPropagation(); // las flechas pasarían de página
  };

  const q = conArrastre(arrastre);
  const nombre = t(claveDeTipo(a.tipo)) + (a.texto ? `: ${a.texto}` : '');
  const linea = q.puntos.map((c) => c.join(',')).join(' ');
  const figura = {
    fill: 'none',
    stroke: elegido ? 'var(--color-accent)' : 'transparent',
    'stroke-dasharray': elegido ? '4 3' : undefined,
    'stroke-width': elegido ? 1.2 / zoom : 0,
  };
  // Lo que se pulsa: el borde de una figura, y lo demás entero.
  const soloBorde = !elegido && (a.tipo === 'Square' || a.tipo === 'Circle');
  const mango = {
    fill: soloBorde || conPuntos ? 'none' : 'transparent',
    stroke: 'transparent',
    'stroke-width': Math.max(12 / zoom, a.grosor ?? 0),
    'pointer-events': soloBorde || conPuntos ? 'stroke' : 'all',
    ...agarre(-1),
    onPointerDown: (e: PointerEvent) => {
      const solo = !e.shiftKey && (elegido || !varios);
      const conOtros = !elegido && p.grupo.length > 1;
      if (solo && !conOtros) {
        agarre(-1).onPointerDown(e);
        return;
      }
      e.stopPropagation();
      if (!solo) {
        if (e.shiftKey) p.onElegir(a.cual, true);
        return;
      }
      p.onElegir(a.cual);
      // Con el ratón se cogen a la primera, y se mueven todos.
      if (e.pointerType !== 'touch' && !p.trabajando && !p.grupo.some(noSeMueve)) p.onCogerGrupo(e);
    },
    // Al soltar: arrastrar sigue desplazando el documento, o moviendo los elegidos.
    onClick: (e: MouseEvent) => varios && !e.shiftKey && !arrastre && p.onElegir(a.cual, true),
    style: {
      cursor: elegido && !quieto ? 'move' : 'pointer',
      touchAction: elegido ? 'none' : undefined,
    },
  };
  const rect = { x: q.caja.x, y: q.caja.y, width: q.caja.ancho, height: q.caja.alto };
  const asas: [number, number][] =
    !elegido || juntos || fijo || tiradores === 'nada'
      ? []
      : conPuntos
        ? q.puntos
        : esquinasDe(q.caja);
  return (
    <g
      ref={nodo}
      role="button"
      // En minúsculas: en un SVG el atributo se escribe tal cual, y `tabIndex` no existe.
      tabindex={0}
      aria-label={nombre}
      aria-pressed={elegido}
      aria-describedby={elegido && !quieto ? TECLAS : undefined}
      class="sytue-focus-ring-inner outline-none focus-visible:[&>[data-marco]]:stroke-[var(--color-accent)] focus-visible:[&>[data-marco]]:[stroke-width:1.5]"
      onKeyDown={alPulsar}
      data-comentario={a.cual}
      data-se-elige
    >
      <title>{nombre}</title>
      {conPuntos ? (
        <>
          <polyline data-marco points={linea} {...figura} />
          <polyline points={linea} {...mango} />
        </>
      ) : (
        <>
          <rect data-marco {...rect} {...figura} />
          <rect {...rect} {...mango} />
        </>
      )}
      <Tiradores puntos={asas} zoom={zoom} esquinas={!conPuntos} agarre={agarre} />
    </g>
  );
}

/** Lo que se les puede hacer a los elegidos, junto a ellos. */
function Opciones(
  p: Props & {
    vistos: readonly ComentarioDePagina[];
    /** Con quién va el primero. */
    grupo: readonly ComentarioDePagina[];
    /** La que los abarca a todos. */
    caja: Caja;
    escribiendo: boolean;
    onEscribir: (si: boolean) => void;
    onAcomodar: (como: Acomodo) => void;
  },
) {
  const { vistos, pagina, t } = p;
  const a = vistos[0]!;
  const fijo = vistos.some((x) => x.bloqueado) || p.trabajando;
  const cambiar = (cambio: CambioDeComentario) =>
    p.onCambiar(vistos.map((x) => ({ indice: x.cual, ...cambio })));
  const enBytes = (color: readonly number[] | undefined) =>
    color?.map((v) => Math.round(v * 255)).join();
  // De varios se enseña lo que tienen todos igual.
  const actual = vistos.every((x) => enBytes(x.color) === enBytes(a.color))
    ? enBytes(a.color)
    : undefined;
  const grosores = vistos.map((x) => x.grosor ?? 0);
  const grosor = grosores.every((g) => g === grosores[0]) ? grosores[0]! : '';
  const agrupados =
    p.grupo.length === vistos.length && vistos.every((x) => p.grupo.some((y) => y.cual === x.cual));
  // El reemplazo de un texto ya son dos que van juntos.
  const reemplaza = vistos.some(
    (x) => x.tipo === 'Caret' && p.comentarios.some((y) => y.grupo && y.respuesta_a === x.cual),
  );
  const botones = () => (
    <>
      {vistos.length === 1 && (
        <button
          type="button"
          disabled={p.trabajando}
          class={BOTON_EN_PAGINA}
          onClick={() => p.onEscribir(true)}
        >
          {t('pdf.comment.edit')}
        </button>
      )}
      {!vistos.some(noSeMueve) && (
        <MenuDeAcomodo
          t={t}
          grupos={ACOMODOS_SIN_IGUALAR}
          cuantas={vistos.length}
          quieto={p.trabajando}
          onAcomodar={p.onAcomodar}
        />
      )}
      {vistos.length > 1 && (agrupados || !reemplaza) && (
        <button
          type="button"
          disabled={fijo}
          class={BOTON_EN_PAGINA}
          onClick={() => void p.onCambiar(agrupados ? alDesagrupar(vistos) : alAgrupar(vistos))}
        >
          {t(agrupados ? 'slides.ungroup' : 'slides.group')}
        </button>
      )}
      {!vistos.some((x) => x.tipo === 'Stamp') &&
        COLORES.map((x) => {
          const suyo = actual === enBytes(colorARGB(x.valor));
          return (
            <button
              key={x.valor}
              type="button"
              disabled={fijo}
              title={t(x.clave)}
              aria-label={t(x.clave)}
              aria-pressed={suyo}
              onClick={() => void cambiar({ color: colorARGB(x.valor) })}
              class="sytue-focus-ring grid h-6 w-6 place-items-center rounded-full disabled:opacity-40 pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
            >
              <span
                aria-hidden="true"
                class={cx(
                  'block h-5 w-5 rounded-full border',
                  suyo ? 'border-text scale-110' : 'border-border',
                )}
                style={{ backgroundColor: x.valor }}
              />
            </button>
          );
        })}
      {vistos.every((x) => llevaLinea(x) && !esTexto(x) && x.grosor) && (
        <select
          disabled={fijo}
          value={String(grosor)}
          aria-label={t('pdf.thickness')}
          title={t('pdf.thickness')}
          onChange={(e) => {
            const sel = e.currentTarget;
            const anterior = String(grosor);
            void cambiar({ grosor: Number(sel.value) }).then((ok) => {
              if (!ok) sel.value = anterior;
            });
          }}
          class="border-border bg-surface text-text sytue-focus-ring rounded border px-1 py-0.5 text-xs disabled:opacity-40"
        >
          {grosor === '' && <option value="" hidden />}
          {[...new Set([1, 2, 3, 4, 6, 8, 12, ...grosores])]
            .sort((x, y) => x - y)
            .map((g) => (
              <option key={g} value={String(g)}>
                {String(Math.round(g * 10) / 10)}
              </option>
            ))}
        </select>
      )}
      <PropiedadesDeComentarios
        t={t}
        vistos={vistos}
        trabajando={p.trabajando}
        onCambiar={p.onCambiar}
      />
      <ElegirVarios t={t} />
      <button
        type="button"
        disabled={fijo}
        class={cx(BOTON_EN_PAGINA, 'text-danger-text')}
        onClick={() => p.onBorrar(p.elegidos)}
      >
        {t('pdf.comments.delete')}
      </button>
    </>
  );
  return (
    <JuntoALaCaja
      pagina={pagina}
      zoom={p.zoom}
      caja={p.caja}
      barra={p.escribiendo ? undefined : t('pdf.comment.options')}
    >
      <p id={TECLAS} class="sr-only">
        {t('pdf.comment.keys')}
      </p>
      {p.escribiendo ? (
        <TextoDeComentario
          t={t}
          texto={a.texto ?? ''}
          trabajando={p.trabajando}
          onCerrar={() => p.onEscribir(false)}
          onGuardar={(texto) => void cambiar({ texto }).then((ok) => ok && p.onEscribir(false))}
        />
      ) : (
        botones()
      )}
    </JuntoALaCaja>
  );
}

/** Corregir lo que dice un comentario, en la página o en la lista. */
export function TextoDeComentario({
  t,
  texto,
  trabajando,
  onGuardar,
  onCerrar,
}: {
  t: ReturnType<typeof docsT>;
  texto: string;
  trabajando: boolean;
  onGuardar: (texto: string) => void;
  onCerrar: () => void;
}) {
  const [nuevo, setNuevo] = useState(texto);
  const campo = useRef<HTMLTextAreaElement>(null);
  useLayoutEffect(() => campo.current?.focus({ preventScroll: true }), []);
  return (
    <form
      class="mt-0.5 flex w-64 max-w-full flex-col gap-1"
      onSubmit={(e) => {
        e.preventDefault();
        onGuardar(nuevo);
      }}
    >
      <textarea
        ref={campo}
        rows={3}
        value={nuevo}
        onInput={(e) => setNuevo((e.target as HTMLTextAreaElement).value)}
        onKeyDown={(e) => {
          if (e.key !== 'Escape') return;
          e.preventDefault();
          e.stopPropagation(); // Escape cierra esto, no la herramienta ni el panel
          onCerrar();
        }}
        aria-label={t('pdf.comment.text')}
        class="border-border bg-surface text-text sytue-focus-ring rounded border px-1.5 py-1 text-xs"
      />
      <div class="flex gap-1">
        <button
          type="submit"
          disabled={trabajando || nuevo === texto}
          class="bg-primary sytue-focus-ring text-2xs rounded px-2 py-1 font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
        >
          {t('pdf.apply')}
        </button>
        <button
          type="button"
          onClick={onCerrar}
          class="text-text-muted sytue-focus-ring text-2xs rounded px-2 py-1"
        >
          {t('pdf.cancel')}
        </button>
      </div>
    </form>
  );
}
