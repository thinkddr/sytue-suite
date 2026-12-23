/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que apunta a este registro: los pedidos y las facturas de un cliente, los movimientos
 * de un producto. No hay una lista escrita a mano de qué enseñar: sale del catálogo, de los
 * campos de relación que apuntan a su modelo. Es una consulta por cada uno, así que se
 * piden al desplegarlo y no con cada ficha que se abre. Fyne: `relacionados.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, EmptyState, InlineHelp, Skeleton } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { api, consulta, ErrorApi, mensajeDeError } from '../lib/api.js';
import type { FiltroCampo } from '../lib/vistas.js';
import { nombreDe, tonoDeEstado } from './formato.js';
import type { Campo, Modelo, Pagina, Registro } from './tipos.js';

/** Cuántos de cada clase; para el resto está su lista. */
const POR_CLASE = 5;

interface Grupo {
  modelo: Modelo;
  campo: Campo;
  registros: Registro[];
  hayMas: boolean;
}

/** Los campos del catálogo que apuntan a `clave`, con su modelo. */
export function queApuntanA(
  clave: string,
  modelos: readonly Modelo[],
): { modelo: Modelo; campo: Campo }[] {
  return modelos.flatMap((modelo) =>
    modelo.campos
      .filter((c) => c.tipo === 'relacion' && c.modelo === clave)
      .map((campo) => ({ modelo, campo })),
  );
}

export function Relacionados({
  registro,
  modelos,
  t,
  onAbrir,
  onVerTodos,
}: {
  registro: Registro;
  /** Los que esta persona puede abrir: por los demás el servicio daría 403. */
  modelos: readonly Modelo[];
  t: T;
  onAbrir: (modelo: string, id: string) => void;
  onVerTodos: (modelo: Modelo, filtro: FiltroCampo) => void;
}): JSX.Element | null {
  const pares = queApuntanA(registro.modelo, modelos);
  const [abierto, setAbierto] = useState(false);
  const [grupos, setGrupos] = useState<Grupo[] | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!abierto) return;
    let vivo = true;
    setError('');
    Promise.all(
      queApuntanA(registro.modelo, modelos).map(
        async ({ modelo, campo }): Promise<Grupo | null> => {
          try {
            const p = await api<Pagina>(
              `${modelo.clave}${consulta({ campo: campo.clave, valor: registro.id, limite: POR_CLASE })}`,
            );
            return { modelo, campo, registros: p.registros ?? [], hayMas: Boolean(p.siguiente) };
          } catch (e) {
            // Un módulo apagado o sin permiso no es un fallo: no hay nada suyo que enseñar.
            if (e instanceof ErrorApi && (e.estado === 403 || e.estado === 404)) return null;
            throw e;
          }
        },
      ),
    )
      .then(
        (gs) =>
          vivo && setGrupos(gs.filter((g): g is Grupo => g !== null && g.registros.length > 0)),
      )
      .catch((e: unknown) => {
        if (vivo) setError(mensajeDeError(e, t));
      });
    return () => {
      vivo = false;
    };
  }, [abierto, registro.id, registro.modelo, modelos, t]);

  if (pares.length === 0) return null;
  // Con dos campos hacia el mismo sitio (origen y destino), el modelo solo no lo dice.
  const veces = (m: Modelo): number => pares.filter((p) => p.modelo.clave === m.clave).length;
  return (
    <details
      class="border-border mt-6 border-t pt-4"
      onToggle={(e) => setAbierto(e.currentTarget.open)}
      data-relacionados
    >
      <summary class="sytue-focus-ring text-text cursor-pointer text-sm font-semibold pointer-coarse:min-h-[max(44px,2.75rem)]">
        {t('related.title')}
      </summary>
      <div class="mt-3 space-y-4">
        {error ? (
          <InlineHelp tone="danger">{error}</InlineHelp>
        ) : !grupos ? (
          <Skeleton width="100%" height="4rem" />
        ) : grupos.length === 0 ? (
          <EmptyState compact title={t('related.empty')} />
        ) : (
          grupos.map(({ modelo, campo, registros, hayMas }) => (
            <section key={`${modelo.clave}:${campo.clave}`} data-relacion={modelo.clave}>
              <h4 class="text-text-muted mb-1 text-xs font-semibold">
                {modelo.etiqueta}
                {veces(modelo) > 1 ? ` · ${campo.etiqueta}` : ''}
              </h4>
              <ul class="divide-border divide-y text-sm">
                {registros.map((r) => (
                  <li key={r.id}>
                    <button
                      type="button"
                      class="sytue-focus-ring hover:bg-bg-subtle flex w-full flex-wrap items-center gap-2 px-1 py-1.5 text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
                      onClick={() => onAbrir(modelo.clave, r.id)}
                    >
                      <span class="text-text mr-auto min-w-0 break-words">{nombreDe(r)}</span>
                      {r.ref && r.ref !== nombreDe(r) ? (
                        <span class="text-text-muted font-mono text-xs">{r.ref}</span>
                      ) : null}
                      {r.estado ? (
                        <Badge tone={tonoDeEstado(r.estado)}>
                          {modelo.estados?.find((e) => e.valor === r.estado)?.etiqueta ?? r.estado}
                        </Badge>
                      ) : null}
                    </button>
                  </li>
                ))}
              </ul>
              {hayMas ? (
                <Button
                  type="button"
                  size="xs"
                  variant="ghost"
                  onClick={() =>
                    onVerTodos(modelo, {
                      campo: campo.clave,
                      valor: registro.id,
                      texto: nombreDe(registro),
                    })
                  }
                >
                  {t('related.all', { name: modelo.etiqueta })}
                </Button>
              ) : null}
            </section>
          ))
        )}
      </div>
    </details>
  );
}
