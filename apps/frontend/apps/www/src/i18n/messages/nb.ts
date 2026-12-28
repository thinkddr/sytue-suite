/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const nb: AppCatalog<typeof en> = {
  'skip.content': 'Gå til innholdet',
  'nav.products': 'Produkter',
  'nav.sovereignty': 'Suverenitet',
  'nav.standards': 'Åpne standarder',
  'nav.pricing': 'Priser',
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
    'Databehandleravtale, protokoll over behandlingsaktiviteter, rutine for forespørsler fra registrerte og lagringstider. Kryptert under overføring (TLS 1.3) og ved lagring.',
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
  'grid.discover': 'Utforsk',
  'product.mail.blurb': 'Privat, europeisk e-post over JMAP — uten sporing og uten reklame.',
  'product.drive.blurb': 'Filer og samarbeid under ditt eget merke.',
  'product.docs.blurb': 'Dokumenter, regneark og lysbilder med samtidig redigering i sanntid.',
  'product.calendar.blurb': 'En CalDAV-kalender koblet til resten av pakken.',
  'product.contacts.blurb': 'CardDAV-kontakter, delt i hele organisasjonen din.',
  'product.notes.blurb': 'Notatbøker som rommer alt: tekst, filer, hendelser, hele dokumenter.',
  'product.photos.blurb':
    'Bildegalleri og -redigering: originalene i Drive, redigeringene som en oppskrift.',
  'product.rooms.blurb': 'Kanaler, meldinger og videosamtaler for teamet på ett sted.',
  'product.cast.blurb': 'Video på forespørsel og direktesending: last opp, send og del, i EU.',
  'product.pages.blurb':
    'Nettsteder og nettbutikker for virksomheten din, utformet etter dine ønsker og publisert i EU.',
  'product.bases.blurb': 'Delte relasjonstabeller for kunder, bestillinger eller lager, i EU.',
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
  'product.mail.p1': 'En rask innboks med tråder, etiketter, filtre og søk.',
  'product.mail.p2': 'Legg ved filer direkte fra Sytue Drive.',
  'product.mail.p3': 'Gjør en e-post om til en hendelse i Calendar.',
  'product.mail.p4':
    'Kryptert under overføring (TLS 1.3). Sytues infrastruktur er i EU. Plasseringen av eksterne tjenester avhenger av leverandøren deres.',
  'product.drive.tagline': 'Filene dine og samarbeidet ditt under organisasjonens merke.',
  'product.drive.standard': 'WebDAV (åpen standard)',
  'product.drive.p1': 'Last opp, organiser og del med kontrollerte lenker (tillatelser og utløp).',
  'product.drive.p2': 'Forhåndsvisning av dokumenter og bilder rett på siden.',
  'product.drive.p3': 'Legg ved i Mail uten å kopiere filen.',
  'product.drive.p4': 'Lagring basert på S3 i europeiske regioner.',
  'product.docs.tagline': 'Dokumenter, regneark og lysbilder med samtidig redigering i sanntid.',
  'product.docs.standard': 'Samtidig redigering i sanntid',
  'product.docs.p1': 'Skriv sammen, med tilstedeværelse og endringer i sanntid.',
  'product.docs.p2': 'Regneark med formler og betinget formatering.',
  'product.docs.p3': 'Presentasjoner med ditt merke.',
  'product.docs.p4': 'Alt lagret i ditt europeiske Drive.',
  'product.calendar.tagline': 'Kalenderen din, koblet til resten av pakken.',
  'product.calendar.standard': 'CalDAV (åpen standard)',
  'product.calendar.p1': 'Dags-, uke- og månedsvisning.',
  'product.calendar.p2': 'Gjentakende hendelser og påminnelser.',
  'product.calendar.p3': 'Opprett hendelser direkte fra en e-post i Mail.',
  'product.calendar.p4': 'Fungerer med alle CalDAV-klienter.',
  'product.contacts.tagline': 'Organisasjonens kontakter, delte og flyttbare.',
  'product.contacts.standard': 'CardDAV (åpen standard)',
  'product.contacts.p1': 'En felles adressebok for hele organisasjonen.',
  'product.contacts.p2': 'Import og eksport i vCard.',
  'product.contacts.p3': 'Slå sammen duplikater uten å miste data.',
  'product.contacts.p4': 'Fungerer med alle CardDAV-klienter.',
  'product.notes.tagline': 'Alt du vil ta vare på, samlet på ett sted og i dine hender.',
  'product.notes.standard': 'Egen modell på åpne standarder (eget REST-API)',
  'product.notes.p1': 'Nestede notatbøker på et fritt lerret, i kolonner eller som liste.',
  'product.notes.p2':
    'Notater av alle slag: tekst, oppgaver, lenker, filer, hendelser fra Calendar, dokumenter fra Docs.',
  'product.notes.p3': 'Ende-til-ende-kryptering: passordfrasen forlater aldri nettleseren din.',
  'product.notes.p4': 'Du bestemmer hva som kommer med i søket — og hva som aldri gjør det.',
  'product.rooms.tagline': 'Kanaler, meldinger og videosamtaler for teamet, samlet.',
  'product.rooms.standard': 'Meldinger og samtaler i sanntid',
  'product.rooms.p1': 'Kanaler per team eller prosjekt.',
  'product.rooms.p2': 'En videosamtale innebygd i hver kanal.',
  'product.rooms.p3': 'Omtaler og varsler samlet på tvers av pakken.',
  'product.rooms.p4': 'Søkbar historikk fra hvor som helst i Sytue One.',
  'product.cloud.p4': 'Egne domener med automatisk TLS.',
  'product.cloud.p3': 'Administrert S3-lagring og funksjoner.',
  'product.cloud.p2': 'Postgres-database med automatisk REST-API.',
  'product.cloud.p1': 'En forhåndsvisning for hver PR og umiddelbar tilbakerulling.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline':
    'Koden din rullet ut og dataene dine administrert, i Den europeiske union.',
  'product.id.tagline': 'Én identitet for hele pakken. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (åpen standard)',
  'product.id.p1': 'Enkel pålogging på tvers av alle produkter.',
  'product.id.p2': 'MFA og tilgangsnøkler (WebAuthn).',
  'product.id.p3': 'Automatisk klargjøring (SCIM) fra katalogen din.',
  'product.id.p4': 'Profil og sikkerhet på ett sted.',
  'product.one.tagline': 'Hele Sytue One ett klikk unna, gjennom den samme døren.',
  'product.one.standard': 'Én pålogging (Sytue ID) for hele pakken',
  'product.one.p1': 'En appstarter med alle appene dine og dem organisasjonen din kobler til.',
  'product.one.p2': 'Søk i hele pakken (⌘K) fra hvilken som helst skjerm.',
  'product.one.p3':
    'Dagens agenda og ulest e-post på forsiden, ved siden av det nyeste i pakken og varslene dine.',
  'product.one.p4': 'Koble til enhetene dine og last ned de native appene.',
  'product.sheets.tagline': 'Tall som gir mening, i et regneark som jobber med deg.',
  'product.sheets.standard': 'ODF/OOXML-formater og samtidig redigering i sanntid',
  'product.sheets.p1': 'Formler, betinget formatering og datavalidering.',
  'product.sheets.p2': 'Hent inn ekstern data og kjør spørringer uten å forlate regnearket.',
  'product.sheets.p3': 'Diagrammer, minidiagrammer, slicere og datatabeller.',
  'product.sheets.p4': 'Eksport til ODS og XLSX; åpne Excel-filer.',
  'product.slides.tagline': 'Fortell historien; lysbildet henger med.',
  'product.slides.standard': 'ODF/OOXML-formater og samtidig redigering i sanntid',
  'product.slides.p1': 'Presentasjonstemaer med organisasjonens identitet.',
  'product.slides.p2': 'Presentatørvisning med notater og neste lysbilde.',
  'product.slides.p3': 'Bilder, figurer, diagrammer og SmartArt.',
  'product.slides.p4': 'Eksport til ODP, PPTX og PDF; åpne PowerPoint-filer.',
  'product.pdf.tagline': 'PDF fra start til slutt, i nettleseren din.',
  'product.pdf.standard': 'PDF (ISO 32000) med standard merknader og skjemaer',
  'product.pdf.p1': 'Uthev, understrek, kommenter og tegn i dokumentet.',
  'product.pdf.p2': 'Skjemaer: fyll ut felt eller lag dine egne.',
  'product.pdf.p3': 'Slå sammen, trekk ut, roter, nummerer og legg til vannmerke.',
  'product.pdf.p4': 'Signaturpanel, permanent sladding og passordbeskyttede dokumenter.',
  'product.console.tagline': 'Styr pakken uten å forlate én skjerm.',
  'product.console.standard': 'SCIM, SAML og OpenID Connect (åpne standarder)',
  'product.console.p1': 'Brukere, grupper (også dynamiske) og roller.',
  'product.console.p2': 'SSO med leverandøren din og klargjøring via SCIM.',
  'product.console.p3':
    'Regler for betinget tilgang, enheter og privilegert tilgang med godkjenning.',
  'product.console.p4':
    'Revisjonslogg du kan eksportere til SIEM-et ditt, og rettslige tilbakeholdelser.',
  'product.erp.tagline': 'Hele ERP-systemet, med modellkatalogen som en datafil.',
  'product.erp.standard': 'Dobbelt bokføring, en JSON-modellkatalog og ett REST-API',
  'product.erp.p1':
    'Tjuefire moduler og trettiseks modeller: kontakter, salg, innkjøp, lager, produksjon, fakturering, regnskap, prosjekter og HR.',
  'product.erp.p2':
    'Å legge til en modul betyr å skrive en JSON-fil: ingen migrering, ingen ny rute og ikke noe grensesnittarbeid.',
  'product.erp.p3':
    'Beløp lagres i hele cent, aldri som flyttall, og databasen håndhever balansen.',
  'product.erp.p4':
    'Bokførte posteringer er urørlige: de rettes med en ny postering, og det er det som skiller en hovedbok fra et regneark.',
  'product.one.f1':
    'En appstarter med pakkens apper og tredjepartsappene organisasjonen din kobler til.',
  'product.one.f2':
    'Hurtighandlinger: skriv en e-post, nytt dokument, last opp til Drive, opprett en hendelse.',
  'product.one.f3': 'Nylig i pakken: det siste du har jobbet med i Drive, Docus, Mail eller Rooms.',
  'product.one.f4': 'Globalt søk med ⌘K eller Ctrl K, med resultater fra alle apper.',
  'product.one.f5': 'Varslingssenter og tilstedeværelse delt på tvers av pakken.',
  'product.one.f6':
    'Koble til enhetene dine: en profil for iPhone og Mac, Android og datamaskin, i to trinn.',
  'product.one.f7': 'Nedlasting av de native appene for datamaskin og mobil.',
  'product.one.f8': 'En velkomstveiviser som gjør organisasjonen klar uten manualer.',
  'product.mail.f1': 'Samtaletråder med lesing, svar og videresending med ett klikk.',
  'product.mail.f2':
    'Mapper, fargede etiketter og søk med operatorer (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatiske regler som arkiverer, merker eller flytter e-post når den kommer.',
  'product.mail.f4': 'Planlagt sending og «Angre sending».',
  'product.mail.f5': 'Signaturer, avsenderaliaser og automatisk fraværssvar.',
  'product.mail.f6': 'Delte og delegerte postbokser med rettigheter til å lese og sende.',
  'product.mail.f7':
    'Redigering med formatert tekst og vedlegg fra Sytue Drive uten å kopiere filer.',
  'product.mail.f8':
    'Eksternt innhold blokkert som standard: ingen får vite når du åpner en e-post.',
  'product.mail.f9': 'Signert e-post (PGP og S/MIME) gjenkjennes og merkes; TLS under overføring.',
  'product.mail.f10':
    'Tilgang også fra Thunderbird, Outlook, Apple Mail eller telefonen, med app-passord.',
  'product.mail.f11':
    'Mottakere som brikker med adresseboken i Contacts ett klikk unna, og en advarsel hvis du skriver «vedlagt» uten å legge ved noe.',
  'product.mail.f12':
    'Regler rett fra en åpen e-post, tøm papirkurven på én gang, og hurtigtaster med «?».',
  'product.drive.f1': 'Min disk, teamdisker, delt med meg, nylige, favoritter og papirkurv.',
  'product.drive.f2': 'Dra for å laste opp; mapper, flytt, kopier, gi nytt navn og flervalg.',
  'product.drive.f3': 'Delingslenker med to nivåer (se eller redigere), passord og utløp.',
  'product.drive.f4': 'Versjonshistorikk med gjenoppretting.',
  'product.drive.f5': 'Forhåndsvis dokumenter, bilder og PDF-er uten å laste ned.',
  'product.drive.f6':
    'Åpne og rediger kontordokumenter i Docus, Calcus og Diapos; PDF-er i CertiPDF.',
  'product.drive.f7':
    'Sensitivitetsetiketter som blokkerer offentlige lenker der de ikke hører hjemme.',
  'product.drive.f8': 'Del til en kanal i Rooms eller legg ved i Mail uten å kopiere filen.',
  'product.drive.f9':
    'WebDAV-tilgang og en skrivebordsklient for å se filene dine på datamaskinen.',
  'product.drive.f10': 'S3-lagring i europeiske regioner, med kvoten alltid synlig.',
  'product.docs.f1':
    'Samtidig redigering i sanntid, med tilstedeværelse og uten å gå i beina på hverandre.',
  'product.docs.f2':
    'Et bånd med faner: Hjem, Sett inn, Referanser, Masseutsendelser og Se gjennom.',
  'product.docs.f3': 'Tabeller, bilder, figurer, SmartArt, diagrammer, symboler og vannmerker.',
  'product.docs.f4': 'Referanser: innholdsfortegnelse, fotnoter, sitater og bibliografi.',
  'product.docs.f5': 'Masseutsendelser: fletting for brev og etiketter.',
  'product.docs.f6': 'Kommentartråder, gjennomgang av endringer og versjoner.',
  'product.docs.f7':
    'Valgfri AI-assistent til å omskrive, oversette eller oppsummere, bare hvis organisasjonen din slår den på.',
  'product.docs.f8': 'Eksport til ODT, DOCX og PDF; åpne Word-filer fra Drive.',
  'product.docs.f9': 'Topptekster, bunntekster, sidenummerering og gjenbrukbare blokker.',
  'product.docs.f10': 'Automatisk lagring i ditt europeiske Drive, med historikk.',
  'product.docs.f11':
    'Last ned fra forsiden som PDF, HTML, Markdown, OpenDocument eller Microsoft Office.',
  'product.sheets.f1': 'Formler med kontekstuell hjelp og umiddelbar omberegning.',
  'product.sheets.f2':
    'Betinget formatering, datavalidering og tallformater etter nasjonal innstilling.',
  'product.sheets.f3': 'Diagrammer av flere typer, minidiagrammer og slicere.',
  'product.sheets.f4': 'Datatabeller med summer og sortering; pivottabell.',
  'product.sheets.f5': 'Ekstern data: koble til en kilde og kjør spørringer fra regnearket.',
  'product.sheets.f6': 'Problemløser for å finne verdien som oppfyller et mål.',
  'product.sheets.f7': 'Makroer for å automatisere gjentakende oppgaver.',
  'product.sheets.f8': 'Samarbeid i sanntid med tilstedeværelse og kommentarer.',
  'product.sheets.f9': 'Filtre, slicere og søk i regnearket.',
  'product.sheets.f10': 'Eksport til ODS, XLSX og PDF; åpne Excel-filer fra Drive.',
  'product.slides.f1': 'Temaer og paletter i tråd med organisasjonens merke.',
  'product.slides.f2': 'Et lerret med figurer, bilder, diagrammer, SmartArt og koblingslinjer.',
  'product.slides.f3': 'Presenter i fullskjerm med presentatørvisning og notater.',
  'product.slides.f4': 'Samarbeid i sanntid med tilstedeværelse og kommentarer.',
  'product.slides.f5': 'Lysbilder med bakgrunner, plakater og oppsett.',
  'product.slides.f6': 'Eksport til ODP, PPTX og PDF.',
  'product.slides.f7': 'Åpne PowerPoint-filer fra Drive.',
  'product.slides.f8': 'Automatisk lagring med versjoner.',
  'product.pdf.f1':
    'En rask visning med disposisjon, miniatyrer, søk og zoom til side eller bredde.',
  'product.pdf.f2':
    'Merknader: uthev, understrek, gjennomstrek, kommenter, tegn, figurer, piler og stempler.',
  'product.pdf.f3': 'Tekstbokser, målinger og skjermbilder av områder.',
  'product.pdf.f4': 'Skjemaer: fyll ut eksisterende felt eller legg til dine egne.',
  'product.pdf.f5': 'Panel for signering av dokumenter.',
  'product.pdf.f6':
    'Permanent sladding: det du markerer, forsvinner fra filen, ikke bare fra visningen.',
  'product.pdf.f7':
    'Sider: slå sammen, trekk ut, slett, roter, nummerer (også Bates), topptekster og bunntekster.',
  'product.pdf.f8': 'Vannmerke, bakgrunn og redigerbare metadata.',
  'product.pdf.f9': 'Passordbeskyttede dokumenter og tillatelser.',
  'product.pdf.f10': 'Opplesning og kommentartråder.',
  'product.calendar.f1': 'Måneds-, uke-, dags- og agendavisning, med minikalender og «I dag».',
  'product.calendar.f2':
    'Daglig, ukentlig eller månedlig gjentakelse med slutt; rediger bare denne, denne og de neste, eller alle.',
  'product.calendar.f3': 'Påminnelser per hendelse og varsler i pakken.',
  'product.calendar.f4': 'Invitasjoner med svar (kommer, kanskje, nei) og oppfølging.',
  'product.calendar.f5': '«Finn et tidspunkt» som passer for alle deltakerne.',
  'product.calendar.f6': 'Rom og ressurser som kan bookes, med tilgjengelighet.',
  'product.calendar.f7': 'Delte kalendere med tillatelser, og dem andre deler med deg.',
  'product.calendar.f8': 'Abonner på eksterne kalendere (ICS) og hold flere fargekodede kalendere.',
  'product.calendar.f9': 'Opprett en hendelse fra en melding i Mail eller fra et notat.',
  'product.calendar.f10':
    'Fungerer med alle CalDAV-klienter: Apple Calendar, Thunderbird med flere.',
  'product.calendar.f11':
    'Dupliser en hendelse eller kopier den til kalenderen din, og last den ned som .ics for alle utenfor Sytue.',
  'product.contacts.f1': 'Adressebøker, inkludert organisasjonens felles adressebok.',
  'product.contacts.f2':
    'Et komplett kort: telefoner, e-poster, adresser, organisasjon, fødselsdag, notater og bilde.',
  'product.contacts.f3': 'Etiketter og favoritter for å gruppere og finne.',
  'product.contacts.f4': 'Oppdagelse og sammenslåing av duplikater uten å miste data.',
  'product.contacts.f5': 'Import og eksport av vCard og CSV; eksport av én kontakt.',
  'product.contacts.f6': 'Massehandlinger og papirkurv med gjenoppretting.',
  'product.contacts.f7': 'Umiddelbart søk og autofullføring mens du skriver i Mail.',
  'product.contacts.f8': 'Fungerer med alle CardDAV-klienter.',
  'product.contacts.f9': 'Kommende fødselsdager fra adresseboken, med denne månedens markert.',
  'product.contacts.f10':
    'Opprett et møte med en kontakt eller kopier kontaktens e-postadresse uten å forlate kortet.',
  'product.notes.f1':
    'Nestede notatbøker med ikon og farge; tre oppsett: fritt, kolonner og liste.',
  'product.notes.f2':
    'Tolv typer notater: tekst, oppgaver, lenker, farge, bilde og henvisninger til Drive, Docus, Calendar, Rooms og andre notater.',
  'product.notes.f3':
    'En redigerer med formatering (fet, lister, lenker) som lagrer når du går ut.',
  'product.notes.f4':
    'Tagger, fest, dupliser, flytt mellom notatbøker, grupper og dra rundt på lerretet.',
  'product.notes.f5':
    'Synlighet per notatbok: privat, personlig, organisasjon eller offentlig lenke.',
  'product.notes.f6': 'Kryptering i nettleseren for sensitive notatbøker: Sytue kan ikke lese dem.',
  'product.notes.f7': 'Du bestemmer hvilke notatbøker som kommer med i pakkens søk.',
  'product.notes.f8': 'Tilbakekoblinger: se hvilke notater som peker hit.',
  'product.notes.f9': 'Eksporter en hel notatbok til HTML, PDF, Markdown og mer; importer kopier.',
  'product.notes.f10': 'Del et notat til en kanal i Rooms; slipp eller lim inn for å lage notater.',
  'product.notes.f11':
    'Tabeller i redigereren og Markdown-snarveier mens du skriver: «- », «# », «> » og «```».',
  'product.notes.f12':
    'Flytt et notat til en annen notatbok, eksporter ett enkelt notat og sorter notatboken slik du vil.',
  'product.photos.tagline': 'Bildene dine, i orden og slik du vil ha dem, uten å forlate Europa.',
  'product.photos.standard': 'Originaler i Sytue Drive; redigeringsmotor i nettleseren din',
  'product.photos.p1': 'En tidslinje per måned med søk etter navn.',
  'product.photos.p2': 'Album med forsidebilde; visning i fullskjerm.',
  'product.photos.p3': 'Redigering av lys, farge, rotasjon, speiling og beskjæring, i sanntid.',
  'product.photos.p4': 'Hver redigering er en oppskrift: originalen røres aldri.',
  'product.photos.f1':
    'En tidslinje gruppert etter måned, med søk etter navn og skarpe miniatyrer.',
  'product.photos.f2':
    'Album: opprett, gi nytt navn, velg forsidebilde, legg til fra visningen og fjern.',
  'product.photos.f3': 'Visning i fullskjerm med tastaturnavigasjon.',
  'product.photos.f4':
    'En redigerer med fire glidebrytere (eksponering, kontrast, metning, temperatur), rotasjon og speiling.',
  'product.photos.f5':
    'Dra for å beskjære og hurtigtaster; forhåndsvisning på GPU med CPU som reserve.',
  'product.photos.f6':
    'Hver redigering er en oppskrift som lagres for seg: originalen i Drive endres aldri.',
  'product.photos.f7':
    'Eksport i full oppløsning, beregnet på serveren med de samme formlene som i forhåndsvisningen.',
  'product.photos.f8': 'Papirkurv med gjenoppretting.',
  'product.photos.f9':
    'Originalene ligger i Sytue Drive; avledede versjoner er en hurtigbuffer som kan gjenskapes.',
  'product.photos.f10': 'EXIF-data lest fra selve filen; alt i Den europeiske union.',
  'product.photos.f11':
    'Flervalg per måned: til et nytt album, til papirkurven eller last ned alt på én gang.',
  'product.photos.f12':
    'Lysbildefremvisning, full størrelse, rotasjon fra visningen og beskjæring med fast forhold.',
  'product.rooms.f1': 'Offentlige og private kanaler i kategorier; direktemeldinger og grupper.',
  'product.rooms.f2': 'Tråder, reaksjoner, omtaler, festede og lagrede meldinger og utkast.',
  'product.rooms.f3':
    'Formatering med en «Aa»-linje og snarveier: fet, kursiv, kode, sitater, lister og lenker.',
  'product.rooms.f4': 'Vedlegg, bilder, GIF-er og egne emojier; filer fra Drive.',
  'product.rooms.f5': 'Planlagt sending, prioritet, lesebekreftelse og «sett av».',
  'product.rooms.f6': 'Skråstrekkommandoer og kort: avstemninger og oppgaver som kan tildeles.',
  'product.rooms.f7': 'Videosamtaler i kanalen: kamera, skjerm, rekk opp hånden, chat og opptak.',
  'product.rooms.f8': 'Planlagte møter og invitasjonslenker.',
  'product.rooms.f9': 'Roboter, webhooks og integrasjoner med andre verktøy.',
  'product.rooms.f10': 'Tilstedeværelse og egendefinert status; varslingsinnstillinger per kanal.',
  'product.rooms.f11': 'Søk i historikken, også fra hele pakken.',
  'product.rooms.f12': 'Sanntid over WebSocket, med ny tilkobling og uten tapte meldinger.',
  'product.rooms.f13': 'Rask kanalbytte med Ctrl+G, merk alt som lest, og snarveier med «?».',
  'product.cast.tagline':
    'Videoene dine og direktesendingene dine, på forespørsel og i sanntid, uten å forlate Europa.',
  'product.cast.standard':
    'HLS-avspilling i nettleseren; RTMP-inngang fra hvilket som helst sendeprogram',
  'product.cast.p1': 'Last opp en video, så omkodes den i flere kvaliteter for alle skjermer.',
  'product.cast.p2': 'Gå direkte fra et sendeprogram, fra nettleseren eller fra appen.',
  'product.cast.p3':
    'Fire synlighetsnivåer: offentlig, ikke oppført, organisasjon eller bestemte personer.',
  'product.cast.p4': 'Direktechat og kommentarer, med enkel moderering av den som publiserer.',
  'product.cast.f1': 'Last opp videoer på opptil 8 GiB; originalen beholdes.',
  'product.cast.f2': 'Adaptiv avspilling i tre kvaliteter; nettleseren velger den beste.',
  'product.cast.f3': 'Direktesending fra et sendeprogram over RTMP, med en strømnøkkel per person.',
  'product.cast.f4':
    'Direkte fra nettleseren eller appen: kamera og mikrofon. Skjermdeling i støttede nettlesere, skrivebordssystemer og Android; ikke tilgjengelig i iOS/iPadOS-appen.',
  'product.cast.f5': 'Opptak av direktesendinger blir automatisk til videoer på forespørsel.',
  'product.cast.f6': 'En offentlig forside og en kanal per organisasjon, indekserbare.',
  'product.cast.f7':
    'Ikke-oppførte lenker, videoer bare for organisasjonen eller tilgang for bestemte personer via @brukernavn.',
  'product.cast.f8':
    'Direktechat og trådede kommentarer, moderert av den som publiserer og organisasjonens administratorer.',
  'product.cast.f9': 'Innebyggbar spiller og oEmbed for offentlige og ikke-oppførte videoer.',
  'product.cast.f10': 'Lagringen telles mot kvoten din i Sytue Drive; alt i Den europeiske union.',
  'product.cast.f11':
    '«Last opp til Cast» fra Sytue Drive: en kopi av videoen går til Cast, og filen blir liggende i Drive.',
  'product.pages.tagline':
    'Nettstedet og nettbutikken til virksomheten din, utformet i et visuelt redigeringsprogram og publisert uten å forlate Europa.',
  'product.pages.standard':
    'Statisk, tilgjengelig HTML og CSS uten informasjonskapsler fra tredjeparter; eksport til Astro',
  'product.pages.p1':
    'Et visuelt redigeringsprogram med rammer som tilpasser seg selv til skrivebord, nettbrett og mobil.',
  'product.pages.p2': 'Ti maler etter bransje, med ekte tekster og bilder som har falt i det fri.',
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
  'product.bases.tagline':
    'Koblede tabeller for kunder, bestillinger eller lager, med tilganger og logg over hver endring.',
  'product.bases.standard': 'Åpne CSV og JSON; skjema og relasjoner sikres av selve databasen',
  'product.bases.p1':
    'Kunder, bestillinger eller lager i koblede tabeller, uten å kunne noe om databaser.',
  'product.bases.p2': 'Del med organisasjonen din med den rollen du velger.',
  'product.bases.p3': 'Hver endring logges: hvem som gjorde den, og hva som sto før.',
  'product.bases.p4': 'Dataene dine blir i EU, og du eksporterer dem når du vil.',
  'product.bases.f1': 'Tabeller med felt for tekst, tall, dato, avmerking, enkeltvalg og flervalg.',
  'product.bases.f2':
    'Relasjoner mellom tabeller: koble en bestilling til kunden, og databasen lar ikke koblingen brytes.',
  'product.bases.f3':
    'Redigerbart rutenett med tastaturet, lesbart for skjermlesere og brukbart på mobilen.',
  'product.bases.f4': 'Tilganger per database og per tabell: eier, redaktør, kommentator og leser.',
  'product.bases.f5': 'Importer en CSV-fil som ny tabell og eksporter til CSV eller JSON.',
  'product.bases.f6': 'Logg over hver endring: hvem, hvilken post og hvilket felt, før og etter.',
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
  'product.console.f9': 'Dokumentredigerer og Rooms-kanaler du kan administrere.',
  'product.console.f10':
    'Styring: rettslige tilbakeholdelser, sensitivitetsetiketter og passordpolicy.',
  'product.console.f11':
    'Revisjonslogg med CSV-eksport og videresending til SIEM-et ditt; tjenestelogger.',
  'product.console.f12': 'Ditt eget domene og merke: organisasjonens logo og e-postdomene.',
  'product.id.f1':
    'Enkel pålogging (OpenID Connect og OAuth 2.0 med PKCE) for pakken og appene dine.',
  'product.id.f2': 'Tilgangsnøkler (WebAuthn) og TOTP-MFA med gjenopprettingskoder.',
  'product.id.f3': 'App-passord for IMAP og klienter som ikke støtter OIDC.',
  'product.id.f4': 'Økter og enheter: tilbakekall én eller alle de andre.',
  'product.id.f5': 'SAML-føderering med din IdP, og Sytue som SAML-IdP for andre apper.',
  'product.id.f6': 'Klargjøring via SCIM fra katalogen din.',
  'product.id.f7': 'Invitasjoner, bekreftelse av e-post og gjenoppretting av passord.',
  'product.id.f8': 'En profil for iPhone og Mac (.mobileconfig) med ett trykk.',
  'product.id.f9': 'Passordpolicyer og tilgangsregler fastsatt av organisasjonen.',
  'product.id.f10': 'Dynamisk klientregistrering (DCR) og standard discovery.',
  'product.erp.f1': 'Tjuefire moduler og trettiseks modeller i én tjeneste og én database.',
  'product.erp.f2':
    'Modellkatalogen er data: hver modul angir feltene sine, tilstandene sine og listekolonnene sine.',
  'product.erp.f3': 'En ny modul er én JSON-fil — ingen DDL, ingen migrering og ingen tabellåsing.',
  'product.erp.f4':
    'Ett API for alle de trettiseks modellene, og ett grensesnitt generert fra katalogen.',
  'product.erp.f5': 'Dobbelt bokføring med beløp i hele cent; ikke ett eneste flyttall.',
  'product.erp.f6':
    'Databasen kontrollerer balansen når transaksjonen bekreftes, ikke applikasjonskoden.',
  'product.erp.f7':
    'Avsluttede posteringer kan ikke endres: de kan ikke redigeres, slettes eller få nye linjer.',
  'product.erp.f8':
    'Ett bilag, én postering: et nytt forsøk eller to åpne faner kan ikke doble inntektene.',
  'product.erp.f9':
    'Felles betegnelser finnes på alle 26 språkene, og et uoversatt felt hindrer tjenesten i å starte.',
  'product.erp.f10':
    'Indeksbaserte lister: den første siden av tjue tusen rader leveres på under ett millisekund.',
  'meta.downloads.title': 'Nedlastinger — Sytue One for datamaskin og mobil',
  'meta.downloads.description':
    'Native Sytue One-apper for macOS, Windows, Linux, iOS og Android. Hele pakken på enheten din, med hvert systems egne integrasjoner.',
  'downloads.overline': 'Apper',
  'downloads.h1': 'Sytue One på enheten din',
  'downloads.intro':
    'Ekte apper for datamaskin og mobil: de installeres, bor i Dock eller Start-menyen, varsler deg via systemvarsler og åpner filer fra enheten din.',
  'downloads.desktop.title': 'Datamaskin',
  'downloads.desktop.body':
    'Én innebygd app per produkt, som tegner sitt eget grensesnitt med grafikkortet: ingen nettleser inni, så den starter raskt og bruker ressurser som en systemapp.',
  'downloads.apps.title': 'Bare det du trenger',
  'downloads.apps.body':
    'Sytue One dekker hele arbeidsdagen. Vil du bare ha disken, kan Sytue Drive installeres for seg.',
  'downloads.includes': 'Inneholder:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Native apper for iOS og Android, med systemvarsler, deling og tilgang til filer og kamera.',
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
  'meta.notFound.title': 'Fant ikke siden — Sytue One',
  'notFound.overline': 'Feil 404',
  'notFound.title': 'Vi fant ikke denne siden',
  'notFound.body': 'Lenken kan ha endret seg. Gå tilbake til startsiden eller utforsk pakken.',
  'notFound.home': 'Tilbake til startsiden',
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
  'seo.org.description':
    'Sytue One: den suverene europeiske produktivitetspakken. Identitet, e-post, filer, dokumenter, kalender, chat, videosamtaler og en PaaS, 100 % i EU.',
  'seo.org.slogan': 'Din produktivitet, suveren og europeisk.',
  'seo.software.description':
    'Suveren europeisk produktivitetspakke: e-post (JMAP), filer (WebDAV), felles dokumenter, kalender (CalDAV), kontakter (CardDAV), chat, videosamtaler og en PaaS. SSO med Sytue ID.',
  'seo.software.f1': 'Enkel pålogging (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-post, filer, dokumenter, kalender, kontakter, chat og videosamtaler',
  'seo.software.f3': 'Plattform for utrulling og administrerte data',
  'seo.software.f4': 'Data 100 % i EU (Scaleway)',
  'seo.offer.description': 'Gratis prøveperiode, ingen kort nødvendig.',
  'seo.downloads.description':
    'Native apper for Sytue One-pakken for datamaskin (macOS, Windows, Linux) og mobil (iOS, Android).',
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, for én person',
  'home.pricing.personal.freeBody':
    'E-post, filer, bilder, dokumenter, kalender, kontakter, notater og rom. Uten kort og uten tidsbegrensning.',
  'home.pricing.personal.note':
    'Organisasjonen din er e-posten din: ingen organisasjonsadministrasjon og ingen ERP, men alt det andre, inkludert Sytue Admin for integrasjonene og migreringene dine.',
  'home.pricing.personal.cta': 'Opprett en gratis konto',
  'grid.orgOnly': 'Bare organisasjoner',
  'grid.enDesarrollo': 'Under utvikling',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per bruker',
  'home.pricing.paidBody':
    'For organisasjoner, og også for én enkelt person. Hele pakken, med Sytue ERP og Sytue Admin for å drive organisasjonen din.',
  'home.pricing.thirdParty':
    'Alle abonnementer lar deg koble til din egen lagring: Google Drive, Microsoft OneDrive, en S3-bøtte (Scaleway, OVH, Hetzner, Wasabi, MinIO), en WebDAV-server som Nextcloud eller Internxt, eller NAS-en din i egne lokaler —uten åpne porter, via en Sytue-tunnel—. Sikkerhetskopiering og gjenoppretting av data i tilkoblet lagring er kundens (ditt) ansvar, og Sytue® fritas for ethvert ansvar for tap av data i lagring som er koblet til Sytue®.',
  'home.pricing.soon': 'Kommer snart',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per bruker',
  'home.pricing.enterprise.support': 'Med Premium-støtte.',
  'home.pricing.education': 'Utdanningsinstitusjoner: 50 % rabatt på Pro.',
};
