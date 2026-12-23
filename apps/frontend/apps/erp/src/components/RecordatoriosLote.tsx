/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El recordatorio de pago a varias facturas vencidas de una vez. Antes de mandar nada se ve
 * a quién y a qué dirección, y se puede quitar a alguien; después, cuáles salieron y cuáles
 * no. Cada factura es un correo del servicio, el mismo de su ficha (EnviarFactura.tsx).
 *
 * Nadie recibe dos veces lo mismo por un fallo: lo enviado no se repite, y de lo que se
 * quedó sin respuesta se mira el historial de la factura —donde el servicio apunta cada
 * envío— antes de volver a intentarlo. Fyne: `recordatorios.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, Checkbox, InlineHelp, Modal, Skeleton } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { api, ErrorApi, mensajeDeError } from '../lib/api.js';
import { diaDe } from '../lib/calendario.js';
import { formatearDinero, formatearFecha, nombreDe } from './formato.js';
import { hoyISO } from './Seguimiento.js';
import type { EntradaHistorial, Registro } from './tipos.js';
import { diasVencida } from './vencimiento.js';

type Fase = 'lista' | 'enviando' | 'enviada' | 'fallo';

interface Fila {
  factura: Registro;
  para: string;
  incluida: boolean;
  /** Hoy ya se le escribió por esta factura. */
  avisadaHoy: boolean;
  /** Las notas del historial de antes de empezar: una nueva con su correo es el envío. */
  notas: Set<string>;
  fase: Fase;
  /** El envío se quedó sin respuesta: pudo salir. Se comprueba antes de repetir. */
  enDuda: boolean;
  motivo: string;
}

/** Las que se pueden reclamar: vencidas y con algo que cobrar. */
export function reclamables(registros: readonly Registro[]): Registro[] {
  return registros.filter((r) => diasVencida(r) > 0 && Number(r.data['total'] ?? 0) > 0);
}

/** Las notas del historial que llevan esa dirección: el servicio la escribe al enviar. */
async function notasCon(factura: string, para: string): Promise<EntradaHistorial[]> {
  const r = await api<{ historial: EntradaHistorial[] | null }>(
    `factura_venta/${factura}/historial`,
  );
  return (r.historial ?? []).filter(
    (e) => e.tipo === 'nota' && para !== '' && (e.texto ?? '').includes(para),
  );
}

/**
 * Lo que el servicio contestó sin haber mandado nada. Un corte o un 5xx no lo dicen: un 502 sin
 * el código del servicio es de lo que hay por medio, y puede llegar con el correo ya fuera.
 */
const seguroQueNoSalio = (e: unknown): boolean =>
  e instanceof ErrorApi &&
  ((e.estado >= 400 && e.estado < 500) || e.codigo === 'correo_no_enviado');

export function RecordatoriosLote({
  marcadas,
  etiquetas,
  locale,
  t,
  onCerrar,
}: {
  /** Las filas marcadas en la lista; las que no se pueden reclamar se cuentan y se dejan. */
  marcadas: readonly Registro[];
  etiquetas: Record<string, string>;
  locale: string;
  t: T;
  /** `todas`: no quedó ninguna por enviar. */
  onCerrar: (todas: boolean) => void;
}): JSX.Element {
  const [facturas] = useState(() => reclamables(marcadas));
  const [filas, setFilas] = useState<Fila[] | null>(null);
  const [disponible, setDisponible] = useState(true);
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const [hecho, setHecho] = useState(false);

  useEffect(() => {
    let vivo = true;
    void (async () => {
      const out: Fila[] = [];
      try {
        // De seis en seis: ni una detrás de otra ni cincuenta a la vez.
        for (let i = 0; i < facturas.length; i += 6) {
          out.push(
            // oxlint-disable-next-line no-await-in-loop -- tandas
            ...(await Promise.all(
              facturas.slice(i, i + 6).map(async (factura): Promise<Fila> => {
                const d = await api<{ para: string; disponible: boolean }>(
                  `factura_venta/${factura.id}/enviar`,
                );
                if (!d.disponible && vivo) setDisponible(false);
                const notas = await notasCon(factura.id, d.para);
                const avisadaHoy = notas.some((n) => diaDe(n.creado_en) === hoyISO());
                return {
                  factura,
                  para: d.para,
                  incluida: d.para !== '' && !avisadaHoy,
                  avisadaHoy,
                  notas: new Set(notas.map((n) => n.id)),
                  fase: 'lista',
                  enDuda: false,
                  motivo: '',
                };
              }),
            )),
          );
          if (!vivo) return;
        }
        setFilas(out);
      } catch (e) {
        // Sin saber a quién ni si ya se le escribió, no se manda nada.
        if (vivo) setError(mensajeDeError(e, t));
      }
    })();
    return () => {
      vivo = false;
    };
  }, [facturas, t]);

  const pendientes = (filas ?? []).filter((f) => f.incluida && f.fase !== 'enviada');
  const enviadas = (filas ?? []).filter((f) => f.fase === 'enviada').length;
  const fallidas = (filas ?? []).filter((f) => f.fase === 'fallo').length;
  const sinCorreo = (filas ?? []).filter((f) => f.para === '').length;
  const saltadas = marcadas.length - facturas.length;

  function poner(id: string, cambio: Partial<Fila>): void {
    setFilas((fs) => fs?.map((f) => (f.factura.id === id ? { ...f, ...cambio } : f)) ?? fs);
  }

  async function enviarUna(f: Fila): Promise<void> {
    const { factura, para } = f;
    const ref = factura.ref || nombreDe(factura);
    const salio = async (): Promise<boolean> =>
      (await notasCon(factura.id, para)).some((n) => !f.notas.has(n.id));
    poner(factura.id, { fase: 'enviando', motivo: '' });
    try {
      if (f.enDuda && (await salio())) {
        poner(factura.id, { fase: 'enviada', enDuda: false });
        return;
      }
    } catch {
      poner(factura.id, { fase: 'fallo', motivo: t('remind.unknown') });
      return;
    }
    try {
      await api(`factura_venta/${factura.id}/enviar`, {
        method: 'POST',
        body: JSON.stringify({
          para,
          asunto: t('remind.defaultSubject', { ref }),
          mensaje: t('remind.defaultMessage', {
            ref,
            amount: formatearDinero(Number(factura.data['total'] ?? 0), locale),
            date: formatearFecha(String(factura.data['vencimiento'] ?? ''), locale),
          }),
          recordatorio: true,
        }),
      });
      poner(factura.id, { fase: 'enviada', enDuda: false });
    } catch (e) {
      if (seguroQueNoSalio(e)) {
        poner(factura.id, {
          fase: 'fallo',
          enDuda: false,
          motivo:
            e instanceof ErrorApi && e.estado === 502 ? t('send.failed') : mensajeDeError(e, t),
        });
        return;
      }
      const consta = await salio().catch(() => false);
      poner(
        factura.id,
        consta
          ? { fase: 'enviada', enDuda: false }
          : { fase: 'fallo', enDuda: true, motivo: t('remind.unknown') },
      );
    }
  }

  async function enviar(): Promise<void> {
    if (enviando) return;
    setEnviando(true);
    // Una detrás de otra: si algo va mal de raíz, se ve en la primera y no en las treinta.
    // oxlint-disable-next-line no-await-in-loop -- en orden a propósito
    for (const f of pendientes) await enviarUna(f);
    setEnviando(false);
    setHecho(true);
  }

  const cerrar = (): void => {
    if (!enviando) onCerrar(hecho && pendientes.length === 0 && fallidas === 0 && enviadas > 0);
  };
  return (
    <Modal
      open
      onClose={cerrar}
      dismissable={!enviando}
      title={t('remind.batch')}
      footer={
        <>
          <Button variant="ghost" disabled={enviando} onClick={cerrar}>
            {t('action.close')}
          </Button>
          {hecho && pendientes.length === 0 ? null : (
            <Button
              variant="primary"
              loading={enviando}
              disabled={!filas || !disponible || pendientes.length === 0}
              onClick={() => void enviar()}
            >
              {t(hecho ? 'action.retry' : 'remind.batchSend', { count: pendientes.length })}
            </Button>
          )}
        </>
      }
    >
      <div class="space-y-3">
        <p class="text-text-muted text-sm">{t('remind.batchHint')}</p>
        {!disponible ? <InlineHelp tone="warning">{t('send.unavailable')}</InlineHelp> : null}
        {error ? <InlineHelp tone="danger">{error}</InlineHelp> : null}
        {saltadas > 0 ? (
          <p class="text-text-muted text-sm">{t('remind.skipped', { count: saltadas })}</p>
        ) : null}
        {sinCorreo > 0 ? (
          <InlineHelp tone="warning">{t('remind.withoutEmail', { count: sinCorreo })}</InlineHelp>
        ) : null}
        <p role="status" class={hecho ? 'text-text text-sm font-medium' : 'sr-only'}>
          {hecho ? t('remind.result', { sent: enviadas, failed: fallidas }) : ''}
        </p>
        {!filas ? (
          error ? null : (
            <Skeleton width="100%" height="8rem" />
          )
        ) : (
          <ul class="divide-border divide-y">
            {filas.map((f) => {
              const nombre =
                etiquetas[String(f.factura.data['cliente'] ?? '')] ?? nombreDe(f.factura);
              return (
                <li
                  key={f.factura.id}
                  data-recordatorio={f.fase}
                  class="flex items-start gap-3 py-2 text-sm"
                >
                  <label class="flex min-w-0 flex-1 cursor-pointer items-start gap-3 pointer-coarse:min-h-[max(44px,2.75rem)]">
                    <Checkbox
                      checked={f.incluida}
                      disabled={f.para === '' || enviando || f.fase === 'enviada'}
                      onChange={() => poner(f.factura.id, { incluida: !f.incluida })}
                    />
                    <span class="min-w-0">
                      <span class="text-text block font-medium break-words">
                        {nombre} · {f.factura.ref}
                      </span>
                      <span class="text-text-muted block text-xs break-words">
                        {formatearDinero(Number(f.factura.data['total'] ?? 0), locale)} ·{' '}
                        {t('due.overdue', { n: diasVencida(f.factura) })} ·{' '}
                        {f.para || t('remind.noEmail')}
                      </span>
                      {f.motivo ? (
                        <span class="text-danger-text block text-xs">{f.motivo}</span>
                      ) : f.avisadaHoy && f.fase === 'lista' ? (
                        <span class="text-text-muted block text-xs">{t('remind.today')}</span>
                      ) : null}
                    </span>
                  </label>
                  {f.fase === 'enviada' ? (
                    <Badge tone="success">{t('remind.rowSent')}</Badge>
                  ) : f.fase === 'fallo' ? (
                    <Badge tone="danger">{t('remind.rowFailed')}</Badge>
                  ) : null}
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </Modal>
  );
}
