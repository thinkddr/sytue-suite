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
import { VisorCifrado } from './VisorCifrado.js';
import { ESCALA, useVista } from '../lib/vista.js';

export function AlbumesCifrados({
  locale,
  user,
}: {
  locale: Locale;
  user: SytueUser;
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
  const elegir = (id: string | null) => {
    setElegido(id);
    setSeleccion(null);
  };

  const albumes = useMemo(() => viva.indice?.albumes ?? [], [viva.indice]);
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

  if (!cifrado.enBoveda && cifrado.estado.fase === 'cerrado') return null;
  const album = albumes.find((a) => a.id === elegido);
  const marcadas = seleccion ? delAlbum.filter((f) => seleccion.has(f.id)) : [];
  const quitarFavorita = marcadas.length > 0 && marcadas.every((f) => f.entrada.favorita);
  /** Hace algo con lo marcado; lo que no salió se queda marcado, para repetirlo. */
  const conMarcadas = async (hacer: () => Promise<string[] | null>) => {
    setOcupada(true);
    const no = await hacer();
    setOcupada(false);
    if (no) setSeleccion(no.length > 0 ? new Set(no) : null);
  };
  const empezar = (i?: number) => {
    const id = i === undefined ? undefined : delAlbum[i]?.id;
    ancla.current = id ? (i ?? -1) : -1;
    setSeleccion(new Set(id ? [id] : []));
  };
  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(seleccion ?? new Set<string>(), delAlbum, i, ancla.current, mayus);
    ancla.current = r.ancla;
    setSeleccion(r.marcadas);
  };

  return (
    <section class="mt-10" aria-label={t('gallery.encrypted.albums')}>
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
      <FotosCifradas locale={locale} cifrado={cifrado} viva={viva} />
      {viva.indice && albumes.length > 0 ? (
        <ul class={REJILLA_ALBUMES}>
          {albumes.map((a) => {
            const p = portadas.get(a.id);
            const url = p?.portada ? viva.url(p.portada) : undefined;
            return (
              <li key={a.id}>
                <button
                  type="button"
                  class="sytue-focus-ring flex w-full flex-col gap-2 rounded-md text-left"
                  aria-pressed={elegido === a.id}
                  onClick={() => elegir(elegido === a.id ? null : a.id)}
                >
                  <span class="bg-bg-subtle relative block aspect-square w-full overflow-hidden rounded-md">
                    {url ? (
                      <img src={url} alt="" class="h-full w-full object-cover" />
                    ) : (
                      <span class="text-text-muted absolute inset-0 flex items-center justify-center">
                        <Icon name="lock" size={20} />
                      </span>
                    )}
                  </span>
                  <span class="text-sm font-medium">{a.titulo}</span>
                  <span class="text-text-muted text-xs tabular-nums">{p?.cuantas ?? 0}</span>
                </button>
              </li>
            );
          })}
        </ul>
      ) : null}
      {album ? (
        <div class="mt-6">
          <header class="mb-2 flex flex-wrap items-center gap-1">
            <h3 class="mr-auto min-w-0 truncate text-sm font-semibold">{album.titulo}</h3>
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
              onClick={() =>
                void acciones.borrarAlbum(album).then((hecho) => {
                  if (hecho) elegir(null);
                })
              }
            >
              <Icon name="trash" />
            </IconButton>
          </header>
          {seleccion !== null ? (
            <BarraDeLote
              t={t}
              locale={locale}
              cuantas={seleccion.size}
              bytes={marcadas.reduce((n, f) => n + f.bytes, 0)}
              todas={delAlbum.length > 0 && delAlbum.every((f) => seleccion.has(f.id))}
              alSalir={() => setSeleccion(null)}
              alElegirTodas={() => setSeleccion(new Set(delAlbum.map((f) => f.id)))}
              alInvertir={() =>
                setSeleccion(new Set(delAlbum.flatMap((f) => (seleccion.has(f.id) ? [] : [f.id]))))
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
                onClick={() => void conMarcadas(() => acciones.favorita(marcadas, !quitarFavorita))}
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
          ) : (
            <ul class="filas" style={{ '--fila-escala': ESCALA[vista.tamanyo] }}>
              {delAlbum.map((f, i) => (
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
          fotos={delAlbum}
          inicial={abierta}
          alCerrar={() => setAbierta(null)}
        />
      ) : null}
      {acciones.dialogo}
    </section>
  );
}
