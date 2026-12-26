/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Accesibilidad» de un PDF: si está etiquetado, lo que le falta a quien lo lee sin
 * verlo y en qué orden lo oye, y cómo se corrige. Todo se puede hacer desde aquí con el
 * teclado: lo que se ve en la página (`EtiquetasEnPagina.tsx`) acompaña.
 */
import {
  Button,
  Checkbox,
  confirmarEnEditor,
  cx,
  Icon,
  IconButton,
  Spinner,
  VirtualList,
  type VirtualListHandle,
} from '@sytue/ui';
import { useEffect, useId, useMemo, useRef, useState } from 'preact/hooks';
import { Hallazgo } from '../components/Hallazgo';
import type { docsT } from '../i18n';
import {
  haciaDonde,
  nombreDeTipo,
  padreDe,
  PROBLEMAS,
  puedeSerAdorno,
  queDice,
  seDescribe,
  siguienteSinDescribir,
  tiposPara,
  useDe,
  type Accesibilidad,
  type ElementoAccesible,
  type EstadoDeEtiquetas,
  type InformeDeAccesibilidad,
  type ProblemaAccesible,
} from './accesibilidad';
import { idiomasDeDocumento } from './ocr';
import { useNombreDePagina } from './rotulos';

type T = ReturnType<typeof docsT>;

export interface AccesibilidadEnPantalla {
  acc: Accesibilidad;
  /** El documento no se deja cambiar: se ve todo y no se toca nada. */
  soloLectura: boolean;
  /** Abre lo de reconocer el texto. Sin ella (la bóveda), no se ofrece. */
  onReconocer?: (() => void) | undefined;
}

const CONTROL =
  'border-border bg-surface text-text sytue-focus-ring w-full rounded border px-1.5 py-1 text-xs disabled:opacity-60 pointer-coarse:min-h-[max(44px,2.75rem)]';
/** Los sitios de un problema que se enseñan: un documento puede tener miles. */
const SITIOS = 200;
/** Lo que baja o sube la lista con AvPág y RePág. */
const DE_UNA_VEZ = 10;

export function PanelDeAccesibilidad(
  p: AccesibilidadEnPantalla & { locale: string; onIrA: (pagina: number) => void; t: T },
) {
  const { acc, soloLectura, t } = p;
  const estado = useDe(acc, (e) => e);
  const { informe, elegido, leyendo, visita, fallo } = estado;
  const lista = useRef<HTMLDivElement>(null);
  const descripcion = useRef<HTMLTextAreaElement>(null);
  const aDescribir = useRef(false);
  useEffect(() => {
    if (aDescribir.current) descripcion.current?.focus();
    aDescribir.current = false;
  }, [visita]);

  const falta = useMemo(
    () => informe && siguienteSinDescribir(informe, elegido?.id ?? null, acc.escrito().alt),
    [informe, elegido, acc],
  );

  if (!informe) {
    return fallo ? (
      <NoLeido acc={acc} fallo={fallo} t={t} />
    ) : (
      <p role="status" class="text-text-muted flex items-center gap-2 p-2 text-xs">
        <Spinner size={14} />
        {t('pdf.ai.working')}
      </p>
    );
  }
  return (
    <div class="relative flex h-full min-h-0 flex-col gap-2" aria-busy={leyendo}>
      {leyendo && (
        <span role="status" class="absolute top-0 right-0 z-10">
          <Spinner size={14} />
          <span class="sr-only">{t('pdf.ai.working')}</span>
        </span>
      )}
      <div ref={lista} class="flex min-h-0 flex-1 flex-col gap-4 overflow-auto">
        {fallo && <NoLeido acc={acc} fallo={fallo} t={t} />}
        <Estado {...p} informe={informe} etiquetando={estado.etiquetando} />
        <LoQueFalta
          {...p}
          informe={informe}
          onElegir={(e) => {
            aDescribir.current = seDescribe(e);
            acc.elegir(e.id);
          }}
        />
        {informe.elementos.length > 0 && (
          <Orden
            acc={acc}
            estado={estado}
            elementos={informe.elementos}
            soloLectura={soloLectura}
            enLista={lista}
            t={t}
          />
        )}
      </div>
      {(elegido || (falta && !soloLectura)) && (
        <div class="border-border flex max-h-[60%] shrink-0 flex-col gap-2 overflow-auto border-t pt-2">
          {elegido && (
            <Elegido
              acc={acc}
              e={elegido}
              informe={informe}
              moviendo={estado.moviendo}
              soloLectura={soloLectura}
              descripcion={descripcion}
              t={t}
            />
          )}
          {falta && !soloLectura && (
            <Button
              size="xs"
              variant="secondary"
              onClick={() => {
                aDescribir.current = true;
                acc.siguiente();
              }}
            >
              {t('pdf.access.next')}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}

function NoLeido({ acc, fallo, t }: { acc: Accesibilidad; fallo: string; t: T }) {
  return (
    <div role="alert" class="text-danger-text flex flex-col items-start gap-2 text-xs">
      {fallo}
      <Button size="xs" variant="secondary" onClick={() => void acc.releer()}>
        {t('pdf.retry')}
      </Button>
    </div>
  );
}

/** Si está etiquetado, y el título y el idioma que declara. */
function Estado({
  acc,
  informe,
  etiquetando,
  soloLectura,
  locale,
  t,
}: AccesibilidadEnPantalla & {
  informe: InformeDeAccesibilidad;
  etiquetando: boolean;
  locale: string;
  t: T;
}) {
  const id = useId();
  const [nuevo, setNuevo] = useState(informe.idioma || locale);
  const idiomas = useMemo(() => idiomasDeDocumento(informe.idioma), [informe.idioma]);
  const { etiquetado } = informe;
  const escrito = acc.escrito();
  const idioma = etiquetado ? (escrito.idioma ?? informe.idioma) : nuevo;
  const etiquetar = async () => {
    if (
      etiquetado &&
      !(await confirmarEnEditor({
        mensaje: t('pdf.access.retagAsk'),
        confirmLabel: t('pdf.access.retag'),
        tone: 'danger',
      }))
    )
      return;
    await acc.etiquetar(idioma || locale, etiquetado);
  };
  return (
    <section class="flex flex-col gap-2" aria-label={t('accessibility.title')}>
      {!etiquetado && <p class="text-text text-xs">{t('pdf.archive.noStructure')}</p>}
      {etiquetado && (
        <div>
          <label for={`${id}titulo`} class="text-text-muted text-xs">
            {t('pdf.meta.field.title')}
          </label>
          <input
            id={`${id}titulo`}
            data-campo="titulo"
            type="text"
            autoComplete="off"
            readOnly={soloLectura}
            value={escrito.titulo ?? informe.titulo}
            onInput={(e) => acc.escribir('titulo', e.currentTarget.value)}
            onBlur={() => void acc.guardar()}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void acc.guardar();
            }}
            class={CONTROL}
          />
        </div>
      )}
      {(etiquetado || !soloLectura) && (
        <div>
          <label for={`${id}idioma`} class="text-text-muted text-xs">
            {t('pdf.tools.ocr.languages')}
          </label>
          <select
            id={`${id}idioma`}
            data-campo="idioma"
            disabled={soloLectura}
            value={idioma}
            onChange={(e) => {
              if (etiquetado) acc.escribir('idioma', e.currentTarget.value);
              else setNuevo(e.currentTarget.value);
            }}
            onBlur={() => void acc.guardar()}
            class={CONTROL}
          >
            {idioma === '' && <option value="">—</option>}
            {idiomas.map((x) => (
              <option key={x.codigo} value={x.codigo}>
                {x.nombre}
              </option>
            ))}
          </select>
        </div>
      )}
      {!soloLectura && (
        <div class="flex flex-col gap-1">
          <Button
            size="xs"
            variant={etiquetado ? 'secondary' : 'primary'}
            loading={etiquetando}
            onClick={() => void etiquetar()}
          >
            {t(etiquetado ? 'pdf.access.retag' : 'pdf.access.tag')}
          </Button>
          {!etiquetado && <p class="text-text-muted text-xs">{t('pdf.access.tagHelp')}</p>}
        </div>
      )}
    </section>
  );
}

/** Los problemas, juntos los que son iguales. */
function LoQueFalta({
  acc,
  informe,
  soloLectura,
  onReconocer,
  onElegir,
  onIrA,
  t,
}: AccesibilidadEnPantalla & {
  informe: InformeDeAccesibilidad;
  onElegir: (e: ElementoAccesible) => void;
  onIrA: (pagina: number) => void;
  t: T;
}) {
  const nombre = useNombreDePagina();
  const [abiertos, setAbiertos] = useState<ReadonlySet<string>>(new Set());
  const caja = useRef<HTMLDivElement>(null);
  const puestos = useMemo(
    () => new Map(informe.elementos.map((e, i) => [e.id, i])),
    [informe.elementos],
  );
  const grupos = useMemo(() => {
    const de = new Map<string, ProblemaAccesible[]>();
    for (const x of informe.problemas) de.set(x.codigo, [...(de.get(x.codigo) ?? []), x]);
    return Object.entries(PROBLEMAS).flatMap(([codigo, clave]) => {
      const suyos = de.get(codigo);
      if (!suyos) return [];
      // Con título, lo que falta es decir que se anuncie.
      const sinAnunciar = codigo === 'sinTitulo' && informe.titulo !== '';
      return [{ codigo, clave: sinAnunciar ? 'pdf.access.titleHidden' : clave, suyos } as const];
    });
  }, [informe.problemas, informe.titulo]);

  const enElPanel = (campo: string) =>
    caja.current?.parentElement?.querySelector<HTMLElement>(`[data-campo="${campo}"]`)?.focus();
  const corregir = (codigo: string): { rotulo: string; hacer: () => void } | null => {
    if (codigo === 'paginaSinTexto' && onReconocer && !soloLectura)
      return { rotulo: t('pdf.tools.ocr'), hacer: onReconocer };
    if (!informe.etiquetado || soloLectura) return null;
    if (codigo === 'sinIdioma')
      return { rotulo: t('pdf.tools.ocr.languages'), hacer: () => enElPanel('idioma') };
    if (codigo !== 'sinTitulo') return null;
    // Con título, lo que falta es decir que se anuncie.
    return informe.titulo
      ? { rotulo: t('pdf.apply'), hacer: () => void acc.anunciarTitulo() }
      : { rotulo: t('pdf.meta.field.title'), hacer: () => enElPanel('titulo') };
  };

  return (
    <div ref={caja} class="flex flex-col gap-2">
      {grupos.length === 0 && informe.etiquetado && (
        <p class="text-success-text flex items-start gap-1.5 text-xs">
          <Icon name="check" size={14} />
          {t('accessibility.ok')}
        </p>
      )}
      <ul class="m-0 flex list-none flex-col gap-1 p-0">
        {grupos.map(({ codigo, clave, suyos }) => {
          const abierto = abiertos.has(codigo);
          const sitios = suyos.filter((x) => x.pagina >= 0 || x.elemento !== undefined);
          const arreglo = corregir(codigo);
          return (
            <li key={codigo} data-problema={codigo}>
              {sitios.length === 0 ? (
                <p class="text-text flex items-start gap-1.5 py-1 text-xs">
                  <Icon name="warning" size={14} class="text-warning-text shrink-0" />
                  {t(clave)}
                </p>
              ) : (
                <button
                  type="button"
                  aria-expanded={abierto}
                  onClick={() =>
                    setAbiertos((x) => {
                      const y = new Set(x);
                      if (!y.delete(codigo)) y.add(codigo);
                      return y;
                    })
                  }
                  class="text-text hover:bg-bg-subtle sytue-focus-ring-inner flex w-full items-start gap-1.5 rounded-sm py-1 text-left text-xs pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:items-center"
                >
                  <Icon name="warning" size={14} class="text-warning-text shrink-0" />
                  <span class="min-w-0 flex-1">{t(clave)}</span>
                  <span class="text-text-muted shrink-0 tabular-nums">{sitios.length}</span>
                  <Icon
                    name="chevronRight"
                    size={14}
                    class={cx('shrink-0', abierto && 'rotate-90')}
                  />
                </button>
              )}
              {arreglo && (
                <button
                  type="button"
                  onClick={arreglo.hacer}
                  class="text-accent-text sytue-focus-ring ml-5 rounded text-left text-xs underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                >
                  {arreglo.rotulo}
                </button>
              )}
              {abierto && (
                <ul class="m-0 ml-3 flex list-none flex-col p-0">
                  {sitios.slice(0, SITIOS).map((x, k) => {
                    const i = puestos.get(x.elemento ?? '') ?? -1;
                    const e = informe.elementos[i];
                    const dice = queDice(informe.elementos, i);
                    return (
                      <Hallazgo
                        key={k}
                        detalle={
                          codigo === 'tituloSaltado' ? nombreDeTipo(x.detalle ?? '', t) : x.detalle
                        }
                        onIr={() => (e ? onElegir(e) : onIrA(x.pagina + 1))}
                      >
                        {[x.pagina >= 0 ? t('pdf.page.n', { n: nombre(x.pagina + 1) }) : '', dice]
                          .filter(Boolean)
                          .join(' · ') || t(clave)}
                      </Hallazgo>
                    );
                  })}
                  {sitios.length > SITIOS && (
                    <li class="text-text-muted px-2 py-1 text-xs">
                      {t('pdf.access.many', { count: SITIOS })}
                    </li>
                  )}
                </ul>
              )}
            </li>
          );
        })}
      </ul>
      <p class="text-text-muted text-xs">{t('pdf.access.byHand')}</p>
    </div>
  );
}

/** Los elementos en el orden en que se leen. */
function Orden({
  acc,
  estado: { elegido, visita, moviendo, informe, bloques },
  elementos,
  soloLectura,
  enLista,
  t,
}: {
  acc: Accesibilidad;
  estado: EstadoDeEtiquetas;
  elementos: readonly ElementoAccesible[];
  soloLectura: boolean;
  /** Lo que se desplaza con ella. */
  enLista: { current: HTMLDivElement | null };
  t: T;
}) {
  const base = useId();
  const mando = useRef<VirtualListHandle>(null);
  const i = elegido ? elementos.indexOf(elegido) : -1;
  const hermanos = useMemo(() => {
    const de = new Map<string, number>();
    for (const e of elementos) de.set(padreDe(e.id), (de.get(padreDe(e.id)) ?? 0) + 1);
    return de;
  }, [elementos]);
  const clave = useMemo(() => (k: number) => elementos[k]?.id ?? k, [elementos]);
  useEffect(() => {
    if (i >= 0) mando.current?.scrollToIndex(i, { align: 'auto' });
  }, [i, visita]);

  const escrito = acc.escrito();
  const alTeclear = (e: KeyboardEvent) => {
    if (e.ctrlKey || e.metaKey || e.shiftKey) return;
    if (e.altKey) {
      const sentido = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0;
      if (sentido === 0) return;
      e.preventDefault();
      if (!soloLectura && elegido) void acc.mover(sentido);
      return;
    }
    const de = elegido?.id ?? '';
    const a: Record<string, () => number> = {
      ArrowDown: () => i + 1,
      ArrowUp: () => i - 1,
      PageDown: () => i + DE_UNA_VEZ,
      PageUp: () => i - DE_UNA_VEZ,
      Home: () => 0,
      End: () => elementos.length - 1,
      // Al que lo lleva, y al primero de los que lleva.
      ArrowLeft: () => elementos.findIndex((x) => x.id === padreDe(de)),
      ArrowRight: () => ((elementos[i + 1]?.prof ?? 0) > (elementos[i]?.prof ?? 0) ? i + 1 : -1),
    };
    const ir = a[e.key]?.();
    if (ir === undefined) return;
    e.preventDefault();
    if (ir < 0 && !['ArrowUp', 'PageUp'].includes(e.key)) return;
    const suyo = elementos[Math.min(Math.max(ir, 0), elementos.length - 1)];
    if (suyo) acc.elegir(suyo.id);
  };

  return (
    <section class="flex flex-col gap-1" aria-label={t('pdf.access.order')}>
      <h3 class="text-text text-xs font-semibold">{t('pdf.access.order')}</h3>
      <Checkbox
        label={t('pdf.access.show')}
        checked={bloques !== null}
        onChange={(e) => acc.ponerCajas(e.currentTarget.checked)}
        class="text-xs"
      />
      {informe?.recortado && (
        <p class="text-text-muted text-xs">{t('pdf.access.many', { count: elementos.length })}</p>
      )}
      <VirtualList
        items={elementos}
        estimateSize={28}
        overscan={12}
        getItemKey={clave}
        handleRef={mando}
        scrollElementRef={enLista}
        keepMounted={i}
        role="tree"
        itemRole="presentation"
        aria-label={t('pdf.access.order')}
        aria-activedescendant={elegido ? `${base}${elegido.id}` : undefined}
        aria-busy={moviendo}
        tabIndex={0}
        onKeyDown={alTeclear}
        class="sytue-focus-ring-inner rounded-sm"
        renderItem={(e, k) => (
          // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/interactive-supports-focus -- técnico: el foco y las teclas son del árbol (aria-activedescendant)
          <div
            role="treeitem"
            id={`${base}${e.id}`}
            aria-level={e.prof + 1}
            aria-setsize={hermanos.get(padreDe(e.id))}
            aria-posinset={Number(e.id.slice(e.id.lastIndexOf('.') + 1)) + 1}
            aria-selected={k === i}
            onClick={() => acc.elegir(e.id)}
            style={{ paddingLeft: `${Math.min(e.prof, 8) * 10 + 6}px` }}
            class={cx(
              'flex min-h-7 cursor-pointer items-center gap-2 rounded-sm pr-1 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]',
              k === i ? 'bg-selected text-text' : 'hover:bg-bg-subtle text-text',
            )}
          >
            <span class="text-text-muted shrink-0">{nombreDeTipo(e.tipo, t)}</span>
            <span class="truncate">{escrito.alt.get(e.id) || queDice(elementos, k)}</span>
          </div>
        )}
      />
    </section>
  );
}

/** Lo que se le cambia al elegido. */
function Elegido({
  acc,
  e,
  informe,
  moviendo,
  soloLectura,
  descripcion,
  t,
}: {
  acc: Accesibilidad;
  e: ElementoAccesible;
  informe: InformeDeAccesibilidad;
  moviendo: boolean;
  soloLectura: boolean;
  descripcion: { current: HTMLTextAreaElement | null };
  t: T;
}) {
  const id = useId();
  const i = informe.elementos.indexOf(e);
  const dice = queDice(informe.elementos, i);
  const tipos = tiposPara(e);
  return (
    <>
      <div>
        <label for={`${id}tipo`} class="text-text-muted text-xs">
          {t('pdf.field.type')}
        </label>
        <select
          id={`${id}tipo`}
          value={e.tipo}
          disabled={soloLectura || moviendo || tipos.length === 1}
          onChange={(ev) => void acc.cambiarTipo(e.id, ev.currentTarget.value)}
          class={CONTROL}
        >
          {tipos.map((x) => (
            <option key={x} value={x}>
              {nombreDeTipo(x, t)}
            </option>
          ))}
        </select>
      </div>
      {seDescribe(e) ? (
        <div>
          <label for={`${id}alt`} class="text-text-muted text-xs">
            {t('image.alt')}
          </label>
          <textarea
            ref={descripcion}
            id={`${id}alt`}
            rows={3}
            maxLength={4000}
            // Al mover algo cambian los `id`: hasta saber cuál es ahora, no se escribe en otro.
            readOnly={soloLectura || moviendo}
            value={acc.escrito().alt.get(e.id) ?? e.alt ?? ''}
            onInput={(ev) => acc.escribir({ alt: e.id }, ev.currentTarget.value)}
            onBlur={() => void acc.guardar()}
            onKeyDown={(ev) => {
              if (ev.key === 'Enter' && (ev.ctrlKey || ev.metaKey)) void acc.guardar();
            }}
            class={CONTROL}
          />
        </div>
      ) : (
        dice && <p class="text-text line-clamp-2 text-xs">{dice}</p>
      )}
      {!soloLectura && (
        <div class="flex flex-wrap items-center gap-1">
          <IconButton
            size="sm"
            label={t('common.moveUp')}
            disabled={!haciaDonde(informe, e.id, -1)}
            onClick={() => void acc.mover(-1)}
          >
            <Icon name="chevronUp" size={14} />
          </IconButton>
          <IconButton
            size="sm"
            label={t('common.moveDown')}
            disabled={!haciaDonde(informe, e.id, 1)}
            onClick={() => void acc.mover(1)}
          >
            <Icon name="chevronDown" size={14} />
          </IconButton>
          {puedeSerAdorno(informe.elementos, i) && (
            <Button size="xs" variant="ghost" onClick={() => void acc.quitar()}>
              {t('pdf.access.decorative')}
            </Button>
          )}
        </div>
      )}
    </>
  );
}
