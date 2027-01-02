/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel «Accesibilidad»: lo que alguien con lector de pantalla o con baja visión se
 * encontraría mal en este documento o en esta presentación, y un clic para ir a cada sitio. En un
 * documento lo busca `accesibilidad.ts`; en una presentación, el lienzo (`slides/accesibilidad.ts`),
 * que además corrige lo que no necesita preguntar nada. Se rehace al abrir, al guardarse y al
 * cambiar el contenido por debajo, como el esquema.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { Hallazgo as HallazgoDeLista } from '../../components/Hallazgo';
import { revisarAccesibilidad } from '../accesibilidad';
import { getEditorRoot } from '../canvas/exec';
import { irAlElemento } from '../canvas/vista';
import { getRevisor } from '../slides/mando';
import { suscribirPixeles } from '../slides/pixeles';
import type { DocsKey } from '../../i18n';
import type { EditorContext } from '../types';

/** Los rótulos de cada tipo, en el orden en que se enseñan. */
const ROTULO = {
  sinTitulo: { titulo: 'slides.access.noTitle', ayuda: 'slides.access.noTitle.help' },
  tituloRepetido: { titulo: 'slides.access.sameTitle', ayuda: 'slides.access.sameTitle.help' },
  sinAlternativa: { titulo: 'accessibility.alt', ayuda: 'accessibility.alt.help' },
  sinDescribir: { titulo: 'slides.access.alt', ayuda: 'slides.access.alt.help' },
  ordenDeLectura: { titulo: 'slides.access.order', ayuda: 'slides.access.order.help' },
  saltoDeNivel: { titulo: 'accessibility.level', ayuda: 'accessibility.level.help' },
  tituloVacio: { titulo: 'accessibility.emptyHeading', ayuda: 'accessibility.emptyHeading.help' },
  tablaSinCabecera: { titulo: 'accessibility.table', ayuda: 'accessibility.table.help' },
  enlaceSinTexto: { titulo: 'accessibility.link', ayuda: 'accessibility.link.help' },
  contraste: { titulo: 'accessibility.contrast', ayuda: 'accessibility.contrast.help' },
  textoPequeno: { titulo: 'slides.access.small', ayuda: 'slides.access.small.help' },
  sinSubtitulos: { titulo: 'slides.access.captions', ayuda: 'slides.access.captions.help' },
} satisfies Record<string, { titulo: DocsKey; ayuda: DocsKey }>;

interface Fila {
  tipo: keyof typeof ROTULO;
  texto: string;
  ir: () => void;
  corregir?: (() => void) | undefined;
}

export function AccesibilidadPanel({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [filas, setFilas] = useState<Fila[] | null>(null);
  const resumenRef = useRef<HTMLParagraphElement>(null);
  const listaRef = useRef<HTMLDivElement>(null);
  const revisar = useCallback(
    function revisar(): void {
      if (ctx.kind === 'presentation') {
        const r = getRevisor();
        setFilas(
          (r?.revisar() ?? []).map((a) => ({
            tipo: a.tipo === 'sinAlternativa' ? 'sinDescribir' : a.tipo,
            texto: a.nombre,
            ir: () => getRevisor()?.ir(a),
            corregir: a.arreglo && !ctx.soloLectura ? () => getRevisor()?.corregir(a) : undefined,
          })),
        );
        return;
      }
      const root = getEditorRoot();
      setFilas(
        (root ? revisarAccesibilidad(root) : []).map((h) => ({
          tipo: h.tipo,
          texto: h.texto,
          ir: () => {
            const r = getEditorRoot();
            // El folio pudo cambiar por debajo: se revisa otra vez en lugar de saltar a un nodo
            // que ya no está.
            if (r?.contains(h.el)) irAlElemento(r, h.el);
            else revisar();
          },
        })),
      );
    },
    [ctx.kind, ctx.soloLectura],
  );

  // El margen es para que el folio registre su raíz cuando los dos montan a la vez.
  useEffect(() => {
    const espera = window.setTimeout(revisar, 0);
    return () => window.clearTimeout(espera);
  }, [ctx.contentEpoch, ctx.save, revisar]);

  // Una foto se lee con su tiempo: hasta entonces no se sabe si el texto de encima se ve.
  useEffect(
    () => (ctx.kind === 'presentation' ? suscribirPixeles(revisar) : undefined),
    [ctx.kind, revisar],
  );

  /** En un teléfono el panel ocupa la pantalla entera: se quita para ver el sitio. */
  const irA = (fila: Fila): void => {
    if (!window.matchMedia('(max-width: 767px)').matches) return fila.ir();
    ctx.setUi({ panel: null });
    window.setTimeout(fila.ir, 0);
  };

  /** Corrige y se queda en el sitio: el foco pasa al arreglo siguiente o, si no quedan, al resumen. */
  const siguienteRef = useRef(-1);
  const arreglos = (): HTMLElement[] => [
    ...(listaRef.current?.querySelectorAll<HTMLElement>('[data-arreglo]') ?? []),
  ];
  const corregir = (fila: Fila): void => {
    siguienteRef.current = Math.max(arreglos().indexOf(document.activeElement as HTMLElement), 0);
    fila.corregir?.();
    window.setTimeout(revisar, 0);
  };
  useEffect(() => {
    if (siguienteRef.current < 0) return;
    const quedan = arreglos();
    (quedan[Math.min(siguienteRef.current, quedan.length - 1)] ?? resumenRef.current)?.focus();
    siguienteRef.current = -1;
  }, [filas]);

  if (filas === null) return <></>;
  const tipos = (Object.keys(ROTULO) as (keyof typeof ROTULO)[]).filter((tipo) =>
    filas.some((f) => f.tipo === tipo),
  );
  return (
    <div ref={listaRef} class="flex flex-col gap-3 py-3">
      <p ref={resumenRef} tabIndex={-1} class="text-text-muted m-0 px-3 text-sm" role="status">
        {filas.length === 0
          ? t('accessibility.ok')
          : t('accessibility.count', { count: filas.length })}
      </p>
      {tipos.map((tipo) => (
        <section key={tipo} aria-label={t(ROTULO[tipo].titulo)}>
          <h3 class="text-text m-0 px-3 text-sm font-semibold">{t(ROTULO[tipo].titulo)}</h3>
          <p class="text-text-muted m-0 px-3 pb-1 text-xs">{t(ROTULO[tipo].ayuda)}</p>
          <ul class="m-0 flex list-none flex-col p-0 px-1">
            {filas
              .filter((f) => f.tipo === tipo)
              .map((f, i) => {
                const nombre = f.texto || t('pdf.comments.goto');
                const que = t(
                  tipo === 'sinDescribir' ? 'pdf.access.decorative' : 'accessibility.fix',
                );
                return (
                  <HallazgoDeLista
                    key={i}
                    onIr={() => irA(f)}
                    arreglo={
                      f.corregir && {
                        rotulo: `${que} (${nombre})`,
                        onArreglar: () => corregir(f),
                      }
                    }
                  >
                    {nombre}
                  </HallazgoDeLista>
                );
              })}
          </ul>
        </section>
      ))}
    </div>
  );
}
