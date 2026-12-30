/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de una forma: los de su figura, los de sus dos tintas y los de su línea. Valen para una que ya
 * está en la foto y para la que se va a dibujar. Cuáles son lo dice `editor/catalogo-formas.ts`.
 */
import type { JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { Button } from '@sytue/ui';
import {
  deOficioDeForma,
  FORMAS,
  gruposDeForma,
  type FormaNueva,
} from '../editor/catalogo-formas.js';
import type { Mando } from '../editor/catalogo.js';
import type { Paso } from '../editor/receta.js';
import { accionPuesta, conAccion, conFigura, conLoSuyo, cualEs } from '../editor/trazando.js';
import type { T } from '../i18n/index.js';
import { Grupo } from './Campos.js';
import { CampoDeQR } from './CampoDeQR.js';
import { CurvaEditable, iguales } from './CurvaEditable.js';
import { Mandos } from './Mandos.js';
import { decirLargo } from './medida.js';
import { SelectorDeFigura } from './SelectorDeFigura.js';
import type { AyudasVivas } from './useAyudas.js';

/** A dónde vuelven con un doble clic los que no son de la figura. */
const SITIO: Record<string, number> = { x: 0.5, y: 0.5, ancho: 0.4 };

export function MandosDeFigura({
  t,
  locale,
  paso,
  a,
  alCambiar,
  alFallar,
  alMedir,
  dentro = false,
}: {
  t: T;
  locale: Locale;
  paso: Paso;
  a: AyudasVivas;
  alCambiar: (como: (p: Paso) => Paso, clave?: string) => void;
  alFallar: () => void;
  /** Abre lo que mide, escrito. Sin él, todavía no está dibujada. */
  alMedir?: () => void;
  /** Es una de las de una forma compuesta. */
  dentro?: boolean;
}): JSX.Element {
  const cual = cualEs(paso);
  const { params: suyos }: FormaNueva = FORMAS[cual ?? 'linea'];
  const lado = Math.max(...a.hoja);
  const otros = (mando: Mando) => {
    if (mando.que === 'qr') {
      return (
        <CampoDeQR
          {...{ t, alFallar }}
          texto={paso.texto ?? ''}
          nivel={paso.params?.nivel ?? 0}
          alEscribir={(texto) => alCambiar((p) => ({ ...p, texto }), 'qr')}
        />
      );
    }
    if (mando.que !== 'curva') return null;
    const { plana = [] } = mando;
    return (
      <CurvaEditable
        t={t}
        rotulo={t('editor.linePressure')}
        puntos={paso.puntos ?? plana}
        alCambiar={(puntos, clave) =>
          alCambiar(
            ({ puntos: _, ...p }) => (iguales(puntos, plana) ? p : { ...p, puntos }),
            clave && `linea:${clave}`,
          )
        }
      />
    );
  };
  return (
    <>
      {gruposDeForma(paso, dentro).map(({ rotulo, deSitio, mandos }, i) => {
        const suyas = alMedir ? mandos : mandos.filter((m) => m.que !== 'qr');
        if (deSitio && !alMedir) return null;
        const suyo = (
          <Mandos
            key={rotulo ?? i}
            t={t}
            locale={locale}
            prefijo="figura"
            mandos={suyas}
            de={paso}
            siFalta={deOficioDeForma}
            neutroDe={(p) => SITIO[p] ?? suyos[p] ?? deOficioDeForma(p)}
            enLargo={(v) => decirLargo(locale, a, v * lado)}
            puestaDe={(x) => accionPuesta(paso, x)}
            alCambiar={(nuevos, clave) => alCambiar((p) => conLoSuyo(p, nuevos), clave)}
            alAccion={(x) => alCambiar((p) => conAccion(p, x))}
            alDegradado={(paradas, _, clave, de = 'paradas') =>
              alCambiar((p) => ({ ...p, [de]: paradas.flat() }), clave && `${de}:${clave}`)
            }
            otros={otros}
          />
        );
        return rotulo ? (
          <Grupo key={rotulo} rotulo={t(rotulo)}>
            {suyo}
            {deSitio ? (
              <Button variant="secondary" size="sm" class="self-start" onClick={alMedir}>
                {t('editor.shapeExact')}
              </Button>
            ) : null}
          </Grupo>
        ) : (
          suyo
        );
      })}
      {alMedir ? (
        <Grupo rotulo={t('editor.convertTo')}>
          <SelectorDeFigura
            t={t}
            elegida={cual}
            alElegir={(f) => alCambiar((p) => conFigura(p, f))}
          />
        </Grupo>
      ) : null}
    </>
  );
}
