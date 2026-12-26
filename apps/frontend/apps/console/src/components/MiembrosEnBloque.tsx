/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MiembrosEnBloque — pegar una lista de correos y añadirlos a un grupo.
 *
 * El selector añade de una en una; una clase o un departamento llega como una columna
 * de una hoja. Primero se busca a quién corresponde cada correo y se enseña, con los que
 * no están en la organización aparte: nadie entra en el grupo hasta que se confirma.
 */
import { useState } from 'preact/hooks';
import { Button, FieldGroup, InlineHelp, Modal, Textarea } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import type { AdminGroup, AdminGroupMember } from '../lib/types.js';
import { anadirAlGrupo, type ResultadoDeAlta } from '../lib/miembros.js';
import { personasPorCorreo } from '../lib/personas.js';
import { statusDe } from '../lib/useCarga.js';
import { separarDirecciones } from './InviteUserWizard.js';
import { ResultadoDeMiembros } from './AnadirAGrupo.js';
import { motivoDeStatus } from './EstadoDeCarga.js';

/** Cada persona es una petición: más de esto, en varias veces. */
const MAX_PEGADOS = 200;

interface Encontradas {
  nuevas: { id: string; nombre: string }[];
  yaEstan: number;
  desconocidos: string[];
}

export default function MiembrosEnBloque({
  grupo,
  miembros,
  locale,
  onMiembros,
  onCerrar,
}: {
  grupo: AdminGroup;
  miembros: readonly AdminGroupMember[];
  locale: Locale;
  /** La lista releída del servidor tras añadir. */
  onMiembros: (m: AdminGroupMember[]) => void;
  onCerrar: () => void;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [texto, setTexto] = useState('');
  const [trabajando, setTrabajando] = useState(false);
  const [fallo, setFallo] = useState('');
  const [encontradas, setEncontradas] = useState<Encontradas | null>(null);
  const [resultado, setResultado] = useState<ResultadoDeAlta | null>(null);

  const { direcciones, ignorados } = separarDirecciones(texto);
  const demasiadas = direcciones.length > MAX_PEGADOS;

  async function buscar() {
    setTrabajando(true);
    setFallo('');
    try {
      const personas = await personasPorCorreo(direcciones);
      const dentro = new Set(miembros.map((m) => m.userId));
      const halladas = [...personas.values()];
      setEncontradas({
        nuevas: halladas
          .filter((u) => !dentro.has(u.id))
          .map((u) => ({ id: u.id, nombre: u.email })),
        yaEstan: halladas.filter((u) => dentro.has(u.id)).length,
        desconocidos: direcciones.filter((d) => !personas.has(d.toLowerCase())),
      });
    } catch (e) {
      setFallo(motivoDeStatus(statusDe(e), th));
    } finally {
      setTrabajando(false);
    }
  }

  async function anadir(nuevas: Encontradas['nuevas']) {
    setTrabajando(true);
    const r = await anadirAlGrupo(grupo.id, nuevas);
    if (r.miembros) onMiembros(r.miembros);
    setResultado(r);
    setTrabajando(false);
  }

  return (
    <Modal
      open
      onClose={() => {
        if (!trabajando) onCerrar();
      }}
      title={`${th('herr.bloque.abrir')} · ${grupo.name}`}
      size="md"
      // Una lista pegada no se pierde por un clic fuera.
      dismissable={!texto.trim() || resultado !== null}
      footer={
        resultado ? (
          <Button variant="primary" onClick={onCerrar}>
            {t('common.close')}
          </Button>
        ) : encontradas ? (
          <>
            <Button variant="ghost" disabled={trabajando} onClick={() => setEncontradas(null)}>
              {t('common.edit')}
            </Button>
            <Button
              variant="primary"
              loading={trabajando}
              disabled={encontradas.nuevas.length === 0}
              onClick={() => void anadir(encontradas.nuevas)}
            >
              {t('tenants.member.submit')}
            </Button>
          </>
        ) : (
          <>
            <Button variant="ghost" disabled={trabajando} onClick={onCerrar}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="primary"
              loading={trabajando}
              disabled={direcciones.length === 0 || demasiadas}
              onClick={() => void buscar()}
            >
              {t('common.next')}
            </Button>
          </>
        )
      }
    >
      <div class="flex flex-col gap-3">
        {resultado && encontradas ? (
          <ResultadoDeMiembros
            resultado={resultado}
            total={encontradas.nuevas.length}
            grupo={grupo.name}
            locale={locale}
          />
        ) : encontradas ? (
          <>
            <p class="text-text text-sm font-medium">
              {th('herr.bloque.entran', { count: encontradas.nuevas.length })}
            </p>
            {encontradas.nuevas.length > 0 ? (
              <ul class="border-border max-h-48 overflow-y-auto rounded-md border px-3 py-2 text-sm">
                {encontradas.nuevas.map((p) => (
                  <li key={p.id} class="break-all">
                    {p.nombre}
                  </li>
                ))}
              </ul>
            ) : null}
            {encontradas.yaEstan > 0 ? (
              <p class="text-text-muted text-sm">
                {th('herr.bloque.yaEstan', { count: encontradas.yaEstan })}
              </p>
            ) : null}
            {encontradas.desconocidos.length > 0 ? (
              <InlineHelp
                tone="warning"
                title={th('herr.desconocidos', { count: encontradas.desconocidos.length })}
              >
                <p class="max-h-32 overflow-y-auto break-all">
                  {encontradas.desconocidos.join(', ')}
                </p>
              </InlineHelp>
            ) : null}
          </>
        ) : (
          <FieldGroup
            label={th('herr.bloque.lista')}
            htmlFor="bloque-correos"
            help={th('herr.bloque.ayuda', { max: MAX_PEGADOS })}
            {...(demasiadas ? { error: th('herr.bloque.demasiadas', { max: MAX_PEGADOS }) } : {})}
          >
            <Textarea
              id="bloque-correos"
              rows={8}
              value={texto}
              disabled={trabajando}
              spellcheck={false}
              invalid={demasiadas}
              onInput={(e) => setTexto(e.currentTarget.value)}
            />
          </FieldGroup>
        )}
        {!encontradas && texto.trim() ? (
          <p class="text-text-muted text-sm" aria-live="polite">
            {th('herr.bloque.leidas', { count: direcciones.length })}{' '}
            {ignorados > 0 ? th('herr.bloque.ignoradas', { count: ignorados }) : null}
          </p>
        ) : null}
        {fallo ? (
          <p class="text-danger-text text-sm" role="alert">
            {fallo}
          </p>
        ) : null}
      </div>
    </Modal>
  );
}
