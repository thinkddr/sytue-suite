/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, it } from 'bun:test';
import {
  avisoDeListaUE,
  claveDelPieDeRevocacion,
  claveDeMotivo,
  claveDeVeredicto,
  lineasDeRevocacion,
  peorVeredicto,
  rangoDePaginas,
  textoDeFuente,
  textosDeLTV,
  tonoDeVeredicto,
  type FirmaVerificada,
  type FuenteConfianza,
  type Veredicto,
} from './verificacion.js';
import { en } from '../i18n/messages/en';

const firma = (veredicto: Veredicto): FirmaVerificada => ({
  tipo: 'pades',
  veredicto,
  integra: true,
  cubre_todo: true,
  confianza: 'confiable',
  cambios: { bytes_firmados: 1, bytes_totales: 1, revisiones: 0, alcance: 'ninguno' },
});

describe('verificación de firmas', () => {
  it('cada veredicto y cada motivo del motor tiene texto en el catálogo', () => {
    const veredictos: Veredicto[] = ['valida', 'indeterminada', 'modificada', 'invalida'];
    for (const v of veredictos) expect(claveDeVeredicto(v) in en).toBe(true);
    // Los códigos de `domain.Motivo*`: si el motor añade uno y aquí no, se ve.
    const motivos = [
      'rango',
      'formato',
      'integridad',
      'certificacion',
      'cambios',
      'sin_anclas',
      'no_confiable',
      'caducado',
      'sello_invalido',
      'sello_no_confiable',
      'limite',
      'serie_negativa',
      'sin_atributos',
      'algoritmo_debil',
      'revocado',
      'formulario_relleno',
    ];
    for (const m of motivos) expect(claveDeMotivo(m) in en).toBe(true);
    expect(new Set(motivos.map(claveDeMotivo)).size).toBe(motivos.length);
  });

  it('un motivo desconocido no se enseña en bruto', () => {
    expect(claveDeMotivo('inventado')).toBe('pdf.verify.reason.formato');
  });

  it('solo «válida» es verde; «indeterminada» ni acusa ni da el visto bueno', () => {
    expect(tonoDeVeredicto('valida')).toBe('ok');
    expect(tonoDeVeredicto('indeterminada')).toBe('neutro');
    expect(tonoDeVeredicto('modificada')).toBe('peligro');
    expect(tonoDeVeredicto('invalida')).toBe('peligro');
  });

  it('manda la peor firma', () => {
    expect(peorVeredicto([])).toBeNull();
    expect(peorVeredicto([firma('valida'), firma('valida')])).toBe('valida');
    expect(peorVeredicto([firma('valida'), firma('indeterminada')])).toBe('indeterminada');
    expect(peorVeredicto([firma('indeterminada'), firma('invalida'), firma('modificada')])).toBe(
      'invalida',
    );
  });

  it('agrupa las páginas cambiadas en rangos', () => {
    expect(rangoDePaginas([])).toBe('');
    expect(rangoDePaginas([3])).toBe('3');
    expect(rangoDePaginas([9, 5, 6, 7, 3, 3])).toBe('3, 5-7, 9');
  });

  it('la revocación: incrustada o en línea, con fuente y motivo, y lo que no se pudo comprobar', () => {
    const f = firma('valida');
    const fecha = '2026-12-01T10:00:00Z';
    expect(lineasDeRevocacion(f, 'es')).toEqual([]);
    expect(
      lineasDeRevocacion({ ...f, revocacion: 'vigente', revocacion_fecha: fecha }, 'es').map(
        (l) => l.clave,
      ),
    ).toEqual(['pdf.verify.notRevoked']);
    const enLinea = lineasDeRevocacion(
      {
        ...f,
        revocacion: 'vigente',
        revocacion_fecha: fecha,
        revocacion_origen: 'en_linea',
        revocacion_fuente: 'crl',
      },
      'es',
    );
    expect(enLinea.map((l) => [l.clave, l.vars?.source, l.tono])).toEqual([
      ['pdf.verify.notRevokedOnline', 'CRL', 'sutil'],
    ]);
    const revocada = lineasDeRevocacion(
      {
        ...firma('invalida'),
        revocacion: 'revocado',
        revocacion_fecha: fecha,
        revocacion_origen: 'en_linea',
        revocacion_fuente: 'ocsp',
        revocacion_motivo: 'clave_comprometida',
      },
      'es',
    );
    expect(revocada.map((l) => [l.clave, l.tono])).toEqual([
      ['pdf.verify.revokedOnline', 'peligro'],
      ['pdf.verify.revocationReason.clave_comprometida', 'sutil'],
    ]);
    expect(
      lineasDeRevocacion({ ...f, revocacion: 'revocado', revocacion_fecha: fecha }, 'es')[0]?.clave,
    ).toBe('pdf.verify.revokedEmbedded');
    // Lo que no se pudo comprobar se dice, sin tono de peligro: no invalida.
    expect(lineasDeRevocacion({ ...f, revocacion_no_comprobada: 'sin_respuesta' }, 'es')).toEqual([
      { clave: 'pdf.verify.revocationUnchecked', tono: 'sutil' },
    ]);
    expect(claveDelPieDeRevocacion({ firmas: [], anclas: true })).toBe('pdf.verify.revocation');
    expect(claveDelPieDeRevocacion({ firmas: [], anclas: true, revocacion_en_linea: true })).toBe(
      'pdf.verify.revocationOnline',
    );
    // Cada motivo de baja del motor (motivosDeBaja) tiene su texto.
    for (const m of [
      'clave_comprometida',
      'autoridad_comprometida',
      'afiliacion_cambiada',
      'sustituido',
      'cese_de_actividad',
      'suspendido',
      'privilegio_retirado',
      'autoridad_atributos_comprometida',
    ] as const) {
      const [, motivo] = lineasDeRevocacion(
        { ...f, revocacion: 'revocado', revocacion_motivo: m },
        'es',
      );
      expect(motivo?.clave !== undefined && motivo.clave in en).toBe(true);
    }
  });

  it('cada fuente de confianza dice cuál es, y una desconocida no se enseña', () => {
    expect(textoDeFuente({ tipo: 'anclas' })?.clave).toBe('pdf.verify.source.anchors');
    expect(textoDeFuente({ tipo: 'sistema' })?.clave).toBe('pdf.verify.source.system');
    expect(
      textoDeFuente({ tipo: 'lista_ue', pais: 'PT', prestador: 'Prestador', servicio: 'CA' }),
    ).toEqual({
      clave: 'pdf.verify.source.eu',
      vars: { country: 'PT', provider: 'Prestador', service: 'CA' },
    });
    expect(textoDeFuente(undefined)).toBeNull();
    expect(textoDeFuente({ tipo: 'inventada' } as unknown as FuenteConfianza)).toBeNull();
  });

  it('la lista de la UE dice de cuándo es la copia, o que aún no hay ninguna', () => {
    const copia = '2026-12-01T10:00:00Z';
    expect(avisoDeListaUE(undefined, 'es')).toBeNull();
    expect(avisoDeListaUE({ disponible: false }, 'es')?.clave).toBe('pdf.verify.euList.none');
    expect(avisoDeListaUE({ disponible: true, copia }, 'es')?.clave).toBe('pdf.verify.euList.copy');
    expect(avisoDeListaUE({ disponible: true, copia, de_cache: true }, 'es')?.clave).toBe(
      'pdf.verify.euList.offline',
    );
    // Caducada manda sobre «de la copia guardada»: es lo que hay que saber.
    const caducada = avisoDeListaUE(
      { disponible: true, copia, de_cache: true, caducada: true },
      'es',
    );
    expect(caducada?.clave).toBe('pdf.verify.euList.stale');
    expect(caducada?.vars?.date).toContain('2026');
  });

  it('la validación a largo plazo dice lo que reunió y, sobre todo, lo que no', () => {
    const base = { firmas: 2, preguntados: 0, sinRevocacion: 0, sellado: false, enLinea: true };
    const claves = (l: typeof base) => textosDeLTV(l, 'es').map((x) => x.clave);
    expect(claves(base)).toEqual(['pdf.saved.ltv']);
    expect(textosDeLTV(base, 'es')[0]?.vars?.count).toBe('2');
    expect(claves({ ...base, preguntados: 3, sellado: true })).toEqual([
      'pdf.saved.ltv',
      'pdf.saved.ltv.asked',
      'pdf.saved.ltv.stamped',
    ]);
    // Lo que falta se dice; y, con la consulta en línea apagada, también por qué.
    expect(claves({ ...base, sinRevocacion: 1 })).toEqual([
      'pdf.saved.ltv',
      'pdf.saved.ltv.missing',
    ]);
    expect(claves({ ...base, sinRevocacion: 1, enLinea: false })).toEqual([
      'pdf.saved.ltv',
      'pdf.saved.ltv.missing',
      'pdf.saved.ltv.offline',
    ]);
    for (const k of ['pdf.saved.ltv', 'pdf.saved.ltv.missing', 'pdf.ltv.stamp'] as const)
      expect(en[k]).toBeDefined();
  });
});
