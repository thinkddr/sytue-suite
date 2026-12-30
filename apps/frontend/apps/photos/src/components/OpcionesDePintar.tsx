/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de las herramientas que pintan: el modo, los colores, el pincel y lo que diga
 * `catalogo-pintar.ts` de cada uno.
 */
import type { ComponentChildren, JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { Button, Icon, IconButton } from '@sytue/ui';
import { usoDe, USOS_DE_PINTAR } from '../editor/catalogo-pintar.js';
import { ANTES, type DePintar } from '../editor/pintando.js';
import type { T } from '../i18n/index.js';
import { CampoDeColor, Grupo, Lista } from './Campos.js';
import { Mandos } from './Mandos.js';
import { Pinceles } from './Pinceles.js';
import type { HerramientasVivas } from './useHerramientas.js';

interface Comunes {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
  h: DePintar;
}

/** `children`, lo de la propia herramienta; `medidas`, el tamaño y la dureza. */
export function OpcionesDePintar({
  t,
  locale,
  m,
  h,
  medidas,
  children,
}: Comunes & { medidas: ComponentChildren; children: ComponentChildren }): JSX.Element {
  const { pintura } = m;
  const op = pintura.todas[h];
  const uso = usoDe(h, op);
  const usos = USOS_DE_PINTAR[h];
  return (
    <>
      {usos.length > 1 ? (
        <Lista
          rotulo={t('editor.mode')}
          valor={String(op.modo)}
          opciones={usos.map((x, i) => ({ valor: String(i), rotulo: t(x.rotulo) }))}
          alCambiar={(x) => pintura.con(h, { modo: Number(x) })}
        />
      ) : null}
      <p class="text-text-muted -mt-2 text-xs">{t(uso.pista)}</p>
      {children}
      {uso.color ? <Colores {...{ t, m }} /> : null}
      {uso.punta ? <Pinceles {...{ t, locale, m, h }} persona={m.persona} /> : null}
      {medidas}
      {uso.grupos.map(({ rotulo, mandos }) => {
        const suyos = (
          <Mandos
            t={t}
            locale={locale}
            prefijo="herramienta"
            mandos={mandos}
            de={{ params: op }}
            alCambiar={(x) => pintura.con(h, x)}
          />
        );
        return rotulo ? (
          <Grupo key={rotulo} rotulo={t(rotulo)}>
            {suyos}
          </Grupo>
        ) : (
          <div key="" class="contents">
            {suyos}
            {op.antes === ANTES.fijada && mandos.some((x) => 'p' in x && x.p === 'antes') ? (
              <Button variant="ghost" size="sm" class="self-start" onClick={() => pintura.fijar()}>
                {t('editor.undoSaveNow')}
              </Button>
            ) : null}
          </div>
        );
      })}
    </>
  );
}

/** El de pintar y el de fondo, que se cambian uno por otro. */
function Colores({ t, m }: Pick<Comunes, 't' | 'm'>): JSX.Element {
  return (
    <div class="flex items-center gap-2">
      <div class="flex min-w-0 flex-1 flex-col gap-2">
        <CampoDeColor rotulo={t('editor.color')} valor={m.color} alCambiar={m.setColor} />
        <CampoDeColor
          rotulo={t('editor.colorBack')}
          valor={m.pintura.otro}
          alCambiar={m.pintura.setOtro}
        />
      </div>
      <IconButton
        size="sm"
        label={t('editor.colorSwap')}
        aria-keyshortcuts="X"
        onClick={m.pintura.alReves}
      >
        <Icon name="swap" size={16} />
      </IconButton>
    </div>
  );
}
