/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La mesa del editor, con su otra foto. Una capa de proyección se edita DE FRENTE: mientras dura, la
 * mesa entera —herramientas, ajustes, capas y su propio deshacer— trabaja en esa vista como si fuera
 * una foto suelta, y al acabar sus pasos se quedan dentro de la capa, en un solo cambio.
 */
import { useEffect, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { enLienzo, type Fuente } from '../editor/geometria.js';
import {
  deFrenteEnNucleo,
  deformarEnNucleo,
  deUnaEnUna,
  otraDePartida,
  type OrdenDeForma,
} from '../editor/nucleo.js';
import { validaReceta, type Paso, type Receta } from '../editor/receta.js';
import { conSuelta, hasta, sueltasDe } from '../editor/sueltas.js';
import { useUnaMesa } from './MesaDeEdicion.js';
import { useHistorial } from './useHistorial.js';

type Con = Parameters<typeof useUnaMesa>[0];

interface Sesion {
  /** La capa que se edita, y cómo se mira ahora. */
  n: number;
  paso: Paso;
  /** Lo que se ve por la vista: la foto con lo que hay por debajo de la capa. */
  fuente: Fuente;
  debajo: Receta;
  bitmap: ImageBitmap;
  medidas: readonly [number, number];
}

async function vistaDe(
  { fuente, debajo }: Pick<Sesion, 'fuente' | 'debajo'>,
  paso: Paso,
  lado: number,
) {
  const { plano, medidas } = await deFrenteEnNucleo(fuente, debajo, paso, lado);
  return { paso, bitmap: await createImageBitmap(enLienzo(plano)), medidas };
}

export function useMesa(con: Con) {
  const { t, h, lado = Infinity } = con;
  const dentro = useHistorial();
  const [sesion, setSesion] = useState<Sesion | null>(null);
  const [abriendo, setAbriendo] = useState(false);
  const [enCola] = useState(deUnaEnUna);
  const mesa = useUnaMesa(
    sesion
      ? {
          ...con,
          h: { ...dentro, deFrente: true },
          bitmap: sesion.bitmap,
          medidas: sesion.medidas,
          deCerca: undefined,
          guardar: () => terminar(),
        }
      : con,
  );
  const { herramientas: m, setAviso } = mesa;
  const viva = useUltimo({ receta: h.receta, sesion });
  const montada = useUltimo(true);
  useEffect(
    () => () => {
      montada.current = false;
    },
    [montada],
  );
  const suya = sesion?.bitmap;
  // Al cambiar de foto: la de antes ya no la mira nadie.
  useEffect(() => () => suya?.close(), [suya]);

  const editarDeFrente = async () => {
    const { elegida: n, capa } = m;
    const { fuente } = mesa;
    if (sesion || abriendo || !fuente || n === null || capa?.tipo !== 'proyeccion') return;
    if (capa.bloqueo) {
      setAviso(t('editor.layerIsLocked'));
      return;
    }
    setAviso('');
    setAbriendo(true);
    try {
      for (;;) {
        const { receta } = viva.current;
        const paso = sueltasDe(receta)[n]?.paso;
        if (paso?.tipo !== 'proyeccion') return;
        const donde = { n, fuente, debajo: hasta(receta, n) };
        const vista = await vistaDe(donde, paso, lado);
        // Mientras tanto se ha cerrado el editor, o se ha tocado otra cosa: esa vista ya no es.
        if (!montada.current || viva.current.receta !== receta) {
          vista.bitmap.close();
          if (montada.current) continue;
          return;
        }
        dentro.abrir({ version: 1, pasos: paso.pasos ?? [] });
        cambiarDeFoto(null);
        setSesion({ ...donde, ...vista });
        return;
      }
    } catch {
      setAviso(t('editor.engineFailed'));
    } finally {
      if (montada.current) setAbriendo(false);
    }
  };
  const cambiarDeFoto = (elegida: number | null) => {
    m.usar('mover');
    m.setAislando(false);
    m.elegir(elegida);
    otraDePartida();
  };
  const salir = () => {
    if (!sesion) return;
    setSesion(null);
    setAviso('');
    cambiarDeFoto(sesion.n);
  };
  const { pasos } = dentro.receta;
  const sucia =
    sesion !== null &&
    (pasos !== dentro.abierta.pasos || sesion.paso !== sueltasDe(h.receta)[sesion.n]?.paso);
  const terminar = () => {
    if (!sesion) return;
    if (sucia) {
      const nueva = conSuelta(h.receta, sesion.n, ({ pasos: _, ...p }) => ({
        ...p,
        params: sesion.paso.params!,
        ...(pasos.length > 0 ? { pasos } : {}),
      }));
      // Lo de dentro y lo de fuera, entre los dos, también tienen que caber.
      if (validaReceta(nueva) !== null) {
        setAviso(t('editor.tooManyPoints'));
        return;
      }
      h.cambiar(() => nueva);
    }
    salir();
  };

  /** Mira a otro lado; con algo ya hecho en la vista no se puede, que se quedaría en el sitio de antes. */
  const mirar = (de: Paso, orden: Pick<OrdenDeForma, 'dx' | 'dy'>) =>
    enCola(async () => {
      const ahora = viva.current.sesion;
      if (!ahora) return;
      try {
        const paso = await deformarEnNucleo(de, { que: 'mirar', ...orden });
        const vista = await vistaDe(ahora, paso, lado);
        if (montada.current && viva.current.sesion) setSesion((s) => s && { ...s, ...vista });
        else vista.bitmap.close();
      } catch {
        setAviso(t('editor.engineFailed'));
      }
    });

  return {
    ...mesa,
    tarda: mesa.tarda || abriendo,
    /** Abre la capa elegida, si es una vista. */
    editarDeFrente: () => void editarDeFrente(),
    /** Lo que se está editando de frente; `null` si es la foto. */
    deFrente: sesion && {
      paso: sesion.paso,
      sucia,
      terminar,
      salir,
      mirar: sesion.paso.params!.modo === 1 && pasos.length === 0 ? mirar : null,
    },
  };
}
export type MesaViva = ReturnType<typeof useMesa>;
