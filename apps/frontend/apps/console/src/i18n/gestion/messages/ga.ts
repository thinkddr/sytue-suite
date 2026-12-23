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

export const ga: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Cad is féidir leo a dhéanamh, agus cén fáth',
  'gestion.acceso.ver': 'Taispeáin',
  'gestion.acceso.error': 'Níorbh fhéidir an rochtain éifeachtach a lódáil.',
  'gestion.acceso.ayuda':
    'Ríomhann Sytue ID é leis an riail chéanna a chuireann sé i bhfeidhm agus é ag údarú. Taispeánann gach cead cá as a dtagann sé; má bhaineann tú an fhoinse sin, seiceáil na cinn eile atá liostaithe anseo.',
  'gestion.acceso.sinPermisos': 'Gan aon cheadanna riaracháin.',
  'gestion.acceso.fuente.integrado': 'Ról ionsuite: {role}',
  'gestion.acceso.fuente.rol': 'Ról: {name}',
  'gestion.acceso.fuente.elevacion': 'Ardaithe go {name} go dtí {when}',
  'gestion.acceso.pendientes': 'Ardaithe ag fanacht le ceadú',
  'gestion.acceso.pendiente': '{role}, iarrtha {when}',
  'gestion.acceso.grupos': 'Grúpaí',
  'gestion.acceso.sinGrupos': 'Níl i ngrúpa ar bith.',
  'gestion.acceso.calculado': 'Ríofa {when}',
  'gestion.sesiones.titulo': 'Seisiúin oscailte',
  'gestion.sesiones.ver': 'Taispeáin',
  'gestion.sesiones.error': 'Níorbh fhéidir na seisiúin a lódáil.',
  'gestion.sesiones.vacia': 'Níl aon seisiún oscailte.',
  'gestion.sesiones.inicio': 'logáilte isteach {when}',
  'gestion.sesiones.caduca': 'rachaidh in éag {when}',
  'gestion.sesiones.mfa': 'Dara fachtóir',
  'gestion.sesiones.sinMfa': 'Pasfhocal amháin',
  'gestion.sesiones.total': 'Seisiúin oscailte: {count}',
  'gestion.bajas.titulo': 'Cuntais dúnta is féidir leat a athchóiriú',
  'gestion.bajas.ayuda':
    'Coimeádann cuntas dúnta a shonraí ar feadh {days} lá. Tugann athchóiriú ar ais é ar fionraí: athghníomhachtaigh san eolaire é chun rochtain a thabhairt ar ais.',
  'gestion.bajas.cerrada': 'dúnta {when}',
  'gestion.bajas.motivo': 'cúis: {reason}',
  'gestion.bajas.quedan': 'Laethanta fágtha: {count}',
  'gestion.bajas.restaurar': 'Athchóirigh',
  'gestion.bajas.confirmarTitulo': '{name} a athchóiriú?',
  'gestion.bajas.confirmar':
    'Tagann an cuntas ar ais ar fionraí, lena shonraí. Ní féidir le haon duine logáil isteach leis go dtí go n-athghníomhachtaíonn tú é.',
  'gestion.bajas.restaurada': '{name} athchóirithe',
  'gestion.bajas.reactivar':
    'Tá sé ar fionraí: athghníomhachtaigh san eolaire é chun rochtain a thabhairt ar ais.',
  'gestion.bajas.fallo': 'Níorbh fhéidir an cuntas a athchóiriú',
  'gestion.retenidas.titulo': 'Aipeanna coinnithe ó dhaoine a d’imigh',
  'gestion.retenidas.ayuda':
    'Nuair a bhog duine aip go dtí a chruinneachán príobháideach, reodh cóip an fhreastalaí dá shonraí inti. Mura bhfuil an duine anseo a thuilleadh chun í a scaoileadh, is féidir leat í a thabhairt ar ais chuig na sonraí ar an bhfreastalaí. Ní scaoiltear Mail as seo riamh.',
  'gestion.retenidas.personales':
    'Is leis an duine {drive} agus {hub}: ní féidir iad a scaoileadh anseo ach nuair nach féidir leis an gcuntas teacht ar ais.',
  'gestion.retenidas.situacion.former_member': 'Ní ball é a thuilleadh',
  'gestion.retenidas.situacion.deleted': 'Cuntas scriosta',
  'gestion.retenidas.situacion.erasing': 'Cuntas á scriosadh',
  'gestion.retenidas.situacion.closed': 'Cuntas dúnta',
  'gestion.retenidas.situacion.restorable': 'Dúnta, is féidir é a athchóiriú fós',
  'gestion.retenidas.situacion.unknown': 'Cuntas anaithnid',
  'gestion.retenidas.desde': 'reoite ó {when}',
  'gestion.retenidas.noSoltable': 'ní féidir é a scaoileadh as seo',
  'gestion.retenidas.salio': 'D’fhág an eagraíocht {when}.',
  'gestion.retenidas.salioAntes': 'D’fhág an eagraíocht roimh {date}.',
  'gestion.retenidas.gracia':
    'Má fhilleann an duine roimh {date}, beidh na haipeanna mar a fágadh iad. Ní fhanann scaoileadh anois leis an lá sin agus ní féidir é a chealú.',
  'gestion.retenidas.soltar': 'Scaoil',
  'gestion.retenidas.confirmarTitulo':
    'Aipeanna {name} a thabhairt ar ais chuig sonraí an fhreastalaí?',
  'gestion.retenidas.confirmar':
    'Filleann siad ar na sonraí ar an bhfreastalaí mar a bhí siad nuair a reodh iad: {products}. Cuirtear an duine ar an eolas má tá a chuntas fós oscailte agus má bhaineann sé le heagraíocht eile.',
  'gestion.retenidas.entiendo':
    'Tuigim go gcailltear a scríobhadh sa chruinneachán amháin tar éis an reoite',
  'gestion.retenidas.resultado.released': 'Ar ais ar shonraí an fhreastalaí: {products}',
  'gestion.retenidas.resultado.stale':
    'Athraithe ó lódáladh an liosta; ní dhearnadh faic: {products}',
  'gestion.retenidas.resultado.not_releasable':
    'Ní féidir é a scaoileadh don chuntas seo: {products}',
  'gestion.retenidas.resultado.merging':
    'Tá an eagraíocht á cumasc; níor scaoileadh aon rud. Bain triail eile as nuair a bheidh sé críochnaithe: {products}',
  'gestion.retenidas.resultado.error':
    'Níorbh fhéidir é a scaoileadh; bain triail eile as: {products}',
  'gestion.retenidas.nada': 'Níl aon rud coinnithe anseo ag an duine seo a thuilleadh',
  'gestion.retenidas.esMiembro':
    'Is ball arís é: is é an duine féin amháin atá in ann a chuid aipeanna a scaoileadh',
  'gestion.retenidas.fallo':
    'Níor críochnaíodh an scaoileadh: féach ar an liosta chun a fheiceáil cad atá fós coinnithe.',
  'gestion.directorio.exportar': 'Easpórtáil CSV',
  'gestion.dispositivos.buscar': 'Cuardaigh duine, gléas nó IP',
  'gestion.dispositivos.confianza': 'Scag de réir iontaobhais',
  'gestion.dispositivos.todos': 'Gach gléas',
  'gestion.dispositivos.recuento': '{count} as {total} á dtaispeáint',
  'gestion.dispositivos.sinResultados': 'Níl aon ghléas ag teacht leis.',
  'gestion.auditoria.rango': 'Raon tapa',
  'gestion.auditoria.hoy': 'Inniu',
  'gestion.auditoria.7d': '7 lá',
  'gestion.auditoria.30d': '30 lá',
  'gestion.roles.duplicar': 'Dúblaigh',
  'gestion.roles.copia': '{name} (cóip)',
  'gestion.lotes.titulo': 'Gníomhartha bulc le déanaí',
  'gestion.lotes.ayuda':
    'An méid a cuireadh i bhfeidhm ar roinnt daoine ag an am céanna, agus cé nárbh fhéidir é a chur i bhfeidhm orthu.',
  'gestion.lotes.ver': 'Taispeáin',
  'gestion.lotes.error': 'Níorbh fhéidir na gníomhartha bulc a lódáil.',
  'gestion.lotes.vacio': 'Níl aon ghníomhartha bulc fós.',
  'gestion.lotes.progreso': '{done} as {total}',
  'gestion.lotes.accion.setRole': 'Athraigh ról',
  'gestion.lotes.estado.ejecutando': 'Ag rith',
  'gestion.lotes.estado.terminado': 'Críochnaithe',
  'gestion.lotes.estado.cancelado': 'Cealaithe',
  'gestion.lotes.estado.interrumpido': 'Briste isteach air',
  'gestion.lotes.detalle': 'Sonraí',
  'gestion.lotes.todosBien': 'Curtha i bhfeidhm ar gach duine.',
  'gestion.lote.fallos': 'Níor cuireadh i bhfeidhm ar',
  'gestion.lote.cerrar': 'Dún',
  'gestion.lote.codigo.not_found': 'níl san eagraíocht seo',
  'gestion.lote.codigo.self': 'is tusa atá ann',
  'gestion.lote.codigo.forbidden': 'ní féidir ach le húinéir úinéir a athrú',
  'gestion.lote.codigo.deleted': 'tá an cuntas dúnta',
  'gestion.lote.codigo.last_owner': 'an t-úinéir deireanach den eagraíocht',
  'gestion.lote.codigo.last_admin': 'an riarthóir deireanach den eagraíocht',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'níor dheimhnigh Rooms é; níor athraíodh aon rud, bain triail eile as nuair a bheidh Rooms ar ais',
  'gestion.lote.codigo.platform_blocked':
    'Chuir Sytue bac ar an gcuntas seo; ní féidir ach le Sytue an bac a bhaint de',
  'gestion.lote.codigo.error': 'earráid gan choinne; bain triail eile as',
  'gestion.lote.seleccionarVisibles': 'Roghnaigh gach ceann infheicthe ({count})',
  'gestion.lote.recortado':
    'Clúdaíonn gníomh bulc {max} duine ar a mhéad: roghnaíodh an chéad {max} atá infheicthe.',
};
