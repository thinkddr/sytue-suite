/**
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * FuentesRetenidas — las apps congeladas de quien ya no es miembro (D6).
 *
 * Cuando alguien pasa una app a su bóveda, la copia del servidor se congela hasta
 * que la persona la suelta. Si se va sin soltarla, la organización se queda con esos
 * datos de solo lectura para siempre: solo la propia persona podía soltarlos. Aquí
 * administración devuelve a los datos del servidor las de quien ya no responde.
 *
 * Lo que la pantalla NO decide: quién sale (Sytue ID no lista a los miembros activos
 * o suspendidos), qué se puede soltar (`releasable`, con la regla de Sytue ID: Drive
 * y el Hub solo cuando la cuenta ya no puede volver) ni si la época sigue siendo la
 * que se enseñó (`stale`). Mail no sale nunca: su salida es «Vaciar» de la persona.
 *
 * Pide identificación reciente (step-up) y la casilla de que se pierde lo escrito
 * solo en la bóveda; después vuelve a pedir la lista, que es lo único que dice con
 * verdad qué sigue retenido. Solo se pinta si hay alguna, como las bajas.
 *
 * De un ex miembro con la cuenta viva dice cuándo salió: lo suyo no se suelta solo
 * hasta pasados 30 días (D6), por si quitarle fue un error, pero el «soltar» de aquí
 * no espera. Si sigue en ese plazo, lo dice en la fila y en la confirmación.
 */
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Badge, Button, Checkbox, ConfirmDialog, appForKey, useToast } from '@sytue/ui';
import {
  formatDate,
  formatDateTime,
  formatList,
  formatRelativeTime,
  type Locale,
} from '@sytue/i18n';
import { useSesionCaida } from '@sytue/shell';
import { useTGestion, type ClaveGestion, type TGestion } from '../i18n/gestion/index.js';
import { pedirReautenticacion } from '../lib/reautenticar.js';
import {
  peticionDeSoltar,
  personasConFuentes,
  productosPorResultado,
  rechazoDeSoltar,
  resultadosDeSoltar,
  resumenDeSalida,
  type PersonaConFuentes,
  type RechazoDeSoltar,
  type ResultadoSoltar,
} from '../lib/gestion.js';

interface Props {
  locale: Locale;
}

/** El caso de Sytue ID (`merge.Caso*`) a su rótulo. */
const SITUACION: Record<string, ClaveGestion> = {
  former_member: 'gestion.retenidas.situacion.former_member',
  deleted: 'gestion.retenidas.situacion.deleted',
  erasing: 'gestion.retenidas.situacion.erasing',
  closed: 'gestion.retenidas.situacion.closed',
  restorable: 'gestion.retenidas.situacion.restorable',
  unknown: 'gestion.retenidas.situacion.unknown',
};

/** Un aviso por resultado, con su tono: lo soltado y lo que no, por separado. */
const RESULTADO: {
  r: ResultadoSoltar;
  clave: ClaveGestion;
  tono: 'success' | 'warning' | 'danger';
}[] = [
  { r: 'released', clave: 'gestion.retenidas.resultado.released', tono: 'success' },
  { r: 'stale', clave: 'gestion.retenidas.resultado.stale', tono: 'warning' },
  { r: 'not_releasable', clave: 'gestion.retenidas.resultado.not_releasable', tono: 'warning' },
  // Una fusión tiene cerrada la organización: no se soltó nada, pero no es un fallo.
  // Aviso que se queda (no se va solo) y sin el rojo de `error`; nada se repite solo.
  { r: 'merging', clave: 'gestion.retenidas.resultado.merging', tono: 'warning' },
  { r: 'error', clave: 'gestion.retenidas.resultado.error', tono: 'danger' },
];

/** Nombre de marca del producto; el Hub de los avisos es la app `one` del catálogo. */
function nombreDe(producto: string): string {
  return appForKey(producto === 'hub' ? 'one' : producto)?.name ?? producto;
}

/**
 * Cuándo salió un ex miembro y, mientras dura su gracia (D6), que si vuelve
 * encuentra sus apps como las dejó y que soltarlas aquí no espera. Es lo que hay que
 * saber antes de soltar: quizá quitarle fue un error que se arregla invitándole otra
 * vez. `null` si no es un ex miembro con la cuenta viva.
 */
function textoDeSalida(
  tg: TGestion,
  locale: Locale,
  p: PersonaConFuentes,
  ahora: number,
): string | null {
  if (!p.departure) return null;
  const { salio, graciaHasta } = resumenDeSalida(p.departure, ahora);
  const cuando =
    'dias' in salio
      ? tg('gestion.retenidas.salio', {
          when: formatRelativeTime(locale, 0 - salio.dias, 'day', 'long'),
        })
      : tg('gestion.retenidas.salioAntes', { date: formatDate(locale, salio.antesDe) });
  return graciaHasta
    ? `${cuando} ${tg('gestion.retenidas.gracia', { date: formatDate(locale, graciaHasta) })}`
    : cuando;
}

export default function FuentesRetenidas({ locale }: Props) {
  const tg = useTGestion(locale);
  const toast = useToast();
  const sesion = useSesionCaida({ locale });
  const [personas, setPersonas] = useState<PersonaConFuentes[]>([]);
  /** Sytue ID enseña como mucho 200 personas: hay más detrás. */
  const [hayMas, setHayMas] = useState(false);
  /** Lo marcado, por persona: `subject` → productos. */
  const [marcados, setMarcados] = useState<Record<string, ReadonlySet<string>>>({});
  const [aSoltar, setASoltar] = useState<PersonaConFuentes | null>(null);
  const [entendido, setEntendido] = useState(false);
  const [soltando, setSoltando] = useState(false);
  /** El momento de la última lista: «salió hace N días» se cuenta desde aquí. */
  const [ahora, setAhora] = useState(() => Date.now());

  const cargar = useCallback(async () => {
    const r = await fetch('/api/admin/retained-sources', {
      headers: { accept: 'application/json' },
    });
    if (!r.ok) throw new Error(String(r.status));
    const d = (await r.json()) as { people?: unknown; more?: unknown };
    setPersonas(personasConFuentes(d.people));
    setHayMas(d.more === true);
    setAhora(Date.now());
    setMarcados({});
  }, []);

  useEffect(() => {
    // Sin la lista la sección no se pinta: es una ayuda, no la pantalla.
    cargar().catch(() => undefined);
  }, [cargar]);

  function marcar(subject: string, producto: string, si: boolean) {
    setMarcados((prev) => {
      const s = new Set(prev[subject] ?? []);
      if (si) s.add(producto);
      else s.delete(producto);
      return { ...prev, [subject]: s };
    });
  }

  async function soltar(p: PersonaConFuentes) {
    const peticion = peticionDeSoltar(p, marcados[p.subject] ?? new Set());
    if (!peticion) return;
    setSoltando(true);
    let cerrar = true;
    try {
      const res = await sesion.mandar('/api/admin/retained-sources', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(peticion),
      });
      if (!res) {
        cerrar = false;
        return;
      }
      if (await pedirReautenticacion(res)) {
        cerrar = false;
        return;
      }
      if (res.ok) {
        const d = (await res.json()) as { results?: unknown };
        const por = productosPorResultado(resultadosDeSoltar(d.results));
        for (const { r, clave, tono } of RESULTADO) {
          if (por[r].length === 0) continue;
          toast.notify({
            tone: tono,
            title: tg(clave, { products: formatList(locale, por[r].map(nombreDe)) }),
          });
        }
      } else {
        const c = (await res.json().catch(() => ({}))) as { code?: string };
        const rechazo = rechazoDeSoltar(res.status, c.code);
        const productos = formatList(
          locale,
          peticion.items.map((i) => nombreDe(i.product)),
        );
        const titulo: Record<RechazoDeSoltar, string> = {
          nada: tg('gestion.retenidas.nada'),
          esMiembro: tg('gestion.retenidas.esMiembro'),
          // No se ha tocado nada: lo mismo que un `not_releasable` por producto.
          noSoltable: tg('gestion.retenidas.resultado.not_releasable', { products: productos }),
          fallo: tg('gestion.retenidas.fallo'),
        };
        toast.notify({
          tone: rechazo === 'fallo' ? 'danger' : 'warning',
          title: titulo[rechazo],
        });
      }
    } catch {
      toast.notify({ tone: 'danger', title: tg('gestion.retenidas.fallo') });
    } finally {
      setSoltando(false);
      if (cerrar) {
        setASoltar(null);
        setEntendido(false);
        // Pase lo que pase, la lista se vuelve a pedir: lo que siga en ella es lo
        // que sigue retenido, y es lo único que la pantalla puede afirmar.
        await cargar().catch(() => undefined);
      }
    }
  }

  if (personas.length === 0) return null;

  const salidaASoltar = aSoltar ? textoDeSalida(tg, locale, aSoltar, ahora) : null;
  const elegidos = aSoltar
    ? (peticionDeSoltar(aSoltar, marcados[aSoltar.subject] ?? new Set())?.items ?? [])
    : [];

  return (
    <section
      aria-labelledby="retenidas-titulo"
      class="border-border bg-surface mx-4 mt-4 rounded-lg border"
    >
      <div class="border-border flex flex-wrap items-baseline gap-x-2 gap-y-1 border-b px-3 py-2.5">
        <h2 id="retenidas-titulo" class="text-text text-sm font-semibold">
          {tg('gestion.retenidas.titulo')}
        </h2>
        <span class="text-text-muted text-sm">
          ({personas.length}
          {hayMas ? '+' : ''})
        </span>
        <p class="text-text-muted w-full text-sm">{tg('gestion.retenidas.ayuda')}</p>
        <p class="text-text-muted w-full text-sm">
          {tg('gestion.retenidas.personales', { drive: nombreDe('drive'), hub: nombreDe('hub') })}
        </p>
      </div>
      <ul class="divide-border divide-y">
        {personas.map((p) => {
          const suyos = marcados[p.subject] ?? new Set<string>();
          const quien = p.name || p.email || p.subject;
          const salida = textoDeSalida(tg, locale, p, ahora);
          return (
            <li key={p.subject} class="flex flex-col gap-2 px-3 py-2">
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                <span class="min-w-0 flex-1">
                  <span class="text-text block truncate text-sm font-medium">{quien}</span>
                  {p.email && p.email !== quien ? (
                    <span class="sytue-meta block truncate">{p.email}</span>
                  ) : null}
                  {salida ? <span class="sytue-meta block">{salida}</span> : null}
                </span>
                <Badge tone="neutral">
                  {tg(SITUACION[p.situation] ?? 'gestion.retenidas.situacion.unknown')}
                </Badge>
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={soltando || peticionDeSoltar(p, suyos) === null}
                  onClick={() => {
                    sesion.olvidar();
                    setEntendido(false);
                    setASoltar(p);
                  }}
                >
                  {tg('gestion.retenidas.soltar')}
                </Button>
              </div>
              <ul class="flex flex-col gap-1 pl-1">
                {p.sources.map((f) => (
                  <li key={f.product} class="flex flex-wrap items-center gap-x-3 gap-y-0.5">
                    {f.releasable ? (
                      <Checkbox
                        label={nombreDe(f.product)}
                        checked={suyos.has(f.product)}
                        disabled={soltando}
                        onChange={(e) => marcar(p.subject, f.product, e.currentTarget.checked)}
                      />
                    ) : (
                      <span class="text-text text-sm">{nombreDe(f.product)}</span>
                    )}
                    <span class="sytue-meta">
                      {f.started_at
                        ? tg('gestion.retenidas.desde', {
                            when: formatDateTime(locale, f.started_at),
                          })
                        : null}
                      {f.releasable ? null : (
                        <>
                          {f.started_at ? ' · ' : null}
                          {tg('gestion.retenidas.noSoltable')}
                        </>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
            </li>
          );
        })}
      </ul>
      <ConfirmDialog
        open={aSoltar !== null}
        onClose={() => {
          if (!soltando) {
            sesion.olvidar();
            setASoltar(null);
            setEntendido(false);
          }
        }}
        onConfirm={() => {
          if (aSoltar && entendido) void soltar(aSoltar);
        }}
        title={tg('gestion.retenidas.confirmarTitulo', {
          name: aSoltar?.name || aSoltar?.email || aSoltar?.subject || '',
        })}
        confirmLabel={tg('gestion.retenidas.soltar')}
        tone="danger"
        confirmDisabled={!entendido || elegidos.length === 0}
        busy={soltando}
      >
        {salidaASoltar ? <p class="text-text text-sm">{salidaASoltar}</p> : null}
        <p class="text-text-muted text-sm">
          {tg('gestion.retenidas.confirmar', {
            products: formatList(
              locale,
              elegidos.map((i) => nombreDe(i.product)),
            ),
          })}
        </p>
        <Checkbox
          label={tg('gestion.retenidas.entiendo')}
          checked={entendido}
          disabled={soltando}
          onChange={(e) => setEntendido(e.currentTarget.checked)}
        />
        {sesion.aviso}
      </ConfirmDialog>
    </section>
  );
}
