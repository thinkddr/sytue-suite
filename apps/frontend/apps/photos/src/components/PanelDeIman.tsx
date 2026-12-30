/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * A qué se pega lo que se mueve, y a qué distancia. Es de cada persona en su dispositivo, con las
 * configuraciones que se haya guardado.
 */
import type { JSX } from 'preact';
import { formatNumber, type Locale } from '@sytue/i18n';
import { Button, Icon, IconButton, usePrompt } from '@sytue/ui';
import {
  CANDIDATAS,
  esElPuesto,
  IMANES_HECHOS,
  OPCIONES_DE_CANDIDATAS,
  OPCIONES_DE_IMAN,
  OPCIONES_DE_PIXEL,
} from '../editor/catalogo-ayudas.js';
import type { Candidatas, Iman } from '../editor/iman.js';
import type { T } from '../i18n/index.js';
import { LIMITES_DE_IMAN, MAX_IMANES } from '../lib/ayudas.js';
import { Deslizador, Lista, Opcion } from './Campos.js';
import type { AyudasVivas } from './useAyudas.js';

const LARGO_DEL_NOMBRE = 80;
const corto = (x: string): string =>
  Array.from(x.trim()).slice(0, LARGO_DEL_NOMBRE).join('').trim();

export function PanelDeIman({
  t,
  locale,
  a,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
}): JSX.Element {
  const { iman, propios } = a.prefs;
  const { preguntar, dialogo } = usePrompt();
  const con = (nuevas: Partial<Iman>) =>
    a.cambiarPrefs((p) => ({ ...p, iman: { ...p.iman, ...nuevas } }));
  const opciones = (cuales: typeof OPCIONES_DE_IMAN) => (
    <div class="flex flex-wrap gap-1">
      {cuales
        .filter((o) => !o.con || iman[o.con])
        .map((o) => (
          <Opcion key={o.id} puesta={iman[o.id]} alPulsar={() => con({ [o.id]: !iman[o.id] })}>
            {t(o.rotulo)}
          </Opcion>
        ))}
    </div>
  );
  const guardar = async () => {
    const cabe = (nombre: string) =>
      propios.length < MAX_IMANES || propios.some((x) => x.nombre === nombre);
    const escrito = await preguntar({
      titulo: t('editor.snapSave'),
      mensaje: t('editor.snapSavePrompt'),
      confirmLabel: t('editor.save'),
      validar: (x) => (cabe(corto(x)) ? null : t('editor.snapLimit', { count: MAX_IMANES })),
    });
    const nombre = corto(escrito ?? '');
    if (!nombre) return;
    a.cambiarPrefs((p) => ({
      ...p,
      propios: [...p.propios.filter((x) => x.nombre !== nombre), { nombre, iman: p.iman }],
    }));
  };
  const suya = propios.find((x) => esElPuesto(iman, x));
  return (
    <div class="flex flex-col gap-4">
      <div>
        <Opcion puesta={iman.si} alPulsar={() => con({ si: !iman.si })}>
          {t('editor.snapping')}
        </Opcion>
      </div>
      <fieldset disabled={!iman.si} class="contents">
        <div class="flex flex-col gap-1.5 text-sm">
          <span id="iman-hechos">{t('editor.snapPresets')}</span>
          <div class="flex flex-wrap gap-1" role="group" aria-labelledby="iman-hechos">
            {IMANES_HECHOS.map((x) => (
              <Opcion key={x.rotulo} puesta={esElPuesto(iman, x)} alPulsar={() => con(x.iman)}>
                {t(x.rotulo)}
              </Opcion>
            ))}
            {propios.map((x) => (
              <Opcion
                key={x.nombre}
                puesta={x === suya}
                alPulsar={() => con({ ...x.iman, si: true })}
              >
                {x.nombre}
              </Opcion>
            ))}
          </div>
          <div class="flex flex-wrap items-center gap-1">
            <Button variant="ghost" size="sm" onClick={() => void guardar()}>
              {t('editor.snapSave')}
            </Button>
            {suya ? (
              <IconButton
                size="sm"
                label={t('editor.snapRemove', { name: suya.nombre })}
                onClick={() =>
                  a.cambiarPrefs((p) => ({
                    ...p,
                    propios: p.propios.filter((x) => x.nombre !== suya.nombre),
                  }))
                }
              >
                <Icon name="trash" size={16} />
              </IconButton>
            ) : null}
          </div>
        </div>
        <Deslizador
          id="iman-alcance"
          rotulo={t('editor.snapTolerance')}
          valor={iman.alcance}
          limites={LIMITES_DE_IMAN.alcance}
          paso={1}
          escrito={`${formatNumber(locale, iman.alcance)} px`}
          alCambiar={(alcance) => con({ alcance })}
        />
        <div class="flex flex-col gap-1.5 text-sm" role="group" aria-labelledby="iman-a">
          <span id="iman-a">{t('editor.snapTo')}</span>
          {opciones(OPCIONES_DE_IMAN)}
        </div>
        <Lista
          rotulo={t('editor.snapFrom')}
          valor={iman.candidatas}
          opciones={Object.entries(CANDIDATAS).map(([valor, x]) => ({ valor, rotulo: t(x) }))}
          alCambiar={(v) => con({ candidatas: v as Candidatas })}
        />
        {iman.candidatas === 'recientes' ? (
          <Deslizador
            id="iman-cuantas"
            rotulo={t('editor.snapCount')}
            valor={iman.cuantas}
            limites={LIMITES_DE_IMAN.cuantas}
            paso={1}
            escrito={formatNumber(locale, iman.cuantas)}
            alCambiar={(cuantas) => con({ cuantas })}
          />
        ) : null}
        {opciones(OPCIONES_DE_CANDIDATAS)}
        {opciones(OPCIONES_DE_PIXEL)}
      </fieldset>
      {dialogo}
    </div>
  );
}
