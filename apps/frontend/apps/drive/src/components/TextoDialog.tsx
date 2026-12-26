/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribir un texto (.txt, .md) sin salir de Drive. Guardar es una versión nueva del mismo
 * fichero y solo sobre la que se abrió: si alguien lo cambió mientras tanto se dice, no se
 * pisa nada y lo escrito se puede guardar como copia. Pareja de `texto_dialogo.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  FieldGroup,
  Input,
  Modal,
  Spinner,
  Textarea,
  useConfirm,
  useToast,
  useUltimo,
} from '@sytue/ui';
import type { DriveResource } from '@sytue/api-clients';
import { useI18n } from '@sytue/i18n/preact';
import { avisoDeFallo } from '@sytue/shell/vault';
import { freePrivateDriveName } from '@sytue/offline/vault/drive';
import { usePrivateDrive, type VersionEsperada } from '../client/private-browser.js';
import { useT } from '../i18n';
import type { FormaTexto } from '../lib/lectura.js';
import { nombreValido, partirNombre } from '../lib/nombres.js';

/** Lo que se edita aquí: texto sin formato y Markdown. Un CSV o un JSON se ven, no se editan. */
export const esEditable = (item: DriveResource): boolean =>
  !item.isDirectory && !!item.id && /\.(txt|md|markdown)$/i.test(item.name);

const FORMA: FormaTexto = { bom: false, crlf: false };

export function TextoDialog({
  item,
  inicial = '',
  carpeta,
  onClose,
  onGuardado,
}: {
  /** El que se edita; null crea uno en `carpeta`. */
  item: DriveResource | null;
  /** Con qué empieza uno nuevo: lo pegado. */
  inicial?: string | undefined;
  carpeta: string;
  onClose: () => void;
  onGuardado: () => void;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    t = useT(locale),
    toast = useToast(),
    { confirmar, dialogo } = useConfirm();
  const [actual, setActual] = useState(item),
    [nombre, setNombre] = useState(() => (item ? item.name : t('text.defaultName'))),
    [texto, setTexto] = useState<string | null>(item ? null : inicial),
    [guardado, setGuardado] = useState(''),
    [fallo, setFallo] = useState(false),
    [intento, setIntento] = useState(0),
    [guardando, setGuardando] = useState(false),
    [problema, setProblema] = useState<'conflicto' | 'nombre' | 'cogido' | null>(null);
  const abiertoRef = useRef<{ forma: FormaTexto; esperada: VersionEsperada } | null>(null);
  const vidaRef = useRef<AbortController | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    vidaRef.current = controller;
    return () => controller.abort();
  }, []);
  useEffect(() => {
    if (!item) return;
    const controller = new AbortController();
    setFallo(false);
    void data
      .abrirTexto(item, controller.signal)
      .then((x) => {
        if (controller.signal.aborted) return;
        abiertoRef.current = x;
        setTexto(x.texto);
        setGuardado(x.texto);
      })
      .catch(() => {
        if (!controller.signal.aborted) setFallo(true);
      });
    return () => controller.abort();
  }, [data, item, intento]);
  const sucio = texto !== null && texto !== guardado;
  useEffect(() => {
    if (!sucio) return;
    const avisar = (e: BeforeUnloadEvent): void => e.preventDefault();
    window.addEventListener('beforeunload', avisar);
    return () => window.removeEventListener('beforeunload', avisar);
  }, [sucio]);
  const cerrar = async () => {
    if (guardando) return;
    if (
      sucio &&
      !(await confirmar({
        titulo: t('text.discardTitle'),
        mensaje: t('text.discardBody'),
        confirmLabel: t('text.discard'),
        cancelLabel: t('text.keep'),
        tone: 'danger',
      }))
    )
      return;
    onClose();
  };
  const crear = async (comoCopia: boolean): Promise<boolean> => {
    if (texto === null) return false;
    const escrito = nombre.trim(),
      pedido = partirNombre(escrito, false)[1] ? escrito : escrito + '.txt';
    if (!nombreValido(pedido) || !escrito) {
      setProblema('nombre');
      return false;
    }
    const donde = actual ? actual.path.slice(0, actual.path.lastIndexOf('/')) || '/' : carpeta;
    const cogidos = new Set(
      (await data.hijos(donde)).filter((x) => !x.isDirectory).map((x) => x.name),
    );
    // Mismo nombre y misma carpeta sería una versión nueva de otro fichero: eso no se hace
    // sin decirlo. Como copia, el primer nombre libre.
    if (!comoCopia && cogidos.has(pedido)) {
      setProblema('cogido');
      return false;
    }
    const libre = freePrivateDriveName(pedido, cogidos),
      forma = abiertoRef.current?.forma ?? FORMA;
    const { item: nuevo, esperada } = await data.crearTexto(
      donde === '/' ? '/' + libre : donde + '/' + libre,
      texto,
      forma,
      vidaRef.current?.signal,
    );
    abiertoRef.current = { forma, esperada };
    setActual(nuevo);
    setNombre(libre);
    toast.notify({ tone: 'success', title: t('text.saved', { name: libre }) });
    return true;
  };
  const guardar = async (comoCopia = false) => {
    if (texto === null || guardando || (actual && !sucio && !comoCopia)) return;
    setGuardando(true);
    setProblema(null);
    try {
      const abierto = abiertoRef.current;
      if (actual && abierto && !comoCopia) {
        const esperada = await data.guardarTexto(
          actual,
          texto,
          abierto.forma,
          abierto.esperada,
          vidaRef.current?.signal,
        );
        abiertoRef.current = { ...abierto, esperada };
        toast.notify({ tone: 'success', title: t('text.saved', { name: actual.name }) });
      } else if (!(await crear(comoCopia))) return;
      setGuardado(texto);
      onGuardado();
    } catch (error) {
      if (vidaRef.current?.signal.aborted) return;
      if (data.isConflict(error)) setProblema('conflicto');
      else toast.notify(avisoDeFallo(error, locale, { tone: 'danger', title: t('text.failed') }));
    } finally {
      setGuardando(false);
    }
  };
  const alPulsar = useUltimo((e: KeyboardEvent) => {
    if (!(e.ctrlKey || e.metaKey) || e.altKey || e.key.toLowerCase() !== 's') return;
    e.preventDefault();
    void guardar();
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent): void => alPulsar.current(e);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [alPulsar]);
  return (
    <>
      <Modal
        open
        size="lg"
        // Un clic fuera no puede llevarse por delante lo escrito.
        dismissable={!sucio}
        onClose={() => void cerrar()}
        title={actual ? nombre : t('text.new')}
        footer={
          <>
            <Button variant="ghost" disabled={guardando} onClick={() => void cerrar()}>
              {t('details.close')}
            </Button>
            {problema === 'conflicto' ? (
              <Button loading={guardando} onClick={() => void guardar(true)}>
                {t('text.saveCopy')}
              </Button>
            ) : (
              <Button
                loading={guardando}
                disabled={texto === null || (!!actual && !sucio)}
                onClick={() => void guardar()}
              >
                {t('text.save')}
              </Button>
            )}
          </>
        }
      >
        {fallo ? (
          <EmptyState
            class="py-6"
            tone="error"
            title={t('text.openFailed')}
            action={
              <Button variant="secondary" size="sm" onClick={() => setIntento((n) => n + 1)}>
                {t('files.retry')}
              </Button>
            }
          />
        ) : texto === null ? (
          <p class="text-text-muted flex items-center gap-2 py-8" role="status">
            <Spinner size={18} />
            {t('preview.loading')}
          </p>
        ) : (
          <div class="space-y-3">
            {!actual ? (
              <FieldGroup
                label={t('text.name')}
                htmlFor="drive-texto-nombre"
                {...(problema === 'nombre' || problema === 'cogido'
                  ? {
                      error: t(
                        problema === 'nombre'
                          ? 'files.renameMany.invalid'
                          : 'files.renameMany.taken',
                      ),
                    }
                  : {})}
              >
                <Input
                  id="drive-texto-nombre"
                  value={nombre}
                  maxLength={255}
                  invalid={problema === 'nombre' || problema === 'cogido'}
                  onInput={(e) => {
                    setNombre(e.currentTarget.value);
                    setProblema(null);
                  }}
                />
              </FieldGroup>
            ) : null}
            {problema === 'conflicto' ? (
              <p class="text-danger-text text-sm leading-relaxed" role="alert">
                {t('text.conflict')}
              </p>
            ) : null}
            <Textarea
              aria-label={t('text.content')}
              class="h-[50dvh] w-full font-mono"
              value={texto}
              spellcheck
              readOnly={guardando}
              onInput={(e) => setTexto(e.currentTarget.value)}
            />
          </div>
        )}
      </Modal>
      {dialogo}
    </>
  );
}
