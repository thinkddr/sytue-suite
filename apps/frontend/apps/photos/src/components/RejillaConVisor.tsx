/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una lista suelta de fotos con su visor: las parecidas y las de por aquí. Se puede hacer
 * con cada una lo mismo que en la galería —corazón, papelera, descripción—, y lo que se
 * tira sale de la lista y vuelve a su sitio con «Deshacer».
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { DURACION_DESHACER, useToast } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { alaPapelera, marcarFavorita, restaurar, type Foto } from '../client/photosApi.js';
import { reponer } from '../lib/deshacer.js';
import { useVolverALaFoto } from '../lib/enfocarFoto.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { conReceta } from '../lib/recetasEnLote.js';
import { rutaEnLaGaleria } from '../lib/ruta.js';
import type { T } from '../i18n/index.js';
import { useAvisoDeFallo } from './Fallo.js';
import { alTeclearEnGaleria, Miniatura } from './PhotosApp.js';
import { Visor } from './Visor.js';

export function RejillaConVisor({
  t,
  locale,
  persona,
  fotos,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  persona: string;
  fotos: readonly Foto[];
  alCambiar: (cambio: (fotos: readonly Foto[]) => Foto[]) => void;
}): JSX.Element {
  const toast = useToast();
  const avisarFallo = useAvisoDeFallo(locale);
  const [abierta, setAbierta] = useState<string | null>(null);
  useVolverALaFoto(abierta);
  const i = fotos.findIndex((f) => f.id === abierta);
  const foto = fotos[i];
  const ver = (n: number) => setAbierta(fotos[n]?.id ?? null);

  const retocar = (id: string, parte: Partial<Foto>) =>
    alCambiar((l) => l.map((x) => (x.id === id ? { ...x, ...parte } : x)));
  const favorita = async (f: Foto, valor: boolean) => {
    try {
      await marcarFavorita(f.id, valor);
      retocar(f.id, { favorite: valor });
    } catch (e) {
      avisarFallo(e);
    }
  };
  const tirar = async (f: Foto) => {
    const n = fotos.findIndex((x) => x.id === f.id);
    const sigue = (fotos[n + 1] ?? fotos[n - 1])?.id ?? null;
    const orden = fotos.map((x) => x.id);
    try {
      await alaPapelera(f.id);
    } catch (e) {
      avisarFallo(e);
      return;
    }
    setAbierta((a) => (a === f.id ? sigue : a));
    alCambiar((l) => l.filter((x) => x.id !== f.id));
    toast.notify({
      tone: 'success',
      title: t('gallery.trashed', { count: 1 }),
      description: t('gallery.trashedStays', { count: 1 }),
      duration: DURACION_DESHACER,
      action: {
        label: t('gallery.undo'),
        onClick: () =>
          void restaurar(f.id).then(
            () => alCambiar((l) => reponer(l, [f], orden)),
            () => toast.notify({ tone: 'danger', title: t('gallery.restoreFailed', { count: 1 }) }),
          ),
      },
    });
  };

  return (
    <>
      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teselas son los botones y las paradas de Tab; la lista solo recoge sus flechas */}
      <ul class="filas" onKeyDown={alTeclearEnGaleria}>
        {fotos.map((f) => (
          <Miniatura
            key={f.id}
            foto={f}
            t={t}
            onOpen={() => setAbierta(f.id)}
            onFavorite={() => void favorita(f, !f.favorite)}
          />
        ))}
      </ul>
      {foto ? (
        <Visor
          foto={foto}
          persona={persona}
          t={t}
          locale={locale}
          onClose={() => setAbierta(null)}
          onFavorite={(f, v) => void favorita(f, v)}
          onDelete={(f) => void tirar(f)}
          onDescribe={(f, description, tags) => retocar(f.id, { description, tags })}
          onReceta={(c) => alCambiar((l) => l.map((f) => conReceta(f, [c])))}
          onVerEnGaleria={(f) => {
            window.location.href = rutaEnLaGaleria(f);
          }}
          vecinas={[fotos[i - 1], fotos[i + 1]]}
          posicion={posicionVisor(i, fotos.length)}
          onIr={ver}
          onPrev={i > 0 ? () => ver(i - 1) : undefined}
          onNext={i < fotos.length - 1 ? () => ver(i + 1) : undefined}
        />
      ) : null}
    </>
  );
}
