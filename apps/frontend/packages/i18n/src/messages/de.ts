/**
 * Catálogo ALEMÁN. Traducción del original inglés (`en.ts`), que manda.
 * Tratamiento de cortesía (Sie), como el resto de suites profesionales alemanas.
 */
import type { Catalog } from './catalog.js';

export const de: Catalog = {
  'matrix.reset': 'Ich habe kein anderes Gerät',
  'matrix.resetAction': 'Verschlüsselung zurücksetzen',
  'matrix.resetBody':
    'Die Verschlüsselung Ihres Kontos wird zurückgesetzt. Ältere verschlüsselte Nachrichten bleiben nur auf Geräten lesbar, die sie bereits haben, und Sie müssen Ihre anderen Geräte und Ihre Kontakte erneut verifizieren.',
  'matrix.resetUnderstood':
    'Mir ist klar, dass ich den Zugriff auf ältere verschlüsselte Nachrichten verlieren kann',
  'matrix.unknownKey':
    'Dieses Konto wurde verschlüsselt, bevor Sytue seinen Schlüssel mit Ihrer Anmeldung geschützt hat. Verifizieren Sie dieses Gerät mit einem anderen, auf dem Sie bereits angemeldet sind.',
  'matrix.unlocking': 'Ihre verschlüsselten Daten werden entsperrt …',
  'vault.working': 'Arbeitet noch: {read} Elemente gelesen, {written} gespeichert.',
  'matrix.signIn': 'Bei Sytue ID anmelden',
  'matrix.signInBody':
    'Ihre Anmeldung bei Sytue ID entsperrt Ihre verschlüsselten Daten auf diesem Gerät. Melden Sie sich erneut mit Ihrem Passwort oder Passkey an, um sie hier zu öffnen.',
  // Device verification and recovery shared by the suite.
  'matrix.allowStorageTitle': 'Verschlüsselte Verarbeitung erlauben',
  'matrix.allowStorageBody':
    'Erlauben Sie diesem verifizierten Gerät, neue verschlüsselte Daten dieser App zu verarbeiten.',
  'matrix.allowStorageAction': 'Dieses Gerät erlauben',
  'matrix.choosePerson': 'Wählen Sie jemanden aus diesem Kanal',
  'matrix.notices': 'Lizenzen Dritter',
  'action.cancel': 'Abbrechen',
  'action.done': 'Fertig',
  'matrix.auth': 'Bestätigen Sie Ihre Identität',
  'matrix.authContinue': 'Ich habe mich angemeldet',
  'matrix.compare': 'Vergleichen Sie diese Emojis auf beiden Geräten.',
  'matrix.connect': 'Dieses Gerät einrichten',
  'matrix.devices': 'Ihre Geräte',
  'matrix.failed': 'Die Verschlüsselung konnte nicht eingerichtet werden. Versuchen Sie es erneut.',
  'vault.wrongKey':
    'Die verschlüsselten Daten dieser App wurden mit einem anderen Sytue-ID-Entsperrschlüssel gesperrt als dem in diesem Browser. Melden Sie sich erneut bei Sytue ID an, um den aktuellen Schlüssel hierher zu holen. Ist der frühere Schlüssel verloren, können Sie die verschlüsselten Daten dieser App leeren und neu beginnen.',
  'vault.wrongKeyDevice':
    'Die verschlüsselten Daten dieser App wurden mit einem anderen Sytue-ID-Entsperrschlüssel gesperrt als dem auf diesem Gerät. Melden Sie sich erneut bei Sytue ID an, um den aktuellen Schlüssel hierher zu holen. Ist der frühere Schlüssel verloren, können Sie die verschlüsselten Daten dieser App leeren und neu beginnen.',
  'vault.release': 'Leeren und zu den Serverdaten zurückkehren',
  'vault.releaseTitle': 'Zu den Serverdaten zurückkehren',
  'vault.releaseBody':
    'Als die Daten dieser App von einer Desktop- oder Mobil-App aus verschlüsselt wurden, hat der Server eine Kopie genau in diesem Zustand behalten. Wenn Sie die verschlüsselten Daten nicht öffnen können, kann diese App zu dieser Kopie zurückkehren. Alles, was danach auf irgendeinem Gerät geschrieben wurde, geht verloren und kann nicht wiederhergestellt werden.',
  'vault.releaseUnderstood':
    'Mir ist bewusst, dass alles verloren geht, was nach der Umstellung auf Verschlüsselung geschrieben wurde',
  'vault.releaseSignIn': 'Zur Bestätigung bittet Sytue ID Sie zuerst, sich erneut anzumelden.',
  'vault.releaseFailed':
    'Die Rückkehr zu den Serverdaten ist fehlgeschlagen. Bitte versuchen Sie es erneut.',
  'vault.releaseMerging':
    'Die Organisation wird gerade zusammengeführt. Bitte versuchen Sie es erneut, wenn das abgeschlossen ist.',
  'vault.retiredBody':
    'Die Daten dieser App wurden von einer Desktop- oder Mobil-App aus verschlüsselt, und die Apps verwenden diese Verschlüsselung nicht mehr. Um fortzufahren, kehren Sie zu der Kopie zurück, die der Server zu diesem Zeitpunkt behalten hat. Alles, was danach auf irgendeinem Gerät geschrieben wurde, geht verloren und kann nicht wiederhergestellt werden.',
  'vault.releaseElsewhere':
    'Die Daten dieser App wurden von einer Desktop- oder Mobil-App aus verschlüsselt, und die Apps verwenden diese Verschlüsselung nicht mehr. Um zu den Serverdaten zurückzukehren, öffnen Sie die App, zu der sie gehören.',
  'vault.releaseBuilding':
    'Die Verschlüsselung der Daten dieser App wurde auf einem anderen Gerät begonnen und ist noch nicht abgeschlossen. Versuchen Sie es später erneut.',
  'vault.moveTitle': 'Drive in den verschlüsselten Tresor verschieben',
  'vault.moveOffer':
    'Ihr Drive liegt noch in der bisherigen Verschlüsselung. Verschieben Sie ihn in den Tresor, den das Web und Ihre anderen Geräte verwenden.',
  'vault.moveAction': 'In den Tresor verschieben',
  'vault.moveBody':
    'Alle Ihre Dateien und Ordner werden mit ihren Versionen in den verschlüsselten Tresor kopiert und einzeln geprüft. Aus der bisherigen Verschlüsselung wird nichts gelöscht. Lassen Sie die App bis zum Ende geöffnet; wird sie unterbrochen, macht sie dort weiter, wo sie aufgehört hat.',
  'vault.moveUnderstood': 'Mir ist bewusst, dass dieser Drive danach aus dem Tresor verwendet wird',
  'vault.moveCopying': 'Ihre Dateien werden kopiert und geprüft…',
  'vault.moveDone': 'Fertig. Ihr Drive ist jetzt im verschlüsselten Tresor.',
  'vault.moveFailed':
    'Die Kopie konnte nicht abgeschlossen werden. Ihre Dateien sind weiterhin in der bisherigen Verschlüsselung. Versuchen Sie es erneut.',
  'vault.movePending':
    'Dieses Gerät hat noch Änderungen zu senden. Warten Sie, bis sie fertig sind, und versuchen Sie es erneut.',
  'vault.copyInProgress':
    'Ein anderes Gerät verschiebt Ihr Drive in den verschlüsselten Tresor. Warten Sie, bis es fertig ist, und versuchen Sie es erneut.',
  'vault.copyCancel': 'Kopieren abbrechen',
  'vault.copyCancelHint':
    'Wenn das Kopieren hängen geblieben ist, können Sie es abbrechen: Es wird nichts gelöscht.',
  'vault.releaseNotice':
    'Die Daten dieser App wurden von einer Desktop- oder Mobil-App aus verschlüsselt, und die Apps verwenden diese Verschlüsselung nicht mehr. Hier sehen Sie die Kopie, die der Server zu diesem Zeitpunkt behalten hat. Um sie wieder ändern zu können, kehren Sie zu den Serverdaten zurück.',
  'notifications.kind.security.storage.released':
    '{name} ist zu Ihren Daten auf dem Server zurückgekehrt',
  'notifications.kind.security.storage.released_by_admin':
    '{name}: Die Verwaltung einer Organisation hat die Daten auf den Server zurückgesetzt',
  'vault.signInAgain': 'Erneut bei Sytue ID anmelden',
  'vault.addPasskey': 'Passkey hinzufügen',
  'vault.addPasskeyBody':
    'Ihr Konto hat kein Sytue-Passwort: Ihre verschlüsselten Daten öffnet ein Passkey, der das unterstützt. Fügen Sie ihn im Browser hinzu; der Passkey dieses Geräts (Fingerabdruck, Gesicht oder Bildschirmsperre) funktioniert meistens. Danach kommen Sie hierher zurück und Ihre Daten öffnen sich.',
  'vault.empty': 'Verschlüsselte Daten leeren',
  'vault.emptyTitle': 'Verschlüsselte Daten dieser App leeren',
  'vault.emptyBody':
    'Die Daten, die diese App mit dem verlorenen Schlüssel verschlüsselt hat, werden aus Sytue gelöscht, und ein neuer Schlüssel wird erstellt. Der Rest Ihres Kontos bleibt unberührt. Dies kann nicht rückgängig gemacht werden.',
  'vault.emptyUnderstood':
    'Ich verstehe, dass die mit dem verlorenen Schlüssel verschlüsselten Daten gelöscht werden',
  'vault.emptyMailBody':
    'Die verschlüsselten E-Mails dieser App werden aus Sytue gelöscht, und ein neuer Schlüssel wird erstellt. Mail beginnt wieder mit der Kopie, die der Server aufbewahrt hat, als Ihre E-Mails auf Verschlüsselung umgestellt wurden; waren sie von Anfang an verschlüsselt, beginnt Mail leer. Verloren geht, was nur im Tresor liegt: die E-Mails, die Sie seitdem erhalten haben, die Kopie dessen, was Sie gesendet haben, und was Sie geändert haben (Ordner, Entwürfe, Signaturen und Filter). Geplante Sendungen, die noch nicht verschickt wurden, werden nicht verschickt. Die Einstellungen dieses Geräts und der Rest Ihres Kontos bleiben unberührt. Dies kann nicht rückgängig gemacht werden.',
  'vault.emptyMailUnderstood':
    'Ich verstehe, dass die empfangenen E-Mails und alles, was ich in Mail getan habe, seit sie im Tresor sind, gelöscht werden',
  'vault.emptyMailLostBody':
    'Die verschlüsselten E-Mails dieser App werden aus Sytue gelöscht, und ein neuer Schlüssel wird erstellt. Der Server bewahrt keine Kopie Ihrer Nachrichten mehr auf: Die Nachrichten im Tresor gehen für immer verloren, ebenso Entwürfe, Signaturen und was Sie an Ordnern und Filtern geändert haben. Geplante Sendungen, die noch nicht verschickt wurden, werden nicht verschickt. Die Einstellungen dieses Geräts und der Rest Ihres Kontos bleiben unberührt. Dies kann nicht rückgängig gemacht werden.',
  'vault.emptyMailLostUnderstood': 'Ich verstehe, dass alle meine E-Mails für immer verloren gehen',
  'vault.mailClientsUnavailable':
    'E-Mail-Programme (IMAP und SMTP) sind nicht verfügbar: Ihre E-Mails liegen im Tresor und lassen sich nur in Sytue Mail öffnen.',
  'vault.failed':
    'Die verschlüsselten Daten konnten nicht geöffnet werden. Versuchen Sie es erneut oder melden Sie sich erneut bei Sytue ID an. Ist der Schlüssel verloren, können Sie die verschlüsselten Daten dieser App leeren.',
  'vault.failedMail':
    'Ihre verschlüsselten E-Mails konnten nicht geöffnet werden. Versuchen Sie es erneut oder melden Sie sich erneut bei Sytue ID an. Wenn sie sich weiterhin nicht öffnen lassen, können Sie sie leeren; vorher sehen Sie, was verloren geht.',
  'vault.accessDenied':
    'Ihr Konto hat in dieser Organisation gerade keinen Zugriff auf seine verschlüsselten Daten. Wenn Sie glauben, dass das ein Fehler ist, wenden Sie sich an die Verwaltung Ihrer Organisation.',
  'vault.moreInfo': 'Weitere Informationen',
  'vault.attention': 'Ihre verschlüsselten Daten brauchen Ihre Aufmerksamkeit',
  'matrix.incoming': 'Dieses Gerät verifizieren',
  'matrix.match': 'Sie stimmen überein',
  'matrix.mismatch': 'Sie stimmen nicht überein',
  'matrix.revoke': 'Gerät abmelden',
  'matrix.subtitle':
    'Nachrichten und Dateien werden auf Ihren Geräten verschlüsselt. Nur verifizierte Geräte können sie lesen.',
  'matrix.tab':
    'Rooms ist in einem anderen Tab geöffnet. Schließen Sie ihn, um dieses Gerät hier zu verwenden.',
  'matrix.title': 'Ende-zu-Ende-Verschlüsselung',
  'matrix.trusted': 'Gerät verifiziert',
  'matrix.verify': 'Mit einem anderen Gerät verifizieren',
  'matrix.verifyPeopleFirst':
    'Verifizieren Sie die Personen in dieser Unterhaltung, bevor Sie Ihre erste Nachricht senden.',
  'matrix.verifyPerson': 'Eine Person verifizieren',
  'matrix.waiting': 'Warten auf das andere Gerät…',
  'state.loading': 'Wird geladen…',

  'action.retry': 'Erneut versuchen',
  'account.connectFailed': 'Dieses Konto konnte nicht verbunden werden.',
  'error.connection': 'Prüfen Sie Ihre Verbindung und versuchen Sie es erneut.',

  'ui.save': 'Speichern',
  'ui.cancel': 'Abbrechen',
  'ui.close': 'Schließen',
  'ui.required': '(erforderlich)',
  'ui.loading': 'Wird geladen',
  'ui.selectRow': 'Zeile auswählen',
  'ui.dismissNotification': 'Benachrichtigung schließen',
  'ui.mainNav': 'Hauptnavigation',
  'ui.openNav': 'Navigation öffnen',
  'ui.closeNav': 'Navigation schließen',
  'ui.settingsIndex': 'Abschnitte auf dieser Seite',
  'ui.backToList': 'Zurück zur Liste',
  'ui.suiteOpen': 'Sytue: Apps, Suche, Benachrichtigungen und Konto',
  'ui.suiteClose': 'Zurück zur App',
  'ui.noResults': 'Keine Ergebnisse.',

  'ui.meter.almostFull': 'fast voll',
  'ui.meter.full': 'voll',

  'ui.bulk.region': 'Aktionen für die Auswahl',
  'ui.bulk.clear': 'Auswahl aufheben',

  'ui.copy.copy': 'Kopieren',
  'ui.copy.copyLabel': '{label} kopieren',
  'ui.copy.copied': 'Kopiert',
  'ui.copy.copiedLabel': 'Kopiert: {label}',
  'ui.copy.failed': 'Kopieren nicht möglich. Markieren Sie den Wert und kopieren Sie ihn von Hand.',
  'ui.copy.secret': 'geheim',
  'ui.migas.ocultas': 'Ausgeblendete Ordner anzeigen',

  'ui.wizard.back': 'Zurück',
  'ui.wizard.next': 'Weiter',
  'ui.wizard.cancel': 'Abbrechen',
  'ui.wizard.progress': 'Fortschritt',
  'ui.wizard.goToStep': 'Zurück zu Schritt {n}: ',
  'ui.wizard.stepOf': 'Schritt {n} von {total}: ',
  'ui.review.edit': 'Bearbeiten',

  'shell.skipToContent': 'Zum Inhalt springen',
  'shell.appSwitcher': 'Sytue One — Apps der Suite',
  'shell.apps': 'Apps von Sytue One',
  'shell.sections': 'Bereiche',
  'shell.sections.home': 'Start',
  'shell.sections.open': 'Zu einem anderen Bereich',
  'shell.shortcutHint': 'Tastenkürzel: {keys}',
  'shell.shortcuts.title': 'Tastenkürzel',
  'shell.shortcuts.group': 'Gesamte Suite',
  'shell.shortcuts.search': 'In Sytue One suchen',
  'shell.shortcuts.help': 'Diese Liste anzeigen',
  'shell.shortcuts.close': 'Dialog oder Menü schließen',
  'shell.shortcuts.contextMenu': 'Kontextmenü öffnen',
  'shell.shortcuts.key.shift': 'Umschalt',
  'shell.launchAtLogin': 'Beim Anmelden öffnen',
  'shell.mountDrive': 'Drive mit diesem Computer verbinden',
  'shell.update.check': 'Nach Updates suchen',
  'shell.update.install': 'Auf Version {version} aktualisieren',
  'shell.update.available': 'Eine neue Version von {app} ist verfügbar',
  'shell.update.availableBody':
    'Version {version} ist bereit. Klicken Sie, um sie zu installieren.',
  'shell.update.upToDate': '{app} ist auf dem neuesten Stand',
  'shell.update.current': 'Installierte Version: {version}.',
  'shell.update.failed': '{app} konnte nicht aktualisiert werden',
  'shell.update.failedBody':
    'Versuchen Sie es später erneut oder laden Sie sie im Portal herunter.',
  'shell.keyring.missing': 'Auf diesem Computer gibt es keinen Schlüsselbund',
  'shell.keyring.missingBody':
    'Ihre Sytue-Sitzung wird verschlüsselt in einer Datei gespeichert, auf die nur Sie Zugriff haben. Aktivieren Sie KWallet oder GNOME Keyring, um sie besser zu schützen.',
  'shell.lock.toggle': '{metodo} beim Öffnen verlangen',
  'shell.lock.devicePassword': 'das Gerätepasswort',
  'shell.lock.reason': 'Ihre Sytue-Sitzung entsperren',
  'shell.lock.signInTitle': 'Mit Ihrem Sytue-Konto anmelden',
  'shell.lock.signInBody':
    'Dieses Gerät kann nicht per Fingerabdruck, Gesicht oder Gerätepasswort bestätigen, dass Sie es sind. Um die App mit aktivierter Sperre zu öffnen, melden Sie sich mit Ihrem Sytue-Konto an.',
  'shell.lock.rememberNotebook': 'Auf diesem Gerät mit {metodo} merken',
  'shell.documentsProvider.openApp': 'Öffnen Sie Sytue Drive, um Ihre Dateien hier zu sehen.',
  'shell.crash.notice': 'Beim letzten Mal wurde {app} wegen eines Fehlers beendet.',
  'shell.crash.copy': 'Bericht kopieren',
  'shell.graphics.unsupported':
    'Diese App benötigt OpenGL 2.1, und der Grafiktreiber dieses Computers bietet es nicht an ({detalle}). Installieren oder aktualisieren Sie den Treiber der Grafikkarte. Ohne Grafikkarte (Remotedesktop oder virtuelle Maschine) lässt sie sich nicht öffnen.',
  'shell.lock.reasonNotebook': 'Ihr verschlüsseltes Notizbuch öffnen',
  'shell.lock.faceIdUsage':
    'Sytue verwendet Face ID, um Ihre Sitzung beim Öffnen der App zu entsperren.',
  'shell.photos.libraryUsage':
    'Sytue liest die Fotos und Videos auf diesem Gerät, um sie in Ihrem Sytue Drive zu sichern.',
  'shell.photos.libraryAddUsage':
    'Sytue speichert die Fotos, die Sie herunterladen, in Ihrer Fotomediathek.',
  'shell.widgets.wake': 'Widgets bei geschlossener App aktualisieren',
  'shell.widgets.wakeHelp':
    'Wenn sich bei Ihnen etwas ändert, weckt Sytue die App mit einer leeren Mitteilung über Apple, damit sie ihr Widget aktualisiert. Apple sieht, welche App und wann, aber nie, was sich geändert hat.',
  'shell.call.microphoneUsage':
    'Sytue Rooms verwendet das Mikrofon nur während eines Anrufs und nur, wenn Sie es einschalten.',
  'shell.call.cameraUsage':
    'Sytue Rooms verwendet die Kamera nur während eines Anrufs und nur, wenn Sie sie einschalten.',
  'offline.status': 'Offline',
  'offline.description':
    'Es werden auf diesem Gerät gespeicherte Inhalte angezeigt. Online-Aktionen sind nach der Wiederverbindung verfügbar.',

  // Organización sin derecho de uso (el token sale sin `tenant`)
  'noOrg.title': 'Ihre Organisation hat kein aktives Abonnement',
  'noOrg.description':
    'Sie sind angemeldet, aber die Suite kann Ihre Daten erst laden, wenn das Abonnement abgeschlossen ist.',
  'noOrg.action': 'Abonnement abschließen',

  // Puerta cerrada: sesión válida SIN el rol/permiso que la página exige (403).
  'forbidden.title': 'Sie haben keinen Zugriff auf diese Seite',
  'forbidden.description':
    'Sie sind angemeldet, aber Ihr Konto hat nicht die Berechtigungen, die dieser Bereich erfordert. Bitten Sie die Administration Ihrer Organisation darum.',
  'forbidden.action': 'Zurück zu Sytue One',
  // Solo organizaciones: una cuenta personal que llega a Sytue ERP o Sytue Web.
  'forbidden.org_only.title': 'For organisations only',
  'forbidden.org_only.body':
    'This app is for organisations, and you are signed in with a personal account. Create an organisation to use it.',
  'forbidden.org_only.action': 'Create an organisation',
  'session.signInAgain': 'Erneut anmelden',
  'session.signInNewTab': 'In neuem Tab anmelden',
  'session.ended': 'Die Sitzung ist abgelaufen. Zum Fortfahren erneut anmelden.',
  'session.endedKeepWork':
    'Die Sitzung ist abgelaufen. In einem neuen Tab anmelden, dann hierher zurückkehren und es erneut versuchen. Das Geschriebene bleibt erhalten.',
  'session.endedNative':
    'Die Sitzung ist abgelaufen. Bei der erneuten Anmeldung wird diese Seite neu geladen, und nicht Gespeichertes geht verloren: bei Bedarf vorher kopieren.',
  'session.otherAccount':
    'Die erneute Anmeldung erfolgte mit einem anderen Konto oder einer anderen Organisation. Diese Seite gehört zur vorherigen, daher wurde nichts gesendet: Benötigtes kopieren und die Seite neu laden oder mit der vorherigen erneut anmelden.',
  'session.reload': 'Seite neu laden',

  'notFound.overline': 'Fehler 404',
  'notFound.title': 'Diese Seite haben wir nicht gefunden',
  'notFound.description': 'Vielleicht hat sich der Link geändert.',
  'notFound.action': 'Zur Startseite',

  'search.placeholder': 'In Sytue One suchen…',
  'search.label': 'Globale Suche',
  'search.busy': 'Suche läuft',
  'search.results': 'Suchergebnisse',
  'search.resultCount': { one: '{count} Ergebnis', other: '{count} Ergebnisse' },
  'search.failedShort': 'Suche fehlgeschlagen',
  'search.failed': 'Die Suche konnte nicht abgeschlossen werden',
  'search.emptyTitle': 'Keine Ergebnisse für „{query}“',
  'search.emptyDescription': 'Versuchen Sie andere Wörter oder prüfen Sie die Schreibweise.',
  'search.partial': '{sources} hat nicht geantwortet, daher können Ergebnisse fehlen.',
  'search.ai.applied': 'Verstanden als',
  'search.ai.busy': 'Ihre Anfrage wird gedeutet…',
  'search.ai.literal': 'Genau diese Wörter suchen',
  'search.ai.source': 'in {name}',
  'search.ai.kind': 'nur {kind}',
  'search.ai.range': '{from} – {to}',
  'search.ai.since': 'seit {from}',
  'search.ai.until': 'bis {to}',
  'search.kind.file': 'Dateien',
  'search.kind.message': 'Nachrichten',
  'search.kind.event': 'Termine',
  'search.kind.contact': 'Kontakte',
  'search.kind.note': 'Notizen',
  'search.kind.channel': 'Kanäle',
  'suitePalette.dialog': 'Gehe zu oder Suche',
  'suitePalette.input': 'Suchen oder springen',
  'suitePalette.placeholder': 'In Sytue One suchen oder springen…',
  'suitePalette.typeToSearch': 'Tippen, um in ganz Sytue One zu suchen',
  'suitePalette.calculator': 'Rechner',
  'suitePalette.hint.move': 'bewegen',
  'suitePalette.hint.open': 'öffnen',
  'suitePalette.hint.close': 'schließen',

  'notifications.title': 'Benachrichtigungen',
  'notifications.viewAll': 'Alle Benachrichtigungen ansehen',
  'notifications.historic': 'Vor dem Benachrichtigungsprotokoll',
  'notifications.loadMore': 'Mehr laden',
  'notifications.noneLoaded': 'Keine unter den geladenen.',
  'notifications.buttonLabel': {
    one: 'Benachrichtigungen ({count} ungelesen)',
    other: 'Benachrichtigungen ({count} ungelesen)',
  },
  'notifications.unread': { one: '{count} ungelesen', other: '{count} ungelesen' },
  'notifications.loading': 'Benachrichtigungen werden geladen…',
  'notifications.failed': 'Benachrichtigungen konnten nicht geladen werden',
  'notifications.emptyTitle': 'Alles erledigt',
  'notifications.emptyDescription': 'Sie haben keine neuen Benachrichtigungen.',
  'notifications.mailUnread': { one: '1 ungelesene E-Mail', other: '{count} ungelesene E-Mails' },
  'notifications.markAllRead': 'Alle als gelesen markieren',
  'notifications.kind.mail.message.received': 'Neue E-Mail von {from}',
  'notifications.kind.mail.inbound.deferred':
    'Ihre neuen E-Mails warten: Öffnen Sie Mail und verschieben Sie sie in den Tresor. Andernfalls werden sie in einigen Tagen als unzustellbar zurückgeschickt.',
  'notifications.kind.calendar.invitation': '{actor} hat Sie zu „{title}“ eingeladen',
  'notifications.kind.calendar.reminder.due': 'Erinnerung: {title}',
  'notifications.kind.notes.reminder.due': 'Erinnerung: {title}',
  'notifications.kind.notes.reminder.untitled': 'Notiz-Erinnerung',
  'notifications.kind.rooms.message': '{actor} hat Ihnen geschrieben',
  'notifications.kind.rooms.mention': '{actor} hat Sie erwähnt',
  'notifications.kind.rooms.report': 'Neue Meldung in Sytue Rooms',
  'notifications.kind.rooms.invitation':
    '{actor} hat Sie in den Kanal „{channel}“ in Rooms eingeladen',
  'notifications.kind.rooms.invitation.direct': '{actor} möchte mit Ihnen in Rooms schreiben',
  'notifications.kind.cast.report': 'Neue Meldung in Sytue Cast',
  'notifications.kind.cast.live': '{actor} ist live: {title}',
  'notifications.kind.cloud.deploy.ready': 'Bereitstellung fertig: {project}',
  'notifications.kind.cloud.deploy.failed': 'Bereitstellung fehlgeschlagen: {project}',
  'notifications.kind.drive.share.created': '{actor} hat „{name}“ mit Ihnen geteilt',
  'notifications.kind.docs.shared': '{actor} hat „{name}“ mit Ihnen geteilt',
  'notifications.kind.docs.comment': '{actor} hat „{name}“ kommentiert',
  'notifications.kind.docs.call': '{actor} hat einen Anruf in „{name}“ gestartet',
  'notifications.kind.bases.comment': '{actor} hat „{name}“ kommentiert',
  'notifications.kind.docs.mention': '{actor} hat Sie in „{name}“ erwähnt',
  'notifications.kind.bases.mention': '{actor} hat Sie in „{name}“ erwähnt',
  'notifications.kind.bases.transferred': '{actor} hat Ihnen die Datenbank „{name}“ übertragen',
  'notifications.kind.docs.access.requested': '{actor} möchte „{name}“ bearbeiten',
  'notifications.kind.docs.signature.requested': '{actor} bittet Sie, „{name}“ zu signieren',
  'notifications.kind.docs.signature.completed': '{actor} hat „{name}“ signiert',
  'notifications.kind.docs.signature.declined': '{actor} hat die Signatur von „{name}“ abgelehnt',
  'notifications.kind.docs.signature.expired': 'Die Signaturanfrage für „{name}“ ist abgelaufen',
  'notifications.kind.docs.signature.reminder':
    '{actor} wartet noch auf Ihre Signatur für „{name}“',
  'notifications.kind.docs.access.granted':
    '{actor} hat Ihnen Bearbeitungszugriff auf „{name}“ gegeben',
  'notifications.kind.erp.task.assigned': '{actor} hat Ihnen „{title}“ zugewiesen',
  'notifications.kind.security.signin.new': 'Neue Anmeldung bei Ihrem Konto auf {device}',
  'notifications.kind.security.password.changed': 'Das Passwort Ihres Kontos wurde geändert',
  'notifications.kind.security.mfa.enabled': 'Die Bestätigung in zwei Schritten wurde aktiviert',
  'notifications.kind.security.mfa.disabled': 'Die Bestätigung in zwei Schritten wurde deaktiviert',
  'notifications.kind.security.passkey.added': 'Ihrem Konto wurde ein Passkey hinzugefügt',
  'notifications.kind.security.passkey.removed': 'Ein Passkey wurde aus Ihrem Konto entfernt',
  'notifications.kind.drive.quota.warning': 'Ihr Speicher ist zu {percent} % belegt',
  'notifications.kind.pages.order.paid': 'Neue Bestellung {number} auf {site}',
  'notifications.kind.pages.order.oversold':
    'Bestellung {number} auf {site} wurde ohne Lagerbestand bezahlt',
  'notifications.kind.pages.payment.duplicated':
    'Doppelte Zahlung bei Bestellung {number} auf {site}: Die zweite wird erstattet',
  'notifications.kind.pages.withdrawal.requested':
    'Widerruf der Bestellung {number} auf {site} beantragt',
  'notifications.kind.pages.form.received': 'Neue Formularnachricht auf {site}',
  'notifications.kind.pages.domain.active':
    '{domain} ist aktiv: Veröffentlichen Sie erneut, damit sie zur Hauptadresse wird',
  'notifications.kind.pages.domain.failed':
    'Die Domain {domain} auf {site} funktioniert nicht: Prüfen Sie die Einstellungen',
  'notifications.kind.pages.erp.failed':
    'Bestellung {number} von {site} ist nicht bei Sytue ERP angekommen',
  'notifications.kind.pages.settings.changed':
    '{actor} hat eine Einstellung von Sytue Webs geändert',
  'notifications.kind.pages.export.ready': 'Ihr Export von {site} ist fertig',
  'notifications.kind.pages.store.busy':
    'Der Shop auf {site} hat zu viele Bestellungen, die auf Zahlung warten',
  'notifications.kind.one.update.available': '{app} {version} ist verfügbar',

  'account.menu': 'Konto',
  'account.menuFor': 'Konto von {name}',
  'account.organization': 'Organisation: {tenant}',
  'account.switchOrg': 'Organisation wechseln',
  'account.switchOrgFailed': 'Organisation konnte nicht gewechselt werden',
  'account.presence': 'Status',
  'account.presenceActive': ' (aktiv)',
  'account.presenceFailed': 'Der Status konnte nicht geändert werden',
  'account.status': 'Eigener Status',
  'account.status.placeholder': 'Woran arbeiten Sie?',
  'account.status.clearAfter': 'Löschen nach',
  'account.status.clear': 'Löschen',
  'account.status.expiry.never': 'Nicht löschen',
  'account.status.expiry.30m': '30 Minuten',
  'account.status.expiry.1h': '1 Stunde',
  'account.status.expiry.today': 'Heute',
  'account.status.expiry.week': 'Diese Woche',
  'account.status.until': 'Bis {when}',
  'account.appearance': 'Erscheinungsbild',
  'account.appearance.system': 'System',
  'account.appearance.light': 'Hell',
  'account.appearance.translucent': 'Durchscheinend',
  'account.appearance.dark': 'Dunkel',
  'account.color': 'Farbe',
  'account.color.petroleo': 'Petrol',
  'account.color.cobalto': 'Kobaltblau',
  'account.color.app': 'Je App',
  'userColor.red': 'Rot',
  'userColor.clay': 'Orange',
  'userColor.brass': 'Ocker',
  'userColor.sage': 'Oliv',
  'userColor.green': 'Grün',
  'userColor.teal': 'Blaugrün',
  'userColor.cyan': 'Petrol',
  'userColor.blue': 'Blau',
  'userColor.indigo': 'Indigo',
  'userColor.plum': 'Lila',
  'userColor.rose': 'Rosa',
  'userColor.slate': 'Grau',
  'account.forma': 'Form',
  'account.forma.marco': 'Rahmen',
  'account.forma.carril': 'Schiene',
  'account.followOrg': 'Organisation',
  'account.language': 'Sprache',
  'account.languageRestart': 'Gilt ab dem nächsten Öffnen der App',
  'account.myAccount': 'Mein Konto (Sytue ID)',
  'account.deleteAccount': 'Mein Konto löschen',
  'account.signIn': 'Anmelden',
  'account.signedOutTitle': 'Sie sind nicht angemeldet',
  'account.signedOutDescription':
    'Melden Sie sich mit Ihrem Sytue One-Konto an, um Ihre Daten hier zu sehen.',
  'account.signOut': 'Abmelden',
  'account.signOutFailed':
    'Die Abmeldung auf diesem Gerät ist fehlgeschlagen. Drive ist möglicherweise noch verbunden. Versuchen Sie es erneut.',
  'account.signOutPending.title': 'Nicht hochgeladene Notizen',
  'account.signOutPending.titleMixed': 'Nicht gesendete Änderungen',
  'account.signOutPending.body':
    'Notepads hat Notizen auf diesem Gerät, die noch nicht hochgeladen wurden ({count}). Beim Abmelden werden sie davon gelöscht.',
  'account.signOutPending.bodyMixed':
    'Auf diesem Gerät gibt es Änderungen, die noch nicht gesendet wurden ({count}): Notizen aus Notepads, E-Mails in der Warteschlange oder Uploads. „Hochladen und abmelden“ sendet nur die Notizen und geht nicht, solange Notes die Rückkehr zu den Serverdaten verlangt: Das muss zuerst in Notes erledigt werden. Der Rest wird gesendet, wenn seine App mit Verbindung geöffnet wird. Beim Verwerfen werden diese Änderungen von diesem Gerät gelöscht; was eine andere App gespeichert hat, kann dort verschlüsselt bleiben, bis diese App es wieder verwendet.',
  'account.signOutPending.upload': 'Hochladen und abmelden',
  'account.signOutPending.discard': 'Verwerfen und abmelden',
  'presence.online': 'Online',
  'presence.away': 'Abwesend',
  'presence.dnd': 'Nicht stören',
  'presence.offline': 'Offline',

  'app.one.description': 'Portal und Launcher der Suite',
  'app.mail.description': 'E-Mail, Labels und Filter',
  'app.drive.description': 'Dateien und Zusammenarbeit',
  'app.calendar.description': 'Termine, Erinnerungen und Einladungen',
  'app.contacts.description': 'Personen, Gruppen und Adressbücher',
  'app.docs.description': 'Textdokumente',
  'app.notes.description': 'Notizen, Notizbücher und Ideen',
  'app.photos.description': 'Fotos, Alben und Bearbeitung',
  'app.erp.description': 'Kunden, Rechnungen und das ganze Geschäft',
  'app.chat.description': 'Team-Messaging',
  'app.meet.description': 'Videoanrufe und Besprechungen',
  'app.rooms.description': 'Kanäle, Nachrichten und Anrufe',
  'app.cast.description': 'Video auf Abruf und Livestreaming',
  'app.pages.description': 'Websites und Onlineshops für Ihr Unternehmen',
  'app.bases.description': 'Gemeinsame relationale Tabellen',
  'app.cloud.description': 'Anwendungsplattform (PaaS)',
  'app.console.description': 'Verwaltung und Organisationen',
  'app.hub.description': 'Integration: Suche und Benachrichtigungen',
  'app.id.description': 'Identität, Profil und Sicherheit',
  'app.sheets.description': 'Tabellenkalkulation',
  'app.slides.description': 'Präsentationen',
  'app.pdf.description': 'PDF: lesen und kommentieren',
  'app.disabled': 'Deaktiviert',

  // Asistente de importacion: traerse uno sus propios datos (@sytue/shell ImportData).
  'import.title': 'Ihre Daten mitnehmen',
  'import.collapse': 'Einklappen',
  'import.expand': 'Ausklappen',
  'import.help':
    'Kopieren Sie nach Sytue, was Sie bei Ihrem bisherigen Anbieter haben. Sie können währenddessen weiterarbeiten.',
  'import.fromGoogle': 'Von Google holen',
  'import.fromMicrosoft': 'Von Microsoft 365 holen',
  'import.running': 'Ihre Daten werden kopiert… bisher {count} Elemente.',
  'import.done':
    '{what}: {count} Elemente übernommen, {skipped} ausgelassen. Abgeschlossen am {date}.',
  'import.someFailed':
    'Ein Teil Ihrer Daten konnte nicht kopiert werden. Ihre Administration sieht den Grund.',
  'import.failed': 'Der Import konnte nicht gestartet werden. Versuchen Sie es gleich noch einmal.',
  'import.unavailable':
    'Die Verbindung mit {source} kann gerade nicht gelesen werden: Sie ist abgelaufen, wurde widerrufen oder nie autorisiert. Bitten Sie Ihre Administration, sie neu zu verbinden.',
  'import.needsAdmin':
    'Die Verbindung mit {source} kann die Daten der einzelnen Personen noch nicht kopieren. Bitten Sie Ihre Administration, die Einrichtung abzuschließen.',
  'dataflow.label': 'Was mit den Daten passiert',
  'dataflow.in.title': 'Kommt nur in Sytue One an',
  'dataflow.in.body':
    'Die Daten kommen von {partner} zu Sytue One. Nichts aus Sytue One geht an {partner}.',
  'dataflow.out.title': 'Geht an {partner}',
  'dataflow.out.body':
    'Die Daten gehen von Sytue One an {partner}. Sytue One erhält nichts von {partner}.',
  'dataflow.out.short': 'Verlässt Sytue One',
  'dataflow.both.title': 'In beide Richtungen',
  'dataflow.both.body': 'Die Daten fließen in beide Richtungen zwischen Sytue One und {partner}.',
  'dataflow.none.title': 'Kein Datenaustausch',
  'dataflow.none.body':
    'Es wird nur eine Verknüpfung zu {partner} im Launcher hinzugefügt. Es werden keine Daten gesendet oder empfangen.',
  'dataflow.incoming': 'Kommt in Sytue One an',
  'dataflow.outgoing': 'Geht an {partner}',
  'dataflow.policy.ours':
    'Was ankommt, wird nach der Datenschutzerklärung von Sytue One behandelt.',
  'dataflow.policy.theirs': 'Was hinausgeht, unterliegt der Datenschutzerklärung von {partner}.',
  'dataflow.policy.link': 'Datenschutzerklärung',
  'dataflow.item.identity': 'Name und E-Mail',
  'dataflow.item.people': 'Personen und Gruppen',
  'dataflow.item.directory': 'Verzeichnis der Organisation',
  'dataflow.item.mail': 'E-Mail',
  'dataflow.item.files': 'Dateien',
  'dataflow.item.events': 'Kalender',
  'dataflow.item.contacts': 'Kontakte',
  'dataflow.item.notes': 'Notizen',
  'dataflow.item.messages': 'Nachrichten',
  'dataflow.item.records': 'App-Daten',
  'dataflow.item.documents': 'Dokumente',
  'dataflow.item.code': 'Code-Repositorys',
  'dataflow.item.cloud': 'Cloud-Ressourcen',
  // Franja de solo lectura (ReadOnlyBar / ui.FranjaSoloLectura).
  'readOnly.requestEdit': 'Bearbeitungszugriff anfragen',
  'readOnly.requestSent': 'Anfrage gesendet',
  'readOnly.requestFailed': 'Die Anfrage konnte nicht gesendet werden. Versuchen Sie es erneut.',
  'readOnly.editRequest': '{name} bittet um Bearbeitungszugriff.',
  'readOnly.grant': 'Bearbeitungszugriff gewähren',
  'readOnly.decline': 'Ablehnen',
  'notifications.kind.notes.access.requested': '{actor} möchte eines Ihrer Notizbücher bearbeiten',
  'notifications.kind.notes.access.granted':
    '{actor} hat Ihnen Bearbeitungszugriff auf ein Notizbuch gegeben',
  'notifications.kind.mail.access.requested':
    '{actor} möchte aus einem geteilten Postfach schreiben',
  'notifications.kind.mail.access.granted':
    '{actor} erlaubt Ihnen, aus einem geteilten Postfach zu schreiben',
  'readOnly.edit': 'Bearbeiten',
  'readOnly.protectedSheet':
    'Dieses Blatt ist geschützt: Die Zellen können erst nach Aufheben des Schutzes geändert werden.',
  'readOnly.password': 'Passwort',
  'notifications.kind.erp.access.requested': '{actor} möchte „{name}“ bearbeiten',
  'notifications.kind.erp.approval.requested': '{actor} bittet Sie, „{name}“ freizugeben',
  'notifications.kind.erp.access.granted':
    '{actor} hat Ihnen Bearbeitungszugriff auf „{name}“ gegeben',
  'readOnly.module': 'Schreibgeschützt in „{name}“: Sie können es sehen, aber nicht ändern.',
  'notifications.kind.drive.access.requested': '{actor} möchte „{name}“ bearbeiten',
  'notifications.kind.drive.access.granted':
    '{actor} hat Ihnen Bearbeitungszugriff auf „{name}“ gegeben',
  'readOnly.sharedWithYou': '„{name}“ ist schreibgeschützt für Sie freigegeben.',
  'notifications.kind.calendar.access.requested': '{actor} möchte „{name}“ bearbeiten',
  'notifications.kind.calendar.access.granted':
    '{actor} hat Ihnen Bearbeitungszugriff auf „{name}“ gegeben',
  'sharePeople.title': '„{name}“ freigeben',
  'sharePeople.legend': 'Mit jemandem aus Ihrer Organisation teilen',
  'sharePeople.email': 'E-Mail-Adresse',
  'sharePeople.placeholder': 'name@ihrunternehmen.de',
  'sharePeople.hint': 'Die Person öffnet es angemeldet — ohne Link und ohne Passwort.',
  'sharePeople.access': 'Zugriff',
  'sharePeople.add': 'Teilen',
  'sharePeople.added': 'Mit {email} geteilt.',
  'sharePeople.unknown': 'Diese Adresse gehört zu niemandem in Ihrer Organisation.',
  'sharePeople.failed': 'Das Teilen ist fehlgeschlagen.',
  'sharePeople.someone': 'Jemand aus Ihrer Organisation',
  'sharePeople.done': 'Fertig',
  'sharePeople.read': 'Darf ansehen',
  'sharePeople.write': 'Darf bearbeiten',
  'sharePeople.remove': 'Widerrufen',
  'sharedWithMe.title': 'Für mich freigegeben',
  'sharedWithMe.empty': 'Noch hat niemand etwas für Sie freigegeben',
  'sharedWithMe.by': 'Freigegeben von {name}',
  'sharedWithMe.readOnly': 'Nur Lesen',
  'sharePeople.open': 'Mit Personen teilen',
  'sharePeople.heading': 'Mit wem es geteilt ist',
  'sharePeople.empty': 'Sie haben es noch mit niemandem geteilt.',
  'sharePeople.loadFailed': 'Es konnte nicht geladen werden, mit wem es geteilt ist.',
  'sharePeople.removed': 'Nicht mehr mit {name} geteilt.',
  'sharePeople.removeFailed': 'Die Freigabe konnte nicht aufgehoben werden.',
  'notifications.kind.photos.shared': '{actor} hat „{name}“ mit Ihnen geteilt',
  'notifications.kind.notes.shared': '{actor} hat „{name}“ mit Ihnen geteilt',
  'notifications.kind.notes.mention': '{actor} hat Sie in „{name}“ erwähnt',
  'notifications.kind.photos.album.added': '{actor} hat Fotos zu „{name}“ hinzugefügt',
  'sharedAlbum.addHint':
    'Fügen Sie Fotos aus Ihrer Galerie mit „{action}“ hinzu. Sie werden in das Drive von {name} kopiert und bleiben dort, auch wenn Sie den Zugriff verlieren.',
  'sharedAlbum.rename': 'Umbenennen',
  'sharedAlbum.renamePrompt': 'Neuer Albumtitel',
  'sharedAlbum.quotaFull':
    'Kein Platz: Der Speicher der Organisation ist voll. Bitten Sie die zuständige Person, ihn zu erweitern.',
  'notifications.kind.photos.album.renamed': '{actor} hat Ihr Album in „{name}“ umbenannt',
  // Native OS widget actions and counters.
  'widgets.calendars': 'Kalender',
  'widgets.address_books': 'Adressbücher',
  'widgets.open': 'Öffnen',
  'widgets.notes': 'Notizen',
  'widgets.rows': 'Zeilen',
  'widgets.pending': 'Ausstehend',
  'widgets.channels': 'Kanäle',
  'widgets.photos': 'Fotos',
  'widgets.episodes': 'Folgen',
  'widgets.apps': 'Apps',
  'widgets.compose': 'Verfassen',
  'widgets.complete': 'Erledigt',
  'widgets.storage': 'Speicher',
  'widgets.create': 'Termin erstellen',
  'widgets.newNote': 'Neue Notiz',
  'widgets.newContact': 'Neuer Kontakt',
  'widgets.addPhotos': 'Fotos hinzufügen',
  'widgets.newDocument': 'Neues Dokument',
  'widgets.newPresentation': 'Neue Präsentation',
  'widgets.newSpreadsheet': 'Neue Tabelle',
  'widgets.openToUpdate': 'Wird bei geöffneter App aktualisiert',
  'widgets.updatedAgo': 'Aktualisiert {time}',
  'widgets.updatedAt': 'Aktualisiert: {time}',
  'widgets.allDay': 'Ganztägig',
  'widgets.now': 'Jetzt',
  'widgets.next': 'Als Nächstes',
  'widgets.today': 'Heute',
  'widgets.tomorrow': 'Morgen',
  'widgets.live': 'Live',
  'widgets.recent': 'Zuletzt',
  'widgets.albums': 'Alben',
  'widgets.noEventsToday': 'Heute steht nichts im Kalender.',
  'widgets.greetingMorning': 'Guten Morgen',
  'widgets.greetingAfternoon': 'Guten Tag',
  'widgets.greetingEvening': 'Guten Abend',

  'linkedServices.services': 'Dienste',
  'linkedServices.changed':
    'Dieses Element wurde bei Ihrem Anbieter geändert. Aktualisieren Sie es, bevor Sie es erneut bearbeiten.',
  'linkedServices.choose':
    'Wählen Sie aus, was Sie verbinden möchten. Ihr Anbieter fragt nach den Berechtigungen für die ausgewählten Dienste.',
  'linkedServices.notSupported': 'Dieser Anbieter bietet diesen Dienst nicht an.',
  'linkedServices.keepAdmin':
    'Google Keep erfordert eine genehmigte Einrichtung durch die Google Workspace-Verwaltung. Private Gmail-Konten können es nicht verbinden.',
  'linkedServices.notGranted':
    'Der Zugriff auf diesen Dienst wurde nicht gewährt. Verbinden Sie das Konto erneut, um seine Berechtigungen auszuwählen.',
  'linkedServices.connected': 'Verbundene Dienste',
  'linkedServices.exists': 'Dieses Konto war bereits verbunden und ist jetzt geöffnet.',
  'linkedServices.providerData': 'Änderungen werden bei Ihrem Anbieter gespeichert.',
  'linkedServices.writeUnknown':
    'Der Anbieter hat das Speichern nicht bestätigt. Aktualisieren Sie die Ansicht und prüfen Sie den Stand, bevor Sie es erneut versuchen.',
  'linkedServices.unavailable':
    'Die Verbindung mit diesem Anbieter ist für Ihr Konto nicht verfügbar.',
  'localFile.confirmUpload.title': 'Datei von diesem Gerät öffnen',
  'localFile.confirmUpload.body':
    'Um „{name}“ zu öffnen, wird die Datei in Ihr Sytue-One-Konto hochgeladen.',
  'localFile.confirmUpload.remember': 'Meine Auswahl auf diesem Gerät merken',
  'localFile.confirmUpload.confirm': 'Hochladen und öffnen',
  'action.back': 'Zurück',
  'action.close': 'Schließen',
  'action.copy': 'Kopieren',
  // Lo que el diario de Drive no ha subido todavía (FranjaDelDiario de @sytue/shell/vault).
  'action.hide': 'Ausblenden',
  'vault.driveUploadsPending': 'Noch nicht in Drive hochgeladen: {names}',
  'vault.driveUploadFailed': 'Hochladen in Drive fehlgeschlagen.',
  'vault.driveEarlierUploadFailed':
    'Ein früheres Hochladen in Drive von diesem Gerät wurde nicht abgeschlossen: Es kann in Drive erneut versucht werden.',
};
