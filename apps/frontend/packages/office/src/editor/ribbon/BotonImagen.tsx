/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Insertar imagen» de Diapos y de Calcus: pide una del equipo y la da ya reducida
 * (slides/imagen.ts), o dice por qué no.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { useToast } from '@sytue/ui';
import type { IdComando } from '../comandos';
import { useT } from '../context';
import { encodeSlideImage } from '../slides/imagen';
import { RibbonButton } from './primitives';

/** Lee la imagen elegida, reducida; avisa si no cabe o no se puede leer. */
export function useLeerImagen(): (fichero: File, usar: (src: string) => void) => void {
  const t = useT();
  const toast = useToast();
  return (fichero, usar) => {
    encodeSlideImage(fichero).then(
      (src) => {
        if (src) usar(src);
        else
          toast.notify({
            tone: 'warning',
            title: t('insert.msg.imageMax'),
            description: t('insert.msg.imageTooBig.detail'),
          });
      },
      () => toast.notify({ tone: 'danger', title: t('insert.msg.imageReadFailed') }),
    );
  };
}

export function BotonImagen(props: {
  commandId: IdComando;
  onImagen: (src: string) => void;
}): JSX.Element {
  const leer = useLeerImagen();
  const ref = useRef<HTMLInputElement>(null);
  return (
    <>
      <RibbonButton
        commandId={props.commandId}
        icon="image"
        onAction={() => ref.current?.click()}
      />
      <input
        ref={ref}
        type="file"
        accept="image/*"
        hidden
        tabIndex={-1}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = ''; // permite volver a elegir el mismo fichero
          if (f) leer(f, props.onImagen);
        }}
      />
    </>
  );
}
