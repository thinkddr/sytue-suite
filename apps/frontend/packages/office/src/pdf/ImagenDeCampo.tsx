/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Poner, cambiar y quitar la imagen de un campo de imagen, en la página y en el panel.
 */
import type { VNode } from 'preact';
import { useRef } from 'preact/hooks';
import type { docsT } from '../i18n';
import type { Campo, HuecoDeImagen } from './api';
import { conImagen } from './campos';
import {
  cajaDeImagen,
  imagenElegida,
  IMAGENES_DE_CAMPO,
  type ImagenElegida,
} from './imagenElegida';
import { useDelRelleno, type Relleno } from './relleno';

export function useImagenDeCampo(
  c: Campo,
  relleno: Relleno,
  t: ReturnType<typeof docsT>,
): {
  /** La elegida sin guardar; `null`, ninguna, y sin definir, la del documento. */
  puesta: ImagenElegida | null | undefined;
  hay: boolean;
  elegir: () => void;
  quitar: () => void;
  /** Abre el selector de ficheros: hay que ponerla en alguna parte. */
  entrada: VNode;
} {
  const entrada = useRef<HTMLInputElement>(null);
  const puesta = useDelRelleno(relleno, () => relleno.imagen(c));
  return {
    puesta,
    hay: puesta === undefined ? conImagen(c) : puesta !== null,
    elegir: () => entrada.current?.click(),
    quitar: () => relleno.ponerImagen(c, null),
    entrada: (
      <input
        ref={entrada}
        type="file"
        accept={IMAGENES_DE_CAMPO}
        hidden
        tabIndex={-1}
        data-imagen-de={c.nombre}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = ''; // volver a elegir el MISMO fichero
          if (f)
            void imagenElegida(f).then(
              (i) => relleno.ponerImagen(c, i),
              () => relleno.noVale(c, t('insert.msg.imageReadFailed')),
            );
        }}
      />
    ),
  };
}

/** Cómo va a quedar, sobre el dibujo del documento. */
export function ImagenPuesta({
  imagen,
  hueco,
  zoom,
  fondo,
}: {
  imagen: ImagenElegida | null;
  hueco: HuecoDeImagen;
  zoom: number;
  fondo: string;
}) {
  const [x0, y0, x1, y1] = hueco.en;
  const caja = imagen && cajaDeImagen(hueco, imagen);
  const sitio = (x: number, y: number, ancho: number, alto: number) => ({
    left: `${x * zoom}px`,
    bottom: `${y * zoom}px`,
    width: `${ancho * zoom}px`,
    height: `${alto * zoom}px`,
  });
  return (
    <div
      class="pointer-events-none absolute overflow-hidden"
      style={{ ...sitio(x0, y0, x1 - x0, y1 - y0), backgroundColor: fondo }}
    >
      {caja && (
        <img
          src={imagen.url}
          alt=""
          class="absolute max-w-none"
          style={sitio(caja.x, caja.y, caja.ancho, caja.alto)}
        />
      )}
    </div>
  );
}
