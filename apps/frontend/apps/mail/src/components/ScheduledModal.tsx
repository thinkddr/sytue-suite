/**
 * ScheduledModal — vista/gestión de los envíos PROGRAMADOS de Sytue Mail. Lista
 * (paginada por keyset) los correos que el usuario dejó programados, permite
 * EDITAR su hora o CANCELARLOS (el servidor los reabre como borrador). Solo del
 * dueño (el BFF los pide con el token de sesión). docs/CONVENTIONS.md §5.
 *
 * Con el correo en la bóveda, debajo, «No saldrán»: lo que estaba en la cola y no
 * sale (`EnviosSaltados` del núcleo), cada uno con su porqué. Sin la bóveda la
 * lista llega vacía y la sección no se pinta.
 *
 * Y «Del servidor, sin enviar»: lo que estaba en la cola del SERVIDOR al pasar el
 * correo a la bóveda y no había terminado (`RetainedOutbounds`; lo enviado, rebotado
 * o cancelado allí no llega). No se reintenta solo: lo que se puede enviar tiene
 * «Enviar», con una confirmación que dice cuándo saldrá, porque es un consentimiento
 * nuevo; lo demás dice qué le pasó (no les llegó, o no se sabe). Todo se puede quitar
 * de la lista sin enviarlo, en todos los dispositivos. Lo ya pedido, desde aquí o desde
 * otro dispositivo, no se enseña.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  ConfirmDialog,
  FieldGroup,
  Input,
  Modal,
  Icon,
  Spinner,
  useToast,
  EmptyState,
} from '@sytue/ui';
import {
  MailHttpError,
  RETAINED_ALREADY,
  RETAINED_PENDING,
  RETAINED_REMOVED,
  RETAINED_REMOVED_DRAFT,
  type MotivoSaltado,
  type RetainedSend,
  type ScheduledItem,
  type SituacionRetenido,
  type SkippedSend,
} from '../client/mailApi.js';
import { usePrivateMailApi } from '../client/privateMailApi.js';
import { useConnectivity } from '@sytue/offline/preact';
import { fusionEnCurso } from '@sytue/offline/vault';
import { avisoDeFallo, avisoDeFusion } from '@sytue/shell/vault';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { fullDate, toLocalInput } from './utils.js';

interface Props {
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  open: boolean;
  onClose: () => void;
  /** Se canceló, adelantó o cambió alguno: el lateral los cuenta. */
  onCambio?: () => void;
  /** Cierra esto y abre Borradores, que es donde queda lo cancelado. */
  onIrABorradores?: () => void;
}

/** «Enviar ahora» es dentro de un momento: el servicio solo admite una hora que no ha pasado. */
const AHORA_MS = 5000;

/** Lo que se dice de cada envío que no saldrá, según su motivo. */
const TEXTO_SALTADO = {
  traspaso: 'scheduled.skippedTraspaso',
  dudoso: 'scheduled.skippedDudoso',
  cancelando: 'scheduled.skippedCancelando',
  salio: 'scheduled.skippedSalio',
  '': 'scheduled.skippedNoVale',
} as const satisfies Record<MotivoSaltado, string>;

/**
 * Lo que se dice de un envío retenido que no se puede enviar, según lo que le pasó
 * (`situation`, del núcleo). Antes todo decía «Puede que haya salido. Compruébalo en lo
 * enviado», y en lo enviado está siempre: el servidor guarda la copia antes de
 * encolar. De lo diferido o lo que no se llegó a intentar, la persona lo daba por
 * enviado y a sus destinatarios no les llegó nunca. Lo que el servidor ya había
 * terminado no llega: el núcleo no lo lista.
 */
const TEXTO_RETENIDO = {
  no_llego: 'scheduled.retainedNoLlego',
  dudoso: 'scheduled.retainedDudoso',
} as const satisfies Record<Exclude<SituacionRetenido, 'enviar'>, string>;

/** Lo ya pedido, desde aquí o desde otro dispositivo, está arriba o ya salió. */
const retenidoVisible = (r: RetainedSend): boolean => !r.prepared;

/**
 * Cuántos envíos piden algo a la persona, para el aviso al cargar Mail: lo que no
 * saldrá y se puede quitar, y lo retenido que nadie pidió ni quitó y el servidor de
 * envío confirmó, se pueda enviar o no. Lo que no les llegó también: hay que escribirlo
 * de nuevo o quitarlo, y antes no contaba, así que de un envío diferido no se avisaba
 * nunca. Lo que no se puede quitar y lo ya pedido no cuentan: el aviso saldría en cada
 * carga, para siempre, sin nada que hacer.
 */
export function porRevisar(saltados: SkippedSend[], retenidos: RetainedSend[]): number {
  return (
    saltados.filter((s) => s.descartable).length +
    retenidos.filter((r) => retenidoVisible(r) && !r.unconfirmed).length
  );
}

/** Lo más pronto que se puede reprogramar: dentro de un minuto, como valor del
 *  `<input type="datetime-local">`. Solo lo llama el manejador que abre la edición. */
function minimoReprogramable(): string {
  return toLocalInput(new Date(Date.now() + 60_000));
}

/** Si la hora de un envío ya pasó: entonces sale en cuanto se confirme. Como el de
 *  arriba, solo lo llama un manejador, el de «Enviar». */
function yaEsSuHora(releaseAt: string): boolean {
  return new Date(releaseAt).getTime() <= Date.now();
}

export function ScheduledModal({
  locale,
  open,
  onClose,
  onCambio,
  onIrABorradores,
}: Props): JSX.Element | null {
  const t = useT(locale);
  const {
    listScheduled,
    cancelScheduled,
    rescheduleScheduled,
    listSkippedSends,
    discardSkippedSend,
    listRetainedOutbound,
    sendRetained,
    discardRetained,
  } = usePrivateMailApi();
  const toast = useToast();
  const [items, setItems] = useState<ScheduledItem[]>([]);
  const [cursor, setCursor] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [reload, setReload] = useState(0);
  // «No saldrán». Aparte de la lista: si no se puede leer, el diálogo sigue sin ella.
  const [skipped, setSkipped] = useState<SkippedSend[]>([]);
  // «Del servidor, sin enviar», igual de aparte. Y el que se va a enviar, con si su hora
  // ya pasó: se mira al pulsar «Enviar», porque el render no puede leer el reloj.
  const [retained, setRetained] = useState<RetainedSend[]>([]);
  const [confirmRetained, setConfirmRetained] = useState<{
    item: RetainedSend;
    ahora: boolean;
  } | null>(null);
  // Edición de hora en curso: id + valor del datetime-local.
  const [editId, setEditId] = useState<string | null>(null);
  const [editAt, setEditAt] = useState('');
  // Mínimo del selector (dentro de un minuto), fijado al abrir la edición: el render
  // no puede leer el reloj. Lo que manda es la comprobación de `save`, que sí lo lee.
  const [editMin, setEditMin] = useState('');
  const [busyId, setBusyId] = useState<string | null>(null);
  // El que se va a adelantar, mientras se confirma en su fila.
  const [ahoraId, setAhoraId] = useState<string | null>(null);
  const sinRed = useConnectivity() === 'offline';
  // Foco accesible al abrir/cerrar el editor de hora (los controles de
  // @sytue/ui no reenvían ref, así que se localizan por id).
  const lastEditRef = useRef<string | null>(null);

  // Carga la primera página al abrir (o al reintentar).
  useEffect(() => {
    if (!open) return;
    let active = true;
    setLoading(true);
    setError(false);
    setEditId(null);
    setAhoraId(null);
    listScheduled()
      .then(({ scheduled, nextCursor }) => {
        if (!active) return;
        setItems(scheduled);
        setCursor(nextCursor);
      })
      .catch(() => active && setError(true))
      .finally(() => active && setLoading(false));
    return () => {
      active = false;
    };
  }, [open, reload, listScheduled]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    listSkippedSends()
      .then((v) => active && setSkipped(v))
      .catch(() => active && setSkipped([]));
    return () => {
      active = false;
    };
  }, [open, reload, listSkippedSends]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    listRetainedOutbound()
      .then((v) => active && setRetained(v.filter(retenidoVisible)))
      .catch(() => active && setRetained([]));
    return () => {
      active = false;
    };
  }, [open, reload, listRetainedOutbound]);

  // Al revelar el editor, lleva el foco al input; al cerrarlo, lo devuelve al
  // botón «Editar hora» de esa fila.
  useEffect(() => {
    if (editId) {
      document.getElementById(`sched-at-${editId}`)?.focus();
      lastEditRef.current = editId;
    } else if (lastEditRef.current) {
      document.getElementById(`sched-edit-${lastEditRef.current}`)?.focus();
      lastEditRef.current = null;
    }
  }, [editId]);

  // Al preguntar, el foco va a lo que no envía nada; al decir que no, vuelve al botón.
  const ultimoAhora = useRef<string | null>(null);
  useEffect(() => {
    if (ahoraId) document.getElementById(`sched-now-no-${ahoraId}`)?.focus();
    else if (ultimoAhora.current)
      document.getElementById(`sched-now-${ultimoAhora.current}`)?.focus();
    ultimoAhora.current = ahoraId;
  }, [ahoraId]);

  function handleLoadMore(): void {
    if (loadingMore || !cursor) return;
    setLoadingMore(true);
    listScheduled(cursor)
      .then(({ scheduled, nextCursor }) => {
        setItems((prev) => [...prev, ...scheduled.filter((s) => !prev.some((p) => p.id === s.id))]);
        setCursor(nextCursor);
      })
      .catch(() => setCursor(''))
      .finally(() => setLoadingMore(false));
  }

  async function handleCancel(id: string): Promise<void> {
    setBusyId(id);
    try {
      await cancelScheduled(id);
      setItems((prev) => prev.filter((s) => s.id !== id));
      onCambio?.();
      toast.notify({
        tone: 'success',
        title: t('scheduled.canceled'),
        ...(onIrABorradores
          ? { action: { label: t('shortcuts.goDrafts'), onClick: onIrABorradores } }
          : {}),
      });
    } catch (e) {
      // Con la bóveda, cancelar escribe en ella, y una fusión en curso no lo deja: no
      // ha salido, sigue programado y se dice como la puerta. Decir «el correo ha
      // salido» era falso, y quien quería pararlo se lo creía.
      if (fusionEnCurso(e)) {
        toast.notify(avisoDeFusion(locale));
        return;
      }
      // 409 = el worker ya lo liberó (salió). Refresca para reflejarlo.
      toast.notify({ tone: 'danger', title: t('scheduled.cancelGone') });
      setReload((n) => n + 1);
    } finally {
      setBusyId(null);
    }
  }

  // Quitar de la lista. Si no se puede (uno que aún se está cancelando y el servidor
  // de envío no contesta), se queda: quitarlo diría que no saldrá sin saberlo.
  async function handleDiscard(id: string): Promise<void> {
    setBusyId(id);
    try {
      await discardSkippedSend(id);
      setSkipped((prev) => prev.filter((s) => s.id !== id));
    } catch (e) {
      toast.notify(
        avisoDeFallo(e, locale, { tone: 'danger', title: t('scheduled.skippedDiscardError') }),
      );
    } finally {
      setBusyId(null);
    }
    // La lista es la del núcleo: lo que cambió de motivo al intentarlo vuelve con el suyo.
    listSkippedSends()
      .then(setSkipped)
      .catch(() => undefined);
  }

  function pedirEnvioRetenido(item: RetainedSend): void {
    setConfirmRetained({ item, ahora: yaEsSuHora(item.releaseAt) });
  }

  // Quitar uno retenido de la lista, sin enviarlo. Antes lo que no se quería enviar
  // solo dejaba de avisar enviándolo. Si falla, se queda y se dice. Si ya se pidió
  // enviarlo (un «Enviar» que no llegó a confirmar, u otro dispositivo), no se quita:
  // está arriba, donde se cancela, y se vuelven a pedir las listas para que se vea.
  async function handleDiscardRetained(id: string): Promise<void> {
    setBusyId(id);
    try {
      await discardRetained(id);
      setRetained((prev) => prev.filter((r) => r.id !== id));
    } catch (e) {
      if (e instanceof MailHttpError && e.code === RETAINED_ALREADY) {
        setRetained((prev) => prev.filter((r) => r.id !== id));
        toast.notify({ tone: 'info', title: t('scheduled.retainedDiscardStarted') });
        setReload((n) => n + 1);
      } else {
        toast.notify(
          avisoDeFallo(e, locale, { tone: 'danger', title: t('scheduled.skippedDiscardError') }),
        );
      }
    } finally {
      setBusyId(null);
    }
  }

  // Enviar uno retenido. Si ya se pidió (desde aquí o desde otro dispositivo), no es un
  // fallo: se dice, y la lista se vuelve a pedir al núcleo, que ya lo sabe por el
  // servidor de envío y no lo devuelve. Si otro dispositivo lo quitó, se dice que no
  // saldrá (y, si se llegó a preparar aquí, que está en Borradores). Si sale bien, pasa
  // a la lista de arriba. Si se preparó y no se pudo confirmar, ya está pedido y se
  // sigue intentando: se dice, y arriba se puede cancelar. Con cualquier fallo se
  // vuelven a pedir las listas: lo que se preparó deja de estar aquí y aparece arriba,
  // y quitarlo aquí ya no lo esconde.
  async function handleSendRetained(): Promise<void> {
    const id = confirmRetained?.item.id;
    if (!id) return;
    setBusyId(id);
    try {
      await sendRetained(id);
      toast.notify({ tone: 'success', title: t('scheduled.retainedQueued') });
    } catch (e) {
      if (e instanceof MailHttpError && e.code === RETAINED_ALREADY) {
        setRetained((prev) => prev.filter((r) => r.id !== id));
        toast.notify({ tone: 'info', title: t('scheduled.retainedAlready') });
      } else if (e instanceof MailHttpError && e.code === RETAINED_PENDING) {
        setRetained((prev) => prev.filter((r) => r.id !== id));
        toast.notify({ tone: 'warning', title: t('scheduled.retainedPending') });
      } else if (
        e instanceof MailHttpError &&
        (e.code === RETAINED_REMOVED || e.code === RETAINED_REMOVED_DRAFT)
      ) {
        setRetained((prev) => prev.filter((r) => r.id !== id));
        const texto =
          e.code === RETAINED_REMOVED
            ? 'scheduled.retainedRemoved'
            : 'scheduled.retainedRemovedDraft';
        toast.notify({ tone: 'warning', title: t(texto) });
      } else {
        toast.notify(
          avisoDeFallo(e, locale, { tone: 'danger', title: t('scheduled.retainedError') }),
        );
      }
    } finally {
      setReload((n) => n + 1);
      setBusyId(null);
      setConfirmRetained(null);
    }
  }

  // Adelantar uno: cambiarle la hora, no enviar otro. Sale por el mismo sitio que si se
  // hubiera esperado, así que no puede salir dos veces.
  async function handleSendNow(id: string): Promise<void> {
    setBusyId(id);
    try {
      await rescheduleScheduled(id, new Date(Date.now() + AHORA_MS).toISOString());
      setItems((prev) => prev.filter((s) => s.id !== id));
      onCambio?.();
      toast.notify({ tone: 'success', title: t('scheduled.retainedConfirmNow') });
    } catch (e) {
      if (fusionEnCurso(e)) {
        toast.notify(avisoDeFusion(locale));
        return;
      }
      toast.notify({ tone: 'danger', title: t('scheduled.rescheduleGone') });
      setReload((n) => n + 1);
    } finally {
      setBusyId(null);
      setAhoraId(null);
    }
  }

  function startEdit(item: ScheduledItem): void {
    setEditId(item.id);
    setEditAt(toLocalInput(new Date(item.releaseAt)));
    setEditMin(minimoReprogramable());
  }

  async function saveEdit(id: string): Promise<void> {
    const when = new Date(editAt);
    if (!editAt || Number.isNaN(when.getTime()) || when.getTime() <= Date.now()) {
      toast.notify({ tone: 'danger', title: t('compose.scheduleFuture') });
      return;
    }
    setBusyId(id);
    try {
      const { releaseAt } = await rescheduleScheduled(id, when.toISOString());
      setItems((prev) =>
        prev
          .map((s) => (s.id === id ? { ...s, releaseAt: releaseAt || when.toISOString() } : s))
          .sort((a, b) => a.releaseAt.localeCompare(b.releaseAt)),
      );
      setEditId(null);
      onCambio?.();
      toast.notify({ tone: 'success', title: t('scheduled.timeUpdated') });
    } catch (e) {
      // Como cancelar: con una fusión en curso no ha salido ni ha cambiado de hora. La
      // edición sigue abierta con la hora nueva, para guardarla cuando acabe.
      if (fusionEnCurso(e)) {
        toast.notify(avisoDeFusion(locale));
        return;
      }
      toast.notify({ tone: 'danger', title: t('scheduled.rescheduleGone') });
      setReload((n) => n + 1);
    } finally {
      setBusyId(null);
    }
  }

  return (
    <>
      <Modal
        open={open}
        onClose={onClose}
        title={t('scheduled.title')}
        size="lg"
        footer={
          <>
            <Button variant="secondary" onClick={onClose}>
              {t('common.close')}
            </Button>
          </>
        }
      >
        {loading ? (
          <div class="text-text-subtle flex items-center gap-2 py-6">
            <Spinner size={16} label={t('scheduled.loading')} />
            <span class="text-sm" aria-hidden="true">
              {t('common.loading')}
            </span>
          </div>
        ) : error ? (
          <div class="flex flex-col items-start gap-2 py-2" role="alert">
            <p class="text-text flex items-start gap-2 text-sm">
              <Icon name="warning" size={16} class="mt-0.5 shrink-0" />
              {t('scheduled.loadError')}
            </p>
            <Button size="sm" variant="secondary" onClick={() => setReload((n) => n + 1)}>
              {t('common.retry')}
            </Button>
          </div>
        ) : items.length === 0 ? (
          <EmptyState compact icon="clock" title={t('scheduled.empty')} />
        ) : (
          <ul class="divide-border border-border flex flex-col divide-y rounded-md border">
            {items.map((s) => (
              <li key={s.id} class="flex flex-col gap-2 px-3 py-3">
                {/* En el teléfono, el mensaje entero arriba y sus acciones debajo, a la
                  derecha: al lado le quedaban 131 px y la fecha partía en dos. */}
                <div class="flex items-start justify-between gap-3 max-md:flex-col max-md:items-stretch max-md:gap-2">
                  <div class="min-w-0">
                    <p class="text-text truncate text-sm font-medium">
                      {s.subject || t('common.noSubject')}
                    </p>
                    <p class="sytue-meta truncate">
                      {t('scheduled.recipients', { addresses: s.recipients.join(', ') })}
                    </p>
                    <p class="sytue-meta mt-0.5 flex items-center gap-1.5">
                      <Icon name="bell" size={14} class="shrink-0" />
                      <span class="tabular-nums">{fullDate(locale, s.releaseAt)}</span>
                    </p>
                  </div>
                  {ahoraId === s.id ? (
                    <div class="flex shrink-0 flex-wrap items-center gap-2 max-md:justify-end">
                      <span class="text-text-muted text-sm">
                        {t('scheduled.retainedConfirmNow')}
                      </span>
                      <Button
                        size="sm"
                        variant="primary"
                        loading={busyId === s.id}
                        disabled={sinRed}
                        onClick={() => void handleSendNow(s.id)}
                      >
                        {t('scheduled.sendNow')}
                      </Button>
                      <Button
                        id={`sched-now-no-${s.id}`}
                        size="sm"
                        variant="secondary"
                        disabled={busyId === s.id}
                        onClick={() => setAhoraId(null)}
                      >
                        {t('common.no')}
                      </Button>
                    </div>
                  ) : editId !== s.id ? (
                    <div class="flex shrink-0 flex-wrap items-center gap-2 max-md:justify-end">
                      <Button
                        id={`sched-now-${s.id}`}
                        size="sm"
                        variant="ghost"
                        disabled={sinRed || busyId === s.id}
                        onClick={() => setAhoraId(s.id)}
                      >
                        {t('scheduled.sendNow')}
                      </Button>
                      <Button
                        id={`sched-edit-${s.id}`}
                        size="sm"
                        variant="ghost"
                        disabled={busyId === s.id}
                        onClick={() => startEdit(s)}
                      >
                        {t('scheduled.editTime')}
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        loading={busyId === s.id}
                        onClick={() => void handleCancel(s.id)}
                      >
                        {t('common.cancel')}
                      </Button>
                    </div>
                  ) : null}
                </div>
                {editId === s.id ? (
                  <div class="border-border flex flex-wrap items-end gap-3 border-t pt-3">
                    {/* `max-md:min-w-0`: aquí el hueco a 320px son 214px —el diálogo son
                      288, menos el `px-6` del cuerpo, el borde de la lista y el `px-3`
                      de la fila—, o sea 26 menos que los 240 de `min-w-[15rem]`. Un
                      mínimo mayor que su contenedor no encoge: sacaba el cuerpo del
                      diálogo a scroll lateral. */}
                    <div class="min-w-[15rem] flex-1 max-md:min-w-0 max-md:basis-full">
                      <FieldGroup label={t('scheduled.newDateTime')} htmlFor={`sched-at-${s.id}`}>
                        <Input
                          id={`sched-at-${s.id}`}
                          type="datetime-local"
                          value={editAt}
                          min={editMin}
                          onInput={(e) => setEditAt(e.currentTarget.value)}
                        />
                      </FieldGroup>
                    </div>
                    <div class="flex gap-2 max-md:w-full max-md:justify-end">
                      <Button size="sm" variant="ghost" onClick={() => setEditId(null)}>
                        {t('common.discard')}
                      </Button>
                      <Button
                        size="sm"
                        variant="primary"
                        loading={busyId === s.id}
                        onClick={() => void saveEdit(s.id)}
                      >
                        {t('scheduled.saveTime')}
                      </Button>
                    </div>
                  </div>
                ) : null}
              </li>
            ))}
          </ul>
        )}
        {!loading && cursor ? (
          <div class="mt-3 flex justify-center">
            <Button size="sm" variant="secondary" loading={loadingMore} onClick={handleLoadMore}>
              {t('common.loadMore')}
            </Button>
          </div>
        ) : null}
        {!loading && skipped.length > 0 ? (
          <section class="mt-6" aria-labelledby="sched-skipped-title">
            <h3 id="sched-skipped-title" class="text-text text-sm font-semibold">
              {t('scheduled.skippedTitle')}
            </h3>
            <ul class="divide-border border-border mt-2 flex flex-col divide-y rounded-md border">
              {skipped.map((s) => (
                <li
                  key={s.id}
                  data-saltado={s.motivo || 'no-vale'}
                  class="flex items-start justify-between gap-3 px-3 py-3 max-md:flex-col max-md:items-stretch max-md:gap-2"
                >
                  <div class="min-w-0">
                    <p class="text-text truncate text-sm font-medium">
                      {s.subject || t('common.noSubject')}
                    </p>
                    {s.recipients.length > 0 ? (
                      <p class="sytue-meta truncate">
                        {t('scheduled.recipients', { addresses: s.recipients.join(', ') })}
                      </p>
                    ) : null}
                    <p class="sytue-meta mt-0.5">{t(TEXTO_SALTADO[s.motivo])}</p>
                  </div>
                  {s.descartable ? (
                    <div class="flex shrink-0 items-center max-md:justify-end">
                      <Button
                        size="sm"
                        variant="ghost"
                        loading={busyId === s.id}
                        onClick={() => void handleDiscard(s.id)}
                      >
                        {t('scheduled.skippedDiscard')}
                      </Button>
                    </div>
                  ) : null}
                </li>
              ))}
            </ul>
          </section>
        ) : null}
        {!loading && retained.length > 0 ? (
          <section class="mt-6" aria-labelledby="sched-retained-title">
            <h3 id="sched-retained-title" class="text-text text-sm font-semibold">
              {t('scheduled.retainedTitle')}
            </h3>
            <p class="sytue-meta mt-1">{t('scheduled.retainedBody')}</p>
            <ul class="divide-border border-border mt-2 flex flex-col divide-y rounded-md border">
              {retained.map((r) => {
                const estado = r.situation;
                return (
                  <li
                    key={r.id}
                    data-retenido={estado}
                    class="flex items-start justify-between gap-3 px-3 py-3 max-md:flex-col max-md:items-stretch max-md:gap-2"
                  >
                    <div class="min-w-0">
                      <p class="text-text truncate text-sm font-medium">
                        {r.subject || t('common.noSubject')}
                      </p>
                      {r.recipients.length > 0 ? (
                        <p class="sytue-meta truncate">
                          {t('scheduled.recipients', { addresses: r.recipients.join(', ') })}
                        </p>
                      ) : null}
                      {estado === 'enviar' ? (
                        <p class="sytue-meta mt-0.5 flex items-center gap-1.5">
                          <Icon name="bell" size={14} class="shrink-0" />
                          <span class="tabular-nums">{fullDate(locale, r.releaseAt)}</span>
                        </p>
                      ) : (
                        <p class="sytue-meta mt-0.5">{t(TEXTO_RETENIDO[estado])}</p>
                      )}
                    </div>
                    <div class="flex shrink-0 items-center gap-2 max-md:justify-end">
                      {estado === 'enviar' ? (
                        <Button
                          size="sm"
                          variant="ghost"
                          loading={busyId === r.id}
                          onClick={() => pedirEnvioRetenido(r)}
                        >
                          {t('scheduled.retainedSend')}
                        </Button>
                      ) : null}
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={busyId === r.id}
                        onClick={() => void handleDiscardRetained(r.id)}
                      >
                        {t('scheduled.skippedDiscard')}
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          </section>
        ) : null}
      </Modal>
      <ConfirmDialog
        open={open && confirmRetained !== null}
        onClose={() => setConfirmRetained(null)}
        onConfirm={() => void handleSendRetained()}
        title={confirmRetained?.item.subject || t('common.noSubject')}
        confirmLabel={t('scheduled.retainedSend')}
        busy={confirmRetained !== null && busyId === confirmRetained.item.id}
      >
        <p>
          {confirmRetained?.ahora
            ? t('scheduled.retainedConfirmNow')
            : t('scheduled.retainedConfirmAt', {
                date: confirmRetained ? fullDate(locale, confirmRetained.item.releaseAt) : '',
              })}
        </p>
      </ConfirmDialog>
    </>
  );
}
