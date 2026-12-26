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

export const sl: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Kaj lahko počne in zakaj',
  'gestion.acceso.ver': 'Prikaži',
  'gestion.acceso.error': 'Dejanskega dostopa ni bilo mogoče naložiti.',
  'gestion.acceso.ayuda':
    'Izračuna ga Sytue ID z istim pravilom, s katerim pooblašča. Pri vsakem dovoljenju piše, od kod izvira; če odstranite ta vir, preverite še druge, navedene tukaj.',
  'gestion.acceso.sinPermisos': 'Brez skrbniških dovoljenj.',
  'gestion.acceso.fuente.integrado': 'Vgrajena vloga: {role}',
  'gestion.acceso.fuente.rol': 'Vloga: {name}',
  'gestion.acceso.fuente.elevacion': 'Povišano v {name} do {when}',
  'gestion.acceso.pendientes': 'Povišanja, ki čakajo na odobritev',
  'gestion.acceso.pendiente': '{role}, zahtevano {when}',
  'gestion.acceso.grupos': 'Skupine',
  'gestion.acceso.sinGrupos': 'Ni v nobeni skupini.',
  'gestion.acceso.calculado': 'Izračunano {when}',
  'gestion.sesiones.titulo': 'Odprte seje',
  'gestion.sesiones.ver': 'Prikaži',
  'gestion.sesiones.error': 'Sej ni bilo mogoče naložiti.',
  'gestion.sesiones.vacia': 'Ni odprtih sej.',
  'gestion.sesiones.inicio': 'prijava {when}',
  'gestion.sesiones.caduca': 'poteče {when}',
  'gestion.sesiones.mfa': 'Drugi dejavnik',
  'gestion.sesiones.sinMfa': 'Samo geslo',
  'gestion.sesiones.total': 'Odprte seje: {count}',
  'gestion.bajas.titulo': 'Zaprti računi, ki jih še lahko obnovite',
  'gestion.bajas.ayuda':
    'Zaprt račun hrani podatke {days} dni. Obnovitev ga vrne začasno onemogočenega: za vrnitev dostopa ga znova aktivirajte v imeniku.',
  'gestion.bajas.cerrada': 'zaprt {when}',
  'gestion.bajas.motivo': 'razlog: {reason}',
  'gestion.bajas.quedan': 'Preostali dnevi: {count}',
  'gestion.bajas.restaurar': 'Obnovi',
  'gestion.bajas.confirmarTitulo': 'Obnovim {name}?',
  'gestion.bajas.confirmar':
    'Račun se vrne začasno onemogočen, s podatki. Nihče se ne more prijaviti z njim, dokler ga znova ne aktivirate.',
  'gestion.bajas.restaurada': '{name} obnovljen',
  'gestion.bajas.reactivar': 'Je začasno onemogočen: za vrnitev dostopa ga aktivirajte v imeniku.',
  'gestion.bajas.fallo': 'Računa ni bilo mogoče obnoviti',
  'gestion.retenidas.titulo': 'Zadržane aplikacije ljudi, ki so odšli',
  'gestion.retenidas.ayuda':
    'Ko je nekdo premaknil aplikacijo v svoj zasebni trezor, je bila strežniška kopija njegovih podatkov v njej zamrznjena. Če ga ni več, da bi jo sprostil, jo lahko vrnete na podatke na strežniku. Mail se od tu nikoli ne sprosti.',
  'gestion.retenidas.personales':
    '{drive} in {hub} pripadata osebi: tu ju je mogoče sprostiti šele, ko se račun ne more več vrniti.',
  'gestion.retenidas.situacion.former_member': 'Ni več član',
  'gestion.retenidas.situacion.deleted': 'Račun izbrisan',
  'gestion.retenidas.situacion.erasing': 'Račun se briše',
  'gestion.retenidas.situacion.closed': 'Račun zaprt',
  'gestion.retenidas.situacion.restorable': 'Zaprt, še ga je mogoče obnoviti',
  'gestion.retenidas.situacion.unknown': 'Neznan račun',
  'gestion.retenidas.desde': 'zamrznjeno od {when}',
  'gestion.retenidas.noSoltable': 'od tu ni mogoče sprostiti',
  'gestion.retenidas.salio': 'Odhod iz organizacije: {when}.',
  'gestion.retenidas.salioAntes': 'Odhod iz organizacije: pred {date}.',
  'gestion.retenidas.gracia':
    'Če se ta oseba vrne pred {date}, ostanejo njene aplikacije nespremenjene. Sprostitev zdaj ne čaka na ta dan in je ni mogoče razveljaviti.',
  'gestion.retenidas.soltar': 'Sprosti',
  'gestion.retenidas.confirmarTitulo': 'Vrniti aplikacije osebe {name} na podatke na strežniku?',
  'gestion.retenidas.confirmar':
    'Vrnejo se na podatke na strežniku, kakršni so bili ob zamrznitvi: {products}. Oseba prejme obvestilo, če je njen račun še odprt in pripada drugi organizaciji.',
  'gestion.retenidas.entiendo':
    'Razumem, da se izgubi, kar je bilo po zamrznitvi zapisano samo v trezorju',
  'gestion.retenidas.resultado.released': 'Spet na podatkih na strežniku: {products}',
  'gestion.retenidas.resultado.stale':
    'Spremenjeno od nalaganja seznama; nič ni bilo storjeno: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Za ta račun ni mogoče sprostiti: {products}',
  'gestion.retenidas.resultado.merging':
    'Organizacija se združuje; nič ni bilo sproščeno. Poskusite znova, ko se združevanje konča: {products}',
  'gestion.retenidas.resultado.error': 'Sprostitev ni uspela; poskusite znova: {products}',
  'gestion.retenidas.nada': 'Ta oseba tu nima več ničesar zadržanega',
  'gestion.retenidas.esMiembro': 'Spet je član: svoje aplikacije lahko sprosti samo ta oseba',
  'gestion.retenidas.fallo': 'Sprostitev se ni končala: na seznamu preverite, kaj je še zadržano.',
  'gestion.directorio.exportar': 'Izvozi CSV',
  'gestion.dispositivos.buscar': 'Išči osebo, napravo ali IP',
  'gestion.dispositivos.confianza': 'Filtriraj po zaupanju',
  'gestion.dispositivos.todos': 'Vse naprave',
  'gestion.dispositivos.recuento': 'Prikazano {count} od {total}',
  'gestion.dispositivos.sinResultados': 'Nobena naprava se ne ujema.',
  'gestion.auditoria.rango': 'Hitri razpon',
  'gestion.auditoria.hoy': 'Danes',
  'gestion.auditoria.7d': '7 dni',
  'gestion.auditoria.30d': '30 dni',
  'gestion.roles.duplicar': 'Podvoji',
  'gestion.roles.copia': '{name} (kopija)',
  'gestion.lotes.titulo': 'Nedavna množična dejanja',
  'gestion.lotes.ayuda': 'Kaj je bilo uporabljeno za več oseb hkrati in pri kom ni šlo.',
  'gestion.lotes.ver': 'Prikaži',
  'gestion.lotes.error': 'Množičnih dejanj ni bilo mogoče naložiti.',
  'gestion.lotes.vacio': 'Množičnih dejanj še ni.',
  'gestion.lotes.progreso': '{done} od {total}',
  'gestion.lotes.accion.setRole': 'Spremeni vlogo',
  'gestion.lotes.estado.ejecutando': 'Poteka',
  'gestion.lotes.estado.terminado': 'Končano',
  'gestion.lotes.estado.cancelado': 'Preklicano',
  'gestion.lotes.estado.interrumpido': 'Prekinjeno',
  'gestion.lotes.detalle': 'Podrobnosti',
  'gestion.lotes.todosBien': 'Uporabljeno za vse.',
  'gestion.lote.fallos': 'Ni uporabljeno za',
  'gestion.lote.cerrar': 'Zapri',
  'gestion.lote.codigo.not_found': 'ni v tej organizaciji',
  'gestion.lote.codigo.self': 'to ste vi',
  'gestion.lote.codigo.forbidden':
    'lastniški račun je mogoče spremeniti samo z lastniškimi pravicami',
  'gestion.lote.codigo.deleted': 'račun je zaprt',
  'gestion.lote.codigo.last_owner': 'zadnji lastnik organizacije',
  'gestion.lote.codigo.last_admin': 'zadnji skrbnik organizacije',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms tega ni potrdil; nič ni spremenjeno, poskusite znova, ko bo Rooms spet na voljo',
  'gestion.lote.codigo.platform_blocked':
    'Sytue je blokiral ta račun; odblokira ga lahko samo Sytue',
  'gestion.lote.codigo.error': 'nepričakovana napaka; poskusite znova',
  'gestion.lote.seleccionarVisibles': 'Izberi vse vidne ({count})',
  'gestion.lote.recortado':
    'Množično dejanje zajema največ {max} oseb: izbranih je prvih {max} vidnih.',
};
