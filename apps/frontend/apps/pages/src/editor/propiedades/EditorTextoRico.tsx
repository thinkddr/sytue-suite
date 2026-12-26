/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Texto de un bloque con negrita, cursiva, subrayado y enlaces en una parte. El formato se da a lo
 * seleccionado, con los botones o con Ctrl/Cmd + B, I y U; el lienzo enseña cómo queda.
 */

import { useId, useRef, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import { LIMITES, type Tramo } from '@sytue/pages-render';
import { FieldGroup, Icon, IconButton, Textarea, Toolbar } from '@sytue/ui';
import { traductorDe, type ContextoEditor } from '../contexto';
import {
  alternarMarca,
  enlaceEn,
  ponerEnlace,
  reescribir,
  textoDeTramos,
  tieneMarca,
  type Marca,
} from '../modelo/tramos';
import { SelectorEnlace } from './SelectorEnlace';

const MARCAS: { marca: Marca; tecla: string }[] = [
  { marca: 'bold', tecla: 'b' },
  { marca: 'italic', tecla: 'i' },
  { marca: 'underline', tecla: 'u' },
];

interface EditorTextoRicoProps {
  ctx: ContextoEditor;
  tramos: readonly Tramo[];
  /** `tecleo`: viene de escribir, no de un botón (varias letras seguidas son un paso). */
  onCambiar: (tramos: Tramo[], tecleo: boolean) => void;
}

export function EditorTextoRico({ ctx, tramos, onCambiar }: EditorTextoRicoProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const id = useId();
  const area = useRef<HTMLTextAreaElement>(null);
  const [[desde, hasta], setSeleccion] = useState<[number, number]>([0, 0]);
  const [enlazando, setEnlazando] = useState(false);
  const texto = textoDeTramos(tramos);

  const leerSeleccion = () => {
    const el = area.current;
    if (el) setSeleccion([el.selectionStart, el.selectionEnd]);
  };
  const enlaceActual = enlaceEn(tramos, desde);
  // Sin selección pero dentro de un enlace, se edita el enlace entero.
  const [ini, fin] =
    desde === hasta && enlaceActual ? [enlaceActual.desde, enlaceActual.hasta] : [desde, hasta];
  const haySeleccion = desde < hasta;

  const marcar = (marca: Marca) => {
    if (haySeleccion) onCambiar(alternarMarca(tramos, desde, hasta, marca), false);
  };

  return (
    <div class="flex flex-col gap-1.5">
      <FieldGroup
        label={t('editor.rich.label', { idioma: ctx.idioma })}
        htmlFor={id}
        help={t('editor.rich.hint')}
      >
        <Toolbar aria-label={t('editor.rich.toolbar')} aria-controls={id} class="mb-1 flex gap-0.5">
          {MARCAS.map(({ marca }) => (
            <IconButton
              key={marca}
              label={t(`editor.rich.${marca}`)}
              showTitle
              pressed={tieneMarca(tramos, desde, hasta, marca)}
              disabled={!haySeleccion}
              onClick={() => marcar(marca)}
            >
              <Icon name={marca} size={14} />
            </IconButton>
          ))}
          <IconButton
            label={t('editor.link.label')}
            showTitle
            pressed={enlaceActual !== undefined}
            disabled={ini === fin}
            aria-expanded={enlazando && ini < fin}
            onClick={() => setEnlazando(!enlazando)}
          >
            <Icon name="link" size={14} />
          </IconButton>
        </Toolbar>
        <Textarea
          id={id}
          ref={area}
          rows={4}
          maxLength={LIMITES.caracteresPorTexto}
          class="w-full text-sm"
          value={texto}
          onInput={(e) => {
            onCambiar(reescribir(tramos, e.currentTarget.value), true);
            leerSeleccion();
          }}
          onSelect={leerSeleccion}
          onKeyUp={leerSeleccion}
          onClick={leerSeleccion}
          onKeyDown={(e) => {
            if (!(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey) return;
            const atajo = MARCAS.find((m) => m.tecla === e.key.toLowerCase());
            if (!atajo) return;
            e.preventDefault();
            marcar(atajo.marca);
          }}
        />
      </FieldGroup>
      {enlazando && ini < fin ? (
        <div class="border-border rounded-lg border p-2">
          <SelectorEnlace
            key={`${ini}-${fin}`}
            ctx={ctx}
            opcional
            etiqueta={t('editor.rich.link_of', { texto: texto.slice(ini, fin).slice(0, 40) })}
            valor={enlaceActual?.link}
            onCambiar={(link) => onCambiar(ponerEnlace(tramos, ini, fin, link), false)}
          />
        </div>
      ) : null}
    </div>
  );
}
