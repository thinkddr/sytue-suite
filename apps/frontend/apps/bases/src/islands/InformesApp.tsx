/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los informes de una base (ADR 0103): la lista y, con uno abierto, el informe, que se mira
 * o se edita. Quien puede leer la base los ve; quien puede escribir en ella los cambia.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  Dropdown,
  EmptyState,
  Icon,
  IconButton,
  MenuItem,
  MenuSeparator,
  SegmentedControl,
  Skeleton,
  cx,
  enCampoDeTexto,
  haySuperposicionAbierta,
  marcarAppLista,
  useConfirm,
  useConsulta,
  usePrompt,
  useTablist,
  useUltimo,
} from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import {
  BASES_VISUALS,
  type BasesBase,
  type BasesField,
  type BasesReportContent,
  type BasesReportInfo,
  type BasesReportPage,
  type BasesVisual,
  type BasesVisualType,
} from '@sytue/api-clients/bases';
import { Marco } from '../components/Marco.js';
import { useT, type T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import { ruta } from '../lib/rutas.js';
import { puedeEscribir } from '../lib/valores.js';
import { Lienzo } from '../informes/Lienzo.js';
import { PanelCampos } from '../informes/PanelCampos.js';
import { PanelObjeto } from '../informes/PanelObjeto.js';
import {
  MAX_PAGINAS,
  alFrente,
  anadirVisual,
  cambiar,
  cambiarTipo,
  camposDe,
  camposUsados,
  conCampo,
  conVisual,
  duplicarVisual,
  informeNuevo,
  nuevoId,
  paginaNueva,
  ponerEn,
  sinCampo,
  sinVisual,
  tipoPara,
} from '../informes/modelo.js';
import {
  alternarValor,
  preguntaDe,
  seleccionesVigentes,
  type Selecciones,
} from '../informes/preguntas.js';
import { useBase, type BaseDeInformes } from '../informes/useBase.js';
import { useDatos } from '../informes/useDatos.js';
import { useInforme } from '../informes/useInforme.js';

interface Props {
  baseId: string;
  /** El informe abierto; sin él, la lista. */
  informeId?: string;
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}

export function InformesApp({ baseId, informeId, locale, user, hubBaseUrl }: Props): JSX.Element {
  const t = useT(locale);
  const [cambiosFuera, setCambiosFuera] = useState(0);
  const base = useBase(
    baseId,
    t,
    useCallback(() => setCambiosFuera((n) => n + 1), []),
  );
  const listo = base.base !== null || base.error !== '';
  useEffect(() => {
    if (listo) marcarAppLista();
  }, [listo]);
  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} activa={null}>
      {base.base ? (
        informeId ? (
          <Informe
            t={t}
            locale={locale}
            datosDeBase={base}
            base={base.base}
            informeId={informeId}
            cambiosFuera={cambiosFuera}
          />
        ) : (
          <Lista t={t} locale={locale} base={base.base} cambiosFuera={cambiosFuera} />
        )
      ) : base.error ? (
        <EmptyState tone="error" title={base.error} />
      ) : (
        <div class="flex flex-col gap-3 p-6" aria-busy="true">
          <Skeleton class="h-7 w-56" />
          <Skeleton class="h-64 w-full" />
        </div>
      )}
    </Marco>
  );
}

// --- La lista ---

function Lista(p: { t: T; locale: Locale; base: BasesBase; cambiosFuera: number }): JSX.Element {
  const { t, base } = p;
  const [informes, setInformes] = useState<BasesReportInfo[] | null>(null);
  const [error, setError] = useState('');
  const [creando, setCreando] = useState(false);
  const { preguntar, dialogo: pregunta } = usePrompt();
  const { confirmar, dialogo: confirmacion } = useConfirm();
  const edita = puedeEscribir(base.role);
  const url = (id: string): string => ruta(`/base/${base.id}/informes/${id}`);

  const cargar = useCallback(async () => {
    try {
      setInformes(await cliente().listReports(base.id));
      setError('');
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }, [base.id, t]);
  useEffect(() => {
    void cargar();
  }, [cargar, p.cambiosFuera]);

  /** Hace algo con el servicio y vuelve a leer la lista. */
  const hacer = async (que: () => Promise<unknown>): Promise<void> => {
    try {
      await que();
      await cargar();
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  };
  async function crear(): Promise<void> {
    const nombre = await preguntar({
      mensaje: t('data.field.name'),
      titulo: t('report.create'),
      confirmLabel: t('report.create'),
    });
    if (!nombre) return;
    setCreando(true);
    try {
      const r = await cliente().createReport(
        base.id,
        nombre,
        informeNuevo(t('report.pageN', { n: 1 })),
      );
      window.location.assign(`${url(r.id)}?edit=1`);
    } catch (e) {
      setError(mensajeDeError(e, t));
      setCreando(false);
    }
  }
  const boton = (
    <Button
      leadingIcon={<Icon name="plus" size={16} />}
      loading={creando}
      onClick={() => void crear()}
    >
      {t('report.create')}
    </Button>
  );
  return (
    <div class="mx-auto flex max-w-4xl flex-col gap-5 p-4 md:p-6">
      <header class="flex flex-wrap items-center gap-3">
        <div class="min-w-0 flex-1">
          <a class="text-text-muted hover:text-text text-sm" href={ruta(`/base/${base.id}`)}>
            ← {base.name}
          </a>
          <h1 class="text-text text-2xl font-semibold">{t('report.list')}</h1>
        </div>
        {edita && informes && informes.length > 0 ? boton : null}
      </header>
      {error ? (
        <p role="alert" class="text-danger-text text-sm">
          {error}
        </p>
      ) : null}
      {informes === null ? (
        error ? null : (
          <Skeleton class="h-40 w-full" />
        )
      ) : informes.length === 0 ? (
        <EmptyState
          icon="chart"
          title={t('report.none')}
          {...(edita ? { description: t('report.none.editor'), action: boton } : {})}
        />
      ) : (
        <ul class="border-border divide-border-subtle bg-surface divide-y rounded-lg border">
          {informes.map((r) => (
            <li key={r.id} class="flex min-w-0 items-center gap-3 px-4 py-3">
              <Icon name="chart" size={18} class="text-text-muted shrink-0" />
              <a class="min-w-0 flex-1" href={url(r.id)}>
                <span class="text-text block truncate font-medium">{r.name}</span>
                <span class="text-text-muted text-xs">
                  {t('bases.updated', { date: formatDate(p.locale, r.updated_at) })}
                </span>
              </a>
              {edita ? (
                <Dropdown
                  align="end"
                  cierraAlElegir
                  label={t('board.actions', { name: r.name })}
                  trigger={(b) => (
                    <IconButton {...b} label={t('board.actions', { name: r.name })}>
                      <Icon name="ellipsis" size={16} />
                    </IconButton>
                  )}
                >
                  <MenuItem
                    onClick={() =>
                      void hacer(async () => {
                        const n = await preguntar({ mensaje: t('data.field.name'), valor: r.name });
                        if (n && n !== r.name)
                          await cliente().updateReport(base.id, r.id, { rev: r.rev, name: n });
                      })
                    }
                  >
                    {t('report.rename')}
                  </MenuItem>
                  <MenuItem
                    onClick={() =>
                      void hacer(async () => {
                        const { content } = await cliente().getReport(base.id, r.id);
                        await cliente().createReport(
                          base.id,
                          t('view.copyName', { name: r.name }).slice(0, 120),
                          content,
                        );
                      })
                    }
                  >
                    {t('report.duplicate')}
                  </MenuItem>
                  <MenuSeparator />
                  <MenuItem
                    danger
                    onClick={() =>
                      void hacer(async () => {
                        if (
                          await confirmar({
                            mensaje: t('data.source.delete', { name: r.name }),
                            confirmLabel: t('common.delete'),
                            tone: 'danger',
                          })
                        )
                          await cliente().deleteReport(base.id, r.id);
                      })
                    }
                  >
                    {t('common.delete')}
                  </MenuItem>
                </Dropdown>
              ) : null}
            </li>
          ))}
        </ul>
      )}
      {pregunta}
      {confirmacion}
    </div>
  );
}

// --- Un informe ---

const ROTULO_ESTADO = {
  guardado: 'grid.saved',
  pendiente: 'report.saving',
  guardando: 'report.saving',
} as const;

function Informe(p: {
  t: T;
  locale: Locale;
  datosDeBase: BaseDeInformes;
  base: BasesBase;
  informeId: string;
  cambiosFuera: number;
}): JSX.Element {
  const { t, locale, base } = p;
  const { tablas, version } = p.datosDeBase;
  const inf = useInforme(base.id, p.informeId, t);
  const estrecha = useConsulta('(max-width: 767px)', false);
  const puede = puedeEscribir(base.role);
  const [quiereEditar, setQuiereEditar] = useState(false);
  const editando = quiereEditar && puede && !estrecha;
  const [paginaId, setPaginaId] = useState('');
  const [elegidoId, setElegidoId] = useState<string | null>(null);
  const [selecciones, setSelecciones] = useState<Selecciones>({});
  const [aviso, setAviso] = useState('');
  const zona = useRef<HTMLDivElement>(null);
  const { preguntar, dialogo: pregunta } = usePrompt();

  // `?edit=1`: un informe recién creado se abre para editarlo.
  useEffect(() => {
    const url = new URL(window.location.href);
    if (url.searchParams.get('edit') !== '1') return;
    setQuiereEditar(true);
    url.searchParams.delete('edit');
    window.history.replaceState(null, '', url);
  }, []);
  // Lo que guarda otra persona se ve al momento, menos a quien está editando.
  const releer = useUltimo(inf.releer);
  const { cambiosFuera } = p;
  useEffect(() => {
    if (cambiosFuera > 0 && !editando) releer.current();
  }, [cambiosFuera, editando, releer]);

  const contenido = inf.abierto?.contenido;
  const pagina = contenido?.pages.find((x) => x.id === paginaId) ?? contenido?.pages[0];
  const elegido = (editando && pagina?.visuals.find((v) => v.id === elegidoId)) || null;
  const vigentes = useMemo(
    () => (pagina && !editando ? seleccionesVigentes(selecciones, pagina) : {}),
    [selecciones, pagina, editando],
  );
  const preguntas = useMemo(
    () =>
      pagina ? pagina.visuals.flatMap((v) => preguntaDe(v, pagina, vigentes, tablas) ?? []) : [],
    [pagina, vigentes, tablas],
  );
  const datos = useDatos(base.id, preguntas, version, t);

  const ponerPagina = (nueva: BasesReportPage, junta?: string): void => {
    if (!contenido) return;
    inf.cambiar(
      { ...contenido, pages: contenido.pages.map((x) => (x.id === nueva.id ? nueva : x)) },
      junta,
    );
  };
  const campoPorId = (id: string): BasesField | undefined =>
    tablas.flatMap((x) => x.fields).find((c) => c.id === id);

  /** Añade un objeto, quizá ya con un campo, y lo deja elegido. */
  const anadir = (
    tipo: BasesVisualType,
    campo?: BasesField,
    en?: { x: number; y: number },
  ): void => {
    if (!pagina) return;
    const r = anadirVisual(pagina, tipo, en);
    if (!r) {
      setAviso(t('err.limit'));
      return;
    }
    setAviso('');
    const conSuCampo = campo ? conCampo(r.visual, campo) : r.visual;
    ponerPagina(conVisual(r.pagina, conSuCampo));
    setElegidoId(r.visual.id);
  };

  // Deshacer y rehacer desde cualquier sitio menos un campo de texto, que tiene los suyos.
  const teclas = useUltimo((e: KeyboardEvent): void => {
    if (!editando || !(e.ctrlKey || e.metaKey)) return;
    if (enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
    const k = e.key.toLowerCase();
    if (k === 'z' && !e.shiftKey) inf.deshacer();
    else if (k === 'y' || (k === 'z' && e.shiftKey)) inf.rehacer();
    else return;
    e.preventDefault();
  });
  useEffect(() => {
    const oir = (e: KeyboardEvent): void => teclas.current(e);
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, [teclas]);

  if (inf.error && !inf.abierto) return <EmptyState tone="error" title={inf.error} />;
  if (!inf.abierto || !contenido || !pagina)
    return (
      <div class="p-6" aria-busy="true">
        <Skeleton class="h-64 w-full" />
      </div>
    );

  const haySeleccion = Object.keys(vigentes).length > 0;
  return (
    <div class="flex h-full min-h-0 flex-col">
      <header class="border-border bg-surface flex shrink-0 flex-wrap items-center gap-2 border-b px-3 py-2">
        <IconButton label={t('report.list')} href={ruta(`/base/${base.id}/informes`)}>
          <Icon name="chevronLeft" size={16} />
        </IconButton>
        <div class="min-w-0 flex-1">
          <h1 class="text-text truncate text-base font-semibold" title={inf.abierto.nombre}>
            {inf.abierto.nombre}
          </h1>
        </div>
        {/* Lo que no se ha podido guardar lo dice la franja de abajo, con su arreglo. */}
        {editando && inf.estado !== 'error' && inf.estado !== 'conflicto' ? (
          <span class="text-text-muted text-xs" role="status">
            {t(ROTULO_ESTADO[inf.estado])}
          </span>
        ) : null}
        {editando ? (
          <>
            <IconButton
              label={t('history.undo')}
              disabled={!inf.puedeDeshacer}
              onClick={inf.deshacer}
            >
              <Icon name="undo" size={16} />
            </IconButton>
            <IconButton
              label={t('history.redo')}
              disabled={!inf.puedeRehacer}
              onClick={inf.rehacer}
            >
              <Icon name="redo" size={16} />
            </IconButton>
            <Dropdown
              align="end"
              cierraAlElegir
              label={t('report.addVisual')}
              trigger={(b) => (
                <Button
                  {...b}
                  size="sm"
                  variant="secondary"
                  leadingIcon={<Icon name="plus" size={14} />}
                >
                  {t('report.addVisual')}
                </Button>
              )}
            >
              {BASES_VISUALS.map((tipo) => (
                <MenuItem key={tipo} onClick={() => anadir(tipo)}>
                  {t(`report.type.${tipo}`)}
                </MenuItem>
              ))}
            </Dropdown>
          </>
        ) : null}
        {!editando && haySeleccion ? (
          <Button size="sm" variant="ghost" onClick={() => setSelecciones({})}>
            {t('report.clearSelection')}
          </Button>
        ) : null}
        {!editando && !estrecha ? (
          <IconButton
            label={t('report.fullScreen')}
            onClick={() => void zona.current?.requestFullscreen?.().catch(() => undefined)}
          >
            <Icon name="maximizar" size={16} />
          </IconButton>
        ) : null}
        {puede && !estrecha ? (
          <SegmentedControl
            aria-label={t('report.mode')}
            valor={editando ? 'editar' : 'ver'}
            onChange={(m) => {
              setQuiereEditar(m === 'editar');
              setElegidoId(null);
            }}
            opciones={[
              { valor: 'ver', rotulo: t('report.view') },
              { valor: 'editar', rotulo: t('report.edit') },
            ]}
          />
        ) : null}
        {editando ? (
          <Dropdown
            align="end"
            cierraAlElegir
            label={t('board.actions', { name: inf.abierto.nombre })}
            trigger={(b) => (
              <IconButton {...b} label={t('board.actions', { name: inf.abierto!.nombre })}>
                <Icon name="ellipsis" size={16} />
              </IconButton>
            )}
          >
            <MenuItem
              onClick={() =>
                void preguntar({ mensaje: t('data.field.name'), valor: inf.abierto!.nombre }).then(
                  (n) => (n ? inf.renombrar(n.slice(0, 120)) : undefined),
                )
              }
            >
              {t('report.rename')}
            </MenuItem>
          </Dropdown>
        ) : null}
      </header>

      {inf.estado === 'conflicto' ? (
        <div
          role="alert"
          class="bg-warning-bg text-warning-text flex flex-wrap items-center gap-3 px-4 py-2 text-sm"
        >
          <p class="min-w-0 flex-1">{t('report.conflict')}</p>
          <Button size="sm" variant="secondary" onClick={() => inf.resolver(false)}>
            {t('conflict.keepTheirs')}
          </Button>
          <Button size="sm" onClick={() => inf.resolver(true)}>
            {t('conflict.keepMine')}
          </Button>
        </div>
      ) : inf.fallo || aviso || p.datosDeBase.error ? (
        <div role="alert" class="text-danger-text flex items-center gap-3 px-4 py-2 text-sm">
          <p class="min-w-0 flex-1">{inf.fallo || aviso || p.datosDeBase.error}</p>
          {inf.fallo ? (
            <Button size="sm" variant="secondary" onClick={inf.reintentar}>
              {t('report.retry')}
            </Button>
          ) : null}
        </div>
      ) : null}
      {puede && estrecha ? (
        <p class="text-text-muted px-4 pt-3 text-xs">{t('report.editWide')}</p>
      ) : null}

      <div class="flex min-h-0 flex-1">
        <div class="flex min-w-0 flex-1 flex-col">
          <div
            ref={zona}
            class="inf-zona bg-bg min-h-0 flex-1 overflow-auto p-3 md:p-4"
            onPointerDown={(e) => {
              if (e.target === e.currentTarget) setElegidoId(null);
            }}
          >
            {pagina.visuals.length === 0 && !editando ? (
              <EmptyState icon="chart" title={t('report.empty')} />
            ) : (
              <Lienzo
                key={pagina.id}
                pagina={pagina}
                tablas={tablas}
                datos={datos}
                selecciones={vigentes}
                onElegirValor={(v, clave, sumar) =>
                  setSelecciones((s) =>
                    alternarValor(seleccionesVigentes(s, pagina), v, clave, sumar),
                  )
                }
                t={t}
                idioma={locale}
                apilado={estrecha}
                edicion={
                  editando
                    ? {
                        elegido: elegido?.id ?? null,
                        onElegir: setElegidoId,
                        onColocar: (id, r) => {
                          const v = pagina.visuals.find((x) => x.id === id);
                          if (v)
                            ponerPagina(conVisual(pagina, cambiar(v, { ...r })), `sitio:${id}`);
                        },
                        onQuitar: (id) => {
                          ponerPagina(sinVisual(pagina, id));
                          setElegidoId(null);
                        },
                        onDuplicar: (id) => {
                          const r = duplicarVisual(pagina, id);
                          if (!r) return setAviso(t('err.limit'));
                          ponerPagina(r.pagina);
                          setElegidoId(r.visual.id);
                        },
                        onOrden: (id, delante) => ponerPagina(alFrente(pagina, id, delante)),
                        onSoltarCampo: (campo, id, en) => {
                          const c = campoPorId(campo);
                          const v = pagina.visuals.find((x) => x.id === id);
                          if (!c) return;
                          if (v && v.type !== 'text') {
                            ponerPagina(conVisual(pagina, conCampo(v, c)));
                            setElegidoId(v.id);
                          } else anadir(tipoPara(c), c, en);
                        },
                      }
                    : undefined
                }
              />
            )}
            {editando && pagina.visuals.length === 0 ? (
              <p class="text-text-muted pt-3 text-center text-sm">{t('report.startHint')}</p>
            ) : null}
          </div>
          <Paginas
            t={t}
            contenido={contenido}
            activa={pagina}
            editando={editando}
            onActivar={(id) => {
              setPaginaId(id);
              setElegidoId(null);
            }}
            onCambiar={inf.cambiar}
            preguntar={(nombre) => preguntar({ mensaje: t('data.field.name'), valor: nombre })}
          />
        </div>
        {editando ? (
          <aside
            class="border-border bg-surface divide-border flex w-72 shrink-0 flex-col divide-y border-s"
            aria-label={t('report.edit')}
          >
            <PanelObjeto
              t={t}
              pagina={pagina}
              tablas={tablas}
              elegido={elegido}
              onTipo={(tipo) => {
                if (!elegido) anadir(tipo);
                else
                  ponerPagina(
                    conVisual(pagina, cambiarTipo(elegido, tipo, camposDe(tablas, elegido.table))),
                  );
              }}
              onCambiar={(v: BasesVisual, junta) => ponerPagina(conVisual(pagina, v), junta)}
              onSoltarEn={(pozo, id) => {
                const c = campoPorId(id);
                if (c && elegido) ponerPagina(conVisual(pagina, ponerEn(elegido, pozo, c)));
              }}
              onFiltrosDePagina={(f) => {
                const { filters: _, ...resto } = pagina;
                ponerPagina(
                  f && f.length > 0 ? { ...resto, filters: f } : resto,
                  `filtros:${pagina.id}`,
                );
              }}
            />
            <PanelCampos
              t={t}
              tablas={tablas}
              elegido={elegido}
              onAlternar={(c) => {
                if (!elegido || elegido.type === 'text') return anadir(tipoPara(c), c);
                ponerPagina(
                  conVisual(
                    pagina,
                    camposUsados(elegido).has(c.id)
                      ? sinCampo(elegido, c.id)
                      : conCampo(elegido, c),
                  ),
                );
              }}
            />
          </aside>
        ) : null}
      </div>
      {pregunta}
    </div>
  );
}

/** Las pestañas de página, abajo, como las hojas de un libro. */
function Paginas(p: {
  t: T;
  contenido: BasesReportContent;
  activa: BasesReportPage;
  editando: boolean;
  onActivar: (id: string) => void;
  onCambiar: (c: BasesReportContent) => void;
  preguntar: (nombre: string) => Promise<string | null>;
}): JSX.Element | null {
  const { t, contenido, activa, editando } = p;
  const paginas = contenido.pages;
  const tabs = useTablist(
    paginas.map((x) => x.id),
    activa.id,
    p.onActivar,
  );
  if (paginas.length === 1 && !editando) return null;
  const i = paginas.findIndex((x) => x.id === activa.id);
  const poner = (pages: BasesReportPage[]): void => p.onCambiar({ ...contenido, pages });
  const meter = (nueva: BasesReportPage): void => {
    poner([...paginas.slice(0, i + 1), nueva, ...paginas.slice(i + 1)]);
    p.onActivar(nueva.id);
  };
  const mover = (a: number): void => {
    const resto = paginas.filter((x) => x.id !== activa.id);
    poner([...resto.slice(0, a), activa, ...resto.slice(a)]);
  };
  return (
    <div class="border-border bg-surface flex shrink-0 items-center gap-1 border-t px-2 py-1">
      {/* oxlint-disable-next-line jsx-a11y/interactive-supports-focus -- la parada de Tab es la pestaña activa, no la tira */}
      <div
        role="tablist"
        aria-label={t('report.pages')}
        class="flex min-w-0 gap-1 overflow-x-auto"
        onKeyDown={tabs.onKeyDown}
      >
        {paginas.map((x) => {
          // El panel de una página es el lienzo entero, que no lleva el id de la pestaña.
          const { 'aria-controls': _, ...tab } = tabs.tab(x.id);
          return (
            <button
              key={x.id}
              type="button"
              {...tab}
              class={cx(
                'max-w-48 shrink-0 truncate rounded-md px-3 py-1.5 text-sm',
                x.id === activa.id
                  ? 'bg-selected text-text font-medium'
                  : 'text-text-muted hover:bg-bg-subtle hover:text-text',
              )}
            >
              {x.name}
            </button>
          );
        })}
      </div>
      {editando ? (
        <>
          <IconButton
            size="sm"
            label={`${t('report.addVisual')}: ${t('report.pageN', { n: paginas.length + 1 })}`}
            disabled={paginas.length >= MAX_PAGINAS}
            onClick={() => meter(paginaNueva(t('report.pageN', { n: paginas.length + 1 })))}
          >
            <Icon name="plus" size={14} />
          </IconButton>
          <Dropdown
            side="top"
            align="end"
            cierraAlElegir
            label={t('board.actions', { name: activa.name })}
            trigger={(b) => (
              <IconButton {...b} size="sm" label={t('board.actions', { name: activa.name })}>
                <Icon name="ellipsis" size={14} />
              </IconButton>
            )}
          >
            <MenuItem
              onClick={() =>
                void p.preguntar(activa.name).then((n) => {
                  if (n)
                    poner(
                      paginas.map((x) =>
                        x.id === activa.id ? { ...x, name: n.slice(0, 120) } : x,
                      ),
                    );
                })
              }
            >
              {t('report.rename')}
            </MenuItem>
            <MenuItem
              disabled={paginas.length >= MAX_PAGINAS}
              onClick={() =>
                meter({
                  ...activa,
                  id: nuevoId(),
                  name: t('view.copyName', { name: activa.name }).slice(0, 120),
                  visuals: activa.visuals.map((v) => ({ ...v, id: nuevoId() })),
                })
              }
            >
              {t('report.duplicate')}
            </MenuItem>
            <MenuItem disabled={i === 0} onClick={() => mover(i - 1)}>
              {t('field.moveLeft')}
            </MenuItem>
            <MenuItem disabled={i === paginas.length - 1} onClick={() => mover(i + 1)}>
              {t('field.moveRight')}
            </MenuItem>
            <MenuSeparator />
            <MenuItem
              danger
              disabled={paginas.length === 1}
              // Sin preguntar: se deshace como cualquier otro cambio.
              onClick={() => {
                poner(paginas.filter((x) => x.id !== activa.id));
                p.onActivar(paginas[i === 0 ? 1 : i - 1]!.id);
              }}
            >
              {t('common.delete')}
            </MenuItem>
          </Dropdown>
        </>
      ) : null}
    </div>
  );
}
