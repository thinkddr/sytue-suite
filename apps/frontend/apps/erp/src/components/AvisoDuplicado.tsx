/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ya tienes un contacto con ese NIF»: se mira al escribirlo en un alta, no al guardar. Es
 * un aviso y no un candado —dos sedes comparten NIF y una familia, correo—, con el enlace
 * al que ya existe. Fyne: `duplicados.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { api, consulta } from '../lib/api.js';
import { formasDe } from '../lib/cuentas.js';
import { nombreDe } from './formato.js';
import type { Pagina, Registro } from './tipos.js';

export function AvisoDuplicado({
  nif,
  correo,
  pais,
  t,
  accion,
  onElegir,
}: {
  nif: string;
  correo: string;
  /** El de la organización: un NIF puede estar guardado con su prefijo o sin él. */
  pais: string;
  t: T;
  /** «Abrir» en la ficha; en un alta rápida, «Usar» el que ya hay. */
  accion: 'action.open' | 'dup.use';
  onElegir: (r: Registro) => void;
}): JSX.Element {
  const [hallados, setHallados] = useState<{ por: 'nif' | 'correo'; r: Registro }[]>([]);
  useEffect(() => {
    let vivo = true;
    const preguntas = (['nif', 'correo'] as const).flatMap((por) =>
      formasDe(por, por === 'nif' ? nif : correo, pais).map((valor) => ({ por, valor })),
    );
    if (preguntas.length === 0) {
      setHallados([]);
      return;
    }
    // Se espera a que se deje de escribir: cada letra de un correo es otra dirección.
    const reloj = setTimeout(() => {
      Promise.all(
        preguntas.map(async ({ por, valor }) => {
          const p = await api<Pagina>(`contacto${consulta({ campo: por, valor, limite: 3 })}`);
          return (p.registros ?? []).map((r) => ({ por, r }));
        }),
      )
        .then((rs) => {
          if (!vivo) return;
          const vistos = new Set<string>();
          setHallados(rs.flat().filter(({ r }) => !vistos.has(r.id) && vistos.add(r.id)));
        })
        // Sin poder preguntar no hay aviso: el alta no depende de esto.
        .catch(() => vivo && setHallados([]));
    }, 400);
    return () => {
      vivo = false;
      clearTimeout(reloj);
    };
  }, [nif, correo, pais]);

  return (
    <div role="status" class="space-y-2" data-duplicados={hallados.length}>
      {hallados.slice(0, 3).map(({ por, r }) => (
        <InlineHelp
          key={r.id}
          tone="warning"
          action={
            <Button type="button" size="xs" variant="secondary" onClick={() => onElegir(r)}>
              {t(accion)}
            </Button>
          }
        >
          {t(por === 'nif' ? 'dup.nif' : 'dup.email', { name: nombreDe(r) })}
        </InlineHelp>
      ))}
    </div>
  );
}
