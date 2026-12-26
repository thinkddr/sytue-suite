/* SPDX-License-Identifier: Apache-2.0 */
/**
 * RespuestasGuardadas — escribir, retocar, quitar y usar las respuestas de este navegador
 * (`lib/respuestas.ts`). Usarla la mete en la caja; enviarla sigue siendo cosa de quien
 * escribe.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, IconButton, Input, Modal, Textarea } from '@sytue/ui';
import type { RemoteCommand } from '../lib/commands.js';
import { useLocal } from '../lib/local.js';
import {
  CLAVE_RESPUESTAS,
  conRespuesta,
  nombreDeRespuesta,
  nombreOcupado,
  SIN_RESPUESTAS,
  sinRespuesta,
  TOPE_RESPUESTAS,
  type Respuesta,
} from '../lib/respuestas.js';
import type { T } from '../i18n/index.js';

export function RespuestasGuardadas({
  onClose,
  onUsar,
  borrador,
  remotos,
  t,
}: {
  onClose: () => void;
  onUsar: (texto: string) => void;
  /** Lo que hay en la caja: suele ser justo lo que se quiere guardar. */
  borrador: string;
  remotos: readonly RemoteCommand[];
  t: T;
}): JSX.Element {
  const [lista, setLista] = useLocal<readonly Respuesta[]>(CLAVE_RESPUESTAS, SIN_RESPUESTAS);
  const [nombre, setNombre] = useState('');
  const [texto, setTexto] = useState(borrador.startsWith('/') ? '' : borrador);
  const nombreId = useId();
  const textoId = useId();
  const limpio = nombreDeRespuesta(nombre);
  const ocupado = limpio !== '' && nombreOcupado(limpio, remotos);
  const cambia = lista.some((r) => r.nombre === limpio);
  const cabe = cambia || lista.length < TOPE_RESPUESTAS;

  function guardar(): void {
    if (!limpio || ocupado || !cabe || !texto.trim()) return;
    setLista(conRespuesta(lista, { nombre: limpio, texto: texto.trim() }));
    setNombre('');
    setTexto('');
  }

  return (
    <Modal open onClose={onClose} title={t('snippets.title')} size="md">
      <div class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t('snippets.help')}</p>
        {lista.length === 0 ? (
          <EmptyState compact title={t('snippets.empty')} />
        ) : (
          <ul class="border-border divide-border max-h-[34dvh] divide-y overflow-y-auto rounded-md border">
            {lista.map((r) => (
              <li key={r.nombre} class="flex items-center gap-1 pr-1.5">
                <button
                  type="button"
                  aria-label={t('snippets.use', { name: r.nombre })}
                  onClick={() => onUsar(r.texto)}
                  class="hover:bg-bg-subtle sytue-focus-ring min-w-0 flex-1 rounded-md px-3 py-2 text-left"
                >
                  <span class="text-text block truncate text-sm font-medium">/{r.nombre}</span>
                  <span class="sytue-meta block truncate">{r.texto}</span>
                </button>
                <IconButton
                  size="sm"
                  label={`${t('action.edit')}: ${r.nombre}`}
                  onClick={() => {
                    setNombre(r.nombre);
                    setTexto(r.texto);
                    document.getElementById(textoId)?.focus();
                  }}
                >
                  <Icon name="pen" size={16} />
                </IconButton>
                <IconButton
                  size="sm"
                  label={t('action.removeNamed', { name: r.nombre })}
                  onClick={() => setLista(sinRespuesta(lista, r.nombre))}
                >
                  <Icon name="trash" size={16} />
                </IconButton>
              </li>
            ))}
          </ul>
        )}
        <form
          class="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            guardar();
          }}
        >
          <div>
            <label class="text-text mb-1 block text-sm font-semibold" for={nombreId}>
              {t('snippets.name')}
            </label>
            <Input
              id={nombreId}
              value={nombre}
              maxLength={60}
              autocomplete="off"
              aria-describedby={`${nombreId}-nota`}
              aria-invalid={ocupado}
              onInput={(e) => setNombre(e.currentTarget.value)}
            />
            <p
              id={`${nombreId}-nota`}
              role="status"
              class={ocupado ? 'text-danger-text mt-1 text-xs' : 'sytue-meta mt-1'}
            >
              {ocupado
                ? t('snippets.nameTaken', { name: limpio })
                : limpio
                  ? `/${limpio}`
                  : '\u00a0'}
            </p>
          </div>
          <div>
            <label class="text-text mb-1 block text-sm font-semibold" for={textoId}>
              {t('snippets.text')}
            </label>
            <Textarea
              id={textoId}
              rows={4}
              maxLength={4000}
              value={texto}
              onInput={(e) => setTexto(e.currentTarget.value)}
            />
          </div>
          <div class="flex justify-end">
            <Button type="submit" size="sm" disabled={!limpio || ocupado || !cabe || !texto.trim()}>
              {t(cambia ? 'action.save' : 'action.add')}
            </Button>
          </div>
        </form>
      </div>
    </Modal>
  );
}
