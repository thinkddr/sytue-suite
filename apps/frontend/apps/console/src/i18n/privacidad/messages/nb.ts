/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El registro de solicitudes RGPD y la supresión física de una cuenta: traducción
 * del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const nb: AppCatalog<typeof en> = {
  'privacidad.titulo': 'Personvernforespørsler',
  'privacidad.descripcion':
    'Hva personer ber organisasjonen din om når det gjelder personopplysningene deres (GDPR, artikkel 15 til 21). Registrer hver forespørsel, svar innen én måned, og gjennomfør en sletting her.',
  'privacidad.registrar': 'Registrer en forespørsel',
  'privacidad.filtro': 'Vis',
  'privacidad.filtro.abiertas': 'Åpne',
  'privacidad.filtro.vencidas': 'Forsinket',
  'privacidad.filtro.todas': 'Alle',
  'privacidad.resumen.abiertas': 'Åpne forespørsler',
  'privacidad.resumen.vencidas': 'Fristen er passert',
  'privacidad.vacia': 'Ingen forespørsler å vise.',
  'privacidad.errorCarga': 'Registeret kunne ikke lastes inn.',
  'privacidad.col.persona': 'Person',
  'privacidad.col.tipo': 'Forespørsel',
  'privacidad.col.recibida': 'Mottatt',
  'privacidad.col.plazo': 'Frist',
  'privacidad.col.estado': 'Status',
  'privacidad.tipo.access': 'Innsyn i egne data',
  'privacidad.tipo.rectification': 'Retting',
  'privacidad.tipo.erasure': 'Sletting',
  'privacidad.tipo.restriction': 'Begrensning av behandling',
  'privacidad.tipo.portability': 'Dataportabilitet',
  'privacidad.tipo.objection': 'Innsigelse',
  'privacidad.canal.email': 'E-post',
  'privacidad.canal.web': 'Nettskjema',
  'privacidad.canal.letter': 'Brev',
  'privacidad.canal.phone': 'Telefon',
  'privacidad.canal.in_person': 'Personlig oppmøte',
  'privacidad.canal.other': 'Annet',
  'privacidad.estado.received': 'Mottatt',
  'privacidad.estado.in_progress': 'Under behandling',
  'privacidad.estado.completed': 'Besvart',
  'privacidad.estado.rejected': 'Avslått',
  'privacidad.plazo.vencida': 'Forsinket',
  'privacidad.plazo.pronto': 'Forfaller snart',
  'privacidad.plazo.prorrogada': 'Forlenget',
  'privacidad.alta.quien': 'Hvem spør',
  'privacidad.alta.miembro': 'Noen i organisasjonen',
  'privacidad.alta.fuera': 'Noen utenfra',
  'privacidad.alta.elegirMiembro': 'Velg personen',
  'privacidad.alta.correo': 'Vedkommendes e-postadresse',
  'privacidad.alta.nombre': 'Vedkommendes navn (valgfritt)',
  'privacidad.alta.tipo': 'Hva det bes om',
  'privacidad.alta.canal': 'Hvordan den kom inn',
  'privacidad.alta.recibida': 'Mottaksdato',
  'privacidad.alta.recibidaAyuda': 'Fristen på én måned regnes fra denne datoen, ikke fra i dag.',
  'privacidad.alta.identidad': 'Identitet kontrollert',
  'privacidad.alta.metodo': 'Hvordan den ble kontrollert',
  'privacidad.alta.notas': 'Notater',
  'privacidad.alta.error.subject': 'Oppgi hvem som sender forespørselen.',
  'privacidad.alta.error.email': 'Skriv inn en gyldig e-postadresse.',
  'privacidad.alta.error.date': 'Datoen må være innenfor det siste året og ikke i fremtiden.',
  'privacidad.alta.error.upstream': 'Forespørselen kunne ikke registreres.',
  'privacidad.alta.hecha': 'Forespørselen er registrert.',
  'privacidad.detalle.plazo': 'Svar innen {fecha}',
  'privacidad.detalle.resolucion': 'Svar gitt til personen',
  'privacidad.detalle.resolucionAyuda':
    'Kreves for å lukke forespørselen: det er dette personen får vite.',
  'privacidad.detalle.guardar': 'Lagre',
  'privacidad.detalle.guardado': 'Forespørselen er oppdatert.',
  'privacidad.detalle.cerrada': 'Denne forespørselen er lukket og kan ikke lenger endres.',
  'privacidad.detalle.prorroga': 'Forleng med to måneder',
  'privacidad.detalle.prorrogaAyuda':
    'Én gang og før fristen går ut. Personen må få vite hvorfor: skriv det her.',
  'privacidad.detalle.prorrogar': 'Forleng',
  'privacidad.detalle.historia': 'Historikk',
  'privacidad.evento.created': 'Registrert',
  'privacidad.evento.updated': 'Oppdatert',
  'privacidad.evento.extended': 'Fristen forlenget',
  'privacidad.evento.erasureStarted': 'Sletting startet',
  'privacidad.evento.erasureCompleted': 'Sletting fullført',
  'privacidad.copia.titulo': 'Kopi av dataene',
  'privacidad.copia.explica':
    'Personen lager kopien selv under «Dine data», med sin egen pålogging: Slik kommer også det ende-til-ende-krypterte med, som bare åpnes på personens enheter, og ingen i organisasjonen ser den. Personen får en e-post med lenken, og historikken noterer når kopien lages.',
  'privacidad.copia.pedir': 'Be om kopien',
  'privacidad.copia.pedida': 'E-post sendt: Personen kan nå lage kopien sin.',
  'privacidad.copia.sinCuenta':
    'Denne personen har ingen konto i organisasjonen din: Lag kopien manuelt, og skriv i avgjørelsen hva personen fikk utlevert.',
  'privacidad.evento.copyRequested': 'Bedt om å lage kopien sin',
  'privacidad.evento.copyExported': 'Har laget kopien sin',
  'privacidad.supresion.titulo': 'Slett kontoen',
  'privacidad.supresion.explica':
    'Kontoen stenges umiddelbart og ugjenkallelig, og påloggingsmetodene slettes. I løpet av få minutter anonymiseres profilen, og det andre tjenester lagrer om personen, slettes. Det personen har laget for organisasjonen (postkasse, filer, hendelser), blir værende i organisasjonen.',
  'privacidad.supresion.confirmar': 'Skriv {correo} for å bekrefte',
  'privacidad.supresion.iniciada': 'Slettingen er startet. Den er ferdig om noen minutter.',
  'privacidad.supresion.roomsPendiente':
    'Slettingen er startet. Rooms har ikke bekreftet den ennå.',
  'privacidad.supresion.roomsPendienteExplica':
    'Personens økter i Rooms forblir åpne til Rooms er tilbake; da lukkes de, og slettingen fullføres. Når tilgangen må stenges med en gang, suspender kontoen før du sletter den.',
  'privacidad.supresion.enCurso': 'Slettingen pågår.',
  'privacidad.supresion.hecha': 'Kontoen er slettet.',
  'privacidad.supresion.sinCuenta':
    'Personen har ingen konto i organisasjonen: her er det ingen konto å slette.',
  'privacidad.supresion.noMiembro': 'Personen er ikke lenger medlem av organisasjonen.',
  'privacidad.supresion.error': 'Kontoen kunne ikke slettes.',
  'privacidad.error.upstream': 'Endringen kunne ikke lagres.',
  'privacidad.cancelar': 'Avbryt',
};
