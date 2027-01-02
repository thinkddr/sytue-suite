/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El menú de añadir una capa. Con algo seleccionado, los ajustes se quedan ahí dentro.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { Button, Dropdown, Icon, MenuItem } from '@sytue/ui';
import { CAPAS_NUEVAS, capaNueva, ROTULO } from '../editor/catalogo.js';
import { FORMATOS_DE_LUT, tablaDeLUT } from '../editor/nucleo.js';
import { MAX_PUNTOS_PINCEL, puntosDePincel, PUNTOS_DE_TABLA } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { GrupoDeMenu } from './MenuDeOpciones.js';
import type { OtrasFotosVivas } from './OtrasFotos.js';
import type { HistorialVivo } from './useHistorial.js';
import type { HerramientasVivas } from './useHerramientas.js';

export function AnyadirCapa({
  t,
  h,
  m,
  otras,
  alAvisar,
  alPoner,
}: {
  t: T;
  h: HistorialVivo;
  m: HerramientasVivas;
  otras: OtrasFotosVivas;
  alAvisar: (mensaje: string) => void;
  /** Hay una capa nueva: que se vean sus mandos. */
  alPoner?: () => void;
}): JSX.Element {
  const lut = useRef<HTMLInputElement>(null);
  const sinMotor = () => alAvisar(t('editor.engineFailed'));
  const abrirLUT = async (fichero: File) => {
    const tabla = await tablaDeLUT(fichero);
    if (!tabla) alAvisar(t('editor.lutBad'));
    else if (puntosDePincel(h.receta) + PUNTOS_DE_TABLA > MAX_PUNTOS_PINCEL) {
      alAvisar(t('editor.tooManyPoints'));
    } else {
      alAvisar('');
      m.usar('mover');
      m.estrenar(capaNueva('lut', { tabla }));
      alPoner?.();
    }
  };
  return (
    <>
      <Dropdown
        label={t('editor.addLayer')}
        cierraAlElegir
        trigger={(props) => (
          <Button {...props} variant="secondary" size="sm" leadingIcon={<Icon name="plus" />}>
            {t('editor.addLayer')}
          </Button>
        )}
      >
        {CAPAS_NUEVAS.map(({ rotulo, tipos }) => (
          <GrupoDeMenu key={rotulo} rotulo={t(rotulo)}>
            {/* Dentro de una vista no caben más vistas. */}
            {tipos
              .filter((tipo) => !(h.deFrente && tipo === 'proyeccion'))
              .map((tipo) => (
                <MenuItem
                  key={tipo}
                  onClick={() => {
                    if (tipo === 'lut') {
                      lut.current?.click();
                      return;
                    }
                    if (tipo === 'imagen' || tipo === 'aplicar') {
                      otras.elegir(tipo);
                      return;
                    }
                    m.usar('mover');
                    const nueva = capaNueva(
                      tipo,
                      tipo === 'texto' ? { texto: t('editor.text') } : {},
                    );
                    // De una separación se retoca casi siempre el detalle: queda elegida su capa.
                    m.estrenar(nueva, nueva.pasos?.at(-1)?.pasos?.[0]);
                    alPoner?.();
                  }}
                >
                  {t(ROTULO[tipo])}
                </MenuItem>
              ))}
          </GrupoDeMenu>
        ))}
      </Dropdown>
      <input
        ref={lut}
        type="file"
        accept={FORMATOS_DE_LUT.map((x) => `.${x}`).join(',')}
        aria-label={t('editor.lutFile')}
        class="hidden"
        onChange={(e) => {
          const fichero = e.currentTarget.files?.[0];
          // Vacío, para que elegir otra vez el mismo también cuente.
          e.currentTarget.value = '';
          if (fichero) void abrirLUT(fichero).catch(sinMotor);
        }}
      />
    </>
  );
}
