/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «PDF en blanco»: crear el fichero y abrirlo. Sytue CertiPDF se abre por RUTA
 * de Drive, no por identificador de documento, así que empezar de cero es subir
 * un PDF de una página (pdf/blanco.ts) por `/api/pdf-abrir` —el mismo endpoint
 * que usa «abrir un PDF del ordenador»: ya crea la carpeta /PDF, evita
 * colisiones de nombre y valida que lo que llega es un PDF— y navegar a él.
 * Lo comparten la portada conjunta de Docs y la de CertiPDF.
 */
import type { Locale } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import { pdfEnBlanco } from './blanco';

/** Las ocho plantillas disponibles en el motor (`pdfplantillas.go`). */
export const PLANTILLAS_PDF = [
  'blanco',
  'rayado',
  'cuadricula',
  'puntos',
  'factura',
  'acta',
  'carta',
  'informe',
] as const;

export type TipoPlantillaPdf = (typeof PLANTILLAS_PDF)[number];

/** Tamaños de papel que admite `CrearDesdePlantillaPDF`. */
export const TAMANOS_PLANTILLA = ['a4', 'carta', 'a5', 'a3'] as const;

export type TamanoPlantillaPdf = (typeof TAMANOS_PLANTILLA)[number];

/** Opciones de `CrearDesdePlantillaPDF` (`op=plantilla`). */
export interface OpcionesPlantillaPdf {
  plantilla: TipoPlantillaPdf;
  tamano?: TamanoPlantillaPdf | undefined;
  horizontal?: boolean | undefined;
  paginas?: number | undefined;
  titulo?: string | undefined;
  etiquetas?: Record<string, string> | undefined;
}

/** Tope de páginas que genera una sola plantilla (`maxPaginasPlantilla`). */
export const MAX_PAGINAS_PLANTILLA = 20;

const ETIQUETAS_EN: Record<string, string> = {
  'factura.titulo': 'Invoice',
  'factura.numero': 'Invoice No.',
  'factura.fecha': 'Date',
  'factura.vencimiento': 'Due date',
  'factura.emisor': 'From',
  'factura.cliente': 'Bill to',
  'factura.concepto': 'Description',
  'factura.cantidad': 'Qty',
  'factura.precio': 'Price',
  'factura.importe': 'Amount',
  'factura.subtotal': 'Subtotal',
  'factura.impuestos': 'Tax',
  'factura.total': 'Total',
  'factura.notas': 'Notes and payment terms',
  'acta.titulo': 'Meeting minutes',
  'acta.fecha': 'Date',
  'acta.hora': 'Time',
  'acta.lugar': 'Location',
  'acta.asistentes': 'Attendees',
  'acta.orden': 'Agenda',
  'acta.acuerdos': 'Agreements and decisions',
  'acta.tareas': 'Action items',
  'acta.accion': 'Action',
  'acta.responsable': 'Owner',
  'acta.plazo': 'Due',
  'carta.remitente': 'From',
  'carta.fecha': 'Date',
  'carta.destinatario': 'To',
  'carta.asunto': 'Subject',
  'carta.despedida': 'Sincerely,',
  'carta.firma': 'Signature',
  'informe.titulo': 'Report',
  'informe.autor': 'Author',
  'informe.fecha': 'Date',
  'informe.version': 'Version',
  'informe.resumen': '1. Executive summary',
  'informe.contenido': '2. Details',
  'informe.conclusiones': '3. Conclusions and next steps',
};

const ETIQUETAS_POR_IDIOMA: Partial<Record<Locale, Record<string, string>>> = {
  en: ETIQUETAS_EN,
  fr: {
    'factura.titulo': 'Facture',
    'factura.numero': 'N° de facture',
    'factura.fecha': 'Date',
    'factura.vencimiento': 'Échéance',
    'factura.emisor': 'Émetteur',
    'factura.cliente': 'Client',
    'factura.concepto': 'Description',
    'factura.cantidad': 'Qté',
    'factura.precio': 'Prix',
    'factura.importe': 'Montant',
    'factura.subtotal': 'Sous-total',
    'factura.impuestos': 'Taxes',
    'factura.total': 'Total',
    'factura.notas': 'Notes et conditions de paiement',
    'acta.titulo': 'Compte rendu de réunion',
    'acta.fecha': 'Date',
    'acta.hora': 'Heure',
    'acta.lugar': 'Lieu',
    'acta.asistentes': 'Participants',
    'acta.orden': 'Ordre du jour',
    'acta.acuerdos': 'Accords et décisions',
    'acta.tareas': 'Actions et responsables',
    'acta.accion': 'Action',
    'acta.responsable': 'Responsable',
    'acta.plazo': 'Échéance',
    'carta.remitente': 'Expéditeur',
    'carta.fecha': 'Date',
    'carta.destinatario': 'Destinataire',
    'carta.asunto': 'Objet',
    'carta.despedida': 'Cordialement,',
    'carta.firma': 'Signature',
    'informe.titulo': 'Rapport',
    'informe.autor': 'Auteur',
    'informe.fecha': 'Date',
    'informe.version': 'Version',
    'informe.resumen': '1. Synthèse',
    'informe.contenido': '2. Développement',
    'informe.conclusiones': '3. Conclusions et prochaines étapes',
  },
  de: {
    'factura.titulo': 'Rechnung',
    'factura.numero': 'Rechnungsnr.',
    'factura.fecha': 'Datum',
    'factura.vencimiento': 'Fällig am',
    'factura.emisor': 'Absender',
    'factura.cliente': 'Kunde',
    'factura.concepto': 'Beschreibung',
    'factura.cantidad': 'Menge',
    'factura.precio': 'Preis',
    'factura.importe': 'Betrag',
    'factura.subtotal': 'Zwischensumme',
    'factura.impuestos': 'Steuer',
    'factura.total': 'Gesamt',
    'factura.notas': 'Hinweise und Zahlungsbedingungen',
    'acta.titulo': 'Sitzungsprotokoll',
    'acta.fecha': 'Datum',
    'acta.hora': 'Uhrzeit',
    'acta.lugar': 'Ort',
    'acta.asistentes': 'Teilnehmer',
    'acta.orden': 'Tagesordnung',
    'acta.acuerdos': 'Beschlüsse und Entscheidungen',
    'acta.tareas': 'Aufgaben und Verantwortliche',
    'acta.accion': 'Aufgabe',
    'acta.responsable': 'Verantwortlich',
    'acta.plazo': 'Frist',
    'carta.remitente': 'Absender',
    'carta.fecha': 'Datum',
    'carta.destinatario': 'Empfänger',
    'carta.asunto': 'Betreff',
    'carta.despedida': 'Mit freundlichen Grüßen,',
    'carta.firma': 'Unterschrift',
    'informe.titulo': 'Bericht',
    'informe.autor': 'Autor',
    'informe.fecha': 'Datum',
    'informe.version': 'Version',
    'informe.resumen': '1. Zusammenfassung',
    'informe.contenido': '2. Ausführung',
    'informe.conclusiones': '3. Fazit und nächste Schritte',
  },
  it: {
    'factura.titulo': 'Fattura',
    'factura.numero': 'N. fattura',
    'factura.fecha': 'Data',
    'factura.vencimiento': 'Scadenza',
    'factura.emisor': 'Emittente',
    'factura.cliente': 'Cliente',
    'factura.concepto': 'Descrizione',
    'factura.cantidad': 'Qtà',
    'factura.precio': 'Prezzo',
    'factura.importe': 'Importo',
    'factura.subtotal': 'Subtotale',
    'factura.impuestos': 'Imposte',
    'factura.total': 'Totale',
    'factura.notas': 'Note e condizioni di pagamento',
    'acta.titulo': 'Verbale di riunione',
    'acta.fecha': 'Data',
    'acta.hora': 'Ora',
    'acta.lugar': 'Luogo',
    'acta.asistentes': 'Partecipanti',
    'acta.orden': 'Ordine del giorno',
    'acta.acuerdos': 'Accordi e decisioni',
    'acta.tareas': 'Azioni e responsabili',
    'acta.accion': 'Azione',
    'acta.responsable': 'Responsabile',
    'acta.plazo': 'Scadenza',
    'carta.remitente': 'Mittente',
    'carta.fecha': 'Data',
    'carta.destinatario': 'Destinatario',
    'carta.asunto': 'Oggetto',
    'carta.despedida': 'Cordiali saluti,',
    'carta.firma': 'Firma',
    'informe.titulo': 'Relazione',
    'informe.autor': 'Autore',
    'informe.fecha': 'Data',
    'informe.version': 'Versione',
    'informe.resumen': '1. Sintesi',
    'informe.contenido': '2. Sviluppo',
    'informe.conclusiones': '3. Conclusioni e prossimi passi',
  },
  pt: {
    'factura.titulo': 'Fatura',
    'factura.numero': 'N.º da fatura',
    'factura.fecha': 'Data',
    'factura.vencimiento': 'Vencimento',
    'factura.emisor': 'Emissor',
    'factura.cliente': 'Cliente',
    'factura.concepto': 'Descrição',
    'factura.cantidad': 'Qtd.',
    'factura.precio': 'Preço',
    'factura.importe': 'Valor',
    'factura.subtotal': 'Subtotal',
    'factura.impuestos': 'Impostos',
    'factura.total': 'Total',
    'factura.notas': 'Notas e condições de pagamento',
    'acta.titulo': 'Ata de reunião',
    'acta.fecha': 'Data',
    'acta.hora': 'Hora',
    'acta.lugar': 'Local',
    'acta.asistentes': 'Participantes',
    'acta.orden': 'Ordem de trabalhos',
    'acta.acuerdos': 'Acordos e decisões',
    'acta.tareas': 'Ações e responsáveis',
    'acta.accion': 'Ação',
    'acta.responsable': 'Responsável',
    'acta.plazo': 'Prazo',
    'carta.remitente': 'Remetente',
    'carta.fecha': 'Data',
    'carta.destinatario': 'Destinatário',
    'carta.asunto': 'Assunto',
    'carta.despedida': 'Com os melhores cumprimentos,',
    'carta.firma': 'Assinatura',
    'informe.titulo': 'Relatório',
    'informe.autor': 'Autor',
    'informe.fecha': 'Data',
    'informe.version': 'Versão',
    'informe.resumen': '1. Resumo executivo',
    'informe.contenido': '2. Desenvolvimento',
    'informe.conclusiones': '3. Conclusões e próximos passos',
  },
};

const ESTRUCTURADAS = new Set<TipoPlantillaPdf>(['factura', 'acta', 'carta', 'informe']);

/**
 * Etiquetas localizadas para las plantillas estructuradas cuando el idioma no es español
 * (el motor lleva el español por defecto).
 */
export function etiquetasDePlantilla(
  plantilla: TipoPlantillaPdf,
  locale: Locale,
  t: DocsT,
): Record<string, string> | undefined {
  if (locale === 'es' || !ESTRUCTURADAS.has(plantilla)) return undefined;
  const tabla = ETIQUETAS_POR_IDIOMA[locale] ?? ETIQUETAS_EN;
  const prefijo = `${plantilla}.`;
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(tabla)) {
    if (k.startsWith(prefijo)) out[k] = v;
  }
  if (plantilla !== 'carta') out[`${plantilla}.titulo`] = t(`pdf.template.kind.${plantilla}`);
  return out;
}

/**
 * Convierte `OpcionesPlantillaPdf` en los campos de texto que espera `PlantillaDesdeCampos`
 * (tanto en multipart HTTP como en el RPC WASM `pdf.crear` con `op="plantilla"`).
 */
export function camposDePlantilla(op: OpcionesPlantillaPdf): Record<string, string> {
  const out: Record<string, string> = { plantilla: op.plantilla };
  if (op.tamano) out.tamano = op.tamano;
  if (op.horizontal) out.horizontal = 'true';
  if (op.paginas !== undefined) out.paginas = String(op.paginas);
  if (op.titulo?.trim()) out.titulo = op.titulo.trim();
  if (op.etiquetas && Object.keys(op.etiquetas).length > 0) {
    out.etiquetas = JSON.stringify(op.etiquetas);
  }
  return out;
}

/** Crea el PDF con ese nombre y devuelve su ruta en Drive. Lanza si falla. */
export function crearPdfEnBlanco(nombre: string): Promise<string> {
  return subirPdf(nombre, new Blob([pdfEnBlanco()]));
}

/** Crea un PDF desde una plantilla en `/PDF` de Drive y devuelve su ruta. */
export async function crearPdfDesdePlantilla(
  opciones: OpcionesPlantillaPdf,
  nombre: string,
): Promise<string> {
  const res = await fetch('/api/pdf-escanear', {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ plantilla: opciones, nombre }),
  });
  if (!res.ok) throw new Error(`pdf-escanear: ${res.status}`);
  const { path } = (await res.json()) as { path: string };
  if (!path) throw new Error('pdf-escanear: respuesta sin path');
  return path;
}

/** Genera un PDF desde una plantilla sin guardarlo en Drive. */
export async function generarPdfDesdePlantilla(opciones: OpcionesPlantillaPdf): Promise<Blob> {
  const res = await fetch('/api/pdf-escanear', {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ plantilla: opciones, suelto: true }),
  });
  if (!res.ok) throw new Error(`pdf-escanear: ${res.status}`);
  return res.blob();
}

/**
 * Deja un PDF en la carpeta /PDF de Drive y devuelve su ruta. Es como se abre aquí
 * lo que no está en Drive: también un documento de dentro de una cartera PDF.
 */
export async function subirPdf(nombre: string, cuerpo: Blob): Promise<string> {
  const res = await fetch(`/api/pdf-abrir?name=${encodeURIComponent(nombre)}`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/octet-stream' },
    body: cuerpo,
  });
  if (!res.ok) throw new Error(`pdf-abrir: ${res.status}`);
  const { path } = (await res.json()) as { path: string };
  if (!path) throw new Error('pdf-abrir: respuesta sin path');
  return path;
}
