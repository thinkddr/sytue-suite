/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los campos de un formulario. Editar uno conserva su identificador, porque las respuestas guardadas
 * van por él: cambiar el rótulo o el orden no puede dejar sin columna lo que ya se recibió.
 */

import { useId } from 'preact/hooks';
import type { JSX } from 'preact';
import {
  LIMITES,
  nuevoId,
  type CampoFormulario,
  type Formulario,
  type Textos,
} from '@sytue/pages-render';
import { Button, Checkbox, EmptyState, FieldGroup, Input, Select, Textarea } from '@sytue/ui';
import { TACTIL, enIdioma, traductorDe, type ContextoEditor } from '../contexto';
import { Orden, mover } from './Orden';

const TIPOS = [
  'text',
  'email',
  'tel',
  'textarea',
  'select',
  'checkbox',
  'date',
  'time',
  'number',
] as const satisfies readonly CampoFormulario['kind'][];
/** Lo que cada tipo admite además de rótulo y obligatorio (lo comprueba el validador). */
const CON_LONGITUD = new Set<string>(['text', 'email', 'tel', 'textarea']);

/** El campo con otro tipo, sin las propiedades que el nuevo no admite. */
export function cambiarTipo(
  campo: CampoFormulario,
  kind: CampoFormulario['kind'],
  opciones: Textos[],
): CampoFormulario {
  const { options, max_length, min, max, autocomplete, ...resto } = campo;
  return {
    ...resto,
    kind,
    ...(kind === 'select' ? { options: options ?? opciones } : {}),
    ...(max_length !== undefined && CON_LONGITUD.has(kind) ? { max_length } : {}),
    ...(min !== undefined && kind === 'number' ? { min } : {}),
    ...(max !== undefined && kind === 'number' ? { max } : {}),
    ...(kind === 'email' || kind === 'tel'
      ? { autocomplete: kind }
      : autocomplete && kind === campo.kind
        ? { autocomplete }
        : {}),
  };
}

/** Las opciones de una lista a partir de sus líneas; la traducción de cada una va por su puesto. */
export function opcionesDe(texto: string, anteriores: readonly Textos[], idioma: string): Textos[] {
  return texto
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l !== '')
    .map((l, i) => ({ ...anteriores[i], [idioma]: l }));
}

interface EditorCamposProps {
  ctx: ContextoEditor;
  nodo: Formulario;
  onCambiar: (
    parche: Partial<Pick<Formulario, 'fields' | 'success' | 'consent'>>,
    tecleo?: boolean,
  ) => void;
}

export function EditorCampos({ ctx, nodo, onCambiar }: EditorCamposProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const id = useId();
  const { fields } = nodo;
  const cambiar = (i: number, campo: CampoFormulario, tecleo = false) =>
    onCambiar({ fields: fields.map((c, j) => (j === i ? campo : c)) }, tecleo);

  return (
    <div class="flex flex-col gap-2">
      <h4 class="text-text-muted text-xs">{t('editor.fields.title')}</h4>
      {fields.length === 0 ? (
        <EmptyState compact headingLevel={4} icon="formField" title={t('editor.fields.empty')} />
      ) : (
        <ol class="flex flex-col gap-2">
          {fields.map((c, i) => {
            const nombre = enIdioma(c.label, ctx) || t(`editor.fields.kind.${c.kind}`);
            return (
              <li key={c.id} class="border-border flex flex-col gap-2 rounded-lg border p-2">
                <div class="flex items-center gap-1">
                  <Input
                    size="sm"
                    class={`min-w-0 flex-1 ${TACTIL}`}
                    aria-label={t('editor.fields.label')}
                    value={c.label[ctx.idioma] ?? ''}
                    onInput={(e) =>
                      cambiar(
                        i,
                        { ...c, label: { ...c.label, [ctx.idioma]: e.currentTarget.value } },
                        true,
                      )
                    }
                  />
                  <Orden
                    t={t}
                    nombre={nombre}
                    indice={i}
                    total={fields.length}
                    onMover={(d) => onCambiar({ fields: mover(fields, i, d) })}
                    onQuitar={() => onCambiar({ fields: fields.filter((x) => x.id !== c.id) })}
                  />
                </div>
                <div class="flex items-center gap-2">
                  <Select
                    size="sm"
                    class={`min-w-0 flex-1 ${TACTIL}`}
                    aria-label={t('editor.fields.kind')}
                    value={c.kind}
                    onChange={(e) =>
                      cambiar(
                        i,
                        cambiarTipo(
                          c,
                          e.currentTarget.value as CampoFormulario['kind'],
                          [1, 2].map((n) => ({
                            [ctx.ir.languages.default]: t('editor.fields.option', { n }),
                          })),
                        ),
                      )
                    }
                  >
                    {TIPOS.map((k) => (
                      <option key={k} value={k}>
                        {t(`editor.fields.kind.${k}`)}
                      </option>
                    ))}
                  </Select>
                  <Checkbox
                    label={t('editor.fields.required')}
                    checked={c.required}
                    onChange={(e) => cambiar(i, { ...c, required: e.currentTarget.checked })}
                  />
                </div>
                {c.kind === 'select' ? (
                  <FieldGroup label={t('editor.fields.options')} htmlFor={`${id}-op-${c.id}`}>
                    <Textarea
                      id={`${id}-op-${c.id}`}
                      rows={3}
                      class="w-full text-sm"
                      defaultValue={(c.options ?? []).map((o) => o[ctx.idioma] ?? '').join('\n')}
                      // Al salir y no en cada letra: una línea a medio escribir no es una opción.
                      onChange={(e) => {
                        const options = opcionesDe(
                          e.currentTarget.value,
                          c.options ?? [],
                          ctx.idioma,
                        );
                        if (options.length > 0) cambiar(i, { ...c, options });
                        e.currentTarget.value = (options.length > 0 ? options : (c.options ?? []))
                          .map((o) => o[ctx.idioma] ?? '')
                          .join('\n');
                      }}
                    />
                  </FieldGroup>
                ) : null}
              </li>
            );
          })}
        </ol>
      )}
      {fields.length >= LIMITES.camposFormulario ? (
        <p class="text-text-muted text-xs">{t('editor.max', { max: LIMITES.camposFormulario })}</p>
      ) : (
        <Button
          size="sm"
          variant="secondary"
          onClick={() =>
            onCambiar({
              fields: [
                ...fields,
                {
                  id: nuevoId(),
                  kind: 'text',
                  label: { [ctx.idioma]: t('editor.fields.kind.text') },
                  required: false,
                },
              ],
            })
          }
        >
          {t('editor.fields.add')}
        </Button>
      )}
      {(['success', 'consent'] as const).map((k) => (
        <FieldGroup key={k} label={t(`editor.fields.${k}`)} htmlFor={`${id}-${k}`}>
          <Textarea
            id={`${id}-${k}`}
            rows={2}
            class="w-full text-sm"
            value={nodo[k][ctx.idioma] ?? ''}
            onInput={(e) =>
              onCambiar({ [k]: { ...nodo[k], [ctx.idioma]: e.currentTarget.value } }, true)
            }
          />
        </FieldGroup>
      ))}
    </div>
  );
}
