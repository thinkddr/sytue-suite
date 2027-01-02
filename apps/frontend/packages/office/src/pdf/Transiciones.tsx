/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Transiciones al presentar»: cómo entran unas páginas, o todas, y cuánto se quedan antes de
 * pasar solas. Sale con lo de la página que se mira. Fyne: `transiciones.go`.
 */
import { useId, useState } from 'preact/hooks';
import { InlineHelp } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { Contenido, Transicion } from './api';
import {
  CAMPO,
  CampoDePaginas,
  DialogoDePaginas,
  Etiquetado,
  useAplicarYCerrar,
} from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { menosMovimiento } from './efectosDePagina';

const NOMBRES: readonly [string, DocsKey][] = [
  ['Fade', 'slides.trans.fade'],
  ['Wipe', 'pdf.trans.wipe'],
  ['Push', 'pdf.trans.push'],
  ['Cover', 'pdf.trans.cover'],
  ['Uncover', 'pdf.trans.uncover'],
  ['Fly', 'slides.effect.fly'],
  ['Split', 'pdf.trans.split'],
  ['Box', 'pdf.trans.box'],
  ['Blinds', 'pdf.trans.blinds'],
  ['Dissolve', 'pdf.trans.dissolve'],
  ['Glitter', 'pdf.trans.glitter'],
];

const hacia = (...grados: number[]): Transicion[] => grados.map((g) => ({ grados: g }));

/** Lo que da a elegir la norma en cada estilo. */
const DIRECCIONES: Record<string, Transicion[]> = {
  Wipe: hacia(0, 180, 270, 90),
  Push: hacia(0, 270),
  Cover: hacia(0, 270),
  Uncover: hacia(0, 270),
  Glitter: hacia(0, 270, 315),
  Fly: hacia(0, 270).flatMap((d) => [d, { ...d, hacia_fuera: true }]),
  Split: [false, true].flatMap((vertical) =>
    [false, true].map((hacia_fuera) => ({ vertical, hacia_fuera })),
  ),
  Box: [{ hacia_fuera: false }, { hacia_fuera: true }],
  Blinds: [{ vertical: false }, { vertical: true }],
};

const GRADOS: Record<number, DocsKey> = {
  0: 'pdf.trans.right',
  90: 'pdf.trans.up',
  180: 'pdf.trans.left',
  270: 'pdf.trans.down',
  315: 'pdf.trans.diagonal',
};

/** «Volar» puede no ir a ningún sitio y solo cambiar de tamaño: no se ofrece, pero se respeta. */
const direccionesDe = (estilo: string, de: Transicion): Transicion[] => [
  ...(DIRECCIONES[estilo] ?? []),
  ...(estilo === 'Fly' && de.grados === -1
    ? [{ grados: -1, hacia_fuera: de.hacia_fuera ?? false }]
    : []),
];

const mismaDireccion = (a: Transicion, b: Transicion): boolean =>
  !a.vertical === !b.vertical &&
  !a.hacia_fuera === !b.hacia_fuera &&
  (a.grados ?? 0) === (b.grados ?? 0);

export function Transiciones({
  t,
  contenido,
  paginaActual,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  contenido: Contenido;
  paginaActual: number;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const de = contenido.paginas[paginaActual - 1]?.transicion ?? {};
  const [cuales, setCuales] = useState('');
  const [estilo, setEstilo] = useState(de.estilo ?? '');
  const [direccion, setDireccion] = useState(() =>
    Math.max(
      0,
      direccionesDe(de.estilo ?? '', de).findIndex((d) => mismaDireccion(d, de)),
    ),
  );
  const [segundos, setSegundos] = useState(String(de.segundos ?? 1));
  const [espera, setEspera] = useState(de.espera ? String(de.espera) : '');
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  const direcciones = direccionesDe(estilo, de);
  const nota = useId();

  const comoVa = (d: Transicion): string => {
    const claves: (DocsKey | undefined)[] = [
      d.vertical === undefined
        ? undefined
        : d.vertical
          ? 'pdf.trans.vertical'
          : 'pdf.trans.horizontal',
      GRADOS[d.grados ?? -1],
      d.hacia_fuera === undefined ? undefined : d.hacia_fuera ? 'pdf.trans.out' : 'pdf.trans.in',
    ];
    return claves.flatMap((c) => (c ? [t(c)] : [])).join(' · ');
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.trans.title')}
      fallo={fallo}
      apagado={trabajando}
      onCerrar={onCerrar}
      onEnviar={() =>
        void aplicar(
          {
            op: 'transiciones',
            campos: { paginas: cuales.trim() },
            datos: {
              ...(estilo ? { estilo, segundos: Number(segundos), ...direcciones[direccion] } : {}),
              ...(de.escala ? { escala: de.escala } : {}), // solo cuenta en «Volar»
              espera: Number(espera),
            },
          },
          t('pdf.trans.saved'),
        )
      }
    >
      <CampoDePaginas
        t={t}
        total={contenido.total}
        hojas={contenido.paginas}
        valor={cuales}
        onValor={setCuales}
      />
      <Etiquetado rotulo={t('pdf.labels.style')}>
        <select
          value={estilo}
          onChange={(e) => {
            setEstilo(e.currentTarget.value);
            setDireccion(0);
          }}
          class={CAMPO}
        >
          <option value="">{t('slides.trans.none')}</option>
          {NOMBRES.map(([id, clave]) => (
            <option key={id} value={id}>
              {t(clave)}
            </option>
          ))}
        </select>
      </Etiquetado>
      {direcciones.length > 0 && (
        <Etiquetado rotulo={t('pdf.trans.direction')}>
          <select
            value={String(direccion)}
            onChange={(e) => setDireccion(Number(e.currentTarget.value))}
            class={CAMPO}
          >
            {direcciones.map((d, i) => (
              <option key={comoVa(d)} value={String(i)}>
                {comoVa(d)}
              </option>
            ))}
          </select>
        </Etiquetado>
      )}
      <div class="flex flex-wrap gap-3">
        {estilo !== '' && (
          <Etiquetado rotulo={t('slides.transition.duration')} class="min-w-32 flex-1">
            <input
              type="number"
              required
              min={0.1}
              max={60}
              step="any"
              value={segundos}
              onInput={(e) => setSegundos(e.currentTarget.value)}
              class={CAMPO}
            />
          </Etiquetado>
        )}
        <Etiquetado rotulo={t('slides.advance')} class="min-w-32 flex-1">
          <input
            type="number"
            min={0}
            max={86400}
            step="any"
            aria-describedby={nota}
            value={espera}
            onInput={(e) => setEspera(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
        <p id={nota} class="text-text-subtle text-2xs m-0 -mt-2 w-full">
          {t('pdf.trans.advance.hint')}
        </p>
      </div>
      {menosMovimiento() && <InlineHelp>{t('pdf.trans.reduced')}</InlineHelp>}
    </DialogoDePaginas>
  );
}
