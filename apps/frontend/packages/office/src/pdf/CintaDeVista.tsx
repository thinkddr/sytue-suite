/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los botones de la cinta que mandan sobre la vista (`vista.tsx`): cómo se lee, con qué se
 * dibuja y los diálogos de páginas. La cinta solo los monta en su grupo. Fyne: `cintavista.go`.
 */
import { cx, Icon } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { puedeCopiar, puedeImprimir, type Permisos } from './api';
import { BotonSimple, BotonTexto, type Herramienta } from './Barra';
import { SelectorDeFranja } from './Franja';
import { DIVISIONES, type Division } from './ventanas';
import type { ModoDeLectura } from './visor';
import { UNIDADES, type Unidad } from './reglas';
import { CAMPO_EN_PAGINA } from './cajaMovil';
import {
  CON_LINEA,
  ESTILOS,
  SE_RELLENAN,
  SE_RIZAN,
  type Estilo,
  type Trazo,
} from './trazoDeHerramienta';
import { AUMENTOS, MODOS_DE_LECTURA, useVista, type VistaPdf } from './vista';

export const DIVISION: Record<Division, DocsKey> = {
  '': 'pdf.view.split.none',
  lados: 'pdf.view.split.sides',
  altos: 'pdf.view.split.rows',
  cuatro: 'pdf.view.split.four',
};

export const PAPEL: Record<ModoDeLectura, DocsKey> = {
  normal: 'pdf.view.paper.normal',
  sepia: 'pdf.view.paper.sepia',
  noche: 'pdf.view.paper.night',
};

/** Volver a donde se estaba tras un salto, y otra vez adelante. */
export function BotonesDeRastro({ t }: { t: DocsT }) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <>
      <BotonSimple
        titulo={t('pdf.page.back')}
        onClick={() => vista.hacer('atras')}
        icono="undo"
        deshabilitado={vista.rastro.atras.length === 0}
      />
      <BotonSimple
        titulo={t('pdf.page.forward')}
        onClick={() => vista.hacer('adelante')}
        icono="redo"
        deshabilitado={vista.rastro.adelante.length === 0}
      />
    </>
  );
}

/** «Leer en una columna». En el teléfono va arriba, junto al del panel: la cinta se desliza. */
export function BotonDeColumna({ t, class: cls }: { t: DocsT; class: string }) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <button
      type="button"
      title={`${t('pdf.view.reflow')}. ${t('pdf.view.reflow.help')}`}
      aria-label={t('pdf.view.reflow')}
      aria-pressed={vista.columna}
      onClick={() => vista.hacer('columna')}
      class={cx(
        'sytue-focus-ring rounded-control text-text flex shrink-0 items-center justify-center',
        vista.columna ? 'bg-selected' : 'hover:bg-bg-subtle',
        cls,
      )}
    >
      <Icon name="menuShort" size={16} />
    </button>
  );
}

interface ConHerramienta {
  herramienta: Herramienta;
  onHerramienta: (h: Herramienta) => void;
}

export function girarLaVista(vista: VistaPdf, p: ConHerramienta): void {
  // Las herramientas miden sobre la hoja derecha; la de ampliar, no.
  if (p.herramienta !== 'ampliar') p.onHerramienta('mano');
  vista.girar((vista.giro + 90) % 360);
}

export function BotonesDeLectura({ t, ...conHerramienta }: { t: DocsT } & ConHerramienta) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <>
      <BotonDeColumna t={t} class="h-7 w-7 max-lg:hidden" />
      <BotonSimple
        titulo={t('pdf.view.rotate')}
        onClick={() => girarLaVista(vista, conHerramienta)}
        icono="rotate"
        deshabilitado={vista.columna}
      />
      <BotonSimple
        titulo={t('pdf.autoscroll')}
        activo={vista.bajada !== null}
        onClick={() => vista.setBajada(vista.bajada === null ? 1 : null)}
        icono="chevronDown"
      />
      <BotonSimple
        titulo={t('pdf.view.read')}
        onClick={() => vista.hacer('soloLaHoja')}
        icono="maximizar"
      />
      <BotonSimple
        titulo={t('slides.present')}
        onClick={() => vista.setPresentando(true)}
        icono="play"
      />
      <BotonSimple
        titulo={t(vista.sinComentarios ? 'comments.show' : 'comments.hide')}
        activo={vista.sinComentarios}
        onClick={() => vista.hacer('comentarios')}
        icono={vista.sinComentarios ? 'ojoOff' : 'ojo'}
        deshabilitado={vista.columna}
      />
      <SelectorDeFranja
        rotulo={t('pdf.view.paper')}
        ayuda={t('pdf.view.paper.help')}
        valor={vista.modo}
        opciones={MODOS_DE_LECTURA.map((m) => [m, t(PAPEL[m])] as const)}
        onValor={(m) => vista.ponerModo(m as ModoDeLectura)}
      />
      {/* En el teléfono no caben dos. */}
      <span class="flex shrink-0 max-md:hidden" data-division>
        <SelectorDeFranja
          rotulo={t('pdf.view.split')}
          ayuda={t('pdf.view.split.help')}
          valor={vista.ventanas.division}
          opciones={DIVISIONES.map((d) => [d, t(DIVISION[d])] as const)}
          onValor={(d) => vista.ventanas.dividir(d as Division)}
        />
      </span>
    </>
  );
}

/** Ponerla y, puesta, cuánto amplía. */
export function BotonesDeLupa({ t }: { t: DocsT }) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <>
      <BotonSimple
        titulo={t('pdf.loupe')}
        activo={vista.lupa && !vista.columna}
        onClick={() => vista.setLupa(!vista.lupa)}
        icono="lupa"
        deshabilitado={vista.columna}
      />
      {vista.lupa && !vista.columna && (
        <SelectorDeFranja
          rotulo={t('pdf.loupe.zoom')}
          valor={String(vista.aumento)}
          opciones={AUMENTOS.map((n) => [String(n), `${n}×`] as const)}
          onValor={(n) => vista.ponerAumento(Number(n))}
        />
      )}
    </>
  );
}

export const UNIDAD: Record<Unidad, DocsKey> = {
  mm: 'pdf.unit.mm',
  cm: 'pdf.unit.cm',
  in: 'pdf.unit.in',
  pt: 'pdf.unit.pt',
};

export function BotonesDeReglas({ t, conCajas }: { t: DocsT; conCajas: boolean }) {
  const vista = useVista();
  if (!vista) return null;
  const { reglas, ponerReglas } = vista;
  return (
    <>
      <BotonSimple
        titulo={t('view.ruler')}
        activo={reglas.reglas && !vista.columna}
        onClick={() => ponerReglas({ reglas: !reglas.reglas })}
        icono="ruler"
        deshabilitado={vista.columna}
      />
      <BotonSimple
        titulo={t('sheet.gridlines')}
        activo={reglas.cuadricula && !vista.columna}
        onClick={() => ponerReglas({ cuadricula: !reglas.cuadricula })}
        icono="table"
        deshabilitado={vista.columna}
      />
      <BotonSimple
        titulo={t('pdf.view.boxes')}
        activo={reglas.cajas && conCajas && !vista.columna}
        onClick={() => ponerReglas({ cajas: !reglas.cajas })}
        icono="cajas"
        deshabilitado={vista.columna}
        motivo={conCajas ? undefined : t('pdf.view.boxes.none')}
      />
      <BotonSimple
        titulo={t('pdf.view.thinLines')}
        activo={reglas.finas && !vista.columna}
        onClick={() => ponerReglas({ finas: !reglas.finas })}
        icono="lineasFinas"
        deshabilitado={vista.columna}
      />
      <BotonSimple
        titulo={t('pdf.snap')}
        activo={reglas.ajustar}
        onClick={() => ponerReglas({ ajustar: !reglas.ajustar })}
        icono="iman"
      />
      <SelectorDeFranja
        rotulo={t('pdf.rulers.unit')}
        valor={reglas.unidad}
        opciones={UNIDADES.map((u) => [u, t(UNIDAD[u])] as const)}
        onValor={(u) => ponerReglas({ unidad: u as Unidad })}
      />
      <BotonTexto onClick={vista.quitarGuias} disabled={vista.guias.length === 0}>
        {t('pdf.guides.clear')}
      </BotonTexto>
    </>
  );
}

const NOMBRE_DE_ESTILO: Record<Estilo, DocsKey> = {
  seguida: 'border.style.solid',
  guiones: 'border.style.dashed',
  puntos: 'border.style.dotted',
  nube: 'pdf.tool.cloud',
};

/** Cómo es la línea de un comentario, puesto o por dibujar. */
export function EstiloDeLinea(p: {
  t: DocsT;
  /** Sin definir, no es el mismo en todos. */
  estilo: Estilo | undefined;
  /** Su borde se puede rizar. */
  rizada: boolean;
  quieto?: boolean;
  onEstilo: (estilo: Estilo) => void;
  class?: string;
}) {
  return (
    <select
      value={p.estilo ?? ''}
      disabled={p.quieto}
      title={p.t('border.style')}
      aria-label={p.t('border.style')}
      onChange={(e) => p.onEstilo(e.currentTarget.value as Estilo)}
      class={cx(CAMPO_EN_PAGINA, 'shrink-0', p.class)}
    >
      {p.estilo === undefined && <option value="" hidden />}
      {ESTILOS.filter((x) => p.rizada || x !== 'nube').map((x) => (
        <option key={x} value={x}>
          {p.t(NOMBRE_DE_ESTILO[x])}
        </option>
      ))}
    </select>
  );
}

/** El color que se quiera, el relleno, la opacidad y el estilo de lo que se dibuje con esa
 * herramienta, y si sigue puesta al acabar. */
export function TrazoLibre({
  t,
  herramienta,
  color,
  onColor,
}: {
  t: DocsT;
  herramienta: Herramienta;
  color: string;
  onColor: (c: string) => void;
}) {
  const vista = useVista();
  if (!vista) return null;
  const { opacidad, relleno, estilo } = vista.trazoDe(herramienta);
  const poner = (cambio: Partial<Trazo>) => vista.ponerTrazo(herramienta, cambio);
  const muestra =
    'sytue-focus-ring border-border h-7 w-9 shrink-0 cursor-pointer rounded-md border bg-transparent p-0.5 pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]';
  return (
    <>
      <input
        type="color"
        value={color}
        title={t('pdf.color.other')}
        aria-label={t('pdf.color.other')}
        onInput={(e) => onColor(e.currentTarget.value)}
        class={muestra}
      />
      <label class="text-text-muted ml-2 flex shrink-0 items-center gap-1 text-xs whitespace-nowrap">
        {t('pdf.opacity')}
        <input
          type="number"
          min={1}
          max={100}
          value={opacidad}
          onChange={(e) => {
            const v = Math.round(Number(e.currentTarget.value));
            poner({ opacidad: Math.min(100, Math.max(1, v || 100)) });
          }}
          class="border-border bg-surface text-text sytue-focus-ring w-14 rounded border px-1.5 py-1 text-xs tabular-nums"
        />
      </label>
      {SE_RELLENAN.includes(herramienta) && (
        <span class="text-text-muted ml-2 flex shrink-0 items-center gap-1 text-xs whitespace-nowrap">
          <label class="flex items-center gap-1">
            {t('group.fill')}
            <input
              type="color"
              value={relleno || '#ffffff'}
              onInput={(e) => poner({ relleno: e.currentTarget.value })}
              class={muestra}
            />
          </label>
          <BotonSimple
            titulo={t('pdf.fill.none')}
            activo={relleno === ''}
            onClick={() => poner({ relleno: '' })}
            icono="close"
          />
        </span>
      )}
      {CON_LINEA.includes(herramienta) && (
        <EstiloDeLinea
          t={t}
          estilo={estilo}
          rizada={SE_RIZAN.includes(herramienta)}
          onEstilo={(nuevo) => poner({ estilo: nuevo })}
          class="ml-2"
        />
      )}
      <BotonSimple
        titulo={t('pdf.tool.keep')}
        activo={vista.seguir}
        onClick={() => vista.ponerSeguir(!vista.seguir)}
        icono="pin"
      />
    </>
  );
}

export function BotonesDePaginas({ t, trabajando }: { t: DocsT; trabajando: boolean }) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <>
      {(
        [
          ['paginas', 'pdf.menu.pages'],
          ['dividir', 'pdf.menu.split'],
          ['recomponer', 'pdf.menu.recompose'],
          ['rotulos', 'pdf.menu.labels'],
          ['transiciones', 'pdf.trans.title'],
          ['acciones', 'pdf.menu.actions'],
        ] as const
      ).map(([dialogo, clave]) => (
        <BotonTexto key={dialogo} disabled={trabajando} onClick={() => vista.setDialogo(dialogo)}>
          {t(clave)}
        </BotonTexto>
      ))}
    </>
  );
}

/** Sacar una parte: los comentarios, solo unas páginas en papel, y las imágenes sueltas. */
export function BotonesDeSacar({
  t,
  permisos,
  trabajando,
  sinImprimir,
}: {
  t: DocsT;
  permisos: Permisos;
  trabajando: boolean;
  /** Por qué aquí no se imprime, si no se puede. */
  sinImprimir?: string | undefined;
}) {
  const vista = useVista();
  if (!vista) return null;
  const imprimible = puedeImprimir(permisos);
  const copiable = puedeCopiar(permisos);
  return (
    <>
      <BotonTexto disabled={trabajando} onClick={() => vista.setDialogo('resumen')}>
        {t('pdf.comments.report')}
      </BotonTexto>
      <BotonTexto onClick={() => vista.setDialogo('recuento')}>{t('wordcount.title')}</BotonTexto>
      <BotonTexto
        onClick={() => vista.setDialogo('imprimir')}
        disabled={trabajando || !imprimible || sinImprimir !== undefined}
        motivo={sinImprimir ?? (imprimible ? undefined : t('pdf.blocked.print'))}
      >
        {t('pdf.print.some')}
      </BotonTexto>
      <BotonTexto
        onClick={() => vista.setDialogo('imagenes')}
        disabled={!copiable}
        motivo={copiable ? undefined : t('pdf.blocked.copy')}
      >
        {t('pdf.menu.images')}
      </BotonTexto>
    </>
  );
}
