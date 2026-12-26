/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel de Propiedades del editor (PAGES-PLAN §14.1, P25).
 * Orden fijo: CONTENIDO -> ESTILO -> DISEÑO.
 * Rótulos en lenguaje llano, iconos de alineación y soporte para overrides por punto de corte.
 */

import { useState } from 'preact/hooks';
import type { JSX } from 'preact';
import type { Estilo, Layout, Nodo, Seccion, Sitio, Tamano } from '@sytue/pages-render';
import { ANCLAS_RESERVADAS, ESTILOS_TEXTO } from '@sytue/pages-render';
import { Checkbox, FieldGroup, Icon, IconButton, Input, Toolbar } from '@sytue/ui';
import type { PuntoDeCorte } from '../modelo/tipos';
import { IconoAutoLayoutColumna, IconoAutoLayoutFila } from '../iconos';
import { TACTIL, traductorDe, type ContextoEditor } from '../contexto';
import type { ParcheEstilo } from '../modelo/operaciones';
import { CampoImagen } from '../paneles/VistaCompartir';
import { ControlesTexto } from './ControlesTexto';
import { EditorCampos } from './EditorCampos';
import { EditorMenu } from './EditorMenu';
import { EditorTabla } from './EditorTabla';
import { EditorTextoRico } from './EditorTextoRico';
import { SelectorEnlace } from './SelectorEnlace';

interface PanelPropiedadesProps {
  nodo: Nodo | Seccion | null;
  ctx: ContextoEditor;
  puntoDeCorte: PuntoDeCorte;
  /** `tecleo`: viene de escribir; varias letras seguidas se deshacen de una vez. */
  onActualizarContenido: (parche: Record<string, unknown>, tecleo?: boolean) => void;
  onActualizarEstilo: (parche: ParcheEstilo) => void;
  onActualizarLayout: (parche: Partial<Layout>) => void;
  onActualizarTamano: (parche: Partial<Tamano>) => void;
  onRestablecerOverride: () => void;
  onCopiar: () => void;
  onCortar: () => void;
  onPegar: () => void;
}

/** Los ajustes de un punto de corte; un `null` quita el valor heredado. */
const sinNulos = (e: object | undefined): Estilo =>
  Object.fromEntries(Object.entries(e ?? {}).map(([k, v]) => [k, v ?? undefined])) as Estilo;

export function PanelPropiedades({
  nodo,
  ctx,
  puntoDeCorte,
  onActualizarContenido,
  onActualizarEstilo,
  onActualizarLayout,
  onActualizarTamano,
  onRestablecerOverride,
  onCopiar,
  onCortar,
  onPegar,
}: PanelPropiedadesProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [seccionPlegada, setSeccionPlegada] = useState<{
    contenido: boolean;
    estilo: boolean;
    diseno: boolean;
  }>({
    contenido: false,
    estilo: false,
    diseno: false,
  });

  const portapapeles = (
    <Toolbar
      aria-label={t('editor.clip.toolbar')}
      class="border-border flex shrink-0 gap-0.5 border-b px-3 py-1"
    >
      <IconButton label={t('domains.copy')} showTitle disabled={!nodo} onClick={onCopiar}>
        <Icon name="copies" size={14} />
      </IconButton>
      <IconButton
        label={t('editor.clip.cut')}
        showTitle
        disabled={!nodo || nodo.locked === true}
        onClick={onCortar}
      >
        <Icon name="recorte" size={14} />
      </IconButton>
      <IconButton label={t('editor.clip.paste')} showTitle onClick={onPegar}>
        <Icon name="clip" size={14} />
      </IconButton>
    </Toolbar>
  );

  if (!nodo) {
    return (
      <div class="flex min-h-0 flex-1 flex-col">
        {portapapeles}
        <div class="text-text-muted flex h-full flex-col items-center justify-center p-6 text-center">
          <p class="text-xs">
            Selecciona un elemento en el lienzo o en las capas para ver sus propiedades.
          </p>
        </div>
      </div>
    );
  }

  // Se lee y se escribe en el MISMO idioma, el elegido arriba: antes se leía el principal y se
  // escribía el activo, y editar en inglés pisaba la traducción con el texto en español.
  const defLang = ctx.idioma;
  const esContenedor = nodo.type === 'frame' || nodo.type === 'section' || nodo.type === 'form';
  const nodoLayout = esContenedor ? nodo.layout : undefined;
  const layout = (puntoDeCorte !== 'desktop' && nodo.breakpoints?.[puntoDeCorte]?.layout
    ? { ...nodoLayout, ...nodo.breakpoints[puntoDeCorte]?.layout }
    : nodoLayout) ?? {
    direction: 'column',
    gap: 16,
    padding: [0, 0, 0, 0],
    align: 'start',
    justify: 'start',
    wrap: false,
  };

  // Lo que se ve en el punto de corte activo, que es lo que se está cambiando.
  const estilo: Estilo = {
    ...nodo.style,
    ...(puntoDeCorte === 'mobile' ? sinNulos(nodo.breakpoints?.tablet?.style) : {}),
    ...(puntoDeCorte !== 'desktop' ? sinNulos(nodo.breakpoints?.[puntoDeCorte]?.style) : {}),
  };
  const tamano = (puntoDeCorte !== 'desktop' && nodo.breakpoints?.[puntoDeCorte]?.size
    ? { ...nodo.size, ...nodo.breakpoints[puntoDeCorte]?.size }
    : nodo.size) ?? {
    width: 'hug',
    height: 'hug',
  };

  const tieneOverride =
    puntoDeCorte !== 'desktop' && nodo.breakpoints?.[puntoDeCorte] !== undefined;

  const alternarSeccion = (sec: 'contenido' | 'estilo' | 'diseno') => {
    setSeccionPlegada((prev) => ({ ...prev, [sec]: !prev[sec] }));
  };

  return (
    <div class="flex min-h-0 flex-1 flex-col">
      {portapapeles}
      <div class="flex h-full flex-col overflow-y-auto p-3 text-xs">
        {/* Cabecera del nodo seleccionado */}
        <div class="border-border mb-3 border-b pb-2">
          <div class="flex items-center justify-between">
            <span class="text-text-muted text-xs font-semibold">{nodo.type}</span>
            {tieneOverride && (
              <div class="flex items-center gap-1.5">
                <span class="rounded bg-amber-500/20 px-1.5 py-0.5 text-[10px] font-semibold text-amber-600">
                  Override: {puntoDeCorte}
                </span>
                <button
                  type="button"
                  onClick={onRestablecerOverride}
                  class="text-primary-text text-[10px] font-medium hover:text-[var(--sytue-primary-hover)]"
                >
                  Restablecer
                </button>
              </div>
            )}
          </div>
          <h3 class="text-text truncate text-sm font-semibold">
            {nodo.name || (nodo.type === 'section' ? `Sección ${nodo.kind || ''}` : nodo.type)}
          </h3>
        </div>

        {/* 1. CONTENIDO */}
        <div class="border-border bg-surface mb-3 rounded-lg border">
          <button
            type="button"
            onClick={() => alternarSeccion('contenido')}
            class="text-text flex w-full items-center justify-between p-2.5 font-semibold"
          >
            <span>CONTENIDO</span>
            <span class="text-text-muted text-xs">{seccionPlegada.contenido ? '+' : '−'}</span>
          </button>

          {!seccionPlegada.contenido && (
            <div class="border-border flex flex-col gap-2.5 border-t p-2.5">
              {/* Texto */}
              {nodo.type === 'text' && (
                <EditorTextoRico
                  key={`${nodo.id}-${defLang}`}
                  ctx={ctx}
                  tramos={nodo.content[defLang] ?? []}
                  onCambiar={(tramos, tecleo) =>
                    onActualizarContenido(
                      { content: { ...nodo.content, [defLang]: tramos } },
                      tecleo,
                    )
                  }
                />
              )}

              {/* Imagen */}
              {nodo.type === 'image' && (
                <>
                  <CampoImagen
                    ctx={ctx}
                    etiqueta={t('editor.files.image')}
                    valor={nodo.src}
                    onCambiar={(src) => src && onActualizarContenido({ src })}
                  />
                  <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                    <span>Texto alternativo (alt)</span>
                    <input
                      type="text"
                      value={nodo.alt?.[defLang] || ''}
                      onInput={(e) =>
                        onActualizarContenido(
                          { alt: { ...nodo.alt, [defLang]: (e.target as HTMLInputElement).value } },
                          true,
                        )
                      }
                      class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                    />
                  </label>
                  <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                    <span>Ajuste de imagen</span>
                    <select
                      value={nodo.fit || 'cover'}
                      onChange={(e) =>
                        onActualizarContenido({ fit: (e.target as HTMLSelectElement).value })
                      }
                      class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                    >
                      <option value="cover">Cubrir espacio (cover)</option>
                      <option value="contain">Contener completa (contain)</option>
                    </select>
                  </label>
                  <SelectorEnlace
                    ctx={ctx}
                    opcional
                    valor={nodo.link}
                    onCambiar={(link) => onActualizarContenido({ link })}
                  />
                </>
              )}

              {/* Botón */}
              {nodo.type === 'button' && (
                <>
                  <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                    <span>Rótulo ({defLang})</span>
                    <input
                      type="text"
                      value={nodo.label?.[defLang] || ''}
                      onInput={(e) =>
                        onActualizarContenido(
                          {
                            label: {
                              ...nodo.label,
                              [defLang]: (e.target as HTMLInputElement).value,
                            },
                          },
                          true,
                        )
                      }
                      class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                    />
                  </label>
                  <SelectorEnlace
                    ctx={ctx}
                    valor={nodo.action}
                    onCambiar={(action) => action && onActualizarContenido({ action })}
                  />
                  <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                    <span>Variante visual</span>
                    <select
                      value={nodo.variant || 'primary'}
                      onChange={(e) =>
                        onActualizarContenido({ variant: (e.target as HTMLSelectElement).value })
                      }
                      class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                    >
                      <option value="primary">Primario (destacado)</option>
                      <option value="secondary">Secundario</option>
                      <option value="ghost">Transparente</option>
                    </select>
                  </label>
                </>
              )}

              {/* Formulario */}
              {nodo.type === 'form' && (
                <>
                  <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                    <span>Botón de envío ({defLang})</span>
                    <input
                      type="text"
                      value={nodo.submit?.[defLang] || ''}
                      onInput={(e) =>
                        onActualizarContenido(
                          {
                            submit: {
                              ...nodo.submit,
                              [defLang]: (e.target as HTMLInputElement).value,
                            },
                          },
                          true,
                        )
                      }
                      class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                    />
                  </label>
                  <EditorCampos ctx={ctx} nodo={nodo} onCambiar={onActualizarContenido} />
                </>
              )}

              {/* Menú */}
              {nodo.type === 'menu' && (
                <EditorMenu
                  ctx={ctx}
                  items={nodo.items}
                  onCambiar={(items, tecleo) => onActualizarContenido({ items }, tecleo)}
                />
              )}

              {/* Tabla */}
              {nodo.type === 'table' && (
                <EditorTabla ctx={ctx} nodo={nodo} onCambiar={onActualizarContenido} />
              )}

              {/* Contenedor enlazado: solo el `div` admite enlace. */}
              {nodo.type === 'frame' && nodo.tag === 'div' && (
                <SelectorEnlace
                  ctx={ctx}
                  opcional
                  valor={nodo.link}
                  onCambiar={(link) => onActualizarContenido({ link })}
                />
              )}

              {/* Sección: el nombre al que apuntan los enlaces */}
              {nodo.type === 'section' && (
                <CampoAncla
                  key={nodo.id}
                  ctx={ctx}
                  seccion={nodo}
                  onCambiar={(anchor) => onActualizarContenido({ anchor })}
                />
              )}

              {/* Incrustado / Video / Mapa */}
              {nodo.type === 'embed' && (
                <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                  <span>Referencia / ID</span>
                  <input
                    type="text"
                    value={nodo.ref || ''}
                    onInput={(e) =>
                      onActualizarContenido({ ref: (e.target as HTMLInputElement).value }, true)
                    }
                    class="border-border bg-bg text-text h-7 w-full rounded border px-2 font-mono text-xs"
                  />
                </label>
              )}
            </div>
          )}
        </div>

        {/* 2. ESTILO */}
        <div class="border-border bg-surface mb-3 rounded-lg border">
          <button
            type="button"
            onClick={() => alternarSeccion('estilo')}
            class="text-text flex w-full items-center justify-between p-2.5 font-semibold"
          >
            <span>ESTILO</span>
            <span class="text-text-muted text-xs">{seccionPlegada.estilo ? '+' : '−'}</span>
          </button>

          {!seccionPlegada.estilo && (
            <div class="border-border flex flex-col gap-2.5 border-t p-2.5">
              {/* Tipografía (si tiene texto) */}
              {nodo.type === 'text' && (
                <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                  <span>Estilo de texto</span>
                  <select
                    value={estilo.text?.preset || 'body'}
                    onChange={(e) =>
                      onActualizarEstilo({
                        text: {
                          preset: (e.target as HTMLSelectElement)
                            .value as (typeof ESTILOS_TEXTO)[number],
                        },
                      })
                    }
                    class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                  >
                    {ESTILOS_TEXTO.map((p) => (
                      <option key={p} value={p}>
                        {p.toUpperCase()}
                      </option>
                    ))}
                  </select>
                </label>
              )}

              {(nodo.type === 'text' || nodo.type === 'button' || nodo.type === 'table') && (
                <ControlesTexto
                  key={`${nodo.id}-${puntoDeCorte}`}
                  ctx={ctx}
                  texto={estilo.text}
                  conAlineacion={nodo.type !== 'button'}
                  onCambiar={(text) => onActualizarEstilo({ text })}
                />
              )}

              {/* Color del texto */}
              <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                <span>Color del texto</span>
                <select
                  value={estilo.color || '$text'}
                  onChange={(e) =>
                    onActualizarEstilo({ color: (e.target as HTMLSelectElement).value })
                  }
                  class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                >
                  <option value="$text">Texto principal ($text)</option>
                  <option value="$primary">Primario ($primary)</option>
                  <option value="$on_primary">Sobre primario ($on_primary)</option>
                  <option value="$muted">Secundario ($muted)</option>
                </select>
              </label>

              {/* Fondo */}
              {esContenedor && (
                <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                  <span>Fondo</span>
                  <select
                    value={typeof estilo.background === 'string' ? estilo.background : ''}
                    onChange={(e) => {
                      const val = (e.target as HTMLSelectElement).value;
                      onActualizarEstilo({ background: val || undefined });
                    }}
                    class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                  >
                    <option value="">Transparente</option>
                    <option value="$background">Fondo del sitio ($background)</option>
                    <option value="$primary">Color primario ($primary)</option>
                    <option value="$muted">Atenuado ($muted)</option>
                  </select>
                </label>
              )}

              {/* Borde y radio */}
              <div class="grid grid-cols-2 gap-2">
                <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                  <span>Radio</span>
                  <select
                    value={estilo.radius || ''}
                    onChange={(e) => {
                      const val = (e.target as HTMLSelectElement).value;
                      onActualizarEstilo({
                        radius: val === '$sm' || val === '$md' || val === '$lg' ? val : undefined,
                      });
                    }}
                    class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                  >
                    <option value="">Ninguno (0)</option>
                    <option value="$sm">Pequeño ($sm)</option>
                    <option value="$md">Medio ($md)</option>
                    <option value="$lg">Grande ($lg)</option>
                  </select>
                </label>
                <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                  <span>Sombra</span>
                  <select
                    value={estilo.shadow || 'none'}
                    onChange={(e) =>
                      onActualizarEstilo({
                        shadow: (e.target as HTMLSelectElement).value as
                          'none' | 'sm' | 'md' | 'lg',
                      })
                    }
                    class="border-border bg-bg text-text h-7 w-full rounded border px-2 text-xs"
                  >
                    <option value="none">Sin sombra</option>
                    <option value="sm">Suave (sm)</option>
                    <option value="md">Media (md)</option>
                    <option value="lg">Elevada (lg)</option>
                  </select>
                </label>
              </div>
            </div>
          )}
        </div>

        {/* 3. DISEÑO (AUTO-LAYOUT Y TAMAÑO) */}
        <div class="border-border bg-surface mb-3 rounded-lg border">
          <button
            type="button"
            onClick={() => alternarSeccion('diseno')}
            class="text-text flex w-full items-center justify-between p-2.5 font-semibold"
          >
            <span>DISEÑO</span>
            <span class="text-text-muted text-xs">{seccionPlegada.diseno ? '+' : '−'}</span>
          </button>

          {!seccionPlegada.diseno && (
            <div class="border-border flex flex-col gap-2.5 border-t p-2.5">
              {/* Tamaño ancho y alto */}
              <div>
                <span class="text-text-muted mb-1 block text-[11px]">Ancho</span>
                <div class="grid grid-cols-3 gap-1">
                  {(['hug', 'fill', 'fixed'] as const).map((modo) => {
                    const esActivo =
                      modo === 'fixed' ? typeof tamano.width === 'number' : tamano.width === modo;
                    return (
                      <button
                        key={modo}
                        type="button"
                        onClick={() => {
                          if (modo === 'fixed') onActualizarTamano({ width: 300 });
                          else onActualizarTamano({ width: modo });
                        }}
                        class={`rounded py-1 text-center text-[10px] font-medium transition-colors ${
                          esActivo
                            ? 'bg-primary font-semibold text-[var(--sytue-on-primary)]'
                            : 'border-border bg-bg-subtle text-text border'
                        }`}
                      >
                        {modo === 'hug' ? 'Ajustar' : modo === 'fill' ? 'Llenar' : 'Fijo (px)'}
                      </button>
                    );
                  })}
                </div>
                {typeof tamano.width === 'number' && (
                  <input
                    type="number"
                    min={20}
                    max={2000}
                    value={tamano.width}
                    onInput={(e) =>
                      onActualizarTamano({ width: Number((e.target as HTMLInputElement).value) })
                    }
                    class="border-border bg-bg text-text mt-1.5 h-7 w-full rounded border px-2 text-xs"
                  />
                )}
              </div>

              {/* Auto-Layout (si es contenedor) */}
              {esContenedor && (
                <>
                  <div>
                    <span class="text-text-muted mb-1 block text-[11px]">Disposición</span>
                    <div class="grid grid-cols-2 gap-1.5">
                      <button
                        type="button"
                        onClick={() => onActualizarLayout({ direction: 'row' })}
                        class={`flex items-center justify-center gap-1.5 rounded border py-1.5 text-xs font-medium ${
                          layout.direction === 'row'
                            ? 'border-primary bg-selected text-primary-text font-semibold'
                            : 'border-border bg-bg-subtle text-text'
                        }`}
                      >
                        <IconoAutoLayoutFila size={14} />
                        <span>En fila</span>
                      </button>
                      <button
                        type="button"
                        onClick={() => onActualizarLayout({ direction: 'column' })}
                        class={`flex items-center justify-center gap-1.5 rounded border py-1.5 text-xs font-medium ${
                          layout.direction === 'column'
                            ? 'border-primary bg-selected text-primary-text font-semibold'
                            : 'border-border bg-bg-subtle text-text'
                        }`}
                      >
                        <IconoAutoLayoutColumna size={14} />
                        <span>En columna</span>
                      </button>
                    </div>
                  </div>

                  {/* Separación (gap) */}
                  <div>
                    <div class="mb-1 flex items-center justify-between">
                      <span class="text-text-muted text-[11px]">Separación (gap)</span>
                      <span class="text-text-muted font-mono text-[10px]">{layout.gap} px</span>
                    </div>
                    <input
                      type="range"
                      min={0}
                      max={96}
                      step={4}
                      value={layout.gap}
                      onInput={(e) =>
                        onActualizarLayout({ gap: Number((e.target as HTMLInputElement).value) })
                      }
                      class="w-full"
                    />
                  </div>

                  {/* Margen interior (padding) */}
                  <div>
                    <span class="text-text-muted mb-1 block text-[11px]">
                      Margen interior (padding)
                    </span>
                    <div class="grid grid-cols-4 gap-1 text-center">
                      {(['Arriba', 'Der', 'Abajo', 'Izq'] as const).map((lado, idx) => {
                        const paddingArr = layout.padding ?? [0, 0, 0, 0];
                        return (
                          <div key={lado}>
                            <span class="text-text-muted mb-0.5 block text-[9px]">{lado}</span>
                            <input
                              type="number"
                              min={0}
                              max={200}
                              value={paddingArr[idx]}
                              onInput={(e) => {
                                const val = Number((e.target as HTMLInputElement).value);
                                const nuevoPadding = [...paddingArr] as [
                                  number,
                                  number,
                                  number,
                                  number,
                                ];
                                nuevoPadding[idx] = val;
                                onActualizarLayout({ padding: nuevoPadding });
                              }}
                              class="border-border bg-bg text-text h-6 w-full rounded border px-1 text-center text-xs"
                            />
                          </div>
                        );
                      })}
                    </div>
                  </div>

                  {/* Alineación y Justificación */}
                  <div class="grid grid-cols-2 gap-2">
                    <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                      <span>Alineación</span>
                      <select
                        value={layout.align}
                        onChange={(e) =>
                          onActualizarLayout({
                            align: (e.target as HTMLSelectElement).value as Layout['align'],
                          })
                        }
                        class="border-border bg-bg text-text h-7 w-full rounded border px-1 text-xs"
                      >
                        <option value="start">Inicio</option>
                        <option value="center">Centro</option>
                        <option value="end">Fin</option>
                      </select>
                    </label>
                    <label class="text-text-muted flex flex-col gap-1 text-[11px]">
                      <span>Distribución</span>
                      <select
                        value={layout.justify}
                        onChange={(e) =>
                          onActualizarLayout({
                            justify: (e.target as HTMLSelectElement).value as Layout['justify'],
                          })
                        }
                        class="border-border bg-bg text-text h-7 w-full rounded border px-1 text-xs"
                      >
                        <option value="start">Inicio</option>
                        <option value="center">Centro</option>
                        <option value="end">Fin</option>
                        <option value="space-between">Repartir</option>
                      </select>
                    </label>
                  </div>

                  {/* Salto de línea */}
                  {layout.direction === 'row' && (
                    <label class="text-text flex cursor-pointer items-center gap-2 pt-1 text-xs">
                      <Checkbox
                        checked={layout.wrap}
                        onChange={(e) =>
                          onActualizarLayout({ wrap: (e.target as HTMLInputElement).checked })
                        }
                      />
                      <span>Permitir salto de línea (wrap)</span>
                    </label>
                  )}
                </>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

const RE_ANCLA = /^[a-z][a-z0-9-]{0,39}$/;

/** ¿Vale este nombre para la sección? Formato, no reservado y único en su página. */
export function anclaValida(ir: Sitio, seccion: Seccion, ancla: string): boolean {
  if (!RE_ANCLA.test(ancla) || (ANCLAS_RESERVADAS as readonly string[]).includes(ancla)) {
    return false;
  }
  const globales = [ir.header, ir.footer];
  const esGlobal = globales.some((s) => s?.id === seccion.id);
  return ir.pages
    .filter((p) => esGlobal || p.sections.some((s) => s.id === seccion.id))
    .every((p) =>
      [...globales, ...p.sections].every((s) => s?.id === seccion.id || s?.anchor !== ancla),
    );
}

/** El nombre de enlace de una sección. No entra en el diseño hasta que vale. */
function CampoAncla({
  ctx,
  seccion,
  onCambiar,
}: {
  ctx: ContextoEditor;
  seccion: Seccion;
  onCambiar: (ancla: string | undefined) => void;
}): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [texto, setTexto] = useState(seccion.anchor ?? '');
  const [mal, setMal] = useState(false);
  return (
    <FieldGroup
      label={t('editor.anchor.label')}
      htmlFor="pages-ancla"
      help={t('editor.anchor.help')}
      {...(mal ? { error: t('editor.anchor.invalid') } : {})}
    >
      <Input
        id="pages-ancla"
        size="sm"
        class={`w-full ${TACTIL}`}
        value={texto}
        invalid={mal}
        onInput={(e) => setTexto(e.currentTarget.value)}
        onChange={(e) => {
          const ancla = e.currentTarget.value.trim().toLowerCase();
          const vale = ancla === '' || anclaValida(ctx.ir, seccion, ancla);
          setMal(!vale);
          setTexto(ancla);
          if (vale) onCambiar(ancla || undefined);
        }}
      />
    </FieldGroup>
  );
}
