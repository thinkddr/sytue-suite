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

export const mt: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': "X'jista' jagħmel, u għaliex",
  'gestion.acceso.ver': 'Uri',
  'gestion.acceso.error': 'L-aċċess effettiv ma setax jitgħabba.',
  'gestion.acceso.ayuda':
    'Jikkalkulah Sytue ID bl-istess regola li juża meta jawtorizza. Kull permess juri minn fejn ġej; jekk tneħħi dak is-sors, iċċekkja l-oħrajn elenkati hawn.',
  'gestion.acceso.sinPermisos': "L-ebda permess ta' amministrazzjoni.",
  'gestion.acceso.fuente.integrado': 'Rwol integrat: {role}',
  'gestion.acceso.fuente.rol': 'Rwol: {name}',
  'gestion.acceso.fuente.elevacion': 'Elevat għal {name} sa {when}',
  'gestion.acceso.pendientes': 'Elevazzjonijiet jistennew l-approvazzjoni',
  'gestion.acceso.pendiente': '{role}, mitlub fi {when}',
  'gestion.acceso.grupos': 'Gruppi',
  'gestion.acceso.sinGrupos': "Mhux f'ebda grupp.",
  'gestion.acceso.calculado': 'Ikkalkulat fi {when}',
  'gestion.sesiones.titulo': 'Sessjonijiet miftuħa',
  'gestion.sesiones.ver': 'Uri',
  'gestion.sesiones.error': 'Is-sessjonijiet ma setgħux jitgħabbew.',
  'gestion.sesiones.vacia': "M'hemmx sessjonijiet miftuħa.",
  'gestion.sesiones.inicio': 'daħal fi {when}',
  'gestion.sesiones.caduca': 'jiskadi fi {when}',
  'gestion.sesiones.mfa': 'It-tieni fattur',
  'gestion.sesiones.sinMfa': 'Password biss',
  'gestion.sesiones.total': 'Sessjonijiet miftuħa: {count}',
  'gestion.bajas.titulo': "Kontijiet magħluqa li għadek tista' terġa' ġġib",
  'gestion.bajas.ayuda':
    "Kont magħluq iżomm id-dejta tiegħu għal {days} jum. Ir-restawr iġibu lura sospiż: erġa' attivah fid-direttorju biex terġa' tagħtih aċċess.",
  'gestion.bajas.cerrada': 'magħluq fi {when}',
  'gestion.bajas.motivo': 'raġuni: {reason}',
  'gestion.bajas.quedan': 'Jiem li fadal: {count}',
  'gestion.bajas.restaurar': 'Irrestawra',
  'gestion.bajas.confirmarTitulo': "Terġa' ġġib lil {name}?",
  'gestion.bajas.confirmar':
    "Il-kont jerġa' lura sospiż, bid-dejta tiegħu. Ħadd ma jista' jidħol bih sakemm terġa' tattivah.",
  'gestion.bajas.restaurada': "{name} reġa' nġieb",
  'gestion.bajas.reactivar':
    "Huwa sospiż: erġa' attivah fid-direttorju biex terġa' tagħtih aċċess.",
  'gestion.bajas.fallo': "Il-kont ma setax jerġa' jinġieb",
  'gestion.retenidas.titulo': 'Apps miżmuma ta’ persuni li telqu',
  'gestion.retenidas.ayuda':
    'Meta xi ħadd ressaq app lejn il-kaxxaforti privata tiegħu, il-kopja fuq is-server tad-dejta tiegħu fiha ġiet iffriżata. Jekk il-persuna m’għadhiex hawn biex tħalliha, tista’ terġa’ tressaqha lejn id-dejta fuq is-server. Il-Mail qatt ma jinħeles minn hawn.',
  'gestion.retenidas.personales':
    '{drive} u {hub} huma tal-persuna: jistgħu jinħelsu hawn biss meta l-kont ma jkunx jista’ jerġa’ lura.',
  'gestion.retenidas.situacion.former_member': 'M’għadux membru',
  'gestion.retenidas.situacion.deleted': 'Kont imħassar',
  'gestion.retenidas.situacion.erasing': 'Kont qed jitħassar',
  'gestion.retenidas.situacion.closed': 'Kont magħluq',
  'gestion.retenidas.situacion.restorable': 'Magħluq, għadu jista’ jiġi rrestawrat',
  'gestion.retenidas.situacion.unknown': 'Kont mhux magħruf',
  'gestion.retenidas.desde': 'iffriżat minn {when}',
  'gestion.retenidas.noSoltable': 'ma jistax jinħeles minn hawn',
  'gestion.retenidas.salio': 'Ħruġ mill-organizzazzjoni: {when}.',
  'gestion.retenidas.salioAntes': 'Ħruġ mill-organizzazzjoni: qabel {date}.',
  'gestion.retenidas.gracia':
    'Jekk il-persuna terġa’ lura qabel {date}, issib l-apps kif ħallithom. Il-ħelsien issa ma jistenniex dak il-jum u ma jistax jitreġġa’ lura.',
  'gestion.retenidas.soltar': 'Eħles',
  'gestion.retenidas.confirmarTitulo': 'Terġa’ tressaq l-apps ta’ {name} lejn id-dejta tas-server?',
  'gestion.retenidas.confirmar':
    'Jerġgħu lura għad-dejta fuq is-server kif kienet meta ġiet iffriżata: {products}. Il-persuna tiġi avżata jekk il-kont tagħha għadu miftuħ u tagħmel parti minn organizzazzjoni oħra.',
  'gestion.retenidas.entiendo':
    'Nifhem li jintilef dak li nkiteb biss fil-kaxxaforti wara l-iffriżar',
  'gestion.retenidas.resultado.released': 'Lura fuq id-dejta tas-server: {products}',
  'gestion.retenidas.resultado.stale':
    'Inbidel minn meta ttella’ l-elenku; ma sar xejn: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Ma jistax jinħeles għal dan il-kont: {products}',
  'gestion.retenidas.resultado.merging':
    'L-organizzazzjoni qed tingħaqad; ma nħeles xejn. Erġa’ pprova meta titlesta l-għaqda: {products}',
  'gestion.retenidas.resultado.error': 'Ma setax jinħeles; erġa’ pprova: {products}',
  'gestion.retenidas.nada': 'Din il-persuna m’għandha xejn miżmum hawn aktar',
  'gestion.retenidas.esMiembro': 'Reġa’ sar membru: il-persuna biss tista’ teħles l-apps tagħha',
  'gestion.retenidas.fallo': 'Il-ħelsien ma ntemmx: iċċekkja l-elenku biex tara x’għadu miżmum.',
  'gestion.directorio.exportar': 'Esporta CSV',
  'gestion.dispositivos.buscar': 'Fittex persuna, apparat jew IP',
  'gestion.dispositivos.confianza': 'Iffiltra skont il-fiduċja',
  'gestion.dispositivos.todos': 'L-apparati kollha',
  'gestion.dispositivos.recuento': 'Qed jintwerew {count} minn {total}',
  'gestion.dispositivos.sinResultados': 'L-ebda apparat ma jaqbel.',
  'gestion.auditoria.rango': 'Medda malajr',
  'gestion.auditoria.hoy': 'Illum',
  'gestion.auditoria.7d': '7 ijiem',
  'gestion.auditoria.30d': '30 jum',
  'gestion.roles.duplicar': 'Idduplika',
  'gestion.roles.copia': '{name} (kopja)',
  'gestion.lotes.titulo': 'Azzjonijiet bl-ingrossa riċenti',
  'gestion.lotes.ayuda':
    "X'ġie applikat lil diversi persuni f'daqqa, u lil min ma setax jiġi applikat.",
  'gestion.lotes.ver': 'Uri',
  'gestion.lotes.error': 'L-azzjonijiet bl-ingrossa ma setgħux jitgħabbew.',
  'gestion.lotes.vacio': "Għad m'hemmx azzjonijiet bl-ingrossa.",
  'gestion.lotes.progreso': '{done} minn {total}',
  'gestion.lotes.accion.setRole': 'Ibdel ir-rwol',
  'gestion.lotes.estado.ejecutando': 'Għaddej',
  'gestion.lotes.estado.terminado': 'Lest',
  'gestion.lotes.estado.cancelado': 'Ikkanċellat',
  'gestion.lotes.estado.interrumpido': 'Interrott',
  'gestion.lotes.detalle': 'Dettalji',
  'gestion.lotes.todosBien': 'Ġie applikat għal kulħadd.',
  'gestion.lote.fallos': 'Ma ġiex applikat għal',
  'gestion.lote.cerrar': 'Agħlaq',
  'gestion.lote.codigo.not_found': "mhux f'din l-organizzazzjoni",
  'gestion.lote.codigo.self': 'int stess',
  'gestion.lote.codigo.forbidden': "biex tibdel kont ta' sid trid drittijiet ta' sid",
  'gestion.lote.codigo.deleted': 'il-kont huwa magħluq',
  'gestion.lote.codigo.last_owner': 'l-aħħar sid tal-organizzazzjoni',
  'gestion.lote.codigo.last_admin': 'l-aħħar amministratur tal-organizzazzjoni',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms ma kkonfermahiex; ma nbidel xejn, erġa’ pprova meta Rooms jerġa’ jkun disponibbli',
  'gestion.lote.codigo.platform_blocked':
    'Sytue imblokka dan il-kont; Sytue biss jista’ jneħħi l-imblokk',
  'gestion.lote.codigo.error': "żball mhux mistenni; erġa' pprova",
  'gestion.lote.seleccionarVisibles': 'Agħżel dawk kollha viżibbli ({count})',
  'gestion.lote.recortado':
    'Azzjoni bl-ingrossa tkopri l-iktar {max} persuna: intgħażlu l-ewwel {max} viżibbli.',
};
