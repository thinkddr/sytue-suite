/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { ComponentChildren, JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { Button } from '@sytue/ui';
import {
  deOficio,
  paradasDe,
  type Accion,
  type CualesParadas,
  type Mando,
  type Parada,
} from '../editor/catalogo.js';
import { medido, medir } from '../editor/trazando.js';
import type { T } from '../i18n/index.js';
import { CampoDeColor, Deslizador, escribir, Lista, Opcion } from './Campos.js';
import { Degradado } from './Degradado.js';

/** Los mandos de una lista, sobre los parámetros de una capa, un efecto o una máscara. */
export function Mandos({
  t,
  locale,
  mandos,
  de,
  prefijo = 'capa',
  siFalta = deOficio,
  neutroDe = siFalta,
  enLargo,
  puestaDe,
  alCambiar,
  alDegradado,
  alAccion,
  otros,
}: {
  t: T;
  locale: Locale;
  mandos: readonly Mando[];
  de: { params?: Record<string, number> } & Partial<Record<CualesParadas, readonly number[]>>;
  prefijo?: string;
  /** Lo que vale el que no lleva. */
  siFalta?: (p: string) => number;
  /** A dónde lo devuelve el doble clic. */
  neutroDe?: (p: string) => number;
  /** Cómo se escribe una parte del lado largo del marco. */
  enLargo?: (v: number) => string;
  /** ¿Está ya como lo dejaría esa acción? */
  puestaDe?: (a: Accion) => boolean;
  alCambiar: (params: Record<string, number>, clave: string) => void;
  alDegradado?: (
    paradas: readonly Parada[],
    colores: 2 | 3,
    clave?: string,
    cual?: CualesParadas,
  ) => void;
  alAccion?: (a: Accion) => void;
  /** Los que no son de un parámetro: el texto, la curva, la fórmula. */
  otros?: (mando: Mando) => ComponentChildren;
}): JSX.Element {
  const valorDe = (p: string) => de.params?.[p] ?? siFalta(p);
  const rotuloDe = (m: Mando & { rotulo: Parameters<T>[0] }): string =>
    `${m.de ? `${t(m.de)}: ` : ''}${t(m.rotulo)}${m.n ? ` ${m.n}` : ''}`;
  const uno = (mando: Mando): ComponentChildren => {
    switch (mando.que) {
      case 'deslizador': {
        const { p, medida, formato } = mando;
        const v = medida ? medir(de.params ?? {}, p, medida) : valorDe(p);
        const neutro = medida ? 0 : p === 'gamma' ? 1 : neutroDe(p);
        return (
          <Deslizador
            id={`${prefijo}-${p}${medida ?? ''}`}
            rotulo={rotuloDe(mando)}
            valor={v}
            limites={mando.limites}
            {...(formato === 'entero' || formato === 'grados' ? { paso: 1 } : {})}
            {...(neutro ? { neutro } : {})}
            escrito={formato === 'largo' && enLargo ? enLargo(v) : escribir(locale, v, formato)}
            alCambiar={(x) => alCambiar(medido(de.params ?? {}, p, medida, x), p)}
          />
        );
      }
      case 'lista':
        return (
          <Lista
            rotulo={rotuloDe(mando)}
            valor={String(de.params?.[mando.p] ?? Math.max(mando.desde, siFalta(mando.p)))}
            opciones={mando.opciones.map((x, i) => ({
              valor: String(i + mando.desde),
              rotulo: t(x),
            }))}
            alCambiar={(x) => alCambiar({ [mando.p]: Number(x) }, mando.p)}
          />
        );
      case 'interruptor': {
        const puesto = valorDe(mando.p) !== 0;
        return (
          <div>
            <Opcion
              puesta={puesto}
              alPulsar={() => alCambiar({ [mando.p]: puesto ? 0 : 1 }, mando.p)}
            >
              {rotuloDe(mando)}
            </Opcion>
          </div>
        );
      }
      case 'acciones':
        return (
          <div class="flex flex-wrap items-center gap-1 text-sm">
            {mando.rotulo ? <span class="mr-1">{t(mando.rotulo)}</span> : null}
            {mando.acciones.map((a) =>
              mando.elegible ? (
                <Opcion key={a.rotulo} puesta={!!puestaDe?.(a)} alPulsar={() => alAccion?.(a)}>
                  {t(a.rotulo)}
                </Opcion>
              ) : (
                <Button key={a.rotulo} variant="secondary" size="sm" onClick={() => alAccion?.(a)}>
                  {t(a.rotulo)}
                </Button>
              ),
            )}
          </div>
        );
      case 'color': {
        const [r, g, b] = mando.p;
        return (
          <CampoDeColor
            rotulo={rotuloDe(mando)}
            valor={[valorDe(r), valorDe(g), valorDe(b)]}
            alCambiar={(c) => alCambiar({ [r]: c[0], [g]: c[1], [b]: c[2] }, r)}
          />
        );
      }
      case 'degradado': {
        const { colores, cual = 'paradas' } = mando;
        const suyas = de[cual];
        return (
          <Degradado
            t={t}
            locale={locale}
            id={`${prefijo}-degradado${mando.cual ?? ''}`}
            paradas={paradasDe(suyas ? { paradas: suyas } : {}, colores)}
            sinOpacidad={colores === 3}
            alCambiar={(paradas, clave) => alDegradado?.(paradas, colores, clave, cual)}
          />
        );
      }
      default:
        return otros?.(mando);
    }
  };
  return (
    <>
      {mandos.map((mando) => (
        <div key={claveDe(mando)} class="contents">
          {uno(mando)}
        </div>
      ))}
    </>
  );
}

const claveDe = (m: Mando): string => {
  if (m.que === 'deslizador') return `${m.p}${m.medida ?? ''}`;
  return 'p' in m ? String(m.p) : `${m.que}${'cual' in m ? m.cual : ''}`;
};
