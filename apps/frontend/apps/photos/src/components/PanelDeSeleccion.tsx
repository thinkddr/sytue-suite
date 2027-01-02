/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de lo seleccionado: la herramienta que se está usando, qué coger de una vez, qué
 * hacer con ello, retocarlo, llevarlo a otro sitio y guardarlo.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import {
  Button,
  Dropdown,
  Icon,
  IconButton,
  MenuItem,
  SegmentedControl,
  usePrompt,
  type IconName,
} from '@sytue/ui';
import { mandosDeAfinar, MODELOS_DE_MUESTRA } from '../editor/catalogo.js';
import { nombreLimpio } from '../editor/compuestas.js';
import {
  BROCHAS,
  DE_UNA_VEZ,
  LAZOS,
  MANDOS_DE_SITIO,
  MARCOS,
  ROTULO_MODO,
  VISTAS_DE_SELECCION,
  type Brocha,
  type FormaDeMarco,
  type Lazo,
  type VistaDeSeleccion,
} from '../editor/catalogo-seleccion.js';
import { redondeado } from '../editor/pincelada.js';
import {
  esCapa,
  esContenido,
  validaReceta,
  type Mascara,
  type Paso,
  type Receta,
} from '../editor/receta.js';
import {
  comoMascara,
  conGuardada,
  conMandos,
  deFichero,
  enFichero,
  esToda,
  invertida,
  junta,
  MODOS_DE_SELECCION,
  renombrada,
  sinGuardada,
  sinMover,
  TODA,
  type ModoDeSeleccion,
} from '../editor/seleccion.js';
import type { T } from '../i18n/index.js';
import { descargarBlob } from '../lib/descargar.js';
import { AnyadirCapa } from './AnyadirCapa.js';
import { Deslizador, escribir, Grupo, Lista, Opcion } from './Campos.js';
import { Mandos } from './Mandos.js';
import { GrupoDeMenu } from './MenuDeOpciones.js';
import type { OtrasFotosVivas } from './OtrasFotos.js';
import type { HistorialVivo } from './useHistorial.js';
import { selecciona, type HerramientasVivas } from './useHerramientas.js';
import type { DeSeleccionar } from './useSeleccion.js';

type Clave = Parameters<T>[0];

interface Comunes {
  t: T;
  locale: Locale;
  h: HistorialVivo;
  m: HerramientasVivas;
  alAvisar: (mensaje: string) => void;
}

export function PanelDeSeleccion({
  otras,
  alCopiar,
  alPonerCapa,
  ...comunes
}: Comunes & {
  otras: OtrasFotosVivas;
  /** Lo seleccionado, al portapapeles. */
  alCopiar: () => void;
  /** Hay una capa nueva: que se vean sus mandos. */
  alPonerCapa: () => void;
}): JSX.Element {
  const { t, locale, h, m, alAvisar } = comunes;
  const s = m.seleccion;
  const { seleccion } = s;
  const tx = m.tx;
  const conSitio = (params: Record<string, number>, clave: string) => {
    const sitio = { ...(seleccion!.sitio ?? sinMover(tx!.ow, tx!.oh)), ...params };
    h.seleccionar({ ...seleccion!, sitio }, `seleccion:${clave}`);
  };
  return (
    <>
      {selecciona(m.herramienta) ? (
        <OpcionesDeSeleccionar {...comunes} que={m.herramienta} />
      ) : null}
      <div class="flex flex-wrap items-center gap-1" aria-busy={s.ocupada}>
        <Seleccionar {...comunes} />
        <Button
          variant="ghost"
          size="sm"
          disabled={!seleccion}
          onClick={() => h.seleccionar(undefined)}
        >
          {t('editor.selNone')}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          disabled={!seleccion}
          onClick={() => s.dejar(invertida(seleccion))}
        >
          {t('editor.invert')}
        </Button>
      </div>
      <Lista
        rotulo={t('editor.selView')}
        valor={s.vista}
        opciones={Object.entries(VISTAS_DE_SELECCION).map(([valor, x]) => ({
          valor,
          rotulo: t(x),
        }))}
        alCambiar={(x) => s.setVista(x as VistaDeSeleccion)}
      />
      {seleccion ? (
        <>
          <div class="flex flex-wrap items-center gap-2">
            <AnyadirCapa {...{ t, h, m, otras, alAvisar }} alPoner={alPonerCapa} />
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void m.corregirSeleccion().then(alPonerCapa)}
            >
              {t('editor.heal')}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={esToda(seleccion)}
              onClick={() => {
                m.rellenarSeleccion();
                alPonerCapa();
              }}
            >
              {t('editor.contentFill')}
            </Button>
            <Dropdown
              label={t('editor.selCopyTo')}
              cierraAlElegir
              trigger={(props) => (
                <Button
                  {...props}
                  variant="secondary"
                  size="sm"
                  trailingIcon={<Icon name="chevronDown" />}
                >
                  {t('editor.selCopyTo')}
                </Button>
              )}
            >
              {SACAR.map(({ rotulo, hueco }) => (
                <MenuItem
                  key={rotulo}
                  disabled={esToda(seleccion)}
                  onClick={() => {
                    m.copiarSeleccion(hueco);
                    alPonerCapa();
                  }}
                >
                  {t(rotulo)}
                </MenuItem>
              ))}
              <MenuItem onClick={alCopiar}>{t('editor.selClipboard')}</MenuItem>
            </Dropdown>
            <ALaMascara {...comunes} de={seleccion} />
          </div>
          <Grupo rotulo={t('editor.selEdit')} abierto>
            <Mandos
              t={t}
              locale={locale}
              prefijo="seleccion"
              // Lo de mirar la foto sin capas se pone solo, al pasar a una.
              mandos={mandosDeAfinar(seleccion).filter((x) => !('p' in x) || x.p !== 'original')}
              de={seleccion}
              alCambiar={(params, clave) =>
                s.dejar(conMandos(seleccion, params), `seleccion:${clave}`)
              }
            />
          </Grupo>
          {tx ? (
            <Grupo rotulo={t('editor.selMove')}>
              <div>
                <Opcion
                  puesta={s.moviendo}
                  alPulsar={() => {
                    m.usar('mover');
                    s.setMoviendo(!s.moviendo);
                  }}
                >
                  {t('editor.selHandles')}
                </Opcion>
              </div>
              <Mandos
                t={t}
                locale={locale}
                prefijo="seleccion-sitio"
                mandos={MANDOS_DE_SITIO}
                de={{ params: seleccion.sitio ?? sinMover(tx.ow, tx.oh) }}
                alCambiar={conSitio}
              />
            </Grupo>
          ) : null}
        </>
      ) : (
        <p class="text-text-muted text-sm">{t('editor.selEmpty')}</p>
      )}
      {comunes.h.deFrente ? null : <Guardadas {...comunes} />}
    </>
  );
}

/** Lo seleccionado, en una capa: con lo que queda donde estaba. */
const SACAR = [
  { rotulo: 'editor.selCopy', hueco: 0 },
  { rotulo: 'editor.selCut', hueco: 2 },
] as const;

const PISTA: Record<DeSeleccionar, Clave> = {
  marco: 'editor.marqueeHint',
  lazo: 'editor.lassoHint',
  varita: 'editor.wandHint',
  brocha: 'editor.selBrushHint',
  objeto: 'editor.selObjectHint',
};
const ROTULO_DE: Record<DeSeleccionar, Clave> = {
  marco: 'editor.marquee',
  lazo: 'editor.lasso',
  varita: 'editor.wand',
  brocha: 'editor.selBrush',
  objeto: 'editor.selObject',
};
const ICONO_DE_MODO: Record<ModoDeSeleccion, IconName> = {
  nueva: 'selNueva',
  sumar: 'selSumar',
  restar: 'selRestar',
  cortar: 'selCortar',
};

/** Cómo se usa la herramienta que está puesta, y sus mandos. */
function OpcionesDeSeleccionar({
  t,
  locale,
  m,
  que,
}: Comunes & { que: DeSeleccionar }): JSX.Element {
  const { op, con } = m.seleccion;
  const opciones = (de: Record<string, Clave>) =>
    Object.entries(de).map(([valor, x]) => ({ valor, rotulo: t(x) }));
  const conBorde = que !== 'brocha' || op.brocha === 'seleccionar';
  return (
    <div
      role="group"
      aria-label={t(ROTULO_DE[que])}
      class="bg-bg-subtle flex flex-col gap-3 rounded-md p-3"
    >
      <p class="text-sm font-semibold">{t(ROTULO_DE[que])}</p>
      <p class="text-text-muted -mt-2 text-xs">
        {t(que === 'lazo' && op.lazo !== 'libre' ? 'editor.lassoClickHint' : PISTA[que])}
      </p>
      {conBorde ? (
        <SegmentedControl
          aria-label={t('editor.maskOperation')}
          size="sm"
          soloIcono
          valor={op.modo}
          opciones={MODOS_DE_SELECCION.map((x) => ({
            valor: x,
            rotulo: t(ROTULO_MODO[x]),
            icono: ICONO_DE_MODO[x],
          }))}
          onChange={(modo) => con({ modo })}
        />
      ) : null}
      {que === 'marco' ? (
        <>
          <Lista
            rotulo={t('editor.shape')}
            valor={op.forma}
            opciones={opciones(MARCOS)}
            alCambiar={(x) => con({ forma: x as FormaDeMarco })}
          />
          {op.forma === 'rectangulo' || op.forma === 'elipse' ? (
            <div class="flex flex-wrap gap-1">
              <Opcion puesta={op.cuadrada} alPulsar={() => con({ cuadrada: !op.cuadrada })}>
                1:1
              </Opcion>
              <Opcion puesta={op.centrada} alPulsar={() => con({ centrada: !op.centrada })}>
                {t('editor.fromCenter')}
              </Opcion>
            </div>
          ) : null}
        </>
      ) : null}
      {que === 'lazo' ? (
        <Lista
          rotulo={t('editor.mode')}
          valor={op.lazo}
          opciones={opciones(LAZOS)}
          alCambiar={(x) => con({ lazo: x as Lazo })}
        />
      ) : null}
      {que === 'varita' ? (
        <>
          <Deslizador
            id="herramienta-tolerancia"
            rotulo={t('editor.tolerance')}
            valor={op.tolerancia}
            limites={[0.01, 0.6]}
            paso={0.01}
            escrito={escribir(locale, op.tolerancia, 'porciento')}
            alCambiar={(tolerancia) => con({ tolerancia })}
          />
          <div>
            <Opcion puesta={op.unida} alPulsar={() => con({ unida: !op.unida })}>
              {t('editor.contiguous')}
            </Opcion>
          </div>
          {op.unida ? null : (
            <Lista
              rotulo={t('editor.colorModel')}
              valor={String(op.modelo)}
              opciones={MODELOS_DE_MUESTRA.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
              alCambiar={(x) => con({ modelo: Number(x) })}
            />
          )}
        </>
      ) : null}
      {que === 'brocha' ? (
        <>
          <Lista
            rotulo={t('editor.mode')}
            valor={op.brocha}
            opciones={opciones(BROCHAS)}
            alCambiar={(x) => con({ brocha: x as Brocha })}
          />
          {op.brocha === 'seleccionar' ? (
            <div>
              <Opcion puesta={op.bordes} alPulsar={() => con({ bordes: !op.bordes })}>
                {t('editor.snapEdges')}
              </Opcion>
            </div>
          ) : null}
          <Deslizador
            id="herramienta-radio"
            rotulo={t('editor.size')}
            valor={Math.sqrt(m.radio)}
            limites={[0.04, 0.45]}
            paso={0.005}
            escrito={escribir(locale, m.radio, 'porciento')}
            alCambiar={(x) => m.setRadio(redondeado(x * x))}
          />
        </>
      ) : null}
      {que === 'objeto' ? (
        <Button variant="secondary" size="sm" onClick={m.seleccion.alSujeto}>
          {t('editor.selSubject')}
        </Button>
      ) : null}
      {conBorde ? (
        <Deslizador
          id="herramienta-difuminado"
          rotulo={t('editor.softness')}
          valor={op.difuminado}
          limites={[0, 1]}
          paso={0.01}
          escrito={escribir(locale, op.difuminado, 'porciento')}
          alCambiar={(difuminado) => con({ difuminado })}
        />
      ) : null}
    </div>
  );
}

/** Lo que se puede coger de una vez. */
function Seleccionar({ t, m, h }: Comunes): JSX.Element {
  const s = m.seleccion;
  const { capa } = m;
  // Una silueta dentro de otra gasta hondura para nada: la capa, sin su máscara, ya es su forma.
  const silueta = (luz: number): Mascara => ({
    tipo: 'silueta',
    pasos: [capa!],
    params: { luz },
  });
  return (
    <Dropdown
      label={t('editor.select')}
      cierraAlElegir
      trigger={(props) => (
        <Button {...props} variant="secondary" size="sm" trailingIcon={<Icon name="chevronDown" />}>
          {t('editor.select')}
        </Button>
      )}
    >
      <MenuItem onClick={() => h.seleccionar(TODA)}>{t('editor.selAll')}</MenuItem>
      <MenuItem disabled={!s.sePuedeVolver} onClick={s.volver}>
        {t('editor.selAgain')}
      </MenuItem>
      <MenuItem onClick={s.alSujeto}>{t('editor.selSubject')}</MenuItem>
      {capa && esCapa(capa) ? (
        <GrupoDeMenu rotulo={t('editor.selLayer')}>
          {esContenido(capa) ? (
            <>
              <MenuItem onClick={() => s.poner(silueta(0))}>{t('editor.selLayerShape')}</MenuItem>
              <MenuItem onClick={() => s.poner(silueta(1))}>{t('editor.selLayerLight')}</MenuItem>
            </>
          ) : null}
          <MenuItem disabled={!capa.mascara} onClick={() => s.poner(capa.mascara!)}>
            {t('editor.mask')}
          </MenuItem>
        </GrupoDeMenu>
      ) : null}
      {DE_UNA_VEZ.map(({ rotulo, opciones }) => (
        <GrupoDeMenu key={rotulo} rotulo={t(rotulo)}>
          {opciones.map((x) => (
            <MenuItem key={x.rotulo} onClick={() => s.poner(x.mascara)}>
              {t(x.rotulo)}
            </MenuItem>
          ))}
        </GrupoDeMenu>
      ))}
    </Dropdown>
  );
}

/** Lo seleccionado, como máscara de la capa elegida o junto con la que tenga. */
function ALaMascara({ t, m, alAvisar, h, de }: Comunes & { de: Mascara }): JSX.Element | null {
  const { capa, elegida } = m;
  if (!capa || elegida === null || !esCapa(capa)) return null;
  const poner = (modo: ModoDeSeleccion) => {
    const mascara = junta(capa.mascara, comoMascara(de), modo);
    const { mascara: _, ...sin } = capa;
    const nueva: Paso = mascara ? { ...sin, mascara } : sin;
    if (cabeCon(h.receta, nueva)) m.conCapa(() => nueva);
    else alAvisar(t('editor.tooManyPoints'));
  };
  return (
    <Dropdown
      label={t('editor.selToMask')}
      cierraAlElegir
      trigger={(props) => (
        <Button {...props} variant="secondary" size="sm" trailingIcon={<Icon name="chevronDown" />}>
          {t('editor.selToMask')}
        </Button>
      )}
    >
      {MODOS_DE_SELECCION.map((x) => (
        <MenuItem
          key={x}
          disabled={x !== 'nueva' && !capa.mascara}
          icon={<Icon name={ICONO_DE_MODO[x]} size={16} />}
          onClick={() => poner(x)}
        >
          {t(ROTULO_MODO[x])}
        </MenuItem>
      ))}
    </Dropdown>
  );
}

/** ¿Vale la receta con esa capa además? Lo que no cabe es de la máscara, y no de dónde va. */
const cabeCon = (r: Receta, p: Paso): boolean =>
  validaReceta({ ...r, pasos: [...r.pasos, p] }) === null;

/** Las que se quedan con la foto, para otro día. */
function Guardadas({ t, h, m, alAvisar }: Comunes): JSX.Element {
  const fichero = useRef<HTMLInputElement>(null);
  const { preguntar, dialogo } = usePrompt();
  const s = m.seleccion;
  const { seleccion } = s;
  const { selecciones = [] } = h.receta;
  const pedirNombre = async (titulo: Clave, valor = '') => {
    const nombre = await preguntar({
      titulo: t(titulo),
      mensaje: t('editor.selName'),
      valor,
      permitirVacio: false,
    });
    return nombreLimpio(nombre ?? '');
  };
  const cambiar = (como: (r: Receta) => Receta) => {
    if (validaReceta(como(h.receta)) === null) h.cambiar(como);
    else alAvisar(t('editor.tooManyPoints'));
  };
  const guardar = async () => {
    const nombre = await pedirNombre('editor.selSave');
    if (nombre) cambiar((r) => conGuardada(r, nombre, seleccion!));
  };
  return (
    <Grupo rotulo={t('editor.selSaved')} abierto={selecciones.length > 0}>
      {selecciones.length > 0 ? (
        <ul class="border-border-subtle divide-border-subtle divide-y rounded-md border">
          {selecciones.map(({ nombre, mascara }) => (
            <li key={nombre} class="flex items-center gap-1 px-1">
              <button
                type="button"
                class="sytue-focus-ring min-w-0 flex-1 truncate rounded-sm py-1.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
                aria-label={t('editor.selLoad', { name: nombre })}
                onClick={() => s.poner(mascara)}
              >
                {nombre}
              </button>
              <Dropdown
                label={nombre}
                align="end"
                cierraAlElegir
                trigger={(props) => (
                  <IconButton {...props} size="sm" label={t('editor.selMore', { name: nombre })}>
                    <Icon name="ellipsis" size={16} />
                  </IconButton>
                )}
              >
                {MODOS_DE_SELECCION.map((x) => (
                  <MenuItem
                    key={x}
                    icon={<Icon name={ICONO_DE_MODO[x]} size={16} />}
                    onClick={() => s.poner(mascara, x)}
                  >
                    {t(ROTULO_MODO[x])}
                  </MenuItem>
                ))}
                <MenuItem
                  icon={<Icon name="pen" size={16} />}
                  onClick={() =>
                    void pedirNombre('editor.layerRename', nombre).then((a) => {
                      if (a) cambiar((r) => renombrada(r, nombre, a));
                    })
                  }
                >
                  {t('editor.layerRename')}
                </MenuItem>
                <MenuItem
                  icon={<Icon name="download" size={16} />}
                  onClick={() =>
                    descargarBlob(
                      new Blob([enFichero(nombre, mascara)], { type: 'application/json' }),
                      `${nombre}.json`,
                    )
                  }
                >
                  {t('editor.selExport')}
                </MenuItem>
                <MenuItem
                  danger
                  icon={<Icon name="trash" size={16} />}
                  onClick={() => cambiar((r) => sinGuardada(r, nombre))}
                >
                  {t('editor.selDelete')}
                </MenuItem>
              </Dropdown>
            </li>
          ))}
        </ul>
      ) : null}
      <div class="flex flex-wrap gap-2">
        <Button variant="secondary" size="sm" disabled={!seleccion} onClick={() => void guardar()}>
          {t('editor.selSave')}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => fichero.current?.click()}>
          {t('editor.selImport')}
        </Button>
      </div>
      <input
        ref={fichero}
        type="file"
        accept=".json"
        aria-label={t('editor.selImport')}
        class="hidden"
        onChange={(e) => {
          const suyo = e.currentTarget.files?.[0];
          e.currentTarget.value = '';
          void suyo?.text().then((texto) => {
            const k = deFichero(texto);
            alAvisar(k ? '' : t('editor.selBad'));
            if (k) s.poner(k);
          });
        }}
      />
      {dialogo}
    </Grupo>
  );
}
