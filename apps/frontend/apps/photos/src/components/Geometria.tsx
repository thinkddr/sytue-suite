/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con las formas elegidas: juntarlas de las cuatro maneras, partirlas, separar sus curvas y
 * convertirlas en curvas. Las cuentas son del núcleo (`trazado.Juntar`).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button } from '@sytue/ui';
import { JUNTAS } from '../editor/catalogo-nudos.js';
import type { T } from '../i18n/index.js';
import { Grupo, Lista, Opcion } from './Campos.js';
import { nombreDe } from './ListaDeCapas.js';
import type { HerramientasVivas } from './useHerramientas.js';

export function Geometria({ t, m }: { t: T; m: HerramientasVivas }): JSX.Element | null {
  const { formas, juntar } = m;
  /** Se quedan dentro de una compuesta, y se pueden seguir cambiando. */
  const [compone, setCompone] = useState(false);
  const [lineas, setLineas] = useState(false);
  /** A la que se le quitan las demás, si no es la de más abajo. */
  const [clave, setClave] = useState<number | null>(null);
  if (formas.length === 0) return null;
  const varias = formas.length > 1;
  const suya = clave === null ? -1 : formas.findIndex((x) => x.n === clave);
  const deCurvas = formas.some((x) => x.paso.figura);
  const conVarias = formas.some((x) => !x.paso.figura && (x.paso.curvas?.length ?? 0) > 1);
  return (
    <Grupo rotulo={t('editor.geometry')} abierto={varias}>
      {varias ? (
        <>
          <div class="flex flex-wrap gap-1">
            {JUNTAS.map(({ rotulo, que, op }) => (
              <Button
                key={que}
                variant="secondary"
                size="sm"
                onClick={(e: MouseEvent) =>
                  juntar({
                    ...(compone || e.altKey ? { que: 'componer', op } : { que }),
                    ...(suya < 0 ? {} : { clave: suya + 1 }),
                  })
                }
              >
                {t(rotulo)}
              </Button>
            ))}
            <Button
              variant="secondary"
              size="sm"
              onClick={() => juntar({ que: 'dividir', lineas })}
            >
              {t('editor.geoDivide')}
            </Button>
          </div>
          <div class="flex flex-wrap gap-1">
            <Opcion puesta={compone} alPulsar={() => setCompone(!compone)}>
              {t('editor.geoCompound')}
            </Opcion>
            <Opcion puesta={lineas} alPulsar={() => setLineas(!lineas)}>
              {t('editor.geoDivideLines')}
            </Opcion>
          </div>
          <Lista
            rotulo={t('editor.geoSubtractFrom')}
            valor={String(suya < 0 ? formas[0]!.n : clave)}
            opciones={formas.map(({ n, paso }) => ({
              valor: String(n),
              rotulo: nombreDe(t, paso),
            }))}
            alCambiar={(v) => setClave(Number(v))}
          />
        </>
      ) : null}
      <div class="flex flex-wrap gap-1">
        <Button
          variant="secondary"
          size="sm"
          disabled={!deCurvas}
          onClick={() => juntar({ que: 'curvas' })}
        >
          {t('editor.toCurves')}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          disabled={!conVarias}
          onClick={() => juntar({ que: 'separar' })}
        >
          {t('editor.curvesSeparate')}
        </Button>
        {varias ? (
          <Button variant="secondary" size="sm" onClick={() => juntar({ que: 'fundir' })}>
            {t('editor.curvesMerge')}
          </Button>
        ) : null}
      </div>
    </Grupo>
  );
}
