/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una política de la organización con gente de otras organizaciones: abierta, cerrada
 * o solo con las de confianza, y en ese caso la lista por el nombre de su dirección.
 * La comparten las peticiones de firma de CertiPDF (ADR 0059) y las conversaciones de
 * Rooms (mig 0083 de Rooms): la forma es la misma; cambian la ruta del BFF, los
 * textos y el código del error de un nombre que no es de organización.
 *
 * Con la sesión caída (D25) no dice «No se pudo guardar», que invitaba a un reintento
 * que no podía salir bien: dice que hay que volver a entrar, con el botón de la suite
 * (`VolverAEntrar`). Al guardar, en una pestaña nueva (`useSesionCaida`): la lista
 * escrita se queda aquí y, con la sesión de vuelta, basta con guardar otra vez; si ha
 * vuelto con otra organización, no se guarda, porque el POST sustituye la lista ENTERA
 * de la organización de la sesión y pisaría la de la otra con esta. Al cargar no hay nada
 * escrito y se vuelve en esta misma pestaña.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { SettingsSection, ChoiceCard, InlineHelp, Button, Spinner, useToast } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { sesionCaida } from '@sytue/auth';
import { useSesionCaida, VolverAEntrar } from '@sytue/shell';
import { useT } from '../i18n/index.js';
import { organizacionesDe } from '../lib/firmas-de-fuera.js';

export type ModoPolitica = 'abierta' | 'cerrada' | 'confianza';
export const MODOS: readonly ModoPolitica[] = ['abierta', 'cerrada', 'confianza'];

export interface TextosPolitica {
  seccion: string;
  ayudaModo: (m: ModoPolitica) => string;
  ayudaConfianza: string;
  cargaFallida: string;
}

export function PoliticaDeFuera({
  locale,
  ruta,
  nombre,
  codigoOrg,
  textos,
  children,
}: {
  locale: Locale;
  /** El BFF de la consola: GET → { mode, trusted }, POST { mode, trusted } guarda. */
  ruta: string;
  /** `name` de las opciones: dos políticas en una página no se pisan. */
  nombre: string;
  /** El código con que el servicio rechaza un nombre que no es de organización. */
  codigoOrg: string;
  textos: TextosPolitica;
  /** Lo que la política tiene que decir además (debajo de las opciones). */
  children?: ComponentChildren;
}): JSX.Element {
  const t = useT(locale);
  const toast = useToast();
  const [cargando, setCargando] = useState(true);
  const [fallo, setFallo] = useState(false);
  const [modo, setModo] = useState<ModoPolitica>('abierta');
  const [confianza, setConfianza] = useState('');
  const [guardando, setGuardando] = useState(false);
  const [error, setError] = useState('');
  /** La sesión caída al cargar, sin nada escrito: se vuelve a entrar en esta pestaña. */
  const [sinSesion, setSinSesion] = useState(false);
  /** La de guardar, con la lista escrita: en una pestaña nueva. */
  const sesion = useSesionCaida({ locale });

  useEffect(() => {
    void fetch(ruta, { credentials: 'include' })
      .then(async (r) => {
        if (r.ok) return (await r.json()) as { mode: ModoPolitica; trusted: string[] };
        if (await sesionCaida(r)) setSinSesion(true);
        throw new Error(String(r.status));
      })
      .then((d) => {
        setModo(d.mode);
        setConfianza(d.trusted.join('\n'));
      })
      .catch(() => setFallo(true))
      .finally(() => setCargando(false));
  }, [ruta]);

  async function guardar(): Promise<void> {
    setGuardando(true);
    setError('');
    const res = await sesion
      .mandar(ruta, {
        method: 'POST',
        credentials: 'include',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({
          mode: modo,
          trusted: modo === 'confianza' ? organizacionesDe(confianza) : [],
        }),
      })
      .catch(() => undefined);
    setGuardando(false);
    // `null`: lo dice el aviso de sesión (caída, o vuelta con otra organización).
    if (res === null) return;
    if (res?.ok) {
      const d = (await res.json()) as { trusted: string[] };
      setConfianza(d.trusted.join('\n'));
      toast.notify({ tone: 'success', title: t('externalSignatures.saved') });
      return;
    }
    // El código con `codigoDeError`: sin sesión, el 401 lo trae en el sobre de httpx, y
    // tomar `error` por texto era comparar un objeto.
    const e = (await res?.json().catch(() => null)) as {
      details?: { org?: string } | null;
    } | null;
    setError(
      codigoDeError(e) === codigoOrg
        ? t('externalSignatures.badOrg', { org: e?.details?.org ?? '' })
        : t('externalSignatures.saveFailed'),
    );
  }

  return (
    <SettingsSection title={textos.seccion}>
      {cargando ? (
        <div class="flex justify-center py-8" aria-busy="true">
          <Spinner size={22} />
        </div>
      ) : sinSesion ? (
        <VolverAEntrar
          motivo={translate(locale, 'session.ended')}
          reautenticar={false}
          locale={locale}
        />
      ) : fallo ? (
        <InlineHelp tone="danger" title={t('externalSignatures.loadFailed')}>
          {textos.cargaFallida}
        </InlineHelp>
      ) : (
        <div class="flex flex-col gap-3">
          {MODOS.map((m) => (
            <ChoiceCard
              key={m}
              name={nombre}
              value={m}
              title={t(`externalSignatures.mode.${m}`)}
              description={textos.ayudaModo(m)}
              selected={modo === m}
              onSelect={() => setModo(m)}
            />
          ))}
          {modo === 'confianza' ? (
            <label class="text-text-muted flex flex-col gap-1 text-sm">
              {t('externalSignatures.trusted')}
              <textarea
                rows={4}
                value={confianza}
                onInput={(e) => setConfianza((e.target as HTMLTextAreaElement).value)}
                class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 font-mono text-sm"
              />
              <span class="sytue-meta">{textos.ayudaConfianza}</span>
            </label>
          ) : null}
          {children}
          {sesion.aviso}
          {error ? (
            <p role="alert" class="text-danger-text text-sm">
              {error}
            </p>
          ) : null}
          <div class="flex justify-end">
            <Button variant="primary" loading={guardando} onClick={() => void guardar()}>
              {t('externalSignatures.save')}
            </Button>
          </div>
        </div>
      )}
    </SettingsSection>
  );
}
