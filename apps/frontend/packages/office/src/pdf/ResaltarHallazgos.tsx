/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo buscado, marcado sobre la hoja, con siguiente y anterior. Las zonas las da el motor
 * (`buscar-zonas`), que recorre el documento entero: se piden cuando se deja de escribir y
 * no en cada tecla. La lista de debajo es esa misma. Fyne: `hallazgos.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { Checkbox, Icon, useUltimo } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { AnotacionLeida, Contenido } from './api';
import { peticionDe, seBusca, type Busqueda } from './busqueda';
import type { ZonaEncontrada, ZonasEncontradas } from './censurarBusqueda';
import { useNombreDePagina } from './rotulos';
import { claveDeTipo } from './tipos';
import { useVista, type VistaPdf } from './vista';
import { primerHallazgo } from './visor';

export const ESPERA_AL_ESCRIBIR = 500;

/** Los que se enseñan a la vez: el tramo de la lista donde está el que se mira. */
export const MAX_RESULTADOS = 300;

/** Está en un comentario, o lo ha escrito uno encima de la página. */
const enUnComentario = (h: ZonaEncontrada, puestos: readonly AnotacionLeida[]): boolean =>
  h.comentario !== undefined ||
  puestos.some(
    (a) =>
      a.tipo === 'FreeText' &&
      a.pagina === h.pagina &&
      h.zonas.some(
        (z) => z[0] < a.rect[2] && a.rect[0] < z[2] && z[1] < a.rect[3] && a.rect[1] < z[3],
      ),
  );

/** Mira ese hallazgo. Un marcador puede no llevar a ninguna página. */
function irA(vista: VistaPdf, cual: number, onIrA: (n: number) => void): void {
  const { lista } = vista.hallazgos;
  vista.setHallazgos({ lista, cual });
  if (lista[cual]!.encima) vista.setSinComentarios(false);
  if (lista[cual]!.pagina >= 0) onIrA(lista[cual]!.pagina + 1);
}

/** Cómo se busca: las casillas del buscador y las de varios documentos. */
export function OpcionesDeBusqueda({
  t,
  busqueda,
  onBusqueda,
}: {
  t: DocsT;
  busqueda: Busqueda;
  onBusqueda: (b: Busqueda) => void;
}) {
  const casilla = (que: 'exacta' | 'entera' | 'comentarios' | 'marcadores', clave: DocsKey) => (
    <label class="text-text-muted text-2xs flex min-h-[24px] items-center gap-2 pointer-coarse:min-h-[max(44px,2.75rem)]">
      <Checkbox
        checked={busqueda[que]}
        onChange={(e) =>
          onBusqueda({ ...busqueda, [que]: e.currentTarget.checked, cual: undefined })
        }
      />
      {t(clave)}
    </label>
  );
  return (
    <>
      {casilla('exacta', 'find.matchCase')}
      {casilla('entera', 'pdf.redactSearch.word')}
      {casilla('comentarios', 'pdf.search.comments')}
      {casilla('marcadores', 'pdf.search.bookmarks')}
    </>
  );
}

export function ResaltarHallazgos({
  t,
  busqueda,
  onBusqueda,
  buscar,
  contenido,
  paginaActual,
  onIrA,
}: {
  t: DocsT;
  busqueda: Busqueda;
  onBusqueda: (b: Busqueda) => void;
  /** Si cambia el documento se vuelve a buscar, sin moverse de donde se está. */
  contenido: Contenido;
  buscar: (busqueda: Record<string, unknown>) => Promise<ZonasEncontradas>;
  paginaActual: number;
  onIrA: (n: number) => void;
}) {
  const vista = useVista();
  const [estado, setEstado] = useState<'' | 'buscando' | 'fallo'>('');
  const [hayMas, setHayMas] = useState(false);
  const actual = useUltimo(paginaActual);
  const pedir = useUltimo(buscar);
  const llevar = useUltimo(onIrA);
  const mirado = useUltimo(vista?.hallazgos.cual ?? 0);
  const buscadoEn = useRef(contenido);
  const poner = vista?.setHallazgos;

  useEffect(() => {
    if (!poner) return;
    const quieto = buscadoEn.current !== contenido;
    buscadoEn.current = contenido;
    const era = mirado.current;
    poner({ lista: [], cual: 0 });
    setHayMas(false);
    setEstado('');
    if (!seBusca(busqueda)) return;
    let vivo = true;
    const { cual: pedido } = busqueda;
    const buscarlo = () => {
      setEstado('buscando');
      pedir
        .current(peticionDe(busqueda))
        .then((r) => {
          if (!vivo) return;
          const puestos = contenido.anotaciones ?? [];
          const lista = (r.coincidencias ?? []).map((h) => ({
            ...h,
            encima: enUnComentario(h, puestos),
          }));
          const ese = quieto ? era : pedido;
          const cual =
            ese === undefined
              ? primerHallazgo(lista, actual.current)
              : Math.max(0, Math.min(ese, lista.length - 1));
          poner({ lista, cual, quieto });
          const pagina = lista[cual]?.pagina ?? -1;
          if (pedido !== undefined && !quieto && pagina >= 0) llevar.current(pagina + 1);
          setHayMas(r.hay_mas === true);
          setEstado('');
        })
        .catch(() => {
          if (vivo) setEstado('fallo');
        });
    };
    const reloj = setTimeout(buscarlo, pedido === undefined ? ESPERA_AL_ESCRIBIR : 0);
    return () => {
      vivo = false;
      clearTimeout(reloj);
    };
  }, [busqueda, contenido, poner, pedir, llevar, actual, mirado]);
  // Al cerrar el buscador, la hoja queda limpia.
  useEffect(() => () => poner?.({ lista: [], cual: 0 }), [poner]);

  if (!vista) return null;
  const { lista, cual } = vista.hallazgos;
  const mover = (paso: number) => irA(vista, (cual + paso + lista.length) % lista.length, onIrA);
  vista.acciones.current.hallazgoSiguiente = () => lista.length > 0 && mover(1);
  vista.acciones.current.hallazgoAnterior = () => lista.length > 0 && mover(-1);

  const boton = (paso: number) => (
    <button
      type="button"
      title={t(paso > 0 ? 'find.next' : 'find.previous')}
      aria-label={t(paso > 0 ? 'find.next' : 'find.previous')}
      disabled={lista.length === 0}
      onClick={() => mover(paso)}
      class="sytue-focus-ring rounded-control hover:bg-bg-subtle text-text grid h-7 w-7 place-items-center disabled:opacity-40"
    >
      <Icon name={paso > 0 ? 'chevronDown' : 'chevronUp'} size={16} />
    </button>
  );
  return (
    <div class="flex flex-col gap-1.5">
      <OpcionesDeBusqueda t={t} busqueda={busqueda} onBusqueda={onBusqueda} />
      {seBusca(busqueda) && (
        <div class="flex items-center justify-between gap-2">
          <span class="text-text-muted text-2xs tabular-nums" role="status">
            {estado === 'buscando'
              ? t('pdf.search.working')
              : estado === 'fallo'
                ? t('pdf.search.failed')
                : lista.length === 0
                  ? t('find.noMatches')
                  : t('find.position', { index: cual + 1, total: lista.length })}
          </span>
          <span class="flex">
            {boton(-1)}
            {boton(1)}
          </span>
        </div>
      )}
      {hayMas && <p class="text-text-subtle text-2xs">{t('pdf.search.more')}</p>}
    </div>
  );
}

/** Las letras que se dejan ver delante: con más, lo encontrado se iría a la segunda línea. */
const LETRAS_POR_DELANTE = 24;

/** Lo de antes de lo encontrado, acortado por una palabra. */
export function loDeAntes(antes: string): string {
  const letras = Array.from(antes);
  if (letras.length <= LETRAS_POR_DELANTE) return antes;
  const final = letras.slice(-LETRAS_POR_DELANTE).join('');
  return `…${final.slice(final.indexOf(' ') + 1)}`;
}

/** Lo que se lee de un hallazgo: dónde está y lo que lo rodea. */
export function TextoDeHallazgo({
  donde,
  hallazgo: h,
}: {
  donde: (string | false | undefined)[];
  hallazgo: Pick<ZonaEncontrada, 'antes' | 'texto' | 'despues'>;
}) {
  return (
    <>
      <span class="text-text-subtle text-2xs block tabular-nums">
        {donde.filter(Boolean).join(' · ')}
      </span>
      <span class="text-text line-clamp-2 block text-xs break-words">
        {loDeAntes(h.antes ?? '')}
        <mark class="sytue-resalte">{h.texto}</mark>
        {h.despues}
      </span>
    </>
  );
}

/** Lo encontrado, uno por fila. Pulsar una va a él. */
export function ListaDeHallazgos({
  t,
  anotaciones,
  onIrA,
}: {
  t: DocsT;
  anotaciones: readonly AnotacionLeida[];
  onIrA: (n: number) => void;
}) {
  const vista = useVista();
  const nombre = useNombreDePagina();
  if (!vista || vista.hallazgos.lista.length === 0) return null;
  const { lista, cual } = vista.hallazgos;
  const desde = cual - (cual % MAX_RESULTADOS);
  const tramo = lista.slice(desde, desde + MAX_RESULTADOS);
  const donde = (h: ZonaEncontrada) => {
    const comentario = h.comentario === undefined ? undefined : anotaciones[h.comentario];
    return [
      h.pagina >= 0 && t('pdf.page.n', { n: nombre(h.pagina + 1) }),
      h.marcador !== undefined && t('pdf.panel.outline'),
      comentario && t(claveDeTipo(comentario.tipo)),
    ];
  };
  return (
    <>
      <ul class="m-0 flex list-none flex-col gap-1 p-0" data-resultados>
        {tramo.map((h, i) => (
          <li key={desde + i}>
            <button
              type="button"
              aria-current={desde + i === cual}
              onClick={() => irA(vista, desde + i, onIrA)}
              class={`sytue-focus-ring w-full rounded-md p-1.5 text-left ${desde + i === cual ? 'bg-selected' : 'hover:bg-bg-subtle'}`}
            >
              <TextoDeHallazgo donde={donde(h)} hallazgo={h} />
            </button>
          </li>
        ))}
      </ul>
      {tramo.length < lista.length && (
        <p class="text-text-subtle text-2xs">
          {t('pdf.comments.showing', { n: String(tramo.length), total: String(lista.length) })}
        </p>
      )}
    </>
  );
}
