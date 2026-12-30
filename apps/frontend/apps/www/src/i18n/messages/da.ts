/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const da: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Gå til indhold',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Brødkrummer',
  'nav.products': 'Produkter',
  'nav.sovereignty': 'Suverænitet',
  'nav.standards': 'Åbne standarder',
  'nav.pricing': 'Priser',
  'footer.office': 'Europæisk office',
  'footer.pricing': 'Priser',
  'home.pricing.title': 'Tre abonnementer, hele pakken',
  'home.pricing.body':
    'De samme produkter i alle tre: det eneste, der ændrer sig, er lagerpladsen pr. bruger. Ingen beskårne udgaver.',
  'home.pricing.tax': 'ekskl. moms',
  'home.pricing.per': '/Bruger/Måned',
  'home.pricing.cta': 'Kontakt salg',
  'home.pricing.commitment.title': 'Et løfte for livet',
  'home.pricing.commitment.body':
    'Prisen pr. bruger stiger med 0,50 € hvert fjerde år og intet andet: for livet. Du ved det fra den dag, du starter, og det ændrer sig ikke.',
  'home.pricing.included.title': 'Én eneste udgave',
  'home.pricing.included.body':
    'Ingen abonnementer pr. funktion, ingen niveauer, ingen beskårne udgaver: hele pakken er med i prisen pr. bruger, med de samme funktioner for alle.',
  'home.pricing.metered.title': 'Hvad der faktureres separat',
  'home.pricing.metered.body': 'Ekstra lagerplads: efter forbrug eller i blokke.',
  'home.pricing.storage.title': 'Lagerpladsen er fælles',
  'home.pricing.storage.body':
    'Hver persons kvote lægges til organisationens: det, én ikke bruger, får de andre glæde af. Og kvoten pr. bruger kan justeres af organisationen.',
  'home.pricing.more': 'Priser i detaljer, med beregner',
  'meta.pricing.title': 'Priser — Sytue One',
  'meta.pricing.description':
    'Tre planer med hele pakken, prissat pr. bruger pr. måned. Beregn, hvad Sytue One koster din organisation.',
  'pricing.calc.title': 'Hvad vil det koste?',
  'pricing.calc.body': 'Vælg en plan, og hvor mange der skal bruge den.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Antal brugere',
  'pricing.calc.seatsHelp': 'Én bruger for hver person med sin egen konto.',
  'pricing.calc.education': 'Uddannelsesinstitution',
  'pricing.calc.perUser': 'Pr. bruger pr. måned',
  'pricing.calc.total': 'I alt pr. måned',
  'nav.downloads': 'Downloads',
  'nav.aria': 'Navigation på webstedet',
  'nav.ariaMobile': 'Mobilnavigation',
  'nav.home': 'Sytue One — Forside',
  'nav.openMenu': 'Åbn menuen',
  'nav.closeMenu': 'Luk menuen',
  'theme.toLight': 'Skift til lyst tema',
  'theme.toDark': 'Skift til mørkt tema',
  'lang.label': 'Sprog',
  'cta.start': 'Start gratis',
  'cta.signIn': 'Log ind',
  'cta.seeSuite': 'Se pakken',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Den suveræne europæiske produktivitetspakke',
  'meta.home.description':
    'Sytue One: den suveræne europæiske produktivitetspakke. Identitet, mail, filer, dokumenter, kalender og chat, 100 % i EU og bygget på åbne standarder.',
  'home.hero.lead': 'Din produktivitet,',
  'home.hero.accent': 'suveræn og europæisk',
  'home.hero.subtitle':
    'Mail, filer, dokumenter, kalender, chat og videoopkald — samlet i én applikation og hostet udelukkende i EU.',
  'home.hero.note': 'Intet kort påkrævet. Data hos Scaleway (EU). Hjælp til migrering.',
  'home.privacy.title': 'Dit arbejde er dit. Det er dit privatliv også.',
  'home.privacy.body':
    'Vi sælger ikke dine data og bruger dem ikke til at opbygge reklameprofiler.',
  'home.privacy.anonymity':
    'Sytue Analytics beskytter dit privatliv med aggregerede statistikker, uden sporingscookies og med pseudonyme besøgsidentifikatorer, der skifter dagligt og er adskilt for hvert websted.',
  'home.privacy.account':
    'Brug af pakken kræver kontooplysninger og adgangslogfiler, så vi kan levere tjenesten og holde den sikker.',
  'home.privacy.link': 'Sådan beskytter vi dit privatliv',
  'home.stats.aria': 'Europæisk tilstedeværelse',
  'home.stats.regions': 'EU-regioner (fr-par · nl-ams · egen zone i Madrid)',
  'home.stats.apps': 'Apps bag én identitet',
  'home.stats.standards': 'Åbne standarder: OIDC, JMAP, CalDAV, CardDAV og WebDAV',
  'home.products.title': 'Én pakke, én oplevelse',
  'home.products.subtitle':
    'Alle produkter deler samme design, identitet og ramme. De ser ud og opfører sig som én applikation.',
  'home.integration.title': 'Integration, som en pakke skal fungere',
  'home.integration.subtitle':
    'Én tilmelding åbner for det hele. Automatisk klargøring (SCIM) fra Sytue ID.',
  'home.integration.sso.title': 'Single sign-on',
  'home.integration.sso.body': 'Én identitet (Sytue ID) til hele pakken. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Fælles ramme',
  'home.integration.shell.body':
    'Topbjælke, appskifter, søgning og globale notifikationer i alle produkter.',
  'home.integration.cross.title': 'Handlinger på tværs af apps',
  'home.integration.cross.body':
    'Vedhæft fra Drive i Mail, gør en mail til en begivenhed i Calendar, og del den i Rooms uden at afbryde arbejdet.',
  'home.sovereignty.title': 'Suverænitet for alvor',
  'home.sovereignty.body':
    'Det er ikke et markedsføringsløfte, det er arkitekturen. Infrastrukturen kører kun i europæiske regioner, og alt er bygget på åbne protokoller, der kan revideres, uden bagdøre.',
  'home.sovereignty.link': 'Hvorfor åbne standarder',
  'home.sovereignty.eu.title': '100 % i EU',
  'home.sovereignty.eu.body':
    'Al infrastruktur i EU: Scaleway (fr-par / nl-ams) plus en egen zone i Madrid. Ingen amerikanske udbydere til persondata.',
  'home.sovereignty.gdpr.title': 'Overholdelse af GDPR',
  'home.sovereignty.gdpr.body':
    'Databehandleraftale, fortegnelse over behandlingsaktiviteter, procedure for anmodninger fra registrerede og opbevaringsperioder. Krypteret under overførsel (TLS 1.3), i hvile og med en valgfri end-to-end-krypteret postkvanteboks.',
  'home.sovereignty.lockin.title': 'Ingen fastlåsning',
  'home.sovereignty.lockin.body':
    'Bygget på åbne standarder: OIDC, JMAP, CalDAV, CardDAV og WebDAV. Dine data forbliver flytbare.',
  'home.standards.overline': 'Sytues eget arbejde',
  'home.standards.title': 'Bygget på åbne standarder',
  'home.standards.body':
    'Alle Sytue-produkter er eget arbejde, skrevet i Go og Astro + Preact oven på åbne protokoller (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Ingen motorer fra tredjeparter: dine data er flytbare, og din pakke er suveræn.',
  'home.cta.title': 'Tag kontrollen over dit arbejde tilbage',
  'home.cta.body':
    'Kom i gang med din organisation i dag. Hjælp til migrering fra Google Workspace eller Microsoft 365.',
  'home.cta.primary': 'Opret min organisation',
  'home.cta.secondary': 'Kontakt salg',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Se mere',
  'product.mail.blurb': 'Privat, europæisk mail over JMAP — uden sporing og uden reklamer.',
  'product.drive.blurb': 'Filer og samarbejde under dit eget brand.',
  'product.docs.blurb': 'Fælles dokumenter med typografier, tegninger, referencer og PDF-eksport.',
  'product.calendar.blurb': 'En CalDAV-kalender, der hænger sammen med resten af pakken.',
  'product.contacts.blurb': 'CardDAV-kontakter, delt i hele din organisation.',
  'product.notes.blurb':
    'Notesbøger, dagbog, opgaver og tegning med stylus — krypteret og klar offline.',
  'product.photos.blurb': 'Fotogalleri og ikke-destruktiv billededitor med lag og vektorer.',
  'product.rooms.blurb': 'Krypterede kanaler, beskeder og videoopkald for teamet samlet ét sted.',
  'product.cast.blurb': 'Video på forespørgsel og livestreaming: upload, send og del, i EU.',
  'product.pages.blurb':
    'Websteder og webshops til din virksomhed, designet efter dine ønsker og udgivet i EU.',
  'product.bases.blurb': 'Interaktive rapporter, eksterne data og fælles tabeller, i EU.',
  'product.cloud.blurb': 'En platform til udrulning og administrerede data, i EU.',
  'product.id.blurb': 'Én identitet (SSO + MFA) med Sytue ID.',
  'product.one.blurb':
    'Pakkens forside: apps, hurtige handlinger, seneste aktivitet og meddelelser.',
  'product.sheets.blurb': 'Regneark med formler, eksterne data og diagrammer, redigeret af mange.',
  'product.slides.blurb': 'Præsentationer med dit brand, temaer og præsentationsvisning.',
  'product.pdf.blurb':
    'Læs, kommenter, underskriv og organiser dine PDF’er, uden at de forlader Europa.',
  'product.console.blurb':
    'Administration af organisationen: personer, adgang, compliance og revision.',
  'product.erp.blurb':
    'Fireogtyve moduler og et dobbelt bogholderi, som databasen ikke lader komme ud af balance.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Hele pakken',
  'productPage.features': 'Alt, hvad {name} kan',
  'productPage.featuresPlanned': 'Hvad {name} kommer til at kunne',
  'productPage.builtOn': 'Bygget på {standard}',
  'productPage.fromScratch':
    'Editoren til Docus, Calcus, Diapos og CertiPDF er skrevet fra bunden: Sytues egen motor, ikke en tredjepartsintegration.',
  'productPage.shot': 'Hovedskærmen i {name}, præcis som den ser ud, når du logger ind.',
  'productPage.shotFeatures': '{name} i brug, med funktionerne på skærmen.',
  'productPage.open': 'Åbn {name}',
  'productPage.enDesarrollo': 'Dette produkt er under udvikling: det er ikke tilgængeligt endnu.',
  'productPage.included':
    'Inkluderet i Sytue One: én identitet (Sytue ID) og én tilmelding giver adgang til alle produkter. Data 100 % i EU (Scaleway) og flytbare via åbne standarder.',
  'product.mail.tagline': 'Privat, europæisk mail uden sporing og uden reklamer.',
  'product.mail.standard': 'JMAP (åben standard)',
  'product.mail.p1':
    'En hurtig indbakke med tråde, etiketter, filtre, udsættelse og gemte søgninger.',
  'product.mail.p2': 'Forbind eksterne konti (Gmail, Outlook, Yahoo, iCloud, IMAP og POP3).',
  'product.mail.p3':
    'Valgfri postkvantekrypteret boks, vedhæftninger fra Drive og links til Calendar.',
  'product.mail.p4':
    'Krypteret under overførsel (TLS 1.3). Sytues infrastruktur er i EU. Eksterne tjenesters placering afhænger af deres udbyder.',
  'product.drive.tagline': 'Dine filer og dit samarbejde under din organisations brand.',
  'product.drive.standard': 'WebDAV (åben standard)',
  'product.drive.p1': 'Upload, organiser og del med kontrollerede links (tilladelser og udløb).',
  'product.drive.p2': 'Klientbaseret postkvantekrypteret boks, der låses op med dit Sytue ID.',
  'product.drive.p3': 'Forbind eksternt lager: Google Drive, OneDrive, S3, WebDAV eller din NAS.',
  'product.drive.p4': 'S3-lager i europæiske regioner, med indbyggede fremvisere og PDF-værktøjer.',
  'product.docs.tagline':
    'Dokumenter med samtidig redigering i realtid, fulde layoutværktøjer og åbne formater.',
  'product.docs.standard': 'ODF/OOXML-formater og samtidig redigering i realtid',
  'product.docs.p1': 'Skriv sammen med tilstedeværelse, kommentartråde og registrerede ændringer.',
  'product.docs.p2': 'Egne typografier, sidesektioner, ligninger, tegninger og referencer.',
  'product.docs.p3': 'Organisationsskabeloner, brandtemaer og tilgængelig PDF/UA-1-eksport.',
  'product.docs.p4': 'Åbn Word- og OpenDocument-filer; alt gemmes i dit europæiske Drive.',
  'product.calendar.tagline': 'Din kalender, forbundet med resten af pakken.',
  'product.calendar.standard': 'CalDAV (åben standard)',
  'product.calendar.p1':
    'Dags-, flerdages-, uge-, måneds- og agendavisning med en ekstra tidszone.',
  'product.calendar.p2':
    'Gentagne begivenheder, konfliktadvarsler, delt tilgængelighed og native påmindelser.',
  'product.calendar.p3': 'Opret begivenheder direkte fra en mail i Mail eller fra en note.',
  'product.calendar.p4': 'Virker med alle CalDAV-klienter.',
  'product.contacts.tagline': 'Din organisations kontakter, delte og flytbare.',
  'product.contacts.standard': 'CardDAV (åben standard)',
  'product.contacts.p1':
    'En fælles adressebog for hele din organisation, med seneste interaktioner.',
  'product.contacts.p2': 'Import og eksport i vCard og CSV.',
  'product.contacts.p3': 'Flet dubletter uden at miste data, og find ufuldstændige kort.',
  'product.contacts.p4': 'Virker med alle CardDAV-klienter.',
  'product.notes.tagline': 'Alt, hvad du vil gemme, samlet ét sted og i dine hænder.',
  'product.notes.standard': 'Egen model på åbne standarder (eget REST API)',
  'product.notes.p1':
    'Indlejrede notesbøger, dagbog, samlede opgaver samt frit lærred, kolonner eller liste.',
  'product.notes.p2':
    'Blokeditor, tegning med stylus og links til Drive, Docus, Calendar, Rooms og andre noter.',
  'product.notes.p3': 'End-to-end-kryptering: din nøgle forlader aldrig din enhed.',
  'product.notes.p4': 'Fang noter offline, og styr selv, hvad der kommer med i pakkens søgning.',
  'product.rooms.tagline': 'Kanaler, beskeder og videoopkald for teamet, samlet.',
  'product.rooms.standard': 'End-to-end-krypterede beskeder (Matrix) og WebRTC-opkald (LiveKit)',
  'product.rooms.p1':
    'End-to-end-krypterede kanaler, direkte beskeder og chats på tværs af organisationer.',
  'product.rooms.p2': 'Videoopkald og talebeskeder indbygget i hver kanal.',
  'product.rooms.p3': 'Omtaler, påmindelser, gemte svar og samlede notifikationer i pakken.',
  'product.rooms.p4': 'Søgbar historik, læsning offline og Drive-integration i hele Sytue One.',
  'product.cloud.p4': 'Egne domæner med automatisk TLS.',
  'product.cloud.p3': 'Administreret S3-lager og funktioner.',
  'product.cloud.p2': 'Postgres-database med automatisk REST API.',
  'product.cloud.p1': 'En forhåndsvisning for hver PR og øjeblikkelig tilbagerulning.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline': 'Din kode udrullet og dine data administreret, i Den Europæiske Union.',
  'product.id.tagline': 'Én identitet til hele pakken. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (åben standard)',
  'product.id.p1': 'Single sign-on på tværs af alle produkter — låser også den krypterede boks op.',
  'product.id.p2': 'Adgangsnøgler (WebAuthn), TOTP-MFA og login med bekræftet mobil.',
  'product.id.p3': 'Automatisk klargøring (SCIM) og SAML-føderation fra dit katalog.',
  'product.id.p4': 'Profil, sessioner, selvbetjent dataeksport og kontostyring samlet ét sted.',
  'product.one.tagline': 'Hele Sytue One ét klik væk, gennem den samme dør.',
  'product.one.standard': 'Ét login (Sytue ID) til hele pakken',
  'product.one.p1': 'Tilpasselig appstarter med dine apps, ulæste tællere og forbundne værktøjer.',
  'product.one.p2': 'Søgning og kommandopalet i hele pakken (⌘K) med filtre og lommeregner.',
  'product.one.p3':
    'Dagens møder med deltagelseslinks, ulæst mail, verdensure, lagermåler og seneste arbejde.',
  'product.one.p4': 'Native apps til computer og mobil, der også virker offline uden konto.',
  'product.sheets.tagline': 'Tal, der giver mening, i et regneark, der arbejder med dig.',
  'product.sheets.standard': 'ODF/OOXML-formater og samtidig redigering i realtid',
  'product.sheets.p1': 'Over 850 formler, Navnestyring, Hurtig analyse og formelkontrol.',
  'product.sheets.p2': 'Hent og omdan eksterne data fra SQL-databaser, API’er og Sytue Dashboards.',
  'product.sheets.p3':
    'Avancerede pivottabeller, tidslinjer, udsnitsværktøjer og over 15 diagramtyper.',
  'product.sheets.p4': 'Eksport til ODS, XLSX og PDF; åbn Excel-filer.',
  'product.slides.tagline': 'Fortæl historien; sliden følger med.',
  'product.slides.standard': 'ODF/OOXML-formater og samtidig redigering i realtid',
  'product.slides.p1': 'Egne temaer, layout og slidemastere med din organisations brand.',
  'product.slides.p2':
    'Præsentationsvisning med noter, laserpeger, livepen og udsendelse via Cast.',
  'product.slides.p3':
    '62 figurer, sammenfletning af vektorformer, effekter, diagrammer, SmartArt og ligninger.',
  'product.slides.p4': 'Eksport til ODP, PPTX og PDF; åbn PowerPoint-filer.',
  'product.pdf.tagline': 'PDF fra start til slut, i din browser og i de native apps.',
  'product.pdf.standard':
    'PDF (ISO 32000) med standardkommentarer, formularer og eIDAS-underskrifter',
  'product.pdf.p1': 'Læs behageligt, fremhæv, kommenter, tegn, mål og sammenlign dokumenter.',
  'product.pdf.p2':
    'Underskriv med dit certifikat, anmod om eksterne underskrifter, og tjek tilbagekaldelse.',
  'product.pdf.p3':
    'Visuel sideorganisering: flet, opdel, flet skiftevis, hæfte, beskær og vandmærke.',
  'product.pdf.p4':
    'Formularer, permanent sløring, OCR, adgangskoder og fuld lokal boksunderstøttelse.',
  'product.console.tagline': 'Styr pakken uden at forlade én skærm.',
  'product.console.standard': 'SCIM, SAML og OpenID Connect (åbne standarder)',
  'product.console.p1':
    'Brugere, statiske og dynamiske grupper, roller og ERP-tilladelser pr. modul.',
  'product.console.p2': 'SSO med din udbyder, SCIM-klargøring og politikker for ekstern adgang.',
  'product.console.p3':
    'Regler for betinget adgang, betroede enheder og privilegeret adgang med godkendelse.',
  'product.console.p4':
    'GDPR-fortegnelser, retlige tilbageholdelser og revisionslog, der kan eksporteres til dit SIEM.',
  'product.erp.tagline': 'Hele ERP-systemet, med modelkataloget som en datafil.',
  'product.erp.standard': 'Dobbelt bogholderi, et JSON-modelkatalog og ét REST API',
  'product.erp.p1':
    'Fireogtyve moduler og seksogtredive modeller: kontakter, salg, indkøb, lager, produktion, fakturering, regnskab, projekter og HR.',
  'product.erp.p2':
    'VERI*FACTU-kædning, Facturae- og UBL-e-fakturaer, Norma 43-bankimport og indbygget kassesystem (POS).',
  'product.erp.p3':
    'Beløb gemmes i hele cent, aldrig som flydende tal, og databasen håndhæver balancen.',
  'product.erp.p4':
    'Bogførte posteringer er urørlige: de rettes med en ny postering, og det er det, der adskiller en hovedbog fra et regneark.',
  'product.one.f1':
    'En tilpasselig appstarter med alle pakkens apps (omarranger, skjul, ulæste mærker) og tredjepartsværktøjer, din organisation forbinder.',
  'product.one.f2':
    'Hurtige handlinger: skriv en mail, nyt dokument, upload til Drive, opret en begivenhed, kontakt, note eller kanal.',
  'product.one.f3':
    'Forside med møder at deltage i, nedtælling, i morgen og denne uge, ulæst mail, verdensure og lagerforbrug.',
  'product.one.f4':
    'Global søgning og kommandopalet (⌘K / Ctrl+K) med app- og datofiltre, seneste søgninger, portalkommandoer og indbygget lommeregner.',
  'product.one.f5':
    'Seneste aktivitet i hele pakken med fastgør og fjern, plus søgning og filtrering i Aktivitet.',
  'product.one.f6':
    'Notifikationscenter delt på tværs af alle dine organisationer, med søgning, gruppering af dubletter, masseafmærkning som læst og egen status med udløb.',
  'product.one.f7':
    'Selvbetjeningsguiden “Tag dine data med” til at importere mail, filer, kalender og kontakter fra Google Workspace eller Microsoft 365.',
  'product.one.f8':
    'Ét login låser den postkvantekrypterede boks op i Drive, Mail, Photos, Notepads og Rooms.',
  'product.one.f9':
    'Forbind dine enheder: en profil til iPhone og Mac, Android og computer, i to trin.',
  'product.one.f10':
    'Native apps til computer og mobil med interaktive systemwidgets, automatiske opdateringer og fuld offlinebrug uden konto.',
  'product.one.f11': 'En velkomstguide, der gør organisationen klar uden manualer.',
  'product.mail.f1':
    'Samtaletråde med læsning, svar, videresendelse som vedhæftning, søgning i tråden og udskrivning af hele tråden.',
  'product.mail.f2':
    'Mapper, farvede etiketter, vigtige afsendere, gemte og seneste søgninger samt operatorer (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatiske regler ved modtagelse eller på eksisterende mail, udsættelse, lydløse tråde, fastgjorte samtaler og opfølgningspåmindelser.',
  'product.mail.f4':
    'Planlagt afsendelse (inkl. send nu), “Fortryd afsendelse”, send og arkivér samt offline skrivekø.',
  'product.mail.f5':
    'Flere signaturer, gemte svarskabeloner, afsenderaliasser og automatisk fraværssvar.',
  'product.mail.f6': 'Delte og delegerede postkasser med rettigheder til at læse og sende.',
  'product.mail.f7':
    'Editor med formateret tekst, vedhæftede filer fra Drive uden kopier, skalering af fotos, træk og slip samt advarsel ved eksterne modtagere.',
  'product.mail.f8':
    'Fjernindhold blokeret som standard, sporingstæller, advarsel mod vildledende links og afmelding fra nyhedslister med ét klik.',
  'product.mail.f9':
    'Afsendergodkendelse (SPF, DKIM, DMARC) og signeret mail (PGP og S/MIME) verificeret og markeret; visning af rå headere og original .eml.',
  'product.mail.f10':
    'Valgfri postkasse i den postkvantekrypterede boks med fulde søgeoperatorer, regler og Drive-integration.',
  'product.mail.f11':
    'Eksterne konti i Mail: forbind Gmail, Outlook, Yahoo, iCloud, IMAP og POP3 ved siden af din Sytue-postkasse.',
  'product.mail.f12':
    'Adgang også fra Thunderbird, Outlook, Apple Mail eller din telefon, med app-adgangskoder.',
  'product.mail.f13':
    'Forhåndsvisning af vedhæftede filer uden download, download alle vedhæftede filer som ZIP, og kopiér bekræftelseskoder med ét klik.',
  'product.mail.f14':
    'Modtagere som chips med Contacts ét klik væk, automatisk BCC ved mange modtagere og advarsel, hvis du skriver “vedhæftet” uden at vedhæfte noget.',
  'product.mail.f15':
    'Orden i indbakken: ryd op i al mail fra en afsender, se hvad der fylder mest, og flyt eller download i bundter.',
  'product.mail.f16':
    'Regler direkte fra en åben mail, tøm papirkurven på én gang, kompakt listevisning og tastaturgenveje med “?”.',
  'product.drive.f1':
    'Mit drev, teamdrev, delt med mig, fastgjorte mapper, seneste, favoritter og søgbar papirkurv med massegendannelse.',
  'product.drive.f2':
    'Træk eller indsæt for at uploade, konfliktspørgsmål, annuller uploads, fortryd flytning/omdøbning og massehandlinger til omdøbning, stjerner eller mapper.',
  'product.drive.f3':
    'Delingslinks med to niveauer (se eller redigere), adgangskode og udløb, plus følsomhedsetiketter, der blokerer offentlige links, hvor de ikke hører hjemme.',
  'product.drive.f4':
    'Versionshistorik med gendannelse og sammenligning af versioner side om side.',
  'product.drive.f5':
    'Indbyggede fremvisere uden download: billeder med zoom, rotation og diasshow, formateret Markdown, CSV-tabeller, PDF’er og forhåndsvisning/udpakning af ZIP.',
  'product.drive.f6':
    'Opret og rediger rene tekstfiler på stedet, eller åbn kontordokumenter i Docus, Calcus, Diapos og CertiPDF.',
  'product.drive.f7':
    'Organiser PDF-sider direkte fra Drive: vælg, omarranger, slet, roter, nummerer, vandmærke, sidehoveder og sidefødder.',
  'product.drive.f8':
    'Klientbaseret postkvantekrypteret boks (age-MLKEM768-X25519), låst op én gang med Sytue ID og delt på tværs af pakken.',
  'product.drive.f9':
    'Forbind dit eget lager: Google Drive, Microsoft OneDrive, S3-buckets, WebDAV eller en lokal NAS over en Sytue-tunnel.',
  'product.drive.f10':
    'Lagerværktøjer: filtrér efter filtype, mappestørrelser, dubletfinder, hvad der fylder mest, og CSV-eksport af mappeoversigter.',
  'product.drive.f11':
    'Del til en kanal i Rooms, vedhæft i Mail uden at kopiere filen, eller kopiér en video direkte til Sytue Cast.',
  'product.drive.f12':
    'WebDAV-adgang og en native skrivebordsklient integreret med operativsystemets filhåndtering.',
  'product.drive.f13': 'S3-lager i europæiske regioner, med din kvote altid synlig.',
  'product.drive.f14': 'Offlinekø i den native app og søgning på tværs af hele pakken.',
  'product.docs.f1':
    'Samtidig redigering i realtid med tilstedeværelse, Aktivitetspanel og direkte tale- eller videoopkald fra dokumentet.',
  'product.docs.f2':
    'En båndmenu med faner: Hjem, Indsæt, Layout, Referencer, Forsendelser og Korrektur.',
  'product.docs.f3':
    'Egne afsnits- og tegntypografier, kapitæler, tegnafstand, rammer og skygge, understregningsstile, dobbelt gennemstregning og teksteffekter.',
  'product.docs.f4':
    'Fuldt sidelayout: sektioner med egne sidestørrelser og margener, sidehoved/-fod for første og lige sider, forsider, initialer, linjenumre, automatisk orddeling og formateringstegn (¶).',
  'product.docs.f5':
    'Vektortegningseditor, 62 Office-figurer (28 med gule justeringshåndtag og farveforløb), SmartArt, diagrammer, tekstfelter med tekstombrydning og lysstyrke/kontrast/omfarvning på billeder.',
  'product.docs.f6':
    'Tabeller med galleri på 24 stile, sortering, konvertering mellem tekst og tabel samt indlejrede Power BI-rapporter.',
  'product.docs.f7':
    'Ligningseditor, bogmærker, interne links, sammenklappelig disposition, indholds-, figur- og tabelfortegnelser, fodnoter og citater i MLA, Chicago, ISO 690 og IEEE.',
  'product.docs.f8': 'Forsendelser: brevfletning til breve, kuverter og etiketter.',
  'product.docs.f9':
    'Kommentartråde, registrerede ændringer, sammenligning af to versioner side om side og sektioner beskyttet pr. person.',
  'product.docs.f10':
    'Skrive- og tilgængelighedsværktøjer: søg og erstat med regex, autokorrektur, ordmål, læsbarhedstal, fokustilstand, oplæsning og tilgængelighedstjek.',
  'product.docs.f11':
    'Organisationsskabeloner med versionering, genbrugelige blokke, brandtemaer med opdatering med ét klik og offentlige links med adgangskode og udløb.',
  'product.docs.f12':
    'Valgfri AI-assistent til at omskrive, oversætte eller opsummere, kun hvis din organisation slår den til.',
  'product.docs.f13':
    'Eksport til ODT, DOCX, tilgængelig PDF/UA-1, HTML og Markdown; åbn Word- og OpenDocument-filer fra Drive.',
  'product.docs.f14':
    'Sidehoveder, sidefødder, brugerdefineret sidenummerering, symboler og vandmærker.',
  'product.docs.f15': 'Automatisk lagring i dit europæiske Drive, med fuld versionshistorik.',
  'product.sheets.f1':
    'Over 850 formler med kontekstuel hjælp, øjeblikkelig genberegning og Navnestyring (projektmappe- eller arkomfang).',
  'product.sheets.f2':
    'Formelkontrol: vis formler, spor overordnede og afhængige, trinvis evaluering, Overvågningsvindue, opdelte ruder og Gå til speciel.',
  'product.sheets.f3':
    'Formatering: cellestile, betinget formatering (gennemsnit, datoer, ikoner, søjler), dobbelt og regnskabsunderstregning, tekstdrejning, tilpas størrelse og lokale talformater.',
  'product.sheets.f4':
    'Dataværktøjer: Hurtig analyse (Ctrl+Q), Hurtig udfyldning efter eksempel, serier, Prognoseark, Konsolidér, kolonnestatistik, afkrydsningsfelter og datavalidering.',
  'product.sheets.f5':
    'Personlige navngivne filtervisninger, avanceret kriteriefilter, flerkolonnesortering og sortering eller filtrering efter farve eller ikon.',
  'product.sheets.f6':
    'Diagrammer og visualiseringer: vandfald, histogram, Pareto, tragt, boksplot, trækort, solstråle, boble, aktie, pivotdiagrammer, minidiagrammer, tendenslinjer, fejllinjer og sekundære akser.',
  'product.sheets.f7':
    'Pivottabeller med beregnede felter og elementer, gruppering, forskelle, ranglister, tidslinjer, udsnitsværktøjer og detaljevisning.',
  'product.sheets.f8':
    'Eksterne data: hent, omdan trin for trin og opdater data fra PostgreSQL, MySQL, MariaDB, SQL Server, REST API’er og Sytue Dashboards.',
  'product.sheets.f9':
    'Problemløser til at finde den værdi, der opfylder et mål, plus brugerscripts og makroer.',
  'product.sheets.f10':
    'Figurer og billeder på arket: 62 Office-figurer med gule håndtag, farveforløb, refleksion, glød, skråkant og billedjusteringer.',
  'product.sheets.f11':
    'Beskyttede ark med redigerbare områder pr. bruger, celleforankrede kommentarer og samarbejde i realtid med tilstedeværelse.',
  'product.sheets.f12':
    'Udskriftsopsætning: udskriftsområde, gentagne titelrækker/-kolonner, margener, papirstørrelse og skalering til sider.',
  'product.sheets.f13':
    'Søgning i hele projektmappen, fremhævning af aktiv række/kolonne og skjul/vis ark.',
  'product.sheets.f14': 'Eksport til ODS, XLSX og PDF; åbn Excel- og Calc-filer fra Drive.',
  'product.slides.f1':
    'Egne temaer og paletter med din organisations brand, tilpassede slidelayout, redigering af slidemaster og kontrastadvarsler.',
  'product.slides.f2':
    '62 Office-figurer med gule håndtag, sammenfletning af figurer og frihåndstegning, farveforløb, SmartArt, diagrammer, forbindelseslinjer og ligninger.',
  'product.slides.f3':
    'Visuelle effekter på figurer, billeder og tekst: ydre og indre skygge, glød, bløde kanter, refleksion, skråkant, teksteffekter, beskær/erstat billede og lysstyrke/kontrast/omfarvning.',
  'product.slides.f4':
    'Tabelgalleri med 24 stile, navngivne sektioner i filmstrimlen, dispositionsvisning og genbrug af slides med sektioner og kommentarer fra andre præsentationer.',
  'product.slides.f5':
    'Indlejret video og lyd med indbygget trimning, flersprogede WebVTT-undertekster og indtalt kommentar pr. slide.',
  'product.slides.f6':
    'Præsenter i fuld skærm med præsentationsvisning, timerpause, laserpeger (L), livepen og viskelæder (D/E) samt slidegitter (G).',
  'product.slides.f7':
    'Tilpassede præsentationer, øv tidsindstillinger, animationer og overgange (tør, dæk, afdæk, del, boks) med varighed og forsinkelse.',
  'product.slides.f8':
    'Præsenter live over Sytue Cast, med planlagt udsendelse og synkronisering af den aktive slide.',
  'product.slides.f9':
    'Samarbejde i realtid med tilstedeværelse, kommentarer forankret til sliden, fortryd/gentag for hele præsentationen og opkald direkte fra præsentationen.',
  'product.slides.f10':
    'Beskyt slides, objekter eller slidemasteren mod redigering, med eller uden adgangskode.',
  'product.slides.f11':
    'Tilgængelighedstjek af slides og master, søg og erstat i talernoter samt udskrivning af uddelingskopier eller notesider.',
  'product.slides.f12': 'Eksport til ODP, PPTX og PDF; åbn PowerPoint- og Impress-filer fra Drive.',
  'product.slides.f13': 'Automatisk lagring med fuld versionshistorik.',
  'product.pdf.f1':
    'Hurtig fremviser med disposition, miniaturer, fremhævet søgning, spring tilbage, fortsæt hvor du slap, mørkt og sepiapapir, autorulning og præsentationstilstand.',
  'product.pdf.f2':
    'Kommentarer: fremhæv, understreg, gennemstreg, kommentartråde, frihåndstegning, figurer, pile, egne stempler og kontrol af streg, fyld og gennemsigtighed.',
  'product.pdf.f3':
    'Tekstfelter, afstands- og arealmålinger, områdeklip og udtrækning af billeder.',
  'product.pdf.f4': 'Formularer: udfyld eksisterende felter, eller opret og rediger dine egne.',
  'product.pdf.f5':
    'Digitale underskrifter: underskriv med dit systemcertifikat (inkl. kvalificerede segl), og anmod om underskrifter fra personer i eller uden for din organisation.',
  'product.pdf.f6':
    'Signaturbekræftelsespanel med valgfri OCSP/CRL-tilbagekaldelseskontrol og understøttelse af EU’s tillidsliste.',
  'product.pdf.f7':
    'Permanent sløring: det, du markerer, forsvinder fra selve filen, ikke kun fra visningen.',
  'product.pdf.f8':
    'Visuel sideorganisering: flet, opdel i filer, udtræk, slet, omarranger, roter, flet skiftevis, opdel dobbeltsider, flere pr. ark og hæftelayout.',
  'product.pdf.f9':
    'Visuel beskæring eller automatisk fjernelse af hvide margener, sidenummerering (også Bates), sidehoveder, sidefødder, vandmærker, baggrunde og redigerbare metadata.',
  'product.pdf.f10':
    'Sammenligning af to PDF’er side om side og selektiv udskrivning af valgte sider.',
  'product.pdf.f11':
    'OCR-tekstlag, der gør scannede PDF’er søgbare (når din organisation slår Sytue AI til).',
  'product.pdf.f12': 'Adgangskodebeskyttede dokumenter og finkornede tilladelser.',
  'product.pdf.f13': 'Oplæsning med stemmestyring og fortryd for seneste redigeringer.',
  'product.pdf.f14':
    'Fuld lokal understøttelse af PDF’er i din krypterede Drive-boks: beskyt, slør, underskriv, sammenlign og certificer uden at forlade din enhed.',
  'product.calendar.f1':
    'Måneds-, uge-, valgfri 2-til-6-dages-, dags- og agendavisning med prikker i minikalenderen, “I dag”, 12/24-timers format, valgfri første ugedag og automatisk liveopdatering.',
  'product.calendar.f2': 'Ekstra tidszone vist side om side med din primære kalender.',
  'product.calendar.f3':
    'Fleksibel gentagelse (dagligt, ugentligt, månedligt hver N eller efter placering i måneden); rediger kun denne, denne og følgende eller alle.',
  'product.calendar.f4':
    'Påmindelser pr. begivenhed med udsættelse, direkte knap “Deltag i møde” og native systemvarsler, der lyder, selv når appen er lukket (også for delte kalendere).',
  'product.calendar.f5':
    'Invitationer med svar (deltager, måske, nej), indsæt flere deltagere med autofuldførelse fra Contacts, og skjul afviste begivenheder.',
  'product.calendar.f6':
    '“Find et tidspunkt”, der er ledigt for deltagerne, ledig/optaget-status, konfliktadvarsler og delbar tilgængelighed.',
  'product.calendar.f7': 'Lokaler og ressourcer, der kan bookes, med tilgængelighed i realtid.',
  'product.calendar.f8':
    'Delte kalendere med tilladelser, kalendersæt, standardkalender og kalendere, som andre deler med dig.',
  'product.calendar.f9':
    'Abonner på eksterne kalendere (ICS), importér .ics-filer, hav flere farvekodede kalendere, og farv enkelte begivenheder.',
  'product.calendar.f10':
    'Begivenhedsskabeloner, hurtig oprettelse, hurtige varighedsvalg, klikbare links og oprettelse af begivenheder direkte fra Mail eller Notepads.',
  'product.calendar.f11':
    'Dupliker en begivenhed, eller kopiér den til en anden dag eller kalender, og eksportér den som .ics eller til systemets kalender.',
  'product.calendar.f12': 'Udskriv din kalender, eller gem den som PDF.',
  'product.calendar.f13': 'Virker med alle CalDAV-klienter: Apple Calendar, Thunderbird og flere.',
  'product.calendar.f14': 'Offlinekø og native kalenderwidgets på computer og mobil.',
  'product.contacts.f1':
    'Adressebøger, inklusive din organisations fælles katalog og gruppering efter organisation.',
  'product.contacts.f2':
    'Et komplet kort: telefoner, mails, adresser, organisation, fødselsdag, mærkedage, daterede hurtignoter, relationer og foto.',
  'product.contacts.f3':
    'Panel med seneste interaktioner, der viser dine nyeste mails og Calendar-begivenheder med personen, plus kolleger i samme organisation.',
  'product.contacts.f4':
    'Etiketter (oprettes direkte, mens du tagger), favoritter og nyligt viste kontakter.',
  'product.contacts.f5':
    'Registrering og fletning af dubletter uden datatab, advarsel ved oprettelse hvis personen allerede findes, samt filter til ufuldstændige kort.',
  'product.contacts.f6':
    'Import og eksport af vCard og CSV; dupliker, kopiér kort eller link, del via mail eller eksportér en enkelt kontakt.',
  'product.contacts.f7':
    'Massehandlinger: kopiér mailadresser, vis telefonnumre eller planlæg et møde for et udvalg, plus papirkurv med fuld gendannelse.',
  'product.contacts.f8':
    'Øjeblikkelig søgning med operatorer, sortering efter efternavn og autofuldførelse, mens du skriver i Mail og Calendar.',
  'product.contacts.f9': 'Virker med alle CardDAV-klienter.',
  'product.contacts.f10':
    'Kommende fødselsdage og mærkedage fra din adressebog, med tilføjelse til Calendar med ét klik.',
  'product.contacts.f11':
    'Start et møde, send en SMS, eller kopiér en mailadresse uden at forlade kortet.',
  'product.contacts.f12': 'Klikbare relationer, der åbner den tilknyttede kontakt direkte.',
  'product.contacts.f13':
    'Tilgængelig offline på computer og mobil, med valgfri synkronisering til Sytue.',
  'product.notes.f1':
    'Indlejrede notesbøger med ikon, farve, favoritter og arkiv; fire visninger: frit lærred, kolonner, liste og etikettavle.',
  'product.notes.f2':
    'Dagbog med dags-, uge- og månedsvisning, “På denne dag” fra tidligere år, indlejret Calendar-agenda og hurtig indtastningssyntaks.',
  'product.notes.f3':
    'Samlet Opgaver-visning på tværs af alle notesbøger (afventende, fuldførte, annullerede, udsæt, før videre med delopgaver) og gentagne påmindelser, der virker, selv når appen er lukket.',
  'product.notes.f4':
    'Blokeditor med “/”- og “+”-menuer: infobokse, sammenklappelige sektioner, statusmærker, beslutninger, datoer, kolonner, kode med syntaksfremhævning, billeder og filer.',
  'product.notes.f5':
    'Frihåndstegning i enhver note med Apple Pencil, S Pen og andre penne (tryk, viskelæder og dobbelttryk), gemt rent som PNG med redigerbare streger.',
  'product.notes.f6':
    'Tolv typer noter: tekst, opgaver, links, farve, billede og levende henvisninger til Drive, Docus, Calendar, Rooms og andre noter.',
  'product.notes.f7':
    'Wiki-notelinks med “[[”, “@”-omtaler, tilbagelinks, inline Markdown, hurtig beregning med “=”, emojivælger (“:”) og trækhåndtag til at flytte eller omdanne blokke.',
  'product.notes.f8':
    'Sortérbare tabeller med overskriftsrækker, totaler, flettede celler og CSV kopiér/indsæt, plus afkrydsningsfelter, der kan krydses af uden at åbne editoren.',
  'product.notes.f9':
    'Skrivefokus: læsebredde, fokustilstand, ordmål, indholdsfortegnelse, læsetid, søg og erstat i en note eller notesbog samt egne skabeloner.',
  'product.notes.f10':
    'Noteværktøjer: flet noter, opdel ved overskrifter, omdan afkrydsningsfelter til opgaver, sammenlign versioner, beskyt noter og kopiér som Markdown.',
  'product.notes.f11':
    'Synlighed pr. notesbog: privat, personlig, organisation eller offentligt link.',
  'product.notes.f12':
    'End-to-end-kryptering til følsomme notesbøger, der låses problemfrit op med Sytue ID, plus inaktivitetslås: Sytue kan ikke læse dem.',
  'product.notes.f13':
    'Du bestemmer, hvilke notesbøger der kommer med i pakkens søgning, med filtre og seneste søgninger.',
  'product.notes.f14':
    'Eksportér en hel notesbog eller en enkelt note til HTML, PDF, Markdown og mere; importér sikkerhedskopier.',
  'product.notes.f15':
    'Del en note til en kanal i Rooms, slip eller indsæt for at oprette noter, og flyt eller dupliker notesbøger.',
  'product.notes.f16': 'Fuld offlinekø til hurtige noter og læsning af åbnede notesbøger.',
  'product.photos.tagline':
    'Dine fotos og en komplet ikke-destruktiv billededitor, uden at forlade Europa.',
  'product.photos.standard':
    'Originaler i Sytue Drive; ensartet redigeringsmotor i browser og native apps',
  'product.photos.p1':
    'Tidslinje efter dag, måned eller år, albummer, sammenligning side om side og end-to-end-krypteret galleri.',
  'product.photos.p2':
    'Ikke-destruktive lag, grupper, masker, blandingstilstande, lageffekter, justeringer og livefiltre.',
  'product.photos.p3':
    'Komplet retouchering, Gør flydende, maling med egne og ABR-pensler, netforvrængning, 360°-projektion og vektorpen.',
  'product.photos.p4':
    'Hver redigering er en opskrift: originalen i Drive røres aldrig, med forgrenet historik og snapshots.',
  'product.photos.f1':
    'Tidslinje grupperet efter dag, måned eller år med spring til dato, justeret layout, flervalg, minder, dubletfinder og sammenligning side om side af 2 til 10 fotos.',
  'product.photos.f2':
    'Albummer (opret, omdøb, fastgør, søg, sortér, forside), fuldskærmsfremviser med indstilleligt diasshow, valgfri AI-alt-tekst og albumforslag samt papirkurv med gendannelse.',
  'product.photos.f3':
    'Originalerne ligger i dit Sytue Drive, EXIF-data læses lokalt, end-to-end-krypterede fotos og albummer virker problemfrit, og eksport kører i fuld opløsning.',
  'product.photos.f4':
    'Ikke-destruktiv opskriftsmotor kompileret én gang i Go for identiske pixels i browseren, native computer-/mobilapps og servereksport i fuld opløsning.',
  'product.photos.f5':
    'Komplet lagstak: indlejrede grupper, klippemasker, gennemsigtighed, alle blandingstilstande, toneintervaller, lås, kæd, farvetags, søg, isolér, lagtilstande og 10 lageffekter.',
  'product.photos.f6':
    'Indsæt et andet gallerifoto som lag med egen redigering: flyt, skalér, skævvrid, rotér, spejlvend, gentag som mønster, klip som fyld eller brug som forskydningskort.',
  'product.photos.f7':
    'Komplette markeringer: rammer, frihånds-/polygon-/magnetlasso, tryllestav, markeringspensel, lokal motiv- og objektmarkering, efter farve, lys, kanal eller lag, forfiningspensel, gem og eksportér.',
  'product.photos.f8':
    'Ikke-destruktive masker: pensel, flertrinsforløb, luminans, farve, kanal, frekvensbånd, lagform og sammensatte masker — flytbare, drejelige og forfinbare.',
  'product.photos.f9':
    'Lys- og farvejusteringer: eksponering, niveauer, kurver, HSL pr. farve, omfarvning, kanalmixer, selektiv farve, forløbskort, opdelt toning, gråpunkt, objektivkorrektion, normalkort, forudindstillinger og 3D-LUT’er (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Livefiltre: Gaussisk, median, bilateral, punkt- og dybdeskarpheds-sløring, skarphed, detalje og støj, støv og ridser, spektral mønsterfjernelse, belysning, relief, raster, forvræng, Voronoi, forskyd og egne formler.',
  'product.photos.f11':
    'Komplet retouchering: lokalt indholdsbaseret fyld, pletfjernelse, lap, klon og heling (med skala, rotation, spejling eller kilde fra andet foto), udtvær, lysne/mørkne på tone, røde øjne, retoucheringslag og frekvensseparation.',
  'product.photos.f12':
    'Netbaseret Gør flydende: skub, oppust, knib, hvirvel, turbulens, klon, genskab og frys områder med valgfri styrke og penselprofil.',
  'product.photos.f13':
    'Malelag med 32 indbyggede pensler, pixelpensel, lys- eller pigmentblandingspensel, farveerstatning, udfyldning, baggrunds- og farveviskelæder, fortrydpensel, symmetri, stabilisator og to farver.',
  'product.photos.f14':
    'Egen penseleditor og kategorier: byg pensler fra bunden, et billede eller en markering, importér/eksportér .abr-pakker, og tegn med tryk, viskelæder og dobbelttryk på Apple Pencil, S Pen og andre penne.',
  'product.photos.f15':
    'Billedstørrelse (7 omsamplingsalgoritmer, inkl. pixel-art xBR og EPX, med DPI) og lærredsstørrelse; beskær til præcis størrelse, forhold, markering eller uden for rammen med hjælpelinjer, vis beskåret og ret op langs linje.',
  'product.photos.f16':
    'Ikke-destruktive geometrilag: Bézier-netforvrængning, ét- og toplansperspektiv, ankerpunkter og liveprojektion til at redigere skrå flader eller 360°-fotos lige forfra.',
  'product.photos.f17':
    '25 parametriske vektorformer med redigerbare mål, levende QR-koder, ensfarvede og forløbsfyld og -streger, stiplede linjer, ender, pilespidser, trykprofiler og tekstblokke.',
  'product.photos.f18':
    'Penværktøj og redigering af Bézier-knudepunkter (skarpe, bløde og automatiske), plus ikke-destruktive sammensatte former og booleske operationer (læg til, træk fra, snit, udelad, opdel og flet).',
  'product.photos.f19':
    'Linealer (med reel skala), hjælpelinjer, kolonner, margener, standard- og isometriske gitre, universel fastgørelse, afstands-/vinkel-/arealmåling, markørinfo, farveprøver og livescopes (histogram, bølgeform, parade, vektorscope, spektral tæthed).',
  'product.photos.f20':
    'Glidende zoom, panorering og rotation af lærredet med lup, navigator, gemte visninger, ekstra visning, pixelgitter og før/efter-gardin, plus forgrenet historiktræ (kan gemmes med fotoet) og snapshots.',
  'product.rooms.f1':
    'Offentlige og private kanaler i kategorier, direkte beskeder, grupper og samtaler på tværs af organisationer via globalt @brugernavn.',
  'product.rooms.f2':
    'End-to-end-krypterede beskeder på enheder via Matrix, låst automatisk op med Sytue ID, med automatisk nøglegendannelse og læsning offline under genforbindelse.',
  'product.rooms.f3':
    'Tråde, reaktioner, citater, omtaler, fastgjorte, gemte beskeder, gemte svar, kladder, påmindelser, flervalg og fortryd sletning.',
  'product.rooms.f4':
    'Formatering med en “Aa”-bjælke og genveje: fed, kursiv, kode, citater, lister, #kanallinks og URL’er.',
  'product.rooms.f5':
    'Vedhæftede filer, billeder med zoomfremviser, GIF’er og egne emoji; del filer fra Drive, eller gem krypterede vedhæftninger direkte i Drive.',
  'product.rooms.f6':
    'Talebeskeder, planlagt afsendelse, prioritet, læsekvittering, “set af” og sammenklappelige lange beskeder.',
  'product.rooms.f7': 'Skråstregskommandoer og kort: afstemninger og opgaver, der kan tildeles.',
  'product.rooms.f8':
    'Videoopkald i kanalen: kamera, skærm, ræk hånden op, chat, optagelse, tryk-for-at-tale, advarsel ved lydløs mikrofon, genveje og opkaldsvarighed.',
  'product.rooms.f9':
    'Planlagte møder, invitationslinks og eksterne forbindelser (inklusive Google Meet-links).',
  'product.rooms.f10': 'Bots, webhooks og integrationer med andre værktøjer.',
  'product.rooms.f11':
    'Personkort (status, mail, lokal tid, besked, opkald), tilstedeværelse, brugerdefineret status, notifikationer pr. kanal, skjulte forhåndsvisninger og lydindstillinger pr. enhed.',
  'product.rooms.f12':
    'Filter til kun ulæste kanaler, særskilt visning for Omtaler og direkte spring til en dato.',
  'product.rooms.f13': 'Søg i historikken og på tværs af hele pakken.',
  'product.rooms.f14': 'Realtid over WebSocket, med hurtig genforbindelse uden tabte beskeder.',
  'product.rooms.f15':
    'Hurtigt kanalskift med Ctrl+G, markér alt som læst, og tastaturgenveje med “?”.',
  'product.rooms.f16': 'Komplette native apps til computer og mobil med systemnotifikationer.',
  'product.cast.tagline':
    'Dine videoer og dine livestreams, på forespørgsel og i realtid, uden at forlade Europa.',
  'product.cast.standard':
    'HLS-afspilning i browseren; RTMP-indgang fra ethvert udsendelsesprogram',
  'product.cast.p1': 'Upload en video, vælg omkodningskvaliteter, og konverter til 8 formater.',
  'product.cast.p2':
    'Gå live fra udsendelsessoftware, browser eller app — eller optag og trim offline.',
  'product.cast.p3':
    'Fire synlighedsniveauer: offentlig, ikke listet, organisation eller bestemte personer.',
  'product.cast.p4':
    'Kapitler, undertekster, tidsstemplede noter, livechat og modererede kommentarer.',
  'product.cast.f1':
    'Upload videoer på op til 8 GiB med kø og fremgang, vælg omkodningskvaliteter og lagerestimat, mens originalen bevares.',
  'product.cast.f2':
    'Download originalen, eller konverter videoer til MP4, WebM, MOV, MKV, GIF, MP3, M4A eller Opus.',
  'product.cast.f3':
    'Adaptiv afspilning, der husker kvalitet, lydstyrke og hastighed (0,5× til 2×), billede-i-billede, biograftilstand, sleep-timer og egne undertekster.',
  'product.cast.f4':
    'Kapitler på tidslinjen, klikbare tidsstempler, billede-for-billede, gentag segment, gem eller kopiér et billede, og del fra et tidspunkt.',
  'product.cast.f5':
    'Livestreaming fra udsendelsessoftware via RTMP, med en personlig streamnøgle, der kan fornyes når som helst.',
  'product.cast.f6':
    'Gå live fra browser eller app med kamera-/mikrofonvælger og niveaumåler, eller optag uden at sende live og trim før udgivelse.',
  'product.cast.f7':
    'Skærmdeling i understøttede browsere, computersystemer og Android; optagelser af livestreams bliver automatisk til videoer på forespørgsel.',
  'product.cast.f8': 'En offentlig forside og en indekserbar kanal pr. organisation.',
  'product.cast.f9':
    'Ikke-listede links, videoer kun for organisationen eller adgang for bestemte personer via @brugernavn.',
  'product.cast.f10':
    'Livechat og trådede tidsstemplede kommentarer (søgbare og sortérbare), modereret af ejeren og organisationens administratorer.',
  'product.cast.f11':
    'Personligt bibliotek: fortsæt med at se, køen “Se senere”, private tidsstemplede noter, kapiteleditor og massehåndtering af videoer.',
  'product.cast.f12':
    'Tilpasselig indlejrbar afspiller og oEmbed til offentlige og ikke-listede videoer.',
  'product.cast.f13':
    'Lagerplads tæller med i din kvote i Sytue Drive; alt i Den Europæiske Union.',
  'product.cast.f14':
    '“Upload til Cast” fra Sytue Drive: en kopi af videoen går til Cast, og filen bliver i Drive.',
  'product.pages.tagline':
    'Din virksomheds websted og webshop, designet i en visuel editor og udgivet uden at forlade Europa.',
  'product.pages.standard':
    'Statisk, tilgængelig HTML og CSS uden tredjepartscookies; eksport til Astro',
  'product.pages.p1':
    'En visuel editor med rammer, der selv tilpasser sig computer, tablet og mobil.',
  'product.pages.p2':
    'Over 140 skabeloner efter branche, med rigtige tekster og fotos i det offentlige rum.',
  'product.pages.p3': 'En webshop med katalog, kurv og betaling til din virksomheds konto.',
  'product.pages.p4':
    'Dit eget domæne med automatisk certifikat eller en adresse på sites.sytue.eu.',
  'product.pages.f1':
    'Visuel editor med rammer, automatisk layout, genbrugelige komponenter og færdige sektioner.',
  'product.pages.f2':
    'Tre brudpunkter (computer, tablet og mobil), hver med sine egne justeringer.',
  'product.pages.f3': 'Besøgsstatistik uden cookies, direkte i webstedets dashboard.',
  'product.pages.f4':
    'Flersprogede websteder med adresser pr. sprog, hreflang og oversættelse med hjælp fra Sytue AI.',
  'product.pages.f5':
    'Billeder fra din computer, Sytue Drive eller Sytue Photos, med alternativ tekst, som du bliver bedt om, når du indsætter dem.',
  'product.pages.f6':
    'Webshop med varianter, lagerbeholdning, moms pr. produkt og betaling via Mollie, Adyen, Redsys eller Stripe.',
  'product.pages.f7':
    'Ordrer med en forenklet faktura udstedt af Sytue ERP og fortrydelse direkte fra webstedet.',
  'product.pages.f8':
    'Formularer med samtykke, en indbakke til beskeder og meddelelser til folk i din organisation.',
  'product.pages.f9':
    'Navngivne versioner, en forhåndsvisning bag et hemmeligt link og tilbagerulning til enhver tidligere udgivelse.',
  'product.pages.f10':
    'Eksport af koden til Astro, React, Next.js og native apps og af kataloget til Shopify, WooCommerce og andre platforme.',
  'product.pages.f11':
    'Indlejr levende skrivebeskyttede tabeller direkte fra Sytue Dashboards med tilbagekaldelige forbindelsestokens.',
  'product.bases.tagline':
    'Eksterne data, sammenkædede tabeller og interaktive rapporter, med rettigheder og fuld ændringslog.',
  'product.bases.standard':
    'Åbne SQL-, CSV- og JSON-forbindelser; skema og relationer sikres af selve databasen',
  'product.bases.p1':
    'Interaktive rapporter på et 16:9-lærred: diagrammer, kort, tabeller, matricer, udsnitsværktøjer og krydsfiltrering.',
  'product.bases.p2':
    'Fød tabeller fra PostgreSQL, MySQL, MariaDB, SQL Server eller REST API’er, med manuel eller planlagt opdatering.',
  'product.bases.p3':
    'Kunder, ordrer eller lager i sammenkædede tabeller med beregnede felter, visninger, formularer og brugerscripts.',
  'product.bases.p4':
    'Rollebaserede rettigheder, fuldt ændringsspor og åben eksport — dine data bliver i EU.',
  'product.bases.f1':
    'Tabeller med typede felter (tekst, tal, dato, afkrydsning, enkelt-/flervalg, vedhæftning, vurdering) og beregnede formelfelter.',
  'product.bases.f2':
    'Relationer mellem tabeller: kobl en ordre til sin kunde, og databasen lader ikke koblingen brydes.',
  'product.bases.f3':
    'Flersidede interaktive rapporter med træk-og-slip på 16:9-lærred: søjle-, liggende søjle-, linje-, område-, lagkage-, krans- og punktdiagrammer, KPI-kort, tabeller, matricer, udsnitsværktøjer og tekst.',
  'product.bases.f4':
    'Serverbaserede aggregeringer over hele tabellen med krydsfiltrering: klik på en søjle eller et segment for at filtrere resten af rapporten.',
  'product.bases.f5':
    'Eksterne datakilder: fød skrivebeskyttede tabeller fra PostgreSQL, MySQL, MariaDB, SQL Server eller REST API’er, med forhåndsvisning og manuel eller planlagt opdatering.',
  'product.bases.f6':
    'Gemte visninger i gitter-, tavle-, galleri- og diagramlayout, med flerkolonnesortering, relative datofiltre, sammenklappelige grupper, rækkefarver og kolonnetotaler.',
  'product.bases.f7':
    'Offentlige formularer med obligatoriske felter til at indsamle poster, og isolerede brugerscripts til at automatisere arbejdet i dine tabeller.',
  'product.bases.f8':
    'Tastaturstyret redigerbart gitter med massehandlinger over flere rækker, kopiér/udfyld celleområder, fortryd og gentag samt kommentarer med svar pr. post.',
  'product.bases.f9':
    'Skrivebeskyttede forbindelser med tilbagekaldelige tokens til at forespørge tabeller og visninger direkte fra Sytue Calcus og Sytue Webs.',
  'product.bases.f10':
    'Rettigheder pr. database og pr. tabel: ejer, redaktør, kommentator og læser.',
  'product.bases.f11':
    'Databaseskabeloner, duplikering af tabeller, CSV-import eller tilføjelse med kolonnematchning og eksport til CSV eller JSON.',
  'product.bases.f12':
    'Revisionsspor for hver ændring: hvem, hvilken post og hvilket felt, før og efter.',
  'product.cloud.f12': 'Forbrug, omkostninger og europæisk fakturering i samme konsol.',
  'product.cloud.f11': 'Medlemmer, API-tokens og en revisionslog, der kan eksporteres.',
  'product.cloud.f10': 'Privatlivsvenlig webanalyse uden cookies.',
  'product.cloud.f9': 'Planlagte opgaver og projektskabeloner.',
  'product.cloud.f8': 'En terminal ind i containeren; genstart eller sæt tjenesten på pause.',
  'product.cloud.f7': 'Livelogs, metrikker og overvågning med alarmer.',
  'product.cloud.f6': 'Miljøvariabler og hemmeligheder pr. miljø.',
  'product.cloud.f5': 'Egne domæner med automatisk TLS; omdirigeringer og headere.',
  'product.cloud.f4': 'S3-lager og administrerede funktioner.',
  'product.cloud.f3': 'Postgres-databaser med automatisk REST API og SQL-editor.',
  'product.cloud.f2':
    'En forhåndsvisning for hver PR og tilbagerulning til enhver udrulning med ét klik.',
  'product.cloud.f1':
    'Projekter fra dit repository (GitHub, GitLab eller dit eget Git) med en udrulning ved hvert push.',
  'product.console.f1':
    'Et dashboard med organisationens tilstand og det, der fortjener et blik i dag.',
  'product.console.f2':
    'Brugere: onboarding, suspendering, nulstilling af adgangskode og MFA, sessioner, aliasser og postkasse.',
  'product.console.f3':
    'Statiske grupper og regelbaserede dynamiske grupper; roller med tilladelser.',
  'product.console.f4': 'Privilegeret adgang (PIM): tidsbegrænset aktivering med godkendelse.',
  'product.console.f5':
    'SSO med SAML- eller OIDC-udbydere, med forbindelsestest; klargøring via SCIM.',
  'product.console.f6': 'Regler for betinget adgang og en oversigt over betroede enheder.',
  'product.console.f7':
    'Integrationer: OIDC-klienter, SAML og forbindelser til tredjeparter; udskiftning af produkter.',
  'product.console.f8': 'Flyt indhold: migrering fra andre udbydere.',
  'product.console.f9':
    'Dokumenteditor, kanaler i Rooms, regler for Rooms på tværs af organisationer og politikker for eksterne underskriftsanmodninger.',
  'product.console.f10':
    'Styring: retlige tilbageholdelser, følsomhedsetiketter, GDPR- og DSR-fortegnelser, indholdsmoderation og adgangskodepolitik.',
  'product.console.f11': 'Adgangsstyring pr. modul i Sytue ERP for hele din organisation.',
  'product.console.f12':
    'Revisionslog med CSV-eksport og videresendelse til dit SIEM; tjenestelogs.',
  'product.console.f13':
    'Dit eget domæne og brand: organisationens logo, accentfarve og maildomæne.',
  'product.console.f14':
    'Gennemgang af effektiv adgang, offboarding-arbejdsgange og masseværktøjer til konti.',
  'product.id.f1': 'Single sign-on (OpenID Connect og OAuth 2.0 med PKCE) til pakken og dine apps.',
  'product.id.f2':
    'Login låser den postkvantekrypterede boks op i Drive, Mail, Photos, Notepads og Rooms — din nøgle forlader aldrig din enhed i klartekst.',
  'product.id.f3': 'Adgangsnøgler (WebAuthn) og TOTP-MFA med gendannelseskoder.',
  'product.id.f4':
    'Log ind med mail, globalt @brugernavn eller bekræftet mobilnummer, og skift din personlige adresse, mens den gamle forbliver reserveret som alias.',
  'product.id.f5': 'App-adgangskoder til IMAP og klienter, der ikke understøtter OIDC.',
  'product.id.f6': 'Sessioner og enheder: tilbagekald én eller alle de andre.',
  'product.id.f7': 'SAML-føderation med din IdP og Sytue som SAML-IdP for andre apps.',
  'product.id.f8': 'Klargøring via SCIM fra dit katalog.',
  'product.id.f9': 'Invitationer, mail- og SMS-bekræftelse samt gendannelse af adgangskode.',
  'product.id.f10': 'En profil til iPhone og Mac (.mobileconfig) med ét tryk.',
  'product.id.f11': 'Adgangskodepolitikker og adgangsregler fastsat af organisationen.',
  'product.id.f12':
    'Selvbetjent GDPR-dataeksport, selvbetjent kontosletning med 30 dages fortrydelsesfrist, dynamisk klientregistrering (DCR) og standardiseret discovery.',
  'product.erp.f1': 'Fireogtyve moduler og seksogtredive modeller i én tjeneste og én database.',
  'product.erp.f2':
    'Modelkataloget er data: hvert modul angiver sine felter, sine tilstande og sine listekolonner.',
  'product.erp.f3':
    'Et nyt modul er én JSON-fil — ingen DDL, ingen migrering og ingen tabellåsning.',
  'product.erp.f4':
    'Ét API til alle seksogtredive modeller og én brugerflade med gemte visninger, Kanban-tavler, kalendervisning og brugerdefinerede kolonner.',
  'product.erp.f5': 'Dobbelt bogholderi med beløb i hele cent; ikke ét eneste flydende tal.',
  'product.erp.f6':
    'Databasen kontrollerer balancen, når transaktionen bekræftes, ikke applikationskoden.',
  'product.erp.f7':
    'Afsluttede posteringer er uforanderlige: de kan ikke redigeres, slettes eller få nye linjer, med regnskabsperiodeafslutning.',
  'product.erp.f8':
    'Ét bilag, én postering: et nyt forsøg eller to åbne faner kan ikke fordoble omsætningen.',
  'product.erp.f9':
    'Spansk og europæisk fakturering: manipulationssikker VERI*FACTU-kædning, Facturae- og UBL-e-fakturaer, kreditnotaer, PDF-generering og udsendelse pr. mail.',
  'product.erp.f10':
    'Tilgodehavender, kreditorer og rapporter: aldersfordeling, massebetalingspåmindelser, likviditetsprognose, Norma 43-bankimport, hovedbog, råbalance, resultatopgørelse og balance.',
  'product.erp.f11':
    'Indbygget kassesystem (POS): katalog, kurv, stregkodescanning, kontant- og kortbetaling, parkerede salg og kasseoptælling ved lukning.',
  'product.erp.f12':
    'Tilladelser pr. modul og handling, godkendelsesflows, eksterne forbindelser (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards og valgfri Sytue AI med bekræftelse.',
  'product.erp.f13':
    'Fælles betegnelser findes på alle 26 sprog, og et uoversat felt forhindrer tjenesten i at starte.',
  'product.erp.f14':
    'Indeksbaserede lister: den første side af tyve tusind rækker leveres på under et millisekund.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Downloads — Sytue One til computer og mobil',
  'meta.downloads.description':
    'Native Sytue One-apps til macOS, Windows, Linux, iOS og Android. Hele pakken på din enhed, med hvert systems egne integrationer.',
  'downloads.overline': 'Apps',
  'downloads.h1': 'Sytue One på din enhed',
  'downloads.intro':
    'Rigtige apps til computer og mobil: de installeres, virker 100 % offline uden konto (forbindelse til Sytue er valgfri, med guidet upload af lokale data), giver besked via systemet og åbner filer direkte fra din maskine.',
  'downloads.desktop.title': 'Computer',
  'downloads.desktop.body':
    'Native applikationer tegnet direkte på dit grafikkort — ingen indlejret browser, hurtig opstart, signerede automatiske opdateringer, interaktive systemwidgets og fuld offlinebrug.',
  'downloads.apps.title': 'Kun det, du har brug for',
  'downloads.apps.body':
    'Sytue One rummer hele arbejdsdagen. Hvis du kun vil have drevet, kan Sytue Drive installeres for sig.',
  'downloads.includes': 'Indeholder:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Native iOS- og Android-apps med offlinetilstand, interaktive startskærmswidgets, systemnotifikationer, understøttelse af Apple Pencil og S Pen samt fleksible layout til tablets og foldbare enheder.',
  'downloads.selfhost.title': 'Har din organisation sit eget domæne?',
  'downloads.selfhost.body':
    'De indbyggede apps forbinder til sytue.eu. Hvis din organisation har sin egen installation, så log ind med browseren på dens domæne: pakken fungerer på samme måde på nettet.',
  'downloads.yourSystem': 'Dit system',
  'downloads.signInToGet': 'Log ind for at downloade',
  'downloads.direct': 'Download {format}',
  'downloads.checksums': 'Bekræft SHA-256-kontrolsummer',
  'downloads.store': 'Se i {format}',
  'downloads.soon': 'Kommer snart i {format}',
  'downloads.browser.text':
    'Foretrækker du browseren? Hele pakken fungerer på samme måde på nettet, uden at installere noget:',
  'downloads.browser.link': 'åbn Sytue One',
  'platform.macos.req': 'macOS 11 eller nyere · Apple Silicon og Intel',
  'platform.windows.req': 'Windows 10 eller nyere · 64-bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bit',
  'platform.ios.req': 'iOS 14 eller nyere',
  'platform.android.req': 'Android 6.0 eller nyere',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Hver app i pakken er vores egen tjeneste, bygget på åbne, offentliggjorte protokoller.',
  'footer.products': 'Produkter',
  'footer.resources': 'Ressourcer',
  'footer.legal': 'Juridisk',
  'footer.suite': 'Pakken',
  'footer.downloads': 'Download apps',
  'footer.sales': 'Kontakt salg',
  'footer.privacy': 'Privatliv og GDPR',
  'footer.accessibility': 'Tilgængelighed',
  'footer.openSource': 'Open source',
  'footer.legalNotice': 'Juridisk meddelelse',
  'footer.terms': 'Vilkår',
  'footer.copyright':
    '© {year} Sytue · Data hostet i EU (Scaleway fr-par / nl-ams · egen zone i Madrid).',
  'footer.privacyNotice':
    'Vi sælger ikke dine data og deler dem ikke med tredjeparter. Vi bruger dem ikke til profilering, reklamer eller til at træne eller forbedre vores eller andres tjenester. De er krypteret under overførsel og i hvile og forlader kun vores europæiske infrastruktur, når det er strengt nødvendigt for at fakturere dig, for at give dig besked, mens appen er lukket (push-tjenesten ser kun din enhed og tidspunktet, aldrig indholdet), og i de integrationer, du selv aktiverer, hvor tredjeparten beder om dit samtykke til de data, der bruges.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Siden blev ikke fundet — Sytue One',
  'notFound.overline': 'Fejl 404',
  'notFound.title': 'Vi kunne ikke finde denne side',
  'notFound.body': 'Linket kan være ændret. Gå tilbage til forsiden, eller udforsk pakken.',
  'notFound.home': 'Tilbage til forsiden',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Juridisk meddelelse — Sytue One',
  'meta.legal.description':
    'Identifikationsoplysninger om ejeren af www.sytue.eu og af tjenesten Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Juridisk meddelelse',
  'aviso.intro':
    'I overensstemmelse med artikel 10 i den spanske lov 34/2002 af 11. juli om informationssamfundstjenester og elektronisk handel (LSSI) er dette identifikationsoplysningerne om ejeren af dette websted og af tjenesten Sytue One.',
  'aviso.review.body':
    'Registeroplysningerne i denne meddelelse er kontrolleret i handelsregistret. Resten af teksten er under juridisk gennemgang, og ordlyden kan ændre sig, uden at det, den beskriver, ændrer sig.',
  'aviso.owner.title': 'Ejer',
  'aviso.owner.name': 'Firmanavn',
  'aviso.owner.form': 'Selskabsform',
  'aviso.owner.formValue':
    'Anpartsselskab med én ejer (sociedad limitada unipersonal) efter spansk ret',
  'aviso.owner.nif': 'Skatte-id (NIF)',
  'aviso.owner.address': 'Hjemsted',
  'aviso.owner.registry': 'Registrering',
  'aviso.owner.registryValue':
    'Handelsregistret i Madrid (Registro Mercantil de Madrid), afsnit 8, blad M-887153, registrering 1',
  'aviso.owner.email': 'Mail',
  'aviso.owner.web': 'Websted',
  'aviso.scope.title': 'Formål',
  'aviso.scope.body':
    'Dette websted præsenterer pakken Sytue One og giver adgang til dens apps. Brugen af tjenesten er underlagt servicevilkårene og behandlingen af personoplysninger privatlivspolitikken, som begge er linket i bunden af hver side.',
  'aviso.ip.title': 'Immaterielle rettigheder',
  'aviso.ip.body':
    'Indholdet på dette websted (tekster, design, kode samt varemærkerne og logoerne Sytue og Sytue One) tilhører Sytue Projects, S.L. eller bruges under licens. Navne på tredjepartsprodukter, der vises som kompatibilitetsreferencer, er varemærker tilhørende deres ejere.',
  'aviso.liability.title': 'Ansvar',
  'aviso.liability.body':
    'Sytue Projects, S.L. bestræber sig på at holde dette websted tilgængeligt og opdateret uden at garantere, at der ikke forekommer afbrydelser eller fejl. Selskabet er ikke ansvarligt for indholdet på tredjepartswebsteder, som der linkes til.',
  'aviso.law.title': 'Gældende ret',
  'aviso.law.body':
    'Denne meddelelse er underlagt spansk ret. Er du forbruger, bevarer du de rettigheder og det værneting, som loven i dit bopælsland i Den Europæiske Union giver dig.',
  'aviso.updated': 'Senest opdateret: september 2026.',
  'meta.accessibility.title': 'Tilgængelighedserklæring — Sytue One',
  'meta.accessibility.description':
    'Hvor tilgængelige pakken Sytue One og dette websted er, hvad vi måler, hvad der stadig halter, og hvordan du fortæller os det.',
  'a11y.title': 'Tilgængelighedserklæring',
  'a11y.intro':
    'Sytue ønsker, at alle kan bruge Sytue One og dette websted, uanset hvilke hjælpemidler de bruger. Denne erklæring omfatter www.sytue.eu og pakkens webapps.',
  'a11y.standard.title': 'Den standard, vi arbejder efter',
  'a11y.standard.body':
    'Vi designer og udvikler efter WCAG 2.1 niveau AA, det niveau, som den europæiske standard EN 301 549 og den europæiske tilgængelighedslov (direktiv (EU) 2019/882) henviser til.',
  'a11y.status.title': 'Overensstemmelsesstatus',
  'a11y.status.body':
    'Delvist i overensstemmelse: det meste af pakken opfylder standarden, og de dele, der er nævnt nedenfor, opfylder den endnu ikke fuldt ud. Vi har endnu ikke fået udført en uafhængig revision.',
  'a11y.measures.title': 'Hvad vi gør for at nå dertil',
  'a11y.measures.design':
    'Ét designsystem til hele pakken: tekstfarver med kontrolleret kontrast, en synlig fokusmarkering på alle kontroller og betjening af menuer, dialoger og lister med tastaturet.',
  'a11y.measures.ci':
    'Automatiske tilgængelighedstjek (Lighthouse) kører i integrationspipelinen ved hver ændring af det offentlige websted.',
  'a11y.measures.system':
    'Brugerfladen følger dine systemindstillinger: mørkt eller lyst tema, reduceret bevægelse og tekststørrelse, uden faste pixelstørrelser i formularfelter.',
  'a11y.measures.text':
    'Alle billeder, ikoner og tomme tilstande har et tekstalternativ, og hver side angiver sit sprog, så skærmlæsere udtaler den korrekt.',
  'a11y.limits.title': 'Kendte begrænsninger',
  'a11y.limits.body':
    'Regnearkets gitter, slidelærredet og kommentering af PDF’er er komplekse editorer, der stadig kræver arbejde, før de kan betjenes fuldt ud med tastatur og skærmlæser. Dokumenter og filer, som brugerne uploader, vises, som de er, og tilpasses ikke af os.',
  'a11y.feedback.title': 'Fortæl os, hvad der ikke virker',
  'a11y.feedback.body':
    'Hvis noget i pakken eller på dette websted er svært eller umuligt for dig at bruge, så skriv til os, så undersøger vi det og vender tilbage:',
  'a11y.enforcement.title': 'Hvis du ikke er tilfreds',
  'a11y.enforcement.body':
    'Hvis du har meldt en barriere og ikke er tilfreds med vores svar, kan du kontakte den myndighed, der har ansvaret for tilgængelighed i dit land efter den europæiske tilgængelighedslov.',
  'a11y.updated':
    'Denne erklæring er skrevet i september 2026 og revideres, når pakken ændrer sig væsentligt.',
  'meta.openSource.title': 'Open source — Sytue One',
  'meta.openSource.description':
    'Sytue bygger næsten alt fra bunden, men genopfinder ikke det, der allerede fungerer godt. De open source-projekter, som pakken bygger på.',
  'oss.title': 'Open source',
  'oss.intro':
    'Sytue bygger næsten alt fra bunden: mailen, editorerne, kalenderen. Men det genopfinder ikke det, der allerede fungerer godt. Her er de open source-projekter, som nogle dele af pakken bygger på.',
  'oss.livekit.body': 'Lyd og video i realtid til opkald i Sytue Rooms kører på LiveKit.',
  'oss.postgres.body':
    'Hver tjeneste i pakken gemmer sine data i PostgreSQL, én database pr. organisation.',
  'meta.privacy.title': 'Privatliv og GDPR — Sytue One',
  'meta.privacy.description':
    'Sådan behandler Sytue One personoplysninger: dataansvarlig, oplysninger, retsgrundlag, opbevaring, databehandlere, sikkerhed, internationale overførsler og dine rettigheder efter GDPR.',
  'legal.overline': 'Juridisk',
  'legal.updated': 'Senest opdateret: juli 2026.',
  'legal.review.title': 'Under juridisk gennemgang.',
  'privacy.title': 'Privatliv og GDPR',
  'privacy.review.body':
    'Denne politik beskriver præcis, hvordan vi behandler data i dag. De konkrete opbevaringsperioder tilføjes i den endelige version, som vores juridiske team gennemgår.',
  'privacy.controller.title': 'Dataansvarlig',
  'privacy.controller.body':
    'Sytue Projects, S.L. (spansk skatte-id B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; registreret i handelsregistret i Madrid, afsnit 8, blad M-887153) er som udbyder af pakken Sytue One dataansvarlig for data om tjenestens konti og organisationer. Kontakt vedrørende databeskyttelse:',
  'privacy.data.title': 'Hvilke data vi behandler',
  'privacy.data.account.label': 'Kontodata:',
  'privacy.data.account.body':
    'navn, mailadresse og organisation, administreret af Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Din organisations indhold:',
  'privacy.data.content.body':
    'mail, filer, dokumenter, kalender og beskeder, som din organisation hoster i pakken. Det indhold tilhører din organisation.',
  'privacy.data.technical.label': 'Tekniske driftsdata:',
  'privacy.data.technical.body':
    'adgangslogs og forbindelsesdata, der er nødvendige for sikkerhed, forebyggelse af misbrug og drift af tjenesten.',
  'privacy.data.note':
    'Vi sælger ikke data og bruger dem ikke til reklamer. Den infrastruktur og lagring, som Sytue administrerer, er i Den Europæiske Union (Scaleway, regionerne fr-par og nl-ams samt en lokal zone i Madrid), med kryptering under overførsel (TLS 1.3) og lagring. Forbindelser til eksterne tjenester sender de data, du godkender, til deres udbyder i henhold til udbyderens placering og vilkår.',
  'privacy.basis.title': 'Retsgrundlag',
  'privacy.basis.body':
    'Behandlingen hviler på retsgrundlagene i artikel 6 i GDPR: opfyldelse af servicekontrakten med din organisation, vores legitime interesse i sikkerhed og forebyggelse af misbrug, overholdelse af retlige forpligtelser og, hvor det udtrykkeligt er anmodet, dit samtykke. Detaljerne pr. grundlag og pr. behandling kommer med i den endelige tekst.',
  'privacy.retention.title': 'Opbevaring',
  'privacy.retention.body':
    'Vi opbevarer kontodata og indhold, så længe din organisation har tjenesten aktiv. Når en konto eller organisation lukkes, slettes eller anonymiseres dataene inden for en rimelig frist, bortset fra det, vi skal opbevare efter loven (f.eks. fakturering). Tekniske driftslogs slettes med jævne mellemrum. De konkrete frister pr. kategori fremgår af den endelige version. Anmeldelser af indhold opbevares, mens de er åbne, og slettes tolv måneder efter, at de er afgjort.',
  'privacy.processors.title': 'Databehandlere og underdatabehandlere',
  'privacy.processors.body':
    'Vores infrastrukturudbyder er Scaleway (regionerne fr-par og nl-ams), som fungerer som databehandler og udelukkende opererer i Den Europæiske Union; derudover driver vi en egen zone i Madrid (Spanien) i egne lokaler. Til betaling af abonnementer bruger vi Mollie B.V. (Nederlandene), som kun behandler de data, der er nødvendige for betalingen. Vi bruger ingen underdatabehandlere uden for EØS. Listen over underdatabehandlere offentliggøres og holdes opdateret, med varsel før hver tilføjelse.',
  'privacy.security.title': 'Sikkerhed',
  'privacy.security.body':
    'Vi anvender tekniske og organisatoriske foranstaltninger i overensstemmelse med GDPR: kryptering under overførsel (TLS 1.3) og i hvile, adskillelse mellem organisationer (multi-tenant med sikkerhed på rækkeniveau), stærk godkendelse (MFA/WebAuthn), logning af adgang og mindste privilegium. Intet system er ufejlbarligt: hvis et brud berører dig, giver vi dig besked inden for de frister, forordningen fastsætter.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Vi bruger kun tekniske cookies, der er nødvendige for single sign-on og sessionssikkerhed. Vi bruger ingen reklamecookies eller sporingscookies fra tredjeparter, så der er ingen samtykkemur for sporing.',
  'privacy.transfers.title': 'Internationale overførsler',
  'privacy.transfers.body':
    'Den behandling og hosting, som Sytue administrerer, sker i regioner i Den Europæiske Union. Eksterne forbindelser, som brugeren aktiverer, sender godkendte data til deres udbyder; placeringen afhænger af udbyderen og dennes konfiguration. Notifikationer, der sendes, mens appen eller browseren er lukket, kan også bruge eksterne tjenester. Enhedens push-tjeneste (Google, Mozilla eller Apple, afhængigt af din browser eller telefon) ser en anonym identifikator for din enhed og tidspunktet for hver notifikation — aldrig indholdet, som rejser end-to-end-krypteret og på iOS sendes tomt. Du kan slå notifikationer fra, og så forlader ikke engang det EU.',
  'privacy.rights.title': 'Dine rettigheder',
  'privacy.rights.body1':
    'GDPR giver dig ret til indsigt, berigtigelse, sletning, indsigelse, begrænsning af behandling og dataportabilitet. Du kan udøve dem ved at skrive til',
  'privacy.rights.body2':
    '; vi svarer inden for de frister, forordningen fastsætter. Du har også ret til at klage til',
  'privacy.rights.authority': 'din tilsynsmyndighed',
  'privacy.dpo.title': 'Databeskyttelsesrådgiver (DPO)',
  'privacy.dpo.body':
    'Ved spørgsmål om databeskyttelse, eller for at kontakte vores databeskyttelsesrådgiver:',
  'privacy.minors.title': 'Mindreårige',
  'privacy.minors.body':
    'Sytue One er en tjeneste til organisationer og professionel brug; den er ikke rettet mod mindreårige, og vi indsamler ikke bevidst data om mindreårige.',
  'privacy.changes.title': 'Ændringer i denne politik',
  'privacy.changes.body':
    'Hvis vi opdaterer denne politik, ændrer vi datoen for “senest opdateret”, og hvis ændringerne er væsentlige, giver vi dig besked via tjenestens kanaler, før de træder i kraft.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Servicevilkår — Sytue One',
  'meta.terms.description':
    'Servicevilkår for Sytue One: udbyder, omfang, konti og organisationer, acceptabel brug, tilgængelighed, dine data, immaterielle rettigheder og gældende ret.',
  'terms.title': 'Servicevilkår',
  'terms.review.body':
    'Disse vilkår beskriver tjenesten og brugen af den præcis, som den fungerer i dag. De konkrete kontraktvilkår (serviceniveau, ansvar og værneting) tilføjes i den endelige version, som vores juridiske team gennemgår.',
  'terms.provider.title': 'Hvem leverer tjenesten',
  'terms.provider.body':
    'Sytue One leveres af Sytue Projects, S.L. (spansk skatte-id B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; registreret i handelsregistret i Madrid, afsnit 8, blad M-887153) fra infrastruktur, der udelukkende er placeret i Den Europæiske Union (Scaleway, regionerne fr-par og nl-ams, og en egen zone i Madrid), og er underlagt EU-retten.',
  'terms.scope.title': 'Tjenestens omfang',
  'terms.scope.body':
    'Sytue One er en produktivitetspakke til organisationer: identitet (Sytue ID), mail, filer, dokumenter, kalender, kontakter og beskeder med videoopkald. Tjenesten indgås pr. organisation.',
  'terms.accounts.title': 'Konti og organisationer',
  'terms.accounts.body':
    'Hver organisation administrerer sine brugere, grupper og tilladelser via Sytue ID (SSO + MFA). Organisationens administration er ansvarlig for at oprette og fjerne konti og for den brug, der sker af tjenesten via dem.',
  'terms.use.title': 'Acceptabel brug',
  'terms.use.body':
    'Du accepterer at bruge tjenesten lovligt og ikke til ulovlig aktivitet, spam, spredning af malware, krænkelse af tredjeparters rettigheder eller nogen brug, der bringer sikkerheden eller tilgængeligheden af tjenesten for andre organisationer i fare.',
  'terms.availability.title': 'Tilgængelighed og support',
  'terms.availability.body1':
    'Vi arbejder for høj tilgængelighed og udfører løbende vedligeholdelse og forbedringer. Konkrete serviceniveauforpligtelser (SLA), hvor de gælder for dit abonnement, fremgår af serviceaftalen. Support ydes via',
  'terms.data.title': 'Dine data',
  'terms.data.body1':
    'Det indhold, din organisation hoster i pakken, tilhører din organisation. Pakken er bygget på åbne standarder (OIDC, JMAP, CalDAV, CardDAV, WebDAV), så dine data forbliver flytbare, og du kan tage dem med dig. Behandlingen af personoplysninger er beskrevet på siden',
  'terms.ip.title': 'Immaterielle rettigheder',
  'terms.ip.body':
    'Softwaren Sytue One er Sytues eget værk og er beskyttet af de relevante immaterielle rettigheder. Du bevarer ejendomsretten til det indhold, din organisation hoster i pakken; vi behandler det kun for at levere tjenesten.',
  'terms.liability.title': 'Ansvar',
  'terms.liability.body':
    'Vi gør alt for en pålidelig og sikker tjeneste. De gældende garantier og ansvarsbegrænsninger fremgår af serviceaftalen; intet i disse vilkår udelukker ansvar, som loven ikke tillader at udelukke.',
  'terms.contact.title': 'Aftale og kontakt',
  'terms.contact.body1':
    'For aftalevilkår, priser pr. organisation eller spørgsmål om tjenesten kan du skrive til',
  'terms.changes.title': 'Ændringer',
  'terms.changes.body':
    'Vi kan opdatere disse vilkår for at afspejle ændringer i tjenesten eller lovgivningen. Hvis ændringerne er væsentlige, giver vi dig besked via tjenestens kanaler, før de træder i kraft, og opdaterer datoen for “senest opdateret”.',
  'terms.law.title': 'Gældende ret',
  'terms.law.body':
    'Tjenesten er underlagt EU-retten og retten i udbyderens land. Det konkrete værneting for bilæggelse af uoverensstemmelser fastsættes i den endelige tekst. Uanset dette bevarer du din ret til at klage til din tilsynsmyndighed for databeskyttelse.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: den suveræne europæiske produktivitetspakke. Identitet, mail, filer, dokumenter, kalender, chat, videoopkald og en PaaS, 100 % i EU.',
  'seo.org.slogan': 'Din produktivitet, suveræn og europæisk.',
  'seo.website.alternateName': 'Sytue One — Europæisk office',
  'seo.office.appName': 'Sytue One — Europæisk office',
  'seo.software.description':
    'Suveræn europæisk produktivitetspakke: mail (JMAP), filer (WebDAV), fælles dokumenter, kalender (CalDAV), kontakter (CardDAV), chat, videoopkald og en PaaS. SSO med Sytue ID.',
  'seo.software.keywords':
    'europæisk office, europæisk kontorpakke, tekstbehandling, regneark, præsentationer, PDF-editor, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Single sign-on (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Mail, filer, dokumenter, kalender, kontakter, chat og videoopkald',
  'seo.software.f3': 'Platform til udrulning og administrerede data',
  'seo.software.f4': 'Data 100 % i EU (Scaleway)',
  'seo.offer.description': 'Gratis prøveperiode, intet kort påkrævet.',
  'seo.downloads.description':
    'Native apps til Sytue One-pakken til computer (macOS, Windows, Linux) og mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, til én person',
  'home.pricing.personal.freeBody':
    'Mail, filer, fotos, dokumenter, kalender, kontakter, noter og rum. Intet kort og ingen tidsbegrænsning.',
  'home.pricing.personal.note':
    'Din organisation er din mail: ingen administration af organisationen, ERP eller Dashboards, og alt det andet, inklusive Sytue Admin til dine integrationer og migreringer.',
  'home.pricing.personal.cta': 'Opret en gratis konto',
  'grid.orgOnly': 'Kun organisationer',
  'grid.enDesarrollo': 'Under udvikling',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB pr. bruger',
  'home.pricing.paidBody':
    'Til organisationer og også til en enkelt person. Hele pakken, med Sytue ERP, Sytue Dashboards og Sytue Admin til at drive din organisation.',
  'home.pricing.thirdParty':
    'Alle abonnementer lader dig forbinde dit eget lager: Google Drive, Microsoft OneDrive, en S3-bucket (Scaleway, OVH, Hetzner, Wasabi, MinIO), en WebDAV-server som Nextcloud eller Internxt eller din NAS i egne lokaler —uden åbne porte, via en Sytue-tunnel—. Backup og gendannelse af data i forbundne lagre er kundens (dit) ansvar, og Sytue® fritages for ethvert ansvar for datatab i lagre, der er forbundet med Sytue®.',
  'home.pricing.soon': 'Kommer snart',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB pr. bruger',
  'home.pricing.enterprise.support': 'Med Premium-support.',
  'home.pricing.education': 'Uddannelsesinstitutioner: 50 % rabat på Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europæisk office',
  'home.office.title': 'Det europæiske kontorpakke-alternativ, bygget fra bunden',
  'home.office.body':
    'Docus, Calcus, Diapos og CertiPDF kører på Sytues egen kontormotor — uden tredjepartsmotorer — med indbygget understøttelse af DOCX, XLSX, PPTX, ODF og PDF i browseren og i native desktop-apps.',
  'home.office.cta': 'Udforsk Sytues europæiske office',
  'productPage.officeSuite.title': 'En del af Sytues europæiske office',
  'productPage.officeSuite.body':
    'Dokumenter, regneark, præsentationer og PDF deler samme europæiske motor, Drive-lager og samarbejde i realtid.',
  'productPage.officeSuite.link': 'Se hele det europæiske office',
  'meta.office.title': 'Europæisk office — Sytue One: kontorpakke 100 % i EU',
  'meta.office.description':
    'Sytue One er den suveræne europæiske kontorpakke i EU: dokumenter, regneark, præsentationer, PDF, mail og Drive. Kompatibel med Word, Excel, PowerPoint og ODF.',
  'office.overline': 'Europæisk office',
  'office.h1': 'Den europæiske kontorpakke bygget fra bunden i EU',
  'office.intro':
    'Dokumenter, regneark, præsentationer og PDF i én suveræn europæisk kontorpakke, integreret med mail, cloudfiler, kalender og videoopkald. Åbn og gem Word-, Excel-, PowerPoint- og OpenDocument-filer i browseren eller i native desktop- og mobilapps.',
  'office.note':
    'Gratis personlig plan (5 GB, intet kort). Egen kontormotor. 100 % EU-infrastruktur.',
  'office.apps.title': 'Fire kontoreditorer og hele arbejdspladsen',
  'office.apps.subtitle':
    'Hver editor er skrevet fra bunden af Sytue og gemmer automatisk i dit europæiske Drive med versionshistorik og redigering i realtid.',
  'office.apps.docs.summary':
    'Tekstbehandling med typografier, tabeller, referencer, brevfletning, sporing af ændringer og eksport til DOCX, ODT og PDF.',
  'office.apps.sheets.summary':
    'Regneark med formler, pivottabeller, diagrammer, Problemløser, makroer og fuld kompatibilitet med XLSX, ODS og PDF.',
  'office.apps.slides.summary':
    'Præsentationer med organisationstemaer, SmartArt, præsentationsvisning og eksport til PPTX, ODP og PDF.',
  'office.apps.pdf.summary':
    'Indbygget PDF-fremviser og -editor: noter, formularer, signaturer, permanent overstregning og sidehåndtering.',
  'office.connected.title': 'Resten af kontoret, integreret fra start',
  'office.compat.title': 'Åbne formater og ægte kontorkompatibilitet',
  'office.compat.subtitle':
    'Arbejd gnidningsfrit med Microsoft Office- og OpenDocument-filer uden at opgive europæisk datasuverænitet eller åbne standarder.',
  'office.compat.colApp': 'Program',
  'office.compat.colRole': 'Kontorfunktion',
  'office.compat.colFormats': 'Kompatible formater og standarder',
  'office.compat.docsRole': 'Tekstdokumenter',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Regneark',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Præsentationer',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-dokumenter',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formularer, noter, signaturer, sløring',
  'office.compat.suiteRole': 'Mail, filer, kalender og kontakter',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrering fra Microsoft 365 og Google Workspace',
  'office.pillars.title': 'Derfor vælger flere Sytue som europæisk office',
  'office.pillars.engine.title': 'Egen europæisk kontormotor',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos og CertiPDF er original software skrevet fra bunden i EU af Sytue Projects, S.L. — ikke en omdøbt fork af tredjepartsmotorer.',
  'office.pillars.eu.title': '100 % hostet i Den Europæiske Union',
  'office.pillars.eu.body':
    'Alle data bliver i Scaleways europæiske regioner (Paris og Amsterdam) og vores on-premise-zone i Madrid efter GDPR, uden underdatabehandlere uden for EØS og uden reklameprofiler.',
  'office.pillars.native.title': 'Web og rigtige native apps',
  'office.pillars.native.body':
    'Arbejd i enhver browser eller installer de native desktop-apps til Windows, macOS, Ubuntu og Linux samt mobilapps til iOS og Android — hurtig opstart uden indlejret browser.',
  'office.pillars.migration.title': 'Hjælpet migrering og eget lager',
  'office.pillars.migration.body':
    'Flyt mail, filer, kalendere og kontakter fra Microsoft 365 eller Google Workspace, eller tilslut Google Drive, Microsoft OneDrive, Nextcloud, en S3-bucket eller din lokale NAS.',
  'office.faq.title': 'Ofte stillede spørgsmål om Sytues europæiske office',
  'office.faq.q1': 'Hvad indeholder Sytue Ones europæiske kontorpakke?',
  'office.faq.a1':
    'Sytue One samler fire egenudviklede kontoreditorer — Sytue Docus (dokumenter), Sytue Calcus (regneark), Sytue Diapos (præsentationer) og Sytue CertiPDF (PDF) — sammen med Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms og Sytue ID med ét login.',
  'office.faq.q2':
    'Er den kompatibel med Microsoft Office (Word, Excel, PowerPoint) og OpenDocument?',
  'office.faq.a2':
    'Ja. Docus, Calcus og Diapos åbner, redigerer og eksporterer både Microsoft Office-formater (DOCX, XLSX, PPTX) og OpenDocument-formater (ODT, ODS, ODP) samt PDF. CertiPDF håndterer PDF ISO 32000 direkte.',
  'office.faq.q3': 'Er dette europæiske office gratis, eller hvad koster det?',
  'office.faq.a3':
    'Der findes en varig gratisplan til én person med 5 GB lager uden kort og uden tidsbegrænsning. For organisationer koster Pro 5 € pr. bruger pr. måned (200 GB, 50 % rabat til uddannelse) og Enterprise 25 € pr. bruger pr. måned (1 TB), ekskl. moms.',
  'office.faq.q4': 'Hvordan adskiller Sytues kontormotor sig fra andre europæiske pakker?',
  'office.faq.a4':
    'Sytue ompakker eller forker ikke tredjepartsmotorer. Hver editor — Docus, Calcus, Diapos og CertiPDF — og hver tjeneste i pakken er europæisk originalsoftware på åbne protokoller og formater.',
  'office.faq.q5': 'Hvor gemmes dokumenterne, og hvordan overholdes GDPR?',
  'office.faq.a5':
    'Al administreret infrastruktur og lagring kører udelukkende i EU: Scaleway-regioner i Paris (fr-par) og Amsterdam (nl-ams) samt en on-premise-zone i Madrid (Spanien). Data krypteres under overførsel (TLS 1.3) og i hvile, sælges aldrig og bruges aldrig til reklame eller AI-træning.',
  'office.faq.q6': 'Virker det i browseren og som desktop-app på Windows, macOS og Linux?',
  'office.faq.a6':
    'Ja. Hele kontorpakken virker i enhver moderne browser med samarbejde i realtid og tilbyder desuden native installationsfiler til Windows, macOS, Ubuntu/Debian og Linux samt mobilapps til iOS og Android.',
  'office.faq.q7': 'Hvordan kan en organisation migrere fra Microsoft 365 eller Google Workspace?',
  'office.faq.a7':
    'Sytue Admin indeholder migreringsværktøjer til mail, filer, kalendere og kontakter fra Microsoft 365 eller Google Workspace, og alle planer gør det også muligt at tilslutte Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 eller en lokal NAS.',
};
