/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se ven los comentarios elegidos: su color, su relleno, cuánto dejan ver, su línea y su
 * letra; si están bloqueados, y dibujar los próximos igual. Fyne: `propiedadesdecomentario.go`.
 */
import type { ComponentChildren } from 'preact';
import { useState } from 'preact/hooks';
import { Checkbox, cx, Popover } from '@sytue/ui';
import { EditorIcon } from '../editor/icons';
import type { docsT, DocsKey } from '../i18n';
import { colorARGB, rgbAColor, type Puntas } from './api';
import {
  comoTrazo,
  conEstilo,
  conGrosor,
  estiloDe,
  esTexto,
  grosorMinimo,
  herramientaDe,
  llevaColor,
  llevaLinea,
  llevaPuntas,
  seRellena,
  seRiza,
} from './aspectoDeComentario';
import { BOTON_EN_PAGINA, CAMPO_EN_PAGINA, ColorEnPagina, NumeroEnPagina } from './cajaMovil';
import { EstiloDeLinea } from './CintaDeVista';
import type { CambioDeComentario } from './comentarios';
import type { ComentarioDePagina } from './ComentariosEnPagina';
import { PUNTAS, type Trazo } from './trazoDeHerramienta';
import { useVista } from './vista';

const NOMBRE_DE_PUNTA: Record<string, DocsKey> = {
  None: 'sheet.paste.op.none',
  Circle: 'pdf.mark.circle',
  Diamond: 'slides.shape.diamond',
};

const ALINEACIONES: DocsKey[] = ['align.left', 'align.center', 'align.right'];

/** El de todos, o nada si no es el mismo. */
function comun<T>(
  vistos: readonly ComentarioDePagina[],
  de: (a: ComentarioDePagina) => T,
): T | undefined {
  const v = de(vistos[0]!);
  return vistos.every((a) => de(a) === v) ? v : undefined;
}

export function PropiedadesDeComentarios(p: {
  t: ReturnType<typeof docsT>;
  vistos: readonly ComentarioDePagina[];
  trabajando: boolean;
  onCambiar: (cambios: ({ indice: number } & CambioDeComentario)[]) => Promise<boolean>;
}) {
  const { t, vistos } = p;
  // Desactivar un mando mientras se guarda le quitaría el foco: solo si no se puede tocar.
  const quieto = vistos.some((a) => a.bloqueado);
  // Lo que no se guarda vuelve a como estaba.
  const [vuelta, setVuelta] = useState(0);
  const cambiar = async (cambio: (a: ComentarioDePagina) => CambioDeComentario) => {
    const hecho =
      !p.trabajando && (await p.onCambiar(vistos.map((a) => ({ indice: a.cual, ...cambio(a) }))));
    if (!hecho) setVuelta((v) => v + 1);
  };
  const todos = (como: (a: ComentarioDePagina) => boolean) => vistos.every(como);
  const redondo = (v: number | undefined) =>
    v === undefined ? '' : String(Math.round(v * 100) / 100);
  const sinUno = t('pdf.objects.mixed');

  const relleno = comun(vistos, (a) => (a.relleno ? rgbAColor(a.relleno) : 'no'));
  const minimo = Math.max(...vistos.map(grosorMinimo));
  const alineacion = comun(vistos, (a) => a.alineacion ?? 0);
  const punta = (cual: 0 | 1) => comun(vistos, (a) => a.puntas?.[cual] ?? 'None');
  const ponerPunta = (cual: 0 | 1, nueva: string) =>
    void cambiar((a) => {
      const puntas: Puntas = [...(a.puntas ?? (['None', 'None'] as Puntas))];
      puntas[cual] = nueva;
      return { puntas };
    });

  return (
    <Popover
      label={t('drawing.properties')}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          title={t('drawing.properties')}
          aria-label={t('drawing.properties')}
          class={cx(BOTON_EN_PAGINA, 'grid shrink-0 place-items-center')}
        >
          <EditorIcon name="settings" size="md" />
        </button>
      )}
    >
      <div key={vuelta} class="grid gap-2 text-sm" data-opciones-en-pagina>
        {todos(llevaColor) && (
          <Fila clave="palette.colorLabel" t={t}>
            <ColorEnPagina
              color={comun(vistos, (a) => rgbAColor(a.color))}
              rotulo={t('palette.colorLabel')}
              sinUno={sinUno}
              quieto={quieto}
              onColor={(c) => void cambiar(() => ({ color: colorARGB(c) }))}
            />
          </Fila>
        )}
        {todos(seRellena) && (
          <Fila clave="group.fill" t={t}>
            <span class="flex items-center gap-1">
              <ColorEnPagina
                color={relleno}
                rotulo={t('group.fill')}
                sinUno={relleno === 'no' ? t('pdf.fill.none') : sinUno}
                quieto={quieto}
                onColor={(c) => void cambiar(() => ({ relleno: colorARGB(c) }))}
              />
              <button
                type="button"
                title={t('pdf.fill.none')}
                aria-label={t('pdf.fill.none')}
                aria-pressed={relleno === 'no'}
                // Sin borde ni relleno no se vería.
                disabled={quieto || vistos.some((a) => seRiza(a) && !a.grosor)}
                onClick={() => relleno !== 'no' && void cambiar(() => ({ relleno: [] }))}
                class={cx(BOTON_EN_PAGINA, 'aria-pressed:bg-selected grid place-items-center')}
              >
                <EditorIcon name="close" size="md" />
              </button>
            </span>
          </Fila>
        )}
        <Fila clave="pdf.opacity" t={t}>
          <NumeroEnPagina
            min={1}
            max={100}
            valor={redondo(comun(vistos, (a) => Math.round((a.opacidad ?? 1) * 100)))}
            rotulo={t('pdf.opacity')}
            quieto={quieto || p.trabajando}
            onNumero={(v) => void cambiar(() => ({ opacidad: v / 100 }))}
          />
        </Fila>
        {todos(llevaLinea) && (
          <>
            <Fila clave="pdf.thickness" t={t}>
              <NumeroEnPagina
                min={minimo}
                max={100}
                valor={redondo(comun(vistos, (a) => a.grosor ?? 0))}
                rotulo={t('pdf.thickness')}
                quieto={quieto || p.trabajando}
                onNumero={(v) => void cambiar((a) => conGrosor(a, v))}
              />
            </Fila>
            <Fila clave="border.style" t={t}>
              <EstiloDeLinea
                t={t}
                estilo={comun(vistos, estiloDe)}
                rizada={todos(seRiza)}
                quieto={quieto}
                onEstilo={(estilo) => void cambiar((a) => conEstilo(a, estilo))}
              />
            </Fila>
          </>
        )}
        {todos(llevaPuntas) &&
          ([0, 1] as const).map((cual) => {
            const clave = cual === 0 ? 'pdf.ending.start' : 'pdf.ending.end';
            return (
              <Fila key={clave} clave={clave} t={t}>
                <Elegir
                  valor={punta(cual)}
                  rotulo={t(clave)}
                  opciones={PUNTAS.map((x) => [
                    x,
                    t(NOMBRE_DE_PUNTA[x] ?? (`pdf.ending.${x}` as DocsKey)),
                  ])}
                  quieto={quieto}
                  onElegir={(x) => ponerPunta(cual, x)}
                />
              </Fila>
            );
          })}
        {todos(esTexto) && (
          <>
            <Fila clave="font.size" t={t}>
              <NumeroEnPagina
                min={1}
                max={2000}
                valor={redondo(comun(vistos, (a) => a.tamano ?? 0))}
                rotulo={t('font.size')}
                quieto={quieto || p.trabajando}
                onNumero={(v) => void cambiar(() => ({ tamano: v }))}
              />
            </Fila>
            <Fila clave="group.alignment" t={t}>
              <Elegir
                valor={alineacion === undefined ? undefined : String(alineacion)}
                rotulo={t('group.alignment')}
                opciones={ALINEACIONES.map((clave, i) => [String(i), t(clave)])}
                quieto={quieto}
                onElegir={(x) => void cambiar(() => ({ alineacion: Number(x) }))}
              />
            </Fila>
          </>
        )}
        <label class="flex items-center gap-2">
          <Checkbox
            checked={todos((a) => a.bloqueado === true)}
            disabled={vistos.some((a) => a.solo_lectura)}
            onChange={(e) => {
              const bloqueado = e.currentTarget.checked;
              void cambiar(() => ({ bloqueado }));
            }}
            class="accent-primary h-4 w-4 shrink-0"
          />
          {t('pdf.comment.locked')}
        </label>
        {vistos.length === 1 && <ParaLosProximos t={t} a={vistos[0]!} />}
      </div>
    </Popover>
  );
}

function Fila(p: { t: ReturnType<typeof docsT>; clave: DocsKey; children: ComponentChildren }) {
  return (
    <div class="flex items-center justify-between gap-4">
      <span>{p.t(p.clave)}</span>
      {p.children}
    </div>
  );
}

function Elegir(p: {
  valor: string | undefined;
  rotulo: string;
  opciones: [valor: string, nombre: string][];
  quieto: boolean;
  onElegir: (valor: string) => void;
}) {
  return (
    <select
      value={p.valor ?? ''}
      disabled={p.quieto}
      aria-label={p.rotulo}
      onChange={(e) => p.onElegir(e.currentTarget.value)}
      class={CAMPO_EN_PAGINA}
    >
      {p.valor === undefined && <option value="" hidden />}
      {p.opciones.map(([valor, nombre]) => (
        <option key={valor} value={valor}>
          {nombre}
        </option>
      ))}
    </select>
  );
}

/** Lo suyo pasa a ser lo de la herramienta con la que se dibuja otro igual. */
function ParaLosProximos({ t, a }: { t: ReturnType<typeof docsT>; a: ComentarioDePagina }) {
  const vista = useVista();
  const h = herramientaDe(a);
  if (!vista || !h) return null;
  const suyo = comoTrazo(a, h);
  const puesto = vista.trazoDe(h);
  const yaEs = (Object.keys(suyo) as (keyof Trazo)[]).every(
    (k) => String(suyo[k]) === String(puesto[k]),
  );
  return (
    <button
      type="button"
      aria-pressed={yaEs}
      onClick={() => vista.ponerTrazo(h, suyo)}
      class={cx(BOTON_EN_PAGINA, 'flex items-center gap-1 justify-self-start')}
    >
      {yaEs && <EditorIcon name="check" size="md" />}
      {t('pdf.comment.asDefault')}
    </button>
  );
}
