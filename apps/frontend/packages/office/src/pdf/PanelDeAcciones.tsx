/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Acciones y guiones»: lo que el documento haría solo o al pulsarlo en otro lector,
 * con su código y su dirección a la vista, y quitarlo. Nada de esto se ejecuta ni se abre: son
 * textos, sin un solo enlace.
 */
import { Badge, Button, Checkbox, confirmarEnEditor, cx, Icon, Spinner } from '@sytue/ui';
import { useCallback, useLayoutEffect, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { dondeYCuando, enGrupos, HACE, queEs, type GrupoDeAcciones } from './accionesDelDocumento';
import { ErrorPDF, type AccionDelDocumento, type Contenido } from './api';
import type { FuentePdf } from './fuente';
import { useDejarDeSenalar, useLeidoDelDocumento, type VerSitio } from './leidoDelDocumento';
import type { Aplicar } from './Paneles';
import { useNombreDePagina } from './rotulos';

/** Un formulario con cálculos lleva cientos: un grupo así va plegado, y se enseña por partes. */
const DE_UN_VISTAZO = 20;
const DE_UNA_VEZ = 100;

const PULSABLE =
  'sytue-focus-ring text-text min-h-[24px] rounded text-left underline pointer-coarse:min-h-[max(44px,2.75rem)]';

export function PanelDeAcciones(p: {
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido;
  onVer: VerSitio;
  onAplicar: Aplicar;
  trabajando: boolean;
  t: DocsT;
}) {
  const { t, fuente, clave } = p;
  const leer = useCallback(() => fuente.acciones(clave || undefined), [fuente, clave]);
  const { leido, leyendo, fallo, otraVez } = useLeidoDelDocumento(leer, p.contenido, t);
  useDejarDeSenalar(p.onVer, leido);
  const [elegidas, setElegidas] = useState<ReadonlySet<string>>(new Set());
  const [vista, setVista] = useState('');
  // Las de otra lista ya no son estas.
  useLayoutEffect(() => {
    setElegidas(new Set());
    setVista('');
  }, [leido]);

  const acciones = leido?.acciones ?? [];
  const suyas = acciones.filter((a) => elegidas.has(a.id));
  const deJS = acciones.filter((a) => a.tipo === 'JavaScript');
  const elegir = (cuales: readonly AccionDelDocumento[], si: boolean) =>
    setElegidas((antes) => {
      const v = new Set(antes);
      for (const { id } of cuales)
        if (si) v.add(id);
        else v.delete(id);
      return v;
    });
  const quitar = async (cuales: readonly AccionDelDocumento[], datos: object) => {
    if (
      cuales.some((a) => a.entendida) &&
      !(await confirmarEnEditor({
        mensaje: t('pdf.actions.doc.understood.confirm'),
        confirmLabel: t('action.removeItem'),
        tone: 'danger',
      }))
    )
      return;
    await p.onAplicar({ op: 'quitar-acciones', datos }, t('pdf.saved.annotated'), (e) => {
      if (e instanceof ErrorPDF && e.codigo === 'pdf_actions_changed') otraVez();
    });
  };
  const apagado = p.trabajando || leyendo;
  return (
    <div class="flex flex-col gap-3">
      <p class="text-text-muted text-xs">{t('pdf.actions.doc.help')}</p>
      <div role="status" class="text-text flex flex-col gap-1 text-xs font-medium">
        {leyendo && (
          <span class="flex items-center gap-2">
            <Spinner size={14} />
            {t('pdf.working')}
          </span>
        )}
        {!leyendo &&
          leido &&
          (leido.total > 0 ? (
            <span>
              {t('pdf.actions.doc.summary', {
                n: leido.total,
                auto: acciones.filter((a) => a.sola).length,
              })}
            </span>
          ) : (
            <>
              <span>{t('pdf.actions.doc.empty')}</span>
              {leido.saltos > 0 && (
                <span class="text-text-muted font-normal">
                  {t('pdf.actions.doc.jumps', { n: leido.saltos })}
                </span>
              )}
            </>
          ))}
      </div>
      {fallo !== '' && (
        <div role="alert" class="text-danger-text flex flex-col items-start gap-2 text-xs">
          {fallo}
          <Button size="xs" variant="secondary" onClick={otraVez}>
            {t('pdf.retry')}
          </Button>
        </div>
      )}
      {acciones.length > 0 && (
        <div class="flex flex-col gap-3" aria-busy={leyendo}>
          {enGrupos(acciones).map((g) => (
            <Grupo
              key={g.clave}
              g={g}
              elegidas={elegidas}
              onElegir={elegir}
              vista={vista}
              onVer={(a) => {
                setVista(a.id);
                p.onVer(a);
              }}
              t={t}
            />
          ))}
          {leido!.total > acciones.length && (
            <p class="text-text-muted text-xs">
              {t('pdf.actions.doc.limit', { n: acciones.length, total: leido!.total })}
            </p>
          )}
        </div>
      )}
      {acciones.length > 0 && (
        <div class="border-border sticky -bottom-2 -mx-2 -mb-2 flex flex-col gap-2 border-t bg-[var(--sytue-menu-surface)] p-2">
          <Button
            size="sm"
            class="w-full aria-disabled:opacity-50"
            disabled={suyas.length === 0}
            aria-disabled={apagado || undefined}
            onClick={() => {
              if (!apagado) void quitar(suyas, { ids: suyas.map((a) => a.id) });
            }}
          >
            {t('pdf.actions.doc.remove', { n: suyas.length })}
          </Button>
          {deJS.length > 0 && (
            <Button
              size="sm"
              variant="secondary"
              class="w-full aria-disabled:opacity-50"
              aria-disabled={apagado || undefined}
              onClick={() => {
                if (!apagado) void quitar(deJS, { tipos: ['JavaScript'] });
              }}
            >
              {t('pdf.actions.doc.removeJs')}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}

interface DelGrupo {
  elegidas: ReadonlySet<string>;
  onElegir: (cuales: readonly AccionDelDocumento[], si: boolean) => void;
  /** La que se está enseñando en su página. */
  vista: string;
  onVer: (a: AccionDelDocumento) => void;
  t: DocsT;
}

function Grupo({ g, ...p }: DelGrupo & { g: GrupoDeAcciones }) {
  const { t } = p;
  const { length } = g.acciones;
  const [abierto, setAbierto] = useState(length <= DE_UN_VISTAZO);
  const [seVen, setSeVen] = useState(DE_UNA_VEZ);
  const titulo = t(g.clave);
  return (
    <details open={abierto} onToggle={(e) => setAbierto(e.currentTarget.open)}>
      <summary class="sytue-focus-ring-inner text-text flex min-h-7 cursor-pointer list-none items-center gap-2 rounded text-xs font-semibold pointer-coarse:min-h-[max(44px,2.75rem)]">
        <span class="min-w-0 flex-1 break-words">{titulo}</span>
        <span class="text-text-muted font-normal tabular-nums">{length}</span>
        <Icon
          name="chevronDown"
          size={14}
          class={cx('text-text-muted shrink-0', abierto && 'rotate-180')}
        />
      </summary>
      {abierto && (
        <>
          <Checkbox
            class="text-xs"
            label={t('pdf.actions.doc.pick')}
            aria-label={`${t('pdf.actions.doc.pick')}: ${titulo}`}
            checked={g.acciones.every((a) => p.elegidas.has(a.id))}
            onChange={(e) => p.onElegir(g.acciones, e.currentTarget.checked)}
          />
          <ul class="divide-border flex flex-col divide-y">
            {g.acciones.slice(0, seVen).map((a) => (
              <Accion key={a.id} a={a} {...p} />
            ))}
          </ul>
          {length > seVen && (
            <button
              type="button"
              class={cx(PULSABLE, 'text-xs')}
              onClick={() => setSeVen(seVen + DE_UNA_VEZ)}
            >
              {t('pdf.actions.doc.more', { n: Math.min(DE_UNA_VEZ, length - seVen) })}
            </button>
          )}
        </>
      )}
    </details>
  );
}

function Accion({ a, elegidas, onElegir, vista, onVer, t }: DelGrupo & { a: AccionDelDocumento }) {
  const nombre = useNombreDePagina();
  const que = queEs(a, t);
  const donde = dondeYCuando(a, t, nombre);
  const cual = `${que} · ${donde}`;
  return (
    <li class="flex flex-col gap-1 py-1.5 text-xs">
      <Checkbox
        class="text-xs"
        label={que}
        aria-label={cual}
        checked={elegidas.has(a.id)}
        onChange={(e) => onElegir([a], e.currentTarget.checked)}
      />
      <div class="flex flex-col items-start gap-1 pl-6">
        <p class="text-text-muted [overflow-wrap:anywhere]">{donde}</p>
        {a.adonde && (
          <p
            dir="ltr"
            class="text-text font-mono [overflow-wrap:anywhere] [font-variant-ligatures:none]"
          >
            {a.adonde}
          </p>
        )}
        {(a.hace ?? []).length > 0 && (
          <p class="flex max-w-full flex-wrap gap-1">
            {a.hace!.map((h) => {
              const [clave, ojo] = HACE[h] ?? [];
              return (
                clave && (
                  <Badge key={h} tone={ojo ? 'warning' : 'neutral'}>
                    {t(clave)}
                  </Badge>
                )
              );
            })}
          </p>
        )}
        {a.entendida && <p class="text-text-muted">{t('pdf.actions.doc.understood')}</p>}
        {a.codigo && <Codigo codigo={a.codigo} recortado={a.recortado === true} de={cual} t={t} />}
        {a.pagina >= 0 && a.rect && (
          <button
            type="button"
            aria-pressed={vista === a.id}
            aria-label={`${t('pdf.view.reflow.onPage')}: ${cual}`}
            class={PULSABLE}
            onClick={() => onVer(a)}
          >
            {t('pdf.view.reflow.onPage')}
          </button>
        )}
      </div>
    </li>
  );
}

function Codigo(p: { codigo: string; recortado: boolean; de: string; t: DocsT }) {
  const { t, codigo } = p;
  const [dice, setDice] = useState('');
  const rotulo = `${t('scripts.code')}: ${p.de}`;
  return (
    <details class="w-full">
      <summary
        aria-label={rotulo}
        class="sytue-focus-ring text-text min-h-[24px] cursor-pointer rounded pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        {t('scripts.code')}
      </summary>
      <pre
        // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- se recorre con las flechas
        tabIndex={0}
        aria-label={rotulo}
        dir="ltr"
        class="border-border bg-bg-subtle text-text sytue-focus-ring max-h-60 overflow-auto rounded-md border p-2 font-mono text-xs [overflow-wrap:anywhere] whitespace-pre-wrap [font-variant-ligatures:none]"
      >
        {codigo}
      </pre>
      {p.recortado && <p class="text-text-muted">{t('pdf.actions.doc.cut')}</p>}
      <div class="flex items-center gap-2 pt-1">
        <Button
          size="xs"
          variant="secondary"
          onClick={() =>
            void navigator.clipboard.writeText(codigo).then(
              () => setDice(t('share.copied')),
              () => setDice(t('sheet.msg.clipboardDenied')),
            )
          }
        >
          {t('pdf.ai.copy')}
        </Button>
        <span role="status" class="text-text-muted">
          {dice}
        </span>
      </div>
    </details>
  );
}
