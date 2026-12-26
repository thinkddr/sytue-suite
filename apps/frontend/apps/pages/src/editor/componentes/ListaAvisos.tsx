/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los avisos del diseño, uno a uno, con el botón que lleva al bloque. Primero los que impiden guardar.
 */

import type { JSX } from 'preact';
import { Badge, EmptyState, Modal } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { ClaveMensaje } from '../../i18n/index.js';
import type { AvisoDiseno } from '../modelo/avisos';
import { traductorDe } from '../contexto';

/** Los que tienen explicación propia; el resto sale con su código, que es lo que pide soporte. */
export const CODIGOS_AVISO = [
  'texto_vacio',
  'alt_falta',
  'etiqueta_falta',
  'traduccion_falta',
  'enlace_roto',
  'ancla_rota',
  'h1_varios',
  'salto_encabezado',
  'relleno_sin_minimo',
  'recurso_falta',
  'url',
  'limite',
  'slug_falta',
  'slug_duplicado',
] as const;

interface ListaAvisosProps {
  locale: Locale;
  avisos: AvisoDiseno[];
  onIr: (aviso: AvisoDiseno) => void;
  onCerrar: () => void;
}

export function ListaAvisos({ locale, avisos, onIr, onCerrar }: ListaAvisosProps): JSX.Element {
  const t = traductorDe(locale);
  const donde = (a: AvisoDiseno): string => {
    const lugar =
      a.zona === 'sitio'
        ? t('settings.title')
        : a.zona === 'pagina'
          ? t('seo.on_page', { page: a.nombre })
          : a.nombre;
    return a.idioma ? `${lugar} (${a.idioma})` : lugar;
  };
  return (
    <Modal open onClose={onCerrar} title={t('editor.warn.title')} placement="right">
      {avisos.length === 0 ? (
        <EmptyState icon="check" title={t('editor.warn.none')} />
      ) : (
        <ul class="flex flex-col gap-2">
          {avisos.map((a) => {
            const conocido = CODIGOS_AVISO.some((c) => c === a.codigo);
            return (
              <li key={`${a.codigo}${a.ruta}`}>
                <button
                  type="button"
                  class="sytue-focus-ring border-border hover:bg-bg-subtle flex w-full flex-col items-start gap-1 rounded-lg border p-3 text-left"
                  onClick={() => onIr(a)}
                >
                  <span class="text-text text-sm">
                    {conocido
                      ? t(`editor.warn.code.${a.codigo}` as ClaveMensaje)
                      : t('editor.warn.other', { codigo: a.codigo })}
                  </span>
                  <span class="text-text-muted text-xs">{donde(a)}</span>
                  {a.grave ? <Badge tone="danger">{t('editor.warn.blocking')}</Badge> : null}
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </Modal>
  );
}
