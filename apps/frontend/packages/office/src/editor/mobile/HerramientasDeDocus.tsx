/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de Docus que en la cinta abren un popover, dentro de la hoja del teléfono:
 * la hoja cambia de página y enseña el mismo formulario (`ribbon/docus/cuerpos`). Baja con el
 * editor de documentos (`tipos/documento`), no con la isla.
 */
import type { JSX } from 'preact';
import { getEditorRoot, insertText } from '../canvas/exec';
import { captureSelection } from '../ribbon/emergente';
import {
  AspectoDeTexto,
  AutocorreccionCuerpo,
  BordeDeParrafoCuerpo,
  ConvertirCuerpo,
  EnlaceCuerpo,
  ListaCuerpo,
  MarcadoresCuerpo,
  NumeroDePaginaCuerpo,
  OrdenarTablaCuerpo,
  PapelCuerpo,
  SimbolosCuerpo,
} from '../ribbon/docus/cuerpos';
import { EstiloDeCitaCuerpo } from '../ribbon/tabs/Bibliografia';
import { insertPageField } from '../ribbon/tabs/Insertar';
import type { EditorContext, PageSetup } from '../types';

export type Herramienta =
  | 'aspecto'
  | 'enlace'
  | 'marcadores'
  | 'simbolos'
  | 'textoATabla'
  | 'numero'
  | 'lista'
  | 'borde'
  | 'papel'
  | 'ordenar'
  | 'tablaATexto'
  | 'autocorreccion'
  | 'citas';

export interface HerramientaProps {
  cual: Herramienta;
  ctx: EditorContext;
  close: () => void;
  aplicarPagina: (cambio: Partial<PageSetup>) => void;
}

export function HerramientaDeDocus(p: HerramientaProps): JSX.Element {
  const { ctx, close } = p;
  switch (p.cual) {
    case 'aspecto':
      return <AspectoDeTexto ctx={ctx} />;
    case 'enlace':
      return <EnlaceCuerpo ctx={ctx} close={close} />;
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
    case 'ordenar':
      return <OrdenarTablaCuerpo ctx={ctx} close={close} />;
    case 'autocorreccion':
      return <AutocorreccionCuerpo ctx={ctx} />;
    case 'citas':
      return <EstiloDeCitaCuerpo ctx={ctx} close={close} />;
  }
}
