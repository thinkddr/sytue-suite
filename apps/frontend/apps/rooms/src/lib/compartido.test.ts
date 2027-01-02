/* SPDX-License-Identifier: Apache-2.0 */
/**
 * La lógica que Rooms comparte con su app nativa, contra los MISMOS casos: el JSON es el
 * que lee `apps/fyne/apps/rooms/compartido_test.go`. Si las dos se separan, falla una.
 */
import { describe, expect, test } from 'bun:test';
import { cuerpoCitado } from './citar.js';
import { cuerpoPlegado } from './plegar.js';
import { partirCanales, patronDeCanales } from './canalesCitados.js';
import { anadirReciente, rapidas } from './emojiRecientes.js';
import { accionDeTecla, medirSilenciado, relojDeLlamada, SILENCIADO_INICIAL } from './enLlamada.js';
import { acotarArrastre, zoomSiguiente } from './visor.js';
import { elegirDelDia } from './irAFecha.js';
import { nombreDeRespuesta, nombreOcupado, textoConRespuesta } from './respuestas.js';
import { conRecordatorio, repartir, type Recordatorio } from './recordatorios.js';
import { enviaLaTecla } from './teclaEnviar.js';
import { wavDe } from './voz.js';
import { debeSonar, SONIDO_POR_DEFECTO } from './sonidoAviso.js';
import { matchesKeyword } from './mentions.js';

interface Compartido {
  cita: { nombre: string; cuerpo: string; autor: string; quiero: string }[];
  plegar: { nombre: string; lineas: number; ancho: number; visibles: number }[];
  plegarTexto: {
    nombre: string;
    antes?: string;
    repite: string;
    veces: number;
    acaba: string;
    letras: number;
  }[];
  canales: { texto: string; quiero: [string, string][] }[];
  misCanales: string[];
  recientes: { lista: string[]; emoji: string; quiero: string[] }[];
  rapidas: { recientes: string[]; quiero: string[] }[];
  reloj: [number, string][];
  teclas: [string, string][];
  silenciado: { nombre: string; medidas: [number, number, boolean][] }[];
  zoom: [number, 1 | -1, number][];
  arrastre: [number, number, number, number][];
  dia: { instantes: string[]; inicio: string; quiero: number }[];
  respuestas: [string, string][];
  ocupados: [string, boolean][];
  usar: [string, string, string][];
  recordatorios: {
    lista: [string, string, number][];
    ahora: number;
    vencidos: string[];
    quedan: string[];
  };
  enviar: { mayus: boolean; ctrl: boolean; conCtrl: boolean; quiero: boolean }[];
  sonido: {
    nombre: string;
    clase?: string;
    nivel?: string;
    tipo?: string;
    sinCanal?: boolean;
    propio?: boolean;
    personal?: boolean;
    bloqueado?: boolean;
    silencio?: boolean;
    silenciado?: boolean;
    activo?: boolean;
    foco?: boolean;
    directos?: boolean;
    resto?: boolean;
    quiero: boolean;
  }[];
  palabrasClave: { texto: string; claves: string[]; quiero: boolean }[];
  voz: { pcm: number[]; wav: string };
}

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/rooms/testdata/compartido.json', import.meta.url),
).json()) as Compartido;

describe('los mismos casos que la app nativa', () => {
  test('citar', () => {
    for (const c of casos.cita) expect(cuerpoCitado(c.cuerpo, c.autor), c.nombre).toBe(c.quiero);
  });

  test('plegar un mensaje largo', () => {
    for (const c of casos.plegar) {
      const r = cuerpoPlegado(Array(c.lineas).fill('x'.repeat(c.ancho)).join('\n'));
      expect(r === null ? 0 : r.split('\n').length, c.nombre).toBe(c.visibles);
    }
    for (const c of casos.plegarTexto) {
      const r = cuerpoPlegado((c.antes ?? '') + c.repite.repeat(c.veces))!;
      expect(r.endsWith(c.acaba), c.nombre).toBe(true);
      expect([...r].length, c.nombre).toBe(c.letras);
    }
  });

  test('#canal: solo los propios, enteros y sin distinguir mayúsculas', () => {
    const patron = patronDeCanales(casos.misCanales);
    for (const c of casos.canales) {
      expect(partirCanales(c.texto, patron).map((t) => [t.texto, t.canal ?? ''])).toEqual(c.quiero);
    }
    expect(patronDeCanales([])).toBeNull();
  });

  test('emoji recientes y barra rápida', () => {
    for (const c of casos.recientes) expect(anadirReciente(c.lista, c.emoji)).toEqual(c.quiero);
    for (const c of casos.rapidas) expect(rapidas(c.recientes)).toEqual(c.quiero);
    const muchos = Array.from({ length: 30 }, (_, i) => String(i));
    expect(anadirReciente(muchos, 'x').length).toBe(16);
  });

  test('las teclas y el reloj de la llamada', () => {
    for (const [s, quiero] of casos.reloj) expect(relojDeLlamada(s)).toBe(quiero);
    const suelta = { ctrlKey: false, metaKey: false, altKey: false, repeat: false };
    for (const [key, quiero] of casos.teclas)
      expect(accionDeTecla({ ...suelta, key }) ?? '').toBe(quiero);
    expect(accionDeTecla({ ...suelta, key: 'm', metaKey: true })).toBeNull();
    expect(accionDeTecla({ ...suelta, key: 'm', repeat: true })).toBeNull();
  });

  test('«estás silenciado»', () => {
    for (const c of casos.silenciado) {
      let estado = { ...SILENCIADO_INICIAL };
      for (const [ahora, nivel, quiero] of c.medidas) {
        const r = medirSilenciado(estado, nivel, ahora);
        estado = r.estado;
        expect(r.avisa, `${c.nombre} en ${ahora}`).toBe(quiero);
      }
    }
  });

  test('zoom y arrastre del visor', () => {
    for (const [z, paso, quiero] of casos.zoom) expect(zoomSiguiente(z, paso)).toBe(quiero);
    for (const [d, img, caja, quiero] of casos.arrastre)
      expect(acotarArrastre(d, img, caja)).toBe(quiero);
  });

  test('el mensaje de un día', () => {
    for (const c of casos.dia) {
      const ms = c.instantes.map((createdAt, i) => ({ id: String(i), createdAt }));
      expect(Number(elegirDelDia(ms, Date.parse(c.inicio))?.id ?? -1)).toBe(c.quiero);
    }
  });

  test('nombres de las respuestas guardadas', () => {
    for (const [s, quiero] of casos.respuestas) expect(nombreDeRespuesta(s)).toBe(quiero);
    for (const [antes, texto, quiero] of casos.usar)
      expect(textoConRespuesta(antes, texto)).toBe(quiero);
    for (const [s, quiero] of casos.ocupados)
      expect(nombreOcupado(s, [{ name: 'jira' }])).toBe(quiero);
  });

  test('recordatorios vencidos', () => {
    let lista: Recordatorio[] = [];
    for (const [canal, mensaje, cuando] of casos.recordatorios.lista)
      lista = conRecordatorio(lista, { canal, mensaje, cuando });
    const r = repartir(lista, casos.recordatorios.ahora);
    expect(r.vencidos.map((x) => x.mensaje)).toEqual(casos.recordatorios.vencidos);
    expect(r.quedan.map((x) => x.mensaje)).toEqual(casos.recordatorios.quedan);
    // Pedirlo otra vez lo cambia de hora, no lo duplica.
    expect(conRecordatorio(lista, { canal: 'c1', mensaje: 'm1', cuando: 9 }).length).toBe(3);
  });

  test('la tecla que envía', () => {
    for (const c of casos.enviar) {
      const e = { key: 'Enter', shiftKey: c.mayus, metaKey: false };
      expect(enviaLaTecla({ ...e, ctrlKey: c.ctrl }, c.conCtrl)).toBe(c.quiero);
      expect(enviaLaTecla({ ...e, ctrlKey: false, metaKey: c.ctrl }, c.conCtrl)).toBe(c.quiero);
    }
  });

  test('qué mensajes suenan', () => {
    for (const c of casos.sonido) {
      const canal = c.sinCanal
        ? undefined
        : {
            kind: c.clase ?? 'channel',
            muted: c.silenciado ?? false,
            notifyLevel: c.nivel ?? 'all',
          };
      const suena = debeSonar({ mine: c.propio ?? false, type: c.tipo ?? 'user' }, canal, {
        personal: c.personal ?? false,
        canalActivo: c.activo ?? false,
        ventanaConFoco: c.foco ?? false,
        bloqueado: c.bloqueado ?? false,
        silencio: c.silencio ?? false,
        prefs: {
          directos: c.directos ?? SONIDO_POR_DEFECTO.directos,
          resto: c.resto ?? SONIDO_POR_DEFECTO.resto,
        },
      });
      expect(suena, c.nombre).toBe(c.quiero);
    }
    for (const c of casos.palabrasClave)
      expect(matchesKeyword(c.texto, c.claves), `${c.texto} / ${c.claves.join()}`).toBe(c.quiero);
  });

  test('el WAV de un mensaje de voz', () => {
    const b = wavDe(Int16Array.from(casos.voz.pcm));
    expect(Buffer.from(b).toString('base64')).toBe(casos.voz.wav);
  });
});
