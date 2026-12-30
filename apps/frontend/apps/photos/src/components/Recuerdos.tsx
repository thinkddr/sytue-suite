/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Un día como hoy»: las fotos de este mismo día en años anteriores, en una tira baja
 * sobre la galería, con una tarjeta por año.
 *
 * SE CALLA CUANDO NO HAY NADA, que es la mayoría de los días. Una sección con
 * un «no hay recuerdos» permanente ocupa sitio arriba del todo para no decir
 * nada, y acaba siendo lo primero que la gente aprende a ignorar.
 *
 * UNA TARJETA POR AÑO y no una tira de fotos por año: con tres años, el panel se comía dos
 * tercios de la primera pantalla y la galería empezaba debajo del pliegue. Las fotos de ese
 * año se ven al abrirla.
 *
 * SE PUEDE OCULTAR, y se recuerda. Un aniversario no siempre se quiere ver: si
 * alguien lo cierra hoy, no vuelve a salir hoy.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, Dropdown, Icon, IconButton, MenuItem, useAhora } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { recuerdos, urlDeFoto, type Foto, type Recuerdo } from '../client/photosApi.js';
import { useT } from '../i18n/index.js';

/** Clave del día, para que ocultar valga solo para hoy. */
const claveDeHoy = () => `sytue-fotos-recuerdos-ocultos:${new Date().toISOString().slice(0, 10)}`;

export function Recuerdos({
  locale,
  alDia = (f) => f,
  onAbrir,
  onGuardar,
}: {
  locale: Locale;
  /** La foto con lo que se le ha hecho desde que llegó, o `null` si se ha tirado. */
  alDia?: (f: Foto) => Foto | null;
  /** Abrir el visor con las de ESE año, desde la posición `i`; `pase`, ya pasando solas. */
  onAbrir: (fotos: Foto[], i: number, pase: boolean) => void;
  /** Un álbum con las de ese año. */
  onGuardar: (fotos: Foto[]) => void;
}): JSX.Element | null {
  const t = useT(locale);
  const ahora = useAhora();
  const [lista, setLista] = useState<Recuerdo[] | null>(null);
  const [oculto, setOculto] = useState(true);

  useEffect(() => {
    // El acceso va en try: en una ventana privada o con el almacenamiento
    // bloqueado, `localStorage` lanza, y un recuerdo no puede tumbar la galería.
    let yaOculto = false;
    try {
      yaOculto = window.localStorage.getItem(claveDeHoy()) === '1';
    } catch {
      yaOculto = false;
    }
    setOculto(yaOculto);
    if (yaOculto) return;
    recuerdos()
      .then(setLista)
      // Sin recuerdos no se dice nada: no es un error, es un día cualquiera.
      .catch(() => setLista([]));
  }, []);

  const ocultar = () => {
    setOculto(true);
    try {
      window.localStorage.setItem(claveDeHoy(), '1');
    } catch {
      // Sin almacenamiento, ocultar dura lo que dure la pestaña. Suficiente.
    }
  };

  const anyos = (lista ?? []).flatMap((r) => {
    const items = r.items.flatMap((f) => alDia(f) ?? []);
    return items.length > 0 ? [{ year: r.year, items }] : [];
  });
  if (oculto || anyos.length === 0) return null;

  const hoy = ahora.getFullYear();
  return (
    <section
      class="mb-3 flex items-stretch gap-3"
      aria-labelledby="photos-recuerdos"
      data-recuerdos=""
    >
      <div class="flex w-24 shrink-0 flex-col items-start justify-center gap-1 sm:w-32">
        <h2 id="photos-recuerdos" class="text-sm leading-tight font-semibold">
          {t('memories.title')}
        </h2>
        <Button variant="ghost" size="xs" class="-ml-2" onClick={ocultar}>
          {t('memories.hide')}
        </Button>
      </div>
      {/* `data-scroll-x` declara que la tira se desplaza de lado a propósito. */}
      <ul data-scroll-x class="flex min-w-0 [scrollbar-width:none] gap-1 overflow-x-auto">
        {anyos.map((r) => {
          const hace =
            hoy - r.year === 1
              ? t('memories.oneYear')
              : t('memories.years', { count: hoy - r.year });
          const portada = r.items[0]!;
          return (
            <li key={r.year} class="group relative h-24 w-40 shrink-0">
              <button
                type="button"
                class="sytue-focus-ring-inset block h-full w-full overflow-hidden rounded-sm"
                onClick={() => onAbrir(r.items, 0, false)}
              >
                <img
                  src={urlDeFoto(portada, 'miniatura')}
                  alt=""
                  width={portada.width}
                  height={portada.height}
                  loading="lazy"
                  decoding="async"
                  class="bg-bg-subtle h-full w-full object-cover transition-transform duration-150 group-hover:scale-[1.02]"
                />
                {/* Negro al 60 % y blanco, literales: van sobre una foto, que no es del tema. */}
                <span class="absolute inset-x-0 bottom-0 flex items-baseline justify-between gap-2 rounded-b-sm bg-black/60 px-2 py-1 text-xs text-white">
                  <span class="truncate font-medium">{hace}</span>
                  <span class="shrink-0 tabular-nums">
                    {t('gallery.photoCount', { count: r.items.length })}
                  </span>
                </span>
              </button>
              <div class="absolute top-1 right-1">
                <Dropdown
                  label={hace}
                  align="end"
                  cierraAlElegir
                  trigger={(props) => (
                    <IconButton
                      {...props}
                      size="sm"
                      tone="media"
                      label={`${t('gallery.more')}: ${hace}`}
                    >
                      <Icon name="ellipsis" size={14} />
                    </IconButton>
                  )}
                >
                  <MenuItem
                    icon={<Icon name="play" size={16} />}
                    // Una sola foto no es una presentación.
                    disabled={r.items.length < 2}
                    onClick={() => onAbrir(r.items, 0, true)}
                  >
                    {t('memories.play')}
                  </MenuItem>
                  <MenuItem
                    icon={<Icon name="album" size={16} />}
                    onClick={() => onGuardar(r.items)}
                  >
                    {t('similar.saveAlbum')}
                  </MenuItem>
                </Dropdown>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
