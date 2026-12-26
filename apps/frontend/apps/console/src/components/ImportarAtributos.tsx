/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ImportarAtributos — departamento, puesto y ubicación de muchas personas, desde un CSV.
 *
 * Los grupos dinámicos viven de estos tres datos y solo se podían escribir ficha a
 * ficha. El fichero se lee aquí y no se sube a ningún sitio; antes de tocar a nadie se
 * enseña qué cambiaría en cada persona, y se dice a quién no se le aplicó.
 */
import { useState } from 'preact/hooks';
import { Button, InlineHelp, Modal, Spinner, enTandas } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT, type ConsoleMessageKey } from '../i18n/index.js';
import { useTHerramientas, type ClaveHerramientas } from '../i18n/herramientas/index.js';
import {
  ATRIBUTOS,
  leerAtributos,
  MAX_IMPORTADAS,
  planDeAtributos,
  type Atributo,
  type LecturaAtributos,
  type PlanDeAtributos,
} from '../lib/importar-atributos.js';
import { personasPorCorreo } from '../lib/personas.js';
import type { DirectoryUser } from '../lib/types.js';
import { ErrorHttp, statusDe } from '../lib/useCarga.js';
import { FallosPorPersona, motivoDeStatus, type FalloDePersona } from './EstadoDeCarga.js';

const ROTULO: Record<Atributo, ConsoleMessageKey> = {
  department: 'rule.attr.department',
  title: 'rule.attr.title',
  location: 'rule.attr.location',
};

const FALLO: Record<Extract<LecturaAtributos, { ok: false }>['fallo'], ClaveHerramientas> = {
  ilegible: 'herr.importar.ilegible',
  sin_correo: 'herr.importar.sinCorreo',
  sin_atributos: 'herr.importar.sinColumnas',
  vacio: 'herr.importar.vacio',
  demasiadas: 'herr.importar.demasiadas',
};

/** Excel guarda «CSV» en Windows-1252: leído como UTF-8, «Dirección» se guardaría rota. */
export function textoDeCsv(bytes: ArrayBuffer): string {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes);
  } catch {
    return new TextDecoder('windows-1252').decode(bytes);
  }
}

interface Previa {
  plan: PlanDeAtributos;
  sinCorreo: number;
  repetidas: number;
}

export default function ImportarAtributos({
  locale,
  onGuardados,
  onCerrar,
}: {
  locale: Locale;
  /** Las personas con lo que Sytue ID ha guardado de verdad. */
  onGuardados: (personas: DirectoryUser[]) => void;
  onCerrar: () => void;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [trabajando, setTrabajando] = useState(false);
  const [fallo, setFallo] = useState('');
  const [previa, setPrevia] = useState<Previa | null>(null);
  const [resultado, setResultado] = useState<{ hechos: number; fallos: FalloDePersona[] } | null>(
    null,
  );

  async function leer(fichero: File) {
    setFallo('');
    setPrevia(null);
    setTrabajando(true);
    try {
      const lectura = leerAtributos(textoDeCsv(await fichero.arrayBuffer()), {
        email: t('rule.attr.email'),
        department: t(ROTULO.department),
        title: t(ROTULO.title),
        location: t(ROTULO.location),
      });
      if (!lectura.ok) {
        setFallo(th(FALLO[lectura.fallo], { max: MAX_IMPORTADAS }));
        return;
      }
      const personas = await personasPorCorreo(lectura.filas.map((f) => f.email));
      setPrevia({
        plan: planDeAtributos(lectura.filas, personas),
        sinCorreo: lectura.sinCorreo,
        repetidas: lectura.repetidas,
      });
    } catch (e) {
      setFallo(motivoDeStatus(statusDe(e), th));
    } finally {
      setTrabajando(false);
    }
  }

  async function aplicar(plan: PlanDeAtributos) {
    setTrabajando(true);
    const guardadas: DirectoryUser[] = [];
    const { hechos, fallidos, errores } = await enTandas(plan.cambios, async (c) => {
      const res = await fetch(`/api/admin/users/${encodeURIComponent(c.persona.id)}/profile`, {
        method: 'PATCH',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(c.despues),
      });
      if (!res.ok) throw new ErrorHttp(res.status);
      // Lo que cuenta es lo que Sytue ID dice que ha guardado, no lo que se le mandó.
      const g = (await res.json()) as Partial<Record<Atributo, string>>;
      guardadas.push({
        ...c.persona,
        department: g.department ?? '',
        jobTitle: g.title ?? '',
        location: g.location ?? '',
      });
      if (ATRIBUTOS.some((a) => (g[a] ?? '') !== c.despues[a])) throw new GuardadoDistinto();
    });
    onGuardados(guardadas);
    setResultado({
      hechos: hechos.length,
      fallos: fallidos.map((c, i) => ({
        nombre: c.persona.email,
        status: statusDe(errores[i]),
        ...(errores[i] instanceof GuardadoDistinto ? { motivo: th('herr.importar.distinto') } : {}),
      })),
    });
    setTrabajando(false);
  }

  const cambios = previa?.plan.cambios ?? [];
  return (
    <Modal
      open
      onClose={() => {
        if (!trabajando) onCerrar();
      }}
      title={th('herr.importar.titulo')}
      size="lg"
      dismissable={!previa || resultado !== null}
      footer={
        resultado ? (
          <Button variant="primary" onClick={onCerrar}>
            {t('common.close')}
          </Button>
        ) : (
          <>
            <Button variant="ghost" disabled={trabajando} onClick={onCerrar}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="primary"
              loading={trabajando && previa !== null}
              disabled={cambios.length === 0}
              onClick={() => {
                if (previa) void aplicar(previa.plan);
              }}
            >
              {th('herr.importar.aplicar', { count: cambios.length })}
            </Button>
          </>
        )
      }
    >
      <div class="flex flex-col gap-3">
        {resultado ? (
          <>
            <InlineHelp tone={resultado.fallos.length === 0 ? 'success' : 'warning'}>
              {th('herr.hechos', { count: resultado.hechos, total: cambios.length })}
            </InlineHelp>
            <FallosPorPersona fallos={resultado.fallos} locale={locale} />
          </>
        ) : (
          <>
            <p class="text-text-muted text-sm">{th('herr.importar.ayuda')}</p>
            <p class="text-text-muted font-mono text-sm">email, department, title, location</p>
            <label class="sytue-focus-ring-within border-border-strong text-text hover:bg-bg-subtle inline-flex h-9 cursor-pointer items-center self-start rounded-md border px-3 text-sm font-semibold pointer-coarse:min-h-[max(44px,2.75rem)]">
              {th('herr.importar.elegir')}
              <input
                type="file"
                accept=".csv,text/csv"
                class="sr-only"
                disabled={trabajando}
                onChange={(e) => {
                  const f = e.currentTarget.files?.[0];
                  e.currentTarget.value = '';
                  if (f) void leer(f);
                }}
              />
            </label>
            {trabajando && !previa ? (
              <p class="text-text-muted flex items-center gap-2 text-sm" role="status">
                <Spinner size={16} /> {t('common.loading')}
              </p>
            ) : null}
            {fallo ? (
              <p class="text-danger-text text-sm" role="alert">
                {fallo}
              </p>
            ) : null}
            {previa ? <VistaPrevia previa={previa} locale={locale} /> : null}
          </>
        )}
      </div>
    </Modal>
  );
}

class GuardadoDistinto extends Error {}

function VistaPrevia({ previa, locale }: { previa: Previa; locale: Locale }) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const { plan, sinCorreo, repetidas } = previa;
  return (
    <>
      <p class="text-text text-sm font-medium" role="status">
        {th('herr.importar.cambian', { count: plan.cambios.length })}
      </p>
      {plan.cambios.length > 0 ? (
        <ul class="border-border divide-border max-h-72 divide-y overflow-y-auto rounded-md border">
          {plan.cambios.map((c) => (
            <li key={c.persona.id} class="flex flex-col gap-0.5 px-3 py-2 text-sm">
              <span class="text-text font-medium break-all">{c.persona.email}</span>
              {ATRIBUTOS.filter((a) => c.antes[a] !== c.despues[a]).map((a) => (
                <span key={a} class="text-text-muted break-words">
                  {th('herr.importar.deA', {
                    field: t(ROTULO[a]),
                    before: c.antes[a] || '—',
                    after: c.despues[a],
                  })}
                </span>
              ))}
            </li>
          ))}
        </ul>
      ) : null}
      {plan.iguales > 0 ? (
        <p class="text-text-muted text-sm">
          {th('herr.importar.iguales', { count: plan.iguales })}
        </p>
      ) : null}
      {sinCorreo > 0 ? (
        <p class="text-text-muted text-sm">{th('herr.importar.filasSin', { count: sinCorreo })}</p>
      ) : null}
      {repetidas > 0 ? (
        <p class="text-text-muted text-sm">{th('herr.importar.repetidas', { count: repetidas })}</p>
      ) : null}
      {plan.desconocidos.length > 0 ? (
        <InlineHelp
          tone="warning"
          title={th('herr.desconocidos', { count: plan.desconocidos.length })}
        >
          <p class="max-h-32 overflow-y-auto break-all">{plan.desconocidos.join(', ')}</p>
        </InlineHelp>
      ) : null}
      {plan.largos.length > 0 ? (
        <InlineHelp tone="warning" title={th('herr.importar.largos')}>
          <p class="max-h-32 overflow-y-auto break-all">{plan.largos.join(', ')}</p>
        </InlineHelp>
      ) : null}
    </>
  );
}
