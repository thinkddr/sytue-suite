/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ir a…» (g y l): escribir el nombre de una carpeta, una etiqueta o una búsqueda guardada
 * en vez de recorrer el lateral. Es la paleta de la suite con los destinos de Mail.
 */
import type { JSX } from 'preact';
import { useLayoutEffect, useState } from 'preact/hooks';
import { PaletaDeComandos, type OpcionDePaleta } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { ordenarDestinos } from '../lib/buscarTexto.js';

export interface DestinoDeIrA extends OpcionDePaleta {
  ir: () => void;
}

export function IrA({
  t,
  open,
  destinos,
  onClose,
}: {
  t: T;
  open: boolean;
  /** En el orden del lateral: carpetas, etiquetas y búsquedas guardadas. */
  destinos: readonly DestinoDeIrA[];
  onClose: () => void;
}): JSX.Element {
  const [consulta, setConsulta] = useState('');
  // Antes de pintar: después borraría lo primero que teclee quien va deprisa.
  useLayoutEffect(() => {
    if (open) setConsulta('');
  }, [open]);
  const orden = ordenarDestinos(
    destinos.map((d) => d.rotulo),
    consulta,
  );
  return (
    <PaletaDeComandos
      open={open}
      onClose={onClose}
      etiqueta={t('goTo.title')}
      rotuloCampo={t('goTo.placeholder')}
      placeholder={t('goTo.placeholder')}
      rotuloResultados={t('goTo.title')}
      sinResultados={() => t('goTo.empty')}
      consulta={consulta}
      onConsulta={setConsulta}
      opciones={orden.map((i) => destinos[i]!)}
      onElegir={(d) => {
        onClose();
        d.ir();
      }}
    />
  );
}
