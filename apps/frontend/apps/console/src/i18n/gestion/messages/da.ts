/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de gestión de personas de Sytue Admin (acceso efectivo,
 * sesiones, bajas recuperables, lotes, export del directorio, dispositivos,
 * auditoría y roles): traducción del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const da: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Hvad personen må, og hvorfor',
  'gestion.acceso.ver': 'Vis',
  'gestion.acceso.error': 'Den faktiske adgang kunne ikke indlæses.',
  'gestion.acceso.ayuda':
    'Beregnes af Sytue ID med samme regel, som bruges ved godkendelse. Hver tilladelse viser, hvor den kommer fra; fjerner du kilden, så tjek de andre, der står her.',
  'gestion.acceso.sinPermisos': 'Ingen administrationstilladelser.',
  'gestion.acceso.fuente.integrado': 'Indbygget rolle: {role}',
  'gestion.acceso.fuente.rol': 'Rolle: {name}',
  'gestion.acceso.fuente.elevacion': 'Hævet til {name} indtil {when}',
  'gestion.acceso.pendientes': 'Hævninger, der afventer godkendelse',
  'gestion.acceso.pendiente': '{role}, anmodet {when}',
  'gestion.acceso.grupos': 'Grupper',
  'gestion.acceso.sinGrupos': 'Er ikke med i nogen gruppe.',
  'gestion.acceso.calculado': 'Beregnet {when}',
  'gestion.sesiones.titulo': 'Åbne sessioner',
  'gestion.sesiones.ver': 'Vis',
  'gestion.sesiones.error': 'Sessionerne kunne ikke indlæses.',
  'gestion.sesiones.vacia': 'Ingen åbne sessioner.',
  'gestion.sesiones.inicio': 'logget ind {when}',
  'gestion.sesiones.caduca': 'udløber {when}',
  'gestion.sesiones.mfa': 'Anden faktor',
  'gestion.sesiones.sinMfa': 'Kun adgangskode',
  'gestion.sesiones.total': 'Åbne sessioner: {count}',
  'gestion.bajas.titulo': 'Lukkede konti, du stadig kan gendanne',
  'gestion.bajas.ayuda':
    'En lukket konto beholder sine data i {days} dage. Gendannelse bringer den tilbage suspenderet: genaktivér den i kataloget for at give adgang igen.',
  'gestion.bajas.cerrada': 'lukket {when}',
  'gestion.bajas.motivo': 'årsag: {reason}',
  'gestion.bajas.quedan': 'Dage tilbage: {count}',
  'gestion.bajas.restaurar': 'Gendan',
  'gestion.bajas.confirmarTitulo': 'Gendan {name}?',
  'gestion.bajas.confirmar':
    'Kontoen kommer tilbage suspenderet med sine data. Ingen kan logge ind med den, før du genaktiverer den.',
  'gestion.bajas.restaurada': '{name} gendannet',
  'gestion.bajas.reactivar':
    'Den er suspenderet: genaktivér den i kataloget for at give adgang igen.',
  'gestion.bajas.fallo': 'Kontoen kunne ikke gendannes',
  'gestion.retenidas.titulo': 'Tilbageholdte apps fra personer, der er stoppet',
  'gestion.retenidas.ayuda':
    'Da en person flyttede en app til sin private boks, blev serverkopien af personens data i den frosset. Hvis personen ikke længere er her til at frigive den, kan du føre den tilbage til dataene på serveren. Mail frigives aldrig herfra.',
  'gestion.retenidas.personales':
    '{drive} og {hub} tilhører personen: de kan kun frigives her, når kontoen ikke længere kan komme tilbage.',
  'gestion.retenidas.situacion.former_member': 'Ikke længere medlem',
  'gestion.retenidas.situacion.deleted': 'Konto slettet',
  'gestion.retenidas.situacion.erasing': 'Konto ved at blive slettet',
  'gestion.retenidas.situacion.closed': 'Konto lukket',
  'gestion.retenidas.situacion.restorable': 'Lukket, kan stadig gendannes',
  'gestion.retenidas.situacion.unknown': 'Ukendt konto',
  'gestion.retenidas.desde': 'frosset siden {when}',
  'gestion.retenidas.noSoltable': 'kan ikke frigives herfra',
  'gestion.retenidas.salio': 'Forlod organisationen {when}.',
  'gestion.retenidas.salioAntes': 'Forlod organisationen før {date}.',
  'gestion.retenidas.gracia':
    'Kommer personen tilbage før {date}, er appene, som de blev efterladt. At frigive nu venter ikke på den dag og kan ikke fortrydes.',
  'gestion.retenidas.soltar': 'Frigiv',
  'gestion.retenidas.confirmarTitulo': 'Før apps fra {name} tilbage til serverdataene?',
  'gestion.retenidas.confirmar':
    'De vender tilbage til dataene på serveren, som de var, da de blev frosset: {products}. Personen får besked, hvis kontoen stadig er åben og hører til en anden organisation.',
  'gestion.retenidas.entiendo':
    'Jeg forstår, at det, der kun blev skrevet i boksen efter frysningen, går tabt',
  'gestion.retenidas.resultado.released': 'Tilbage til serverdataene: {products}',
  'gestion.retenidas.resultado.stale':
    'Ændret siden listen blev indlæst; intet blev gjort: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Kan ikke frigives for denne konto: {products}',
  'gestion.retenidas.resultado.merging':
    'Organisationen er ved at blive lagt sammen; intet er frigivet. Prøv igen, når det er færdigt: {products}',
  'gestion.retenidas.resultado.error': 'Kunne ikke frigives; prøv igen: {products}',
  'gestion.retenidas.nada': 'Denne person har ikke længere noget tilbageholdt her',
  'gestion.retenidas.esMiembro': 'Personen er medlem igen: kun personen selv kan frigive sine apps',
  'gestion.retenidas.fallo':
    'Frigivelsen blev ikke fuldført: se listen for at se, hvad der stadig er tilbageholdt.',
  'gestion.directorio.exportar': 'Eksportér CSV',
  'gestion.dispositivos.buscar': 'Søg person, enhed eller IP',
  'gestion.dispositivos.confianza': 'Filtrér efter tillid',
  'gestion.dispositivos.todos': 'Alle enheder',
  'gestion.dispositivos.recuento': 'Viser {count} af {total}',
  'gestion.dispositivos.sinResultados': 'Ingen enheder matcher.',
  'gestion.auditoria.rango': 'Hurtig periode',
  'gestion.auditoria.hoy': 'I dag',
  'gestion.auditoria.7d': '7 dage',
  'gestion.auditoria.30d': '30 dage',
  'gestion.roles.duplicar': 'Duplikér',
  'gestion.roles.copia': '{name} (kopi)',
  'gestion.lotes.titulo': 'Seneste massehandlinger',
  'gestion.lotes.ayuda':
    'Hvad der blev anvendt på flere personer på én gang, og hvem det ikke kunne anvendes på.',
  'gestion.lotes.ver': 'Vis',
  'gestion.lotes.error': 'Massehandlingerne kunne ikke indlæses.',
  'gestion.lotes.vacio': 'Ingen massehandlinger endnu.',
  'gestion.lotes.progreso': '{done} af {total}',
  'gestion.lotes.accion.setRole': 'Skift rolle',
  'gestion.lotes.estado.ejecutando': 'Kører',
  'gestion.lotes.estado.terminado': 'Afsluttet',
  'gestion.lotes.estado.cancelado': 'Annulleret',
  'gestion.lotes.estado.interrumpido': 'Afbrudt',
  'gestion.lotes.detalle': 'Detaljer',
  'gestion.lotes.todosBien': 'Anvendt på alle.',
  'gestion.lote.fallos': 'Ikke anvendt på',
  'gestion.lote.cerrar': 'Luk',
  'gestion.lote.codigo.not_found': 'er ikke i denne organisation',
  'gestion.lote.codigo.self': 'det er dig',
  'gestion.lote.codigo.forbidden': 'kun en ejer kan ændre en ejer',
  'gestion.lote.codigo.deleted': 'kontoen er lukket',
  'gestion.lote.codigo.last_owner': 'er organisationens sidste ejer',
  'gestion.lote.codigo.last_admin': 'er organisationens sidste administrator',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms bekræftede det ikke; intet er ændret, prøv igen, når Rooms er tilbage',
  'gestion.lote.codigo.platform_blocked':
    'Sytue har blokeret kontoen; kun Sytue kan ophæve blokeringen',
  'gestion.lote.codigo.error': 'uventet fejl; prøv igen',
  'gestion.lote.seleccionarVisibles': 'Vælg alle synlige ({count})',
  'gestion.lote.recortado':
    'En massehandling omfatter højst {max} personer: de første {max} synlige er valgt.',
};
