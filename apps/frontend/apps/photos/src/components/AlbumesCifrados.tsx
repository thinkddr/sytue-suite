/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los álbumes de la galería cifrada (ADR 0086), en la página de álbumes: registros
 * cifrados en el Drive de la bóveda (`client/galeriaCifrada.ts`), creados, renombrados,
 * llenados y borrados SOLO ahí. El servidor no sabe que existen. Solo aparece si el Drive de
 * la persona está en la bóveda, y no abre la bóveda sin que se pida.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  IconButton,
  marcarConTramo,
  MenuItem,
  MenuSeparator,
  cx,
  useUltimo,
} from '@sytue/ui';
import { REJILLA_ALBUMES } from '../lib/rejilla.js';
import type { Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import { useT } from '../i18n/index.js';
import {
  FotosCifradas,
  MiniaturaCifrada,
  useAccionesCifradas,
  useDriveCifrado,
  useGaleriaCifrada,
} from './FotosCifradas.js';
import { BarraDeLote, MandoDeLote } from './Lote.js';
import { comoFoto, VisorCifrado } from './VisorCifrado.js';
import { HerramientasDeAlbum, MandosDeTarjeta, SinAciertos } from './HerramientasDeAlbum.js';
import { accionDelTeclado } from '../lib/atajos.js';
import { useVolverALaFoto } from '../lib/enfocarFoto.js';
import { ordenarAlbumes, type OrdenAlbum } from '../lib/ordenAlbumes.js';
import {
  buscarEnAlbum,
  conOrden,
  leerOrdenesDeFotos,
  ordenarFotos,
  type OrdenFotos,
} from '../lib/ordenFotos.js';
import { coincide, conFijados, useApunte } from '../lib/personal.js';
import { rutaEnLaGaleria } from '../lib/ruta.js';
import { ESCALA, useVista } from '../lib/vista.js';

export function AlbumesCifrados({
  locale,
  user,
  orden = 'recent',
  busca = '',
  fijados = [],
  alFijar = () => undefined,
  alTener,
}: {
  locale: Locale;
  user: SytueUser;
  /** El «Ordenar por», lo buscado y los fijados de la página: valen para las dos rejillas. */
  orden?: OrdenAlbum;
  busca?: string;
  fijados?: readonly string[];
  alFijar?: (id: string) => void;
  /** Los que hay, para que la página los cuente y los busque; `null` sin la bóveda abierta. */
  alTener?: (albumes: readonly { id: string; title: string }[] | null) => void;
}): JSX.Element | null {
  const t = useT(locale);
  const cifrado = useDriveCifrado(user.id, user.tenant);
  const viva = useGaleriaCifrada(cifrado);
  const acciones = useAccionesCifradas(viva, locale);
  const { vista } = useVista(user.id);
  const [elegido, setElegido] = useState<string | null>(null);
  const [abierta, setAbierta] = useState<string | null>(null);
  const [seleccion, setSeleccion] = useState<ReadonlySet<string> | null>(null);
  const [ocupada, setOcupada] = useState(false);
  const ancla = useRef(-1);
  const seccion = useRef<HTMLElement>(null);
  const [ordenes, cambiarOrdenes] = useApunte('orden-fotos', user.id, leerOrdenesDeFotos);
  const [texto, setTexto] = useState('');
  useVolverALaFoto(abierta);
  /** Abrir uno baja hasta su título, que toma el foco; cerrarlo, a su tarjeta. */
  const elegir = (id: string | null) => {
    const enfocar = id ? '[data-titulo-del-album]' : `[data-album="${CSS.escape(elegido ?? '')}"]`;
    setElegido(id);
    setSeleccion(null);
    setTexto('');
    ancla.current = -1;
    requestAnimationFrame(() => seccion.current?.querySelector<HTMLElement>(enfocar)?.focus());
  };

  const albumes = useMemo(() => viva.indice?.albumes ?? [], [viva.indice]);
  const avisar = useUltimo(alTener);
  useEffect(() => {
    avisar.current?.(
      viva.indice ? viva.indice.albumes.map((a) => ({ id: a.id, title: a.titulo })) : null,
    );
  }, [viva.indice, avisar]);
  const delAlbum = useMemo(
    () => (viva.indice?.fotos ?? []).filter((f) => elegido && f.entrada.albumes.includes(elegido)),
    [viva.indice, elegido],
  );
  const portadas = useMemo(() => {
    const out = new Map<
      string,
      { cuantas: number; portada: (typeof delAlbum)[number] | undefined }
    >();
    for (const a of albumes) out.set(a.id, { cuantas: 0, portada: undefined });
    for (const f of viva.indice?.fotos ?? [])
      for (const a of f.entrada.albumes) {
        const p = out.get(a);
        if (p) {
          p.cuantas++;
          p.portada ??= f;
        }
      }
    return out;
  }, [albumes, viva.indice]);
  const { pedir } = viva;
  useEffect(() => {
    const visibles = [...portadas.values()].flatMap((p) => (p.portada ? [p.portada] : []));
    pedir([...visibles, ...delAlbum]);
  }, [pedir, portadas, delAlbum]);

  // Lo que se ve del álbum abierto: su orden y lo buscado en él. Solo el nombre: de una
  // foto cifrada no hay más texto.
  const ordenDelAlbum = (elegido && ordenes[elegido]) || 'anyadidas';
  const visibles = useMemo(() => {
    const porId = new Map(delAlbum.map((f) => [f.id, f]));
    return buscarEnAlbum(ordenarFotos(delAlbum.map(comoFoto), ordenDelAlbum, locale), texto).map(
      (f) => porId.get(f.id)!,
    );
  }, [delAlbum, ordenDelAlbum, texto, locale]);
  // Sin fecha propia, «Modificados recientemente» deja el orden en que vienen.
  const tarjetas = useMemo(() => {
    const todas = albumes.map((a) => ({
      id: a.id,
      title: a.titulo,
      count: portadas.get(a.id)?.cuantas ?? 0,
      updatedAt: '',
      album: a,
    }));
    const enOrden = orden === 'recent' ? todas : ordenarAlbumes(todas, orden, locale);
    return conFijados(enOrden, fijados).filter((a) => coincide(busca, [a.title]));
  }, [albumes, portadas, orden, locale, fijados, busca]);

  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, []);

  if (!cifrado.enBoveda && cifrado.estado.fase === 'cerrado') return null;
  const album = albumes.find((a) => a.id === elegido);
  const marcadas = seleccion ? visibles.filter((f) => seleccion.has(f.id)) : [];
  const quitarFavorita = marcadas.length > 0 && marcadas.every((f) => f.entrada.favorita);
  /** Hace algo con lo marcado; lo que no salió se queda marcado, para repetirlo. */
  const conMarcadas = async (hacer: () => Promise<string[] | null>) => {
    setOcupada(true);
    const no = await hacer();
    setOcupada(false);
    if (no) setSeleccion(no.length > 0 ? new Set(no) : null);
  };
  const empezar = (i?: number) => {
    const id = i === undefined ? undefined : visibles[i]?.id;
    ancla.current = id ? (i ?? -1) : -1;
    setSeleccion(new Set(id ? [id] : []));
  };
  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(seleccion ?? new Set<string>(), visibles, i, ancla.current, mayus);
    ancla.current = r.ancla;
    setSeleccion(r.marcadas);
  };
  const marcarTodas = () => {
    ancla.current = -1;
    setSeleccion(new Set(visibles.map((f) => f.id)));
  };
  /** Lo que deja de verse deja de estar marcado. */
  const buscar = (escrito: string) => {
    ancla.current = -1;
    setTexto(escrito);
    const quedan = new Set(buscarEnAlbum(delAlbum.map(comoFoto), escrito).map((f) => f.id));
    setSeleccion((s) => s && new Set([...s].filter((x) => quedan.has(x))));
  };
  const reordenar = (o: OrdenFotos) => {
    ancla.current = -1;
    if (elegido) cambiarOrdenes((antes) => conOrden(antes, elegido, o));
  };
  const alternarFavoritas = () =>
    void conMarcadas(() => acciones.favorita(marcadas, !quitarFavorita));
  alPulsar.current = (e) => {
    if (!album || abierta !== null) return;
    switch (accionDelTeclado(e)) {
      case 'salirDeSeleccion':
        // Primero la selección; sin ella, el álbum.
        if (seleccion !== null) setSeleccion(null);
        else elegir(null);
        return;
      case 'marcarTodo':
        if (visibles.length === 0) return;
        e.preventDefault();
        marcarTodas();
        return;
      case 'papelera':
        if (marcadas.length > 0 && !ocupada)
          void conMarcadas(() => acciones.album(marcadas, album.id, false));
        return;
      case 'favorita':
        if (marcadas.length > 0 && !ocupada) alternarFavoritas();
        return;
      default:
    }
  };
  const borrar = (a: (typeof albumes)[number]) =>
    void acciones.borrarAlbum(a).then((hecho) => {
      if (hecho && elegido === a.id) elegir(null);
    });

  return (
    <section
      ref={seccion}
      class="mt-10"
      aria-label={t('gallery.encrypted.albums')}
      // Buscando un álbum, si ninguno de estos coincide, la sección entera sobra.
      hidden={busca.trim() !== '' && tarjetas.length === 0}
    >
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <Icon name="lock" size={16} />
        <h2 class="text-base font-semibold">{t('gallery.encrypted.albums')}</h2>
        {viva.galeria ? (
          <Button
            variant="ghost"
            size="sm"
            class="ml-auto"
            leadingIcon={<Icon name="plus" />}
            onClick={() =>
              void acciones.crearAlbum().then((nuevo) => {
                if (nuevo) elegir(nuevo.id);
              })
            }
          >
            {t('gallery.encrypted.newAlbum')}
          </Button>
        ) : null}
      </div>
      <FotosCifradas locale={locale} persona={user.id} cifrado={cifrado} viva={viva} />
      {viva.indice && albumes.length > 0 ? (
        <ul class={REJILLA_ALBUMES}>
          {tarjetas.map(({ album: a, count }) => {
            const p = portadas.get(a.id);
            const url = p?.portada ? viva.url(p.portada) : undefined;
            return (
              <li key={a.id} class="relative">
                <button
                  type="button"
                  data-album={a.id}
                  class="sytue-focus-ring flex w-full flex-col gap-2 rounded-md text-left"
                  aria-pressed={elegido === a.id}
                  onClick={() => elegir(elegido === a.id ? null : a.id)}
                >
                  <span
                    class={cx(
                      'bg-bg-subtle relative block aspect-square w-full overflow-hidden rounded-md',
                      elegido === a.id && 'ring-primary ring-2',
                    )}
                  >
                    {url ? (
                      <img src={url} alt="" class="h-full w-full object-cover" />
                    ) : (
                      <span class="text-text-muted absolute inset-0 flex items-center justify-center">
                        <Icon name="lock" size={20} />
                      </span>
                    )}
                  </span>
                  <span class="text-sm font-medium">{a.titulo}</span>
                  <span class="text-text-muted text-xs tabular-nums">
                    {t('gallery.photoCount', { count })}
                  </span>
                </button>
                <MandosDeTarjeta
                  t={t}
                  titulo={a.titulo}
                  caja="aspect-square"
                  fijado={fijados.includes(a.id)}
                  alFijar={() => alFijar(a.id)}
                  alRenombrar={() => void acciones.renombrarAlbum(a)}
                  alBorrar={() => borrar(a)}
                />
              </li>
            );
          })}
        </ul>
      ) : null}
      {album ? (
        <div class="mt-6">
          <header class="mb-2 flex flex-wrap items-center gap-1">
            <h3
              data-titulo-del-album
              tabIndex={-1}
              class="sytue-focus-ring mr-auto min-w-0 scroll-mt-24 truncate rounded-sm text-sm font-semibold"
            >
              {album.titulo}
            </h3>
            {delAlbum.length > 0 && seleccion === null ? (
              <Button
                variant="ghost"
                size="sm"
                leadingIcon={<Icon name="check" />}
                onClick={() => empezar()}
              >
                {t('gallery.select')}
              </Button>
            ) : null}
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="pen" />}
              onClick={() => void acciones.renombrarAlbum(album)}
            >
              {t('album.rename')}
            </Button>
            <IconButton
              label={t('albums.delete')}
              tone="danger"
              size="lg"
              onClick={() => borrar(album)}
            >
              <Icon name="trash" />
            </IconButton>
          </header>
          {delAlbum.length > 1 ? (
            <HerramientasDeAlbum
              t={t}
              busca={texto}
              alBuscar={buscar}
              orden={ordenDelAlbum}
              alOrdenar={reordenar}
            />
          ) : null}
          {seleccion !== null ? (
            <BarraDeLote
              t={t}
              locale={locale}
              cuantas={seleccion.size}
              bytes={marcadas.reduce((n, f) => n + f.bytes, 0)}
              todas={visibles.length > 0 && visibles.every((f) => seleccion.has(f.id))}
              alSalir={() => setSeleccion(null)}
              alElegirTodas={marcarTodas}
              alInvertir={() =>
                setSeleccion(new Set(visibles.flatMap((f) => (seleccion.has(f.id) ? [] : [f.id]))))
              }
              quitar={{
                icono: 'minus',
                rotulo: t('albums.remove'),
                ocupado: ocupada,
                alPulsar: () => void conMarcadas(() => acciones.album(marcadas, album.id, false)),
              }}
              mas={(cerrar) => (
                <>
                  <MenuSeparator />
                  <MenuItem
                    danger
                    icon={<Icon name="trash" size={16} />}
                    disabled={marcadas.length === 0 || ocupada}
                    onClick={() => {
                      cerrar();
                      void conMarcadas(() => acciones.tirar(marcadas));
                    }}
                  >
                    {t('viewer.delete')}
                  </MenuItem>
                </>
              )}
            >
              <MandoDeLote
                icono={
                  <Icon name="corazon" {...(quitarFavorita ? { fill: 'currentColor' } : {})} />
                }
                rotulo={t(quitarFavorita ? 'gallery.unfavorite' : 'gallery.favorite')}
                disabled={marcadas.length === 0 || ocupada}
                onClick={alternarFavoritas}
              />
              <MandoDeLote
                icono={<Icon name="download" />}
                rotulo={t('gallery.downloadSelected')}
                disabled={marcadas.length === 0 || ocupada}
                onClick={() => void conMarcadas(() => acciones.descargar(marcadas))}
              />
            </BarraDeLote>
          ) : null}
          {delAlbum.length === 0 ? (
            <EmptyState compact title={t('gallery.encrypted.albumEmpty')} />
          ) : visibles.length === 0 ? (
            <SinAciertos
              t={t}
              titulo={t('gallery.noResults.title', { query: texto.trim() })}
              alBorrar={() => buscar('')}
            />
          ) : (
            <ul class="filas" style={{ '--fila-escala': ESCALA[vista.tamanyo] }}>
              {visibles.map((f, i) => (
                <MiniaturaCifrada
                  key={f.id}
                  foto={f}
                  url={viva.url(f)}
                  locale={locale}
                  onOpen={() => setAbierta(f.id)}
                  onFavorite={() => void acciones.favorita([f], !f.entrada.favorita)}
                  {...(seleccion !== null
                    ? {
                        seleccionada: seleccion.has(f.id),
                        onToggle: (mayus: boolean) => alternar(i, mayus),
                      }
                    : { onMantener: () => empezar(i) })}
                />
              ))}
            </ul>
          )}
        </div>
      ) : null}
      {abierta !== null ? (
        <VisorCifrado
          locale={locale}
          persona={user.id}
          viva={viva}
          acciones={acciones}
          fotos={visibles}
          inicial={abierta}
          alPasar={setAbierta}
          alCerrar={() => setAbierta(null)}
          onVerEnGaleria={(f) => {
            window.location.href = rutaEnLaGaleria(f);
          }}
        />
      ) : null}
      {acciones.dialogo}
    </section>
  );
}
