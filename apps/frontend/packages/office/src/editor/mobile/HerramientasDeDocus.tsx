/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de Docus que en la cinta abren un popover, dentro de la hoja del teléfono:
 * la hoja cambia de página y enseña el mismo formulario (`ribbon/docus/cuerpos`). Baja con el
 * editor de documentos (`tipos/documento`), no con la isla.
 */
import type { JSX } from 'preact';
import type { DocsKey } from '../../i18n';
import { getEditorRoot, insertText } from '../canvas/exec';
import { estadoDeSeccion } from '../canvas/ordenesDeSeccion';
import { captureSelection } from '../ribbon/emergente';
import {
  AspectoDeTexto,
  AutocorreccionCuerpo,
  BordeDeParrafoCuerpo,
  ConvertirCuerpo,
  CapitalCuerpo,
  GuionesCuerpo,
  LineasCuerpo,
  EnlaceCuerpo,
  ListaCuerpo,
  MarcadoresCuerpo,
  NumeroDePaginaCuerpo,
  OrdenarTablaCuerpo,
  PapelCuerpo,
  PortadaCuerpo,
  SaltoDeSeccionCuerpo,
  SimbolosCuerpo,
} from '../ribbon/docus/cuerpos';
import { ControlesDeCuadro } from '../ribbon/docus/CuadroDeTexto';
import { ProtegerSeccionCuerpo } from '../ribbon/docus/ProtegerSeccion';
import { EstiloDeCitaCuerpo } from '../ribbon/tabs/Bibliografia';
import { insertPageField } from '../ribbon/tabs/Insertar';
import type { EditorCommand, EditorContext, PageSetup } from '../types';
import { SectionLabel, ToggleRow } from './piezas';

export type Herramienta =
  | 'aspecto'
  | 'enlace'
  | 'cuadro'
  | 'marcadores'
  | 'capital'
  | 'portada'
  | 'simbolos'
  | 'textoATabla'
  | 'numero'
  | 'lista'
  | 'borde'
  | 'papel'
  | 'salto'
  | 'ordenar'
  | 'tablaATexto'
  | 'autocorreccion'
  | 'lineas'
  | 'guiones'
  | 'seccion'
  | 'citas';

export interface HerramientaProps {
  cual: Herramienta;
  ctx: EditorContext;
  close: () => void;
  aplicarPagina: (cambio: Partial<PageSetup>) => void;
}

/** Los tres interruptores de los encabezados, que en la cinta están en Insertar. */
function EncabezadosDeSeccion({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t, exec } = ctx;
  const { i, primera, pares, vinculada } = estadoDeSeccion();
  const fila = (rotulo: DocsKey, checked: boolean, comando: EditorCommand): JSX.Element => (
    <ToggleRow
      label={t(rotulo)}
      checked={checked}
      disabled={ctx.soloLectura}
      onToggle={() => exec(comando)}
    />
  );
  return (
    <div class="space-y-1">
      <SectionLabel>{t('group.headerFooter')}</SectionLabel>
      {fila('insert.differentFirstPage', primera, 'differentFirstPage')}
      {fila('sheet.hf.evenDiff', pares, 'oddEvenHeaders')}
      {i > 0 && fila('insert.linkHeaders', vinculada, 'linkHeaders')}
    </div>
  );
}

export function HerramientaDeDocus(p: HerramientaProps): JSX.Element {
  const { ctx, close } = p;
  switch (p.cual) {
    case 'aspecto':
      return <AspectoDeTexto ctx={ctx} />;
    case 'enlace':
      return <EnlaceCuerpo ctx={ctx} close={close} />;
    case 'cuadro':
      return (
        <div class="flex flex-wrap items-center gap-2">
          <ControlesDeCuadro ctx={ctx} />
        </div>
      );
    case 'capital':
      return <CapitalCuerpo ctx={ctx} close={close} />;
    case 'portada':
      return <PortadaCuerpo ctx={ctx} close={close} />;
    case 'marcadores':
      return <MarcadoresCuerpo ctx={ctx} close={close} />;
    case 'simbolos':
      return (
        <SimbolosCuerpo
          ctx={ctx}
          alElegir={(c) => {
            insertText(c, true);
            close();
          }}
        />
      );
    case 'textoATabla':
      return <ConvertirCuerpo ctx={ctx} close={close} sentido="textToTable" />;
    case 'tablaATexto':
      return <ConvertirCuerpo ctx={ctx} close={close} sentido="tableToText" />;
    case 'numero':
      return (
        <NumeroDePaginaCuerpo
          ctx={ctx}
          close={close}
          insertar={() => {
            getEditorRoot()?.focus({ preventScroll: true });
            insertPageField(captureSelection(), ctx.t);
          }}
        />
      );
    case 'lista':
      return <ListaCuerpo ctx={ctx} close={close} />;
    case 'borde':
      return <BordeDeParrafoCuerpo ctx={ctx} />;
    case 'papel':
      return <PapelCuerpo ctx={ctx} close={close} aplicar={p.aplicarPagina} />;
    case 'lineas':
      return <LineasCuerpo ctx={ctx} close={close} aplicar={p.aplicarPagina} />;
    case 'guiones':
      return <GuionesCuerpo ctx={ctx} close={close} aplicar={p.aplicarPagina} />;
    case 'salto':
      return (
        <>
          <SaltoDeSeccionCuerpo ctx={ctx} close={close} />
          <EncabezadosDeSeccion ctx={ctx} />
        </>
      );
    case 'ordenar':
      return <OrdenarTablaCuerpo ctx={ctx} close={close} />;
    case 'autocorreccion':
      return <AutocorreccionCuerpo ctx={ctx} />;
    case 'seccion':
      return <ProtegerSeccionCuerpo ctx={ctx} close={close} />;
    case 'citas':
      return <EstiloDeCitaCuerpo ctx={ctx} close={close} />;
  }
}
