/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de la pluma y los de los nodos: cómo se dibuja, qué se le hace a lo elegido y a qué se pega.
 */
import type { ComponentChildren, JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { Button, SegmentedControl } from '@sytue/ui';
import {
  ACCIONES_DE_NUDOS,
  CLASES_DE_NUDO,
  IMANES_DE_NUDOS,
  MODOS_DE_PLUMA,
  SITIOS_DE_ALINEAR,
} from '../editor/catalogo-nudos.js';
import { nudoDe } from '../editor/nudos.js';
import type { T } from '../i18n/index.js';
import { Grupo, Opcion } from './Campos.js';
import { MandosDeFigura } from './MandosDeFigura.js';
import type { HerramientasVivas } from './useHerramientas.js';

interface Comunes {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
  /** El núcleo no llega. */
  alFallar: () => void;
}

const Botones = ({ children }: { children: ComponentChildren }): JSX.Element => (
  <div class="flex flex-wrap gap-1">{children}</div>
);

export function MandosDePluma({ t, locale, m, alFallar }: Comunes): JSX.Element {
  const { pluma: p, nudos, deForma } = m;
  return (
    <>
      <SegmentedControl
        aria-label={t('editor.mode')}
        size="sm"
        rejilla={2}
        valor={p.modo}
        opciones={MODOS_DE_PLUMA.map((x) => ({ valor: x.id, rotulo: t(x.rotulo) }))}
        onChange={p.setModo}
      />
      {p.enMarcha ? (
        // Lo mismo que Intro, que en un móvil no está.
        <Button variant="secondary" size="sm" class="self-start" onClick={p.terminar}>
          {t('editor.flatDone')}
        </Button>
      ) : null}
      <Botones>
        <Opcion puesta={p.goma} alPulsar={() => p.setGoma(!p.goma)}>
          {t('editor.penPreview')}
        </Opcion>
        <Opcion puesta={p.aLaElegida} alPulsar={() => p.setALaElegida(!p.aLaElegida)}>
          {t('editor.penSameLayer')}
        </Opcion>
        <Opcion puesta={p.conservar} alPulsar={() => p.setConservar(!p.conservar)}>
          {t('editor.penKeepSelected')}
        </Opcion>
        <Opcion puesta={p.linea} alPulsar={() => p.setLinea(!p.linea)}>
          {t('editor.withLine')}
        </Opcion>
        <Opcion puesta={p.relleno} alPulsar={() => p.setRelleno(!p.relleno)}>
          {t('editor.withFill')}
        </Opcion>
      </Botones>
      {deForma ? (
        <Botones>
          <Button
            variant="secondary"
            size="sm"
            disabled={!deForma.aMascara}
            onClick={() => deForma.aMascara?.()}
          >
            {t('editor.shapeToMask')}
          </Button>
          <Button variant="secondary" size="sm" onClick={deForma.aSeleccion}>
            {t('editor.shapeToSelection')}
          </Button>
        </Botones>
      ) : null}
      {nudos.capas.length > 0 ? <DeLosElegidos {...{ t, m }} abierto={false} /> : null}
      {m.capa ? null : (
        <MandosDeFigura
          {...{ t, locale, alFallar }}
          paso={p.patron()}
          a={m.ayudas}
          alCambiar={p.conPatron}
        />
      )}
    </>
  );
}

export function MandosDeNudos({ t, m }: Omit<Comunes, 'locale' | 'alFallar'>): JSX.Element {
  const { nudos: x } = m;
  if (x.capas.length === 0) {
    // De una figura se mueven sus asas rojas; sus nudos, cuando ya es de curvas.
    return m.deForma ? (
      <Button variant="secondary" size="sm" class="self-start" onClick={m.deForma.aCurvas}>
        {t('editor.toCurves')}
      </Button>
    ) : (
      <p class="text-text-muted text-sm">{t('editor.nodesNone')}</p>
    );
  }
  return (
    <>
      <p role="status" class="text-sm">
        {t('editor.nodesChosen', { selected: x.cuales.length, count: x.cuantos })}
      </p>
      <Botones>
        <Button variant="ghost" size="sm" onClick={() => x.alDeAlLado(-1)}>
          {t('editor.nodePrevious')}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => x.alDeAlLado(1)}>
          {t('editor.nodeNext')}
        </Button>
        <Button variant="ghost" size="sm" onClick={x.todos}>
          {t('editor.nodesAll')}
        </Button>
        <Opcion puesta={x.varios} alPulsar={() => x.setVarios(!x.varios)}>
          {t('editor.nodesMultiple')}
        </Opcion>
      </Botones>
      <DeLosElegidos {...{ t, m }} abierto />
      <Grupo rotulo={t('editor.align')}>
        <Alinear {...{ t, m }} />
      </Grupo>
      <Botones>
        <Opcion puesta={x.enCaja} alPulsar={() => x.setEnCaja(!x.enCaja)}>
          {t('editor.nodesBox')}
        </Opcion>
        {x.enCaja ? (
          <Opcion puesta={x.deCurvas} alPulsar={() => x.setDeCurvas(!x.deCurvas)}>
            {t('editor.nodesBoxCurves')}
          </Opcion>
        ) : null}
      </Botones>
    </>
  );
}

/** Lo que se les hace a los nodos elegidos y a sus curvas, y a qué se pegan. Vale para las dos herramientas. */
function DeLosElegidos({
  t,
  m: { nudos: x },
  abierto,
}: Pick<Comunes, 't' | 'm'> & { abierto: boolean }): JSX.Element {
  const clases = new Set(x.cuales.map((i) => nudoDe(x.vista, i)?.clase));
  return (
    <>
      <div role="group" aria-label={t('editor.nodeType')} class="flex flex-wrap gap-1">
        {CLASES_DE_NUDO.map(({ clase, rotulo }) => (
          <Opcion
            key={clase}
            puesta={clases.size === 1 && clases.has(clase)}
            alPulsar={() => {
              if (x.cuales.length > 0) x.ordenar({ que: 'clase', clase });
            }}
          >
            {t(rotulo)}
          </Opcion>
        ))}
      </div>
      <Grupo rotulo={t('editor.curve')} abierto={abierto}>
        <Botones>
          {ACCIONES_DE_NUDOS.map(({ rotulo, hacenfalta, orden }) => (
            <Button
              key={rotulo}
              variant="secondary"
              size="sm"
              disabled={
                x.cuales.length < hacenfalta ||
                (orden.que === 'cerrar' && x.vista.every((c) => c.cerrada))
              }
              onClick={() => x.ordenar(orden)}
            >
              {t(rotulo)}
            </Button>
          ))}
        </Botones>
        <div>
          <Opcion puesta={x.sentido} alPulsar={() => x.setSentido(!x.sentido)}>
            {t('editor.curveDirection')}
          </Opcion>
        </div>
      </Grupo>
      <Grupo rotulo={t('editor.snapping')}>
        <Botones>
          {IMANES_DE_NUDOS.map(({ id: cual, rotulo }) => (
            <Opcion
              key={cual}
              puesta={x.iman[cual]}
              alPulsar={() => x.conIman({ [cual]: !x.iman[cual] })}
            >
              {t(rotulo)}
            </Opcion>
          ))}
        </Botones>
      </Grupo>
    </>
  );
}

function Alinear({ t, m: { nudos: x } }: Pick<Comunes, 't' | 'm'>): JSX.Element {
  const { aLaFoto, setALaFoto } = x;
  return (
    <>
      <SegmentedControl
        aria-label={t('editor.alignTo')}
        size="sm"
        rejilla={2}
        valor={aLaFoto ? 'foto' : 'ellos'}
        opciones={[
          { valor: 'ellos', rotulo: t('editor.alignToSelection') },
          { valor: 'foto', rotulo: t('editor.photo') },
        ]}
        onChange={(v) => setALaFoto(v === 'foto')}
      />
      {SITIOS_DE_ALINEAR.map(({ rotulo, lados }, eje) => (
        <div
          key={rotulo}
          role="group"
          aria-label={t(rotulo)}
          class="flex flex-wrap items-center gap-1"
        >
          <span class="text-text-muted w-full text-xs">{t(rotulo)}</span>
          {lados.map((lado, i) => (
            <Button
              key={lado}
              variant="secondary"
              size="sm"
              disabled={x.cuales.length < (aLaFoto ? 1 : 2)}
              onClick={() =>
                x.ordenar({
                  que: 'alinear',
                  eje: eje as 0 | 1,
                  lado: (i - 1) as -1 | 0 | 1,
                  marco: aLaFoto,
                })
              }
            >
              {t(lado)}
            </Button>
          ))}
          <Button
            variant="secondary"
            size="sm"
            disabled={x.cuales.length < 3}
            onClick={() => x.ordenar({ que: 'repartir', eje: eje as 0 | 1 })}
          >
            {t('editor.distribute')}
          </Button>
        </div>
      ))}
    </>
  );
}
