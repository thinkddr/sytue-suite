/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Añadir fotos desde el propio álbum: la galería en un diálogo, para marcar las que entran.
 * Las que ya están dentro se ven y se dice, pero no se pueden marcar.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, Input, marcarConTramo, Modal, Spinner } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { anyadirAlAlbum, lineaDeTiempo, type Foto } from '../client/photosApi.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { textoDeFallo } from '../lib/fallo.js';
import type { useT } from '../i18n/index.js';
import { alTeclearEnGaleria, Miniatura } from './PhotosApp.js';

/** Cuántas van en cada llamada: el tope de un álbum compartido para editar. */
const POR_LLAMADA = 100;

export function AnyadirAlAlbum({
  t,
  locale,
  album,
  dentro,
  alCerrar,
  alAnyadir,
}: {
  t: ReturnType<typeof useT>;
  locale: Locale;
  album: { id: string; title: string };
  /** Las que ya están en el álbum. */
  dentro: ReadonlySet<string>;
  alCerrar: () => void;
  /** Con las que han entrado, aunque sea solo una parte. */
  alAnyadir: (cuantas: number) => void;
}): JSX.Element {
  const [fotos, setFotos] = useState<Foto[]>([]);
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [cargando, setCargando] = useState(true);
  // Qué falló y cómo se repite: la página que no llegó, o el añadir. Lo marcado se queda.
  const [error, setError] = useState<{ texto: string; repetir: () => void } | null>(null);
  const [texto, setTexto] = useState('');
  const [marcadas, setMarcadas] = useState<ReadonlySet<string>>(new Set());
  const [anyadiendo, setAnyadiendo] = useState(false);
  const ancla = useRef(-1);
  // Una página que llega después de haber escrito otra cosa es de otra búsqueda.
  const vuelta = useRef(0);

  const cargar = async (desdeElPrincipio: boolean, consulta: string) => {
    const mia = ++vuelta.current;
    setCargando(true);
    setError(null);
    try {
      const p = await lineaDeTiempo(desdeElPrincipio ? undefined : cursor, 100, consulta);
      if (mia !== vuelta.current) return;
      setFotos((l) => (desdeElPrincipio ? p.items : [...l, ...p.items]));
      setCursor(p.nextCursor);
    } catch (e) {
      if (mia === vuelta.current)
        setError({
          texto: textoDeFallo(locale, e),
          repetir: () => void cargar(desdeElPrincipio, consulta),
        });
    } finally {
      if (mia === vuelta.current) setCargando(false);
    }
  };
  useEffect(() => {
    ancla.current = -1;
    const id = setTimeout(() => void cargar(true, texto), texto ? 250 : 0);
    return () => clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [texto]);

  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(marcadas, fotos, i, ancla.current, mayus);
    ancla.current = r.ancla;
    setMarcadas(new Set([...r.marcadas].filter((id) => !dentro.has(id))));
  };

  const anyadir = async (cuales: readonly string[]) => {
    setAnyadiendo(true);
    setError(null);
    const quedan = [...cuales];
    let hechas = 0;
    try {
      while (quedan.length > 0) {
        const tanda = quedan.slice(0, POR_LLAMADA);
        await anyadirAlAlbum(album.id, tanda);
        quedan.splice(0, tanda.length);
        hechas += tanda.length;
      }
    } catch (e) {
      // Las que faltan se quedan marcadas: «Añadir» otra vez sigue por ellas.
      setError({ texto: textoDeFallo(locale, e), repetir: () => void anyadir([...quedan]) });
      setMarcadas(new Set(quedan));
    }
    setAnyadiendo(false);
    if (hechas > 0) alAnyadir(hechas);
    if (quedan.length === 0) alCerrar();
  };

  return (
    <Modal
      open
      onClose={alCerrar}
      title={t('album.addPhotosTitle', { title: album.title })}
      size="xl"
      footer={
        <>
          <Button variant="ghost" onClick={alCerrar}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            disabled={marcadas.size === 0}
            loading={anyadiendo}
            onClick={() => void anyadir([...marcadas])}
          >
            {t('album.addPhotosConfirm', { count: marcadas.size })}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-3">
        <Input
          type="search"
          value={texto}
          aria-label={t('gallery.search')}
          placeholder={t('gallery.search')}
          leadingIcon={<Icon name="search" size={16} />}
          onInput={(e) => setTexto((e.target as HTMLInputElement).value)}
          class={CAMPO_TACTIL}
        />
        {error ? (
          <p role="alert" class="text-danger-text flex flex-wrap items-center gap-2 text-sm">
            {error.texto}
            <Button
              variant="secondary"
              size="sm"
              disabled={anyadiendo || cargando}
              onClick={error.repetir}
            >
              {translate(locale, 'action.retry')}
            </Button>
          </p>
        ) : null}
        {!cargando && !error && fotos.length === 0 ? (
          <EmptyState
            compact
            title={
              texto.trim()
                ? t('gallery.noResults.title', { query: texto.trim() })
                : t('gallery.empty.title')
            }
          />
        ) : null}
        {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teselas son los botones y las paradas de Tab; la lista solo recoge sus flechas */}
        <ul class="filas" style={{ '--fila-escala': 0.65 }} onKeyDown={alTeclearEnGaleria}>
          {fotos.map((f, i) => (
            <Miniatura
              key={f.id}
              foto={f}
              t={t}
              onOpen={() => undefined}
              seleccionada={marcadas.has(f.id)}
              onToggle={(mayus) => alternar(i, mayus)}
              {...(dentro.has(f.id) ? { fija: t('album.alreadyIn') } : {})}
            />
          ))}
        </ul>
        <div class="flex min-h-10 items-center justify-center">
          {cargando ? (
            <Spinner />
          ) : cursor ? (
            <Button variant="secondary" size="sm" onClick={() => void cargar(false, texto)}>
              {translate(locale, 'notifications.loadMore')}
            </Button>
          ) : null}
        </div>
      </div>
    </Modal>
  );
}
