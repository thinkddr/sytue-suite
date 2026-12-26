/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos personas en la misma celda: el servicio no ha escrito lo de esta porque lo que hay
 * ya no es lo que veía. Se enseñan las dos versiones y se elige con cuál quedarse; si han
 * chocado varias a la vez (pegar, rellenar, la ficha), una sola pregunta para todas.
 * Cerrar es quedarse con la otra, que es lo que hay. Fyne: `choque.go`.
 */
import type { JSX } from 'preact';
import { useCallback, useState } from 'preact/hooks';
import { ConfirmDialog } from '@sytue/ui';
import type { BasesField, BasesRecord, BasesValue } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { etiquetaDeRegistro, textoEnTarjeta } from '../lib/valores.js';

/** Una celda que no se ha escrito: el registro como está ahora y lo que se quería poner. */
export interface Choque {
  registro: BasesRecord;
  campo: string;
  enlace: boolean;
  mio: BasesValue;
}

interface Pregunta {
  chocan: readonly Choque[];
  resolver: (mia: boolean) => void;
}

function Version({ rotulo, texto }: { rotulo: string; texto: string }): JSX.Element {
  return (
    <section class="border-border bg-bg-subtle grid gap-1 rounded-md border p-3">
      <h4 class="sytue-meta font-semibold">{rotulo}</h4>
      <p class="text-text text-sm break-words whitespace-pre-line">{texto}</p>
    </section>
  );
}

export function useChoques(
  t: T,
  /** Los campos de la tabla de un registro: puede no ser la que se mira. */
  camposDe: (r: BasesRecord) => readonly BasesField[],
  etiquetas: Record<string, Map<string, string>>,
): {
  /** Pregunta con cuál quedarse: true, con la de quien escribe. */
  elegir: (chocan: readonly Choque[]) => Promise<boolean>;
  dialogo: JSX.Element | null;
} {
  // En cola: dos guardados seguidos pueden chocar los dos, y cada uno espera su respuesta.
  const [cola, setCola] = useState<readonly Pregunta[]>([]);
  const elegir = useCallback(
    (chocan: readonly Choque[]) =>
      new Promise<boolean>((resolver) => setCola((q) => [...q, { chocan, resolver }])),
    [],
  );
  const pregunta = cola[0];
  if (!pregunta) return { elegir, dialogo: null };

  const { chocan, resolver } = pregunta;
  const cerrar = (mia: boolean): void => {
    setCola((q) => q.filter((x) => x !== pregunta));
    resolver(mia);
  };
  const leer = (c: BasesField, r: BasesRecord): string =>
    c.kind === 'checkbox'
      ? t(r.data[c.id] === true ? 'view.checked' : 'view.unchecked')
      : textoEnTarjeta(c, r, etiquetas) || t('conflict.empty');
  const clave = (c: Choque): string => `${c.registro.id}:${c.campo}`;

  const dialogo = (
    <ConfirmDialog
      key={chocan.map(clave).join()}
      open
      title={
        chocan.length === 1 ? t('conflict.title') : t('conflict.titleMany', { n: chocan.length })
      }
      cancelLabel={t('conflict.keepTheirs')}
      confirmLabel={t('conflict.keepMine')}
      onClose={() => cerrar(false)}
      onConfirm={() => cerrar(true)}
    >
      {chocan.map((x) => {
        const campos = camposDe(x.registro);
        const c = campos.find((y) => y.id === x.campo);
        if (!c) return null; // el campo se ha borrado mientras tanto
        const mio: BasesRecord = x.enlace
          ? { ...x.registro, links: { ...x.registro.links, [c.id]: x.mio as string[] } }
          : { ...x.registro, data: { ...x.registro.data, [c.id]: x.mio } };
        return (
          <section key={clave(x)} class="grid gap-2">
            <h3 class="text-text text-sm font-semibold break-words">
              {`${etiquetaDeRegistro(campos, x.registro)} · ${c.name}`}
            </h3>
            <Version rotulo={t('conflict.theirs')} texto={leer(c, x.registro)} />
            <Version rotulo={t('conflict.mine')} texto={leer(c, mio)} />
          </section>
        );
      })}
    </ConfirmDialog>
  );
  return { elegir, dialogo };
}
