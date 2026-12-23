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

export const lv: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Ko drīkst darīt un kāpēc',
  'gestion.acceso.ver': 'Rādīt',
  'gestion.acceso.error': 'Faktisko piekļuvi neizdevās ielādēt.',
  'gestion.acceso.ayuda':
    'To aprēķina Sytue ID ar to pašu noteikumu, ar kuru tas autorizē. Katrai atļaujai redzams tās avots; ja to noņemat, pārbaudiet arī pārējos šeit uzskaitītos.',
  'gestion.acceso.sinPermisos': 'Nav administrēšanas atļauju.',
  'gestion.acceso.fuente.integrado': 'Iebūvētā loma: {role}',
  'gestion.acceso.fuente.rol': 'Loma: {name}',
  'gestion.acceso.fuente.elevacion': 'Paaugstināts līdz {name} līdz {when}',
  'gestion.acceso.pendientes': 'Paaugstinājumi, kas gaida apstiprinājumu',
  'gestion.acceso.pendiente': '{role}, pieprasīts {when}',
  'gestion.acceso.grupos': 'Grupas',
  'gestion.acceso.sinGrupos': 'Nav nevienā grupā.',
  'gestion.acceso.calculado': 'Aprēķināts {when}',
  'gestion.sesiones.titulo': 'Atvērtās sesijas',
  'gestion.sesiones.ver': 'Rādīt',
  'gestion.sesiones.error': 'Sesijas neizdevās ielādēt.',
  'gestion.sesiones.vacia': 'Nav atvērtu sesiju.',
  'gestion.sesiones.inicio': 'pieteicies {when}',
  'gestion.sesiones.caduca': 'beidzas {when}',
  'gestion.sesiones.mfa': 'Otrais faktors',
  'gestion.sesiones.sinMfa': 'Tikai parole',
  'gestion.sesiones.total': 'Atvērtās sesijas: {count}',
  'gestion.bajas.titulo': 'Slēgtie konti, ko vēl var atjaunot',
  'gestion.bajas.ayuda':
    'Slēgts konts saglabā datus {days} dienas. Atjaunošana to atgriež apturētu: lai atdotu piekļuvi, atkārtoti aktivizējiet to katalogā.',
  'gestion.bajas.cerrada': 'slēgts {when}',
  'gestion.bajas.motivo': 'iemesls: {reason}',
  'gestion.bajas.quedan': 'Atlikušās dienas: {count}',
  'gestion.bajas.restaurar': 'Atjaunot',
  'gestion.bajas.confirmarTitulo': 'Atjaunot {name}?',
  'gestion.bajas.confirmar':
    'Konts atgriežas apturēts, ar saviem datiem. Neviens ar to nevarēs pieteikties, kamēr to atkārtoti neaktivizēsiet.',
  'gestion.bajas.restaurada': '{name} atjaunots',
  'gestion.bajas.reactivar': 'Tas ir apturēts: lai atdotu piekļuvi, aktivizējiet to katalogā.',
  'gestion.bajas.fallo': 'Kontu neizdevās atjaunot',
  'gestion.retenidas.titulo': 'Aizturētās lietotnes cilvēkiem, kuri aizgājuši',
  'gestion.retenidas.ayuda':
    'Kad kāds pārvietoja lietotni uz savu privāto glabātuvi, viņa datu servera kopija tajā tika iesaldēta. Ja viņš vairs nav šeit, lai to atbrīvotu, varat to atgriezt pie datiem serverī. Mail nekad netiek atbrīvots no šejienes.',
  'gestion.retenidas.personales':
    '{drive} un {hub} pieder personai: šeit tos var atbrīvot tikai tad, kad konts vairs nevar atgriezties.',
  'gestion.retenidas.situacion.former_member': 'Vairs nav dalībnieks',
  'gestion.retenidas.situacion.deleted': 'Konts dzēsts',
  'gestion.retenidas.situacion.erasing': 'Konts tiek dzēsts',
  'gestion.retenidas.situacion.closed': 'Konts slēgts',
  'gestion.retenidas.situacion.restorable': 'Slēgts, vēl var atjaunot',
  'gestion.retenidas.situacion.unknown': 'Nezināms konts',
  'gestion.retenidas.desde': 'iesaldēts kopš {when}',
  'gestion.retenidas.noSoltable': 'no šejienes nevar atbrīvot',
  'gestion.retenidas.salio': 'Aizgāja no organizācijas {when}.',
  'gestion.retenidas.salioAntes': 'Aizgāja no organizācijas pirms {date}.',
  'gestion.retenidas.gracia':
    'Ja persona atgriezīsies līdz {date}, tā atradīs savas lietotnes tādas, kādas tās atstāja. Atbrīvošana tagad negaida šo dienu un nav atsaucama.',
  'gestion.retenidas.soltar': 'Atbrīvot',
  'gestion.retenidas.confirmarTitulo': 'Vai atgriezt {name} lietotnes pie datiem serverī?',
  'gestion.retenidas.confirmar':
    'Tās atgriežas pie datiem serverī tādiem, kādi tie bija iesaldēšanas brīdī: {products}. Persona saņem paziņojumu, ja tās konts joprojām ir atvērts un pieder citai organizācijai.',
  'gestion.retenidas.entiendo':
    'Saprotu, ka zūd tas, kas pēc iesaldēšanas tika rakstīts tikai glabātuvē',
  'gestion.retenidas.resultado.released': 'Atkal pie datiem serverī: {products}',
  'gestion.retenidas.resultado.stale':
    'Mainījies kopš saraksta ielādes; nekas netika darīts: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Šim kontam nevar atbrīvot: {products}',
  'gestion.retenidas.resultado.merging':
    'Organizācija tiek apvienota; nekas netika atbrīvots. Mēģiniet vēlreiz, kad apvienošana būs pabeigta: {products}',
  'gestion.retenidas.resultado.error': 'Neizdevās atbrīvot; mēģiniet vēlreiz: {products}',
  'gestion.retenidas.nada': 'Šai personai šeit vairs nekas nav aizturēts',
  'gestion.retenidas.esMiembro':
    'Atkal ir dalībnieks: savas lietotnes var atbrīvot tikai pati persona',
  'gestion.retenidas.fallo':
    'Atbrīvošana netika pabeigta: sarakstā pārbaudiet, kas joprojām ir aizturēts.',
  'gestion.directorio.exportar': 'Eksportēt CSV',
  'gestion.dispositivos.buscar': 'Meklēt personu, ierīci vai IP',
  'gestion.dispositivos.confianza': 'Filtrēt pēc uzticamības',
  'gestion.dispositivos.todos': 'Visas ierīces',
  'gestion.dispositivos.recuento': 'Parādīti {count} no {total}',
  'gestion.dispositivos.sinResultados': 'Neviena ierīce neatbilst.',
  'gestion.auditoria.rango': 'Ātrais periods',
  'gestion.auditoria.hoy': 'Šodien',
  'gestion.auditoria.7d': '7 dienas',
  'gestion.auditoria.30d': '30 dienas',
  'gestion.roles.duplicar': 'Dublēt',
  'gestion.roles.copia': '{name} (kopija)',
  'gestion.lotes.titulo': 'Nesenās masveida darbības',
  'gestion.lotes.ayuda':
    'Kas tika piemērots vairākām personām vienlaikus un kam to neizdevās piemērot.',
  'gestion.lotes.ver': 'Rādīt',
  'gestion.lotes.error': 'Masveida darbības neizdevās ielādēt.',
  'gestion.lotes.vacio': 'Masveida darbību vēl nav.',
  'gestion.lotes.progreso': '{done} no {total}',
  'gestion.lotes.accion.setRole': 'Mainīt lomu',
  'gestion.lotes.estado.ejecutando': 'Notiek',
  'gestion.lotes.estado.terminado': 'Pabeigts',
  'gestion.lotes.estado.cancelado': 'Atcelts',
  'gestion.lotes.estado.interrumpido': 'Pārtraukts',
  'gestion.lotes.detalle': 'Sīkāk',
  'gestion.lotes.todosBien': 'Piemērots visiem.',
  'gestion.lote.fallos': 'Nav piemērots',
  'gestion.lote.cerrar': 'Aizvērt',
  'gestion.lote.codigo.not_found': 'nav šajā organizācijā',
  'gestion.lote.codigo.self': 'tas esat jūs',
  'gestion.lote.codigo.forbidden': 'īpašnieka kontu var mainīt tikai ar īpašnieka tiesībām',
  'gestion.lote.codigo.deleted': 'konts ir slēgts',
  'gestion.lote.codigo.last_owner': 'organizācijas pēdējais īpašnieks',
  'gestion.lote.codigo.last_admin': 'organizācijas pēdējais administrators',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms to neapstiprināja; nekas netika mainīts, mēģiniet vēlreiz, kad Rooms atkal darbosies',
  'gestion.lote.codigo.platform_blocked': 'Sytue bloķēja šo kontu; atbloķēt to var tikai Sytue',
  'gestion.lote.codigo.error': 'neparedzēta kļūda; mēģiniet vēlreiz',
  'gestion.lote.seleccionarVisibles': 'Atlasīt visus redzamos ({count})',
  'gestion.lote.recortado':
    'Masveida darbība aptver ne vairāk kā {max} personas: atlasītas pirmās {max} redzamās.',
};
