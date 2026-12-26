/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de gestión de personas de Sytue Admin (acceso efectivo,
 * sesiones, bajas recuperables, lotes, export del directorio, dispositivos,
 * auditoría y roles), en INGLÉS: la fuente de verdad. Los otros 25 derivan su
 * tipo de aquí, así que una clave nueva rompe su compilación hasta que se traduzca.
 */
import type { MessageEntry } from '@sytue/i18n';

export const en = {
  'gestion.acceso.titulo': 'What they can do, and why',
  'gestion.acceso.ver': 'Show',
  'gestion.acceso.error': 'The effective access could not be loaded.',
  'gestion.acceso.ayuda':
    'Calculated by Sytue ID with the same rule it applies when authorising. Each permission shows where it comes from; if you remove that source, check the others listed here.',
  'gestion.acceso.sinPermisos': 'No administration permissions.',
  'gestion.acceso.fuente.integrado': 'Built-in role: {role}',
  'gestion.acceso.fuente.rol': 'Role: {name}',
  'gestion.acceso.fuente.elevacion': 'Elevated to {name} until {when}',
  'gestion.acceso.pendientes': 'Elevations waiting for approval',
  'gestion.acceso.pendiente': '{role}, requested {when}',
  'gestion.acceso.grupos': 'Groups',
  'gestion.acceso.sinGrupos': 'Not in any group.',
  'gestion.acceso.calculado': 'Calculated {when}',
  'gestion.sesiones.titulo': 'Open sessions',
  'gestion.sesiones.ver': 'Show',
  'gestion.sesiones.error': 'The sessions could not be loaded.',
  'gestion.sesiones.vacia': 'No open sessions.',
  'gestion.sesiones.inicio': 'signed in {when}',
  'gestion.sesiones.caduca': 'expires {when}',
  'gestion.sesiones.mfa': 'Second factor',
  'gestion.sesiones.sinMfa': 'Password only',
  'gestion.sesiones.total': 'Open sessions: {count}',
  'gestion.bajas.titulo': 'Closed accounts you can restore',
  'gestion.bajas.ayuda':
    'A closed account keeps its data for {days} days. Restoring brings it back suspended: reactivate it in the directory to give access back.',
  'gestion.bajas.cerrada': 'closed {when}',
  'gestion.bajas.motivo': 'reason: {reason}',
  'gestion.bajas.quedan': 'Days left: {count}',
  'gestion.bajas.restaurar': 'Restore',
  'gestion.bajas.confirmarTitulo': 'Restore {name}?',
  'gestion.bajas.confirmar':
    'The account comes back suspended, with its data. Nobody can sign in with it until you reactivate it.',
  'gestion.bajas.restaurada': '{name} restored',
  'gestion.bajas.reactivar': 'It is suspended: reactivate it in the directory to give access back.',
  'gestion.bajas.fallo': 'The account could not be restored',
  'gestion.retenidas.titulo': 'Apps held for people who left',
  'gestion.retenidas.ayuda':
    'When someone moved an app to their private vault, the server copy of their data in it was frozen. If they are no longer here to release it, you can return it to the data on the server. Mail is never released from here.',
  'gestion.retenidas.personales':
    '{drive} and {hub} belong to the person: they can only be released here once the account can no longer come back.',
  'gestion.retenidas.situacion.former_member': 'No longer a member',
  'gestion.retenidas.situacion.deleted': 'Account deleted',
  'gestion.retenidas.situacion.erasing': 'Account being deleted',
  'gestion.retenidas.situacion.closed': 'Account closed',
  'gestion.retenidas.situacion.restorable': 'Closed, can still be restored',
  'gestion.retenidas.situacion.unknown': 'Unknown account',
  'gestion.retenidas.desde': 'frozen since {when}',
  'gestion.retenidas.noSoltable': 'cannot be released from here',
  'gestion.retenidas.salio': 'Left the organisation {when}.',
  'gestion.retenidas.salioAntes': 'Left the organisation before {date}.',
  'gestion.retenidas.gracia':
    'If they come back before {date}, they find their apps as they left them. Releasing now does not wait for that day and cannot be undone.',
  'gestion.retenidas.soltar': 'Release',
  'gestion.retenidas.confirmarTitulo': 'Return the apps of {name} to the server data?',
  'gestion.retenidas.confirmar':
    'They go back to the data on the server as it was when it was frozen: {products}. The person is notified if their account is still open and they belong to another organisation.',
  'gestion.retenidas.entiendo':
    'I understand that anything written only in the vault after the freeze is lost',
  'gestion.retenidas.resultado.released': 'Back to the server data: {products}',
  'gestion.retenidas.resultado.stale':
    'Changed since the list was loaded; nothing was done: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Cannot be released for this account: {products}',
  'gestion.retenidas.resultado.merging':
    'The organisation is being merged; nothing was released. Try again once it has finished: {products}',
  'gestion.retenidas.resultado.error': 'Could not be released; try again: {products}',
  'gestion.retenidas.nada': 'This person no longer has anything held here',
  'gestion.retenidas.esMiembro': 'They are a member again: only they can release their apps',
  'gestion.retenidas.fallo':
    'The release did not finish: check the list to see what is still held.',
  'gestion.directorio.exportar': 'Export CSV',
  'gestion.dispositivos.buscar': 'Search person, device or IP',
  'gestion.dispositivos.confianza': 'Filter by trust',
  'gestion.dispositivos.todos': 'All devices',
  'gestion.dispositivos.recuento': 'Showing {count} of {total}',
  'gestion.dispositivos.sinResultados': 'No device matches.',
  'gestion.auditoria.rango': 'Quick range',
  'gestion.auditoria.hoy': 'Today',
  'gestion.auditoria.7d': '7 days',
  'gestion.auditoria.30d': '30 days',
  'gestion.roles.duplicar': 'Duplicate',
  'gestion.roles.copia': '{name} (copy)',
  'gestion.lotes.titulo': 'Recent bulk actions',
  'gestion.lotes.ayuda':
    'What was applied to several people at once, and to whom it could not be applied.',
  'gestion.lotes.ver': 'Show',
  'gestion.lotes.error': 'The bulk actions could not be loaded.',
  'gestion.lotes.vacio': 'No bulk actions yet.',
  'gestion.lotes.progreso': '{done} of {total}',
  'gestion.lotes.accion.setRole': 'Change role',
  'gestion.lotes.estado.ejecutando': 'Running',
  'gestion.lotes.estado.terminado': 'Finished',
  'gestion.lotes.estado.cancelado': 'Canceled',
  'gestion.lotes.estado.interrumpido': 'Interrupted',
  'gestion.lotes.detalle': 'Details',
  'gestion.lotes.todosBien': 'Applied to everyone.',
  'gestion.lote.fallos': 'Not applied to',
  'gestion.lote.cerrar': 'Dismiss',
  'gestion.lote.codigo.not_found': 'not in this organisation',
  'gestion.lote.codigo.self': 'it is you',
  'gestion.lote.codigo.forbidden': 'only an owner can change an owner',
  'gestion.lote.codigo.deleted': 'the account is closed',
  'gestion.lote.codigo.last_owner': "they are the organisation's last owner",
  'gestion.lote.codigo.last_admin': "they are the organisation's last administrator",
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms did not confirm it; nothing changed, try again when Rooms is back',
  'gestion.lote.codigo.platform_blocked': 'Sytue blocked this account; only Sytue can unblock it',
  'gestion.lote.codigo.error': 'unexpected error; try again',
  'gestion.lote.seleccionarVisibles': 'Select all visible ({count})',
  'gestion.lote.recortado':
    'A bulk action covers at most {max} people: the first {max} visible are selected.',
} satisfies Record<string, MessageEntry>;
