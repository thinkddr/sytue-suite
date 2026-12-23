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
import { AUMENTOS, MODOS_DE_LECTURA, SE_RELLENAN, useVista } from './vista';

const DIVISION: Record<Division, DocsKey> = {
  '': 'pdf.view.split.none',
  lados: 'pdf.view.split.sides',
  altos: 'pdf.view.split.rows',
};

const PAPEL: Record<ModoDeLectura, DocsKey> = {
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

export function BotonesDeLectura({
  t,
  onHerramienta,
}: {
  t: DocsT;
  onHerramienta: (h: Herramienta) => void;
}) {
  const vista = useVista();
  if (!vista) return null;
  return (
    <>
      <BotonDeColumna t={t} class="h-7 w-7 max-lg:hidden" />
      <BotonSimple
        titulo={t('pdf.view.rotate')}
        onClick={() => {
          // Las herramientas miden sobre la hoja derecha.
          onHerramienta('mano');
          vista.setGiro((vista.giro + 90) % 360);
        }}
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

const UNIDAD: Record<Unidad, DocsKey> = {
  mm: 'pdf.unit.mm',
  cm: 'pdf.unit.cm',
  in: 'pdf.unit.in',
  pt: 'pdf.unit.pt',
};

export function BotonesDeReglas({ t }: { t: DocsT }) {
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

/** El color que se quiera, el relleno y la opacidad de lo próximo que se dibuje. */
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
  const { estilo, setEstilo } = vista;
  const cual = herramienta === 'resaltar' ? 'resaltar' : 'resto';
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
          value={estilo[cual]}
          onChange={(e) => {
            const v = Math.round(Number(e.currentTarget.value));
            setEstilo({ ...estilo, [cual]: Math.min(100, Math.max(1, v || 100)) });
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
              value={estilo.relleno || '#ffffff'}
              onInput={(e) => setEstilo({ ...estilo, relleno: e.currentTarget.value })}
              class={muestra}
            />
          </label>
          <BotonSimple
            titulo={t('pdf.fill.none')}
            activo={estilo.relleno === ''}
            onClick={() => setEstilo({ ...estilo, relleno: '' })}
            icono="close"
          />
        </span>
      )}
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
