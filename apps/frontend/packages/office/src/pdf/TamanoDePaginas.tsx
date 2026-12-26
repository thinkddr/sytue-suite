/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Tamaño de las páginas»: pasarlas a otro papel, con el contenido ampliado, reducido o como
 * está. Va a una copia. Fyne: `tamanopaginas.go`.
 */
import { Button } from '@sytue/ui';
import { useState } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import type { Pagina } from './api';
import { CAMPO, CampoDePaginas, Etiquetado, usePaso } from './camposDeDialogo';
import { ROTULOS_DE_POSICION } from './OpcionesDeCapa';
import type { Aplicar } from './Paneles';
import { PAPELES, PUNTOS_POR_MM, TOPE_DE_PAGINAS, type Papel } from './visor';

export interface Tamano {
  papel: Papel | 'primera' | 'medida';
  /** En milímetros, si es a medida. */
  ancho: string;
  alto: string;
  orientacion: '' | 'vertical' | 'horizontal';
  contenido: 'ajustar' | 'reducir' | 'igual';
  margen: string;
  posicion: string;
  paginas: string;
}

export const TAMANO: Tamano = {
  papel: 'a4',
  ancho: '210',
  alto: '297',
  orientacion: '',
  contenido: 'ajustar',
  margen: '0',
  posicion: '',
  paginas: '',
};

/** Lo escrito en milímetros, en puntos y hasta la milésima. */
const enPuntos = (mm: string): number => Math.round(Number(mm) * PUNTOS_POR_MM * 1000) / 1000;

/** La hoja elegida, en puntos. */
function hoja(o: Tamano, primera: Pagina | undefined): readonly [number, number] {
  if (o.papel === 'medida') return [enPuntos(o.ancho), enPuntos(o.alto)];
  return o.papel === 'primera' ? [primera?.ancho ?? 0, primera?.alto ?? 0] : PAPELES[o.papel];
}

/** Los campos que entiende el motor (`TamanoDePagina`). */
export function camposDelTamano(o: Tamano, primera: Pagina | undefined): Record<string, string> {
  return {
    papel: hoja(o, primera).join(','),
    contenido: o.contenido,
    ...(o.orientacion ? { orientacion: o.orientacion } : {}),
    ...(Number(o.margen) > 0 ? { margen: String(enPuntos(o.margen)) } : {}),
    ...(o.posicion ? { posicion: o.posicion } : {}),
    ...(o.paginas.trim() ? { paginas: o.paginas.trim() } : {}),
  };
}

const enMilimetros = (puntos: number): string =>
  String(Math.round((puntos / PUNTOS_POR_MM) * 100) / 100);

/** Al revés: lo elegido, de los campos que dejó. */
export function tamanoDe(campos: Record<string, string>): Tamano {
  const { papel, margen, ...resto } = campos;
  if (!papel) return TAMANO;
  const [ancho = 0, alto = 0] = papel.split(',').map(Number);
  const suyo = (Object.keys(PAPELES) as Papel[]).find((k) => PAPELES[k].join() === papel);
  return {
    ...TAMANO,
    ...resto,
    papel: suyo ?? 'medida',
    ancho: enMilimetros(ancho),
    alto: enMilimetros(alto),
    margen: enMilimetros(Number(margen ?? 0)),
  };
}

const PAPEL: readonly (readonly [Tamano['papel'], DocsKey | null])[] = [
  ['a4', 'layout.size.a4'],
  ['a3', null],
  ['a5', null],
  ['carta', 'layout.size.letter'],
  ['legal', 'layout.size.legal'],
  ['primera', 'pdf.tools.size.first'],
  ['medida', 'pdf.tools.size.custom'],
];
const ORIENTACION: readonly (readonly [Tamano['orientacion'], DocsKey])[] = [
  ['', 'pdf.tools.size.each'],
  ['vertical', 'layout.orientation.portrait'],
  ['horizontal', 'layout.orientation.landscape'],
];
const CONTENIDO: readonly (readonly [Tamano['contenido'], DocsKey])[] = [
  ['ajustar', 'pdf.tools.size.fit'],
  ['reducir', 'pdf.tools.size.shrink'],
  ['igual', 'pdf.tools.size.keep'],
];
const POSICION: readonly (readonly [string, DocsKey])[] = [
  ['', 'image.align.center'],
  ...Object.entries(ROTULOS_DE_POSICION),
];

export function TamanoDePaginas({
  t,
  paginas,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  paginas: Pagina[];
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const suyos = usePaso()?.campos;
  const [o, setO] = useState(() => tamanoDe(suyos ?? {}));
  // Que quede algo de hoja entre los dos márgenes.
  const margenMaximo = Math.max(
    0,
    Math.floor(Math.min(...hoja(o, paginas[0])) / 2 / PUNTOS_POR_MM) - 1,
  );
  const poner = (algo: Partial<Tamano>) => setO((antes) => ({ ...antes, ...algo }));
  const elegir = <K extends 'papel' | 'orientacion' | 'contenido' | 'posicion'>(
    clave: K,
    rotulo: DocsKey,
    opciones: readonly (readonly [Tamano[K], DocsKey | null])[],
  ) => (
    <Etiquetado rotulo={t(rotulo)} class="min-w-32 flex-1">
      <select
        value={o[clave]}
        onChange={(e) => poner({ [clave]: e.currentTarget.value })}
        class={CAMPO}
      >
        {opciones.map(([valor, k]) => (
          <option key={valor} value={valor}>
            {k ? t(k) : valor.toUpperCase()}
          </option>
        ))}
      </select>
    </Etiquetado>
  );
  const milimetros = (
    clave: 'ancho' | 'alto' | 'margen',
    rotulo: DocsKey,
    min: number,
    max: number,
  ) => (
    <Etiquetado rotulo={t(rotulo)} class="min-w-24 flex-1">
      <input
        type="number"
        required
        min={min}
        max={max}
        step="any"
        value={o[clave]}
        onInput={(e) => poner({ [clave]: e.currentTarget.value })}
        class={CAMPO}
      />
    </Etiquetado>
  );
  return (
    <form
      class="border-border flex flex-col gap-2 border-t pt-4"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar(
          { op: 'tamano', campos: camposDelTamano(o, paginas[0]), sufijo: t('pdf.suffix.size') },
          '',
        );
      }}
    >
      <h3 class="text-text text-sm font-medium">{t('pdf.tools.size')}</h3>
      <p class="text-text-muted text-2xs">{t('pdf.tools.size.help')}</p>
      <div class="flex flex-wrap gap-3">
        {elegir(
          'papel',
          'pdf.poster.paper',
          // En una acción no se sabe cómo será la primera de cada documento.
          suyos ? PAPEL.filter(([papel]) => papel !== 'primera') : PAPEL,
        )}
        {elegir('orientacion', 'layout.orientation', ORIENTACION)}
      </div>
      {o.papel === 'medida' && (
        <div class="flex flex-wrap gap-3">
          {/* De una etiqueta a lo más que admite un PDF: 14 400 puntos. */}
          {milimetros('ancho', 'pdf.tools.size.width', 4, 5079)}
          {milimetros('alto', 'pdf.tools.size.height', 4, 5079)}
        </div>
      )}
      <div class="flex flex-wrap gap-3">
        {elegir('contenido', 'pdf.tools.size.content', CONTENIDO)}
        {elegir('posicion', 'pdf.dialog.firmar.posicion', POSICION)}
        {milimetros('margen', 'pdf.tools.size.margin', 0, margenMaximo)}
      </div>
      <CampoDePaginas
        t={t}
        total={suyos ? TOPE_DE_PAGINAS : paginas.length}
        hojas={paginas}
        valor={o.paginas}
        onValor={(v) => poner({ paginas: v })}
      />
      <Button size="sm" type="submit" variant="secondary" class="self-start" disabled={trabajando}>
        {t('pdf.tools.size.run')}
      </Button>
    </form>
  );
}
