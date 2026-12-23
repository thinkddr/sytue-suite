/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel de Inserción del editor (PAGES-PLAN §14.1).
 * Inserción de nodos individuales y secciones de plantilla completas.
 */

import type { JSX } from 'preact';
import { Icon, type IconName } from '@sytue/ui';
import type { Sitio } from '@sytue/pages-render';
import type { BloqueInsertable } from '../modelo/operaciones';

interface PanelInsertarProps {
  componentes: Sitio['components'];
  onInsertarNodo: (bloque: BloqueInsertable) => void;
  /** La biblioteca de secciones: rótulos ya traducidos por quien monta. */
  secciones: { titulo: string; abrir: string; desc: string; onAbrir: () => void };
  onInsertarComponente: (id: string) => void;
  /** «Tabla desde Sytue Bases»: rótulo, descripción y aviso ya traducidos por quien monta. */
  bases?: { titulo: string; desc: string; aviso: string; onInsertar: () => void };
}

/*
 * El icono de cada bloque es un glifo del catálogo de @sytue/ui, no un emoji.
 * Eran catorce —🖼 🔘 📦 ⭐ 📝 📊 🗺 🛍 📄 💬 🌐…—, cada uno con el dibujo y los
 * colores que le ponga el sistema de quien mira: en la misma rejilla convivían
 * una caja marrón, una estrella amarilla y una «T» de texto, y ninguno seguía
 * al tema. Eran además los únicos emojis del cromo de esta app.
 */
const BLOQUES: Array<{
  tipo: BloqueInsertable;
  titulo: string;
  desc: string;
  icono: IconName;
}> = [
  { tipo: 'texto', titulo: 'Texto', desc: 'Párrafos, titulares y rótulos', icono: 'text' },
  { tipo: 'imagen', titulo: 'Imagen', desc: 'Fotografía con texto alternativo', icono: 'image' },
  { tipo: 'boton', titulo: 'Botón', desc: 'Llamada a la acción con enlace', icono: 'square' },
  {
    tipo: 'marco',
    titulo: 'Contenedor',
    desc: 'Caja con auto-layout (fila/columna)',
    icono: 'grid',
  },
  { tipo: 'icono', titulo: 'Icono', desc: 'Símbolo vectorial del catálogo', icono: 'corazon' },
  {
    tipo: 'formulario',
    titulo: 'Formulario',
    desc: 'Campos de contacto y consentimiento',
    icono: 'formField',
  },
  { tipo: 'tabla', titulo: 'Tabla', desc: 'Filas y columnas de datos', icono: 'table' },
  { tipo: 'mapa', titulo: 'Mapa', desc: 'Ubicación interactiva OpenStreetMap', icono: 'explorar' },
  { tipo: 'video', titulo: 'Vídeo', desc: 'Reproductor YouTube o Cast', icono: 'play' },
  {
    tipo: 'rejilla_productos',
    titulo: 'Catálogo',
    desc: 'Rejilla de productos de la tienda',
    icono: 'tag',
  },
  { tipo: 'menu', titulo: 'Menú', desc: 'Navegación entre páginas', icono: 'menu' },
  {
    tipo: 'pdf',
    titulo: 'Descarga PDF',
    desc: 'Enlace para ver o descargar documento',
    icono: 'download',
  },
  {
    tipo: 'whatsapp',
    titulo: 'WhatsApp',
    desc: 'Botón directo a chat de WhatsApp',
    icono: 'comment',
  },
  { tipo: 'redes', titulo: 'Redes', desc: 'Iconos sociales con enlaces', icono: 'globe' },
];

export function PanelInsertar({
  componentes,
  onInsertarNodo,
  secciones,
  onInsertarComponente,
  bases,
}: PanelInsertarProps): JSX.Element {
  return (
    <div class="flex h-full flex-col overflow-y-auto p-3">
      {/* Bloques individuales */}
      <div class="mb-4">
        <h3 class="text-text-muted mb-2 text-xs font-semibold">Bloques y componentes</h3>
        <div class="grid grid-cols-2 gap-2">
          {BLOQUES.map((b) => (
            <button
              key={b.tipo}
              type="button"
              onClick={() => onInsertarNodo(b.tipo)}
              class="border-border hover:bg-bg-subtle hover:border-primary flex flex-col items-start rounded-lg border p-2.5 text-left transition-colors"
            >
              <div class="mb-1 flex items-center gap-1.5">
                <Icon name={b.icono} size={16} class="text-text-muted shrink-0" />
                <span class="text-text text-xs font-semibold">{b.titulo}</span>
              </div>
              <p class="text-text-muted line-clamp-2 text-[10px] leading-tight">{b.desc}</p>
            </button>
          ))}
        </div>
        {bases ? (
          <div class="mt-2">
            <button
              type="button"
              onClick={bases.onInsertar}
              class="border-border hover:bg-bg-subtle hover:border-primary flex w-full flex-col items-start rounded-lg border p-2.5 text-left transition-colors"
            >
              <span class="text-text text-xs font-semibold">{bases.titulo}</span>
              <span class="text-text-muted text-[10px] leading-tight">{bases.desc}</span>
            </button>
            {bases.aviso ? (
              <p role="alert" class="text-danger-text mt-1 text-xs">
                {bases.aviso}
              </p>
            ) : null}
          </div>
        ) : null}
      </div>

      {componentes.length > 0 && (
        <div class="mb-4">
          <h3 class="text-text-muted mb-2 text-xs font-semibold">Componentes guardados</h3>
          <div class="flex flex-col gap-2">
            {componentes.map((componente) => (
              <button
                key={componente.id}
                type="button"
                onClick={() => onInsertarComponente(componente.id)}
                class="border-border hover:bg-bg-subtle hover:border-primary flex items-center justify-between rounded-lg border p-3 text-left transition-colors"
              >
                <span class="text-text text-xs font-semibold">{componente.name}</span>
                <span class="text-primary-text text-xs font-bold">+</span>
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Secciones completas */}
      <div class="mb-4">
        <h3 class="text-text-muted mb-2 text-xs font-semibold">{secciones.titulo}</h3>
        <button
          type="button"
          onClick={secciones.onAbrir}
          class="border-border hover:bg-bg-subtle hover:border-primary sytue-focus-ring flex w-full flex-col items-start rounded-lg border p-2.5 text-left transition-colors"
        >
          <span class="text-text text-xs font-semibold">{secciones.abrir}</span>
          <span class="text-text-muted text-[10px] leading-tight">{secciones.desc}</span>
        </button>
      </div>
    </div>
  );
}
