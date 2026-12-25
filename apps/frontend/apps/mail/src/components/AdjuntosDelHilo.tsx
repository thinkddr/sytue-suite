/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los adjuntos de todos los mensajes de una conversación, el más reciente primero. Un
 * contrato de quince respuestas tiene el fichero en la cuarta, y había que abrirlas todas.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { EmptyState, Button, Modal, Spinner } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { EmailSummary } from '../client/mailApi.js';
import type { T } from '../i18n/index.js';
import {
  BotonVer,
  DescargarTodo,
  VistaPrevia,
  useGuardarAdjunto,
  type AdjuntoLegible,
} from './AccionesDelMensaje.js';
import { AvisoConReintento } from './AvisoConReintento.js';
import { displayName, formatBytes, fullDate } from './utils.js';
import { Glyph } from './glyphs.js';

interface Fila {
  email: EmailSummary;
  adjuntos: AdjuntoLegible[];
}

export function AdjuntosDelHilo({
  t,
  locale,
  open,
  mensajes,
  asunto,
  leer,
  onIrAlMensaje,
  onClose,
}: {
  t: T;
  locale: Locale;
  open: boolean;
  /** Los que llevan adjuntos, del más reciente al más antiguo. */
  mensajes: readonly EmailSummary[];
  asunto: string;
  /** Los adjuntos de un mensaje, sin las imágenes que ya se ven en su cuerpo. */
  leer: (email: EmailSummary) => Promise<AdjuntoLegible[]>;
  onIrAlMensaje: (id: string) => void;
  onClose: () => void;
}): JSX.Element {
  const [filas, setFilas] = useState<Fila[]>([]);
  const [cargando, setCargando] = useState(false);
  const [fallo, setFallo] = useState(false);
  const [intento, setIntento] = useState(0);
  const [viendo, setViendo] = useState<AdjuntoLegible | null>(null);
  const guardar = useGuardarAdjunto(t);
  // Lo que se lee es lo del momento de abrir: el lector crea estas dos en cada pintada.
  const ahora = useRef({ mensajes, leer });
  ahora.current = { mensajes, leer };
  useEffect(() => {
    if (!open) return;
    let vigente = true;
    setFilas([]);
    setFallo(false);
    setCargando(true);
    void (async () => {
      const { mensajes: lista, leer: pedir } = ahora.current;
      const nuevas: Fila[] = [];
      let algunoMal = false;
      // De uno en uno: con la bóveda, cada lectura descifra un mensaje entero.
      for (const email of lista) {
        const adjuntos = await pedir(email).catch(() => null);
        if (!vigente) return;
        if (adjuntos === null) algunoMal = true;
        else if (adjuntos.length > 0) {
          nuevas.push({ email, adjuntos });
          setFilas([...nuevas]);
        }
      }
      setFallo(algunoMal);
      setCargando(false);
    })();
    return () => {
      vigente = false;
    };
  }, [open, intento]);

  return (
    <>
      <Modal
        open={open}
        onClose={onClose}
        title={t('reader.allAttachments')}
        size="lg"
        footer={
          <Button variant="secondary" onClick={onClose}>
            {t('common.close')}
          </Button>
        }
      >
        <div class="flex flex-col gap-3">
          {fallo ? (
            <AvisoConReintento
              t={t}
              texto={t('reader.attachmentsFailed')}
              alReintentar={() => setIntento((n) => n + 1)}
            />
          ) : null}
          {!cargando && filas.length > 0 ? (
            <div class="flex justify-end">
              <DescargarTodo t={t} asunto={asunto} adjuntos={filas.flatMap((f) => f.adjuntos)} />
            </div>
          ) : null}
          {filas.length > 0 ? (
            <ul class="divide-border border-border flex flex-col divide-y rounded-md border">
              {filas.flatMap(({ email, adjuntos }) =>
                adjuntos.map((a, i) => (
                  <li
                    key={`${email.id}:${i}`}
                    class="flex items-center justify-between gap-x-3 gap-y-1 px-3 py-2.5 max-md:flex-col max-md:items-stretch"
                  >
                    <div class="min-w-0">
                      <p class="text-text truncate text-sm font-medium" title={a.name}>
                        {a.name}
                      </p>
                      <p class="sytue-meta truncate">
                        {[
                          a.size ? formatBytes(locale, a.size) : '',
                          displayName(t, email.from),
                          fullDate(locale, email.receivedAt),
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </p>
                    </div>
                    <span class="-me-2 flex shrink-0 items-center justify-end gap-1">
                      <BotonVer t={t} adjunto={a} onVer={setViendo} />
                      <Button
                        size="sm"
                        variant="ghost"
                        iconOnly
                        aria-label={t('reader.download', { name: a.name })}
                        title={t('reader.download', { name: a.name })}
                        leadingIcon={<Glyph name="download" size={16} />}
                        onClick={() => guardar(a)}
                      />
                      <Button size="sm" variant="ghost" onClick={() => onIrAlMensaje(email.id)}>
                        {t('reader.goToMessage')}
                      </Button>
                    </span>
                  </li>
                )),
              )}
            </ul>
          ) : null}
          {cargando ? (
            <div class="grid min-h-16 place-items-center">
              <Spinner size={20} label={t('common.loading')} />
            </div>
          ) : filas.length === 0 && !fallo ? (
            <EmptyState compact icon="clip" title={t('reader.allAttachmentsEmpty')} />
          ) : null}
        </div>
      </Modal>
      <VistaPrevia
        t={t}
        adjunto={viendo}
        todos={filas.flatMap((f) => f.adjuntos)}
        onVer={setViendo}
        onClose={() => setViendo(null)}
      />
    </>
  );
}
