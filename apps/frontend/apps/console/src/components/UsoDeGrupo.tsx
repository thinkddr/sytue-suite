/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UsoDeGrupo — qué reglas de acceso nombran un grupo, y qué les pasa si se borra.
 *
 * Borrar un grupo no toca las reglas: se quedan apuntando a algo que no existe. Una que
 * exigía segundo factor «a Finanzas» deja de exigírselo a nadie, y no lo decía nada.
 */
import { useEffect } from 'preact/hooks';
import { Badge } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas, type ClaveHerramientas } from '../i18n/herramientas/index.js';
import type { AccessPolicy } from '../lib/types.js';
import { usosDeGrupo, type UsoDeGrupo as Uso } from '../lib/miembros.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga } from './EstadoDeCarga.js';

const AL_BORRAR: Record<Uso['alBorrar'], ClaveHerramientas> = {
  sin_nadie: 'herr.uso.sinNadie',
  menos_gente: 'herr.uso.menosGente',
  sin_eximir: 'herr.uso.sinEximir',
};

export default function UsoDeGrupo({
  grupo,
  borrando,
  locale,
}: {
  grupo: string;
  /** Se está confirmando el borrado: se dice qué le pasa a cada regla. */
  borrando: boolean;
  locale: Locale;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [carga, cargar] = useCarga(() =>
    pedirJson<{ items?: AccessPolicy[] }>('/api/admin/access-policies'),
  );
  useEffect(() => {
    void cargar();
    // Una vez por ficha: quien la abre la monta con la clave del grupo.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const usos = carga.estado === 'ok' ? usosDeGrupo(carga.datos.items ?? [], grupo) : [];
  return (
    <section aria-labelledby="uso-grupo" class="flex flex-col gap-2">
      <h3 id="uso-grupo" class="text-text text-sm font-semibold">
        {th('herr.uso.titulo')}
      </h3>
      {/* Sin permiso para ver las reglas se dice, y no se bloquea el borrado. */}
      {carga.estado === 'error' && carga.status === 403 ? (
        <p class="text-text-muted text-sm">{th('herr.uso.sinPermiso')}</p>
      ) : (
        <EstadoDeCarga carga={carga} locale={locale} onReintentar={() => void cargar()} />
      )}
      {carga.estado === 'ok' ? (
        usos.length === 0 ? (
          <p class="text-text-muted text-sm">{th('herr.uso.ninguna')}</p>
        ) : (
          <ul class="border-border divide-border divide-y rounded-md border">
            {usos.map(({ regla, alBorrar }) => (
              <li key={regla.id} class="flex flex-col gap-1 px-3 py-2">
                <span class="flex flex-wrap items-center gap-2">
                  <span class="text-text min-w-0 flex-1 text-sm font-medium">{regla.name}</span>
                  <Badge tone="neutral">
                    {th(alBorrar === 'sin_eximir' ? 'herr.uso.exime' : 'herr.uso.incluye')}
                  </Badge>
                  <Badge tone={regla.enabled ? 'success' : 'neutral'}>
                    {t(regla.enabled ? 'access.on' : 'access.off')}
                  </Badge>
                </span>
                {borrando ? (
                  <span class="text-warning-text text-sm">{th(AL_BORRAR[alBorrar])}</span>
                ) : null}
              </li>
            ))}
          </ul>
        )
      ) : null}
    </section>
  );
}
