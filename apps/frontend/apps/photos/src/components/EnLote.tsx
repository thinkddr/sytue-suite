/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Marcar favoritas y poner etiquetas a varias fotos a la vez, con su «Deshacer». Lo
 * comparten la galería y el álbum abierto. El servicio no tiene un lote: es una llamada por
 * foto, de pocas en pocas (`enTandas`), y lo que falla se devuelve para dejarlo marcado.
 */
import { useState } from 'preact/hooks';
import { DURACION_DESHACER, enTandas, useToast, type PreguntarOpciones } from '@sytue/ui';
import { foto as pedirFoto, guardarDescripcion, type Foto } from '../client/photosApi.js';
import { textoDeFallo } from '../lib/fallo.js';
import { etiquetasEscritas, MAX_ETIQUETAS, sumarEtiquetas } from '../lib/etiquetas.js';
import type { Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';

/** Pone el valor en esas fotos, cambia la lista de la pantalla y devuelve las que no salieron. */
type Marcar = (ids: readonly string[], valor: boolean) => Promise<string[]>;

export function useFavoritasEnLote(t: T, marcar: Marcar) {
  const toast = useToast();
  const [ocupado, setOcupado] = useState(false);
  /** Los `ids` son los que CAMBIAN: deshacer los devuelve al corazón que tenían. */
  const cambiar = async (ids: readonly string[], valor: boolean): Promise<string[]> => {
    setOcupado(true);
    let no: string[];
    try {
      no = await marcar(ids, valor);
    } finally {
      setOcupado(false);
    }
    const hechas = ids.filter((id) => !no.includes(id));
    if (hechas.length > 0)
      toast.notify({
        tone: 'success',
        title: t(valor ? 'gallery.favorited' : 'gallery.unfavorited', { count: hechas.length }),
        duration: DURACION_DESHACER,
        action: {
          label: t('gallery.undo'),
          onClick: () =>
            void marcar(hechas, !valor).then((quedan) => {
              if (quedan.length > 0)
                toast.notify({
                  tone: 'danger',
                  title: t('gallery.batchFailed', { count: quedan.length }),
                });
            }),
        },
      });
    return no;
  };
  return { ocupado, cambiar };
}

/** Una foto con su texto y sus etiquetas de ahora. */
export type Descrita = Pick<Foto, 'id'> & { description: string; tags: string[] };

export const conDescritas = (fotos: readonly Foto[], cambiadas: readonly Descrita[]): Foto[] =>
  fotos.map((f) => ({ ...f, ...cambiadas.find((c) => c.id === f.id) }));

class NoCaben extends Error {}

export function useEtiquetasEnLote({
  t,
  locale,
  preguntar,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  preguntar: (opts: PreguntarOpciones) => Promise<string | null>;
  alCambiar: (cambiadas: readonly Descrita[]) => void;
}) {
  const toast = useToast();
  const [ocupado, setOcupado] = useState(false);

  /**
   * Relee la foto y guarda sus etiquetas cambiadas: el servicio sustituye el conjunto, y
   * mandar lo que había en pantalla borraría lo que se escribió en otro sitio.
   */
  const guardar = async (id: string, cambio: (tags: readonly string[]) => string[]) => {
    const f = await pedirFoto(id);
    const tags = cambio(f.tags ?? []);
    const description = f.description ?? '';
    if (tags.length !== (f.tags ?? []).length) await guardarDescripcion(id, description, tags);
    return { id, description, tags };
  };
  const varias = async (ids: readonly string[], hacer: (id: string) => Promise<Descrita>) => {
    const cambiadas: Descrita[] = [];
    setOcupado(true);
    const r = await enTandas(ids, async (id) => void cambiadas.push(await hacer(id)));
    setOcupado(false);
    if (cambiadas.length > 0) alCambiar(cambiadas);
    return r;
  };

  /** Pregunta las etiquetas y las SUMA. Devuelve las que no se pudieron; `null`, cancelado. */
  const etiquetar = async (fotos: readonly Foto[]): Promise<string[] | null> => {
    const escrito = await preguntar({
      titulo: t('gallery.tagSelected'),
      mensaje: t('gallery.tagSelectedPrompt', { count: fotos.length }),
    });
    const nuevas = etiquetasEscritas(escrito ?? '');
    if (nuevas.length === 0) return null;
    const puestas = new Map<string, string[]>();
    const { hechos, fallidos, errores } = await varias(
      fotos.map((f) => f.id),
      (id) =>
        guardar(id, (tags) => {
          const suma = sumarEtiquetas(tags, nuevas);
          if (!suma) throw new NoCaben();
          puestas.set(id, suma.puestas);
          return suma.todas;
        }),
    );
    // Solo lo que esta acción puso en cada una: la que ya tenía «mar» la conserva.
    const porDeshacer = hechos.filter((id) => (puestas.get(id) ?? []).length > 0);
    if (hechos.length > 0)
      toast.notify({
        tone: 'success',
        title: t('gallery.tagged', { count: hechos.length }),
        ...(porDeshacer.length > 0
          ? {
              duration: DURACION_DESHACER,
              action: {
                label: t('gallery.undo'),
                onClick: () =>
                  void varias(porDeshacer, (id) =>
                    guardar(id, (tags) => tags.filter((x) => !puestas.get(id)?.includes(x))),
                  ).then((r) => {
                    if (r.fallidos.length > 0)
                      toast.notify({
                        tone: 'danger',
                        title: t('gallery.batchFailed', { count: r.fallidos.length }),
                      });
                  }),
              },
            }
          : {}),
      });
    if (errores.some((e) => e instanceof NoCaben))
      toast.notify({ tone: 'warning', title: t('viewer.tagLimit', { count: MAX_ETIQUETAS }) });
    const otros = errores.filter((e) => !(e instanceof NoCaben));
    if (otros.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.batchFailed', { count: otros.length }),
        description: textoDeFallo(locale, otros[0]),
      });
    return fallidos;
  };
  return { ocupado, etiquetar };
}
