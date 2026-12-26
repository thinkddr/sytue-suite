/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De código del servidor a frase para quien está delante.
 *
 * Vive aparte de `PdfApp.tsx` para poder comprobarse sin montar el visor: es la
 * pieza que decide lo ÚNICO que se ve cuando algo va mal, y hasta ahora solo se
 * podía probar abriendo un PDF roto a mano.
 */
import type { DocsKey, DocsT } from '../i18n';
import { ErrorPDF } from './api';
import type { Avisos } from './encadenar';

/**
 * Códigos del puente y del motor, traducidos a lo que le pasa a quien está
 * delante.
 *
 * Son CÓDIGOS, no frases: sin este mapa la pantalla enseñaba literalmente
 * «download_failed» a alguien que solo quería abrir un contrato. Y cuando el
 * motor sí manda frase, la manda EN INGLÉS —está escrita en el servicio Go—,
 * así que un código que falte aquí sale sin traducir en las otras cuatro
 * lenguas.
 */
export const ERRORES: Record<string, DocsKey> = {
  download_failed: 'pdf.error.download',
  upload_failed: 'pdf.error.upload',
  too_large: 'pdf.error.tooLarge',
  docs_unreachable: 'pdf.error.offline',
  unauthenticated: 'pdf.error.session',
  // Los cuatro del reconocimiento de texto (ADR-0034). Van los cuatro y no solo
  // el del perfil piloto —donde Sytue OCR no se despliega y todo acaba en
  // `ocr_not_configured`—: los otros tres llegan por el mismo camino y se veían
  // igual de crudos.
  ocr_not_configured: 'pdf.error.ocr.unavailable',
  ocr_busy: 'pdf.error.ocr.busy',
  ocr_language_unavailable: 'pdf.error.ocr.language',
  ocr_failed: 'pdf.error.ocr.failed',
  // «Pedir firma» (ADR 0051 §7).
  pdf_signature_recipient_not_found: 'pdf.error.signatureRequest.recipient',
  pdf_signature_request_self: 'pdf.error.signatureRequest.self',
  pdf_signature_request_exists: 'pdf.error.signatureRequest.exists',
  pdf_signature_request_not_signed: 'pdf.error.signatureRequest.notSigned',
  pdf_signature_request_not_found: 'pdf.error.signatureRequest.gone',
  pdf_signature_requests_unavailable: 'pdf.error.signatureRequest.unavailable',
  pdf_signature_request_too_many: 'pdf.error.signatureRequest.tooMany',
  // Varias personas en orden (mig. 0034).
  pdf_signature_chain_external: 'pdf.error.signatureRequest.chainExternal',
  pdf_signature_chain_repeated: 'pdf.error.signatureRequest.chainRepeated',
  pdf_signature_chain_too_long: 'pdf.error.signatureRequest.chainTooLong',
  // A alguien de otra organización (ADR 0057).
  pdf_signature_share_blocked: 'pdf.error.signatureRequest.shareBlocked',
  pdf_signature_request_link_gone: 'pdf.error.signatureRequest.linkGone',
  pdf_signature_request_recipient_busy: 'pdf.error.signatureRequest.recipientBusy',
  pdf_signature_request_changed: 'pdf.error.signatureRequest.changed',
  pdf_signature_request_busy: 'pdf.error.signatureRequest.busy',
  // El Drive de la persona en la bóveda (ADR 0086): el servicio no puede dejar ahí la
  // copia que se trae de otra organización, y CertiPDF solo abre y firma ficheros del
  // Drive del servidor. Se dice eso y no «no se pudo».
  drive_private_vault: 'pdf.error.driveVault',
  // Con el PDF en la bóveda, el motor corre en el dispositivo (`dispositivo/aplicarLocal.ts`)
  // y lo que aún no hace ahí se dice, en vez de intentarlo contra el servicio.
  pdf_local_unavailable: 'pdf.vault.unavailable',
  pdf_signature_org_closed: 'pdf.error.signatureRequest.orgClosed',
  pdf_signature_blocks_full: 'pdf.error.signatureRequest.blocksFull',
  // Editar un texto cuya fuente no dice qué letras usa.
  pdf_unknown_letters: 'pdf.error.unknownLetters',
  // Unir, enlazar, partir y convertir en trazados los textos de una página.
  pdf_texts_apart: 'pdf.error.textsApart',
  pdf_text_not_split: 'pdf.error.textNotSplit',
  pdf_text_no_shapes: 'pdf.error.textNoShapes',
  // Las etiquetas de accesibilidad.
  pdf_already_tagged: 'pdf.error.alreadyTagged',
  pdf_not_tagged: 'pdf.error.tagMissing',
  pdf_tag_missing: 'pdf.error.tagMissing',
  pdf_tag_type: 'pdf.error.tagPlace',
  pdf_tag_place: 'pdf.error.tagPlace',
  pdf_tag_interactive: 'pdf.error.tagInteractive',
  pdf_alt_too_long: 'pdf.error.altTooLong',
  // Un comentario que quien lo puso no deja cambiar.
  pdf_comment_locked: 'pdf.error.commentLocked',
  // Una propiedad personalizada sin nombre, con uno repetido o con uno de los de PDF.
  pdf_property_name: 'pdf.error.propertyName',
  // La goma, si no ha pasado por encima de ningún trazo.
  pdf_nothing_to_erase: 'pdf.error.nothingToErase',
  // Cambiar un campo del formulario: otro ya se llama así, o su tope corta lo escrito.
  pdf_field_name_taken: 'pdf.error.fieldNameTaken',
  pdf_field_too_long: 'pdf.error.fieldTooLong',
  pdf_field_loop: 'pdf.error.fieldLoop',
  // Pasar los datos de unos formularios a una hoja, y al revés. Los tres primeros son
  // también por qué un PDF no da ninguna fila.
  pdf_password_required: 'pdf.password.title',
  pdf_certificate_required: 'pdf.certificate.title',
  pdf_no_fields: 'pdf.fields.empty',
  pdf_signed_version: 'pdf.error.signedVersion',
  pdf_too_many_documents: 'pdf.error.sheet.documents',
  pdf_sheet_no_columns: 'pdf.error.sheet.columns',
  pdf_sheet_unreadable: 'pdf.error.sheet.unreadable',
  pdf_sheet_empty: 'pdf.error.sheet.empty',
  pdf_sheet_too_many_rows: 'pdf.error.sheet.rows',
  pdf_sheet_too_big: 'pdf.error.sheet.tooBig',
  pdf_page_missing: 'pdf.pages.invalid',
  pdf_margins_too_many: 'pdf.crop.auto.limit',
  pdf_no_comments: 'pdf.report.none',
  pdf_pages_none: 'pdf.error.pagesNone',
  pdf_outline_too_long: 'pdf.error.outlineLong',
  pdf_crop_none: 'pdf.error.cropNone',
  // Uno suelto se pregunta antes (`invalidaFirmas`); entre muchos, se salta.
  pdf_invalidates_signatures: 'pdf.error.signed',
  // Reemplazar páginas: no son tantas las nuevas como las que se quitan.
  pdf_pages_mismatch: 'pdf.error.pagesMismatch',
  pdf_poster_too_big: 'pdf.error.posterTooBig',
  // La imagen o el PDF de una marca de agua o de un fondo.
  pdf_layer_file_unreadable: 'pdf.error.layerFile.unreadable',
  pdf_layer_file_too_large: 'pdf.error.layerFile.tooLarge',
  pdf_layer_file_protected: 'pdf.error.layerFile.protected',
  pdf_layer_file_page: 'pdf.error.layerFile.page',
  // Enlaces: adónde llevan, y que no quede ninguna dirección escrita por enlazar.
  pdf_link_invalid: 'pdf.error.linkInvalid',
  pdf_links_none: 'pdf.error.linksNone',
  pdf_article_missing: 'pdf.error.articleMissing',
  // Quitar acciones: la lista ya no es la de ahora, o no hay ninguna de esas.
  pdf_actions_changed: 'pdf.error.actionsChanged',
  pdf_actions_none: 'pdf.error.actionsNone',
  // Exportar unas páginas sin nada que convertir: escaneadas, casi siempre.
  pdf_export_empty: 'pdf.export.empty',
  pdf_images_too_big: 'pdf.export.tooBig',
  pdf_copy_not_allowed: 'pdf.blocked.copy',
  pdf_destination_name_taken: 'pdf.error.destName',
  pdf_destination_missing: 'pdf.error.destMissing',
  pdf_media_unknown: 'pdf.error.mediaUnknown',
  // Letras que no tiene ni la fuente ni la de sustitución, o que piden modelado.
  pdf_letter_unavailable: 'pdf.error.letterUnavailable',
  // Al aplanar, un campo o un comentario en una escritura que no hay con qué dibujar.
  pdf_flatten_letters: 'pdf.error.flattenLetters',
  // Un XFA dinámico del que no se ha entendido ningún campo de su plantilla.
  pdf_xfa_dynamic: 'pdf.error.xfaDynamic',
  // Un valor que el guion del impreso rechaza: el campo se señala aparte.
  pdf_field_invalid: 'pdf.error.fieldInvalid',
  // Lo que el motor no sabe abrir. Antes llegaba todo como `bad_request` con una frase
  // en inglés, y por el sobre de `httpx.Fail` ni eso: la pantalla decía «pdf_failed».
  pdf_not_pdf: 'pdf.error.notPdf',
  pdf_unreadable: 'pdf.error.unreadable',
  pdf_encryption_unsupported: 'pdf.error.encryption',
  // Abrir con certificado (Adobe.PubSec). `pdf_certificate_password` sale también al
  // firmar con un `.p12` cuya contraseña no es esa, que antes se contaba como
  // «el certificado no sirve».
  pdf_certificate_password: 'pdf.error.certificatePassword',
  pdf_certificate_not_recipient: 'pdf.error.notRecipient',
  pdf_not_certificate_encrypted: 'pdf.error.notCertificateEncrypted',
  pdf_recipient_unusable: 'pdf.error.recipientUnusable',
  pdf_unsupported: 'pdf.error.unsupported',
  payload_too_large: 'pdf.error.tooLarge',
  // Reconocer, firmar y archivar: el motor los rechaza con su código propio.
  pdf_already_has_text: 'pdf.error.ocr.alreadyText',
  pdf_ocr_empty: 'pdf.error.ocr.empty',
  pdf_ocr_changed: 'pdf.error.ocr.changed',
  pdf_scans_none: 'pdf.error.scansNone',
  pdf_scans_fine: 'pdf.error.scansFine',
  pdf_size_same: 'pdf.error.sizeSame',
  pdf_layers_unreadable: 'pdf.error.layers',
  pdf_bad_certificate: 'pdf.error.certificate',
  pdf_certify_signed: 'pdf.error.certifySigned',
  pdf_signature_too_large: 'pdf.error.signatureTooLarge',
  pdf_archive_not_possible: 'pdf.error.archive',
  pdf_archive_fonts: 'pdf.error.archiveFonts',
  // La copia para imprenta: el perfil no es de una, y lo que no deja hacerla.
  pdf_print_profile: 'pdf.error.press.profile',
  pdf_print_protected: 'pdf.error.press.protected',
  pdf_print_fonts: 'pdf.error.press.fonts',
  pdf_print_unreadable: 'pdf.error.press.unreadable',
  // Añadir validación a largo plazo: sin firmas no hay nada que validar, y el sello
  // de documento (B-LTA) necesita una autoridad que esté configurada y conteste.
  pdf_no_signatures: 'pdf.error.noSignatures',
  pdf_timestamp_unconfigured: 'pdf.error.timestampUnconfigured',
  pdf_timestamp_unavailable: 'pdf.error.timestampUnavailable',
  // Adjuntar o quitar un adjunto de un documento con contraseña: lo nuevo iría en
  // claro, así que el motor se niega y aquí se dice qué hacer.
  pdf_attachments_encrypted: 'pdf.error.attachmentsEncrypted',
  // Firmar en un campo de firma del documento: no existe, ya está firmado o no se
  // puede firmar en él. Lo que el campo EXIGE y no se cumple va por `requisito`.
  pdf_signature_field: 'pdf.error.signatureField',
};

/** Lo que un campo de firma exige y no se cumplió (`details.requirement`). */
const REQUISITOS_DEL_CAMPO: Record<string, DocsKey> = {
  certificate: 'pdf.error.signatureField.certificate',
  timestamp: 'pdf.error.signatureField.timestamp',
  reason: 'pdf.error.signatureField.reason',
  type: 'pdf.error.signatureField.type',
  other: 'pdf.error.signatureField.other',
};

/** Lo que un cambio deja distinto de lo que se espera, y no se ve. */
export function avisosDelCambio(r: Avisos, t: DocsT): string[] {
  return [
    ...(r.conColor ? [t('pdf.saved.stillColor', { pages: r.conColor })] : []),
    ...(r.metadatosXmp ? [t('pdf.saved.propertiesOld')] : []),
    // Quien archiva un PDF/A cree que sigue a salvo.
    ...(r.pdfa === 'perdido' ? [t('pdf.saved.pdfa.lost')] : []),
    ...(r.pdfa === 'rebajado' ? [t('pdf.saved.pdfa.downgraded')] : []),
  ];
}

export function mensajeDeError(e: unknown, t: DocsT, generico: DocsKey): string {
  // Lo que no llega a ser una respuesta es la red, no el documento: decir «no se
  // pudo abrir» de un fichero que está perfectamente manda a buscar donde no es.
  if (!(e instanceof ErrorPDF)) return t('pdf.error.offline');
  if (e.codigo === 'pdf_signature_field_requirement') {
    return t(
      REQUISITOS_DEL_CAMPO[e.detalles?.requirement ?? ''] ?? 'pdf.error.signatureField.other',
    );
  }
  const clave = ERRORES[e.codigo ?? ''];
  if (clave) return t(clave, e.detalles);
  // Un código sin traducir NO se enseña tal cual: ni el código («pdf_failed», que es lo
  // que salía) ni la frase del motor, que está en inglés. Se dice lo que se intentaba.
  return t(generico);
}
