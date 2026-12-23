/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Leer el documento en voz alta, con mandos: pausar y seguir, velocidad, voz, y el visor
 * en la página que se está oyendo.
 *
 * Se lee por frases y no de una vez (`frasesDe`): pausar es callar y seguir es repetir la
 * frase, que es lo único que saben hacer igual todas las voces —y las del sistema en la
 * app nativa—, y el cambio de página se sabe cuando toca. Fyne: `lectura.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import { guardar, leer } from '../editor/recuerdos';
import { textoParaLeer, type Fragmento } from './api';
import { Franja, SelectorDeFranja } from './Franja';
import { frasesDe, VELOCIDADES_DE_VOZ } from './visor';

interface AjustesDeVoz {
  velocidad: number;
  /** El nombre de la voz elegida; vacío, la que ponga el sistema. */
  voz: string;
}

function leerAjustes(): AjustesDeVoz {
  const v = leer('pdfVoz') as Partial<AjustesDeVoz> | null;
  const velocidad = v?.velocidad ?? 1;
  return {
    velocidad: (VELOCIDADES_DE_VOZ as readonly number[]).includes(velocidad) ? velocidad : 1,
    voz: typeof v?.voz === 'string' ? v.voz : '',
  };
}

const hayVoz = () =>
  typeof speechSynthesis !== 'undefined' && typeof SpeechSynthesisUtterance !== 'undefined';

export function useLectura({
  t,
  locale,
  pagina,
  onTexto,
  onIrA,
  onAviso,
}: {
  t: DocsT;
  locale: Locale;
  /** La que se está mirando: por ella se empieza. */
  pagina: number;
  onTexto: () => Promise<(Fragmento[] | null)[] | null>;
  onIrA: (n: number) => void;
  onAviso: (mensaje: string) => void;
}) {
  const [estado, setEstado] = useState<'parada' | 'leyendo' | 'pausa'>('parada');
  const [ajustes, setAjustes] = useState(leerAjustes);
  const ajustesRef = useRef(ajustes);
  const irA = useUltimo(onIrA);
  const textos = useRef<(Fragmento[] | null)[]>([]);
  /** Por dónde va: la página, sus frases y cuál toca. */
  const sitio = useRef({ pagina: 0, frases: [] as string[], cual: 0 });
  // Callar una frase también dispara su `onend`: solo cuenta la del turno que corre.
  const turno = useRef(0);

  const callar = () => {
    turno.current++;
    if (hayVoz()) speechSynthesis.cancel();
  };
  // Al cerrar o cambiar de documento, la voz TIENE que callarse: el motor del navegador
  // es global y seguiría leyendo sobre otra página.
  useEffect(() => callar, []);

  const parar = () => {
    callar();
    setEstado('parada');
  };

  /** Dice la frase que toca y encadena la siguiente. Devuelve si quedaba algo. */
  const decir = (): boolean => {
    const s = sitio.current;
    while (s.cual >= s.frases.length) {
      if (s.pagina >= textos.current.length) {
        parar();
        return false;
      }
      s.frases = frasesDe(textoParaLeer(textos.current[s.pagina] ?? []));
      s.cual = 0;
      s.pagina++;
      if (s.frases.length > 0) irA.current(s.pagina);
    }
    callar();
    const mio = turno.current;
    const frase = new SpeechSynthesisUtterance(s.frases[s.cual]);
    // El idioma de la interfaz: sin esto, una voz inglesa lee el español como si fuera
    // inglés y no se entiende nada.
    frase.lang = locale;
    frase.rate = ajustesRef.current.velocidad;
    const voz = speechSynthesis.getVoices?.().find((v) => v.name === ajustesRef.current.voz);
    if (voz) frase.voice = voz;
    frase.onend = () => {
      if (turno.current !== mio) return;
      s.cual++;
      decir();
    };
    frase.onerror = () => {
      if (turno.current === mio) parar();
    };
    speechSynthesis.speak(frase);
    return true;
  };

  const alternar = () => {
    // No está en todos los navegadores: se dice, en vez de un botón que no hace nada.
    if (!hayVoz()) return onAviso(t('pdf.speak.unsupported'));
    if (estado !== 'parada') return parar();
    setEstado('leyendo');
    const mio = ++turno.current;
    void onTexto().then((paginas) => {
      if (turno.current !== mio) return; // se paró mientras llegaba el texto
      textos.current = paginas ?? [];
      // Desde la página que se mira hasta el final: empezar por la 1 obligaría a
      // escuchar todo lo ya leído para llegar a donde vas.
      sitio.current = { pagina: pagina - 1, frases: [], cual: 0 };
      // Un escaneo sin OCR no tiene nada que leer, y callarse se toma por un fallo.
      if (!decir()) onAviso(t('pdf.speak.noText'));
    });
  };

  const ajustar = (cambio: Partial<AjustesDeVoz>) => {
    const nuevos = { ...ajustes, ...cambio };
    ajustesRef.current = nuevos;
    setAjustes(nuevos);
    guardar('pdfVoz', nuevos);
    // La frase a medias se vuelve a decir como se acaba de pedir.
    if (estado === 'leyendo') decir();
  };

  return {
    leyendo: estado !== 'parada',
    estado,
    ajustes,
    alternar,
    parar,
    ajustar,
    pausar: () => {
      callar();
      setEstado('pausa');
    },
    seguir: () => {
      setEstado('leyendo');
      decir();
    },
  };
}

export type Lectura = ReturnType<typeof useLectura>;

export function FranjaDeLectura({
  t,
  locale,
  lectura,
}: {
  t: DocsT;
  locale: Locale;
  lectura: Lectura;
}) {
  // Las voces llegan después que la página (`voiceschanged`), y Chromium las da todas,
  // de cualquier idioma: solo sirven las del que se está leyendo.
  const [voces, setVoces] = useState<string[]>([]);
  useEffect(() => {
    const mirar = () =>
      setVoces([
        ...new Set(
          (speechSynthesis.getVoices?.() ?? [])
            .filter((v) => v.lang.toLowerCase().startsWith(locale))
            .map((v) => v.name),
        ),
      ]);
    mirar();
    speechSynthesis.addEventListener?.('voiceschanged', mirar);
    return () => speechSynthesis.removeEventListener?.('voiceschanged', mirar);
  }, [locale]);

  const { estado, ajustes } = lectura;
  return (
    <Franja
      texto={t(estado === 'pausa' ? 'pdf.speak.paused' : 'pdf.speak.reading')}
      acciones={[
        estado === 'pausa'
          ? { rotulo: t('slides.presenter.resume'), icono: 'play', onClick: lectura.seguir }
          : { rotulo: t('slides.presenter.pause'), icono: 'pause', onClick: lectura.pausar },
        { rotulo: t('pdf.speak.stop'), icono: 'close', onClick: lectura.parar },
      ]}
    >
      <SelectorDeFranja
        rotulo={t('pdf.speak.speed')}
        valor={String(ajustes.velocidad)}
        opciones={VELOCIDADES_DE_VOZ.map((v) => [
          String(v),
          `${v.toLocaleString(locale, { maximumFractionDigits: 2 })}×`,
        ])}
        onValor={(v) => lectura.ajustar({ velocidad: Number(v) })}
      />
      {voces.length > 1 && (
        <SelectorDeFranja
          rotulo={t('pdf.speak.voice')}
          valor={voces.includes(ajustes.voz) ? ajustes.voz : ''}
          opciones={[
            ['', t('pdf.speak.voice.auto')],
            ...voces.map((v): [string, string] => [v, v]),
          ]}
          onValor={(voz) => lectura.ajustar({ voz })}
        />
      )}
    </Franja>
  );
}
