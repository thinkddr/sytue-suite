/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El registro de solicitudes RGPD y la supresión física de una cuenta: traducción
 * del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const da: AppCatalog<typeof en> = {
  'privacidad.titulo': 'Anmodninger om persondata',
  'privacidad.descripcion':
    'Hvad personer beder din organisation om vedrørende deres personoplysninger (GDPR, artikel 15 til 21). Registrér hver anmodning, svar inden for en måned, og gennemfør en sletning her.',
  'privacidad.registrar': 'Registrér en anmodning',
  'privacidad.filtro': 'Vis',
  'privacidad.filtro.abiertas': 'Åbne',
  'privacidad.filtro.vencidas': 'Forsinkede',
  'privacidad.filtro.todas': 'Alle',
  'privacidad.resumen.abiertas': 'Åbne anmodninger',
  'privacidad.resumen.vencidas': 'Fristen er overskredet',
  'privacidad.vacia': 'Ingen anmodninger at vise.',
  'privacidad.errorCarga': 'Registret kunne ikke indlæses.',
  'privacidad.col.persona': 'Person',
  'privacidad.col.tipo': 'Anmodning',
  'privacidad.col.recibida': 'Modtaget',
  'privacidad.col.plazo': 'Frist',
  'privacidad.col.estado': 'Status',
  'privacidad.tipo.access': 'Indsigt i deres data',
  'privacidad.tipo.rectification': 'Berigtigelse',
  'privacidad.tipo.erasure': 'Sletning',
  'privacidad.tipo.restriction': 'Begrænsning af behandling',
  'privacidad.tipo.portability': 'Dataportabilitet',
  'privacidad.tipo.objection': 'Indsigelse',
  'privacidad.canal.email': 'E-mail',
  'privacidad.canal.web': 'Webformular',
  'privacidad.canal.letter': 'Brev',
  'privacidad.canal.phone': 'Telefon',
  'privacidad.canal.in_person': 'Personligt',
  'privacidad.canal.other': 'Andet',
  'privacidad.estado.received': 'Modtaget',
  'privacidad.estado.in_progress': 'Under behandling',
  'privacidad.estado.completed': 'Besvaret',
  'privacidad.estado.rejected': 'Afvist',
  'privacidad.plazo.vencida': 'Forsinket',
  'privacidad.plazo.pronto': 'Udløber snart',
  'privacidad.plazo.prorrogada': 'Forlænget',
  'privacidad.alta.quien': 'Hvem spørger',
  'privacidad.alta.miembro': 'En person i organisationen',
  'privacidad.alta.fuera': 'En person udefra',
  'privacidad.alta.elegirMiembro': 'Vælg personen',
  'privacidad.alta.correo': 'Vedkommendes e-mailadresse',
  'privacidad.alta.nombre': 'Vedkommendes navn (valgfrit)',
  'privacidad.alta.tipo': 'Hvad der anmodes om',
  'privacidad.alta.canal': 'Hvordan den kom ind',
  'privacidad.alta.recibida': 'Modtagelsesdato',
  'privacidad.alta.recibidaAyuda': 'Fristen på en måned regnes fra denne dato, ikke fra i dag.',
  'privacidad.alta.identidad': 'Identitet kontrolleret',
  'privacidad.alta.metodo': 'Hvordan den blev kontrolleret',
  'privacidad.alta.notas': 'Noter',
  'privacidad.alta.error.subject': 'Angiv, hvem der fremsætter anmodningen.',
  'privacidad.alta.error.email': 'Indtast en gyldig e-mailadresse.',
  'privacidad.alta.error.date': 'Datoen skal ligge inden for det seneste år og ikke i fremtiden.',
  'privacidad.alta.error.upstream': 'Anmodningen kunne ikke registreres.',
  'privacidad.alta.hecha': 'Anmodningen er registreret.',
  'privacidad.detalle.plazo': 'Svar senest {fecha}',
  'privacidad.detalle.resolucion': 'Svar givet til personen',
  'privacidad.detalle.resolucionAyuda':
    'Kræves for at lukke anmodningen: det er det, personen får at vide.',
  'privacidad.detalle.guardar': 'Gem',
  'privacidad.detalle.guardado': 'Anmodningen er opdateret.',
  'privacidad.detalle.cerrada': 'Denne anmodning er lukket og kan ikke længere ændres.',
  'privacidad.detalle.prorroga': 'Forlæng med to måneder',
  'privacidad.detalle.prorrogaAyuda':
    'Én gang og før fristen udløber. Personen skal have begrundelsen: skriv den her.',
  'privacidad.detalle.prorrogar': 'Forlæng',
  'privacidad.detalle.historia': 'Historik',
  'privacidad.evento.created': 'Registreret',
  'privacidad.evento.updated': 'Opdateret',
  'privacidad.evento.extended': 'Fristen er forlænget',
  'privacidad.evento.erasureStarted': 'Sletning startet',
  'privacidad.evento.erasureCompleted': 'Sletning afsluttet',
  'privacidad.copia.titulo': 'Kopi af data',
  'privacidad.copia.explica':
    'Personen danner selv kopien under »Dine data« med sit eget login: Så kommer det end-to-end-krypterede med, som kun kan åbnes på personens enheder, og ingen i organisationen ser den. Personen får en e-mail med linket, og historikken noterer, hvornår kopien dannes.',
  'privacidad.copia.pedir': 'Bed om kopien',
  'privacidad.copia.pedida': 'E-mail sendt: Personen kan nu danne sin kopi.',
  'privacidad.copia.sinCuenta':
    'Denne person har ingen konto i din organisation: Lav kopien manuelt, og skriv i afgørelsen, hvad personen fik udleveret.',
  'privacidad.evento.copyRequested': 'Bedt om at danne sin kopi',
  'privacidad.evento.copyExported': 'Har dannet sin kopi',
  'privacidad.supresion.titulo': 'Slet kontoen',
  'privacidad.supresion.explica':
    'Kontoen lukkes straks og uigenkaldeligt, og dens login-metoder slettes. Inden for få minutter anonymiseres profilen, og det, andre tjenester gemmer om personen, slettes. Det, personen har oprettet for organisationen (postkasse, filer, begivenheder), forbliver i organisationen.',
  'privacidad.supresion.confirmar': 'Skriv {correo} for at bekræfte',
  'privacidad.supresion.iniciada': 'Sletningen er startet. Den er færdig om få minutter.',
  'privacidad.supresion.roomsPendiente':
    'Sletningen er startet. Rooms har ikke bekræftet den endnu.',
  'privacidad.supresion.roomsPendienteExplica':
    'Personens sessioner i Rooms forbliver åbne, indtil Rooms er tilbage; så lukkes de, og sletningen gøres færdig. Når adgangen skal afbrydes med det samme, så suspender kontoen, før du sletter den.',
  'privacidad.supresion.enCurso': 'Sletningen er i gang.',
  'privacidad.supresion.hecha': 'Kontoen er slettet.',
  'privacidad.supresion.sinCuenta':
    'Personen har ingen konto i organisationen: her er ingen konto at slette.',
  'privacidad.supresion.noMiembro': 'Personen er ikke længere medlem af organisationen.',
  'privacidad.supresion.error': 'Kontoen kunne ikke slettes.',
  'privacidad.error.upstream': 'Ændringen kunne ikke gemmes.',
  'privacidad.cancelar': 'Annuller',
};
