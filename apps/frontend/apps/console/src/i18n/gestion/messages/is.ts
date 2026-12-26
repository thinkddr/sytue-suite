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

export const is: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Hvað viðkomandi má og hvers vegna',
  'gestion.acceso.ver': 'Sýna',
  'gestion.acceso.error': 'Ekki tókst að hlaða raunverulegum aðgangi.',
  'gestion.acceso.ayuda':
    'Sytue ID reiknar þetta með sömu reglu og það notar við heimildir. Hver heimild sýnir hvaðan hún kemur; ef þú fjarlægir upprunann skaltu skoða hina sem eru taldir hér.',
  'gestion.acceso.sinPermisos': 'Engar stjórnunarheimildir.',
  'gestion.acceso.fuente.integrado': 'Innbyggt hlutverk: {role}',
  'gestion.acceso.fuente.rol': 'Hlutverk: {name}',
  'gestion.acceso.fuente.elevacion': 'Hækkað í {name} til {when}',
  'gestion.acceso.pendientes': 'Hækkanir sem bíða samþykkis',
  'gestion.acceso.pendiente': '{role}, beðið um {when}',
  'gestion.acceso.grupos': 'Hópar',
  'gestion.acceso.sinGrupos': 'Ekki í neinum hópi.',
  'gestion.acceso.calculado': 'Reiknað {when}',
  'gestion.sesiones.titulo': 'Opnar lotur',
  'gestion.sesiones.ver': 'Sýna',
  'gestion.sesiones.error': 'Ekki tókst að hlaða lotunum.',
  'gestion.sesiones.vacia': 'Engar opnar lotur.',
  'gestion.sesiones.inicio': 'skráð inn {when}',
  'gestion.sesiones.caduca': 'rennur út {when}',
  'gestion.sesiones.mfa': 'Annar þáttur',
  'gestion.sesiones.sinMfa': 'Aðeins lykilorð',
  'gestion.sesiones.total': 'Opnar lotur: {count}',
  'gestion.bajas.titulo': 'Lokaðir aðgangar sem enn má endurheimta',
  'gestion.bajas.ayuda':
    'Lokaður aðgangur heldur gögnunum í {days} daga. Endurheimt skilar honum í biðstöðu: virkjaðu hann aftur í notendaskránni til að veita aðgang á ný.',
  'gestion.bajas.cerrada': 'lokað {when}',
  'gestion.bajas.motivo': 'ástæða: {reason}',
  'gestion.bajas.quedan': 'Dagar eftir: {count}',
  'gestion.bajas.restaurar': 'Endurheimta',
  'gestion.bajas.confirmarTitulo': 'Endurheimta {name}?',
  'gestion.bajas.confirmar':
    'Aðgangurinn kemur til baka í biðstöðu, með gögnunum. Enginn getur skráð sig inn fyrr en þú virkjar hann aftur.',
  'gestion.bajas.restaurada': '{name} endurheimt',
  'gestion.bajas.reactivar':
    'Hann er í biðstöðu: virkjaðu hann í notendaskránni til að veita aðgang á ný.',
  'gestion.bajas.fallo': 'Ekki tókst að endurheimta aðganginn',
  'gestion.retenidas.titulo': 'Haldin forrit fólks sem er farið',
  'gestion.retenidas.ayuda':
    'Þegar einhver færði forrit í einkahvelfinguna sína var afrit gagnanna á þjóninum fryst. Ef viðkomandi er ekki lengur hér til að losa það geturðu fært það aftur í gögnin á þjóninum. Mail er aldrei losað héðan.',
  'gestion.retenidas.personales':
    '{drive} og {hub} tilheyra viðkomandi: aðeins er hægt að losa þau hér þegar aðgangurinn getur ekki lengur snúið aftur.',
  'gestion.retenidas.situacion.former_member': 'Ekki lengur meðlimur',
  'gestion.retenidas.situacion.deleted': 'Aðgangi eytt',
  'gestion.retenidas.situacion.erasing': 'Verið að eyða aðgangi',
  'gestion.retenidas.situacion.closed': 'Aðgangi lokað',
  'gestion.retenidas.situacion.restorable': 'Lokaður, enn hægt að endurheimta',
  'gestion.retenidas.situacion.unknown': 'Óþekktur aðgangur',
  'gestion.retenidas.desde': 'fryst síðan {when}',
  'gestion.retenidas.noSoltable': 'ekki hægt að losa héðan',
  'gestion.retenidas.salio': 'Fór úr stofnuninni {when}.',
  'gestion.retenidas.salioAntes': 'Fór úr stofnuninni fyrir {date}.',
  'gestion.retenidas.gracia':
    'Ef viðkomandi snýr aftur fyrir {date} eru forritin óbreytt. Að losa núna bíður ekki þess dags og er ekki hægt að afturkalla.',
  'gestion.retenidas.soltar': 'Losa',
  'gestion.retenidas.confirmarTitulo': 'Færa forrit {name} aftur í gögnin á þjóninum?',
  'gestion.retenidas.confirmar':
    'Þau fara aftur í gögnin á þjóninum eins og þau voru við frystingu: {products}. Viðkomandi fær tilkynningu ef aðgangurinn er enn opinn og tilheyrir annarri stofnun.',
  'gestion.retenidas.entiendo':
    'Ég skil að það sem var aðeins skrifað í hvelfinguna eftir frystingu tapast',
  'gestion.retenidas.resultado.released': 'Aftur í gögnunum á þjóninum: {products}',
  'gestion.retenidas.resultado.stale':
    'Breyttist eftir að listinn var hlaðinn; ekkert var gert: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Ekki hægt að losa fyrir þennan aðgang: {products}',
  'gestion.retenidas.resultado.merging':
    'Verið er að sameina stofnunina; ekkert var losað. Reyndu aftur þegar því er lokið: {products}',
  'gestion.retenidas.resultado.error': 'Ekki tókst að losa; reyndu aftur: {products}',
  'gestion.retenidas.nada': 'Þessi manneskja á ekkert haldið hér lengur',
  'gestion.retenidas.esMiembro': 'Er aftur meðlimur: aðeins viðkomandi getur losað forritin sín',
  'gestion.retenidas.fallo':
    'Losunin kláraðist ekki: skoðaðu listann til að sjá hvað er enn haldið.',
  'gestion.directorio.exportar': 'Flytja út CSV',
  'gestion.dispositivos.buscar': 'Leita að einstaklingi, tæki eða IP',
  'gestion.dispositivos.confianza': 'Sía eftir trausti',
  'gestion.dispositivos.todos': 'Öll tæki',
  'gestion.dispositivos.recuento': 'Sýnir {count} af {total}',
  'gestion.dispositivos.sinResultados': 'Ekkert tæki passar.',
  'gestion.auditoria.rango': 'Fljótlegt tímabil',
  'gestion.auditoria.hoy': 'Í dag',
  'gestion.auditoria.7d': '7 dagar',
  'gestion.auditoria.30d': '30 dagar',
  'gestion.roles.duplicar': 'Tvöfalda',
  'gestion.roles.copia': '{name} (afrit)',
  'gestion.lotes.titulo': 'Nýlegar fjöldaaðgerðir',
  'gestion.lotes.ayuda': 'Hvað var gert fyrir marga í einu og hjá hverjum það tókst ekki.',
  'gestion.lotes.ver': 'Sýna',
  'gestion.lotes.error': 'Ekki tókst að hlaða fjöldaaðgerðum.',
  'gestion.lotes.vacio': 'Engar fjöldaaðgerðir enn.',
  'gestion.lotes.progreso': '{done} af {total}',
  'gestion.lotes.accion.setRole': 'Breyta hlutverki',
  'gestion.lotes.estado.ejecutando': 'Í gangi',
  'gestion.lotes.estado.terminado': 'Lokið',
  'gestion.lotes.estado.cancelado': 'Hætt við',
  'gestion.lotes.estado.interrumpido': 'Rofið',
  'gestion.lotes.detalle': 'Nánar',
  'gestion.lotes.todosBien': 'Gert hjá öllum.',
  'gestion.lote.fallos': 'Ekki gert hjá',
  'gestion.lote.cerrar': 'Loka',
  'gestion.lote.codigo.not_found': 'er ekki í þessari stofnun',
  'gestion.lote.codigo.self': 'þetta ert þú',
  'gestion.lote.codigo.forbidden': 'það þarf eigandaréttindi til að breyta eigandaaðgangi',
  'gestion.lote.codigo.deleted': 'aðganginum hefur verið lokað',
  'gestion.lote.codigo.last_owner': 'síðasti eigandi stofnunarinnar',
  'gestion.lote.codigo.last_admin': 'síðasti stjórnandi stofnunarinnar',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms staðfesti það ekki; engu var breytt, reyndu aftur þegar Rooms er komið aftur',
  'gestion.lote.codigo.platform_blocked':
    'Sytue lokaði á þennan aðgang; aðeins Sytue getur opnað hann aftur',
  'gestion.lote.codigo.error': 'óvænt villa; reyndu aftur',
  'gestion.lote.seleccionarVisibles': 'Velja allt sýnilegt ({count})',
  'gestion.lote.recortado':
    'Fjöldaaðgerð nær að hámarki til {max} manns: fyrstu {max} sýnilegu eru valin.',
};
