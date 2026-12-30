/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Proteger sección»: los párrafos elegidos solo los podrá cambiar quien se marque aquí. Es el
 * mismo formulario en la cinta y en la hoja del teléfono. Con el cursor dentro de una sección
 * ya protegida, enseña quién puede editarla y deja cambiarlo o quitar la protección.
 *
 * Se ofrece a las personas y los grupos que ya editan el documento (`/api/sharing`); a quien
 * entra por toda la organización se le añade por su correo.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, Checkbox, useToast } from '@sytue/ui';
import { personaPorCorreo } from '../../../lib/personas';
import {
  cambiarPermitidos,
  desprotegerSeccion,
  permitidosDe,
  protegerSeccion,
  seccionDelCursor,
  type Permitidos,
} from '../../canvas/seccionesProtegidas';
import { FIELD_CLASS } from '../primitives';
import type { CuerpoProps } from './cuerpos';

const TACTIL = 'pointer-coarse:min-h-[max(44px,2.75rem)]';

interface Candidato {
  tipo: keyof Permitidos;
  id: string;
  nombre: string;
}

interface Permiso {
  principal_kind?: string;
  principal_id?: string;
  principal_email?: string;
  principal_name?: string;
  role?: string;
}

/** Las personas y los grupos que editan el documento. Vacía si no se puede preguntar. */
async function quienesEditan(documento: string): Promise<Candidato[]> {
  try {
    const res = await fetch(`/api/sharing?id=${encodeURIComponent(documento)}`, {
      credentials: 'include',
      headers: { accept: 'application/json' },
    });
    const { permissions = [] } = res.ok
      ? ((await res.json()) as { permissions?: Permiso[] })
      : { permissions: [] };
    return permissions.flatMap((p): Candidato[] => {
      const id = p.principal_id ?? '';
      if (p.role !== 'editor' || !id) return [];
      if (p.principal_kind === 'group') return [{ tipo: 'grupos', id, nombre: id }];
      if (p.principal_kind !== 'user') return [];
      return [{ tipo: 'personas', id, nombre: p.principal_name ?? p.principal_email ?? '' }];
    });
  } catch {
    return [];
  }
}

export function ProtegerSeccionCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const toast = useToast();
  // Al abrir: el formulario se lleva el cursor, no la sección.
  const [seccion] = useState(seccionDelCursor);
  const [elegidos, setElegidos] = useState<Permitidos>(() =>
    seccion ? permitidosDe(seccion) : { personas: [], grupos: [] },
  );
  const [gente, setGente] = useState<Candidato[]>([]);
  const [correo, setCorreo] = useState('');
  const [error, setError] = useState('');
  const documento = ctx.doc.id;
  useEffect(() => {
    if (!ctx.esPropietario) return;
    void quienesEditan(documento).then((lista) =>
      setGente((ya) => [...lista, ...ya.filter((a) => !lista.some((b) => b.id === a.id))]),
    );
  }, [ctx.esPropietario, documento]);

  if (!ctx.esPropietario)
    return <p class="text-text-muted m-0 text-sm">{t('section.protect.ownerOnly')}</p>;

  // Quien ya figura en la sección sale siempre, aunque no se sepa su nombre: si no, no se
  // podría quitar, y guardar lo borraría sin decirlo.
  const sinNombre = (['personas', 'grupos'] as const).flatMap((tipo) =>
    elegidos[tipo]
      .filter((id) => !gente.some((g) => g.tipo === tipo && g.id === id))
      .map((id): Candidato => ({ tipo, id, nombre: tipo === 'grupos' ? id : '' })),
  );
  const marcar = ({ tipo, id }: Candidato, si: boolean): void =>
    setElegidos((e) => ({
      ...e,
      [tipo]: si ? [...e[tipo].filter((x) => x !== id), id] : e[tipo].filter((x) => x !== id),
    }));

  const anadir = async (): Promise<void> => {
    const p = await personaPorCorreo(correo);
    if (!p) {
      setError(t('data.protect.rangeUnknown'));
      return;
    }
    const nuevo: Candidato = { tipo: 'personas', id: p.sub, nombre: p.name ?? p.email };
    setGente((ya) => (ya.some((g) => g.id === p.sub) ? ya : [...ya, nuevo]));
    marcar(nuevo, true);
    setCorreo('');
    setError('');
  };

  const guardar = (): void => {
    if (seccion) cambiarPermitidos(seccion, elegidos);
    else if (!protegerSeccion(elegidos)) {
      setError(t('section.protect.overlap'));
      return;
    }
    toast.notify({ tone: 'success', title: t('doc.msg.sectionProtected') });
    close();
  };

  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <p class="text-text-muted m-0 text-xs">{t('section.protect.hint')}</p>
      <fieldset class="m-0 flex min-w-0 flex-col gap-1 border-0 p-0">
        <legend class="sytue-label p-0 pb-1">{t('section.protect.who')}</legend>
        <div class="flex max-h-48 flex-col gap-1 overflow-y-auto">
          {[...gente, ...sinNombre].map((c) => (
            <label
              key={`${c.tipo}:${c.id}`}
              class={`text-text flex min-w-0 cursor-pointer items-center gap-2 text-sm ${TACTIL}`}
            >
              <Checkbox
                checked={elegidos[c.tipo].includes(c.id)}
                onChange={(e) => marcar(c, e.currentTarget.checked)}
              />
              <span class="truncate">{c.nombre || t('section.protect.someone')}</span>
            </label>
          ))}
        </div>
        {elegidos.personas.length + elegidos.grupos.length === 0 && (
          <p class="text-text-muted m-0 text-xs">{t('section.protect.nobody')}</p>
        )}
      </fieldset>
      <form
        class="flex gap-1"
        onSubmit={(e) => {
          e.preventDefault();
          void anadir();
        }}
      >
        <input
          type="email"
          class={`${FIELD_CLASS} min-w-0 flex-1 ${TACTIL}`}
          placeholder={t('data.protect.rangePerson')}
          aria-label={t('data.protect.rangePerson')}
          value={correo}
          onInput={(e) => setCorreo(e.currentTarget.value)}
        />
        <Button type="submit" variant="secondary" size="sm" disabled={!correo.trim()}>
          {t('data.protect.rangeAdd')}
        </Button>
      </form>
      {error && (
        <p role="alert" class="text-danger-text m-0 text-xs">
          {error}
        </p>
      )}
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="primary" size="sm" onClick={guardar}>
          {t(seccion ? 'action.save' : 'section.protect')}
        </Button>
        {seccion && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              desprotegerSeccion(seccion);
              close();
            }}
          >
            {t('slides.protect.off')}
          </Button>
        )}
      </div>
    </div>
  );
}
