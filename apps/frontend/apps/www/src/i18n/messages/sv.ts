/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sv: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Hoppa till innehållet',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Brödsmulor',
  'nav.products': 'Produkter',
  'nav.sovereignty': 'Suveränitet',
  'nav.standards': 'Öppna standarder',
  'nav.pricing': 'Priser',
  'footer.office': 'Europeiskt office',
  'footer.pricing': 'Priser',
  'home.pricing.title': 'Tre abonnemang, hela sviten',
  'home.pricing.body':
    'Samma produkter i alla tre: det enda som skiljer är lagringsutrymmet per användare. Inga nedbantade utgåvor.',
  'home.pricing.tax': 'exkl. moms',
  'home.pricing.per': '/Användare/Månad',
  'home.pricing.cta': 'Prata med sälj',
  'home.pricing.commitment.title': 'Ett löfte för livet',
  'home.pricing.commitment.body':
    'Priset per användare höjs med 0,50 € vart fjärde år, och inget annat: för livet. Du vet det från dagen du går med och det ändras inte.',
  'home.pricing.included.title': 'En enda utgåva',
  'home.pricing.included.body':
    'Inga abonnemang per funktion, inga nivåer, inga nedbantade utgåvor: hela sviten ingår i priset per användare, med samma funktioner för alla.',
  'home.pricing.metered.title': 'Vad som faktureras separat',
  'home.pricing.metered.body': 'Extra lagringsutrymme: efter användning eller i block.',
  'home.pricing.storage.title': 'Lagringen är gemensam',
  'home.pricing.storage.body':
    'Varje persons kvot läggs till organisationens: det en person inte använder kommer resten av organisationen till godo. Och kvoten per användare kan justeras från organisationen.',
  'home.pricing.more': 'Priser i detalj, med kalkylator',
  'meta.pricing.title': 'Priser — Sytue One',
  'meta.pricing.description':
    'Tre planer med hela sviten, med pris per användare och månad. Räkna ut vad Sytue One kostar din organisation.',
  'pricing.calc.title': 'Vad skulle det kosta?',
  'pricing.calc.body': 'Välj en plan och hur många som ska använda den.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Antal användare',
  'pricing.calc.seatsHelp': 'En användare för varje person med eget konto.',
  'pricing.calc.education': 'Utbildningsinstitution',
  'pricing.calc.perUser': 'Per användare och månad',
  'pricing.calc.total': 'Totalt per månad',
  'nav.downloads': 'Nedladdningar',
  'nav.aria': 'Webbplatsnavigering',
  'nav.ariaMobile': 'Mobilnavigering',
  'nav.home': 'Sytue One — Start',
  'nav.openMenu': 'Öppna menyn',
  'nav.closeMenu': 'Stäng menyn',
  'theme.toLight': 'Byt till ljust läge',
  'theme.toDark': 'Byt till mörkt läge',
  'lang.label': 'Språk',
  'cta.start': 'Börja gratis',
  'cta.signIn': 'Logga in',
  'cta.seeSuite': 'Se sviten',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Den suveräna europeiska produktivitetssviten',
  'meta.home.description':
    'Sytue One: den suveräna europeiska produktivitetssviten. Identitet, e-post, filer, dokument, kalender och chatt, 100 % i EU och byggd på öppna standarder.',
  'home.hero.lead': 'Din produktivitet,',
  'home.hero.accent': 'suverän och europeisk',
  'home.hero.subtitle':
    'E-post, filer, dokument, kalender, chatt och videosamtal — samlade i en enda applikation och helt och hållet driftade i EU.',
  'home.hero.note': 'Inget kort krävs. Data hos Scaleway (EU). Hjälp med migrering.',
  'home.privacy.title': 'Ditt arbete är ditt. Det är din integritet också.',
  'home.privacy.body':
    'Vi säljer inte dina uppgifter och använder dem inte för att skapa reklamprofiler.',
  'home.privacy.anonymity':
    'Sytue Analytics skyddar din integritet med aggregerad statistik, utan spårningskakor och med pseudonyma besökaridentifierare som ändras dagligen och hålls åtskilda för varje webbplats.',
  'home.privacy.account':
    'För att använda sviten behöver vi kontouppgifter och åtkomstloggar så att vi kan tillhandahålla tjänsten och hålla den säker.',
  'home.privacy.link': 'Så skyddar vi din integritet',
  'home.stats.aria': 'Europeisk närvaro',
  'home.stats.regions': 'EU-regioner (fr-par · nl-ams · egen zon i Madrid)',
  'home.stats.apps': 'Appar bakom en identitet',
  'home.stats.standards': 'Öppna standarder: OIDC, JMAP, CalDAV, CardDAV och WebDAV',
  'home.products.title': 'En svit, en upplevelse',
  'home.products.subtitle':
    'Alla produkter delar samma design, identitet och ram. De ser ut och beter sig som en enda applikation.',
  'home.integration.title': 'Integration som en svit ska fungera',
  'home.integration.subtitle':
    'En registrering öppnar allt. Automatisk etablering (SCIM) från Sytue ID.',
  'home.integration.sso.title': 'Enkel inloggning',
  'home.integration.sso.body': 'En identitet (Sytue ID) för hela sviten. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Gemensam ram',
  'home.integration.shell.body':
    'Toppfält, appväxlare, sökning och globala aviseringar i varje produkt.',
  'home.integration.cross.title': 'Åtgärder mellan appar',
  'home.integration.cross.body':
    'Bifoga från Drive i Mail, gör ett mejl till en händelse i Calendar och dela den i Rooms utan att avbryta arbetet.',
  'home.sovereignty.title': 'Suveränitet på riktigt',
  'home.sovereignty.body':
    'Det här är inget marknadsföringslöfte: det är arkitekturen. Infrastrukturen körs bara i europeiska regioner, och allt bygger på öppna, granskningsbara protokoll utan bakdörrar.',
  'home.sovereignty.link': 'Varför öppna standarder',
  'home.sovereignty.eu.title': '100 % i EU',
  'home.sovereignty.eu.body':
    'All infrastruktur i EU: Scaleway (fr-par / nl-ams) plus en egen zon i Madrid. Inga amerikanska leverantörer för personuppgifter.',
  'home.sovereignty.gdpr.title': 'Efterlevnad av GDPR',
  'home.sovereignty.gdpr.body':
    'Personuppgiftsbiträdesavtal, register över behandlingar, rutin för begäranden från registrerade och lagringstider. Krypterat under överföring (TLS 1.3), i vila och med ett valfritt totalsträckskrypterat postkvantvalv.',
  'home.sovereignty.lockin.title': 'Ingen inlåsning',
  'home.sovereignty.lockin.body':
    'Byggt på öppna standarder: OIDC, JMAP, CalDAV, CardDAV och WebDAV. Dina data förblir portabla.',
  'home.standards.overline': 'Sytues eget arbete',
  'home.standards.title': 'Byggt på öppna standarder',
  'home.standards.body':
    'Varje Sytue-produkt är eget arbete, skrivet i Go och Astro + Preact ovanpå öppna protokoll (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Inga motorer från tredje part: dina data är portabla och din svit är suverän.',
  'home.cta.title': 'Ta tillbaka kontrollen över ditt arbete',
  'home.cta.body':
    'Kom igång med din organisation redan i dag. Hjälp med migrering från Google Workspace eller Microsoft 365.',
  'home.cta.primary': 'Skapa min organisation',
  'home.cta.secondary': 'Prata med sälj',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Upptäck',
  'product.mail.blurb': 'Privat, europeisk e-post över JMAP — utan spårare och utan reklam.',
  'product.drive.blurb': 'Filer och samarbete under ditt eget varumärke.',
  'product.docs.blurb': 'Samarbetsdokument med formatmallar, ritningar, referenser och PDF-export.',
  'product.calendar.blurb': 'En CalDAV-kalender som hänger ihop med resten av sviten.',
  'product.contacts.blurb': 'CardDAV-kontakter, delade i hela din organisation.',
  'product.notes.blurb':
    'Anteckningsböcker, dagbok, uppgifter och ritande med pekpenna — krypterat och redo offline.',
  'product.photos.blurb': 'Fotogalleri och oförstörande bildredigerare med lager och vektorer.',
  'product.rooms.blurb':
    'Krypterade kanaler, meddelanden och videosamtal för teamet på ett ställe.',
  'product.cast.blurb': 'Video på begäran och livesändning: ladda upp, sänd och dela, i EU.',
  'product.pages.blurb':
    'Webbplatser och webbutiker för ditt företag, utformade efter dina önskemål och publicerade i EU.',
  'product.bases.blurb': 'Interaktiva rapporter, externa data och delade tabeller, i EU.',
  'product.cloud.blurb': 'En plattform för driftsättning och hanterade data, i EU.',
  'product.id.blurb': 'En identitet (SSO + MFA) med Sytue ID.',
  'product.one.blurb':
    'Svitens startsida: appar, snabbåtgärder, senaste aktivitet och meddelanden.',
  'product.sheets.blurb': 'Kalkylblad med formler, externa data och diagram, redigerade av många.',
  'product.slides.blurb': 'Presentationer med ditt varumärke, teman och talarvy.',
  'product.pdf.blurb': 'Läs, kommentera, signera och ordna dina PDF:er utan att de lämnar Europa.',
  'product.console.blurb':
    'Administration av organisationen: personer, åtkomst, regelefterlevnad och granskning.',
  'product.erp.blurb':
    'Tjugofyra moduler och en dubbel bokföring som databasen inte låter hamna i obalans.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Hela sviten',
  'productPage.features': 'Allt {name} gör',
  'productPage.featuresPlanned': 'Vad {name} kommer att göra',
  'productPage.builtOn': 'Byggt på {standard}',
  'productPage.fromScratch':
    'Redigeraren för Docus, Calcus, Diapos och CertiPDF är skriven från grunden: en egen motor från Sytue, ingen integration från tredje part.',
  'productPage.shot': 'Huvudskärmen i {name}, precis som den ser ut när du loggar in.',
  'productPage.shotFeatures': '{name} i arbete, med funktionerna på skärmen.',
  'productPage.open': 'Öppna {name}',
  'productPage.enDesarrollo':
    'Den här produkten är under utveckling: den är inte tillgänglig ännu.',
  'productPage.included':
    'Ingår i Sytue One: en identitet (Sytue ID) och en enda registrering ger åtkomst till alla produkter. Data 100 % i EU (Scaleway) och portabla via öppna standarder.',
  'product.mail.tagline': 'Privat, europeisk e-post utan spårare och utan reklam.',
  'product.mail.standard': 'JMAP (öppen standard)',
  'product.mail.p1':
    'En snabb inkorg med trådar, etiketter, filter, uppskjutning och sparade sökningar.',
  'product.mail.p2': 'Koppla externa konton (Gmail, Outlook, Yahoo, iCloud, IMAP och POP3).',
  'product.mail.p3':
    'Valfritt postkvantkrypterat valv, bilagor från Drive och länkar till Calendar.',
  'product.mail.p4':
    'Krypterat under överföring (TLS 1.3). Sytues infrastruktur finns i EU. Var externa tjänster finns beror på deras leverantör.',
  'product.drive.tagline': 'Dina filer och ditt samarbete under din organisations varumärke.',
  'product.drive.standard': 'WebDAV (öppen standard)',
  'product.drive.p1':
    'Ladda upp, ordna och dela med kontrollerade länkar (behörighet och giltighetstid).',
  'product.drive.p2': 'Klientbaserat postkvantkrypterat valv som låses upp med ditt Sytue ID.',
  'product.drive.p3': 'Anslut extern lagring: Google Drive, OneDrive, S3, WebDAV eller din NAS.',
  'product.drive.p4': 'S3-lagring i europeiska regioner, med inbyggda visare och PDF-verktyg.',
  'product.docs.tagline':
    'Dokument med samtidig redigering i realtid, fullständig layout och öppna format.',
  'product.docs.standard': 'ODF/OOXML-format och samtidig redigering i realtid',
  'product.docs.p1': 'Skriv tillsammans med närvaro, kommentarstrådar och spårade ändringar.',
  'product.docs.p2': 'Egna formatmallar, sidavsnitt, ekvationer, ritningar och referenser.',
  'product.docs.p3': 'Organisationsmallar, varumärkesteman och tillgänglig PDF/UA-1-export.',
  'product.docs.p4': 'Öppna Word- och OpenDocument-filer; allt sparas i din europeiska Drive.',
  'product.calendar.tagline': 'Din kalender, kopplad till resten av sviten.',
  'product.calendar.standard': 'CalDAV (öppen standard)',
  'product.calendar.p1': 'Dags-, flerdags-, vecko-, månads- och agendavy med en extra tidszon.',
  'product.calendar.p2':
    'Återkommande händelser, krockvarningar, delad tillgänglighet och inbyggda påminnelser.',
  'product.calendar.p3': 'Skapa händelser direkt från ett mejl i Mail eller från en anteckning.',
  'product.calendar.p4': 'Fungerar med alla CalDAV-klienter.',
  'product.contacts.tagline': 'Din organisations kontakter, delade och portabla.',
  'product.contacts.standard': 'CardDAV (öppen standard)',
  'product.contacts.p1': 'En gemensam adressbok för hela din organisation, med senaste kontakter.',
  'product.contacts.p2': 'Import och export i vCard och CSV.',
  'product.contacts.p3': 'Slå ihop dubbletter utan att förlora data och hitta ofullständiga kort.',
  'product.contacts.p4': 'Fungerar med alla CardDAV-klienter.',
  'product.notes.tagline': 'Allt du vill spara, på ett ställe och i dina händer.',
  'product.notes.standard': 'Egen modell på öppna standarder (eget REST-API)',
  'product.notes.p1':
    'Kapslade anteckningsböcker, dagbok, samlade uppgifter samt fri vy, kolumner eller lista.',
  'product.notes.p2':
    'Blockredigerare, ritande med pekpenna och länkar till Drive, Docus, Calendar, Rooms och andra anteckningar.',
  'product.notes.p3': 'Totalsträckskryptering: din nyckel lämnar aldrig din enhet.',
  'product.notes.p4': 'Fånga anteckningar offline och styr helt vad som ingår i svitens sökning.',
  'product.rooms.tagline': 'Kanaler, meddelanden och videosamtal för teamet, samlade.',
  'product.rooms.standard':
    'Totalsträckskrypterade meddelanden (Matrix) och WebRTC-samtal (LiveKit)',
  'product.rooms.p1':
    'Totalsträckskrypterade kanaler, direktmeddelanden och chattar mellan organisationer.',
  'product.rooms.p2': 'Videosamtal och röstmeddelanden inbyggda i varje kanal.',
  'product.rooms.p3': 'Omnämnanden, påminnelser, sparade svar och samlade aviseringar i sviten.',
  'product.rooms.p4': 'Sökbar historik, läsning offline och Drive-integration i hela Sytue One.',
  'product.cloud.p4': 'Egna domäner med automatisk TLS.',
  'product.cloud.p3': 'Hanterad S3-lagring och funktioner.',
  'product.cloud.p2': 'Postgres-databas med automatiskt REST-API.',
  'product.cloud.p1': 'En förhandsvisning för varje PR och omedelbar återställning.',
  'product.cloud.standard': 'Kubernetes-nativ PaaS',
  'product.cloud.tagline': 'Din kod driftsatt och dina data hanterade, i Europeiska unionen.',
  'product.id.tagline': 'En identitet för hela sviten. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (öppen standard)',
  'product.id.p1': 'Enkel inloggning i alla produkter — låser också upp det krypterade valvet.',
  'product.id.p2': 'Nycklar (WebAuthn), TOTP-MFA och inloggning med verifierad mobil.',
  'product.id.p3': 'Automatisk etablering (SCIM) och SAML-federation från din katalog.',
  'product.id.p4':
    'Profil, sessioner, självbetjäning för dataexport och kontokontroll på ett ställe.',
  'product.one.tagline': 'Hela Sytue One ett klick bort, genom samma dörr.',
  'product.one.standard': 'En inloggning (Sytue ID) för hela sviten',
  'product.one.p1':
    'Anpassningsbar appstartare med dina appar, olästa räknare och anslutna verktyg.',
  'product.one.p2': 'Sökning och kommandopalett i hela sviten (⌘K) med filter och kalkylator.',
  'product.one.p3':
    'Dagens möten med anslutningslänkar, oläst e-post, världsklockor, lagringsmätare och senaste arbete.',
  'product.one.p4': 'Inbyggda appar för dator och mobil som fungerar offline även utan konto.',
  'product.sheets.tagline': 'Siffror som går ihop, i ett kalkylblad som jobbar med dig.',
  'product.sheets.standard': 'ODF/OOXML-format och samtidig redigering i realtid',
  'product.sheets.p1': 'Över 850 formler, Namnhanteraren, Snabbanalys och formelgranskning.',
  'product.sheets.p2':
    'Hämta och omvandla externa data från SQL-databaser, API:er och Sytue Dashboards.',
  'product.sheets.p3': 'Avancerade pivottabeller, tidslinjer, utsnitt och över 15 diagramtyper.',
  'product.sheets.p4': 'Export till ODS, XLSX och PDF; öppna Excel-filer.',
  'product.slides.tagline': 'Berätta historien; bilden hänger med.',
  'product.slides.standard': 'ODF/OOXML-format och samtidig redigering i realtid',
  'product.slides.p1': 'Egna teman, layouter och bildbakgrunder med din organisations varumärke.',
  'product.slides.p2': 'Talarvy med anteckningar, laserpekare, direktpenna och sändning med Cast.',
  'product.slides.p3':
    '62 former, sammanslagning av vektorformer, effekter, diagram, SmartArt och ekvationer.',
  'product.slides.p4': 'Export till ODP, PPTX och PDF; öppna PowerPoint-filer.',
  'product.pdf.tagline': 'PDF från början till slut, i din webbläsare och i de inbyggda apparna.',
  'product.pdf.standard': 'PDF (ISO 32000) med standardanteckningar, formulär och eIDAS-signaturer',
  'product.pdf.p1': 'Läs bekvämt, markera, kommentera, rita, mät och jämför dokument.',
  'product.pdf.p2':
    'Signera med ditt certifikat, begär externa signaturer och kontrollera återkallelse.',
  'product.pdf.p3':
    'Visuell sidhanterare: slå ihop, dela upp, varva, häfte, beskär och vattenstämpla.',
  'product.pdf.p4':
    'Formulär, permanent maskering, OCR, lösenord och fullt stöd för det lokala valvet.',
  'product.console.tagline': 'Styr sviten utan att lämna en enda skärm.',
  'product.console.standard': 'SCIM, SAML och OpenID Connect (öppna standarder)',
  'product.console.p1':
    'Användare, statiska och dynamiska grupper, roller och ERP-behörigheter per modul.',
  'product.console.p2': 'SSO med din leverantör, SCIM-etablering och policyer för extern åtkomst.',
  'product.console.p3':
    'Regler för villkorsstyrd åtkomst, betrodda enheter och privilegierad åtkomst med godkännande.',
  'product.console.p4':
    'GDPR-register, bevarandebeslut och granskningslogg som kan exporteras till ditt SIEM.',
  'product.erp.tagline': 'Hela affärssystemet, med modellkatalogen som en datafil.',
  'product.erp.standard': 'Dubbel bokföring, en JSON-modellkatalog och ett enda REST-API',
  'product.erp.p1':
    'Tjugofyra moduler och trettiosex modeller: kontakter, försäljning, inköp, lager, tillverkning, fakturering, bokföring, projekt och HR.',
  'product.erp.p2':
    'VERI*FACTU-kedjning, Facturae- och UBL-e-fakturor, Norma 43-bankimport och inbyggd kassa (POS).',
  'product.erp.p3':
    'Belopp lagras i hela cent, aldrig som flyttal, och databasen upprätthåller balansen.',
  'product.erp.p4':
    'Bokförda verifikationer är orörbara: de rättas med en ny verifikation, och det är det som skiljer en huvudbok från ett kalkylblad.',
  'product.one.f1':
    'En anpassningsbar appstartare med alla svitens appar (ändra ordning, dölj, olästa märken) och tredjepartsverktyg som din organisation kopplar in.',
  'product.one.f2':
    'Snabbåtgärder: skriv ett mejl, nytt dokument, ladda upp till Drive, skapa händelse, kontakt, anteckning eller kanal.',
  'product.one.f3':
    'Startsida med möten att gå med i, nedräkning, morgondagen och veckan, oläst e-post, världsklockor och lagringsutrymme.',
  'product.one.f4':
    'Global sökning och kommandopalett (⌘K / Ctrl+K) med app- och datumfilter, senaste sökningar, portalkommandon och inbyggd kalkylator.',
  'product.one.f5':
    'Senaste aktivitet i hela sviten med fäst och ta bort, plus sökning och filtrering i Aktivitet.',
  'product.one.f6':
    'Aviseringscenter delat mellan alla dina organisationer, med sökning, gruppering av dubbletter, massmarkering som läst och egen status med giltighetstid.',
  'product.one.f7':
    'Självbetjäningsguiden ”Ta med dina data” för att importera e-post, filer, kalender och kontakter från Google Workspace eller Microsoft 365.',
  'product.one.f8':
    'En enda inloggning låser upp det postkvantkrypterade valvet i Drive, Mail, Photos, Notepads och Rooms.',
  'product.one.f9':
    'Koppla dina enheter: en profil för iPhone och Mac, Android och dator, i två steg.',
  'product.one.f10':
    'Inbyggda appar för dator och mobil med interaktiva systemwidgetar, automatiska uppdateringar och full offlineanvändning utan konto.',
  'product.one.f11': 'En välkomstguide som gör organisationen redo utan manualer.',
  'product.mail.f1':
    'Konversationstrådar med läsning, svar, vidarebefordran som bilaga, sökning i tråden och utskrift av hela tråden.',
  'product.mail.f2':
    'Mappar, färgade etiketter, viktiga avsändare, sparade och senaste sökningar samt operatorer (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatiska regler vid ankomst eller på befintlig e-post, skjuta upp, tysta trådar, fästa konversationer och uppföljningspåminnelser.',
  'product.mail.f4':
    'Schemalagt skickande (inklusive skicka nu), ”Ångra skicka”, skicka och arkivera samt kö för utkast offline.',
  'product.mail.f5':
    'Flera signaturer, sparade svarsmallar, avsändaralias och automatiskt frånvarosvar.',
  'product.mail.f6': 'Delade och delegerade brevlådor med behörighet att läsa och skicka.',
  'product.mail.f7':
    'Formaterad redigerare med Drive-bilagor utan att kopiera filer, nedskalning av foton, dra och släpp samt varning för externa mottagare.',
  'product.mail.f8':
    'Fjärrinnehåll blockeras som standard, spårningsräknare, varning för vilseledande länkar och avregistrering från utskickslistor med ett klick.',
  'product.mail.f9':
    'Avsändarautentisering (SPF, DKIM, DMARC) och signerad e-post (PGP och S/MIME) kontrolleras och markeras; visning av råa huvuden och original (.eml).',
  'product.mail.f10':
    'Valfri brevlåda i det postkvantkrypterade valvet med alla sökoperatorer, regler och Drive-integration.',
  'product.mail.f11':
    'Externa konton inne i Mail: koppla Gmail, Outlook, Yahoo, iCloud, IMAP och POP3 bredvid din Sytue-brevlåda.',
  'product.mail.f12':
    'Åtkomst även från Thunderbird, Outlook, Apple Mail eller telefonen, med applösenord.',
  'product.mail.f13':
    'Förhandsvisning av bilagor utan nedladdning, ladda ned alla bilagor som ZIP och kopiera verifieringskoder med ett klick.',
  'product.mail.f14':
    'Mottagare som brickor med Contacts ett klick bort, automatisk hemlig kopia vid många mottagare och varning om du skriver ”bifogat” utan bilaga.',
  'product.mail.f15':
    'Ordning i inkorgen: rensa alla mejl från en avsändare, se vad som tar mest plats och flytta eller ladda ned i klump.',
  'product.mail.f16':
    'Regler direkt från ett öppet mejl, töm papperskorgen på en gång, kompakt listvy och kortkommandon med ”?”.',
  'product.drive.f1':
    'Min enhet, teamenheter, delat med mig, fästa mappar, senaste, favoriter och sökbar papperskorg med massåterställning.',
  'product.drive.f2':
    'Dra eller klistra in för att ladda upp, konfliktfrågor, avbryt uppladdningar, ångra flytt/namnbyte samt massåtgärder för namnbyte, stjärnor eller mappar.',
  'product.drive.f3':
    'Delningslänkar med två nivåer (visa eller redigera), lösenord och giltighetstid, plus känslighetsetiketter som blockerar offentliga länkar där de inte hör hemma.',
  'product.drive.f4':
    'Versionshistorik med återställning och jämförelse av versioner sida vid sida.',
  'product.drive.f5':
    'Inbyggda visare utan nedladdning: bilder med zoom, rotation och bildspel, formaterad Markdown, CSV-tabeller, PDF:er samt förhandsvisning och uppackning av ZIP.',
  'product.drive.f6':
    'Skapa och redigera rena textfiler direkt på plats, eller öppna kontorsdokument i Docus, Calcus, Diapos och CertiPDF.',
  'product.drive.f7':
    'Ordna PDF-sidor direkt från Drive: välj, ändra ordning, ta bort, rotera, numrera, vattenstämpel, sidhuvuden och sidfötter.',
  'product.drive.f8':
    'Klientbaserat postkvantkrypterat valv (age-MLKEM768-X25519), upplåst en gång med Sytue ID och delat i hela sviten.',
  'product.drive.f9':
    'Anslut din egen lagring: Google Drive, Microsoft OneDrive, S3-buckets, WebDAV eller en lokal NAS via en Sytue-tunnel.',
  'product.drive.f10':
    'Lagringsverktyg: filtrera på filtyp, mappstorlekar, dubblettsökare, vad som tar mest plats och CSV-export av mapplistor.',
  'product.drive.f11':
    'Dela till en kanal i Rooms, bifoga i Mail utan att kopiera filen eller kopiera en video direkt till Sytue Cast.',
  'product.drive.f12':
    'WebDAV-åtkomst och en inbyggd skrivbordsklient integrerad med operativsystemets filhanterare.',
  'product.drive.f13': 'S3-lagring i europeiska regioner, med kvoten alltid synlig.',
  'product.drive.f14': 'Offlinekö i den inbyggda appen och sökning från hela sviten.',
  'product.docs.f1':
    'Samtidig redigering i realtid med live-närvaro, Aktivitetspanel och direkta röst- eller videosamtal från dokumentet.',
  'product.docs.f2': 'Ett menyfliksområde: Start, Infoga, Layout, Referenser, Utskick och Granska.',
  'product.docs.f3':
    'Egna stycke- och teckenformat, kapitäler, teckenavstånd, kantlinjer och skuggning, understrykningsstilar, dubbel genomstrykning och texteffekter.',
  'product.docs.f4':
    'Fullständig sidlayout: avsnitt med egna sidstorlekar och marginaler, sidhuvud/sidfot för första och jämna sidor, försättssidor, anfang, radnummer, automatisk avstavning och formateringstecken (¶).',
  'product.docs.f5':
    'Vektorritredigerare, 62 Office-former (28 med gula justeringshandtag och övertoningar), SmartArt, diagram, textrutor med textflöde och ljusstyrka/kontrast/omfärgning på bilder.',
  'product.docs.f6':
    'Tabeller med galleri med 24 stilar, sortering, konvertering mellan text och tabell samt inbäddade Power BI-rapporter.',
  'product.docs.f7':
    'Ekvationsredigerare, bokmärken, interna länkar, fällbar disposition, innehålls-, figur- och tabellförteckningar, fotnoter och citat i MLA, Chicago, ISO 690 och IEEE.',
  'product.docs.f8': 'Utskick: dokumentkoppling för brev, kuvert och etiketter.',
  'product.docs.f9':
    'Kommentarstrådar, spårade ändringar, versionsjämförelse sida vid sida och avsnitt skyddade per person.',
  'product.docs.f10':
    'Skriv- och tillgänglighetsverktyg: sök och ersätt med regex, autokorrigering, ordmål, läsbarhetsindex, fokusläge, uppläsning och tillgänglighetskontroll.',
  'product.docs.f11':
    'Organisationsmallar med versionshantering, återanvändbara block, varumärkesteman som uppdateras med ett klick och offentliga länkar med lösenord och giltighetstid.',
  'product.docs.f12':
    'Valfri AI-assistent för att skriva om, översätta eller sammanfatta, bara om din organisation slår på den.',
  'product.docs.f13':
    'Export till ODT, DOCX, tillgänglig PDF/UA-1, HTML och Markdown; öppna Word- och OpenDocument-filer från Drive.',
  'product.docs.f14': 'Sidhuvuden, sidfötter, anpassad sidnumrering, symboler och vattenstämplar.',
  'product.docs.f15':
    'Automatisk sparning i din europeiska Drive, med fullständig versionshistorik.',
  'product.sheets.f1':
    'Över 850 formler med kontextuell hjälp, omedelbar omräkning och Namnhanteraren (för arbetsbok eller blad).',
  'product.sheets.f2':
    'Formelgranskning: visa formler, spåra överordnade och beroende, stegvis utvärdering, Bevakningsfönster, delade fönster och Gå till special.',
  'product.sheets.f3':
    'Formatering: cellstilar, villkorsstyrd formatering (medelvärden, datum, ikoner, staplar), dubbel och redovisningsunderstrykning, textrotation, anpassa storlek och regionala talformat.',
  'product.sheets.f4':
    'Dataverktyg: Snabbanalys (Ctrl+Q), Snabbfyllning från exempel, serier, Prognosblad, Konsolidera, kolumnstatistik, kryssrutor och dataverifiering.',
  'product.sheets.f5':
    'Personliga namngivna filtervyer, avancerat kriteriefilter, sortering på flera kolumner samt sortering/filtrering efter färg eller ikon.',
  'product.sheets.f6':
    'Diagram och visualiseringar: vattenfall, histogram, Pareto, tratt, lådagram, trädkarta, solfjäder, bubbel, aktie, pivotdiagram, miniatyrdiagram, trendlinjer, felstaplar och sekundäraxlar.',
  'product.sheets.f7':
    'Pivottabeller med beräknade fält och objekt, gruppering, differenser, rangordning, tidslinjer, utsnitt och detaljgranskning.',
  'product.sheets.f8':
    'Externa data: hämta, omvandla steg för steg och uppdatera data från PostgreSQL, MySQL, MariaDB, SQL Server, REST-API:er och Sytue Dashboards.',
  'product.sheets.f9':
    'Problemlösare för att hitta värdet som uppfyller ett mål, plus användarskript och makron.',
  'product.sheets.f10':
    'Former och bilder på bladet: 62 Office-former med gula handtag, övertoningar, reflektion, glöd, fasning och bildjusteringar.',
  'product.sheets.f11':
    'Skyddade blad med redigerbara områden per användare, cellankrade kommentarer och samarbete i realtid med närvaro.',
  'product.sheets.f12':
    'Utskriftsformat: utskriftsområde, upprepade rubrikrader/-kolumner, marginaler, pappersstorlek och skalning till sidor.',
  'product.sheets.f13':
    'Sökning i hela arbetsboken, markering av aktiv rad/kolumn samt dölja och visa blad.',
  'product.sheets.f14': 'Export till ODS, XLSX och PDF; öppna Excel- och Calc-filer från Drive.',
  'product.slides.f1':
    'Egna teman och paletter med din organisations varumärke, egna bildlayouter, redigering av bildbakgrund och kontrastvarningar.',
  'product.slides.f2':
    '62 Office-former med gula handtag, sammanslagning av former och frihandsritning, övertoningar, SmartArt, diagram, kopplingslinjer och ekvationer.',
  'product.slides.f3':
    'Visuella effekter på former, bilder och text: yttre och inre skugga, glöd, mjuka kanter, reflektion, fasning, texteffekter, beskär/ersätt bild och ljusstyrka/kontrast/omfärgning.',
  'product.slides.f4':
    'Tabellgalleri med 24 stilar, namngivna avsnitt i bildlistan, dispositionsvy och återanvändning av bilder med avsnitt och kommentarer från andra presentationer.',
  'product.slides.f5':
    'Inbäddad video och ljud med inbyggd trimning, flerspråkiga WebVTT-undertexter och röstberättelse per bild.',
  'product.slides.f6':
    'Presentera i helskärm med talarvy, timerpaus, laserpekare (L), direktpenna och sudd (D/E) samt bildrutnät (G).',
  'product.slides.f7':
    'Anpassade bildspel, öva tidsinställningar, animeringar och övergångar (svep, täck, avslöja, dela, ruta) med varaktighet och fördröjning.',
  'product.slides.f8':
    'Presentera live via Sytue Cast, med schemalagd sändning och synkronisering av aktiv bild.',
  'product.slides.f9':
    'Samarbete i realtid med närvaro, kommentarer knutna till bilden, ångra/gör om för hela presentationen och samtal direkt från presentationen.',
  'product.slides.f10':
    'Skydda bilder, objekt eller bildbakgrunden mot ändringar, med eller utan lösenord.',
  'product.slides.f11':
    'Tillgänglighetskontroll för bilder och bildbakgrund, sök och ersätt i talaranteckningar samt utskrift av åhörarkopior och anteckningssidor.',
  'product.slides.f12':
    'Export till ODP, PPTX och PDF; öppna PowerPoint- och Impress-filer från Drive.',
  'product.slides.f13': 'Automatisk sparning med fullständig versionshistorik.',
  'product.pdf.f1':
    'Snabb visare med disposition, miniatyrer, markerad sökning, hoppa tillbaka, fortsätt där du slutade, mörkt och sepiapapper, autorullning och presentationsläge.',
  'product.pdf.f2':
    'Anteckningar: markera, understryka, stryka över, kommentarstrådar, frihandsritning, former, pilar, egna stämplar samt reglage för linje, fyllning och opacitet.',
  'product.pdf.f3': 'Textrutor, avstånds- och ytmätningar, områdesklipp och extrahering av bilder.',
  'product.pdf.f4': 'Formulär: fyll i befintliga fält eller skapa och redigera egna.',
  'product.pdf.f5':
    'Digitala signaturer: signera med ditt systemcertifikat (inklusive kvalificerade stämplar) och begär signaturer från personer inom eller utanför din organisation.',
  'product.pdf.f6':
    'Signaturverifieringspanel med valfri OCSP/CRL-återkallelsekontroll och stöd för EU:s betrodda lista.',
  'product.pdf.f7':
    'Permanent maskering: det du markerar försvinner ur själva filen, inte bara ur vyn.',
  'product.pdf.f8':
    'Visuell sidhanterare: slå ihop, dela upp i filer, extrahera, ta bort, ändra ordning, rotera, varva, dela dubbelsidor, flera per ark och häfteslayout.',
  'product.pdf.f9':
    'Visuell beskärning eller automatisk borttagning av vita marginaler, sidnumrering (även Bates), sidhuvuden, sidfötter, vattenstämplar, bakgrunder och redigerbara metadata.',
  'product.pdf.f10': 'Jämförelse av två PDF:er sida vid sida och selektiv utskrift av valda sidor.',
  'product.pdf.f11':
    'OCR-textlager som gör skannade PDF:er sökbara (när din organisation slår på Sytue AI).',
  'product.pdf.f12': 'Lösenordsskyddade dokument och finmaskiga behörigheter.',
  'product.pdf.f13': 'Uppläsning med röstreglage och ångra för senaste ändringar.',
  'product.pdf.f14':
    'Fullt lokalt stöd för PDF:er i ditt krypterade Drive-valv: skydda, maskera, signera, jämför och certifiera utan att lämna din enhet.',
  'product.calendar.f1':
    'Månads-, vecko-, valfri 2-till-6-dagars-, dags- och agendavy, med händelsepunkter i minikalendern, ”I dag”, 12/24-timmarsformat, valfri första veckodag och automatisk uppdatering.',
  'product.calendar.f2': 'En extra tidszon som visas bredvid ditt huvudschema.',
  'product.calendar.f3':
    'Flexibel upprepning (dagligen, veckovis, månadsvis var N:e eller efter plats i månaden); redigera bara den här, den här och följande, eller alla.',
  'product.calendar.f4':
    'Påminnelser per händelse med uppskjutning, direktknapp ”Gå med i mötet” och inbyggda systemaviseringar som hörs även när appen är stängd (även i delade kalendrar).',
  'product.calendar.f5':
    'Inbjudningar med svar (kommer, kanske, nej), klistra in flera deltagare med autokomplettering från Contacts och dölj avböjda händelser.',
  'product.calendar.f6':
    '”Hitta en tid” som är ledig för deltagarna, ledig/upptagen-status, krockvarningar och delbar tillgänglighet.',
  'product.calendar.f7': 'Bokningsbara rum och resurser med tillgänglighet i realtid.',
  'product.calendar.f8':
    'Delade kalendrar med behörigheter, kalenderuppsättningar, standardkalender och kalendrar som andra delar med dig.',
  'product.calendar.f9':
    'Prenumerera på externa kalendrar (ICS), importera .ics-filer, ha flera färgkodade kalendrar och färgsätt enskilda händelser.',
  'product.calendar.f10':
    'Händelsemallar, snabbskapande, snabbval för längd, klickbara länkar och skapa händelser direkt från Mail eller Notepads.',
  'product.calendar.f11':
    'Duplicera en händelse eller kopiera den till en annan dag eller kalender, och exportera den som .ics eller till systemkalendern.',
  'product.calendar.f12': 'Skriv ut din agenda eller spara den som PDF.',
  'product.calendar.f13':
    'Fungerar med alla CalDAV-klienter: Apple Calendar, Thunderbird med flera.',
  'product.calendar.f14': 'Offlinekö och inbyggda kalenderwidgetar på dator och mobil.',
  'product.contacts.f1':
    'Adressböcker, inklusive din organisations gemensamma katalog och gruppering per organisation.',
  'product.contacts.f2':
    'Ett komplett kort: telefonnummer, e-postadresser, adresser, organisation, födelsedag, årsdagar, daterade snabbanteckningar, relationer och foto.',
  'product.contacts.f3':
    'Panel med senaste kontakter som visar dina senaste mejl och Calendar-händelser med personen, plus kollegor i samma organisation.',
  'product.contacts.f4':
    'Etiketter (skapas direkt medan du taggar), favoriter och nyligen visade kontakter.',
  'product.contacts.f5':
    'Upptäckt och sammanslagning av dubbletter utan dataförlust, varning vid skapande om någon redan finns samt filter för ofullständiga kort.',
  'product.contacts.f6':
    'Import och export av vCard och CSV; duplicera, kopiera kort eller länk, dela via e-post eller exportera en enskild kontakt.',
  'product.contacts.f7':
    'Massåtgärder: kopiera e-postadresser, visa telefonnummer eller boka ett möte för ett urval, plus papperskorg med full återställning.',
  'product.contacts.f8':
    'Direktsökning med operatorer, sortering efter efternamn och autokomplettering medan du skriver i Mail och Calendar.',
  'product.contacts.f9': 'Fungerar med alla CardDAV-klienter.',
  'product.contacts.f10':
    'Kommande födelsedagar och årsdagar från din adressbok, med tillägg till Calendar med ett klick.',
  'product.contacts.f11':
    'Starta ett möte, skicka ett SMS eller kopiera en e-postadress utan att lämna kortet.',
  'product.contacts.f12': 'Klickbara relationer som öppnar den länkade kontakten direkt.',
  'product.contacts.f13':
    'Tillgänglig offline på dator och mobil, med valfri synkronisering till Sytue.',
  'product.notes.f1':
    'Kapslade anteckningsböcker med ikon, färg, favoriter och arkiv; fyra vyer: fri arbetsyta, kolumner, lista och etikettavla.',
  'product.notes.f2':
    'Dagbok med dags-, vecko- och månadsvy, ”Den här dagen” från tidigare år, inbäddad Calendar-agenda och snabb fångstsyntax.',
  'product.notes.f3':
    'Samlad Uppgifter-vy över alla anteckningsböcker (pågående, klara, avbrutna, skjut upp, flytta fram med deluppgifter) och återkommande påminnelser som larmar även när appen är stängd.',
  'product.notes.f4':
    'Blockredigerare med ”/”- och ”+”-menyer: rutor, fällbara avsnitt, statusmärken, beslut, datum, kolumner, kod med syntaxmarkering, bilder och filer.',
  'product.notes.f5':
    'Frihandsritning i valfri anteckning med Apple Pencil, S Pen och andra pennor (tryck, sudd och dubbeltryck), sparad som PNG med redigerbara streck.',
  'product.notes.f6':
    'Tolv typer av anteckningar: text, uppgifter, länkar, färg, bild och levande referenser till Drive, Docus, Calendar, Rooms och andra anteckningar.',
  'product.notes.f7':
    'Wiki-länkar med ”[[”, ”@”-omnämnanden, bakåtlänkar, inline-Markdown, snabbkalkyl med ”=”, emojiväljare (”:”) och draghandtag för att flytta eller omvandla block.',
  'product.notes.f8':
    'Sorterbara tabeller med rubrikrader, summor, sammanslagna celler och CSV kopiera/klistra in, plus kryssrutor som kan bockas av utan att öppna redigeraren.',
  'product.notes.f9':
    'Skrivfokus: läsbredd, fokusläge, ordmål, innehållsförteckning, lästid, sök och ersätt i en anteckning eller bok och egna mallar.',
  'product.notes.f10':
    'Anteckningsverktyg: slå ihop anteckningar, dela vid rubriker, gör kryssrutor till uppgifter, jämför versioner, skydda anteckningar och kopiera som Markdown.',
  'product.notes.f11':
    'Synlighet per anteckningsbok: privat, personlig, organisation eller offentlig länk.',
  'product.notes.f12':
    'Totalsträckskryptering för känsliga anteckningsböcker som låses upp sömlöst med Sytue ID, plus inaktivitetslås: Sytue kan inte läsa dem.',
  'product.notes.f13':
    'Du bestämmer vilka anteckningsböcker som ingår i svitens sökning, med filter och senaste sökningar.',
  'product.notes.f14':
    'Exportera en hel anteckningsbok eller en enskild anteckning till HTML, PDF, Markdown med mera; importera säkerhetskopior.',
  'product.notes.f15':
    'Dela en anteckning till en kanal i Rooms, släpp eller klistra in för att skapa anteckningar och flytta eller duplicera anteckningsböcker.',
  'product.notes.f16': 'Fullständig offlinekö för fångst och läsning av öppnade anteckningsböcker.',
  'product.photos.tagline':
    'Dina foton och en komplett oförstörande bildredigerare, utan att lämna Europa.',
  'product.photos.standard':
    'Original i Sytue Drive; enhetlig redigeringsmotor i webbläsare och inbyggda appar',
  'product.photos.p1':
    'Tidslinje per dag, månad eller år, album, jämförelse sida vid sida och totalsträckskrypterat galleri.',
  'product.photos.p2':
    'Oförstörande lager, grupper, masker, blandningslägen, lagereffekter, justeringar och livefilter.',
  'product.photos.p3':
    'Fullständig retusch, Gör flytande, målning med egna och ABR-penslar, nätförvrängning, 360°-projektion och vektorpenna.',
  'product.photos.p4':
    'Varje redigering är ett recept: originalet i Drive rörs aldrig, med grenad historik och ögonblicksbilder.',
  'product.photos.f1':
    'Tidslinje per dag, månad eller år med datumhopp, rätad layout, flerval, minnen, dubblettsökare och jämförelse sida vid sida av 2 till 10 foton.',
  'product.photos.f2':
    'Album (skapa, byt namn, fäst, sök, sortera, omslag), helskärmsvisning med ställbart bildspel, valfri AI-alt-text och albumförslag samt papperskorg med återställning.',
  'product.photos.f3':
    'Originalen ligger i din Sytue Drive, EXIF-data läses lokalt, totalsträckskrypterade foton och album fungerar sömlöst och export sker i full upplösning.',
  'product.photos.f4':
    'Oförstörande receptmotor kompilerad en gång i Go för identiska pixlar i webbläsaren, inbyggda dator-/mobilappar och serverexport i full upplösning.',
  'product.photos.f5':
    'Fullständig lagerstapel: kapslade grupper, urklippsmasker, opacitet, alla blandningslägen, tonintervall, lås, länka, färgetiketter, sök, isolera, lagertillstånd och 10 lagereffekter.',
  'product.photos.f6':
    'Placera ett annat gallerifoto som lager med egen redigering: flytta, skala, luta, rotera, spegla, upprepa som mönster, klipp som fyllning eller använd som förskjutningskarta.',
  'product.photos.f7':
    'Kompletta markeringar: ramar, frihand-/polygon-/magnetlasso, trollstav, markeringspensel, lokal motiv- och objektmarkering, efter färg, ljus, kanal eller lager, förfiningspensel, spara och exportera.',
  'product.photos.f8':
    'Oförstörande masker: pensel, flerstegsövertoningar, luminans, färg, kanal, frekvensband, lagerform och sammansatta masker — flyttbara, vridbara och förfinbara.',
  'product.photos.f9':
    'Ljus- och färgjusteringar: exponering, nivåer, kurvor, HSL per färg, omfärgning, kanalblandare, selektiv färg, övertoningskarta, delad toning, gråpunkt, objektivkorrigering, normalkarta, förval och 3D-LUT:er (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Livefilter: Gaussisk, median, bilateral, punkt- och skärpedjupsoskärpa, skärpa, detalj och brus, damm och repor, spektral mönsterborttagning, belysning, relief, raster, förvräng, Voronoi, förskjut och egna formler.',
  'product.photos.f11':
    'Fullständig retusch: lokal innehållsmedveten fyllning, fläckborttagning, lapp, klon och lagning (med skala, rotation, spegling eller källa från annat foto), smeta ut, skugga/efterbelys på ton, röda ögon, retuschlager och frekvensseparation.',
  'product.photos.f12':
    'Nätbaserad Gör flytande: knuffa, sväll, nyp, virvla, turbulens, klona, återställ och frys områden med ställbar styrka och penselprofil.',
  'product.photos.f13':
    'Målningslager med 32 inbyggda penslar, pixelpensel, ljus- eller pigmentblandningspensel, färgersättning, fyllningsverktyg, bakgrunds- och färgsudd, ångrapensel, symmetri, stabilisator och dubbla färger.',
  'product.photos.f14':
    'Egen penselredigerare och kategorier: bygg penslar från grunden, bild eller markering, importera/exportera .abr-paket och rita med tryck, sudd och dubbeltryck på Apple Pencil, S Pen och pennor.',
  'product.photos.f15':
    'Bildstorlek (7 omsamplingsalgoritmer, inkl. pixel-art xBR och EPX, med DPI) och arbetsytestorlek; beskär till exakt mått, proportion, markering eller utanför ramen med stödlinjer, visa beskuret och räta upp efter linje.',
  'product.photos.f16':
    'Oförstörande geometrilager: Bézier-nätförvrängning, en- och tvåplansperspektiv, ankarpunkter och liveprojektion för att redigera sneda ytor eller 360°-foton rakt framifrån.',
  'product.photos.f17':
    '25 parametriska vektorformer med redigerbara mått, levande QR-koder, enkla och tonade fyllningar och linjer, streckat, ändar, pilspetsar, tryckprofiler och textblock.',
  'product.photos.f18':
    'Ritstift och redigering av Bézier-noder (skarpa, mjuka och automatiska), plus oförstörande sammansatta former och booleska operationer (addera, subtrahera, snitt, uteslut, dela och slå ihop).',
  'product.photos.f19':
    'Linjaler (med verklig skala), stödlinjer, kolumner, marginaler, vanliga och isometriska rutnät, universell fästning, avstånds-/vinkel-/ytmätning, pekarinfo, färgprover och liveskop (histogram, vågform, parad, vektorskop, spektral täthet).',
  'product.photos.f20':
    'Mjuk zoom, panorering och rotation av arbetsytan med lupp, navigator, sparade vyer, andra vy, pixelrutnät och före/efter-ridå, plus grenad historik (valfritt sparad med fotot) och ögonblicksbilder.',
  'product.rooms.f1':
    'Offentliga och privata kanaler i kategorier, direktmeddelanden, grupper och samtal mellan organisationer via globalt @användarnamn.',
  'product.rooms.f2':
    'Totalsträckskrypterade meddelanden på enheter via Matrix, upplåsta automatiskt med Sytue ID, med automatisk nyckelåterställning och läsning offline vid återanslutning.',
  'product.rooms.f3':
    'Trådar, reaktioner, citat, omnämnanden, fästa, sparade meddelanden, sparade svar, utkast, påminnelser, flerval och ångra radering.',
  'product.rooms.f4':
    'Formatering med ett ”Aa”-fält och genvägar: fetstil, kursiv, kod, citat, listor, #kanallänkar och URL:er.',
  'product.rooms.f5':
    'Bilagor, bilder med zoomvisare, GIF:ar och egna emojier; dela filer från Drive eller spara krypterade bilagor direkt i Drive.',
  'product.rooms.f6':
    'Röstmeddelanden, schemalagt skickande, prioritet, läskvitto, ”sett av” och fällbara långa meddelanden.',
  'product.rooms.f7':
    'Snedstreckskommandon och kort: omröstningar och uppgifter som kan tilldelas.',
  'product.rooms.f8':
    'Videosamtal i kanalen: kamera, skärm, räck upp handen, chatt, inspelning, tryck-för-att-tala, varning för tystad mikrofon, genvägar och samtalslängd.',
  'product.rooms.f9':
    'Schemalagda möten, inbjudningslänkar och externa kopplingar (inklusive Google Meet-länkar).',
  'product.rooms.f10': 'Bottar, webhooks och integrationer med andra verktyg.',
  'product.rooms.f11':
    'Personkort (status, e-post, lokal tid, meddelande, samtal), närvaro, anpassad status, aviseringar per kanal, dolda förhandsvisningar och ljudinställningar per enhet.',
  'product.rooms.f12':
    'Filter för endast olästa kanaler, egen vy för Omnämnanden och hopp direkt till valfritt datum.',
  'product.rooms.f13': 'Sök i historiken och från hela sviten.',
  'product.rooms.f14':
    'Realtid över WebSocket, med snabb återanslutning utan förlorade meddelanden.',
  'product.rooms.f15':
    'Snabbt kanalbyte med Ctrl+G, markera allt som läst och kortkommandon med ”?”.',
  'product.rooms.f16': 'Kompletta inbyggda appar för dator och mobil med systemaviseringar.',
  'product.cast.tagline':
    'Dina videor och dina livesändningar, på begäran och i realtid, utan att lämna Europa.',
  'product.cast.standard':
    'HLS-uppspelning i webbläsaren; RTMP-inmatning från valfri sändningsprogramvara',
  'product.cast.p1': 'Ladda upp en video, välj omkodningskvaliteter och konvertera till 8 format.',
  'product.cast.p2':
    'Sänd live från sändningsprogram, webbläsare eller app — eller spela in och trimma offline.',
  'product.cast.p3':
    'Fyra synlighetsnivåer: offentlig, olistad, organisation eller utvalda personer.',
  'product.cast.p4':
    'Kapitel, undertexter, tidsmärkta anteckningar, livechatt och modererade kommentarer.',
  'product.cast.f1':
    'Ladda upp videor på upp till 8 GiB med kö och förlopp, välj omkodningskvaliteter och lagringsuppskattning medan originalet behålls.',
  'product.cast.f2':
    'Ladda ned originalet eller konvertera videor till MP4, WebM, MOV, MKV, GIF, MP3, M4A eller Opus.',
  'product.cast.f3':
    'Adaptiv uppspelning som minns kvalitet, volym och hastighet (0,5× till 2×), bild-i-bild, bioläge, sovtimer och egna undertexter.',
  'product.cast.f4':
    'Kapitel på tidslinjen, klickbara tidsstämplar, bildruta för bildruta, repetera avsnitt, spara eller kopiera bildruta och dela från en tidpunkt.',
  'product.cast.f5':
    'Livesändning från sändningsprogramvara via RTMP, med en personlig strömnyckel som kan bytas när som helst.',
  'product.cast.f6':
    'Sänd live från webbläsaren eller appen med kamera-/mikrofonval och nivåmätare, eller spela in utan att sända och trimma före publicering.',
  'product.cast.f7':
    'Skärmdelning i webbläsare, datorsystem och Android som stöds; inspelningar av livesändningar blir automatiskt videor på begäran.',
  'product.cast.f8': 'En offentlig startsida och en indexerbar kanal per organisation.',
  'product.cast.f9':
    'Olistade länkar, videor bara för organisationen eller åtkomst för utvalda personer via @användarnamn.',
  'product.cast.f10':
    'Livechatt och trådade tidsmärkta kommentarer (sök- och sorterbara), modererade av ägaren och organisationens administratörer.',
  'product.cast.f11':
    'Personligt bibliotek: fortsätt titta, kö ”Titta senare”, privata tidsmärkta anteckningar, kapitelredigerare och masshantering av videor.',
  'product.cast.f12':
    'Anpassningsbar inbäddningsbar spelare och oEmbed för offentliga och olistade videor.',
  'product.cast.f13': 'Lagringen räknas mot din kvot i Sytue Drive; allt i Europeiska unionen.',
  'product.cast.f14':
    '”Ladda upp till Cast” från Sytue Drive: en kopia av videon går till Cast och filen stannar i Drive.',
  'product.pages.tagline':
    'Ditt företags webbplats och webbutik, utformade i en visuell redigerare och publicerade utan att lämna Europa.',
  'product.pages.standard':
    'Statisk, tillgänglig HTML och CSS utan tredjepartscookies; export till Astro',
  'product.pages.p1':
    'En visuell redigerare med ramar som anpassar sig själva till dator, surfplatta och mobil.',
  'product.pages.p2':
    'Över 140 mallar per bransch, med riktiga texter och foton utan upphovsrättsskydd.',
  'product.pages.p3': 'En webbutik med katalog, varukorg och betalning till ditt företags konto.',
  'product.pages.p4':
    'Din egen domän med automatiskt certifikat, eller en adress på sites.sytue.eu.',
  'product.pages.f1':
    'Visuell ramredigerare med automatisk layout, återanvändbara komponenter och färdiga sektioner.',
  'product.pages.f2':
    'Tre brytpunkter (dator, surfplatta och mobil), var och en med egna justeringar.',
  'product.pages.f3': 'Besöksanalys utan cookies, direkt i webbplatsens instrumentpanel.',
  'product.pages.f4':
    'Flerspråkiga webbplatser med adresser per språk, hreflang och översättning med hjälp av Sytue AI.',
  'product.pages.f5':
    'Bilder från din dator, Sytue Drive eller Sytue Photos, med alternativtext som efterfrågas när du infogar dem.',
  'product.pages.f6':
    'Webbutik med varianter, lagersaldo, moms per produkt och betalning via Mollie, Adyen, Redsys eller Stripe.',
  'product.pages.f7':
    'Beställningar med förenklad faktura utfärdad av Sytue ERP och ångerrätt direkt från webbplatsen.',
  'product.pages.f8':
    'Formulär med samtycke, en inkorg för meddelanden och aviseringar till personer i din organisation.',
  'product.pages.f9':
    'Namngivna versioner, förhandsgranskning bakom en hemlig länk och återställning till valfri tidigare publicering.',
  'product.pages.f10':
    'Export av koden till Astro, React, Next.js och inbyggda appar, och av katalogen till Shopify, WooCommerce och andra plattformer.',
  'product.pages.f11':
    'Bädda in levande skrivskyddade tabeller direkt från Sytue Dashboards med återkalleliga anslutningstokens.',
  'product.bases.tagline':
    'Externa data, länkade tabeller och interaktiva rapporter, med behörigheter och full ändringslogg.',
  'product.bases.standard':
    'Öppna SQL-, CSV- och JSON-kopplingar; schema och relationer säkras av databasen själv',
  'product.bases.p1':
    'Interaktiva rapporter på 16:9-arbetsyta: diagram, kort, tabeller, matriser, utsnitt och korsfiltrering.',
  'product.bases.p2':
    'Fyll tabeller från PostgreSQL, MySQL, MariaDB, SQL Server eller REST-API:er, med manuell eller schemalagd uppdatering.',
  'product.bases.p3':
    'Kunder, beställningar eller lager i länkade tabeller med beräknade fält, vyer, formulär och användarskript.',
  'product.bases.p4':
    'Rollbaserade behörigheter, full ändringshistorik och öppen export — dina data stannar i EU.',
  'product.bases.f1':
    'Tabeller med typade fält (text, tal, datum, kryssruta, enkel-/flerval, bilaga, betyg) och beräknade formelfält.',
  'product.bases.f2':
    'Relationer mellan tabeller: länka en beställning till sin kund så låter databasen inte länken brytas.',
  'product.bases.f3':
    'Flersidiga interaktiva rapporter med dra-och-släpp på 16:9-yta: stapel-, liggande stapel-, linje-, yta-, cirkel-, ring- och punktdiagram, KPI-kort, tabeller, matriser, utsnitt och text.',
  'product.bases.f4':
    'Aggregeringar på servern över hela tabellen med korsfiltrering: klicka på en stapel eller tårtbit för att filtrera resten av rapporten.',
  'product.bases.f5':
    'Externa datakällor: fyll skrivskyddade tabeller från PostgreSQL, MySQL, MariaDB, SQL Server eller REST-API:er, med förhandsvisning och manuell eller schemalagd uppdatering.',
  'product.bases.f6':
    'Sparade vyer i rutnäts-, tavel-, galleri- och diagramlayout, med flerkolumnssortering, relativa datumfilter, fällbara grupper, radfärger och kolumnsummor.',
  'product.bases.f7':
    'Offentliga formulär med obligatoriska fält för att samla in poster, samt isolerade användarskript för att automatisera arbetet i dina tabeller.',
  'product.bases.f8':
    'Tangentbordsstyrt redigerbart rutnät med massåtgärder över rader, kopiera/fyll cellområden, ångra/gör om samt kommentarer med svar per post.',
  'product.bases.f9':
    'Skrivskyddade anslutningar med återkalleliga tokens för att fråga tabeller och vyer direkt från Sytue Calcus och Sytue Webs.',
  'product.bases.f10':
    'Behörigheter per databas och per tabell: ägare, redigerare, kommentator och läsare.',
  'product.bases.f11':
    'Databasmallar, duplicering av tabeller, CSV-import eller tillägg med kolumnmatchning och export till CSV eller JSON.',
  'product.bases.f12':
    'Granskningsspår för varje ändring: vem, vilken post och vilket fält, före och efter.',
  'product.cloud.f12': 'Användning, kostnader och europeisk fakturering i samma konsol.',
  'product.cloud.f11': 'Medlemmar, API-tokens och en exporterbar granskningslogg.',
  'product.cloud.f10': 'Integritetsvänlig webbanalys utan cookies.',
  'product.cloud.f9': 'Schemalagda jobb och projektmallar.',
  'product.cloud.f8': 'En terminal in i containern; starta om eller pausa tjänsten.',
  'product.cloud.f7': 'Loggar i realtid, mätvärden och övervakning med larm.',
  'product.cloud.f6': 'Miljövariabler och hemligheter per miljö.',
  'product.cloud.f5': 'Egna domäner med automatisk TLS; omdirigeringar och headers.',
  'product.cloud.f4': 'S3-lagring och hanterade funktioner.',
  'product.cloud.f3': 'Postgres-databaser med automatiskt REST-API och SQL-redigerare.',
  'product.cloud.f2':
    'En förhandsvisning för varje PR och återställning till valfri driftsättning med ett klick.',
  'product.cloud.f1':
    'Projekt från ditt repository (GitHub, GitLab eller ditt eget Git) med driftsättning vid varje push.',
  'product.console.f1':
    'En instrumentpanel med organisationens läge och det som förtjänar uppmärksamhet i dag.',
  'product.console.f2':
    'Användare: introduktion, avstängning, återställning av lösenord och MFA, sessioner, alias och brevlåda.',
  'product.console.f3':
    'Statiska grupper och regelbaserade dynamiska grupper; roller med behörigheter.',
  'product.console.f4': 'Privilegierad åtkomst (PIM): tidsbegränsad aktivering med godkännande.',
  'product.console.f5':
    'SSO med SAML- eller OIDC-leverantörer, med anslutningstest; etablering via SCIM.',
  'product.console.f6':
    'Regler för villkorsstyrd åtkomst och en förteckning över betrodda enheter.',
  'product.console.f7':
    'Integrationer: OIDC-klienter, SAML och tredjepartsanslutningar; ersättning av produkter.',
  'product.console.f8': 'Flytta innehåll: migrering från andra leverantörer.',
  'product.console.f9':
    'Dokumentredigerare, Rooms-kanaler, regler för Rooms mellan organisationer och policyer för externa signeringsbegäranden.',
  'product.console.f10':
    'Styrning: bevarandebeslut, känslighetsetiketter, GDPR- och DSR-register, innehållsmoderering och lösenordspolicy.',
  'product.console.f11': 'Behörighetshantering per modul i Sytue ERP för hela organisationen.',
  'product.console.f12':
    'Granskningslogg med CSV-export och vidarebefordran till ditt SIEM; tjänsteloggar.',
  'product.console.f13':
    'Egen domän och eget varumärke: organisationens logotyp, accentfärg och e-postdomän.',
  'product.console.f14':
    'Granskning av effektiv åtkomst, avslutningsflöden och massverktyg för konton.',
  'product.id.f1':
    'Enkel inloggning (OpenID Connect och OAuth 2.0 med PKCE) för sviten och dina appar.',
  'product.id.f2':
    'Inloggningen låser upp det postkvantkrypterade valvet i Drive, Mail, Photos, Notepads och Rooms — din nyckel lämnar aldrig din enhet i klartext.',
  'product.id.f3': 'Nycklar (WebAuthn) och TOTP-MFA med återställningskoder.',
  'product.id.f4':
    'Logga in med e-post, globalt @användarnamn eller verifierat mobilnummer, och byt din personliga adress samtidigt som den gamla reserveras som alias.',
  'product.id.f5': 'Applösenord för IMAP och klienter som inte stöder OIDC.',
  'product.id.f6': 'Sessioner och enheter: återkalla en eller alla andra.',
  'product.id.f7': 'SAML-federation med din IdP, och Sytue som SAML-IdP för andra appar.',
  'product.id.f8': 'Etablering via SCIM från din katalog.',
  'product.id.f9': 'Inbjudningar, e-post- och SMS-verifiering samt lösenordsåterställning.',
  'product.id.f10': 'En profil för iPhone och Mac (.mobileconfig) med ett tryck.',
  'product.id.f11': 'Lösenordspolicyer och åtkomstregler som organisationen bestämmer.',
  'product.id.f12':
    'Självbetjäning för GDPR-dataexport, radering av konto med 30 dagars ångerfrist, dynamisk klientregistrering (DCR) och standardiserad discovery.',
  'product.erp.f1': 'Tjugofyra moduler och trettiosex modeller i en tjänst och en databas.',
  'product.erp.f2':
    'Modellkatalogen är data: varje modul anger sina fält, sina tillstånd och sina listkolumner.',
  'product.erp.f3':
    'En ny modul är en enda JSON-fil — ingen DDL, ingen migrering och ingen tabellåsning.',
  'product.erp.f4':
    'Ett API för alla trettiosex modeller och ett gränssnitt med sparade vyer, Kanban-tavlor, kalendervy och anpassade kolumner.',
  'product.erp.f5': 'Dubbel bokföring med belopp i hela cent; inte ett enda flyttal.',
  'product.erp.f6':
    'Databasen kontrollerar balansen när transaktionen genomförs, inte applikationskoden.',
  'product.erp.f7':
    'Stängda verifikationer är oföränderliga: de kan inte redigeras, tas bort eller få nya rader, med periodavslut.',
  'product.erp.f8':
    'Ett underlag, en verifikation: ett nytt försök eller två öppna flikar kan inte dubbla intäkterna.',
  'product.erp.f9':
    'Spansk och europeisk fakturering: manipuleringssäker VERI*FACTU-kedja, Facturae- och UBL-e-fakturor, kreditfakturor, PDF-generering och utskick via e-post.',
  'product.erp.f10':
    'Kundfordringar, leverantörsskulder och rapporter: åldersanalys, påminnelser i klump, kassaflödesprognos, Norma 43-bankimport, huvudbok, råbalans, resultat- och balansräkning.',
  'product.erp.f11':
    'Inbyggd kassa (POS): katalog, varukorg, streckkodsläsare, kontant- och kortbetalning, parkerade köp och dagsavslut med kassaräkning.',
  'product.erp.f12':
    'Behörigheter per modul och åtgärd, godkännandeflöden, externa kopplingar (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards och valfri Sytue AI med bekräftelse.',
  'product.erp.f13':
    'Gemensamma benämningar finns på alla 26 språk, och ett oöversatt fält hindrar tjänsten från att starta.',
  'product.erp.f14':
    'Indexerade listor: första sidan av tjugotusen rader levereras på under en millisekund.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Nedladdningar — Sytue One för dator och mobil',
  'meta.downloads.description':
    'Inbyggda Sytue One-appar för macOS, Windows, Linux, iOS och Android. Hela sviten på din enhet, med varje systems egna integrationer.',
  'downloads.overline': 'Appar',
  'downloads.h1': 'Sytue One på din enhet',
  'downloads.intro':
    'Riktiga appar för dator och mobil: de installeras, fungerar 100 % offline utan konto (anslutning till Sytue är valfri, med guidad uppladdning av lokala data), meddelar via systemet och öppnar filer direkt från din enhet.',
  'downloads.desktop.title': 'Dator',
  'downloads.desktop.body':
    'Inbyggda applikationer som ritas direkt med grafikkortet — ingen inbäddad webbläsare, snabb start, signerade automatiska uppdateringar, interaktiva systemwidgetar och full offlineanvändning.',
  'downloads.apps.title': 'Bara det du behöver',
  'downloads.apps.body':
    'Sytue One täcker hela arbetsdagen. Vill du bara ha enheten kan Sytue Drive installeras för sig.',
  'downloads.includes': 'Innehåller:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Inbyggda iOS- och Android-appar med offlineläge, interaktiva hemskärmswidgetar, systemaviseringar, stöd för Apple Pencil och S Pen samt anpassningsbara layouter för surfplattor och vikbara enheter.',
  'downloads.selfhost.title': 'Har din organisation en egen domän?',
  'downloads.selfhost.body':
    'De inbyggda apparna ansluter till sytue.eu. Har din organisation en egen installation loggar du in i webbläsaren på dess domän: sviten fungerar likadant på webben.',
  'downloads.yourSystem': 'Ditt system',
  'downloads.signInToGet': 'Logga in för att ladda ned',
  'downloads.direct': 'Ladda ner {format}',
  'downloads.checksums': 'Verifiera SHA-256-kontrollsummor',
  'downloads.store': 'Visa i {format}',
  'downloads.soon': 'Kommer snart till {format}',
  'downloads.browser.text':
    'Föredrar du webbläsaren? Hela sviten fungerar likadant på webben, utan att installera något:',
  'downloads.browser.link': 'öppna Sytue One',
  'platform.macos.req': 'macOS 11 eller senare · Apple Silicon och Intel',
  'platform.windows.req': 'Windows 10 eller senare · 64-bitars',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bitars (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bitars',
  'platform.ios.req': 'iOS 14 eller senare',
  'platform.android.req': 'Android 6.0 eller senare',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline': 'Varje app i sviten är vår egen tjänst, byggd på öppna, publicerade protokoll.',
  'footer.products': 'Produkter',
  'footer.resources': 'Resurser',
  'footer.legal': 'Juridiskt',
  'footer.suite': 'Sviten',
  'footer.downloads': 'Ladda ned apparna',
  'footer.sales': 'Prata med sälj',
  'footer.privacy': 'Integritet och GDPR',
  'footer.accessibility': 'Tillgänglighet',
  'footer.openSource': 'Öppen källkod',
  'footer.legalNotice': 'Juridisk information',
  'footer.terms': 'Villkor',
  'footer.copyright':
    '© {year} Sytue · Data driftade i EU (Scaleway fr-par / nl-ams · egen zon i Madrid).',
  'footer.privacyNotice':
    'Vi säljer inte dina uppgifter och delar dem inte med tredje part. Vi använder dem inte för profilering, reklam eller för att träna eller förbättra våra eller andras tjänster. De krypteras under överföring och lagring och lämnar vår europeiska infrastruktur bara när det är absolut nödvändigt för att fakturera dig, för att avisera dig medan appen är stängd (pushtjänsten ser bara din enhet och tidpunkten, aldrig innehållet) och i de integrationer du aktiverar, där tredje part ber om ditt godkännande för de uppgifter den använder.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Sidan hittades inte — Sytue One',
  'notFound.overline': 'Fel 404',
  'notFound.title': 'Vi hittade inte den här sidan',
  'notFound.body': 'Länken kan ha ändrats. Gå tillbaka till startsidan eller utforska sviten.',
  'notFound.home': 'Tillbaka till start',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Juridisk information — Sytue One',
  'meta.legal.description':
    'Identifieringsuppgifter om ägaren av www.sytue.eu och av tjänsten Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Juridisk information',
  'aviso.intro':
    'I enlighet med artikel 10 i den spanska lagen 34/2002 av den 11 juli om informationssamhällets tjänster och elektronisk handel (LSSI) är detta identifieringsuppgifterna om ägaren av denna webbplats och av tjänsten Sytue One.',
  'aviso.review.body':
    'Registeruppgifterna i denna information har kontrollerats mot handelsregistret. Resten av texten granskas juridiskt och formuleringen kan ändras utan att det den beskriver ändras.',
  'aviso.owner.title': 'Ägare',
  'aviso.owner.name': 'Företagsnamn',
  'aviso.owner.form': 'Företagsform',
  'aviso.owner.formValue':
    'Aktiebolag med en ägare (sociedad limitada unipersonal) enligt spansk rätt',
  'aviso.owner.nif': 'Skatteregistreringsnummer (NIF)',
  'aviso.owner.address': 'Säte',
  'aviso.owner.registry': 'Registrering',
  'aviso.owner.registryValue':
    'Handelsregistret i Madrid (Registro Mercantil de Madrid), avdelning 8, blad M-887153, inskrivning 1',
  'aviso.owner.email': 'E-post',
  'aviso.owner.web': 'Webbplats',
  'aviso.scope.title': 'Syfte',
  'aviso.scope.body':
    'Denna webbplats presenterar sviten Sytue One och ger åtkomst till dess appar. Användningen av tjänsten regleras av användarvillkoren och behandlingen av personuppgifter av integritetspolicyn, som båda länkas längst ned på varje sida.',
  'aviso.ip.title': 'Immateriella rättigheter',
  'aviso.ip.body':
    'Innehållet på denna webbplats (texter, design, kod samt varumärkena och logotyperna Sytue och Sytue One) tillhör Sytue Projects, S.L. eller används under licens. Namn på tredjepartsprodukter som visas som kompatibilitetsreferenser är varumärken som tillhör sina ägare.',
  'aviso.liability.title': 'Ansvar',
  'aviso.liability.body':
    'Sytue Projects, S.L. strävar efter att hålla webbplatsen tillgänglig och uppdaterad, utan att garantera att avbrott eller fel inte förekommer. Bolaget ansvarar inte för innehållet på tredjepartswebbplatser som det länkas till.',
  'aviso.law.title': 'Tillämplig lag',
  'aviso.law.body':
    'Denna information regleras av spansk lag. Är du konsument behåller du de rättigheter och den behörighet som lagen i ditt bosättningsland i Europeiska unionen ger dig.',
  'aviso.updated': 'Senast uppdaterad: september 2026.',
  'meta.accessibility.title': 'Tillgänglighetsredogörelse — Sytue One',
  'meta.accessibility.description':
    'Hur tillgängliga sviten Sytue One och denna webbplats är, vad vi mäter, vad som fortfarande brister och hur du meddelar oss.',
  'a11y.title': 'Tillgänglighetsredogörelse',
  'a11y.intro':
    'Sytue vill att alla ska kunna använda Sytue One och denna webbplats, oavsett vilka hjälpmedel de använder. Denna redogörelse gäller www.sytue.eu och svitens webbappar.',
  'a11y.standard.title': 'Standarden vi arbetar efter',
  'a11y.standard.body':
    'Vi utformar och utvecklar enligt WCAG 2.1 nivå AA, den nivå som den europeiska standarden EN 301 549 och den europeiska tillgänglighetsakten (direktiv (EU) 2019/882) hänvisar till.',
  'a11y.status.title': 'Överensstämmelse',
  'a11y.status.body':
    'Delvis förenlig: större delen av sviten uppfyller standarden, och de delar som anges nedan uppfyller den ännu inte fullt ut. Vi har ännu inte beställt någon oberoende granskning.',
  'a11y.measures.title': 'Vad vi gör för att nå dit',
  'a11y.measures.design':
    'Ett designsystem för hela sviten: textfärger med kontrollerad kontrast, en synlig fokusmarkering på varje kontroll och tangentbordsstyrning av menyer, dialogrutor och listor.',
  'a11y.measures.ci':
    'Automatiska tillgänglighetsgranskningar (Lighthouse) körs i integrationsflödet vid varje ändring av den publika webbplatsen.',
  'a11y.measures.system':
    'Gränssnittet följer dina systeminställningar: mörkt eller ljust tema, minskad rörelse och textstorlek, utan fasta pixelstorlekar i formulärfält.',
  'a11y.measures.text':
    'Varje bild, ikon och tomt läge har ett textalternativ, och varje sida anger sitt språk så att skärmläsare uttalar den rätt.',
  'a11y.limits.title': 'Kända begränsningar',
  'a11y.limits.body':
    'Kalkylbladens rutnät, bildytan och kommentering av PDF är komplexa redigerare som fortfarande behöver arbete för att fullt ut kunna användas med tangentbord och skärmläsare. Dokument och filer som användare laddar upp visas som de är och anpassas inte av oss.',
  'a11y.feedback.title': 'Berätta vad som inte fungerar',
  'a11y.feedback.body':
    'Om något i sviten eller på denna webbplats är svårt eller omöjligt för dig att använda, skriv till oss så undersöker vi det och återkommer:',
  'a11y.enforcement.title': 'Om du inte är nöjd',
  'a11y.enforcement.body':
    'Om du har anmält ett hinder och inte är nöjd med vårt svar kan du vända dig till den myndighet som ansvarar för tillgänglighet i ditt land enligt den europeiska tillgänglighetsakten.',
  'a11y.updated':
    'Denna redogörelse skrevs i september 2026 och ses över när sviten ändras väsentligt.',
  'meta.openSource.title': 'Öppen källkod — Sytue One',
  'meta.openSource.description':
    'Sytue bygger nästan allt från grunden, men uppfinner inte på nytt det som redan fungerar bra. Öppen källkod-projekten som sviten bygger på.',
  'oss.title': 'Öppen källkod',
  'oss.intro':
    'Sytue bygger nästan allt från grunden: e-posten, redigerarna, kalendern. Men det uppfinner inte på nytt det som redan fungerar bra. Här är öppen källkod-projekten som vissa delar av sviten bygger på.',
  'oss.livekit.body': 'Ljud och video i realtid för samtal i Sytue Rooms körs på LiveKit.',
  'oss.postgres.body':
    'Varje tjänst i sviten lagrar sin data i PostgreSQL, en databas per organisation.',
  'meta.privacy.title': 'Integritet och GDPR — Sytue One',
  'meta.privacy.description':
    'Så behandlar Sytue One personuppgifter: personuppgiftsansvarig, uppgifter, rättslig grund, lagring, personuppgiftsbiträden, säkerhet, internationella överföringar och dina rättigheter enligt GDPR.',
  'legal.overline': 'Juridiskt',
  'legal.updated': 'Senast uppdaterad: juli 2026.',
  'legal.review.title': 'Under juridisk granskning.',
  'privacy.title': 'Integritet och GDPR',
  'privacy.review.body':
    'Denna policy beskriver exakt hur vi behandlar uppgifter i dag. De konkreta lagringstiderna fylls i i den slutliga versionen, som granskas av vårt juridiska team.',
  'privacy.controller.title': 'Personuppgiftsansvarig',
  'privacy.controller.body':
    'Sytue Projects, S.L. (spanskt skatteregistreringsnummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; registrerat i handelsregistret i Madrid, avdelning 8, blad M-887153) är, som leverantör av sviten Sytue One, personuppgiftsansvarig för uppgifterna om tjänstens konton och organisationer. Kontakt för dataskydd:',
  'privacy.data.title': 'Vilka uppgifter vi behandlar',
  'privacy.data.account.label': 'Kontouppgifter:',
  'privacy.data.account.body':
    'namn, e-postadress och organisation, som hanteras av Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Din organisations innehåll:',
  'privacy.data.content.body':
    'e-post, filer, dokument, kalender och meddelanden som din organisation lagrar i sviten. Det innehållet tillhör din organisation.',
  'privacy.data.technical.label': 'Tekniska driftuppgifter:',
  'privacy.data.technical.body':
    'åtkomstloggar och anslutningsuppgifter som behövs för säkerhet, förebyggande av missbruk och drift av tjänsten.',
  'privacy.data.note':
    'Vi säljer inte data och använder dem inte för reklam. Den infrastruktur och lagring som Sytue förvaltar finns i Europeiska unionen (Scaleway, regionerna fr-par och nl-ams samt en lokal zon i Madrid), med kryptering under överföring (TLS 1.3) och vid lagring. Anslutningar till externa tjänster skickar de data du godkänner till deras leverantör, enligt leverantörens plats och villkor.',
  'privacy.basis.title': 'Rättslig grund',
  'privacy.basis.body':
    'Behandlingen vilar på de rättsliga grunderna i artikel 6 i GDPR: fullgörande av tjänsteavtalet med din organisation, vårt berättigade intresse av säkerhet och förebyggande av missbruk, fullgörande av rättsliga förpliktelser och, där det uttryckligen efterfrågas, ditt samtycke. Detaljerna per grund och per behandling kommer att ingå i den slutliga texten.',
  'privacy.retention.title': 'Lagring',
  'privacy.retention.body':
    'Vi lagrar kontouppgifter och innehåll så länge din organisation har tjänsten aktiv. När ett konto eller en organisation avslutas raderas eller anonymiseras uppgifterna inom rimlig tid, utom det vi enligt lag måste spara (till exempel fakturering). Tekniska driftloggar rensas regelbundet. De konkreta tiderna per kategori anges i den slutliga versionen. Anmälningar av innehåll sparas så länge de är öppna och raderas tolv månader efter att de har hanterats.',
  'privacy.processors.title': 'Personuppgiftsbiträden och underbiträden',
  'privacy.processors.body':
    'Vår infrastrukturleverantör är Scaleway (regionerna fr-par och nl-ams), som agerar personuppgiftsbiträde och uteslutande verkar inom Europeiska unionen; dessutom driver vi en egen zon i Madrid (Spanien) i egna lokaler. För betalning av abonnemang anlitar vi Mollie B.V. (Nederländerna), som bara behandlar de uppgifter som behövs för betalningen. Vi anlitar inga underbiträden utanför EES. Förteckningen över underbiträden kommer att publiceras och hållas uppdaterad, med förhandsbesked om varje tillägg.',
  'privacy.security.title': 'Säkerhet',
  'privacy.security.body':
    'Vi tillämpar tekniska och organisatoriska åtgärder i linje med GDPR: kryptering under överföring (TLS 1.3) och i vila, isolering mellan organisationer (multi-tenant med säkerhet på radnivå), stark autentisering (MFA/WebAuthn), loggning av åtkomst och minsta behörighet. Inget system är ofelbart: om en incident drabbar dig meddelar vi dig inom de tidsfrister som förordningen anger.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Vi använder bara tekniska cookies som behövs för enkel inloggning och sessionssäkerhet. Vi använder inga reklamcookies eller spårningscookies från tredje part, så det finns ingen samtyckesvägg för spårning.',
  'privacy.transfers.title': 'Internationella överföringar',
  'privacy.transfers.body':
    'Den behandling och hosting som Sytue förvaltar sker i regioner inom Europeiska unionen. Externa anslutningar som användaren aktiverar skickar godkända data till deras leverantör; platsen beror på leverantören och dess konfiguration. Aviseringar som skickas medan appen eller webbläsaren är stängd kan också använda externa tjänster. Enhetens pushtjänst (Google, Mozilla eller Apple, beroende på din webbläsare eller telefon) ser en anonym identifierare för din enhet och tidpunkten för varje avisering — aldrig innehållet, som färdas totalsträckskrypterat och skickas tomt på iOS. Du kan stänga av aviseringar, och då lämnar inte ens det EU.',
  'privacy.rights.title': 'Dina rättigheter',
  'privacy.rights.body1':
    'GDPR ger dig rätt till tillgång, rättelse, radering, invändning, begränsning av behandling och dataportabilitet. Du kan utöva dem genom att skriva till',
  'privacy.rights.body2':
    '; vi svarar inom de tidsfrister som förordningen anger. Du har också rätt att lämna klagomål till',
  'privacy.rights.authority': 'din tillsynsmyndighet',
  'privacy.dpo.title': 'Dataskyddsombud (DPO)',
  'privacy.dpo.body': 'För frågor om dataskydd, eller för att kontakta vårt dataskyddsombud:',
  'privacy.minors.title': 'Minderåriga',
  'privacy.minors.body':
    'Sytue One är en tjänst för organisationer och yrkesmässig användning; den riktar sig inte till minderåriga och vi samlar inte medvetet in uppgifter om minderåriga.',
  'privacy.changes.title': 'Ändringar i denna policy',
  'privacy.changes.body':
    'Om vi uppdaterar denna policy ändrar vi datumet för ”senast uppdaterad” och, om ändringarna är väsentliga, meddelar vi dig via tjänstens kanaler innan de börjar gälla.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Användarvillkor — Sytue One',
  'meta.terms.description':
    'Användarvillkor för Sytue One: leverantör, omfattning, konton och organisationer, godtagbar användning, tillgänglighet, dina data, immateriella rättigheter och tillämplig lag.',
  'terms.title': 'Användarvillkor',
  'terms.review.body':
    'Dessa villkor beskriver tjänsten och användningen av den exakt så som den fungerar i dag. De konkreta avtalsvillkoren (servicenivå, ansvar och behörig domstol) fylls i i den slutliga versionen, som granskas av vårt juridiska team.',
  'terms.provider.title': 'Vem som tillhandahåller tjänsten',
  'terms.provider.body':
    'Sytue One tillhandahålls av Sytue Projects, S.L. (spanskt skatteregistreringsnummer B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanien; registrerat i handelsregistret i Madrid, avdelning 8, blad M-887153) från infrastruktur som uteslutande finns i Europeiska unionen (Scaleway, regionerna fr-par och nl-ams, samt en egen zon i Madrid), och regleras av EU-rätten.',
  'terms.scope.title': 'Tjänstens omfattning',
  'terms.scope.body':
    'Sytue One är en produktivitetssvit för organisationer: identitet (Sytue ID), e-post, filer, dokument, kalender, kontakter och meddelanden med videosamtal. Tjänsten tecknas per organisation.',
  'terms.accounts.title': 'Konton och organisationer',
  'terms.accounts.body':
    'Varje organisation hanterar sina användare, grupper och behörigheter via Sytue ID (SSO + MFA). Organisationens administration ansvarar för att lägga till och ta bort konton och för den användning av tjänsten som sker via dem.',
  'terms.use.title': 'Godtagbar användning',
  'terms.use.body':
    'Du åtar dig att använda tjänsten lagligt och inte för olaglig verksamhet, skräppost, spridning av skadlig kod, intrång i tredje parts rättigheter eller någon användning som äventyrar säkerheten eller tillgängligheten i tjänsten för andra organisationer.',
  'terms.availability.title': 'Tillgänglighet och support',
  'terms.availability.body1':
    'Vi arbetar för hög tillgänglighet och utför löpande underhåll och förbättringar. Konkreta åtaganden om servicenivå (SLA), där de gäller för ditt abonnemang, anges i tjänsteavtalet. Support ges via',
  'terms.data.title': 'Dina data',
  'terms.data.body1':
    'Innehållet som din organisation lagrar i sviten tillhör din organisation. Sviten bygger på öppna standarder (OIDC, JMAP, CalDAV, CardDAV, WebDAV), så dina data förblir portabla och du kan ta med dig dem. Behandlingen av personuppgifter beskrivs på sidan',
  'terms.ip.title': 'Immateriella rättigheter',
  'terms.ip.body':
    'Programvaran Sytue One är Sytues eget verk och skyddas av tillämpliga immateriella rättigheter. Du behåller äganderätten till innehållet som din organisation lagrar i sviten; vi behandlar det endast för att tillhandahålla tjänsten.',
  'terms.liability.title': 'Ansvar',
  'terms.liability.body':
    'Vi gör allt vi kan för en tillförlitlig och säker tjänst. Tillämpliga garantier och ansvarsbegränsningar anges i tjänsteavtalet; inget i dessa villkor utesluter ansvar som lagen inte tillåter att det utesluts.',
  'terms.contact.title': 'Avtal och kontakt',
  'terms.contact.body1':
    'För avtalsvillkor, priser per organisation eller frågor om tjänsten, skriv till',
  'terms.changes.title': 'Ändringar',
  'terms.changes.body':
    'Vi kan uppdatera dessa villkor för att återspegla ändringar i tjänsten eller i lagstiftningen. Om ändringarna är väsentliga meddelar vi dig via tjänstens kanaler innan de börjar gälla och uppdaterar datumet för ”senast uppdaterad”.',
  'terms.law.title': 'Tillämplig lag',
  'terms.law.body':
    'Tjänsten regleras av Europeiska unionens rätt och lagen i leverantörens land. Den konkreta behöriga domstolen för att lösa konflikter fastställs i den slutliga texten. Oavsett detta behåller du rätten att lämna klagomål till tillsynsmyndigheten för dataskydd.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: den suveräna europeiska produktivitetssviten. Identitet, e-post, filer, dokument, kalender, chatt, videosamtal och en PaaS, 100 % i EU.',
  'seo.org.slogan': 'Din produktivitet, suverän och europeisk.',
  'seo.website.alternateName': 'Sytue One — Europeiskt office',
  'seo.office.appName': 'Sytue One — Europeiskt office',
  'seo.software.description':
    'Suverän europeisk produktivitetssvit: e-post (JMAP), filer (WebDAV), gemensamma dokument, kalender (CalDAV), kontakter (CardDAV), chatt, videosamtal och en PaaS. SSO med Sytue ID.',
  'seo.software.keywords':
    'europeiskt office, europeisk kontorssvit, ordbehandling, kalkylblad, presentationer, PDF-redigerare, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Enkel inloggning (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-post, filer, dokument, kalender, kontakter, chatt och videosamtal',
  'seo.software.f3': 'Plattform för driftsättning och hanterade data',
  'seo.software.f4': 'Data 100 % i EU (Scaleway)',
  'seo.offer.description': 'Gratis provperiod, inget kort krävs.',
  'seo.downloads.description':
    'Inbyggda appar för sviten Sytue One för dator (macOS, Windows, Linux) och mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, för en person',
  'home.pricing.personal.freeBody':
    'E-post, filer, foton, dokument, kalender, kontakter, anteckningar och rum. Inget kort och ingen tidsgräns.',
  'home.pricing.personal.note':
    'Din organisation är din e-post: ingen organisationsadministration, ERP eller Dashboards, men allt annat, inklusive Sytue Admin för dina integrationer och migreringar.',
  'home.pricing.personal.cta': 'Skapa ett gratis konto',
  'grid.orgOnly': 'Endast organisationer',
  'grid.enDesarrollo': 'Under utveckling',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per användare',
  'home.pricing.paidBody':
    'För organisationer, och även för en enskild person. Hela sviten, med Sytue ERP, Sytue Dashboards och Sytue Admin för att driva din organisation.',
  'home.pricing.thirdParty':
    'Alla abonnemang låter dig koppla in egen lagring: Google Drive, Microsoft OneDrive, en S3-bucket (Scaleway, OVH, Hetzner, Wasabi, MinIO), en WebDAV-server som Nextcloud eller Internxt, eller din NAS i egna lokaler —utan öppna portar, via en Sytue-tunnel—. Säkerhetskopiering och återställning av data i ansluten lagring är kundens (ditt) ansvar, och Sytue® fritas från allt ansvar för dataförlust i lagring som är ansluten till Sytue®.',
  'home.pricing.soon': 'Kommer snart',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per användare',
  'home.pricing.enterprise.support': 'Med Premium-support.',
  'home.pricing.education': 'Utbildningsinstitutioner: 50 % rabatt på Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europeiskt office',
  'home.office.title': 'Det europeiska kontorspaketet, byggt från grunden',
  'home.office.body':
    'Docus, Calcus, Diapos och CertiPDF drivs av Sytues egen kontorsmotor — utan tredjepartsmotorer — med inbyggt stöd för DOCX, XLSX, PPTX, ODF och PDF, i webbläsaren och i inbyggda skrivbordsappar.',
  'home.office.cta': 'Utforska Sytues europeiska kontorspaket',
  'productPage.officeSuite.title': 'En del av Sytues europeiska kontorspaket',
  'productPage.officeSuite.body':
    'Dokument, kalkylblad, presentationer och PDF delar samma europeiska motor, Drive-lagring och realtidssamarbete.',
  'productPage.officeSuite.link': 'Se hela det europeiska kontorspaketet',
  'meta.office.title': 'Europeiskt office — Sytue One: kontorssvit 100 % i EU',
  'meta.office.description':
    'Sytue One är det suveräna europeiska kontorspaketet i EU: dokument, kalkylblad, presentationer, PDF, e-post och Drive. Kompatibelt med Word, Excel, PowerPoint och ODF.',
  'office.overline': 'Europeiskt office',
  'office.h1': 'Det europeiska kontorspaketet byggt från grunden i EU',
  'office.intro':
    'Dokument, kalkylblad, presentationer och PDF i ett enda suveränt europeiskt kontorspaket, integrerat med e-post, molnfiler, kalender och videosamtal. Öppna och spara Word-, Excel-, PowerPoint- och OpenDocument-filer i webbläsaren eller i nativa skrivbords- och mobilappar.',
  'office.note':
    'Gratis personlig plan (5 GB, inget kort). Egen kontorsmotor. 100 % EU-infrastruktur.',
  'office.apps.title': 'Fyra kontorsredigerare och hela arbetsplatsen',
  'office.apps.subtitle':
    'Varje redigerare är skriven från grunden av Sytue och sparar automatiskt i din europeiska Drive med versionshistorik och samtidig redigering i realtid.',
  'office.apps.docs.summary':
    'Ordbehandlare med formatmallar, tabeller, referenser, dokumentkoppling, spåra ändringar och export till DOCX, ODT och PDF.',
  'office.apps.sheets.summary':
    'Kalkylblad med formler, pivottabeller, diagram, Problemlösaren, makron och full kompatibilitet med XLSX, ODS och PDF.',
  'office.apps.slides.summary':
    'Presentationer med organisationsteman, SmartArt, föredragandevy och export till PPTX, ODP och PDF.',
  'office.apps.pdf.summary':
    'Inbyggd PDF-läsare och redigerare: anteckningar, formulär, signaturer, permanent maskering och sidhantering.',
  'office.connected.title': 'Resten av kontoret, inbyggt från start',
  'office.compat.title': 'Öppna format och verklig kontorskompatibilitet',
  'office.compat.subtitle':
    'Arbeta smidigt med Microsoft Office- och OpenDocument-filer utan att ge upp europeisk datasuveränitet eller öppna standarder.',
  'office.compat.colApp': 'Program',
  'office.compat.colRole': 'Kontorsfunktion',
  'office.compat.colFormats': 'Kompatibla format och standarder',
  'office.compat.docsRole': 'Textdokument',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Kalkylblad',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentationer',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-dokument',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formulär, anteckningar, signaturer, maskering',
  'office.compat.suiteRole': 'E-post, filer, kalender och kontakter',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrering från Microsoft 365 och Google Workspace',
  'office.pillars.title': 'Varför välja Sytue som ditt europeiska office',
  'office.pillars.engine.title': 'Egen europeisk kontorsmotor',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos och CertiPDF är originalprogramvara skriven från grunden i EU av Sytue Projects, S.L. — inte en ommärkt fork av tredjepartsmotorer.',
  'office.pillars.eu.title': '100 % drivet inom Europeiska unionen',
  'office.pillars.eu.body':
    'All data stannar i Scaleways europeiska regioner (Paris och Amsterdam) samt vår lokala zon i Madrid, enligt GDPR, utan underbiträden utanför EES och utan annonsprofiler.',
  'office.pillars.native.title': 'Webb och riktiga inbyggda appar',
  'office.pillars.native.body':
    'Arbeta i valfri webbläsare eller installera de inbyggda skrivbordsapparna för Windows, macOS, Ubuntu och Linux samt mobilappar för iOS och Android — snabb start utan inbäddad webbläsare.',
  'office.pillars.migration.title': 'Stödd migrering och egen lagring',
  'office.pillars.migration.body':
    'Ta med e-post, filer, kalendrar och kontakter från Microsoft 365 eller Google Workspace, eller anslut Google Drive, Microsoft OneDrive, Nextcloud, en S3-bucket eller din lokala NAS.',
  'office.faq.title': 'Vanliga frågor om Sytues europeiska kontorspaket',
  'office.faq.q1': 'Vad ingår i Sytue Ones europeiska kontorspaket?',
  'office.faq.a1':
    'Sytue One samlar fyra egenutvecklade kontorsredigerare — Sytue Docus (dokument), Sytue Calcus (kalkylblad), Sytue Diapos (presentationer) och Sytue CertiPDF (PDF) — tillsammans med Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms och Sytue ID under en inloggning.',
  'office.faq.q2':
    'Är det kompatibelt med Microsoft Office (Word, Excel, PowerPoint) och OpenDocument?',
  'office.faq.a2':
    'Ja. Docus, Calcus och Diapos öppnar, redigerar och exporterar både Microsoft Office-format (DOCX, XLSX, PPTX) och OpenDocument-format (ODT, ODS, ODP) samt PDF. CertiPDF hanterar PDF ISO 32000 direkt.',
  'office.faq.q3': 'Är detta europeiska office gratis eller vad kostar det?',
  'office.faq.a3':
    'Det finns en permanent gratisplan för en person med 5 GB lagring, inget kort och ingen tidsgräns. För organisationer kostar Pro 5 € per användare och månad (200 GB, 50 % rabatt för utbildning) och Enterprise 25 € per användare och månad (1 TB), exklusive moms.',
  'office.faq.q4': 'Hur skiljer sig Sytues kontorsmotor från andra europeiska sviter?',
  'office.faq.a4':
    'Sytue paketerar inte om eller forkar tredjepartsmotorer. Varje redigerare — Docus, Calcus, Diapos och CertiPDF — och varje tjänst i sviten är europeisk originalprogramvara byggd på öppna protokoll och format.',
  'office.faq.q5': 'Var lagras dokumenten och hur följs GDPR?',
  'office.faq.a5':
    'All hanterad infrastruktur och lagring drivs uteslutande i Europeiska unionen: Scaleway-regioner i Paris (fr-par) och Amsterdam (nl-ams) samt en on-premise-zon i Madrid (Spanien). Data krypteras under överföring (TLS 1.3) och i vila, säljs aldrig och används aldrig för reklam eller AI-träning.',
  'office.faq.q6': 'Fungerar det i webbläsaren och som skrivbordsapp på Windows, macOS och Linux?',
  'office.faq.a6':
    'Ja. Hela sviten fungerar i alla moderna webbläsare med realtidssamarbete och erbjuder även inbyggda skrivbordsinstallationsprogram för Windows, macOS, Ubuntu/Debian och Linux samt mobilappar för iOS och Android.',
  'office.faq.q7': 'Hur kan en organisation migrera från Microsoft 365 eller Google Workspace?',
  'office.faq.a7':
    'Sytue Admin har migreringsverktyg för e-post, filer, kalendrar och kontakter från Microsoft 365 eller Google Workspace, och varje plan låter dig även ansluta Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 eller en lokal NAS.',
};
