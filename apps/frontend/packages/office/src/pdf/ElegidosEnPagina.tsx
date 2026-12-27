/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con lo elegido de una página, igual con la herramienta de imágenes que con la
 * de objetos: moverlo y estirarlo, con la mano o con las flechas, y la barra que sale a su
 * lado. Varios cambian como si fueran uno. Cómo se eligen lo dice cada una.
 */
import { Checkbox, cx, Icon, type IconName } from '@sytue/ui';
import { useMemo, useRef } from 'preact/hooks';
import type { docsT, DocsKey } from '../i18n';
import { acomodar, ACOMODOS_SIN_IGUALAR, type Acomodo } from './acomodar';
import { rectEnSVG, type Pagina } from './api';
import {
  BOTON_EN_PAGINA,
  ColorEnPagina,
  ElegirVarios,
  esquinasDe,
  esRaya,
  JuntoALaCaja,
  NumeroEnPagina,
  Tiradores,
  tiradoresDeCaja,
  useCajaMovil,
  type Arrastre,
} from './cajaMovil';
import { cajaComun, estirar, mover, rectEnPDF, recortar, type Caja } from './comentarios';
import { MenuDeAcomodo } from './MenuDeAcomodo';
import {
  aspectoDe,
  opacidadDe,
  TIPOS_DE_IMAGEN,
  type CambioDeObjeto,
  type ObjetoDePagina,
  type Objetos,
} from './objetosDePagina';
import { useVista } from './vista';

export interface PropsDeCapa {
  pagina: Pagina;
  zoom: number;
  objetos: Objetos;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}

const NINGUNO: readonly never[] = [];

/** Las teclas que valen con uno elegido, para `aria-describedby`. */
export const TECLAS_DE_OBJETO = 'pdf-objeto-teclas';

export function useElegidosEnPagina(
  p: PropsDeCapa & {
    /** Se ha pulsado en lo elegido y soltado sin moverlo. */
    onClic?: () => void;
  },
) {
  const { pagina, zoom, objetos } = p;
  const n = pagina.numero - 1;
  const suyos = objetos.de(n) ?? NINGUNO;
  const ids = objetos.elegidos?.pagina === n ? objetos.elegidos.ids : NINGUNO;
  const quieto = p.trabajando || objetos.viejos;
  // Puede haber miles, y esto se repite con cada movimiento del puntero.
  const cajas = useMemo(() => suyos.map((o) => rectEnSVG(pagina, o.rect)), [pagina, suyos]);
  const { puestos, elegidos, caja } = useMemo(() => {
    const cuales = new Set(ids);
    const puestos = suyos.flatMap((o, i) => (cuales.has(o.id) ? [i] : []));
    return {
      puestos,
      elegidos: puestos.map((i) => suyos[i]!),
      caja: puestos.length > 0 ? cajaComun(puestos.map((i) => cajas[i]!)) : null,
    };
  }, [suyos, ids, cajas]);
  const fijos = elegidos.some((o) => o.fija);
  const conRecorteDeTexto = elegidos.some((o) => o.recortada_con_texto);
  const seRecorta = elegidos.length === 1 && (!fijos || elegidos[0]?.recortada_con_texto === true);
  const admiteOpacidad =
    elegidos.length > 0 && (!fijos || elegidos.every((o) => !o.fija || o.recortada_con_texto));
  const varios = useVista()?.varios === true;

  /** La que tendría sin recortes, si se está recortando (en uno recortado con letras solo se estrecha). */
  const suya = elegidos[0]?.entera;
  const entera =
    objetos.recortando && caja && seRecorta
      ? !fijos && suya
        ? rectEnSVG(pagina, suya)
        : caja
      : null;

  const con = (x: Arrastre | null): Caja =>
    !caja
      ? { x: 0, y: 0, ancho: 0, alto: 0 }
      : !x
        ? caja
        : entera
          ? recortar(entera, caja, x)
          : x.tirador >= 0
            ? estirar(caja, x.tirador, x.dx, x.dy, !esRaya(caja, zoom))
            : mover(pagina, caja, x.dx, x.dy);
  // De un lado solo, uno torcido se deformaría.
  const tiradoresDe = (c: Caja) =>
    !entera && elegidos.some((o) => o.torcida) ? esquinasDe(c) : tiradoresDeCaja(c, zoom);
  // Lo movido con las flechas se guarda un momento después: si entretanto se suelta, se
  // guarda con el que se movió.
  const soltar = useRef<(x: Arrastre) => Promise<unknown>>(() => Promise.resolve());
  if (caja)
    soltar.current = (x) => {
      const q = con(x);
      const sigueIgual = Object.entries(caja).every(([k, v]) => q[k as keyof Caja] === v);
      if (sigueIgual) return Promise.resolve(); // está contra el borde
      const rect = rectEnPDF(pagina, q);
      return objetos.cambiar(entera ? { recorte: rect } : { rect });
    };
  const { arrastre, agarre, conFlechas, guardarYa } = useCajaMovil({
    zoom,
    elegido: true, // lo mira quien pulsa, que sabe de cuál se trata
    quieto,
    seEstira: true,
    seAjusta: {
      pagina: pagina.numero,
      entero: caja ? esquinasDe(caja) : [],
      tiradores: caja ? tiradoresDe(caja) : [],
    },
    onElegir: () => undefined,
    onSoltar: (x) => soltar.current(x),
    ...(p.onClic ? { onClic: p.onClic } : {}),
  });

  const elegir = (lista: readonly string[]) =>
    objetos.elegir(lista.length > 0 ? { pagina: n, ids: lista } : null);
  /** Solo ese o, con otros, sumarlo o quitarlo. */
  const elegirUno = (id: string, conOtros: boolean) =>
    elegir(!conOtros ? [id] : ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]);

  const recortando = (si: boolean) => {
    guardarYa(); // lo movido con las flechas, con lo que se movía
    objetos.setRecortando(si);
  };

  return {
    suyos,
    cajas,
    ids,
    /** Dónde están los elegidos entre los suyos. */
    puestos,
    elegidos,
    /** La que los abarca a todos; nula si no hay ninguno. */
    caja,
    entera,
    recortando,
    /** Dónde queda mientras se arrastra. */
    queda: con(arrastre),
    tiradores: tiradoresDe(con(arrastre)),
    arrastre,
    quieto,
    fijos,
    conRecorteDeTexto,
    seRecorta,
    admiteOpacidad,
    /** Cada toque suma o quita. */
    varios,
    agarre,
    guardarYa,
    elegir,
    elegirUno,
    acomodar: (como: Acomodo) => {
      const suyas = ids.map((id) => cajas[suyos.findIndex((o) => o.id === id)]!);
      const quedan = acomodar(pagina, suyas, como);
      return objetos.cambiar({ cajas: quedan.map((c) => rectEnPDF(pagina, c)) });
    },
    /** Las teclas de uno que tiene el foco. */
    alPulsarTecla: (o: ObjetoDePagina, e: KeyboardEvent) => {
      const elegido = ids.includes(o.id);
      if (elegido && (!fijos || entera) && conFlechas(e)) {
        // Ya se ha movido.
      } else if (e.key === 'Enter' || e.key === ' ') {
        if (!quieto && !guardarYa()) elegirUno(o.id, e.shiftKey || varios);
      } else if (
        (e.key === 'Delete' || e.key === 'Backspace') &&
        elegido &&
        !quieto &&
        !conRecorteDeTexto
      ) {
        void objetos.cambiar({ quitar: true });
      } else if (e.key === 'Escape' && caja) {
        if (entera) recortando(false);
        else elegir([]);
      } else return;
      e.preventDefault();
      e.stopPropagation(); // las flechas pasarían de página
    },
  };
}

type DeElegidos = ReturnType<typeof useElegidosEnPagina>;

/** Los tiradores de lo elegido o, `alrededor`, dónde se cogen con el dedo. */
export function TiradoresDeElegidos(p: {
  de: DeElegidos;
  zoom: number;
  alrededor?: boolean;
  ocultar?: boolean;
}) {
  const { de, zoom } = p;
  if (!de.caja || de.quieto || p.ocultar || (de.fijos && !de.entera)) return null;
  return (
    <Tiradores
      puntos={de.tiradores}
      zoom={zoom}
      esquinas
      alrededor={p.alrededor ?? false}
      agarre={de.agarre}
    />
  );
}

/** El marco de lo elegido, dentro del SVG de la capa. */
export function MarcoDeElegidos({
  de,
  zoom,
  ocultarTiradores = false,
}: {
  de: DeElegidos;
  zoom: number;
  ocultarTiradores?: boolean;
}) {
  if (!de.caja) return null;
  const [q, e] = [de.queda, de.entera];
  return (
    <>
      {e && ( // lo que queda tapado, a oscuras
        <path
          d={[e, q].map((c) => `M${c.x} ${c.y}h${c.ancho}v${c.alto}h${-c.ancho}z`).join('')}
          fill="var(--sytue-overlay)"
          fill-rule="evenodd"
          stroke="var(--color-accent)"
          stroke-width={0.8 / zoom}
          pointer-events="none"
          data-lo-recortado
        />
      )}
      <rect
        x={q.x}
        y={q.y}
        width={q.ancho}
        height={q.alto}
        fill={de.arrastre ? 'var(--color-accent)' : 'none'}
        fill-opacity={0.12}
        stroke="var(--color-accent)"
        stroke-width={1.6 / zoom}
        stroke-dasharray={`${4 / zoom} ${3 / zoom}`}
        data-lo-elegido
      />
      <TiradoresDeElegidos de={de} zoom={zoom} ocultar={ocultarTiradores} />
    </>
  );
}

const GIROS: { clave: DocsKey; icono: IconName; espejo?: boolean; cambio: CambioDeObjeto }[] = [
  // El icono gira a la derecha; el de la izquierda es el mismo en un espejo.
  { clave: 'slides.rotate.left', icono: 'rotate', espejo: true, cambio: { giro: -90 } },
  { clave: 'slides.rotate.right', icono: 'rotate', cambio: { giro: 90 } },
  { clave: 'slides.flip.h', icono: 'flipH', cambio: { voltear: 'h' } },
  { clave: 'slides.flip.v', icono: 'flipV', cambio: { voltear: 'v' } },
];

/** El mayor que admite el motor, en puntos. */
const MAXIMO_GROSOR = 1000;

/** Lo que se le puede hacer a lo elegido. */
export function BarraDeElegidos(
  p: PropsDeCapa & {
    de: DeElegidos;
    barra: string;
    teclas: string;
    seSustituye: boolean;
    editandoPuntos?: boolean;
    onEditarPuntos?: ((si: boolean) => void) | undefined;
  },
) {
  const { t, de, objetos } = p;
  const { quieto, elegidos } = de;
  const entrada = useRef<HTMLInputElement>(null);
  const aspecto = aspectoDe(elegidos);
  const cambiar = (cambio: CambioDeObjeto, fichero?: File) => void objetos.cambiar(cambio, fichero);
  const boton = (clave: DocsKey, cambio: CambioDeObjeto, peligro = false) => (
    <button
      type="button"
      disabled={quieto}
      class={cx(BOTON_EN_PAGINA, peligro && 'text-danger-text')}
      onClick={() => cambiar(cambio)}
    >
      {t(clave)}
    </button>
  );
  if (!de.caja) return null;

  const editarPuntos = p.onEditarPuntos && (
    <button
      key="editar-puntos"
      type="button"
      aria-pressed={p.editandoPuntos === true}
      disabled={quieto}
      class={cx(BOTON_EN_PAGINA, 'shrink-0', p.editandoPuntos && 'bg-selected')}
      onClick={() => p.onEditarPuntos!(!p.editandoPuntos)}
    >
      {t('pdf.objects.editPoints')}
    </button>
  );

  if (p.editandoPuntos) {
    return (
      <JuntoALaCaja pagina={p.pagina} zoom={p.zoom} caja={de.caja} barra={p.barra}>
        {editarPuntos}
        <p id={TECLAS_DE_OBJETO} class="text-text-muted max-w-xs px-2 py-1 text-xs">
          {t('pdf.objects.editPointsHint')}
        </p>
      </JuntoALaCaja>
    );
  }

  // Recortando no se le hace nada más: la barra solo dice en qué se está y cómo salir.
  const recortar = de.seRecorta && (
    <button
      key="recortar"
      type="button"
      aria-pressed={de.entera !== null}
      disabled={quieto}
      class={cx(BOTON_EN_PAGINA, 'shrink-0', de.entera && 'bg-selected')}
      onClick={() => de.recortando(!de.entera)}
    >
      {t('image.crop')}
    </button>
  );
  const quitarRecorte =
    !de.fijos && elegidos.some((o) => o.entera) && boton('image.removeCrop', { sin_recorte: true });
  if (de.entera)
    return (
      <JuntoALaCaja pagina={p.pagina} zoom={p.zoom} caja={de.entera} barra={p.barra}>
        {recortar}
        {quitarRecorte}
        <p id={TECLAS_DE_OBJETO} class="text-text-muted max-w-xs px-2 py-1 text-xs">
          {t(de.conRecorteDeTexto ? 'pdf.objects.textClipNote' : 'pdf.crop.notRedact')}
        </p>
      </JuntoALaCaja>
    );
  return (
    <JuntoALaCaja pagina={p.pagina} zoom={p.zoom} caja={de.caja} barra={p.barra} enFila>
      <p id={TECLAS_DE_OBJETO} class="sr-only">
        {p.teclas}
      </p>
      {de.fijos && (
        <p class="text-text-muted max-w-xs shrink-0 px-2 py-1 text-xs whitespace-normal">
          {t(
            de.conRecorteDeTexto
              ? 'pdf.objects.textClipNote'
              : elegidos.some((o) => o.tipo)
                ? 'pdf.objects.fixed'
                : 'pdf.image.fixed',
          )}
        </p>
      )}
      {!de.conRecorteDeTexto &&
        (aspecto ? (
          <>
            <ColorEnPagina
              color={aspecto.relleno}
              rotulo={t('format.fillColor')}
              sinUno={t(aspecto.relleno === 'no' ? 'pdf.fill.none' : 'pdf.objects.mixed')}
              quieto={quieto}
              onColor={(relleno) => cambiar({ relleno })}
            />
            {aspecto.sinRelleno && boton('pdf.fill.none', { relleno: 'no' })}
            <ColorEnPagina
              color={aspecto.trazo}
              rotulo={t('pdf.objects.line')}
              sinUno={t(aspecto.trazo === 'no' ? 'pdf.objects.noLine' : 'pdf.objects.mixed')}
              quieto={quieto}
              onColor={(trazo) => cambiar({ trazo })}
            />
            {aspecto.sinTrazo && boton('pdf.objects.noLine', { trazo: 'no' })}
            {aspecto.grosor !== null && (
              <NumeroEnPagina
                valor={
                  aspecto.grosor === undefined ? '' : String(Math.round(aspecto.grosor * 100) / 100)
                }
                rotulo={t('drawing.prop.lineWidth')}
                min={0.1}
                max={MAXIMO_GROSOR}
                quieto={quieto}
                onNumero={(grosor) => cambiar({ grosor })}
                onEscape={() => de.elegir([])}
              />
            )}
          </>
        ) : (
          // Uno solo no tiene más nombre que ese, y así se ve por qué no hay color que cambiar.
          elegidos.every((o) => o.tipo === 'degradado') && (
            <span class="text-text-muted px-2 text-xs">{t('pdf.objects.shading')}</span>
          )
        ))}
      {!de.fijos && (
        <>
          {GIROS.map((g) => (
            <button
              key={g.clave}
              type="button"
              disabled={quieto}
              title={t(g.clave)}
              aria-label={t(g.clave)}
              class={cx(BOTON_EN_PAGINA, 'grid shrink-0 place-items-center')}
              onClick={() => cambiar(g.cambio)}
            >
              <Icon name={g.icono} size={16} class={g.espejo ? '-scale-x-100' : ''} />
            </button>
          ))}
          <MenuDeAcomodo
            t={t}
            grupos={ACOMODOS_SIN_IGUALAR}
            cuantas={elegidos.length}
            quieto={quieto}
            onAcomodar={(como) => void de.acomodar(como)}
          />
          {boton('slides.order.front', { orden: 'frente' })}
          {boton('slides.order.back', { orden: 'fondo' })}
        </>
      )}
      {de.admiteOpacidad && (
        <label class="flex shrink-0 items-center gap-1 px-1 text-xs">
          {t('pdf.opacity')}
          <NumeroEnPagina
            valor={String(opacidadDe(elegidos) ?? '')}
            rotulo={t('pdf.opacity')}
            min={1}
            max={100}
            quieto={quieto}
            onNumero={(v) => cambiar({ opacidad: v / 100 })}
            onEscape={() => de.elegir([])}
          />
        </label>
      )}
      {editarPuntos}
      {recortar}
      {quitarRecorte}
      {p.seSustituye && !de.conRecorteDeTexto && (
        <button
          type="button"
          disabled={quieto}
          class={BOTON_EN_PAGINA}
          onClick={() => entrada.current?.click()}
        >
          {t('pdf.edit.imageReplace')}
        </button>
      )}
      <ElegirVarios t={t} />
      {!de.conRecorteDeTexto && boton('pdf.edit.imageRemove', { quitar: true }, true)}
      {!de.conRecorteDeTexto &&
        elegidos.some((o) => o.repetida || (o.tipo && objetos.hayOtras)) && (
          <label class="flex shrink-0 items-center gap-2 px-2 py-1 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]">
            <Checkbox
              checked={objetos.enTodas}
              disabled={quieto}
              onChange={(e) => objetos.setEnTodas((e.target as HTMLInputElement).checked)}
            />
            {t('pdf.image.everywhere')}
          </label>
        )}
      <input
        ref={entrada}
        type="file"
        accept={TIPOS_DE_IMAGEN}
        hidden
        tabIndex={-1}
        data-sustituir-imagen
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = ''; // volver a elegir el MISMO fichero
          if (f) cambiar({}, f);
        }}
      />
    </JuntoALaCaja>
  );
}
