/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const de: AppCatalog<typeof en> = {
  'app.title': 'Mein Konto',
  'app.description': 'Mein Konto — Profil, Sicherheit und Zugänge Ihres Sytue-Kontos.',
  'app.lead': 'Ihr Profil, wie Sie sich anmelden und das Konto schützen und wo es geöffnet ist.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Sicherheitscheck',
  'checkup.all_good': 'Alles in Ordnung: Ihr Konto ist gut geschützt.',
  'checkup.dos_pasos':
    'Die Bestätigung in zwei Schritten ist aus: Ihr Passwort allein öffnet das Konto.',
  'checkup.recuperacion':
    'Ohne Passkey oder E-Mail zur Wiederherstellung außerhalb von Sytue kann ein vergessenes Passwort Sie aussperren: Ein Sytue-Postfach öffnet sich erst, wenn Sie angemeldet sind. Fügen Sie eines von beiden hinzu; mit einem Passkey melden Sie sich ohne Passwort an.',
  'checkup.sesiones': 'Offene Sitzungen auf anderen Geräten: {count}',
  'checkup.contrasenas_app': 'App-Passwörter seit 90 Tagen ungenutzt: {count}',
  'checkup.dispositivos': 'Vertrauenswürdige Geräte seit 90 Tagen nicht gesehen: {count}',
  'checkup.turn_on': 'Aktivieren',
  'checkup.add': 'Hinzufügen',
  'checkup.review': 'Prüfen',

  'profile.title': 'Profil',
  'profile.name': 'Anzeigename',
  'profile.name.hint': 'So erscheinen Sie in der gesamten Suite.',
  'profile.username': 'Benutzername',
  'profile.username.hint':
    'Über diesen Namen können Personen aus anderen Organisationen in Sytue One Sie finden, Ihnen schreiben oder Sie anrufen.',
  'profile.email': 'E-Mail-Adresse',
  'profile.email.hint': 'Bestätigt. Eine Änderung ist ein eigener Vorgang.',
  'profile.save': 'Änderungen speichern',
  'profile.saving': 'Wird gespeichert…',
  'profile.saved': 'Änderungen gespeichert.',
  'profile.failed': 'Änderungen konnten nicht gespeichert werden. Bitte erneut versuchen.',
  'profile.avatarChange': 'Avatar ändern',
  'profile.avatarAdd': 'Avatar hinzufügen',
  'profile.avatarPresets': 'Vordefinierte Farben',
  'profile.avatarUpload': 'Foto hochladen…',
  'profile.avatarRemove': 'Avatar entfernen',
  'photo.errorFormat': 'Format nicht unterstützt. Verwenden Sie JPEG, PNG, WebP oder GIF.',
  'photo.errorProcess': 'Das Bild konnte nicht verarbeitet werden.',
  'photo.errorTooLarge': 'Das Bild ist auch nach der Optimierung zu groß.',
  'photo.errorRead': 'Das Bild konnte nicht gelesen werden.',

  // --- Sesiones ---
  'sessions.title': 'Offene Sitzungen',
  'sessions.current': 'Dieses Gerät',
  'sessions.signed_in': 'Angemeldet {time}',
  'sessions.close_one': 'Diese Sitzung beenden',
  'sessions.close_named': 'Sitzung auf {device} beenden',
  'sessions.close_one_confirm':
    '{device} wird abgemeldet und muss sich erneut anmelden, um Ihr Konto zu nutzen.',
  'sessions.close_others': 'Alle Sitzungen beenden',
  'sessions.close_others_note': 'Auch diese: Sie müssen sich erneut anmelden.',
  'sessions.close_all_confirm':
    'Alle Sitzungen werden beendet, auch diese. Sie müssen sich auf jedem Gerät erneut anmelden.',
  'sessions.empty': 'Keine weiteren Sitzungen offen.',
  'sessions.failed': 'Sitzungen konnten nicht geladen werden.',
  'common.loading': 'Wird geladen…',
  'common.retry': 'Erneut versuchen',

  // --- Dispositivos ---
  'devices.title': 'Geräte',
  'devices.current': 'Dieses Gerät',
  'devices.trusted': 'Vertrauenswürdig',
  'devices.trust': 'Als vertrauenswürdig markieren',
  'devices.forget': 'Dieses Gerät vergessen',
  'devices.forget_named': '{device} vergessen',
  'devices.forget_confirm':
    '{device} wird nicht mehr erkannt und verliert den Status als vertrauenswürdig. Eine erneute Anmeldung darüber gilt als neues Gerät.',
  'devices.empty': 'Noch keine Geräte erkannt.',
  'devices.failed': 'Geräte konnten nicht geladen werden.',
  'signature.title': 'Gespeicherte Unterschrift',
  'signature.help':
    'Die Unterschrift, die sich CertiPDF beim handschriftlichen Unterschreiben merken sollte. Sie wird verschlüsselt in Ihrem Konto gespeichert.',
  'signature.empty':
    'Sie haben keine gespeicherte Unterschrift. Wenn Sie in CertiPDF von Hand unterschreiben, aktivieren Sie «Meine Unterschrift merken».',
  'signature.failed': 'Ihre gespeicherte Unterschrift konnte nicht geladen werden.',
  'signature.preview': 'Ihre gespeicherte Unterschrift',
  'signature.saved_on': 'Gespeichert am {date}',
  'signature.delete': 'Gespeicherte Unterschrift löschen',
  'signature.delete_confirm':
    'Ihre gespeicherte Unterschrift wird gelöscht. Bereits unterschriebene Dokumente behalten sie; beim nächsten handschriftlichen Unterschreiben müssen Sie sie neu zeichnen.',

  // --- Seguridad ---
  'security.title': 'Sicherheit',
  'security.failed': 'Etwas ist schiefgelaufen. Versuchen Sie es erneut.',
  'security.too_many':
    'Zu viele Versuche. Warten Sie ein paar Minuten und versuchen Sie es erneut.',
  'security.password.not_valid':
    'Das neue Passwort erfüllt die Anforderungen nicht. Prüfen Sie die Liste und versuchen Sie es erneut.',
  'security.mfa.not_verified': 'Der Code oder das Passwort ist nicht korrekt.',
  'security.mfa.already_on':
    'Die Authenticator-App ist bereits aktiv. Deaktivieren Sie sie, bevor Sie sie neu einrichten.',
  'security.mfa.code_wrong':
    'Dieser Code ist nicht korrekt. Prüfen Sie die Uhrzeit Ihres Geräts und versuchen Sie es erneut.',
  'security.mfa.no_setup': 'Es läuft keine Einrichtung. Beginnen Sie von vorn.',
  'security.mfa.not_on': 'Die Authenticator-App ist nicht aktiv.',
  'security.session_expired':
    'Ihre Sitzung ist abgelaufen. Melden Sie sich erneut an, um fortzufahren.',
  'security.passkeys.only_way_in':
    'Ihr Konto hat kein Passwort, daher ist dieser Passkey Ihre einzige Möglichkeit, sich anzumelden. Fügen Sie einen weiteren Passkey hinzu, bevor Sie diesen entfernen.',
  'security.mfa.required_by_org':
    'Ihre Organisation verlangt die Bestätigung in zwei Schritten, daher müssen Sie immer eine Möglichkeit dafür behalten: die Authenticator-App oder einen Passkey.',
  'security.passkeys.last_unlocks':
    'Wenn dieser Passkey Ihre verschlüsselten Daten öffnet, lassen sie sich auf Geräten, auf denen sie nicht schon offen sind, nicht mehr öffnen.',
  'security.passkeys.remove_last_confirm':
    'Sie können sich nicht mehr mit {name} anmelden. Es ist Ihr letzter Passkey und Sie nutzen keine Authenticator-App: Die Bestätigung in zwei Schritten wird deaktiviert, und Ihr Passwort allein öffnet das Konto wieder.',
  'security.mfa.passkeys_off_hint':
    'Um sie zu deaktivieren, entfernen Sie unten Ihre Passkeys. Ohne Passkey öffnet Ihr Passwort allein das Konto wieder.',
  'security.mfa.disable_app_title': 'Authenticator-App entfernen?',
  'security.mfa.disable_warning_passkeys':
    'Die Wiederherstellungscodes werden ungültig. Die Bestätigung in zwei Schritten bleibt mit Ihren Passkeys aktiv. Für Aktionen, bei denen Sie bestätigen müssen, dass Sie es sind, etwa das Löschen des Kontos, brauchen Sie einen Passkey, der nach PIN, Fingerabdruck oder Gesicht fragt.',
  'security.password.title': 'Passwort',
  'security.password.warning': 'Eine Änderung meldet Sie überall ab, auch hier.',
  'security.password.current': 'Aktuelles Passwort',
  'security.password.new': 'Neues Passwort',
  'security.password.requirements': 'Anforderungen an das neue Passwort:',
  'security.password.req_length': {
    one: 'Mindestens {count} Zeichen',
    other: 'Mindestens {count} Zeichen',
  },
  'security.password.req_complexity': 'Buchstaben und mindestens eine Ziffer',
  'security.password.req_different': 'Anders als das aktuelle Passwort',
  'security.password.req_met': 'Erfüllt',
  'security.password.req_pending': 'Noch nicht',
  'security.password.submit': 'Passwort ändern',
  'security.password.done': 'Passwort geändert. Alle Sitzungen wurden beendet, auch diese.',
  'security.password.signin_again': 'Erneut anmelden',
  'security.mfa.title': 'Bestätigung in zwei Schritten',
  'security.mfa.off': 'Nicht eingerichtet. Ihr Passwort allein öffnet das Konto.',
  'security.mfa.required':
    'Für diese Aktion ist eine Bestätigung in zwei Schritten erforderlich. Richten Sie sie unten ein und melden Sie sich erneut an.',
  'security.mfa.on': 'Aktiv. Bei der Anmeldung wird ein Code abgefragt.',
  'security.mfa.on_passkeys':
    'Aktiv mit Ihren Passkeys. Sie können zusätzlich eine Authenticator-App einrichten.',
  'security.mfa.enable': 'Einrichten',
  'security.mfa.scan': 'Scannen Sie dies mit Ihrer Authenticator-App.',
  'security.mfa.qr_alt': 'QR-Code zur Einrichtung der Bestätigung in zwei Schritten',
  'security.mfa.manual': 'Oder geben Sie diesen Schlüssel von Hand ein:',
  'security.mfa.code': 'Code aus der App',
  'security.mfa.confirm': 'Aktivieren',
  'security.mfa.disable': 'Deaktivieren',
  'security.mfa.disable_hint': 'Zum Deaktivieren einen gültigen Code oder Ihr Passwort eingeben.',
  'security.mfa.code_or_password': 'Code aus der App',
  'security.mfa.new_codes': 'Neue Wiederherstellungscodes',
  'security.mfa.reautenticar':
    'Die Bestätigung in zwei Schritten einschalten oder neue Wiederherstellungscodes erzeugen geht nur kurz nach der Anmeldung. Melden Sie sich erneut an und versuchen Sie es noch einmal.',
  'security.codes.title': 'Wiederherstellungscodes',
  'security.codes.once': 'Werden einmal angezeigt. Sicher aufbewahren: jeder gilt nur einmal.',
  'security.codes.saved': 'Ich habe sie gespeichert',
  'security.codes.regenerate_confirm':
    'Ihre aktuellen Wiederherstellungscodes werden sofort ungültig, auch ausgedruckte oder gespeicherte.',
  'security.codes.replaced':
    'Diese Codes ersetzen Ihre bisherigen Wiederherstellungscodes: Die alten sind nicht mehr gültig, auch ausgedruckte oder gespeicherte.',
  'security.mfa.step.need': 'Bevor Sie anfangen',
  'security.mfa.step.need.heading': 'Was Sie brauchen',
  'security.mfa.step.need.desc':
    'Eine Authentifizierungs-App auf Ihrem Handy. Sie zeigt alle 30 Sekunden einen neuen sechsstelligen Code.',
  'security.mfa.step.need.apps_title': 'Jede Authentifizierungs-App funktioniert',
  'security.mfa.step.need.apps':
    'Zum Beispiel: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Wenn Sie noch keine haben, installieren Sie eine, bevor Sie weitermachen.',
  'security.mfa.step.need.next': 'Los geht’s',
  'security.mfa.step.scan': 'Scannen',
  'security.mfa.step.scan.heading': 'Fügen Sie Ihr Konto zur App hinzu',
  'security.mfa.key_label': 'Einrichtungsschlüssel',
  'security.mfa.step.code': 'Code',
  'security.mfa.step.code.heading': 'Geben Sie den Code aus der App ein',
  'security.mfa.step.code.desc':
    'So wird vor dem Aktivieren geprüft, dass App und Konto zusammenpassen.',
  'security.mfa.code.hint': 'Sechs Ziffern. Ändert er sich beim Tippen, nehmen Sie den neuen.',
  'security.mfa.step.codes.heading': 'Speichern Sie Ihre Wiederherstellungscodes',
  'security.codes.copy': 'Alle kopieren',
  'security.codes.copied': 'Codes kopiert.',
  'security.codes.copy_failed':
    'Kopieren nicht möglich. Markieren Sie die Codes und kopieren Sie sie von Hand.',
  'security.codes.download': '.txt herunterladen',
  'security.codes.file_title': 'Sytue-Wiederherstellungscodes',
  'security.codes.file_account': 'Konto: {account}',
  'security.codes.file_date': 'Erstellt: {date}',
  'security.codes.file_note':
    'Jeder Code funktioniert nur einmal. Bewahren Sie diese Datei sicher und getrennt von Ihrem Handy auf.',
  'security.mfa.step.done': 'Fertig',
  'security.mfa.step.done.heading': 'Die Bestätigung in zwei Schritten ist aktiv',
  'security.mfa.step.done.desc':
    'Bei der nächsten Anmeldung werden Sie nach einem Code aus der App gefragt.',
  'security.mfa.passkey_tip.title': 'Fügen Sie auch einen Passkey hinzu',
  'security.mfa.passkey_tip':
    'Mit einem Passkey melden Sie sich per Fingerabdruck, Gesicht oder Bildschirmsperre an, ohne Codes einzutippen.',
  'security.mfa.passkey_tip.action': 'Passkey hinzufügen',
  'security.mfa.close': 'Schließen',
  'security.mfa.disable_title': 'Bestätigung in zwei Schritten deaktivieren?',
  'security.mfa.disable_warning': 'Dann reicht wieder Ihr Passwort allein, um das Konto zu öffnen.',
  'common.cancel': 'Abbrechen',

  // --- Perfil: el resto de la ficha ---
  'profile.given_name': 'Vorname',
  'profile.family_name': 'Nachname',
  'profile.job_title': 'Position',
  'profile.department': 'Abteilung',
  'profile.location': 'Standort',
  'profile.locale': 'Sprache',
  'profile.locale.hint': 'Gilt in der ganzen Suite und für unsere Nachrichten an Sie.',

  // --- Passkeys ---
  'security.passkeys.title': 'Passkeys',
  'security.passkeys.remove': 'Entfernen',
  'security.passkeys.remove_named': '{name} entfernen',
  'security.passkeys.remove_confirm': 'Sie können sich nicht mehr mit {name} anmelden.',
  'security.passkeys.unnamed': 'Schlüssel ohne Namen',

  // --- Contraseñas de aplicación ---
  'app_passwords.title': 'App-Passwörter',
  'app_passwords.hint':
    'Für Mail-Apps, die ein Passwort verlangen. Jedes gilt für sich und lässt sich einzeln widerrufen.',
  'app_passwords.label': 'Wofür ist es',
  'app_passwords.label.hint': 'Zum Beispiel: Mail am Laptop, Telefon.',
  'app_passwords.create': 'Passwort erstellen',
  'app_passwords.revoke': 'Widerrufen',
  'app_passwords.revoke_named': '{label} widerrufen',
  'app_passwords.revoke_confirm':
    'Apps, die {label} verwenden, können sich nicht mehr anmelden. Das lässt sich nicht rückgängig machen.',
  'app_passwords.empty': 'Noch keine App-Passwörter.',
  'app_passwords.failed': 'App-Passwörter konnten nicht geladen werden.',
  'app_passwords.unnamed': 'Ohne Namen',
  'app_passwords.once':
    'Wird einmal angezeigt. Jetzt in die App kopieren: danach nicht mehr sichtbar.',
  'app_passwords.saved': 'Ich habe es kopiert',
  'app_passwords.never_used': 'Nie benutzt',
  'app_passwords.last_used': 'Zuletzt benutzt am {date}',
  'app_passwords.reautenticar':
    'Ein App-Passwort erstellen können Sie nur in den ersten fünf Minuten nach der Anmeldung. Melden Sie sich erneut an und versuchen Sie es noch einmal.',

  // --- Perfil de configuración de Apple ---
  'profile.apple': 'Mail und Kalender auf Apple-Geräten einrichten',
  'profile.apple.hint': 'Lädt ein Konfigurationsprofil für iPhone, iPad und Mac.',

  // --- Alta de passkeys ---
  'security.passkeys.hint':
    'Melden Sie sich mit Fingerabdruck, Gesicht oder Sicherheitsschlüssel an, ohne Passwort.',
  'security.passkeys.add': 'Passkey hinzufügen',
  'security.passkeys.adding': 'Warten auf Ihr Gerät…',
  'security.passkeys.name': 'Namen vergeben',
  'security.passkeys.name.hint': 'Zum Beispiel: dieses Notebook, USB-Schlüssel.',
  'security.passkeys.duplicada': 'Dieser Schlüssel ist für dieses Konto schon registriert.',
  'security.passkeys.no_soportado': 'Dieser Browser unterstützt keine Passkeys.',
  'security.passkeys.error':
    'Der Passkey konnte nicht hinzugefügt werden. Versuchen Sie es erneut.',
  'security.passkeys.reautenticar':
    'Einen Passkey hinzufügen oder entfernen können Sie nur in den ersten fünf Minuten nach der Anmeldung. Melden Sie sich erneut an und versuchen Sie es noch einmal.',
  'security.passkeys.sin_prf':
    'Passkey hinzugefügt. Damit können Sie sich anmelden, aber er kann Ihre verschlüsselten Daten nicht öffnen: Dieser Authentifikator oder dieser Browser unterstützt das nicht. Fügen Sie einen weiteren hinzu; der Passkey dieses Geräts funktioniert meistens.',
  'security.passkeys.codes':
    'Zu Ihrem ersten Passkey gehören Wiederherstellungscodes. Wenn Sie Ihre Passkeys verlieren, geben Sie einen davon ein, wenn Sytue ID Sie bittet zu bestätigen, dass Sie es sind. Ihre verschlüsselten Daten entsperren sie nicht.',
  'security.passkeys.codes.continue': 'Weiter',

  // --- Plan y almacenamiento (cuentas personales) ---
  'plan.title': 'Tarif und Speicher',
  'plan.loading': 'Tarif wird geladen…',
  'plan.free': 'Kostenloser Tarif',
  'plan.pro': 'Pro-Tarif · 200 GB',
  'plan.enterprise': 'Enterprise-Tarif · 1 TB · Premium-Support',
  'plan.storage': 'Belegter Speicher',
  'plan.externalNote': 'Der verbundene Speicher erweitert Ihre Sytue-Kapazität.',
  'plan.externalCapacity': 'Der verbundene Speicher fügt {capacity} hinzu.',
  'plan.externalUnknown': 'Der Anbieter gibt seine Speicherkapazität nicht an.',
  'plan.baseUsage': 'Sytue: {used} von {total}',
  'plan.paidUntil': 'Bezahlt bis',
  'plan.upgrade': 'Mehr Speicher',
  'plan.upgrade.hint':
    '200 GB für 5 €/Nutzer/Monat (Pro) oder 1 TB mit Premium-Support für 25 €/Nutzer/Monat (Enterprise), für E-Mails, Dateien, Fotos und Dokumente. Jederzeit kündbar.',
  'plan.upgrade.soon':
    'Die kostenpflichtigen Tarife kommen bald; sie können noch nicht gebucht werden.',
  'plan.unavailable': 'Zahlungen sind auf dieser Installation noch nicht verfügbar.',
  'plan.error': 'Der Tarif konnte nicht geladen werden. Versuchen Sie es gleich noch einmal.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Anmeldung und Wiederherstellung',
  'recovery.hint':
    'Sie können sich mit Ihrem @Benutzernamen, Ihrer Sytue-Adresse, Ihrer Handynummer oder Ihrer E-Mail zur Wiederherstellung anmelden, immer mit demselben Passwort. An die E-Mail zur Wiederherstellung geht auch der Link zum Zurücksetzen.',
  'recovery.phone': 'Handynummer',
  'recovery.phone.hint': 'Bei der Kontoerstellung per SMS bestätigt.',
  'recovery.email': 'E-Mail zur Wiederherstellung',
  'recovery.new': 'Neue E-Mail zur Wiederherstellung',
  'recovery.send': 'Bestätigungslink senden',
  'recovery.sent':
    'Link gesendet. Öffnen Sie ihn in diesem Postfach, um die Adresse zu bestätigen.',
  'recovery.remove': 'Entfernen',
  'recovery.removed': 'E-Mail zur Wiederherstellung entfernt.',
  'recovery.invalid':
    'Diese Adresse geht nicht: Sie muss gültig sein und außerhalb von Sytue liegen.',
  'recovery.wrong_password': 'Das Passwort stimmt nicht.',
  'recovery.failed': 'Das konnte nicht gespeichert werden. Versuchen Sie es gleich noch einmal.',
  'recovery.password.hint':
    'Für jede Änderung auf dieser Karte brauchen Sie Ihr aktuelles Passwort.',
  'recovery.username.new': 'Neuer Benutzername',
  'recovery.username.hint':
    'Den bisherigen halten wir 30 Tage für Sie frei, und Sie können ihn einmal alle 30 Tage ändern.',
  'recovery.username.change': 'Benutzernamen ändern',
  'recovery.username.changed': 'Benutzername geändert.',
  'recovery.username.invalid':
    'Dieser Benutzername ist ungültig: Verwenden Sie 3 bis 64 Buchstaben, Ziffern, Punkte oder Bindestriche.',
  'recovery.username.taken': 'Dieser Benutzername ist nicht verfügbar.',
  'recovery.username.recent': 'Sie haben Ihren Benutzernamen vor weniger als 30 Tagen geändert.',
  'recovery.username.is_address':
    'Ihr Benutzername ist Ihre Sytue-Adresse, und ihr Postfach ließ sich nicht umziehen – es hat sich nichts geändert.',
  'recovery.username.address_hint':
    'Ihr Benutzername ist Ihre Sytue-Adresse: Wenn Sie ihn ändern, ändert sich Ihre Adresse. Mails an die alte erreichen Sie weiterhin, und niemand sonst kann sie übernehmen. Sie können ihn alle 30 Tage einmal ändern.',
  'recovery.username.address_changed':
    'Ihre Adresse ist jetzt {address}. Mails an die alte erreichen Sie weiterhin.',
  'recovery.phone.none':
    'Noch keine Handynummer: Fügen Sie eine hinzu, um sich auch damit anzumelden.',
  'recovery.phone.new': 'Neue Handynummer',
  'recovery.phone.format': 'Mit Ländervorwahl, zum Beispiel +49 151 0000000.',
  'recovery.phone.send': 'Code senden',
  'recovery.phone.sent': 'Wir haben einen Code per SMS an {phone} gesendet.',
  'recovery.phone.code': 'Code',
  'recovery.phone.confirm': 'Bestätigen',
  'recovery.phone.changed': 'Handynummer gespeichert.',
  'recovery.phone.invalid': 'Diese Nummer ist ungültig: Schreiben Sie sie mit Ländervorwahl.',
  'recovery.phone.same': 'Das ist schon Ihre Handynummer.',
  'recovery.phone.wait': 'Warten Sie eine Minute, bevor Sie einen neuen Code anfordern.',
  'recovery.phone.limit': 'Zu viele Codes angefordert. Versuchen Sie es später noch einmal.',
  'recovery.phone.code_wrong': 'Der Code stimmt nicht.',
  'recovery.phone.code_expired': 'Der Code ist abgelaufen. Fordern Sie einen neuen an.',
  'recovery.phone.has_account': 'Diese Handynummer gehört schon zu einem anderen Konto.',
  'recovery.phone.unavailable':
    'SMS sind gerade nicht verfügbar. Versuchen Sie es später noch einmal.',
  'delete.title': 'Mein Konto löschen',
  'delete.hint':
    'Ihre Anmeldedaten und alles, was nur Ihnen gehört, werden gelöscht; was Ihrer Organisation gehört, bleibt dort. 30 Tage lang lässt sich das Konto wiederherstellen.',
  'delete.link': 'Ansehen, was gelöscht wird, und fortfahren',
  'common.copy': 'Kopieren',
  'common.save': 'Speichern',
  'common.copied': 'Kopiert.',
  'common.copy_failed': 'Kopieren nicht möglich. Markieren und von Hand kopieren.',
  'security.passkeys.added_on': 'Hinzugefügt am {date}',
  'security.passkeys.last_used': 'Zuletzt verwendet {time}',
  'security.passkeys.never_used': 'Noch nicht verwendet',
  'security.passkeys.rename': 'Umbenennen',
  'security.passkeys.rename_named': '{name} umbenennen',
  'security.passkeys.rename_label': 'Neuer Name',
  'security.passkeys.rename_failed':
    'Der Name konnte nicht geändert werden. Bitte erneut versuchen.',
  'security.codes.print': 'Drucken',
  'security.password.suggest': 'Starkes Passwort vorschlagen',
  'security.password.suggested':
    'Speichern Sie es vor dem Ändern in Ihrem Passwortmanager: Sie brauchen es zum Anmelden.',
  'activity.title': 'Letzte Aktivität',
  'activity.hint':
    'Anmeldungen und Sicherheitsänderungen Ihres Kontos in den letzten {days} Tagen, neueste zuerst.',
  'activity.empty': 'Nichts in den letzten {days} Tagen.',
  'activity.failed': 'Die letzte Aktivität konnte nicht geladen werden.',
  'activity.more': 'Alles anzeigen',
  'activity.not_you':
    'Kommt Ihnen etwas fremd vor? Ändern Sie Ihr Passwort und schließen Sie die offenen Sitzungen.',
  'activity.change_password': 'Passwort ändern',
  'activity.see_sessions': 'Offene Sitzungen ansehen',
  'activity.kind.signin': 'Anmeldung',
  'activity.kind.signin_locked': 'Anmeldung nach Fehlversuchen gesperrt',
  'activity.kind.password_changed': 'Passwort geändert',
  'activity.kind.mfa_enabled': 'Bestätigung in zwei Schritten aktiviert',
  'activity.kind.mfa_disabled': 'Bestätigung in zwei Schritten deaktiviert',
  'activity.kind.recovery_codes': 'Neue Wiederherstellungscodes',
  'activity.kind.passkey_added': 'Passkey hinzugefügt',
  'activity.kind.passkey_removed': 'Passkey entfernt',
  'activity.kind.passkey_renamed': 'Passkey umbenannt',
  'activity.kind.app_password_created': 'App-Passwort erstellt',
  'activity.kind.app_password_revoked': 'App-Passwort widerrufen',
  'activity.kind.sessions_closed': 'Sitzungen geschlossen',
  'activity.kind.device_trusted': 'Gerät als vertrauenswürdig markiert',
  'activity.kind.device_removed': 'Gerät vergessen',
  'activity.kind.recovery_changed': 'Wiederherstellungsoptionen geändert',
  'activity.kind.username_changed': 'Benutzername geändert',
  'activity.kind.other': 'Kontoänderung',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'In Ordnung: {ok} von {total}',
  'checkup.unknown': 'Konnte nicht geprüft werden: {what}',
  'checkup.ok.recuperacion': 'Sie kommen auch mit vergessenem Passwort wieder hinein',
  'checkup.ok.sesiones': 'Keine Sitzungen auf anderen Geräten',
  'checkup.ok.contrasenas_app': 'Keine App-Passwörter, die seit 90 Tagen ungenutzt sind',
  'checkup.ok.dispositivos':
    'Keine vertrauenswürdigen Geräte, die seit 90 Tagen nicht gesehen wurden',

  // --- Buscador del índice ---
  'search.label': 'Einstellung suchen',
  'search.empty': 'Keine passende Einstellung.',
  'search.results': 'Gefundene Einstellungen: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Anzeigen: {field}',
  'password.caps': 'Die Feststelltaste ist aktiviert.',
  'password.unset':
    'Dieses Konto hat kein Passwort: Sie melden sich mit einem Passkey oder über Ihre Organisation an.',
  'password.unknown':
    'Wir wissen nicht, ob das Passwort geändert wurde. Versuchen Sie erst, sich mit dem neuen anzumelden, bevor Sie es wiederholen.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Nicht gespeicherte Änderungen',
  'profile.discard': 'Änderungen verwerfen',
  'profile.email.hint_plain': 'Eine Änderung ist ein eigener Vorgang.',
  'verify.pending':
    'Diese Adresse ist noch nicht bestätigt: Öffnen Sie den Link in der E-Mail, die wir Ihnen senden.',
  'verify.send': 'Link erneut senden',
  'verify.sent': 'Link gesendet. Öffnen Sie ihn in diesem Postfach und laden Sie diese Seite neu.',
  'verify.failed': 'Der Link konnte nicht gesendet werden. Versuchen Sie es später erneut.',
  'verify.unknown':
    'Wir wissen nicht, ob der Link gesendet wurde. Sehen Sie in Ihrem Posteingang nach, bevor Sie einen neuen anfordern.',

  // --- Tarjeta de contacto ---
  'card.title': 'Ihre Kontaktkarte',
  'card.hint':
    'Eine Datei mit Ihrem Namen, Ihrer Position und Ihrer E-Mail-Adresse, die Sie nach Belieben weitergeben können.',
  'card.phone': 'Meine Mobilnummer aufnehmen: {phone}',
  'card.download': '.vcf herunterladen',

  // --- Encuadrar la foto ---
  'crop.title': 'Bildausschnitt wählen',
  'crop.hint':
    'Ziehen Sie das Foto oder verwenden Sie die Regler, die sich auch mit den Pfeiltasten bewegen lassen.',
  'crop.zoom': 'Vergrößerung',
  'crop.x': 'Horizontale Position',
  'crop.y': 'Vertikale Position',
  'crop.use': 'Foto verwenden',

  // --- Organizaciones ---
  'orgs.title': 'Ihre Organisationen',
  'orgs.hint': 'Beitritt und Austritt regelt die Verwaltung der jeweiligen Organisation.',
  'orgs.in_use': 'In Verwendung',
  'orgs.not_active': 'Nicht aktiv',
  'orgs.personal': 'Persönliches Konto',
  'orgs.switch': 'Wechseln',
  'orgs.switch_named': 'Wechseln zu {org}',
  'orgs.switch_failed': 'Die Organisation konnte nicht gewechselt werden. Versuchen Sie es erneut.',
  'orgs.failed': 'Ihre Organisationen konnten nicht geladen werden.',
  'orgs.empty': 'Dieses Konto gehört zu keiner Organisation.',
  'orgs.role.owner': 'Eigentümer:in',
  'orgs.role.admin': 'Administrator:in',
  'orgs.role.member': 'Mitglied',
  'orgs.role.billing': 'Abrechnung',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Speicher',
  'storage.org_hint':
    'Dieser Speicher gehört der gesamten Organisation und wird von ihr verwaltet.',
  'storage.failed': 'Der belegte Speicher konnte nicht geladen werden.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Details',
  'sessions.close_rest': 'Andere Sitzungen beenden',
  'sessions.close_rest_confirm':
    'Offene Sitzungen: {total}. Alle werden beendet, außer der, die Sie gerade verwenden.',
  'sessions.close_rest_done': 'Erledigt: Die anderen Sitzungen sind beendet.',
  'sessions.close_rest_failed':
    'Sie wurden nicht beendet. Weiterhin offene andere Sitzungen: {count}',
  'sessions.maybe_this': 'Vermutlich dieser Browser',
  'sessions.how': 'Angemeldet mit',
  'sessions.amr.org': 'Ihre Organisation',
  'sessions.expires': 'Läuft ab',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'Zuerst gesehen',
  'devices.last_seen': 'Zuletzt gesehen',
  'devices.forget_old': 'Seit 90 Tagen nicht gesehene vergessen',
  'devices.forget_old_confirm':
    'Geräte, die vergessen werden: {count}. Sie gelten nicht mehr als vertrauenswürdig und verlangen wieder die Bestätigung in zwei Schritten.',
  'devices.forget_old_kept': 'Bleiben erhalten, weil sie diesem Browser ähneln: {device}',
  'cleanup.working': 'In Arbeit: {done} von {total}',
  'cleanup.done': 'Entfernt: {done}',
  'cleanup.partial': 'Entfernt: {done}. Noch offen: {left}.',
  'cleanup.wait': 'Zu viele Anfragen hintereinander: Sie können in {seconds} s fortfahren.',
  'cleanup.unknown': 'Es kam keine Antwort, daher wissen wir nicht, ob es ausgeführt wurde.',
  'cleanup.check': 'Erneut prüfen',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Seit 90 Tagen ungenutzte widerrufen',
  'app_passwords.revoke_old_confirm':
    'Passwörter, die widerrufen werden: {count}. Die Programme, die sie verwenden, können sich dann nicht mehr verbinden.',
  'connect.title': 'Verbindungsdaten',
  'connect.hint':
    'Das verlangt das Programm zusätzlich zu diesem Passwort. Beide Mailserver verwenden SSL/TLS.',
  'connect.failed': 'Die Verbindungsdaten konnten nicht geladen werden.',
  'connect.user': 'Ihre Adresse (Benutzername)',
  'connect.imap_host': 'Posteingangsserver (IMAP)',
  'connect.imap_port': 'Eingangsport',
  'connect.smtp_host': 'Postausgangsserver (SMTP)',
  'connect.smtp_port': 'Ausgangsport',
  'connect.caldav': 'Kalender (CalDAV)',
  'connect.carddav': 'Kontakte (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Verbleibende Wiederherstellungscodes: {count}',
  'security.codes.low': 'Fordern Sie neue an, bevor keine mehr übrig sind.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Nach Art filtern',
  'activity.filter.all': 'Alles',
  'activity.new_ip': 'IP-Adresse, die in dieser Liste vorher nicht vorkam',
  'activity.export_hint': 'Zeilen: {count}, mit Datum, Ereignis und IP-Adresse.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Ereignis',
  'activity.export': '.csv herunterladen',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Das war ich nicht',
  'notme.sessions':
    'Beginnen Sie hier: Wer sich Zugang verschafft hat, wird abgemeldet, und nur Sie bleiben angemeldet.',
  'notme.devices':
    'Markieren Sie, was Sie nicht kennen: Ein vertrauenswürdiges Gerät überspringt die Bestätigung in zwei Schritten.',
  'notme.apps':
    'Markieren Sie, was Sie nicht kennen: Diese Passwörter öffnen Ihre E-Mails ohne Bestätigung in zwei Schritten, und eine Änderung Ihres Passworts widerruft sie nicht.',
  'notme.second':
    'Prüfen Sie, ob die Bestätigung in zwei Schritten aktiviert ist und alles hier Aufgeführte Ihnen gehört.',
  'notme.elsewhere':
    'Entfernen oder ändern können Sie etwas im jeweiligen Abschnitt. Danach machen Sie bei diesem Schritt weiter.',
  'notme.password':
    'Heben Sie sich das für den Schluss auf: Eine Änderung beendet alle Sitzungen, auch diese.',
  'notme.remove': 'Markierte entfernen',
};
