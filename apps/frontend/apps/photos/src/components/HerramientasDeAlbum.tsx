/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que comparten un álbum del servidor y uno cifrado: la fila de buscar y ordenar sus
 * fotos, y el menú «⋯» de su tarjeta. Aparte de `AlbumView.tsx` para que la página de
 * álbumes no arrastre la galería entera.
 */
import type { JSX } from 'preact';
import {
  Button,
  Dropdown,
  EmptyState,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  Select,
} from '@sytue/ui';
import { ORDENES_FOTOS, type OrdenFotos } from '../lib/ordenFotos.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import type { T } from '../i18n/index.js';

const ROTULO = {
  anyadidas: 'album.sort.added',
  nuevas: 'album.sort.newest',
  antiguas: 'album.sort.oldest',
  nombre: 'albums.sort.title',
} as const;

/** «Buscar en este álbum» y «Ordenar por»; con una sola foto no hace falta ninguna. */
export function HerramientasDeAlbum({
  t,
  busca,
  alBuscar,
  orden,
  alOrdenar,
}: {
  t: T;
  busca: string;
  alBuscar: (texto: string) => void;
  orden: OrdenFotos;
  alOrdenar: (o: OrdenFotos) => void;
}): JSX.Element {
  return (
    <div class="mb-3 flex flex-wrap items-center gap-2">
      <div class="w-full sm:w-64">
        <Input
          type="search"
          value={busca}
          onInput={(e) => alBuscar((e.target as HTMLInputElement).value)}
          placeholder={t('album.search')}
          aria-label={t('album.search')}
          leadingIcon={<Icon name="search" size={16} />}
          class={CAMPO_TACTIL}
        />
      </div>
      <label class="text-text-muted ml-auto flex items-center gap-2 text-xs">
        {t('albums.sort.label')}
        <Select
          size="sm"
          value={orden}
          class={CAMPO_TACTIL}
          onChange={(e) => alOrdenar(e.currentTarget.value as OrdenFotos)}
        >
          {ORDENES_FOTOS.map((o) => (
            <option key={o} value={o}>
              {t(ROTULO[o])}
            </option>
          ))}
        </Select>
      </label>
    </div>
  );
}

/** Lo buscado no está: se dice y se ofrece la salida. */
export function SinAciertos({
  t,
  titulo,
  alBorrar,
}: {
  t: T;
  titulo: string;
  alBorrar: () => void;
}): JSX.Element {
  return (
    <EmptyState
      spot="emptySearch"
      title={titulo}
      action={
        <Button
          variant="secondary"
          size="sm"
          leadingIcon={<Icon name="close" />}
          onClick={alBorrar}
        >
          {t('gallery.clearSearch')}
        </Button>
      }
    />
  );
}

/**
 * El «⋯» de una tarjeta y su chincheta. Va HERMANO del enlace, no dentro: un botón dentro
 * de un enlace no se puede pulsar con el teclado. `caja` es la forma de la portada, para
 * caer en su esquina de abajo y no en la del rótulo.
 */
export function MandosDeTarjeta({
  t,
  titulo,
  caja,
  fijado,
  alFijar,
  alRenombrar,
  alBorrar,
}: {
  t: T;
  titulo: string;
  caja: string;
  fijado: boolean;
  alFijar: () => void;
  alRenombrar: () => void;
  alBorrar: () => void;
}): JSX.Element {
  return (
    <div class={`pointer-events-none absolute inset-x-0 top-0 ${caja}`}>
      {fijado ? (
        <span
          class="absolute end-2 top-2 rounded-full bg-black/60 p-1 text-white"
          title={t('albums.pinned')}
        >
          <Icon name="pin" size={12} label={t('albums.pinned')} />
        </span>
      ) : null}
      <span class="pointer-events-auto absolute right-1 bottom-1">
        <Dropdown
          label={titulo}
          align="end"
          trigger={(props) => (
            <IconButton {...props} label={titulo} tone="media" size="sm">
              <Icon name="ellipsis" size={16} />
            </IconButton>
          )}
        >
          {(cerrar) => {
            const y = (hacer: () => void) => () => {
              cerrar();
              hacer();
            };
            return (
              <>
                <MenuItem icon={<Icon name="pin" size={16} />} onClick={y(alFijar)}>
                  {t(fijado ? 'albums.unpin' : 'albums.pin')}
                </MenuItem>
                <MenuItem icon={<Icon name="pen" size={16} />} onClick={y(alRenombrar)}>
                  {t('album.rename')}
                </MenuItem>
                <MenuSeparator />
                <MenuItem danger icon={<Icon name="trash" size={16} />} onClick={y(alBorrar)}>
                  {t('albums.delete')}
                </MenuItem>
              </>
            );
          }}
        </Dropdown>
      </span>
    </div>
  );
}
