/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de Sytue Admin para actuar sobre varias personas, simular el acceso y
 * sacar registros (ver `../index.ts`), en INGLÉS: la fuente de verdad. Los otros 25
 * derivan su tipo de aquí, así que una clave nueva rompe su compilación hasta que se
 * traduzca.
 */
import type { MessageEntry } from '@sytue/i18n';

export const en = {
  // Comunes
  'herr.elige': 'Choose…',
  'herr.recuento': '{count} of {total}',
  'herr.hechos': 'Done: {count} of {total}.',
  'herr.yMas': '{count} more',
  'herr.desconocidos': 'Not in the organisation: {count}',
  'herr.sinComprobar':
    'It was sent, but we could not check how it ended up. Reload the page before repeating it.',
  'herr.avisoCsv': 'The CSV carries people’s names and email addresses.',
  'herr.fallo.titulo': 'Not applied: {count}',
  'herr.fallo.sesion': 'Your session has expired.',
  'herr.fallo.entrar': 'Sign in again',
  'herr.fallo.permiso': 'You do not have permission for this.',
  'herr.fallo.noEsta': 'It no longer exists.',
  'herr.fallo.otro': 'It did not work. Try again in a few seconds.',

  // Dar de baja una cuenta
  'herr.suspendidaAqui':
    'The company directory has removed access in this organisation only. The account still works outside it.',
  'herr.baja.accion': 'Close the account',
  'herr.baja.pregunta': 'Close the account {email}?',
  'herr.baja.explica':
    'This closes the whole Sytue account and signs the person out everywhere. You can restore it from this page until the retention period ends.',
  'herr.baja.motivo': 'Reason',
  'herr.baja.motivoAyuda': 'It is kept with the closure, for whoever reviews it later.',
  'herr.baja.ultima': 'This is the only owner. Name another owner first.',
  'herr.baja.otraOrg':
    'This account is also used outside this organisation, so it cannot be closed from here. You can remove it from the organisation.',
  'herr.baja.yaCerrada': 'It cannot be closed: it is already closed or it is the only owner.',
  'herr.baja.hecha': '{email} has been closed',
  'herr.baja.hasta': 'It can be restored until {when}.',

  // Parar un lote
  'herr.lotes.parar': 'Stop',
  'herr.lotes.titulo': 'Stop this bulk action?',
  'herr.lotes.cuerpo':
    '{action}: {done} of {total} done. Those already done stay as they are; the rest are left alone.',
  'herr.lotes.pedido': 'Stop requested. It stops before the next person.',
  'herr.lotes.yaAcabo': 'It had already finished.',
  'herr.lotes.parando': 'Stopping…',
  'herr.lotes.hastaAqui': 'No failures among the {done} done, out of {total}.',

  // Reenviar una invitación
  'herr.reenviar.accion': 'Resend',
  'herr.reenviar.titulo': 'Send the invitation again?',
  'herr.reenviar.cuerpo':
    'We will email a new link to {email}, with the same role ({role}). The previous link stops working.',
  'herr.reenviar.hecha': 'We have emailed a new link to {email}.',
  'herr.reenviar.fallo': 'The invitation could not be sent again',

  // Editar una aplicación SAML
  'herr.saml.puedeCortar':
    'If these details do not match the ones in {name}, nobody will be able to sign in to it.',

  // Actividad de una persona
  'herr.actividad.titulo': 'Recent activity',
  'herr.actividad.ultimos':
    'Among the last {count} sign-in and administration events. What they do in each app is in:',
  'herr.actividad.vacia': 'Nothing recorded.',
  'herr.actividad.fallido': 'Failed',

  // Directorio de direcciones
  'herr.direcciones.titulo': 'Addresses and aliases',
  'herr.direcciones.ayuda': 'Every email address in the organisation and who receives it.',
  'herr.direcciones.buscar': 'Search by address or person',
  'herr.direcciones.alias': 'Alias',
  'herr.direcciones.vacia': 'No address matches.',
  'herr.direcciones.masQueVer': 'Showing the first {count}. Search to find the rest.',
  'herr.direcciones.aviso':
    'The CSV carries every address with the name and email of the person who receives it.',

  // Grupos
  'herr.grupo.abrir': 'Add to a group',
  'herr.grupo.cual': 'Group (people selected: {count})',
  'herr.grupo.sinDinamicos': 'Dynamic groups are not listed: their rule decides who is in.',
  'herr.grupo.ninguno': 'There are no groups to add people to by hand.',
  'herr.grupo.dentro': 'Now in “{group}”: {count} of {total}.',
  'herr.uso.titulo': 'Access rules that use it',
  'herr.uso.ninguna': 'No access rule names this group.',
  'herr.uso.sinPermiso': 'You do not have permission to see the access rules.',
  'herr.uso.incluye': 'Applies to it',
  'herr.uso.exime': 'Exempts it',
  'herr.uso.sinNadie': 'If you delete the group, this rule will no longer apply to anyone.',
  'herr.uso.menosGente': 'If you delete the group, its members will no longer be covered.',
  'herr.uso.sinEximir': 'If you delete the group, its members will lose the exemption.',
  'herr.bloque.abrir': 'Paste a list of emails',
  'herr.bloque.lista': 'Emails to add',
  'herr.bloque.ayuda': 'One per line, or separated by commas. Up to {max} at a time.',
  'herr.bloque.demasiadas': 'There are more than {max}. Split the list.',
  'herr.bloque.leidas': 'Emails found: {count}.',
  'herr.bloque.ignoradas': 'Ignored because they are not emails: {count}.',
  'herr.bloque.entran': 'People who will join: {count}',
  'herr.bloque.yaEstan': 'Already in the group: {count}',

  // Historial de elevaciones
  'herr.elevaciones.titulo': 'History',
  'herr.elevaciones.vacio': 'Nobody has requested elevated access yet.',
  'herr.elevaciones.tope': 'Only the last {count} are shown.',
  'herr.elevaciones.decidio': 'Decided by {email}',
  'herr.elevaciones.verTodas': 'Show all ({count})',

  // Simulador de acceso
  'herr.simular.titulo': 'Try a sign-in',
  'herr.simular.ayuda':
    'Say who signs in, from where and when, and see which rule decides. Nothing is changed.',
  'herr.simular.abrir': 'Start',
  'herr.simular.persona': 'Person',
  'herr.simular.ip': 'IP address',
  'herr.simular.ipHaceFalta': 'Needed: at least one rule looks at the network.',
  'herr.simular.ipMala': 'That is not an IP address.',
  'herr.simular.app': 'Application',
  'herr.simular.appAyuda': 'Its client identifier. Empty: rules for specific apps do not count.',
  'herr.simular.cuando': 'Date and time',
  'herr.simular.utc': 'In UTC, which is the time the rules use.',
  'herr.simular.confianza': 'From a trusted device',
  'herr.simular.conApagadas': 'Count rules that are off as if they were on',
  'herr.simular.entra': 'They would get in',
  'herr.simular.bloqueada': 'They would not get in',
  'herr.simular.pideSegundo': 'They would be asked for the second factor',
  'herr.simular.sinSegundo':
    'They would not get in: a second factor is required and they have none',
  'herr.simular.decide': 'Decided by the rule “{name}”.',
  'herr.simular.ninguna': 'No rule restricts it.',
  'herr.simular.sinGrupos':
    'We could not identify some of this person’s groups: rules by group may be missing here.',
  'herr.simular.seCumple': 'Applies',
  'herr.simular.no.desactivada': 'It is off',
  'herr.simular.no.exenta': 'They are exempt',
  'herr.simular.no.persona': 'It is not for this person',
  'herr.simular.no.red': 'The network does not match',
  'herr.simular.no.app': 'It is for other apps',
  'herr.simular.no.dispositivo': 'The device is trusted',
  'herr.simular.no.horario': 'Outside its hours',
  'herr.simular.limite':
    'Only the rules are checked, not the password or whether the account is suspended.',

  // Plantillas de reglas
  'herr.plantilla.titulo': 'Start from a template',
  'herr.plantilla.ayuda':
    'You review it before saving, and it is saved switched off: you decide when to turn it on.',
  'herr.plantilla.usar': 'Use',
  'herr.plantilla.oficina': 'Second factor outside the office',
  'herr.plantilla.oficinaQue':
    'Asks for the second factor when signing in from a network other than yours. You enter the network of the office.',
  'herr.plantilla.dispositivo': 'Second factor on new devices',
  'herr.plantilla.dispositivoQue':
    'Asks for the second factor when the device is not marked as trusted.',
  'herr.plantilla.noche': 'No access at night',
  'herr.plantilla.nocheQue': 'Blocks sign-ins from 22:00 to 06:00 UTC. You can change the hours.',
  'herr.plantilla.finde': 'No access at weekends',
  'herr.plantilla.findeQue': 'Blocks sign-ins on Saturdays and Sundays, in UTC.',

  // Contraseña segura
  'herr.contrasena.generar': 'Generate a strong password',
  'herr.contrasena.generada': 'Generated password',
  'herr.contrasena.copiala': 'Copy it now: once saved, it is not shown again.',

  // Dispositivos
  'herr.dispositivos.cualquierUso': 'Any last use',
  'herr.dispositivos.sinUso': 'Unused for {days} days',
  'herr.dispositivos.todos': 'Select all ({count})',
  'herr.dispositivos.marcar': 'Select {name}, {user}',
  'herr.dispositivos.revocar': 'Revoke ({count})',
  'herr.dispositivos.titulo': 'Revoke the selected devices ({count})?',
  'herr.dispositivos.cuerpo':
    'They stop being recognised and lose their trust; at the next sign-in they are registered again as unknown. Affected: {people}.',

  // Estado de seguridad
  'herr.estado.titulo': 'Security status',
  'herr.estado.ayuda': 'How each setting is right now, and where to change it.',
  'herr.estado.bien': 'Fine',
  'herr.estado.revisar': 'Worth reviewing',
  'herr.estado.opcional': 'Not set up',
  'herr.estado.sinDatos': 'No data',
  'herr.estado.cuantas': 'People: {count}',
  'herr.estado.minimo': 'Minimum length: {count}',
  'herr.estado.activos': 'Active: {count}',
  'herr.estado.envioFalla': 'The last delivery failed',

  // Quién tiene cada permiso
  'herr.permisos.titulo': 'Who has each permission',
  'herr.permisos.ayuda':
    'Which roles grant it and who receives it through them. Owners and administrators have them all, and temporary elevations are in Privileged access.',
  'herr.permisos.ningunRol': 'No role grants it',
  'herr.permisos.nadie': 'Nobody has a role that grants it.',

  // Detalle de un evento
  'herr.evento.titulo': 'Event detail',
  'herr.evento.copiar': 'Copy as JSON',
  'herr.evento.noCopiado': 'It could not be copied.',
  'herr.evento.masDePersona': 'More from this person',
  'herr.evento.masDeAccion': 'More of this action',

  // Importar atributos
  'herr.importar.titulo': 'Import from CSV',
  'herr.importar.ayuda':
    'Fills in department, job title and location. Nothing changes until you confirm, and an empty cell leaves what was there. The first row must carry these names:',
  'herr.importar.elegir': 'Choose CSV file',
  'herr.importar.ilegible': 'We cannot read that file as CSV.',
  'herr.importar.sinCorreo': 'The “email” column is missing.',
  'herr.importar.sinColumnas': 'There is no department, job title or location column.',
  'herr.importar.vacio': 'There is no row with an email.',
  'herr.importar.demasiadas': 'There are more than {max} people. Split the file.',
  'herr.importar.cambian': 'People who change: {count}',
  'herr.importar.deA': '{field}: {before} → {after}',
  'herr.importar.iguales': 'Already up to date: {count}',
  'herr.importar.filasSin': 'Rows without an email, skipped: {count}',
  'herr.importar.repetidas': 'Repeated rows (the last one counts): {count}',
  'herr.importar.largos': 'Skipped because a value is too long',
  'herr.importar.aplicar': 'Apply ({count})',
  'herr.importar.distinto': 'It was saved with changes: check their record.',

  // Copiar permisos del ERP
  'herr.erp.copiar': 'Copy the permissions of',
  'herr.erp.copiarAyuda':
    'They are put in the table for you to review. Nothing changes until you save.',
  'herr.erp.copiados': 'Modules that change: {count}. Review them and save.',
  'herr.erp.iguales': 'They already have the same permissions.',
  'herr.erp.sinGuardar': 'Discard the changes?',
  'herr.erp.sinGuardarCuerpo': 'The changes to {name} have not been saved.',

  // Registros en CSV
  'herr.registro.aviso':
    'The CSV carries the whole register: who it is about, the dates, the reasons and the notes.',
  'herr.registro.cortado': 'The file only carries the last {count}',
  'herr.registro.incompleto': 'The file is incomplete: there was no answer from {services}',
} satisfies Record<string, MessageEntry>;
