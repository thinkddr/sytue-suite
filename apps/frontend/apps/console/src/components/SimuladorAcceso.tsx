/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * SimuladorAcceso — «¿qué pasaría si esta persona entrara así?».
 *
 * Con tres reglas ya cuesta decir de cabeza cuál decide, y averiguarlo era probarlo en
 * producción con alguien delante. No toca nada: evalúa aquí las mismas reglas de la
 * lista, con el porte de `EvaluateAccess` que comparte casos con el servicio.
 */
import { useState } from 'preact/hooks';
import { Badge, Button, Checkbox, FieldGroup, InlineHelp, Input, SettingsSection } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas, type ClaveHerramientas } from '../i18n/herramientas/index.js';
import type { AccesoEfectivo } from '../lib/gestion.js';
import { evaluarAcceso, leerIp, type MotivoNoAplica } from '../lib/simulador-acceso.js';
import type { AccessPolicy, AdminGroup, DirectoryUser } from '../lib/types.js';
import { useUserSearch } from '../lib/useUserSearch.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga } from './EstadoDeCarga.js';

const MOTIVO: Record<MotivoNoAplica, ClaveHerramientas> = {
  desactivada: 'herr.simular.no.desactivada',
  exenta: 'herr.simular.no.exenta',
  persona: 'herr.simular.no.persona',
  red: 'herr.simular.no.red',
  app: 'herr.simular.no.app',
  dispositivo: 'herr.simular.no.dispositivo',
  horario: 'herr.simular.no.horario',
};

const NADIE = new Set<string>();

export default function SimuladorAcceso({
  reglas,
  grupos,
  locale,
}: {
  reglas: readonly AccessPolicy[];
  grupos: readonly AdminGroup[];
  locale: Locale;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [abierto, setAbierto] = useState(false);
  const [persona, setPersona] = useState<DirectoryUser | null>(null);
  const [ip, setIp] = useState('');
  const [app, setApp] = useState('');
  const [deConfianza, setDeConfianza] = useState(false);
  const [cuando, setCuando] = useState('');
  const [conApagadas, setConApagadas] = useState(false);
  const { query, setQuery, candidates, buscando } = useUserSearch([], NADIE);
  // Las reglas miran los grupos de la persona, que el directorio no trae.
  const [carga, cargar] = useCarga((id: string) =>
    pedirJson<AccesoEfectivo>(`/api/admin/users/${encodeURIComponent(id)}/effective-access`),
  );

  if (!abierto) {
    return (
      <SettingsSection title={th('herr.simular.titulo')} description={th('herr.simular.ayuda')}>
        <Button
          size="sm"
          variant="secondary"
          class="self-start"
          onClick={() => {
            setCuando(new Date().toISOString().slice(0, 16));
            setAbierto(true);
          }}
        >
          {th('herr.simular.abrir')}
        </Button>
      </SettingsSection>
    );
  }

  const momento = new Date(`${cuando}Z`);
  const miranRed = reglas.some((r) => r.ipRanges.length > 0);
  const ipMala = ip.trim() !== '' && leerIp(ip.trim()) === null;
  const falta =
    !persona || Number.isNaN(momento.getTime()) || ipMala || (miranRed && ip.trim() === '');

  // El servicio da los grupos por nombre y las reglas los guardan por identificador.
  const nombres = carga.estado === 'ok' ? carga.datos.groups : [];
  const susGrupos = grupos.filter((g) => nombres.includes(g.name));
  const sinIdentificar = nombres.some((n) => !grupos.some((g) => g.name === n));

  const resultado =
    falta || carga.estado !== 'ok'
      ? null
      : evaluarAcceso(conApagadas ? reglas.map((r) => ({ ...r, enabled: true })) : reglas, {
          userId: persona.id,
          groupIds: susGrupos.map((g) => g.id),
          ip: ip.trim(),
          clientId: app.trim(),
          trustedDevice: deConfianza,
          now: momento,
        });
  // Quien no tiene segundo factor no lo configura en ese momento: se queda fuera.
  const fuera =
    resultado?.accion === 'block' ||
    (resultado?.accion === 'require_mfa' && persona?.mfaEnabled === false);

  return (
    <SettingsSection title={th('herr.simular.titulo')} description={th('herr.simular.ayuda')}>
      <div class="grid gap-3 md:grid-cols-2">
        <div class="flex flex-col gap-2">
          <FieldGroup label={th('herr.simular.persona')} htmlFor="simular-persona">
            <Input
              id="simular-persona"
              type="search"
              value={query}
              placeholder={persona ? persona.email : t('roles.assignPlaceholder')}
              onInput={(e) => setQuery(e.currentTarget.value)}
            />
          </FieldGroup>
          {query.trim() ? (
            candidates.length > 0 ? (
              <ul class="border-border divide-border max-h-48 divide-y overflow-y-auto rounded-md border">
                {candidates.map((u) => (
                  <li key={u.id}>
                    <button
                      type="button"
                      class="hover:bg-bg-subtle sytue-focus-ring w-full px-3 py-2 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
                      onClick={() => {
                        setPersona(u);
                        setQuery('');
                        void cargar(u.id);
                      }}
                    >
                      <span class="text-text block font-medium break-words">
                        {u.fullName || u.email}
                      </span>
                      <span class="text-text-muted block break-all">{u.email}</span>
                    </button>
                  </li>
                ))}
              </ul>
            ) : (
              <p class="text-text-muted text-sm" role="status">
                {t(buscando ? 'common.loading' : 'users.empty.noMatch')}
              </p>
            )
          ) : persona ? (
            <p class="text-text text-sm font-medium break-words">
              {persona.fullName ? `${persona.fullName} · ${persona.email}` : persona.email}
            </p>
          ) : null}
          {persona ? (
            <EstadoDeCarga
              carga={carga}
              locale={locale}
              onReintentar={() => void cargar(persona.id)}
            />
          ) : null}
        </div>
        <FieldGroup
          label={th('herr.simular.ip')}
          htmlFor="simular-ip"
          {...(ipMala
            ? { error: th('herr.simular.ipMala') }
            : miranRed
              ? { help: th('herr.simular.ipHaceFalta') }
              : {})}
        >
          <Input
            id="simular-ip"
            value={ip}
            invalid={ipMala}
            placeholder="203.0.113.7"
            class="font-mono"
            spellcheck={false}
            onInput={(e) => setIp(e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup
          label={th('herr.simular.app')}
          htmlFor="simular-app"
          help={th('herr.simular.appAyuda')}
        >
          <Input
            id="simular-app"
            value={app}
            list="simular-apps"
            class="font-mono"
            spellcheck={false}
            onInput={(e) => setApp(e.currentTarget.value)}
          />
          {/* Las únicas que cambian algo son las que nombra alguna regla. */}
          <datalist id="simular-apps">
            {[...new Set(reglas.flatMap((r) => r.clientIds))].map((c) => (
              <option key={c} value={c} />
            ))}
          </datalist>
        </FieldGroup>
        <FieldGroup
          label={th('herr.simular.cuando')}
          htmlFor="simular-cuando"
          help={th('herr.simular.utc')}
        >
          <Input
            id="simular-cuando"
            type="datetime-local"
            value={cuando}
            onInput={(e) => setCuando(e.currentTarget.value)}
          />
        </FieldGroup>
      </div>
      <div class="flex flex-wrap gap-x-6 gap-y-2">
        <Checkbox
          label={th('herr.simular.confianza')}
          checked={deConfianza}
          onChange={(e) => setDeConfianza(e.currentTarget.checked)}
        />
        <Checkbox
          label={th('herr.simular.conApagadas')}
          checked={conApagadas}
          onChange={(e) => setConApagadas(e.currentTarget.checked)}
        />
      </div>
      {resultado ? (
        <>
          <InlineHelp
            tone={fuera ? 'danger' : resultado.accion === 'require_mfa' ? 'warning' : 'success'}
            title={th(
              resultado.accion === 'block'
                ? 'herr.simular.bloqueada'
                : resultado.accion === 'allow'
                  ? 'herr.simular.entra'
                  : fuera
                    ? 'herr.simular.sinSegundo'
                    : 'herr.simular.pideSegundo',
            )}
          >
            {resultado.decide
              ? th('herr.simular.decide', { name: resultado.decide.name })
              : th('herr.simular.ninguna')}
          </InlineHelp>
          {sinIdentificar ? (
            <InlineHelp tone="warning">{th('herr.simular.sinGrupos')}</InlineHelp>
          ) : null}
          {resultado.pasos.length > 0 ? (
            <ol class="border-border divide-border divide-y rounded-md border">
              {resultado.pasos.map(({ regla, motivo }) => (
                <li key={regla.id} class="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
                  <span class="text-text min-w-0 flex-1 basis-40 text-sm font-medium break-words">
                    {regla.name}
                  </span>
                  {motivo ? (
                    <span class="text-text-muted text-sm">{th(MOTIVO[motivo])}</span>
                  ) : (
                    <Badge tone={regla.id === resultado.decide?.id ? 'accent' : 'neutral'}>
                      {th('herr.simular.seCumple')}
                    </Badge>
                  )}
                </li>
              ))}
            </ol>
          ) : null}
        </>
      ) : null}
      <p class="text-text-muted text-sm">{th('herr.simular.limite')}</p>
    </SettingsSection>
  );
}
