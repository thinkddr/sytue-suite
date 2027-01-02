/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo ALEMÁN del sitio público. Traducción del inglés (`en.ts`), que es la
 * fuente de verdad: el tipo se deriva de él y una clave de más o de menos rompe
 * la compilación (docs/CONVENTIONS.md §13.1).
 *
 * El alemán es ~30 % más largo que el inglés: los TITULARES de este catálogo se
 * han acortado a propósito (no son calcos) para que no desborden el hero ni las
 * tarjetas. Tratamiento formal («Sie»), como corresponde a B2B. Vocabulario
 * DSGVO oficial: Verantwortlicher, Auftragsverarbeiter, Aufsichtsbehörde.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const de: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Zum Inhalt springen',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Brotkrumennavigation',
  'nav.products': 'Produkte',
  'nav.sovereignty': 'Souveränität',
  'nav.standards': 'Offene Standards',
  'nav.pricing': 'Preise',
  'footer.office': 'Europäisches Office',
  'footer.pricing': 'Preise',
  'home.pricing.title': 'Drei Tarife, die ganze Suite',
  'home.pricing.body':
    'Dieselben Produkte in allen dreien: Was sich ändert, ist der Speicher pro Nutzer. Keine abgespeckten Editionen.',
  'home.pricing.tax': 'zzgl. MwSt.',
  'home.pricing.per': '/Nutzer/Monat',
  'home.pricing.cta': 'Mit dem Vertrieb sprechen',
  'home.pricing.commitment.title': 'Eine Zusage fürs Leben',
  'home.pricing.commitment.body':
    'Der Preis pro Nutzer steigt alle vier Jahre um 0,50 €, und sonst nichts: lebenslang. Sie wissen es am Tag Ihres Beitritts, und es ändert sich nicht.',
  'home.pricing.included.title': 'Eine einzige Edition',
  'home.pricing.included.body':
    'Keine Tarife pro Funktion, keine Stufen, keine abgespeckten Editionen: Die gesamte Suite ist im Preis pro Nutzer enthalten, mit denselben Funktionen für alle.',
  'home.pricing.metered.title': 'Was separat berechnet wird',
  'home.pricing.metered.body': 'Zusätzlicher Speicher: nach Verbrauch oder in Blöcken.',
  'home.pricing.storage.title': 'Der Speicher wird geteilt',
  'home.pricing.storage.body':
    'Das Kontingent jeder Person zählt zum Kontingent der Organisation: Was die eine nicht verbraucht, nutzen die anderen. Und das Kontingent pro Nutzer lässt sich in der Organisation anpassen.',
  'home.pricing.more': 'Preise im Detail, mit Rechner',
  'meta.pricing.title': 'Preise — Sytue One',
  'meta.pricing.description':
    'Drei Tarife mit der ganzen Suite, Preis pro Nutzer und Monat. Berechnen Sie, was Sytue One Ihre Organisation kostet.',
  'pricing.calc.title': 'Was würde es kosten?',
  'pricing.calc.body': 'Wählen Sie einen Tarif und wie viele Personen ihn nutzen werden.',
  'pricing.calc.plan': 'Tarif',
  'pricing.calc.seats': 'Anzahl der Nutzer',
  'pricing.calc.seatsHelp': 'Ein Nutzer für jede Person mit eigenem Konto.',
  'pricing.calc.education': 'Bildungseinrichtung',
  'pricing.calc.perUser': 'Pro Nutzer und Monat',
  'pricing.calc.total': 'Gesamt pro Monat',
  'nav.downloads': 'Downloads',
  'nav.aria': 'Website-Navigation',
  'nav.ariaMobile': 'Mobile Navigation',
  'nav.home': 'Sytue One — Startseite',
  'nav.openMenu': 'Menü öffnen',
  'nav.closeMenu': 'Menü schließen',
  'theme.toLight': 'Zum hellen Modus wechseln',
  'theme.toDark': 'Zum dunklen Modus wechseln',
  'lang.label': 'Sprache',
  'cta.start': 'Kostenlos starten',
  'cta.signIn': 'Anmelden',
  'cta.seeSuite': 'Suite ansehen',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Europäisches Office & souveräne Produktivitätssuite',
  'meta.home.description':
    'Sytue One: das europäische Office 100 % in der EU. Dokumente, Tabellen, Präsentationen, PDF, E-Mail, Dateien, Kalender und Videoanrufe auf offenen Standards.',
  'home.hero.lead': 'Ihre Produktivität,',
  'home.hero.accent': 'souverän und europäisch',
  'home.hero.subtitle':
    'E-Mail, Dateien, Dokumente, Kalender, Chat und Videoanrufe — integriert wie eine einzige Anwendung und vollständig in der EU gehostet.',
  'home.hero.note': 'Ohne Kreditkarte. Daten bei Scaleway (EU). Begleitete Migration.',
  'home.privacy.title': 'Ihre Arbeit gehört Ihnen. Ihre Privatsphäre auch.',
  'home.privacy.body':
    'Wir verkaufen Ihre Daten nicht und nutzen sie nicht, um Werbeprofile zu erstellen.',
  'home.privacy.anonymity':
    'Sytue Analytics schützt Ihre Privatsphäre mit aggregierten Statistiken, ohne Tracking-Cookies und mit pseudonymen Besucherkennungen, die täglich wechseln und für jede Website getrennt sind.',
  'home.privacy.account':
    'Für die Nutzung der Suite benötigen wir Kontodaten und Zugriffsprotokolle, damit wir den Dienst bereitstellen und sicher betreiben können.',
  'home.privacy.link': 'So schützen wir Ihre Privatsphäre',
  'home.stats.aria': 'Europäische Präsenz',
  'home.stats.regions': 'EU-Regionen (fr-par · nl-ams · On-Premise Madrid)',
  'home.stats.apps': 'Apps mit einer einzigen Identität',
  'home.stats.standards': 'Offene Standards: OIDC, JMAP, CalDAV, CardDAV und WebDAV',
  'home.products.title': 'Eine Suite, ein Erlebnis',
  'home.products.subtitle':
    'Jedes Produkt teilt Design, Identität und Oberfläche. Sie wirken und verhalten sich wie eine einzige Anwendung.',
  'home.integration.title': 'Integration, wie sie sein soll',
  'home.integration.subtitle':
    'Eine Anmeldung öffnet alles. Automatische Bereitstellung (SCIM) aus Sytue ID.',
  'home.integration.sso.title': 'Single Sign-on',
  'home.integration.sso.body':
    'Eine Identität (Sytue ID) für die gesamte Suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Gemeinsame Oberfläche',
  'home.integration.shell.body':
    'Topbar, App-Umschalter, Suche und globale Benachrichtigungen in jedem Produkt.',
  'home.integration.cross.title': 'Übergreifende Aktionen',
  'home.integration.cross.body':
    'Dateien aus Drive in Mail anhängen, aus einer E-Mail einen Calendar-Termin machen und ihn in Rooms teilen — ohne den Arbeitsfluss zu verlassen.',
  'home.sovereignty.title': 'Echte Souveränität',
  'home.sovereignty.body':
    'Das ist kein Marketingversprechen, sondern die Architektur. Die Infrastruktur läuft ausschließlich in europäischen Regionen, und alles baut auf offenen, prüfbaren Protokollen auf — ohne Hintertüren.',
  'home.sovereignty.link': 'Warum offene Standards',
  'home.sovereignty.eu.title': '100 % in der EU',
  'home.sovereignty.eu.body':
    'Die gesamte Infrastruktur in der EU: Scaleway (fr-par / nl-ams) und eine On-Premise-Zone in Madrid. Keine US-Anbieter für personenbezogene Daten.',
  'home.sovereignty.gdpr.title': 'DSGVO-Konformität',
  'home.sovereignty.gdpr.body':
    'AV-Vertrag, Verarbeitungsverzeichnis, Runbook für Betroffenenrechte und Löschfristen. Verschlüsselt bei der Übertragung (TLS 1.3), im Ruhezustand und mit optionalem Post-Quanten-Ende-zu-Ende-Tresor.',
  'home.sovereignty.lockin.title': 'Kein Lock-in',
  'home.sovereignty.lockin.body':
    'Auf offenen Standards gebaut: OIDC, JMAP, CalDAV, CardDAV und WebDAV. Ihre Daten bleiben portabel.',
  'home.standards.overline': 'Eigenentwicklung von Sytue',
  'home.standards.title': 'Auf offenen Standards gebaut',
  'home.standards.body':
    'Jedes Sytue-Produkt ist eine Eigenentwicklung in Go und Astro + Preact auf offenen Protokollen (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Keine fremden Engines: Ihre Daten sind portabel und Ihre Suite ist souverän.',
  'home.cta.title': 'Holen Sie sich die Kontrolle zurück',
  'home.cta.body':
    'Starten Sie heute mit Ihrer Organisation. Begleitete Migration von Google Workspace oder Microsoft 365.',
  'home.cta.primary': 'Organisation anlegen',
  'home.cta.secondary': 'Mit dem Vertrieb sprechen',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Entdecken',
  'product.mail.blurb': 'Private, europäische E-Mail über JMAP — ohne Tracker und Werbung.',
  'product.drive.blurb': 'Dateien und Zusammenarbeit im Design Ihrer Organisation.',
  'product.docs.blurb':
    'Kollaborative Dokumente mit Stilen, Zeichnungen, Verweisen und PDF-Export.',
  'product.calendar.blurb': 'Ein CalDAV-Kalender, verzahnt mit der restlichen Suite.',
  'product.contacts.blurb': 'CardDAV-Kontakte, geteilt in Ihrer Organisation.',
  'product.notes.blurb':
    'Notizbücher, Tagebuch, Aufgaben und Stiftzeichnung — verschlüsselt und offline.',
  'product.photos.blurb': 'Fotogalerie und nicht-destruktiver Bildeditor mit Ebenen und Vektoren.',
  'product.rooms.blurb': 'Verschlüsselte Kanäle, Nachrichten und Team-Videoanrufe an einem Ort.',
  'product.cast.blurb':
    'Video auf Abruf und Livestreaming: hochladen, senden und teilen, in der EU.',
  'product.pages.blurb':
    'Websites und Onlineshops für Ihr Unternehmen, nach Ihren Vorstellungen gestaltet und in der EU veröffentlicht.',
  'product.bases.blurb': 'Interaktive Berichte, externe Daten und gemeinsame Tabellen, in der EU.',
  'product.cloud.blurb': 'Plattform für Deployments und verwaltete Daten, in der EU.',
  'product.id.blurb': 'Eine einzige Identität (SSO + MFA) mit Sytue ID.',
  'product.one.blurb':
    'Ihre Startseite der Suite: Anwendungen, Schnellzugriffe, letzte Aktivität und Hinweise.',
  'product.sheets.blurb':
    'Tabellenkalkulation mit Formeln, externen Daten und Diagrammen, von vielen Händen bearbeitet.',
  'product.slides.blurb': 'Präsentationen mit Ihrer Marke, Designs und Referentenansicht.',
  'product.pdf.blurb':
    'PDFs lesen, kommentieren, unterschreiben und ordnen, ohne dass sie Europa verlassen.',
  'product.console.blurb': 'Verwaltung der Organisation: Personen, Zugriff, Compliance und Audit.',
  'product.erp.blurb':
    'Vierundzwanzig Module und ein doppisches Buch, das die Datenbank nicht aus dem Gleichgewicht lässt.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Die gesamte Suite',
  'productPage.features': 'Alles, was {name} kann',
  'productPage.featuresPlanned': 'Was {name} können wird',
  'productPage.builtOn': 'Gebaut auf {standard}',
  'productPage.fromScratch':
    'Der Editor von Docus, Calcus, Diapos und CertiPDF ist von Grund auf neu geschrieben: eine eigene Engine von Sytue, keine Integration eines Drittanbieters.',
  'productPage.shot': 'Der Hauptbildschirm von {name}, genau so wie nach der Anmeldung.',
  'productPage.shotFeatures': '{name} im Einsatz, mit seinen Funktionen im Bild.',
  'productPage.open': '{name} öffnen',
  'productPage.enDesarrollo':
    'Dieses Produkt befindet sich in Entwicklung: Es ist noch nicht verfügbar.',
  'productPage.included':
    'In Sytue One enthalten: Eine Identität (Sytue ID) und eine Anmeldung geben Zugriff auf alle Produkte. Daten zu 100 % in der EU (Scaleway) und portabel über offene Standards.',
  'product.mail.tagline': 'Private, europäische E-Mail — ohne Tracker und ohne Werbung.',
  'product.mail.standard': 'JMAP (offener Standard)',
  'product.mail.p1':
    'Schneller Posteingang mit Threads, Labels, Filtern, Zurückstellen und gespeicherten Suchen.',
  'product.mail.p2': 'Externe Konten verbinden (Gmail, Outlook, Yahoo, iCloud, IMAP und POP3).',
  'product.mail.p3':
    'Optionaler Post-Quanten-Tresor, Anhänge aus Drive und Verknüpfung mit Calendar.',
  'product.mail.p4':
    'Verschlüsselt bei der Übertragung (TLS 1.3). Die Infrastruktur von Sytue befindet sich in der EU. Der Standort externer Dienste hängt von ihrem Anbieter ab.',
  'product.drive.tagline': 'Ihre Dateien und Ihre Zusammenarbeit, im Design Ihrer Organisation.',
  'product.drive.standard': 'WebDAV (offener Standard)',
  'product.drive.p1':
    'Hochladen, ordnen und über kontrollierte Links teilen (Rechte und Ablaufdatum).',
  'product.drive.p2':
    'Clientseitig Post-Quanten-verschlüsselter Tresor, entsperrt mit Ihrer Sytue ID.',
  'product.drive.p3':
    'Externen Speicher verbinden: Google Drive, OneDrive, S3, WebDAV oder Ihr NAS.',
  'product.drive.p4':
    'Speicher auf S3-Basis in europäischen Regionen, mit integrierten Viewern und PDF-Werkzeugen.',
  'product.docs.tagline':
    'Dokumente mit Echtzeit-Co-Editing, vollem Layout-Werkzeugsatz und offenen Formaten.',
  'product.docs.standard': 'ODF/OOXML-Formate und gemeinsames Bearbeiten in Echtzeit',
  'product.docs.p1': 'Gemeinsam schreiben, mit Präsenz, Kommentarsträngen und Änderungsverfolgung.',
  'product.docs.p2': 'Eigene Stile, Seitenabschnitte, Formeln, Zeichnungen und Verweise.',
  'product.docs.p3': 'Organisationsvorlagen, Markendesigns und barrierefreier Export als PDF/UA-1.',
  'product.docs.p4':
    'Word- und OpenDocument-Dateien öffnen; alles gespeichert in Ihrem europäischen Drive.',
  'product.calendar.tagline': 'Ihr Kalender, verzahnt mit der restlichen Suite.',
  'product.calendar.standard': 'CalDAV (offener Standard)',
  'product.calendar.p1':
    'Tages-, Mehrtages-, Wochen-, Monats- und Terminansicht mit zweiter Zeitzone.',
  'product.calendar.p2':
    'Serientermine, Konfliktwarnungen, geteilte Verfügbarkeit und native Erinnerungen.',
  'product.calendar.p3': 'Termine direkt aus einer E-Mail in Mail oder aus einer Notiz anlegen.',
  'product.calendar.p4': 'Kompatibel mit jedem CalDAV-Client.',
  'product.contacts.tagline': 'Die Kontakte Ihrer Organisation — geteilt und portabel.',
  'product.contacts.standard': 'CardDAV (offener Standard)',
  'product.contacts.p1': 'Gemeinsames Adressbuch für Ihre Organisation, mit letzten Interaktionen.',
  'product.contacts.p2': 'Import und Export in vCard und CSV.',
  'product.contacts.p3':
    'Duplikate ohne Datenverlust zusammenführen und unvollständige Karten erkennen.',
  'product.contacts.p4': 'Kompatibel mit jedem CardDAV-Client.',
  'product.notes.tagline': 'Alles, was Sie behalten wollen — an einem Ort und in Ihrer Hand.',
  'product.notes.standard': 'Eigenes Modell auf offenen Standards (eigene REST-API)',
  'product.notes.p1':
    'Verschachtelte Notizbücher, Tagebuch, einheitliche Aufgaben sowie freie, Spalten- oder Listenansicht.',
  'product.notes.p2':
    'Block-Editor, Stiftzeichnung sowie Links zu Drive, Docus, Calendar, Rooms und anderen Notizen.',
  'product.notes.p3': 'Ende-zu-Ende-Verschlüsselung: Ihr Schlüssel verlässt niemals Ihr Gerät.',
  'product.notes.p4':
    'Offline-Erfassung und volle Kontrolle darüber, was in die Suite-Suche gelangt.',
  'product.rooms.tagline': 'Kanäle, Nachrichten und Team-Videoanrufe, vereint.',
  'product.rooms.standard':
    'Ende-zu-Ende-verschlüsseltes Messaging (Matrix) und WebRTC-Anrufe (LiveKit)',
  'product.rooms.p1':
    'Ende-zu-Ende-verschlüsselte Kanäle, Direktnachrichten und organisationsübergreifende Chats.',
  'product.rooms.p2': 'Videoanrufe und Sprachnachrichten direkt in jedem Kanal.',
  'product.rooms.p3':
    'Erwähnungen, Erinnerungen, gespeicherte Antworten und einheitliche Benachrichtigungen.',
  'product.rooms.p4':
    'Durchsuchbarer Verlauf, Offline-Lesen und Drive-Integration in ganz Sytue One.',
  'product.cloud.p4': 'Eigene Domains mit automatischem TLS.',
  'product.cloud.p3': 'Verwalteter S3-Speicher und Functions.',
  'product.cloud.p2': 'Postgres-Datenbank mit automatischer REST-API.',
  'product.cloud.p1': 'Eine Preview für jeden PR und sofortiges Rollback.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline': 'Ihr Code deployt und Ihre Daten verwaltet, in der Europäischen Union.',
  'product.id.tagline': 'Eine Identität für die gesamte Suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (offener Standard)',
  'product.id.p1': 'Single Sign-on in allen Produkten — entsperrt auch den verschlüsselten Tresor.',
  'product.id.p2': 'Passkeys (WebAuthn), TOTP-MFA und Anmeldung über verifiziertes Mobilgerät.',
  'product.id.p3': 'Automatische Bereitstellung (SCIM) und SAML-Föderation aus Ihrem Verzeichnis.',
  'product.id.p4': 'Profil, Sitzungen, Self-Service-Datenexport und Kontokontrolle an einem Ort.',
  'product.one.tagline': 'Ganz Sytue One einen Klick entfernt, durch dieselbe Tür.',
  'product.one.standard': 'Eine Anmeldung (Sytue ID) für die ganze Suite',
  'product.one.p1':
    'Anpassbarer Launcher mit Ihren Apps, Ungelesen-Zählern und verbundenen Werkzeugen.',
  'product.one.p2': 'Suiteweite Suche und Befehlspalette (⌘K) mit Filtern und Rechner.',
  'product.one.p3':
    'Heutige Meetings mit Beitrittslink, ungelesene Mails, Weltuhren, Speicherkontingent und Zuletzt verwendet.',
  'product.one.p4':
    'Native Desktop- und Mobil-Apps, die auch offline und ohne Konto funktionieren.',
  'product.sheets.tagline': 'Zahlen, die man versteht, in einem Blatt, das mitarbeitet.',
  'product.sheets.standard': 'ODF/OOXML-Formate und gemeinsames Bearbeiten in Echtzeit',
  'product.sheets.p1': 'Über 850 Formeln, Namens-Manager, Schnellanalyse und Formelüberwachung.',
  'product.sheets.p2':
    'Externe Daten aus SQL-Datenbanken, APIs und Sytue Dashboards einbinden und transformieren.',
  'product.sheets.p3':
    'Erweiterte Pivot-Tabellen, Zeitachsen, Datenschnitte und über 15 Diagrammtypen.',
  'product.sheets.p4': 'Export als ODS, XLSX und PDF; Excel-Dateien öffnen.',
  'product.slides.tagline': 'Erzählen Sie die Geschichte; die Folie hält Schritt.',
  'product.slides.standard': 'ODF/OOXML-Formate und gemeinsames Bearbeiten in Echtzeit',
  'product.slides.p1': 'Eigene Designs, Layouts und Folienmaster mit der Marke Ihrer Organisation.',
  'product.slides.p2':
    'Referentenansicht mit Notizen, Laserpointer, Live-Stift und Cast-Übertragung.',
  'product.slides.p3': '62 Formen, Vektorkombination, Effekte, Diagramme, SmartArt und Formeln.',
  'product.slides.p4': 'Export als ODP, PPTX und PDF; PowerPoint-Dateien öffnen.',
  'product.pdf.tagline': 'PDF von Anfang bis Ende — im Browser und in den nativen Apps.',
  'product.pdf.standard':
    'PDF (ISO 32000) mit Standard-Anmerkungen, Formularen und eIDAS-Signaturen',
  'product.pdf.p1': 'Bequem lesen, markieren, kommentieren, zeichnen, messen und vergleichen.',
  'product.pdf.p2':
    'Mit Ihrem Zertifikat signieren, externe Signaturen anfordern und Widerruf prüfen.',
  'product.pdf.p3':
    'Visueller Seitenorganisator: zusammenführen, teilen, verschachteln, Broschüre, zuschneiden und Wasserzeichen.',
  'product.pdf.p4':
    'Formulare, endgültiges Schwärzen, OCR, Passwörter und volle Tresor-Unterstützung auf dem Gerät.',
  'product.console.tagline': 'Steuern Sie die Suite, ohne einen Bildschirm zu verlassen.',
  'product.console.standard': 'SCIM, SAML und OpenID Connect (offene Standards)',
  'product.console.p1':
    'Personen, statische und dynamische Gruppen, Rollen und modulbezogene ERP-Rechte.',
  'product.console.p2':
    'SSO mit Ihrem Anbieter, SCIM-Provisionierung und Regeln für externen Zugriff.',
  'product.console.p3':
    'Regeln für bedingten Zugriff, vertrauenswürdige Geräte und privilegierter Zugriff mit Genehmigung.',
  'product.console.p4': 'DSGVO-Nachweise, Legal Holds und Audit-Protokoll zum Export an Ihr SIEM.',
  'product.erp.tagline': 'Das ganze ERP – und der Modellkatalog ist eine Datendatei.',
  'product.erp.standard': 'Doppelte Buchführung, Modellkatalog als JSON und eine einzige REST-API',
  'product.erp.p1':
    'Vierundzwanzig Module und sechsunddreißig Modelle: Kontakte, Verkauf, Einkauf, Lager, Fertigung, Fakturierung, Buchhaltung, Projekte und Personal.',
  'product.erp.p2':
    'VERI*FACTU-Verkettung, E-Rechnungen in Facturae und UBL, Norma-43-Banking und integrierte Kasse (POS).',
  'product.erp.p3':
    'Beträge liegen in ganzen Cent vor, nie als Gleitkommazahl, und den Ausgleich erzwingt die Datenbank.',
  'product.erp.p4':
    'Gebuchtes bleibt unangetastet: korrigiert wird mit einer weiteren Buchung – das unterscheidet ein Buch von einer Tabelle.',
  'product.one.f1':
    'Anpassbarer Launcher mit allen Suite-Apps (sortieren, ausblenden, Ungelesen-Badges) und verbundenen Drittanbieter-Tools Ihrer Organisation.',
  'product.one.f2':
    'Schnellaktionen: E-Mail schreiben, neues Dokument, in Drive hochladen, Termin, Kontakt, Notiz oder Kanal anlegen.',
  'product.one.f3':
    'Startseite mit Meeting-Beitritt, Countdown, Morgen und diese Woche, ungelesenen Mails, Weltuhren und Speicherbelegung.',
  'product.one.f4':
    'Globale Suche und Befehlspalette (⌘K / Strg+K) mit App- und Datumsfiltern, letzten Suchen, Portalbefehlen und Rechner.',
  'product.one.f5':
    'Zuletzt verwendet in der ganzen Suite mit Anheften und Entfernen sowie Suche und Filtern in Aktivität.',
  'product.one.f6':
    'Benachrichtigungszentrum für alle Ihre Organisationen, mit Suche, Gruppierung doppelter Hinweise, Stapel-Lesen und eigenem Status mit Ablauf.',
  'product.one.f7':
    'Self-Service-Assistent „Daten mitbringen“ zum Import von E-Mails, Dateien, Kalender und Kontakten aus Google Workspace oder Microsoft 365.',
  'product.one.f8':
    'Eine einzige Anmeldung entsperrt den Post-Quanten-Tresor in Drive, Mail, Photos, Notepads und Rooms.',
  'product.one.f9':
    'Geräte verbinden: Profil für iPhone und Mac, Android und Desktop, in zwei Schritten.',
  'product.one.f10':
    'Native Desktop- und Mobil-Apps mit interaktiven System-Widgets, automatischen Updates und voller Offline-Nutzung ohne Konto.',
  'product.one.f11': 'Willkommensassistent, der die Organisation ohne Handbücher startklar macht.',
  'product.mail.f1':
    'Unterhaltungsstränge mit Lesen, Antworten, Weiterleiten als Anhang, Suche im Strang und vollständigem Drucken.',
  'product.mail.f2':
    'Ordner, farbige Labels, wichtige Absender, gespeicherte und letzte Suchen sowie Operatoren (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatische Regeln bei Eingang oder auf bestehende Mails, Zurückstellen, Stummschalten, Anheften und Nachfass-Erinnerungen.',
  'product.mail.f4':
    'Geplanter Versand (auch Sofortversand), „Senden rückgängig“, Senden und Archivieren sowie Offline-Warteschlange.',
  'product.mail.f5':
    'Mehrere Signaturen, gespeicherte Antwortvorlagen, Absender-Aliase und automatische Abwesenheitsnotiz.',
  'product.mail.f6': 'Geteilte und delegierte Postfächer mit Lese- und Senderechten.',
  'product.mail.f7':
    'Rich-Text-Editor mit Drive-Anhängen ohne Dateiduplizierung, Fotoverkleinerung, Drag-and-drop und Warnung bei externen Adressen.',
  'product.mail.f8':
    'Externe Inhalte standardmäßig blockiert, Tracker-Zähler, Warnung vor irreführenden Links und Ein-Klick-Abmeldung bei Listen.',
  'product.mail.f9':
    'Absenderprüfung (SPF, DKIM, DMARC) und signierte Mails (PGP und S/MIME) geprüft und markiert; Roh-Header und Originalansicht (.eml).',
  'product.mail.f10':
    'Optionales Postfach im Post-Quanten-Tresor mit Suchoperatoren, Regeln und Drive-Integration.',
  'product.mail.f11':
    'Externe Konten direkt in Mail: Gmail, Outlook, Yahoo, iCloud, IMAP und POP3 neben Ihrem Sytue-Postfach verbinden.',
  'product.mail.f12':
    'Zugriff auch über Thunderbird, Outlook, Apple Mail oder Ihr Smartphone mit App-Passwörtern.',
  'product.mail.f13':
    'Anhangsvorschau ohne Download, alle Anhänge als ZIP herunterladen und Bestätigungscodes mit einem Klick kopieren.',
  'product.mail.f14':
    'Adress-Chips mit Contacts einen Klick entfernt, automatisches BCC bei vielen Personen und Warnung, wenn Sie „Anhang“ schreiben, ohne etwas anzuhängen.',
  'product.mail.f15':
    'Posteingangs-Hygiene: alle Mails eines Absenders aufräumen, Speicherfresser sehen und im Stapel verschieben oder herunterladen.',
  'product.mail.f16':
    'Regeln direkt aus einer offenen E-Mail, Papierkorb in einem Schritt leeren, kompakte Liste und Tastenkürzel mit „?“.',
  'product.drive.f1':
    'Meine Ablage, Teamablagen, Für mich freigegeben, angeheftete Ordner, Zuletzt, Favoriten und durchsuchbarer Papierkorb mit Stapel-Wiederherstellung.',
  'product.drive.f2':
    'Hochladen per Ziehen oder Einfügen, Konfliktabfrage, Uploads abbrechen, Verschieben/Umbenennen rückgängig machen sowie Stapelaktionen.',
  'product.drive.f3':
    'Freigabelinks mit zwei Stufen (Ansehen oder Bearbeiten), Passwort und Ablaufdatum sowie Vertraulichkeitslabels gegen öffentliche Links.',
  'product.drive.f4': 'Versionsverlauf mit Wiederherstellung und direktem Versionsvergleich.',
  'product.drive.f5':
    'Integrierte Viewer ohne Download: Bilder mit Zoom, Drehen und Diashow, formatiertes Markdown, CSV-Tabellen, PDFs sowie ZIP-Vorschau und -Entpacken.',
  'product.drive.f6':
    'Reintextdateien direkt erstellen und bearbeiten oder Office-Dokumente in Docus, Calcus, Diapos und CertiPDF öffnen.',
  'product.drive.f7':
    'PDF-Seiten direkt in Drive organisieren: auswählen, umsortieren, löschen, drehen, nummerieren, Wasserzeichen, Kopf- und Fußzeilen.',
  'product.drive.f8':
    'Clientseitig Post-Quanten-verschlüsselter Tresor (age-MLKEM768-X25519), einmal mit Sytue ID entsperrt und suiteweit geteilt.',
  'product.drive.f9':
    'Eigenen Speicher verbinden: Google Drive, Microsoft OneDrive, S3-Buckets, WebDAV oder ein lokales NAS über einen Sytue-Tunnel.',
  'product.drive.f10':
    'Speicher-Werkzeuge: nach Dateityp filtern, Ordnergrößen, Duplikatsuche, größte Dateien anzeigen und Ordnerliste als CSV exportieren.',
  'product.drive.f11':
    'In einem Rooms-Kanal teilen, ohne Duplikat an Mail anhängen oder ein Video direkt nach Sytue Cast kopieren.',
  'product.drive.f12':
    'WebDAV-Zugriff und nativer Desktop-Client, integriert in den Dateimanager Ihres Systems.',
  'product.drive.f13': 'S3-Speicher in europäischen Regionen, mit stets sichtbarem Kontingent.',
  'product.drive.f14': 'Offline-Warteschlange in der nativen App und suiteweite Suche.',
  'product.docs.f1':
    'Kollaboratives Bearbeiten in Echtzeit mit Live-Präsenz, Aktivitätsbereich und direkten Sprach-/Videoanrufen aus dem Dokument.',
  'product.docs.f2':
    'Menüband mit Registern: Start, Einfügen, Layout, Referenzen, Sendungen und Überprüfen.',
  'product.docs.f3':
    'Eigene Absatz- und Zeichenformate, Kapitälchen, Zeichenabstand, Rahmen und Schattierung, Unterstreichungsarten, doppelt durchgestrichen und Texteffekte.',
  'product.docs.f4':
    'Komplettes Seitenlayout: Abschnitte mit eigenen Formaten und Rändern, erste/gerade Kopf- und Fußzeilen, Deckblätter, Initialen, Zeilennummern, Silbentrennung und Steuerzeichen (¶).',
  'product.docs.f5':
    'Vektor-Zeicheneditor, 62 Office-Formen (28 mit gelben Ziehpunkten und Verläufen), SmartArt, Diagramme, Textfelder mit Textumbruch sowie Bildkorrekturen.',
  'product.docs.f6':
    'Tabellen mit 24-Stile-Galerie, Sortierung, Umwandlung Text-in-Tabelle und umgekehrt sowie eingebettete Power-BI-Berichte.',
  'product.docs.f7':
    'Formeleditor, Textmarken, interne Links, klappbare Gliederung, Inhalts-, Abbildungs- und Tabellenverzeichnisse, Fußnoten und Zitate nach MLA, Chicago, ISO 690 und IEEE.',
  'product.docs.f8': 'Sendungen: Seriendruck für Briefe, Umschläge und Etiketten.',
  'product.docs.f9':
    'Kommentarstränge, Änderungsverfolgung, direkter Versionsvergleich und pro Person geschützte Abschnitte.',
  'product.docs.f10':
    'Werkzeuge für Schreiben und Barrierefreiheit: Regex-Suchen/Ersetzen, AutoKorrektur, Wortziel, Lesbarkeit, Fokusmodus, Vorlesen und Barrierefreiheitsprüfung.',
  'product.docs.f11':
    'Organisationsvorlagen mit Versionierung, wiederverwendbare Bausteine, Markendesigns per Ein-Klick-Update und öffentliche Links mit Passwort und Ablauf.',
  'product.docs.f12':
    'Optionaler KI-Assistent zum Umschreiben, Übersetzen oder Zusammenfassen, nur wenn Ihre Organisation ihn aktiviert.',
  'product.docs.f13':
    'Export nach ODT, DOCX, barrierefreiem PDF/UA-1, HTML und Markdown; Word- und OpenDocument-Dateien aus Drive öffnen.',
  'product.docs.f14': 'Kopf- und Fußzeilen, eigene Seitennummerierung, Symbole und Wasserzeichen.',
  'product.docs.f15':
    'Automatisches Speichern in Ihrem europäischen Drive, mit vollständigem Versionsverlauf.',
  'product.sheets.f1':
    'Über 850 Formeln mit Kontexthilfe, sofortiger Neuberechnung und Namens-Manager (Arbeitsmappe oder Blatt).',
  'product.sheets.f2':
    'Formelüberwachung: Formeln anzeigen, Vorgänger und Nachfolger prüfen, schrittweise Auswertung, Überwachungsfenster, geteilte Bereiche und Gehe zu Inhalte.',
  'product.sheets.f3':
    'Formatierung: Zellformate, bedingte Formatierung (Durchschnitte, Daten, Symbole, Balken), doppelte und Buchhaltungs-Unterstreichung, Textdrehung, Anpassen und Gebietsschema-Zahlenformate.',
  'product.sheets.f4':
    'Datenwerkzeuge: Schnellanalyse (Strg+Q), Blitzvorschau nach Beispiel, Reihen, Prognoseblatt, Konsolidieren, Spaltenstatistik, Kontrollkästchen und Datenprüfung.',
  'product.sheets.f5':
    'Persönliche benannte Filteransichten, erweiterter Kriterienfilter, mehrspaltige Sortierung sowie Sortieren/Filtern nach Farbe oder Symbol.',
  'product.sheets.f6':
    'Diagramme: Wasserfall, Histogramm, Pareto, Trichter, Boxplot, Treemap, Sunburst, Blasen, Kurs, PivotChart, Sparklines, Trendlinien, Fehlerindikatoren und Sekundärachsen.',
  'product.sheets.f7':
    'Pivot-Tabellen mit berechneten Feldern und Elementen, Gruppierung, Abweichungen, Rangfolgen, Zeitachsen, Datenschnitten und Drilldown.',
  'product.sheets.f8':
    'Externe Daten: Daten aus PostgreSQL, MySQL, MariaDB, SQL Server, REST-APIs und Sytue Dashboards abrufen, schrittweise transformieren und aktualisieren.',
  'product.sheets.f9': 'Solver zur Zielwertsuche sowie eigene Skripte und Makros.',
  'product.sheets.f10':
    'Formen und Bilder im Blatt: 62 Office-Formen mit gelben Griffen, Verläufen, Spiegelung, Leuchten, Abschrägung und Bildkorrekturen.',
  'product.sheets.f11':
    'Geschützte Blätter mit pro Person bearbeitbaren Bereichen, zellverankerten Kommentaren und Echtzeit-Zusammenarbeit mit Präsenz.',
  'product.sheets.f12':
    'Druckeinrichtung: Druckbereich, wiederholte Titelzeilen/-spalten, Ränder, Papierformat und Skalierung auf Seiten.',
  'product.sheets.f13':
    'Suche über die gesamte Arbeitsmappe, Hervorhebung aktiver Zeile/Spalte sowie Blätter aus- und einblenden.',
  'product.sheets.f14': 'Export als ODS, XLSX und PDF; Excel- und Calc-Dateien aus Drive öffnen.',
  'product.slides.f1':
    'Eigene Designs und Paletten im Stil Ihrer Organisation, benutzerdefinierte Layouts, Master-Bearbeitung und Kontrastwarnungen.',
  'product.slides.f2':
    '62 Office-Formen mit gelben Griffen, Formenzusammenführung und Freihandzeichnen, Verläufe, SmartArt, Diagramme, Verbinder und Formeln.',
  'product.slides.f3':
    'Visuelle Effekte für Formen, Bilder und Text: Außen- und Innenschatten, Leuchten, weiche Kanten, Spiegelung, Abschrägung, Texteffekte sowie Bildzuschnitt/-austausch und Farbkorrektur.',
  'product.slides.f4':
    '24-Stile-Tabellengalerie, benannte Abschnitte in der Folienleiste, Gliederungsansicht und Wiederverwendung von Folien aus anderen Präsentationen mit Abschnitten und Kommentaren.',
  'product.slides.f5':
    'Eingebettetes Video und Audio mit Zuschnitt in der App, mehrsprachige WebVTT-Untertitel und Sprachkommentar pro Folie.',
  'product.slides.f6':
    'Vollbild-Präsentation mit Referentenansicht, Timer-Pause, Laserpointer (L), Live-Stift und Radierer (D/E) sowie Folienraster (G).',
  'product.slides.f7':
    'Zielgruppenorientierte Präsentationen, Zeitproben, Animationen und Übergänge (Wischen, Verdecken, Aufdecken, Teilen, Rechteck) mit Dauer und Verzögerung.',
  'product.slides.f8':
    'Live über Sytue Cast präsentieren, Übertragung planen und aktuelle Folie synchronisieren.',
  'product.slides.f9':
    'Echtzeit-Zusammenarbeit mit Präsenz, folienverankerten Kommentaren, globalem Rückgängig/Wiederholen und Anrufen direkt aus der Präsentation.',
  'product.slides.f10':
    'Folien, Objekte oder den Folienmaster gegen Änderungen schützen, mit oder ohne Passwort.',
  'product.slides.f11':
    'Barrierefreiheitsprüfung samt Master, Suchen und Ersetzen in Sprechernotizen sowie Druck von Handouts oder Notizenseiten.',
  'product.slides.f12':
    'Export als ODP, PPTX und PDF; PowerPoint- und Impress-Dateien aus Drive öffnen.',
  'product.slides.f13': 'Automatisches Speichern mit vollständigem Versionsverlauf.',
  'product.pdf.f1':
    'Schneller Viewer mit Gliederung, Miniaturen, hervorgehobener Suche, Zurück zur Stelle, Weiterlesen, Dunkel- und Sepia-Papier, Auto-Scroll und Präsentationsmodus.',
  'product.pdf.f2':
    'Anmerkungen: markieren, unterstreichen, durchstreichen, Kommentarstränge, Freihandzeichnen, Formen, Pfeile, eigene Stempel sowie Linien-, Füll- und Deckkraft-Regler.',
  'product.pdf.f3':
    'Textfelder, Strecken- und Flächenmessung, Bereichsschnappschüsse und Bildextraktion.',
  'product.pdf.f4': 'Formulare: bestehende Felder ausfüllen oder eigene erstellen und bearbeiten.',
  'product.pdf.f5':
    'Digitale Signaturen: mit Systemzertifikat signieren (inklusive qualifizierter Siegel) und Signaturen intern oder extern anfordern.',
  'product.pdf.f6':
    'Signaturprüfungs-Panel mit optionaler OCSP/CRL-Widerrufsprüfung und Unterstützung der EU-Vertrauensliste.',
  'product.pdf.f7':
    'Endgültiges Schwärzen: Markiertes verschwindet aus der Datei selbst, nicht nur aus der Ansicht.',
  'product.pdf.f8':
    'Visueller Seitenorganisator: zusammenführen, aufteilen, extrahieren, löschen, neu ordnen, drehen, verschachteln, Doppelseiten trennen, Mehrseiten- und Broschürendruck.',
  'product.pdf.f9':
    'Visuelles Zuschneiden oder automatischer Weißrand-Beschnitt, Seitennummerierung (auch Bates), Kopf-/Fußzeilen, Wasserzeichen, Hintergründe und Metadaten.',
  'product.pdf.f10': 'Nebeneinander-Vergleich zweier PDFs und gezielter Druck ausgewählter Seiten.',
  'product.pdf.f11':
    'OCR-Textebene für durchsuchbare gescannte PDFs (wenn Sytue AI in Ihrer Organisation aktiviert ist).',
  'product.pdf.f12': 'Passwortgeschützte Dokumente und feingranulare Berechtigungen.',
  'product.pdf.f13': 'Vorlesen mit Sprachsteuerung und Rückgängig für letzte Änderungen.',
  'product.pdf.f14':
    'Volle On-Device-Unterstützung für PDFs im verschlüsselten Drive-Tresor: schützen, schwärzen, signieren, vergleichen und zertifizieren, ohne Ihr Gerät zu verlassen.',
  'product.calendar.f1':
    'Monats-, Wochen-, 2-bis-6-Tage-, Tages- und Terminansicht mit Terminpunkten im Mini-Kalender, „Heute“, 12/24-h-Format, Wochenbeginn und automatischer Aktualisierung.',
  'product.calendar.f2': 'Zweite Zeitzone direkt neben Ihrem Hauptzeitplan.',
  'product.calendar.f3':
    'Flexible Serien (täglich, wöchentlich, monatlich alle N oder nach Position); nur diesen Termin, diesen und folgende oder alle bearbeiten.',
  'product.calendar.f4':
    'Erinnerungen pro Termin mit Schlummerfunktion, direkter Schaltfläche „Meeting beitreten“ und nativen Systemhinweisen auch bei geschlossener App (auch für geteilte Kalender).',
  'product.calendar.f5':
    'Einladungen mit Antworten (Zusagen, Vielleicht, Absagen), mehrere Adressen mit Contacts-Autovervollständigung einfügen und abgelehnte Termine ausblenden.',
  'product.calendar.f6':
    '„Freien Termin finden“ unter den eingeladenen Personen, Frei/Gebucht-Status, Konfliktwarnungen und teilbare Verfügbarkeit.',
  'product.calendar.f7': 'Buchbare Räume und Ressourcen mit Live-Verfügbarkeit.',
  'product.calendar.f8':
    'Geteilte Kalender mit Rechten, Kalendergruppen, Standardkalender und mit Ihnen geteilte Kalender.',
  'product.calendar.f9':
    'Externe Kalender abonnieren (ICS), .ics-Dateien importieren, mehrere farbkodierte Kalender führen und einzelne Termine färben.',
  'product.calendar.f10':
    'Terminvorlagen, Schnellerstellung, Dauer-Vorgaben, anklickbare Links und Terminerstellung direkt aus Mail oder Notepads.',
  'product.calendar.f11':
    'Termine duplizieren oder in einen anderen Tag bzw. Kalender kopieren sowie als .ics oder in den Systemkalender exportieren.',
  'product.calendar.f12': 'Terminplan drucken oder als PDF speichern.',
  'product.calendar.f13':
    'Funktioniert mit jedem CalDAV-Client: Apple Kalender, Thunderbird und weiteren.',
  'product.calendar.f14':
    'Offline-Warteschlange und native Kalender-Widgets auf Desktop und Mobilgeräten.',
  'product.contacts.f1':
    'Adressbücher, einschließlich des gemeinsamen Verzeichnisses Ihrer Organisation und Gruppierung nach Organisation.',
  'product.contacts.f2':
    'Vollständige Karte: Telefonnummern, E-Mails, Adressen, Organisation, Geburtstag, Jahrestage, datierte Kurznotizen, Beziehungen und Foto.',
  'product.contacts.f3':
    'Übersicht letzter Interaktionen mit aktuellen E-Mails und Calendar-Terminen dieser Person sowie Personen aus derselben Organisation.',
  'product.contacts.f4':
    'Labels (direkt beim Verschlagworten erstellbar), Favoriten und zuletzt angesehene Kontakte.',
  'product.contacts.f5':
    'Duplikaterkennung und -zusammenführung ohne Datenverlust, Warnung bei bereits vorhandenem Kontakt und Filter für unvollständige Karten.',
  'product.contacts.f6':
    'Import und Export in vCard und CSV; duplizieren, Karte oder Link kopieren, per E-Mail teilen oder Einzelkontakt exportieren.',
  'product.contacts.f7':
    'Stapelaktionen: E-Mails kopieren, Nummern anzeigen oder Meeting für eine Auswahl planen sowie Papierkorb mit Wiederherstellung.',
  'product.contacts.f8':
    'Sofortsuche mit Operatoren, Sortierung nach Nachname und Autovervollständigung in Mail und Calendar.',
  'product.contacts.f9': 'Funktioniert mit jedem CardDAV-Client.',
  'product.contacts.f10':
    'Anstehende Geburtstage und Jahrestage aus Ihrem Adressbuch, mit Ein-Klick-Übernahme in Calendar.',
  'product.contacts.f11':
    'Meeting starten, SMS senden oder E-Mail-Adresse kopieren, ohne die Karte zu verlassen.',
  'product.contacts.f12': 'Anklickbare Beziehungen, die den verknüpften Kontakt direkt öffnen.',
  'product.contacts.f13':
    'Offline auf Desktop und Mobilgeräten verfügbar, mit optionaler Synchronisation zu Sytue.',
  'product.notes.f1':
    'Verschachtelte Notizbücher mit Symbol, Farbe, Favoriten und Archiv; vier Ansichten: freie Fläche, Spalten, Liste und Label-Board.',
  'product.notes.f2':
    'Tagebuch mit Tages-, Wochen- und Monatsansicht, „An diesem Tag“ aus Vorjahren, eingebetteter Calendar-Agenda und Schnellerfassungs-Syntax.',
  'product.notes.f3':
    'Einheitliche Aufgabenansicht über alle Notizbücher (offen, erledigt, abgebrochen, zurückstellen, Übertrag mit Unteraufgaben) und wiederkehrende Erinnerungen auch bei geschlossener App.',
  'product.notes.f4':
    'Block-Editor mit „/“- und „+“-Menüs: Infoboxen, klappbare Abschnitte, Status-Badges, Entscheidungen, Daten, Spalten, Code mit Syntaxhervorhebung, Bilder und Dateien.',
  'product.notes.f5':
    'Freihandzeichnen in jeder Notiz mit Apple Pencil, S Pen und anderen Eingabestiften (Druck, Radierer, Doppeltippen), sauber als PNG mit bearbeitbaren Strichen gespeichert.',
  'product.notes.f6':
    'Zwölf Notiztypen: Text, Aufgaben, Links, Farbe, Bild sowie Live-Verweise auf Drive, Docus, Calendar, Rooms und andere Notizen.',
  'product.notes.f7':
    'Wiki-Links mit „[[“, „@“-Erwähnungen, Backlinks, Inline-Markdown, Schnellrechnen mit „=“, Emoji-Auswahl („:“) und Anfasser zum Sortieren oder Umwandeln von Blöcken.',
  'product.notes.f8':
    'Sortierbare Tabellen mit Kopfzeilen, Summenzeile, verbundenen Zellen und CSV-Kopieren/Einfügen sowie Kontrollkästchen direkt ohne Öffnen des Editors.',
  'product.notes.f9':
    'Konzentriertes Schreiben: Lesebreite, Fokusmodus, Wortziel, Inhaltsverzeichnis, Lesezeit, Suchen und Ersetzen in Notiz oder Notizbuch sowie eigene Vorlagen.',
  'product.notes.f10':
    'Notiz-Werkzeuge: Notizen zusammenführen, nach Überschriften teilen, Kontrollkästchen in Aufgaben umwandeln, Versionen vergleichen, Notizen schützen und als Markdown kopieren.',
  'product.notes.f11':
    'Sichtbarkeit pro Notizbuch: privat, persönlich, Organisation oder öffentlicher Link.',
  'product.notes.f12':
    'Ende-zu-Ende-Verschlüsselung für sensible Notizbücher, nahtlos mit Sytue ID entsperrt, plus Inaktivitätssperre: Sytue kann sie nicht lesen.',
  'product.notes.f13':
    'Sie entscheiden, welche Notizbücher in die Suite-Suche gelangen — mit Filtern und letzten Suchen.',
  'product.notes.f14':
    'Ganzes Notizbuch oder einzelne Notiz nach HTML, PDF, Markdown und mehr exportieren; Backups importieren.',
  'product.notes.f15':
    'Notiz in einem Rooms-Kanal teilen, per Ablegen oder Einfügen neue Notizen erstellen und Notizbücher verschieben oder duplizieren.',
  'product.notes.f16':
    'Volle Offline-Warteschlange für neue Einträge und Lesen geöffneter Notizbücher.',
  'product.photos.tagline':
    'Ihre Fotos und ein kompletter nicht-destruktiver Bildeditor, ohne Europa zu verlassen.',
  'product.photos.standard':
    'Originale in Sytue Drive; einheitliche Bearbeitungs-Engine in Browser und nativen Apps',
  'product.photos.p1':
    'Zeitleiste nach Tag, Monat oder Jahr, Alben, direkter Vergleich und Ende-zu-Ende-verschlüsselte Galerie.',
  'product.photos.p2':
    'Nicht-destruktive Ebenen, Gruppen, Masken, Mischmodi, Ebeneneffekte, Anpassungen und Live-Filter.',
  'product.photos.p3':
    'Volle Retusche, Verflüssigen, Malen mit eigenen und ABR-Pinseln, Gitterverformung, 360°-Projektion und Vektorstift.',
  'product.photos.p4':
    'Jede Bearbeitung ist ein Rezept: das Original in Drive bleibt unberührt, mit verzweigtem Verlauf und Schnappschüssen.',
  'product.photos.f1':
    'Zeitleiste nach Tag, Monat oder Jahr mit Datumssprung, Blocksatz-Raster, Mehrfachauswahl, Erinnerungen, Duplikatsuche und Vergleich von 2 bis 10 Fotos.',
  'product.photos.f2':
    'Alben (erstellen, umbenennen, anheften, suchen, sortieren, Titelbild), Vollbild-Viewer mit Diashow, optionaler KI-Alternativtext und Alben-Vorschläge sowie Papierkorb mit Wiederherstellung.',
  'product.photos.f3':
    'Originale liegen in Ihrem Sytue Drive, EXIF-Daten werden lokal gelesen, Ende-zu-Ende-verschlüsselte Fotos und Alben funktionieren nahtlos und der Export erfolgt in voller Auflösung.',
  'product.photos.f4':
    'Nicht-destruktive Rezept-Engine, einmal in Go kompiliert, für identische Pixel in Browser, nativen Desktop-/Mobil-Apps und Server-Export in voller Auflösung.',
  'product.photos.f5':
    'Kompletter Ebenenstapel: verschachtelte Gruppen, Schnittmasken, Deckkraft, alle Mischmodi, Tonwert-Mischbereiche, Sperren, Verknüpfen, Farbmarker, Suche, Isolieren, Ebenenzustände und 10 Ebeneneffekte.',
  'product.photos.f6':
    'Ein weiteres Galeriefoto als Ebene mit eigener Bearbeitung platzieren: verschieben, skalieren, neigen, drehen, spiegeln, als Muster kacheln, als Füllung zuschneiden oder als Versetzungsmap nutzen.',
  'product.photos.f7':
    'Vollständige Auswahlen: Auswahlrahmen, Freihand-/Polygon-/Magnet-Lasso, Zauberstab, Auswahlpinsel, On-Device-Motiv- und Objektauswahl, nach Farbe, Helligkeit, Kanal oder Ebene, Verfeinerungspinsel, Speichern und Export.',
  'product.photos.f8':
    'Nicht-destruktive Masken: Pinsel, Mehrpunkt-Verläufe, Luminanz, Farbe, Kanal, Frequenzband, Ebenenform und zusammengesetzte Masken — verschieb-, dreh- und verfeinerbar.',
  'product.photos.f9':
    'Licht- und Farbanpassungen: Belichtung, Tonwertkorrektur, Gradationskurven, HSL pro Farbe, Umfärben, Kanalmixer, selektive Farbkorrektur, Verlaufsumsetzung, Teiltonung, Graupunkt, Objektivkorrektur, Normal-Map, Vorgaben und 3D-LUTs (.cube, .3dl, .csp, .look Import/Export).',
  'product.photos.f10':
    'Live-Filter: Gaußscher, Median-, bilateraler, Punkt- und Tiefenschärfe-Weichzeichner, Schärfen, Detail und Rauschen, Staub und Kratzer, spektrale Musterentfernung, Beleuchtung, Relief, Halbton, Verzerren, Voronoi, Versetzen und eigene Formeln.',
  'product.photos.f11':
    'Komplette Retusche: inhaltsbasiertes Füllen auf dem Gerät, Makelentfernung, Ausbessern, Klonen und Reparieren (mit Skalieren, Drehen, Spiegeln oder Quelle aus anderem Foto), Wischfinger, tonwertbezogenes Abwedeln/Nachbelichten, Rote Augen, Retusche-Ebenen und Frequenztrennung.',
  'product.photos.f12':
    'Gitter-Verflüssigen: Schieben, Aufblasen, Zusammenziehen, Strudel, Turbulenz, Klonen, Rekonstruieren und Einfrieren mit einstellbarer Stärke und Pinselprofil.',
  'product.photos.f13':
    'Malebenen mit 32 integrierten Pinseln, Pixelpinsel, Licht- oder Pigment-Mischpinsel, Farbersetzung, Fülleimer, Hintergrund- und Farbradierer, Protokollpinsel, Symmetrie, Stabilisator und Zweifarbigkeit.',
  'product.photos.f14':
    'Eigener Pinseleditor und Kategorien: Pinsel von Grund auf, aus Bild oder Auswahl erstellen, .abr-Pakete importieren/exportieren und mit Druck, Radierer und Doppeltippen auf Apple Pencil, S Pen und Eingabestiften zeichnen.',
  'product.photos.f15':
    'Bildgröße (7 Resampling-Verfahren inkl. Pixel-Art xBR und EPX, mit DPI) und Leinwandgröße; Zuschnitt auf Maß, Verhältnis, Auswahl oder außerhalb des Rahmens mit Hilfslinien, Beschnittenes anzeigen und Begradigen per Linie.',
  'product.photos.f16':
    'Nicht-destruktive Geometrie-Ebenen: Bézier-Gitterverformung, Ein- und Zwei-Ebenen-Perspektive, Ankerpunkte und Live-Projektion zum frontalen Bearbeiten schräger Flächen oder 360°-Fotos.',
  'product.photos.f17':
    '25 parametrische Vektorformen mit bearbeitbaren Maßen, Live-QR-Codes, Vollton- und Verlaufsfüllungen und -konturen, gestrichelten Linien, Endkappen, Pfeilspitzen, Druckprofilen und Textblöcken.',
  'product.photos.f18':
    'Zeichenstift und Bézier-Knotenbearbeitung (spitz, glatt, automatisch) sowie nicht-destruktive zusammengesetzte Formen und boolesche Operationen (hinzufügen, subtrahieren, schneiden, ausschließen, teilen, verschmelzen).',
  'product.photos.f19':
    'Lineale (mit realem Maßstab), Hilfslinien, Spalten, Ränder, Standard- und isometrische Raster, universelles Ausrichten, Strecken-/Winkel-/Flächenmessung, Zeigerinfo, Farbpunkte und Live-Scopes (Histogramm, Wellenform, Parade, Vektorskop, Spektraldichte).',
  'product.photos.f20':
    'Flüssiges Zoomen, Schwenken und Drehen mit Lupe, Navigator, gespeicherten Ansichten, Zweitansicht, Pixelraster und Vorher/Nachher-Vorhang sowie verzweigter Verlaufsbaum (optional mit dem Foto gespeichert) und Schnappschüsse.',
  'product.rooms.f1':
    'Öffentliche und private Kanäle in Kategorien, Direktnachrichten, Gruppen und organisationsübergreifende Gespräche über globalen @Benutzernamen.',
  'product.rooms.f2':
    'Ende-zu-Ende-verschlüsseltes Messaging auf den Geräten über Matrix, automatisch mit Sytue ID entsperrt, mit automatischer Schlüsselwiederherstellung und Offline-Lesen beim Wiederverbinden.',
  'product.rooms.f3':
    'Threads, Reaktionen, Zitate, Erwähnungen, angeheftete und gespeicherte Nachrichten, gespeicherte Antworten, Entwürfe, Erinnerungen, Mehrfachauswahl und Löschen rückgängig machen.',
  'product.rooms.f4':
    'Formatierung mit „Aa“-Leiste und Kürzeln: fett, kursiv, Code, Zitate, Listen, #Kanal-Links und URLs.',
  'product.rooms.f5':
    'Anhänge, Bilder mit Zoom-Viewer, GIFs und eigene Emojis; Dateien aus Drive teilen oder verschlüsselte Anhänge direkt in Drive speichern.',
  'product.rooms.f6':
    'Sprachnachrichten, geplanter Versand, Priorität, Lesebestätigung, „Gesehen von“ und klappbare lange Nachrichten.',
  'product.rooms.f7': 'Slash-Befehle und Karten: Umfragen und zuweisbare Aufgaben.',
  'product.rooms.f8':
    'Videoanrufe direkt im Kanal: Kamera, Bildschirm, Hand heben, Chat, Aufnahme, Push-to-Talk, Stummschaltungs-Warnung, Tastenkürzel und Anrufdauer.',
  'product.rooms.f9':
    'Geplante Meetings, Einladungslinks und externe Verbindungen (einschließlich Google-Meet-Links).',
  'product.rooms.f10': 'Bots, Webhooks und Integrationen mit anderen Werkzeugen.',
  'product.rooms.f11':
    'Personenkarten (Status, E-Mail, Ortszeit, Nachricht, Anruf), Präsenz, eigener Status, Benachrichtigungen pro Kanal, verborgene Vorschauen und Ton-Einstellungen je Gerät.',
  'product.rooms.f12':
    'Filter für ungelesene Kanäle, eigene Erwähnungen-Ansicht und Sprung zu jedem Datum.',
  'product.rooms.f13': 'Verlauf durchsuchen — auch aus der gesamten Suite heraus.',
  'product.rooms.f14':
    'Echtzeit über WebSocket mit schnellem Wiederverbinden ohne Nachrichtenverlust.',
  'product.rooms.f15':
    'Schneller Kanalwechsel mit Strg+G, alles als gelesen markieren und Tastenkürzel mit „?“.',
  'product.rooms.f16': 'Native Desktop- und Mobil-Apps mit Systembenachrichtigungen.',
  'product.cast.tagline':
    'Ihre Videos und Ihre Livestreams, auf Abruf und in Echtzeit, ohne Europa zu verlassen.',
  'product.cast.standard': 'HLS-Wiedergabe im Browser; RTMP-Eingang aus jeder Sendesoftware',
  'product.cast.p1': 'Videos hochladen, Transkodierstufen wählen und in 8 Formate umwandeln.',
  'product.cast.p2':
    'Live gehen aus Sendesoftware, Browser oder App — oder offline aufnehmen und zuschneiden.',
  'product.cast.p3':
    'Vier Sichtbarkeitsstufen: öffentlich, ungelistet, Organisation oder bestimmte Personen.',
  'product.cast.p4':
    'Kapitel, Untertitel, zeitgestempelte Notizen, Live-Chat und moderierte Kommentare.',
  'product.cast.f1':
    'Videos bis 8 GiB mit Warteschlange und Fortschritt hochladen, Transkodierstufen samt Speicherabschätzung wählen und das Original behalten.',
  'product.cast.f2':
    'Original herunterladen oder Videos in MP4, WebM, MOV, MKV, GIF, MP3, M4A oder Opus umwandeln.',
  'product.cast.f3':
    'Adaptive Wiedergabe mit gemerkter Qualität, Lautstärke und Geschwindigkeit (0,5× bis 2×), Bild-in-Bild, Kinomodus, Einschlaf-Timer und eigenen Untertiteln.',
  'product.cast.f4':
    'Kapitel auf der Zeitleiste, anklickbare Zeitstempel, Bild-für-Bild-Fortschaltung, Abschnittsschleife, Einzelbild speichern/kopieren und ab Zeitstempel teilen.',
  'product.cast.f5':
    'Livestreaming aus Sendesoftware über RTMP mit persönlichem Stream-Schlüssel, der jederzeit erneuert werden kann.',
  'product.cast.f6':
    'Aus Browser oder App mit Kamera-/Mikrofonwahl und Pegelanzeige live gehen — oder ohne Livestream aufnehmen und vor dem Veröffentlichen schneiden.',
  'product.cast.f7':
    'Bildschirmfreigabe in unterstützten Browsern, auf Desktop-Systemen und unter Android; Live-Aufnahmen werden automatisch zu Videos auf Abruf.',
  'product.cast.f8': 'Öffentliche Startseite und indexierbarer Kanal pro Organisation.',
  'product.cast.f9':
    'Ungelistete Links, Videos nur für die Organisation oder Zugriff für bestimmte Personen per @Benutzername.',
  'product.cast.f10':
    'Live-Chat und zeitgestempelte Kommentarstränge (durchsuch- und sortierbar), moderiert von der veröffentlichenden Person und der Organisationsadministration.',
  'product.cast.f11':
    'Persönliche Bibliothek: Weiterschauen, „Später ansehen“-Liste, private Notizen mit Zeitstempel, Kapiteleditor und Stapelverwaltung.',
  'product.cast.f12':
    'Anpassbarer einbettbarer Player und oEmbed für öffentliche und ungelistete Videos.',
  'product.cast.f13':
    'Speicherplatz zählt zum Kontingent von Sytue Drive; alles in der Europäischen Union.',
  'product.cast.f14':
    '„Zu Cast hochladen“ aus Sytue Drive: eine Kopie des Videos geht an Cast und die Datei bleibt in Drive.',
  'product.pages.tagline':
    'Die Website Ihres Unternehmens und sein Shop, gestaltet in einem visuellen Editor und veröffentlicht, ohne Europa zu verlassen.',
  'product.pages.standard':
    'Statisches, barrierefreies HTML und CSS ohne Cookies von Dritten; Export nach Astro',
  'product.pages.p1':
    'Ein visueller Editor mit Rahmen, die sich von selbst an Desktop, Tablet und Smartphone anpassen.',
  'product.pages.p2': 'Über 140 Branchenvorlagen mit echten Texten und gemeinfreien Fotos.',
  'product.pages.p3':
    'Ein Shop mit Katalog, Warenkorb und Zahlung auf das Konto Ihres Unternehmens.',
  'product.pages.p4':
    'Ihre eigene Domain mit automatischem Zertifikat oder eine Adresse unter sites.sytue.eu.',
  'product.pages.f1':
    'Visueller Editor mit Rahmen, automatischem Layout, wiederverwendbaren Komponenten und fertigen Abschnitten.',
  'product.pages.f2':
    'Drei Breakpoints (Desktop, Tablet und Smartphone), jeder mit eigenen Anpassungen.',
  'product.pages.f3': 'Besucheranalyse ohne Cookies, direkt im Dashboard der Website.',
  'product.pages.f4':
    'Mehrsprachige Websites mit Adressen pro Sprache, hreflang und Übersetzung mit Unterstützung von Sytue AI.',
  'product.pages.f5':
    'Bilder von Ihrem Rechner, aus Sytue Drive oder Sytue Photos, wobei beim Einfügen ein Alternativtext verlangt wird.',
  'product.pages.f6':
    'Shop mit Varianten, Lagerbestand, Umsatzsteuer je Produkt und Zahlung über Mollie, Adyen, Redsys oder Stripe.',
  'product.pages.f7':
    'Bestellungen mit einer von Sytue ERP ausgestellten vereinfachten Rechnung und Widerruf direkt auf der Website.',
  'product.pages.f8':
    'Formulare mit Einwilligung, ein Nachrichteneingang und Benachrichtigungen an die Personen Ihrer Organisation.',
  'product.pages.f9':
    'Benannte Versionen, eine Vorschau hinter einem geheimen Link und Rückkehr zu jeder früheren Veröffentlichung.',
  'product.pages.f10':
    'Code-Export nach Astro, React, Next.js und in native Apps sowie Katalogexport zu Shopify, WooCommerce und anderen Plattformen.',
  'product.pages.f11':
    'Live-Tabellen mit Lesezugriff direkt aus Sytue Dashboards über widerrufbare Verbindungstoken einbetten.',
  'product.bases.tagline':
    'Externe Daten, verknüpfte Tabellen und interaktive Berichte — mit Rechten und lückenlosem Änderungsprotokoll.',
  'product.bases.standard':
    'Offene SQL-, CSV- und JSON-Konnektoren; Schema und Beziehungen von der Datenbank selbst gesichert',
  'product.bases.p1':
    'Interaktive Berichte auf 16:9-Fläche: Diagramme, Karten, Tabellen, Matrizen, Datenschnitte und Kreuzfilter.',
  'product.bases.p2':
    'Tabellen aus PostgreSQL, MySQL, MariaDB, SQL Server oder REST-APIs speisen — manuell oder geplant aktualisiert.',
  'product.bases.p3':
    'Kunden, Bestellungen oder Bestände in verknüpften Tabellen mit berechneten Feldern, Ansichten, Formularen und Skripten.',
  'product.bases.p4':
    'Rollenbasierte Rechte, vollständiges Änderungsprotokoll und offener Export — Ihre Daten bleiben in der EU.',
  'product.bases.f1':
    'Tabellen mit typisierten Feldern (Text, Zahl, Datum, Kontrollkästchen, Einzel-/Mehrfachauswahl, Anhang, Bewertung) und berechneten Formelfeldern.',
  'product.bases.f2':
    'Beziehungen zwischen Tabellen: Verknüpfen Sie eine Bestellung mit ihrem Kunden, und die Datenbank verhindert, dass die Verknüpfung bricht.',
  'product.bases.f3':
    'Mehrseitige interaktive Berichte im 16:9-Drag-and-drop-Editor: Säulen-, Balken-, Linien-, Flächen-, Kreis-, Ring- und Punktdiagramme, KPI-Karten, Tabellen, Matrizen, Datenschnitte und Text.',
  'product.bases.f4':
    'Serverseitige Aggregationen über die gesamte Tabelle mit Kreuzfilterung: ein Klick auf Balken oder Segment filtert den gesamten Bericht.',
  'product.bases.f5':
    'Externe Datenquellen: schreibgeschützte Tabellen aus PostgreSQL, MySQL, MariaDB, SQL Server oder REST-APIs mit Vorschau sowie manuellem oder geplantem Aktualisieren.',
  'product.bases.f6':
    'Gespeicherte Ansichten als Raster, Board, Galerie und Diagramm, mit mehrspaltiger Sortierung, relativen Datumsfiltern, klappbaren Gruppen, Zeilenfarben und Spaltensummen.',
  'product.bases.f7':
    'Öffentliche Formulare mit Pflichtfeldern zum Erfassen von Datensätzen und isolierte Benutzerskripte zum Automatisieren von Abläufen.',
  'product.bases.f8':
    'Tastaturbedienbares bearbeitbares Raster mit Stapelaktionen über mehrere Zeilen, Kopieren/Füllen von Zellbereichen, Rückgängig/Wiederholen und Kommentaren mit Antworten pro Datensatz.',
  'product.bases.f9':
    'Schreibgeschützte Verbindungen mit widerrufbaren Token, um Tabellen und Ansichten direkt aus Sytue Calcus und Sytue Webs abzufragen.',
  'product.bases.f10':
    'Berechtigungen pro Datenbank und pro Tabelle: Eigentümer, Bearbeiter, Kommentator und Leser.',
  'product.bases.f11':
    'Datenbank-Vorlagen, Tabellenduplikation, CSV-Import oder -Anfügen mit Spaltenzuordnung sowie Export nach CSV oder JSON.',
  'product.bases.f12':
    'Änderungsprotokoll für jede Änderung: wer, welcher Datensatz und welches Feld, vorher und nachher.',
  'product.cloud.f12': 'Nutzung, Kosten und europäische Abrechnung in derselben Konsole.',
  'product.cloud.f11': 'Mitglieder, API-Token und exportierbares Audit.',
  'product.cloud.f10': 'Datenschutzfreundliche Web-Analyse, ohne Cookies.',
  'product.cloud.f9': 'Geplante Aufgaben und Projektvorlagen.',
  'product.cloud.f8': 'Terminal im Container; Dienst neu starten oder pausieren.',
  'product.cloud.f7': 'Live-Logs, Metriken und Überwachung mit Alarmen.',
  'product.cloud.f6': 'Umgebungsvariablen und Geheimnisse je Umgebung.',
  'product.cloud.f5': 'Eigene Domains mit automatischem TLS; Weiterleitungen und Header.',
  'product.cloud.f4': 'S3-Speicher und verwaltete Funktionen.',
  'product.cloud.f3': 'Postgres-Datenbanken mit automatischer REST-API und SQL-Editor.',
  'product.cloud.f2': 'Eine Vorschau pro PR und Rückkehr zu jedem Deployment mit einem Klick.',
  'product.cloud.f1':
    'Projekte aus Ihrem Repository (GitHub, GitLab oder eigenes Git) mit Deployment bei jedem Push.',
  'product.console.f1':
    'Ein Dashboard mit dem Zustand der Organisation und dem, was heute einen Blick verdient.',
  'product.console.f2':
    'Konten: anlegen, sperren, Passwort und MFA zurücksetzen, Sitzungen, Aliasse und Postfach.',
  'product.console.f3':
    'Statische und regelbasierte dynamische Gruppen; Rollen mit Berechtigungen.',
  'product.console.f4':
    'Privilegierter Zugriff (PIM): zeitlich begrenzte Aktivierung mit Genehmigung.',
  'product.console.f5':
    'SSO mit SAML- oder OIDC-Anbietern, mit Verbindungstest; SCIM-Provisionierung.',
  'product.console.f6': 'Regeln für bedingten Zugriff und Inventar vertrauenswürdiger Geräte.',
  'product.console.f7':
    'Integrationen: OIDC-Clients, SAML und Verbindungen zu Dritten; Produktersetzung.',
  'product.console.f8': 'Inhalte mitbringen: Migration von anderen Anbietern.',
  'product.console.f9':
    'Dokumenteneditor, Rooms-Kanäle, organisationsübergreifende Rooms-Regeln und Richtlinien für externe Signaturanfragen.',
  'product.console.f10':
    'Governance: Legal Holds, Vertraulichkeitslabels, DSGVO- und Betroffenenrechte-Nachweise, Inhaltsmoderation und Passwortrichtlinie.',
  'product.console.f11':
    'Modulbezogene Zugriffsverwaltung für Sytue ERP in Ihrer gesamten Organisation.',
  'product.console.f12':
    'Audit-Protokoll mit CSV-Export und Weiterleitung an Ihr SIEM; Dienstprotokolle.',
  'product.console.f13':
    'Eigene Domain und Marke: Organisationslogo, Akzentfarbe und E-Mail-Domain.',
  'product.console.f14':
    'Prüfung effektiver Zugriffsrechte, Offboarding-Abläufe und Stapelwerkzeuge für Konten.',
  'product.id.f1':
    'Single Sign-on (OpenID Connect und OAuth 2.0 mit PKCE) für die Suite und Ihre Anwendungen.',
  'product.id.f2':
    'Die Anmeldung entsperrt den Post-Quanten-Tresor in Drive, Mail, Photos, Notepads und Rooms — Ihr Schlüssel verlässt Ihr Gerät nie im Klartext.',
  'product.id.f3': 'Passkeys (WebAuthn) und TOTP-MFA mit Wiederherstellungscodes.',
  'product.id.f4':
    'Anmeldung per E-Mail, globalem @Benutzernamen oder verifizierter Handynummer sowie Wechsel der persönlichen Adresse bei reserviertem Alias für die alte.',
  'product.id.f5': 'App-Passwörter für IMAP und Clients ohne OIDC-Unterstützung.',
  'product.id.f6': 'Sitzungen und Geräte: einzelne oder alle übrigen widerrufen.',
  'product.id.f7': 'SAML-Föderation mit Ihrem IdP und Sytue als SAML-IdP für andere Anwendungen.',
  'product.id.f8': 'SCIM-Bereitstellung aus Ihrem Verzeichnis.',
  'product.id.f9': 'Einladungen, E-Mail- und SMS-Bestätigung sowie Passwortwiederherstellung.',
  'product.id.f10': 'Profil für iPhone und Mac (.mobileconfig) mit einem Tippen.',
  'product.id.f11': 'Passwortrichtlinien und Zugriffsregeln Ihrer Organisation.',
  'product.id.f12':
    'Self-Service-DSGVO-Datenexport, Kontolöschung mit 30-Tage-Widerrufsfrist, dynamische Client-Registrierung (DCR) und Standard-Discovery.',
  'product.erp.f1':
    'Vierundzwanzig Module und sechsunddreißig Modelle in einem Dienst und einer Datenbank.',
  'product.erp.f2':
    'Der Modellkatalog ist Datum: Jedes Modul deklariert seine Felder, Zustände und Listenspalten.',
  'product.erp.f3':
    'Ein neues Modul ist eine JSON-Datei – kein DDL, keine Migration, keine Tabellensperre.',
  'product.erp.f4':
    'Eine einzige API für alle sechsunddreißig Modelle und eine Oberfläche mit gespeicherten Ansichten, Kanban-Boards, Kalenderansicht und eigenen Spalten.',
  'product.erp.f5':
    'Doppelte Buchführung mit Beträgen in ganzen Cent; keine einzige Gleitkommazahl.',
  'product.erp.f6': 'Den Ausgleich prüft die Datenbank beim Commit, nicht der Anwendungscode.',
  'product.erp.f7':
    'Abgeschlossene Buchungen sind unveränderlich: sie lassen sich weder bearbeiten noch löschen oder um Zeilen ergänzen, inklusive Periodenabschluss.',
  'product.erp.f8':
    'Ein Beleg, eine Buchung: ein Wiederholversuch oder zwei Tabs können Erlöse nicht verdoppeln.',
  'product.erp.f9':
    'Spanische und europäische Rechnungsstellung: manipulationssichere VERI*FACTU-Verkettung, Facturae- und UBL-E-Rechnungen, Gutschriften, PDF-Erzeugung und E-Mail-Versand.',
  'product.erp.f10':
    'Forderungen, Verbindlichkeiten und Berichte: Fälligkeitsstruktur, Stapel-Zahlungserinnerungen, Liquiditätsvorschau, Norma-43-Bankimport, Hauptbuch, Summen- und Saldenliste, GuV und Bilanz.',
  'product.erp.f11':
    'Integrierte Kasse (POS): Katalog, Warenkorb, Barcode-Scanner, Bar- und Kartenzahlung, geparkte Verkäufe und Kassenabschluss mit Zählung.',
  'product.erp.f12':
    'Modul- und aktionsbezogene Rechte, Genehmigungsabläufe, externe Konnektoren (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards und optionales Sytue AI mit Bestätigung.',
  'product.erp.f13':
    'Gemeinsame Bezeichnungen werden in allen 26 Sprachen ausgeliefert, und ein unübersetztes Feld verhindert den Start des Dienstes.',
  'product.erp.f14':
    'Indexgestützte Listen: die erste Seite aus zwanzigtausend Zeilen wird in unter einer Millisekunde ausgeliefert.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Downloads — Sytue One für Desktop und Mobil',
  'meta.downloads.description':
    'Native Sytue-One-Apps für macOS, Windows, Linux, iOS und Android. Die ganze Suite auf Ihrem Gerät, mit den Integrationen des jeweiligen Systems.',
  'downloads.overline': 'Apps',
  'downloads.h1': 'Sytue One auf Ihrem Gerät',
  'downloads.intro':
    'Echte Desktop- und Mobilanwendungen: sie werden installiert, laufen zu 100 % offline ohne Konto (Verbindung zu Sytue ist optional, mit geführtem Upload lokaler Daten), benachrichtigen über Ihr Betriebssystem und öffnen Dateien direkt von Ihrem Gerät.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'Native Anwendungen, die direkt auf Ihrer Grafikkarte rendern — kein eingebetteter Browser, schneller Start, signierte automatische Updates, interaktive System-Widgets und volle Offline-Nutzung.',
  'downloads.apps.title': 'Nur was Sie brauchen',
  'downloads.apps.body':
    'Sytue One bringt den ganzen Arbeitstag mit. Wer nur den Speicher will, installiert Sytue Drive einzeln.',
  'downloads.includes': 'Enthält:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Native iOS- und Android-Apps mit Offline-Modus, interaktiven Startbildschirm-Widgets, Systembenachrichtigungen, Unterstützung für Apple Pencil und S Pen sowie adaptiven Layouts für Tablets und Foldables.',
  'downloads.selfhost.title': 'Läuft Ihre Organisation auf einer eigenen Domain?',
  'downloads.selfhost.body':
    'Die nativen Anwendungen verbinden sich mit sytue.eu. Betreibt Ihre Organisation eine eigene Installation, melden Sie sich im Browser auf deren Domain an: Die Suite funktioniert im Web genauso.',
  'downloads.yourSystem': 'Ihr System',
  'downloads.signInToGet': 'Zum Herunterladen anmelden',
  'downloads.direct': '{format} herunterladen',
  'downloads.checksums': 'SHA-256-Prüfsummen überprüfen',
  'downloads.store': 'Ansehen · {format}',
  'downloads.soon': 'Demnächst · {format}',
  'downloads.browser.text':
    'Lieber im Browser? Die ganze Suite funktioniert im Web genauso, ganz ohne Installation:',
  'downloads.browser.link': 'Sytue One öffnen',
  'platform.macos.req': 'macOS 11 oder neuer · Apple Silicon und Intel',
  'platform.windows.req': 'Windows 10 oder neuer · 64 Bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 Bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 Bit',
  'platform.ios.req': 'iOS 14 oder neuer',
  'platform.android.req': 'Android 6.0 oder neuer',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Jede App der Suite ist ein eigener Dienst, gebaut auf offenen, veröffentlichten Protokollen.',
  'footer.products': 'Produkte',
  'footer.resources': 'Ressourcen',
  'footer.legal': 'Rechtliches',
  'footer.suite': 'Die Suite',
  'footer.downloads': 'Apps herunterladen',
  'footer.sales': 'Mit dem Vertrieb sprechen',
  'footer.privacy': 'Datenschutz & DSGVO',
  'footer.accessibility': 'Barrierefreiheit',
  'footer.openSource': 'Open Source',
  'footer.legalNotice': 'Impressum',
  'footer.terms': 'Nutzungsbedingungen',
  'footer.copyright':
    '© {year} Sytue · Daten in der EU gehostet (Scaleway fr-par / nl-ams · On-Premise Madrid).',
  'footer.privacyNotice':
    'Wir verkaufen Ihre Daten nicht und geben sie nicht an Dritte weiter. Wir nutzen sie weder für Profilbildung noch für Werbung, noch um unsere Dienste oder die anderer zu trainieren oder zu verbessern. Sie sind bei der Übertragung und im Ruhezustand verschlüsselt und verlassen unsere europäische Infrastruktur nur, soweit es für die Abrechnung unbedingt nötig ist, um Sie bei geschlossener App zu benachrichtigen (der Push-Dienst sieht nur Ihr Gerät und die Uhrzeit, nie den Inhalt), und in den Integrationen, die Sie aktivieren – dort bittet Sie der Drittanbieter um Zustimmung zu den verwendeten Daten.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Seite nicht gefunden — Sytue One',
  'notFound.overline': 'Fehler 404',
  'notFound.title': 'Diese Seite haben wir nicht gefunden',
  'notFound.body':
    'Vielleicht hat sich der Link geändert. Zurück zur Startseite oder die Suite erkunden.',
  'notFound.home': 'Zur Startseite',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Impressum — Sytue One',
  'meta.legal.description':
    'Angaben zum Betreiber von www.sytue.eu und des Dienstes Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Impressum',
  'aviso.intro':
    'Gemäß Artikel 10 des spanischen Gesetzes 34/2002 vom 11. Juli über Dienste der Informationsgesellschaft und den elektronischen Geschäftsverkehr (LSSI) sind dies die Angaben zum Betreiber dieser Website und des Dienstes Sytue One.',
  'aviso.review.body':
    'Die Registerangaben in diesem Impressum sind im Handelsregister geprüft. Der übrige Text befindet sich in rechtlicher Prüfung; seine Formulierung kann sich ändern, ohne dass sich das Beschriebene ändert.',
  'aviso.owner.title': 'Betreiber',
  'aviso.owner.name': 'Firma',
  'aviso.owner.form': 'Rechtsform',
  'aviso.owner.formValue':
    'Spanische Einpersonen-Gesellschaft mit beschränkter Haftung (sociedad limitada unipersonal)',
  'aviso.owner.nif': 'Steuernummer (NIF)',
  'aviso.owner.address': 'Sitz',
  'aviso.owner.registry': 'Registereintrag',
  'aviso.owner.registryValue':
    'Handelsregister Madrid (Registro Mercantil de Madrid), Abschnitt 8, Blatt M-887153, Eintragung 1',
  'aviso.owner.email': 'E-Mail',
  'aviso.owner.web': 'Website',
  'aviso.scope.title': 'Gegenstand',
  'aviso.scope.body':
    'Diese Website informiert über die Suite Sytue One und gibt Zugang zu ihren Anwendungen. Die Nutzung des Dienstes richtet sich nach den Nutzungsbedingungen, die Verarbeitung personenbezogener Daten nach der Datenschutzerklärung; beide sind in der Fußzeile jeder Seite verlinkt.',
  'aviso.ip.title': 'Geistiges und gewerbliches Eigentum',
  'aviso.ip.body':
    'Die Inhalte dieser Website (Texte, Gestaltung, Code sowie die Marken und Logos Sytue und Sytue One) gehören Sytue Projects, S.L. oder werden unter Lizenz genutzt. Produktnamen Dritter, die als Kompatibilitätshinweis erscheinen, sind Marken ihrer Inhaber.',
  'aviso.liability.title': 'Haftung',
  'aviso.liability.body':
    'Sytue Projects, S.L. bemüht sich, diese Website verfügbar und aktuell zu halten, ohne Unterbrechungs- oder Fehlerfreiheit zu garantieren. Für Inhalte verlinkter Websites Dritter wird keine Verantwortung übernommen.',
  'aviso.law.title': 'Anwendbares Recht',
  'aviso.law.body':
    'Für dieses Impressum gilt spanisches Recht. Verbraucherinnen und Verbraucher behalten die Rechte und den Gerichtsstand, die ihnen das Recht ihres Wohnsitzlandes in der Europäischen Union einräumt.',
  'aviso.updated': 'Zuletzt aktualisiert: September 2026.',
  'meta.accessibility.title': 'Erklärung zur Barrierefreiheit — Sytue One',
  'meta.accessibility.description':
    'Wie barrierefrei die Suite Sytue One und diese Website sind, was wir messen, was noch fehlt und wie Sie es uns melden.',
  'a11y.title': 'Erklärung zur Barrierefreiheit',
  'a11y.intro':
    'Sytue möchte, dass jede Person Sytue One und diese Website nutzen kann, mit welcher Hilfstechnik auch immer. Diese Erklärung gilt für www.sytue.eu und die Webanwendungen der Suite.',
  'a11y.standard.title': 'Maßstab',
  'a11y.standard.body':
    'Wir gestalten und bauen nach WCAG 2.1 Stufe AA, der Stufe, auf die die europäische Norm EN 301 549 und der European Accessibility Act (Richtlinie (EU) 2019/882) verweisen.',
  'a11y.status.title': 'Stand der Konformität',
  'a11y.status.body':
    'Teilweise konform: Der größte Teil der Suite erfüllt die Norm, die unten genannten Teile noch nicht vollständig. Ein unabhängiges Audit haben wir noch nicht beauftragt.',
  'a11y.measures.title': 'Was wir dafür tun',
  'a11y.measures.design':
    'Ein Designsystem für die ganze Suite: Textfarben mit geprüftem Kontrast, ein sichtbarer Fokusring an jedem Bedienelement und Tastaturbedienung von Menüs, Dialogen und Listen.',
  'a11y.measures.ci':
    'Automatisierte Barrierefreiheitsprüfungen (Lighthouse) in der Integrationskette bei jeder Änderung der öffentlichen Website.',
  'a11y.measures.system':
    'Die Oberfläche folgt Ihren Systemeinstellungen: dunkles oder helles Thema, reduzierte Bewegung und Textgröße, ohne feste Pixelgrößen in Formularfeldern.',
  'a11y.measures.text':
    'Jedes Bild, Symbol und jeder leere Zustand hat eine Textalternative, und jede Seite deklariert ihre Sprache, damit Screenreader sie richtig aussprechen.',
  'a11y.limits.title': 'Bekannte Einschränkungen',
  'a11y.limits.body':
    'Das Tabellenraster, die Folienfläche und das Kommentieren von PDFs sind komplexe Editoren, an denen noch gearbeitet wird, damit sie vollständig mit Tastatur und Screenreader bedienbar sind. Von Personen hochgeladene Dokumente und Dateien werden unverändert angezeigt und von uns nicht nachgebessert.',
  'a11y.feedback.title': 'Sagen Sie uns, was nicht funktioniert',
  'a11y.feedback.body':
    'Wenn Ihnen etwas in der Suite oder auf dieser Website schwer- oder unmöglich zu nutzen ist, schreiben Sie uns: Wir prüfen es und antworten Ihnen.',
  'a11y.enforcement.title': 'Wenn Sie nicht zufrieden sind',
  'a11y.enforcement.body':
    'Wenn Sie eine Barriere gemeldet haben und mit unserer Antwort nicht zufrieden sind, können Sie sich nach dem European Accessibility Act an die für Barrierefreiheit zuständige Stelle Ihres Landes wenden.',
  'a11y.updated':
    'Diese Erklärung wurde im September 2026 verfasst und wird überprüft, wenn sich die Suite wesentlich ändert.',
  'meta.openSource.title': 'Open Source — Sytue One',
  'meta.openSource.description':
    'Sytue baut fast alles von Grund auf neu, erfindet aber nicht neu, was bereits gut funktioniert. Die Open-Source-Projekte, auf die sich die Suite stützt.',
  'oss.title': 'Open Source',
  'oss.intro':
    'Sytue baut fast alles von Grund auf neu: die E-Mail, die Editoren, den Kalender. Aber es erfindet nicht neu, was bereits gut funktioniert. Das sind die Open-Source-Projekte, auf die sich einige Teile der Suite stützen.',
  'oss.livekit.body': 'Echtzeit-Audio und -Video der Anrufe in Sytue Rooms laufen über LiveKit.',
  'oss.postgres.body':
    'Jeder Dienst der Suite speichert seine Daten in PostgreSQL, eine Datenbank pro Organisation.',
  'meta.privacy.title': 'Datenschutz & DSGVO — Sytue One',
  'meta.privacy.description':
    'Wie Sytue One personenbezogene Daten verarbeitet: Verantwortlicher, Daten, Rechtsgrundlagen, Speicherdauer, Auftragsverarbeiter, Sicherheit, internationale Übermittlungen und Ihre Rechte nach der DSGVO.',
  'legal.overline': 'Rechtliches',
  'legal.updated': 'Zuletzt aktualisiert: Juli 2026.',
  'legal.review.title': 'In rechtlicher Prüfung.',
  'privacy.title': 'Datenschutz & DSGVO',
  'privacy.review.body':
    'Diese Erklärung beschreibt genau, wie wir Daten heute verarbeiten. Die konkreten Speicherfristen werden mit der endgültigen, von unserem Rechtsteam geprüften Fassung ergänzt.',
  'privacy.controller.title': 'Verantwortlicher',
  'privacy.controller.body':
    'Sytue Projects, S.L. (spanische Steuernummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; eingetragen im Handelsregister Madrid, Abschnitt 8, Blatt M-887153) ist als Anbieterin der Suite Sytue One die Verantwortliche für die Verarbeitung der Daten der Konten und Organisationen des Dienstes. Kontakt in Datenschutzfragen:',
  'privacy.data.title': 'Welche Daten wir verarbeiten',
  'privacy.data.account.label': 'Kontodaten:',
  'privacy.data.account.body':
    'Name, E-Mail-Adresse und Organisation, verwaltet mit Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Inhalte Ihrer Organisation:',
  'privacy.data.content.body':
    'E-Mails, Dateien, Dokumente, Kalender und Nachrichten, die Ihre Organisation in der Suite hostet. Diese Inhalte gehören Ihrer Organisation.',
  'privacy.data.technical.label': 'Technische Betriebsdaten:',
  'privacy.data.technical.body':
    'Zugriffsprotokolle und Verbindungsdaten, die für Sicherheit, Missbrauchsprävention und den Betrieb des Dienstes erforderlich sind.',
  'privacy.data.note':
    'Wir verkaufen keine Daten und nutzen sie nicht für Werbung. Die von Sytue verwaltete Infrastruktur und Speicherung befinden sich in der Europäischen Union (Scaleway, Regionen fr-par und nl-ams sowie eine On-Premise-Zone in Madrid), mit Verschlüsselung bei der Übertragung (TLS 1.3) und im Ruhezustand. Verbindungen zu externen Diensten senden die von Ihnen freigegebenen Daten an deren Anbieter, gemäß dessen Standort und Bedingungen.',
  'privacy.basis.title': 'Rechtsgrundlage',
  'privacy.basis.body':
    'Die Verarbeitungen stützen sich auf die Rechtsgrundlagen des Artikels 6 DSGVO: die Erfüllung des Dienstvertrags mit Ihrer Organisation, das berechtigte Interesse an Sicherheit und Missbrauchsprävention, die Erfüllung rechtlicher Verpflichtungen und — soweit ausdrücklich eingeholt — Ihre Einwilligung. Die Aufschlüsselung je Rechtsgrundlage und je Verarbeitung wird Teil der endgültigen Fassung.',
  'privacy.retention.title': 'Speicherdauer',
  'privacy.retention.body':
    'Wir speichern Kontodaten und Inhalte, solange Ihre Organisation den Dienst aktiv hält. Wird ein Konto oder eine Organisation gekündigt, werden die Daten innerhalb einer angemessenen Frist gelöscht oder anonymisiert — mit Ausnahme dessen, was wir aufgrund gesetzlicher Pflichten aufbewahren müssen (etwa zur Rechnungsstellung). Technische Betriebsprotokolle werden regelmäßig bereinigt. Die konkreten Fristen je Kategorie enthält die endgültige Fassung. Meldungen zu Inhalten werden aufbewahrt, solange sie offen sind, und zwölf Monate nach ihrer Erledigung gelöscht.',
  'privacy.processors.title': 'Auftragsverarbeiter und Unterauftragsverarbeiter',
  'privacy.processors.body':
    'Unser Infrastrukturanbieter ist Scaleway (Regionen fr-par und nl-ams), der als Auftragsverarbeiter handelt und ausschließlich in der Europäischen Union tätig ist; zusätzlich betreiben wir eine On-Premise-Zone in Madrid (Spanien) in eigenen Räumen. Für die Abrechnung der Abonnements nutzen wir Mollie B.V. (Niederlande), die ausschließlich die für die Zahlung erforderlichen Daten verarbeitet. Für die SMS mit dem Code, der bei der Kontoerstellung die Handynummer bestätigt, nutzen wir Sweego (Mindbaz SAS, Frankreich), das ausschließlich diese Nummer und den Code erhält. Wir setzen keine Unterauftragsverarbeiter außerhalb des EWR ein. Die Liste der Auftragsverarbeiter wird veröffentlicht und aktuell gehalten, mit vorheriger Information über jede Aufnahme.',
  'privacy.security.title': 'Sicherheit',
  'privacy.security.body':
    'Wir setzen technische und organisatorische Maßnahmen nach der DSGVO um: Verschlüsselung bei der Übertragung (TLS 1.3) und im Ruhezustand, Trennung zwischen Organisationen (mandantenfähig mit Sicherheit auf Zeilenebene), starke Authentifizierung (MFA/WebAuthn), Zugriffsprotokollierung und das Prinzip der geringsten Rechte. Kein System ist unfehlbar: Sollte eine Verletzung Sie betreffen, informieren wir Sie innerhalb der von der Verordnung vorgesehenen Fristen.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Wir verwenden ausschließlich technisch notwendige Cookies für Single Sign-on und Sitzungssicherheit. Wir setzen keine Werbe- oder Tracking-Cookies Dritter ein — deshalb gibt es bei uns auch kein Einwilligungsbanner für Tracking.',
  'privacy.transfers.title': 'Internationale Übermittlungen',
  'privacy.transfers.body':
    'Die von Sytue verwaltete Verarbeitung und das Hosting finden in Regionen der Europäischen Union statt. Vom Nutzer aktivierte externe Verbindungen senden freigegebene Daten an deren Anbieter; ihr Standort hängt vom Anbieter und seiner Konfiguration ab. Benachrichtigungen bei geschlossener App oder geschlossenem Browser können ebenfalls externe Dienste nutzen. Der Push-Dienst Ihres Geräts (Google, Mozilla oder Apple, je nach Browser oder Telefon) sieht eine anonyme Kennung des Geräts und den Zeitpunkt jeder Benachrichtigung – nie den Inhalt, der Ende-zu-Ende verschlüsselt übertragen wird und unter iOS ganz leer bleibt. Sie können Benachrichtigungen abschalten, dann verlässt auch das nichts mehr.',
  'privacy.rights.title': 'Ihre Rechte',
  'privacy.rights.body1':
    'Die DSGVO gibt Ihnen das Recht auf Auskunft, Berichtigung, Löschung, Widerspruch, Einschränkung der Verarbeitung und Datenübertragbarkeit. Sie können diese Rechte ausüben, indem Sie schreiben an',
  'privacy.rights.body2':
    '; wir antworten innerhalb der von der Verordnung vorgesehenen Fristen. Sie haben zudem das Recht auf Beschwerde bei',
  'privacy.rights.authority': 'Ihrer Aufsichtsbehörde',
  'privacy.dpo.title': 'Datenschutzbeauftragter',
  'privacy.dpo.body':
    'Für Fragen zum Datenschutz oder für den Kontakt zu unserem Datenschutzbeauftragten:',
  'privacy.minors.title': 'Minderjährige',
  'privacy.minors.body':
    'Sytue One ist ein Dienst für Organisationen und die Menschen, die dort arbeiten; er richtet sich nicht an Minderjährige, und wir erheben wissentlich keine Daten von Minderjährigen.',
  'privacy.changes.title': 'Änderungen dieser Erklärung',
  'privacy.changes.body':
    'Wenn wir diese Erklärung aktualisieren, ändern wir das Datum der „letzten Aktualisierung“ und informieren Sie bei wesentlichen Änderungen über die Kanäle des Dienstes, bevor sie wirksam werden.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Nutzungsbedingungen — Sytue One',
  'meta.terms.description':
    'Nutzungsbedingungen von Sytue One: Anbieter, Gegenstand, Konten und Organisationen, zulässige Nutzung, Verfügbarkeit, Ihre Daten, geistiges Eigentum und anwendbares Recht.',
  'terms.title': 'Nutzungsbedingungen',
  'terms.review.body':
    'Diese Bedingungen beschreiben den Dienst und seine Nutzung genau so, wie sie heute funktionieren. Die konkreten Vertragsklauseln (Service-Level, Haftung und Gerichtsstand) werden mit der endgültigen, von unserem Rechtsteam geprüften Fassung ergänzt.',
  'terms.provider.title': 'Wer den Dienst anbietet',
  'terms.provider.body':
    'Sytue One wird von Sytue Projects, S.L. (spanische Steuernummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; eingetragen im Handelsregister Madrid, Abschnitt 8, Blatt M-887153) aus einer Infrastruktur erbracht, die sich ausschließlich in der Europäischen Union befindet (Scaleway, Regionen fr-par und nl-ams, sowie eine On-Premise-Zone in Madrid), und unterliegt dem Recht der EU.',
  'terms.scope.title': 'Gegenstand des Dienstes',
  'terms.scope.body':
    'Sytue One ist eine Produktivitäts-Suite für Organisationen: Identität (Sytue ID), E-Mail, Dateien, Dokumente, Kalender, Kontakte und Messaging mit Videoanrufen. Der Dienst wird je Organisation abgeschlossen.',
  'terms.accounts.title': 'Konten und Organisationen',
  'terms.accounts.body':
    'Jede Organisation verwaltet ihre Konten, Gruppen und Berechtigungen über Sytue ID (SSO + MFA). Die Administration der Organisation ist für Anlage und Löschung von Konten sowie für die Nutzung des Dienstes über diese Konten verantwortlich.',
  'terms.use.title': 'Zulässige Nutzung',
  'terms.use.body':
    'Sie verpflichten sich, den Dienst rechtskonform zu nutzen und ihn nicht für rechtswidrige Aktivitäten, Spam-Versand, die Verbreitung von Schadsoftware, die Verletzung von Rechten Dritter oder eine Nutzung einzusetzen, die Sicherheit oder Verfügbarkeit des Dienstes für andere Organisationen beeinträchtigt.',
  'terms.availability.title': 'Verfügbarkeit und Support',
  'terms.availability.body1':
    'Wir arbeiten an einer hohen Verfügbarkeit und führen Wartung und Verbesserungen fortlaufend durch. Konkrete Service-Level-Zusagen (SLA) werden, soweit sie für Ihren Tarif gelten, im Servicevertrag festgelegt. Der Support erfolgt über',
  'terms.data.title': 'Ihre Daten',
  'terms.data.body1':
    'Die Inhalte, die Ihre Organisation in der Suite hostet, gehören Ihrer Organisation. Sie beruhen auf offenen Standards (OIDC, JMAP, CalDAV, CardDAV, WebDAV), sodass Ihre Daten stets portabel bleiben und Sie sie mitnehmen können. Die Verarbeitung personenbezogener Daten ist beschrieben auf der Seite',
  'terms.ip.title': 'Geistiges Eigentum',
  'terms.ip.body':
    'Die Software von Sytue One ist eine Eigenentwicklung von Sytue und durch die entsprechenden Schutzrechte geschützt. Sie behalten die Rechte an den Inhalten, die Ihre Organisation in der Suite hostet; wir verarbeiten sie ausschließlich zur Erbringung des Dienstes.',
  'terms.liability.title': 'Haftung',
  'terms.liability.body':
    'Wir setzen alles daran, einen zuverlässigen und sicheren Dienst zu bieten. Die geltenden Gewährleistungen und Haftungsbeschränkungen werden im Servicevertrag festgelegt; nichts in diesen Bedingungen schließt eine Haftung aus, die nach dem Gesetz nicht ausgeschlossen werden darf.',
  'terms.contact.title': 'Vertragsabschluss und Kontakt',
  'terms.contact.body1':
    'Für Vertragsbedingungen, Preise je Organisation oder jede Frage zum Dienst schreiben Sie uns an',
  'terms.changes.title': 'Änderungen',
  'terms.changes.body':
    'Wir können diese Bedingungen anpassen, um Änderungen am Dienst oder an der Rechtslage abzubilden. Bei wesentlichen Änderungen informieren wir Sie über die Kanäle des Dienstes, bevor sie wirksam werden, und aktualisieren das Datum der „letzten Aktualisierung“.',
  'terms.law.title': 'Anwendbares Recht',
  'terms.law.body':
    'Der Dienst unterliegt dem Recht der Europäischen Union und den Vorschriften des Sitzlandes des Anbieters. Der konkrete Gerichtsstand für Streitigkeiten wird in der endgültigen Fassung festgelegt. Unabhängig davon behalten Sie Ihr Recht, sich bei Ihrer Datenschutzaufsichtsbehörde zu beschweren.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: die souveräne europäische Produktivitäts-Suite. Identität, E-Mail, Dateien, Dokumente, Kalender, Chat, Videoanrufe und eine PaaS — zu 100 % in der EU.',
  'seo.org.slogan': 'Ihre Produktivität, souverän und europäisch.',
  'seo.website.alternateName': 'Sytue One — Europäisches Office',
  'seo.office.appName': 'Sytue One — Europäisches Office',
  'seo.software.description':
    'Souveräne europäische Produktivitäts-Suite: E-Mail (JMAP), Dateien (WebDAV), kollaborative Dokumente, Kalender (CalDAV), Kontakte (CardDAV), Chat, Videoanrufe und PaaS. SSO mit Sytue ID.',
  'seo.software.keywords':
    'europäisches Office, europäische Office-Suite, souveräne Bürosoftware, Textverarbeitung, Tabellenkalkulation, Präsentationen, PDF-Editor, DSGVO, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Single Sign-on (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-Mail, Dateien, Dokumente, Kalender, Kontakte, Chat und Videoanrufe',
  'seo.software.f3': 'Plattform für Deployments und verwaltete Daten',
  'seo.software.f4': 'Daten zu 100 % in der EU (Scaleway)',
  'seo.offer.description': 'Kostenlos testen, ohne Kreditkarte.',
  'seo.downloads.description':
    'Native Apps der Suite Sytue One für Desktop (macOS, Windows, Linux) und Mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Kostenlos',
  'home.pricing.personal.freeStorage': '5 GB, für eine Person',
  'home.pricing.personal.freeBody':
    'E-Mail, Dateien, Fotos, Dokumente, Kalender, Kontakte, Notizen und Räume. Ohne Karte und ohne Zeitlimit.',
  'home.pricing.personal.note':
    'Ihre Organisation ist Ihre E-Mail: keine Organisationsverwaltung, kein ERP und kein Dashboards, aber alles andere, auch Sytue Admin für Ihre Integrationen und Migrationen.',
  'home.pricing.personal.cta': 'Kostenloses Konto erstellen',
  'grid.orgOnly': 'Nur für Organisationen',
  'grid.enDesarrollo': 'In Entwicklung',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB pro Nutzer',
  'home.pricing.paidBody':
    'Für Organisationen und auch für eine einzelne Person. Die ganze Suite, mit Sytue ERP, Sytue Dashboards und Sytue Admin für Ihre Organisation.',
  'home.pricing.thirdParty':
    'Alle Tarife erlauben, eigenen Speicher anzubinden: Google Drive, Microsoft OneDrive, einen S3-Bucket (Scaleway, OVH, Hetzner, Wasabi, MinIO), einen WebDAV-Server wie Nextcloud oder Internxt oder Ihr NAS bei Ihnen vor Ort —ohne offene Ports, über einen Sytue-Tunnel—. Sicherungen und Wiederherstellung der in angebundenem Speicher abgelegten Daten liegen in der Verantwortung des Kunden (Sie), und Sytue® ist von jeder Haftung für Datenverlust in an Sytue® angebundenen Speichern freigestellt.',
  'home.pricing.soon': 'Demnächst',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB pro Nutzer',
  'home.pricing.enterprise.support': 'Mit Premium-Support.',
  'home.pricing.education': 'Bildungseinrichtungen: 50 % Rabatt auf Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europäisches Office',
  'home.office.title': 'Das europäische Office, von Grund auf entwickelt',
  'home.office.body':
    'Docus, Calcus, Diapos und CertiPDF laufen auf der eigenen Office-Engine von Sytue — ohne Drittanbieter-Engine — mit nativer Unterstützung für DOCX, XLSX, PPTX, ODF und PDF im Browser sowie in nativen Desktop-Apps.',
  'home.office.cta': 'Das europäische Office von Sytue entdecken',
  'productPage.officeSuite.title': 'Teil des europäischen Office von Sytue',
  'productPage.officeSuite.body':
    'Dokumente, Tabellenkalkulationen, Präsentationen und PDFs teilen dieselbe europäische Office-Engine, den Drive-Speicher und die Zusammenarbeit in Echtzeit.',
  'productPage.officeSuite.link': 'Das gesamte europäische Office ansehen',
  'meta.office.title': 'Europäisches Office — Sytue One: Office-Suite 100 % in der EU',
  'meta.office.description':
    'Sytue One ist das souveräne europäische Office aus der EU: Dokumente, Tabellen, Präsentationen, PDF, E-Mail und Drive. Kompatibel mit Word, Excel, PowerPoint und ODF.',
  'office.overline': 'Europäisches Office',
  'office.h1': 'Das europäische Office, von Grund auf in der EU entwickelt',
  'office.intro':
    'Dokumente, Tabellenkalkulationen, Präsentationen und PDFs in einer souveränen europäischen Office-Suite, integriert mit E-Mail, Cloud-Dateien, Kalender und Videokonferenzen. Öffnen und speichern Sie Word-, Excel-, PowerPoint- und OpenDocument-Dateien im Browser oder in nativen Desktop- und Mobil-Apps.',
  'office.note':
    'Kostenloser Einzelplan (5 GB, ohne Karte). Eigene Office-Engine. 100 % EU-Infrastruktur.',
  'office.apps.title': 'Vier Office-Editoren und der gesamte Arbeitsplatz',
  'office.apps.subtitle':
    'Jeder Editor wurde von Sytue von Grund auf programmiert und speichert automatisch in Ihrem europäischen Drive mit Versionsverlauf und gemeinsamer Bearbeitung in Echtzeit.',
  'office.apps.docs.summary':
    'Textverarbeitung mit Formatvorlagen, Tabellen, Verzeichnissen, Serienbriefen, Änderungsverfolgung sowie Export nach DOCX, ODT und PDF.',
  'office.apps.sheets.summary':
    'Tabellenkalkulation mit Formeln, Pivot-Tabellen, Diagrammen, Solver, Makros und voller Kompatibilität mit XLSX, ODS und PDF.',
  'office.apps.slides.summary':
    'Präsentationen mit Organisationsdesigns, SmartArt, Referentenansicht sowie Export nach PPTX, ODP und PDF.',
  'office.apps.pdf.summary':
    'Nativer PDF-Viewer und -Editor: Kommentare, Formulare, digitale Signaturen, dauerhafte Schwärzung und Seitenverwaltung.',
  'office.connected.title': 'Der Rest des Büros, von Haus aus integriert',
  'office.compat.title': 'Offene Formate und echte Office-Kompatibilität',
  'office.compat.subtitle':
    'Arbeiten Sie reibungslos mit Microsoft-Office- und OpenDocument-Dateien, ohne auf europäische Datensouveränität oder offene Standards zu verzichten.',
  'office.compat.colApp': 'Anwendung',
  'office.compat.colRole': 'Office-Funktion',
  'office.compat.colFormats': 'Kompatible Formate und Standards',
  'office.compat.docsRole': 'Textdokumente',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Tabellenkalkulation',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Präsentationen',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-Dokumente',
  'office.compat.pdfFormats': 'PDF (ISO 32000), Formulare, Anmerkungen, Signaturen, Schwärzung',
  'office.compat.suiteRole': 'E-Mail, Dateien, Kalender und Kontakte',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — Migration von Microsoft 365 und Google Workspace',
  'office.pillars.title': 'Warum Sytue als europäisches Office',
  'office.pillars.engine.title': 'Eigene europäische Office-Engine',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos und CertiPDF sind Originalsoftware, von Grund auf in der EU von Sytue Projects, S.L. entwickelt — kein umbenannter Wrapper und kein Fork fremder Engines.',
  'office.pillars.eu.title': '100 % in der Europäischen Union gehostet',
  'office.pillars.eu.body':
    'Alle Daten bleiben in europäischen Scaleway-Regionen (Paris und Amsterdam) sowie in unserer On-Premise-Zone in Madrid, DSGVO-konform, ohne Unterauftragsverarbeiter außerhalb des EWR und ohne Werbeprofile.',
  'office.pillars.native.title': 'Web und echte native Apps',
  'office.pillars.native.body':
    'Arbeiten Sie in jedem Browser oder installieren Sie die nativen Desktop-Apps für Windows, macOS, Ubuntu und Linux sowie Mobil-Apps für iOS und Android — schneller Start ohne eingebetteten Browser.',
  'office.pillars.migration.title': 'Unterstützte Migration und eigener Speicher',
  'office.pillars.migration.body':
    'Übernehmen Sie E-Mails, Dateien, Kalender und Kontakte aus Microsoft 365 oder Google Workspace oder verbinden Sie Google Drive, Microsoft OneDrive, Nextcloud, einen S3-Bucket oder ein lokales NAS.',
  'office.faq.title': 'Häufige Fragen zum europäischen Office von Sytue',
  'office.faq.q1': 'Was umfasst das europäische Office von Sytue One?',
  'office.faq.a1':
    'Sytue One vereint vier von Grund auf entwickelte Office-Editoren — Sytue Docus (Dokumente), Sytue Calcus (Tabellen), Sytue Diapos (Präsentationen) und Sytue CertiPDF (PDF) — zusammen mit Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (Chat und Videoanrufe) und Sytue ID unter einer einzigen Anmeldung.',
  'office.faq.q2':
    'Ist es mit Microsoft Office (Word, Excel, PowerPoint) und OpenDocument kompatibel?',
  'office.faq.a2':
    'Ja. Docus, Calcus und Diapos öffnen, bearbeiten und exportieren sowohl Microsoft-Office-Formate (DOCX, XLSX, PPTX) als auch OpenDocument-Formate (ODT, ODS, ODP) sowie PDF. CertiPDF verarbeitet Standard-PDFs nach ISO 32000 nativ.',
  'office.faq.q3': 'Ist dieses europäische Office kostenlos oder was kostet es?',
  'office.faq.a3':
    'Es gibt einen dauerhaft kostenlosen Plan für eine Einzelperson mit 5 GB Speicher, ohne Karte und ohne Zeitlimit. Für Organisationen kostet Pro 5 € pro Konto und Monat (200 GB, 50 % Rabatt für Bildungseinrichtungen) und Enterprise 25 € pro Konto und Monat (1 TB), zzgl. MwSt.',
  'office.faq.q4':
    'Wodurch unterscheidet sich die Office-Engine von Sytue von anderen europäischen Suiten?',
  'office.faq.a4':
    'Sytue verpackt und forkt keine Office-Engines von Drittanbietern. Jeder Editor — Docus, Calcus, Diapos und CertiPDF — sowie jeder Dienst der Suite ist europäische Originalentwicklung auf offenen Protokollen und offenen Dateiformaten.',
  'office.faq.q5': 'Wo werden die Dokumente gespeichert und wie wird die DSGVO eingehalten?',
  'office.faq.a5':
    'Die gesamte verwaltete Infrastruktur und Speicherung läuft ausschließlich in der Europäischen Union: Scaleway-Regionen in Paris (fr-par) und Amsterdam (nl-ams) sowie eine On-Premise-Zone in Madrid (Spanien). Daten werden bei der Übertragung (TLS 1.3) und im Ruhezustand verschlüsselt, niemals verkauft und niemals für Werbung oder KI-Training genutzt.',
  'office.faq.q6': 'Funktioniert es im Browser und als Desktop-App unter Windows, macOS und Linux?',
  'office.faq.a6':
    'Ja. Die gesamte Office-Suite läuft in jedem modernen Browser mit Echtzeit-Zusammenarbeit und bietet zusätzlich native Desktop-Installationsprogramme für Windows, macOS, Ubuntu/Debian und Linux sowie mobile Apps für iOS und Android.',
  'office.faq.q7': 'Wie kann eine Organisation von Microsoft 365 oder Google Workspace migrieren?',
  'office.faq.a7':
    'Sytue Admin bietet Migrationswerkzeuge für E-Mails, Dateien, Kalender und Kontakte aus Microsoft 365 oder Google Workspace. Außerdem lässt sich in jedem Plan vorhandener Speicher wie Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 oder ein lokales NAS anbinden.',
};
