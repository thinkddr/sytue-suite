/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los botones de una malla, de una perspectiva y de una vista: lo que no se hace arrastrando.
 */
import type { ComponentChildren, JSX } from 'preact';
import { Button, Icon, IconButton, SegmentedControl } from '@sytue/ui';
import { nudosDe } from '../editor/deformar.js';
import type { Paso } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { Opcion } from './Campos.js';
import type { FormaViva } from './useForma.js';

interface Suyos {
  t: T;
  f: FormaViva;
  capa: Paso;
}

export function MandosDeForma({
  alEditar,
  ...de
}: Suyos & { alEditar?: (() => void) | null }): JSX.Element | null {
  switch (de.capa.tipo) {
    case 'malla':
      return <DeMalla {...de} />;
    case 'planos':
      return <DePlanos {...de} />;
    case 'proyeccion':
      return <DeVista {...de} alEditar={alEditar} />;
    default:
      return null;
  }
}

const Fila = ({ children }: { children: ComponentChildren }): JSX.Element => (
  <div class="flex flex-wrap items-center gap-1">{children}</div>
);

const Boton = ({
  rotulo,
  ...de
}: {
  rotulo: string;
  onClick: () => void;
  disabled?: boolean;
}): JSX.Element => (
  <Button variant="ghost" size="sm" {...de}>
    {rotulo}
  </Button>
);

/** Qué se mueve al arrastrar: la foto, o solo por dónde se coge. */
function QueSeMueve({ t, f }: Pick<Suyos, 't' | 'f'>): JSX.Element {
  return (
    <>
      <SegmentedControl
        aria-label={t('editor.dragMoves')}
        size="sm"
        rejilla={2}
        valor={f.fuente ? 'origen' : 'destino'}
        opciones={[
          { valor: 'destino', rotulo: t('editor.dragPhoto') },
          { valor: 'origen', rotulo: t('editor.dragGrid') },
        ]}
        onChange={(x) => f.setFuente(x === 'origen')}
      />
      {f.fuente ? <p class="text-text-muted text-xs">{t('editor.dragGridHint')}</p> : null}
    </>
  );
}

function DeMalla({ t, f, capa }: Suyos): JSX.Element {
  const { columnas = 2, filas = 2 } = capa.params ?? {};
  const nudos = nudosDe(capa);
  const deDentro = (n: number) =>
    (n % columnas > 0 && n % columnas < columnas - 1) ||
    (n >= columnas && n < columnas * (filas - 1));
  const agudos = f.cuales.length > 0 && f.cuales.every((n) => nudos[n]!.agudo);
  return (
    <>
      <p class="text-text-muted text-xs">{t('editor.meshHint')}</p>
      <QueSeMueve t={t} f={f} />
      <Fila>
        <Opcion puesta={f.ver} alPulsar={() => f.setVer(!f.ver)}>
          {t('editor.meshShow')}
        </Opcion>
        <Boton
          rotulo={t('editor.meshColumn')}
          onClick={() => f.ordenar({ que: 'partir', filas: false })}
        />
        <Boton
          rotulo={t('editor.meshRow')}
          onClick={() => f.ordenar({ que: 'partir', filas: true })}
        />
      </Fila>
      <Fila>
        <Opcion
          puesta={agudos}
          alPulsar={() => {
            if (f.cuales.length > 0) f.ordenar({ que: 'agudo', cuales: f.cuales, agudo: !agudos });
          }}
        >
          {t('editor.meshSharp')}
        </Opcion>
        <Boton
          rotulo={t('editor.meshDelete')}
          disabled={!f.cuales.some(deDentro)}
          onClick={() => {
            f.ordenar({ que: 'quitar', cuales: f.cuales });
            f.setCuales([]);
          }}
        />
      </Fila>
      <DeSiempre t={t} f={f} />
    </>
  );
}

function DeSiempre({ t, f }: Pick<Suyos, 't' | 'f'>): JSX.Element {
  return (
    <Fila>
      <Boton rotulo={t('editor.formSync')} onClick={() => f.ordenar({ que: 'igualar' })} />
      <Boton rotulo={t('editor.formReset')} onClick={() => f.ordenar({ que: 'reiniciar' })} />
    </Fila>
  );
}

function VerEIman({ t, f }: Pick<Suyos, 't' | 'f'>): JSX.Element {
  return (
    <Fila>
      <Opcion puesta={f.ver} alPulsar={() => f.setVer(!f.ver)}>
        {t('editor.gridShow')}
      </Opcion>
      <Opcion puesta={f.iman} alPulsar={() => f.setIman(!f.iman)}>
        {t('editor.frameSnap')}
      </Opcion>
    </Fila>
  );
}

function DePlanos({ t, f, capa }: Suyos): JSX.Element {
  return (
    <>
      <p class="text-text-muted text-xs">{t('editor.planesHint')}</p>
      <SegmentedControl
        aria-label={t('editor.planes')}
        size="sm"
        rejilla={2}
        valor={String(capa.params!.caras)}
        opciones={[
          { valor: '1', rotulo: t('editor.onePlane') },
          { valor: '2', rotulo: t('editor.twoPlanes') },
        ]}
        onChange={(x) => f.ordenar({ que: 'caras', caras: Number(x) })}
      />
      <QueSeMueve t={t} f={f} />
      <VerEIman t={t} f={f} />
      <Fila>
        {([-1, 1] as const).map((cuartos) => (
          <IconButton
            key={cuartos}
            label={t(cuartos < 0 ? 'editor.rotateLeft' : 'editor.rotate')}
            onClick={() => f.ordenar({ que: 'girar', cuartos })}
          >
            <Icon name={cuartos < 0 ? 'rotateLeft' : 'rotate'} />
          </IconButton>
        ))}
        {(['h', 'v'] as const).map((eje) => (
          <IconButton
            key={eje}
            label={t(eje === 'h' ? 'editor.flipH' : 'editor.flipV')}
            onClick={() => f.ordenar({ que: 'espejar', eje })}
          >
            <Icon name={eje === 'h' ? 'flipH' : 'flipV'} />
          </IconButton>
        ))}
      </Fila>
      <DeSiempre t={t} f={f} />
    </>
  );
}

function DeVista({
  t,
  f,
  capa,
  alEditar,
}: Suyos & { alEditar?: (() => void) | null | undefined }): JSX.Element {
  const plana = capa.params!.modo !== 1;
  return (
    <>
      <p class="text-text-muted text-xs">{t(plana ? 'editor.flatHint' : 'editor.view360Hint')}</p>
      <div>
        <Button
          variant="secondary"
          size="sm"
          leadingIcon={<Icon name="pen" />}
          disabled={!alEditar}
          onClick={() => alEditar?.()}
        >
          {t('editor.editFlat')}
        </Button>
      </div>
      {plana ? (
        <>
          <VerEIman t={t} f={f} />
          <Fila>
            <Boton rotulo={t('editor.formReset')} onClick={() => f.ordenar({ que: 'reiniciar' })} />
          </Fila>
        </>
      ) : null}
    </>
  );
}
