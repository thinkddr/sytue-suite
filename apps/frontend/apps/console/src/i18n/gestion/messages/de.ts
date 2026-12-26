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

export const de: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Was die Person darf und warum',
  'gestion.acceso.ver': 'Anzeigen',
  'gestion.acceso.error': 'Der effektive Zugriff konnte nicht geladen werden.',
  'gestion.acceso.ayuda':
    'Berechnet von Sytue ID nach derselben Regel, mit der es autorisiert. Jede Berechtigung zeigt ihre Quelle; entfernen Sie diese, prüfen Sie die übrigen hier aufgeführten.',
  'gestion.acceso.sinPermisos': 'Keine Administrationsberechtigungen.',
  'gestion.acceso.fuente.integrado': 'Integrierte Rolle: {role}',
  'gestion.acceso.fuente.rol': 'Rolle: {name}',
  'gestion.acceso.fuente.elevacion': 'Erhöht auf {name} bis {when}',
  'gestion.acceso.pendientes': 'Erhöhungen, die auf Genehmigung warten',
  'gestion.acceso.pendiente': '{role}, beantragt am {when}',
  'gestion.acceso.grupos': 'Gruppen',
  'gestion.acceso.sinGrupos': 'In keiner Gruppe.',
  'gestion.acceso.calculado': 'Berechnet am {when}',
  'gestion.sesiones.titulo': 'Offene Sitzungen',
  'gestion.sesiones.ver': 'Anzeigen',
  'gestion.sesiones.error': 'Die Sitzungen konnten nicht geladen werden.',
  'gestion.sesiones.vacia': 'Keine offenen Sitzungen.',
  'gestion.sesiones.inicio': 'angemeldet am {when}',
  'gestion.sesiones.caduca': 'läuft ab am {when}',
  'gestion.sesiones.mfa': 'Zweiter Faktor',
  'gestion.sesiones.sinMfa': 'Nur Passwort',
  'gestion.sesiones.total': 'Offene Sitzungen: {count}',
  'gestion.bajas.titulo': 'Geschlossene Konten, die Sie wiederherstellen können',
  'gestion.bajas.ayuda':
    'Ein geschlossenes Konto behält seine Daten {days} Tage. Wiederherstellen bringt es gesperrt zurück: Reaktivieren Sie es im Verzeichnis, um den Zugriff zurückzugeben.',
  'gestion.bajas.cerrada': 'geschlossen am {when}',
  'gestion.bajas.motivo': 'Grund: {reason}',
  'gestion.bajas.quedan': 'Verbleibende Tage: {count}',
  'gestion.bajas.restaurar': 'Wiederherstellen',
  'gestion.bajas.confirmarTitulo': '{name} wiederherstellen?',
  'gestion.bajas.confirmar':
    'Das Konto kommt gesperrt und mit seinen Daten zurück. Niemand kann sich damit anmelden, bis Sie es reaktivieren.',
  'gestion.bajas.restaurada': '{name} wiederhergestellt',
  'gestion.bajas.reactivar':
    'Es ist gesperrt: Reaktivieren Sie es im Verzeichnis, um den Zugriff zurückzugeben.',
  'gestion.bajas.fallo': 'Das Konto konnte nicht wiederhergestellt werden',
  'gestion.retenidas.titulo': 'Zurückgehaltene Apps ausgeschiedener Personen',
  'gestion.retenidas.ayuda':
    'Als jemand eine App in seinen privaten Tresor verschoben hat, wurde die Serverkopie seiner Daten darin eingefroren. Ist die Person nicht mehr da, um sie freizugeben, können Sie sie zu den Daten auf dem Server zurückführen. Mail wird hier nie freigegeben.',
  'gestion.retenidas.personales':
    '{drive} und {hub} gehören der Person: Sie können hier erst freigegeben werden, wenn das Konto nicht mehr zurückkommen kann.',
  'gestion.retenidas.situacion.former_member': 'Kein Mitglied mehr',
  'gestion.retenidas.situacion.deleted': 'Konto gelöscht',
  'gestion.retenidas.situacion.erasing': 'Konto wird gelöscht',
  'gestion.retenidas.situacion.closed': 'Konto geschlossen',
  'gestion.retenidas.situacion.restorable': 'Geschlossen, noch wiederherstellbar',
  'gestion.retenidas.situacion.unknown': 'Unbekanntes Konto',
  'gestion.retenidas.desde': 'eingefroren seit {when}',
  'gestion.retenidas.noSoltable': 'kann hier nicht freigegeben werden',
  'gestion.retenidas.salio': 'Hat die Organisation {when} verlassen.',
  'gestion.retenidas.salioAntes': 'Hat die Organisation vor dem {date} verlassen.',
  'gestion.retenidas.gracia':
    'Kommt die Person vor dem {date} zurück, findet sie ihre Apps so vor, wie sie sie verlassen hat. Eine Freigabe jetzt wartet nicht auf diesen Tag und lässt sich nicht rückgängig machen.',
  'gestion.retenidas.soltar': 'Freigeben',
  'gestion.retenidas.confirmarTitulo': 'Die Apps von {name} zu den Serverdaten zurückführen?',
  'gestion.retenidas.confirmar':
    'Sie kehren zu den Daten auf dem Server zurück, wie sie beim Einfrieren waren: {products}. Die Person wird benachrichtigt, wenn ihr Konto noch offen ist und sie einer anderen Organisation angehört.',
  'gestion.retenidas.entiendo':
    'Mir ist klar, dass verloren geht, was nach dem Einfrieren nur im Tresor geschrieben wurde',
  'gestion.retenidas.resultado.released': 'Zurück bei den Serverdaten: {products}',
  'gestion.retenidas.resultado.stale':
    'Seit dem Laden der Liste geändert; nichts wurde getan: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Für dieses Konto nicht freigebbar: {products}',
  'gestion.retenidas.resultado.merging':
    'Die Organisation wird zusammengeführt; nichts wurde freigegeben. Versuchen Sie es erneut, wenn das abgeschlossen ist: {products}',
  'gestion.retenidas.resultado.error':
    'Konnte nicht freigegeben werden; versuchen Sie es erneut: {products}',
  'gestion.retenidas.nada': 'Diese Person hat hier nichts mehr zurückgehalten',
  'gestion.retenidas.esMiembro':
    'Die Person ist wieder Mitglied: Nur sie selbst kann ihre Apps freigeben',
  'gestion.retenidas.fallo':
    'Die Freigabe wurde nicht abgeschlossen: Prüfen Sie in der Liste, was noch zurückgehalten wird.',
  'gestion.directorio.exportar': 'CSV exportieren',
  'gestion.dispositivos.buscar': 'Person, Gerät oder IP suchen',
  'gestion.dispositivos.confianza': 'Nach Vertrauen filtern',
  'gestion.dispositivos.todos': 'Alle Geräte',
  'gestion.dispositivos.recuento': '{count} von {total} angezeigt',
  'gestion.dispositivos.sinResultados': 'Kein Gerät passt.',
  'gestion.auditoria.rango': 'Schnellauswahl Zeitraum',
  'gestion.auditoria.hoy': 'Heute',
  'gestion.auditoria.7d': '7 Tage',
  'gestion.auditoria.30d': '30 Tage',
  'gestion.roles.duplicar': 'Duplizieren',
  'gestion.roles.copia': '{name} (Kopie)',
  'gestion.lotes.titulo': 'Letzte Massenaktionen',
  'gestion.lotes.ayuda':
    'Was auf mehrere Personen gleichzeitig angewendet wurde und bei wem es nicht ging.',
  'gestion.lotes.ver': 'Anzeigen',
  'gestion.lotes.error': 'Die Massenaktionen konnten nicht geladen werden.',
  'gestion.lotes.vacio': 'Noch keine Massenaktionen.',
  'gestion.lotes.progreso': '{done} von {total}',
  'gestion.lotes.accion.setRole': 'Rolle ändern',
  'gestion.lotes.estado.ejecutando': 'Läuft',
  'gestion.lotes.estado.terminado': 'Abgeschlossen',
  'gestion.lotes.estado.cancelado': 'Abgebrochen',
  'gestion.lotes.estado.interrumpido': 'Unterbrochen',
  'gestion.lotes.detalle': 'Details',
  'gestion.lotes.todosBien': 'Auf alle angewendet.',
  'gestion.lote.fallos': 'Nicht angewendet bei',
  'gestion.lote.cerrar': 'Schließen',
  'gestion.lote.codigo.not_found': 'nicht in dieser Organisation',
  'gestion.lote.codigo.self': 'das sind Sie',
  'gestion.lote.codigo.forbidden': 'ein Eigentümerkonto ändern erfordert Eigentumsrechte',
  'gestion.lote.codigo.deleted': 'das Konto ist geschlossen',
  'gestion.lote.codigo.last_owner': 'letzter Eigentümer der Organisation',
  'gestion.lote.codigo.last_admin': 'letzter Administrator der Organisation',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms hat es nicht bestätigt; nichts geändert, erneut versuchen, wenn Rooms wieder da ist',
  'gestion.lote.codigo.platform_blocked':
    'Sytue hat dieses Konto gesperrt; nur Sytue kann es entsperren',
  'gestion.lote.codigo.error': 'unerwarteter Fehler; erneut versuchen',
  'gestion.lote.seleccionarVisibles': 'Alle sichtbaren auswählen ({count})',
  'gestion.lote.recortado':
    'Eine Massenaktion umfasst höchstens {max} Personen: Die ersten {max} sichtbaren sind ausgewählt.',
};
