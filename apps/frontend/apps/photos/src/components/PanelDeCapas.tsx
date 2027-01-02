/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las capas de una edición: la herramienta que se está usando, la lista —arriba, la que está
 * encima— y los mandos de la elegida.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { formatList, type Locale } from '@sytue/i18n';
import { Dropdown, Icon, IconButton, MenuItem } from '@sytue/ui';
import type { GaleriaDelEditor } from '../client/galeriaDelEditor.js';
import { FORMATOS_DE_LUT, lutDe, type FormatoDeLUT } from '../editor/nucleo.js';
import type { Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { descargarBlob } from '../lib/descargar.js';
import { AnyadirCapa } from './AnyadirCapa.js';
import { Geometria } from './Geometria.js';
import { InspectorDeCapa } from './InspectorDeCapa.js';
import { ListaDeCapas, nombreDe } from './ListaDeCapas.js';
import { GrupoDeMenu } from './MenuDeOpciones.js';
import { OpcionesDeHerramienta } from './OpcionesDeHerramienta.js';
import type { OtrasFotosVivas } from './OtrasFotos.js';
import type { HistorialVivo } from './useHistorial.js';
import type { HerramientasVivas } from './useHerramientas.js';

export function PanelDeCapas({
  t,
  locale,
  h,
  m,
  nombre,
  galeria,
  otras,
  alAvisar,
  alEditarDeFrente,
}: {
  t: T;
  locale: Locale;
  h: HistorialVivo;
  m: HerramientasVivas;
  /** El de la foto. */
  nombre: string;
  galeria: GaleriaDelEditor;
  otras: OtrasFotosVivas;
  alAvisar: (mensaje: string) => void;
  /** Abre la vista elegida; `null` mientras no hay foto. */
  alEditarDeFrente: (() => void) | null;
}): JSX.Element {
  /** Lo que no cupo en la última tabla: se dice mientras la receta sea esa. */
  const [fuera, setFuera] = useState<{ de: Receta; names: string } | null>(null);
  const sinMotor = () => alAvisar(t('editor.engineFailed'));
  const exportarLUT = async (formato: FormatoDeLUT) => {
    const titulo = nombre.replace(/\.[^.]*$/, '').slice(0, 100) || t('editor.lut');
    const { fichero, fuera: noCaben } = await lutDe(h.receta, formato, titulo);
    descargarBlob(new Blob([fichero]), `${titulo}.${formato}`);
    const names = formatList(
      locale,
      noCaben.map((p) => nombreDe(t, p)),
    );
    setFuera(noCaben.length > 0 ? { de: h.receta, names } : null);
  };
  const { sueltas, elegida, capa } = m;
  return (
    <>
      <OpcionesDeHerramienta {...{ t, locale, m, otras, alAvisar }} />
      <div class="flex items-center justify-between gap-2">
        <AnyadirCapa {...{ t, h, m, otras, alAvisar }} />
        <Dropdown
          label={t('editor.lutExport')}
          align="end"
          cierraAlElegir
          trigger={(props) => (
            <IconButton {...props} label={t('editor.lutExport')} size="sm">
              <Icon name="download" size={16} />
            </IconButton>
          )}
        >
          <GrupoDeMenu rotulo={t('editor.lutExport')}>
            {FORMATOS_DE_LUT.map((formato) => (
              <MenuItem
                key={formato}
                disabled={h.receta.pasos.length === 0}
                onClick={() => void exportarLUT(formato).catch(sinMotor)}
              >
                {`.${formato}`}
              </MenuItem>
            ))}
          </GrupoDeMenu>
        </Dropdown>
      </div>
      <p role="status" class="text-text-muted text-xs empty:hidden">
        {fuera?.de === h.receta ? t('editor.lutSkipped', { names: fuera.names }) : null}
      </p>
      {sueltas.length === 0 ? (
        <p class="text-text-muted text-sm">{t('editor.noLayers')}</p>
      ) : (
        <ListaDeCapas t={t} h={h} m={m} />
      )}
      <Geometria {...{ t, m }} />
      {capa?.bloqueo ? (
        <p class="text-text-muted text-sm">{t('editor.layerIsLocked')}</p>
      ) : capa ? (
        <section
          aria-label={nombreDe(t, capa)}
          // Otra capa, otros mandos: el campo de texto no se queda con lo de la anterior.
          key={elegida}
          class="flex flex-col gap-3"
        >
          <InspectorDeCapa
            {...{ t, locale, m, capa, galeria, otras, alEditarDeFrente }}
            receta={h.receta}
            alFallar={sinMotor}
          />
        </section>
      ) : null}
    </>
  );
}
