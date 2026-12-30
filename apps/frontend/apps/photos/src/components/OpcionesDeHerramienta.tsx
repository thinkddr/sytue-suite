/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se usa la herramienta que está puesta, y sus mandos.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { Button, Icon, SegmentedControl } from '@sytue/ui';
import {
  conTonos,
  MANDO_DE_MALLA,
  mandosDe,
  MODOS_DE_LICUAR,
  PINCELES,
  TONOS_DE_PINCEL,
} from '../editor/catalogo.js';
import {
  CORRECTORES,
  mandosDeCopiar,
  PARCHES,
  type Corrector,
  type Parche,
} from '../editor/catalogo-retoque.js';
import { redondeado } from '../editor/pincelada.js';
import { validaReceta, type Paso, type Receta } from '../editor/receta.js';
import { LICUAR, MAX_RADIO_DEDO } from '../editor/retoques.js';
import type { T } from '../i18n/index.js';
import { descargarBlob } from '../lib/descargar.js';
import { Deslizador, escribir, Grupo, Lista, Opcion } from './Campos.js';
import { Mandos } from './Mandos.js';
import { MandosDeFigura } from './MandosDeFigura.js';
import { MandosDeNudos, MandosDePluma } from './MandosDeNudos.js';
import { OpcionesDePintar } from './OpcionesDePintar.js';
import type { OtrasFotosVivas } from './OtrasFotos.js';
import { PanelDeMedir } from './PanelDeMedir.js';
import { SelectorDeFigura } from './SelectorDeFigura.js';
import { pinta, type Herramienta, type HerramientasVivas } from './useHerramientas.js';

type Clave = Parameters<T>[0];

interface Comunes {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
}

const PISTA: Partial<Record<Herramienta, Clave>> = {
  licuar: 'editor.liquifyHint',
  clonar: 'editor.cloneHint',
  corregir: 'editor.healHint',
  dedo: 'editor.smudgeHint',
  ojosrojos: 'editor.redEyeHint',
  texto: 'editor.textHint',
  pluma: 'editor.penHint',
  nodos: 'editor.nodesHint',
  forma: 'editor.shapeHint',
  degradado: 'editor.gradientToolHint',
  medir: 'editor.measureHint',
  ampliar: 'editor.zoomHint',
};
export const ROTULO_HERRAMIENTA: Record<Herramienta, Clave> = {
  mover: 'editor.toolMove',
  pintar: 'editor.paint',
  borrar: 'editor.erase',
  bote: 'editor.toolBucket',
  pincel: 'editor.toolBrush',
  marco: 'editor.marquee',
  brocha: 'editor.selBrush',
  objeto: 'editor.selObject',
  lazo: 'editor.lasso',
  varita: 'editor.wand',
  licuar: 'editor.liquify',
  grises: 'editor.whitePicker',
  clonar: 'editor.clone',
  corregir: 'editor.heal',
  dedo: 'editor.smudge',
  ojosrojos: 'editor.redEye',
  texto: 'editor.text',
  pluma: 'editor.pen',
  nodos: 'editor.nodes',
  forma: 'editor.shape',
  degradado: 'editor.gradient',
  medir: 'editor.toolMeasure',
  ampliar: 'editor.toolZoom',
};

/** Lo que hay que saber de la que está puesta, según cómo se vaya a usar. */
function pistaDe({ herramienta: h, modo, medir, retoque: { op, deUnSitio } }: HerramientasVivas) {
  if (h === 'medir' && medir.modo === 'area') return 'editor.measureAreaHint';
  if (h === 'corregir' && op.corrector === 'parche' && op.parche === 'copiar') {
    return 'editor.patchCopyHint';
  }
  if (h === 'corregir' && !deUnSitio) return CORRECTORES[op.corrector].pista;
  return deUnSitio && (h !== 'licuar' || modo === LICUAR.clonar) ? 'editor.cloneHint' : PISTA[h];
}

export function OpcionesDeHerramienta({
  otras,
  alAvisar,
  ...comunes
}: Comunes & {
  otras: OtrasFotosVivas;
  alAvisar: (mensaje: string) => void;
}): JSX.Element | null {
  const { t, locale, m } = comunes;
  const { herramienta: h } = m;
  const { op, con } = m.retoque;
  const pista = pistaDe(m);
  if (!pista && !pinta(h)) return null;
  const retoca = h === 'clonar' || h === 'corregir' || h === 'dedo' || h === 'licuar';
  const alFallar = () => alAvisar(t('editor.engineFailed'));
  const conDureza = m.brocha !== null && h !== 'ojosrojos';
  const medidas = (
    <>
      {m.brocha === null ? null : (
        <Deslizador
          id="herramienta-radio"
          rotulo={t('editor.size')}
          // En cuadrado: entre un punto y media foto hay tres órdenes de magnitud.
          valor={Math.sqrt(m.brocha)}
          limites={[0.04, h === 'dedo' ? Math.sqrt(MAX_RADIO_DEDO) : 0.45]}
          paso={0.005}
          escrito={escribir(locale, m.brocha, 'porciento')}
          alCambiar={(x) => m.setRadio(redondeado(x * x))}
        />
      )}
      {conDureza ? (
        <Deslizador
          id="herramienta-dureza"
          rotulo={t('editor.hardness')}
          valor={m.dureza}
          limites={[0, 1]}
          paso={0.05}
          escrito={escribir(locale, m.dureza, 'porciento')}
          alCambiar={m.setDureza}
        />
      ) : null}
    </>
  );
  return (
    <div
      role="group"
      aria-label={t(ROTULO_HERRAMIENTA[h])}
      class="bg-bg-subtle flex flex-col gap-3 rounded-md p-3"
    >
      <p class="text-sm font-semibold">{t(ROTULO_HERRAMIENTA[h])}</p>
      {h === 'corregir' ? (
        <Lista
          rotulo={t('editor.mode')}
          valor={op.corrector}
          opciones={Object.entries(CORRECTORES).map(([valor, x]) => ({
            valor,
            rotulo: t(x.rotulo),
          }))}
          alCambiar={(x) => con({ corrector: x as Corrector })}
        />
      ) : null}
      {pinta(h) ? (
        <OpcionesDePintar {...comunes} {...{ h, medidas }}>
          {h === 'pincel' ? <DePincel {...comunes} /> : null}
        </OpcionesDePintar>
      ) : (
        <p class="text-text-muted -mt-2 text-xs">{t(pista!)}</p>
      )}
      {h === 'licuar' ? (
        <Lista
          rotulo={t('editor.mode')}
          valor={String(m.modo)}
          opciones={MODOS_DE_LICUAR.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
          alCambiar={(x) => m.setModo(Number(x))}
        />
      ) : null}
      {h === 'licuar' || h === 'dedo' ? (
        <Deslizador
          id="herramienta-fuerza"
          rotulo={t('editor.strength')}
          valor={m.fuerza}
          limites={[0.05, 1]}
          paso={0.05}
          escrito={escribir(locale, m.fuerza, 'porciento')}
          alCambiar={m.setFuerza}
        />
      ) : null}
      {h === 'clonar' || h === 'corregir' ? <DeCopiar {...comunes} otras={otras} /> : null}
      {m.retoque.deUnSitio && m.retoque.origen ? (
        <Button variant="ghost" size="sm" class="self-start" onClick={m.retoque.olvidarOrigen}>
          {t('editor.cloneSource')}
        </Button>
      ) : null}
      {pinta(h) ? null : medidas}
      {h === 'licuar' ? <DeLaMalla {...comunes} alAvisar={alAvisar} /> : null}
      {retoca ? (
        <div>
          <Opcion puesta={op.aparte} alPulsar={() => con({ aparte: !op.aparte })}>
            {t('editor.ownLayer')}
          </Opcion>
        </div>
      ) : null}
      {h === 'pluma' ? <MandosDePluma {...{ t, locale, m, alFallar }} /> : null}
      {h === 'nodos' ? <MandosDeNudos {...{ t, m }} /> : null}
      {h === 'forma' ? <DeDibujar {...comunes} alAvisar={alAvisar} /> : null}
      {h === 'degradado' && m.figuras.conRelleno ? (
        <SegmentedControl
          aria-label={t('editor.gradient')}
          size="sm"
          rejilla={2}
          valor={m.figuras.linea}
          opciones={[
            { valor: '', rotulo: t('editor.shapeFill') },
            { valor: 'l', rotulo: t('editor.line') },
          ]}
          onChange={m.figuras.setLinea}
        />
      ) : null}
      {h === 'medir' ? <PanelDeMedir {...{ t, locale }} a={m.ayudas} medir={m.medir} /> : null}
    </div>
  );
}

/** Qué forma se dibuja y, sin ninguna elegida, cómo será. */
function DeDibujar({
  t,
  locale,
  m: { figuras: f, ayudas },
  alAvisar,
}: Comunes & { alAvisar: (mensaje: string) => void }): JSX.Element {
  return (
    <>
      <SelectorDeFigura t={t} elegida={f.forma} alElegir={f.setForma} />
      <p class="text-text-muted text-xs pointer-coarse:hidden">{t('editor.shapeKeysHint')}</p>
      <div class="flex flex-wrap items-center gap-1">
        <Opcion puesta={f.conservar} alPulsar={() => f.setConservar(!f.conservar)}>
          {t('editor.shapeKeepSelected')}
        </Opcion>
        <Button variant="secondary" size="sm" onClick={() => f.medir(f.suya)}>
          {t('editor.shapeExact')}
        </Button>
      </div>
      {f.suya ? null : (
        <MandosDeFigura
          {...{ t, locale }}
          paso={f.patron()}
          a={ayudas}
          alCambiar={f.conPatron}
          alFallar={() => alAvisar(t('editor.engineFailed'))}
        />
      )}
    </>
  );
}

function DePincel({ t, m }: Comunes): JSX.Element {
  const { op, con } = m.retoque;
  if (m.pintada) {
    return (
      <>
        <SegmentedControl
          aria-label={t('editor.maskPaint')}
          size="sm"
          rejilla={2}
          valor={m.borrar ? 'borrar' : 'pintar'}
          opciones={[
            { valor: 'pintar', rotulo: t('editor.paint') },
            { valor: 'borrar', rotulo: t('editor.erase') },
          ]}
          onChange={(x) => m.setBorrar(x === 'borrar')}
        />
        <Button variant="ghost" size="sm" class="self-start" onClick={() => m.setPincel(m.pincel)}>
          {t('editor.brushNew')}
        </Button>
      </>
    );
  }
  return (
    <>
      <div class="flex flex-wrap gap-1" role="group" aria-label={t('editor.brushKind')}>
        {PINCELES.map((p) => (
          <Opcion key={p.id} puesta={m.pincel === p.id} alPulsar={() => m.setPincel(p.id)}>
            {t(p.rotulo)}
          </Opcion>
        ))}
      </div>
      {conTonos(m.pincel) ? (
        <>
          <Lista
            rotulo={t('editor.toneRange')}
            valor={String(op.tonos)}
            opciones={TONOS_DE_PINCEL.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
            alCambiar={(x) => con({ tonos: Number(x) })}
          />
          {op.tonos > 0 ? (
            <div>
              <Opcion
                puesta={op.conserva !== 0}
                alPulsar={() => con({ conserva: op.conserva ? 0 : 1 })}
              >
                {t('editor.keepColor')}
              </Opcion>
            </div>
          ) : null}
        </>
      ) : null}
    </>
  );
}

/** De dónde copian clonar y corregir, y cómo llega lo copiado. */
function DeCopiar({
  t,
  locale,
  m,
  otras,
}: Comunes & { otras: OtrasFotosVivas }): JSX.Element | null {
  const { herramienta: h } = m;
  const { op, con, deUnSitio } = m.retoque;
  if (h === 'corregir' && op.corrector === 'rellenar') return null;
  return (
    <>
      {h === 'corregir' && op.corrector === 'pincel' ? (
        <Lista
          rotulo={t('editor.copySource')}
          valor={op.aMano ? 'mano' : 'solo'}
          opciones={[
            { valor: 'solo', rotulo: t('editor.sourceAuto') },
            { valor: 'mano', rotulo: t('editor.sourcePicked') },
          ]}
          alCambiar={(x) => {
            m.retoque.olvidarOrigen();
            con({ aMano: x === 'mano' });
          }}
        />
      ) : null}
      {h === 'corregir' && op.corrector === 'parche' ? (
        <SegmentedControl
          aria-label={t('editor.patch')}
          size="sm"
          rejilla={2}
          valor={op.parche}
          opciones={Object.entries(PARCHES).map(([valor, x]) => ({
            valor: valor as Parche,
            rotulo: t(x),
          }))}
          onChange={(parche) => con({ parche })}
        />
      ) : null}
      {deUnSitio ? (
        <div>
          <Opcion puesta={op.alineado} alPulsar={() => con({ alineado: !op.alineado })}>
            {t('editor.sourceAligned')}
          </Opcion>
        </div>
      ) : null}
      <Grupo rotulo={t('editor.copiedLook')}>
        <Mandos
          t={t}
          locale={locale}
          prefijo="herramienta"
          mandos={mandosDeCopiar(h === 'clonar' ? 'clonar' : 'corregir')}
          de={{ params: op as unknown as Record<string, number> }}
          alCambiar={con}
        />
      </Grupo>
      {h === 'clonar' ? (
        <Button
          variant="ghost"
          size="sm"
          class="self-start"
          leadingIcon={<Icon name="image" />}
          onClick={() => otras.elegir('clonar')}
        >
          {t('editor.cloneFromPhoto')}
        </Button>
      ) : null}
    </>
  );
}

/** Lo que es de toda la malla: cuánta queda, lo congelado, verla y guardarla. */
function DeLaMalla({
  t,
  locale,
  m,
  alAvisar,
}: Comunes & { alAvisar: (mensaje: string) => void }): JSX.Element {
  const fichero = useRef<HTMLInputElement>(null);
  const { malla } = m;
  const vacia = malla.pasos.length === 0;
  const perfil = mandosDe('licuar').filter((x) => 'p' in x && x.p === 'perfil');
  const abrir = (texto: string) => {
    const pasos = deFichero(texto);
    alAvisar(pasos ? '' : t('editor.meshBad'));
    if (pasos) malla.poner(pasos);
  };
  return (
    <>
      <Mandos
        t={t}
        locale={locale}
        prefijo="herramienta"
        mandos={perfil}
        de={{ params: { perfil: m.retoque.op.perfil } }}
        alCambiar={m.retoque.con}
      />
      <div class="flex flex-wrap gap-1">
        <Opcion puesta={malla.seVe} alPulsar={() => malla.setVer(!malla.seVe)}>
          {t('editor.meshShow')}
        </Opcion>
        <Button variant="ghost" size="sm" onClick={malla.congelarTodo}>
          {t('editor.freezeAll')}
        </Button>
        <Button variant="ghost" size="sm" disabled={vacia} onClick={malla.invertirHielo}>
          {t('editor.freezeInvert')}
        </Button>
      </div>
      {vacia ? null : (
        <Mandos
          t={t}
          locale={locale}
          prefijo="herramienta"
          mandos={[MANDO_DE_MALLA]}
          de={{ params: { malla: malla.cuanta } }}
          siFalta={() => 1}
          alCambiar={(x) => malla.con(x.malla!)}
        />
      )}
      <div class="flex flex-wrap gap-1">
        <Button
          variant="ghost"
          size="sm"
          disabled={vacia}
          onClick={() =>
            descargarBlob(
              new Blob([enFichero(malla.pasos)], { type: 'application/json' }),
              `${t('editor.liquify')}.json`,
            )
          }
        >
          {t('editor.meshSave')}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => fichero.current?.click()}>
          {t('editor.meshLoad')}
        </Button>
      </div>
      <input
        ref={fichero}
        type="file"
        accept=".json"
        aria-label={t('editor.meshLoad')}
        class="hidden"
        onChange={(e) => {
          const suyo = e.currentTarget.files?.[0];
          e.currentTarget.value = '';
          void suyo?.text().then(abrir);
        }}
      />
    </>
  );
}

/** Una malla en un fichero, que es una receta con sus pasos solos: valen las mismas reglas. */
const enFichero = (pasos: readonly Paso[]): string =>
  JSON.stringify({ version: 1, pasos: [...pasos] } satisfies Receta, null, 1);

function deFichero(texto: string): readonly Paso[] | null {
  try {
    const r = JSON.parse(texto) as Receta;
    const vale = validaReceta(r) === null && r.pasos.length > 0;
    return vale && r.pasos.every((p) => p.tipo === 'licuar') ? r.pasos : null;
  } catch {
    return null;
  }
}
