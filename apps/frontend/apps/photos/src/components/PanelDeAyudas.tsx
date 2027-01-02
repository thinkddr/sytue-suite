/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de las ayudas de una foto: en qué miden las reglas, y sus guías, columnas, márgenes y
 * cuadrícula, todo escrito y no solo arrastrado.
 */
import type { JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { Button, Icon, IconButton } from '@sytue/ui';
import { MAX_GUIAS, RANGOS_DE_AYUDAS, REJILLA } from '../editor/ayudas.js';
import {
  CLASES_DE_REJILLA,
  conRejillaHecha,
  PLANOS_DE_REJILLA,
  REJILLAS_HECHAS,
  TINTAS,
  VELOS,
} from '../editor/catalogo-ayudas.js';
import {
  CADA_DE_OFICIO,
  EJES_DE_OFICIO,
  ISOMETRICA,
  PARTES_DE_OFICIO,
} from '../editor/cuadriculas.js';
import { REAL, UNIDADES, type UnidadDeRegla } from '../editor/medidas.js';
import { preciso } from '../editor/pincelada.js';
import type { T } from '../i18n/index.js';
import { enCSS } from './AyudasALaVista.js';
import {
  CampoDeColor,
  CampoDeNumero,
  deHex,
  Deslizador,
  escribir,
  Grupo,
  Lista,
  Opcion,
  type Color,
} from './Campos.js';
import type { AyudasVivas } from './useAyudas.js';
import { LISTA, type Eje, type GuiasVivas } from './useGuias.js';

type Clave = Parameters<T>[0];
type Param = keyof typeof RANGOS_DE_AYUDAS;

const deColor = ([r, g, b]: Color): number =>
  [r, g, b].reduce((n, v) => n * 256 + Math.round(v * 255), 0);
/** Se guardan con seis decimales de foto: con más de dos aquí se vería lo que se pierde. */
const corto = (v: number): number => Math.round(v * 100) / 100;
/** Lo que se escribe de los que se dan en grados. */
const VUELTA = [-180, 180] as const;

export function PanelDeAyudas({
  t,
  locale,
  a,
  g,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
  g: GuiasVivas;
}): JSX.Element {
  const { q, hoja } = a;
  const largo = Math.max(...hoja);
  /** Un sitio, en la unidad de las reglas; `cero`, desde dónde se cuenta, en partes del marco. */
  const sitio = (
    rotulo: string,
    eje: Eje,
    en: number,
    alCambiar: (en: number) => void,
    { cero = 0, oculto = false } = {},
  ) => {
    const u = a.unidadEn(eje);
    return (
      <CampoDeNumero
        rotulo={rotulo}
        oculto={oculto}
        valor={corto(((en - cero) * hoja[eje]) / u)}
        min={-Infinity}
        alCambiar={(v) => {
          const nuevo = preciso(cero + (v * u) / hoja[eje]);
          const [min, max] = RANGOS_DE_AYUDAS.origenx!;
          if (nuevo >= min && nuevo <= max) alCambiar(nuevo);
        }}
      />
    );
  };
  /** Una distancia, que se guarda en partes del lado largo. */
  const distancia = (rotulo: string, p: Param, eje: Eje, si = 0) => {
    const u = a.unidadEn(eje);
    const [min, max] = RANGOS_DE_AYUDAS[p]!;
    return (
      <CampoDeNumero
        rotulo={rotulo}
        valor={corto(((q[p] ?? si) * largo) / u)}
        min={(min * largo) / u}
        max={(max * largo) / u}
        alCambiar={(v) => a.conParams({ [p]: preciso((v * u) / largo) }, p)}
      />
    );
  };
  const mando = (
    rotulo: string,
    p: Param,
    si: number,
    formato: 'entero' | 'grados' | 'porciento',
    limites: readonly [number, number] = RANGOS_DE_AYUDAS[p]!,
  ) => (
    <Deslizador
      id={`ayudas-${p}`}
      rotulo={rotulo}
      valor={q[p] ?? si}
      limites={limites}
      paso={formato === 'porciento' ? 0.05 : 1}
      neutro={si}
      escrito={escribir(locale, q[p] ?? si, formato)}
      alCambiar={(v) => a.conParams({ [p]: v }, p)}
    />
  );
  const color = (cual: keyof typeof TINTAS, rotulo: Clave = 'editor.color') => (
    <CampoDeColor
      rotulo={t(rotulo)}
      valor={deHex(enCSS(q[cual] ?? TINTAS[cual]))}
      alCambiar={(c) => a.conParams({ [cual]: deColor(c) }, cual)}
    />
  );
  const siONo = (rotulo: string, p: Param) => (
    <Opcion puesta={(q[p] ?? 0) > 0} alPulsar={() => a.conParams({ [p]: q[p] ? undefined : 1 })}>
      {rotulo}
    </Opcion>
  );
  const clase = q.rejilla ?? REJILLA.automatica;
  const ejes = clase === REJILLA.tresEjes ? 3 : clase === REJILLA.dosEjes ? 2 : 0;
  const cuantasGuias = (['verticales', 'horizontales'] as const).reduce(
    (n, k) => n + (a.ayudas[k]?.length ?? 0),
    0,
  );
  const { origenx = 0, origeny = 0 } = q;
  return (
    <div>
      <Grupo rotulo={t('editor.rulers')} abierto>
        <Lista
          rotulo={t('editor.unit')}
          valor={a.prefs.unidad}
          opciones={[
            ...UNIDADES.map((u) => ({ valor: u, rotulo: u })),
            ...(q.metros || a.prefs.unidad === REAL
              ? [{ valor: REAL, rotulo: t('editor.unitReal') }]
              : []),
          ]}
          alCambiar={(u) => a.cambiarPrefs((p) => ({ ...p, unidad: u as UnidadDeRegla }))}
        />
        <p class="text-sm">{t('editor.rulerOrigin')}</p>
        <div class="grid grid-cols-2 gap-2">
          {sitio(t('editor.posX'), 0, origenx, (v) =>
            a.conParams({ origenx: v || undefined }, 'origen'),
          )}
          {sitio(t('editor.posY'), 1, origeny, (v) =>
            a.conParams({ origeny: v || undefined }, 'origen'),
          )}
        </div>
      </Grupo>
      <Grupo
        rotulo={t('editor.guides')}
        dicho={cuantasGuias > 0 ? String(cuantasGuias) : undefined}
        abierto
      >
        {([0, 1] as const).map((eje) => {
          const nombre = t(eje === 0 ? 'editor.guideVertical' : 'editor.guideHorizontal');
          const suyas = a.ayudas[LISTA[eje]] ?? [];
          return (
            <div key={eje} role="group" aria-label={nombre} class="flex flex-col gap-1">
              <div class="flex items-center justify-between gap-2 text-sm">
                {nombre}
                <IconButton
                  size="sm"
                  label={t('editor.guideAdd')}
                  disabled={suyas.length >= MAX_GUIAS}
                  onClick={() => g.poner(eje, null, 0.5)}
                >
                  <Icon name="plus" size={16} />
                </IconButton>
              </div>
              {suyas.map((en, i) => (
                <div key={i} class="flex items-end gap-1">
                  <div class="min-w-0 flex-1">
                    {sitio(
                      `${nombre} ${i + 1}`,
                      eje,
                      en,
                      (v) => g.poner(eje, i, v, `guia${eje}-${i}`),
                      { cero: q[eje === 0 ? 'origenx' : 'origeny'] ?? 0, oculto: true },
                    )}
                  </div>
                  <IconButton
                    size="sm"
                    label={t('editor.guideRemove')}
                    onClick={() => g.poner(eje, i, null)}
                  >
                    <Icon name="trash" size={16} />
                  </IconButton>
                </div>
              ))}
            </div>
          );
        })}
        <div class="flex flex-wrap items-center gap-1">
          {siONo(t('editor.guidesLock'), 'fijas')}
          <Button
            variant="ghost"
            size="sm"
            disabled={cuantasGuias === 0}
            onClick={() => a.con((x) => (x.params ? { params: x.params } : {}))}
          >
            {t('editor.guidesClear')}
          </Button>
        </div>
        {color('tintaguias')}
      </Grupo>
      <Grupo rotulo={t('editor.columnGuides')} abierto>
        {mando(t('editor.gridColumns'), 'columnas', 1, 'entero', [1, 24])}
        {mando(t('editor.gridRows'), 'filas', 1, 'entero', [1, 24])}
        {distancia(t('editor.gridGutter'), 'medianil', 0)}
        <div>{siONo(t('editor.columnsFill'), 'relleno')}</div>
        {color('tintacolumnas')}
      </Grupo>
      <Grupo rotulo={t('editor.margins')} abierto>
        <div class="grid grid-cols-2 gap-2">
          {distancia(t('editor.marginLeft'), 'izquierda', 0)}
          {distancia(t('editor.marginRight'), 'derecha', 0)}
          {distancia(t('editor.marginTop'), 'arriba', 1)}
          {distancia(t('editor.marginBottom'), 'abajo', 1)}
        </div>
        {color('tintamargenes')}
      </Grupo>
      <Grupo rotulo={t('editor.gridAid')} abierto>
        <Lista
          rotulo={t('editor.mode')}
          valor={String(clase)}
          opciones={CLASES_DE_REJILLA.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
          alCambiar={(v) => a.conParams({ rejilla: Number(v) || undefined, plano: undefined })}
        />
        <div class="flex flex-wrap gap-1" role="group" aria-label={t('editor.gridPresets')}>
          {REJILLAS_HECHAS.map((x) => (
            <Opcion
              key={x.rotulo}
              puesta={Object.entries(x.params).every(([k, v]) => q[k] === v)}
              alPulsar={() => a.con((y) => conRejillaHecha(y, x, q.cada1 ?? CADA_DE_OFICIO))}
            >
              {t(x.rotulo)}
            </Opcion>
          ))}
        </div>
        {clase === REJILLA.automatica ? null : (
          <>
            {clase === REJILLA.tresEjes || clase === REJILLA.cubo ? (
              <Lista
                rotulo={t('editor.gridPlane')}
                valor={String(q.plano ?? 0)}
                opciones={PLANOS_DE_REJILLA.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
                alCambiar={(v) => a.conParams({ plano: Number(v) || undefined })}
              />
            ) : null}
            {(clase === REJILLA.cuadrada || clase === REJILLA.cubo
              ? [1]
              : clase === REJILLA.tresEjes
                ? [1, 2, 3]
                : [1, 2]
            ).map((n, _, todos) => {
              const [cada, partes, angulo] = [`cada${n}`, `partes${n}`, `angulo${n}`];
              return (
                <div
                  key={n}
                  role="group"
                  aria-label={t('editor.gridAxis', { n })}
                  class="flex flex-col gap-2"
                >
                  {todos.length > 1 ? (
                    <p class="text-sm font-medium">{t('editor.gridAxis', { n })}</p>
                  ) : null}
                  {distancia(
                    t('editor.gridSpacing'),
                    cada,
                    n === 2 && !ejes ? 1 : 0,
                    q.cada1 ?? CADA_DE_OFICIO,
                  )}
                  {mando(
                    t('editor.gridDivisions'),
                    partes,
                    q.partes1 ?? PARTES_DE_OFICIO,
                    'entero',
                    [1, 16],
                  )}
                  {ejes > 0
                    ? mando(t('editor.angle'), angulo, EJES_DE_OFICIO[n - 1]!, 'grados', VUELTA)
                    : null}
                </div>
              );
            })}
            {clase === REJILLA.cubo ? (
              <>
                {mando(t('editor.elevation'), 'elevacion', ISOMETRICA, 'grados')}
                {mando(t('editor.gridOrientation'), 'orientacion', 45, 'grados')}
                {mando(t('editor.roll'), 'alabeo', 0, 'grados')}
              </>
            ) : null}
            {clase >= REJILLA.dosEjes
              ? mando(t('editor.gridMidAngles'), 'medios', 1, 'entero')
              : null}
            <p class="text-sm">{t('editor.gridOrigin')}</p>
            <div class="grid grid-cols-2 gap-2">
              {sitio(
                t('editor.posX'),
                0,
                q.centrox ?? 0,
                (v) => a.conParams({ centrox: v || undefined }, 'centro'),
                { cero: origenx },
              )}
              {sitio(
                t('editor.posY'),
                1,
                q.centroy ?? 0,
                (v) => a.conParams({ centroy: v || undefined }, 'centro'),
                { cero: origeny },
              )}
            </div>
          </>
        )}
        {color('tintalineas', 'editor.gridLineColor')}
        {mando(t('editor.opacity'), 'velolineas', VELOS.velolineas, 'porciento')}
        {color('tintapartes', 'editor.gridDivisionColor')}
        {mando(t('editor.opacity'), 'velopartes', VELOS.velopartes, 'porciento')}
      </Grupo>
    </div>
  );
}
