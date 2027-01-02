/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const nl: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Naar de inhoud',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Broodkruimelpad',
  'nav.products': 'Producten',
  'nav.sovereignty': 'Soevereiniteit',
  'nav.standards': 'Open standaarden',
  'nav.pricing': 'Prijzen',
  'footer.office': 'Europees office',
  'footer.pricing': 'Prijzen',
  'home.pricing.title': 'Drie abonnementen, de hele suite',
  'home.pricing.body':
    'Dezelfde producten in alle drie: alleen de opslag per gebruiker verschilt. Geen uitgeklede edities.',
  'home.pricing.tax': 'excl. btw',
  'home.pricing.per': '/Gebruiker/Maand',
  'home.pricing.cta': 'Neem contact op met sales',
  'home.pricing.commitment.title': 'Een belofte voor het leven',
  'home.pricing.commitment.body':
    'De prijs per gebruiker stijgt elke vier jaar met € 0,50, en verder niets: voor het leven. Je weet het vanaf de dag dat je begint en het verandert niet.',
  'home.pricing.included.title': 'Eén editie',
  'home.pricing.included.body':
    'Geen abonnementen per functie, geen niveaus, geen uitgeklede edities: de hele suite zit in de prijs per gebruiker, met dezelfde functies voor iedereen.',
  'home.pricing.metered.title': 'Wat apart wordt gefactureerd',
  'home.pricing.metered.body': 'Extra opslag: op basis van gebruik of in blokken.',
  'home.pricing.storage.title': 'Opslag is gedeeld',
  'home.pricing.storage.body':
    'Het quotum van elke persoon telt op bij dat van de organisatie: wat de een niet gebruikt, komt de rest ten goede. En het quotum per gebruiker is vanuit de organisatie aan te passen.',
  'home.pricing.more': 'Prijzen in detail, met rekenhulp',
  'meta.pricing.title': 'Prijzen — Sytue One',
  'meta.pricing.description':
    'Drie abonnementen met de hele suite, met een prijs per gebruiker per maand. Bereken wat Sytue One je organisatie kost.',
  'pricing.calc.title': 'Wat zou het kosten?',
  'pricing.calc.body': 'Kies een abonnement en hoeveel mensen het gaan gebruiken.',
  'pricing.calc.plan': 'Abonnement',
  'pricing.calc.seats': 'Aantal gebruikers',
  'pricing.calc.seatsHelp': 'Eén gebruiker voor elke persoon met een eigen account.',
  'pricing.calc.education': 'Onderwijsinstelling',
  'pricing.calc.perUser': 'Per gebruiker per maand',
  'pricing.calc.total': 'Totaal per maand',
  'nav.downloads': 'Downloads',
  'nav.aria': 'Sitenavigatie',
  'nav.ariaMobile': 'Mobiele navigatie',
  'nav.home': 'Sytue One — Home',
  'nav.openMenu': 'Menu openen',
  'nav.closeMenu': 'Menu sluiten',
  'theme.toLight': 'Naar lichte modus',
  'theme.toDark': 'Naar donkere modus',
  'lang.label': 'Taal',
  'cta.start': 'Gratis beginnen',
  'cta.signIn': 'Inloggen',
  'cta.seeSuite': 'Bekijk de suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Europees office & soevereine productiviteitssuite',
  'meta.home.description':
    'Sytue One: het Europese office 100 % in de EU. Documenten, spreadsheets, presentaties, PDF, e-mail, bestanden, agenda en videogesprekken op open standaarden.',
  'home.hero.lead': 'Jouw productiviteit,',
  'home.hero.accent': 'soeverein en Europees',
  'home.hero.subtitle':
    'E-mail, bestanden, documenten, agenda, chat en videogesprekken — samengebracht in één applicatie en volledig gehost in de EU.',
  'home.hero.note': 'Geen creditcard nodig. Data bij Scaleway (EU). Begeleide migratie.',
  'home.privacy.title': 'Je werk is van jou. Je privacy ook.',
  'home.privacy.body':
    'We verkopen je gegevens niet en gebruiken ze niet om advertentieprofielen op te bouwen.',
  'home.privacy.anonymity':
    'Sytue Analytics beschermt je privacy met geaggregeerde statistieken, zonder trackingcookies en met gepseudonimiseerde bezoekersidentificatoren die dagelijks veranderen en voor elke site gescheiden blijven.',
  'home.privacy.account':
    'Om de suite te gebruiken zijn accountgegevens en toegangslogboeken nodig, zodat we de dienst kunnen leveren en veilig kunnen houden.',
  'home.privacy.link': 'Hoe we je privacy beschermen',
  'home.stats.aria': 'Europese aanwezigheid',
  'home.stats.regions': "EU-regio's (fr-par · nl-ams · eigen zone in Madrid)",
  'home.stats.apps': 'Apps achter één identiteit',
  'home.stats.standards': 'Open standaarden: OIDC, JMAP, CalDAV, CardDAV en WebDAV',
  'home.products.title': 'Eén suite, één ervaring',
  'home.products.subtitle':
    'Alle producten delen hetzelfde ontwerp, dezelfde identiteit en hetzelfde kader. Ze zien eruit en werken als één applicatie.',
  'home.integration.title': 'Integratie zoals een suite hoort te werken',
  'home.integration.subtitle':
    'Eén registratie opent alles. Automatische provisioning (SCIM) vanuit Sytue ID.',
  'home.integration.sso.title': 'Eenmalige aanmelding',
  'home.integration.sso.body': 'Eén identiteit (Sytue ID) voor de hele suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Gedeeld kader',
  'home.integration.shell.body':
    'Bovenbalk, app-wisselaar, zoeken en algemene meldingen in elk product.',
  'home.integration.cross.title': 'Acties tussen apps',
  'home.integration.cross.body':
    'Voeg vanuit Drive een bijlage toe in Mail, maak van een e-mail een afspraak in Calendar en deel die in Rooms, zonder je werk te onderbreken.',
  'home.sovereignty.title': 'Echte soevereiniteit',
  'home.sovereignty.body':
    "Dit is geen marketingbelofte: het is de architectuur. De infrastructuur draait alleen in Europese regio's, en alles is gebouwd op open, controleerbare protocollen zonder achterdeurtjes.",
  'home.sovereignty.link': 'Waarom open standaarden',
  'home.sovereignty.eu.title': '100% in de EU',
  'home.sovereignty.eu.body':
    'Alle infrastructuur in de EU: Scaleway (fr-par / nl-ams) plus een eigen zone in Madrid. Geen Amerikaanse leveranciers voor persoonsgegevens.',
  'home.sovereignty.gdpr.title': 'AVG-naleving',
  'home.sovereignty.gdpr.body':
    'Verwerkersovereenkomst, register van verwerkingsactiviteiten, procedure voor verzoeken van betrokkenen en bewaartermijnen. Versleuteld tijdens transport (TLS 1.3), in opslag en met een optionele post-kwantum end-to-end-kluis.',
  'home.sovereignty.lockin.title': 'Geen lock-in',
  'home.sovereignty.lockin.body':
    'Gebouwd op open standaarden: OIDC, JMAP, CalDAV, CardDAV en WebDAV. Je gegevens blijven overdraagbaar.',
  'home.standards.overline': 'Eigen werk van Sytue',
  'home.standards.title': 'Gebouwd op open standaarden',
  'home.standards.body':
    'Elk Sytue-product is eigen werk, geschreven in Go en Astro + Preact op open protocollen (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Geen engines van derden: je gegevens zijn overdraagbaar en je suite is soeverein.',
  'home.cta.title': 'Neem de regie over je werk terug',
  'home.cta.body':
    'Begin vandaag met je organisatie. Begeleide migratie vanuit Google Workspace of Microsoft 365.',
  'home.cta.primary': 'Mijn organisatie aanmaken',
  'home.cta.secondary': 'Neem contact op met sales',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Ontdekken',
  'product.mail.blurb': 'Privé, Europese e-mail via JMAP — zonder trackers en zonder advertenties.',
  'product.drive.blurb': 'Bestanden en samenwerking, onder je eigen merk.',
  'product.docs.blurb':
    'Samenwerkingsdocumenten met stijlen, tekeningen, verwijzingen en pdf-export.',
  'product.calendar.blurb': 'Een CalDAV-agenda die aansluit op de rest van de suite.',
  'product.contacts.blurb': 'CardDAV-contacten, gedeeld binnen je hele organisatie.',
  'product.notes.blurb':
    'Notitieboeken, dagboek, taken en tekenen met stylus — versleuteld en offline klaar.',
  'product.photos.blurb':
    'Fotogalerij en niet-destructieve afbeeldingseditor met lagen en vectoren.',
  'product.rooms.blurb': 'Versleutelde kanalen, berichten en teamvideogesprekken op één plek.',
  'product.cast.blurb':
    'Video op aanvraag en livestreaming: uploaden, uitzenden en delen, in de EU.',
  'product.pages.blurb':
    'Websites en webwinkels voor je bedrijf, naar jouw wensen ontworpen en in de EU gepubliceerd.',
  'product.bases.blurb': 'Interactieve rapporten, externe gegevens en gedeelde tabellen, in de EU.',
  'product.cloud.blurb': 'Een platform voor deployment en beheerde data, in de EU.',
  'product.id.blurb': 'Eén identiteit (SSO + MFA) met Sytue ID.',
  'product.one.blurb':
    'De voorpagina van je suite: apps, snelle acties, recente activiteit en meldingen.',
  'product.sheets.blurb':
    'Spreadsheets met formules, externe gegevens en grafieken, door velen bewerkt.',
  'product.slides.blurb': "Presentaties met je merk, thema's en presentatorweergave.",
  'product.pdf.blurb':
    "Lees, annoteer, onderteken en orden je pdf's zonder dat ze Europa verlaten.",
  'product.console.blurb': 'Beheer van de organisatie: mensen, toegang, compliance en audit.',
  'product.erp.blurb':
    'Vierentwintig modules en een dubbele boekhouding die de database niet uit balans laat raken.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'De hele suite',
  'productPage.features': 'Alles wat {name} doet',
  'productPage.featuresPlanned': 'Wat {name} gaat doen',
  'productPage.builtOn': 'Gebouwd op {standard}',
  'productPage.fromScratch':
    'De editor van Docus, Calcus, Diapos en CertiPDF is helemaal opnieuw geschreven: een eigen engine van Sytue, geen integratie van derden.',
  'productPage.shot': 'Het hoofdscherm van {name}, precies zoals het eruitziet als je inlogt.',
  'productPage.shotFeatures': '{name} aan het werk, met de functies in beeld.',
  'productPage.open': '{name} openen',
  'productPage.enDesarrollo': 'Dit product is in ontwikkeling: het is nog niet beschikbaar.',
  'productPage.included':
    'Inbegrepen in Sytue One: één identiteit (Sytue ID) en één registratie geven toegang tot alle producten. Data 100% in de EU (Scaleway) en overdraagbaar via open standaarden.',
  'product.mail.tagline': 'Privé, Europese e-mail zonder trackers en zonder advertenties.',
  'product.mail.standard': 'JMAP (open standaard)',
  'product.mail.p1':
    'Een snelle inbox met gesprekken, labels, filters, uitstellen en opgeslagen zoekopdrachten.',
  'product.mail.p2': 'Koppel externe accounts (Gmail, Outlook, Yahoo, iCloud, IMAP en POP3).',
  'product.mail.p3':
    'Optionele post-kwantumversleutelde kluis, Drive-bijlagen en Calendar-koppelingen.',
  'product.mail.p4':
    'Versleuteld tijdens transport (TLS 1.3). De infrastructuur van Sytue staat in de EU. De locatie van externe diensten hangt af van hun aanbieder.',
  'product.drive.tagline': 'Je bestanden en samenwerking, onder het merk van je organisatie.',
  'product.drive.standard': 'WebDAV (open standaard)',
  'product.drive.p1':
    'Uploaden, ordenen en delen met gecontroleerde links (rechten en vervaldatum).',
  'product.drive.p2': 'Lokaal post-kwantumversleutelde kluis, ontgrendeld met je Sytue ID.',
  'product.drive.p3': 'Koppel externe opslag: Google Drive, OneDrive, S3, WebDAV of je NAS.',
  'product.drive.p4': "S3-opslag in Europese regio's, met ingebouwde viewers en pdf-hulpmiddelen.",
  'product.docs.tagline':
    'Documenten met realtime samen bewerken, volledige opmaaktools en open formaten.',
  'product.docs.standard': 'ODF/OOXML-formaten en realtime samen bewerken',
  'product.docs.p1':
    'Schrijf samen, met live aanwezigheid, opmerkingen in gesprekken en wijzigingen bijhouden.',
  'product.docs.p2': 'Eigen stijlen, paginasecties, vergelijkingen, tekeningen en verwijzingen.',
  'product.docs.p3': "Organisatiesjablonen, merkthema's en toegankelijke export naar PDF/UA-1.",
  'product.docs.p4': 'Open Word- en OpenDocument-bestanden; alles opgeslagen in je Europese Drive.',
  'product.calendar.tagline': 'Je agenda, verbonden met de rest van de suite.',
  'product.calendar.standard': 'CalDAV (open standaard)',
  'product.calendar.p1':
    'Dag-, meerdaagse, week-, maand- en agendaweergave met een tweede tijdzone.',
  'product.calendar.p2':
    'Terugkerende afspraken, conflictwaarschuwingen, gedeelde beschikbaarheid en native herinneringen.',
  'product.calendar.p3': 'Maak afspraken direct vanuit een e-mail in Mail of vanuit een notitie.',
  'product.calendar.p4': 'Werkt met elke CalDAV-client.',
  'product.contacts.tagline': 'De contacten van je organisatie, gedeeld en overdraagbaar.',
  'product.contacts.standard': 'CardDAV (open standaard)',
  'product.contacts.p1': 'Een gedeeld adresboek voor je hele organisatie, met recente interacties.',
  'product.contacts.p2': 'Importeren en exporteren in vCard en CSV.',
  'product.contacts.p3':
    'Dubbele contacten samenvoegen zonder gegevensverlies en onvolledige kaarten opsporen.',
  'product.contacts.p4': 'Werkt met elke CardDAV-client.',
  'product.notes.tagline': 'Alles wat je wilt bewaren, op één plek en in eigen hand.',
  'product.notes.standard': 'Eigen model op open standaarden (eigen REST API)',
  'product.notes.p1':
    'Geneste notitieboeken, dagboek, gebundelde taken en vrije, kolom- of lijstweergave.',
  'product.notes.p2':
    'Blokkeneditor, tekenen met stylus en koppelingen naar Drive, Docus, Calendar, Rooms en andere notities.',
  'product.notes.p3': 'End-to-end-versleuteling: je sleutel verlaat nooit je apparaat.',
  'product.notes.p4':
    'Offline vastleggen en volledige regie over wat in de zoekfunctie van de suite komt.',
  'product.rooms.tagline': 'Kanalen, berichten en videogesprekken voor teams, samengebracht.',
  'product.rooms.standard':
    'End-to-end versleutelde berichten (Matrix) en WebRTC-gesprekken (LiveKit)',
  'product.rooms.p1':
    'End-to-end versleutelde kanalen, directe berichten en chats tussen organisaties.',
  'product.rooms.p2': 'Videogesprekken en spraakberichten ingebouwd in elk kanaal.',
  'product.rooms.p3':
    'Vermeldingen, herinneringen, opgeslagen antwoorden en gebundelde suitemeldingen.',
  'product.rooms.p4':
    'Doorzoekbare geschiedenis, offline lezen en Drive-integratie in heel Sytue One.',
  'product.cloud.p4': 'Eigen domeinen met automatische TLS.',
  'product.cloud.p3': 'Beheerde S3-opslag en functies.',
  'product.cloud.p2': 'Postgres-database met automatische REST API.',
  'product.cloud.p1': 'Een preview voor elke PR en direct terugdraaien.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline': 'Je code live en je gegevens beheerd, in de Europese Unie.',
  'product.id.tagline': 'Eén identiteit voor de hele suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (open standaard)',
  'product.id.p1':
    'Eenmalige aanmelding voor alle producten — ontgrendelt ook de versleutelde kluis.',
  'product.id.p2': 'Passkeys (WebAuthn), TOTP-MFA en aanmelden met geverifieerde mobiel.',
  'product.id.p3': 'Automatische provisioning (SCIM) en SAML-federatie vanuit je directory.',
  'product.id.p4': 'Profiel, sessies, zelfservice-gegevensexport en accountbeheer op één plek.',
  'product.one.tagline': 'Heel Sytue One op één klik afstand, via dezelfde voordeur.',
  'product.one.standard': 'Eén aanmelding (Sytue ID) voor de hele suite',
  'product.one.p1': 'Aanpasbaar startscherm met je apps, ongelezen aantallen en gekoppelde tools.',
  'product.one.p2': 'Zoeken en opdrachtenpalet in de hele suite (⌘K) met filters en rekenmachine.',
  'product.one.p3':
    'Vergaderingen van vandaag met deelnamelinks, ongelezen mail, wereldklokken, opslagmeter en recent werk.',
  'product.one.p4': 'Native desktop- en mobiele apps die ook offline en zonder account werken.',
  'product.sheets.tagline': 'Cijfers die kloppen, in een spreadsheet die met je meewerkt.',
  'product.sheets.standard': 'ODF/OOXML-formaten en realtime samen bewerken',
  'product.sheets.p1': 'Ruim 850 formules, Namen beheren, Snelle analyse en formulecontrole.',
  'product.sheets.p2':
    "Haal externe gegevens binnen en transformeer ze uit SQL-databases, API's en Sytue Dashboards.",
  'product.sheets.p3':
    'Geavanceerde draaitabellen, tijdlijnen, slicers en meer dan 15 grafiektypen.',
  'product.sheets.p4': 'Exporteren naar ODS, XLSX en PDF; Excel-bestanden openen.',
  'product.slides.tagline': 'Vertel het verhaal; de dia houdt het tempo bij.',
  'product.slides.standard': 'ODF/OOXML-formaten en realtime samen bewerken',
  'product.slides.p1':
    "Eigen thema's, indelingen en diamodellen in de huisstijl van je organisatie.",
  'product.slides.p2':
    'Presentatorweergave met notities, laseraanwijzer, live pen en uitzenden via Cast.',
  'product.slides.p3':
    '62 vormen, vectorvormen samenvoegen, effecten, grafieken, SmartArt en vergelijkingen.',
  'product.slides.p4': 'Exporteren naar ODP, PPTX en PDF; PowerPoint-bestanden openen.',
  'product.pdf.tagline': 'PDF van begin tot eind, in je browser en native apps.',
  'product.pdf.standard':
    'PDF (ISO 32000) met standaard annotaties, formulieren en eIDAS-handtekeningen',
  'product.pdf.p1': 'Lees prettig, markeer, reageer, teken, meet en vergelijk documenten.',
  'product.pdf.p2':
    'Onderteken met je certificaat, vraag externe handtekeningen aan en controleer intrekking.',
  'product.pdf.p3':
    'Visuele paginabeheerder: samenvoegen, splitsen, tussenvoegen, boekje, bijsnijden en watermerk.',
  'product.pdf.p4':
    'Formulieren, permanent zwartlakken, OCR, wachtwoorden en volledige kluisondersteuning op het apparaat.',
  'product.console.tagline': 'Beheer de suite zonder één scherm te verlaten.',
  'product.console.standard': 'SCIM, SAML en OpenID Connect (open standaarden)',
  'product.console.p1':
    'Gebruikers, statische en dynamische groepen, rollen en ERP-rechten per module.',
  'product.console.p2': 'SSO met je provider, SCIM-provisioning en beleid voor externe toegang.',
  'product.console.p3':
    'Regels voor voorwaardelijke toegang, vertrouwde apparaten en bevoorrechte toegang met goedkeuring.',
  'product.console.p4':
    'AVG-privacyregister, juridische bewaarplichten en auditlog exporteerbaar naar je SIEM.',
  'product.erp.tagline': 'De hele ERP, met de modelcatalogus als gegevensbestand.',
  'product.erp.standard': 'Dubbel boekhouden, een JSON-modelcatalogus en één REST API',
  'product.erp.p1':
    'Vierentwintig modules en zesendertig modellen: contacten, verkoop, inkoop, voorraad, productie, facturering, boekhouding, projecten en HR.',
  'product.erp.p2':
    'VERI*FACTU-keten, Facturae- en UBL-e-facturen, Norma 43-bankimport en ingebouwd kassasysteem (POS).',
  'product.erp.p3':
    'Bedragen worden in hele centen opgeslagen, nooit als drijvende komma, en de database bewaakt de balans.',
  'product.erp.p4':
    'Geboekte posten zijn onaantastbaar: je corrigeert ze met een nieuwe post, en dat onderscheidt een grootboek van een spreadsheet.',
  'product.one.f1':
    'Een aanpasbaar startscherm met alle suite-apps (volgorde wijzigen, verbergen, ongelezen badges) en tools van derden die je organisatie koppelt.',
  'product.one.f2':
    'Snelle acties: e-mail schrijven, nieuw document, uploaden naar Drive, afspraak, contact, notitie of kanaal maken.',
  'product.one.f3':
    'Voorpagina met vergaderingen om deel te nemen, afteller, agenda van morgen en deze week, ongelezen mail, wereldklokken en opslaggebruik.',
  'product.one.f4':
    'Algemeen zoeken en opdrachtenpalet (⌘K / Ctrl+K) met app- en datumfilters, recente zoekopdrachten, portaalopdrachten en ingebouwde rekenmachine.',
  'product.one.f5':
    'Recente activiteit in de hele suite met vastpinnen en verwijderen, plus zoeken en filteren in Activiteit.',
  'product.one.f6':
    'Meldingencentrum gedeeld over al je organisaties, met zoeken, groeperen van dubbele meldingen, in bulk als gelezen markeren en status met vervaltijd.',
  'product.one.f7':
    'Zelfservice-assistent “Breng je gegevens mee” om e-mail, bestanden, agenda en contacten te importeren uit Google Workspace of Microsoft 365.',
  'product.one.f8':
    'Eén keer inloggen ontgrendelt de post-kwantumversleutelde kluis in Drive, Mail, Photos, Notepads en Rooms.',
  'product.one.f9':
    'Koppel je apparaten: een profiel voor iPhone en Mac, Android en desktop, in twee stappen.',
  'product.one.f10':
    'Native desktop- en mobiele apps met interactieve systeemwidgets, automatische updates en volledig offline gebruik zonder account.',
  'product.one.f11': 'Een welkomstassistent die de organisatie zonder handleidingen klaarzet.',
  'product.mail.f1':
    'Gespreksdraden met lezen, beantwoorden, doorsturen als bijlage, zoeken binnen het gesprek en het hele gesprek afdrukken.',
  'product.mail.f2':
    'Mappen, gekleurde labels, belangrijke afzenders, recente en opgeslagen zoekopdrachten, en operatoren (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatische regels bij binnenkomst of op bestaande mail, uitstellen, gesprekken dempen, vastpinnen en opvolgherinneringen.',
  'product.mail.f4':
    'Gepland verzenden (inclusief nu verzenden), “Verzenden ongedaan maken”, verzenden en archiveren, en offline verzendwachtrij.',
  'product.mail.f5':
    'Meerdere handtekeningen, opgeslagen antwoordsjablonen, afzenderaliassen en een automatisch afwezigheidsbericht.',
  'product.mail.f6': 'Gedeelde en gedelegeerde postvakken met lees- en verzendrechten.',
  'product.mail.f7':
    "Opmaakeditor met Drive-bijlagen zonder bestanden te dupliceren, foto's verkleinen, slepen en waarschuwing voor externe ontvangers.",
  'product.mail.f8':
    'Externe inhoud standaard geblokkeerd, trackerteller, waarschuwing bij misleidende links en met één klik uitschrijven van mailinglijsten.',
  'product.mail.f9':
    'Afzenderverificatie (SPF, DKIM, DMARC) en ondertekende mail (PGP en S/MIME) gecontroleerd en gemarkeerd; weergave van ruwe headers en originele .eml.',
  'product.mail.f10':
    'Optioneel postvak in de post-kwantumversleutelde kluis met volledige zoekoperatoren, regels en Drive-integratie.',
  'product.mail.f11':
    'Externe accounts binnen Mail: koppel Gmail, Outlook, Yahoo, iCloud, IMAP en POP3 naast je Sytue-postvak.',
  'product.mail.f12':
    'Ook toegang via Thunderbird, Outlook, Apple Mail of je telefoon, met app-wachtwoorden.',
  'product.mail.f13':
    'Direct voorbeeld van bijlagen zonder downloaden, alle bijlagen als ZIP downloaden en verificatiecodes met één klik kopiëren.',
  'product.mail.f14':
    'Ontvangers als chips met Contacts op één klik, automatisch BCC bij veel ontvangers en een waarschuwing als je “bijgevoegd” schrijft zonder bijlage.',
  'product.mail.f15':
    'Opgeruimde inbox: alle mail van een afzender opschonen, zien wat de meeste ruimte inneemt en in bulk verplaatsen of downloaden.',
  'product.mail.f16':
    'Regels direct vanuit een geopende e-mail, de prullenbak in één keer legen, compacte lijstweergave en sneltoetsen met “?”.',
  'product.drive.f1':
    'Mijn drive, teamdrives, gedeeld met mij, vastgezette mappen, recent, favorieten en doorzoekbare prullenbak met bulkherstel.',
  'product.drive.f2':
    'Slepen of plakken om te uploaden, conflictmeldingen, uploads annuleren, verplaatsen/hernoemen ongedaan maken en bulkacties voor hernoemen, sterren of mappen.',
  'product.drive.f3':
    'Deellinks met twee niveaus (bekijken of bewerken), wachtwoord en vervaldatum, plus gevoeligheidslabels die openbare links blokkeren waar ze niet horen.',
  'product.drive.f4': 'Versiegeschiedenis met herstel en versies naast elkaar vergelijken.',
  'product.drive.f5':
    "Ingebouwde viewers zonder downloaden: afbeeldingen met zoom, draaien en diavoorstelling, opgemaakte Markdown, CSV-tabellen, pdf's en ZIP-voorbeeld/uitpakken.",
  'product.drive.f6':
    'Platte-tekstbestanden direct aanmaken en bewerken, of kantoordocumenten openen in Docus, Calcus, Diapos en CertiPDF.',
  'product.drive.f7':
    "Orden pdf-pagina's direct vanuit Drive: selecteren, herschikken, verwijderen, draaien, nummeren, watermerk, kop- en voetteksten.",
  'product.drive.f8':
    'Lokaal post-kwantumversleutelde kluis (age-MLKEM768-X25519), eenmaal ontgrendeld met Sytue ID en gedeeld in de hele suite.',
  'product.drive.f9':
    'Koppel je eigen opslag: Google Drive, Microsoft OneDrive, S3-buckets, WebDAV of een lokale NAS via een Sytue-tunnel.',
  'product.drive.f10':
    'Opslaghulpmiddelen: filteren op bestandstype, mapgroottes, dubbele bestanden opsporen, grootverbruikers bekijken en mapoverzicht als CSV exporteren.',
  'product.drive.f11':
    'Deel naar een Rooms-kanaal, voeg toe in Mail zonder het bestand te dupliceren of kopieer een video rechtstreeks naar Sytue Cast.',
  'product.drive.f12':
    'WebDAV-toegang en een native desktopclient geïntegreerd in de bestandsbeheerder van je systeem.',
  'product.drive.f13': "S3-opslag in Europese regio's, met je quotum altijd in beeld.",
  'product.drive.f14': 'Offline wachtrij in de native app en zoeken vanuit de hele suite.',
  'product.docs.f1':
    'Realtime samen bewerken met live aanwezigheid, paneel Activiteit en directe spraak- of videogesprekken vanuit het document.',
  'product.docs.f2':
    'Een lint met tabbladen: Start, Invoegen, Indeling, Verwijzingen, Verzendlijsten en Controleren.',
  'product.docs.f3':
    'Eigen alinea- en tekenstijlen, kleinkapitaal, tekenafstand, randen en arcering, onderstrepingsstijlen, dubbele doorhaling en teksteffecten.',
  'product.docs.f4':
    "Volledige pagina-indeling: secties met eigen papierformaat en marges, kop- en voetteksten voor eerste en even pagina's, voorbladen, initiaal, regelnummers, automatisch afbreken en opmaaktekens (¶).",
  'product.docs.f5':
    'Vectortekeneditor, 62 Office-vormen (28 met gele verstelgrepen en kleurverlopen), SmartArt, grafieken, tekstvakken met tekstomloop en helderheid/contrast/herkleuren voor afbeeldingen.',
  'product.docs.f6':
    'Tabellen met galerie van 24 stijlen, sorteren, conversie tussen tekst en tabel, plus ingesloten Power BI-rapporten.',
  'product.docs.f7':
    'Vergelijkingseditor, bladwijzers, interne links, inklapbaar overzicht, inhouds-, figuren- en tabellenlijsten, voetnoten en citaten in MLA, Chicago, ISO 690 en IEEE.',
  'product.docs.f8': 'Verzendlijsten: gegevens samenvoegen voor brieven, enveloppen en etiketten.',
  'product.docs.f9':
    'Opmerkingen in gesprekken, wijzigingen bijhouden, twee versies naast elkaar vergelijken en secties per persoon beveiligen.',
  'product.docs.f10':
    'Schrijf- en toegankelijkheidshulpmiddelen: zoeken en vervangen met regex, autocorrectie, woorddoel, leesbaarheidsscore, focusmodus, voorlezen en toegankelijkheidscontrole.',
  'product.docs.f11':
    "Organisatiesjablonen met versiebeheer, herbruikbare blokken, merkthema's die met één klik vernieuwen en openbare links met wachtwoord en vervaldatum.",
  'product.docs.f12':
    'Optionele AI-assistent om te herschrijven, vertalen of samenvatten, alleen als je organisatie die inschakelt.',
  'product.docs.f13':
    'Exporteren naar ODT, DOCX, toegankelijke PDF/UA-1, HTML en Markdown; Word- en OpenDocument-bestanden openen vanuit Drive.',
  'product.docs.f14': 'Kop- en voetteksten, aangepaste paginanummering, symbolen en watermerken.',
  'product.docs.f15': 'Automatisch opslaan in je Europese Drive, met volledige versiegeschiedenis.',
  'product.sheets.f1':
    'Ruim 850 formules met contextuele hulp, directe herberekening en Namen beheren (per werkmap of werkblad).',
  'product.sheets.f2':
    'Formulecontrole: formules tonen, voorgangers en afhankelijken traceren, stapsgewijs evalueren, Controlevenster, vensters splitsen en Ga naar speciaal.',
  'product.sheets.f3':
    'Opmaak: celstijlen, voorwaardelijke opmaak (gemiddelden, datums, pictogrammen, balken), dubbele en boekhoudkundige onderstreping, tekstdraaiing, passend verkleinen en regionale getalnotaties.',
  'product.sheets.f4':
    'Gegevenshulpmiddelen: Snelle analyse (Ctrl+Q), Snel aanvullen op voorbeeld, reeksen, Prognoseblad, Consolideren, kolomstatistieken, selectievakjes en gegevensvalidatie.',
  'product.sheets.f5':
    'Persoonlijke benoemde filterweergaven, geavanceerd filter op criteria, meervoudig sorteren en sorteren of filteren op kleur of pictogram.',
  'product.sheets.f6':
    'Grafieken en visuals: waterval, histogram, Pareto, trechter, boxplot, treemap, sunburst, bellen, koers, draaigrafieken, sparklines, trendlijnen, foutbalken en secundaire assen.',
  'product.sheets.f7':
    'Draaitabellen met berekende velden en items, groeperen, verschillen, rangschikkingen, tijdlijnen, slicers en inzoomen op details.',
  'product.sheets.f8':
    "Externe gegevens: haal gegevens binnen, transformeer ze stap voor stap en vernieuw ze uit PostgreSQL, MySQL, MariaDB, SQL Server, REST API's en Sytue Dashboards.",
  'product.sheets.f9':
    "Oplosser om de waarde te vinden die een doel haalt, plus gebruikersscripts en macro's.",
  'product.sheets.f10':
    'Vormen en afbeeldingen op het werkblad: 62 Office-vormen met gele grepen, kleurverlopen, weerspiegeling, gloed, schuine kant en afbeeldingsaanpassingen.',
  'product.sheets.f11':
    'Beveiligde werkbladen met bewerkbare bereiken per gebruiker, opmerkingen gekoppeld aan cellen en realtime samenwerking met aanwezigheid.',
  'product.sheets.f12':
    "Afdrukinstellingen: afdrukbereik, herhalende titelrijen/-kolommen, marges, papierformaat en schalen op pagina's.",
  'product.sheets.f13':
    'Zoeken in de hele werkmap, markering van actieve rij en kolom, en werkbladen verbergen of tonen.',
  'product.sheets.f14':
    'Exporteren naar ODS, XLSX en PDF; Excel- en Calc-bestanden openen vanuit Drive.',
  'product.slides.f1':
    "Eigen thema's en paletten in de huisstijl van je organisatie, aangepaste dia-indelingen, diamodel bewerken en contrastwaarschuwingen.",
  'product.slides.f2':
    '62 Office-vormen met gele grepen, vormen samenvoegen en uit de hand tekenen, kleurverlopen, SmartArt, grafieken, verbindingslijnen en vergelijkingen.',
  'product.slides.f3':
    'Visuele effecten op vormen, afbeeldingen en tekst: buiten- en binnenschaduw, gloed, zachte randen, weerspiegeling, schuine kant, teksteffecten, bijsnijden/vervangen en helderheid/contrast/herkleuren.',
  'product.slides.f4':
    "Tabelgalerie met 24 stijlen, benoemde secties in de filmstrip, overzichtsweergave en dia's met secties en opmerkingen uit andere presentaties hergebruiken.",
  'product.slides.f5':
    'Ingesloten video en audio met bijsnijden in de app, meertalige WebVTT-ondertiteling en gesproken toelichting per dia.',
  'product.slides.f6':
    'Presenteren op volledig scherm met presentatorweergave, timerpauze, laseraanwijzer (L), live pen en gum (D/E) en diaraster (G).',
  'product.slides.f7':
    'Aangepaste diavoorstellingen, tijdsinstellingen oefenen, animaties en overgangen (vegen, bedekken, onthullen, splitsen, kader) met duur en vertraging.',
  'product.slides.f8':
    'Live presenteren via Sytue Cast, met geplande uitzending en synchronisatie van de actieve dia.',
  'product.slides.f9':
    'Realtime samenwerken met aanwezigheid, opmerkingen gekoppeld aan de dia, ongedaan maken/opnieuw voor de hele presentatie en direct bellen vanuit de presentatie.',
  'product.slides.f10':
    "Beveilig dia's, objecten of het diamodel tegen bewerkingen, met of zonder wachtwoord.",
  'product.slides.f11':
    "Toegankelijkheidscontrole voor dia's en diamodel, zoeken en vervangen in sprekersnotities en hand-outs of notitiepagina's afdrukken.",
  'product.slides.f12':
    'Exporteren naar ODP, PPTX en PDF; PowerPoint- en Impress-bestanden openen vanuit Drive.',
  'product.slides.f13': 'Automatisch opslaan met volledige versiegeschiedenis.',
  'product.pdf.f1':
    'Snelle viewer met overzicht, miniaturen, gemarkeerd zoeken, terug naar vorige plek, verderlezen waar je bleef, donker- en sepiapapier, automatisch scrollen en presentatiemodus.',
  'product.pdf.f2':
    'Annotaties: markeren, onderstrepen, doorhalen, opmerkingen in gesprekken, uit de hand tekenen, vormen, pijlen, eigen stempels en regelaars voor lijn, vulling en dekking.',
  'product.pdf.f3':
    'Tekstvakken, afstands- en oppervlaktemetingen, gebiedsuitsneden en afbeeldingen uitnemen.',
  'product.pdf.f4': 'Formulieren: bestaande velden invullen of eigen velden maken en bewerken.',
  'product.pdf.f5':
    'Digitale handtekeningen: onderteken met je systeemcertificaat (inclusief gekwalificeerde zegels) en vraag handtekeningen aan binnen of buiten je organisatie.',
  'product.pdf.f6':
    'Paneel voor handtekeningcontrole met optionele OCSP/CRL-intrekkingscontrole en ondersteuning voor de EU-vertrouwenslijst.',
  'product.pdf.f7':
    'Permanent zwartlakken: wat je markeert verdwijnt uit het bestand zelf, niet alleen uit beeld.',
  'product.pdf.f8':
    "Visuele paginabeheerder: samenvoegen, splitsen in bestanden, uitnemen, verwijderen, herschikken, draaien, tussenvoegen, dubbele pagina's splitsen, meerdere per vel en boekje.",
  'product.pdf.f9':
    'Visueel bijsnijden of witte marges automatisch wegsnijden, paginanummering (ook Bates), kop- en voetteksten, watermerken, achtergronden en bewerkbare metadata.',
  'product.pdf.f10':
    "Twee pdf's naast elkaar vergelijken en geselecteerde pagina's gericht afdrukken.",
  'product.pdf.f11':
    "OCR-tekstlaag om gescande pdf's doorzoekbaar te maken (wanneer je organisatie Sytue AI inschakelt).",
  'product.pdf.f12': 'Documenten met wachtwoordbeveiliging en verfijnde rechten.',
  'product.pdf.f13': 'Voorlezen met stembediening en recente bewerkingen ongedaan maken.',
  'product.pdf.f14':
    "Volledige ondersteuning op het apparaat voor pdf's in je versleutelde Drive-kluis: beveiligen, zwartlakken, ondertekenen, vergelijken en certificeren zonder dat ze je apparaat verlaten.",
  'product.calendar.f1':
    'Maand-, week-, 2-tot-6-daagse, dag- en agendaweergave, met afspraakstippen in de minikalender, “Vandaag”, 12/24-uursnotatie, instelbare eerste weekdag en automatische live verversing.',
  'product.calendar.f2': 'Tweede tijdzone naast je hoofdschema weergegeven.',
  'product.calendar.f3':
    'Flexibele herhaling (dagelijks, wekelijks, maandelijks elke N of op positie in de maand); bewerk alleen deze, deze en volgende, of alle.',
  'product.calendar.f4':
    "Herinneringen per afspraak met uitstellen, directe knop “Deelnemen aan vergadering” en native systeemmeldingen die ook afgaan als de app gesloten is (ook bij gedeelde agenda's).",
  'product.calendar.f5':
    'Uitnodigingen met antwoorden (ik ga, misschien, nee), meerdere deelnemers plakken met aanvullen uit Contacts en geweigerde afspraken verbergen.',
  'product.calendar.f6':
    '“Tijd zoeken” die vrij is voor alle deelnemers, beschikbaar/bezet-status, conflictwaarschuwingen en deelbare beschikbaarheid.',
  'product.calendar.f7': 'Te reserveren ruimtes en middelen met realtime beschikbaarheid.',
  'product.calendar.f8':
    "Gedeelde agenda's met rechten, agendasets, standaardagenda en agenda's die anderen met je delen.",
  'product.calendar.f9':
    "Abonneren op externe agenda's (ICS), .ics-bestanden importeren, meerdere kleurgecodeerde agenda's en aparte kleuren per afspraak.",
  'product.calendar.f10':
    'Afspraaksjablonen, snel aanmaken, snelle duurkeuzes, klikbare links en afspraken rechtstreeks vanuit Mail of Notepads maken.',
  'product.calendar.f11':
    'Dupliceer een afspraak of kopieer die naar een andere dag of agenda, en exporteer als .ics of naar je systeemagenda.',
  'product.calendar.f12': 'Druk je agenda af of sla die op als pdf.',
  'product.calendar.f13': 'Werkt met elke CalDAV-client: Apple Calendar, Thunderbird en meer.',
  'product.calendar.f14': 'Offline wachtrij en native agendawidgets op desktop en mobiel.',
  'product.contacts.f1':
    'Adresboeken, waaronder de gedeelde directory van je organisatie en groeperen per organisatie.',
  'product.contacts.f2':
    'Een volledige kaart: telefoonnummers, e-mails, adressen, organisatie, verjaardag, jubilea, snelle notities met datum, relaties en foto.',
  'product.contacts.f3':
    "Paneel met recente interacties: je laatste e-mails en Calendar-afspraken met die persoon, plus collega's uit dezelfde organisatie.",
  'product.contacts.f4':
    'Labels (direct aan te maken bij het taggen), favorieten en recent bekeken contacten.',
  'product.contacts.f5':
    'Dubbele contacten opsporen en samenvoegen zonder gegevensverlies, waarschuwing bij aanmaken als iemand al bestaat en filter voor onvolledige kaarten.',
  'product.contacts.f6':
    'vCard en CSV importeren en exporteren; dupliceren, kaart of link kopiëren, delen per e-mail of één contact exporteren.',
  'product.contacts.f7':
    'Bulkacties: e-mails kopiëren, telefoonnummers bekijken of een vergadering plannen voor een selectie, plus prullenbak met volledig herstel.',
  'product.contacts.f8':
    'Direct zoeken met operatoren, sorteren op achternaam en automatisch aanvullen tijdens het typen in Mail en Calendar.',
  'product.contacts.f9': 'Werkt met elke CardDAV-client.',
  'product.contacts.f10':
    'Aankomende verjaardagen en jubilea uit je adresboek, met één klik toe te voegen aan Calendar.',
  'product.contacts.f11':
    'Start een vergadering, stuur een sms of kopieer een e-mailadres zonder de kaart te verlaten.',
  'product.contacts.f12': 'Klikbare relaties die de gekoppelde contactkaart direct openen.',
  'product.contacts.f13':
    'Offline beschikbaar op desktop en mobiel, met optionele synchronisatie met Sytue.',
  'product.notes.f1':
    'Geneste notitieboeken met pictogram, kleur, favorieten en archief; vier weergaven: vrij canvas, kolommen, lijst en labelbord.',
  'product.notes.f2':
    'Dagboek met dag-, week- en maandweergave, “Op deze dag” uit eerdere jaren, ingebouwde Calendar-agenda en snelle invoersyntaxis.',
  'product.notes.f3':
    'Gebundeld Takenoverzicht over alle notitieboeken (open, voltooid, geannuleerd, uitstellen, meenemen met subtaken) en herhalende herinneringen die ook afgaan als de app gesloten is.',
  'product.notes.f4':
    "Blokkeneditor met “/”- en “+”-menu's: callouts, inklapbare secties, statusbadges, beslissingen, datums, kolommen, code met syntaxiskleuring, afbeeldingen en bestanden.",
  'product.notes.f5':
    'Uit de hand tekenen in elke notitie met Apple Pencil, S Pen en andere stylussen (druk, gum en dubbeltik), netjes opgeslagen als PNG met bewerkbare lijnen.',
  'product.notes.f6':
    'Twaalf soorten notities: tekst, taken, links, kleur, afbeelding en live verwijzingen naar Drive, Docus, Calendar, Rooms en andere notities.',
  'product.notes.f7':
    'Wiki-notitielinks met “[[”, “@”-vermeldingen, terugverwijzingen, inline Markdown, snel rekenen met “=”, emojikiezer (“:”) en sleepgrepen om blokken te herschikken of om te zetten.',
  'product.notes.f8':
    'Sorteerbare tabellen met koprijen, totalen, samengevoegde cellen en CSV kopiëren/plakken, plus selectievakjes die je zonder de editor te openen kunt aanvinken.',
  'product.notes.f9':
    'Geconcentreerd schrijven: leesbreedte, focusmodus, woorddoel, inhoudsopgave, leestijd, zoeken en vervangen in een notitie of notitieboek en eigen sjablonen.',
  'product.notes.f10':
    'Notitiehulpmiddelen: notities samenvoegen, splitsen op koppen, selectievakjes omzetten naar taken, versies vergelijken, notities beveiligen en kopiëren als Markdown.',
  'product.notes.f11':
    'Zichtbaarheid per notitieboek: privé, persoonlijk, organisatie of openbare link.',
  'product.notes.f12':
    'End-to-end-versleuteling voor gevoelige notitieboeken, naadloos ontgrendeld met Sytue ID, plus vergrendeling bij inactiviteit: Sytue kan ze niet lezen.',
  'product.notes.f13':
    'Jij bepaalt welke notitieboeken in de zoekfunctie van de suite komen, met filters en recente zoekopdrachten.',
  'product.notes.f14':
    'Exporteer een heel notitieboek of één notitie naar HTML, PDF, Markdown en meer; importeer back-ups.',
  'product.notes.f15':
    'Deel een notitie naar een Rooms-kanaal, sleep of plak om notities te maken en verplaats of dupliceer notitieboeken.',
  'product.notes.f16': 'Volledige offline invoerwachtrij en geopende notitieboeken offline lezen.',
  'product.photos.tagline':
    "Je foto's en een complete niet-destructieve afbeeldingseditor, zonder Europa te verlaten.",
  'product.photos.standard':
    'Originelen in Sytue Drive; uniforme bewerkingsengine in browser en native apps',
  'product.photos.p1':
    'Tijdlijn per dag, maand of jaar, albums, zij-aan-zij vergelijken en end-to-end versleutelde galerij.',
  'product.photos.p2':
    'Niet-destructieve lagen, groepen, maskers, overvloeimodi, laageffecten, aanpassingen en live filters.',
  'product.photos.p3':
    'Volledige retouche, Vloeibaar maken, schilderen met eigen en ABR-penselen, gaasvervorming, 360°-projectie en vectorpen.',
  'product.photos.p4':
    'Elke bewerking is een recept: het origineel in Drive blijft onaangeroerd, met vertakte geschiedenis en snapshots.',
  'product.photos.f1':
    "Tijdlijn per dag, maand of jaar met datumkeuze, uitgevulde weergave, meervoudige selectie, herinneringen, duplicatenzoeker en 2 tot 10 foto's naast elkaar vergelijken.",
  'product.photos.f2':
    'Albums (maken, hernoemen, vastpinnen, zoeken, sorteren, omslag), volledig-schermviewer met instelbare diavoorstelling, optionele AI-alt-tekst en albumsuggesties, en prullenbak met herstel.',
  'product.photos.f3':
    "Originelen staan in je Sytue Drive, EXIF-gegevens worden lokaal gelezen, end-to-end versleutelde foto's en albums werken naadloos en export draait op volledige resolutie.",
  'product.photos.f4':
    'Niet-destructieve receptengine eenmalig gecompileerd in Go voor identieke pixels in de browser, native desktop- en mobiele apps en serverexport op volledige resolutie.',
  'product.photos.f5':
    'Volledige lagenstapel: geneste groepen, uitknipmaskers, dekking, alle overvloeimodi, toonbereiken, vergrendelen, koppelen, kleurlabels, zoeken, isoleren, laagstatussen en 10 laageffecten.',
  'product.photos.f6':
    'Plaats een andere galerijfoto als laag met eigen bewerking: verplaatsen, schalen, schuintrekken, draaien, spiegelen, herhalen als patroon, gebruiken als vulling of als verplaatsingskaart.',
  'product.photos.f7':
    'Volledige selecties: kaders, vrije/veelhoek-/magnetische lasso, toverstaf, selectiepenseel, lokale onderwerp- en objectselectie, op kleur, licht, kanaal of laag, verfijnpenseel, opslaan en exporteren.',
  'product.photos.f8':
    'Niet-destructieve maskers: penseel, meerpuntsverlopen, helderheid, kleur, kanaal, frequentieband, laagvorm en samengestelde maskers — verplaatsbaar, draaibaar en verfijnbaar.',
  'product.photos.f9':
    "Licht- en kleuraanpassingen: belichting, niveaus, curven, HSL per kleur, herkleuren, kanaalmixer, selectieve kleur, verlooptoewijzing, split-toning, grijspunt, lenscorrectie, normaalkaart, voorinstellingen en 3D-LUT's (.cube, .3dl, .csp, .look).",
  'product.photos.f10':
    'Live filters: Gaussiaans, mediaan, bilateraal, punt- en scherptediepte-vervagen, verscherpen, detail en ruis, stof en krassen, spectrale patroonverwijdering, belichting, reliëf, halftoon, vervormen, Voronoi, verplaatsen en eigen formules.',
  'product.photos.f11':
    'Volledige retouche: lokaal inhoudsgericht vullen, vlekken verwijderen, repareren, klonen en retoucheren (met schaal, draaien, spiegelen of bron uit andere foto), uitsmeren, tegenhouden/doordrukken op toon, rode ogen, retouchelagen en frequentiescheiding.',
  'product.photos.f12':
    'Vloeibaar maken op gaas: duwen, opbollen, samentrekken, draaien, turbulentie, klonen, herstellen en gebieden bevriezen met instelbare sterkte en penseelprofiel.',
  'product.photos.f13':
    'Schilderlagen met 32 ingebouwde penselen, pixelpenseel, licht- of pigmentmengpenseel, kleurvervanging, vulemmer, achtergrond- en kleurgum, herstelpenseel, symmetrie, stabilisator en dubbele kleuren.',
  'product.photos.f14':
    'Eigen penseeleditor en categorieën: maak penselen vanaf nul, een afbeelding of selectie, importeer/exporteer .abr-sets en teken met druk, gum en dubbeltik op Apple Pencil, S Pen en stylussen.',
  'product.photos.f15':
    'Afbeeldingsgrootte (7 herschalingsalgoritmen, incl. pixel-art xBR en EPX, met DPI) en canvasgrootte; bijsnijden op exact formaat, verhouding, selectie of buiten het kader met hulplijnen, bijgesneden deel tonen en rechttrekken langs een lijn.',
  'product.photos.f16':
    "Niet-destructieve geometrielagen: Bézier-gaasvervorming, enkel- en dubbelvlaks perspectief, ankerpunten en live projectie om schuine vlakken of 360°-foto's recht van voren te bewerken.",
  'product.photos.f17':
    '25 parametrische vectorvormen met bewerkbare maten, live QR-codes, effen en verloopvullingen en -lijnen, streepjes, uiteinden, pijlpunten, drukprofielen en tekstblokken.',
  'product.photos.f18':
    'Pen-tool en Bézier-knooppunten bewerken (scherp, vloeiend en automatisch), plus niet-destructieve samengestelde vormen en booleaanse bewerkingen (optellen, aftrekken, doorsnede, uitsluiten, delen en samenvoegen).',
  'product.photos.f19':
    'Linialen (met echte schaal), hulplijnen, kolommen, marges, standaard- en isometrische rasters, universeel uitlijnen, afstand/hoek/oppervlakte meten, aanwijzerinfo, kleurmonsters en live scopes (histogram, golfvorm, parade, vectorscoop, spectrale dichtheid).',
  'product.photos.f20':
    'Vloeiend zoomen, pannen en canvasdraaien met loep, navigator, opgeslagen weergaven, tweede weergave, pixelraster en voor/na-gordijn, plus vertakte geschiedenisboom (optioneel bij de foto bewaard) en snapshots.',
  'product.rooms.f1':
    'Openbare en privékanalen in categorieën, directe berichten, groepen en gesprekken tussen organisaties via globale @gebruikersnaam.',
  'product.rooms.f2':
    'End-to-end versleutelde berichten op apparaten via Matrix, automatisch ontgrendeld met Sytue ID, met automatisch sleutelherstel en offline lezen tijdens opnieuw verbinden.',
  'product.rooms.f3':
    'Gespreksdraden, reacties, citaten, vermeldingen, vastgezette en opgeslagen berichten, opgeslagen antwoorden, concepten, herinneringen, meervoudige selectie en verwijderen ongedaan maken.',
  'product.rooms.f4':
    "Opmaak met een “Aa”-balk en sneltoetsen: vet, cursief, code, citaten, lijsten, #kanaallinks en URL's.",
  'product.rooms.f5':
    "Bijlagen, afbeeldingen met zoomviewer, GIF's en eigen emoji; deel bestanden uit Drive of sla versleutelde bijlagen rechtstreeks op in Drive.",
  'product.rooms.f6':
    'Spraakberichten, gepland verzenden, prioriteit, leesbevestiging, “gezien door” en inklapbare lange berichten.',
  'product.rooms.f7': 'Slash-opdrachten en kaarten: peilingen en toewijsbare taken.',
  'product.rooms.f8':
    'Videogesprekken in het kanaal: camera, scherm, hand opsteken, chat, opnemen, push-to-talk, waarschuwing bij gedempte microfoon, sneltoetsen en gespreksduur.',
  'product.rooms.f9':
    'Geplande vergaderingen, uitnodigingslinks en externe koppelingen (waaronder Google Meet-links).',
  'product.rooms.f10': 'Bots, webhooks en integraties met andere tools.',
  'product.rooms.f11':
    'Persoonskaarten (status, e-mail, lokale tijd, bericht, bellen), aanwezigheid, aangepaste status, meldingen per kanaal, verborgen voorbeelden en geluidsinstellingen per apparaat.',
  'product.rooms.f12':
    'Filter voor alleen ongelezen kanalen, aparte weergave Vermeldingen en rechtstreeks naar een datum springen.',
  'product.rooms.f13': 'Zoeken in de geschiedenis en vanuit de hele suite.',
  'product.rooms.f14':
    'Realtime via WebSocket, met snel opnieuw verbinden en zonder verloren berichten.',
  'product.rooms.f15':
    'Snel van kanaal wisselen met Ctrl+G, alles als gelezen markeren en sneltoetsen met “?”.',
  'product.rooms.f16': 'Volledige native desktop- en mobiele apps met systeemmeldingen.',
  'product.cast.tagline':
    'Je video’s en je livestreams, op aanvraag en in realtime, zonder Europa te verlaten.',
  'product.cast.standard': 'HLS-weergave in de browser; RTMP-invoer vanuit elke uitzendsoftware',
  'product.cast.p1': 'Upload een video, kies transcodeerkwaliteiten en zet om naar 8 formaten.',
  'product.cast.p2':
    'Ga live vanuit uitzendsoftware, browser of app — of neem offline op en knip bij.',
  'product.cast.p3':
    'Vier zichtbaarheidsniveaus: openbaar, verborgen, organisatie of specifieke personen.',
  'product.cast.p4':
    'Hoofdstukken, ondertiteling, notities met tijdstempel, livechat en gemodereerde reacties.',
  'product.cast.f1':
    "Upload video's tot 8 GiB met wachtrij en voortgang, kies transcodeerkwaliteiten en opslagschatting terwijl het origineel behouden blijft.",
  'product.cast.f2':
    "Download het origineel of zet video's om naar MP4, WebM, MOV, MKV, GIF, MP3, M4A of Opus.",
  'product.cast.f3':
    'Adaptieve weergave die kwaliteit, volume en snelheid (0,5× tot 2×) onthoudt, beeld-in-beeld, bioscoopmodus, slaaptimer en eigen ondertiteling.',
  'product.cast.f4':
    'Hoofdstukken op de tijdbalk, klikbare tijdstempels, beeld voor beeld stappen, segment herhalen, frame opslaan of kopiëren en delen vanaf een tijdstip.',
  'product.cast.f5':
    'Livestreamen vanuit uitzendsoftware via RTMP, met een persoonlijke streamsleutel die je altijd kunt vernieuwen.',
  'product.cast.f6':
    'Ga live vanuit browser of app met camera-/microfoonkeuze en niveaumeter, of neem op zonder live te gaan en knip bij vóór publicatie.',
  'product.cast.f7':
    "Schermdelen in ondersteunde browsers, desktopsystemen en Android; opnames van livestreams worden vanzelf video's op aanvraag.",
  'product.cast.f8': 'Een openbare voorpagina en een indexeerbaar kanaal per organisatie.',
  'product.cast.f9':
    "Verborgen links, video's alleen voor de organisatie of toegang voor specifieke personen via @gebruikersnaam.",
  'product.cast.f10':
    'Livechat en reacties in threads met tijdstempel (doorzoekbaar en sorteerbaar), gemodereerd door de eigenaar en organisatiebeheerders.',
  'product.cast.f11':
    'Persoonlijke bibliotheek: verder kijken, lijst “Later bekijken”, privénotities met tijdstempel, hoofdstukeditor en videobeheer in bulk.',
  'product.cast.f12': "Aanpasbare insluitbare speler en oEmbed voor openbare en verborgen video's.",
  'product.cast.f13': 'Opslag telt mee in je quotum van Sytue Drive; alles in de Europese Unie.',
  'product.cast.f14':
    '“Uploaden naar Cast” vanuit Sytue Drive: een kopie van de video gaat naar Cast en het bestand blijft in Drive.',
  'product.pages.tagline':
    'De website van je bedrijf en zijn webwinkel, ontworpen in een visuele editor en gepubliceerd zonder Europa te verlaten.',
  'product.pages.standard':
    'Statische, toegankelijke HTML en CSS zonder cookies van derden; export naar Astro',
  'product.pages.p1':
    'Een visuele editor met frames die zich vanzelf aanpassen aan desktop, tablet en mobiel.',
  'product.pages.p2':
    "Meer dan 140 sjablonen per sector, met echte teksten en foto's uit het publieke domein.",
  'product.pages.p3':
    'Een webwinkel met catalogus, winkelwagen en betaling op de rekening van je bedrijf.',
  'product.pages.p4':
    'Je eigen domein met automatisch certificaat, of een adres op sites.sytue.eu.',
  'product.pages.f1':
    'Visuele editor met frames, automatische indeling, herbruikbare componenten en kant-en-klare secties.',
  'product.pages.f2': 'Drie breekpunten (desktop, tablet en mobiel), elk met eigen aanpassingen.',
  'product.pages.f3': 'Bezoekersanalyse zonder cookies, in het dashboard van de site.',
  'product.pages.f4':
    'Meertalige websites met adressen per taal, hreflang en vertaling met hulp van Sytue AI.',
  'product.pages.f5':
    'Afbeeldingen van je computer, uit Sytue Drive of Sytue Photos, met alt-tekst waar bij het invoegen om wordt gevraagd.',
  'product.pages.f6':
    'Webwinkel met varianten, voorraad, btw per product en betaling via Mollie, Adyen, Redsys of Stripe.',
  'product.pages.f7':
    'Bestellingen met een vereenvoudigde factuur van Sytue ERP en herroeping rechtstreeks vanaf de website zelf.',
  'product.pages.f8':
    'Formulieren met toestemming, een berichteninbox en meldingen aan mensen in je organisatie.',
  'product.pages.f9':
    'Benoemde versies, een voorvertoning achter een geheime link en terugdraaien naar elke eerdere publicatie.',
  'product.pages.f10':
    'Code-export naar Astro, React, Next.js en native apps, en catalogusexport naar Shopify, WooCommerce en andere platforms.',
  'product.pages.f11':
    'Sluit live alleen-lezentabellen rechtstreeks uit Sytue Dashboards in met intrekbare verbindingstokens.',
  'product.bases.tagline':
    'Externe gegevens, gekoppelde tabellen en interactieve rapporten, met rechten en een volledig wijzigingslogboek.',
  'product.bases.standard':
    'Open SQL-, CSV- en JSON-connectors; schema en relaties bewaakt door de database zelf',
  'product.bases.p1':
    'Interactieve rapporten op een 16:9-canvas: grafieken, kaarten, tabellen, matrices, slicers en kruisfiltering.',
  'product.bases.p2':
    "Voed tabellen vanuit PostgreSQL, MySQL, MariaDB, SQL Server of REST API's, met handmatig of gepland vernieuwen.",
  'product.bases.p3':
    'Klanten, bestellingen of voorraad in gekoppelde tabellen met berekende velden, weergaven, formulieren en gebruikersscripts.',
  'product.bases.p4':
    'Rechten op basis van rollen, volledig wijzigingsspoor en open export — je gegevens blijven in de EU.',
  'product.bases.f1':
    'Tabellen met getypeerde velden (tekst, getal, datum, selectievakje, enkele/meerdere keuzes, bijlage, beoordeling) en berekende formulevelden.',
  'product.bases.f2':
    'Relaties tussen tabellen: koppel een bestelling aan haar klant en de database laat de koppeling niet verbreken.',
  'product.bases.f3':
    "Interactieve rapporten met meerdere pagina's op een 16:9-sleepcanvas: kolom-, staaf-, lijn-, vlak-, cirkel-, ring- en spreidingsgrafieken, KPI-kaarten, tabellen, matrices, slicers en tekst.",
  'product.bases.f4':
    'Aggregaties op de server over de hele tabel met kruisfiltering: klik op een staaf of segment om de rest van het rapport te filteren.',
  'product.bases.f5':
    "Externe gegevensbronnen: voed alleen-lezentabellen vanuit PostgreSQL, MySQL, MariaDB, SQL Server of REST API's, met voorbeeld en handmatig of gepland vernieuwen.",
  'product.bases.f6':
    'Opgeslagen weergaven in raster-, bord-, galerie- en grafiekindeling, met meervoudig sorteren, relatieve datumfilters, inklapbare groepen, rijkleuren en kolomtotalen.',
  'product.bases.f7':
    'Openbare formulieren met verplichte velden om records te verzamelen, en geïsoleerde gebruikersscripts om werk op je tabellen te automatiseren.',
  'product.bases.f8':
    'Met toetsenbord bewerkbaar raster met bulkacties over rijen, celbereiken kopiëren/vullen, ongedaan maken/opnieuw en opmerkingen met antwoorden per record.',
  'product.bases.f9':
    'Alleen-lezenverbindingen met intrekbare tokens om tabellen en weergaven rechtstreeks vanuit Sytue Calcus en Sytue Webs te bevragen.',
  'product.bases.f10':
    'Rechten per database en per tabel: eigenaar, bewerker, reageerder en lezer.',
  'product.bases.f11':
    'Databasesjablonen, tabellen dupliceren, CSV importeren of aanvullen met kolomkoppeling en exporteren naar CSV of JSON.',
  'product.bases.f12': 'Auditspoor van elke wijziging: wie, welk record en veld, voor en na.',
  'product.cloud.f12': 'Gebruik, kosten en Europese facturering in dezelfde console.',
  'product.cloud.f11': 'Leden, API-tokens en een exporteerbare auditlog.',
  'product.cloud.f10': 'Privacyvriendelijke webanalyse, zonder cookies.',
  'product.cloud.f9': 'Geplande taken en projectsjablonen.',
  'product.cloud.f8': 'Een terminal in de container; de service herstarten of pauzeren.',
  'product.cloud.f7': 'Live logs, metrics en monitoring met waarschuwingen.',
  'product.cloud.f6': 'Omgevingsvariabelen en geheimen per omgeving.',
  'product.cloud.f5': 'Eigen domeinen met automatische TLS; redirects en headers.',
  'product.cloud.f4': 'S3-opslag en beheerde functies.',
  'product.cloud.f3': 'Postgres-databases met automatische REST API en SQL-editor.',
  'product.cloud.f2':
    'Een preview voor elke PR en met één klik terug naar elke eerdere deployment.',
  'product.cloud.f1':
    'Projecten vanuit je repository (GitHub, GitLab of je eigen Git) met een deployment bij elke push.',
  'product.console.f1':
    'Een dashboard met de staat van de organisatie en wat vandaag aandacht verdient.',
  'product.console.f2':
    'Gebruikers: onboarding, schorsen, wachtwoord en MFA resetten, sessies, aliassen en postvak.',
  'product.console.f3':
    'Statische groepen en dynamische groepen op basis van regels; rollen met rechten.',
  'product.console.f4': 'Bevoorrechte toegang (PIM): tijdelijke activering met goedkeuring.',
  'product.console.f5':
    'SSO met SAML- of OIDC-providers, met verbindingstest; provisioning via SCIM.',
  'product.console.f6':
    'Regels voor voorwaardelijke toegang en een overzicht van vertrouwde apparaten.',
  'product.console.f7':
    'Integraties: OIDC-clients, SAML en koppelingen met derden; vervanging van producten.',
  'product.console.f8': 'Inhoud overzetten: migratie van andere providers.',
  'product.console.f9':
    'Documenteditor, Rooms-kanalen, regels voor Rooms tussen organisaties en beleid voor externe handtekeningverzoeken.',
  'product.console.f10':
    'Governance: juridische bewaarplichten, gevoeligheidslabels, AVG-privacy- en DSR-register, inhoudsmoderatie en wachtwoordbeleid.',
  'product.console.f11': 'Toegangsbeheer per module van Sytue ERP voor je hele organisatie.',
  'product.console.f12': 'Auditlog met CSV-export en doorsturen naar je SIEM; servicelogs.',
  'product.console.f13': 'Je eigen domein en merk: organisatielogo, accentkleur en e-maildomein.',
  'product.console.f14':
    'Beoordeling van effectieve toegang, offboarding-workflows en bulkbeheer van accounts.',
  'product.id.f1':
    'Eenmalige aanmelding (OpenID Connect en OAuth 2.0 met PKCE) voor de suite en je apps.',
  'product.id.f2':
    'Inloggen ontgrendelt de post-kwantumversleutelde kluis in Drive, Mail, Photos, Notepads en Rooms — je sleutel verlaat je apparaat nooit leesbaar.',
  'product.id.f3': 'Passkeys (WebAuthn) en TOTP-MFA met herstelcodes.',
  'product.id.f4':
    'Inloggen met e-mail, globale @gebruikersnaam of geverifieerd mobiel nummer, en je persoonlijke adres wijzigen terwijl het oude als alias gereserveerd blijft.',
  'product.id.f5': 'App-wachtwoorden voor IMAP en clients die geen OIDC ondersteunen.',
  'product.id.f6': 'Sessies en apparaten: trek er één in of alle andere.',
  'product.id.f7': 'SAML-federatie met je IdP, en Sytue als SAML-IdP voor andere apps.',
  'product.id.f8': 'Provisioning via SCIM vanuit je directory.',
  'product.id.f9': 'Uitnodigingen, e-mail- en sms-verificatie, en wachtwoordherstel.',
  'product.id.f10': 'Een profiel voor iPhone en Mac (.mobileconfig) met één tik.',
  'product.id.f11': 'Wachtwoordbeleid en toegangsregels die de organisatie instelt.',
  'product.id.f12':
    'Zelfservice-AVG-gegevensexport, zelfservice-accountverwijdering met 30 dagen bedenktijd, dynamische clientregistratie (DCR) en standaard discovery.',
  'product.erp.f1': 'Vierentwintig modules en zesendertig modellen in één service en één database.',
  'product.erp.f2':
    'De modelcatalogus is data: elke module legt zijn velden, statussen en lijstkolommen vast.',
  'product.erp.f3':
    'Een nieuwe module is één JSON-bestand — geen DDL, geen migratie en geen tabelvergrendeling.',
  'product.erp.f4':
    'Eén API voor alle zesendertig modellen en één interface met opgeslagen weergaven, Kanban-borden, agendaweergave en aangepaste kolommen.',
  'product.erp.f5':
    'Dubbel boekhouden met bedragen in hele centen; geen enkel getal met drijvende komma.',
  'product.erp.f6':
    'De database controleert de balans bij het vastleggen van de transactie, niet de applicatiecode.',
  'product.erp.f7':
    'Afgesloten boekingen zijn onveranderlijk: ze kunnen niet worden bewerkt, verwijderd of met nieuwe regels uitgebreid, met afsluiting van boekhoudperioden.',
  'product.erp.f8':
    'Eén document, één boeking: een nieuwe poging of twee open tabbladen kunnen de omzet niet verdubbelen.',
  'product.erp.f9':
    "Spaanse en Europese facturatie: manipulatiebestendige VERI*FACTU-keten, Facturae- en UBL-e-facturen, creditnota's, pdf-generatie en verzending per e-mail.",
  'product.erp.f10':
    'Debiteuren, crediteuren en rapporten: ouderdomsanalyse, betalingsherinneringen in bulk, kasstroomprognose, Norma 43-bankimport, grootboek, proef- en saldibalans, winst-en-verliesrekening en balans.',
  'product.erp.f11':
    'Ingebouwd kassasysteem (POS): catalogus, winkelmand, barcodescanner, contant en kaart betalen, geparkeerde verkopen en kastelling bij sluiting.',
  'product.erp.f12':
    'Rechten per module en actie, goedkeuringsstromen, externe connectors (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards en optionele Sytue AI met bevestiging.',
  'product.erp.f13':
    'Gedeelde labels zijn er in alle 26 talen, en een onvertaald veld verhindert dat de service start.',
  'product.erp.f14':
    'Lijsten op indexen: de eerste pagina van twintigduizend rijen komt in minder dan een milliseconde.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Downloads — Sytue One voor desktop en mobiel',
  'meta.downloads.description':
    'Native Sytue One-apps voor macOS, Windows, Linux, iOS en Android. De hele suite op je apparaat, met de integraties van elk systeem.',
  'downloads.overline': 'Apps',
  'downloads.h1': 'Sytue One op je apparaat',
  'downloads.intro':
    'Echte desktop- en mobiele apps: ze worden geïnstalleerd, werken 100% offline zonder account (verbinden met Sytue is optioneel, met begeleide upload van lokale gegevens), sturen meldingen via je systeem en openen bestanden rechtstreeks vanaf je apparaat.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'Native applicaties die direct op je grafische kaart tekenen — geen ingebedde browser, snelle start, ondertekende automatische updates, interactieve systeemwidgets en volledig offline gebruik.',
  'downloads.apps.title': 'Alleen wat je nodig hebt',
  'downloads.apps.body':
    'Sytue One omvat de hele werkdag. Wil je alleen de drive, dan is Sytue Drive los te installeren.',
  'downloads.includes': 'Bevat:',
  'downloads.mobile.title': 'Mobiel',
  'downloads.mobile.body':
    'Native apps voor iOS en Android met offlinemodus, interactieve startschermwidgets, systeemmeldingen, ondersteuning voor Apple Pencil en S Pen en adaptieve indelingen voor tablets en vouwtelefoons.',
  'downloads.selfhost.title': 'Heeft je organisatie een eigen domein?',
  'downloads.selfhost.body':
    'De native apps maken verbinding met sytue.eu. Heeft je organisatie een eigen installatie, log dan in de browser in op haar domein: de suite werkt op het web precies hetzelfde.',
  'downloads.yourSystem': 'Je systeem',
  'downloads.signInToGet': 'Log in om te downloaden',
  'downloads.direct': 'Download {format}',
  'downloads.checksums': 'SHA-256-controlesommen verifiëren',
  'downloads.store': 'Bekijk in {format}',
  'downloads.soon': 'Binnenkort in {format}',
  'downloads.browser.text':
    'Liever de browser? De hele suite werkt precies zo op het web, zonder iets te installeren:',
  'downloads.browser.link': 'open Sytue One',
  'platform.macos.req': 'macOS 11 of hoger · Apple Silicon en Intel',
  'platform.windows.req': 'Windows 10 of hoger · 64-bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bit',
  'platform.ios.req': 'iOS 14 of hoger',
  'platform.android.req': 'Android 6.0 of hoger',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Elke app in de suite is onze eigen dienst, gebouwd op open, gepubliceerde protocollen.',
  'footer.products': 'Producten',
  'footer.resources': 'Bronnen',
  'footer.legal': 'Juridisch',
  'footer.suite': 'De suite',
  'footer.downloads': 'Download de apps',
  'footer.sales': 'Neem contact op met sales',
  'footer.privacy': 'Privacy en AVG',
  'footer.accessibility': 'Toegankelijkheid',
  'footer.openSource': 'Open source',
  'footer.legalNotice': 'Juridische kennisgeving',
  'footer.terms': 'Voorwaarden',
  'footer.copyright':
    '© {year} Sytue · Gegevens gehost in de EU (Scaleway fr-par / nl-ams · eigen zone in Madrid).',
  'footer.privacyNotice':
    'We verkopen je gegevens niet en delen ze niet met derden. We gebruiken ze niet om je te profileren, voor advertenties of om onze of andermans diensten te trainen of te verbeteren. Ze worden versleuteld tijdens verzending en opslag, en verlaten onze Europese infrastructuur alleen waar dat strikt nodig is om je te factureren, om je een melding te sturen als de app gesloten is (de pushdienst ziet alleen je apparaat en het tijdstip, nooit de inhoud) en in de integraties die je inschakelt, waarbij de derde partij je om toestemming vraagt voor de gegevens die ze gebruikt.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Pagina niet gevonden — Sytue One',
  'notFound.overline': 'Fout 404',
  'notFound.title': 'We konden deze pagina niet vinden',
  'notFound.body':
    'De link is misschien veranderd. Ga terug naar de startpagina of ontdek de suite.',
  'notFound.home': 'Terug naar home',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Juridische kennisgeving — Sytue One',
  'meta.legal.description':
    'Identificatiegegevens van de eigenaar van www.sytue.eu en van de dienst Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Juridische kennisgeving',
  'aviso.intro':
    'Overeenkomstig artikel 10 van de Spaanse wet 34/2002 van 11 juli betreffende diensten van de informatiemaatschappij en elektronische handel (LSSI) zijn dit de identificatiegegevens van de eigenaar van deze website en van de dienst Sytue One.',
  'aviso.review.body':
    'De registergegevens in deze kennisgeving zijn gecontroleerd in het handelsregister. De rest van de tekst wordt juridisch nagekeken en de formulering kan veranderen zonder dat verandert wat ze beschrijft.',
  'aviso.owner.title': 'Eigenaar',
  'aviso.owner.name': 'Handelsnaam',
  'aviso.owner.form': 'Rechtsvorm',
  'aviso.owner.formValue':
    'Besloten vennootschap met één aandeelhouder (sociedad limitada unipersonal) naar Spaans recht',
  'aviso.owner.nif': 'Fiscaal nummer (NIF)',
  'aviso.owner.address': 'Statutaire zetel',
  'aviso.owner.registry': 'Inschrijving',
  'aviso.owner.registryValue':
    'Handelsregister van Madrid (Registro Mercantil de Madrid), afdeling 8, blad M-887153, inschrijving 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Website',
  'aviso.scope.title': 'Doel',
  'aviso.scope.body':
    'Deze website presenteert de suite Sytue One en geeft toegang tot de apps ervan. Het gebruik van de dienst valt onder de Servicevoorwaarden, en de verwerking van persoonsgegevens onder het Privacybeleid, beide gelinkt in de voettekst van elke pagina.',
  'aviso.ip.title': 'Intellectuele en industriële eigendom',
  'aviso.ip.body':
    "De inhoud van deze site (teksten, ontwerp, code en de merken en logo's Sytue en Sytue One) is eigendom van Sytue Projects, S.L. of wordt onder licentie gebruikt. Productnamen van derden die als compatibiliteitsverwijzing worden getoond, zijn handelsmerken van hun eigenaars.",
  'aviso.liability.title': 'Aansprakelijkheid',
  'aviso.liability.body':
    'Sytue Projects, S.L. doet haar best om deze site beschikbaar en actueel te houden, zonder te garanderen dat er geen onderbrekingen of fouten optreden. Zij is niet verantwoordelijk voor de inhoud van sites van derden waarnaar wordt gelinkt.',
  'aviso.law.title': 'Toepasselijk recht',
  'aviso.law.body':
    'Op deze kennisgeving is Spaans recht van toepassing. Ben je consument, dan behoud je de rechten en de bevoegde rechter die het recht van je woonland in de Europese Unie je toekent.',
  'aviso.updated': 'Laatst bijgewerkt: september 2026.',
  'meta.accessibility.title': 'Toegankelijkheidsverklaring — Sytue One',
  'meta.accessibility.description':
    'Hoe toegankelijk de suite Sytue One en deze website zijn, wat we meten, wat nog tekortschiet en hoe je het ons laat weten.',
  'a11y.title': 'Toegankelijkheidsverklaring',
  'a11y.intro':
    'Sytue wil dat iedereen Sytue One en deze website kan gebruiken, welke hulptechnologie diegene ook gebruikt. Deze verklaring geldt voor www.sytue.eu en de webapps van de suite.',
  'a11y.standard.title': 'De norm waaraan we werken',
  'a11y.standard.body':
    'We ontwerpen en bouwen volgens WCAG 2.1 niveau AA, het niveau waarnaar de Europese norm EN 301 549 en de Europese toegankelijkheidswet (Richtlijn (EU) 2019/882) verwijzen.',
  'a11y.status.title': 'Nalevingsstatus',
  'a11y.status.body':
    'Gedeeltelijk conform: het grootste deel van de suite voldoet aan de norm, en de hieronder genoemde onderdelen voldoen er nog niet volledig aan. We hebben nog geen onafhankelijke audit laten uitvoeren.',
  'a11y.measures.title': 'Wat we doen om er te komen',
  'a11y.measures.design':
    "Eén ontwerpsysteem voor de hele suite: tekstkleuren met gecontroleerd contrast, een zichtbare focusrand op elk bedieningselement en toetsenbordbediening van menu's, dialoogvensters en lijsten.",
  'a11y.measures.ci':
    'Automatische toegankelijkheidsaudits (Lighthouse) draaien in de integratiepipeline bij elke wijziging van de openbare website.',
  'a11y.measures.system':
    'De interface volgt je systeeminstellingen: donker of licht thema, minder beweging en tekstgrootte, zonder vaste pixelmaten in formuliervelden.',
  'a11y.measures.text':
    'Elke afbeelding, elk pictogram en elke lege staat heeft een tekstalternatief, en elke pagina geeft haar taal aan zodat schermlezers die correct uitspreken.',
  'a11y.limits.title': 'Bekende beperkingen',
  'a11y.limits.body':
    "Het raster van spreadsheets, het diacanvas en annoteren van pdf's zijn complexe editors die nog werk nodig hebben om volledig met toetsenbord en schermlezer bedienbaar te zijn. Documenten en bestanden die gebruikers uploaden, worden getoond zoals ze zijn en door ons niet aangepast.",
  'a11y.feedback.title': 'Laat ons weten wat niet werkt',
  'a11y.feedback.body':
    'Is iets in de suite of op deze website moeilijk of onmogelijk voor je om te gebruiken? Schrijf ons, dan zoeken we het uit en komen we bij je terug:',
  'a11y.enforcement.title': 'Als je niet tevreden bent',
  'a11y.enforcement.body':
    'Heb je een drempel gemeld en ben je niet tevreden met ons antwoord, dan kun je contact opnemen met de autoriteit die in jouw land verantwoordelijk is voor toegankelijkheid op grond van de Europese toegankelijkheidswet.',
  'a11y.updated':
    'Deze verklaring is opgesteld in september 2026 en wordt herzien als de suite ingrijpend verandert.',
  'meta.openSource.title': 'Open source — Sytue One',
  'meta.openSource.description':
    'Sytue bouwt bijna alles vanaf nul, maar vindt niet opnieuw uit wat al goed werkt. De opensource-projecten waarop de suite steunt.',
  'oss.title': 'Open source',
  'oss.intro':
    'Sytue bouwt bijna alles vanaf nul: de mail, de editors, de agenda. Maar het vindt niet opnieuw uit wat al goed werkt. Dit zijn de opensource-projecten waarop sommige onderdelen van de suite steunen.',
  'oss.livekit.body': 'Realtime audio en video van gesprekken in Sytue Rooms draait op LiveKit.',
  'oss.postgres.body':
    'Elke dienst van de suite bewaart zijn gegevens in PostgreSQL, één database per organisatie.',
  'meta.privacy.title': 'Privacy en AVG — Sytue One',
  'meta.privacy.description':
    'Hoe Sytue One persoonsgegevens verwerkt: verwerkingsverantwoordelijke, gegevens, rechtsgronden, bewaring, verwerkers, beveiliging, internationale doorgiften en je rechten onder de AVG.',
  'legal.overline': 'Juridisch',
  'legal.updated': 'Laatst bijgewerkt: juli 2026.',
  'legal.review.title': 'Wordt juridisch nagekeken.',
  'privacy.title': 'Privacy en AVG',
  'privacy.review.body':
    'Dit beleid beschrijft precies hoe we vandaag gegevens verwerken. De concrete bewaartermijnen worden aangevuld in de definitieve versie, die ons juridische team nakijkt.',
  'privacy.controller.title': 'Verwerkingsverantwoordelijke',
  'privacy.controller.body':
    'Sytue Projects, S.L. (Spaans fiscaal nummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanje; ingeschreven in het handelsregister van Madrid, afdeling 8, blad M-887153) is als aanbieder van de suite Sytue One verwerkingsverantwoordelijke voor de gegevens van de accounts en organisaties van de dienst. Contact voor gegevensbescherming:',
  'privacy.data.title': 'Welke gegevens we verwerken',
  'privacy.data.account.label': 'Accountgegevens:',
  'privacy.data.account.body':
    'naam, e-mailadres en organisatie, beheerd door Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'De inhoud van je organisatie:',
  'privacy.data.content.body':
    'e-mail, bestanden, documenten, agenda en berichten die je organisatie in de suite host. Die inhoud is van je organisatie.',
  'privacy.data.technical.label': 'Technische bedrijfsgegevens:',
  'privacy.data.technical.body':
    'toegangslogs en verbindingsgegevens die nodig zijn voor beveiliging, het voorkomen van misbruik en het draaien van de dienst.',
  'privacy.data.note':
    'We verkopen geen gegevens en gebruiken ze niet voor reclame. De infrastructuur en opslag die Sytue beheert, bevinden zich in de Europese Unie (Scaleway, de regio’s fr-par en nl-ams, en een lokale zone in Madrid), met versleuteling tijdens overdracht (TLS 1.3) en opslag. Verbindingen met externe diensten sturen de gegevens waarvoor je toestemming geeft naar hun aanbieder, volgens de locatie en voorwaarden van die aanbieder.',
  'privacy.basis.title': 'Rechtsgrond',
  'privacy.basis.body':
    'De verwerking berust op de rechtsgronden van artikel 6 AVG: uitvoering van de dienstverleningsovereenkomst met je organisatie, ons gerechtvaardigd belang bij beveiliging en het voorkomen van misbruik, het voldoen aan wettelijke verplichtingen en, waar uitdrukkelijk gevraagd, je toestemming. De uitwerking per grondslag en per verwerking komt in de definitieve tekst.',
  'privacy.retention.title': 'Bewaring',
  'privacy.retention.body':
    'We bewaren accountgegevens en inhoud zolang je organisatie de dienst actief houdt. Wordt een account of organisatie opgeheven, dan worden de gegevens binnen een redelijke termijn verwijderd of geanonimiseerd, behalve wat we wettelijk moeten bewaren (bijvoorbeeld facturatie). Technische bedrijfslogs worden periodiek opgeschoond. De concrete termijnen per categorie staan in de definitieve versie. Meldingen over inhoud worden bewaard zolang ze open zijn en twaalf maanden na afhandeling verwijderd.',
  'privacy.processors.title': 'Verwerkers en subverwerkers',
  'privacy.processors.body':
    "Onze infrastructuurleverancier is Scaleway (regio's fr-par en nl-ams), die optreedt als verwerker en uitsluitend binnen de Europese Unie werkt; daarnaast beheren we een eigen zone in Madrid (Spanje) in eigen ruimtes. Voor abonnementsbetalingen maken we gebruik van Mollie B.V. (Nederland), dat alleen de gegevens verwerkt die voor de betaling nodig zijn. We gebruiken geen subverwerkers buiten de EER. De lijst met subverwerkers wordt gepubliceerd en actueel gehouden, met vooraankondiging van elke toevoeging.",
  'privacy.security.title': 'Beveiliging',
  'privacy.security.body':
    'We nemen technische en organisatorische maatregelen in lijn met de AVG: versleuteling tijdens transport (TLS 1.3) en in opslag, scheiding tussen organisaties (multi-tenant met beveiliging op rijniveau), sterke authenticatie (MFA/WebAuthn), logging van toegang en minimale rechten. Geen enkel systeem is onfeilbaar: raakt een datalek jou, dan melden we dat binnen de termijnen die de Verordening stelt.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'We gebruiken alleen technische cookies die nodig zijn voor eenmalige aanmelding en sessiebeveiliging. We gebruiken geen advertentie- of trackingcookies van derden, dus er is geen toestemmingsmuur voor tracking.',
  'privacy.transfers.title': 'Internationale doorgiften',
  'privacy.transfers.body':
    'De verwerking en hosting die Sytue beheert, vinden plaats in regio’s van de Europese Unie. Externe verbindingen die de gebruiker inschakelt, sturen goedgekeurde gegevens naar hun aanbieder; de locatie hangt af van die aanbieder en diens configuratie. Meldingen die worden verstuurd terwijl de app of browser gesloten is, kunnen ook externe diensten gebruiken. De pushdienst van het apparaat (Google, Mozilla of Apple, afhankelijk van je browser of telefoon) ziet een anonieme identificatie van je apparaat en het tijdstip van elke melding — nooit de inhoud, die end-to-end versleuteld reist en op iOS leeg wordt verstuurd. Je kunt meldingen uitzetten, en dan gaat zelfs dat er niet uit.',
  'privacy.rights.title': 'Je rechten',
  'privacy.rights.body1':
    'De AVG geeft je het recht op inzage, rectificatie, wissing, bezwaar, beperking van de verwerking en overdraagbaarheid. Je kunt die rechten uitoefenen door te schrijven naar',
  'privacy.rights.body2':
    '; we antwoorden binnen de termijnen van de Verordening. Je hebt ook het recht een klacht in te dienen bij',
  'privacy.rights.authority': 'je toezichthoudende autoriteit',
  'privacy.dpo.title': 'Functionaris voor gegevensbescherming (DPO)',
  'privacy.dpo.body':
    'Voor elke vraag over gegevensbescherming, of om contact op te nemen met onze functionaris voor gegevensbescherming:',
  'privacy.minors.title': 'Minderjarigen',
  'privacy.minors.body':
    'Sytue One is een dienst voor organisaties en professioneel gebruik; hij is niet gericht op minderjarigen en we verzamelen niet bewust gegevens van minderjarigen.',
  'privacy.changes.title': 'Wijzigingen in dit beleid',
  'privacy.changes.body':
    'Als we dit beleid bijwerken, passen we de datum van “laatst bijgewerkt” aan en, als de wijzigingen ingrijpend zijn, laten we het je via de kanalen van de dienst weten voordat ze ingaan.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Servicevoorwaarden — Sytue One',
  'meta.terms.description':
    'Servicevoorwaarden van Sytue One: aanbieder, reikwijdte, accounts en organisaties, aanvaardbaar gebruik, beschikbaarheid, je gegevens, intellectuele eigendom en toepasselijk recht.',
  'terms.title': 'Servicevoorwaarden',
  'terms.review.body':
    'Deze voorwaarden beschrijven de dienst en het gebruik ervan precies zoals die vandaag werkt. De concrete contractuele bepalingen (serviceniveau, aansprakelijkheid en bevoegde rechter) worden aangevuld in de definitieve versie, die ons juridische team nakijkt.',
  'terms.provider.title': 'Wie de dienst levert',
  'terms.provider.body':
    "Sytue One wordt geleverd door Sytue Projects, S.L. (Spaans fiscaal nummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanje; ingeschreven in het handelsregister van Madrid, afdeling 8, blad M-887153) vanaf infrastructuur die uitsluitend in de Europese Unie staat (Scaleway, regio's fr-par en nl-ams, en een eigen zone in Madrid), en valt onder het recht van de EU.",
  'terms.scope.title': 'Reikwijdte van de dienst',
  'terms.scope.body':
    'Sytue One is een productiviteitssuite voor organisaties: identiteit (Sytue ID), e-mail, bestanden, documenten, agenda, contacten en berichten met videogesprekken. De dienst wordt per organisatie afgenomen.',
  'terms.accounts.title': 'Accounts en organisaties',
  'terms.accounts.body':
    'Elke organisatie beheert haar gebruikers, groepen en rechten via Sytue ID (SSO + MFA). Het beheer van de organisatie is verantwoordelijk voor het toevoegen en verwijderen van accounts en voor het gebruik dat via die accounts van de dienst wordt gemaakt.',
  'terms.use.title': 'Aanvaardbaar gebruik',
  'terms.use.body':
    'Je gaat ermee akkoord de dienst rechtmatig te gebruiken en niet voor onwettige activiteiten, spam, verspreiding van malware, inbreuk op rechten van derden of enig gebruik dat de beveiliging of beschikbaarheid van de dienst voor andere organisaties in gevaar brengt.',
  'terms.availability.title': 'Beschikbaarheid en ondersteuning',
  'terms.availability.body1':
    'We werken aan een hoge beschikbaarheid en voeren doorlopend onderhoud en verbeteringen uit. Concrete serviceniveauafspraken (SLA), waar die voor je abonnement gelden, staan in de dienstverleningsovereenkomst. Ondersteuning verloopt via',
  'terms.data.title': 'Je gegevens',
  'terms.data.body1':
    'De inhoud die je organisatie in de suite host, is van je organisatie. De suite is gebouwd op open standaarden (OIDC, JMAP, CalDAV, CardDAV, WebDAV), dus je gegevens blijven overdraagbaar en je kunt ze meenemen. De verwerking van persoonsgegevens staat beschreven op de pagina',
  'terms.ip.title': 'Intellectuele eigendom',
  'terms.ip.body':
    'De software Sytue One is eigen werk van Sytue en wordt beschermd door de bijbehorende intellectuele-eigendomsrechten. Je behoudt het eigendom van de inhoud die je organisatie in de suite host; wij verwerken die alleen om de dienst te leveren.',
  'terms.liability.title': 'Aansprakelijkheid',
  'terms.liability.body':
    'We doen er alles aan om een betrouwbare en veilige dienst te bieden. De toepasselijke garanties en aansprakelijkheidsbeperkingen staan in de dienstverleningsovereenkomst; niets in deze voorwaarden sluit aansprakelijkheid uit die de wet niet laat uitsluiten.',
  'terms.contact.title': 'Afname en contact',
  'terms.contact.body1':
    'Voor contractvoorwaarden, prijzen per organisatie of vragen over de dienst kun je schrijven naar',
  'terms.changes.title': 'Wijzigingen',
  'terms.changes.body':
    'We kunnen deze voorwaarden bijwerken om wijzigingen in de dienst of in de wet te volgen. Als de wijzigingen ingrijpend zijn, laten we het je via de kanalen van de dienst weten voordat ze ingaan, en passen we de datum van “laatst bijgewerkt” aan.',
  'terms.law.title': 'Toepasselijk recht',
  'terms.law.body':
    'Op de dienst is het recht van de Europese Unie en het recht van het land van de aanbieder van toepassing. De concrete bevoegde rechter voor geschillen wordt in de definitieve tekst vastgelegd. Hoe dan ook behoud je het recht een klacht in te dienen bij de toezichthoudende autoriteit voor gegevensbescherming.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: de soevereine Europese productiviteitssuite. Identiteit, e-mail, bestanden, documenten, agenda, chat, videogesprekken en een PaaS, 100% in de EU.',
  'seo.org.slogan': 'Jouw productiviteit, soeverein en Europees.',
  'seo.website.alternateName': 'Sytue One — Europees office',
  'seo.office.appName': 'Sytue One — Europees office',
  'seo.software.description':
    'Soevereine Europese productiviteitssuite: e-mail (JMAP), bestanden (WebDAV), gezamenlijke documenten, agenda (CalDAV), contacten (CardDAV), chat, videogesprekken en een PaaS. SSO met Sytue ID.',
  'seo.software.keywords':
    'Europees office, Europese kantoorsuite, tekstverwerker, spreadsheets, presentaties, PDF-editor, AVG, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Eenmalige aanmelding (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-mail, bestanden, documenten, agenda, contacten, chat en videogesprekken',
  'seo.software.f3': 'Platform voor deployment en beheerde data',
  'seo.software.f4': 'Data 100% in de EU (Scaleway)',
  'seo.offer.description': 'Gratis proefperiode, geen creditcard nodig.',
  'seo.downloads.description':
    'Native apps van de suite Sytue One voor desktop (macOS, Windows, Linux) en mobiel (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, voor één persoon',
  'home.pricing.personal.freeBody':
    "E-mail, bestanden, foto's, documenten, agenda, contacten, notities en ruimtes. Geen creditcard en geen tijdslimiet.",
  'home.pricing.personal.note':
    'Je organisatie is je e-mail: geen organisatiebeheer, ERP of Dashboards, en al het andere wel, inclusief Sytue Admin voor je integraties en migraties.',
  'home.pricing.personal.cta': 'Gratis account aanmaken',
  'grid.orgOnly': 'Alleen organisaties',
  'grid.enDesarrollo': 'In ontwikkeling',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per gebruiker',
  'home.pricing.paidBody':
    'Voor organisaties, en ook voor één persoon. De hele suite, met Sytue ERP, Sytue Dashboards en Sytue Admin om je organisatie te runnen.',
  'home.pricing.thirdParty':
    'Bij elk abonnement kun je je eigen opslag koppelen: Google Drive, Microsoft OneDrive, een S3-bucket (Scaleway, OVH, Hetzner, Wasabi, MinIO), een WebDAV-server zoals Nextcloud of Internxt, of je NAS in eigen huis —zonder open poorten, via een tunnel van Sytue—. Back-ups en herstel van gegevens in gekoppelde opslag zijn de verantwoordelijkheid van de klant (jij), en Sytue® is gevrijwaard van elke aansprakelijkheid voor gegevensverlies in opslag die aan Sytue® is gekoppeld.',
  'home.pricing.soon': 'Binnenkort',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per gebruiker',
  'home.pricing.enterprise.support': 'Met Premium-ondersteuning.',
  'home.pricing.education': 'Onderwijsinstellingen: 50% korting op Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europees office',
  'home.office.title': 'Het Europese office, vanaf de basis opgebouwd',
  'home.office.body':
    'Docus, Calcus, Diapos en CertiPDF draaien op de eigen kantoor-engine van Sytue — geen schil om software van derden — met directe ondersteuning voor DOCX, XLSX, PPTX, ODF en PDF, in de browser en in native desktop-apps.',
  'home.office.cta': 'Ontdek het Europese office van Sytue',
  'productPage.officeSuite.title': 'Onderdeel van het Europese office van Sytue',
  'productPage.officeSuite.body':
    'Documenten, spreadsheets, presentaties en PDF’s delen dezelfde Europese engine, Drive-opslag en samenwerking in realtime.',
  'productPage.officeSuite.link': 'Bekijk het volledige Europese office',
  'meta.office.title': 'Europees office — Sytue One: kantoorsuite 100 % in de EU',
  'meta.office.description':
    'Sytue One is het soevereine Europese office 100 % in de EU: documenten, spreadsheets, presentaties, PDF, e-mail en Drive. Compatibel met Word, Excel, PowerPoint en ODF.',
  'office.overline': 'Europees office',
  'office.h1': 'Het Europese office, vanaf de grond opgebouwd in de EU',
  'office.intro':
    'Documenten, spreadsheets, presentaties en PDF’s in één soeverein Europees kantoorpakket, geïntegreerd met e-mail, cloudbestanden, agenda en videogesprekken. Open en bewaar Word-, Excel-, PowerPoint- en OpenDocument-bestanden in de browser of via native desktop- en mobiele apps.',
  'office.note':
    'Gratis persoonlijk plan (5 GB, zonder kaart). Eigen engine. 100 % EU-infrastructuur.',
  'office.apps.title': 'Vier kantooreditors en de volledige werkplek',
  'office.apps.subtitle':
    'Elke editor is door Sytue vanaf de basis geschreven en bewaart automatisch in jouw Europese Drive, met versiegeschiedenis en realtime samenwerken.',
  'office.apps.docs.summary':
    'Tekstverwerker met stijlen, tabellen, verwijzingen, samenvoegen, wijzigingen bijhouden en export naar DOCX, ODT en PDF.',
  'office.apps.sheets.summary':
    'Spreadsheets met formules, draaitabellen, grafieken, Oplosser, macro’s en volledige compatibiliteit met XLSX, ODS en PDF.',
  'office.apps.slides.summary':
    'Presentaties met organisatiethema’s, SmartArt, presentatorweergave en export naar PPTX, ODP en PDF.',
  'office.apps.pdf.summary':
    'Native PDF-viewer en -editor: aantekeningen, formulieren, handtekeningen, definitief weglakken en paginabeheer.',
  'office.connected.title': 'De rest van het kantoor, standaard inbegrepen',
  'office.compat.title': 'Open formaten en echte kantoorcompatibiliteit',
  'office.compat.subtitle':
    'Werk soepel met Microsoft Office- en OpenDocument-bestanden zonder Europese gegevenssoevereiniteit of open standaarden op te geven.',
  'office.compat.colApp': 'Applicatie',
  'office.compat.colRole': 'Kantoorfunctie',
  'office.compat.colFormats': 'Compatibele formaten en standaarden',
  'office.compat.docsRole': 'Tekstdocumenten',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Spreadsheets',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentaties',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-documenten',
  'office.compat.pdfFormats':
    'PDF (ISO 32000), formulieren, aantekeningen, handtekeningen, weglakken',
  'office.compat.suiteRole': 'E-mail, bestanden, agenda en contacten',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migratie vanuit Microsoft 365 en Google Workspace',
  'office.pillars.title': 'Waarom Sytue als jouw Europese office',
  'office.pillars.engine.title': 'Eigen Europese kantoor-engine',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos en CertiPDF zijn originele software, vanaf de basis in de EU geschreven door Sytue Projects, S.L. — geen herverpakte fork van externe engines.',
  'office.pillars.eu.title': '100 % gehost in de Europese Unie',
  'office.pillars.eu.body':
    'Alle gegevens blijven in Europese regio’s van Scaleway (Parijs en Amsterdam) en onze on-premise zone in Madrid, AVG-conform, zonder subverwerkers buiten de EER en zonder advertentieprofielen.',
  'office.pillars.native.title': 'Web en echte native apps',
  'office.pillars.native.body':
    'Werk vanuit elke browser of installeer de native desktop-apps voor Windows, macOS, Ubuntu en Linux en mobiele apps voor iOS en Android — snelle start zonder ingebouwde browser.',
  'office.pillars.migration.title': 'Begeleide migratie en eigen opslag',
  'office.pillars.migration.body':
    'Breng e-mail, bestanden, agenda’s en contacten over uit Microsoft 365 of Google Workspace, of koppel Google Drive, Microsoft OneDrive, Nextcloud, een S3-bucket of een lokale NAS.',
  'office.faq.title': 'Veelgestelde vragen over het Europese office van Sytue',
  'office.faq.q1': 'Wat zit er in het Europese office van Sytue One?',
  'office.faq.a1':
    'Sytue One combineert vier eigen kantooreditors — Sytue Docus (documenten), Sytue Calcus (spreadsheets), Sytue Diapos (presentaties) en Sytue CertiPDF (PDF) — met Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (chat en videogesprekken) en Sytue ID achter één login.',
  'office.faq.q2':
    'Is het compatibel met Microsoft Office (Word, Excel, PowerPoint) en OpenDocument?',
  'office.faq.a2':
    'Ja. Docus, Calcus en Diapos openen, bewerken en exporteren zowel Microsoft Office-formaten (DOCX, XLSX, PPTX) als OpenDocument (ODT, ODS, ODP) en PDF. CertiPDF ondersteunt standaard PDF ISO 32000.',
  'office.faq.q3': 'Is dit Europese office gratis of wat kost het?',
  'office.faq.a3':
    'Er is een blijvend gratis plan voor één persoon met 5 GB opslag, zonder kaart en zonder tijdslimiet. Voor organisaties kost Pro € 5 per gebruiker per maand (200 GB, 50 % korting voor onderwijs) en Enterprise € 25 per gebruiker per maand (1 TB), exclusief btw.',
  'office.faq.q4': 'Waarin verschilt de kantoor-engine van Sytue van andere Europese suites?',
  'office.faq.a4':
    'Sytue herverpakt of forkt geen externe kantoor-engines. Elke editor — Docus, Calcus, Diapos en CertiPDF — en elke dienst in de suite is originele Europese software op open protocollen en formaten.',
  'office.faq.q5': 'Waar worden documenten opgeslagen en hoe voldoet Sytue aan de AVG?',
  'office.faq.a5':
    'Alle beheerde infrastructuur en opslag draaien uitsluitend in de Europese Unie: Scaleway-regio’s in Parijs (fr-par) en Amsterdam (nl-ams) plus een on-premise zone in Madrid (Spanje). Gegevens zijn versleuteld onderweg (TLS 1.3) en in rust, worden nooit verkocht en nooit gebruikt voor advertenties of AI-training.',
  'office.faq.q6': 'Werkt het in de browser én als desktop-app op Windows, macOS en Linux?',
  'office.faq.a6':
    'Ja. De volledige kantoorsuite werkt in elke moderne browser met realtime samenwerking en biedt ook native desktop-installers voor Windows, macOS, Ubuntu/Debian en Linux plus mobiele apps voor iOS en Android.',
  'office.faq.q7': 'Hoe kan een organisatie migreren vanaf Microsoft 365 of Google Workspace?',
  'office.faq.a7':
    'Sytue Admin bevat migratietools om e-mail, bestanden, agenda’s en contacten uit Microsoft 365 of Google Workspace over te zetten, en elk plan ondersteunt ook koppeling met Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 of een eigen NAS.',
};
