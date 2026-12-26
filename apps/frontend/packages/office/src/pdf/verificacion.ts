/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Verificación de las firmas de un PDF recibido: los tipos del informe que da
 * `/api/v1/pdf/verify` y lo poco que la pantalla decide por su cuenta. TODO el
 * juicio (integridad, cambios posteriores, sello, confianza) es del motor; aquí
 * solo se traduce a claves de catálogo y a un tono, para que una firma que
 * falla nunca se pinte igual que una que no se sabe comprobar.
 */
import type { FirmaLeida } from './api';
import type { DocsKey } from '../i18n';

export type Veredicto = 'valida' | 'indeterminada' | 'modificada' | 'invalida';

/** Códigos estables de `domain.Motivo*`. */
export type Motivo =
  | 'rango'
  | 'formato'
  | 'integridad'
  | 'certificacion'
  | 'cambios'
  | 'sin_anclas'
  | 'no_confiable'
  | 'caducado'
  | 'sello_invalido'
  | 'sello_no_confiable'
  | 'limite'
  | 'serie_negativa'
  | 'sin_atributos'
  | 'algoritmo_debil'
  | 'revocado'
  | 'formulario_relleno';

export interface CertificadoLeido {
  sujeto: string;
  organizacion?: string;
  emisor: string;
  serie: string;
  desde: string;
  hasta: string;
  cualificado?: boolean;
  dispositivo_seguro?: boolean;
}

/** Quién respalda una cadena de confianza (ADR 0094): las anclas configuradas,
 *  la lista de confianza de la UE o el almacén del sistema. */
export interface FuenteConfianza {
  tipo: 'anclas' | 'lista_ue' | 'sistema';
  pais?: string;
  prestador?: string;
  servicio?: string;
  /** De cuándo es la copia de la lista nacional que lo dice. */
  copia?: string;
  copia_caducada?: boolean;
}

/** Lo que el informe dice de la lista de la UE si está activada; sin ella, no viene. */
export interface EstadoListaUE {
  /** Falso: activada, pero sin ninguna copia verificada todavía; no se ha usado. */
  disponible: boolean;
  copia?: string;
  /** La copia es la última guardada: esta vez no se pudo renovar. */
  de_cache?: boolean;
  caducada?: boolean;
  paises?: number;
  /** Países cuya lista no se pudo verificar. */
  fuera?: string[];
}

export interface SelloLeido {
  fecha?: string;
  autoridad?: string;
  integro: boolean;
  confianza: 'confiable' | 'no_confiable' | 'sin_anclas';
  fuente?: FuenteConfianza;
}

export interface CambiosPosteriores {
  bytes_firmados: number;
  bytes_totales: number;
  revisiones: number;
  /** «formulario»: después solo se rellenaron campos, que la firma permite. */
  alcance: 'ninguno' | 'permitidos' | 'formulario' | 'otros';
  paginas?: number[];
  objetos?: number;
  /** Nombres de los campos rellenados después de firmar. */
  campos?: string[];
  /**
   * Páginas con comentarios añadidos, cambiados o quitados que una certificación
   * /P 3 permite: no cambian el veredicto, pero lo que se ve ya no es solo lo
   * certificado.
   */
  comentarios?: number[];
}

export interface FirmaVerificada extends FirmaLeida {
  tipo: string;
  veredicto: Veredicto;
  motivos?: string[];
  integra: boolean;
  firmante?: CertificadoLeido;
  cadena?: CertificadoLeido[];
  confianza: 'confiable' | 'no_confiable' | 'sin_anclas';
  /** Quién respalda la cadena, si es de confianza. */
  fuente_confianza?: FuenteConfianza;
  /** «cualificada»: la lista de la UE la respalda como firma cualificada. */
  nivel?: 'cualificada';
  hora_referencia?: string;
  sello?: SelloLeido;
  cambios: CambiosPosteriores;
  certificacion?: number;
  /** Lo que dicen los datos de revocación (incrustados o preguntados en línea);
   *  vacío si no hay ninguno que decida. */
  revocacion?: 'vigente' | 'revocado';
  revocacion_fecha?: string;
  /** De dónde sale `revocacion`: el PDF o la consulta al emisor (ADR 0093). */
  revocacion_origen?: 'incrustada' | 'en_linea';
  revocacion_fuente?: 'ocsp' | 'crl';
  /** El motivo de una baja (RFC 5280 §5.3.1); vacío si no lo dice. */
  revocacion_motivo?: MotivoBaja;
  /** Con la consulta en línea encendida, por qué no decidió. No cambia el veredicto. */
  revocacion_no_comprobada?:
    'sin_emisor' | 'sin_direccion' | 'sin_respuesta' | 'no_concluyente' | 'limite';
}

export interface InformeVerificacion {
  firmas: FirmaVerificada[] | null;
  /** Falso: el despliegue no tiene en quién confiar y la identidad no se juzga. */
  anclas: boolean;
  /** Si la revocación que el PDF no trae se pregunta en línea (ADR 0093). Ausente
   *  en un motor que aún no lo sabe hacer: entonces no se pregunta. */
  revocacion_en_linea?: boolean;
  lista_ue?: EstadoListaUE;
}

/** Motivos de baja de un certificado, con el código estable del motor. */
export type MotivoBaja =
  | 'clave_comprometida'
  | 'autoridad_comprometida'
  | 'afiliacion_cambiada'
  | 'sustituido'
  | 'cese_de_actividad'
  | 'suspendido'
  | 'privilegio_retirado'
  | 'autoridad_atributos_comprometida';

const MOTIVOS_BAJA: Record<MotivoBaja, DocsKey> = {
  clave_comprometida: 'pdf.verify.revocationReason.clave_comprometida',
  autoridad_comprometida: 'pdf.verify.revocationReason.autoridad_comprometida',
  afiliacion_cambiada: 'pdf.verify.revocationReason.afiliacion_cambiada',
  sustituido: 'pdf.verify.revocationReason.sustituido',
  cese_de_actividad: 'pdf.verify.revocationReason.cese_de_actividad',
  suspendido: 'pdf.verify.revocationReason.suspendido',
  privilegio_retirado: 'pdf.verify.revocationReason.privilegio_retirado',
  autoridad_atributos_comprometida: 'pdf.verify.revocationReason.autoridad_atributos_comprometida',
};

/** Una línea de la ficha sobre la revocación: su clave, sus variables y su tono. */
export interface LineaDeRevocacion {
  clave: DocsKey;
  vars?: Record<string, string>;
  tono: 'sutil' | 'peligro';
}

/** Lo que la ficha dice de la revocación: no revocado o revocado (con fecha, fuente
 *  si se preguntó en línea, y motivo), o que no se pudo comprobar en línea, que NO
 *  invalida. Sin nada que decir, ninguna línea. */
export function lineasDeRevocacion(f: FirmaVerificada, locale: string): LineaDeRevocacion[] {
  const date = fechaCorta(f.revocacion_fecha, locale);
  const source = f.revocacion_fuente === 'crl' ? 'CRL' : 'OCSP';
  const enLinea = f.revocacion_origen === 'en_linea';
  if (f.revocacion === 'vigente') {
    return [
      enLinea
        ? { clave: 'pdf.verify.notRevokedOnline', vars: { source, date }, tono: 'sutil' }
        : { clave: 'pdf.verify.notRevoked', vars: { date }, tono: 'sutil' },
    ];
  }
  if (f.revocacion === 'revocado') {
    const out: LineaDeRevocacion[] = [
      enLinea
        ? { clave: 'pdf.verify.revokedOnline', vars: { source, date }, tono: 'peligro' }
        : { clave: 'pdf.verify.revokedEmbedded', vars: { date }, tono: 'peligro' },
    ];
    const motivo =
      f.revocacion_motivo && (MOTIVOS_BAJA as Record<string, DocsKey>)[f.revocacion_motivo];
    if (motivo) out.push({ clave: motivo, tono: 'sutil' });
    return out;
  }
  if (f.revocacion_no_comprobada)
    return [{ clave: 'pdf.verify.revocationUnchecked', tono: 'sutil' }];
  return [];
}

/** El pie del informe: si la revocación que falta se pregunta en línea, o no. */
export function claveDelPieDeRevocacion(informe: InformeVerificacion): DocsKey {
  return informe.revocacion_en_linea ? 'pdf.verify.revocationOnline' : 'pdf.verify.revocation';
}

/** Un texto del catálogo con sus variables. */
export interface Texto {
  clave: DocsKey;
  vars?: Record<string, string>;
}

/** Lo que el servicio cuenta al añadir la validación a largo plazo (`X-Sytue-Ltv-*`). */
export interface InformeLTV {
  /** Firmas que quedan con su /VRI. */
  firmas: number;
  /** Respuestas OCSP o CRL preguntadas en línea. */
  preguntados: number;
  /** Certificados que siguen sin un dato de revocación que valga. */
  sinRevocacion: number;
  /** Se añadió un sello de documento (B-LTA). */
  sellado: boolean;
  /** La revocación que faltaba se podía preguntar en línea. */
  enLinea: boolean;
}

/**
 * El aviso tras añadir la validación a largo plazo, por partes. Lo que falta se
 * dice, y por qué: un documento al que no se le pudo reunir la revocación de un
 * certificado no se anuncia igual que uno completo, que es lo que un validador
 * dentro de unos años va a echar de menos.
 */
export function textosDeLTV(l: InformeLTV, locale: string): Texto[] {
  const n = (v: number) => ({ count: v.toLocaleString(locale) });
  const out: Texto[] = [{ clave: 'pdf.saved.ltv', vars: n(l.firmas) }];
  if (l.preguntados > 0) out.push({ clave: 'pdf.saved.ltv.asked', vars: n(l.preguntados) });
  if (l.sinRevocacion > 0) {
    out.push({ clave: 'pdf.saved.ltv.missing', vars: n(l.sinRevocacion) });
    if (!l.enLinea) out.push({ clave: 'pdf.saved.ltv.offline' });
  }
  if (l.sellado) out.push({ clave: 'pdf.saved.ltv.stamped' });
  return out;
}

/** Quién respalda la cadena, como texto. Una fuente que el motor añada y aquí no
 *  se conozca no se enseña: decir «de confianza» con un porqué inventado es
 *  justo lo que esta línea está para evitar. */
export function textoDeFuente(f: FuenteConfianza | undefined): Texto | null {
  switch (f?.tipo) {
    case 'anclas':
      return { clave: 'pdf.verify.source.anchors' };
    case 'lista_ue':
      return {
        clave: 'pdf.verify.source.eu',
        vars: { country: f.pais ?? '', provider: f.prestador ?? '', service: f.servicio ?? '' },
      };
    case 'sistema':
      return { clave: 'pdf.verify.source.system' };
    default:
      return null;
  }
}

/** La línea de la lista de la UE bajo el informe: sin copia (no se ha usado),
 *  caducada, la guardada porque no se pudo renovar, o al día. Sin la lista
 *  activada, nada: el informe no habla de lo que el despliegue no usa. */
export function avisoDeListaUE(e: EstadoListaUE | undefined, locale: string): Texto | null {
  if (!e) return null;
  if (!e.disponible) return { clave: 'pdf.verify.euList.none' };
  const vars = { date: fechaCorta(e.copia, locale) };
  if (e.caducada) return { clave: 'pdf.verify.euList.stale', vars };
  if (e.de_cache) return { clave: 'pdf.verify.euList.offline', vars };
  return { clave: 'pdf.verify.euList.copy', vars };
}

const MOTIVOS: Record<Motivo, DocsKey> = {
  rango: 'pdf.verify.reason.rango',
  formato: 'pdf.verify.reason.formato',
  integridad: 'pdf.verify.reason.integridad',
  certificacion: 'pdf.verify.reason.certificacion',
  cambios: 'pdf.verify.reason.cambios',
  sin_anclas: 'pdf.verify.reason.sin_anclas',
  no_confiable: 'pdf.verify.reason.no_confiable',
  caducado: 'pdf.verify.reason.caducado',
  sello_invalido: 'pdf.verify.reason.sello_invalido',
  sello_no_confiable: 'pdf.verify.reason.sello_no_confiable',
  limite: 'pdf.verify.reason.limite',
  serie_negativa: 'pdf.verify.reason.serie_negativa',
  sin_atributos: 'pdf.verify.reason.sin_atributos',
  algoritmo_debil: 'pdf.verify.reason.algoritmo_debil',
  revocado: 'pdf.verify.reason.revocado',
  formulario_relleno: 'pdf.verify.reason.formulario_relleno',
};

/** Clave del texto de un motivo; uno que el motor añada y aquí no se conozca
 *  cae en el genérico en vez de enseñar un código en bruto. */
export function claveDeMotivo(m: string): DocsKey {
  return (MOTIVOS as Record<string, DocsKey>)[m] ?? 'pdf.verify.reason.formato';
}

const VEREDICTOS: Record<Veredicto, DocsKey> = {
  valida: 'pdf.verify.verdict.valida',
  indeterminada: 'pdf.verify.verdict.indeterminada',
  modificada: 'pdf.verify.verdict.modificada',
  invalida: 'pdf.verify.verdict.invalida',
};

export function claveDeVeredicto(v: Veredicto): DocsKey {
  return VEREDICTOS[v] ?? VEREDICTOS.indeterminada;
}

/** Tono visual del veredicto: solo «válida» es verde; «indeterminada» no es un
 *  fallo ni un visto bueno, así que se queda en neutro. */
export function tonoDeVeredicto(v: Veredicto): 'ok' | 'neutro' | 'peligro' {
  if (v === 'valida') return 'ok';
  if (v === 'indeterminada') return 'neutro';
  return 'peligro';
}

/** El peor veredicto de una lista, que es el que manda para decir «este
 *  documento está bien». Sin firmas no hay veredicto. */
export function peorVeredicto(firmas: readonly FirmaVerificada[]): Veredicto | null {
  const orden: Veredicto[] = ['invalida', 'modificada', 'indeterminada', 'valida'];
  for (const v of orden) if (firmas.some((f) => f.veredicto === v)) return v;
  return null;
}

/** «3, 5-7, 9»: las páginas cambiadas sin una lista interminable. */
export function rangoDePaginas(paginas: readonly number[]): string {
  const orden = [...new Set(paginas)].sort((a, b) => a - b);
  const trozos: string[] = [];
  for (let i = 0; i < orden.length;) {
    let j = i;
    while (j + 1 < orden.length && orden[j + 1] === (orden[j] ?? 0) + 1) j++;
    trozos.push(j > i ? `${orden[i]}-${orden[j]}` : `${orden[i]}`);
    i = j + 1;
  }
  return trozos.join(', ');
}

/** Fecha ISO del motor a fecha legible; si no se puede leer, se deja tal cual. */
export function fechaCorta(iso: string | undefined, locale: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(d);
}
