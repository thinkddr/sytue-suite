/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const nb: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Gå til innholdet',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Brødsmulesti',
  'nav.products': 'Produkter',
  'nav.sovereignty': 'Suverenitet',
  'nav.standards': 'Åpne standarder',
  'nav.pricing': 'Priser',
  'footer.office': 'Europeisk office',
  'footer.pricing': 'Priser',
  'home.pricing.title': 'Tre abonnementer, hele pakken',
  'home.pricing.body':
    'De samme produktene i alle tre: det eneste som endres, er lagringsplassen per bruker. Ingen nedstrippede utgaver.',
  'home.pricing.tax': 'eks. mva.',
  'home.pricing.per': '/Bruker/Måned',
  'home.pricing.cta': 'Snakk med salg',
  'home.pricing.commitment.title': 'Et løfte for livet',
  'home.pricing.commitment.body':
    'Prisen per bruker øker med 0,50 € hvert fjerde år, og ingenting annet: for livet. Du vet det fra dagen du blir med, og det endres ikke.',
  'home.pricing.included.title': 'Én eneste utgave',
  'home.pricing.included.body':
    'Ingen abonnementer per funksjon, ingen nivåer, ingen nedstrippede utgaver: hele pakken er med i prisen per bruker, med de samme funksjonene for alle.',
  'home.pricing.metered.title': 'Hva som faktureres separat',
  'home.pricing.metered.body': 'Ekstra lagringsplass: etter bruk eller i blokker.',
  'home.pricing.storage.title': 'Lagringsplassen er felles',
  'home.pricing.storage.body':
    'Hver persons kvote legges til organisasjonens: det én ikke bruker, får de andre glede av. Og kvoten per bruker kan justeres fra organisasjonen.',
  'home.pricing.more': 'Priser i detalj, med kalkulator',
  'meta.pricing.title': 'Priser — Sytue One',
  'meta.pricing.description':
    'Tre planer med hele pakken, med pris per bruker per måned. Regn ut hva Sytue One koster organisasjonen din.',
  'pricing.calc.title': 'Hva vil det koste?',
  'pricing.calc.body': 'Velg en plan og hvor mange som skal bruke den.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Antall brukere',
  'pricing.calc.seatsHelp': 'Én bruker for hver person med egen konto.',
  'pricing.calc.education': 'Utdanningsinstitusjon',
  'pricing.calc.perUser': 'Per bruker per måned',
  'pricing.calc.total': 'Totalt per måned',
  'nav.downloads': 'Nedlastinger',
  'nav.aria': 'Navigasjon på nettstedet',
  'nav.ariaMobile': 'Mobilnavigasjon',
  'nav.home': 'Sytue One — Startside',
  'nav.openMenu': 'Åpne menyen',
  'nav.closeMenu': 'Lukk menyen',
  'theme.toLight': 'Bytt til lyst tema',
  'theme.toDark': 'Bytt til mørkt tema',
  'lang.label': 'Språk',
  'cta.start': 'Start gratis',
  'cta.signIn': 'Logg på',
  'cta.seeSuite': 'Se pakken',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Den suverene europeiske produktivitetspakken',
  'meta.home.description':
    'Sytue One: den suverene europeiske produktivitetspakken. Identitet, e-post, filer, dokumenter, kalender og chat, 100 % i EU og bygget på åpne standarder.',
  'home.hero.lead': 'Din produktivitet,',
  'home.hero.accent': 'suveren og europeisk',
  'home.hero.subtitle':
    'E-post, filer, dokumenter, kalender, chat og videosamtaler — samlet i én applikasjon og driftet helt og holdent i EU.',
  'home.hero.note': 'Ingen kort nødvendig. Data hos Scaleway (EU). Hjelp med migrering.',
  'home.privacy.title': 'Arbeidet ditt er ditt. Det er personvernet ditt også.',
  'home.privacy.body': 'Vi selger ikke dataene dine og bruker dem ikke til å lage reklameprofiler.',
  'home.privacy.anonymity':
    'Sytue Analytics ivaretar personvernet ditt med aggregert statistikk, uten sporingsinformasjonskapsler og med pseudonyme besøksidentifikatorer som endres daglig og er atskilt for hvert nettsted.',
  'home.privacy.account':
    'For å bruke pakken trenger vi kontoopplysninger og tilgangslogger, slik at vi kan levere tjenesten og holde den sikker.',
  'home.privacy.link': 'Slik ivaretar vi personvernet ditt',
  'home.stats.aria': 'Europeisk tilstedeværelse',
  'home.stats.regions': 'EU-regioner (fr-par · nl-ams · egen sone i Madrid)',
  'home.stats.apps': 'Apper bak én identitet',
  'home.stats.standards': 'Åpne standarder: OIDC, JMAP, CalDAV, CardDAV og WebDAV',
  'home.products.title': 'Én pakke, én opplevelse',
  'home.products.subtitle':
    'Alle produktene deler samme design, identitet og ramme. De ser ut og oppfører seg som én applikasjon.',
  'home.integration.title': 'Integrasjon slik en pakke skal fungere',
  'home.integration.subtitle':
    'Én registrering åpner alt. Automatisk klargjøring (SCIM) fra Sytue ID.',
  'home.integration.sso.title': 'Enkel pålogging',
  'home.integration.sso.body': 'Én identitet (Sytue ID) for hele pakken. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Felles ramme',
  'home.integration.shell.body': 'Toppfelt, appveksler, søk og globale varsler i alle produkter.',
  'home.integration.cross.title': 'Handlinger på tvers av apper',
  'home.integration.cross.body':
    'Legg ved fra Drive i Mail, gjør en e-post om til en hendelse i Calendar og del den i Rooms uten å avbryte arbeidet.',
  'home.sovereignty.title': 'Suverenitet på ordentlig',
  'home.sovereignty.body':
    'Dette er ikke et markedsføringsløfte: det er arkitekturen. Infrastrukturen kjører bare i europeiske regioner, og alt er bygget på åpne, reviderbare protokoller uten bakdører.',
  'home.sovereignty.link': 'Hvorfor åpne standarder',
  'home.sovereignty.eu.title': '100 % i EU',
  'home.sovereignty.eu.body':
    'All infrastruktur i EU: Scaleway (fr-par / nl-ams) pluss en egen sone i Madrid. Ingen amerikanske leverandører for personopplysninger.',
  'home.sovereignty.gdpr.title': 'GDPR-samsvar',
  'home.sovereignty.gdpr.body':
    'Databehandleravtale, protokoll over behandlingsaktiviteter, rutine for forespørsler fra registrerte og lagringstider. Kryptert under overføring (TLS 1.3), ved lagring og med et valgfritt ende-til-ende-kryptert postkvantehvelv.',
  'home.sovereignty.lockin.title': 'Ingen innlåsing',
  'home.sovereignty.lockin.body':
    'Bygget på åpne standarder: OIDC, JMAP, CalDAV, CardDAV og WebDAV. Dataene dine forblir flyttbare.',
  'home.standards.overline': 'Sytues eget arbeid',
  'home.standards.title': 'Bygget på åpne standarder',
  'home.standards.body':
    'Alle Sytue-produkter er eget arbeid, skrevet i Go og Astro + Preact på åpne protokoller (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Ingen motorer fra tredjeparter: dataene dine er flyttbare, og pakken din er suveren.',
  'home.cta.title': 'Ta tilbake kontrollen over arbeidet ditt',
  'home.cta.body':
    'Kom i gang med organisasjonen din i dag. Hjelp med migrering fra Google Workspace eller Microsoft 365.',
  'home.cta.primary': 'Opprett organisasjonen min',
  'home.cta.secondary': 'Snakk med salg',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Utforsk',
  'product.mail.blurb': 'Privat, europeisk e-post over JMAP — uten sporing og uten reklame.',
  'product.drive.blurb': 'Filer og samarbeid under ditt eget merke.',
  'product.docs.blurb': 'Samarbeidsdokumenter med stiler, tegninger, referanser og PDF-eksport.',
  'product.calendar.blurb': 'En CalDAV-kalender koblet til resten av pakken.',
  'product.contacts.blurb': 'CardDAV-kontakter, delt i hele organisasjonen din.',
  'product.notes.blurb':
    'Notatbøker, dagbok, oppgaver og tegning med pekepenn — kryptert og klar frakoblet.',
  'product.photos.blurb': 'Bildegalleri og ikke-destruktiv bilderedigering med lag og vektorer.',
  'product.rooms.blurb': 'Krypterte kanaler, meldinger og videosamtaler for teamet på ett sted.',
  'product.cast.blurb': 'Video på forespørsel og direktesending: last opp, send og del, i EU.',
  'product.pages.blurb':
    'Nettsteder og nettbutikker for virksomheten din, utformet etter dine ønsker og publisert i EU.',
  'product.bases.blurb': 'Interaktive rapporter, eksterne data og delte tabeller, i EU.',
  'product.cloud.blurb': 'En plattform for utrulling og administrerte data, i EU.',
  'product.id.blurb': 'Én identitet (SSO + MFA) med Sytue ID.',
  'product.one.blurb': 'Pakkens forside: apper, hurtighandlinger, nylig aktivitet og varsler.',
  'product.sheets.blurb': 'Regneark med formler, ekstern data og diagrammer, redigert av mange.',
  'product.slides.blurb': 'Presentasjoner med ditt merke, temaer og presentatørvisning.',
  'product.pdf.blurb':
    'Les, kommenter, signer og organiser PDF-ene dine uten at de forlater Europa.',
  'product.console.blurb':
    'Administrasjon av organisasjonen: personer, tilgang, etterlevelse og revisjon.',
  'product.erp.blurb':
    'Tjuefire moduler og en dobbel bokføring som databasen ikke lar komme ut av balanse.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Hele pakken',
  'productPage.features': 'Alt {name} gjør',
  'productPage.featuresPlanned': 'Hva {name} kommer til å gjøre',
  'productPage.builtOn': 'Bygget på {standard}',
  'productPage.fromScratch':
    'Redigeringsverktøyet til Docus, Calcus, Diapos og CertiPDF er skrevet fra bunnen av: Sytues egen motor, ikke en tredjepartsintegrasjon.',
  'productPage.shot': 'Hovedskjermen i {name}, akkurat slik den ser ut når du logger på.',
  'productPage.shotFeatures': '{name} i bruk, med funksjonene på skjermen.',
  'productPage.open': 'Åpne {name}',
  'productPage.enDesarrollo': 'Dette produktet er under utvikling: det er ikke tilgjengelig ennå.',
  'productPage.included':
    'Inkludert i Sytue One: én identitet (Sytue ID) og én registrering gir tilgang til alle produktene. Data 100 % i EU (Scaleway) og flyttbare via åpne standarder.',
  'product.mail.tagline': 'Privat, europeisk e-post uten sporing og uten reklame.',
  'product.mail.standard': 'JMAP (åpen standard)',
  'product.mail.p1': 'En rask innboks med tråder, etiketter, filtre, utsettelse og lagrede søk.',
  'product.mail.p2': 'Koble til eksterne kontoer (Gmail, Outlook, Yahoo, iCloud, IMAP og POP3).',
  'product.mail.p3':
    'Valgfritt postkvantekryptert hvelv, vedlegg fra Drive og lenker til Calendar.',
  'product.mail.p4':
    'Kryptert under overføring (TLS 1.3). Sytues infrastruktur er i EU. Plasseringen av eksterne tjenester avhenger av leverandøren deres.',
  'product.drive.tagline': 'Filene dine og samarbeidet ditt under organisasjonens merke.',
  'product.drive.standard': 'WebDAV (åpen standard)',
  'product.drive.p1': 'Last opp, organiser og del med kontrollerte lenker (tillatelser og utløp).',
  'product.drive.p2': 'Klientbasert postkvantekryptert hvelv som låses opp med Sytue ID.',
  'product.drive.p3':
    'Koble til ekstern lagring: Google Drive, OneDrive, S3, WebDAV eller NAS-en din.',
  'product.drive.p4': 'S3-lagring i europeiske regioner, med innebygde visninger og PDF-verktøy.',
  'product.docs.tagline':
    'Dokumenter med samtidig redigering i sanntid, fullstendige oppsettverktøy og åpne formater.',
  'product.docs.standard': 'ODF/OOXML-formater og samtidig redigering i sanntid',
  'product.docs.p1': 'Skriv sammen med tilstedeværelse, kommentartråder og sporing av endringer.',
  'product.docs.p2': 'Egne stiler, sideseksjoner, ligninger, tegninger og referanser.',
  'product.docs.p3': 'Organisasjonsmaler, merkevaretemaer og tilgjengelig PDF/UA-1-eksport.',
  'product.docs.p4': 'Åpne Word- og OpenDocument-filer; alt lagres i ditt europeiske Drive.',
  'product.calendar.tagline': 'Kalenderen din, koblet til resten av pakken.',
  'product.calendar.standard': 'CalDAV (åpen standard)',
  'product.calendar.p1':
    'Dags-, flerdagers-, uke-, måneds- og agendavisning med en ekstra tidssone.',
  'product.calendar.p2':
    'Gjentakende hendelser, konfliktadvarsler, delt tilgjengelighet og innebygde påminnelser.',
  'product.calendar.p3': 'Opprett hendelser direkte fra en e-post i Mail eller fra et notat.',
  'product.calendar.p4': 'Fungerer med alle CalDAV-klienter.',
  'product.contacts.tagline': 'Organisasjonens kontakter, delte og flyttbare.',
  'product.contacts.standard': 'CardDAV (åpen standard)',
  'product.contacts.p1':
    'En felles adressebok for hele organisasjonen din, med nylige samhandlinger.',
  'product.contacts.p2': 'Import og eksport i vCard og CSV.',
  'product.contacts.p3': 'Slå sammen duplikater uten å miste data og finn ufullstendige kort.',
  'product.contacts.p4': 'Fungerer med alle CardDAV-klienter.',
  'product.notes.tagline': 'Alt du vil ta vare på, samlet på ett sted og i dine hender.',
  'product.notes.standard': 'Egen modell på åpne standarder (eget REST-API)',
  'product.notes.p1':
    'Nestede notatbøker, dagbok, samlede oppgaver samt fritt lerret, kolonner eller liste.',
  'product.notes.p2':
    'Blokkredigerer, tegning med pekepenn og lenker til Drive, Docus, Calendar, Rooms og andre notater.',
  'product.notes.p3': 'Ende-til-ende-kryptering: nøkkelen din forlater aldri enheten din.',
  'product.notes.p4': 'Fang notater frakoblet og styr helt hva som kommer med i pakkens søk.',
  'product.rooms.tagline': 'Kanaler, meldinger og videosamtaler for teamet, samlet.',
  'product.rooms.standard':
    'Ende-til-ende-krypterte meldinger (Matrix) og WebRTC-samtaler (LiveKit)',
  'product.rooms.p1':
    'Ende-til-ende-krypterte kanaler, direktemeldinger og chatter på tvers av organisasjoner.',
  'product.rooms.p2': 'Videosamtaler og talemeldinger innebygd i hver kanal.',
  'product.rooms.p3': 'Omtaler, påminnelser, lagrede svar og samlede varsler i hele pakken.',
  'product.rooms.p4': 'Søkbar historikk, frakoblet lesing og Drive-integrasjon i hele Sytue One.',
  'product.cloud.p4': 'Egne domener med automatisk TLS.',
  'product.cloud.p3': 'Administrert S3-lagring og funksjoner.',
  'product.cloud.p2': 'Postgres-database med automatisk REST-API.',
  'product.cloud.p1': 'En forhåndsvisning for hver PR og umiddelbar tilbakerulling.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline':
    'Koden din rullet ut og dataene dine administrert, i Den europeiske union.',
  'product.id.tagline': 'Én identitet for hele pakken. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (åpen standard)',
  'product.id.p1':
    'Enkel pålogging på tvers av alle produkter — låser også opp det krypterte hvelvet.',
  'product.id.p2': 'Tilgangsnøkler (WebAuthn), TOTP-MFA og pålogging med bekreftet mobil.',
  'product.id.p3': 'Automatisk klargjøring (SCIM) og SAML-føderering fra katalogen din.',
  'product.id.p4': 'Profil, økter, selvbetjent dataeksport og kontokontroll på ett sted.',
  'product.one.tagline': 'Hele Sytue One ett klikk unna, gjennom den samme døren.',
  'product.one.standard': 'Én pålogging (Sytue ID) for hele pakken',
  'product.one.p1': 'Tilpassbar appstarter med appene dine, uleste tellere og tilkoblede verktøy.',
  'product.one.p2': 'Søk og kommandopalett i hele pakken (⌘K) med filtre og kalkulator.',
  'product.one.p3':
    'Dagens møter med deltakelseslenker, ulest e-post, verdensklokker, lagringsmåler og nylig arbeid.',
  'product.one.p4': 'Native apper for datamaskin og mobil som også virker frakoblet uten konto.',
  'product.sheets.tagline': 'Tall som gir mening, i et regneark som jobber med deg.',
  'product.sheets.standard': 'ODF/OOXML-formater og samtidig redigering i sanntid',
  'product.sheets.p1': 'Over 850 formler, Navnebehandling, Hurtiganalyse og formelkontroll.',
  'product.sheets.p2':
    'Hent inn og transformer eksterne data fra SQL-databaser, API-er og Sytue Dashboards.',
  'product.sheets.p3': 'Avanserte pivottabeller, tidslinjer, slicere og over 15 diagramtyper.',
  'product.sheets.p4': 'Eksport til ODS, XLSX og PDF; åpne Excel-filer.',
  'product.slides.tagline': 'Fortell historien; lysbildet henger med.',
  'product.slides.standard': 'ODF/OOXML-formater og samtidig redigering i sanntid',
  'product.slides.p1': 'Egne temaer, oppsett og lysbildemaler med organisasjonens merkevare.',
  'product.slides.p2':
    'Presentatørvisning med notater, laserpeker, direktepenn og sending med Cast.',
  'product.slides.p3':
    '62 figurer, sammenslåing av vektorformer, effekter, diagrammer, SmartArt og ligninger.',
  'product.slides.p4': 'Eksport til ODP, PPTX og PDF; åpne PowerPoint-filer.',
  'product.pdf.tagline': 'PDF fra start til slutt, i nettleseren din og i de native appene.',
  'product.pdf.standard': 'PDF (ISO 32000) med standard merknader, skjemaer og eIDAS-signaturer',
  'product.pdf.p1': 'Les behagelig, uthev, kommenter, tegn, mål og sammenlign dokumenter.',
  'product.pdf.p2':
    'Signer med sertifikatet ditt, be om eksterne signaturer og sjekk tilbakekalling.',
  'product.pdf.p3':
    'Visuell sideorganisering: slå sammen, del opp, flett vekselvis, hefte, beskjær og vannmerke.',
  'product.pdf.p4': 'Skjemaer, permanent sladding, OCR, passord og full lokal støtte for hvelvet.',
  'product.console.tagline': 'Styr pakken uten å forlate én skjerm.',
  'product.console.standard': 'SCIM, SAML og OpenID Connect (åpne standarder)',
  'product.console.p1':
    'Brukere, statiske og dynamiske grupper, roller og ERP-tillatelser per modul.',
  'product.console.p2':
    'SSO med leverandøren din, SCIM-klargjøring og policyer for ekstern tilgang.',
  'product.console.p3':
    'Regler for betinget tilgang, klarerte enheter og privilegert tilgang med godkjenning.',
  'product.console.p4':
    'GDPR-protokoller, rettslige tilbakeholdelser og revisjonslogg som kan eksporteres til SIEM-et ditt.',
  'product.erp.tagline': 'Hele ERP-systemet, med modellkatalogen som en datafil.',
  'product.erp.standard': 'Dobbelt bokføring, en JSON-modellkatalog og ett REST-API',
  'product.erp.p1':
    'Tjuefire moduler og trettiseks modeller: kontakter, salg, innkjøp, lager, produksjon, fakturering, regnskap, prosjekter og HR.',
  'product.erp.p2':
    'VERI*FACTU-kjeding, Facturae- og UBL-e-fakturaer, Norma 43-bankimport og innebygd kassesystem (POS).',
  'product.erp.p3':
    'Beløp lagres i hele cent, aldri som flyttall, og databasen håndhever balansen.',
  'product.erp.p4':
    'Bokførte posteringer er urørlige: de rettes med en ny postering, og det er det som skiller en hovedbok fra et regneark.',
  'product.one.f1':
    'En tilpassbar appstarter med alle pakkens apper (endre rekkefølge, skjul, uleste merker) og tredjepartsverktøy organisasjonen din kobler til.',
  'product.one.f2':
    'Hurtighandlinger: skriv en e-post, nytt dokument, last opp til Drive, opprett en hendelse, kontakt, notat eller kanal.',
  'product.one.f3':
    'Forside med møter å bli med i, nedtelling, i morgen og denne uken, ulest e-post, verdensklokker og lagringsbruk.',
  'product.one.f4':
    'Globalt søk og kommandopalett (⌘K / Ctrl+K) med app- og datofiltre, nylige søk, portalkommandoer og innebygd kalkulator.',
  'product.one.f5':
    'Nylig aktivitet i hele pakken med fest og fjern, pluss søk og filtrering i Aktivitet.',
  'product.one.f6':
    'Varslingssenter delt på tvers av alle organisasjonene dine, med søk, gruppering av duplikater, massemerking som lest og egendefinert status med utløp.',
  'product.one.f7':
    'Selvbetjeningsveiviseren «Ta med dataene dine» for å importere e-post, filer, kalender og kontakter fra Google Workspace eller Microsoft 365.',
  'product.one.f8':
    'Én pålogging låser opp det postkvantekrypterte hvelvet i Drive, Mail, Photos, Notepads og Rooms.',
  'product.one.f9':
    'Koble til enhetene dine: en profil for iPhone og Mac, Android og datamaskin, i to trinn.',
  'product.one.f10':
    'Native apper for datamaskin og mobil med interaktive systemwidgeter, automatiske oppdateringer og full frakoblet bruk uten konto.',
  'product.one.f11': 'En velkomstveiviser som gjør organisasjonen klar uten manualer.',
  'product.mail.f1':
    'Samtaletråder med lesing, svar, videresending som vedlegg, søk inne i tråden og utskrift av hele tråden.',
  'product.mail.f2':
    'Mapper, fargede etiketter, viktige avsendere, lagrede og nylige søk samt operatorer (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatiske regler ved mottak eller på eksisterende e-post, utsettelse, demping av tråder, festing av samtaler og oppfølgingspåminnelser.',
  'product.mail.f4':
    'Planlagt sending (inkludert send nå), «Angre sending», send og arkiver samt frakoblet sendekø.',
  'product.mail.f5':
    'Flere signaturer, lagrede svarmaler, avsenderaliaser og automatisk fraværssvar.',
  'product.mail.f6': 'Delte og delegerte postbokser med rettigheter til å lese og sende.',
  'product.mail.f7':
    'Redigering med formatert tekst, Drive-vedlegg uten å kopiere filer, nedskalering av bilder, dra-og-slipp og advarsel ved eksterne mottakere.',
  'product.mail.f8':
    'Eksternt innhold blokkert som standard, sporingsteller, advarsel mot villedende lenker og avmelding fra e-postlister med ett klikk.',
  'product.mail.f9':
    'Avsenderautentisering (SPF, DKIM, DMARC) og signert e-post (PGP og S/MIME) kontrollert og merket; visning av rå hoder og original .eml.',
  'product.mail.f10':
    'Valgfri postboks i det postkvantekrypterte hvelvet med fulle søkeoperatorer, regler og Drive-integrasjon.',
  'product.mail.f11':
    'Eksterne kontoer inne i Mail: koble til Gmail, Outlook, Yahoo, iCloud, IMAP og POP3 ved siden av Sytue-postboksen din.',
  'product.mail.f12':
    'Tilgang også fra Thunderbird, Outlook, Apple Mail eller telefonen, med app-passord.',
  'product.mail.f13':
    'Forhåndsvisning av vedlegg uten nedlasting, last ned alle vedlegg som ZIP og kopier bekreftelseskoder med ett klikk.',
  'product.mail.f14':
    'Mottakere som brikker med Contacts ett klikk unna, automatisk blindkopi ved mange mottakere og advarsel hvis du skriver «vedlagt» uten å legge ved noe.',
  'product.mail.f15':
    'Orden i innboksen: rydd opp i all e-post fra en avsender, se hva som tar mest plass og flytt eller last ned i bolker.',
  'product.mail.f16':
    'Regler rett fra en åpen e-post, tøm papirkurven på én gang, kompakt listevisning og hurtigtaster med «?».',
  'product.drive.f1':
    'Min disk, teamdisker, delt med meg, festede mapper, nylige, favoritter og søkbar papirkurv med massegjenoppretting.',
  'product.drive.f2':
    'Dra eller lim inn for å laste opp, konfliktspørsmål, avbryt opplastinger, angre flytting/navneendring samt massehandlinger for navn, stjerner eller mapper.',
  'product.drive.f3':
    'Delingslenker med to nivåer (se eller redigere), passord og utløp, pluss sensitivitetsetiketter som blokkerer offentlige lenker der de ikke hører hjemme.',
  'product.drive.f4':
    'Versjonshistorikk med gjenoppretting og sammenligning av versjoner side om side.',
  'product.drive.f5':
    'Innebygde visninger uten nedlasting: bilder med zoom, rotasjon og lysbildefremvisning, formatert Markdown, CSV-tabeller, PDF-er og forhåndsvisning/utpakking av ZIP.',
  'product.drive.f6':
    'Opprett og rediger rene tekstfiler på stedet, eller åpne kontordokumenter i Docus, Calcus, Diapos og CertiPDF.',
  'product.drive.f7':
    'Organiser PDF-sider direkte fra Drive: velg, endre rekkefølge, slett, roter, nummerer, vannmerke, topptekster og bunntekster.',
  'product.drive.f8':
    'Klientbasert postkvantekryptert hvelv (age-MLKEM768-X25519), låst opp én gang med Sytue ID og delt i hele pakken.',
  'product.drive.f9':
    'Koble til din egen lagring: Google Drive, Microsoft OneDrive, S3-bøtter, WebDAV eller en lokal NAS over en Sytue-tunnel.',
  'product.drive.f10':
    'Lagringsverktøy: filtrer på filtype, mappestørrelser, duplikatsøk, hva som tar mest plass og CSV-eksport av mappeoversikter.',
  'product.drive.f11':
    'Del til en kanal i Rooms, legg ved i Mail uten å kopiere filen eller kopier en video rett til Sytue Cast.',
  'product.drive.f12':
    'WebDAV-tilgang og en native skrivebordsklient integrert med filbehandleren i operativsystemet.',
  'product.drive.f13': 'S3-lagring i europeiske regioner, med kvoten alltid synlig.',
  'product.drive.f14': 'Frakoblet kø i den native appen og søk i hele pakken.',
  'product.docs.f1':
    'Samtidig redigering i sanntid med tilstedeværelse, Aktivitetspanel og direkte tale- eller videosamtaler fra dokumentet.',
  'product.docs.f2':
    'Et bånd med faner: Hjem, Sett inn, Oppsett, Referanser, Masseutsendelser og Se gjennom.',
  'product.docs.f3':
    'Egne avsnitts- og tegnstiler, kapiteler, tegnavstand, kantlinjer og skyggelegging, understrekingsstiler, dobbel gjennomstreking og teksteffekter.',
  'product.docs.f4':
    'Fullt sideoppsett: seksjoner med egne sidestørrelser og marger, topp- og bunntekster for første og partallssider, forsider, initialer, linjenumre, automatisk orddeling og skjulte tegn (¶).',
  'product.docs.f5':
    'Vektortegningsredigerer, 62 Office-figurer (28 med gule justeringshåndtak og gradienter), SmartArt, diagrammer, tekstbokser med tekstbryting og lysstyrke/kontrast/omfarging på bilder.',
  'product.docs.f6':
    'Tabeller med galleri på 24 stiler, sortering, konvertering mellom tekst og tabell samt innebygde Power BI-rapporter.',
  'product.docs.f7':
    'Ligningsredigerer, bokmerker, interne lenker, sammenleggbar disposisjon, innholds-, figur- og tabellfortegnelser, fotnoter og sitater i MLA, Chicago, ISO 690 og IEEE.',
  'product.docs.f8': 'Masseutsendelser: fletting av data til brev, konvolutter og etiketter.',
  'product.docs.f9':
    'Kommentartråder, sporing av endringer, sammenligning av to versjoner side om side og seksjoner beskyttet per person.',
  'product.docs.f10':
    'Skrive- og tilgjengelighetsverktøy: søk og erstatt med regex, autokorrektur, ordmål, lesbarhetsscore, fokusmodus, opplesning og tilgjengelighetskontroll.',
  'product.docs.f11':
    'Organisasjonsmaler med versjonering, gjenbrukbare blokker, merkevaretemaer som oppdateres med ett klikk og offentlige lenker med passord og utløp.',
  'product.docs.f12':
    'Valgfri AI-assistent til å omskrive, oversette eller oppsummere, bare hvis organisasjonen din slår den på.',
  'product.docs.f13':
    'Eksport til ODT, DOCX, tilgjengelig PDF/UA-1, HTML og Markdown; åpne Word- og OpenDocument-filer fra Drive.',
  'product.docs.f14':
    'Topptekster, bunntekster, egendefinert sidenummerering, symboler og vannmerker.',
  'product.docs.f15': 'Automatisk lagring i ditt europeiske Drive, med full versjonshistorikk.',
  'product.sheets.f1':
    'Over 850 formler med kontekstuell hjelp, umiddelbar omberegning og Navnebehandling (arbeidsbok- eller arkomfang).',
  'product.sheets.f2':
    'Formelkontroll: vis formler, spor overordnede og avhengige, trinnvis evaluering, Overvåkingsvindu, delte ruter og Gå til spesiell.',
  'product.sheets.f3':
    'Formatering: cellestiler, betinget formatering (gjennomsnitt, datoer, ikoner, stolper), dobbel og regnskapsunderstreking, tekstrotering, tilpass størrelse og lokale tallformater.',
  'product.sheets.f4':
    'Dataverktøy: Hurtiganalyse (Ctrl+Q), Hurtigutfylling etter eksempel, serier, Prognoseark, Konsolider, kolonnestatistikk, avmerkingsbokser og datavalidering.',
  'product.sheets.f5':
    'Personlige navngitte filtervisninger, avansert kriteriefilter, flerkolonnesortering og sortering eller filtrering etter farge eller ikon.',
  'product.sheets.f6':
    'Diagrammer og visualiseringer: fossefall, histogram, Pareto, trakt, boksplott, trekart, solstråle, boble, aksje, pivotdiagrammer, minidiagrammer, trendlinjer, feilstolper og sekundærakser.',
  'product.sheets.f7':
    'Pivottabeller med beregnede felt og elementer, gruppering, differanser, rangeringer, tidslinjer, slicere og detaljvisning.',
  'product.sheets.f8':
    'Eksterne data: hent, transformer trinn for trinn og oppdater data fra PostgreSQL, MySQL, MariaDB, SQL Server, REST-API-er og Sytue Dashboards.',
  'product.sheets.f9':
    'Problemløser for å finne verdien som oppfyller et mål, pluss brukerskript og makroer.',
  'product.sheets.f10':
    'Figurer og bilder på arket: 62 Office-figurer med gule håndtak, gradienter, refleksjon, glød, skråkant og bildejusteringer.',
  'product.sheets.f11':
    'Beskyttede ark med redigerbare områder per bruker, celleforankrede kommentarer og samarbeid i sanntid med tilstedeværelse.',
  'product.sheets.f12':
    'Utskriftsoppsett: utskriftsområde, gjentatte tittelrader/-kolonner, marger, papirstørrelse og skalering til sider.',
  'product.sheets.f13': 'Søk i hele arbeidsboken, markering av aktiv rad/kolonne og skjul/vis ark.',
  'product.sheets.f14': 'Eksport til ODS, XLSX og PDF; åpne Excel- og Calc-filer fra Drive.',
  'product.slides.f1':
    'Egne temaer og paletter med organisasjonens merkevare, egendefinerte lysbildeoppsett, redigering av lysbildemal og kontrastadvarsler.',
  'product.slides.f2':
    '62 Office-figurer med gule håndtak, sammenslåing av figurer og frihåndstegning, gradienter, SmartArt, diagrammer, koblingslinjer og ligninger.',
  'product.slides.f3':
    'Visuelle effekter på figurer, bilder og tekst: ytre og indre skygge, glød, myke kanter, refleksjon, skråkant, teksteffekter, beskjær/erstatt bilde og lysstyrke/kontrast/omfarging.',
  'product.slides.f4':
    'Tabellgalleri med 24 stiler, navngitte seksjoner i filmstripen, disposisjonsvisning og gjenbruk av lysbilder med seksjoner og kommentarer fra andre presentasjoner.',
  'product.slides.f5':
    'Innebygd video og lyd med trimming i appen, flerspråklige WebVTT-undertekster og innlest kommentar per lysbilde.',
  'product.slides.f6':
    'Presenter i fullskjerm med presentatørvisning, timerpause, laserpeker (L), direktepenn og viskelær (D/E) samt lysbilderutenett (G).',
  'product.slides.f7':
    'Tilpassede lysbildefremvisninger, øv tidsinnstillinger, animasjoner og overganger (sveip, dekk, avdekk, del, boks) med varighet og forsinkelse.',
  'product.slides.f8':
    'Presenter direkte over Sytue Cast, med planlagt sending og synkronisering av aktivt lysbilde.',
  'product.slides.f9':
    'Samarbeid i sanntid med tilstedeværelse, kommentarer forankret til lysbildet, angre/gjør om for hele presentasjonen og samtaler rett fra presentasjonen.',
  'product.slides.f10':
    'Beskytt lysbilder, objekter eller lysbildemalen mot endringer, med eller uten passord.',
  'product.slides.f11':
    'Tilgjengelighetskontroll for lysbilder og mal, søk og erstatt i talernotater samt utskrift av støtteark eller notatsider.',
  'product.slides.f12':
    'Eksport til ODP, PPTX og PDF; åpne PowerPoint- og Impress-filer fra Drive.',
  'product.slides.f13': 'Automatisk lagring med full versjonshistorikk.',
  'product.pdf.f1':
    'Rask visning med disposisjon, miniatyrer, uthevet søk, tilbake til forrige sted, fortsett der du slapp, mørkt og sepiapapir, autorulling og presentasjonsmodus.',
  'product.pdf.f2':
    'Merknader: uthev, understrek, gjennomstrek, kommentartråder, frihåndstegning, figurer, piler, egne stempler og kontroll for strek, fyll og opasitet.',
  'product.pdf.f3':
    'Tekstbokser, avstands- og arealmålinger, områdeutklipp og uttrekking av bilder.',
  'product.pdf.f4': 'Skjemaer: fyll ut eksisterende felt eller lag og rediger dine egne.',
  'product.pdf.f5':
    'Digitale signaturer: signer med systemsertifikatet ditt (inkludert kvalifiserte segl) og be om signaturer fra personer i eller utenfor organisasjonen din.',
  'product.pdf.f6':
    'Signaturbekreftelsespanel med valgfri OCSP/CRL-tilbakekallingskontroll og støtte for EUs tillitsliste.',
  'product.pdf.f7':
    'Permanent sladding: det du markerer forsvinner fra selve filen, ikke bare fra visningen.',
  'product.pdf.f8':
    'Visuell sideorganisering: slå sammen, del opp i filer, trekk ut, slett, endre rekkefølge, roter, flett vekselvis, del dobbeltsider, flere per ark og hefteoppsett.',
  'product.pdf.f9':
    'Visuell beskjæring eller automatisk fjerning av hvite marger, sidenummerering (også Bates), topptekster, bunntekster, vannmerker, bakgrunner og redigerbare metadata.',
  'product.pdf.f10':
    'Sammenligning av to PDF-er side om side og utvalgt utskrift av bestemte sider.',
  'product.pdf.f11':
    'OCR-tekstlag som gjør skannede PDF-er søkbare (når organisasjonen din slår på Sytue AI).',
  'product.pdf.f12': 'Passordbeskyttede dokumenter og finkornede tillatelser.',
  'product.pdf.f13': 'Opplesning med stemmestyring og angre for siste redigeringer.',
  'product.pdf.f14':
    'Full lokal støtte for PDF-er i ditt krypterte Drive-hvelv: beskytt, sladd, signer, sammenlign og sertifiser uten å forlate enheten din.',
  'product.calendar.f1':
    'Måneds-, uke-, valgfri 2-til-6-dagers-, dags- og agendavisning med prikker i minikalenderen, «I dag», 12/24-timersformat, valgfri første ukedag og automatisk oppdatering.',
  'product.calendar.f2': 'Ekstra tidssone vist ved siden av hovedkalenderen din.',
  'product.calendar.f3':
    'Fleksibel gjentakelse (daglig, ukentlig, månedlig hver N eller etter plass i måneden); rediger bare denne, denne og de neste, eller alle.',
  'product.calendar.f4':
    'Påminnelser per hendelse med utsettelse, direkte knapp «Bli med i møte» og innebygde systemvarsler som utløses selv med appen lukket (også i delte kalendere).',
  'product.calendar.f5':
    'Invitasjoner med svar (kommer, kanskje, nei), lim inn flere deltakere med autofullføring fra Contacts og skjul avviste hendelser.',
  'product.calendar.f6':
    '«Finn et tidspunkt» som er ledig for deltakerne, ledig/opptatt-status, konfliktadvarsler og delbar tilgjengelighet.',
  'product.calendar.f7': 'Rom og ressurser som kan bookes, med tilgjengelighet i sanntid.',
  'product.calendar.f8':
    'Delte kalendere med tillatelser, kalendersett, standardkalender og kalendere som andre deler med deg.',
  'product.calendar.f9':
    'Abonner på eksterne kalendere (ICS), importer .ics-filer, hold flere fargekodede kalendere og fargelegg enkelte hendelser.',
  'product.calendar.f10':
    'Hendelsesmaler, hurtigoppretting, hurtigvalg for varighet, klikkbare lenker og oppretting av hendelser rett fra Mail eller Notepads.',
  'product.calendar.f11':
    'Dupliser en hendelse eller kopier den til en annen dag eller kalender, og eksporter den som .ics eller til systemkalenderen din.',
  'product.calendar.f12': 'Skriv ut kalenderen din eller lagre den som PDF.',
  'product.calendar.f13':
    'Fungerer med alle CalDAV-klienter: Apple Calendar, Thunderbird med flere.',
  'product.calendar.f14': 'Frakoblet kø og innebygde kalenderwidgeter på datamaskin og mobil.',
  'product.contacts.f1':
    'Adressebøker, inkludert organisasjonens felles katalog og gruppering etter organisasjon.',
  'product.contacts.f2':
    'Et komplett kort: telefoner, e-poster, adresser, organisasjon, fødselsdag, merkedager, daterte hurtignotater, relasjoner og bilde.',
  'product.contacts.f3':
    'Panel med nylige samhandlinger som viser dine siste e-poster og Calendar-hendelser med personen, pluss kolleger fra samme organisasjon.',
  'product.contacts.f4':
    'Etiketter (opprettes direkte mens du merker), favoritter og nylig viste kontakter.',
  'product.contacts.f5':
    'Oppdagelse og sammenslåing av duplikater uten datatap, advarsel ved oppretting hvis noen allerede finnes samt filter for ufullstendige kort.',
  'product.contacts.f6':
    'Import og eksport av vCard og CSV; dupliser, kopier kort eller lenke, del på e-post eller eksporter én enkelt kontakt.',
  'product.contacts.f7':
    'Massehandlinger: kopier e-postadresser, vis telefonnumre eller opprett et møte for et utvalg, pluss papirkurv med full gjenoppretting.',
  'product.contacts.f8':
    'Umiddelbart søk med operatorer, sortering etter etternavn og autofullføring mens du skriver i Mail og Calendar.',
  'product.contacts.f9': 'Fungerer med alle CardDAV-klienter.',
  'product.contacts.f10':
    'Kommende fødselsdager og merkedager fra adresseboken din, med tillegg til Calendar med ett klikk.',
  'product.contacts.f11':
    'Start et møte, send en SMS eller kopier en e-postadresse uten å forlate kortet.',
  'product.contacts.f12': 'Klikkbare relasjoner som åpner den tilknyttede kontakten direkte.',
  'product.contacts.f13':
    'Tilgjengelig frakoblet på datamaskin og mobil, med valgfri synkronisering til Sytue.',
  'product.notes.f1':
    'Nestede notatbøker med ikon, farge, favoritter og arkiv; fire visninger: fritt lerret, kolonner, liste og etikettavle.',
  'product.notes.f2':
    'Dagbok med dags-, uke- og månedsvisning, «På denne dagen» fra tidligere år, innebygd Calendar-agenda og hurtigfangstsyntaks.',
  'product.notes.f3':
    'Samlet Oppgaver-visning på tvers av alle notatbøker (ventende, fullførte, avbrutte, utsett, viderefør med deloppgaver) og gjentakende påminnelser som varsler selv når appen er lukket.',
  'product.notes.f4':
    'Blokkredigerer med «/»- og «+»-menyer: infobokser, sammenleggbare seksjoner, statusmerker, beslutninger, datoer, kolonner, kode med syntaksutheving, bilder og filer.',
  'product.notes.f5':
    'Frihåndstegning i ethvert notat med Apple Pencil, S Pen og andre pekepenner (trykk, viskelær og dobbelttrykk), lagret rent som PNG med redigerbare streker.',
  'product.notes.f6':
    'Tolv typer notater: tekst, oppgaver, lenker, farge, bilde og levende henvisninger til Drive, Docus, Calendar, Rooms og andre notater.',
  'product.notes.f7':
    'Wiki-notatlenker med «[[», «@»-omtaler, tilbakekoblinger, inline Markdown, hurtigregning med «=», emojivelger («:») og drahåndtak for å flytte eller gjøre om blokker.',
  'product.notes.f8':
    'Sorterbare tabeller med overskriftsrader, totaler, sammenslåtte celler og CSV kopier/lim inn, pluss avmerkingsbokser som kan krysses av uten å åpne redigereren.',
  'product.notes.f9':
    'Skrivefokus: lesebredde, fokusmodus, ordmål, innholdsfortegnelse, lesetid, søk og erstatt i et notat eller en notatbok samt egne maler.',
  'product.notes.f10':
    'Notatverktøy: slå sammen notater, del ved overskrifter, gjør om avmerkingsbokser til oppgaver, sammenlign versjoner, beskytt notater og kopier som Markdown.',
  'product.notes.f11':
    'Synlighet per notatbok: privat, personlig, organisasjon eller offentlig lenke.',
  'product.notes.f12':
    'Ende-til-ende-kryptering for sensitive notatbøker som låses sømløst opp med Sytue ID, pluss inaktivitetslås: Sytue kan ikke lese dem.',
  'product.notes.f13':
    'Du bestemmer hvilke notatbøker som kommer med i pakkens søk, med filtre og nylige søk.',
  'product.notes.f14':
    'Eksporter en hel notatbok eller ett enkelt notat til HTML, PDF, Markdown med mer; importer sikkerhetskopier.',
  'product.notes.f15':
    'Del et notat til en kanal i Rooms, slipp eller lim inn for å lage notater og flytt eller dupliser notatbøker.',
  'product.notes.f16': 'Full frakoblet kø for hurtignotater og lesing av åpnede notatbøker.',
  'product.photos.tagline':
    'Bildene dine og en komplett ikke-destruktiv bilderedigering, uten å forlate Europa.',
  'product.photos.standard':
    'Originaler i Sytue Drive; enhetlig redigeringsmotor i nettleser og native apper',
  'product.photos.p1':
    'Tidslinje etter dag, måned eller år, album, sammenligning side om side og ende-til-ende-kryptert galleri.',
  'product.photos.p2':
    'Ikke-destruktive lag, grupper, masker, blandingsmoduser, lageffekter, justeringer og direktefiltre.',
  'product.photos.p3':
    'Full retusjering, Gjør flytende, maling med egne og ABR-pensler, nettforvrengning, 360°-projeksjon og vektorpenn.',
  'product.photos.p4':
    'Hver redigering er en oppskrift: originalen i Drive røres aldri, med forgrenet historikk og øyeblikksbilder.',
  'product.photos.f1':
    'Tidslinje gruppert etter dag, måned eller år med hopp til dato, justert oppsett, flervalg, minner, duplikatsøk og sammenligning side om side av 2 til 10 bilder.',
  'product.photos.f2':
    'Album (opprett, gi nytt navn, fest, søk, sorter, forside), fullskjermvisning med justerbar lysbildefremvisning, valgfri AI-alt-tekst og albumforslag samt papirkurv med gjenoppretting.',
  'product.photos.f3':
    'Originalene ligger i Sytue Drive, EXIF-data leses lokalt, ende-til-ende-krypterte bilder og album fungerer sømløst og eksport kjører i full oppløsning.',
  'product.photos.f4':
    'Ikke-destruktiv oppskriftsmotor kompilert én gang i Go for identiske piksler i nettleseren, native datamaskin-/mobilapper og servereksport i full oppløsning.',
  'product.photos.f5':
    'Full lagstabel: nestede grupper, utklippsmasker, opasitet, alle blandingsmoduser, toneområder, lås, koble, fargeetiketter, søk, isoler, lagtilstander og 10 lageffekter.',
  'product.photos.f6':
    'Plasser et annet galleribilde som lag med egen redigering: flytt, skaler, skjevstill, roter, speilvend, gjenta som mønster, klipp som fyll eller bruk som forskyvningskart.',
  'product.photos.f7':
    'Komplette markeringer: rammer, frihånds-/polygon-/magnetlasso, tryllestav, markeringspensel, lokal motiv- og objektmarkering, etter farge, lys, kanal eller lag, finjusteringspensel, lagre og eksporter.',
  'product.photos.f8':
    'Ikke-destruktive masker: pensel, flertrinnsgradienter, luminans, farge, kanal, frekvensbånd, lagform og sammensatte masker — flyttbare, dreibare og finjusterbare.',
  'product.photos.f9':
    'Lys- og fargejusteringer: eksponering, nivåer, kurver, HSL per farge, omfarging, kanalblander, selektiv farge, gradientkart, delt toning, gråpunkt, objektivkorreksjon, normalkart, forhåndsinnstillinger og 3D-LUT-er (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Direktefiltre: Gaussisk, median, bilateral, punkt- og dybdeskarphetsuskarphet, skarphet, detalj og støy, støv og riper, spektral mønsterfjerning, belysning, relieff, raster, forvreng, Voronoi, forskyv og egne formler.',
  'product.photos.f11':
    'Full retusjering: lokalt innholdsbevisst fyll, flekkfjerning, lapp, klon og reparer (med skala, rotasjon, speiling eller kilde fra annet bilde), smør ut, lysne/mørkne etter tone, røde øyne, retusjlag og frekvensseparasjon.',
  'product.photos.f12':
    'Nettbasert Gjør flytende: dytt, blås opp, klem sammen, virvel, turbulens, klon, gjenoppbygg og frys områder med valgfri styrke og penselprofil.',
  'product.photos.f13':
    'Malelag med 32 innebygde pensler, pikselpensel, lys- eller pigmentblandingspensel, fargeerstatning, fyllverktøy, bakgrunns- og fargeviskelær, angrepensel, symmetri, stabilisator og to farger.',
  'product.photos.f14':
    'Egen penselredigerer og kategorier: lag pensler fra bunnen av, et bilde eller en markering, importer/eksporter .abr-pakker og tegn med trykk, viskelær og dobbelttrykk på Apple Pencil, S Pen og pekepenner.',
  'product.photos.f15':
    'Bildestørrelse (7 omsamplingsalgoritmer, inkl. pixel-art xBR og EPX, med DPI) og lerretsstørrelse; beskjær til nøyaktig størrelse, forhold, markering eller utenfor rammen med hjelpelinjer, vis beskåret og rett opp langs linje.',
  'product.photos.f16':
    'Ikke-destruktive geometrilag: Bézier-nettforvrengning, ett- og toplansperspektiv, ankerpunkter og direkteprojeksjon for å redigere skrå flater eller 360°-bilder rett forfra.',
  'product.photos.f17':
    '25 parametriske vektorformer med redigerbare mål, levende QR-koder, ensfargede og gradientfyll og -streker, stiplede linjer, ender, pilspisser, trykkprofiler og tekstblokker.',
  'product.photos.f18':
    'Pennverktøy og redigering av Bézier-noder (skarpe, myke og automatiske), pluss ikke-destruktive sammensatte former og boolske operasjoner (legg til, trekk fra, snitt, utelat, del og slå sammen).',
  'product.photos.f19':
    'Linjaler (med reell skala), hjelpelinjer, kolonner, marger, standard- og isometriske rutenett, universell festing, avstands-/vinkel-/arealmåling, pekerinfo, fargeprøver og direkteskoper (histogram, bølgeform, parade, vektorskop, spektral tetthet).',
  'product.photos.f20':
    'Jevn zoom, panorering og rotasjon av lerretet med lupe, navigator, lagrede visninger, andre visning, pikselrutenett og før/etter-gardin, pluss forgrenet historikktre (kan lagres med bildet) og øyeblikksbilder.',
  'product.rooms.f1':
    'Offentlige og private kanaler i kategorier, direktemeldinger, grupper og samtaler på tvers av organisasjoner via globalt @brukernavn.',
  'product.rooms.f2':
    'Ende-til-ende-krypterte meldinger på enheter via Matrix, låst automatisk opp med Sytue ID, med automatisk nøkkelgjenoppretting og frakoblet lesing ved gjenoppkobling.',
  'product.rooms.f3':
    'Tråder, reaksjoner, sitater, omtaler, festede, lagrede meldinger, lagrede svar, utkast, påminnelser, flervalg og angre sletting.',
  'product.rooms.f4':
    'Formatering med en «Aa»-linje og snarveier: fet, kursiv, kode, sitater, lister, #kanallenker og URL-er.',
  'product.rooms.f5':
    'Vedlegg, bilder med zoomvisning, GIF-er og egne emojier; del filer fra Drive eller lagre krypterte vedlegg rett i Drive.',
  'product.rooms.f6':
    'Talemeldinger, planlagt sending, prioritet, lesebekreftelse, «sett av» og sammenleggbare lange meldinger.',
  'product.rooms.f7': 'Skråstrekkommandoer og kort: avstemninger og oppgaver som kan tildeles.',
  'product.rooms.f8':
    'Videosamtaler i kanalen: kamera, skjerm, rekk opp hånden, chat, opptak, trykk-for-å-snakke, advarsel ved dempet mikrofon, snarveier og samtalevarighet.',
  'product.rooms.f9':
    'Planlagte møter, invitasjonslenker og eksterne tilkoblinger (inkludert Google Meet-lenker).',
  'product.rooms.f10': 'Roboter, webhooks og integrasjoner med andre verktøy.',
  'product.rooms.f11':
    'Personkort (status, e-post, lokal tid, melding, samtale), tilstedeværelse, egendefinert status, varsler per kanal, skjulte forhåndsvisninger og lydinnstillinger per enhet.',
  'product.rooms.f12':
    'Filter for bare uleste kanaler, egen visning for Omtaler og hopp rett til en dato.',
  'product.rooms.f13': 'Søk i historikken og fra hele pakken.',
  'product.rooms.f14': 'Sanntid over WebSocket, med rask ny tilkobling uten tapte meldinger.',
  'product.rooms.f15': 'Raskt kanalbytte med Ctrl+G, merk alt som lest og hurtigtaster med «?».',
  'product.rooms.f16': 'Komplette native apper for datamaskin og mobil med systemvarsler.',
  'product.cast.tagline':
    'Videoene dine og direktesendingene dine, på forespørsel og i sanntid, uten å forlate Europa.',
  'product.cast.standard':
    'HLS-avspilling i nettleseren; RTMP-inngang fra hvilket som helst sendeprogram',
  'product.cast.p1': 'Last opp en video, velg omkodingskvaliteter og konverter til 8 formater.',
  'product.cast.p2':
    'Gå direkte fra sendeprogram, nettleser eller app — eller gjør opptak og trim frakoblet.',
  'product.cast.p3':
    'Fire synlighetsnivåer: offentlig, ikke oppført, organisasjon eller bestemte personer.',
  'product.cast.p4':
    'Kapitler, undertekster, tidsstemplede notater, direktechat og modererte kommentarer.',
  'product.cast.f1':
    'Last opp videoer på opptil 8 GiB med kø og fremdrift, velg omkodingskvaliteter og lagringsestimat mens originalen beholdes.',
  'product.cast.f2':
    'Last ned originalen eller konverter videoer til MP4, WebM, MOV, MKV, GIF, MP3, M4A eller Opus.',
  'product.cast.f3':
    'Adaptiv avspilling som husker kvalitet, volum og hastighet (0,5× til 2×), bilde-i-bilde, kinomodus, søvntimer og egne undertekster.',
  'product.cast.f4':
    'Kapitler på tidslinjen, klikkbare tidsstempler, bilde-for-bilde, gjenta utsnitt, lagre eller kopier et bilde og del fra et tidspunkt.',
  'product.cast.f5':
    'Direktesending fra sendeprogram over RTMP, med en personlig strømnøkkel som kan fornyes når som helst.',
  'product.cast.f6':
    'Gå direkte fra nettleser eller app med kamera-/mikrofonvelger og nivåmåler, eller gjør opptak uten å sende og trim før publisering.',
  'product.cast.f7':
    'Skjermdeling i støttede nettlesere, skrivebordssystemer og Android; opptak av direktesendinger blir automatisk til videoer på forespørsel.',
  'product.cast.f8': 'En offentlig forside og en indekserbar kanal per organisasjon.',
  'product.cast.f9':
    'Ikke-oppførte lenker, videoer bare for organisasjonen eller tilgang for bestemte personer via @brukernavn.',
  'product.cast.f10':
    'Direktechat og trådede tidsstemplede kommentarer (søkbare og sorterbare), moderert av eieren og organisasjonens administratorer.',
  'product.cast.f11':
    'Personlig bibliotek: fortsett å se, køen «Se senere», private tidsstemplede notater, kapittelredigerer og massehåndtering av videoer.',
  'product.cast.f12':
    'Tilpassbar innebyggbar spiller og oEmbed for offentlige og ikke-oppførte videoer.',
  'product.cast.f13': 'Lagringen telles mot kvoten din i Sytue Drive; alt i Den europeiske union.',
  'product.cast.f14':
    '«Last opp til Cast» fra Sytue Drive: en kopi av videoen går til Cast, og filen blir liggende i Drive.',
  'product.pages.tagline':
    'Nettstedet og nettbutikken til virksomheten din, utformet i et visuelt redigeringsprogram og publisert uten å forlate Europa.',
  'product.pages.standard':
    'Statisk, tilgjengelig HTML og CSS uten informasjonskapsler fra tredjeparter; eksport til Astro',
  'product.pages.p1':
    'Et visuelt redigeringsprogram med rammer som tilpasser seg selv til skrivebord, nettbrett og mobil.',
  'product.pages.p2':
    'Over 140 maler etter bransje, med ekte tekster og bilder som har falt i det fri.',
  'product.pages.p3': 'En nettbutikk med katalog, handlekurv og betaling til virksomhetens konto.',
  'product.pages.p4':
    'Ditt eget domene med automatisk sertifikat, eller en adresse på sites.sytue.eu.',
  'product.pages.f1':
    'Visuelt redigeringsprogram basert på rammer, med automatisk layout, gjenbrukbare komponenter og ferdige seksjoner.',
  'product.pages.f2':
    'Tre bruddpunkter (skrivebord, nettbrett og mobil), hvert med egne justeringer.',
  'product.pages.f3': 'Besøksanalyse uten informasjonskapsler, inne i nettstedets dashbord.',
  'product.pages.f4':
    'Flerspråklige nettsteder med adresser per språk, hreflang og oversettelse med hjelp fra Sytue AI.',
  'product.pages.f5':
    'Bilder fra datamaskinen din, Sytue Drive eller Sytue Photos, med alternativ tekst som etterspørres når du setter dem inn.',
  'product.pages.f6':
    'Nettbutikk med varianter, lagerbeholdning, mva. per produkt og betaling via Mollie, Adyen, Redsys eller Stripe.',
  'product.pages.f7':
    'Bestillinger med forenklet faktura utstedt av Sytue ERP, og angrerett direkte fra nettstedet.',
  'product.pages.f8':
    'Skjemaer med samtykke, en innboks for meldinger og varsler til folk i organisasjonen din.',
  'product.pages.f9':
    'Navngitte versjoner, forhåndsvisning bak en hemmelig lenke og tilbakerulling til en hvilken som helst tidligere publisering.',
  'product.pages.f10':
    'Eksport av koden til Astro, React, Next.js og native apper, og av katalogen til Shopify, WooCommerce og andre plattformer.',
  'product.pages.f11':
    'Bygg inn levende skrivebeskyttede tabeller rett fra Sytue Dashboards med tilbakekallbare tilkoblingstokener.',
  'product.bases.tagline':
    'Eksterne data, koblede tabeller og interaktive rapporter, med tilganger og full endringslogg.',
  'product.bases.standard':
    'Åpne SQL-, CSV- og JSON-koblinger; skjema og relasjoner sikres av selve databasen',
  'product.bases.p1':
    'Interaktive rapporter på et 16:9-lerret: diagrammer, kort, tabeller, matriser, slicere og kryssfiltrering.',
  'product.bases.p2':
    'Fyll tabeller fra PostgreSQL, MySQL, MariaDB, SQL Server eller REST-API-er, med manuell eller planlagt oppdatering.',
  'product.bases.p3':
    'Kunder, bestillinger eller lager i koblede tabeller med beregnede felt, visninger, skjemaer og brukerskript.',
  'product.bases.p4':
    'Rollebaserte tilganger, full endringshistorikk og åpen eksport — dataene dine blir i EU.',
  'product.bases.f1':
    'Tabeller med typede felt (tekst, tall, dato, avmerking, enkelt-/flervalg, vedlegg, vurdering) og beregnede formelfelt.',
  'product.bases.f2':
    'Relasjoner mellom tabeller: koble en bestilling til kunden, og databasen lar ikke koblingen brytes.',
  'product.bases.f3':
    'Flersidige interaktive rapporter med dra-og-slipp på 16:9-lerret: stolpe-, liggende stolpe-, linje-, område-, kake-, smultring- og punktdiagrammer, KPI-kort, tabeller, matriser, slicere og tekst.',
  'product.bases.f4':
    'Serverbaserte aggregeringer over hele tabellen med kryssfiltrering: klikk på en stolpe eller et segment for å filtrere resten av rapporten.',
  'product.bases.f5':
    'Eksterne datakilder: fyll skrivebeskyttede tabeller fra PostgreSQL, MySQL, MariaDB, SQL Server eller REST-API-er, med forhåndsvisning og manuell eller planlagt oppdatering.',
  'product.bases.f6':
    'Lagrede visninger i rutenett-, tavle-, galleri- og diagramoppsett, med flerkolonnesortering, relative datofiltre, sammenleggbare grupper, radfarger og kolonnesummer.',
  'product.bases.f7':
    'Offentlige skjemaer med obligatoriske felt for å samle inn poster, og isolerte brukerskript for å automatisere arbeid i tabellene dine.',
  'product.bases.f8':
    'Tastaturstyrt redigerbart rutenett med massehandlinger over rader, kopier/fyll celleområder, angre og gjør om samt kommentarer med svar per post.',
  'product.bases.f9':
    'Skrivebeskyttede tilkoblinger med tilbakekallbare tokener for å kjøre spørringer mot tabeller og visninger rett fra Sytue Calcus og Sytue Webs.',
  'product.bases.f10':
    'Tilganger per database og per tabell: eier, redaktør, kommentator og leser.',
  'product.bases.f11':
    'Databasemaler, duplisering av tabeller, CSV-import eller tillegg med kolonnematching og eksport til CSV eller JSON.',
  'product.bases.f12':
    'Revisjonsspor for hver endring: hvem, hvilken post og hvilket felt, før og etter.',
  'product.cloud.f12': 'Bruk, kostnader og europeisk fakturering i samme konsoll.',
  'product.cloud.f11': 'Medlemmer, API-tokener og en revisjonslogg som kan eksporteres.',
  'product.cloud.f10': 'Personvernvennlig nettanalyse uten informasjonskapsler.',
  'product.cloud.f9': 'Planlagte oppgaver og prosjektmaler.',
  'product.cloud.f8':
    'En terminal inn i containeren; start tjenesten på nytt eller sett den på pause.',
  'product.cloud.f7': 'Logger i sanntid, metrikker og overvåking med varsler.',
  'product.cloud.f6': 'Miljøvariabler og hemmeligheter per miljø.',
  'product.cloud.f5': 'Egne domener med automatisk TLS; omdirigeringer og headere.',
  'product.cloud.f4': 'S3-lagring og administrerte funksjoner.',
  'product.cloud.f3': 'Postgres-databaser med automatisk REST-API og SQL-redigerer.',
  'product.cloud.f2':
    'En forhåndsvisning for hver PR og tilbakerulling til hvilken som helst utrulling med ett klikk.',
  'product.cloud.f1':
    'Prosjekter fra repositoriet ditt (GitHub, GitLab eller ditt eget Git) med utrulling ved hver push.',
  'product.console.f1':
    'Et dashbord med organisasjonens tilstand og det som fortjener oppmerksomhet i dag.',
  'product.console.f2':
    'Brukere: onboarding, suspendering, tilbakestilling av passord og MFA, økter, aliaser og postboks.',
  'product.console.f3':
    'Statiske grupper og regelbaserte dynamiske grupper; roller med tillatelser.',
  'product.console.f4': 'Privilegert tilgang (PIM): tidsbegrenset aktivering med godkjenning.',
  'product.console.f5':
    'SSO med SAML- eller OIDC-leverandører, med tilkoblingstest; klargjøring via SCIM.',
  'product.console.f6': 'Regler for betinget tilgang og oversikt over klarerte enheter.',
  'product.console.f7':
    'Integrasjoner: OIDC-klienter, SAML og tredjepartstilkoblinger; erstatning av produkter.',
  'product.console.f8': 'Hent innhold: migrering fra andre leverandører.',
  'product.console.f9':
    'Dokumentredigerer, Rooms-kanaler, regler for Rooms på tvers av organisasjoner og policyer for eksterne signaturforespørsler.',
  'product.console.f10':
    'Styring: rettslige tilbakeholdelser, sensitivitetsetiketter, GDPR- og DSR-protokoller, innholdsmoderering og passordpolicy.',
  'product.console.f11': 'Tilgangsstyring per modul i Sytue ERP for hele organisasjonen din.',
  'product.console.f12':
    'Revisjonslogg med CSV-eksport og videresending til SIEM-et ditt; tjenestelogger.',
  'product.console.f13':
    'Ditt eget domene og merke: organisasjonens logo, aksentfarge og e-postdomene.',
  'product.console.f14':
    'Gjennomgang av effektiv tilgang, avslutningsflyter og masseverktøy for kontoer.',
  'product.id.f1':
    'Enkel pålogging (OpenID Connect og OAuth 2.0 med PKCE) for pakken og appene dine.',
  'product.id.f2':
    'Pålogging låser opp det postkvantekrypterte hvelvet i Drive, Mail, Photos, Notepads og Rooms — nøkkelen din forlater aldri enheten din i klartekst.',
  'product.id.f3': 'Tilgangsnøkler (WebAuthn) og TOTP-MFA med gjenopprettingskoder.',
  'product.id.f4':
    'Logg på med e-post, globalt @brukernavn eller bekreftet mobilnummer, og bytt den personlige adressen din mens den gamle forblir reservert som alias.',
  'product.id.f5': 'App-passord for IMAP og klienter som ikke støtter OIDC.',
  'product.id.f6': 'Økter og enheter: tilbakekall én eller alle de andre.',
  'product.id.f7': 'SAML-føderering med din IdP, og Sytue som SAML-IdP for andre apper.',
  'product.id.f8': 'Klargjøring via SCIM fra katalogen din.',
  'product.id.f9': 'Invitasjoner, e-post- og SMS-bekreftelse samt gjenoppretting av passord.',
  'product.id.f10': 'En profil for iPhone og Mac (.mobileconfig) med ett trykk.',
  'product.id.f11': 'Passordpolicyer og tilgangsregler fastsatt av organisasjonen.',
  'product.id.f12':
    'Selvbetjent GDPR-dataeksport, selvbetjent kontosletting med 30 dagers angrefrist, dynamisk klientregistrering (DCR) og standard discovery.',
  'product.erp.f1': 'Tjuefire moduler og trettiseks modeller i én tjeneste og én database.',
  'product.erp.f2':
    'Modellkatalogen er data: hver modul angir feltene sine, tilstandene sine og listekolonnene sine.',
  'product.erp.f3': 'En ny modul er én JSON-fil — ingen DDL, ingen migrering og ingen tabellåsing.',
  'product.erp.f4':
    'Ett API for alle de trettiseks modellene og ett grensesnitt med lagrede visninger, Kanban-tavler, kalendervisning og egendefinerte kolonner.',
  'product.erp.f5': 'Dobbelt bokføring med beløp i hele cent; ikke ett eneste flyttall.',
  'product.erp.f6':
    'Databasen kontrollerer balansen når transaksjonen bekreftes, ikke applikasjonskoden.',
  'product.erp.f7':
    'Avsluttede posteringer kan ikke endres: de kan ikke redigeres, slettes eller få nye linjer, med regnskapsperiodeavslutning.',
  'product.erp.f8':
    'Ett bilag, én postering: et nytt forsøk eller to åpne faner kan ikke doble inntektene.',
  'product.erp.f9':
    'Spansk og europeisk fakturering: manipulasjonssikker VERI*FACTU-kjeding, Facturae- og UBL-e-fakturaer, kreditnotaer, PDF-generering og utsending på e-post.',
  'product.erp.f10':
    'Kundefordringer, leverandørgjeld og rapporter: aldersfordeling, massebetalingspåminnelser, kontantstrømprognose, Norma 43-bankimport, hovedbok, råbalanse, resultatregnskap og balanse.',
  'product.erp.f11':
    'Innebygd kassesystem (POS): katalog, handlekurv, strekkodeskanning, kontant- og kortbetaling, parkerte salg og kasseopptelling ved stenging.',
  'product.erp.f12':
    'Tillatelser per modul og handling, godkjenningsflyter, eksterne koblinger (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards og valgfri Sytue AI med bekreftelse.',
  'product.erp.f13':
    'Felles betegnelser finnes på alle 26 språkene, og et uoversatt felt hindrer tjenesten i å starte.',
  'product.erp.f14':
    'Indeksbaserte lister: den første siden av tjue tusen rader leveres på under ett millisekund.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Nedlastinger — Sytue One for datamaskin og mobil',
  'meta.downloads.description':
    'Native Sytue One-apper for macOS, Windows, Linux, iOS og Android. Hele pakken på enheten din, med hvert systems egne integrasjoner.',
  'downloads.overline': 'Apper',
  'downloads.h1': 'Sytue One på enheten din',
  'downloads.intro':
    'Ekte apper for datamaskin og mobil: de installeres, fungerer 100 % frakoblet uten konto (tilkobling til Sytue er valgfri, med veiledet opplasting av lokale data), varsler via systemet og åpner filer rett fra maskinen din.',
  'downloads.desktop.title': 'Datamaskin',
  'downloads.desktop.body':
    'Native applikasjoner som tegnes direkte på grafikkortet ditt — ingen innebygd nettleser, rask oppstart, signerte automatiske oppdateringer, interaktive systemwidgeter og full frakoblet bruk.',
  'downloads.apps.title': 'Bare det du trenger',
  'downloads.apps.body':
    'Sytue One dekker hele arbeidsdagen. Vil du bare ha disken, kan Sytue Drive installeres for seg.',
  'downloads.includes': 'Inneholder:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Native iOS- og Android-apper med frakoblet modus, interaktive startskjermwidgeter, systemvarsler, støtte for Apple Pencil og S Pen samt tilpasningsdyktige oppsett for nettbrett og sammenleggbare enheter.',
  'downloads.selfhost.title': 'Har organisasjonen din eget domene?',
  'downloads.selfhost.body':
    'De innebygde appene kobler seg til sytue.eu. Har organisasjonen din en egen installasjon, logger du inn i nettleseren på domenet dens: pakken fungerer likt på nettet.',
  'downloads.yourSystem': 'Systemet ditt',
  'downloads.signInToGet': 'Logg på for å laste ned',
  'downloads.direct': 'Last ned {format}',
  'downloads.checksums': 'Verifiser SHA-256-sjekksummer',
  'downloads.store': 'Se i {format}',
  'downloads.soon': 'Kommer snart i {format}',
  'downloads.browser.text':
    'Foretrekker du nettleseren? Hele pakken fungerer likt på nettet, uten å installere noe:',
  'downloads.browser.link': 'åpne Sytue One',
  'platform.macos.req': 'macOS 11 eller nyere · Apple Silicon og Intel',
  'platform.windows.req': 'Windows 10 eller nyere · 64-bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bit',
  'platform.ios.req': 'iOS 14 eller nyere',
  'platform.android.req': 'Android 6.0 eller nyere',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Hver app i pakken er vår egen tjeneste, bygget på åpne, publiserte protokoller.',
  'footer.products': 'Produkter',
  'footer.resources': 'Ressurser',
  'footer.legal': 'Juridisk',
  'footer.suite': 'Pakken',
  'footer.downloads': 'Last ned appene',
  'footer.sales': 'Snakk med salg',
  'footer.privacy': 'Personvern og GDPR',
  'footer.accessibility': 'Tilgjengelighet',
  'footer.openSource': 'Åpen kildekode',
  'footer.legalNotice': 'Juridisk informasjon',
  'footer.terms': 'Vilkår',
  'footer.copyright':
    '© {year} Sytue · Data driftet i EU (Scaleway fr-par / nl-ams · egen sone i Madrid).',
  'footer.privacyNotice':
    'Vi selger ikke dataene dine og deler dem ikke med tredjeparter. Vi bruker dem ikke til profilering, reklame eller til å trene eller forbedre våre eller andres tjenester. De krypteres under overføring og lagring, og forlater vår europeiske infrastruktur bare når det er strengt nødvendig for å fakturere deg, for å varsle deg mens appen er lukket (push-tjenesten ser bare enheten din og tidspunktet, aldri innholdet) og i integrasjonene du slår på, der tredjeparten ber om godkjenningen din for dataene den skal bruke.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Fant ikke siden — Sytue One',
  'notFound.overline': 'Feil 404',
  'notFound.title': 'Vi fant ikke denne siden',
  'notFound.body': 'Lenken kan ha endret seg. Gå tilbake til startsiden eller utforsk pakken.',
  'notFound.home': 'Tilbake til startsiden',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Juridisk informasjon — Sytue One',
  'meta.legal.description':
    'Identifikasjonsopplysninger om eieren av www.sytue.eu og av tjenesten Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Juridisk informasjon',
  'aviso.intro':
    'I samsvar med artikkel 10 i den spanske loven 34/2002 av 11. juli om informasjonssamfunnstjenester og elektronisk handel (LSSI) er dette identifikasjonsopplysningene om eieren av dette nettstedet og av tjenesten Sytue One.',
  'aviso.review.body':
    'Registeropplysningene i denne informasjonen er kontrollert mot foretaksregisteret. Resten av teksten er under juridisk gjennomgang, og ordlyden kan endres uten at det den beskriver, endres.',
  'aviso.owner.title': 'Eier',
  'aviso.owner.name': 'Foretaksnavn',
  'aviso.owner.form': 'Selskapsform',
  'aviso.owner.formValue':
    'Aksjeselskap med én eier (sociedad limitada unipersonal) etter spansk rett',
  'aviso.owner.nif': 'Skatte-ID (NIF)',
  'aviso.owner.address': 'Forretningsadresse',
  'aviso.owner.registry': 'Registrering',
  'aviso.owner.registryValue':
    'Foretaksregisteret i Madrid (Registro Mercantil de Madrid), del 8, blad M-887153, oppføring 1',
  'aviso.owner.email': 'E-post',
  'aviso.owner.web': 'Nettsted',
  'aviso.scope.title': 'Formål',
  'aviso.scope.body':
    'Dette nettstedet presenterer pakken Sytue One og gir tilgang til appene i den. Bruken av tjenesten reguleres av tjenestevilkårene, og behandlingen av personopplysninger av personvernerklæringen, begge lenket nederst på hver side.',
  'aviso.ip.title': 'Immaterielle rettigheter',
  'aviso.ip.body':
    'Innholdet på dette nettstedet (tekster, design, kode og varemerkene og logoene Sytue og Sytue One) tilhører Sytue Projects, S.L. eller brukes under lisens. Navn på tredjepartsprodukter som vises som kompatibilitetsreferanser, er varemerker som tilhører sine eiere.',
  'aviso.liability.title': 'Ansvar',
  'aviso.liability.body':
    'Sytue Projects, S.L. streber etter å holde dette nettstedet tilgjengelig og oppdatert, uten å garantere at det ikke oppstår avbrudd eller feil. Selskapet er ikke ansvarlig for innholdet på tredjepartsnettsteder det lenkes til.',
  'aviso.law.title': 'Gjeldende rett',
  'aviso.law.body':
    'Denne informasjonen er underlagt spansk rett. Er du forbruker, beholder du de rettighetene og det vernetinget som loven i bostedslandet ditt i Den europeiske union gir deg.',
  'aviso.updated': 'Sist oppdatert: september 2026.',
  'meta.accessibility.title': 'Tilgjengelighetserklæring — Sytue One',
  'meta.accessibility.description':
    'Hvor tilgjengelige pakken Sytue One og dette nettstedet er, hva vi måler, hva som fortsatt ikke holder mål, og hvordan du sier fra.',
  'a11y.title': 'Tilgjengelighetserklæring',
  'a11y.intro':
    'Sytue vil at alle skal kunne bruke Sytue One og dette nettstedet, uansett hvilke hjelpemidler de bruker. Denne erklæringen gjelder www.sytue.eu og nettappene i pakken.',
  'a11y.standard.title': 'Standarden vi jobber etter',
  'a11y.standard.body':
    'Vi designer og utvikler etter WCAG 2.1 nivå AA, nivået som den europeiske standarden EN 301 549 og den europeiske tilgjengelighetsloven (direktiv (EU) 2019/882) viser til.',
  'a11y.status.title': 'Samsvarsstatus',
  'a11y.status.body':
    'Delvis i samsvar: det meste av pakken oppfyller standarden, og delene som er oppført nedenfor, oppfyller den ikke fullt ut ennå. Vi har ikke bestilt en uavhengig revisjon ennå.',
  'a11y.measures.title': 'Hva vi gjør for å komme dit',
  'a11y.measures.design':
    'Ett designsystem for hele pakken: tekstfarger med kontrollert kontrast, en synlig fokusmarkering på alle kontroller og tastaturbetjening av menyer, dialoger og lister.',
  'a11y.measures.ci':
    'Automatiske tilgjengelighetstester (Lighthouse) kjører i integrasjonsløpet ved hver endring av det offentlige nettstedet.',
  'a11y.measures.system':
    'Grensesnittet følger systeminnstillingene dine: mørkt eller lyst tema, redusert bevegelse og tekststørrelse, uten faste pikselstørrelser i skjemafelt.',
  'a11y.measures.text':
    'Alle bilder, ikoner og tomme tilstander har et tekstalternativ, og hver side oppgir språket sitt slik at skjermlesere uttaler den riktig.',
  'a11y.limits.title': 'Kjente begrensninger',
  'a11y.limits.body':
    'Regnearkets rutenett, lysbildelerretet og merknader i PDF er komplekse redigerere som fortsatt krever arbeid før de kan betjenes fullt ut med tastatur og skjermleser. Dokumenter og filer som brukerne laster opp, vises som de er, og vi tilpasser dem ikke.',
  'a11y.feedback.title': 'Si fra om det som ikke fungerer',
  'a11y.feedback.body':
    'Hvis noe i pakken eller på dette nettstedet er vanskelig eller umulig for deg å bruke, skriv til oss, så ser vi på det og svarer deg:',
  'a11y.enforcement.title': 'Hvis du ikke er fornøyd',
  'a11y.enforcement.body':
    'Hvis du har meldt fra om en barriere og ikke er fornøyd med svaret vårt, kan du kontakte myndigheten som har ansvar for tilgjengelighet i landet ditt etter den europeiske tilgjengelighetsloven.',
  'a11y.updated':
    'Denne erklæringen ble skrevet i september 2026 og revideres når pakken endres vesentlig.',
  'meta.openSource.title': 'Åpen kildekode — Sytue One',
  'meta.openSource.description':
    'Sytue bygger nesten alt fra bunnen av, men finner ikke opp på nytt det som allerede fungerer godt. De åpen kildekode-prosjektene pakken bygger på.',
  'oss.title': 'Åpen kildekode',
  'oss.intro':
    'Sytue bygger nesten alt fra bunnen av: e-posten, redigeringsverktøyene, kalenderen. Men det finner ikke opp på nytt det som allerede fungerer godt. Dette er de åpen kildekode-prosjektene som noen deler av pakken bygger på.',
  'oss.livekit.body': 'Lyd og video i sanntid for samtaler i Sytue Rooms kjører på LiveKit.',
  'oss.postgres.body':
    'Hver tjeneste i pakken lagrer dataene sine i PostgreSQL, én database per organisasjon.',
  'meta.privacy.title': 'Personvern og GDPR — Sytue One',
  'meta.privacy.description':
    'Slik behandler Sytue One personopplysninger: behandlingsansvarlig, opplysninger, rettslig grunnlag, lagring, databehandlere, sikkerhet, internasjonale overføringer og rettighetene dine etter GDPR.',
  'legal.overline': 'Juridisk',
  'legal.updated': 'Sist oppdatert: juli 2026.',
  'legal.review.title': 'Under juridisk gjennomgang.',
  'privacy.title': 'Personvern og GDPR',
  'privacy.review.body':
    'Denne erklæringen beskriver nøyaktig hvordan vi behandler data i dag. De konkrete lagringstidene fylles ut i den endelige versjonen, som vårt juridiske team går gjennom.',
  'privacy.controller.title': 'Behandlingsansvarlig',
  'privacy.controller.body':
    'Sytue Projects, S.L. (spansk skatte-ID B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spania; registrert i foretaksregisteret i Madrid, del 8, blad M-887153) er, som leverandør av pakken Sytue One, behandlingsansvarlig for dataene om tjenestens kontoer og organisasjoner. Kontakt for personvern:',
  'privacy.data.title': 'Hvilke data vi behandler',
  'privacy.data.account.label': 'Kontodata:',
  'privacy.data.account.body':
    'navn, e-postadresse og organisasjon, administrert av Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Organisasjonens innhold:',
  'privacy.data.content.body':
    'e-post, filer, dokumenter, kalender og meldinger som organisasjonen din lagrer i pakken. Det innholdet tilhører organisasjonen din.',
  'privacy.data.technical.label': 'Tekniske driftsdata:',
  'privacy.data.technical.body':
    'tilgangslogger og tilkoblingsdata som trengs for sikkerhet, forebygging av misbruk og drift av tjenesten.',
  'privacy.data.note':
    'Vi selger ikke data og bruker dem ikke til reklame. Infrastrukturen og lagringen som Sytue administrerer, ligger i EU (Scaleway, regionene fr-par og nl-ams, samt en lokal sone i Madrid), med kryptering under overføring (TLS 1.3) og lagring. Tilkoblinger til eksterne tjenester sender dataene du godkjenner, til leverandøren deres, i henhold til leverandørens plassering og vilkår.',
  'privacy.basis.title': 'Rettslig grunnlag',
  'privacy.basis.body':
    'Behandlingen bygger på de rettslige grunnlagene i artikkel 6 i GDPR: oppfyllelse av tjenesteavtalen med organisasjonen din, vår berettigede interesse i sikkerhet og forebygging av misbruk, oppfyllelse av rettslige forpliktelser og, der det uttrykkelig er bedt om det, ditt samtykke. Detaljene per grunnlag og per behandling kommer i den endelige teksten.',
  'privacy.retention.title': 'Lagring',
  'privacy.retention.body':
    'Vi lagrer kontodata og innhold så lenge organisasjonen din har tjenesten aktiv. Når en konto eller organisasjon avsluttes, slettes eller anonymiseres dataene innen rimelig tid, bortsett fra det vi må lagre etter loven (for eksempel fakturering). Tekniske driftslogger slettes jevnlig. De konkrete fristene per kategori står i den endelige versjonen. Rapporter om innhold oppbevares så lenge de er åpne, og slettes tolv måneder etter at de er behandlet.',
  'privacy.processors.title': 'Databehandlere og underleverandører',
  'privacy.processors.body':
    'Infrastrukturleverandøren vår er Scaleway (regionene fr-par og nl-ams), som opptrer som databehandler og kun opererer innenfor Den europeiske union; i tillegg driver vi en egen sone i Madrid (Spania) i egne lokaler. For abonnementsbetalinger bruker vi Mollie B.V. (Nederland), som bare behandler dataene som trengs for betalingen. Vi bruker ingen underleverandører utenfor EØS. Listen over underleverandører blir publisert og holdt oppdatert, med varsel før hvert tillegg.',
  'privacy.security.title': 'Sikkerhet',
  'privacy.security.body':
    'Vi bruker tekniske og organisatoriske tiltak i tråd med GDPR: kryptering under overføring (TLS 1.3) og ved lagring, isolasjon mellom organisasjoner (multi-tenant med sikkerhet på radnivå), sterk autentisering (MFA/WebAuthn), logging av tilgang og minste privilegium. Ingen systemer er ufeilbarlige: hvis et brudd rammer deg, varsler vi deg innen fristene i forordningen.',
  'privacy.cookies.title': 'Informasjonskapsler',
  'privacy.cookies.body':
    'Vi bruker bare tekniske informasjonskapsler som trengs for enkel pålogging og sikkerhet i økten. Vi bruker ingen reklamekapsler eller sporingskapsler fra tredjeparter, så det finnes ingen samtykkevegg for sporing.',
  'privacy.transfers.title': 'Internasjonale overføringer',
  'privacy.transfers.body':
    'Behandlingen og driften som Sytue administrerer, skjer i regioner i EU. Eksterne tilkoblinger som brukeren aktiverer, sender godkjente data til leverandøren deres; plasseringen avhenger av leverandøren og dennes konfigurasjon. Varsler som sendes mens appen eller nettleseren er lukket, kan også bruke eksterne tjenester. Enhetens push-tjeneste (Google, Mozilla eller Apple, avhengig av nettleseren eller telefonen din) ser en anonym identifikator for enheten din og tidspunktet for hvert varsel — aldri innholdet, som reiser ende-til-ende-kryptert og sendes tomt på iOS. Du kan slå av varsler, og da forlater ikke engang det EU.',
  'privacy.rights.title': 'Rettighetene dine',
  'privacy.rights.body1':
    'GDPR gir deg rett til innsyn, retting, sletting, protest, begrensning av behandling og dataportabilitet. Du kan bruke dem ved å skrive til',
  'privacy.rights.body2':
    '; vi svarer innen fristene i forordningen. Du har også rett til å klage til',
  'privacy.rights.authority': 'tilsynsmyndigheten din',
  'privacy.dpo.title': 'Personvernombud (DPO)',
  'privacy.dpo.body': 'For spørsmål om personvern, eller for å kontakte personvernombudet vårt:',
  'privacy.minors.title': 'Mindreårige',
  'privacy.minors.body':
    'Sytue One er en tjeneste for organisasjoner og profesjonell bruk; den er ikke rettet mot mindreårige, og vi samler ikke bevisst inn data om mindreårige.',
  'privacy.changes.title': 'Endringer i denne erklæringen',
  'privacy.changes.body':
    'Hvis vi oppdaterer denne erklæringen, endrer vi datoen for «sist oppdatert», og hvis endringene er vesentlige, sier vi fra via tjenestens kanaler før de trer i kraft.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Tjenestevilkår — Sytue One',
  'meta.terms.description':
    'Tjenestevilkår for Sytue One: leverandør, omfang, kontoer og organisasjoner, akseptabel bruk, tilgjengelighet, dataene dine, immaterielle rettigheter og gjeldende rett.',
  'terms.title': 'Tjenestevilkår',
  'terms.review.body':
    'Disse vilkårene beskriver tjenesten og bruken av den nøyaktig slik den fungerer i dag. De konkrete avtalevilkårene (tjenestenivå, ansvar og verneting) fylles ut i den endelige versjonen, som vårt juridiske team går gjennom.',
  'terms.provider.title': 'Hvem som leverer tjenesten',
  'terms.provider.body':
    'Sytue One leveres av Sytue Projects, S.L. (spansk skatte-ID B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spania; registrert i foretaksregisteret i Madrid, del 8, blad M-887153) fra infrastruktur som utelukkende ligger i Den europeiske union (Scaleway, regionene fr-par og nl-ams, og en egen sone i Madrid), og er underlagt EU-retten.',
  'terms.scope.title': 'Tjenestens omfang',
  'terms.scope.body':
    'Sytue One er en produktivitetspakke for organisasjoner: identitet (Sytue ID), e-post, filer, dokumenter, kalender, kontakter og meldinger med videosamtaler. Tjenesten avtales per organisasjon.',
  'terms.accounts.title': 'Kontoer og organisasjoner',
  'terms.accounts.body':
    'Hver organisasjon administrerer brukere, grupper og tillatelser via Sytue ID (SSO + MFA). Organisasjonens administrasjon er ansvarlig for å legge til og fjerne kontoer og for bruken av tjenesten gjennom dem.',
  'terms.use.title': 'Akseptabel bruk',
  'terms.use.body':
    'Du godtar å bruke tjenesten lovlig og ikke til ulovlig aktivitet, spam, spredning av skadevare, krenkelse av tredjeparters rettigheter eller bruk som setter sikkerheten eller tilgjengeligheten til tjenesten for andre organisasjoner i fare.',
  'terms.availability.title': 'Tilgjengelighet og støtte',
  'terms.availability.body1':
    'Vi jobber for høy tilgjengelighet og utfører vedlikehold og forbedringer løpende. Konkrete tjenestenivåforpliktelser (SLA), der de gjelder for abonnementet ditt, står i tjenesteavtalen. Støtte gis via',
  'terms.data.title': 'Dataene dine',
  'terms.data.body1':
    'Innholdet organisasjonen din lagrer i pakken, tilhører organisasjonen din. Pakken er bygget på åpne standarder (OIDC, JMAP, CalDAV, CardDAV, WebDAV), så dataene dine forblir flyttbare, og du kan ta dem med deg. Behandlingen av personopplysninger er beskrevet på siden',
  'terms.ip.title': 'Immaterielle rettigheter',
  'terms.ip.body':
    'Programvaren Sytue One er Sytues eget verk og er beskyttet av de relevante immaterielle rettighetene. Du beholder eiendomsretten til innholdet organisasjonen din lagrer i pakken; vi behandler det bare for å levere tjenesten.',
  'terms.liability.title': 'Ansvar',
  'terms.liability.body':
    'Vi gjør alt vi kan for en pålitelig og sikker tjeneste. Gjeldende garantier og ansvarsbegrensninger står i tjenesteavtalen; ingenting i disse vilkårene utelukker ansvar som loven ikke tillater å utelukke.',
  'terms.contact.title': 'Avtale og kontakt',
  'terms.contact.body1':
    'For avtalevilkår, priser per organisasjon eller spørsmål om tjenesten, skriv til',
  'terms.changes.title': 'Endringer',
  'terms.changes.body':
    'Vi kan oppdatere disse vilkårene for å gjenspeile endringer i tjenesten eller i lovgivningen. Hvis endringene er vesentlige, sier vi fra via tjenestens kanaler før de trer i kraft, og oppdaterer datoen for «sist oppdatert».',
  'terms.law.title': 'Gjeldende rett',
  'terms.law.body':
    'Tjenesten er underlagt EU-retten og retten i leverandørens land. Det konkrete vernetinget for løsning av konflikter fastsettes i den endelige teksten. Uavhengig av dette beholder du retten til å klage til tilsynsmyndigheten for personvern.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: den suverene europeiske produktivitetspakken. Identitet, e-post, filer, dokumenter, kalender, chat, videosamtaler og en PaaS, 100 % i EU.',
  'seo.org.slogan': 'Din produktivitet, suveren og europeisk.',
  'seo.website.alternateName': 'Sytue One — Europeisk office',
  'seo.office.appName': 'Sytue One — Europeisk office',
  'seo.software.description':
    'Suveren europeisk produktivitetspakke: e-post (JMAP), filer (WebDAV), felles dokumenter, kalender (CalDAV), kontakter (CardDAV), chat, videosamtaler og en PaaS. SSO med Sytue ID.',
  'seo.software.keywords':
    'europeisk office, europeisk kontorpakke, tekstbehandling, regneark, presentasjoner, PDF-redigerer, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Enkel pålogging (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-post, filer, dokumenter, kalender, kontakter, chat og videosamtaler',
  'seo.software.f3': 'Plattform for utrulling og administrerte data',
  'seo.software.f4': 'Data 100 % i EU (Scaleway)',
  'seo.offer.description': 'Gratis prøveperiode, ingen kort nødvendig.',
  'seo.downloads.description':
    'Native apper for Sytue One-pakken for datamaskin (macOS, Windows, Linux) og mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, for én person',
  'home.pricing.personal.freeBody':
    'E-post, filer, bilder, dokumenter, kalender, kontakter, notater og rom. Uten kort og uten tidsbegrensning.',
  'home.pricing.personal.note':
    'Organisasjonen din er e-posten din: ingen organisasjonsadministrasjon, ERP eller Dashboards, men alt det andre, inkludert Sytue Admin for integrasjonene og migreringene dine.',
  'home.pricing.personal.cta': 'Opprett en gratis konto',
  'grid.orgOnly': 'Bare organisasjoner',
  'grid.enDesarrollo': 'Under utvikling',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per bruker',
  'home.pricing.paidBody':
    'For organisasjoner, og også for én enkelt person. Hele pakken, med Sytue ERP, Sytue Dashboards og Sytue Admin for å drive organisasjonen din.',
  'home.pricing.thirdParty':
    'Alle abonnementer lar deg koble til din egen lagring: Google Drive, Microsoft OneDrive, en S3-bøtte (Scaleway, OVH, Hetzner, Wasabi, MinIO), en WebDAV-server som Nextcloud eller Internxt, eller NAS-en din i egne lokaler —uten åpne porter, via en Sytue-tunnel—. Sikkerhetskopiering og gjenoppretting av data i tilkoblet lagring er kundens (ditt) ansvar, og Sytue® fritas for ethvert ansvar for tap av data i lagring som er koblet til Sytue®.',
  'home.pricing.soon': 'Kommer snart',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per bruker',
  'home.pricing.enterprise.support': 'Med Premium-støtte.',
  'home.pricing.education': 'Utdanningsinstitusjoner: 50 % rabatt på Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europeisk office',
  'home.office.title': 'Det europeiske kontorverktøyet, skrevet fra bunnen av',
  'home.office.body':
    'Docus, Calcus, Diapos og CertiPDF kjører på Sytues egen kontormotor — uten tredjepartsmotorer — med innebygd støtte for DOCX, XLSX, PPTX, ODF og PDF i nettleseren og i egne skrivebordsapper.',
  'home.office.cta': 'Utforsk Sytues europeiske office',
  'productPage.officeSuite.title': 'En del av Sytues europeiske office',
  'productPage.officeSuite.body':
    'Dokumenter, regneark, presentasjoner og PDF deler samme europeiske motor, Drive-lagring og sanntidssamarbeid.',
  'productPage.officeSuite.link': 'Se hele det europeiske kontorpakken',
  'meta.office.title': 'Europeisk office — Sytue One: kontorpakke 100 % i EU',
  'meta.office.description':
    'Sytue One er den suverene europeiske kontorpakken i EU: dokumenter, regneark, presentasjoner, PDF, e-post og Drive. Kompatibel med Word, Excel, PowerPoint og ODF.',
  'office.overline': 'Europeisk office',
  'office.h1': 'Den europeiske kontorpakken bygget fra bunnen av i EU',
  'office.intro':
    'Dokumenter, regneark, presentasjoner og PDF i én suveren europeisk kontorpakke, integrert med e-post, skyfiler, kalender og videosamtaler. Åpne og lagre Word-, Excel-, PowerPoint- og OpenDocument-filer i nettleseren eller i native skrivebords- og mobilapper.',
  'office.note':
    'Gratis personlig plan (5 GB, uten kort). Egen kontormotor. 100 % EU-infrastruktur.',
  'office.apps.title': 'Fire kontorprogrammer og hele arbeidsplassen',
  'office.apps.subtitle':
    'Hvert program er skrevet fra bunnen av Sytue og lagrer automatisk i din europeiske Drive med versjonshistorikk og samarbeid i sanntid.',
  'office.apps.docs.summary':
    'Tekstbehandler med stiler, tabeller, referanser, brevfletting, sporing av endringer og eksport til DOCX, ODT og PDF.',
  'office.apps.sheets.summary':
    'Regneark med formler, pivottabeller, diagrammer, Problemløser, makroer og full kompatibilitet med XLSX, ODS og PDF.',
  'office.apps.slides.summary':
    'Presentasjoner med organisasjonstemaer, SmartArt, presentatørvisning og eksport til PPTX, ODP og PDF.',
  'office.apps.pdf.summary':
    'Innebygd PDF-leser og redigerer: merknader, skjemaer, signaturer, varig sladding og sidehåndtering.',
  'office.connected.title': 'Resten av kontoret, integrert fra start',
  'office.compat.title': 'Åpne formater og ekte kontorkompatibilitet',
  'office.compat.subtitle':
    'Arbeid sømløst med Microsoft Office- og OpenDocument-filer uten å gi opp europeisk datasuverenitet eller åpne standarder.',
  'office.compat.colApp': 'Program',
  'office.compat.colRole': 'Kontorfunksjon',
  'office.compat.colFormats': 'Kompatible formater og standarder',
  'office.compat.docsRole': 'Tekstdokumenter',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Regneark',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentasjoner',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-dokumenter',
  'office.compat.pdfFormats': 'PDF (ISO 32000), skjemaer, merknader, signaturer, sladding',
  'office.compat.suiteRole': 'E-post, filer, kalender og kontakter',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrering fra Microsoft 365 og Google Workspace',
  'office.pillars.title': 'Derfor velger mange Sytue som sitt europeiske office',
  'office.pillars.engine.title': 'Egen europeisk kontormotor',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos og CertiPDF er original programvare skrevet fra bunnen av i EU av Sytue Projects, S.L. — ikke et omdøpt skall eller en fork av tredjepartsmotorer.',
  'office.pillars.eu.title': '100 % driftet i Den europeiske union',
  'office.pillars.eu.body':
    'Alle data forblir i Scaleways europeiske regioner (Paris og Amsterdam) og vår on-premise-sone i Madrid etter GDPR, uten underleverandører utenfor EØS og uten annonseprofiler.',
  'office.pillars.native.title': 'Nett og ekte native apper',
  'office.pillars.native.body':
    'Arbeid i enhver nettleser eller installer de native skrivebordsappene for Windows, macOS, Ubuntu og Linux og mobilapper for iOS og Android — rask oppstart uten innebygd nettleser.',
  'office.pillars.migration.title': 'Veiledet migrering og egen lagring',
  'office.pillars.migration.body':
    'Ta med e-post, filer, kalendere og kontakter fra Microsoft 365 eller Google Workspace, eller koble til Google Drive, Microsoft OneDrive, Nextcloud, en S3-bøtte eller din lokale NAS.',
  'office.faq.title': 'Ofte stilte spørsmål om Sytues europeiske office',
  'office.faq.q1': 'Hva inngår i Sytue Ones europeiske kontorpakke?',
  'office.faq.a1':
    'Sytue One samler fire egenutviklede kontorprogrammer — Sytue Docus (dokumenter), Sytue Calcus (regneark), Sytue Diapos (presentasjoner) og Sytue CertiPDF (PDF) — sammen med Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms og Sytue ID under én pålogging.',
  'office.faq.q2':
    'Er det kompatibelt med Microsoft Office (Word, Excel, PowerPoint) og OpenDocument?',
  'office.faq.a2':
    'Ja. Docus, Calcus og Diapos åpner, redigerer og eksporterer både Microsoft Office-formater (DOCX, XLSX, PPTX) og OpenDocument-formater (ODT, ODS, ODP) samt PDF. CertiPDF håndterer PDF ISO 32000 direkte.',
  'office.faq.q3': 'Er dette europeiske office gratis, eller hva koster det?',
  'office.faq.a3':
    'Det finnes en varig gratisplan for én person med 5 GB lagring, uten kort og uten tidsbegrensning. For organisasjoner koster Pro 5 € per bruker per måned (200 GB, 50 % rabatt for utdanning) og Enterprise 25 € per bruker per måned (1 TB), ekskl. mva.',
  'office.faq.q4': 'Hvordan skiller Sytues kontormotor seg fra andre europeiske pakker?',
  'office.faq.a4':
    'Sytue pakker ikke om eller forker tredjepartsmotorer. Hvert program — Docus, Calcus, Diapos og CertiPDF — og hver tjeneste i pakken er original europeisk programvare på åpne protokoller og formater.',
  'office.faq.q5': 'Hvor lagres dokumentene, og hvordan overholdes GDPR?',
  'office.faq.a5':
    'All administrert infrastruktur og lagring kjører utelukkende i EU: Scaleway-regioner i Paris (fr-par) og Amsterdam (nl-ams) samt en on-premise-sone i Madrid (Spania). Data krypteres under overføring (TLS 1.3) og i hvile, selges aldri og brukes aldri til annonsering eller AI-trening.',
  'office.faq.q6': 'Fungerer det i nettleseren og som skrivebordsapp på Windows, macOS og Linux?',
  'office.faq.a6':
    'Ja. Hele kontorpakken fungerer i alle moderne nettlesere med sanntidssamarbeid og tilbyr også native skrivebordsinstallatører for Windows, macOS, Ubuntu/Debian og Linux samt mobilapper for iOS og Android.',
  'office.faq.q7': 'Hvordan kan en organisasjon migrere fra Microsoft 365 eller Google Workspace?',
  'office.faq.a7':
    'Sytue Admin inneholder migreringsverktøy for e-post, filer, kalendere og kontakter fra Microsoft 365 eller Google Workspace, og alle planer lar deg også koble til Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 eller en lokal NAS.',
};
