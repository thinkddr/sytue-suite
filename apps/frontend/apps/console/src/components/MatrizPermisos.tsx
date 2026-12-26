/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MatrizPermisos — por cada permiso, qué roles lo dan y quién lo recibe por ellos.
 *
 * La pantalla de roles va del rol a sus permisos; la pregunta de una revisión va al
 * revés: «¿quién puede tocar las reglas de acceso?». Las personas se piden permiso a
 * permiso, porque son una petición por rol.
 */
import { useState } from 'preact/hooks';
import { Badge, Button, SettingsSection, enTandas } from '@sytue/ui';
import { formatList, type Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTGestion } from '../i18n/gestion/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { PERMISSION_CATALOG } from '../lib/roles.js';
import type { CustomRole, CustomRoleMember } from '../lib/types.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga } from './EstadoDeCarga.js';

interface Persona {
  nombre: string;
  roles: string[];
}

/** Quién tiene alguno de esos roles, con cuáles: dos roles no son dos personas. */
async function personasDe(roles: readonly CustomRole[]): Promise<Persona[]> {
  const porId = new Map<string, Persona>();
  const { errores } = await enTandas(roles, async (r) => {
    const d = await pedirJson<{ members?: CustomRoleMember[] }>(
      `/api/admin/roles/${encodeURIComponent(r.id)}`,
    );
    for (const m of d.members ?? []) {
      const p = porId.get(m.userId) ?? { nombre: m.email || m.name || m.userId, roles: [] };
      p.roles.push(r.name);
      porId.set(m.userId, p);
    }
  });
  // Media lista se leería como «no lo tiene nadie más».
  if (errores.length > 0) throw errores[0];
  return [...porId.values()].sort((a, b) => a.nombre.localeCompare(b.nombre));
}

export default function MatrizPermisos({
  roles,
  locale,
}: {
  roles: readonly CustomRole[];
  locale: Locale;
}) {
  const th = useTHerramientas(locale);
  return (
    <SettingsSection title={th('herr.permisos.titulo')} description={th('herr.permisos.ayuda')}>
      <ul class="border-border divide-border divide-y rounded-md border">
        {PERMISSION_CATALOG.map((p) => (
          <Permiso
            key={p.key}
            permiso={p}
            roles={roles.filter((r) => r.permissions.includes(p.key))}
            locale={locale}
          />
        ))}
      </ul>
    </SettingsSection>
  );
}

function Permiso({
  permiso,
  roles,
  locale,
}: {
  permiso: (typeof PERMISSION_CATALOG)[number];
  roles: readonly CustomRole[];
  locale: Locale;
}) {
  const t = useT(locale);
  const tg = useTGestion(locale);
  const th = useTHerramientas(locale);
  // Los roles con los que se pidió: si cambian, lo cargado ya no vale.
  const [de, setDe] = useState('');
  const firma = roles.map((r) => `${r.id}/${r.memberCount}`).join();
  const [carga, cargar] = useCarga(() => personasDe(roles));
  const vigente = de === firma ? carga : ({ estado: 'cerrado' } as const);
  const ver = () => {
    setDe(firma);
    void cargar();
  };
  return (
    <li class="flex flex-col gap-2 px-3 py-2.5">
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-text min-w-0 flex-1 basis-48 text-sm font-medium">
          {t(permiso.label)}
        </span>
        {roles.length === 0 ? (
          <span class="text-text-muted text-sm">{th('herr.permisos.ningunRol')}</span>
        ) : (
          <>
            {roles.map((r) => (
              <Badge key={r.id} tone="accent">
                {r.name}
              </Badge>
            ))}
            {vigente.estado === 'cerrado' ? (
              <Button
                size="sm"
                variant="secondary"
                aria-label={`${tg('gestion.acceso.ver')}: ${t(permiso.label)}`}
                onClick={ver}
              >
                {tg('gestion.acceso.ver')}
              </Button>
            ) : null}
          </>
        )}
      </div>
      <EstadoDeCarga carga={vigente} locale={locale} onReintentar={ver} />
      {vigente.estado === 'ok' ? (
        vigente.datos.length === 0 ? (
          <p class="text-text-muted text-sm">{th('herr.permisos.nadie')}</p>
        ) : (
          <ul class="max-h-60 overflow-y-auto text-sm">
            {vigente.datos.map((p) => (
              <li key={p.nombre} class="flex flex-wrap gap-x-3 py-0.5">
                <span class="text-text break-all">{p.nombre}</span>
                <span class="text-text-muted">{formatList(locale, p.roles)}</span>
              </li>
            ))}
          </ul>
        )
      ) : null}
    </li>
  );
}
