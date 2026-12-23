/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo ALEMÁN de Sytue Admin. Terminología de Microsoft Entra en alemán:
 * «Benutzerkonto», «Berechtigung», «Bedingter Zugriff», «Mandant»,
 * «Vertraulichkeitsbezeichnungen». El alemán es ~30 % más largo que el inglés:
 * las etiquetas de navegación y de botón se han mantenido cortas a propósito.
 * docs/CONVENTIONS.md §13.1.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const de: AppCatalog<typeof en> = {
  // --- Cromo: navegación y armazón ---------------------------------------
  'nav.dashboard': 'Dashboard',
  'nav.tenants': 'Organisationen',
  'nav.users': 'Personen',
  'nav.groups': 'Gruppen',
  'nav.roles': 'Rollen',
  'nav.pim': 'Privilegierter Zugriff',
  'nav.sso': 'Einmaliges Anmelden (SSO)',
  'nav.access': 'Bedingter Zugriff',
  'nav.devices': 'Geräte',
  'nav.apps': 'Integrationen',
  // Editor de documentos de la organizacion: era una variable de entorno de Drive.
  'nav.documentEditor': 'Dokumenteditor',
  'nav.externalSignatures': 'Signaturen von außen',
  'page.documentEditor': 'Dokumenteditor',
  'page.externalSignatures': 'Signaturen von außen',
  'externalSignatures.title': 'Signaturanfragen aus anderen Organisationen',
  'externalSignatures.description':
    'Legen Sie fest, was passiert, wenn jemand aus einer anderen Organisation eine Person hier bittet, ein PDF in CertiPDF zu signieren.',
  'externalSignatures.policy': 'Wer anfragen darf',
  'externalSignatures.mode.abierta': 'Alle',
  'externalSignatures.mode.abierta.help':
    'Anfragen aus jeder Organisation kommen an. Das ist die Standardeinstellung.',
  'externalSignatures.mode.cerrada': 'Niemand von außen',
  'externalSignatures.mode.cerrada.help':
    'Anfragen aus anderen Organisationen kommen hier nicht an und lassen sich von hier aus nicht öffnen. Wer zusätzlich ein persönliches Konto hat, kann sie dort erhalten.',
  'externalSignatures.mode.confianza': 'Nur vertrauenswürdige Organisationen',
  'externalSignatures.mode.confianza.help':
    'Nur Anfragen der Organisationen auf Ihrer Liste kommen an.',
  'externalSignatures.trusted': 'Vertrauenswürdige Organisationen',
  'externalSignatures.trustedHelp':
    'Eine pro Zeile: der Name in ihrer Adresse, etwa „acme“ in …/docs/acme/.',
  'externalSignatures.silent': 'Die andere Seite erfährt es nicht',
  'externalSignatures.silentHelp':
    'Für die anfragende Person sieht eine Anfrage, die nicht ankommt, trotzdem gesendet aus. So erfährt niemand, zu welchen Organisationen jemand gehört.',
  'externalSignatures.save': 'Speichern',
  'externalSignatures.saved': 'Gespeichert',
  'externalSignatures.saveFailed': 'Speichern nicht möglich. Versuchen Sie es erneut.',
  'externalSignatures.badOrg': '„{org}“ ist kein Organisationsname.',
  'externalSignatures.loadFailed': 'Laden nicht möglich',
  'externalSignatures.loadFailedHelp':
    'Sytue Docs antwortet nicht. Versuchen Sie es gleich noch einmal.',
  'roomsExternal.title': 'Unterhaltungen mit anderen Organisationen',
  'roomsExternal.description':
    'Legen Sie fest, mit wem aus anderen Organisationen man in Rooms sprechen kann: Direktnachrichten, Gruppen, Kanäle und ihre Anrufe sowie Termin-Besprechungen.',
  'roomsExternal.mode.abierta.help': 'Mit jeder Organisation. Das ist die Voreinstellung.',
  'roomsExternal.mode.cerrada.help':
    'Niemand von hier beginnt Unterhaltungen mit Externen, niemand von außen tritt denen von hier bei, und die anderer Organisationen lassen sich von hier aus nicht öffnen.',
  'roomsExternal.mode.confianza.help':
    'Nur mit den Organisationen auf der Liste, und nur, wenn auch sie diese zulassen.',
  'roomsExternal.trustedHelp':
    'Eine pro Zeile: der Name in ihrer Adresse, etwa „acme“ in …/rooms/acme/.',
  'roomsExternal.loadFailedHelp':
    'Sytue Rooms antwortet nicht. Versuchen Sie es gleich noch einmal.',
  'editor.title': 'Dokumenteditor',
  'editor.description':
    'Wählen Sie, mit welchem Editor die Office-Dokumente Ihrer Organisation geöffnet werden.',
  'editor.current': 'Aktueller Editor',
  'editor.none': 'Kein externer Editor verbunden',
  'editor.noneHelp':
    'Sytue-Dokumente werden bereits in Sytue bearbeitet. Verbinden Sie nur dann einen, wenn Ihre Organisation schon einen Editor betreibt — Collabora, ONLYOFFICE — und ihn für Word-, Excel- und PowerPoint-Dateien weiter nutzen will.',
  'editor.connect': 'Editor verbinden',
  'editor.change': 'Ändern',
  'editor.disconnect': 'Trennen',
  'editor.disconnectConfirm':
    'Editor trennen? Diese Dateien werden dann nicht mehr darin geöffnet.',
  'editor.disconnected': 'Editor getrennt',
  'editor.disconnectFailed': 'Trennen fehlgeschlagen.',
  'editor.unnamed': 'Externer Editor',
  'editor.responding': 'Antwortet',
  'editor.notResponding': 'Antwortet nicht',
  'editor.paused': 'Pausiert',
  'editor.notRespondingTitle': 'Der Editor antwortet gerade nicht',
  'editor.notRespondingUnknown': 'Kein weiterer Hinweis.',
  'editor.opens': 'Öffnet: {list}',
  'editor.opensNothing': 'Er hat keinen Dateityp angegeben.',
  'editor.wizard.description': 'Drei Schritte. Bis zum letzten ändert sich nichts.',
  'editor.step1': 'Welcher',
  'editor.step1.heading': 'Welchen Editor betreiben Sie?',
  'editor.step1.description': 'Wählen Sie Ihren — den Rest der Adresse setzen wir zusammen.',
  'editor.kind.collabora': 'Collabora Online',
  'editor.kind.collabora.desc': 'Der verbreitetste im Eigenbetrieb. Basiert auf LibreOffice.',
  'editor.kind.onlyoffice': 'ONLYOFFICE',
  'editor.kind.onlyoffice.desc': 'Optisch am nächsten an Microsoft Office.',
  'editor.kind.manual': 'Ein anderer',
  'editor.kind.manual.desc':
    'Jeder Editor, der WOPI spricht. Die Adresse geben Sie vollständig an.',
  'editor.step2': 'Wo',
  'editor.step2.heading': 'Wo liegt er?',
  'editor.step2.description': 'Die Adresse, über die Sie ihn erreichen — sonst nichts.',
  'editor.hostLabel': 'Adresse Ihres Editors',
  'editor.urlLabel': 'Adresse seines Katalogs (Discovery)',
  'editor.hostHint':
    'Nur die Adresse, etwa https://office.deinefirma.com — den Rest hängen wir an.',
  'editor.urlHint': 'Die vollständige Adresse seines Discovery-Dokuments.',
  'editor.willUse': 'Wir fragen: {url}',
  'editor.check': 'Prüfen',
  'editor.checkFailed': 'Er war nicht erreichbar.',
  'editor.checkFailedTitle': 'Dieser Editor hat nicht geantwortet',
  'editor.step3': 'Bestätigen',
  'editor.step3.heading': 'Er hat geantwortet. Das wird eingestellt.',
  'editor.step3.description': 'Es wurde noch nichts gespeichert.',
  'editor.step3.headingFailed': 'Er hat nicht geantwortet',
  'editor.step3.descriptionFailed':
    'Gehen Sie zurück und prüfen Sie die Adresse. Es wurde nichts gespeichert.',
  'editor.summary.kind': 'Editor',
  'editor.summary.url': 'Adresse',
  'editor.summary.opens': 'Öffnet',
  'editor.save': 'Verbinden',
  'editor.connected': 'Editor verbunden',
  'editor.hostDisabled': 'Diese Installation kann Dateien nicht in einem externen Editor öffnen',
  'editor.hostDisabledHelp':
    'Sytue Drive hat keinen WOPI-Schlüssel und kann deshalb die Tokens nicht ausstellen, mit denen ein Editor eine Datei öffnet. Ihr Editor ist gespeichert, aber niemand sieht „im Editor öffnen“, solange die Administration dieser Installation den Schlüssel nicht hinterlegt.',
  'editor.saveFailed': 'Speichern fehlgeschlagen.',
  'nav.migrations': 'Inhalte importieren',
  // Administración de los canales de Rooms de la organización.
  'nav.rooms': 'Rooms-Kanäle',
  'rooms.channels.title': 'Kanäle',
  'rooms.channels.subtitle':
    'Alle Kanäle der Organisation, auch die privaten. Direktnachrichten werden nie aufgelistet.',
  'rooms.filter.placeholder': 'Nach Kanal oder Team filtern',
  'rooms.showArchived': 'Archivierte anzeigen',
  'rooms.col.channel': 'Kanal',
  'rooms.col.kind': 'Typ',
  'rooms.col.members': 'Mitglieder',
  'rooms.col.lastActivity': 'Letzte Aktivität',
  'rooms.col.state': 'Status',
  'rooms.kind.public': 'Öffentlich',
  'rooms.kind.private': 'Privat',
  'rooms.state.active': 'Aktiv',
  'rooms.state.archived': 'Archiviert',
  'rooms.action.archive': 'Archivieren',
  'rooms.action.restore': 'Wiederherstellen',
  'rooms.stat.channels': 'Kanäle',
  'rooms.stat.private': 'Privat',
  'rooms.stat.archived': 'Archiviert',
  'rooms.stat.teams': 'Teams',
  'rooms.empty': 'Kein Kanal passt',
  'rooms.emptyBody':
    'Ändern Sie den Filter oder schalten Sie «Archivierte anzeigen» ein, wenn Sie einen weggelegten suchen.',
  'rooms.toast.archived': 'Kanal archiviert',
  'rooms.toast.restored': 'Kanal wiederhergestellt',
  'rooms.toast.failed': 'Die Änderung ließ sich nicht anwenden',
  'rooms.error.forbidden': 'Sie können Rooms nicht verwalten',
  'rooms.error.forbiddenBody':
    'Dieser Bereich ist für Konten mit Eigentums- oder Administrationsrechten in der Organisation.',
  'rooms.error.unavailable': 'Rooms antwortet nicht',
  'rooms.error.unavailableBody':
    'Die Kanäle konnten nicht gelesen werden. Vielleicht startet der Dienst gerade neu; versuchen Sie es gleich noch einmal.',
  'nav.erp': 'ERP-Berechtigungen',
  'erp.people.title': 'Personen',
  'erp.people.subtitle':
    'Alle in der Organisation, ob sie das ERP schon geöffnet haben oder nicht.',
  'erp.filter': 'Nach Name oder E-Mail filtern',
  'erp.admin': 'Verwaltet alles',
  'erp.adminBody':
    'Konten mit Eigentums- oder Administrationsrechten in der Organisation verwalten alle ERP-Module. Um sie einzuschränken, ändern Sie ihre Rolle unter Personen.',
  'erp.pick': 'Wählen Sie eine Person',
  'erp.levels.help':
    'Kein Zugriff: sieht das Modul nicht · Lesen: sieht es, ändert nichts · Nutzung: legt an und bearbeitet · Administration: alles, auch Buchungen stornieren.',
  'erp.modules.title': 'Zugriff pro Modul',
  'erp.modules.subtitle':
    'Was diese Person in jedem Modul sehen und tun kann. Eine Stufe gleich der Voreinstellung wird nicht gespeichert: Ändert sich die Voreinstellung, gilt sie für alle, die nicht von Hand gesetzt wurden.',
  'erp.col.module': 'Modul',
  'erp.col.level': 'Stufe',
  'erp.default': 'Standard',
  'erp.level.ninguno': 'Kein Zugriff',
  'erp.level.lectura': 'Lesen',
  'erp.level.usuario': 'Nutzung',
  'erp.level.administrador': 'Administration',
  'erp.obligationsNote':
    'Alle mit Zugriff auf Pflichten erhalten 10 Tage vor jedem Termin eine E-Mail.',
  'erp.toast.saved': 'Berechtigungen gespeichert',
  'erp.toast.failed': 'Die Berechtigungen konnten nicht gespeichert werden',
  'erp.error.forbidden': 'Sie können die ERP-Berechtigungen nicht verwalten',
  'erp.error.forbiddenBody':
    'Diese Seite ist für Konten mit Eigentums- oder Administrationsrechten in der Organisation.',
  'erp.error.unavailable': 'Sytue ERP antwortet nicht',
  'erp.error.unavailableBody':
    'Die Berechtigungen konnten nicht gelesen werden. Vielleicht startet der Dienst gerade neu; versuchen Sie es gleich noch einmal.',
  'nav.governance': 'Governance',
  'nav.compliance': 'Compliance',
  'nav.privacy': 'Datenschutzanfragen',
  'nav.sensitivityLabels': 'Vertraulichkeitsbezeichnungen',
  'nav.audit': 'Überwachung',
  'nav.account': 'Mein Konto',
  // --- Paleta de órdenes (⌘K) ---
  'palette.group.sections': 'Bereiche',
  'palette.group.actions': 'Aktionen',
  'palette.group.people': 'Personen',
  'palette.action.invitar': 'Person einladen',
  'palette.action.invitar.keywords': 'neuer Benutzer Mitglied hinzufügen Konto',
  'palette.action.crear-grupo': 'Gruppe erstellen',
  'palette.action.crear-grupo.keywords': 'neues Team Verteilerliste',
  'palette.action.conectar-app': 'App verbinden',
  'palette.action.conectar-app.keywords': 'Integration Anwendung oauth saml',
  'palette.action.conectar-sso': 'SSO verbinden',
  'palette.action.conectar-sso.keywords': 'einmaliges Anmelden Identitätsanbieter idp saml oidc',
  'palette.trigger': 'Suchen',
  'shell.brand': 'Sytue Admin',
  'org.active': 'Aktive Organisation',
  'org.switch': 'Organisation wechseln',
  'org.none': 'Keine Organisation',
  'org.switchFailed': 'Wechsel fehlgeschlagen. Bitte erneut versuchen.',
  'org.roomsUnconfirmed':
    'Rooms hat nicht bestätigt, dass die Mitglieder dieser Organisation keinen Zugriff mehr auf Rooms haben, deshalb wurde nichts geändert. Versuchen Sie es erneut, sobald Rooms antwortet.',
  'scim.title': 'Automatische Bereitstellung (SCIM)',
  'scim.on': 'Aktiv',
  'scim.off': 'Nicht konfiguriert',
  'scim.unknown': 'Unbekannt',
  'scim.onHint':
    'Ihr Identitätsanbieter erstellt, aktualisiert und DEAKTIVIERT Konten in Sytue automatisch.',
  'scim.offHint':
    'Konten werden manuell verwaltet: Wer geht, bleibt aktiv, bis jemand ihn hier entfernt.',
  'scim.unknownHint':
    'Sytue ID hat nicht geantwortet, der Bereitstellungsstatus ist unbekannt. Bitte gleich neu laden.',
  'scim.provisioned': 'Bereitgestellte Personen',
  'scim.lastEvent': 'Letzte Änderung des Anbieters',
  'scim.lastEventNever': 'Nie',
  'scim.endpoint': 'SCIM-Endpunkt',
  'platform.org.protected': 'Plattform-Organisation — geschützt',
  'scim.copy': 'Kopieren',
  'scim.copied': 'Kopiert',
  'scim.step1': 'Fügen Sie diese Adresse in Ihrem Identitätsanbieter ein',
  'scim.step2': 'Token erzeugen und kopieren',
  'scim.step3': 'Bereitstellung beim Anbieter aktivieren',
  'scim.step3Hint':
    'In Microsoft Entra ID: Unternehmensanwendungen → Ihre Anwendung → Bereitstellung → Automatisch, Mandanten-URL und Geheimtoken einfügen, dann Verbindung testen. In Okta: Applications → Ihre Anwendung → Provisioning → Configure API Integration. Auf Sytue-Seite ist nichts weiter nötig.',
  'scim.token': 'Geheimtoken',
  'scim.tokenOnce':
    'Jetzt kopieren: Es wird nur einmal angezeigt und kann nicht wiederhergestellt werden. Bei Verlust ein neues erzeugen und dieses widerrufen.',
  'scim.tokenLabel': 'Name (optional)',
  'scim.tokenLabelHint': 'Zur späteren Unterscheidung, z. B. «Entra ID».',
  'scim.generate': 'Token erzeugen',
  'scim.tokenFailed': 'Das Token konnte nicht erzeugt werden',
  'scim.tokensLive': 'Aktive Token',
  'scim.tokenNoLabel': 'Token ohne Namen',
  'scim.tokenUsed': 'zuletzt verwendet {when}',
  'scim.tokenNeverUsed': 'noch nie verwendet',
  'scim.revoke': 'Widerrufen',
  'scim.tokenRevoked': 'Token widerrufen',
  'scim.tokenRevokeFailed': 'Das Token konnte nicht widerrufen werden',
  'platform.admins.add': 'Globale Berechtigung erteilen',
  'platform.admins.email': 'E-Mail der Person',
  'platform.admins.reason': 'Begründung',
  'platform.admins.reasonHint': 'Warum diese Person die gesamte Plattform verwalten muss.',
  'platform.admins.grant': 'Erteilen',
  'platform.admins.granted': 'Globale Berechtigung erteilt',
  'platform.approval.pending': 'Wartet auf die Freigabe durch eine zweite Person',
  'platform.action.cancel': 'Abbrechen',
  'conn.error.catalog':
    'Der Konnektor-Katalog konnte nicht geladen werden, daher lässt sich kein Anbieter hinzufügen.',
  'shell.sectionAdmin': 'Verwaltung',
  'shell.sectionAccount': 'Konto',
  'shell.metaDescription': 'Sytue Admin — Verwaltung von Organisationen, Personen und Gruppen.',

  // --- Títulos de página --------------------------------------------------
  'page.dashboard': 'Dashboard',
  'page.tenants': 'Organisationen',
  'page.users': 'Personen',
  'page.groups': 'Gruppen',
  'page.roles': 'Rollen',
  'page.pim': 'Privilegierter Zugriff',
  'page.sso': 'Einmaliges Anmelden',
  'page.access': 'Bedingter Zugriff',
  'page.devices': 'Geräte',
  'page.apps': 'Integrationen',
  'page.migrations': 'Inhalte importieren',
  'page.governance': 'Governance',
  'page.compliance': 'Compliance',
  'page.sensitivityLabels': 'Vertraulichkeitsbezeichnungen',
  'page.audit': 'Überwachung',
  'page.account': 'Mein Konto',
  'page.tenantNotFound': 'Organisation nicht gefunden.',

  // --- Acciones y textos compartidos --------------------------------------
  'common.save': 'Speichern',
  'common.cancel': 'Abbrechen',
  'common.create': 'Erstellen',
  'common.delete': 'Löschen',
  'common.edit': 'Bearbeiten',
  'common.close': 'Schließen',
  'common.retry': 'Wiederholen',
  'common.next': 'Weiter',
  'common.search': 'Suchen',
  'common.loading': 'Wird geladen…',
  'common.loadMore': 'Mehr laden',
  'common.copy': 'Kopieren',
  'common.copied': 'Kopiert',
  'common.enabled': 'Aktiviert',
  'common.disabled': 'Deaktiviert',
  'common.yes': 'Ja',
  'common.no': 'Nein',
  'common.all': 'Alle',
  'common.optional': 'optional',
  'common.saveFailed': 'Speichern fehlgeschlagen',
  'common.tryAgain': 'Versuchen Sie es in einigen Sekunden erneut.',
  // --- Etiquetas de dominio (roles, aprovisionamiento) --------------------
  'role.owner': 'Besitzer',
  'role.admin': 'Administrator',
  'role.member': 'Mitglied',
  'role.billing': 'Abrechnung',
  'provision.synced': 'synchronisiert',
  'provision.pending': 'ausstehend',
  'provision.error': 'Fehler',

  // --- Panel --------------------------------------------------------------
  'dashboard.subtitle': 'Status des Realms {realm} und Bereitstellung der Suite.',
  'dashboard.metric.tenants': 'Organisationen',
  'dashboard.metric.tenantsHint': 'aktive Mandanten',
  'dashboard.metric.users': 'Personen gesamt',
  'dashboard.metric.usersHint': 'in Sytue ID',
  'dashboard.metric.mfa': 'MFA aktiviert',
  'dashboard.metric.mfaHint': 'für Administration/Eigentum verpflichtend',
  // Qué hay que mirar hoy (portada accionable).
  'dashboard.todo.title': 'Heute einen Blick wert',
  'dashboard.todo.review': 'Prüfen',
  'dashboard.todo.reinvite': 'Erneut einladen',
  'dashboard.todo.withoutMfa': {
    one: '{count} Person hat keinen zweiten Faktor',
    other: '{count} Personen haben keinen zweiten Faktor',
  },
  'dashboard.todo.invitationsExpired': {
    one: '{count} Einladung ist abgelaufen, ohne angenommen zu werden',
    other: '{count} Einladungen sind abgelaufen, ohne angenommen zu werden',
  },
  'dashboard.todo.unverified': {
    one: '{count} E-Mail-Adresse ist weiterhin unbestätigt',
    other: '{count} E-Mail-Adressen sind weiterhin unbestätigt',
  },
  'dashboard.todo.suspended': {
    one: '{count} gesperrtes Konto ist weiterhin offen',
    other: '{count} gesperrte Konten sind weiterhin offen',
  },
  // Guía de primeros pasos de la organización.
  'dashboard.setup.title': 'Richten Sie Ihre Organisation ein',
  'dashboard.setup.progress': '{done} von {total} erledigt',
  'dashboard.setup.open': 'Öffnen',
  'dashboard.setup.step.domain': 'Eigene Domain verbinden',
  'dashboard.setup.hint.domain':
    'Weisen Sie mit einem DNS-TXT-Eintrag nach, dass sie Ihnen gehört.',
  'dashboard.setup.step.mail': 'E-Mails von Ihrer Domain senden',
  'dashboard.setup.hint.mail':
    'Machen Sie Ihre verifizierte Domain zur Hauptdomain für neue Adressen.',
  'dashboard.setup.step.invite': 'Team einladen',
  'dashboard.setup.hint.invite':
    'Fügen Sie die Personen hinzu, die in der Organisation arbeiten werden.',
  'dashboard.setup.step.mfa': 'Bestätigung in zwei Schritten aktivieren',
  'dashboard.setup.hint.mfa': 'Alle sollten einen zweiten Faktor haben.',
  'dashboard.setup.step.sso': 'Single Sign-on',
  'dashboard.setup.hint.sso': 'Optional: Anmeldung über den Identitätsanbieter Ihres Unternehmens.',
  'dashboard.setup.step.apps': 'Apps verbinden',
  'dashboard.setup.hint.apps':
    'Optional: Registrieren Sie die Anwendungen, die sich mit Sytue ID anmelden.',
  'dashboard.setup.status.done': 'Erledigt',
  'dashboard.setup.status.pending': 'Offen',
  'dashboard.setup.status.optional': 'Optional',
  'dashboard.setup.status.unknown': 'Keine Daten',

  // Destino SIEM de la auditoría (mig 0035, sin pantalla hasta ahora).
  'sink.title': 'Dieses Protokoll an Ihr SIEM senden',
  'sink.intro':
    'Die Ereignisse gehen als Stapel, in der Reihenfolge und signiert, ab der letzten Zustellung raus. Fällt Ihr SIEM aus, geht nichts verloren: der Stapel wird erneut versucht.',
  'sink.url': 'Ziel (HTTPS)',
  'sink.authHeader': 'Autorisierungs-Header',
  'sink.signingSecret': 'Signaturgeheimnis',
  'sink.signingHint':
    'Wird im Header X-Sytue-Signature verwendet (HMAC-SHA256), damit Sie prüfen können, dass der Stapel von Sytue stammt.',
  'sink.keepSecret': 'Gespeichert — leer lassen, um es zu behalten',
  'sink.enabled': 'Versand aktiviert',
  'sink.remove': 'Ziel entfernen',
  'sink.state.on': 'Sendet',
  'sink.state.off': 'Pausiert',
  'sink.state.failing': 'Fehlerhaft',
  'sink.lastSent': 'Letzte Zustellung: {when}',
  'sink.toast.saved': 'Ziel gespeichert.',
  'sink.toast.removed': 'Ziel entfernt.',
  'sink.toast.failed': 'Konnte nicht gespeichert werden.',

  'dashboard.tenants.title': 'Organisationen',
  'dashboard.tenants.viewAll': 'Alle anzeigen',
  'dashboard.tenants.emptyTitle': 'Keine Organisationen',
  'dashboard.tenants.emptyDescription':
    'Erstellen Sie die erste Organisation, um die Suite bereitzustellen.',
  'dashboard.tenants.newTenant': 'Neue Organisation',
  'dashboard.tenants.userCount': { one: '{count} Person', other: '{count} Personen' },
  'dashboard.activity.title': 'Letzte Aktivität',
  'dashboard.activity.viewAudit': 'Überwachung anzeigen',
  'dashboard.activity.emptyTitle': 'Noch keine Aktivität',
  'dashboard.activity.emptyDescription':
    'Identitäts- und Bereitstellungsereignisse erscheinen hier.',
  'dashboard.activity.ok': ' — erfolgreich',
  'dashboard.activity.failed': ' — fehlgeschlagen',

  // --- Verificación de correo --------------------------------------------
  'verifyEmail.region': 'E-Mail-Bestätigung',
  'verifyEmail.sent':
    'Wir haben einen Bestätigungslink an {email} gesendet. Prüfen Sie Ihren Posteingang.',
  'verifyEmail.pending':
    'Ihre E-Mail-Adresse {email} ist nicht bestätigt. Bestätigen Sie sie, um Ihr Konto abzusichern.',
  'verifyEmail.sentAnnouncement': 'Bestätigungslink gesendet.',
  'verifyEmail.errorAnnouncement': 'Der Bestätigungslink konnte nicht gesendet werden.',
  'verifyEmail.resend': 'Bestätigung erneut senden',
  'verifyEmail.errorHint': 'Senden fehlgeschlagen. Versuchen Sie es in einigen Sekunden erneut.',

  // --- Mi perfil ----------------------------------------------------------
  'profile.title': 'Profil',
  'profile.displayName': 'Anzeigename',
  'profile.nameEmpty': 'Der Name darf nicht leer sein.',
  'profile.email': 'E-Mail-Adresse',
  'profile.emailHint': 'Die E-Mail-Adresse wird über einen separaten Bestätigungsvorgang geändert.',
  'profile.saved': 'Profil aktualisiert',
  'profile.invalidName': 'Der Name ist ungültig.',

  // --- Política de contraseñas -------------------------------------------
  'passwordPolicy.title': 'Kennwortrichtlinie',
  'passwordPolicy.description':
    'Mindestanforderungen, die Sytue ID beim Festlegen oder Ändern jedes Kennworts der Organisation erzwingt.',
  'passwordPolicy.offline':
    'Keine Verbindung zu Sytue ID: Es werden Standardwerte angezeigt und Änderungen können nicht gespeichert werden.',
  'passwordPolicy.minLength': 'Mindestlänge',
  'passwordPolicy.range': {
    one: 'Muss zwischen {min} und {count} Zeichen liegen.',
    other: 'Muss zwischen {min} und {count} Zeichen liegen.',
  },
  'passwordPolicy.complexity': 'Komplexität erzwingen',
  'passwordPolicy.complexityHint': 'Erfordert mindestens einen Buchstaben und eine Ziffer.',
  'passwordPolicy.save': 'Richtlinie speichern',
  'passwordPolicy.saved': 'Richtlinie gespeichert',
  'passwordPolicy.savedHint': 'Sie gilt ab dem nächsten Festlegen oder Ändern eines Kennworts.',
  'passwordPolicy.saveFailed': 'Richtlinie konnte nicht gespeichert werden',
  'passwordPolicy.forbidden':
    'Sie haben keine Berechtigung, die Richtlinie der Organisation zu ändern.',

  // --- E-Mail-Domain der Organisation --------------------------------------
  'orgColor.title': 'Farbe der Organisation',
  'orgColor.description':
    'Die Farbe der Suite: Leisten, Schaltflächen und Links in allen Apps. Jede Person kann im Kontomenü ihre eigene wählen; diese sieht, wer nicht gewählt hat.',
  'orgColor.error': 'Die Farbe konnte nicht gespeichert werden. Bitte versuchen Sie es erneut.',
  'orgForma.title': 'Form der Organisation',
  'orgForma.description':
    'Die Form der Suite: „Rahmen“, bei dem Leiste und Menü einen farbigen Rahmen um den Inhalt bilden, oder „Schiene“, bei der nur das Seitenmenü die Farbe trägt. Jede Person kann im Kontomenü ihre eigene wählen; diese sehen alle, die keine gewählt haben.',
  'orgForma.error': 'Die Form konnte nicht gespeichert werden. Bitte versuchen Sie es erneut.',
  'logo.title': 'Logo der Organisation',
  'logo.description':
    'Ersetzt die Marke von Sytue in der oberen Leiste aller Anwendungen. Ohne eigenes Logo erscheint unseres in einer Farbe Ihrer Organisation.',
  'logo.previewDark': 'Dunkles Design',
  'logo.previewLight': 'Helles Design',
  'logo.previewApp': 'Sytue Drive',
  'logo.choose': 'Bild auswählen…',
  'logo.save': 'Logo speichern',
  'logo.reset': 'Zurück zur Marke von Sytue',
  'logo.formats':
    'PNG, JPEG oder GIF, bis 1 MB. Liegt Ihr Logo als SVG vor, exportieren Sie es als PNG mit transparentem Hintergrund.',
  'logo.trimmed': 'Leerer Rand entfernt',
  'logo.trimmedHint':
    'Das Bild hatte leeren Raum ringsum und wurde zugeschnitten, damit das Logo so groß wie möglich erscheint. Prüfen Sie oben, ob die Komposition Ihren Erwartungen entspricht.',
  'logo.opaqueBox': 'Das Logo bringt einen eigenen Hintergrund mit',
  'logo.opaqueBoxHint':
    'Das Bild ist nicht transparent und erscheint daher als Block auf der Leiste. Falls das nicht gewünscht ist, exportieren Sie das Logo als PNG mit transparentem Hintergrund.',
  'logo.trimCapped': 'Nur ein Teil des Randes wurde entfernt',
  'logo.trimCappedHint':
    'Das Bild hatte viel leeren Raum ringsum. Es wurde bis zu der Grenze zugeschnitten, die sich das System erlaubt, um nicht in das Logo hineinzuschneiden. Soll es größer erscheinen, schneiden Sie den Rand selbst zu und laden Sie es erneut hoch.',
  'logo.error.svg':
    'Diese SVG-Datei konnte nicht gelesen werden. Öffnen Sie sie in Ihrem Designprogramm und exportieren Sie sie als PNG mit transparentem Hintergrund.',
  'logo.error.title': 'Dieses Bild konnte nicht verwendet werden',
  'logo.error.generic': 'Das Bild konnte nicht verarbeitet werden. Bitte erneut versuchen.',
  'logo.error.delete': 'Das Logo konnte nicht entfernt werden. Bitte erneut versuchen.',
  'orgDomain.title': 'E-Mail-Domain',
  'orgDomain.description':
    'Wo die E-Mails Ihrer Organisation leben. Alle haben immer eine Adresse auf der Sytue-Subdomain; die eigene Domain zu verbinden ist optional.',
  'orgDomain.offline':
    'Keine Verbindung zu Sytue ID: Die Domain kann gerade weder gelesen noch geändert werden.',
  'orgDomain.base': 'Sytue-Subdomain',
  'orgDomain.baseHint':
    'Immer vorhanden und nicht entfernbar. Alle in der Organisation haben hier eine Adresse, und darauf stützt sich die übrige Suite beim internen Mailversand.',
  'orgDomain.own': 'Ihre eigene Domain',
  'orgDomain.connect': 'Verbinden',
  'orgDomain.connectHint':
    'Schreiben Sie sie als acme.com, ohne «https://» und ohne «@». Wir geben Ihnen den genauen DNS-Eintrag als Eigentumsnachweis.',
  'orgDomain.badgeOwn': 'Eigene Domain',
  'orgDomain.recordHint':
    'Fügen Sie diesen TXT-Eintrag dort hinzu, wo Ihre Domain registriert ist. Suchen Sie den Bereich «DNS» oder «Einträge» — das Vorgehen ist überall gleich.',
  'orgDomain.recordType': 'Typ',
  'orgDomain.recordName': 'Name',
  'orgDomain.recordValue': 'Wert',
  'orgDomain.check': 'Speichern und prüfen',
  'orgDomain.recheck': 'Erneut prüfen',
  'orgDomain.verified': 'Domain bestätigt',
  'orgDomain.verifiedHint': 'Wir haben den Eintrag gefunden: {host} gehört Ihnen.',
  'orgDomain.movedHint':
    'Neue Adressen nutzen jetzt Ihre Domain, und wer bereits in der Organisation ist, behält die bisherige Adresse als Alias.',
  'orgDomain.pending': 'Noch nicht sichtbar',
  'orgDomain.pendingHint':
    'Wenn Sie ihn gerade erst angelegt haben, ist das normal: DNS-Änderungen brauchen einige Minuten bis Stunden. Prüfen Sie erneut, wann Sie möchten.',
  'orgDomain.mismatch': 'Es ist ein anderer Eintrag veröffentlicht',
  'orgDomain.mismatchHint':
    'Unter {name} fanden wir «{found}». Prüfen Sie, ob Sie den ganzen Wert kopiert haben und kein alter übrig ist.',
  'orgDomain.unreachable': 'Wir konnten das DNS nicht abfragen',
  'orgDomain.unreachableHint':
    'Es liegt nicht an Ihrem Eintrag: Der Nameserver hat nicht geantwortet. Versuchen Sie es gleich noch einmal.',
  'orgDomain.disconnect': 'Trennen',
  'orgDomain.disconnected': 'Domain getrennt',
  'orgDomain.disconnectedHint':
    'Neue Adressen laufen wieder über die Sytue-Subdomain. Bestehende Postfächer funktionieren weiter.',
  'orgDomain.primary': 'Primär',
  'orgDomain.badgePending': 'Ausstehend',
  'orgDomain.addAnother': 'Weitere Domain hinzufügen',
  'orgDomain.addedHint':
    'Sie empfängt bereits E-Mails und kann als Absender dienen. Neue Adressen entstehen weiterhin auf Ihrer primären Domain.',
  'orgDomain.makePrimary': 'Als primär festlegen',
  'orgDomain.makePrimaryConfirm':
    'Neue Adressen entstehen künftig auf {host}, und die gesamte Organisation zieht dorthin um. Die bisherige Adresse bleibt jeweils als Alias erhalten, es geht also nichts verloren. Fortfahren?',
  'orgDomain.primaryChanged': 'Primäre Domain geändert',
  'orgDomain.disconnectConfirm':
    'Sytue stellt die Zustellung für {host} ein. Bereits vorhandene Adressen funktionieren weiter. Fortfahren?',
  'orgDomain.saveFailed': 'Die Domain konnte nicht gespeichert werden',

  // --- Usuarios -----------------------------------------------------------
  'users.subtitle':
    'Sytue-ID-Verzeichnis. Jedes Benutzerkonto gewährt Zugriff auf die ganze Suite.',
  'users.offline':
    'Keine Verbindung zu Sytue ID: Es werden Beispieldaten angezeigt. Änderungen werden nicht gespeichert.',
  'users.searchPlaceholder': 'Person oder E-Mail suchen',
  'users.attrs.title': 'Verzeichnisattribute',
  'users.attrs.hint':
    'Dynamische Gruppen entscheiden anhand dieser drei Angaben über die Mitgliedschaft. Beim Speichern werden die Gruppen dieser Person sofort neu bewertet.',
  'users.attrs.saved': 'Attribute gespeichert',
  'users.attrs.savedHint': 'Die dynamischen Gruppen von {email} wurden neu bewertet.',
  'users.searchLabel': 'Person suchen',
  'users.filterTenant': 'Nach Organisation filtern',
  'users.allTenants': 'Alle Organisationen',
  'users.filterState': 'Nach Status filtern',
  'users.state.all': 'Alle Personen',
  'users.state.withoutMfa': 'Ohne zweiten Faktor',
  'users.state.suspended': 'Gesperrt',
  'users.state.unverifiedEmail': 'E-Mail unbestätigt',
  'users.invite': 'Person einladen',
  'users.listLabel': 'Sytue-ID-Konten',
  'users.openRecord': 'Datensatz von {name} öffnen',
  'users.mfaOn': 'aktiv',
  'users.mfaOff': 'ohne MFA',
  'users.statusActive': 'aktiv',
  'users.statusDisabled': 'deaktiviert',
  'users.modalFallbackTitle': 'Person',
  'users.col.user': 'Person',
  'users.col.roles': 'Rollen',
  'users.col.tenant': 'Organisation',
  'users.col.provisioning': 'Bereitstellung',
  'users.col.status': 'Status',
  'users.empty.title': 'Niemand gefunden',
  'users.empty.description': 'Prüfen Sie den Suchtext oder den Organisationsfilter.',
  'users.empty.clearFilters': 'Filter zurücksetzen',

  // Acciones sobre varias personas a la vez.
  'users.bulk.select': '{name} auswählen',
  'users.bulk.selected': { one: '{count} ausgewählt', other: '{count} ausgewählt' },
  'users.bulk.suspend': 'Sperren',
  'users.bulk.reactivate': 'Reaktivieren',
  'users.bulk.revokeSessions': 'Sitzungen schließen',
  'users.bulk.setRole': 'Rolle ändern…',
  'users.bulk.clear': 'Auswahl aufheben',
  'users.bulk.done': {
    one: 'Auf {count} Person angewendet',
    other: 'Auf {count} Personen angewendet',
  },
  'users.bulk.partial': {
    one: '{count} blieb außen vor (Sie dürfen es nicht, oder sie ist nicht mehr hier).',
    other: '{count} blieben außen vor (Sie dürfen es nicht, oder sie sind nicht mehr hier).',
  },
  'users.bulk.failed': 'Die Sammelaktion konnte nicht ausgeführt werden',

  // Impacto real antes de confirmar (sesiones, grupos, último propietario).
  'users.suspend.question': 'Zugang von {email} sperren?',
  'users.suspend.action': 'Zugang sperren',
  'users.impact.sessions': {
    one: '{count} offene Sitzung wird geschlossen',
    other: '{count} offene Sitzungen werden geschlossen',
  },
  'users.impact.groups': { one: 'Ist in {count} Gruppe', other: 'Ist in {count} Gruppen' },
  'users.impact.lastOwner':
    'Nur dieses Konto hat Eigentumsrechte: ohne es kann niemand diese Organisation verwalten.',
  'users.empty.noMatch': 'Niemand in dieser Organisation passt zu Ihrer Eingabe.',
  'users.empty.filter.withoutMfa': 'Alle aktiven Personen haben einen zweiten Faktor.',
  'users.empty.filter.suspended': 'Es gibt keine gesperrten Konten.',
  'users.empty.filter.unverifiedEmail':
    'Alle aktiven Personen haben ihre E-Mail-Adresse bestätigt.',
  'users.toast.searchFailed': 'Die Suche konnte nicht ausgeführt werden',
  'users.detail.lastLogin': 'Letzte Anmeldung',
  'users.detail.created': 'Erstellt',
  'users.detail.emailVerified': 'E-Mail bestätigt',
  'users.detail.provisioning': 'Bereitstellung (SCIM)',
  'users.roleInOrg': 'Rolle in der Organisation',
  'users.accessEnabled': 'Zugriff aktiviert',
  'users.action.forceLogout': 'Sitzungen beenden',
  'users.action.resetPassword': 'Kennwort zurücksetzen',
  'users.action.sendResetLink': 'Link zum Zurücksetzen senden',
  'users.action.resetMfa': 'MFA zurücksetzen',
  'users.resetMfa.warning':
    'Das TOTP-Geheimnis und die Sicherheitsschlüssel von {email} werden gelöscht. Das Konto bleibt ohne zweiten Faktor, bis die MFA erneut eingerichtet wird. Diese Aktion ist destruktiv.',
  'users.resetPw.intro':
    'Legen Sie ein temporäres Kennwort fest und beenden Sie alle Sitzungen von {email}. Teilen Sie es über einen sicheren Kanal.',
  'users.resetPw.new': 'Neues Kennwort',
  'users.resetPw.repeat': 'Kennwort wiederholen',
  'users.resetPw.tooShort': {
    one: 'Das Kennwort muss mindestens {count} Zeichen lang sein.',
    other: 'Das Kennwort muss mindestens {count} Zeichen lang sein.',
  },
  'users.resetPw.mismatch': 'Die Kennwörter stimmen nicht überein.',
  'users.remove.confirmQuestion':
    '{email} aus der Organisation entfernen? Die Sitzungen werden beendet und der Zugriff entzogen; das Konto wird nicht gelöscht.',
  'users.remove.action': 'Aus Organisation entfernen',
  'users.inviteIntro':
    'Wir senden an diese Adresse einen Link, um das Konto zu erstellen und der Organisation beizutreten.',
  'users.inviteEmail': 'E-Mail-Adresse',
  'users.inviteEmailPlaceholder': 'person@unternehmen.com',
  // Alta directa con contraseña: la salida cuando el correo no llega.
  'users.invitePassword': 'Anfangspasswort (optional)',
  'users.invitePasswordPlaceholder': 'Leer lassen, um eine Einladung zu senden',
  'users.invitePasswordHint':
    'Mit Passwort wird das Konto sofort angelegt und es geht keine E-Mail raus — nützlich, wenn die Mail ausfällt. Leer gelassen, wählt die Person es selbst über den Einladungslink, was sicherer ist: das Passwort reist nicht.',
  'users.toast.created': 'Konto angelegt',
  'users.toast.createdHint':
    '{email} kann sich jetzt mit dem gesetzten Passwort anmelden. Es wurde keine E-Mail versendet, Sie müssen es also selbst weitergeben.',

  'users.inviteRoleLabel': 'Rolle',
  'users.inviteMailbox': 'Postfachadresse',
  'users.inviteMailboxPlaceholder': 'vorname.nachname',
  'users.inviteMailboxHint': 'Leer lassen, um automatisch vorname.nachname zu verwenden.',
  'users.inviteWizard.step.who': 'Wer?',
  'users.inviteWizard.step.role': 'Was darf die Person?',
  'users.inviteWizard.step.review': 'Prüfen',
  'users.inviteWizard.step.done': 'Fertig',
  'users.inviteWizard.who.heading': 'Wen möchten Sie einladen?',
  'users.inviteWizard.who.emailHint':
    'Die Adresse, an die der Link geht. Sie kann außerhalb der Organisation liegen.',
  'users.inviteWizard.who.invalid':
    'Prüfen Sie die E-Mail oder die Postfachadresse: Eine davon ist ungültig.',
  'users.inviteWizard.who.invalidWithPassword':
    'Prüfen Sie die E-Mail, die Postfachadresse oder das Startpasswort: Eines davon ist ungültig. Das Passwort muss die Passwortrichtlinie der Organisation erfüllen.',
  'users.inviteWizard.who.accountExists':
    'Für diese E-Mail gibt es bereits ein Konto, daher kann es nicht mit Passwort angelegt werden. Lassen Sie das Passwort leer und laden Sie die Person stattdessen ein.',
  'users.inviteWizard.role.heading': 'Was darf die Person tun?',
  'users.inviteWizard.role.description':
    'Die Rolle bestimmt, worauf sie ab dem ersten Tag Zugriff hat. Sie können sie später in ihrem Profil ändern.',
  'users.inviteWizard.role.ownerBody':
    'Volle Kontrolle, einschließlich Abrechnung und dem Ernennen oder Entfernen anderer Inhaber.',
  'users.inviteWizard.role.adminBody':
    'Verwaltet Personen, Gruppen, Apps und die Sicherheit der Organisation. Kann keine Inhaber ernennen.',
  'users.inviteWizard.role.memberBody':
    'Nutzt die Apps der Suite mit dem eigenen Konto. Sieht die Admin-Konsole nicht.',
  'users.inviteWizard.role.billingBody':
    'Sieht und verwaltet Abonnement und Rechnungen. Verwaltet weder Personen noch Daten.',
  'users.inviteWizard.review.heading': 'Vor dem Einladen prüfen',
  'users.inviteWizard.review.description':
    'Es wird nichts gesendet, bevor Sie die Schaltfläche drücken.',
  'users.inviteWizard.review.mailboxAuto': 'vorname.nachname (automatisch)',
  'users.inviteWizard.review.access': 'Zugang',
  'users.inviteWizard.review.accessPassword': 'Startpasswort, ohne E-Mail',
  'users.inviteWizard.review.accessLink': 'Einladungslink per E-Mail',
  'users.inviteWizard.review.create': 'Konto erstellen',
  'users.inviteWizard.done.heading': 'Erledigt',
  'users.inviteWizard.done.expires':
    '{email} erhält einen Link zum Beitreten. Er läuft am {date} ab; wird er nicht rechtzeitig genutzt, können Sie unter „Ausstehende Einladungen“ erneut einladen.',
  'users.inviteWizard.done.another': 'Weitere Person einladen',
  'users.inviteWizard.mode.label': 'Wie viele Personen?',
  'users.inviteWizard.mode.one': 'Eine Person',
  'users.inviteWizard.mode.oneBody':
    'Mit eigener Postfachadresse oder bei Bedarf einem Anfangspasswort.',
  'users.inviteWizard.mode.many': 'Mehrere Personen',
  'users.inviteWizard.mode.manyBody':
    'Bis zu 25 auf einmal mit derselben Rolle. Fügen Sie eine Liste oder eine CSV ein.',
  'users.inviteWizard.many.label': 'E-Mail-Adressen',
  'users.inviteWizard.many.placeholder': 'ana@firma.de, luis@firma.de…',
  'users.inviteWizard.many.hint':
    'Getrennt durch Kommas, Leerzeichen oder eine pro Zeile; Sie können auch eine CSV einfügen. Jede Person erhält ihren eigenen Link und eine Adresse vorname.nachname.',
  'users.inviteWizard.many.count': {
    one: '{count} Adresse',
    other: '{count} Adressen',
  },
  'users.inviteWizard.many.ignored': {
    one: '{count} Fragment ohne @ ignoriert (eine Kopfzeile oder ein Name)',
    other: '{count} Fragmente ohne @ ignoriert (Kopfzeilen oder Namen)',
  },
  'users.inviteWizard.many.tooMany':
    'Das sind {count} Adressen, pro Durchgang sind höchstens 25 möglich. Laden Sie die übrigen danach ein.',
  'users.inviteWizard.many.invalid':
    'Sytue ID hat die Liste abgelehnt. Prüfen Sie, dass es nicht mehr als 25 Adressen sind.',
  'users.inviteWizard.many.rateLimited':
    'Sie haben mehrere Durchgänge hintereinander gesendet. Warten Sie eine Minute und versuchen Sie es erneut.',
  'users.inviteWizard.many.people': 'Personen',
  'users.inviteWizard.many.submit': {
    one: '{count} Einladung senden',
    other: '{count} Einladungen senden',
  },
  'users.inviteWizard.many.doneTitle': 'Gesendet: {sent} von {total}',
  'users.inviteWizard.many.doneAll':
    'Jede Person erhält einen Link zum Beitreten. Sie sehen sie unter „Ausstehende Einladungen“, bis sie annehmen.',
  'users.inviteWizard.many.doneSome':
    'Unten sehen Sie, was mit jeder Adresse passiert ist und was mit den nicht gesendeten zu tun ist.',
  'users.inviteWizard.many.status.sent': 'gesendet',
  'users.inviteWizard.many.status.already_member': 'bereits Mitglied',
  'users.inviteWizard.many.status.invalid': 'keine E-Mail-Adresse',
  'users.inviteWizard.many.status.not_sent': 'nicht gesendet',
  'users.inviteWizard.many.status.failed': 'fehlgeschlagen',
  'users.inviteWizard.many.body.sent': 'Die Einladung läuft am {date} ab.',
  'users.inviteWizard.many.body.already_member':
    'Gehört bereits zur Organisation: keine Einladung nötig.',
  'users.inviteWizard.many.body.invalid':
    'Korrigieren Sie die Adresse und laden Sie die Person erneut ein.',
  'users.inviteWizard.many.body.not_sent':
    'Die Einladung ist angelegt, aber die E-Mail wurde nicht versendet. Senden Sie sie unter „Ausstehende Einladungen“ erneut.',
  'users.inviteWizard.many.body.failed':
    'Die Einladung konnte nicht erstellt werden. Versuchen Sie es erneut.',
  'users.pending.title': 'Ausstehende Einladungen',
  'users.pending.hint':
    'Verschickt und noch nicht angenommen. Sie laufen von selbst ab; ein Widerruf macht den Link sofort ungültig.',
  'users.pending.expires': 'Läuft am {date} ab',
  'users.pending.revoke': 'Widerrufen',
  'users.pending.revoked': 'Einladung widerrufen',
  'users.pending.revokedHint': 'Der an {email} gesendete Link funktioniert nicht mehr.',
  'users.pending.gone': 'Diese Einladung gab es schon nicht mehr',
  'users.pending.goneHint':
    'Sie wurde entweder angenommen oder war abgelaufen. Die Liste wurde aktualisiert.',
  'users.pending.revokeFailed': 'Widerruf nicht möglich',
  'users.mailbox.title': 'E-Mail-Adressen',
  'users.mailbox.primary': 'Primär',
  'users.mailbox.none': 'Noch kein Postfach zugewiesen.',
  'users.mailbox.addAlias': 'Alias hinzufügen',
  'users.mailbox.addPlaceholder': 'Alias',
  'users.mailbox.makePrimary': 'Als primär festlegen',
  'users.mailbox.remove': 'Alias entfernen',
  'users.mailbox.hint':
    'Aliasse landen im selben Postfach. Beim Wechsel der primären Adresse bleibt die bisherige als Alias erhalten, damit an sie gerichtete Post weiterhin ankommt.',
  'users.mailbox.changed': 'Primäre Adresse geändert',
  'users.mailbox.aliasAdded': 'Alias hinzugefügt',
  'users.mailbox.aliasRemoved': 'Alias entfernt',
  'users.mailbox.failed': 'Adresse konnte nicht aktualisiert werden',
  'users.mailbox.taken': 'Diese Adresse ist bereits vergeben. Wählen Sie eine andere.',
  'users.mailbox.invalid': 'Diese Adresse ist für diese Organisation nicht gültig.',
  'users.inviteSubmit': 'Einladung senden',
  'users.sessionsRevoked': {
    one: '{count} Sitzung wurde beendet.',
    other: '{count} Sitzungen wurden beendet.',
  },
  'users.toast.loadMoreFailed': 'Weitere Einträge konnten nicht geladen werden',
  'users.toast.loadMoreFailedHint':
    'Versuchen Sie es in einigen Sekunden erneut; das Verzeichnis bleibt an derselben Stelle.',
  'users.toast.forbiddenUser': 'Sie haben keine Berechtigung für diese Aktion bei diesem Konto.',
  'users.toast.suspended': 'Konto gesperrt',
  'users.toast.suspendedHint': '{email} kann sich nicht mehr anmelden.',
  'users.toast.reactivated': 'Konto reaktiviert',
  'users.toast.reactivatedHint': '{email} hat wieder Zugriff auf die Suite.',
  'users.toast.statusFailed': 'Status konnte nicht geändert werden',
  'users.toast.sessionsClosed': 'Sitzungen beendet',
  'users.toast.sessionsClosedHint': {
    one: '{email}: {count} Sitzung beendet. Eine erneute Anmeldung ist erforderlich.',
    other: '{email}: {count} Sitzungen beendet. Eine erneute Anmeldung ist erforderlich.',
  },
  'users.toast.sessionsFailed': 'Sitzungen konnten nicht beendet werden',
  'users.toast.pwReset': 'Kennwort zurückgesetzt',
  'users.toast.pwResetHint': '{email} muss das neue Kennwort verwenden.',
  'users.toast.pwResetFailed': 'Kennwort konnte nicht zurückgesetzt werden',
  'users.toast.linkSent': 'Link gesendet',
  'users.toast.linkSentHint': '{email} erhält einen Link zur Wahl eines neuen Kennworts.',
  'users.toast.linkFailed': 'Link konnte nicht gesendet werden',
  'users.toast.ssoOnly': 'Das Konto verwendet kein Kennwort (Anmeldung über SSO).',
  'users.toast.mfaReset': 'MFA zurückgesetzt',
  'users.toast.mfaResetHint': '{email} muss die 2FA bei der nächsten Anmeldung erneut einrichten.',
  'users.toast.mfaResetFailed': 'MFA konnte nicht zurückgesetzt werden',
  'users.toast.notInOrg': 'Dieses Konto gehört nicht zu dieser Organisation.',
  'users.toast.roleUpdated': 'Rolle aktualisiert',
  'users.toast.roleUpdatedHint': '{email} hat jetzt die Rolle {role}.',
  'users.toast.roleFailed': 'Rolle konnte nicht geändert werden',
  'users.toast.lastAdmin': 'Die Organisation darf nicht ohne Administration bleiben.',
  'users.toast.removed': 'Konto entfernt',
  'users.toast.removedHint': '{email} gehört nicht mehr zur Organisation.',
  'users.toast.removeFailed': 'Konto konnte nicht entfernt werden',
  'users.toast.removeLastAdmin':
    'Die letzte Person, die die Organisation administriert, kann nicht entfernt werden.',
  'users.toast.removeRoomsUnconfirmed':
    'Rooms hat nicht bestätigt, dass diese Person keinen Zugriff mehr auf Rooms in dieser Organisation hat, deshalb ist sie weiterhin Teil der Organisation und es wurde nichts geändert. Versuchen Sie es erneut, sobald Rooms antwortet.',
  'users.toast.invited': 'Einladung gesendet',
  'users.toast.invitedHint': '{email} erhält einen Link zum Beitritt mit der Rolle {role}.',
  'users.toast.inviteFailed': 'Einladung nicht möglich',
  'users.toast.alreadyMember': 'Diese Adresse ist bereits Mitglied der Organisation.',
  'users.toast.roleForbidden': 'Sie haben keine Berechtigung, diese Rolle zu vergeben.',
  'users.toast.inviteNotSent': 'Einladung erstellt, aber die E-Mail ging nicht raus',
  'users.toast.inviteNotSentHint':
    'Die Adresse ist in Ordnung: gescheitert ist unser Mailsystem. Die Einladung steht bereits in der Liste — laden Sie erneut ein, sobald die Mail wieder läuft, dann ersetzt sie diese.',

  // --- Organizaciones (tenants) -------------------------------------------
  'tenants.subtitle': 'Sytue-ID-Mandanten. Eine Neuanlage stellt die gesamte Suite bereit (SCIM).',
  'tenants.searchPlaceholder': 'Organisation suchen',
  'tenants.statusActive': 'aktiv',
  'tenants.statusSuspended': 'gesperrt',
  'tenants.mailDomain': 'E-Mail-Domäne',
  'tenants.region': 'Region',
  'tenants.col.plan': 'Tarif',
  'tenants.col.namespace': 'Namespace',
  'tenants.settings': 'Einstellungen',
  'tenants.settingsFor': 'Einstellungen von {name}',
  'tenants.settingsOf': 'Einstellungen · {name}',
  'tenants.empty.title': 'Noch keine Organisationen',
  'tenants.empty.description':
    'Erstellen Sie die erste: Sie stellt Gruppe, Namespace und die gesamte Suite über SCIM bereit.',
  'tenants.noResults': 'Keine Treffer für „{query}“',
  'tenants.noResultsHint':
    'Versuchen Sie einen anderen Namen oder Slug, oder leeren Sie die Suche.',
  'tenants.clearSearch': 'Suche leeren',
  'tenants.form.name': 'Name',
  'tenants.form.namePlaceholder': 'ACME Europa',
  'tenants.form.slug': 'Slug (org/<slug>)',
  'tenants.form.slugHelp':
    'Bezeichner in Kleinbuchstaben; er bestimmt Gruppe und Namespace. Er kann später nicht geändert werden.',
  'tenants.form.slugImmutable':
    'Der Slug {slug} ist die Identität der Organisation und kann nicht geändert werden.',
  'tenants.detail.usersTitle': 'Personen der Organisation',
  'tenants.detail.usersCaption': 'Personen von {name}',
  'tenants.detail.usersEmptyTitle': 'Noch niemand',
  'tenants.detail.usersEmptyDescription':
    'Konten dieser Organisation erscheinen hier, sobald sie über SCIM bereitgestellt werden.',
  'tenants.detail.groupsEmptyTitle': 'Noch keine Gruppen',
  'tenants.detail.groupsEmptyDescription':
    'Die Gruppe org/<slug> und ihre Untergruppen erscheinen hier, sobald sie erstellt werden.',
  'tenants.detail.workspace': 'Workspace: {name}',
  'tenants.toast.loadMoreFailedHint':
    'Versuchen Sie es in einigen Sekunden erneut; die Liste bleibt an derselben Stelle.',
  'tenants.toast.created': 'Organisation erstellt',
  'tenants.toast.createdHint': 'org/{slug} · {namespace}. Die Eigentumsrechte liegen bei Ihnen.',
  'tenants.toast.createFailed': 'Organisation konnte nicht erstellt werden',
  'tenants.toast.slugTaken': 'Dieser Slug ist bereits vergeben; wählen Sie einen anderen.',
  'tenants.toast.invalidSlug':
    'Prüfen Sie den Slug (Kleinbuchstaben, Ziffern und Bindestriche) und den Namen.',
  'tenants.toast.settingsSaved': 'Einstellungen gespeichert',
  'tenants.toast.settingsFailed': 'Einstellungen konnten nicht gespeichert werden',
  'tenants.toast.noAccess': 'Sie haben keine Berechtigung für diese Organisation.',
  // Multi-pertenencia: añadir a alguien que YA tiene cuenta a otra organización.
  'tenants.member.action': 'Person hinzufügen',
  'tenants.member.actionFor': 'Eine Person zu {name} hinzufügen',
  'tenants.member.title': 'Eine Person zu {name} hinzufügen',
  'tenants.member.person': 'Person',
  'tenants.member.personPlaceholder': 'Name oder E-Mail-Adresse',
  'tenants.member.personHelp':
    'Sie muss bereits ein Sytue-Konto haben: dies fügt sie hinzu, legt aber keines an. Erscheint sie nicht, geben Sie ihre vollständige E-Mail-Adresse ein.',
  'tenants.member.noCandidates':
    'Niemand in diesem Verzeichnis passt. Geben Sie die vollständige E-Mail-Adresse ein.',
  'tenants.member.role': 'Rolle in dieser Organisation',
  'tenants.member.roleHelp':
    'Sie gilt nur hier: was die Person in ihren anderen Organisationen ist, bleibt unberührt.',
  'tenants.member.roleHelpAdmin':
    'Sie gilt nur hier. Die Rolle „Besitzer“ zu vergeben ist Konten mit Eigentumsrechten an {name} vorbehalten.',
  'tenants.member.submit': 'Hinzufügen',
  'tenants.member.added': 'Person hinzugefügt',
  'tenants.member.addedHint': '{email} gehört jetzt auch zu {org}.',
  'tenants.member.failed': 'Die Person konnte nicht hinzugefügt werden',
  'tenants.member.noAccount':
    'Kein Sytue-Konto verwendet {email}. Senden Sie stattdessen eine Einladung.',

  // --- Auditoría unificada -------------------------------------------------
  'audit.title': 'Einheitliche Überwachung',
  'audit.subtitle':
    'Spur aller Dienste (Identität, E-Mail, Dateien, Integrationen) in einer Ansicht. Normalisierter CSV-/JSON-Export für SIEM.',
  'audit.source.all': 'Alle Dienste',
  'audit.source.id': 'Identität',
  'audit.source.mail': 'E-Mail',
  'audit.source.drive': 'Dateien',
  'audit.source.notes': 'Notizen',
  'audit.source.docs': 'Dokumente',
  'audit.source.rooms': 'Rooms',
  'audit.source.calendar': 'Kalender',
  'audit.source.contacts': 'Kontakte',
  'audit.source.hub': 'Hub',
  'audit.source.analytics': 'Analytics',
  'audit.source.integrations': 'Integrationen',
  'audit.filterService': 'Nach Dienst filtern',
  'audit.filterAction': 'Nach Aktion filtern',
  'audit.filterActor': 'Nach Akteur oder Ziel filtern',
  'audit.actionPlaceholder': 'Aktion (z. B. policy., ediscovery.)',
  'audit.actorPlaceholder': 'Akteur oder Ziel',
  'audit.since': 'Von',
  'audit.until': 'Bis',
  'audit.apply': 'Anwenden',
  'audit.applying': 'Wird angewendet…',
  'audit.allSourcesDown':
    'Keine Überwachungsquelle hat geantwortet: Es besteht keine Verbindung zu den Diensten.',
  'audit.someSourcesDown': 'Keine Antwort von: {sources}. Diese Ansicht kann unvollständig sein.',
  'audit.loadFailed':
    'Überwachungsdaten konnten nicht geladen werden. Passen Sie die Filter an und versuchen Sie es erneut.',
  'audit.col.date': 'Datum',
  'audit.col.service': 'Dienst',
  'audit.col.action': 'Aktion',
  'audit.col.actor': 'Akteur',
  'audit.col.target': 'Ziel',
  'audit.empty.title': 'Keine Ereignisse',
  'audit.empty.description':
    'Für diesen Filter gibt es keine Überwachungseinträge. Erweitern Sie den Zeitraum oder setzen Sie die Filter zurück.',
  'audit.listLabel': 'Einträge der einheitlichen Überwachung',
  'groups.memberCount': { one: '{count} Mitglied', other: '{count} Mitglieder' },

  // --- Geräte ---------------------------------------------------------------
  'devices.subtitle':
    'Geräte, von denen aus angemeldet wird. Markieren Sie Ihr aktuelles Gerät als vertrauenswürdig, damit es Regeln für bedingten Zugriff erfüllt, die ein verwaltetes Gerät verlangen.',
  'devices.offline':
    'Keine Verbindung zu Sytue ID: Geräte können weder geladen noch verwaltet werden.',
  'devices.trusted': 'Vertrauenswürdig',
  'devices.untrusted': 'Nicht vertrauenswürdig',
  'devices.thisDevice': 'Dieses Gerät',
  'devices.trust': 'Vertrauen',
  'devices.revoke': 'Widerrufen',
  'devices.revokeAria': '{name} widerrufen',
  'devices.revokeOfAria': 'Gerät von {user} widerrufen',
  'devices.revokeTitle': 'Gerät widerrufen',
  'devices.revokeConfirm':
    '{name} wird widerrufen. Das Gerät wird nicht mehr erkannt und verliert seine Vertrauensstellung; bei der nächsten Anmeldung wird es erneut als unbekannt registriert.',
  'devices.lastActivity': 'letzte Aktivität {when}',
  'devices.fallbackUser': 'Person',
  'devices.mine.title': 'Meine Geräte',
  'devices.mine.emptyTitle': 'Keine Geräte registriert',
  'devices.mine.emptyDescription':
    'Sobald Sie sich über einen Browser anmelden, erscheint er hier und kann als vertrauenswürdig markiert werden.',
  'devices.org.title': 'Geräte der Organisation',
  'devices.org.emptyTitle': 'Keine Geräte in der Organisation',
  'devices.org.emptyDescription': 'Geräte erscheinen hier, sobald sich Personen anmelden.',
  'devices.col.userDevice': 'Person · Gerät',
  'devices.col.trust': 'Vertrauen',
  'devices.col.manage': 'Verwalten',
  'devices.toast.trusted': 'Gerät als vertrauenswürdig markiert',
  'devices.toast.trustFailed': 'Konnte nicht als vertrauenswürdig markiert werden',
  'devices.toast.trustOnlyCurrent':
    'Sie können nur das Gerät als vertrauenswürdig markieren, von dem aus Sie gerade zugreifen.',
  'devices.toast.revoked': 'Gerät widerrufen',
  'devices.toast.revokeFailed': 'Widerruf nicht möglich',

  // --- Vertraulichkeitsbezeichnungen ---------------------------------------
  'labels.description':
    'Kennzeichnen Sie Dateien danach, wie vertraulich sie sind — öffentlich, intern, vertraulich — und legen Sie fest, welche die Organisation nicht verlassen dürfen. Wer mit der Datei arbeitet, sieht die Bezeichnung; Sytue sorgt dafür, dass sie nicht nach außen geteilt wird, wenn Sie das so festgelegt haben.',
  'labels.new': 'Neue Bezeichnung',
  'common.offlineIdTitle': 'Sytue ID ist nicht erreichbar',
  'labels.offlineBody':
    'Bezeichnungen lassen sich derzeit weder laden noch bearbeiten. Versuchen Sie es in einigen Minuten erneut.',
  'labels.scale.title': 'Ihre Skala',
  'labels.scale.description':
    'Von der geringsten zur höchsten Vertraulichkeit. Die Reihenfolge bestimmen Sie: so erkennt jede und jeder auf einen Blick, was heikler ist als was.',
  'labels.empty.title': 'Noch keine Bezeichnungen',
  'labels.empty.description':
    'Ohne Bezeichnungen werden alle Dateien gleich behandelt. Die Skala, mit der fast alle beginnen: Öffentlich, Intern und Vertraulich — nur die letzte verhindert das Teilen nach außen.',
  'labels.empty.action': 'Erste anlegen',
  'labels.noDescription': 'Ohne Erläuterung',
  'labels.blocksExternal': 'Bleibt in der Organisation',
  'labels.informational': 'Nur Hinweis',
  'common.editName': '{name} bearbeiten',
  'common.deleteName': '{name} löschen',
  'labels.manualNote':
    'Das Kennzeichnen erfolgt manuell: Jede Person wählt die Bezeichnung beim Arbeiten mit der Datei. Sytue klassifiziert nichts von sich aus.',
  'labels.wizard.editTitle': '„{name}“ bearbeiten',
  'labels.wizard.description':
    'Drei Fragen und eine Zusammenfassung: wie sie heißt, wie vertraulich sie ist und was sie verhindern soll.',
  'labels.delete.title': 'Bezeichnung löschen',
  'labels.delete.intro': '{name} kann beim Klassifizieren von Dateien nicht mehr gewählt werden.',
  'labels.delete.keep':
    'Dateien, die sie bereits tragen, ändern sich nicht: Sie behalten die zugewiesene Bezeichnung. Das ist beabsichtigt — das Löschen einer Bezeichnung darf bereits Klassifiziertes nicht wieder freigeben.',
  'labels.delete.keepBlocking':
    'Dateien, die sie bereits tragen, ändern sich nicht: Sie behalten die zugewiesene Bezeichnung und lassen sich weiterhin nicht außerhalb der Organisation teilen. Das ist beabsichtigt — das Löschen einer Bezeichnung darf bereits Klassifiziertes nicht wieder freigeben.',
  'labels.toast.deleted': 'Bezeichnung gelöscht',
  'labels.toast.deleteFailed': 'Löschen nicht möglich',

  // --- Bedingter Zugriff ----------------------------------------------------
  'access.title': 'Zugriffsregeln',
  'access.subtitle':
    'Legen Sie fest, was für die Anmeldung bei Sytue nötig ist — je nach Situation: von wo aus, mit welchem Gerät und zu welcher Uhrzeit. Ohne Regeln meldet sich jede und jeder wie gewohnt an.',
  'access.new': 'Neue Regel',
  'access.offlineBody':
    'Weder die Regeln noch ihr Status lassen sich derzeit laden oder bearbeiten. Versuchen Sie es in einigen Minuten erneut.',
  'access.rules.title': 'Ihre Regeln',
  'access.rules.description':
    'Sie werden bei jeder Anmeldung von oben nach unten geprüft. Treffen mehrere zu, gilt die strengste: Sperren schlägt Verifizierung verlangen, und Verifizierung verlangen schlägt Durchlassen.',
  'access.empty.title': 'Noch keine Regeln',
  'access.empty.description':
    'Ohne Regeln meldet sich jede Person mit ihrem Kennwort von überall an. Die Regel, mit der die meisten anfangen: eine zusätzliche Verifizierung für alle, die sich von außerhalb des Büros verbinden.',
  'access.empty.action': 'Erste anlegen',
  'access.action.block': 'Sperrt die Anmeldung',
  'access.action.mfa': 'Verlangt Verifizierung',
  'access.action.allow': 'Lässt durch',
  'access.applies.everyone': 'Für alle',
  'access.applies.groups': { one: '{count} Gruppe', other: '{count} Gruppen' },
  'access.applies.users': { one: '{count} Person', other: '{count} Personen' },
  'access.applies.to': 'Für {what}',
  'access.cond.fromNetworks': 'aus Ihren Netzwerken',
  'access.cond.outsideNetworks': 'außerhalb Ihrer Netzwerke',
  'access.cond.untrustedDevices': 'auf nicht vertrauenswürdigen Geräten',
  'access.cond.apps': { one: 'in {count} App', other: 'in {count} Apps' },
  'access.cond.schedule': 'zu bestimmten Zeiten',
  'access.cond.always': 'immer',
  'access.cond.exempt': { one: '{count} ausgenommen', other: '{count} ausgenommen' },
  'access.moveUp': '{name} nach oben',
  'access.moveDown': '{name} nach unten',
  'access.on': 'Aktiv',
  'access.off': 'Aus',
  'common.switchAria': '{state}: {name}',
  'access.tip':
    'Tipp: Nehmen Sie Ihre Administrationsgruppe immer in mindestens einer Regel aus. Das ist Ihr Notausgang, falls eine Regel Sie aussperrt.',
  'access.delete.title': 'Regel löschen',
  'access.delete.body':
    '{name} wird bei der Anmeldung nicht mehr geprüft. Wer davon betroffen war, meldet sich wie alle anderen an. Das lässt sich nicht rückgängig machen, Sie können die Regel aber neu anlegen.',
  'access.wizard.editTitle': '„{name}“ bearbeiten',
  'access.wizard.newTitle': 'Neue Zugriffsregel',
  'access.wizard.description':
    'Drei Fragen und eine Zusammenfassung. Vor dem Speichern sagen wir Ihnen in einem Satz, wen sie betrifft und wen sie aussperren würde.',
  'common.toggleFailed': 'Änderung nicht möglich',
  'common.toggleFailedHint': '{name} bleibt unverändert.',
  'access.toast.reorderFailed': 'Reihenfolge konnte nicht geändert werden',
  'access.toast.deleted': 'Regel gelöscht',
  'access.toast.deleteFailed': 'Löschen nicht möglich',

  // --- Inhalte importieren (Migrationen) ------------------------------------
  'migrations.subtitle':
    'Wechseln Sie von Microsoft 365 oder Google Workspace, ohne dass jemand seine Dateien oder Kontakte verliert: Jede Person erhält ihre eigenen im eigenen Sytue-Konto.',
  'migrations.outStart': 'Meine Inhalte mitnehmen',
  'migrations.out.title': 'Ihre Inhalte mitnehmen',
  'migrations.out.description':
    'Kopieren Sie die Dateien und Kontakte der gewählten Personen in ein Konto bei Google Workspace oder Microsoft 365. Bei Sytue wird nichts gelöscht: Es ist eine Kopie, und Sie können sie jederzeit stoppen.',
  'wizard.migrate.step.destination': 'Ziel',
  'wizard.migrate.out.heading': 'In welches Konto nehmen Sie es mit?',
  'wizard.migrate.out.description':
    'Wählen Sie die Zielverbindung. Geschrieben wird mit der Berechtigung, die dieses Konto erteilt hat, und nur in einen von Sytue angelegten Ordner.',
  'wizard.migrate.out.noticeTitle': 'Ihre Daten gehören Ihnen',
  'wizard.migrate.out.noticeBody':
    'Das KOPIERT in das Zielkonto: bei Sytue wird nichts gelöscht. Die Dateien landen in einem Ordner „Sytue“ im Ziel-Drive oder -OneDrive — sie vermischen sich nicht mit dem Vorhandenen — und die Kontakte kommen in dessen Adressbuch. Wird der Auftrag unterbrochen, setzt er dort fort, wo er war, und dupliziert nichts.',
  'wizard.migrate.out.authTitle': 'Erlauben Sie Sytue zuerst, in {provider} zu schreiben',
  'wizard.migrate.out.authBody':
    'Die Verbindung zum Importieren kann nur lesen. Für den Export fragt {provider} Sie nach der Erlaubnis, Dateien, Kontakte, E-Mails und Kalender im Konto anzulegen. Wenn Sie das schon erlaubt haben, machen Sie einfach weiter.',
  'wizard.migrate.out.authAction': 'Schreiben erlauben',
  'wizard.migrate.out.authFailed':
    'Die Autorisierung konnte nicht geöffnet werden. Versuchen Sie es in ein paar Sekunden erneut.',
  'wizard.migrate.out.whatHeading': 'Was nehmen Sie mit?',
  'wizard.migrate.out.whoHeading': 'Wessen Inhalte gehen mit?',
  'wizard.migrate.out.whoDescription':
    'Von jeder ausgewählten Person werden die eigenen Inhalte in das Zielkonto kopiert. Sie können eine oder mehrere auswählen.',
  'migrations.self.description':
    'Kopieren Sie Ihre Dateien, Kontakte, E-Mails und Kalender in ein Konto bei Google Workspace oder Microsoft 365. Bei Sytue wird nichts gelöscht: Es ist eine Kopie, und Sie können sie jederzeit stoppen.',
  'wizard.migrate.self.description':
    'Wählen Sie die Zielverbindung. Geschrieben wird mit der Berechtigung, die dieses Konto erteilt hat.',
  'wizard.migrate.self.others': 'Inhalte anderer Personen exportieren',
  'wizard.migrate.self.noticeBody':
    'Das KOPIERT in das Zielkonto: bei Sytue wird nichts gelöscht. Die Dateien landen in einem Ordner „Sytue“, die E-Mails im passenden Ordner (Posteingang, Gesendet …) und jeder Kalender kommt als neuer Kalender an. Bricht die Kopie ab, starten Sie sie erneut: Sie setzt dort fort, wo sie war, und dupliziert nichts.',
  'wizard.migrate.self.gets.mail': 'E-Mails mit ihren Ordnern, Datumsangaben und Anhängen.',
  'wizard.migrate.self.gets.calendar':
    'Kalender und ihre Termine, mit Wiederholungen und Ausnahmen.',
  'wizard.migrate.self.nots.outlookDrafts':
    'In Outlook kommt eine E-Mail mit mehr als 3 MB Anhängen als Entwurf markiert an. Sie kommt vollständig an: Nur so nimmt Microsoft große Anhänge an.',
  'wizard.migrate.self.nots.invites':
    'Einladungen: Niemand wird benachrichtigt. In Outlook stehen die Teilnehmenden in der Terminbeschreibung.',
  'wizard.migrate.self.nots.outlookRepeats':
    'In Outlook abgesagte Termine und Wiederholungen, die Outlook nicht abbilden kann. Sie werden einzeln ausgelassen, und wir sagen Ihnen, welche.',
  'wizard.migrate.self.safeBody':
    'Aus Sytue lesen wir nur: Hier ändert sich nichts. Wenn Sie die Kopie erneut starten, bringt sie Neues mit und dupliziert nichts, was schon angekommen ist.',
  'wizard.migrate.self.launch': 'Kopie starten',
  'wizard.migrate.self.reviewTitle': 'Kopiert mit Ihrer eigenen Sitzung',
  'wizard.migrate.self.reviewBody':
    'Sytue liest Ihre Inhalte wie beim Herunterladen von „Ihre Daten“ und schreibt sie mit der erteilten Berechtigung in {provider}. Sie können diese Seite schließen: Die Kopie läuft im Hintergrund weiter.',
  'wizard.migrate.self.conflict':
    'Das wird bereits kopiert. Wenn es hängt, stoppen Sie es und starten Sie es erneut: Es setzt dort fort, wo es war.',
  'common.offlineGatewayTitle': 'Der Integrationsdienst ist nicht erreichbar',
  'migrations.offlineBody':
    'Importe lassen sich derzeit weder anzeigen noch starten. Versuchen Sie es in einigen Minuten erneut.',
  'migrations.domain.drive': 'Dateien',
  'migrations.domain.contacts': 'Kontakte',
  // --- Automatischer Assistent (AutoMigrateWizard) --------------------------
  'migrations.domain.repos': 'Repositorys',
  'migrations.domain.gists': 'Gists',
  'migrations.domain.teams': 'Teams und Kanäle',
  'migrations.domain.team_files': 'Dateien und Verlauf der Kanäle',
  'migrations.domain.mail': 'E-Mail',
  'migrations.domain.calendar': 'Kalender',
  'migrations.domain.cloud': 'Anwendungen (Cloud und Firebase)',
  'wizard.auto.source.microsoftDesc':
    'Ihr OneDrive und Ihre Kontakte sowie Ihr Microsoft Teams: Teams, Kanäle und Mitglieder kommen nach Sytue Rooms, die Dateien und der Gesprächsverlauf jedes Kanals nach Sytue Drive.',
  'wizard.auto.item.teams': 'Teams und Kanäle',
  'wizard.auto.item.teamFiles': 'Dateien und Verlauf der Kanäle',
  'wizard.auto.nots.teamsHistory':
    'Teams-Nachrichten werden in Rooms nicht erneut veröffentlicht. Rooms postet eine Nachricht als die Person, die sie jetzt schreibt – sie dorthin zu kippen würde also entweder den Autor oder das Datum fälschen. Der Verlauf jedes Kanals kommt als getreues Protokoll nach Drive, mit echtem Autor und echtem Datum darin.',
  'wizard.auto.nots.teamsGuests':
    'Eingeladene aus anderen Organisationen und die mit ihnen geteilten Kanäle: Sie haben hier kein Konto, also lassen wir sie aus, statt eines zu erfinden.',
  'wizard.auto.scope.orgHintMicrosoft':
    'Eine Anmeldung öffnet nur Ihre eigenen Inhalte. Für das ganze Unternehmen genehmigt die Administration einen einzigen Bildschirm – keine Dienstkonten, nichts zum Einfügen. Wir bringen Sie direkt dorthin.',
  'wizard.auto.delegation.microsoftBody':
    'Öffnen Sie den unten verlinkten Microsoft-Bildschirm mit einem Konto mit Administrationsrechten und bestätigen Sie ihn. Das ist der ganze Schritt: Dieselbe Anwendung liest danach die Organisation, mit denselben Nur-Lese-Berechtigungen.',
  'wizard.auto.delegation.whyMicrosoft':
    'Die Bestätigung gibt Sytue nichts Neues: Es sind dieselben Leseberechtigungen, jetzt für die Organisation statt nur für Ihr Konto. Die Administration kann sie in Entra jederzeit widerrufen.',
  'migrations.autoStart': 'Alles holen',
  'migrations.manualStart': 'Manuell auswählen',
  'migrations.auto.title': 'Holen Sie sich alles mit einer einzigen Anmeldung',
  'migrations.auto.description':
    'Melden Sie sich bei dem Dienst an, den Sie verlassen, und wir holen alles, was dieses Konto erreicht. Den Plan sehen Sie, bevor irgendetwas kopiert wird.',
  'wizard.auto.connected': 'Verbunden',
  'wizard.auto.source.googleDesc':
    'Ihre Dateien und Kontakte, Ihr Gmail, Ihr Kalender und Ihre Google-Cloud- und Firebase-Anwendungen. Sie melden sich einmal an und wir lesen sie; bei Google ändert sich nichts.',
  'wizard.auto.source.githubDesc':
    'Ihre Repositorys kommen mit Verlauf, Branches, Tags, Issues, Pull Requests, Wiki und Releases nach Sytue Git. Ihre Gists kommen nach Sytue Drive.',
  'wizard.auto.item.drive': 'Dateien',
  'wizard.auto.item.contacts': 'Kontakte',
  'wizard.auto.item.repos': 'Repositorys',
  'wizard.auto.item.gists': 'Gists',
  'wizard.auto.item.mail': 'E-Mail',
  'wizard.auto.item.calendar': 'Kalender',
  'wizard.auto.item.cloud': 'Google-Cloud- und Firebase-Anwendungen',
  'wizard.auto.nots.cloudDatabases':
    'Die Datenbanken (Cloud SQL, Firestore, BigQuery). Über eine Steuerungs-API lassen sie sich nicht kopieren: Sie müssen exportiert und wiederhergestellt werden, und Sie entscheiden, wann die Schreibzugriffe stoppen. Wir listen jede einzelne auf, samt dem, was damit zu tun ist.',
  'wizard.auto.nots.cloudImages':
    'Die Container-Images, die schon bei Google laufen. Sytue DevX baut aus Ihrem Repository: verbinden Sie es mit dem Projekt, und die erste Bereitstellung ersetzt sie.',
  'wizard.auto.nots.actions':
    'Die Läufe von GitHub Actions und ihre Protokolle. Die Workflow-Dateien reisen mit dem Code mit; die Lauf-Historie bleibt dort.',
  'wizard.auto.nots.forgeAccount':
    'Personen, die sich noch nie bei Sytue Git angemeldet haben. Ihre Repositorys warten, bis sie sich einmal anmelden; danach setzen Sie den Auftrag fort.',
  'wizard.auto.nots.settings':
    'Einstellungen, die es nur bei GitHub gibt: Branch-Schutz, Secrets, Apps und Webhooks.',
  'wizard.auto.step.origin': 'Woher',
  'wizard.auto.step.connect': 'Anmelden',
  'wizard.auto.step.review': 'Was wir holen',
  'wizard.auto.origin.heading': 'Welchen Dienst verlassen Sie?',
  'wizard.auto.origin.description':
    'Wählen Sie ihn aus. Das Einzige, worum wir Sie bitten, ist die Anmeldung dort.',
  'wizard.auto.connect.heading': 'Bei {source} anmelden',
  'wizard.auto.connect.description':
    'Die Berechtigungen bestätigen Sie auf deren Bildschirm. Wir lesen nur: in den Dienst, den Sie verlassen, schreiben wir nie.',
  'wizard.auto.connect.action': 'Bei {source} anmelden',
  'wizard.auto.connect.readOnly':
    'Nur-Lese-Zugriff. Sie können ihn jederzeit widerrufen – hier oder beim Anbieter selbst.',
  'wizard.auto.connect.readOnlyGithub':
    'GitHub bietet für private Repositorys keine Nur-Lese-Berechtigung: die vorhandene (repo) erlaubt auch das Schreiben. Sytue liest ausschließlich, und Sie können die Berechtigung jederzeit bei GitHub widerrufen.',
  'wizard.auto.connect.checking': 'Wir prüfen, was da ist…',
  'wizard.auto.connect.doneTitle': 'Angemeldet',
  'wizard.auto.connect.doneBody': 'Wir sind als {account} mit {source} verbunden.',
  'wizard.auto.scope.mine': 'Nur mein Konto',
  'wizard.auto.scope.mineHint':
    'Alles, was das Konto besitzt, mit dem Sie sich anmelden. Eine Anmeldung und sonst nichts – das ist der Normalfall, und jede Person kann dasselbe für sich tun.',
  'wizard.auto.scope.oneClick': 'Eine Anmeldung',
  'wizard.auto.scope.org': 'Die ganze Organisation',
  'wizard.auto.scope.orgHint':
    'Google lässt eine Anmeldung nicht die Inhalte anderer lesen; für das ganze Unternehmen verlangt es eine zusätzliche Berechtigung. Wir bringen Sie direkt zu dem Bildschirm, auf dem sie erteilt wird.',
  'wizard.auto.delegation.title': 'Eine Berechtigung mehr für die ganze Organisation',
  'wizard.auto.delegation.step1':
    'Erstellen Sie in der Google-Cloud-Konsole ein Dienstkonto und laden Sie dessen JSON-Schlüssel herunter.',
  'wizard.auto.delegation.step2': 'Fügen Sie dieses JSON hier ein und speichern Sie es.',
  'wizard.auto.delegation.step3':
    'Öffnen Sie den unten verlinkten Google-Bildschirm: Client und Berechtigungen sind schon ausgefüllt, Sie müssen nur noch bestätigen.',
  'wizard.auto.delegation.keyLabel': 'JSON-Schlüssel des Dienstkontos',
  'wizard.auto.delegation.save': 'Schlüssel speichern',
  'wizard.auto.delegation.open': 'Google-Bildschirm öffnen',
  'wizard.auto.delegation.recheck': 'Erneut prüfen',
  'wizard.auto.delegation.why':
    'Der Schlüssel wird verschlüsselt gespeichert und dient nur dazu, im Namen jeder Person das zu lesen, was ihr gehört.',
  'wizard.auto.delegation.readyTitle': 'Berechtigung erteilt',
  'wizard.auto.delegation.readyBody': {
    one: 'Wir können jetzt die Inhalte von {count} Person holen.',
    other: 'Wir können jetzt die Inhalte von {count} Personen holen.',
  },
  'wizard.auto.review.heading': 'Das holen wir',
  'wizard.auto.review.description':
    'Es wurde noch nichts kopiert. Nach dem Start läuft die Kopie im Hintergrund und Sie können diese Seite schließen.',
  'wizard.auto.review.account': 'Angemeldet als',
  'wizard.auto.review.who': 'Für wen',
  'wizard.auto.review.people': {
    one: '{count} Person, in ihrem eigenen Konto',
    other: '{count} Personen, jede in ihrem eigenen Konto',
  },
  'wizard.auto.review.what': 'Was geholt wird',
  'wizard.auto.review.jobs': 'Aufträge, die starten',
  'wizard.auto.review.jobsValue': {
    one: '{count} (einer pro Person und Inhaltsart)',
    other: '{count} (einer pro Person und Inhaltsart)',
  },
  'wizard.auto.review.launch': 'Alles holen',
  'wizard.auto.unmatched.title': 'Konten, die wir nicht zuordnen können',
  'wizard.auto.unmatched.body': {
    one: '{count} Konto des alten Dienstes hat keine Entsprechung in Sytue. Wir lassen es aus, statt es ins falsche Postfach zu kopieren. Legen Sie diese Person im Verzeichnis an und starten Sie erneut.',
    other:
      '{count} Konten des alten Dienstes haben keine Entsprechung in Sytue. Wir lassen sie aus, statt sie ins falsche Postfach zu kopieren. Legen Sie diese Personen im Verzeichnis an und starten Sie erneut.',
  },
  'wizard.auto.limits.title': 'Was nicht mitkommt',
  'wizard.auto.safe.title': 'An der Quelle geht nichts verloren',
  'wizard.auto.safe.body':
    'Wir lesen nur. Der Dienst, den Sie verlassen, bleibt genau so, wie er ist, und Sie können erneut starten: bereits Kopiertes wird nicht doppelt angelegt.',
  'wizard.auto.error.title': 'Das hat nicht geklappt',
  'wizard.auto.error.plan':
    'Wir konnten nicht prüfen, was da ist. Vielleicht ist die Anmeldung abgelaufen: Melden Sie sich erneut an.',
  'wizard.auto.error.connect':
    'Wir konnten die Anmeldung nicht starten. Versuchen Sie es in ein paar Sekunden noch einmal.',
  'wizard.auto.error.noProviderApp':
    'Sytue ist bei {source} noch nicht als App registriert, es gibt also keine Anmeldeseite, zu der wir Sie schicken könnten. Ein Betreiber trägt sie unter Plattformverwaltung → Verbindungen zu Drittanbietern ein; bis dahin ändert erneutes Versuchen nichts.',
  'wizard.auto.error.noKek':
    'Für dieses Deployment ist kein Verschlüsselungsschlüssel eingerichtet, deshalb lässt sich nicht speichern, was {source} zurückgibt. Das richtet ein Betreiber ein.',
  'wizard.auto.error.serviceKey':
    'Wir konnten diesen Schlüssel nicht speichern. Prüfen Sie, ob es das vollständige JSON des Dienstkontos ist.',
  'wizard.auto.error.launch':
    'Wir konnten die Migration nicht starten. Versuchen Sie es in ein paar Sekunden noch einmal.',
  'migrations.status.done': 'Fertig',
  'migrations.status.running': 'Wird kopiert',
  'migrations.status.queued': 'In Warteschlange',
  'migrations.status.canceled': 'Gestoppt',
  'migrations.status.error': 'Prüfen',
  'migrations.counts.migrated': { one: '{count} kopiert', other: '{count} kopiert' },
  'migrations.counts.skipped': { one: '{count} übersprungen', other: '{count} übersprungen' },
  'migrations.counts.errors': { one: '{count} mit Fehler', other: '{count} mit Fehlern' },
  'migrations.from': 'Von {user}',
  'migrations.viewReport': 'Bericht ansehen',
  'migrations.stop': 'Stoppen',
  'migrations.resume': 'Fortsetzen',
  'migrations.wizard.title': 'Inhalte aus Microsoft 365 oder Google importieren',
  'migrations.wizard.description':
    'Wir begleiten Sie Schritt für Schritt. Vor dem letzten Schritt wird nichts kopiert.',
  'migrations.toast.launched': 'Import gestartet',
  'migrations.toast.launchedHint': {
    one: '{count} Import wird im Hintergrund kopiert. Sie können diese Seite schließen.',
    other: '{count} Importe werden im Hintergrund kopiert. Sie können diese Seite schließen.',
  },
  'migrations.toast.stopped': 'Import gestoppt',
  'migrations.toast.stoppedHint':
    'Bereits Kopiertes bleibt erhalten. Sie können jederzeit fortsetzen.',
  'migrations.toast.resumed': 'Import fortgesetzt',
  'migrations.toast.resumedHint':
    'Er läuft dort weiter, wo er aufgehört hat; bereits Kopiertes wird nicht doppelt angelegt.',
  'migrations.toast.actionFailed': 'Konnte nicht abgeschlossen werden',
  'migrations.toast.reportFailed': 'Der Bericht konnte nicht geöffnet werden',
  'migrations.active.title': 'Läuft',
  'migrations.active.description':
    'Die Zähler steigen, während kopiert wird. Sie können diese Seite schließen: Der Import läuft im Hintergrund weiter.',
  'migrations.finished.title': 'Abgeschlossen',
  'migrations.list.title': 'Importe',
  'migrations.list.description':
    'Jede Person hat ihren eigenen Import mit einem eigenen Bericht darüber, was angekommen ist und was nicht.',
  'migrations.empty.titleActive': 'Noch ist keiner fertig',
  'migrations.empty.title': 'Sie haben noch nichts importiert',
  'migrations.empty.description':
    'Sobald Sie den ersten Import starten, sehen Sie hier, was in jedem Konto angekommen ist und — ebenso deutlich — was nicht kopiert werden konnte und warum.',
  'migrations.empty.action': 'Ersten Import starten',
  'migrations.report.title': 'Importbericht',
  'migrations.report.migrated': 'ins Konto kopiert',
  'migrations.report.skipped': 'übersprungen (mit Grund)',
  'migrations.report.content': 'an Inhalten',
  'migrations.report.whatFailed': 'Was fehlgeschlagen ist',
  'migrations.report.nothingLostTitle': 'Es ist nichts liegen geblieben',
  'migrations.report.nothingLostBody': 'Alles aus der Quelle ist im Konto angekommen.',
  'migrations.report.skippedTitle': 'Was NICHT kopiert wurde — und warum',

  // --- Integrationen --------------------------------------------------------
  'apps.subtitle':
    'Verbinden Sie die Anwendungen, die Ihr Team bereits nutzt, damit sich alle mit ihrem Sytue-Benutzerkonto anmelden und Ein- und Austritte automatisch laufen.',
  'apps.connect': 'App verbinden',

  // Registro dinámico de apps (RFC 7591), que no tenía pantalla.
  'apps.dcr.action': 'Registrierungs-Token',
  'apps.dcr.title': 'Eine App sich selbst registrieren lassen',
  'apps.dcr.onceTitle': 'Jetzt kopieren',
  'apps.dcr.onceBody':
    'Dieses Token wird einmal angezeigt. Sytue ID speichert nur seinen Hash — dieses Fenster ohne Kopieren zu schließen heißt, ein neues anzufordern.',
  'apps.dcr.token': 'Initiales Zugriffstoken',
  'apps.dcr.endpoint': 'Registrierungsendpunkt',
  'apps.dcr.expires': 'Gültig bis {when}',
  'apps.dcr.copy': 'Token kopieren',
  'apps.dcr.copied': 'Kopiert.',
  'apps.dcr.failed': 'Das Token konnte nicht ausgestellt werden',
  'apps.connectOne': 'Verbinden',
  'apps.wizard.description':
    'Wir begleiten Sie Schritt für Schritt. Sie können jederzeit zurückgehen; vor dem letzten Schritt wird nichts übernommen.',
  'apps.offlineBody':
    'Weder der Katalog noch die Verbindungen lassen sich derzeit laden oder bearbeiten. Versuchen Sie es in einigen Minuten erneut.',
  'apps.status.active': 'Verbunden',
  'apps.status.error': 'Fehler',
  'apps.status.disabled': 'Deaktiviert',
  'apps.status.draft': 'Unvollständig',
  'apps.cap.sso': 'einmaliges Anmelden',
  'apps.cap.provisioning': 'automatische Ein- und Austritte',
  'apps.cap.data': 'Daten für Berichte',
  'apps.cap.line': 'Bietet {what}.',
  'apps.cap.none': 'Zugriff über das App-Portal Ihres Teams.',
  'apps.builtin.title': 'Integrierte Verbindungen',
  'apps.builtin.description':
    'Jede Person verbindet ihre Clouds (Google Drive, OneDrive, Dropbox, Box), Chats (Slack, Teams, Google Chat) und Videoanrufe direkt in der App, nur mit ihrer Zustimmung. Hier können Sie sie nur für die ganze Organisation ausschalten.',
  'apps.builtin.failed': 'Die Änderung konnte nicht gespeichert werden. Versuchen Sie es erneut.',
  'apps.map.title': 'Welche App welches Produkt bedient',
  'apps.map.description':
    'Ziehen Sie eine verbundene Anwendung auf ein Produkt oder klicken Sie auf das Produkt, um zu wählen. Die Änderung gilt für die gesamte Organisation.',
  'apps.connected.title': 'Verbundene Anwendungen',
  'apps.connected.description':
    'Die Anwendungen, die bereits mit dem Sytue-Konto Ihres Teams funktionieren.',
  'apps.empty.title': 'Sie haben noch keine Anwendung verbunden',
  'apps.empty.description':
    'Sobald Sie die erste verbinden, meldet sich Ihr Team dort mit dem Sytue-Konto an und Sie müssen niemanden mehr von Hand anlegen.',
  'apps.empty.action': 'Erste verbinden',
  'apps.configured': 'Verbindung eingerichtet.',
  'apps.runs.none': 'Noch keine Synchronisierung erfasst.',
  'apps.runs.failed': 'Die letzte Synchronisierung konnte nicht gelesen werden.',
  'apps.runs.last':
    'Letzte Synchronisierung: {created} angelegt, {updated} geändert, {deactivated} entfernt',
  'apps.runs.errors': { one: '{count} mit Fehler', other: '{count} mit Fehlern' },
  'apps.open': 'Öffnen',
  'apps.test': 'Testen',
  'apps.sync': 'Synchronisieren',
  'apps.syncStatus': 'Status',
  'apps.deactivate': 'Deaktivieren',
  'apps.delete': 'Löschen',
  'apps.catalog.title': 'Verfügbare Apps',
  'apps.catalog.description':
    'Wählen Sie eine aus und wir leiten Sie an: In fünf Schritten fertig, ganz ohne Dokumentation.',
  'apps.catalog.emptyTitle': 'Der Katalog ist nicht verfügbar',
  'apps.catalog.emptyDescription':
    'Sobald der Integrationsdienst antwortet, sehen Sie hier alle Apps, die Sie verbinden können.',
  'apps.catalog.allConnected': 'Sie haben bereits alle Apps aus dem Katalog verbunden.',
  'apps.deactivate.title': 'Integration deaktivieren',
  'apps.deactivate.body':
    '{name} wird nicht mehr im Portal angezeigt und die Anmeldung mit Sytue wird beendet. In der Anwendung selbst wird nichts gelöscht und Sie können sie jederzeit wieder verbinden.',
  'apps.delete.title': 'Integration löschen',
  'apps.delete.body':
    'Die Integration {name} wird dauerhaft gelöscht und ihre Anmeldedaten beim Anbieter widerrufen. Um sie wieder zu verwenden, müssen Sie sie von Grund auf neu konfigurieren.',
  'apps.toast.deactivated': 'Deaktiviert',
  'apps.toast.deactivatedHint': '{name} wird nicht mehr im Portal angezeigt.',
  'apps.toast.deleted': 'Gelöscht',
  'apps.toast.deletedHint': '{name} wurde erfolgreich gelöscht.',
  'apps.toast.deleteFailed': 'Integration konnte nicht gelöscht werden',
  'apps.toast.oauthConnected': 'Integration verbunden',
  'apps.toast.oauthConnectedHint': '{name} wurde erfolgreich über OAuth2 verbunden.',
  'apps.toast.testOk': 'Verbindung in Ordnung',
  'apps.toast.testOkHint': '{name} antwortet: {what}.',
  'apps.toast.testSsoOnly':
    '{name} nutzt nur die Anmeldung mit Sytue: Es gibt keine Anmeldeinformationen zu prüfen.',
  'apps.toast.syncStarted': 'Synchronisierung gestartet',
  'apps.toast.syncStartedHint':
    'Sie läuft im Hintergrund; in einigen Minuten können Sie den Status sehen.',
  'apps.toast.testFailed': 'Die Verbindung ist fehlgeschlagen',
  'apps.toast.actionFailed': 'Konnte nicht abgeschlossen werden',
  'apps.toast.oauthExists': 'Dieses Konto war bereits verbunden',
  'apps.toast.oauthExistsHint':
    'Die bestehende Verbindung {name} wurde beibehalten. Verbinden Sie sie in der Liste neu, falls sie nicht mehr funktioniert.',
  'apps.toast.gatewayDown': 'Der Dienst der Anwendung oder Sytue ID antworten gerade nicht.',

  // --- Einmaliges Anmelden (SSO) --------------------------------------------
  'sso.subtitle':
    'Lassen Sie Ihr Team sich bei Sytue mit dem Firmenkonto anmelden (Microsoft Entra ID, Google Workspace, Okta…). Wer durchkommt, entscheiden weiterhin Sie.',
  'sso.connectProvider': 'Anbieter verbinden',
  'sso.offlineBody':
    'Weder die Anbieter noch ihre Konfiguration lassen sich derzeit laden oder bearbeiten. Versuchen Sie es in einigen Minuten erneut.',
  'sso.wizardDescription':
    'Wir begleiten Sie Schritt für Schritt. Sie können jederzeit zurückgehen; niemand kann sich auf diesem Weg anmelden, solange Sie es nicht aktivieren.',
  'sso.providers.title': 'Verbundene Anbieter',
  'sso.providers.description':
    'Jeder Anbieter fügt der Anmeldeseite eine Schaltfläche „Mit Ihrer Organisation anmelden“ hinzu. Wer bereits ein Sytue-Kennwort hat, kann es weiter nutzen.',
  'sso.providers.emptyTitle': 'Sie haben noch keinen Anbieter verbunden',
  'sso.providers.emptyDescription':
    'Sobald Sie den ersten verbinden, meldet sich Ihr Team mit dem Firmenkonto an und Sie müssen keine getrennten Kennwörter mehr verwalten.',
  'sso.providers.emptyAction': 'Ersten verbinden',
  'sso.providers.caption': 'Identitätsanbieter',
  'sso.col.provider': 'Anbieter',
  'sso.col.connection': 'Verbindung',
  'sso.col.whoCanSignIn': 'Wer sich anmelden darf',
  'sso.col.status': 'Status',
  'sso.unverified': 'Nicht getestet',
  'sso.anyEmail': 'jede E-Mail-Adresse des Anbieters',
  'sso.test': 'Testen',
  'sso.testAria': '{name} testen',
  'sso.delete': 'Löschen',
  'sso.deleteAria': '{name} löschen',
  'sso.deleteTitle': 'Anbieter löschen',
  'sso.deleteBody':
    '{name} erscheint nicht mehr auf der Anmeldeseite und die Verbindung zwischen den Sytue-Konten und denen Ihres Anbieters wird getrennt. Wer ein Sytue-Kennwort hat, kann sich weiterhin damit anmelden; alle anderen müssen ihres zurücksetzen.',
  'sso.apps.title': 'Anwendungen, die sich mit Sytue anmelden',
  'sso.apps.description':
    'Umgekehrt zu oben: Hier registrieren Sie die Werkzeuge Ihres Teams, damit deren Anmeldeschaltfläche zu Sytue führt statt zu Google oder Microsoft.',
  'sso.apps.register': 'Anwendung registrieren',
  'sso.apps.wizardDescription':
    'Wir begleiten Sie Schritt für Schritt. Am Ende erhalten Sie die Werte, die Sie in der Anwendung einfügen müssen.',
  'sso.apps.emptyTitle': 'Sie haben noch keine Anwendung registriert',
  'sso.apps.emptyDescription':
    'Wenn ein Werkzeug, das Sie bereits nutzen, „Anmelden mit“ einem eigenen Anbieter erlaubt, kann es Sytue verwenden. Wir führen Sie in drei Schritten und geben Ihnen die Werte zum Einfügen.',
  'sso.apps.emptyAction': 'Erste registrieren',
  'sso.apps.caption': 'Anwendungen, die sich mit Sytue anmelden',
  'sso.apps.col.app': 'Anwendung',
  'sso.apps.col.runsOn': 'Wo sie läuft',
  'sso.apps.col.redirect': 'Kehrt zurück zu',
  'sso.apps.runsPublic': 'Browser oder Mobilgerät (PKCE)',
  'sso.apps.runsConfidential': 'Eigener Server (mit Geheimnis)',
  'sso.apps.rotate': 'Neues Geheimnis',
  'sso.apps.rotateAria': 'Neues Geheimnis für {name} erzeugen',
  'sso.apps.deleteTitle': 'Anwendung löschen',
  'sso.apps.deleteBody':
    '{name} kann sich ab sofort nicht mehr mit Sytue anmelden, und wer gerade angemeldet ist, muss einen anderen Weg nehmen. In der Anwendung selbst wird nichts gelöscht; Sie können sie jederzeit neu registrieren (mit neuen Werten).',
  // SAML-SP: Drittanbieter-Apps, für die Sytue ID als IdP auftritt.
  'sso.saml.title': 'Anwendungen, die sich per SAML mit Sytue anmelden',
  'sso.saml.description':
    'Sytue ID ist der Identitätsanbieter dieser Anwendungen. Sie erscheinen hier, sobald Sie eine App aus dem Katalog aktivieren oder eine von Hand hinzufügen, und Sie können jede einzeln abschalten, ohne ihre Konfiguration zu verlieren.',
  'sso.saml.caption': 'Anwendungen, die sich per SAML mit Sytue anmelden',
  'sso.saml.col.app': 'Anwendung',
  'sso.saml.col.acs': 'Sendet die Antwort an',
  'sso.saml.emptyTitle': 'Noch keine Anwendung nutzt Sytue als SAML-Anbieter',
  'sso.saml.emptyDescription':
    'Aktivieren Sie eine Anwendung aus dem Katalog oder fügen Sie sie von Hand hinzu, wenn sie dort fehlt – dann erscheint sie hier, bereit zum Abschalten oder Entfernen.',
  'sso.saml.incomplete': 'Unvollständig',
  'sso.saml.details': 'Verbindungsdaten',
  'sso.saml.detailsAria': 'Verbindungsdaten von {name}',
  'sso.saml.detailsBody':
    'Fügen Sie diese Werte in {name} ein, damit die Anwendung Sytue ID vertraut. Sie sind für alle Anwendungen Ihrer Organisation gleich.',
  'sso.saml.entityId': 'Identitätsanbieter (Entity-ID)',
  'sso.saml.metadataUrl': 'Metadaten-URL',
  'sso.saml.ssoUrl': 'Anmelde-URL (SSO)',
  'sso.saml.sloUrl': 'Abmelde-URL (SLO)',
  'sso.saml.initiateUrl': 'Von Sytue aus starten',
  'sso.saml.deleteTitle': 'Anwendung entfernen',
  'sso.saml.deleteBody':
    '{name} kann sich ab sofort nicht mehr mit Sytue anmelden. In der Anwendung selbst wird nichts gelöscht, aber Sie müssen sie erneut registrieren, um den Zugang wiederherzustellen.',
  'sso.saml.toast.toggleFailed': 'Status konnte nicht geändert werden',
  'sso.saml.toast.deleted': 'Anwendung entfernt',
  'sso.saml.register': 'SAML-Anwendung hinzufügen',
  'sso.saml.wizardDescription':
    'Für eine Anwendung, die SAML spricht und nicht im Katalog steht: Sytue ID meldet die Personen dort an.',
  'sso.saml.emptyAction': 'SAML-Anwendung hinzufügen',
  'wizard.saml.step.app': 'Anwendung',
  'wizard.saml.step.identity': 'Identität',
  'wizard.saml.step.review': 'Prüfen',
  'wizard.saml.step.done': 'Fertig',
  'wizard.saml.app.heading': 'Welche Anwendung, und wohin sendet Sytue die Anmeldung?',
  'wizard.saml.app.description':
    'Kopieren Sie diese Werte aus den SAML-Einstellungen der Anwendung. Sie heißen meist „Entity ID“ und „ACS URL“.',
  'wizard.saml.app.nameLabel': 'Name',
  'wizard.saml.app.namePlaceholder': 'Spesen-Tool',
  'wizard.saml.app.nameHint': 'Woran Ihr Team sie in dieser Liste erkennt.',
  'wizard.saml.app.entityIdLabel': 'Entity ID der Anwendung',
  'wizard.saml.app.entityIdHint':
    'Damit weist sich die Anwendung aus. Oft ist es eine URL, muss es aber nicht sein.',
  'wizard.saml.app.acsLabel': 'URL des Assertion Consumer Service (ACS)',
  'wizard.saml.app.acsHint': 'Wohin Sytue ID die signierte Antwort sendet. Sie muss https sein.',
  'wizard.saml.app.whereTitle': 'Wo finde ich diese Werte?',
  'wizard.saml.app.whereBody':
    'Suchen Sie in der Anwendung nach den Einstellungen für Single Sign-on oder SAML. Bietet sie eine Metadatendatei an, stehen beide Werte darin: das Attribut entityID und die Location von AssertionConsumerService.',
  'wizard.saml.identity.heading': 'Was die Anwendung über jede Person erhält',
  'wizard.saml.identity.description':
    'Sytue ID sendet, wer die Person ist (die NameID), und drei Attribute. Verwenden Sie die Namen, die die Anwendung erwartet.',
  'wizard.saml.identity.nameIdLabel': 'Wie die Person identifiziert wird (NameID)',
  'wizard.saml.identity.nameIdHint':
    'Die E-Mail-Adresse erwarten die meisten Anwendungen. Wählen Sie nur etwas anderes, wenn die Anwendung es verlangt.',
  'wizard.saml.nameId.email': 'E-Mail-Adresse',
  'wizard.saml.nameId.persistent':
    'Dauerhafte Kennung (ändert sich nicht, wenn sich die E-Mail ändert)',
  'wizard.saml.nameId.transient': 'Temporäre Kennung (bei jeder Anmeldung anders)',
  'wizard.saml.nameId.unspecified': 'Nicht angegeben',
  'wizard.saml.identity.attrsLegend': 'Namen der Attribute',
  'wizard.saml.identity.attrsHint':
    'Lassen Sie ein Feld leer, um das Attribut unter seinem Standardnamen zu senden (email, name, groups).',
  'wizard.saml.attr.email': 'E-Mail',
  'wizard.saml.attr.name': 'Vollständiger Name',
  'wizard.saml.attr.groups': 'Gruppen',
  'wizard.saml.identity.certLabel': 'Zertifikat der Anwendung (optional)',
  'wizard.saml.identity.certHint':
    'Fügen Sie es im PEM-Format ein, wenn die Anwendung ihre Anfragen signiert. Nur das Zertifikat – niemals ihren privaten Schlüssel.',
  'wizard.saml.identity.advanced': 'Anmeldung aus Sytue heraus',
  'wizard.saml.identity.idpInitiatedLabel': 'Anmeldung aus Sytue erlauben (IdP-initiiert)',
  'wizard.saml.identity.idpInitiatedHint':
    'Personen können die Anwendung direkt aus Sytue öffnen, ohne zuerst dorthin zu gehen. Nur aktivieren, wenn die Anwendung das unterstützt.',
  'wizard.saml.identity.relayStateLabel': 'Seite, die in der Anwendung geöffnet wird (RelayState)',
  'wizard.saml.identity.relayStateHint':
    'Optional. Wohin die Anwendung die Person nach der Anmeldung aus Sytue führt.',
  'wizard.saml.err.nameRequired': 'Geben Sie ihr einen Namen.',
  'wizard.saml.err.entityIdRequired':
    'Die Entity ID ist erforderlich: Ohne sie erkennt Sytue ID die Anwendung nicht.',
  'wizard.saml.err.entityIdSpaces':
    'Eine Entity ID enthält keine Leerzeichen: Prüfen Sie, ob Sie sie vollständig kopiert haben.',
  'wizard.saml.err.acsRequired':
    'Die ACS-URL ist erforderlich: Dorthin sendet Sytue ID die Anmeldung.',
  'wizard.saml.err.acsNotUrl':
    'Das ist keine vollständige URL: Sie muss mit https:// beginnen und darf kein # enthalten.',
  'wizard.saml.err.acsInsecure':
    'Die Antwort enthält die Identität der Person: Die ACS-URL muss https sein.',
  'wizard.saml.err.certPrivateKey':
    'Das ist ein privater Schlüssel, kein Zertifikat. Fügen Sie ihn hier nicht ein: Alle in der Konsole könnten ihn sehen. Fügen Sie den Block ein, der mit -----BEGIN CERTIFICATE----- beginnt.',
  'wizard.saml.err.certNotPem':
    'Fügen Sie das Zertifikat im PEM-Format ein, von -----BEGIN CERTIFICATE----- bis -----END CERTIFICATE-----.',
  'wizard.saml.err.certTooLarge':
    'Das Zertifikat ist zu groß. Fügen Sie nur das Zertifikat der Anwendung ein.',
  'wizard.saml.err.nameIdUnknown': 'Wählen Sie eines der Formate aus der Liste.',
  'wizard.saml.err.attrSpaces': 'Attributnamen enthalten keine Leerzeichen.',
  'wizard.saml.summary.app': 'Anwendung',
  'wizard.saml.summary.entityId': 'Entity ID',
  'wizard.saml.summary.acs': 'Sendet die Antwort an',
  'wizard.saml.summary.nameId': 'Identifiziert durch',
  'wizard.saml.summary.attrs': 'Attribute',
  'wizard.saml.summary.cert': 'Zertifikat der Anwendung',
  'wizard.saml.summary.certYes': 'Hinzugefügt',
  'wizard.saml.summary.certNo': 'Keins',
  'wizard.saml.summary.idpInitiated': 'Anmeldung aus Sytue',
  'wizard.saml.summary.yes': 'Erlaubt',
  'wizard.saml.summary.no': 'Nicht erlaubt',
  'wizard.saml.review.heading': 'Vor dem Hinzufügen prüfen',
  'wizard.saml.review.description':
    'Sytue ID sendet dies an die Anwendung, jedes Mal wenn sich jemand aus Ihrer Organisation dort anmeldet.',
  'wizard.saml.review.submit': 'Anwendung hinzufügen',
  'wizard.saml.review.enabledTitle': 'Sie startet eingeschaltet',
  'wizard.saml.review.enabledBody':
    'Personen Ihrer Organisation können sich anmelden, sobald die Anwendung Sytue ID vertraut. Sie können sie jederzeit in der Liste abschalten.',
  'wizard.saml.toast.saveFailed': 'Die Anwendung wurde nicht hinzugefügt',
  'wizard.saml.fix.badRequest':
    'Sytue ID hat die Daten nicht akzeptiert. Prüfen Sie das Zertifikat: Es muss ein gültiges X.509-Zertifikat sein.',
  'wizard.saml.fix.conflict':
    'Eine Anwendung mit dieser Entity ID ist bereits registriert. Verwenden Sie diese oder prüfen Sie, ob Sie den richtigen Wert kopiert haben.',
  'wizard.saml.fix.forbidden':
    'Sie benötigen die Berechtigung, Anwendungen in dieser Organisation zu verwalten.',
  'wizard.saml.fix.idpDown': 'Sytue ID antwortet nicht. Versuchen Sie es gleich noch einmal.',
  'wizard.saml.fix.generic': 'Etwas ist schiefgelaufen. Versuchen Sie es erneut.',
  'wizard.saml.done.heading': '{name} ist hinzugefügt',
  'wizard.saml.done.fallbackName': 'Die Anwendung',
  'wizard.saml.done.pasteTitle': 'Fügen Sie dies jetzt in der Anwendung ein',
  'wizard.saml.done.pasteBody':
    'Akzeptiert die Anwendung eine Metadaten-URL, genügt das. Andernfalls kopieren Sie die übrigen Werte einzeln. Sie können sie in der Liste erneut ansehen.',
  'wizard.saml.done.nextTitle': 'Nächste Schritte',
  'wizard.saml.done.step1Title': 'Lassen Sie die Anwendung Sytue ID vertrauen',
  'wizard.saml.done.step1Body':
    'Fügen Sie die Metadaten-URL oder die Entity ID, die Anmelde- und die Abmelde-URL in ihre SAML-Einstellungen ein.',
  'wizard.saml.done.step2Title': 'Anmeldung ausprobieren',
  'wizard.saml.done.step2Body':
    'Öffnen Sie die Anwendung in einem privaten Fenster und wählen Sie die Anmeldung per SAML. Schlägt sie fehl, prüfen Sie zuerst die Entity ID und die ACS-URL.',
  'wizard.saml.done.back': 'Zurück zu Single Sign-on',
  'sso.secret.title': 'Kopieren Sie das Geheimnis jetzt',
  'sso.secret.body':
    'Das ist das neue Geheimnis von {name}. Das vorherige gilt nicht mehr: Fügen Sie dieses so bald wie möglich in die Anwendung ein. Wir können es Ihnen nicht erneut zeigen.',
  'sso.secret.label': 'Clientgeheimnis',
  'sso.secret.copyFailed': 'Kopieren nicht möglich',
  'sso.secret.copyFailedHint': 'Markieren Sie es und kopieren Sie es von Hand.',
  'sso.secret.done': 'Ich habe es kopiert',
  'sso.toast.testOk': 'Alles in Ordnung',
  'sso.toast.testOkSaml': 'Die Werte Ihres Anbieters sind gültig.',
  'sso.toast.testOkOidc': 'Ihr Anbieter hat geantwortet.',
  'sso.toast.testOkOidcPkce': 'Ihr Anbieter hat geantwortet (mit PKCE, dem sichersten Modus).',
  'sso.toast.testFailed': 'Wir konnten es nicht prüfen',
  'sso.toast.testBadSaml':
    'Prüfen Sie Entity ID, Anmelde-URL (https) und Zertifikat. Bearbeiten Sie den Anbieter, um sie zu korrigieren.',
  'sso.toast.testBadOidc':
    'Die Adresse des Anbieters liefert keine Konfiguration zurück. Bearbeiten Sie ihn und prüfen Sie die Adresse.',
  'sso.toast.idpDown': 'Sytue ID antwortet gerade nicht. Versuchen Sie es in einer Minute erneut.',
  'sso.toast.providerDeleted': 'Anbieter gelöscht',
  'sso.toast.deleteFailed': 'Löschen nicht möglich',
  'sso.toast.rotateFailed': 'Es konnte kein neues Geheimnis erzeugt werden',
  'sso.toast.rotateFailedHint': '{name} behält das bisherige.',
  'sso.toast.appDeleted': 'Anwendung gelöscht',
  'sso.toast.appDeletedHint': '{name} kann sich nicht mehr mit Sytue anmelden.',

  // --- Benutzerdefinierte Rollen und delegierbare Berechtigungen ------------
  'roles.subtitle':
    'Benutzerdefinierte Rollen mit feingranularen Berechtigungen (delegierte Administration). Weisen Sie sie Personen zu, um einzelne Aufgaben zu delegieren, ohne Vollzugriff zu geben.',
  'roles.offline':
    'Keine Verbindung zu Sytue ID: Rollen können weder geladen noch bearbeitet werden.',
  'roles.searchPlaceholder': 'Rolle suchen',
  'roles.create': 'Rolle anlegen',
  'roles.delete': 'Rolle löschen',
  'roles.permissions': 'Berechtigungen',
  'roles.notDelegable':
    'Die Rollenverwaltung bleibt Eigentum und Administration vorbehalten (nicht delegierbar).',
  'roles.empty.title': 'Noch keine Rollen',
  'roles.empty.description':
    'Legen Sie eine Rolle an (zum Beispiel „Help Desk“), um einzelne Aufgaben zu delegieren, ohne Vollzugriff zu gewähren.',
  'roles.noResults': 'Keine Rolle passt',
  'roles.noResultsHint': 'Versuchen Sie einen anderen Suchbegriff.',
  'roles.openAria': 'Rolle {name} öffnen',
  'roles.noPermissions': 'Keine Berechtigungen',
  'roles.namePlaceholder': 'z. B. Help Desk',
  'roles.fallbackTitle': 'Rolle',
  'roles.saveChanges': 'Änderungen speichern',
  'roles.discard': 'Verwerfen',
  'roles.assigned': 'Zugewiesen',
  'roles.noAssignees': 'Diese Rolle ist noch niemandem zugewiesen.',
  'roles.unassignAria': 'Rolle von {name} entfernen',
  'roles.assignTo': 'Einer Person zuweisen',
  'roles.assignPlaceholder': 'Person der Organisation suchen',
  'roles.noCandidates': 'Niemand ohne diese Rolle passt.',
  'roles.assignHint': 'Tippen Sie, um unter den Personen der Organisation zu suchen.',
  'roles.deleteConfirm':
    'Die Rolle „{name}“ löschen? Sie wird allen Zugewiesenen entzogen, die damit diese Berechtigungen verlieren. Das lässt sich nicht rückgängig machen.',
  'roles.toast.membersFailed': 'Die Zuweisungen konnten nicht geladen werden',
  'roles.toast.created': 'Rolle angelegt',
  'roles.toast.createdHint': '„{name}“ gibt es jetzt.',
  'roles.toast.createFailed': 'Die Rolle konnte nicht angelegt werden',
  'roles.toast.nameTaken': 'Eine Rolle mit diesem Namen gibt es bereits.',
  'roles.toast.checkNameAndPerms': 'Prüfen Sie den Namen und die gewählten Berechtigungen.',
  'roles.toast.checkPerms': 'Prüfen Sie die gewählten Berechtigungen.',
  'roles.toast.updated': 'Rolle aktualisiert',
  'roles.toast.assignFailed': 'Zuweisung nicht möglich',
  'roles.toast.alreadyAssigned': 'Diese Person hat die Rolle bereits.',
  'roles.toast.unassignFailed': 'Die Rolle konnte nicht entzogen werden',
  'roles.toast.deleted': 'Rolle gelöscht',
  'roles.toast.deletedHint': '„{name}“ gibt es nicht mehr.',
  'roles.toast.deleteFailed': 'Die Rolle konnte nicht gelöscht werden',
  'roles.listTitle': 'Rollen der Organisation',
  'roles.listDescription':
    'Öffnen Sie eine Rolle, um ihre Berechtigungen oder ihre Inhaber zu ändern.',
  'roles.wizard.description': 'Drei Fragen: Name, Befugnisse und eine Prüfung vor dem Anlegen.',
  'roles.wizard.step.name': 'Name',
  'roles.wizard.step.permissions': 'Berechtigungen',
  'roles.wizard.step.review': 'Prüfen',
  'roles.wizard.step.done': 'Fertig',
  'roles.wizard.name.heading': 'Wie heißt die Rolle?',
  'roles.wizard.name.description': 'Benennen Sie sie nach der Aufgabe, nicht nach einer Person.',
  'roles.wizard.name.hint':
    'Er muss in der Organisation eindeutig sein. Sie können ihn später ändern.',
  'roles.wizard.permissions.heading': 'Was dürfen Personen mit dieser Rolle tun?',
  'roles.wizard.permissions.description':
    'Gewähren Sie nur das Nötige. Inhaber und Administratoren haben bereits alles.',
  'roles.wizard.permissions.noneTitle': 'Keine Berechtigung gewählt',
  'roles.wizard.permissions.noneBody':
    'Die Rolle kann angelegt werden, erlaubt aber nichts, bis Sie eine Berechtigung hinzufügen.',
  'roles.wizard.review.heading': 'Prüfen Sie die Rolle vor dem Anlegen',
  'roles.wizard.review.description':
    'Niemand erhält diese Berechtigungen, bis Sie die Rolle zuweisen.',
  'roles.wizard.review.noteTitle': 'Danach: zuweisen',
  'roles.wizard.review.noteBody': 'Nach dem Anlegen können Sie sie sofort Personen zuweisen.',
  'roles.wizard.done.heading': 'Rolle angelegt',
  'roles.wizard.done.body':
    'Sie existiert, aber noch niemand hat sie. Weisen Sie sie zu, um ihre Berechtigungen zu vergeben.',
  'roles.wizard.done.assign': 'Personen zuweisen',
  'roles.wizard.done.back': 'Zurück zu den Rollen',
  'perm.usersManage': 'Konten verwalten',
  'perm.usersManageHint': 'Anlegen/Entfernen, Rolle, Kennwort- und MFA-Zurücksetzung, Sitzungen.',
  'perm.usersRead': 'Konten ansehen',
  'perm.usersReadHint': 'Verzeichnis und Sitzungen (nur Lesen).',
  'perm.groupsManage': 'Gruppen verwalten',
  'perm.groupsManageHint': 'Gruppen der Organisation und ihre Mitglieder.',
  'perm.ssoManage': 'SSO verwalten',
  'perm.ssoManageHint': 'Anmeldeanbieter (OIDC/SAML).',
  'perm.accessManage': 'Bedingter Zugriff',
  'perm.accessManageHint': 'Regeln, die bei der Anmeldung geprüft werden.',
  'perm.appsManage': 'Integrationen',
  'perm.appsManageHint': 'Apps von Drittanbietern (ausgehendes SAML/OIDC, DCR).',
  'perm.auditView': 'Überwachung ansehen',
  'perm.auditViewHint': 'Überwachungsprotokoll der Organisation.',
  'perm.billingManage': 'Abrechnung',
  'perm.billingManageHint': 'Abrechnung der Organisation.',

  // --- Privilegierter Zugriff (PIM) -----------------------------------------
  'pim.subtitle':
    'Bedarfsgerechte Rechteerhöhung (PIM). Berechtigte Personen aktivieren eine Rolle für ein begrenztes Zeitfenster, mit Begründung und — falls verlangt — Genehmigung. Berechtigungen gelten nur, solange sie aktiv ist.',
  'pim.offline':
    'Keine Verbindung zu Sytue ID: Privilegierter Zugriff kann weder geladen noch bedient werden.',
  'pim.status.pending': 'Ausstehend',
  'pim.status.active': 'Aktiv',
  'pim.status.revoked': 'Widerrufen',
  'pim.status.denied': 'Abgelehnt',
  'pim.status.expired': 'Abgelaufen',
  'pim.tab.me': 'Mein Zugriff',
  'pim.tab.admin': 'Verwaltung',
  'pim.me.eligibleTitle': 'Rollen, die ich aktivieren kann',
  'pim.me.emptyTitle': 'Sie sind für keine Rolle berechtigt',
  'pim.me.emptyDescription':
    'Sobald die Administration Sie als berechtigt einträgt, können Sie hier Ihre Rechte für ein begrenztes Zeitfenster erhöhen.',
  'pim.me.activationsTitle': 'Meine Aktivierungen',
  'pim.me.noActivations': 'Sie haben noch keine Rolle aktiviert.',
  'pim.requiresApproval': 'Genehmigung nötig',
  'pim.directActivation': 'Direkte Aktivierung',
  'pim.withApproval': 'mit Genehmigung',
  'pim.directActivationShort': 'direkte Aktivierung',
  'pim.maxDuration': 'max. {minutes} Min.',
  'pim.minutes': '{minutes} Min.',
  'pim.minutesLeft': 'noch ~{minutes} Min.',
  'pim.expiresAt': 'Läuft ab {when}',
  'pim.activate': 'Aktivieren',
  'pim.request': 'Beantragen',
  'pim.deactivate': 'Deaktivieren',
  'pim.approve': 'Genehmigen',
  'pim.deny': 'Ablehnen',
  'pim.noJustification': 'ohne Begründung',
  'pim.admin.pendingTitle': 'Offene Anträge',
  'pim.admin.noPending': 'Es warten keine Anträge auf Genehmigung.',
  'pim.admin.activeTitle': 'Derzeit aktiv',
  'pim.admin.noActive': 'Zurzeit ist keine privilegierte Rolle aktiv.',
  'pim.admin.eligibilitiesTitle': 'Berechtigungen',
  'pim.admin.newEligibility': 'Neue Berechtigung',
  'pim.admin.emptyTitle': 'Noch keine Berechtigungen',
  'pim.admin.emptyDescription':
    'Tragen Sie eine Person als berechtigt für eine Rolle ein (zum Beispiel „Help Desk“ oder Administration); sie kann ihre Rechte dann bedarfsgerecht erhöhen, mit oder ohne Genehmigung.',
  'pim.removeEligibilityAria': 'Berechtigung von {user} für {role} entziehen',
  'pim.activateTitle': '„{name}“ aktivieren',
  'pim.activateFallbackTitle': 'Rolle aktivieren',
  'pim.approvalNotice':
    'Diese Rolle erfordert eine Genehmigung: Sie bleibt ausstehend, bis die Administration sie erteilt.',
  'pim.justification': 'Begründung',
  'pim.justificationPlaceholder': 'Grund für die Erhöhung (wird protokolliert)',
  'pim.durationLabel': 'Dauer (Minuten)',
  'pim.durationHelp': 'Höchstens {minutes} Min. für diese Rolle.',
  'pim.newElig.user': 'Person',
  'pim.newElig.selectUser': 'Person auswählen…',
  'pim.newElig.role': 'Rolle',
  'pim.newElig.customRoles': 'Benutzerdefinierte Rollen',
  'pim.newElig.builtinRoles': 'Integrierte Rollen',
  'pim.newElig.builtinAdmin': 'admin (Superuser)',
  'pim.newElig.builtinOwner': 'owner (Superuser)',
  'pim.newElig.maxLabel': 'Höchstdauer (Minuten)',
  'pim.newElig.maxHelp': 'Maximales Zeitfenster jeder Aktivierung (1–1440).',
  'pim.newElig.submit': 'Berechtigung anlegen',
  'pim.wizard.description':
    'Wählen Sie, wer sich zu welcher Rolle und nach welchen Regeln erhöhen darf.',
  'pim.wizard.step.who': 'Wer',
  'pim.wizard.step.role': 'Rolle',
  'pim.wizard.step.rules': 'Regeln',
  'pim.wizard.step.review': 'Prüfen',
  'pim.wizard.step.done': 'Fertig',
  'pim.wizard.who.heading': 'Wer darf sich erhöhen?',
  'pim.wizard.who.description':
    'Berechtigt zu sein gewährt allein nichts: Die Person muss die Rolle bei Bedarf aktivieren.',
  'pim.wizard.who.hint': 'Nur Personen dieser Organisation werden angezeigt.',
  'pim.wizard.role.heading': 'Welche Rolle darf sie aktivieren?',
  'pim.wizard.role.description':
    'Bevorzugen Sie eine benutzerdefinierte Rolle mit nur dem Nötigen.',
  'pim.wizard.role.noCustom':
    'Noch keine benutzerdefinierten Rollen. Sie können sie unter Rollen anlegen.',
  'pim.wizard.role.builtinBody': 'Volle Kontrolle über die Organisation, solange sie aktiv ist.',
  'pim.wizard.role.builtinWarnTitle': 'Das ist eine Superuser-Rolle',
  'pim.wizard.role.builtinWarnBody':
    'Wer sie aktiviert, kann alles ändern, auch andere Administratoren. Erwägen Sie eine Genehmigungspflicht.',
  'pim.wizard.rules.heading': 'Wie darf sie sie aktivieren?',
  'pim.wizard.rules.description':
    'Jede Aktivierung verlangt eine Begründung und läuft von selbst ab.',
  'pim.wizard.rules.directBody': 'Die Rolle ist aktiv, sobald eine Begründung angegeben wird.',
  'pim.wizard.rules.approvalBody': 'Ein Administrator muss jede Anfrage zuerst genehmigen.',
  'pim.wizard.review.activation': 'Aktivierung',
  'pim.wizard.review.heading': 'Prüfen Sie die Berechtigung vor dem Anlegen',
  'pim.wizard.review.description': 'Sie können sie jederzeit aus der Liste entfernen.',
  'pim.wizard.review.noteTitle': 'Alles wird protokolliert',
  'pim.wizard.review.noteBody':
    'Jede Aktivierung wird mit Begründung und Dauer im Audit-Protokoll erfasst.',
  'pim.wizard.done.heading': 'Berechtigung angelegt',
  'pim.wizard.done.bodyDirect': 'Die Person kann die Rolle jetzt unter „Mein Zugriff“ aktivieren.',
  'pim.wizard.done.bodyApproval':
    'Die Person kann die Rolle unter „Mein Zugriff“ anfordern; Anfragen erscheinen hier zur Genehmigung.',
  'pim.wizard.done.back': 'Zurück zum privilegierten Zugriff',
  'pim.toast.requested': 'Antrag gesendet',
  'pim.toast.requestedHint': 'Die Administration muss ihn genehmigen.',
  'pim.toast.activated': 'Rolle aktiviert',
  'pim.toast.activatedHint': 'Gültig für {minutes} Min.',
  'pim.toast.activateFailed': 'Aktivierung nicht möglich',
  'pim.toast.notEligible': 'Sie sind für diese Rolle nicht mehr berechtigt.',
  'pim.toast.checkDuration':
    'Prüfen Sie die Dauer (sie überschreitet das Maximum) und die Begründung.',
  'pim.toast.deactivated': 'Rolle deaktiviert',
  'pim.toast.deactivateFailed': 'Deaktivierung nicht möglich',
  'pim.toast.approved': 'Antrag genehmigt',
  'pim.toast.denied': 'Antrag abgelehnt',
  'pim.toast.decideFailed': 'Konnte nicht abgeschlossen werden',
  'pim.toast.eligCreated': 'Berechtigung angelegt',
  'pim.toast.eligCreateFailed': 'Anlegen nicht möglich',
  'pim.toast.eligDuplicate': 'Diese Person ist für diese Rolle bereits berechtigt.',
  'pim.toast.eligCheckFields': 'Prüfen Sie Person, Rolle und Höchstdauer.',
  'pim.toast.eligRemoved': 'Berechtigung entzogen',
  'pim.toast.eligRemoveFailed': 'Entziehen nicht möglich',

  // --- Gruppen und dynamische Mitgliedschaftsregeln -------------------------
  'groups.subtitle':
    'Gruppen der Organisation in Sytue ID. Sie steuern die gruppenweise Freigabe in Sytue Drive.',
  'groups.offline':
    'Keine Verbindung zu Sytue ID: Es werden Beispieldaten angezeigt. Änderungen werden nicht gespeichert.',
  'groups.searchPlaceholder': 'Gruppe suchen',
  'groups.create': 'Gruppe anlegen',
  'groups.delete': 'Gruppe löschen',
  'groups.fallbackTitle': 'Gruppe',
  'groups.empty.title': 'Noch keine Gruppen',
  'groups.empty.description':
    'Legen Sie eine Gruppe an, um die Personen der Organisation zu ordnen und Ressourcen gruppenweise zu teilen.',
  'groups.noResults': 'Keine Gruppe passt',
  'groups.openAria': 'Gruppe {name} öffnen',
  'groups.dynamic': 'Dynamisch',
  'groups.noDescription': 'Ohne Beschreibung',
  'groups.description': 'Beschreibung',
  'groups.namePlaceholder': 'z. B. Entwicklung',
  'groups.wizard.step.type': 'Art',
  'groups.wizard.step.name': 'Name',
  'groups.wizard.step.members': 'Mitglieder',
  'groups.wizard.step.rule': 'Regel',
  'groups.wizard.step.preview': 'Wer dazugehört',
  'groups.wizard.step.review': 'Prüfen',
  'groups.wizard.step.done': 'Fertig',
  'groups.wizard.type.heading': 'Wie kommen Personen in diese Gruppe?',
  'groups.wizard.type.description':
    'Wählen Sie, wie die Mitgliedschaft gepflegt wird. Eine manuelle Gruppe lässt sich später in eine dynamische umwandeln.',
  'groups.wizard.type.label': 'Gruppenart',
  'groups.wizard.type.manual': 'Ich wähle die Personen aus',
  'groups.wizard.type.manualBody':
    'Sie fügen Mitglieder von Hand hinzu und entfernen sie. Passt zu Projektteams und Gremien.',
  'groups.wizard.type.dynamic': 'Sie kommen automatisch anhand ihrer Daten hinein',
  'groups.wizard.type.dynamicBody':
    'Eine Regel über Abteilung, Position, Standort, E-Mail oder Name entscheidet, wer dazugehört, und Sytue ID hält sie aktuell.',
  'groups.wizard.name.heading': 'Wie heißt die Gruppe?',
  'groups.wizard.name.description':
    'Diesen Namen sieht man beim Teilen von Dateien oder beim Vergeben von Zugriffen.',
  'groups.wizard.name.hint': 'Er muss in der Organisation eindeutig sein.',
  'groups.wizard.name.descHint': 'Eine Zeile dazu, wofür die Gruppe da ist.',
  'groups.wizard.members.heading': 'Wer gehört zur Gruppe?',
  'groups.wizard.members.description':
    'Suchen Sie im Verzeichnis und fügen Sie Personen hinzu. Sie können die Gruppe leer lassen und sie später ergänzen.',
  'groups.wizard.members.candidates': 'Personen, die Sie hinzufügen können',
  'groups.wizard.members.addAria': '{name} hinzufügen',
  'groups.wizard.members.removeAria': '{name} entfernen',
  'groups.wizard.members.chosen': {
    one: '{count} Person ausgewählt',
    other: '{count} Personen ausgewählt',
  },
  'groups.wizard.members.optional': 'Noch niemand ausgewählt. Die Gruppe kann leer beginnen.',
  'groups.wizard.rule.heading': 'Wer soll dazugehören?',
  'groups.wizard.rule.incomplete':
    'Jede Bedingung braucht einen Wert, bevor Sie sehen, wer dazugehört.',
  'groups.wizard.rule.previewNext': 'Zeigen, wer dazugehört',
  'groups.wizard.preview.heading': 'Diese Personen würden dazugehören',
  'groups.wizard.preview.description':
    'Es wurde noch nichts angelegt. Wenn es nicht passt, gehen Sie zurück und passen Sie es an.',
  'groups.wizard.preview.count': {
    one: '{count} Person würde dazugehören:',
    other: '{count} Personen würden dazugehören:',
  },
  'groups.wizard.preview.more': { one: '…und {count} weitere.', other: '…und {count} weitere.' },
  'groups.wizard.preview.failed': 'Es ließ sich nicht prüfen, wer dazugehören würde',
  'groups.wizard.preview.nobodyManual': 'Sie haben niemanden ausgewählt',
  'groups.wizard.preview.nobodyManualBody':
    'Die Gruppe wird leer angelegt; Mitglieder können Sie in ihrer Detailansicht hinzufügen.',
  'groups.wizard.preview.nobodyRuleBody':
    'Die Gruppe wird leer angelegt und füllt sich, sobald die Daten von jemandem passen.',
  'groups.wizard.review.heading': 'Vor dem Anlegen prüfen',
  'groups.wizard.review.description': 'Die Gruppe wird erst angelegt, wenn Sie bestätigen.',
  'groups.wizard.review.type': 'Art',
  'groups.wizard.review.manual': 'Manuell',
  'groups.wizard.review.rule': 'Die Regel in einem Satz',
  'groups.wizard.done.heading': 'Gruppe angelegt',
  'groups.wizard.done.open': 'Gruppe öffnen',
  'groups.wizard.done.another': 'Weitere anlegen',
  'groups.wizard.done.someFailed': {
    one: '{count} Person konnte nicht hinzugefügt werden',
    other: '{count} Personen konnten nicht hinzugefügt werden',
  },
  'groups.wizard.done.someFailedBody': 'Fügen Sie sie in der Detailansicht der Gruppe hinzu.',
  'groups.sentence.rule': 'Personen gehören dazu, wenn {clauses}.',
  'groups.sentence.empty': 'Die Regel hat noch keine Bedingung mit Wert.',
  'groups.sentence.quoted': '„{value}“',
  'groups.sentence.attr.department': 'ihre Abteilung',
  'groups.sentence.attr.title': 'ihre Position',
  'groups.sentence.attr.location': 'ihr Standort',
  'groups.sentence.attr.email': 'ihre E-Mail',
  'groups.sentence.attr.name': 'ihr Name',
  'groups.sentence.op.eq': '{attr} {value} ist',
  'groups.sentence.op.ne': '{attr} nicht {value} ist',
  'groups.sentence.op.contains': '{attr} {value} enthält',
  'groups.sentence.op.startsWith': '{attr} mit {value} beginnt',
  'groups.sentence.op.in': '{attr} {value} ist',
  'groups.dynamicHelp':
    'Die Mitgliedschaft ergibt sich aus den Attributen jedes Kontos (Abteilung, Position, Standort…). Mitglieder werden nicht von Hand hinzugefügt.',
  'groups.ruleMembership': 'Mitgliedschaft per Regel',
  'groups.ruleMembershipHelp':
    'Die Mitgliedschaft berechnet diese Regel aus den Attributen jedes Kontos.',
  'groups.convertSwitch': 'In eine dynamische Gruppe umwandeln (Mitgliedschaft per Regel)',
  'groups.convertWarning':
    'Beim Speichern der Regel wird diese Gruppe dynamisch, und ihre aktuellen Mitglieder werden durch die von der Regel bestimmten ersetzt.',
  'groups.saveRule': 'Regel speichern',
  'groups.convert': 'In dynamisch umwandeln',
  'groups.recompute': 'Jetzt neu berechnen',
  'groups.recomputeAll': 'Alle neu berechnen',
  'groups.recomputeHelp':
    'Die Mitgliedschaft aktualisiert sich selbst, sobald sich Kontoattribute ändern (auch bei der SCIM-Synchronisierung aus Ihrem Verzeichnis). Berechnen Sie neu, wenn Sie sie sofort prüfen möchten.',
  'groups.members': 'Mitglieder',
  'groups.computedMembers': 'Berechnete Mitglieder',
  'groups.noMembers': 'Die Gruppe hat noch keine Mitglieder.',
  'groups.noRuleMatches': 'Noch erfüllt niemand die Regel.',
  'groups.removeMemberAria': '{name} aus der Gruppe entfernen',
  'groups.addMember': 'Mitglied hinzufügen',
  'groups.deleteConfirm':
    'Die Gruppe „{name}“ löschen? Alle Mitglieder werden entfernt und die zugehörige gruppenweise Freigabe geht verloren. Das lässt sich nicht rückgängig machen.',
  'groups.rule.include': 'Einschließen, wer erfüllt',
  'groups.rule.matchAll': 'ALLE Bedingungen',
  'groups.rule.matchAny': 'IRGENDEINE Bedingung',
  'groups.rule.attribute': 'Attribut',
  'groups.rule.operator': 'Operator',
  'groups.rule.value': 'Wert',
  'groups.rule.valueListHint': 'Wert1, Wert2, …',
  'groups.rule.removeCondition': 'Bedingung entfernen',
  'groups.rule.addCondition': 'Bedingung hinzufügen',
  'groups.rule.preview': 'Mitglieder vorab ansehen',
  'groups.rule.previewNone': 'Niemand passt.',
  'groups.rule.previewCount': {
    one: '{count} Person würde passen.',
    other: '{count} Personen würden passen.',
  },
  'groups.toast.membersFailed': 'Die Mitglieder konnten nicht geladen werden',
  'groups.toast.sampleData': 'Keine Verbindung zu Sytue ID: Es werden Beispieldaten angezeigt.',
  'groups.toast.previewFailed': 'Vorschau nicht möglich',
  'groups.toast.previewFailedHint': 'Prüfen Sie, ob jede Bedingung einen Wert hat.',
  'groups.toast.created': 'Gruppe angelegt',
  'groups.toast.dynamicCreated': 'Dynamische Gruppe angelegt',
  'groups.toast.createdHint': '„{name}“ gibt es jetzt.',
  'groups.toast.createFailed': 'Die Gruppe konnte nicht angelegt werden',
  'groups.toast.nameTaken': 'Eine Gruppe mit diesem Namen gibt es bereits.',
  'groups.toast.checkName': 'Prüfen Sie den Namen und versuchen Sie es erneut.',
  'groups.toast.updated': 'Gruppe aktualisiert',
  'groups.toast.alreadyUpToDate': 'Die Mitgliedschaft war bereits aktuell',
  'groups.toast.recomputed': 'Mitgliedschaft neu berechnet',
  'groups.toast.recomputedSame': {
    one: '{count} Mitglied laut Regel.',
    other: '{count} Mitglieder laut Regel.',
  },
  'groups.toast.recomputedAdded': { one: '{count} hinzugefügt', other: '{count} hinzugefügt' },
  'groups.toast.recomputedRemoved': { one: '{count} entfernt', other: '{count} entfernt' },
  'groups.toast.recomputedAllGroups': {
    one: '{count} dynamische Gruppe',
    other: '{count} dynamische Gruppen',
  },
  'groups.toast.recomputeFailed': 'Neuberechnung nicht möglich',
  'groups.toast.ruleSaved': 'Regel gespeichert',
  'groups.toast.ruleSavedHint': 'Mitgliedschaft neu berechnet.',
  'groups.toast.ruleSaveFailed': 'Die Regel konnte nicht gespeichert werden',
  'groups.toast.ruleInvalid': 'Die Regel ist ungültig: Prüfen Sie Bedingungen und Werte.',
  'groups.toast.addFailed': 'Hinzufügen nicht möglich',
  'groups.toast.alreadyMember': 'Diese Person ist bereits Mitglied.',
  'groups.toast.removeMemberFailed': 'Das Mitglied konnte nicht entfernt werden',
  'groups.toast.deleted': 'Gruppe gelöscht',
  'groups.toast.deletedHint': '„{name}“ gibt es nicht mehr.',
  'groups.toast.deleteFailed': 'Die Gruppe konnte nicht gelöscht werden',
  'rule.attr.department': 'Abteilung',
  'rule.attr.title': 'Position',
  'rule.attr.location': 'Standort',
  'rule.attr.email': 'E-Mail',
  'rule.attr.name': 'Name',
  'rule.op.eq': 'ist gleich',
  'rule.op.ne': 'ist nicht',
  'rule.op.contains': 'enthält',
  'rule.op.startsWith': 'beginnt mit',
  'rule.op.in': 'ist in (Liste)',

  // --- Governance (Egress-Richtlinie) ---------------------------------------
  'gov.subtitle':
    'Steuern Sie, was Ihre Integrationen nach außen senden dürfen. Jeder Aufruf an einen Drittdienst läuft hierüber, wird protokolliert und lässt sich nicht umgehen.',
  'gov.offlineTitle': 'Das Integrations-Gateway ist nicht erreichbar',
  'gov.offlineBody':
    'Weder die Regeln noch die Protokolle lassen sich derzeit laden oder bearbeiten. Versuchen Sie es in einigen Minuten erneut.',
  'gov.tab.rules': 'Regeln',
  'gov.tab.egress': 'Egress-Protokoll',
  'gov.tab.decisions': 'Entscheidungen',
  'gov.badge.block': 'Sperrt',
  'gov.badge.warn': 'Warnt',
  'gov.badge.allow': 'Lässt durch',
  'gov.act.warn': 'Durchlassen, aber Sie benachrichtigen',
  'gov.act.warnBody':
    'Der Aufruf geht trotzdem hinaus und die Integration läuft weiter, wird aber unter „Entscheidungen“ vermerkt. So probieren Sie eine Regel aus, bevor Sie etwas abschneiden.',
  'gov.act.warnBadge': 'Der sicherste Einstieg',
  'gov.act.block': 'Aufruf sperren',
  'gov.act.blockBody':
    'Der Aufruf verlässt Sytue nicht. Die Integration erhält einen Fehler und diese Funktion stellt den Dienst ein. Nutzen Sie das, wenn diese Daten niemals hinausgehen dürfen.',
  'gov.act.allow': 'Einfach durchlassen',
  'gov.act.allowBody':
    'Der Aufruf geht normal hinaus und es wird keine Entscheidung vermerkt. Das dient als Ausnahme zu einer strengeren Regel.',
  'gov.field.host': 'Die aufgerufene Adresse',
  'gov.field.hostHelp':
    'Die Domain des Dienstes, zum Beispiel api.salesforce.com. Beginnt sie mit einem Punkt (.salesforce.com), sind alle Subdomains eingeschlossen.',
  'gov.field.family': 'Die Integration',
  'gov.field.familyHelp':
    'Der Schlüssel der Vorlage, mit der Sie den Dienst verbunden haben. Nutzen Sie ihn, wenn die konkrete Domain egal ist.',
  'gov.field.method': 'Die Art des Aufrufs',
  'gov.field.methodHelp':
    'GET liest nur; POST, PUT, PATCH und DELETE schreiben oder löschen. Leer lassen für alle.',
  'gov.field.path': 'Der Teil der API',
  'gov.field.pathHelp':
    'Der Anfang des Pfads, falls Sie nur einen Teil des Dienstes meinen. Leer lassen für die gesamte API.',
  'gov.field.body': 'Ein Text im Gesendeten',
  'gov.field.bodyHelp':
    'Für Datenabflüsse: Die Regel greift, wenn der gesendete Inhalt dieses Wort enthält. Das lässt sich nur bei kleinen Sendungen prüfen — verwenden Sie es also nicht als einzige Bedingung.',
  'gov.cond.any': 'Jeder Egress',
  'gov.cond.all': 'alle Aufrufe an Dritte, ohne Ausnahme',
  'gov.cond.calls': 'die Aufrufe {what}',
  'gov.cond.subdomain': 'an jede Subdomain von {host}',
  'gov.cond.host': 'an {host}',
  'gov.cond.family': 'der Integration {family}',
  'gov.cond.method': 'mit Methode {method}',
  'gov.cond.path': 'deren Pfad mit {path} beginnt',
  'gov.cond.body': 'die „{text}“ im Inhalt senden',
  'gov.suggest.block': '{what} sperren',
  'gov.suggest.warn': 'Bei {what} warnen',
  'gov.suggest.allow': '{what} erlauben',
  'gov.impact.allowTitle': 'Diese Regel kann nichts abschneiden',
  'gov.impact.allowBody':
    'Regeln, die durchlassen, brechen nie eine Integration: Sie bilden nur eine Ausnahme zu einer strengeren Regel.',
  'gov.impact.wideTitle': 'Diese Regel würde ALLE Ihre Integrationen abschneiden',
  'gov.impact.wideBody':
    'Ohne Bedingung erfasst die Regel jeden Aufruf an Dritte: Daten würden nicht mehr synchronisiert und die Anmeldung an verbundenen Apps würde fehlschlagen. Gehen Sie zurück zum ersten Schritt und grenzen Sie mindestens die aufgerufene Adresse ein.',
  'gov.impact.unknownTitle': 'Wir können die Auswirkung nicht abschätzen',
  'gov.impact.unknownBody':
    'Das Egress-Protokoll ist leer, daher wissen wir nicht, welche Integrationen betroffen wären. Im Zweifel legen Sie die Regel als Warnung an und beobachten Sie sie einige Tage, bevor Sie sperren.',
  'gov.impact.noneTitle': 'Nichts, was heute läuft, wäre betroffen',
  'gov.impact.noneBody': {
    one: '{count} protokollierter Aufruf, und er passt nicht zu dieser Regel.',
    other: 'Keiner der letzten {count} protokollierten Aufrufe passt zu dieser Regel.',
  },
  'gov.impact.blockTitle': {
    one: 'Diese Regel würde genutzten Verkehr abschneiden ({matched} von {count} Aufruf)',
    other:
      'Diese Regel würde genutzten Verkehr abschneiden ({matched} der letzten {count} Aufrufe)',
  },
  'gov.impact.warnTitle': {
    one: 'Diese Regel würde {matched} von {count} Aufruf markieren',
    other: 'Diese Regel würde {matched} der letzten {count} Aufrufe markieren',
  },
  'gov.impact.blockBody':
    'Gesperrt worden wären: {hosts}. Gehört einer davon zu einer genutzten Integration, stellt diese Funktion beim Speichern den Dienst ein. Legen Sie sie zuerst als Warnung an, wenn Sie es prüfen möchten, ohne etwas zu brechen.',
  'gov.impact.warnBody':
    'Markiert worden wären: {hosts}. Gehört einer davon zu einer genutzten Integration, stellt diese Funktion beim Speichern den Dienst ein.',
  'gov.impact.upperBound':
    'Die Zahl ist eine Obergrenze: Pfad und Inhalt lassen sich aus dem Protokoll nicht prüfen.',
  'gov.step.traffic': 'Welcher Verkehr',
  'gov.step.trafficHeading': 'Welche Aufrufe soll sie betreffen?',
  'gov.step.trafficDescription':
    'Füllen Sie nur aus, was Sie brauchen: Jedes leere Feld ist ein Platzhalter. Üblich ist, nach der aufgerufenen Adresse einzugrenzen.',
  'gov.step.wideTitle': 'Ohne Bedingungen betrifft sie alles',
  'gov.step.wideBody':
    'So wie sie ist, erfasst die Regel alle Aufrufe an Dritte in der gesamten Organisation. Das will man bei einer allgemeinen Warnregel, aber selten bei einer Sperrregel.',
  'gov.step.willMatch': 'Diese Regel prüft',
  'gov.step.action': 'Was tun',
  'gov.step.actionHeading': 'Was soll mit diesen Aufrufen geschehen?',
  'gov.step.actionDescription': 'Wählen Sie nach der Folge, nicht nach dem technischen Namen.',
  'gov.step.orderNote':
    'Regeln werden der Reihe nach geprüft. Eine weiter oben stehende „Durchlassen“-Regel wirkt als Ausnahme zu den folgenden.',
  'gov.step.review': 'Zusammenfassung',
  'gov.step.reviewNew': 'Regel prüfen und speichern',
  'gov.step.reviewEdit': 'Änderungen prüfen',
  'gov.step.reviewDescription':
    'Wir prüfen anhand des jüngsten Protokolls, welchen echten Verkehr diese Regel treffen würde.',
  'gov.step.done': 'Fertig',
  'gov.step.savedChanges': 'Änderungen gespeichert',
  'gov.review.affects': 'Was sie betrifft',
  'gov.review.happens': 'Was passiert',
  'gov.review.willApply': 'Gilt, sobald Sie speichern',
  'gov.review.savedOff': 'Gespeichert, aber nicht angewendet',
  'gov.createRule': 'Regel anlegen',
  'gov.newRuleTitle': 'Neue Verkehrsregel',
  'gov.wizardDescription':
    'Zwei Fragen und eine Zusammenfassung. Vor dem Speichern sagen wir Ihnen, ob die Regel Aufrufe abschneiden würde, die gerade stattfinden.',
  'gov.ruleName': 'Name der Regel',
  'gov.ruleNameHint':
    'So sehen Sie sie in der Liste. Lassen Sie das Feld leer, nennen wir sie „{suggested}“.',
  'gov.applyNow': 'Regel sofort anwenden',
  'gov.applyNowOn': 'Sie wird ab dem nächsten Aufruf an Dritte ausgewertet.',
  'gov.applyNowOff':
    'Sie wird ausgeschaltet gespeichert: Sie können sie jetzt vorbereiten und später aus der Liste einschalten.',
  'gov.done.on': 'Sie wird bereits bei jedem Aufruf an Dritte ausgewertet: {what}.',
  'gov.done.off':
    'Sie ist gespeichert, aber ausgeschaltet: Schalten Sie sie aus der Liste ein, wann Sie möchten.',
  'gov.done.checkTitle': 'Prüfen Sie es, bevor Sie gehen',
  'gov.done.checkBodyBlock':
    'Öffnen Sie später den Reiter „Entscheidungen“: Dort sehen Sie jeden Aufruf, den die Regel gesperrt hat. Taucht eine Integration auf, die weiterlaufen sollte, schalten Sie die Regel aus der Liste ab und grenzen Sie die Bedingung ein.',
  'gov.done.checkBodyWarn':
    'Öffnen Sie später den Reiter „Entscheidungen“: Dort sehen Sie jeden Aufruf, den die Regel markiert hat. Taucht eine Integration auf, die weiterlaufen sollte, schalten Sie die Regel aus der Liste ab und grenzen Sie die Bedingung ein.',
  'gov.done.back': 'Zurück zu den Regeln',
  'gov.rules.title': 'Regeln für ausgehenden Verkehr',
  'gov.rules.description':
    'Sie werden bei jedem Aufruf, den eine Integration an einen externen Dienst macht, von oben nach unten geprüft. Ohne Regeln geht alles hinaus (und wird trotzdem protokolliert).',
  'gov.rules.emptyDescription':
    'Ohne Regeln kann jede verbundene Integration aufrufen, wohin sie will. Die Regel, mit der die meisten anfangen: warnen, wenn etwas nach außen geht, um den echten Verkehr zu sehen, bevor etwas gesperrt wird.',
  'gov.rules.emptyAction': 'Erste Regel anlegen',
  'gov.col.action': 'Aktion',
  'gov.col.rule': 'Regel',
  'gov.col.enabled': 'Aktiv',
  'gov.col.site': 'Adresse',
  'gov.col.call': 'Aufruf',
  'gov.col.response': 'Antwort',
  'gov.col.took': 'Dauer',
  'gov.col.decision': 'Entscheidung',
  'gov.col.destination': 'Ziel',
  'gov.toggleAria': 'Regel {name} anwenden',
  'gov.toast.toggleFailed': 'Der Status konnte nicht geändert werden',
  'gov.toast.badCondition':
    'Das Gateway hat einen Wert abgelehnt. Prüfen Sie die Bedingungen im ersten Schritt.',
  'gov.toast.forbidden':
    'Ihr Konto hat keine Berechtigung, die Regeln dieser Organisation zu ändern.',
  'gov.toast.gatewayDown':
    'Das Gateway antwortet gerade nicht. Versuchen Sie es in einer Minute erneut.',
  'gov.toast.created': 'Regel angelegt',
  'gov.delete.intro': '{name} wird gelöscht.',
  'gov.delete.afterTitle': 'Ab diesem Moment',
  'gov.delete.afterBlock':
    'Der Verkehr, den diese Regel gesperrt hat, verlässt Sytue wieder ganz normal. Wenn Sie sie nur pausieren möchten, schalten Sie sie in der Liste ab, statt sie zu löschen: So bleibt die Bedingung erhalten.',
  'gov.delete.afterWarn':
    'Dieser Verkehr wird nicht mehr unter „Entscheidungen“ vermerkt. Bereits Protokolliertes bleibt erhalten.',
  'gov.delete.confirm': 'Regel löschen',
  'gov.networkError': 'Netzwerkfehler',
  'gov.egress.title': 'Egress-Protokoll',
  'gov.egress.description':
    'Jeder Aufruf, den eine Integration an einen externen Dienst gemacht hat: wohin, wann und wie er beantwortet wurde. Nur Metadaten, niemals Inhalte oder Anmeldeinformationen.',
  'gov.egress.offline':
    'Keine Verbindung zum Gateway: Das Egress-Protokoll kann nicht geladen werden.',
  'gov.egress.loadFailed':
    'Das Protokoll konnte nicht geladen werden. Passen Sie die Filter an und versuchen Sie es erneut.',
  'gov.egress.emptyTitle': 'Noch nichts protokolliert',
  'gov.egress.emptyDescription':
    'Für diesen Filter gibt es noch keine Aufrufe an Dritte. Sobald eine Integration ins Netz geht, erscheint sie hier.',
  'gov.exportCsv': 'CSV exportieren',
  'gov.filterHost': 'Zieladresse',
  'gov.filterHostAria': 'Nach Zieladresse filtern',
  'gov.filterStatusAria': 'Nach HTTP-Antwortcode filtern',
  'gov.applyFilters': 'Filter anwenden',
  'gov.decisions.title': 'Was Ihre Regeln getan haben',
  'gov.decisions.description':
    'Jedes Mal, wenn eine Regel einen Aufruf sperrt oder markiert, landet er hier. Eine Sperre hinterlässt keine Spur im Egress-Protokoll (der Aufruf ging nie hinaus): Das hier ist ihr einziger Nachweis.',
  'gov.decisions.filterAria': 'Nach Art der Entscheidung filtern',
  'gov.decisions.onlyBlocks': 'Nur Sperren',
  'gov.decisions.onlyWarnings': 'Nur Warnungen',
  'gov.decisions.offline':
    'Keine Verbindung zum Gateway: Die Entscheidungen können nicht geladen werden.',
  'gov.decisions.loadFailed':
    'Die Entscheidungen konnten nicht geladen werden. Versuchen Sie es in einigen Sekunden erneut.',
  'gov.decisions.emptyTitle': 'Noch hat keine Regel gegriffen',
  'gov.decisions.emptyDescription':
    'Es wurde nichts gesperrt oder markiert. Sobald eine Regel auf einen Aufruf wirkt, sehen Sie ihn hier mit Datum und Ziel.',
  'gov.decision.blocked': 'Gesperrt',
  'gov.decision.warned': 'Markiert',

  // --- Compliance (Beweissicherung + eDiscovery) ----------------------------
  'comp.subtitle':
    'Bewahren Sie E-Mails und Dateien einer Person für die Dauer eines Falls auf und durchsuchen oder laden Sie deren Inhalte herunter, wenn das Gesetz es verlangt. Das ist Zugriff auf fremde Daten: Alles, was Sie hier tun, wird unter Ihrem Namen protokolliert.',
  'comp.tab.holds': 'Beweissicherungen',
  'comp.service.mail': 'E-Mail',
  'comp.service.drive': 'Dateien',
  'comp.service.notes': 'Notepads',
  'comp.noun.mail': 'die E-Mails',
  'comp.noun.drive': 'die Dateien',
  'comp.noun.notes': 'ihre Notizbücher',
  'comp.offline.all': 'E-Mail, Dateien oder Notepads sind nicht erreichbar',
  'comp.offline.one': '{service} ist nicht erreichbar',
  'comp.offline.body':
    'Was angezeigt wird, kann unvollständig sein, und Aktionen für diesen Dienst schlagen fehl. Versuchen Sie es in einigen Minuten erneut.',
  'comp.scope.title': 'Was aufbewahrt wird',
  'comp.scope.help':
    'Was Sie hier nicht auswählen, wird weiterhin ganz normal gelöscht. Im Zweifel also lieber mehr aufbewahren: Das Aufheben geht sofort, das Wiederherstellen von Gelöschtem nicht.',
  'comp.scope.usual': 'Der übliche Fall',
  'comp.scope.bothLabel': 'Ihre E-Mails und ihre Dateien',
  'comp.scope.bothShort': 'E-Mail und Dateien',
  'comp.scope.bothNoun': 'ihre E-Mails und ihre Dateien',
  'comp.scope.bothBody':
    'Der Normalfall im Rechtsstreit: Nichts, was dieses Konto löscht, verschwindet wirklich — weder im Postfach noch in Drive.',
  'comp.scope.mailLabel': 'Nur ihre E-Mails',
  'comp.scope.mailShort': 'E-Mail',
  'comp.scope.mailNoun': 'ihre E-Mails',
  'comp.scope.mailBody':
    'Das Postfach wird aufbewahrt. Drive-Dateien werden weiterhin wie gewohnt gelöscht, auch die bereits im Papierkorb.',
  'comp.scope.driveLabel': 'Nur ihre Dateien',
  'comp.scope.driveShort': 'Dateien',
  'comp.scope.driveNoun': 'ihre Dateien',
  'comp.scope.driveBody':
    'Die Drive-Dateien werden aufbewahrt. E-Mails werden weiterhin wie gewohnt gelöscht, auch das bereits im Papierkorb.',
  'comp.scope.notesLabel': 'Nur ihre Notizbücher',
  'comp.scope.notesShort': 'Notepads',
  'comp.scope.notesNoun': 'ihre Notizbücher',
  'comp.scope.notesBody':
    'Notepads-Notizbücher werden aufbewahrt. E-Mail und Drive-Dateien werden wie gewohnt weiter gelöscht, auch was bereits im Papierkorb liegt.',
  'comp.scope.offlineTitle': '{services} antwortet nicht',
  'comp.scope.offlineBody':
    'Dieser Teil der Beweissicherung schlägt fehl. Sie können sie trotzdem anlegen (was antwortet, wird aufbewahrt) und später für den Rest wiederholen.',
  'comp.subject.wholeOrg': 'Die gesamte Organisation',
  'comp.subject.wholeOrgInline': 'Ihre gesamte Organisation',
  'comp.subject.thatPerson': 'diese Person',
  'comp.subject.notChosen': 'Nicht gewählt',
  'comp.sentence': '{what} von {subject} wird aufbewahrt, bis Sie die Sicherung aufheben.',
  'comp.step.who': 'Wen',
  'comp.step.whoHeading': 'Wessen Daten müssen aufbewahrt werden?',
  'comp.step.whoDescription':
    'Entscheiden Sie zuerst, welches Konto betroffen ist und was davon aufbewahrt wird.',
  'comp.who.person': 'Eine Person',
  'comp.who.personBody':
    'Nur dieses Konto wird aufbewahrt. Das ist der Normalfall, wenn der Fall eine bestimmte Person betrifft.',
  'comp.who.orgBody':
    'Alle Konten werden aufbewahrt. Nur verwenden, wenn der Fall das gesamte Unternehmen betrifft: Solange sie aktiv ist, wird nichts endgültig gelöscht und der Speicherbedarf wächst weiter.',
  'comp.who.selectFromDirectory': 'Person aus dem Verzeichnis wählen…',
  'comp.who.thisAccount': 'dieses Konto',
  'comp.who.willPreserve': 'Die Daten von {email} werden aufbewahrt.',
  'comp.who.pickHint':
    'Wählen Sie sie aus dem Verzeichnis: Die Sicherung hängt an ihrer Identität, nicht an ihrer E-Mail-Adresse, und gilt daher auch nach einer Namensänderung weiter.',
  'comp.step.impact': 'Was das bedeutet',
  'comp.step.impactHeading': 'Das ändert sich, solange sie aktiv ist',
  'comp.step.impactDescription':
    'Noch wird nichts davon angewendet. Lesen Sie es und fahren Sie fort, wenn es das ist, was Sie möchten.',
  'comp.impact.noDeleteTitle': 'Nichts wird wirklich gelöscht',
  'comp.impact.noDeleteBody':
    'Solange sie aktiv ist, können weder {subject} noch Sie noch andere Konten mit Administrationsrechten {what} endgültig löschen. Die Person kann weiter löschen, was sie möchte: Es wird eine Kopie aufbewahrt, die nur über eDiscovery sichtbar ist.',
  'comp.impact.silentTitle': 'Die Person merkt nichts davon',
  'comp.impact.silentBody':
    'Ihr Konto funktioniert genau wie bisher und zeigt keinen Hinweis. Das verlangen Verfahren in der Regel: Niemand soll wissen, dass aufbewahrt wird.',
  'comp.impact.auditedTitle': 'Es wird unter Ihrem Namen protokolliert',
  'comp.impact.auditedBody':
    'Wer sie anlegt, wann und warum, wird festgehalten. Dieser Eintrag belegt, dass Sie rechtzeitig gesichert haben — der Grund zählt also.',
  'comp.impact.releaseTitle': 'Sie wird nach Abschluss des Falls aufgehoben',
  'comp.impact.releaseBody':
    'Sie heben sie aus der Liste auf und das normale Löschen greift wieder. Was im Papierkorb lag, kann dann endgültig entfernt werden.',
  'comp.impact.orgWideTitle': 'Sie sichern gleich die gesamte Organisation',
  'comp.impact.orgWideBody':
    'Kein Konto kann etwas endgültig löschen, solange die Sicherung aktiv ist, und der belegte Speicher kann nur wachsen. Betrifft der Fall bestimmte Personen, gehen Sie zurück und wählen Sie diese: günstiger und leichter zu begründen.',
  'comp.impact.whatForTitle': 'Wozu eine Beweissicherung dient',
  'comp.impact.whatForBody':
    'Für Rechtsstreitigkeiten, interne Untersuchungen und behördliche Anforderungen: Sie friert Beweise ein, bevor jemand sie löscht. Sie ist weder eine Datensicherung noch eine Archivierung.',
  'comp.reason.label': 'Grund',
  'comp.reason.required': 'Schreiben Sie, warum gesichert wird: Das sieht die Überwachung.',
  'comp.reason.placeholder':
    'Arbeitsrechtliche Klage einer ehemaligen Beschäftigten, Beschluss Gericht Nr. 4',
  'comp.reason.ok': 'Wird wortwörtlich im Überwachungsprotokoll gespeichert.',
  'comp.reason.hint':
    'Wird zum Fortfahren benötigt. Beschreiben Sie den Fall, nicht die Aktion: „Sicherung“ sagt niemandem etwas.',
  'comp.step.reasonHeading': 'Warum wird gesichert?',
  'comp.step.reasonDescription':
    'Es ist das Erste, was in zwei Jahren jemand liest, der den Fall prüft — Sie eingeschlossen. Ein konkreter Satz genügt.',
  'comp.case.label': 'Fallnummer',
  'comp.case.none': 'Ohne Fallnummer',
  'comp.case.hint':
    'Optional. Die Kennung aus Ihrer Fallverwaltung: Sie bündelt mehrere Sicherungen desselben Vorgangs und kennzeichnet die eDiscovery-Exporte.',
  'comp.tipTitle': 'Tipp',
  'comp.tipBody':
    'Betrifft der Fall mehrere Personen, legen Sie je Person eine Sicherung mit derselben Fallnummer an: So können Sie sie einzeln aufheben, sobald der jeweilige Teil abgeschlossen ist.',
  'comp.review.who': 'Wen es betrifft',
  'comp.review.starts': 'Wann es beginnt',
  'comp.review.startsNow': 'Sobald Sie sie anlegen',
  'comp.review.sentenceTitle': 'Die Sicherung in einem Satz',
  'comp.review.immediateTitle': 'Gilt sofort und wird protokolliert',
  'comp.review.immediateBody':
    'Ab dem Anlegen kann nichts von {what} endgültig gelöscht werden. Die Aktion wird mit Ihrem Namen, dem Datum und dem Grund protokolliert.',
  'comp.step.reviewHeading': 'Sicherung prüfen und anlegen',
  'comp.step.reviewDescription':
    'Das werden wir aufbewahren. Sie können vor dem Anlegen alles ändern.',
  'comp.create': 'Sicherung anlegen',
  'comp.newHold': 'Neue Beweissicherung',
  'comp.newHoldShort': 'Neue Sicherung',
  'comp.wizardDescription':
    'Drei Fragen und eine Zusammenfassung. Vor dem Anlegen sagen wir Ihnen genau, was sich nicht mehr löschen lässt.',
  'comp.done.heading': 'Sicherung aktiv',
  'comp.done.rejectedTitle': '{services} hat sie nicht angenommen',
  'comp.done.rejectedBody':
    'Dieser Teil ist NICHT gesichert. Sobald der Dienst wieder da ist, legen Sie eine weitere Sicherung mit demselben Grund und derselben Fallnummer nur für {services} an.',
  'comp.done.nextTitle': 'Was üblicherweise als Nächstes kommt',
  'comp.done.nextSearch':
    'Suchen Sie die Inhalte des Falls über den Reiter eDiscovery: Die Sicherung garantiert, dass sie noch da sind, auch wenn sie gelöscht werden.',
  'comp.done.nextRelease':
    'Wenn der Fall abgeschlossen ist, heben Sie sie aus der Liste auf. Bis dahin nicht anfassen: Aufheben und neu anlegen hinterlässt eine Lücke, in der endgültig gelöscht werden konnte.',
  'comp.done.back': 'Zurück zu den Sicherungen',
  'comp.holds.title': 'Sicherungen',
  'comp.holds.descriptionActive': 'Die, die gerade Daten aufbewahren.',
  'comp.holds.descriptionAll':
    'Aktive und bereits aufgehobene. Die aufgehobenen bleiben als Nachweis erhalten, wann die Aufbewahrung endete.',
  'comp.holds.showReleased': 'Aufgehobene mit anzeigen',
  'comp.holds.whatTitle': 'Was eine Beweissicherung bewirkt',
  'comp.holds.whatBody':
    'Sie friert den Bestand eines Kontos für einen Rechtsstreit ein: Die Person kann ihre E-Mails und Dateien weiter löschen, aber nichts wird wirklich entfernt, bis Sie die Sicherung aufheben. Anlegen und Aufheben ist privilegierter Zugriff und wird unter Ihrem Namen protokolliert.',
  'comp.holds.emptyActive': 'Es ist keine aktiv',
  'comp.holds.emptyEver': 'Es wurde noch nie eine angelegt',
  'comp.holds.emptyDescription':
    'Eine Sicherung bewahrt E-Mails und Dateien einer Person für die Dauer eines Falls auf. Sie ist in einer Minute angelegt und wird aufgehoben, wenn der Fall abgeschlossen ist.',
  'comp.holds.emptyAction': 'Erste Sicherung anlegen',
  'comp.col.source': 'Quelle',
  'comp.col.subject': 'Betroffene Person',
  'comp.col.case': 'Fall',
  'comp.col.created': 'Angelegt',
  'comp.col.item': 'Element',
  'comp.col.size': 'Größe',
  'comp.status.preserving': 'Aufbewahrung',
  'comp.status.released': 'Aufgehoben',
  'comp.status.deletedPreserved': 'Gelöscht, aufbewahrt',
  'comp.release': 'Aufheben',
  'comp.releaseAria': 'Sicherung von {subject} in {service} aufheben',
  'comp.release.title': 'Sicherung aufheben',
  'comp.release.intro': 'Sie bewahren {what} von {subject} nicht mehr auf.',
  'comp.release.point1': 'Das normale Löschen des Kontos gilt wieder.',
  'comp.release.point2':
    'Was im Papierkorb liegt, kann endgültig entfernt werden und erscheint nicht mehr in eDiscovery.',
  'comp.release.point3':
    'Endgültig Gelöschtes lässt sich nicht wiederherstellen: Ist der Fall noch offen, heben Sie sie noch nicht auf.',
  'comp.release.audited':
    'Das Aufheben wird mit Ihrem Namen und dem Datum protokolliert. Die Sicherung bleibt im Verlauf erhalten (sichtbar über „Aufgehobene mit anzeigen“).',
  'comp.release.confirm': 'Aufheben und zum normalen Löschen zurückkehren',
  'comp.toast.createFailed': 'Anlegen nicht möglich',
  'comp.toast.createRejected':
    'Weder E-Mail noch Dateien haben die Sicherung angenommen. Versuchen Sie es erneut.',
  'comp.toast.badSubject':
    'Der Dienst hat einen Wert abgelehnt. Prüfen Sie im ersten Schritt, wen es betrifft.',
  'comp.toast.forbidden':
    'Ihr Konto hat keine Berechtigung, in dieser Organisation Sicherungen anzulegen.',
  'comp.toast.serviceDown':
    'Der Dienst antwortet gerade nicht. Versuchen Sie es in einer Minute erneut.',
  'comp.toast.reloadFailed': 'Die Liste konnte nicht neu geladen werden',
  'comp.toast.released': 'Sicherung aufgehoben',
  'comp.toast.releasedHint': 'Für {subject} gilt wieder das normale Löschen.',
  'comp.toast.releaseFailed': 'Aufheben nicht möglich',
  'comp.toast.releaseFailedHint':
    'Sie ist weiterhin aktiv. Versuchen Sie es in einigen Sekunden erneut.',
  'comp.toast.noSubject': 'Es fehlt, um wen es geht',
  'comp.toast.noSubjectHint':
    'Wählen Sie in der Liste die Person, deren Inhalte Sie einsehen möchten.',
  'comp.toast.searchFailed': 'Suche nicht möglich',
  'comp.toast.badFilters':
    'Ein Filter passt nicht. Prüfen Sie die Daten und versuchen Sie es erneut.',
  'comp.search.warningTitle': 'Sie sehen gleich fremde Inhalte ein',
  'comp.search.warningBody':
    'Hier sehen und laden Sie E-Mails und Dateien einer Person Ihrer Organisation, ohne dass diese Person davon erfährt. Jede Suche und jeder Download wird mit Ihrem Namen, dem Datum und der eingesehenen Person protokolliert. Nutzen Sie das nur mit einem Fall im Rücken.',
  'comp.search.title': 'In den Inhalten einer Person suchen',
  'comp.search.description':
    'Die Ergebnisse fassen E-Mail und Dateien zusammen und zeigen nur Kopfdaten: wer, wann und wie groß. Um Inhalte zu sehen, muss exportiert werden.',
  'comp.search.where': 'Wo suchen',
  'comp.search.keyword': 'Suchbegriff',
  'comp.search.keywordHelp':
    'In E-Mails wird in Betreff, Absendeadresse und Text gesucht; bei Dateien im Namen. Leer lassen, um alles zu sehen.',
  'comp.search.keywordPlaceholder': 'Vertrag',
  'comp.search.caseHelp': 'Wird zusammen mit der Suche im Überwachungsprotokoll gespeichert.',
  'comp.search.bothDown':
    'Weder E-Mail noch Dateien antworten gerade: Die Suche liefert nichts zurück.',
  'comp.search.oneDown': '{service} antwortet gerade nicht: Diese Hälfte der Ergebnisse fehlt.',
  'comp.search.partialTitle': 'In {services} konnte nicht gesucht werden',
  'comp.search.partialBody':
    'Was Sie unten sehen, ist unvollständig. Starten Sie die Suche in einigen Minuten erneut, bevor Sie den Fall als geprüft ansehen.',
  'comp.search.searching': 'Suche in den Inhalten von {subject}…',
  'comp.search.emptyTitle': 'Sie haben noch nichts gesucht',
  'comp.search.emptyDescription':
    'Wählen Sie die Person und grenzen Sie, wenn möglich, den Zeitraum ein. Je enger der Zeitraum, desto weniger fremde Inhalte bekommen Sie zu sehen.',
  'comp.search.noResultsTitle': 'Nichts passt zu diesen Filtern',
  'comp.search.noResultsDescription':
    'Weder eine E-Mail noch eine Datei dieser Person passt. Erweitern Sie den Zeitraum oder entfernen Sie den Suchbegriff.',
  'comp.search.resultCount': {
    one: '{count} Element von {subject}.',
    other: '{count} Elemente von {subject}.',
  },
  'comp.search.downloadFull': 'Vollständigen Inhalt herunterladen:',
  'comp.period.range': 'vom {from} bis {to}',
  'comp.period.from': 'ab dem {from}',
  'comp.period.to': 'bis zum {to}',
  'comp.period.all': 'über den gesamten Verlauf',
  'comp.export.title': 'Inhalt herunterladen',
  'comp.export.intro':
    'Das ist keine Liste: Es ist der vollständige Inhalt, außerhalb von Sytue lesbar. Prüfen Sie, was Sie herunterladen.',
  'comp.export.what': 'Was heruntergeladen wird',
  'comp.export.whatMail': 'Alle E-Mails des Zeitraums samt Anhängen in einer .mbox-Datei',
  'comp.export.whatDrive': 'Alle Dateien des Zeitraums in einer .zip-Datei',
  'comp.export.whose': 'Von wem',
  'comp.export.period': 'Zeitraum',
  'comp.export.textFilter': 'Textfilter',
  'comp.export.noFilter': 'Ohne Filter (alle Inhalte)',
  'comp.export.mailBtn': 'E-Mail (.mbox)',
  'comp.export.driveBtn': 'Dateien (.zip)',
  'comp.export.downloadMbox': '.mbox herunterladen',
  'comp.export.downloadZip': '.zip herunterladen',
  'comp.export.auditedTitle': 'Wird protokolliert und verlässt Sytue',
  'comp.export.auditedBody':
    'Der Download wird mit Ihrem Namen, dem Datum und der betroffenen Person protokolliert. Danach liegt die Datei auf Ihrem Gerät: Bewahren Sie sie dort auf, wo Ihr Verfahren es verlangt, und löschen Sie sie, wenn der Fall abgeschlossen ist.',

  // --- Mapa de la suite: quién sirve cada producto (AppMap) ---------------
  'appmap.column.apps': 'Verbundene Anwendungen',
  'appmap.column.products': 'Produkte der Suite',
  'appmap.dragHint': 'Auf ein Produkt ziehen, damit diese Anwendung es bereitstellt',
  'appmap.menuAria': 'Wer stellt {product} bereit',
  'appmap.nativeHint': 'Das eigene Produkt der Suite',
  'appmap.handoff.full': 'Öffnet die Anwendung und auch jedes Dokument',
  'appmap.handoff.appOnly': 'Öffnet die Anwendung; die Dokumente bleiben in Sytue',
  'appmap.footer':
    'Legen Sie fest, wer jedes Produkt bereitstellt. Die Änderung gilt für die gesamte Organisation: Launcher und App-Umschalter öffnen die gewählte Anwendung. Daten, die bereits in Sytue liegen, bleiben dort.',
  'appmap.offline.title': 'Die Karte konnte nicht gelesen werden',
  'appmap.offline.description':
    'Das Integrations-Gateway antwortet derzeit nicht. Versuchen Sie es in einigen Minuten erneut.',
  'appmap.empty.title': 'Alle Produkte stellt Sytue bereit',
  'appmap.empty.description':
    'Sobald Sie eine Anwendung verbinden, die ein Produkt der Suite ersetzen kann – Google Workspace, Microsoft 365, Slack … –, erscheint sie hier zur Auswahl.',
  'appmap.toast.switched': '{product} stellt jetzt die verbundene Anwendung bereit',
  'appmap.toast.reverted': '{product} läuft wieder über Sytue',
  'appmap.toast.failed': 'Änderung nicht möglich',
  'appmap.toast.failedHint': 'Versuchen Sie es in einigen Sekunden erneut.',

  // --- Asistente: traer contenido (MigrateWizard) --------------------------
  'wizard.migrate.goToApps': 'Zu den Integrationen',
  'wizard.migrate.empty.title': 'Verbinden Sie zuerst die Quelle',
  'wizard.migrate.empty.description':
    'Um Inhalte aus Microsoft 365 oder Google Workspace zu holen, muss die Quelle unter Integrationen verbunden werden. Das geschieht einmal und gilt für die gesamte Organisation.',
  'wizard.migrate.bring.drive': 'Dateien',
  'wizard.migrate.bring.contacts': 'Kontakte',
  'wizard.migrate.bring.both': 'Dateien und Kontakte',
  'wizard.migrate.gets.files':
    'Die Ordner und die Dateien, mit ihrem Namen und im selben Pfad wie bisher.',
  'wizard.migrate.gets.contacts':
    'Die Kontakte mit Namen, E-Mail-Adressen, Telefonnummern und Organisation.',
  'wizard.migrate.nots.googleNative':
    'Die Google-eigenen Dokumente (Docs, Tabellen, Präsentationen). Das sind keine Dateien: Sie müssen zuerst exportiert werden. Sie werden einzeln übersprungen, und wir nennen Ihnen welche.',
  'wizard.migrate.nots.tooBig':
    'Dateien über 2 GiB. Sie werden ganz übersprungen; halb hochgeladen wird nie.',
  'wizard.migrate.nots.modifiedDate':
    'Das ursprüngliche Änderungsdatum: In Sytue trägt alles das heutige Datum. Inhalt und Pfad bleiben erhalten.',
  'wizard.migrate.nots.permissions':
    'Die Berechtigungen und Freigaben der Quelle: Jede Person erhält das Ihre.',
  'wizard.migrate.nots.namelessContacts':
    'Kontakte ohne sichtbaren Namen: Sytue Contacts verlangt einen Namen.',
  'wizard.migrate.nots.mailCalendar':
    'E-Mail und Kalender. Sie werden noch nicht migriert; sie kommen später.',
  'wizard.migrate.error.forbidden':
    'Ihr Konto hat keine Berechtigung, in dieser Organisation Inhalte zu migrieren.',
  'wizard.migrate.error.sourceGone':
    'Die Quellverbindung besteht nicht mehr. Gehen Sie zurück zu den Integrationen und prüfen Sie sie.',
  'wizard.migrate.error.generic':
    'Die Migration konnte nicht gestartet werden. Versuchen Sie es in einigen Sekunden erneut.',
  'wizard.migrate.step.origin': 'Quelle',
  'wizard.migrate.step.what': 'Was holen',
  'wizard.migrate.step.who': 'Für wen',
  'wizard.migrate.step.limits': 'Was übernommen wird',
  'wizard.migrate.step.review': 'Zusammenfassung',
  'wizard.migrate.origin.heading': 'Woher holen wir die Inhalte?',
  'wizard.migrate.origin.description':
    'Wir nutzen die Verbindung, die Sie bereits unter Integrationen eingerichtet haben. Es ist nichts zu installieren.',
  'wizard.migrate.origin.noneTitle': 'Es gibt noch keine Quellverbindung',
  'wizard.migrate.origin.noneBody':
    'Um Ihre Inhalte zu holen, muss zuerst Microsoft 365 oder Google Workspace unter Integrationen verbunden werden. Das ist ein Assistent mit fünf Schritten und geschieht nur einmal.',
  'wizard.migrate.origin.connection':
    'Wir lesen die Inhalte über die Verbindung „{name}“, die Ihre Organisation bereits nutzt.',
  'wizard.migrate.what.heading': 'Was möchten Sie holen?',
  'wizard.migrate.what.description':
    'Den Rest können Sie später starten: Jedes Thema läuft für sich.',
  'wizard.migrate.what.bothHint':
    'Der übliche Umzug: der persönliche Ordner und das Adressbuch jeder Person.',
  'wizard.migrate.what.driveHint':
    'Die Ordner und Dateien des persönlichen Laufwerks, mit derselben Struktur.',
  'wizard.migrate.what.contactsHint':
    'Das persönliche Adressbuch: Namen, E-Mail-Adressen und Telefonnummern.',
  'wizard.migrate.what.mostCommon': 'Am häufigsten',
  'wizard.migrate.who.heading': 'Wem holen wir die Inhalte?',
  'wizard.migrate.who.description':
    'Jede Person erhält das Ihre IN IHREM EIGENEN Sytue-Konto. Sie können eine oder mehrere wählen.',
  'wizard.migrate.who.searchPlaceholder': 'Nach Name oder E-Mail suchen',
  'wizard.migrate.who.searchAria': 'Personen suchen',
  'wizard.migrate.who.loadedHint': {
    one: 'Wir suchen unter der {count} bereits geladenen Person Ihrer Organisation. Fehlt die gesuchte Person, laden Sie unten weitere.',
    other:
      'Wir suchen unter den {count} bereits geladenen Personen Ihrer Organisation. Fehlt die gesuchte Person, laden Sie unten weitere.',
  },
  'wizard.migrate.who.loading': 'Verzeichnis wird geladen…',
  'wizard.migrate.who.noMatch': 'Niemand passt zu dieser Suche.',
  'wizard.migrate.who.suspended': 'Gesperrt',
  'wizard.migrate.who.loadMore': 'Weitere Personen laden',
  'wizard.migrate.who.pickHelp':
    'Wählen Sie aus, wessen Inhalte migriert werden sollen. Wenn Sie wenige sind, beginnen Sie mit einer Person und prüfen Sie das Ergebnis, bevor Sie den Rest starten.',
  'wizard.migrate.who.sourceTitle': {
    one: 'Aus welchem Konto kopiert wird ({count} Person)',
    other: 'Aus welchen Konten kopiert wird ({count} Personen)',
  },
  'wizard.migrate.who.sourceHint':
    'Standardmäßig setzen wir die Sytue-E-Mail ein. Ändern Sie sie, wenn die Person in {product} eine andere Adresse hatte.',
  'wizard.migrate.who.sourceAria': 'Quellkonto von {name}',
  'wizard.migrate.who.missingSource': {
    one: 'Das Quellkonto von {count} Person fehlt.',
    other: 'Das Quellkonto von {count} Personen fehlt.',
  },
  'wizard.migrate.limits.heading': 'Das kommt an und das kommt nicht an',
  'wizard.migrate.limits.description':
    'Wir sagen es Ihnen lieber jetzt, als Ihnen in zwei Stunden eine Überraschung zu bereiten.',
  'wizard.migrate.limits.yes': 'Wird übernommen',
  'wizard.migrate.limits.no': 'Wird nicht übernommen',
  'wizard.migrate.limits.safeTitle': 'In der Quelle geht nichts verloren',
  'wizard.migrate.limits.safeBody':
    'Wir lesen nur. Ihr Microsoft 365 oder Ihr Google Workspace bleibt genau so, wie es ist, und Sie können die Migration erneut starten: Bereits Kopiertes wird nicht doppelt angelegt.',
  'wizard.migrate.summary.source': '{product} · {name}',
  'wizard.migrate.summary.what': 'Was übernommen wird',
  'wizard.migrate.summary.who': 'Für wen',
  'wizard.migrate.summary.whoOne': '{name} ({email})',
  'wizard.migrate.summary.whoMany': {
    one: '{count} Person, im eigenen Konto',
    other: '{count} Personen, jede im eigenen Konto',
  },
  'wizard.migrate.summary.jobs': 'Aufträge, die gestartet werden',
  'wizard.migrate.summary.jobsValue': {
    one: '{count} (einer je Person und Inhaltsart)',
    other: '{count} (einer je Person und Inhaltsart)',
  },
  'wizard.migrate.summary.skipped': 'Wird übersprungen',
  'wizard.migrate.summary.skippedValue': {
    one: '{count} Sache, mit ihrem Grund im Bericht',
    other: '{count} Sachen, mit ihrem Grund im Bericht',
  },
  'wizard.migrate.summary.skippedNone': 'Nichts',
  'wizard.migrate.review.heading': 'Prüfen und starten',
  'wizard.migrate.review.description':
    'Nach dem Start läuft die Kopie im Hintergrund. Sie können diese Seite schließen.',
  'wizard.migrate.review.launch': {
    one: 'Inhalte migrieren',
    other: 'Für {count} Personen migrieren',
  },
  'wizard.migrate.review.failedTitle': 'Start nicht möglich',
  'wizard.migrate.review.ownAccountTitle': 'Jede Person erhält das Ihre in IHREM Konto',
  'wizard.migrate.review.ownAccountBody':
    'Die Inhalte laufen zu keinem Zeitpunkt über Ihr Konto. Sytue holt die Erlaubnis ein, im Namen jeder Person zu schreiben; diese Erlaubnis gilt nur Minuten und wird protokolliert.',

  // --- Asistente: etiqueta de confidencialidad (SensitivityLabelWizard) -----
  'wizard.label.color.none': 'Ohne Farbe',
  'wizard.label.toast.saveFailed': 'Speichern nicht möglich',
  'wizard.label.toast.nameTaken':
    'Es gibt bereits eine Bezeichnung mit diesem Namen. Wählen Sie einen anderen.',
  'wizard.label.toast.retry': 'Versuchen Sie es in einigen Sekunden erneut.',
  'wizard.label.step.what': 'Was sie ist',
  'wizard.label.step.level': 'Stufe',
  'wizard.label.step.effect': 'Was sie verhindert',
  'wizard.label.step.review': 'Zusammenfassung',
  'wizard.label.step.done': 'Fertig',
  'wizard.label.what.heading': 'Wie heißt sie und wozu dient sie?',
  'wizard.label.what.description':
    'Name und Erklärung sehen alle beim Kennzeichnen einer Datei. Schreiben Sie beides so, wie Sie es jemandem erklären würden, der heute anfängt.',
  'wizard.label.what.nameLabel': 'Name der Bezeichnung',
  'wizard.label.what.namePlaceholder': 'Vertraulich',
  'wizard.label.what.nameHint':
    'Kurz und wiedererkennbar. Am gebräuchlichsten: Öffentlich, Intern, Vertraulich, Streng vertraulich.',
  'wizard.label.what.purposeLabel': 'Wozu sie dient',
  'wizard.label.what.purposePlaceholder':
    'Geschäftsinformationen, die das Unternehmen nicht verlassen dürfen: Verträge, Gehälter, Kundendaten.',
  'wizard.label.what.purposeHint':
    'Optional, aber sehr zu empfehlen: Dieser Hinweis entscheidet, ob sie richtig verwendet wird.',
  'wizard.label.what.colourLegend': 'Farbe (optional)',
  'wizard.label.what.colourHint': 'Sie dient nur dazu, sie in Listen auf einen Blick zu erkennen.',
  'wizard.label.level.heading': 'Wie sensibel ist sie im Vergleich zu den anderen?',
  'wizard.label.level.description':
    'Ordnen Sie sie in Ihre Skala ein. Das dient nur der Reihenfolge von der unempfindlichsten zur heikelsten; für sich genommen ändert es nichts daran, was mit den Dateien möglich ist.',
  'wizard.label.level.firstTitle': 'Das ist Ihre erste Bezeichnung',
  'wizard.label.level.firstBody':
    'Wenn Sie weitere anlegen, können Sie diese darüber oder darunter einordnen.',
  'wizard.label.level.first': 'Es ist die erste Bezeichnung Ihrer Organisation',
  'wizard.label.level.lowest': 'Die unempfindlichste von allen (unterhalb von „{name}“)',
  'wizard.label.level.highest': 'Die sensibelste von allen (oberhalb von „{name}“)',
  'wizard.label.level.between': 'Zwischen „{lower}“ und „{upper}“',
  'wizard.label.level.hintLowest': 'Sie wird für das Offenste verwendet.',
  'wizard.label.level.hintHighest': 'Sie wird für das Heikelste verwendet.',
  'wizard.label.level.hintMiddle': 'Eine Stufe dazwischen.',
  'wizard.label.level.scale':
    'Ihre aktuelle Skala, von der unempfindlichsten zur sensibelsten: {scale}.',
  'wizard.label.level.scaleEmpty': 'noch leer',
  'wizard.label.effect.heading': 'Was soll diese Bezeichnung verhindern?',
  'wizard.label.effect.description':
    'Entscheiden Sie danach, was wirklich passiert, wenn jemand die Datei teilen will.',
  'wizard.label.effect.informTitle': 'Sie informiert nur',
  'wizard.label.effect.informBody':
    'Die Bezeichnung steht neben der Datei, damit alle wissen, womit sie es zu tun haben, sie verhindert aber nichts. Das ist die Option für „Öffentlich“ oder „Intern“.',
  'wizard.label.effect.blockTitle': 'Verhindert das Teilen außerhalb der Organisation',
  'wizard.label.effect.blockBody':
    'Niemand kann für eine Datei mit dieser Bezeichnung einen öffentlichen Link erstellen, und wer es versucht, erfährt den Grund. Bereits bestehende Links öffnen diese Dateien nicht mehr. Das Teilen mit Personen oder Gruppen Ihrer Organisation funktioniert weiterhin wie bisher.',
  'wizard.label.effect.warnTitle': 'Vor dem Aktivieren',
  'wizard.label.effect.warnBody':
    'Wenn Ihr Team diese Dateien bereits per Link mit Kunden oder Lieferanten teilt, sagen Sie Bescheid: Sobald Sie eine Datei kennzeichnen, funktioniert ihr Link nicht mehr.',
  'wizard.label.effect.summaryInform': 'Informiert nur: verhindert nichts',
  'wizard.label.effect.summaryBlock': 'Verhindert das Teilen der Datei außerhalb der Organisation',
  'wizard.label.summary.name': 'Name',
  'wizard.label.summary.purpose': 'Wozu sie dient',
  'wizard.label.summary.noPurpose': 'Ohne Erklärung',
  'wizard.label.summary.level': 'Stufe',
  'wizard.label.summary.effect': 'Was sie verhindert',
  'wizard.label.review.headingNew': 'Prüfen und Bezeichnung anlegen',
  'wizard.label.review.headingEdit': 'Änderungen prüfen',
  'wizard.label.review.description': 'Das wird gespeichert. Vorher können Sie noch alles ändern.',
  'wizard.label.review.saveNew': 'Bezeichnung anlegen',
  'wizard.label.review.saveEdit': 'Änderungen speichern',
  'wizard.label.review.editNoteTitle': 'Bereits gekennzeichnete Dateien ändern sich nicht',
  'wizard.label.review.editNoteBody':
    'Eine Datei behält die Bezeichnung genau so, wie sie beim Kennzeichnen war. Wenn Sie den Namen oder die Wirkung ändern, bleibt das bereits Gekennzeichnete unverändert: So liest sich eine vor einem Jahr eingestufte Datei weiterhin gleich. Zum Aktualisieren kennzeichnen Sie sie erneut.',
  'wizard.label.review.newNoteTitle': 'Was danach passiert',
  'wizard.label.review.newNoteBody':
    'Die Bezeichnung steht beim Einstufen von Dateien in Sytue Drive zur Auswahl. Das Kennzeichnen ist manuell: Nichts wird von selbst eingestuft.',
  'wizard.label.done.headingNew': 'Bezeichnung angelegt',
  'wizard.label.done.headingEdit': 'Änderungen gespeichert',
  'wizard.label.done.bodyBlock':
    'Sie steht beim Einstufen von Dateien bereits zur Auswahl. Dateien mit dieser Bezeichnung lassen sich nicht per öffentlichem Link teilen.',
  'wizard.label.done.bodyInform':
    'Sie steht beim Einstufen von Dateien bereits zur Auswahl. Sie informiert nur: Das Teilen wird nicht verhindert.',
  'wizard.label.done.back': 'Zurück zu den Bezeichnungen',

  // --- Asistente: conectar proveedor de identidad (ConnectIdpWizard) --------
  'wizard.idp.kind.oidcBlurb':
    'Das nutzen heute fast alle Anbieter. Sie erhalten eine Adresse und zwei Schlüssel – fertig.',
  'wizard.idp.kind.oidcExamples': 'Microsoft Entra ID · Google Workspace · Okta · Auth0 · Keycloak',
  'wizard.idp.kind.samlBlurb':
    'Der klassische Unternehmensstandard. Ihr Anbieter gibt Ihnen eine Metadaten-XML (oder ein Zertifikat und zwei Adressen).',
  'wizard.idp.kind.samlExamples': 'AD FS · Okta oder OneLogin im SAML-Modus · ältere Anbieter',
  'wizard.idp.kind.mostCommon': 'Am häufigsten',
  'wizard.idp.kind.bothTitle': 'Bietet Ihr Anbieter beides an?',
  'wizard.idp.kind.bothBody':
    'Nehmen Sie OpenID Connect: Die Einrichtung braucht weniger Angaben, und es gibt keine Zertifikate, die alle paar Jahre erneuert werden müssen.',
  'wizard.idp.effect.signInTitle': 'Anmeldung mit dem Firmenkonto',
  'wizard.idp.effect.signInBody':
    'Ihr Team nutzt die Schaltfläche „Mit Ihrer Organisation anmelden“ und das gewohnte Firmenkennwort. Ein Kennwort weniger.',
  'wizard.idp.effect.noLossTitle': 'Niemand verliert den Zugang',
  'wizard.idp.effect.noLossBody':
    'Wer schon ein Sytue-Kennwort hat, kann es weiter verwenden. Das hier ergänzt einen Anmeldeweg, es ersetzt keinen.',
  'wizard.idp.effect.whoTitle': 'Sie entscheiden, wer durchkommt',
  'wizard.idp.effect.whoBody':
    'Sie können die Anmeldung auf die E-Mail-Domänen Ihrer Organisation beschränken, auch wenn Ihr Anbieter mehr Personen führt.',
  'wizard.idp.effect.offTitle': 'Nichts wird aktiv, bevor Sie es sagen',
  'wizard.idp.effect.offBody':
    'Sie richten es ein, testen es und aktivieren es am Ende. Bis dahin sieht es niemand auf dem Anmeldebildschirm.',
  'wizard.idp.need.samlXml': 'Die Metadaten des Anbieters (eine XML-Datei)',
  'wizard.idp.need.samlXmlWhere':
    'In der SAML-Anwendung Ihres Anbieters: „Verbundmetadaten-XML herunterladen“ in Microsoft Entra ID, „Identity Provider metadata“ in Okta. Das ist der schnelle Weg: Sie fügen sie ein, den Rest füllen wir für Sie aus.',
  'wizard.idp.need.samlManual': 'Oder: Entity ID, Anmelde-URL und Zertifikat',
  'wizard.idp.need.samlManualWhere':
    'Sie stehen einzeln auf demselben Bildschirm – falls Ihr Anbieter die XML nicht zum Download anbietet. Das Zertifikat ist das Signaturzertifikat des Anbieters (es beginnt mit „-----BEGIN CERTIFICATE-----“).',
  'wizard.idp.need.domains': 'Die E-Mail-Domänen Ihrer Organisation',
  'wizard.idp.need.domainsWhere':
    'Die Domänen der Adressen Ihres Teams, zum Beispiel acme.com. Mehrere sind möglich.',
  'wizard.idp.need.issuer': 'Die Adresse Ihres Anbieters (Issuer)',
  'wizard.idp.need.issuerWhere':
    'Microsoft Entra ID: Ihre App-Registrierung → „Endpunkte“ → das OpenID-Connect-Metadatendokument kopieren und die Endung „/.well-known/openid-configuration“ entfernen. Google Workspace: https://accounts.google.com. Okta: https://ihre-firma.okta.com.',
  'wizard.idp.need.client': 'Die Client-ID und ihr Geheimnis',
  'wizard.idp.need.clientWhere':
    'Beide entstehen beim Registrieren einer Anwendung bei Ihrem Anbieter (in Entra ID: „App-Registrierungen“ → Neue Registrierung → „Zertifikate & Geheimnisse“). Kopieren Sie das Geheimnis sofort nach dem Anlegen: Fast alle Anbieter zeigen es nur einmal.',
  'wizard.idp.err.issuerRequired': 'Wir brauchen die Adresse Ihres Anbieters.',
  'wizard.idp.err.hasSpace':
    'Da ist ein Leerzeichen hineingerutscht. Fügen Sie nur die Adresse ein.',
  'wizard.idp.err.wellKnown':
    'Entfernen Sie die Endung „/.well-known/openid-configuration“: Hierher gehört nur der Teil davor.',
  'wizard.idp.err.insecure':
    'Sie muss mit https:// beginnen (mit diesem http:// ist sie nicht sicher).',
  'wizard.idp.err.needHttps': 'Schreiben Sie sie vollständig, beginnend mit https://',
  'wizard.idp.err.noDomain': 'Die Domäne fehlt: Prüfen Sie die Adresse.',
  'wizard.idp.err.badIssuerUrl':
    'Diese Adresse ist ungültig. Prüfen Sie sie: Meist ist es ein Tippfehler.',
  'wizard.idp.err.urlRequired': 'Wir brauchen diese Adresse.',
  'wizard.idp.err.mustBeHttps': 'Es muss eine https://-Adresse sein.',
  'wizard.idp.err.badUrl': 'Diese Adresse ist ungültig. Prüfen Sie sie.',
  'wizard.idp.err.badDomain':
    'Das sieht nicht nach einer Domäne aus: „{domain}“. Schreiben Sie sie ohne „@“ und ohne „https://“, nur acme.com.',
  'wizard.idp.err.certRequired': 'Wir brauchen das Signaturzertifikat des Anbieters.',
  'wizard.idp.err.notCert':
    'Das sieht nicht nach einem Zertifikat aus. Fügen Sie es genau so ein, wie Ihr Anbieter es liefert, samt der Zeilen „-----BEGIN CERTIFICATE-----“.',
  'wizard.idp.err.nameRequired': 'Geben Sie ihm einen Namen, damit Sie ihn wiedererkennen.',
  'wizard.idp.err.slugRequired': 'Wir brauchen eine Kennung.',
  'wizard.idp.err.slugFormat':
    'Nur Kleinbuchstaben, Ziffern und Bindestriche (keine Leerzeichen, keine Umlaute).',
  'wizard.idp.err.slugTaken': 'Ein anderer Anbieter nutzt diese Kennung bereits.',
  'wizard.idp.err.clientIdRequired': 'Wir brauchen die Client-ID.',
  'wizard.idp.err.xmlRequired':
    'Fügen Sie hier die Metadaten ein, die Sie bei Ihrem Anbieter herunterladen.',
  'wizard.idp.err.xmlFormat':
    'Das sieht nicht nach der Metadaten-XML aus: Sie muss „EntityDescriptor“ enthalten. Fügen Sie sie vollständig ein, genau so, wie Ihr Anbieter sie liefert.',
  'wizard.idp.err.entityRequired': 'Wir brauchen die Entity ID.',
  'wizard.idp.fix.samlData':
    'Die Angaben des Anbieters passen nicht zusammen. Prüfen Sie die Entity ID, dass die Anmelde-URL mit https:// beginnt und dass das Zertifikat vollständig ist (mit BEGIN- und END-Zeile).',
  'wizard.idp.fix.oidcDiscovery':
    'Wir konnten die Konfiguration unter dieser Adresse nicht lesen. Fast immer liegt es an der Anbieteradresse: Kopieren Sie sie erneut bei Ihrem Anbieter und entfernen Sie die Endung „/.well-known/openid-configuration“.',
  'wizard.idp.fix.slugTaken':
    'Ein anderer Anbieter Ihrer Organisation nutzt diese Kennung bereits. Ändern Sie die Kennung im vorigen Schritt.',
  'wizard.idp.fix.forbidden':
    'Ihr Konto hat keine Berechtigung, die Anmeldung dieser Organisation einzurichten.',
  'wizard.idp.fix.idpDown':
    'Sytue ID antwortet gerade nicht. Es liegt nicht an Ihren Angaben: Versuchen Sie es in einer Minute erneut.',
  'wizard.idp.fix.generic':
    'Wir konnten es nicht prüfen. Sehen Sie die Angaben im vorigen Schritt durch und versuchen Sie es erneut.',
  'wizard.idp.step.type': 'Typ',
  'wizard.idp.step.explain': 'Was passiert',
  'wizard.idp.step.configure': 'Einrichten',
  'wizard.idp.step.test': 'Testen',
  'wizard.idp.step.review': 'Übersicht',
  'wizard.idp.step.done': 'Fertig',
  'wizard.idp.type.heading': 'Womit verbindet sich Ihr Identitätsanbieter?',
  'wizard.idp.type.description':
    'Das ist das Einzige an Technik, wonach wir fragen. Wenn Sie es nicht wissen, suchen Sie den Namen Ihres Anbieters in den Beispielen.',
  'wizard.idp.explain.heading': 'Das ändert sich für Ihr Team',
  'wizard.idp.explain.description':
    'Nichts davon gilt schon: Zuerst richten Sie es ein und testen es.',
  'wizard.idp.explain.needTitle': 'Halten Sie das bereit, bevor Sie weitermachen',
  'wizard.idp.configure.headingOidc': 'Angaben Ihres OIDC-Anbieters',
  'wizard.idp.configure.headingSaml': 'Angaben Ihres SAML-Anbieters',
  'wizard.idp.configure.description':
    'Unter jedem Feld steht, wo Sie es finden, und wir prüfen Ihre Eingabe sofort.',
  'wizard.idp.field.name': 'Name',
  'wizard.idp.field.nameHint':
    'Das sieht Ihr Team auf der Anmeldeschaltfläche. Der Name Ihres Anbieters genügt.',
  'wizard.idp.field.slug': 'Kennung',
  'wizard.idp.field.slugHint':
    'Kurzer interner Name, wird in den Anmeldeadressen verwendet. Wir schlagen einen aus dem Namen vor.',
  'wizard.idp.field.issuer': 'Anbieteradresse (Issuer)',
  'wizard.idp.field.issuerHint':
    'Die Basisadresse, ohne „/.well-known/openid-configuration“ am Ende. Google Workspace: https://accounts.google.com',
  'wizard.idp.field.issuerOk': 'Sieht gut aus. Wir prüfen es im nächsten Schritt.',
  'wizard.idp.field.clientId': 'Client-ID',
  'wizard.idp.field.clientIdHint':
    'Ihr Anbieter gibt sie Ihnen beim Registrieren der Anwendung („Application (client) ID“ in Entra ID).',
  'wizard.idp.field.secret': 'Geheimer Clientschlüssel',
  'wizard.idp.field.secretPlaceholder': '•••••••• (gespeichert, unverändert)',
  'wizard.idp.field.secretKeepHint':
    'Leer lassen, um den bereits gespeicherten Schlüssel zu behalten.',
  'wizard.idp.field.secretHint':
    'Nur leer lassen, wenn Ihr Anbieter keinen ausgibt (öffentliche Anwendung mit PKCE).',
  'wizard.idp.field.secretStored':
    'Er wird verschlüsselt gespeichert und nie wieder angezeigt – weder Ihnen noch uns. Läuft er eines Tages ab, tragen Sie hier einfach einen neuen ein.',
  'wizard.idp.field.xml': 'Anbietermetadaten (XML)',
  'wizard.idp.field.xmlHint':
    'Laden Sie sie bei Ihrem Anbieter herunter („Verbundmetadaten-XML“) und fügen Sie sie vollständig ein. Den Rest lesen wir heraus.',
  'wizard.idp.field.xmlOk': 'Sieht gut aus. Adresse und Zertifikat nehmen wir daraus.',
  'wizard.idp.field.noXmlLink': 'Mein Anbieter liefert keine XML',
  'wizard.idp.field.entity': 'Entity ID des Anbieters',
  'wizard.idp.field.entityHint':
    'Wird auch „Azure AD-Bezeichner“ oder „Issuer“ genannt. Sieht meist wie eine Webadresse aus.',
  'wizard.idp.field.ssoUrl': 'Anmelde-URL des Anbieters',
  'wizard.idp.field.ssoUrlHint':
    'Die Adresse, an die wir Ihr Team zur Identifizierung schicken („SAML SSO endpoint“).',
  'wizard.idp.field.cert': 'Signaturzertifikat',
  'wizard.idp.field.certHint':
    'Es ist öffentlich: Damit lässt sich prüfen, dass die Antwort wirklich von Ihrem Anbieter kommt. Laden Sie es vom selben Bildschirm herunter.',
  'wizard.idp.field.useXmlLink': 'Ich füge lieber die Metadaten-XML ein',
  'wizard.idp.field.domains': 'Zulässige E-Mail-Domänen',
  'wizard.idp.field.domainsHint':
    'Nur wer eine Adresse in diesen Domänen hat, kommt herein. Mit Komma trennen. Leer = alle, die Ihr Anbieter durchlässt.',
  'wizard.idp.field.advanced': 'Erweiterte Optionen',
  'wizard.idp.field.advancedHint':
    'Hier müssen Sie nichts ändern, außer Ihr Anbieter verwendet andere als die Standardnamen.',
  'wizard.idp.field.scopes': 'Angeforderte Berechtigungen (Scopes)',
  'wizard.idp.field.scopesHint': 'Durch Leerzeichen getrennt. „openid“ ist Pflicht.',
  'wizard.idp.mapping.legend': 'Woher wir die Daten jeder Person nehmen',
  'wizard.idp.mapping.hint':
    'Lassen Sie die Felder leer, dann verwenden wir die Standardnamen (email, name, groups).',
  'wizard.idp.mapping.emailAria': 'Name des Attributs für die E-Mail-Adresse',
  'wizard.idp.mapping.nameAria': 'Name des Attributs für den vollständigen Namen',
  'wizard.idp.mapping.groupsAria': 'Name des Attributs für die Gruppen',
  'wizard.idp.test.headingOidc': 'Prüfen wir, ob Sytue Ihren Anbieter erreicht',
  'wizard.idp.test.headingSaml': 'Prüfen wir die Angaben Ihres Anbieters',
  'wizard.idp.test.descriptionOidc':
    'Wir fragen Ihren Anbieter nach seiner Konfiguration. Es meldet sich noch niemand an.',
  'wizard.idp.test.descriptionSaml':
    'Wir prüfen Entity ID, Anmeldeadresse und Zertifikat. Es meldet sich noch niemand an.',
  'wizard.idp.test.okTitle': 'Alles korrekt',
  'wizard.idp.test.okOidc':
    'Ihr Anbieter hat geantwortet und wir haben seine Konfiguration gelesen.',
  'wizard.idp.test.okOidcPkce':
    'Ihr Anbieter hat geantwortet und wir haben seine Konfiguration gelesen (mit PKCE, dem sichersten Modus).',
  'wizard.idp.test.okSaml':
    'Die Angaben des Anbieters sind gültig: Das Zertifikat lässt sich lesen und die Anmeldeadresse stimmt.',
  'wizard.idp.test.failTitle': 'Wir konnten es nicht prüfen',
  'wizard.idp.test.reviewData': 'Angaben prüfen',
  'wizard.idp.test.idleHelp':
    'Klicken Sie auf „Prüfen“, dann kontrollieren wir Ihre Angaben. Stimmt etwas nicht, sagen wir Ihnen genau, was zu ändern ist.',
  'wizard.idp.test.run': 'Prüfen',
  'wizard.idp.test.rerun': 'Erneut prüfen',
  'wizard.idp.test.skipHint':
    'Sie können ohne Prüfung weitermachen, aber einen Tippfehler findet man besser jetzt.',
  'wizard.idp.test.draftNote':
    'Zum Prüfen haben wir ihn deaktiviert gespeichert. Niemand kann sich darüber anmelden, bis Sie ihn im nächsten Schritt aktivieren.',
  'wizard.idp.summary.type': 'Art der Verbindung',
  'wizard.idp.summary.name': 'Name',
  'wizard.idp.summary.slug': 'Kennung',
  'wizard.idp.summary.issuer': 'Anbieteradresse',
  'wizard.idp.summary.clientId': 'Client-ID',
  'wizard.idp.summary.secret': 'Geheimer Clientschlüssel',
  'wizard.idp.summary.secretSaved': 'Gespeichert (nicht sichtbar)',
  'wizard.idp.summary.secretKept': 'Der bisherige bleibt erhalten',
  'wizard.idp.summary.secretNone': 'Ohne Geheimnis (PKCE)',
  'wizard.idp.summary.samlData': 'Angaben des Anbieters',
  'wizard.idp.summary.fromXml': 'Wir lesen sie aus der eingefügten Metadaten-XML',
  'wizard.idp.summary.entityValue': 'Entity ID {id}',
  'wizard.idp.summary.ssoUrl': 'Anmelde-URL',
  'wizard.idp.summary.cert': 'Signaturzertifikat',
  'wizard.idp.summary.certPasted': 'Eingefügt',
  'wizard.idp.summary.who': 'Wer sich anmelden darf',
  'wizard.idp.summary.whoDomains': 'Nur Adressen aus {domains}',
  'wizard.idp.summary.whoAny': 'Alle, die Ihr Anbieter durchlässt',
  'wizard.idp.summary.test': 'Prüfung',
  'wizard.idp.summary.testOk': 'Bestanden',
  'wizard.idp.summary.testFail':
    'Fehlgeschlagen (Sie können trotzdem speichern und es später beheben)',
  'wizard.idp.summary.testNone': 'Nicht geprüft',
  'wizard.idp.review.headingNew': 'Prüfen und speichern',
  'wizard.idp.review.headingEdit': 'Änderungen prüfen',
  'wizard.idp.review.description': 'Das wird angewendet. Sie können vorher alles ändern.',
  'wizard.idp.review.saveEdit': 'Änderungen speichern',
  'wizard.idp.review.saveEnable': 'Speichern und aktivieren',
  'wizard.idp.review.save': 'Speichern',
  'wizard.idp.review.enableLabel': 'Anmeldung über diesen Anbieter sofort erlauben',
  'wizard.idp.review.enableOn':
    'Auf dem Anmeldebildschirm Ihres Teams erscheint die Schaltfläche „Mit Ihrer Organisation anmelden“.',
  'wizard.idp.review.enableOff':
    'Er wird deaktiviert gespeichert: Niemand sieht ihn, bis Sie ihn in der Liste aktivieren.',
  'wizard.idp.review.pendingTitle': 'Ein Schritt bleibt bei IHREM Anbieter',
  'wizard.idp.review.pendingOidc':
    'Beim Speichern geben wir Ihnen die Rücksprungadresse, die Sie bei Ihrem Anbieter eintragen müssen. Ohne sie funktioniert die Anmeldung nicht.',
  'wizard.idp.review.pendingSaml':
    'Beim Speichern geben wir Ihnen die Antwort-URL (ACS) und den Sytue-Bezeichner, die Sie in Ihrer SAML-Anwendung eintragen müssen. Ohne sie funktioniert die Anmeldung nicht.',
  'wizard.idp.done.headingEdit': 'Änderungen gespeichert',
  'wizard.idp.done.headingNew': '{name} ist bereit',
  'wizard.idp.done.fallbackName': 'Ihr Anbieter',
  'wizard.idp.done.savedTitle': 'Gespeichert',
  'wizard.idp.done.savedOn':
    'Der Anbieter ist aktiv. Sobald Sie den Schritt unten erledigt haben, kann sich Ihr Team mit dem Firmenkonto anmelden.',
  'wizard.idp.done.savedOff':
    'Der Anbieter ist gespeichert, aber deaktiviert. Aktivieren Sie ihn in der Liste, sobald Sie den Schritt unten erledigt haben.',
  'wizard.idp.done.pasteTitle': 'Fügen Sie das in die Konfiguration Ihres Anbieters ein',
  'wizard.idp.done.pasteOidc':
    'Ihr Anbieter schickt Ihr Team nur dann zu Sytue zurück, wenn diese Adresse in der von Ihnen angelegten Anwendung eingetragen ist.',
  'wizard.idp.done.pasteSaml':
    'Tragen Sie es in Ihrer SAML-Anwendung ein: Ohne das weiß Ihr Anbieter nicht, wohin er antworten soll.',
  'wizard.idp.done.redirectUri': 'Umleitungs-URL',
  'wizard.idp.done.acsUrl': 'Antwort-URL (ACS)',
  'wizard.idp.done.spEntityId': 'Sytue-Bezeichner (Entity ID)',
  'wizard.idp.done.metadataUrl': 'Sytue-Metadaten',
  'wizard.idp.done.nextTitle': 'Was jetzt zu tun ist',
  'wizard.idp.done.step1Title': 'Tragen Sie die Angaben oben bei Ihrem Anbieter ein',
  'wizard.idp.done.step1Oidc':
    'In Ihrer App-Registrierung unter Umleitungs-URI (Typ Web). Fügen Sie sie genau so ein, ohne zusätzlichen Schrägstrich am Ende.',
  'wizard.idp.done.step1Saml':
    'In Ihrer SAML-Anwendung unter „Antwort-URL“ und „Bezeichner“. Fügen Sie sie genau so ein.',
  'wizard.idp.done.step2Title': 'Testen Sie es mit Ihrem eigenen Konto',
  'wizard.idp.done.step2Body':
    'Öffnen Sie ein privates Browserfenster, gehen Sie zum Anmeldebildschirm von Sytue und nutzen Sie „Mit Ihrer Organisation anmelden“. Kommen Sie hinein, ohne dass wir nach einem Sytue-Kennwort fragen, ist alles richtig eingerichtet.',
  'wizard.idp.done.step3Title': 'Sagen Sie Ihrem Team Bescheid',
  'wizard.idp.done.step3Body':
    'Ab jetzt meldet es sich mit dem Firmenkonto an. Wer schon ein Sytue-Kennwort hatte, kann es weiter verwenden.',
  'wizard.idp.done.back': 'Zurück zu den Anbietern',

  // --- Asistente: registrar aplicación que entra con Sytue (RegisterOidcAppWizard) ---
  'wizard.oidc.kind.serverTitle': 'Eine Anwendung mit eigenem Server',
  'wizard.oidc.kind.serverBlurb':
    'Die Anwendung läuft auf einem Server und kann ein Kennwort geheim halten. Wir geben ihr eines.',
  'wizard.oidc.kind.serverExamples':
    'Grafana · GitLab · Jenkins · Nextcloud · ein internes Werkzeug mit Backend',
  'wizard.oidc.kind.browserTitle': 'Eine Anwendung im Browser oder auf dem Smartphone',
  'wizard.oidc.kind.browserBlurb':
    'Ihr gesamter Code liegt auf dem Gerät der nutzenden Person, sie kann also nichts geheim halten. Sie nutzt PKCE – dafür genauso sicher.',
  'wizard.oidc.kind.browserExamples':
    'Eine Website mit React oder Vue · eine iOS- oder Android-App · eine Desktop-App',
  'wizard.oidc.kind.mostCommon': 'Am häufigsten',
  'wizard.oidc.effect.signInTitle': 'Ihr Team meldet sich mit dem Sytue-Konto an',
  'wizard.oidc.effect.signInBody':
    'In der Anwendung erscheint eine Anmeldeschaltfläche, die zu Sytue führt. Niemand braucht ein eigenes Kennwort.',
  'wizard.oidc.effect.controlTitle': 'Sie steuern den Zugang von hier aus',
  'wizard.oidc.effect.controlBody':
    'Verlässt jemand die Organisation, kommt er nicht mehr in die Anwendung. Und Sie können den Zugang zur gesamten Anwendung jederzeit entziehen.',
  'wizard.oidc.effect.minimalTitle': 'Die Anwendung sieht nur das Nötigste',
  'wizard.oidc.effect.minimalBody':
    'Name, E-Mail-Adresse und Kennung. Sonst nichts: weder Ihre Dokumente noch Ihre E-Mails noch Ihre Dateien.',
  'wizard.oidc.err.hasSpace': 'In „{url}“ steckt ein Leerzeichen. Fügen Sie nur die Adresse ein.',
  'wizard.oidc.err.noWildcards':
    'Platzhalter (*) sind nicht zulässig. Schreiben Sie die genaue Adresse: Das verhindert, dass sich Dritte einschleichen.',
  'wizard.oidc.err.noFragment':
    'Entfernen Sie alles nach „#“: Dieser Teil erreicht den Server nie und gilt hier nicht.',
  'wizard.oidc.err.notUrl':
    '„{url}“ ist keine gültige Adresse. Sie muss mit https:// beginnen und die Domäne enthalten.',
  'wizard.oidc.err.insecure':
    'Sie muss mit https:// beginnen (http:// ist nur auf localhost zum Testen zulässig).',
  'wizard.oidc.err.notWeb': '„{url}“ ist keine Webadresse. Sie muss mit https:// beginnen.',
  'wizard.oidc.err.noDomain': 'Bei „{url}“ fehlt die Domäne. Prüfen Sie sie.',
  'wizard.oidc.err.redirectRequired': 'Wir brauchen mindestens eine Rücksprungadresse.',
  'wizard.oidc.err.nameRequired': 'Geben Sie ihr einen Namen, damit Sie sie in der Liste erkennen.',
  'wizard.oidc.fix.badUrls':
    'Sytue ID hat eine der Adressen abgelehnt. Gehen Sie sie durch: Sie müssen mit https:// beginnen, ohne „#“ und ohne Platzhalter.',
  'wizard.oidc.fix.forbidden':
    'Ihr Konto hat keine Berechtigung, in dieser Organisation Anwendungen zu registrieren.',
  'wizard.oidc.fix.idpDown':
    'Sytue ID antwortet gerade nicht. Es liegt nicht an Ihren Angaben: Versuchen Sie es in einer Minute erneut.',
  'wizard.oidc.fix.generic':
    'Wir konnten sie nicht registrieren. Prüfen Sie die Angaben und versuchen Sie es erneut.',
  'wizard.oidc.toast.saveFailed': 'Registrierung nicht möglich',
  'wizard.oidc.step.app': 'Die Anwendung',
  'wizard.oidc.step.urls': 'Adressen',
  'wizard.oidc.step.review': 'Übersicht',
  'wizard.oidc.step.done': 'Fertig',
  'wizard.oidc.app.heading': 'Welche Anwendung möchten Sie anbinden?',
  'wizard.oidc.app.description':
    'Damit kann sich Ihr Team dort mit dem Sytue-Konto anmelden – ohne ein weiteres Kennwort.',
  'wizard.oidc.app.nameLabel': 'Name der Anwendung',
  'wizard.oidc.app.namePlaceholder': 'Grafana des Datenteams',
  'wizard.oidc.app.nameHint':
    'Nur damit Sie sie hier wiedererkennen. Sie können den Namen nehmen, den Ihr Team verwendet.',
  'wizard.oidc.app.whereLegend': 'Wo läuft sie?',
  'wizard.oidc.app.whereHint':
    'Im Zweifel die erste: Das ist der Normalfall bei Werkzeugen, die auf einem Server installiert werden.',
  'wizard.oidc.urls.heading': 'Wohin kehrt Ihr Team nach der Anmeldung zurück?',
  'wizard.oidc.urls.description':
    'Diese Adresse nennt Ihnen die Anwendung: Suchen Sie in ihren Anmeldeeinstellungen nach „Umleitungs-URL“, „Redirect URI“ oder „Callback URL“.',
  'wizard.oidc.urls.redirectLabel': 'Umleitungs-URL',
  'wizard.oidc.urls.redirectOk': {
    one: 'Die Adresse sieht gut aus.',
    other: 'Die Adressen sehen gut aus.',
  },
  'wizard.oidc.urls.redirectHint':
    'Eine pro Zeile, falls die Anwendung mehrere hat (zum Beispiel eine zum Testen).',
  'wizard.oidc.urls.slashTitle': 'Der häufigste Fehler: ein Schrägstrich zu viel oder zu wenig',
  'wizard.oidc.urls.slashBody':
    'Wir vergleichen die Adresse Zeichen für Zeichen. Sendet die Anwendung „…/callback“ und Sie schreiben hier „…/callback/“, scheitert die Anmeldung mit „redirect_uri nicht registriert“. Kopieren Sie sie genau so aus der Anwendung, ohne etwas hinzuzufügen oder wegzulassen. Das ist Absicht: Genau dieser exakte Vergleich verhindert, dass jemand die Anmeldung woandershin umleitet.',
  'wizard.oidc.urls.advanced': 'Erweiterte Optionen',
  'wizard.oidc.google.title': 'Datenzugriff wie ein Google-Konto',
  'wizard.oidc.google.body':
    'Für Apps, die für Google Kalender, Drive, Kontakte oder das Workspace-Verzeichnis geschrieben sind: Sie fordern Google-Berechtigungen an und erhalten die Daten von Sytue. Google ist nicht beteiligt und sieht nichts. Jede Person, die sich bei der App anmeldet, gibt ihr diesen Zugriff auf ihre Daten.',
  'wizard.oidc.google.calendar': 'Kalender',
  'wizard.oidc.google.drive': 'Drive',
  'wizard.oidc.google.contacts': 'Kontakte',
  'wizard.oidc.google.none': 'Kein Zugriff',
  'wizard.oidc.google.read': 'Nur lesen',
  'wizard.oidc.google.write': 'Lesen und schreiben',
  'wizard.oidc.google.directory': 'Verzeichnis der Organisation',
  'wizard.oidc.google.directoryUsers': 'Personen',
  'wizard.oidc.google.directoryGroups': 'Gruppen und ihre Mitglieder',
  'wizard.oidc.google.directoryHint':
    'Nur lesend, und nur wenn die Person, die sich bei der App anmeldet, die Organisation verwaltet.',
  'wizard.oidc.summary.google': 'Zugriff wie ein Google-Konto',
  'wizard.oidc.done.googleDiscovery': 'Discovery im Google-Format',
  'wizard.oidc.urls.logoutLabel': 'URL nach der Abmeldung',
  'wizard.oidc.urls.logoutHint':
    'Optional. Wohin wir Ihr Team bringen, wenn es sich aus der Anwendung abmeldet. Wenn Sie das Feld leer lassen, bleibt es in Sytue.',
  'wizard.oidc.summary.app': 'Anwendung',
  'wizard.oidc.summary.runsOn': 'Wo sie läuft',
  'wizard.oidc.summary.runsServer': 'Auf einem eigenen Server (mit Geheimnis)',
  'wizard.oidc.summary.runsBrowser': 'Im Browser oder auf dem Smartphone (ohne Geheimnis, PKCE)',
  'wizard.oidc.summary.redirect': 'Umleitungs-URL',
  'wizard.oidc.summary.logout': 'URL nach der Abmeldung',
  'wizard.oidc.summary.sees': 'Was sie zu sehen bekommt',
  'wizard.oidc.summary.seesValue': 'Name, E-Mail-Adresse und Kennung',
  'wizard.oidc.review.heading': 'Prüfen und registrieren',
  'wizard.oidc.review.description':
    'Es wurde noch nichts angelegt. Sie können vorher alles ändern.',
  'wizard.oidc.review.submit': 'Anwendung registrieren',
  'wizard.oidc.review.secretTitle': 'Das Geheimnis wird NUR EINMAL angezeigt',
  'wizard.oidc.review.secretBody':
    'Beim Registrieren geben wir Ihnen ein Kennwort für die Anwendung. Wir speichern es nicht im Klartext und können es Ihnen nicht noch einmal zeigen: Kopieren Sie es sofort. Geht es verloren, erzeugen Sie in der Liste einfach ein neues.',
  'wizard.oidc.review.pkceTitle': 'Ohne Geheimnis – und das ist richtig so',
  'wizard.oidc.review.pkceBody':
    'Eine Anwendung, die auf dem Gerät der nutzenden Person läuft, kann nichts geheim halten. Sie nutzt PKCE, das den Austausch auch ohne Geheimnis schützt.',
  'wizard.oidc.done.heading': '{name} kann Sytue jetzt nutzen',
  'wizard.oidc.done.fallbackName': 'Die Anwendung',
  'wizard.oidc.done.secretTitle':
    'Kopieren Sie das Geheimnis jetzt: Es wird nicht wieder angezeigt',
  'wizard.oidc.done.secretBody':
    'Fügen Sie es in der Anwendung neben der Client-Kennung ein. Geht es verloren, erzeugen Sie in der Liste ein neues (das bisherige gilt dann nicht mehr).',
  'wizard.oidc.done.secretLabel': 'Geheimer Clientschlüssel',
  'wizard.oidc.done.pasteTitle': 'Fügen Sie das in der Anwendung ein',
  'wizard.oidc.done.pasteBody':
    'Fast alle fragen nur die ersten beiden ab: Mit der Sytue-Adresse füllen sie den Rest selbst aus. Fragt Ihre jede Adresse einzeln ab, finden Sie sie unten.',
  'wizard.oidc.done.issuer': 'Sytue-Adresse (Issuer)',
  'wizard.oidc.done.clientId': 'Client-Kennung',
  'wizard.oidc.done.discovery': 'Automatische Konfiguration',
  'wizard.oidc.done.separateTitle': 'Einzelne Adressen (falls Ihre Anwendung sie einzeln abfragt)',
  'wizard.oidc.done.authorization': 'Autorisierung',
  'wizard.oidc.done.token': 'Token',
  'wizard.oidc.done.userinfo': 'Personendaten',
  'wizard.oidc.done.jwks': 'Signaturschlüssel (JWKS)',
  'wizard.oidc.done.endSession': 'Abmeldung',
  'wizard.oidc.done.scopes': 'Berechtigungen (Scopes)',
  'wizard.oidc.done.nextTitle': 'Was jetzt zu tun ist',
  'wizard.oidc.done.step1Title': 'Fügen Sie die Angaben oben in der Anwendung ein',
  'wizard.oidc.done.step1Body':
    'Suchen Sie dort den Abschnitt für die Anmeldung mit OpenID Connect (oder OAuth) und tragen Sie die Sytue-Adresse und die Client-Kennung ein.',
  'wizard.oidc.done.step1BodySecret':
    'Suchen Sie dort den Abschnitt für die Anmeldung mit OpenID Connect (oder OAuth) und tragen Sie die Sytue-Adresse, die Client-Kennung und das Geheimnis ein.',
  'wizard.oidc.done.step2Title': 'Testen Sie es mit Ihrem eigenen Konto',
  'wizard.oidc.done.step2Body':
    'Öffnen Sie ein privates Browserfenster und gehen Sie über die Schaltfläche „Mit Sytue anmelden“ in die Anwendung. Bringt sie Sie bereits angemeldet zurück, ist alles bereit.',
  'wizard.oidc.done.step3Title': 'Sagen Sie Ihrem Team Bescheid',
  'wizard.oidc.done.step3Body':
    'Ab jetzt meldet es sich mit dem Sytue-Konto an. Verlässt jemand die Organisation, verliert er den Zugang zu dieser Anwendung automatisch.',
  'wizard.oidc.done.back': 'Zurück zu den Anwendungen',

  // --- Asistente: conectar una aplicación (ConnectAppWizard) -----------------
  'wizard.app.effect.portalTitle': 'Sie erscheint im Portal',
  'wizard.app.effect.portalBody':
    'Ihr Team sieht {app} nach der Anmeldung bei Sytue unter seinen Anwendungen.',
  'wizard.app.effect.ssoTitle': 'Anmeldung mit dem Sytue-Konto',
  'wizard.app.effect.ssoBody':
    'Für {app} ist kein eigenes Kennwort mehr nötig: Die Anmeldung läuft über das Sytue-Konto, und Ihre Zugriffsregeln greifen.',
  'wizard.app.effect.scimTitle': 'Automatische Zu- und Abgänge',
  'wizard.app.effect.scimBody':
    'Kommt jemand in Ihre Organisation oder verlässt sie, wird das {app}-Konto von selbst angelegt oder deaktiviert.',
  'wizard.app.effect.dataTitle': 'Daten lesen',
  'wizard.app.effect.dataBody':
    'Sytue darf Daten aus {app} für Berichte lesen. Es schreibt und löscht nie etwas.',
  'wizard.app.need.fieldWhere': 'Sie finden es in den Einstellungen Ihres {app}-Kontos.',
  'wizard.app.need.secretWhere':
    'Es wird in der Verwaltungskonsole von {app} erzeugt. Dort brauchen Sie Administrationsrechte.',
  'wizard.app.err.required': 'Diese Angabe brauchen wir, um weiterzumachen.',
  'wizard.app.err.noSpaces': 'Leerzeichen sind nicht erlaubt.',
  'wizard.app.err.noScheme': 'Schreiben Sie es ohne „https://“, nur den Namen.',
  'wizard.app.err.noPath': 'Nur den Namen oder die Domäne, ohne Schrägstriche und ohne Pfade.',
  'wizard.app.fix.fieldFallback': 'die Angaben der Verbindung',
  'wizard.app.fix.badData':
    'Die Angaben passen nicht zusammen. Prüfen Sie „{field}“ im vorigen Schritt.',
  'wizard.app.fix.rejectedSecret':
    '{app} hat „{secret}“ abgelehnt: Möglicherweise ist es abgelaufen oder hat nicht genug Berechtigungen. Erzeugen Sie ein neues und fügen Sie es erneut ein.',
  'wizard.app.fix.rejected':
    '{app} hat die Verbindung abgelehnt. Prüfen Sie, ob die Anwendung den Zugriff von Sytue aus erlaubt.',
  'wizard.app.fix.notFound':
    'Wir haben dieses {app}-Konto nicht gefunden. Prüfen Sie „{field}“: Meist ist es ein Tippfehler.',
  'wizard.app.fix.down':
    '{app} antwortet gerade nicht. Es liegt nicht an Ihren Angaben: Versuchen Sie es in einer Minute erneut.',
  'wizard.app.fix.generic':
    'Die Verbindung kam nicht zustande. Sehen Sie die Angaben im vorigen Schritt durch und versuchen Sie es erneut.',
  'wizard.app.fix.alreadyConnected':
    'Dieses {app}-Konto ist bereits verbunden. Verwenden Sie die bestehende Verbindung oder verbinden Sie sie in der Liste neu, falls sie nicht mehr funktioniert.',
  'wizard.app.toast.activateFailed': 'Aktivierung nicht möglich',
  'wizard.app.fix.activateBadData':
    'Prüfen Sie die Angaben im Schritt „Einrichten“: Wir konnten die Anmeldung nicht einrichten.',
  'wizard.app.fix.activateIdpDown':
    'Sytue ID antwortet gerade nicht. Versuchen Sie es in einer Minute erneut.',
  'wizard.app.fix.activateGeneric': 'Unterwegs ist etwas schiefgegangen. Versuchen Sie es erneut.',
  'wizard.app.step.choose': 'Auswählen',
  'wizard.app.step.explain': 'Was passiert',
  'wizard.app.step.configure': 'Einrichten',
  'wizard.app.step.test': 'Testen',
  'wizard.app.step.review': 'Übersicht',
  'wizard.app.step.done': 'Fertig',
  'wizard.app.choose.heading': 'Welche Anwendung möchten Sie anbinden?',
  'wizard.app.choose.description':
    'Wählen Sie eine der Anwendungen, die Ihr Team schon nutzt. Den Rest übernehmen wir mit Ihnen: SSO- oder SCIM-Kenntnisse sind nicht nötig.',
  'wizard.app.choose.searchAria': 'Anwendung suchen',
  'wizard.app.choose.searchPlaceholder': 'Nach Name oder Kategorie suchen …',
  'wizard.app.choose.noResults': 'Keine Anwendung heißt so. Versuchen Sie einen anderen Namen.',
  'wizard.app.choose.alreadyConnected': 'Bereits verbunden',
  'wizard.app.explain.heading': 'Das schalten Sie in {app} frei',
  'wizard.app.explain.headingFallback': 'Das wird passieren',
  'wizard.app.explain.description':
    'Nichts davon gilt schon: Zuerst richten Sie es ein und testen es.',
  'wizard.app.explain.needTitle': 'Halten Sie das bereit, bevor Sie weitermachen',
  'wizard.app.configure.heading': 'Angaben Ihres {app}',
  'wizard.app.configure.headingFallback': 'Angaben der Verbindung',
  'wizard.app.configure.description':
    'Nur das Nötigste. Unter jedem Feld steht, wo Sie es finden, und wir prüfen Ihre Eingabe sofort.',
  'wizard.app.configure.nameLabel': 'Name der Verbindung',
  'wizard.app.configure.nameError': 'Geben Sie ihr einen Namen, damit Sie sie wiedererkennen.',
  'wizard.app.configure.nameHint':
    'Er ist nur hier in der Konsole sichtbar. Sie können unseren Vorschlag übernehmen.',
  'wizard.app.configure.formatOk': 'Format korrekt.',
  'wizard.app.configure.secretStored':
    'Es wird verschlüsselt gespeichert und nie wieder angezeigt: Auch wir können es nicht lesen. Ändert es sich eines Tages, ersetzen Sie es durch ein neues.',
  'wizard.app.oauth.title': 'Mit Ihrem {app}-Konto verbinden',
  'wizard.app.oauth.body':
    'Wir bringen Sie zu {app}, damit Sie den Zugriff genehmigen. Sie müssen keine Zugangsdaten anlegen oder einfügen.',
  'wizard.app.oauth.willAuthorize': 'Sie erteilen folgende Berechtigungen:',
  'wizard.app.oauth.revocable':
    'Die Berechtigung läuft von selbst ab, und Sie können sie jederzeit entziehen – hier oder in {app}.',
  'wizard.app.test.heading': 'Prüfen wir, ob Sytue {app} erreicht',
  'wizard.app.test.headingFallback': 'Prüfen wir die Verbindung',
  'wizard.app.test.description':
    'Ein Testaufruf mit Ihren Angaben. Für Ihr Team wird noch nichts freigeschaltet.',
  'wizard.app.test.okTitle': 'Verbindung funktioniert',
  'wizard.app.test.okBody':
    'Wir haben mit {app} gesprochen und Antwort bekommen. Jetzt können Sie sie aktivieren.',
  'wizard.app.test.failTitle': 'Die Verbindung kam nicht zustande',
  'wizard.app.test.reviewData': 'Angaben prüfen',
  'wizard.app.test.idleHelp':
    'Klicken Sie auf „Verbindung testen“, dann prüfen wir die Angaben gegen {app}. Stimmt etwas nicht, sagen wir Ihnen genau, was zu ändern ist.',
  'wizard.app.test.run': 'Verbindung testen',
  'wizard.app.test.rerun': 'Erneut testen',
  'wizard.app.test.skipHint': 'Sie können ohne Test weitermachen, aber besser jetzt prüfen.',
  'wizard.app.summary.app': 'Anwendung',
  'wizard.app.summary.name': 'Name der Verbindung',
  'wizard.app.summary.secretSaved': 'Gespeichert (nicht sichtbar)',
  'wizard.app.summary.secretNone': 'Ohne Token',
  'wizard.app.summary.willEnable': 'Wird freigeschaltet',
  'wizard.app.summary.test': 'Prüfung',
  'wizard.app.summary.testOk': 'Verbindung erfolgreich getestet',
  'wizard.app.summary.testFail': 'Der Test ist fehlgeschlagen',
  'wizard.app.summary.testNone': 'Nicht getestet',
  'wizard.app.review.heading': 'Prüfen und aktivieren',
  'wizard.app.review.description': 'Das wird angewendet. Sie können vorher alles ändern.',
  'wizard.app.review.activate': '{app} aktivieren',
  'wizard.app.review.activateFallback': 'Aktivieren',
  'wizard.app.review.note':
    'Nach der Aktivierung erscheint {app} im Portal Ihres Teams und wir richten die Anmeldung ein. Sie können sie jederzeit deaktivieren: In {app} wird nichts gelöscht.',
  'wizard.app.done.heading': '{app} ist jetzt verbunden',
  'wizard.app.done.headingFallback': 'Verbindung steht',
  'wizard.app.done.okTitle': 'Alles hat geklappt',
  'wizard.app.done.okBody': 'Die Verbindung ist aktiv und steht Ihrem Team bereits zur Verfügung.',
  'wizard.app.done.nextTitle': 'Was jetzt zu tun ist',
  'wizard.app.done.step1Title': 'Prüfen Sie, ob sie im Portal erscheint',
  'wizard.app.done.step1Body':
    'Öffnen Sie den App-Starter von Sytue: {app} steht dort neben dem Rest der Suite – für alle, die Zugang haben.',
  'wizard.app.done.step2Title': 'Testen Sie die Anmeldung',
  'wizard.app.done.step2Body':
    'Gehen Sie mit Ihrem Sytue-Konto in {app}. Kommen Sie hinein, ohne dass ein {app}-Kennwort verlangt wird, ist alles richtig eingerichtet.',
  'wizard.app.done.step2BodyLaunch':
    'Gehen Sie über die Schaltfläche unten mit Ihrem Sytue-Konto in {app}. Kommen Sie hinein, ohne dass ein {app}-Kennwort verlangt wird, ist alles richtig eingerichtet.',
  'wizard.app.done.step3Title': 'Lassen Sie die Konten synchronisieren',
  'wizard.app.done.step3Body':
    'Die erste Synchronisierung startet von selbst. Auf der Karte von {app} sehen Sie den Stand oder stoßen eine weitere an.',
  'wizard.app.done.oidcTitle': 'Kopieren Sie sie jetzt: Sie werden nicht wieder angezeigt',
  'wizard.app.done.oidcBody':
    'Fügen Sie diese Zugangsdaten in den OIDC-Anmeldeeinstellungen von {app} ein.',
  'wizard.app.done.samlTitle': 'SAML-Metadaten von Sytue',
  'wizard.app.done.samlBody': 'Tragen Sie diese Adresse in den SSO-Einstellungen von {app} ein.',
  'wizard.app.done.back': 'Zurück zu den Integrationen',
  'wizard.app.done.open': '{app} öffnen',

  // --- Asistente: regla de acceso condicional (AccessPolicyWizard) -----------
  'wizard.accessPolicy.andMore': { one: '{count} weitere', other: '{count} weitere' },
  'wizard.accessPolicy.aGroup': 'eine Gruppe',
  'wizard.accessPolicy.aUser': 'eine Person',
  'wizard.accessPolicy.who.everyone': 'jede Person Ihrer Organisation',
  'wizard.accessPolicy.who.nobodyYet': 'noch niemand (Sie haben niemanden ausgewählt)',
  'wizard.accessPolicy.cond.outside': {
    one: 'die Verbindung von außerhalb des angegebenen Netzes kommt (etwa von zu Hause, aus einem Hotel oder vom Smartphone)',
    other:
      'die Verbindung von außerhalb der angegebenen Netze kommt (etwa von zu Hause, aus einem Hotel oder vom Smartphone)',
  },
  'wizard.accessPolicy.cond.inside': {
    one: 'die Verbindung aus dem angegebenen Netz kommt',
    other: 'die Verbindung aus den angegebenen Netzen kommt',
  },
  'wizard.accessPolicy.cond.untrusted': 'das Gerät nicht als vertrauenswürdig markiert ist',
  'wizard.accessPolicy.cond.apps': 'die geöffnete Anwendung {apps} ist',
  'wizard.accessPolicy.cond.anyDay': 'an jedem Tag',
  'wizard.accessPolicy.cond.scheduleDays': 'der Versuch {days} stattfindet',
  'wizard.accessPolicy.cond.scheduleHours':
    'der Versuch {days} zwischen {from} und {to} Uhr (UTC) stattfindet',
  'wizard.accessPolicy.what.block': 'sich nicht anmelden können',
  'wizard.accessPolicy.what.mfa': 'die Identität mit einem zweiten Faktor bestätigen müssen',
  'wizard.accessPolicy.what.allow': 'sich ohne weitere Prüfung anmelden',
  'wizard.accessPolicy.sentence.always':
    'Mit dieser Regel wird {who} bei jedem Anmeldeversuch {what}.',
  'wizard.accessPolicy.sentence.when': 'Mit dieser Regel wird {who} {what}, wenn {when}.',
  'wizard.accessPolicy.sentenceTitle': 'Die Regel in einem Satz',
  'wizard.accessPolicy.suggest.block': 'Sperren',
  'wizard.accessPolicy.suggest.mfa': 'Verifizierung verlangen',
  'wizard.accessPolicy.suggest.allow': 'Zulassen',
  'wizard.accessPolicy.suggest.withCondition': '{verb}, wenn {condition}',
  'wizard.accessPolicy.suggest.plain': 'Zugang {verb}',
  'wizard.accessPolicy.err.badCidr':
    '„{range}“ ist kein gültiger Netzbereich. Schreiben Sie das Netz und seine Größe: 203.0.113.0/24 für ein ganzes Büro oder 198.51.100.7/32 für eine einzelne Adresse.',
  'wizard.accessPolicy.err.bothTimes': 'Geben Sie beide Uhrzeiten an: von wann und bis wann.',
  'wizard.accessPolicy.fix.badData':
    'Der Dienst hat eine Angabe abgelehnt. Prüfen Sie die Netzbereiche im Schritt „Wann“.',
  'wizard.accessPolicy.fix.forbidden':
    'Ihr Konto hat keine Berechtigung, die Zugriffsregeln dieser Organisation zu ändern.',
  'wizard.accessPolicy.fix.idpDown':
    'Sytue ID antwortet gerade nicht. Versuchen Sie es in einer Minute erneut.',
  'wizard.accessPolicy.risk.allowTitle': 'Diese Regel kann niemanden aussperren',
  'wizard.accessPolicy.risk.allowBody':
    'Regeln, die durchlassen, können Ihnen den Zugang nicht versperren: Sie machen nur eine Ausnahme von strengeren Regeln.',
  'wizard.accessPolicy.risk.lockoutTitle': 'Diese Regel würde Ihre ganze Organisation aussperren',
  'wizard.accessPolicy.risk.lockoutBody':
    '{sentence} Niemand könnte sich mehr bei Sytue anmelden, Sie eingeschlossen, und Sie kämen auch nicht in diese Konsole, um es rückgängig zu machen. Fügen Sie im Schritt „Wann“ eine Bedingung hinzu oder nehmen Sie im Schritt „Wer“ Ihre Administrationsgruppe aus.',
  'wizard.accessPolicy.risk.affectsYouTitle': 'Diese Regel betrifft auch Sie',
  'wizard.accessPolicy.risk.noExitTitle': 'Sie haben keinen Notausgang gelassen',
  'wizard.accessPolicy.risk.noExitBody':
    '{sentence} Trifft sie eines Tages Sie selbst, bleiben Sie aus der Konsole ausgesperrt, und niemand kann das beheben. Gehen Sie zum Schritt „Wer“ zurück und nehmen Sie Ihre Administrationsgruppe aus: Sie kommt auch dann hinein, wenn die Regel greift.',
  'wizard.accessPolicy.risk.noExitBodyMfa':
    '{sentence} Trifft sie eines Tages Sie selbst, bleiben Sie aus der Konsole ausgesperrt, und niemand kann das beheben. Achtung: Wer die Zwei-Schritt-Verifizierung noch nicht eingerichtet hat, muss sie einrichten, um sich anmelden zu können. Gehen Sie zum Schritt „Wer“ zurück und nehmen Sie Ihre Administrationsgruppe aus: Sie kommt auch dann hinein, wenn die Regel greift.',
  'wizard.accessPolicy.risk.hasExitTitle': 'Sie haben einen Notausgang',
  'wizard.accessPolicy.risk.hasExitBody':
    '{sentence} Ausgenommen: {exempt}. Sie können sich auch dann anmelden, wenn die Regel greift. Prüfen Sie, ob Sie sich mit einem dieser Konten anmelden können, bevor Sie gehen.',
  'wizard.accessPolicy.risk.hasExitBodyMfa':
    '{sentence} Ausgenommen: {exempt}. Sie können sich auch dann anmelden, wenn die Regel greift. Achtung: Wer die Zwei-Schritt-Verifizierung noch nicht eingerichtet hat, muss sie einrichten, um sich anmelden zu können. Prüfen Sie, ob Sie sich mit einem dieser Konten anmelden können, bevor Sie gehen.',
  'wizard.accessPolicy.pick.filterPlaceholder': 'Filtern …',
  'wizard.accessPolicy.pick.filterAria': 'Liste filtern',
  'wizard.accessPolicy.pick.noMatches': 'Keine Treffer.',
  'wizard.accessPolicy.action.mfaTitle': 'Eine zusätzliche Prüfung verlangen',
  'wizard.accessPolicy.action.mfaBody':
    'Die Person kommt hinein, muss aber vorher mit ihrem zweiten Faktor bestätigen, dass sie es wirklich ist (App auf dem Smartphone oder Sicherheitsschlüssel). Das ist der häufigste Fall.',
  'wizard.accessPolicy.action.blockTitle': 'Nicht hineinlassen',
  'wizard.accessPolicy.action.blockBody':
    'Sie sieht eine Meldung „Zugriff verweigert“ und kommt nicht weiter. Nutzen Sie das für Situationen, die es nie geben dürfte.',
  'wizard.accessPolicy.action.allowTitle': 'Einfach durchlassen',
  'wizard.accessPolicy.action.allowBody':
    'Sie kommt direkt hinein. Das dient als Ausnahme von einer strengeren Regel, zum Beispiel aus dem Büronetz.',
  'wizard.accessPolicy.step.who': 'Wer',
  'wizard.accessPolicy.step.when': 'Wann',
  'wizard.accessPolicy.step.what': 'Was passiert',
  'wizard.accessPolicy.step.review': 'Übersicht',
  'wizard.accessPolicy.step.done': 'Fertig',
  'wizard.accessPolicy.who.heading': 'Wen betrifft diese Regel?',
  'wizard.accessPolicy.who.description':
    'Entscheiden Sie zuerst, für wen sie gilt. Weiter unten können Sie die Personen ausnehmen, die sie nie treffen darf.',
  'wizard.accessPolicy.who.allTitle': 'Alle',
  'wizard.accessPolicy.who.allBody': 'Sie gilt für alle, die sich in Ihrer Organisation anmelden.',
  'wizard.accessPolicy.who.someTitle': 'Nur bestimmte Personen oder Gruppen',
  'wizard.accessPolicy.who.someBody':
    'Sie gilt nur für die, die Sie auswählen. Alle anderen merken nichts davon.',
  'wizard.accessPolicy.who.groupsLabel': 'Betroffene Gruppen',
  'wizard.accessPolicy.who.usersLabel': 'Betroffene Personen',
  'wizard.accessPolicy.who.noGroups': 'In Ihrer Organisation gibt es noch keine Gruppen.',
  'wizard.accessPolicy.who.noUsers': 'Es ist niemand vorhanden.',
  'wizard.accessPolicy.who.pickAtLeastOne':
    'Wählen Sie mindestens eine Gruppe oder eine Person, oder gehen Sie zurück zu „Alle“.',
  'wizard.accessPolicy.exempt.heading': 'Wer immer ausgenommen ist',
  'wizard.accessPolicy.exempt.description':
    'Das ist Ihr Notausgang: Diese Konten kommen auch dann hinein, wenn die Regel greift. Nehmen Sie hier Ihre Administrationsgruppe aus, damit Sie sich nicht selbst aus der Konsole aussperren.',
  'wizard.accessPolicy.exempt.groupsLabel': 'Ausgenommene Gruppen',
  'wizard.accessPolicy.exempt.usersLabel': 'Ausgenommene Personen',
  'wizard.accessPolicy.exempt.none':
    'Sie haben niemanden ausgenommen. Trifft diese Regel am Ende Sie selbst, bleiben Sie ausgesperrt und können sie nicht zurücknehmen.',
  'wizard.accessPolicy.exempt.some': 'Ausgenommen: {names}. Sie können sich immer anmelden.',
  'wizard.accessPolicy.when.heading': 'In welchen Situationen gilt sie?',
  'wizard.accessPolicy.when.description':
    'Kreuzen Sie nur an, was Sie brauchen. Ohne Häkchen gilt die Regel immer, wenn diese Personen sich anmelden wollen.',
  'wizard.accessPolicy.when.networkTitle': 'Aus welchem Netz sie sich verbinden',
  'wizard.accessPolicy.when.networkBody':
    'Tragen Sie die Netze ein, die Sie kennen (Ihr Büro, das VPN …), und wählen Sie, ob die Regel innerhalb oder außerhalb greifen soll.',
  'wizard.accessPolicy.when.networksLabel': 'Bekannte Netze',
  'wizard.accessPolicy.when.networksOk': {
    one: '{count} Netz erkannt.',
    other: '{count} Netze erkannt.',
  },
  'wizard.accessPolicy.when.networksHint':
    'Eines pro Zeile. Sie bekommen sie von der Person, die Ihr Firmennetz betreut. Leer lassen, um das Netz nicht zu prüfen.',
  'wizard.accessPolicy.when.outsideTitle': 'Wenn sie AUSSERHALB dieser Netze sind',
  'wizard.accessPolicy.when.outsideBody':
    'Das ist der Normalfall: schützen, was außerhalb des Büros passiert (zu Hause, Hotels, öffentliche Netze).',
  'wizard.accessPolicy.when.insideTitle': 'Wenn sie INNERHALB dieser Netze sind',
  'wizard.accessPolicy.when.insideBody':
    'Gilt nur für alle, die sich aus diesen Netzen verbinden. Nützlich zusammen mit der Aktion „Einfach durchlassen“.',
  'wizard.accessPolicy.when.deviceTitle': 'Von welchem Gerät',
  'wizard.accessPolicy.when.deviceSwitch': 'Nur wenn das Gerät nicht vertrauenswürdig ist',
  'wizard.accessPolicy.when.deviceBody':
    'Jede Person markiert ihre gewohnten Geräte unter „Geräte“ als vertrauenswürdig. Ist das hier eingeschaltet, greift die Regel nur bei Geräten, die nicht markiert sind: ein geliehener Rechner, ein neues Smartphone, ein Internetcafé.',
  'wizard.accessPolicy.when.appsTitle': 'In welchen Anwendungen',
  'wizard.accessPolicy.when.appsLabel': 'Anwendungen',
  'wizard.accessPolicy.when.appsHint':
    'Kennungen der Anwendungen, durch Leerzeichen getrennt. Leer lassen, damit sie für alle gilt (am häufigsten).',
  'wizard.accessPolicy.when.timeTitle': 'Zu welcher Zeit',
  'wizard.accessPolicy.when.timeBody':
    'Lassen Sie die Tage ohne Häkchen und die Uhrzeiten leer, um den Kalender nicht zu prüfen. Die Uhrzeiten gelten in UTC, nicht in der Ortszeit der jeweiligen Person.',
  'wizard.accessPolicy.when.daysLegend': 'Tage',
  'wizard.accessPolicy.when.from': 'Von',
  'wizard.accessPolicy.when.to': 'Bis',
  'wizard.accessPolicy.when.soFarTitle': 'So steht es bisher',
  'wizard.accessPolicy.when.soFarNone':
    'Ohne Bedingungen gilt die Regel immer, wenn diese Personen sich anmelden wollen.',
  'wizard.accessPolicy.when.soFarSome': 'Sie gilt, wenn {when}.',
  'wizard.accessPolicy.what.heading': 'Was soll in diesen Fällen passieren?',
  'wizard.accessPolicy.what.description':
    'Wählen Sie, was die Person vorfindet, wenn die Regel greift.',
  'wizard.accessPolicy.what.strictestWins':
    'Greifen mehrere Regeln gleichzeitig, gewinnt die strengste: Sperren schlägt Verifizierung verlangen, und Verifizierung verlangen schlägt Durchlassen.',
  'wizard.accessPolicy.summary.who': 'Wen sie betrifft',
  'wizard.accessPolicy.summary.exempt': 'Wer ausgenommen ist',
  'wizard.accessPolicy.summary.nobody': 'Niemand',
  'wizard.accessPolicy.summary.when': 'Wann sie gilt',
  'wizard.accessPolicy.summary.whenAlways': 'Bei jedem Anmeldeversuch',
  'wizard.accessPolicy.summary.whenSome': 'Wenn {when}',
  'wizard.accessPolicy.summary.what': 'Was passiert',
  'wizard.accessPolicy.summary.state': 'Status',
  'wizard.accessPolicy.summary.stateOn': 'Gilt, sobald Sie sie speichern',
  'wizard.accessPolicy.summary.stateOff': 'Gespeichert, aber nicht angewendet',
  'wizard.accessPolicy.review.headingNew': 'Regel prüfen und speichern',
  'wizard.accessPolicy.review.headingEdit': 'Änderungen prüfen',
  'wizard.accessPolicy.review.description':
    'Das wird angewendet. Sie können vor dem Speichern alles ändern.',
  'wizard.accessPolicy.review.saveNew': 'Regel anlegen',
  'wizard.accessPolicy.review.saveEdit': 'Änderungen speichern',
  'wizard.accessPolicy.review.understood':
    'Mir ist klar, dass sich niemand mehr anmelden kann, und ich will sie trotzdem speichern',
  'wizard.accessPolicy.review.nameLabel': 'Name der Regel',
  'wizard.accessPolicy.review.nameHint':
    'So sehen Sie sie in der Liste. Lassen Sie das Feld leer, nennen wir sie „{suggested}“.',
  'wizard.accessPolicy.review.priorityLabel': 'Auswertungsreihenfolge',
  'wizard.accessPolicy.review.priorityHint':
    'Ändert nur die Reihenfolge, in der die Regeln geprüft werden: Die kleinste Zahl kommt zuerst. Sie können sie später in der Liste mit den Pfeilen verschieben.',
  'wizard.accessPolicy.review.enableLabel': 'Regel sofort anwenden',
  'wizard.accessPolicy.review.enableOn': 'Sie wird ab der nächsten Anmeldung ausgewertet.',
  'wizard.accessPolicy.review.enableOff':
    'Sie wird ausgeschaltet gespeichert: Sie können sie jetzt vorbereiten und jederzeit in der Liste einschalten.',
  'wizard.accessPolicy.done.headingNew': 'Regel angelegt',
  'wizard.accessPolicy.done.headingEdit': 'Änderungen gespeichert',
  'wizard.accessPolicy.done.bodyOn': '{sentence} Sie wird bereits bei jeder Anmeldung ausgewertet.',
  'wizard.accessPolicy.done.bodyOff':
    '{sentence} Sie ist gespeichert, aber ausgeschaltet: Schalten Sie sie jederzeit in der Liste ein.',
  'wizard.accessPolicy.done.checkTitle': 'Prüfen Sie es, bevor Sie gehen',
  'wizard.accessPolicy.done.checkBody':
    'Öffnen Sie ein privates Browserfenster und melden Sie sich mit einem Konto an, das die Regel betrifft. So sehen Sie dasselbe wie Ihr Team und bestätigen, dass Sie weiterhin Zugang haben.',
  'wizard.accessPolicy.done.checkBodyExempt':
    'Öffnen Sie ein privates Browserfenster und melden Sie sich mit einem Konto an, das die Regel betrifft. So sehen Sie dasselbe wie Ihr Team und bestätigen, dass Sie mit den ausgenommenen Konten ({names}) weiterhin Zugang haben.',
  'wizard.accessPolicy.done.back': 'Zurück zu den Regeln',

  // --- Plattformverwaltung (globaler Geltungsbereich) ---
  'nav.platform': 'Plattform',
  'page.platform': 'Plattformverwaltung',
  // Conexiones con terceros (credenciales OAuth de la plataforma)
  'conn.title': 'Verbindungen zu Drittanbietern',
  'conn.intro':
    'Zugangsdaten, mit denen sich Sytue bei jedem Anbieter ausweist. Damit gelingt Ihren Kunden das Verbinden oder Migrieren von Google Workspace oder Microsoft 365 mit einem Klick. Ohne sie muss jede Organisation eine eigene Anwendung beim Anbieter registrieren.',
  'conn.add': 'Anbieter hinzufügen',
  'conn.edit': 'Bearbeiten',
  'conn.remove': 'Entfernen',
  'conn.empty': 'Noch kein Anbieter konfiguriert',
  'conn.emptyBody':
    'Solange keiner registriert ist, hängt jede Verbindung davon ab, dass der Kunde eigene Zugangsdaten mitbringt.',
  'conn.redirectUri': 'Beim Anbieter zu hinterlegende Redirect-URI',
  'conn.redirectUriHelp':
    'Für alle Anbieter dieselbe. Eine Abweichung ist die häufigste Ursache für eine fehlgeschlagene Zustimmung, und der Anbieter meldet nur «redirect_uri_mismatch».',
  // Cómo conseguir el par de credenciales de cada proveedor: cuatro pasos dentro
  // del propio diálogo, que es donde hacen falta.
  'conn.guide.step1':
    'Öffnen Sie die Entwicklerkonsole von {provider} und legen Sie eine OAuth-App an.',
  'conn.guide.open': 'Konsole öffnen',
  'conn.guide.type': 'Anwendungstyp',
  'conn.guide.step2': 'Tragen Sie dort diese Rücksprung-URL ein, genau so:',
  'conn.guide.copy': 'Kopieren',
  'conn.guide.copied': 'Kopiert',
  'conn.guide.step3': 'Kopieren Sie die Client-ID und das Secret, die Sie bekommen.',
  'conn.guide.step4':
    'Fügen Sie beides unten ein und speichern Sie. Das Secret wird verschlüsselt gespeichert und nie wieder angezeigt.',
  'conn.guide.troubleshoot':
    '«invalid_client» heißt, die Client-ID stimmt nicht mit der dortigen überein; «redirect_uri_mismatch», die URL oben.',
  'nav.connections': 'Verbindungen',
  'conn.col.provider': 'Anbieter',
  'conn.col.secret': 'Geheimnis',
  'conn.col.updated': 'Letzte Änderung',
  'conn.secret.set': 'Hinterlegt',
  'conn.secret.public': 'Öffentlicher Client (PKCE)',
  'conn.addTitle': 'Anwendung eines Anbieters registrieren',
  'conn.editTitle': 'Zugangsdaten bearbeiten',
  'conn.field.provider': 'Anbieter',
  'conn.field.secretHelp':
    'Leer lassen, wenn der Anbieter die Anwendung als öffentlichen Client registriert hat und allein auf PKCE setzt.',
  'conn.field.secretKeepHelp':
    'Leer lassen, um das hinterlegte Geheimnis zu behalten. Viele Anbieter zeigen es nur einmal an.',
  'conn.toast.removed': 'Anbieter entfernt',
  'conn.toast.failed': 'Konnte nicht gespeichert werden',
  'conn.error.forbidden': 'Nur für die Plattform-Administration',
  'conn.error.forbiddenBody':
    'Diese Zugangsdaten gelten für alle Kunden und erfordern daher die Plattform-Freigabeliste und einen zweiten Faktor.',
  'conn.error.unavailable': 'In dieser Installation nicht konfiguriert',
  'conn.error.unavailableBody':
    'Das Betreiber-Token für Sytue Integrations fehlt, daher lassen sich die Zugangsdaten hier nicht verwalten.',
  'conn.templates.title': 'Integrationsverfügbarkeit in der Suite',
  'conn.templates.intro':
    'Aktivieren oder deaktivieren Sie die Verfügbarkeit für jeden Connector in der Suite und den Organisationen. Nur hier aktivierte Integrationen werden in Sytue Admin angezeigt und können verbunden oder migriert werden.',
  'conn.templates.empty': 'Keine Integrationen im Katalog',
  'conn.templates.emptyBody': 'Der globale Connector-Katalog hat keine registrierten Vorlagen.',
  'conn.templates.tableCaption': 'Integrationsverfügbarkeit',

  'platform.tab.orgs': 'Organisationen',
  'platform.tab.usage': 'Nutzung',
  'platform.tab.merges': 'Zusammenführungen',

  // Visor de lo que está fallando (mig 0049): problemas agrupados, no líneas.
  'platform.tab.versions': 'Versionen',
  'platform.versions.title': 'Was gerade läuft',
  'platform.versions.unavailable': 'Die Versionen konnten nicht gelesen werden',
  'platform.versions.empty': 'Keine Komponenten zu prüfen',
  'platform.versions.emptyHint':
    'Das Chart hat keinen Komponentenkatalog übergeben, also gibt es niemanden zu fragen. Prüfen Sie global.components im Umbrella-Chart.',
  'platform.versions.refresh': 'Aktualisieren',
  'platform.versions.upToDate': 'Im Gleichschritt',
  'platform.versions.behind': 'Abweichend',
  'platform.versions.kind.service': 'Dienst',
  'platform.versions.kind.surface': 'Web',
  'platform.versions.col.component': 'Komponente',
  'platform.versions.col.release': 'Version',
  'platform.versions.col.commit': 'Commit',
  'platform.versions.col.status': 'Status',
  'platform.versions.kpi.expected': 'Mehrheitsversion',
  'platform.versions.kpi.upToDate': 'Im Gleichschritt',
  'platform.versions.kpi.behind': 'Abweichend',
  'platform.versions.kpi.silent': 'Ohne Antwort',
  'platform.tab.logs': 'Was gerade fehlschlägt',
  'logs.kpi.errors1h': 'Fehler in der letzten Stunde',
  'logs.kpi.errors1hHint': 'Ist das nicht null, passiert gerade etwas.',
  'logs.kpi.errors24h': 'Fehler (24 Std.)',
  'logs.kpi.warns24h': 'Warnungen (24 Std.)',
  'logs.kpi.services': 'Betroffene Dienste',
  'logs.kpi.servicesHint': 'Von den elf der Suite.',
  'logs.trend.title': 'Letzte 24 Stunden',
  'logs.trend.label': 'Fehler und Warnungen pro Stunde der letzten 24 Stunden',
  'logs.trend.footer':
    'Fehler in Rot, Warnungen darunter. Leere Stunden werden ebenfalls gezeichnet.',
  'logs.trend.errors': {
    one: '{count} Fehler',
    other: '{count} Fehler',
  },
  'logs.trend.warns': {
    one: '{count} Warnung',
    other: '{count} Warnungen',
  },
  'logs.list.title': 'Probleme, gruppiert',
  'logs.filter.level': 'Stufe',
  'logs.filter.allLevels': 'Fehler und Warnungen',
  'logs.filter.service': 'Dienst',
  'logs.filter.allServices': 'Alle Dienste',
  'logs.filter.search': 'In der Meldung suchen',
  'logs.level.error': 'Fehler',
  'logs.level.warn': 'Warnung',
  'logs.times': 'mal',
  'logs.since': 'seit {when}',
  'logs.last': 'zuletzt {when}',
  'logs.showDetail': 'Details',
  'logs.hideDetail': 'Ausblenden',
  'logs.empty': 'Nichts schlägt fehl',
  'logs.emptyHint': 'Kein Fehler und keine Warnung im gewählten Zeitraum.',
  'logs.unavailable': 'Das Protokoll lässt sich nicht lesen',
  'logs.unavailableHint':
    'Sytue ID hat nicht geantwortet. Die Dienste schreiben weiter hinein; ausgefallen ist nur diese Ansicht.',
  'platform.tab.admins': 'Globale Admins',
  'platform.orgs.title': 'Alle Organisationen',
  'platform.orgs.filter': 'Nach Name oder Kennung filtern',
  'platform.orgs.empty': 'Keine Organisation entspricht dem Filter.',
  'platform.col.org': 'Organisation',
  'platform.col.status': 'Status',
  'platform.col.capacity': 'Personen / Plätze',
  'platform.col.owner': 'Eigentum',
  'platform.col.actions': 'Aktionen',
  'platform.col.merge': 'Zusammenführung',
  'platform.col.progress': 'Fortschritt',
  'platform.col.email': 'E-Mail',
  'platform.col.reason': 'Grund',
  'platform.col.since': 'Seit',
  'platform.status.active': 'Aktiv',
  'platform.status.suspended': 'Gesperrt',
  'platform.status.deleted': 'Gelöscht',
  'platform.status.merged': 'Zusammengeführt',
  'platform.action.grantSeats': 'Plätze gewähren',
  'platform.action.suspend': 'Sperren',
  'platform.action.delete': 'Löschen',
  'platform.prompt.deleteTitle': 'Diese Organisation löschen',
  'platform.prompt.deleteHint':
    'Sie stellt den Dienst ein und verschwindet aus dem Tagesgeschäft. Ihre Spuren bleiben erhalten, damit nachvollziehbar bleibt, was aus ihr wurde; eine Reaktivierung stellt sie wieder her. Erfordert die Unterschrift einer zweiten globalen Administration.',
  'platform.action.reactivate': 'Reaktivieren',
  'platform.action.merge': 'Zusammenführen',
  'platform.action.resume': 'Fortsetzen',
  'platform.usage.orgs': 'Organisationen',
  'platform.usage.orgsActive': 'Aktiv',
  'platform.usage.orgsSuspended': 'Gesperrt',
  'platform.usage.users': 'Aktive Personen',
  'platform.usage.users30d': 'Angemeldet (30 Tage)',
  'platform.usage.seatsSold': 'Verkaufte Plätze',
  'platform.usage.seatsGranted': 'Geschenkte Plätze',
  'platform.usage.subs': 'Aktive Abonnements',
  'platform.merges.title': 'Zusammenführungen von Organisationen',
  'platform.merges.empty': 'Es wurde noch keine Zusammenführung durchgeführt.',
  'platform.merge.state.pending': 'Ausstehend',
  'platform.merge.state.running': 'Läuft',
  'platform.merge.state.completed': 'Abgeschlossen',
  'platform.merge.state.failed': 'Fehlgeschlagen',
  'platform.merge.state.aborted': 'Abgebrochen',
  'platform.admins.title': 'Plattformadministratoren',
  'platform.seats.count': 'Plätze',
  'platform.seats.kind': 'Art',
  'platform.seats.kind.goodwill': 'Kulanz',
  'platform.seats.kind.employee': 'Sytue-Team',
  'platform.seats.kind.trial': 'Test',
  'platform.seats.kind.migration': 'Migration',
  'platform.seats.reason': 'Grund (erforderlich)',
  'platform.seats.expires': 'Läuft ab (optional)',
  'platform.merge.warning':
    'Die Zusammenführung ist unumkehrbar: Mitglieder und sämtliche Daten der Quellorganisation wechseln zur Zielorganisation, und die Quelle wird geschlossen.',
  'platform.merge.target': 'Zielorganisation',
  'platform.merge.confirm': 'Geben Sie {slug} ein, um zu bestätigen',
  'platform.merge.checking': 'Es wird geprüft, ob diese Zusammenführung möglich ist …',
  'platform.merge.checkFailed':
    'Es konnte nicht geprüft werden, ob diese Zusammenführung möglich ist. Es wurde nichts beantragt; versuchen Sie es gleich noch einmal.',
  'platform.merge.supported':
    'Es wurde keine Blockade gefunden, die diese Version erkennen kann. Bei der Freigabe und unmittelbar vor dem Start wird erneut geprüft; taucht während des Verschiebens etwas auf, das kollidiert, hält die Zusammenführung an, ohne etwas zu verlieren, und kann fortgesetzt werden. Hält sie beim Fortsetzen erneut am selben doppelten Schlüssel an, hilft Fortsetzen nicht: Es muss in der Datenbank dieses Dienstes gelöst werden, und bis dahin kann keine der beiden Organisationen Quellen einfrieren oder den Tresor, Matrix oder den privaten Eingang einrichten.',
  'platform.merge.blocked.title': 'Diese Zusammenführung wird in dieser Version nicht unterstützt',
  'platform.merge.blocked.hint':
    'Es wurde nichts beantragt und niemand um Freigabe gebeten. Das kann diese Version nicht verschieben:',
  'platform.merge.unverified.title':
    'Es konnte nicht geprüft werden, ob diese Zusammenführung möglich ist',
  'platform.merge.unverified.hint':
    'Es wurde nichts beantragt. Was nicht geprüft werden konnte, gilt nicht als in Ordnung; jeder Dienst sagt, ob ein erneuter Versuch genügt oder ob es dort behoben werden muss:',
  'platform.merge.blocked.org.source': 'Quelle',
  'platform.merge.blocked.org.target': 'Ziel',
  'platform.merge.blocked.people': { one: '{count} Person', other: '{count} Personen' },
  'platform.merge.blocked.rows': { one: '{count} Datensatz', other: '{count} Datensätze' },
  'platform.merge.blocked.gone': {
    one: '{count} davon hat kein Konto mehr und kann nichts freigeben; das blockiert, bis Sytue es entfernen kann',
    other:
      '{count} davon haben kein Konto mehr und können nichts freigeben; das blockiert, bis Sytue es entfernen kann',
  },
  'platform.merge.blocked.restorable': {
    one: '{count} davon hat ein gekündigtes, aber noch wiederherstellbares Konto: Solange es gekündigt ist, kann die Person nichts tun, aber eine Administration ihrer Organisation kann es innerhalb der Frist wiederherstellen',
    other:
      '{count} davon haben ein gekündigtes, aber noch wiederherstellbares Konto: Solange es gekündigt ist, können sie nichts tun, aber eine Administration ihrer Organisation kann es innerhalb der Frist wiederherstellen',
  },
  'platform.merge.blocked.external': {
    one: '{count} davon ist kein Sytue-ID-Konto, daher kann es niemand über ein Konto freigeben',
    other:
      '{count} davon sind keine Sytue-ID-Konten, daher kann es niemand über ein Konto freigeben',
  },
  'platform.merge.blocked.kind.fuente': 'Private Quelle eingefroren oder in Kopie',
  'platform.merge.blocked.kind.copia': 'Aufbewahrte Kopien einer privaten Quelle',
  'platform.merge.blocked.kind.enLasDos':
    'Dieselbe Person mit einem Zustand in beiden Organisationen, der sich nicht zusammenlegen lässt',
  'platform.merge.blocked.kind.boveda': 'Verschlüsselter Tresor',
  'platform.merge.blocked.kind.entrada': 'Verschlüsselter privater Eingang',
  'platform.merge.blocked.kind.matrix': 'Rooms-Speicher (Matrix)',
  'platform.merge.blocked.kind.documentos': 'Ende-zu-Ende-verschlüsselte Dokumente',
  'platform.merge.blocked.kind.choque': 'In beiden Organisationen vorhandener Schlüssel',
  'platform.merge.blocked.kind.rechazo': 'Der Dienst kann es so nicht zusammenführen',
  'platform.merge.blocked.kind.retencion':
    'Kopien, die niemand mehr liest, durch eine Beweissicherung erhalten',
  'platform.merge.blocked.kind.otro': 'An die Organisation gebundene Daten',
  'platform.merge.blocked.help.fuente':
    'Nur die jeweilige Person kann sie freigeben, und hier ist nicht sicher, dass die Freigabe die Blockade aufhebt: Entweder lässt sie sich nicht freigeben (E-Mail), oder ihre Kopien lassen sich nicht entfernen, oder bei einer dieser Personen bliebe etwas anderes, das blockiert (ihr Zustand in der anderen Organisation, ihr privater Eingang…). Bitten Sie deshalb niemanden um die Freigabe.',
  'platform.merge.blocked.help.fuenteSoltable':
    'Nur die jeweilige Person kann sie freigeben, und das ist ihre Entscheidung: Der Server kehrt zum Stand beim Einfrieren zurück, und was danach geschrieben wurde, bleibt nur auf ihren Geräten. Gibt sie sie frei, blockiert diese Zeile die Zusammenführung nicht mehr.',
  'platform.merge.blocked.help.copia':
    'Es sind Kopien einer Quelle, die noch genutzt wird, oder eines Produkts, das sie nicht entfernen kann. Kopien, die niemandem mehr dienen, erscheinen hier nicht: Die Zusammenführung löscht sie.',
  'platform.merge.blocked.help.enLasDos':
    'Das Zusammenlegen des Zustands derselben Person aus beiden Organisationen wird noch nicht unterstützt: Beide haben einen Freigabeverlauf, oder eine hat ihn und an der anderen hängen Kopien, die niemand liest.',
  'platform.merge.blocked.help.cifrado':
    'Nicht unterstützt: Die Verschlüsselung enthält die Organisation, und der Server kann sie nicht neu erstellen.',
  'platform.merge.blocked.help.choque':
    'Nicht unterstützt: Beide Organisationen haben denselben Schlüssel, und die Zusammenführung wählt nicht aus, welcher bleibt; das Verschieben würde sie mittendrin anhalten. Von hier aus lässt sich nichts tun, ohne Daten zu verlieren: Es wird in diesem Dienst behoben, indem man ihm beibringt, sie zusammenzuführen.',
  'platform.merge.blocked.help.rechazo':
    'Nicht unterstützt, so wie die Daten sind. Der Dienst erklärt es so: „{detail}“. Beim Verschieben würde er dasselbe tun; wenn es sich beheben lässt, dann in diesem Dienst, und danach wird erneut geprüft.',
  'platform.merge.blocked.help.retencion':
    'Die Zusammenführung würde diese Kopien löschen, und eine Beweissicherung für diese Personen oder für die ganze Organisation verlangt, sie zu behalten. Zusammenführen ist erst möglich, wenn die Beweissicherung aufgehoben ist; danach wird erneut geprüft.',
  'platform.merge.blocked.help.otro':
    'Nicht unterstützt: Die Zusammenführung kann diese Daten nicht verschieben.',
  'platform.merge.dead.title': 'Blockiert nicht, ist aber gut zu wissen',
  'platform.merge.dead.purge':
    'Niemand kann sie mehr lesen: Sie gehören zu einer Epoche, die nicht mehr die aktuelle ist. Die Zusammenführung löscht sie, weil sich die Quelle sonst nicht verschieben lässt, und hält das im Protokoll fest.',
  'platform.merge.dead.keep':
    'Niemand kann sie mehr lesen: Sie gehören zu einer Epoche, die nicht mehr die aktuelle ist. Sie stören nicht und bleiben, wo sie sind.',
  'platform.merge.problem.sinConexion':
    '{service}: keine Verbindung zum Prüfen. Das ist meist vorübergehend: Versuchen Sie es gleich noch einmal.',
  'platform.merge.problem.sinPolitica':
    '{service}: enthält Tabellen ohne Zusammenführungsvertrag, und ein erneuter Versuch ändert daran nichts: Er muss in diesem Dienst ergänzt werden.',
  'platform.merge.problem.claveNoComprobable':
    '{service}: hat einen eindeutigen Schlüssel, den diese Version nicht prüfen kann, und ein erneuter Versuch ändert daran nichts: Es muss in diesem Dienst behoben werden.',
  'platform.merge.problem.otro': '{service}: konnte nicht geprüft werden.',
  'platform.merge.problem.error':
    '{service}: die Prüfung ist vorübergehend fehlgeschlagen (ein Ausfall, eine Sperre, fehlende Ressourcen); versuchen Sie es gleich noch einmal.',
  'platform.merge.problem.errorPersistente':
    '{service}: die Prüfung schlägt jedes Mal gleich fehl, und ein erneuter Versuch ändert daran nichts: Es muss in diesem Dienst behoben werden.',
  'platform.merge.problem.trasRechazo':
    '{service}: Außerdem haben beide Organisationen doppelte Schlüssel, bei denen unklar ist, ob dieser Dienst sie zusammenführen würde, weil er vorher abgelehnt hat. Sie zeigen sich bei der nächsten Prüfung, sobald seine Ablehnung behoben ist.',
  'platform.merge.roomsUnconfirmed':
    'Rooms hat nicht bestätigt, dass die Mitglieder der Quellorganisation keinen Zugriff mehr auf Rooms haben, deshalb wurden sie nicht verschoben und können sich weiterhin in der Quelle anmelden. Die Daten sind bereits im Ziel, und die Zusammenführung ist angehalten; setzen Sie sie fort, sobald Rooms antwortet.',
  'platform.merge.callsUnconfirmed':
    'Rooms hat nicht bestätigt, dass die von der Zusammenführung betroffenen Anrufe beendet wurden, deshalb wurde sie vor diesem Schritt angehalten: Was bis dahin verschoben wurde, ist bereits im Ziel, und die Personen der Quellorganisation sind weiterhin dort und können sich anmelden. Setzen Sie sie fort, sobald Rooms antwortet; hält sie bei laufendem Rooms erneut hier an, prüfen Sie die Verbindung zwischen Sytue ID und Rooms.',
  'platform.merge.cancelled':
    'Am {when} abgebrochen, bevor Daten verschoben wurden: {reason}. Es wurde nichts gelöscht, und beide Organisationen sind unverändert.',
  'platform.merge.cancelledNoReason':
    'Abgebrochen, bevor Daten verschoben wurden. Es wurde nichts gelöscht, und beide Organisationen sind unverändert.',
  'platform.prompt.statusReason': 'Grund für diese Änderung:',
  'platform.toast.statusSaved': 'Status aktualisiert.',
  'platform.toast.seatsGranted': 'Plätze gewährt.',
  'platform.toast.mergeStarted': 'Zusammenführung gestartet.',
  'platform.toast.failed': 'Der Vorgang konnte nicht abgeschlossen werden.',
  'platform.error.forbidden': 'Sie können nicht auf die Plattformverwaltung zugreifen',
  'platform.error.unavailable': 'Die Plattformverwaltung ist nicht verfügbar',
  'platform.error.unavailableHint':
    'Sytue ID hat nicht geantwortet. Versuchen Sie es gleich erneut.',

  // Los tres 403 de esta API, separados: llevan a sitios distintos.
  'platform.error.mfa': 'Melden Sie sich erneut mit Ihrem zweiten Faktor an',
  'platform.error.mfaHint':
    'Ihr Konto hat globale Administrationsrechte, aber diese Sitzung nutzte keine Zwei-Schritt-Verifizierung. Melden Sie sich ab und mit ihr wieder an.',
  'platform.error.signOut': 'Abmelden',
  'platform.error.notAllowlisted':
    'Dieses Konto steht nicht auf der Plattform-Allowlist. Ein anderes Konto mit globalen Administrationsrechten muss es hinzufügen; ein zweiter Faktor ändert daran nichts.',

  // Befristete Erhöhung des globalen Geltungsbereichs (PIM).
  'platform.pim.gateTitle': 'Erhöhen Sie sich, um die Plattform zu verwalten',
  'platform.pim.gateBody':
    'Globale Administrationsrechte bedeuten, dass Sie sich erhöhen können – nicht, dass es schon geschehen ist. Fordern Sie ein Zeitfenster an, nennen Sie den Grund, und es endet von selbst.',
  'platform.pim.elevate': 'Erhöhen',
  'platform.pim.stepDown': 'Zurückstufen',
  'platform.pim.modalTitle': 'Auf Plattform-Geltungsbereich erhöhen',
  'platform.pim.justification': 'Wofür Sie ihn brauchen (erforderlich)',
  'platform.pim.justificationHint':
    'Das bleibt im Protokoll. In einigen Monaten ist es die einzige Antwort darauf, warum sich jemand erhöht hat.',
  'platform.pim.duration': 'Für wie lange',
  'platform.pim.duration.minutes': { one: '{count} Minute', other: '{count} Minuten' },
  'platform.pim.duration.hours': { one: '{count} Stunde', other: '{count} Stunden' },
  'platform.pim.active': 'Plattform-Geltungsbereich aktiv',
  'platform.pim.remaining': {
    one: 'Noch {count} Minute',
    other: 'Noch {count} Minuten',
  },
  'platform.pim.expiringSoon': 'Weniger als eine Minute übrig',
  'platform.pim.toast.elevated': 'Sie sind erhöht. Es endet von selbst.',
  'platform.pim.toast.steppedDown': 'Sie sind nicht mehr erhöht.',
  'platform.pim.history': 'Verlauf der Erhöhungen',
  'platform.pim.history.empty': 'Bisher hat sich niemand erhöht.',
  'platform.pim.col.who': 'Wer',
  'platform.pim.col.when': 'Wann',
  'platform.pim.col.window': 'Zeitfenster',
  'platform.pim.state.active': 'Aktiv',
  'platform.pim.state.expired': 'Beendet',
  'platform.pim.state.revoked': 'Zurückgestuft',

  // Detalle de una organización y sus plazas regaladas.
  'platform.detail.namespace': 'Namensraum',
  'platform.detail.grants': 'Geschenkte Plätze',
  'platform.detail.noGrants': 'Dieser Organisation wurden keine Plätze geschenkt.',
  'platform.detail.grantForever': 'Ohne Enddatum',
  'platform.detail.grantExpired': 'Abgelaufen',
  'platform.detail.grantRevoked': 'Entzogen',
  'platform.detail.revokeGrant': 'Entziehen',
  'platform.seats.revoked': 'Plätze entzogen.',

  // Qué está desplegado (release y commit horneados en la imagen).
  'platform.version.unbuilt': 'Von Hand gebaut',
  'platform.version.unreachable': 'Hat nicht geantwortet',

  // Revisión periódica del alcance global (mig 0047).
  'platform.review.col.reviewed': 'Zuletzt geprüft',
  'platform.review.confirm': 'Wird weiterhin gebraucht',
  'platform.review.done': 'Geprüft.',
  'platform.review.notYourself':
    'Ihren eigenen Geltungsbereich prüft ein anderes Konto mit globalen Administrationsrechten',
  'platform.review.overdue': { one: 'Über {count} Tag', other: 'Über {count} Tage' },
  'platform.review.pending': {
    one: '{count} globaler Zugang zu prüfen',
    other: '{count} globale Zugänge zu prüfen',
  },
  'platform.review.pendingHint':
    'Es wurde nichts entzogen. Jemand muss prüfen, ob sie noch sinnvoll sind.',

  // Segunda persona para lo irreversible (mig 0046).
  'platform.tab.approvals': 'Freigaben',
  'platform.approval.title': 'Vorgänge, die auf eine zweite Person warten',
  'platform.approval.intro':
    'Eine Organisation zu sperren schließt ein ganzes Unternehmen aus, und eine Zusammenführung lässt sich nicht rückgängig machen. Wer so etwas beantragt, kann es nicht selbst freigeben.',
  'platform.approval.empty': 'Es wartet nichts auf Freigabe.',
  'platform.approval.approve': 'Freigeben und ausführen',
  'platform.approval.reject': 'Ablehnen',
  'platform.approval.col.requester': 'Beantragt von',
  'platform.approval.action.org.suspend': 'Organisation sperren',
  'platform.approval.action.org.delete': 'Organisation löschen',
  'platform.approval.action.org.merge': 'Organisationen zusammenführen',
  'platform.approval.action.platform.admin.grant': 'Globalen Bereich gewähren',
  'platform.approval.state.pending': 'Wartet',
  'platform.approval.state.executed': 'Erledigt',
  'platform.approval.state.rejected': 'Abgelehnt',
  'platform.approval.state.expired': 'Abgelaufen',
  'platform.approval.state.failed': 'Nicht ausgeführt',
  'platform.approval.queued': 'Wartet auf eine zweite Person',
  'platform.approval.queuedHint':
    'Es ist noch nichts passiert. Ein anderes Konto mit globalen Administrationsrechten muss freigeben, und es läuft in einem Tag ab.',
  'platform.approval.samePerson': 'Sie können nicht freigeben, was Sie selbst beantragt haben',
  'platform.approval.mergeBlocked':
    'Diese Zusammenführung ist jetzt nicht möglich: {services} enthalten Daten, die diese Version nicht verschieben kann. Der Antrag bleibt offen: Es wurde nichts freigegeben oder verschoben.',
  'platform.approval.mergeUnverified':
    'Diese Zusammenführung konnte in {services} nicht geprüft werden. Der Antrag bleibt offen: Es wurde nichts freigegeben oder verschoben.',
  'platform.approval.mergeCheckFailed':
    'Diese Zusammenführung konnte gerade nicht geprüft werden. Der Antrag bleibt offen: Es wurde nichts freigegeben oder verschoben; versuchen Sie es gleich noch einmal.',
  'platform.approval.roomsPending':
    'Rooms hat nicht bestätigt, dass die Mitglieder dieser Organisation keinen Zugriff mehr auf Rooms haben, deshalb wurde nichts geändert. Der Antrag bleibt offen: Geben Sie ihn erneut frei, sobald Rooms antwortet.',
  'platform.approval.roomsClosed':
    'Rooms hat nicht bestätigt, dass die Mitglieder dieser Organisation keinen Zugriff mehr auf Rooms haben, deshalb wurde nichts geändert. Der Antrag konnte nicht offen bleiben: Stellen Sie ihn erneut, sobald Rooms antwortet.',
  'platform.approval.waiting': {
    one: '{count} Vorgang wartet',
    other: '{count} Vorgänge warten',
  },
  'platform.approval.waitingHint': 'Jemand hat etwas beantragt, das Ihre Freigabe braucht.',

  // Registro de la plataforma (mig 0045).
  'platform.tab.audit': 'Protokoll',
  'platform.audit.title': 'Was die globale Administration getan hat',
  'platform.audit.filter': 'Art der Aktion',
  'platform.audit.empty': 'Aus der Plattformverwaltung wurde noch nichts getan.',
  'platform.audit.noOrg': 'Keine Organisation',
  'platform.audit.col.action': 'Aktion',
  'platform.audit.col.detail': 'Detail',
  'platform.audit.family.all': 'Alles',
  'platform.audit.family.platform.org.': 'Organisationen',
  'platform.audit.family.platform.seats.': 'Plätze',
  'platform.audit.family.platform.merge.': 'Zusammenführungen',
  'platform.audit.family.platform.admin.': 'Globaler Geltungsbereich',
  'platform.audit.family.platform.pim.': 'Erhöhungen',
  'platform.audit.family.platform.approval.': 'Genehmigungen',

  'platform.education.badge': 'Bildung (50 %)',
  'platform.education.toggle': 'Bildungseinrichtung',
  'platform.education.enable': 'Als Bildungseinrichtung markieren',
  'platform.education.disable': 'Bildungsstatus entfernen',
  'platform.prompt.educationReason': 'Grund für die Änderung des Bildungsstatus:',
  'platform.toast.educationSaved': 'Bildungsstatus aktualisiert.',

  'platform.admins.revoke': 'Bereich entziehen',
  'platform.prompt.revokeAdminTitle': 'Globalen Bereich entziehen',
  'platform.prompt.revokeAdminHint':
    'Dieses Konto kann die Plattform nicht mehr verwalten. Normaler Zugang und Mitgliedschaften bleiben erhalten.',
  'platform.toast.adminRevoked': 'Globaler Bereich entzogen.',
  'platform.create.open': 'Organisation erstellen',
  'platform.create.title': 'Eine Organisation erstellen',
  'platform.create.submit': 'Erstellen',
  'platform.create.slug': 'Kennung',
  'platform.create.slugHelp':
    'Kleinbuchstaben, Ziffern und Bindestriche. Sie erscheint in der Adresse.',
  'platform.create.name': 'Name',
  'platform.create.owner': 'E-Mail der Person, der die Organisation gehört',
  'platform.create.ownerHelp':
    'Sie muss bereits als Sytue-Konto existieren. Leer lassen, um sie später zuzuweisen.',
  'platform.create.trial': 'Testplätze (optional)',
  'platform.create.trialEnds': 'Ende des Tests',
  'platform.create.done': 'Organisation „{slug}“ erstellt.',
  'platform.create.doneTrial': {
    one: '{count} Testplatz vergeben.',
    other: '{count} Testplätze vergeben.',
  },
  'platform.create.error.forbidden':
    'Nicht erlaubt. Die Erhöhung ist womöglich abgelaufen: erneut erhöhen und wiederholen.',
  'platform.create.error.conflict': 'Diese Kennung existiert bereits oder ist reserviert.',
  'platform.create.error.invalid':
    'Kennung prüfen und ob die E-Mail zu einem bestehenden Konto gehört.',
  'platform.create.error.trial':
    'Die Organisation wurde erstellt, die Testplätze aber nicht: in ihren Details vergeben.',

  // Propietarios y cuentas de una organización desde plataforma (mig 0113).
  'platform.members.title': 'Personen',
  'platform.members.search': 'Nach Name oder E-Mail suchen',
  'platform.members.empty': 'Niemand passt dazu.',
  'platform.members.col.person': 'Person',
  'platform.members.col.role': 'Rolle',
  'platform.members.status.active': 'Aktiv',
  'platform.members.status.suspended': 'Gesperrt',
  'platform.members.status.deleted': 'Gelöscht',
  'platform.members.ownersHint':
    'Eine Organisation kann mehrere Besitzer haben. Einen zuzuweisen entfernt die anderen nicht; das geschieht in der Konsole der Organisation selbst.',
  'platform.members.assignOwner': 'Besitzer zuweisen',
  'platform.members.inviteOwner': 'Besitzer anlegen',
  'platform.members.makeOwner': 'Zum Besitzer machen',
  'platform.members.assignTitle': 'Besitzer zuweisen',
  'platform.members.assignHelp':
    'Das Konto muss bereits bestehen. Ist es kein Mitglied dieser Organisation, tritt es als Besitzer bei.',
  'platform.members.inviteTitle': 'Besitzer anlegen',
  'platform.members.inviteHelp':
    'Die Person erhält eine Einladung per E-Mail und wählt beim Annehmen ihr eigenes Passwort.',
  'platform.members.name': 'Vollständiger Name',
  'platform.members.resetPassword': 'Passwort zurücksetzen',
  'platform.members.passwordTitle': 'Passwort von {email} zurücksetzen',
  'platform.members.passwordMode': 'Wie',
  'platform.members.passwordLink': 'Link per E-Mail senden',
  'platform.members.passwordTemporary': 'Temporäres Passwort festlegen',
  'platform.members.passwordHint':
    'In beiden Fällen werden die Sitzungen beendet und die Tokens widerrufen. Ein temporäres Passwort wird nur einmal angezeigt und muss bei der nächsten Anmeldung geändert werden.',
  'platform.members.temporaryTitle': 'Temporäres Passwort',
  'platform.members.temporaryOnce':
    'Kopieren Sie es jetzt: Es wird nicht erneut angezeigt und nirgends gespeichert. Geben Sie es {email} über einen vertrauenswürdigen Kanal.',
  'platform.members.block': 'Sperren',
  'platform.members.unblock': 'Entsperren',
  'platform.members.blockTitle': '{email} sperren',
  'platform.members.blockHint':
    'Der Zugang endet sofort: Sitzungen beendet, Tokens widerrufen. Nichts wird gelöscht, und Sie können die Sperre aufheben.',
  'platform.members.unblockTitle': '{email} entsperren',
  'platform.members.deleteTitle': '{email} löschen',
  'platform.members.deleteHint':
    'Das Konto wird geschlossen und verliert jeden Zugang. Die Organisation kann es 30 Tage lang wiederherstellen; danach ist es endgültig.',
  'platform.members.deleteConfirm': 'Geben Sie {email} ein, um zu bestätigen',
  'platform.members.sessionsClosed': {
    one: '{count} Sitzung beendet.',
    other: '{count} Sitzungen beendet.',
  },
  'platform.members.toast.ownerAssigned': 'Besitzer zugewiesen.',
  'platform.members.toast.alreadyOwner': 'Dieses Konto war bereits Besitzer.',
  'platform.members.toast.ownerInvited': 'Einladung an {email} gesendet.',
  'platform.members.toast.linkSent': 'Link zum Zurücksetzen gesendet.',
  'platform.members.toast.blocked': 'Konto gesperrt.',
  'platform.members.toast.unblocked': 'Konto entsperrt.',
  'platform.members.toast.deleted': 'Konto gelöscht.',
  'platform.members.error.stepUp':
    'Bestätigen Sie Ihre Identität: abmelden, mit dem zweiten Faktor wieder anmelden und die Aktion wiederholen.',
  'platform.members.error.soleOwner':
    'Diese Person ist die einzige Besitzerin von {orgs}. Weisen Sie dort zuerst einen anderen Besitzer zu.',
  'platform.members.error.noSuchUser':
    'Mit dieser E-Mail gibt es kein Konto. Legen Sie stattdessen einen neuen Besitzer an.',
  'platform.members.error.accountExists':
    'Diese E-Mail hat bereits ein Konto. Weisen Sie es stattdessen als Besitzer zu.',
  'platform.members.error.inactive':
    'Dieses Konto ist gesperrt oder geschlossen. Entsperren Sie es zuerst.',
  'platform.members.error.platformAdmin':
    'Dieses Konto verwaltet die Plattform. Entziehen Sie ihm zuerst den globalen Geltungsbereich.',
  'platform.members.error.roomsUnconfirmed':
    'Rooms hat nicht bestätigt, dass diese Person keinen Zugriff mehr auf Rooms hat, deshalb wurde nichts geändert. Versuchen Sie es erneut, sobald Rooms antwortet.',
  'platform.audit.family.platform.user.': 'Konten',
  'nav.moderation': 'Meldungen',
  'mod.intro':
    'Meldungen aus Sytue Cast und Sytue Rooms landen in dieser Warteschlange und in der der Administration der Organisation, der der Inhalt gehört. Wird eine hier erledigt, ist sie dort geschlossen, mit dem Vermerk „von Sytue“. Jeder Aufruf und jede Aktion wird im Protokoll der Plattform und in dem der Organisation festgehalten.',
  'mod.suspend': 'Um eine Organisation zu sperren, gehen Sie zu Plattform.',
  'mod.service.cast': 'Sytue Cast',
  'mod.service.rooms': 'Sytue Rooms',
  'mod.status.open': 'Offen',
  'mod.status.resolved': 'Erledigt',
  'mod.loading': 'Wird geladen…',
  'mod.empty': 'Hier gibt es keine Meldungen.',
  'mod.col.date': 'Datum',
  'mod.col.org': 'Organisation',
  'mod.col.what': 'Gemeldet',
  'mod.col.reason': 'Grund',
  'mod.col.content': 'Was die Meldung festhält',
  'mod.col.actions': 'Aktion',
  'mod.kind.video': 'Video',
  'mod.kind.comment': 'Kommentar',
  'mod.kind.chat': 'Nachricht im Live-Chat',
  'mod.kind.person': 'Person',
  'mod.kind.channel': 'Kanal',
  'mod.kind.message': 'Nachricht',
  'mod.kind.member': 'Person in einer Unterhaltung',
  'mod.reason.harassment': 'Belästigung',
  'mod.reason.sexual': 'Sexuelle Inhalte oder Nacktheit',
  'mod.reason.violence': 'Gewalt',
  'mod.reason.spam': 'Spam oder Betrug',
  'mod.reason.copyright': 'Urheberrecht',
  'mod.reason.other': 'Sonstiges',
  'mod.action.dismiss': 'Verwerfen',
  'mod.action.delete': 'Löschen',
  'mod.action.unlist': 'Von der Startseite nehmen',
  'mod.action.unpublish': 'Nicht mehr veröffentlichen',
  'mod.action.block': 'In der Organisation sperren',
  'mod.action.remove': 'Aus dem Kanal entfernen',
  'mod.from.platform': 'von Sytue',
  'mod.from.org': 'von der Organisation',
  'mod.confirm.title': '{action}?',
  'mod.confirm.body':
    'Es wird in Ihrem Namen, als Sytue, im Protokoll von {org} festgehalten, und die Meldung wird auch in deren Warteschlange geschlossen.',
  'mod.toast.done': 'Meldung erledigt.',
  'mod.toast.failed': 'Das hat nicht geklappt. Vielleicht ist Ihre Erhöhung abgelaufen.',
  'mod.error.forbidden': 'Erhöhen Sie zuerst Ihren Plattformzugriff',
  'mod.error.forbiddenBody':
    'Die Meldungswarteschlange öffnet sich wie der Rest der Plattformkonsole: mit Zwei-Schritt-Verifizierung und einer aktiven Erhöhung. Erhöhen Sie sich unter Plattform und kommen Sie zurück.',
  'mod.error.unavailable': 'Der Dienst antwortet nicht',
  'mod.error.unavailableBody':
    'Sytue ID konnte Ihren Zugriff nicht bestätigen, oder der Dienst hat nicht geantwortet. Ohne diese Bestätigung wird nichts angezeigt. Versuchen Sie es gleich noch einmal.',
};
