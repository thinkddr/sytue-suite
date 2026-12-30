/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sk: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Preskočiť na obsah',
  'nav.office': 'Kancelária',
  'nav.breadcrumb': 'Navigačná cesta',
  'nav.products': 'Produkty',
  'nav.sovereignty': 'Suverenita',
  'nav.standards': 'Otvorené štandardy',
  'nav.pricing': 'Cenník',
  'footer.office': 'Európsky kancelársky balík',
  'footer.pricing': 'Cenník',
  'home.pricing.title': 'Tri plány, celý balík',
  'home.pricing.body':
    'Vo všetkých troch rovnaké produkty: mení sa len úložisko na používateľa. Žiadne orezané edície.',
  'home.pricing.tax': 'bez DPH',
  'home.pricing.per': '/Používateľ/Mesiac',
  'home.pricing.cta': 'Kontaktovať obchod',
  'home.pricing.commitment.title': 'Záväzok na celý život',
  'home.pricing.commitment.body':
    'Cena za používateľa sa každé štyri roky zvýši o 0,50 € a nič viac: doživotne. Viete to od prvého dňa a nemení sa to.',
  'home.pricing.included.title': 'Jediná edícia',
  'home.pricing.included.body':
    'Žiadne plány podľa funkcií, žiadne úrovne, žiadne orezané edície: celý balík je v cene za používateľa, s rovnakými funkciami pre všetkých.',
  'home.pricing.metered.title': 'Čo sa účtuje samostatne',
  'home.pricing.metered.body': 'Dodatočné úložisko: podľa spotreby alebo v blokoch.',
  'home.pricing.storage.title': 'Úložisko je spoločné',
  'home.pricing.storage.body':
    'Kvóta každej osoby sa pripočítava ku kvóte organizácie: nevyužitá kapacita jednej osoby pripadne zvyšku organizácie. Kvótu na používateľa možno aj upraviť v rámci organizácie.',
  'home.pricing.more': 'Ceny podrobne, s kalkulačkou',
  'meta.pricing.title': 'Cenník — Sytue One',
  'meta.pricing.description':
    'Tri plány s celým balíkom, s cenou za používateľa a mesiac. Vypočítajte si, koľko bude Sytue One stáť vašu organizáciu.',
  'pricing.calc.title': 'Koľko by to stálo?',
  'pricing.calc.body': 'Vyberte si plán a počet ľudí, ktorí ho budú používať.',
  'pricing.calc.plan': 'Plán',
  'pricing.calc.seats': 'Počet používateľov',
  'pricing.calc.seatsHelp': 'Jeden používateľ za každú osobu s vlastným účtom.',
  'pricing.calc.education': 'Vzdelávacia inštitúcia',
  'pricing.calc.perUser': 'Za používateľa a mesiac',
  'pricing.calc.total': 'Spolu za mesiac',
  'nav.downloads': 'Na stiahnutie',
  'nav.aria': 'Navigácia webu',
  'nav.ariaMobile': 'Mobilná navigácia',
  'nav.home': 'Sytue One — Úvod',
  'nav.openMenu': 'Otvoriť ponuku',
  'nav.closeMenu': 'Zavrieť ponuku',
  'theme.toLight': 'Prepnúť na svetlý režim',
  'theme.toDark': 'Prepnúť na tmavý režim',
  'lang.label': 'Jazyk',
  'cta.start': 'Začať zadarmo',
  'cta.signIn': 'Prihlásiť sa',
  'cta.seeSuite': 'Pozrieť balík',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suverénny európsky balík na produktivitu',
  'meta.home.description':
    'Sytue One: suverénny európsky balík na produktivitu. Identita, pošta, súbory, dokumenty, kalendár a chat, 100 % v EÚ a postavené na otvorených štandardoch.',
  'home.hero.lead': 'Vaša produktivita,',
  'home.hero.accent': 'suverénna a európska',
  'home.hero.subtitle':
    'Pošta, súbory, dokumenty, kalendár, chat a videohovory — spojené do jednej aplikácie a hostované výhradne v EÚ.',
  'home.hero.note': 'Bez platobnej karty. Dáta v Scaleway (EÚ). Asistovaná migrácia.',
  'home.privacy.title': 'Vaša práca patrí vám. Vaše súkromie tiež.',
  'home.privacy.body':
    'Vaše údaje nepredávame ani ich nepoužívame na vytváranie reklamných profilov.',
  'home.privacy.anonymity':
    'Sytue Analytics chráni vaše súkromie pomocou súhrnných štatistík, bez sledovacích súborov cookie a s pseudonymnými identifikátormi návštevníkov, ktoré sa denne menia a sú pre každý web oddelené.',
  'home.privacy.account':
    'Na používanie balíka potrebujeme údaje o účte a záznamy o prístupe, aby sme mohli poskytovať službu a udržiavať ju bezpečnú.',
  'home.privacy.link': 'Ako chránime vaše súkromie',
  'home.stats.aria': 'Európska prítomnosť',
  'home.stats.regions': 'Regióny EÚ (fr-par · nl-ams · vlastná zóna v Madride)',
  'home.stats.apps': 'Aplikácie za jednou identitou',
  'home.stats.standards': 'Otvorené štandardy: OIDC, JMAP, CalDAV, CardDAV a WebDAV',
  'home.products.title': 'Jeden balík, jeden zážitok',
  'home.products.subtitle':
    'Všetky produkty zdieľajú rovnaký dizajn, identitu a rozhranie. Vyzerajú a správajú sa ako jediná aplikácia.',
  'home.integration.title': 'Integrácia, aká má v balíku byť',
  'home.integration.subtitle':
    'Jedna registrácia otvorí všetko. Automatické zriaďovanie (SCIM) zo Sytue ID.',
  'home.integration.sso.title': 'Jednotné prihlásenie',
  'home.integration.sso.body': 'Jedna identita (Sytue ID) pre celý balík. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Spoločné rozhranie',
  'home.integration.shell.body':
    'Horná lišta, prepínač aplikácií, vyhľadávanie a globálne upozornenia v každom produkte.',
  'home.integration.cross.title': 'Akcie naprieč aplikáciami',
  'home.integration.cross.body':
    'Priložte súbor z Drive v Mail, urobte z e-mailu udalosť v Calendar a zdieľajte ju v Rooms bez prerušenia práce.',
  'home.sovereignty.title': 'Skutočná suverenita',
  'home.sovereignty.body':
    'Nejde o marketingový sľub, ale o architektúru. Infraštruktúra beží len v európskych regiónoch a všetko stojí na otvorených, auditovateľných protokoloch bez zadných vrátok.',
  'home.sovereignty.link': 'Prečo otvorené štandardy',
  'home.sovereignty.eu.title': '100 % v EÚ',
  'home.sovereignty.eu.body':
    'Celá infraštruktúra v EÚ: Scaleway (fr-par / nl-ams) a vlastná zóna v Madride. Žiadni poskytovatelia z USA pre osobné údaje.',
  'home.sovereignty.gdpr.title': 'Súlad s GDPR',
  'home.sovereignty.gdpr.body':
    'Zmluva o spracúvaní (DPA), záznamy o spracovateľských činnostiach, postup pri žiadostiach dotknutých osôb (DSR) a lehoty uchovávania. Šifrovanie pri prenose (TLS 1.3), v pokoji aj voliteľný postkvantový koncovo šifrovaný trezor.',
  'home.sovereignty.lockin.title': 'Bez závislosti od dodávateľa',
  'home.sovereignty.lockin.body':
    'Postavené na otvorených štandardoch: OIDC, JMAP, CalDAV, CardDAV a WebDAV. Vaše dáta zostávajú prenosné.',
  'home.standards.overline': 'Vlastný vývoj Sytue',
  'home.standards.title': 'Postavené na otvorených štandardoch',
  'home.standards.body':
    'Každý produkt Sytue je vlastný vývoj, napísaný v Go a Astro + Preact na otvorených protokoloch (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Žiadne cudzie jadrá: vaše dáta sú prenosné a váš balík suverénny.',
  'home.cta.title': 'Prevezmite späť kontrolu nad svojou prácou',
  'home.cta.body':
    'Začnite so svojou organizáciou ešte dnes. Asistovaná migrácia z Google Workspace alebo Microsoft 365.',
  'home.cta.primary': 'Vytvoriť organizáciu',
  'home.cta.secondary': 'Kontaktovať obchod',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Zistiť viac',
  'product.mail.blurb': 'Súkromná európska pošta cez JMAP — bez sledovania a bez reklám.',
  'product.drive.blurb': 'Súbory a spolupráca pod vašou vlastnou značkou.',
  'product.docs.blurb': 'Spoločné dokumenty so štýlmi, kresbami, referenciami a exportom do PDF.',
  'product.calendar.blurb': 'Kalendár cez CalDAV prepojený so zvyškom balíka.',
  'product.contacts.blurb': 'Kontakty cez CardDAV zdieľané v celej organizácii.',
  'product.notes.blurb':
    'Zošity, denník, úlohy a kreslenie perom — šifrované a pripravené offline.',
  'product.photos.blurb': 'Fotogaléria a nedeštruktívny editor obrázkov s vrstvami a vektormi.',
  'product.rooms.blurb': 'Šifrované kanály, správy a tímové videohovory na jednom mieste.',
  'product.cast.blurb':
    'Video na požiadanie a živé vysielanie: nahrávajte, vysielajte a zdieľajte, v EÚ.',
  'product.pages.blurb':
    'Weby a internetové obchody pre vašu firmu, navrhnuté podľa vašich predstáv a zverejnené v EÚ.',
  'product.bases.blurb': 'Interaktívne zostavy, externé dáta a spoločné tabuľky, v EÚ.',
  'product.cloud.blurb': 'Platforma na nasadenie a spravované dáta v EÚ.',
  'product.id.blurb': 'Jediná identita (SSO + MFA) so Sytue ID.',
  'product.one.blurb':
    'Úvodná stránka balíka: aplikácie, rýchle akcie, nedávna aktivita a oznámenia.',
  'product.sheets.blurb':
    'Tabuľky so vzorcami, externými dátami a grafmi, upravované mnohými ľuďmi.',
  'product.slides.blurb': 'Prezentácie s vašou značkou, motívmi a zobrazením prezentujúceho.',
  'product.pdf.blurb':
    'Čítajte, anotujte, podpisujte a usporiadajte PDF bez toho, aby opustili Európu.',
  'product.console.blurb': 'Správa organizácie: ľudia, prístupy, súlad s predpismi a audit.',
  'product.erp.blurb':
    'Dvadsaťštyri modulov a podvojné účtovníctvo, ktoré databáza nedovolí rozvážiť.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Celý balík',
  'productPage.features': 'Všetko, čo {name} dokáže',
  'productPage.featuresPlanned': 'Čo bude {name} vedieť',
  'productPage.builtOn': 'Postavené na {standard}',
  'productPage.fromScratch':
    'Editor Docus, Calcus, Diapos a CertiPDF je napísaný od nuly: vlastný engine Sytue, nie integrácia tretej strany.',
  'productPage.shot': 'Hlavná obrazovka {name} presne tak, ako vyzerá po prihlásení.',
  'productPage.shotFeatures': '{name} v akcii, s funkciami na obrazovke.',
  'productPage.open': 'Otvoriť {name}',
  'productPage.enDesarrollo': 'Tento produkt je vo vývoji: zatiaľ nie je k dispozícii.',
  'productPage.included':
    'Súčasť Sytue One: jedna identita (Sytue ID) a jediná registrácia dávajú prístup ku všetkým produktom. Dáta 100 % v EÚ (Scaleway), prenosné vďaka otvoreným štandardom.',
  'product.mail.tagline': 'Súkromná európska pošta bez sledovania a bez reklám.',
  'product.mail.standard': 'JMAP (otvorený štandard)',
  'product.mail.p1':
    'Rýchla schránka s vláknami, štítkami, filtrami, odložením a uloženým vyhľadávaním.',
  'product.mail.p2': 'Pripojte externé účty (Gmail, Outlook, Yahoo, iCloud, IMAP a POP3).',
  'product.mail.p3': 'Voliteľný postkvantový trezor, prílohy z Drive a prepojenie s Calendar.',
  'product.mail.p4':
    'Šifrovanie pri prenose (TLS 1.3). Infraštruktúra Sytue je v EÚ. Umiestnenie externých služieb závisí od ich poskytovateľa.',
  'product.drive.tagline': 'Vaše súbory a spolupráca pod značkou vašej organizácie.',
  'product.drive.standard': 'WebDAV (otvorený štandard)',
  'product.drive.p1':
    'Nahrávanie, triedenie a zdieľanie cez kontrolované odkazy (oprávnenia a platnosť).',
  'product.drive.p2': 'Postkvantový šifrovaný trezor na strane klienta, odomykaný vaším Sytue ID.',
  'product.drive.p3':
    'Pripojte externé úložisko: Google Drive, OneDrive, S3, WebDAV alebo váš NAS.',
  'product.drive.p4':
    'Úložisko S3 v európskych regiónoch so vstavanými prehliadačmi a nástrojmi pre PDF.',
  'product.docs.tagline':
    'Dokumenty so spoločnými úpravami v reálnom čase, plnou sadzbou a otvorenými formátmi.',
  'product.docs.standard': 'Formáty ODF/OOXML a spoločné úpravy v reálnom čase',
  'product.docs.p1':
    'Píšte spoločne, so živou prítomnosťou, komentármi vo vláknach a sledovaním zmien.',
  'product.docs.p2': 'Vlastné štýly, viacsekčné strany, rovnice, kresby a referencie.',
  'product.docs.p3': 'Šablóny organizácie, motívy značky a prístupný export PDF/UA-1.',
  'product.docs.p4':
    'Otvárajte súbory Word a OpenDocument; všetko uložené vo vašom európskom Drive.',
  'product.calendar.tagline': 'Váš kalendár prepojený so zvyškom balíka.',
  'product.calendar.standard': 'CalDAV (otvorený štandard)',
  'product.calendar.p1':
    'Zobrazenie dňa, vlastného počtu dní, týždňa, mesiaca a programu s druhým časovým pásmom.',
  'product.calendar.p2':
    'Opakované udalosti, upozornenia na kolízie, zdieľaná dostupnosť a natívne pripomienky.',
  'product.calendar.p3': 'Vytvárajte udalosti priamo z e-mailu v Mail alebo z poznámky.',
  'product.calendar.p4': 'Funguje s akýmkoľvek klientom CalDAV.',
  'product.contacts.tagline': 'Kontakty vašej organizácie, zdieľané a prenosné.',
  'product.contacts.standard': 'CardDAV (otvorený štandard)',
  'product.contacts.p1': 'Zdieľaný adresár v celej vašej organizácii s nedávnymi interakciami.',
  'product.contacts.p2': 'Import a export vo formátoch vCard a CSV.',
  'product.contacts.p3': 'Zlučujte duplikáty bez straty dát a odhaľujte neúplné karty.',
  'product.contacts.p4': 'Funguje s akýmkoľvek klientom CardDAV.',
  'product.notes.tagline': 'Všetko, čo chcete uchovať, na jednom mieste a vo vašich rukách.',
  'product.notes.standard': 'Vlastný model na otvorených štandardoch (vlastné REST API)',
  'product.notes.p1':
    'Vnorené zošity, denník, zjednotené úlohy a zobrazenia voľného plátna, stĺpcov či zoznamu.',
  'product.notes.p2':
    'Blokový editor, kreslenie perom a odkazy na Drive, Docus, Calendar, Rooms aj ďalšie poznámky.',
  'product.notes.p3': 'Koncové šifrovanie: váš kľúč nikdy neopustí vaše zariadenie.',
  'product.notes.p4':
    'Zapisovanie offline a plná kontrola nad tým, čo vstupuje do vyhľadávania v balíku.',
  'product.rooms.tagline': 'Kanály, správy a tímové videohovory na jednom mieste.',
  'product.rooms.standard': 'Koncovo šifrované správy (Matrix) a hovory WebRTC (LiveKit)',
  'product.rooms.p1': 'Koncovo šifrované kanály, priame správy a chaty medzi organizáciami.',
  'product.rooms.p2': 'Videohovory a hlasové správy zabudované v každom kanáli.',
  'product.rooms.p3':
    'Zmienky, pripomienky, uložené odpovede a zjednotené upozornenia celého balíka.',
  'product.rooms.p4':
    'Prehľadávateľná história, čítanie offline a integrácia s Drive naprieč Sytue One.',
  'product.cloud.p4': 'Vlastné domény s automatickým TLS.',
  'product.cloud.p3': 'Spravované úložisko S3 a funkcie.',
  'product.cloud.p2': 'Databáza Postgres s automatickým REST API.',
  'product.cloud.p1': 'Náhľad pre každý PR a okamžitý návrat späť.',
  'product.cloud.standard': 'PaaS natívny pre Kubernetes',
  'product.cloud.tagline': 'Váš kód nasadený a vaše dáta spravované v Európskej únii.',
  'product.id.tagline': 'Jedna identita pre celý balík. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otvorený štandard)',
  'product.id.p1': 'Jednotné prihlásenie do všetkých produktov — odomkne aj šifrovaný trezor.',
  'product.id.p2': 'Prístupové kľúče (WebAuthn), MFA cez TOTP a prihlásenie overeným mobilom.',
  'product.id.p3': 'Automatické zriaďovanie (SCIM) a federácia SAML z vášho adresára.',
  'product.id.p4': 'Profil, relácie, samoobslužný export dát a kontrola účtu na jednom mieste.',
  'product.one.tagline': 'Celý Sytue One na jedno kliknutie, rovnakými dverami.',
  'product.one.standard': 'Jedno prihlásenie (Sytue ID) pre celý balík',
  'product.one.p1':
    'Prispôsobiteľný spúšťač s vašimi aplikáciami, počtami neprečítaných správ a pripojenými nástrojmi.',
  'product.one.p2': 'Vyhľadávanie v celom balíku a paleta príkazov (⌘K) s filtrami a kalkulačkou.',
  'product.one.p3':
    'Dnešné stretnutia s odkazmi na pripojenie, neprečítaná pošta, svetové hodiny, kvóta a nedávna práca.',
  'product.one.p4': 'Natívne aplikácie pre počítač aj mobil, ktoré fungujú aj offline bez účtu.',
  'product.sheets.tagline': 'Čísla, ktoré dávajú zmysel, v tabuľke, ktorá pracuje s vami.',
  'product.sheets.standard': 'Formáty ODF/OOXML a spoločné úpravy v reálnom čase',
  'product.sheets.p1': 'Viac ako 850 vzorcov, Správca názvov, Rýchla analýza a kontrola vzorcov.',
  'product.sheets.p2':
    'Načítajte a transformujte externé dáta z databáz SQL, API a Sytue Dashboards.',
  'product.sheets.p3':
    'Pokročilé kontingenčné tabuľky, časové osi, rýchle filtre a viac ako 15 typov grafov.',
  'product.sheets.p4': 'Export do ODS, XLSX a PDF; otváranie súborov Excel.',
  'product.slides.tagline': 'Rozprávajte príbeh; snímka drží krok.',
  'product.slides.standard': 'Formáty ODF/OOXML a spoločné úpravy v reálnom čase',
  'product.slides.p1': 'Vlastné motívy, rozloženia a predlohy snímok so značkou vašej organizácie.',
  'product.slides.p2':
    'Zobrazenie prezentujúceho s poznámkami, laserovým ukazovadlom, živým perom a vysielaním cez Cast.',
  'product.slides.p3': '62 tvarov, zlučovanie vektorov, efekty, grafy, SmartArt a rovnice.',
  'product.slides.p4': 'Export do ODP, PPTX a PDF; otváranie súborov PowerPoint.',
  'product.pdf.tagline': 'PDF od začiatku do konca, v prehliadači aj v natívnych aplikáciách.',
  'product.pdf.standard': 'PDF (ISO 32000) so štandardnými anotáciami, formulármi a podpismi eIDAS',
  'product.pdf.p1':
    'Pohodlne čítajte, zvýrazňujte, komentujte, kreslite, merajte a porovnávajte dokumenty.',
  'product.pdf.p2':
    'Podpisujte vlastným certifikátom, žiadajte o externé podpisy a overujte odvolanie.',
  'product.pdf.p3':
    'Vizuálny organizér strán: zlúčenie, rozdelenie, prekladanie, brožúra, orezanie a vodoznak.',
  'product.pdf.p4': 'Formuláre, trvalé začiernenie, OCR, heslá a plná podpora lokálneho trezoru.',
  'product.console.tagline': 'Spravujte balík z jedinej obrazovky.',
  'product.console.standard': 'SCIM, SAML a OpenID Connect (otvorené štandardy)',
  'product.console.p1':
    'Používatelia, statické a dynamické skupiny, roly a oprávnenia podľa modulov ERP.',
  'product.console.p2':
    'SSO s vaším poskytovateľom, zriaďovanie SCIM a pravidlá externého prístupu.',
  'product.console.p3':
    'Pravidlá podmieneného prístupu, dôveryhodné zariadenia a privilegovaný prístup so schválením.',
  'product.console.p4':
    'Záznamy súkromia GDPR, právne blokácie a auditný denník exportovateľný do vášho SIEM.',
  'product.erp.tagline': 'Celý ERP s katalógom modelov ako dátovým súborom.',
  'product.erp.standard': 'Podvojné účtovníctvo, katalóg modelov v JSON a jediné REST API',
  'product.erp.p1':
    'Dvadsaťštyri modulov a tridsaťšesť modelov: kontakty, predaj, nákup, sklad, výroba, fakturácia, účtovníctvo, projekty a personalistika.',
  'product.erp.p2':
    'Reťazenie VERI*FACTU, elektronické faktúry Facturae a UBL, bankovníctvo Norma 43 a vstavaná pokladnica (POS).',
  'product.erp.p3':
    'Peniaze sa ukladajú v celých centoch, nikdy v pohyblivej čiarke, a vyrovnanosť stráži databáza.',
  'product.erp.p4':
    'Zaúčtované zápisy sú nedotknuteľné: opravujú sa ďalším zápisom, a to odlišuje hlavnú knihu od tabuľky.',
  'product.one.f1':
    'Prispôsobiteľný spúšťač so všetkými aplikáciami balíka (poradie, skrývanie, odznaky neprečítaných) a nástrojmi tretích strán pripojenými organizáciou.',
  'product.one.f2':
    'Rýchle akcie: napísať e-mail, nový dokument, nahrať do Drive, vytvoriť udalosť, kontakt, poznámku alebo kanál.',
  'product.one.f3':
    'Úvodná stránka so stretnutiami na pripojenie, odpočtom, programom na zajtra a týždeň, neprečítanou poštou, svetovými hodinami a využitím úložiska.',
  'product.one.f4':
    'Globálne vyhľadávanie a paleta príkazov (⌘K / Ctrl+K) s filtrami podľa aplikácie a dátumu, nedávnym hľadaním, príkazmi portálu a vstavanou kalkulačkou.',
  'product.one.f5':
    'Nedávna aktivita v celom balíku s pripnutím a odstránením, plus vyhľadávanie a filtre v Aktivite.',
  'product.one.f6':
    'Centrum upozornení zdieľané naprieč všetkými vašimi organizáciami, s vyhľadávaním, zoskupovaním duplikátov, hromadným prečítaním a vlastným stavom s platnosťou.',
  'product.one.f7':
    'Samoobslužný sprievodca „Preneste svoje dáta“ na import pošty, súborov, kalendára a kontaktov z Google Workspace alebo Microsoft 365.',
  'product.one.f8':
    'Jediné prihlásenie odomkne postkvantový šifrovaný trezor v Drive, Mail, Photos, Notepads a Rooms.',
  'product.one.f9':
    'Pripojte svoje zariadenia: profil pre iPhone a Mac, Android a počítač v dvoch krokoch.',
  'product.one.f10':
    'Natívne aplikácie pre počítač a mobil s interaktívnymi systémovými widgetmi, automatickými aktualizáciami a plným používaním offline bez účtu.',
  'product.one.f11': 'Uvítací sprievodca, ktorý pripraví organizáciu bez príručiek.',
  'product.mail.f1':
    'Konverzácie vo vláknach s čítaním, odpoveďou, preposlaním ako prílohy, vyhľadávaním vo vlákne a tlačou celého vlákna.',
  'product.mail.f2':
    'Priečinky, farebné štítky, dôležité adresy, uložené aj nedávne hľadania a operátory (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatické pravidlá pri doručení alebo nad existujúcou poštou, odloženie, stíšenie vlákien, pripnutie konverzácií a pripomienky bez odpovede.',
  'product.mail.f4':
    'Plánované odoslanie (vrátane odoslať hneď), „Vrátiť odoslanie“, odoslať a archivovať a offline front konceptov.',
  'product.mail.f5':
    'Viacero podpisov, uložené šablóny odpovedí, aliasy adries a automatická odpoveď v neprítomnosti.',
  'product.mail.f6': 'Zdieľané a delegované schránky s oprávnením na čítanie a odosielanie.',
  'product.mail.f7':
    'Editor formátovaného textu s prílohami z Drive bez duplikovania súborov, zmenšovaním fotiek, presunutím a upozornením na externé adresy.',
  'product.mail.f8':
    'Vzdialený obsah predvolene blokovaný, počítadlo sledovačov, varovania pred klamlivými odkazmi a odhlásenie zo zoznamov jedným kliknutím.',
  'product.mail.f9':
    'Overenie pôvodu správ (SPF, DKIM, DMARC) a podpísanej pošty (PGP a S/MIME) s vyznačením; zobrazenie hlavičiek a originálu (.eml).',
  'product.mail.f10':
    'Voliteľná schránka v postkvantovom šifrovanom trezore s vyhľadávacími operátormi, pravidlami a integráciou s Drive.',
  'product.mail.f11':
    'Externé účty vnútri Mail: pripojte Gmail, Outlook, Yahoo, iCloud, IMAP a POP3 vedľa svojej schránky Sytue.',
  'product.mail.f12':
    'Prístup aj z Thunderbirdu, Outlooku, Apple Mail alebo telefónu, s heslami aplikácií.',
  'product.mail.f13':
    'Náhľad príloh bez sťahovania, stiahnutie všetkých príloh ako ZIP a kopírovanie overovacích kódov jedným kliknutím.',
  'product.mail.f14':
    'Adresy ako štítky s Contacts na jedno kliknutie, automatická skrytá kópia pri viacerých osobách a varovanie, keď napíšete „v prílohe“ bez prílohy.',
  'product.mail.f15':
    'Poriadok v schránke: vyčistite všetku poštu z jednej adresy, pozrite si, čo zaberá najviac miesta, a hromadne presúvajte alebo sťahujte.',
  'product.mail.f16':
    'Pravidlá priamo z otvoreného e-mailu, vysypanie koša naraz, kompaktný zoznam a klávesové skratky cez „?“.',
  'product.drive.f1':
    'Môj disk, tímové disky, zdieľané so mnou, pripnuté priečinky, nedávne, obľúbené a prehľadávateľný kôš s hromadným obnovením.',
  'product.drive.f2':
    'Nahrávanie presunutím alebo vložením, riešenie kolízií názvov, zrušenie nahrávania, vrátenie presunu/premenovania a hromadné premenovanie, označenie hviezdičkou či tvorba priečinkov.',
  'product.drive.f3':
    'Odkazy na zdieľanie s dvoma úrovňami (zobrazenie alebo úpravy), heslom a platnosťou, plus štítky citlivosti blokujúce nežiaduce verejné odkazy.',
  'product.drive.f4': 'História verzií s obnovením a porovnaním verzií vedľa seba.',
  'product.drive.f5':
    'Vstavané prehliadače bez sťahovania: obrázky so zoomom, otočením a prezentáciou, formátovaný Markdown, tabuľky CSV, PDF a náhľad/rozbalenie ZIP.',
  'product.drive.f6':
    'Vytvárajte a upravujte prosté textové súbory priamo na mieste alebo otvárajte kancelárske dokumenty v Docus, Calcus, Diapos a CertiPDF.',
  'product.drive.f7':
    'Usporiadajte strany PDF priamo z Drive: výber, preusporiadanie, mazanie, otáčanie, číslovanie, vodoznak, hlavičky a päty.',
  'product.drive.f8':
    'Postkvantový šifrovaný trezor na strane klienta (age-MLKEM768-X25519), odomknutý raz cez Sytue ID a zdieľaný naprieč balíkom.',
  'product.drive.f9':
    'Pripojte vlastné úložisko: Google Drive, Microsoft OneDrive, buckety S3, WebDAV alebo lokálny NAS cez tunel Sytue.',
  'product.drive.f10':
    'Nástroje úložiska: filter podľa typu súboru, veľkosti priečinkov, vyhľadávač duplikátov, čo zaberá najviac miesta, a export výpisu priečinka do CSV.',
  'product.drive.f11':
    'Zdieľajte do kanála Rooms, priložte v Mail bez duplikovania súboru alebo skopírujte video priamo do Sytue Cast.',
  'product.drive.f12':
    'Prístup WebDAV a natívny desktopový klient integrovaný so správcom súborov vášho systému.',
  'product.drive.f13': 'Úložisko S3 v európskych regiónoch, s vašou kvótou vždy na očiach.',
  'product.drive.f14': 'Offline front v natívnej aplikácii a vyhľadávanie naprieč celým balíkom.',
  'product.docs.f1':
    'Spoločné úpravy v reálnom čase so živou prítomnosťou, panelom Aktivity a hlasovými či videohovormi priamo z dokumentu.',
  'product.docs.f2':
    'Páska s nástrojmi s kartami: Domov, Vložiť, Rozloženie, Referencie, Korešpondencia a Revízia.',
  'product.docs.f3':
    'Vlastné štýly odsekov a znakov, kapitálky, rozstupy znakov, orámovanie a tieňovanie, štýly podčiarknutia, dvojité prečiarknutie a textové efekty.',
  'product.docs.f4':
    'Plná sadzba strany: sekcie s vlastnými rozmermi a okrajmi, hlavičky a päty prvej aj párnych strán, titulné strany, iniciály, čísla riadkov, automatické delenie slov a skryté znaky (¶).',
  'product.docs.f5':
    'Vektorový editor kresieb, 62 tvarov Office (28 so žltými úchytmi a prechodmi), SmartArt, grafy, textové polia s obtekaním a jas/kontrast/prefarbenie obrázkov.',
  'product.docs.f6':
    'Tabuľky s galériou 24 štýlov, triedením, prevodom textu na tabuľku a späť a vloženými zostavami Power BI.',
  'product.docs.f7':
    'Editor rovníc, záložky, interné odkazy, zbaliteľná osnova, obsahy, zoznamy obrázkov a tabuliek, poznámky pod čiarou a citácie v MLA, Chicago, ISO 690 a IEEE.',
  'product.docs.f8': 'Korešpondencia: hromadná korešpondencia pre listy, obálky a štítky.',
  'product.docs.f9':
    'Komentáre vo vláknach, sledovanie zmien, porovnanie dvoch verzií vedľa seba a sekcie chránené pre konkrétne osoby.',
  'product.docs.f10':
    'Písanie a prístupnosť: hľadanie a nahrádzanie regulárnymi výrazmi, automatické opravy, cieľ slov, čitateľnosť, režim sústredenia, čítanie nahlas a kontrola prístupnosti.',
  'product.docs.f11':
    'Šablóny organizácie s verzovaním, opakovane použiteľné bloky, motívy značky s aktualizáciou na jedno kliknutie a verejné odkazy s heslom a platnosťou.',
  'product.docs.f12':
    'Voliteľný asistent AI na prepis, preklad alebo zhrnutie, iba ak ho vaša organizácia povolí.',
  'product.docs.f13':
    'Export do ODT, DOCX, prístupného PDF/UA-1, HTML a Markdown; otváranie súborov Word a OpenDocument z Drive.',
  'product.docs.f14': 'Hlavičky, päty, vlastné číslovanie strán, symboly a vodoznaky.',
  'product.docs.f15': 'Automatické ukladanie do vášho európskeho Drive, s úplnou históriou verzií.',
  'product.sheets.f1':
    'Viac ako 850 vzorcov s kontextovou nápovedou, okamžitým prepočtom a Správcom názvov (pre zošit alebo hárok).',
  'product.sheets.f2':
    'Kontrola vzorcov: zobrazenie vzorcov, sledovanie predchodcov a závislých buniek, vyhodnotenie krok za krokom, okno sledovania, rozdelené okná a Prejsť na špeciálne.',
  'product.sheets.f3':
    'Formátovanie: štýly buniek, podmienené formátovanie (priemery, dátumy, ikony, pruhy), dvojité a účtovné podčiarknutie, otočenie textu, prispôsobenie a miestne formáty čísel.',
  'product.sheets.f4':
    'Nástroje údajov: Rýchla analýza (Ctrl+Q), dynamické dopĺňanie podľa príkladu, rady, hárok prognózy, konsolidácia, štatistiky stĺpcov, začiarkavacie políčka a overovanie údajov.',
  'product.sheets.f5':
    'Osobné pomenované zobrazenia filtra, rozšírený filter s kritériami, viacstĺpcové triedenie a triedenie/filtrovanie podľa farby alebo ikony.',
  'product.sheets.f6':
    'Grafy: vodopádový, histogram, Pareto, lievikový, škatuľový, stromová mapa, lúčový, bublinový, burzový, kontingenčné grafy, mikrografy, spojnice trendu, chybové úsečky a vedľajšie osi.',
  'product.sheets.f7':
    'Kontingenčné tabuľky s počítanými poľami a položkami, zoskupovaním, rozdielmi, poradím, časovými osami, rýchlymi filtrami a rozbalením detailu.',
  'product.sheets.f8':
    'Externé dáta: načítajte, krok za krokom transformujte a aktualizujte dáta z PostgreSQL, MySQL, MariaDB, SQL Server, REST API a Sytue Dashboards.',
  'product.sheets.f9':
    'Riešiteľ na nájdenie hodnoty spĺňajúcej cieľ, plus používateľské skripty a makrá.',
  'product.sheets.f10':
    'Tvary a obrázky v hárku: 62 tvarov Office so žltými úchytmi, prechody, odraz, žiara, skosenie a úpravy obrázkov.',
  'product.sheets.f11':
    'Chránené hárky s upraviteľnými oblasťami pre jednotlivé osoby, komentáre ukotvené k bunkám a spolupráca v reálnom čase s prítomnosťou.',
  'product.sheets.f12':
    'Nastavenie tlače: oblasť tlače, opakované riadky/stĺpce hlavičky, okraje, veľkosť papiera a prispôsobenie na strany.',
  'product.sheets.f13':
    'Vyhľadávanie v celom zošite, zvýraznenie aktívneho riadku a stĺpca a skrývanie/zobrazovanie hárkov.',
  'product.sheets.f14': 'Export do ODS, XLSX a PDF; otváranie súborov Excel a Calc z Drive.',
  'product.slides.f1':
    'Vlastné motívy a palety so značkou vašej organizácie, vlastné rozloženia snímok, úpravy predlohy a upozornenia na kontrast.',
  'product.slides.f2':
    '62 tvarov Office so žltými úchytmi, zlučovanie tvarov a kreslenie voľnou rukou, prechody, SmartArt, grafy, spojnice a rovnice.',
  'product.slides.f3':
    'Vizuálne efekty na tvaroch, obrázkoch a texte: vonkajší a vnútorný tieň, žiara, mäkké okraje, odraz, skosenie, textové efekty, orezanie/nahradenie a jas/kontrast/prefarbenie.',
  'product.slides.f4':
    'Galéria 24 štýlov tabuliek, pomenované sekcie na páse snímok, zobrazenie osnovy a opätovné použitie snímok z iných prezentácií vrátane sekcií a komentárov.',
  'product.slides.f5':
    'Vložené video a zvuk so strihom v aplikácii, viacjazyčné titulky WebVTT a hlasový komentár k jednotlivým snímkam.',
  'product.slides.f6':
    'Prezentácia na celú obrazovku so zobrazením prezentujúceho, pozastavením stopiek, laserovým ukazovadlom (L), perom a gumou (D/E) a mriežkou snímok (G).',
  'product.slides.f7':
    'Vlastné prezentácie, skúšanie časovania, animácie a prechody (zotretie, zakrytie, odkrytie, rozdelenie, štvorec) s trvaním a oneskorením.',
  'product.slides.f8':
    'Prezentujte naživo cez Sytue Cast s naplánovaním prenosu a synchronizáciou aktívnej snímky.',
  'product.slides.f9':
    'Spolupráca v reálnom čase s prítomnosťou, komentármi ukotvenými k snímke, globálnym späť/znova a hovormi priamo z prezentácie.',
  'product.slides.f10':
    'Chráňte snímky, objekty alebo predlohu snímok pred úpravami, s heslom alebo bez neho.',
  'product.slides.f11':
    'Kontrola prístupnosti vrátane predlohy, hľadanie a nahrádzanie v poznámkach prezentujúceho a tlač podkladov alebo strán s poznámkami.',
  'product.slides.f12':
    'Export do ODP, PPTX a PDF; otváranie súborov PowerPoint a Impress z Drive.',
  'product.slides.f13': 'Automatické ukladanie s úplnou históriou verzií.',
  'product.pdf.f1':
    'Rýchly prehliadač s osnovou, miniatúrami, zvýrazneným hľadaním, návratom na miesto, pokračovaním tam, kde ste skončili, tmavým a sépiovým papierom, autoposunom a režimom prezentácie.',
  'product.pdf.f2':
    'Anotácie: zvýraznenie, podčiarknutie, prečiarknutie, komentáre vo vláknach, kresba voľnou rukou, tvary, šípky, vlastné pečiatky a ovládanie ťahu, výplne a krytia.',
  'product.pdf.f3':
    'Textové polia, merania vzdialeností a plôch, snímky oblasti a extrakcia obrázkov.',
  'product.pdf.f4': 'Formuláre: vypĺňajte existujúce polia alebo vytvárajte a upravujte vlastné.',
  'product.pdf.f5':
    'Digitálne podpisy: podpisujte systémovým certifikátom (vrátane kvalifikovaných pečatí) a žiadajte o podpisy ľudí z organizácie aj mimo nej.',
  'product.pdf.f6':
    'Panel overenia podpisov s voliteľnou kontrolou odvolania OCSP/CRL a podporou Dôveryhodného zoznamu EÚ.',
  'product.pdf.f7':
    'Trvalé začiernenie: to, čo označíte, zmizne priamo zo súboru, nielen zo zobrazenia.',
  'product.pdf.f8':
    'Vizuálny organizér strán: zlúčenie, rozdelenie na súbory, extrakcia, mazanie, preusporiadanie, otočenie, prekladanie, rozdelenie dvojstrán, viac na hárok a brožúra.',
  'product.pdf.f9':
    'Vizuálne orezanie alebo automatické orezanie bielych okrajov, číslovanie strán (aj Bates), hlavičky, päty, vodoznaky, pozadia a upraviteľné metadáta.',
  'product.pdf.f10': 'Porovnanie dvoch PDF vedľa seba a výberová tlač zvolených strán.',
  'product.pdf.f11':
    'Textová vrstva OCR na vyhľadávanie v naskenovaných PDF (keď vaša organizácia povolí Sytue AI).',
  'product.pdf.f12': 'Dokumenty chránené heslom a podrobné oprávnenia.',
  'product.pdf.f13': 'Čítanie nahlas s ovládaním hlasu a vrátenie nedávnych úprav.',
  'product.pdf.f14':
    'Plná podpora v zariadení pre PDF z vášho šifrovaného trezoru Drive: ochrana, začiernenie, podpisovanie, porovnávanie a certifikácia bez opustenia zariadenia.',
  'product.calendar.f1':
    'Zobrazenie mesiaca, týždňa, 2 až 6 dní, dňa a programu, s bodkami udalostí v minikalendári, „Dnes“, 12/24 h formátom, vlastným prvým dňom týždňa a automatickou aktualizáciou.',
  'product.calendar.f2': 'Druhé časové pásmo zobrazené vedľa vášho hlavného rozvrhu.',
  'product.calendar.f3':
    'Flexibilné opakovanie (denne, týždenne, mesačne každých N alebo podľa pozície v mesiaci); úprava len tejto, tejto a nasledujúcich, alebo všetkých.',
  'product.calendar.f4':
    'Pripomienky s odložením, priame tlačidlo „Pripojiť sa k stretnutiu“ a natívne systémové upozornenia, ktoré zaznejú aj pri zatvorenej aplikácii (vrátane zdieľaných kalendárov).',
  'product.calendar.f5':
    'Pozvánky s odpoveďami (zúčastním sa, možno, nie), vloženie viacerých adries s dopĺňaním z Contacts a skrytie odmietnutých udalostí.',
  'product.calendar.f6':
    '„Nájsť termín“ voľný pre pozvané osoby, stav voľno/obsadené, upozornenia na kolízie a zdieľaná dostupnosť.',
  'product.calendar.f7': 'Rezervovateľné miestnosti a zdroje s dostupnosťou v reálnom čase.',
  'product.calendar.f8':
    'Zdieľané kalendáre s oprávneniami, sady kalendárov, predvolený kalendár a kalendáre zdieľané s vami.',
  'product.calendar.f9':
    'Odber externých kalendárov (ICS), import súborov .ics, viacero farebne odlíšených kalendárov a farby jednotlivých udalostí.',
  'product.calendar.f10':
    'Šablóny udalostí, rýchle vytvorenie, rýchle dĺžky trvania, klikacie odkazy a vytváranie udalostí priamo z Mail alebo Notepads.',
  'product.calendar.f11':
    'Duplikujte udalosť alebo ju skopírujte na iný deň či do iného kalendára a exportujte ju ako .ics alebo do systémového kalendára.',
  'product.calendar.f12': 'Vytlačte si rozvrh alebo ho uložte ako PDF.',
  'product.calendar.f13':
    'Funguje s akýmkoľvek klientom CalDAV: Apple Calendar, Thunderbird a ďalšie.',
  'product.calendar.f14': 'Offline front a systémové widgety kalendára pre počítač aj mobil.',
  'product.contacts.f1':
    'Adresáre, vrátane zdieľaného adresára vašej organizácie a zoskupovania podľa organizácie.',
  'product.contacts.f2':
    'Úplná karta: telefóny, e-maily, adresy, organizácia, narodeniny, výročia, rýchle poznámky s dátumom, vzťahy a fotka.',
  'product.contacts.f3':
    'Panel nedávnych interakcií s poslednými e-mailami a udalosťami z Calendar s danou osobou aj ľuďmi z rovnakej organizácie.',
  'product.contacts.f4':
    'Štítky (vytvárané hneď pri označovaní), obľúbené a naposledy zobrazené kontakty.',
  'product.contacts.f5':
    'Rozpoznanie a zlúčenie duplikátov bez straty dát, varovanie pri vytváraní existujúcej osoby a filter neúplných kariet.',
  'product.contacts.f6':
    'Import a export vCard a CSV; duplikujte, kopírujte kartu alebo odkaz, zdieľajte e-mailom alebo exportujte jediný kontakt.',
  'product.contacts.f7':
    'Hromadné akcie: kopírovanie e-mailov, zobrazenie telefónov alebo naplánovanie stretnutia pre výber, plus kôš s plným obnovením.',
  'product.contacts.f8':
    'Okamžité vyhľadávanie s operátormi, triedenie podľa priezviska a automatické dopĺňanie pri písaní v Mail a Calendar.',
  'product.contacts.f9': 'Funguje s akýmkoľvek klientom CardDAV.',
  'product.contacts.f10':
    'Blížiace sa narodeniny a výročia z vášho adresára s pridaním do Calendar na jedno kliknutie.',
  'product.contacts.f11':
    'Naplánujte stretnutie, pošlite SMS alebo skopírujte e-mailovú adresu bez opustenia karty.',
  'product.contacts.f12': 'Klikacie vzťahy, ktoré priamo otvoria prepojený kontakt.',
  'product.contacts.f13':
    'K dispozícii offline na počítači aj mobile, s voliteľnou synchronizáciou so Sytue.',
  'product.notes.f1':
    'Vnorené zošity s ikonou, farbou, obľúbenými a archívom; štyri zobrazenia: voľné plátno, stĺpce, zoznam a tabuľa štítkov.',
  'product.notes.f2':
    'Denník so zobrazením dňa, týždňa a mesiaca, „V tento deň“ z minulých rokov, vložený program z Calendar a syntax rýchleho zápisu.',
  'product.notes.f3':
    'Zjednotené zobrazenie Úloh zo všetkých zošitov (čakajúce, hotové, zrušené, odloženie, prenos s podúlohami) a opakované pripomienky aj pri zatvorenej aplikácii.',
  'product.notes.f4':
    'Blokový editor s ponukami „/“ a „+“: panely, zbaliteľné sekcie, stavové štítky, rozhodnutia, dátumy, stĺpce, zvýraznený kód, obrázky a súbory.',
  'product.notes.f5':
    'Kreslenie voľnou rukou v akejkoľvek poznámke pomocou Apple Pencil, S Pen a ďalších pier (tlak, guma, dvojklepnutie), uložené ako PNG s upraviteľnými ťahmi.',
  'product.notes.f6':
    'Dvanásť typov poznámok: text, úlohy, odkazy, farba, obrázok a živé odkazy na Drive, Docus, Calendar, Rooms a ďalšie poznámky.',
  'product.notes.f7':
    'Wiki odkazy „[[“, zmienky „@“, spätné odkazy, priebežný Markdown, rýchle výpočty „=“, výber emoji („:“) a úchyty na presun alebo prevod blokov.',
  'product.notes.f8':
    'Triediteľné tabuľky s hlavičkou, súčtami, zlučovaním buniek a kopírovaním/vkladaním CSV, plus začiarkavacie políčka ovládateľné bez otvorenia editora.',
  'product.notes.f9':
    'Sústredené písanie: šírka čítania, režim sústredenia, cieľ slov, obsah, čas čítania, hľadanie a nahrádzanie v poznámke či zošite a vlastné šablóny.',
  'product.notes.f10':
    'Nástroje poznámok: zlučovanie poznámok, delenie podľa nadpisov, prevod začiarkavacích políčok na úlohy, porovnanie verzií, ochrana poznámok a kopírovanie ako Markdown.',
  'product.notes.f11':
    'Viditeľnosť pre každý zošit: súkromný, osobný, organizácia alebo verejný odkaz.',
  'product.notes.f12':
    'Koncové šifrovanie pre citlivé zošity odomykané hladko cez Sytue ID, plus zámok pri nečinnosti: Sytue ich nemôže čítať.',
  'product.notes.f13':
    'Sami rozhodujete, ktoré zošity sa dostanú do vyhľadávania v balíku, s filtrami a nedávnym hľadaním.',
  'product.notes.f14':
    'Exportujte celý zošit alebo jednu poznámku do HTML, PDF, Markdown a ďalších formátov; importujte zálohy.',
  'product.notes.f15':
    'Zdieľajte poznámku do kanála Rooms, presunutím alebo vložením vytvárajte poznámky a presúvajte či duplikujte zošity.',
  'product.notes.f16': 'Úplný offline front zápisu a čítanie otvorených zošitov.',
  'product.photos.tagline':
    'Vaše fotky a kompletný nedeštruktívny editor obrázkov, bez opustenia Európy.',
  'product.photos.standard':
    'Originály v Sytue Drive; jednotné editačné jadro v prehliadači aj natívnych aplikáciách',
  'product.photos.p1':
    'Časová os po dňoch, mesiacoch alebo rokoch, albumy, porovnanie vedľa seba a koncovo šifrovaná galéria.',
  'product.photos.p2':
    'Nedeštruktívne vrstvy, skupiny, masky, režimy prelínania, efekty vrstiev, úpravy a živé filtre.',
  'product.photos.p3':
    'Kompletná retuš, skvapalnenie, maľovanie vlastnými a ABR štetcami, deformácia mriežkou, 360° projekcia a vektorové pero.',
  'product.photos.p4':
    'Každá úprava je recept: originál v Drive zostáva nedotknutý, s vetvenou históriou a snímkami.',
  'product.photos.f1':
    'Časová os po dňoch, mesiacoch či rokoch so skokom na dátum, zarovnanou mriežkou, viacnásobným výberom, spomienkami, hľadaním duplikátov a porovnaním 2 až 10 fotiek.',
  'product.photos.f2':
    'Albumy (vytvorenie, premenovanie, pripnutie, hľadanie, triedenie, obal), celoobrazovková prezentácia, voliteľné AI popisky a návrhy albumov a kôš s obnovením.',
  'product.photos.f3':
    'Originály v Sytue Drive, lokálne čítanie EXIF, plynulá práca s koncovo šifrovanými fotkami a albumami a export v plnom rozlíšení.',
  'product.photos.f4':
    'Nedeštruktívne jadro receptov skompilované raz v Go pre totožné pixely v prehliadači, natívnych aplikáciách aj serverovom exporte.',
  'product.photos.f5':
    'Úplný zásobník vrstiev: vnorené skupiny, orezové masky, krytie, všetky režimy a tonálne rozsahy prelínania, zámok, väzba, štítky, hľadanie, izolácia, stavy a 10 efektov.',
  'product.photos.f6':
    'Vložte inú fotku z galérie ako vrstvu s vlastnou úpravou: posun, mierka, skosenie, otočenie, preklopenie, dlaždicový vzor, orezanie ako výplň či mapa posunutia.',
  'product.photos.f7':
    'Úplné výbery: rámiky, lasá (voľné, mnohouholníkové, magnetické), prútik, štetec, lokálny výber objektu a subjektu, podľa farby, svetla, kanála či vrstvy, spresnenie a export.',
  'product.photos.f8':
    'Nedeštruktívne masky: štetec, viackrokové prechody, jas, farba, kanál, frekvenčné pásmo, tvar vrstvy a zložené masky — posuvné, otočné a spresniteľné.',
  'product.photos.f9':
    'Úpravy svetla a farieb: expozícia, úrovne, krivky, HSL, prefarbenie, miešanie kanálov, selektívna farba, mapa prechodu, tónovanie, sivý bod, objektív, mapa normál, predvoľby a 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Živé filtre: rozostrenia (Gaussovo, medián, bilaterálne, bodové, hĺbka ostrosti), doostrenie, šum, prach a škrabance, spektrálne vzory, osvetlenie, reliéf, poltón, deformácia, Voronoi, posunutie a rovnice.',
  'product.photos.f11':
    'Kompletná retuš: lokálna výplň podľa obsahu, odstránenie chýb, záplata, klonovanie a retušovanie (mierka, otočenie, preklopenie či zdroj z inej fotky), rozmazanie, zosvetlenie/stmavenie, červené oči, retušovacie vrstvy a frekvenčná separácia.',
  'product.photos.f12':
    'Skvapalnenie mriežkou: posun, nafúknutie, zúženie, vír, turbulencia, klonovanie, rekonštrukcia a zmrazenie oblastí s vlastnou silou a profilom štetca.',
  'product.photos.f13':
    'Maliarske vrstvy s 32 štetcami, pixelový štetec, štetec miešania svetla či pigmentov, náhrada farby, plechovka, guma pozadia a farby, štetec histórie, symetria, stabilizátor a dve farby.',
  'product.photos.f14':
    'Editor a kategórie vlastných štetcov: tvorba od nuly, z obrázka či výberu, import/export balíkov .abr a kreslenie s tlakom, gumou a dvojklepnutím na Apple Pencil, S Pen a perách.',
  'product.photos.f15':
    'Zmena veľkosti obrázka (7 algoritmov vrátane xBR a EPX pre pixel art, s DPI) a plátna; orezanie na rozmer, pomer, výber či mimo rámu s vodiacimi čiarami, odkrytím a vyrovnaním podľa čiary.',
  'product.photos.f16':
    'Nedeštruktívne vrstvy geometrie: Bézierova mriežka, jedno- a dvojplošná perspektíva, kotviace body a živá projekcia na priamu úpravu šikmých plôch či 360° fotiek.',
  'product.photos.f17':
    '25 parametrických vektorových tvarov s upraviteľnými rozmermi, živé QR kódy, plné a prechodové výplne aj ťahy, čiarkované čiary, zakončenia, šípky, profily tlaku a textové bloky.',
  'product.photos.f18':
    'Pero a úprava Bézierových uzlov (ostré, hladké, automatické), nedeštruktívne zložené tvary a booleovské operácie (sčítať, odčítať, prienik, vylúčiť, rozdeliť a zlúčiť).',
  'product.photos.f19':
    'Pravítka (so skutočnou mierkou), vodiace čiary, stĺpce, okraje, bežné a izometrické mriežky, univerzálne prichytávanie, merania, vzorkovače farieb a živé analyzátory (histogram, priebeh, parada, vektoroskop, spektrálna hustota).',
  'product.photos.f20':
    'Plynulý zoom, posun a otáčanie plátna s lupou, navigátorom, uloženými pohľadmi, druhým pohľadom, pixelovou mriežkou a oponou pred/po, plus vetvená história (uložiteľná s fotkou) a snímky.',
  'product.rooms.f1':
    'Verejné a súkromné kanály v kategóriách, priame správy, skupiny a konverzácie medzi organizáciami cez globálne @používateľské meno.',
  'product.rooms.f2':
    'Koncovo šifrované správy v zariadeniach cez Matrix, automaticky odomknuté cez Sytue ID, s automatickou obnovou kľúčov a čítaním offline pri znovupripojení.',
  'product.rooms.f3':
    'Vlákna, reakcie, citácie, zmienky, pripnutia, uložené správy, uložené odpovede, koncepty, pripomienky, viacnásobný výber a vrátenie zmazania.',
  'product.rooms.f4':
    'Formátovanie s lištou „Aa“ a skratkami: tučné písmo, kurzíva, kód, citácie, zoznamy, odkazy na #kanály a adresy URL.',
  'product.rooms.f5':
    'Prílohy, obrázky s lupou, GIF-y a vlastné emoji; zdieľajte súbory z Drive alebo ukladajte šifrované prílohy rovno do Drive.',
  'product.rooms.f6':
    'Hlasové správy, plánované odoslanie, priorita, potvrdenie prečítania, „zobrazené“ a zbaliteľné dlhé správy.',
  'product.rooms.f7': 'Príkazy s lomkou „/“ a karty: ankety a priraditeľné úlohy.',
  'product.rooms.f8':
    'Videohovory v kanáli: kamera, obrazovka, zdvihnutá ruka, chat, nahrávanie, stlačiť a hovoriť, upozornenie na stíšený mikrofón, skratky a dĺžka hovoru.',
  'product.rooms.f9':
    'Plánované stretnutia, odkazy s pozvánkou a externé pripojenia (vrátane odkazov Google Meet).',
  'product.rooms.f10': 'Boty, webhooky a integrácie s ďalšími nástrojmi.',
  'product.rooms.f11':
    'Karty osôb (stav, e-mail, miestny čas, správa, hovor), prítomnosť, vlastný stav, upozornenia pre každý kanál, skryté náhľady a nastavenie zvuku pre každé zariadenie.',
  'product.rooms.f12':
    'Filter len neprečítaných kanálov, samostatný pohľad Zmienok a skok na ľubovoľný dátum.',
  'product.rooms.f13': 'Vyhľadávanie v histórii aj odkiaľkoľvek v celom balíku.',
  'product.rooms.f14':
    'Reálny čas cez WebSocket s rýchlym opätovným pripojením bez stratených správ.',
  'product.rooms.f15':
    'Rýchly prepínač kanálov cez Ctrl+G, označenie všetkého ako prečítaného a klávesové skratky cez „?“.',
  'product.rooms.f16':
    'Plnohodnotné natívne aplikácie pre počítač a mobil so systémovými upozorneniami.',
  'product.cast.tagline':
    'Vaše videá a vaše živé prenosy, na požiadanie aj v reálnom čase, bez opustenia Európy.',
  'product.cast.standard':
    'Prehrávanie HLS v prehliadači; príjem RTMP z ľubovoľného vysielacieho programu',
  'product.cast.p1': 'Nahrajte video, vyberte kvality prekódovania a preveďte ho do 8 formátov.',
  'product.cast.p2':
    'Vysielajte naživo z vysielacieho programu, prehliadača či aplikácie — alebo nahrávajte a strihajte offline.',
  'product.cast.p3':
    'Štyri úrovne viditeľnosti: verejné, nezaradené, organizácia alebo konkrétne osoby.',
  'product.cast.p4': 'Kapitoly, titulky, poznámky s časom, živý chat a moderované komentáre.',
  'product.cast.f1':
    'Nahrávajte videá až do 8 GiB s frontom a priebehom, voľbou kvalít prekódovania a odhadom miesta pri zachovaní originálu.',
  'product.cast.f2':
    'Stiahnite originál alebo preveďte videá do MP4, WebM, MOV, MKV, GIF, MP3, M4A či Opus.',
  'product.cast.f3':
    'Adaptívne prehrávanie so zapamätanou kvalitou, hlasitosťou a rýchlosťou (0,5× až 2×), obraz v obraze, režim kina, časovač vypnutia a vlastné titulky.',
  'product.cast.f4':
    'Kapitoly na časovej osi, klikacie časové značky, krokovanie po snímkach, slučka úseku, uloženie či kopírovanie snímky a zdieľanie od vybranej minúty.',
  'product.cast.f5':
    'Živé vysielanie z vysielacích programov cez RTMP, s osobným vysielacím kľúčom kedykoľvek vymeniteľným.',
  'product.cast.f6':
    'Vysielajte naživo z prehliadača alebo aplikácie s výberom kamery/mikrofónu a ukazovateľom úrovne, alebo nahrávajte bez vysielania a pred zverejnením video zostrihajte.',
  'product.cast.f7':
    'Zdieľanie obrazovky v podporovaných prehliadačoch, počítačových systémoch a Androide; záznamy prenosov sa samy stávajú videami na požiadanie.',
  'product.cast.f8': 'Verejná úvodná stránka a indexovateľný kanál pre každú organizáciu.',
  'product.cast.f9':
    'Nezaradené odkazy, videá len pre organizáciu alebo prístup pre konkrétne osoby podľa @používateľského mena.',
  'product.cast.f10':
    'Živý chat a komentáre vo vláknach s časovou značkou (prehľadávateľné a triediteľné), moderované osobou, ktorá zverejňuje, a správou organizácie.',
  'product.cast.f11':
    'Osobná knižnica: pokračovať v sledovaní, front „Pozrieť neskôr“, súkromné poznámky s časom, editor kapitol a hromadná správa videí.',
  'product.cast.f12':
    'Prispôsobiteľný vložiteľný prehrávač a oEmbed pre verejné a nezaradené videá.',
  'product.cast.f13': 'Úložisko sa počíta do vašej kvóty v Sytue Drive; všetko v Európskej únii.',
  'product.cast.f14':
    '„Nahrať do Cast“ zo Sytue Drive: kópia videa sa prenesie do Cast a súbor zostane v Drive.',
  'product.pages.tagline':
    'Web vašej firmy a jeho obchod, navrhnuté vo vizuálnom editore a zverejnené bez opustenia Európy.',
  'product.pages.standard':
    'Statické a prístupné HTML a CSS bez cookies tretích strán; export do Astro',
  'product.pages.p1':
    'Vizuálny editor s rámami, ktoré sa samy prispôsobia počítaču, tabletu aj mobilu.',
  'product.pages.p2':
    'Viac ako 140 šablón podľa odvetvia, so skutočnými textami a fotografiami z verejnej domény.',
  'product.pages.p3': 'Obchod s katalógom, košíkom a platbou na účet vašej firmy.',
  'product.pages.p4': 'Vlastná doména s automatickým certifikátom alebo adresa na sites.sytue.eu.',
  'product.pages.f1':
    'Vizuálny editor s rámami, automatickým rozložením, opakovane použiteľnými komponentmi a hotovými sekciami.',
  'product.pages.f2': 'Tri zlomové body (počítač, tablet a mobil), každý s vlastným nastavením.',
  'product.pages.f3': 'Analytika návštevnosti bez cookies, priamo v paneli webu.',
  'product.pages.f4':
    'Viacjazyčné weby s adresami pre každý jazyk, hreflang a prekladom s pomocou Sytue AI.',
  'product.pages.f5':
    'Obrázky z vášho počítača, zo Sytue Drive alebo zo Sytue Photos, s alternatívnym textom, na ktorý sa pýtame pri vkladaní.',
  'product.pages.f6':
    'Obchod s variantmi, zásobami, DPH podľa produktu a platbou cez Mollie, Adyen, Redsys alebo Stripe.',
  'product.pages.f7':
    'Objednávky so zjednodušenou faktúrou vystavenou Sytue ERP a odstúpením od zmluvy priamo z webu.',
  'product.pages.f8':
    'Formuláre so súhlasom, schránka správ a upozornenia pre ľudí vo vašej organizácii.',
  'product.pages.f9':
    'Pomenované verzie, náhľad za tajným odkazom a návrat k akémukoľvek predchádzajúcemu zverejneniu.',
  'product.pages.f10':
    'Export kódu do Astro, Reactu, Next.js a natívnych aplikácií a katalógu do Shopify, WooCommerce a ďalších platforiem.',
  'product.pages.f11':
    'Vkladajte živé tabuľky len na čítanie priamo zo Sytue Dashboards pomocou odvolateľných pripojovacích tokenov.',
  'product.bases.tagline':
    'Externé dáta, prepojené tabuľky a interaktívne zostavy, s oprávneniami a úplným záznamom zmien.',
  'product.bases.standard':
    'Otvorené konektory SQL, CSV a JSON; schému a vzťahy stráži samotná databáza',
  'product.bases.p1':
    'Interaktívne zostavy na plátne 16:9: grafy, karty, tabuľky, matice, rýchle filtre a krížové filtre.',
  'product.bases.p2':
    'Napájajte tabuľky z PostgreSQL, MySQL, MariaDB, SQL Server alebo REST API, s ručnou či plánovanou aktualizáciou.',
  'product.bases.p3':
    'Zákazníci, objednávky alebo zásoby v prepojených tabuľkách s počítanými poľami, pohľadmi, formulármi a skriptami.',
  'product.bases.p4':
    'Oprávnenia podľa rolí, úplný záznam zmien a otvorený export — vaše dáta zostávajú v EÚ.',
  'product.bases.f1':
    'Tabuľky s typovanými poľami (text, číslo, dátum, začiarkavacie políčko, jedna či viac volieb, príloha, hodnotenie) a počítanými poľami so vzorcami.',
  'product.bases.f2':
    'Vzťahy medzi tabuľkami: prepojte objednávku so zákazníkom a databáza nedovolí väzbu pretrhnúť.',
  'product.bases.f3':
    'Viacstranové interaktívne zostavy na plátne 16:9 s presúvaním: stĺpcové, pruhové, čiarové, plošné, koláčové, prstencové a bodové grafy, karty KPI, tabuľky, matice, rýchle filtre a text.',
  'product.bases.f4':
    'Agregácie na serveri nad celou tabuľkou s krížovým filtrovaním: kliknutím na ľubovoľný stĺpec či výsek vyfiltrujete zvyšok zostavy.',
  'product.bases.f5':
    'Externé zdroje dát: napájajte tabuľky len na čítanie z PostgreSQL, MySQL, MariaDB, SQL Server alebo REST API, s náhľadom a ručnou či plánovanou aktualizáciou.',
  'product.bases.f6':
    'Uložené pohľady v mriežke, tabuli, galérii a grafe s viacstĺpcovým triedením, relatívnymi filtrami dátumu, zbaliteľnými skupinami, farbami riadkov a súhrnmi stĺpcov.',
  'product.bases.f7':
    'Verejné formuláre s povinnými poľami na zber záznamov a izolované používateľské skripty na automatizáciu práce s tabuľkami.',
  'product.bases.f8':
    'Upraviteľná mriežka ovládaná klávesnicou s hromadnými akciami nad riadkami, kopírovaním/vypĺňaním oblastí, späť a znova a komentármi pri záznamoch s odpoveďami.',
  'product.bases.f9':
    'Pripojenia len na čítanie s odvolateľnými tokenmi na dopytovanie tabuliek a pohľadov priamo zo Sytue Calcus a Sytue Webs.',
  'product.bases.f10':
    'Oprávnenia pre databázu aj pre tabuľku: vlastník, editor, komentujúci a čitateľ.',
  'product.bases.f11':
    'Šablóny databáz, duplikovanie tabuliek, import alebo pripojenie CSV s párovaním stĺpcov a export do CSV alebo JSON.',
  'product.bases.f12': 'Záznam každej zmeny: kto, ktorý záznam a pole, pred a po.',
  'product.cloud.f12': 'Spotreba, náklady a európska fakturácia v jednej konzole.',
  'product.cloud.f11': 'Ľudia, tokeny API a exportovateľný auditný denník.',
  'product.cloud.f10': 'Webová analytika šetrná k súkromiu, bez cookies.',
  'product.cloud.f9': 'Plánované úlohy a šablóny projektov.',
  'product.cloud.f8': 'Terminál do kontajnera; reštart alebo pozastavenie služby.',
  'product.cloud.f7': 'Živé logy, metriky a monitorovanie s upozorneniami.',
  'product.cloud.f6': 'Premenné prostredia a tajomstvá pre každé prostredie.',
  'product.cloud.f5': 'Vlastné domény s automatickým TLS; presmerovania a hlavičky.',
  'product.cloud.f4': 'Úložisko S3 a spravované funkcie.',
  'product.cloud.f3': 'Databázy Postgres s automatickým REST API a editorom SQL.',
  'product.cloud.f2': 'Náhľad pre každý PR a návrat k ľubovoľnému nasadeniu jedným kliknutím.',
  'product.cloud.f1':
    'Projekty z vášho repozitára (GitHub, GitLab alebo vlastný Git) s nasadením pri každom pushi.',
  'product.console.f1': 'Prehľad so stavom organizácie a tým, čo si dnes zaslúži pozornosť.',
  'product.console.f2':
    'Používatelia: nástup, pozastavenie, reset hesla a MFA, relácie, aliasy a schránka.',
  'product.console.f3':
    'Statické skupiny a dynamické skupiny podľa pravidiel; roly s oprávneniami.',
  'product.console.f4': 'Privilegovaný prístup (PIM): časovo obmedzená aktivácia so schválením.',
  'product.console.f5':
    'SSO s poskytovateľmi SAML alebo OIDC, s testom pripojenia; zriaďovanie cez SCIM.',
  'product.console.f6': 'Pravidlá podmieneného prístupu a zoznam dôveryhodných zariadení.',
  'product.console.f7':
    'Integrácie: klienti OIDC, SAML a pripojenia tretích strán; náhrada produktov.',
  'product.console.f8': 'Prenos obsahu: migrácia od iných poskytovateľov.',
  'product.console.f9':
    'Editor dokumentov, kanály Rooms, pravidlá Rooms medzi organizáciami a zásady externých žiadostí o podpis.',
  'product.console.f10':
    'Správa: právne blokácie, štítky citlivosti, záznamy GDPR a DSR, moderovanie obsahu a pravidlá hesiel.',
  'product.console.f11': 'Správa prístupov podľa modulov Sytue ERP v celej vašej organizácii.',
  'product.console.f12':
    'Auditný denník s exportom CSV a preposielaním do vášho SIEM; logy služieb.',
  'product.console.f13':
    'Vlastná doména a značka: logo organizácie, akcentová farba a poštová doména.',
  'product.console.f14':
    'Kontrola efektívneho prístupu, postupy pri odchode ľudí (offboarding) a hromadné nástroje pre účty.',
  'product.id.f1':
    'Jednotné prihlásenie (OpenID Connect a OAuth 2.0 s PKCE) pre balík aj vaše aplikácie.',
  'product.id.f2':
    'Prihlásenie odomkne postkvantový šifrovaný trezor v Drive, Mail, Photos, Notepads a Rooms — váš kľúč nikdy neopustí zariadenie v čitateľnej podobe.',
  'product.id.f3': 'Prístupové kľúče (WebAuthn) a MFA cez TOTP s kódmi na obnovenie.',
  'product.id.f4':
    'Prihlásenie e-mailom, globálnym @používateľským menom alebo overeným mobilom a zmena osobnej adresy so zachovaním pôvodnej ako aliasu.',
  'product.id.f5': 'Heslá aplikácií pre IMAP a klientov, ktorí nepodporujú OIDC.',
  'product.id.f6': 'Relácie a zariadenia: odvolajte jednu alebo všetky ostatné.',
  'product.id.f7': 'Federácia SAML s vaším IdP a Sytue ako SAML IdP pre ďalšie aplikácie.',
  'product.id.f8': 'Zriaďovanie SCIM z vášho adresára.',
  'product.id.f9': 'Pozvánky, overenie e-mailu a SMS a obnovenie hesla.',
  'product.id.f10': 'Profil pre iPhone a Mac (.mobileconfig) jedným ťuknutím.',
  'product.id.f11': 'Pravidlá hesiel a prístupu stanovené organizáciou.',
  'product.id.f12':
    'Samoobslužný export dát GDPR, vymazanie účtu s 30-dňovou lehotou na vrátenie, dynamická registrácia klientov (DCR) a štandardné zisťovanie.',
  'product.erp.f1':
    'Dvadsaťštyri modulov a tridsaťšesť modelov v jedinej službe a jedinej databáze.',
  'product.erp.f2':
    'Katalóg modelov sú dáta: každý modul deklaruje svoje polia, stavy a stĺpce zoznamu.',
  'product.erp.f3':
    'Nový modul je jeden súbor JSON — bez DDL, bez migrácie a bez zamykania tabuliek.',
  'product.erp.f4':
    'Jedno API pre všetkých tridsaťšesť modelov a jedno rozhranie s uloženými pohľadmi, tabuľami Kanban, zobrazením kalendára a vlastnými stĺpcami.',
  'product.erp.f5':
    'Podvojné účtovníctvo so sumami v celých centoch; ani jedno číslo v pohyblivej čiarke.',
  'product.erp.f6': 'Vyrovnanosť kontroluje databáza pri potvrdení transakcie, nie kód aplikácie.',
  'product.erp.f7':
    'Uzavreté zápisy sú nemenné: nemožno ich upraviť, zmazať ani do nich pridať riadky, vrátane uzavretia účtovného obdobia.',
  'product.erp.f8':
    'Jeden doklad, jeden zápis: opakovaný pokus ani dve otvorené karty nemôžu zdvojiť výnos.',
  'product.erp.f9':
    'Španielska a európska fakturácia: nezmeniteľné reťazenie VERI*FACTU, e-faktúry Facturae a UBL, dobropisy, generovanie PDF a odosielanie e-mailom.',
  'product.erp.f10':
    'Pohľadávky, záväzky a zostavy: splatnosť pohľadávok, hromadné upomienky, predpoveď cashflow, bankový import Norma 43, hlavná kniha, obratová predvaha, výsledovka a súvaha.',
  'product.erp.f11':
    'Vstavaná pokladnica (POS): katalóg, košík, snímač čiarových kódov, platba v hotovosti aj kartou, zaparkované predaje a uzávierka pokladnice s výpočtom hotovosti.',
  'product.erp.f12':
    'Oprávnenia podľa modulov a akcií, schvaľovacie procesy, externé konektory (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards a voliteľné Sytue AI s potvrdením.',
  'product.erp.f13':
    'Spoločné popisy sú vo všetkých 26 jazykoch a nepreložené pole zabráni spusteniu služby.',
  'product.erp.f14':
    'Výpisy nad indexmi: prvá strana z dvadsiatich tisíc riadkov sa vráti za menej ako milisekundu.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Na stiahnutie — Sytue One pre počítač a mobil',
  'meta.downloads.description':
    'Natívne aplikácie Sytue One pre macOS, Windows, Linux, iOS a Android. Celý balík vo vašom zariadení, s integráciami každého systému.',
  'downloads.overline': 'Aplikácie',
  'downloads.h1': 'Sytue One vo vašom zariadení',
  'downloads.intro':
    'Skutočné aplikácie pre počítač a mobil: nainštalujú sa, fungujú na 100 % offline bez nutnosti účtu (pripojenie k Sytue je voliteľné, so sprievodcom nahratia miestnych dát), upozorňujú cez váš systém a otvárajú súbory priamo z vášho počítača.',
  'downloads.desktop.title': 'Počítač',
  'downloads.desktop.body':
    'Natívne aplikácie vykresľované priamo vašou grafickou kartou — bez vstavaného prehliadača, rýchly štart, podpísané automatické aktualizácie, interaktívne systémové widgety a plné používanie offline.',
  'downloads.apps.title': 'Len to, čo potrebujete',
  'downloads.apps.body':
    'Sytue One pokryje celý pracovný deň. Ak chcete len disk, Sytue Drive sa nainštaluje samostatne.',
  'downloads.includes': 'Obsahuje:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Natívne aplikácie pre iOS a Android s režimom offline, interaktívnymi widgetmi na domovskej obrazovke, systémovými upozorneniami, podporou Apple Pencil a S Pen a adaptívnym rozložením pre tablety a skladacie telefóny.',
  'downloads.selfhost.title': 'Má vaša organizácia vlastnú doménu?',
  'downloads.selfhost.body':
    'Natívne aplikácie sa pripájajú k sytue.eu. Ak má vaša organizácia vlastnú inštaláciu, prihláste sa v prehliadači na jej doméne: balík funguje na webe rovnako.',
  'downloads.yourSystem': 'Váš systém',
  'downloads.signInToGet': 'Prihláste sa na stiahnutie',
  'downloads.direct': 'Stiahnuť {format}',
  'downloads.checksums': 'Overiť kontrolné súčty SHA-256',
  'downloads.store': 'Zobraziť v {format}',
  'downloads.soon': 'Čoskoro v {format}',
  'downloads.browser.text':
    'Uprednostňujete prehliadač? Celý balík funguje na webe rovnako, bez inštalácie:',
  'downloads.browser.link': 'otvoriť Sytue One',
  'platform.macos.req': 'macOS 11 alebo novší · Apple Silicon a Intel',
  'platform.windows.req': 'Windows 10 alebo novší · 64-bitový',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bitový (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bitový',
  'platform.ios.req': 'iOS 14 alebo novší',
  'platform.android.req': 'Android 6.0 alebo novší',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Každá aplikácia balíka je naša vlastná služba postavená na otvorených, zverejnených protokoloch.',
  'footer.products': 'Produkty',
  'footer.resources': 'Zdroje',
  'footer.legal': 'Právne informácie',
  'footer.suite': 'Balík',
  'footer.downloads': 'Stiahnuť aplikácie',
  'footer.sales': 'Kontaktovať obchod',
  'footer.privacy': 'Súkromie a GDPR',
  'footer.accessibility': 'Prístupnosť',
  'footer.openSource': 'Otvorený zdrojový kód',
  'footer.legalNotice': 'Právne upozornenie',
  'footer.terms': 'Podmienky',
  'footer.copyright':
    '© {year} Sytue · Dáta hostované v EÚ (Scaleway fr-par / nl-ams · vlastná zóna v Madride).',
  'footer.privacyNotice':
    'Vaše údaje nepredávame ani ich neposkytujeme tretím stranám. Nepoužívame ich na profilovanie, reklamu ani na trénovanie či zlepšovanie našich služieb alebo služieb kohokoľvek iného. Sú šifrované pri prenose aj uložení a našu európsku infraštruktúru opúšťajú len vtedy, keď je to nevyhnutné na fakturáciu, na upozornenia pri zatvorenej aplikácii (služba push vidí len vaše zariadenie a čas, nikdy obsah) a v integráciách, ktoré zapnete, kde vás tretia strana požiada o súhlas s údajmi, ktoré použije.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Stránka sa nenašla — Sytue One',
  'notFound.overline': 'Chyba 404',
  'notFound.title': 'Túto stránku sa nepodarilo nájsť',
  'notFound.body': 'Odkaz sa mohol zmeniť. Vráťte sa na úvod alebo preskúmajte balík.',
  'notFound.home': 'Späť na úvod',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Právne upozornenie — Sytue One',
  'meta.legal.description':
    'Identifikačné údaje prevádzkovateľa www.sytue.eu a služby Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Právne upozornenie',
  'aviso.intro':
    'V súlade s článkom 10 španielskeho zákona 34/2002 z 11. júla o službách informačnej spoločnosti a elektronickom obchode (LSSI) uvádzame identifikačné údaje prevádzkovateľa tohto webu a služby Sytue One.',
  'aviso.review.body':
    'Registrové údaje v tomto upozornení boli overené v obchodnom registri. Zvyšok textu prechádza právnou revíziou a jeho znenie sa môže zmeniť bez toho, aby sa zmenilo to, čo opisuje.',
  'aviso.owner.title': 'Prevádzkovateľ',
  'aviso.owner.name': 'Obchodné meno',
  'aviso.owner.form': 'Právna forma',
  'aviso.owner.formValue':
    'Jednočlenná spoločnosť s ručením obmedzeným (sociedad limitada unipersonal) podľa španielskeho práva',
  'aviso.owner.nif': 'Daňové identifikačné číslo (NIF)',
  'aviso.owner.address': 'Sídlo',
  'aviso.owner.registry': 'Zápis v registri',
  'aviso.owner.registryValue':
    'Obchodný register v Madride (Registro Mercantil de Madrid), oddiel 8, list M-887153, zápis 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Web',
  'aviso.scope.title': 'Účel',
  'aviso.scope.body':
    'Tento web predstavuje balík Sytue One a sprístupňuje jeho aplikácie. Používanie služby sa riadi Podmienkami služby a spracúvanie osobných údajov Zásadami ochrany súkromia; na oba dokumenty odkazuje päta každej stránky.',
  'aviso.ip.title': 'Duševné a priemyselné vlastníctvo',
  'aviso.ip.body':
    'Obsah tohto webu (texty, dizajn, kód a ochranné známky a logá Sytue a Sytue One) patrí spoločnosti Sytue Projects, S.L. alebo sa používa na základe licencie. Názvy produktov tretích strán uvedené ako odkazy na kompatibilitu sú ochrannými známkami ich vlastníkov.',
  'aviso.liability.title': 'Zodpovednosť',
  'aviso.liability.body':
    'Spoločnosť Sytue Projects, S.L. sa usiluje o to, aby bol tento web dostupný a aktuálny, bez záruky, že nedôjde k výpadkom či chybám. Nezodpovedá za obsah webov tretích strán, na ktoré odkazuje.',
  'aviso.law.title': 'Rozhodné právo',
  'aviso.law.body':
    'Toto upozornenie sa riadi španielskym právom. Spotrebiteľom zostávajú práva a príslušnosť súdov, ktoré im priznáva právo krajiny ich bydliska v Európskej únii.',
  'aviso.updated': 'Posledná aktualizácia: september 2026.',
  'meta.accessibility.title': 'Vyhlásenie o prístupnosti — Sytue One',
  'meta.accessibility.description':
    'Aké prístupné sú balík Sytue One a tento web, čo meriame, čo ešte nestačí a ako nám dať vedieť.',
  'a11y.title': 'Vyhlásenie o prístupnosti',
  'a11y.intro':
    'Sytue chce, aby Sytue One a tento web mohol používať každý, bez ohľadu na asistenčné technológie. Toto vyhlásenie sa vzťahuje na www.sytue.eu a webové aplikácie balíka.',
  'a11y.standard.title': 'Štandard, podľa ktorého pracujeme',
  'a11y.standard.body':
    'Navrhujeme a vyvíjame podľa WCAG 2.1 na úrovni AA, na ktorú odkazujú európska norma EN 301 549 a európsky akt o prístupnosti (smernica (EÚ) 2019/882).',
  'a11y.status.title': 'Stav súladu',
  'a11y.status.body':
    'Čiastočný súlad: väčšina balíka štandard spĺňa a nižšie uvedené časti ho zatiaľ nespĺňajú úplne. Nezávislý audit zatiaľ nebol zadaný.',
  'a11y.measures.title': 'Čo pre to robíme',
  'a11y.measures.design':
    'Jeden dizajnový systém pre celý balík: farby textu s overeným kontrastom, viditeľné zameranie na každom ovládacom prvku a ovládanie ponúk, dialógov a zoznamov klávesnicou.',
  'a11y.measures.ci':
    'Automatické audity prístupnosti (Lighthouse) bežia v integračnej pipeline pri každej zmene verejného webu.',
  'a11y.measures.system':
    'Rozhranie rešpektuje nastavenia systému: tmavý alebo svetlý motív, obmedzený pohyb a veľkosť textu, bez pevných veľkostí v pixeloch vo formulárových poliach.',
  'a11y.measures.text':
    'Každý obrázok, ikona aj prázdny stav má textovú alternatívu a každá stránka deklaruje svoj jazyk, aby ho čítačky obrazovky vyslovovali správne.',
  'a11y.limits.title': 'Známe obmedzenia',
  'a11y.limits.body':
    'Mriežka tabuliek, plátno snímok a anotácie PDF sú zložité editory, ktoré si ešte vyžadujú prácu, aby boli úplne ovládateľné klávesnicou a čítačkou obrazovky. Dokumenty a súbory, ktoré ľudia nahrajú, sa zobrazujú tak, ako sú, a neupravujeme ich.',
  'a11y.feedback.title': 'Dajte nám vedieť, čo nefunguje',
  'a11y.feedback.body':
    'Ak je pre vás niečo v balíku alebo na tomto webe ťažko použiteľné alebo nepoužiteľné, napíšte nám; preveríme to a ozveme sa:',
  'a11y.enforcement.title': 'Ak odpoveď nestačí',
  'a11y.enforcement.body':
    'Ak po nahlásení prekážky naša odpoveď nebude uspokojivá, môžete sa obrátiť na orgán zodpovedný za prístupnosť vo vašej krajine podľa európskeho aktu o prístupnosti.',
  'a11y.updated':
    'Toto vyhlásenie vzniklo v septembri 2026 a reviduje sa, keď sa balík podstatne zmení.',
  'meta.openSource.title': 'Otvorený zdrojový kód — Sytue One',
  'meta.openSource.description':
    'Sytue stavia takmer všetko od nuly, ale znovu nevymýšľa to, čo už dobre funguje. Open source projekty, na ktorých balík stavia.',
  'oss.title': 'Otvorený zdrojový kód',
  'oss.intro':
    'Sytue stavia takmer všetko od nuly: poštu, editory, kalendár. Ale znovu nevymýšľa to, čo už dobre funguje. Toto sú open source projekty, na ktorých stavajú niektoré časti balíka.',
  'oss.livekit.body': 'Zvuk a video v reálnom čase pre hovory v Sytue Rooms bežia na LiveKit.',
  'oss.postgres.body':
    'Každá služba balíka ukladá svoje dáta do PostgreSQL, jedna databáza na organizáciu.',
  'meta.privacy.title': 'Súkromie a GDPR — Sytue One',
  'meta.privacy.description':
    'Ako Sytue One spracúva osobné údaje: prevádzkovateľ, údaje, právne základy, uchovávanie, sprostredkovatelia, bezpečnosť, medzinárodné prenosy a vaše práva podľa GDPR.',
  'legal.overline': 'Právne informácie',
  'legal.updated': 'Posledná aktualizácia: júl 2026.',
  'legal.review.title': 'Prechádza právnou revíziou.',
  'privacy.title': 'Súkromie a GDPR',
  'privacy.review.body':
    'Tieto zásady presne opisujú, ako údaje spracúvame dnes. Konkrétne lehoty uchovávania doplní konečná verzia, ktorú zreviduje náš právny tím.',
  'privacy.controller.title': 'Prevádzkovateľ údajov',
  'privacy.controller.body':
    'Sytue Projects, S.L. (španielske DIČ B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španielsko; zapísaná v obchodnom registri v Madride, oddiel 8, list M-887153) je ako poskytovateľ balíka Sytue One prevádzkovateľom údajov účtov a organizácií služby. Kontakt pre ochranu údajov:',
  'privacy.data.title': 'Aké údaje spracúvame',
  'privacy.data.account.label': 'Údaje o účte:',
  'privacy.data.account.body':
    'meno, e-mailová adresa a organizácia, spravované službou Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Obsah vašej organizácie:',
  'privacy.data.content.body':
    'pošta, súbory, dokumenty, kalendár a správy, ktoré vaša organizácia v balíku hostuje. Tento obsah patrí vašej organizácii.',
  'privacy.data.technical.label': 'Technické prevádzkové údaje:',
  'privacy.data.technical.body':
    'prístupové logy a údaje o pripojení potrebné na zabezpečenie, predchádzanie zneužitiu a prevádzku služby.',
  'privacy.data.note':
    'Údaje nepredávame ani ich nepoužívame na reklamu. Infraštruktúra a úložiská spravované spoločnosťou Sytue sa nachádzajú v Európskej únii (Scaleway, regióny fr-par a nl-ams a vlastná infraštruktúra v Madride), so šifrovaním pri prenose (TLS 1.3) aj pri uložení. Pripojenia k externým službám odosielajú vami schválené údaje ich poskytovateľovi podľa jeho umiestnenia a podmienok.',
  'privacy.basis.title': 'Právny základ',
  'privacy.basis.body':
    'Spracúvanie sa opiera o právne základy podľa článku 6 GDPR: plnenie zmluvy o poskytovaní služby s vašou organizáciou, náš oprávnený záujem na bezpečnosti a predchádzaní zneužitiu, plnenie zákonných povinností a tam, kde sa o to výslovne žiada, váš súhlas. Podrobnosti podľa jednotlivých základov a spracovateľských činností budú súčasťou konečného textu.',
  'privacy.retention.title': 'Uchovávanie',
  'privacy.retention.body':
    'Údaje o účte a obsah uchovávame, kým má vaša organizácia službu aktívnu. Po zrušení účtu alebo organizácie sa údaje v primeranej lehote vymažú alebo anonymizujú, okrem toho, čo musíme uchovávať podľa zákona (napríklad fakturácia). Technické prevádzkové logy sa pravidelne mažú. Konkrétne lehoty podľa kategórií uvedie konečná verzia. Nahlásenia obsahu uchovávame, kým sú otvorené, a mažeme ich dvanásť mesiacov po ich vybavení.',
  'privacy.processors.title': 'Sprostredkovatelia a ďalší sprostredkovatelia',
  'privacy.processors.body':
    'Poskytovateľom našej infraštruktúry je Scaleway (regióny fr-par a nl-ams), ktorý koná ako sprostredkovateľ a pôsobí výhradne v Európskej únii; okrem toho prevádzkujeme vlastnú zónu v Madride (Španielsko) vo vlastných priestoroch. Na platby predplatného využívame Mollie B.V. (Holandsko), ktorá spracúva iba údaje potrebné na platbu. Nevyužívame žiadnych ďalších sprostredkovateľov mimo EHP. Zoznam ďalších sprostredkovateľov bude zverejnený a aktualizovaný, s predchádzajúcim oznámením každého doplnenia.',
  'privacy.security.title': 'Bezpečnosť',
  'privacy.security.body':
    'Uplatňujeme technické a organizačné opatrenia v súlade s GDPR: šifrovanie pri prenose (TLS 1.3) aj v pokoji, oddelenie organizácií (multi-tenant so zabezpečením na úrovni riadkov), silné overovanie (MFA/WebAuthn), zaznamenávanie prístupov a minimálne oprávnenia. Žiadny systém nie je neomylný: ak by sa vás porušenie ochrany týkalo, oznámime vám to v lehotách stanovených nariadením.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Používame iba technické cookies potrebné na jednotné prihlásenie a zabezpečenie relácie. Nepoužívame reklamné ani sledovacie cookies tretích strán, takže nie je potrebná žiadna súhlasová lišta pre sledovanie.',
  'privacy.transfers.title': 'Medzinárodné prenosy',
  'privacy.transfers.body':
    'Spracúvanie a hosťovanie spravované spoločnosťou Sytue prebieha v regiónoch Európskej únie. Externé pripojenia povolené používateľom odosielajú schválené údaje ich poskytovateľovi; ich umiestnenie závisí od poskytovateľa a jeho konfigurácie. Upozornenia odoslané pri zatvorenej aplikácii alebo prehliadači môžu tiež využívať externé služby. Služba push zariadenia (Google, Mozilla alebo Apple, podľa prehliadača či telefónu) vidí anonymný identifikátor vášho zariadenia a čas každého upozornenia — nikdy obsah, ktorý putuje koncovo šifrovaný a v iOS sa odosiela prázdny. Upozornenia môžete vypnúť a potom neodchádza ani to.',
  'privacy.rights.title': 'Vaše práva',
  'privacy.rights.body1':
    'GDPR vám priznáva právo na prístup, opravu, vymazanie, námietku, obmedzenie spracúvania a prenosnosť. Uplatniť ich môžete na adrese',
  'privacy.rights.body2':
    '; odpovedáme v lehotách stanovených nariadením. Máte tiež právo podať sťažnosť',
  'privacy.rights.authority': 'dozornému orgánu',
  'privacy.dpo.title': 'Zodpovedná osoba (DPO)',
  'privacy.dpo.body':
    'S akoukoľvek otázkou o ochrane osobných údajov alebo na kontakt so zodpovednou osobou:',
  'privacy.minors.title': 'Neplnoletí',
  'privacy.minors.body':
    'Sytue One je služba pre organizácie a profesionálne použitie; nie je určená neplnoletým a údaje neplnoletých vedome nezhromažďujeme.',
  'privacy.changes.title': 'Zmeny týchto zásad',
  'privacy.changes.body':
    'Ak tieto zásady aktualizujeme, zmeníme dátum „poslednej aktualizácie“ a pri podstatných zmenách vás budeme informovať prostredníctvom kanálov služby ešte pred ich účinnosťou.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Podmienky služby — Sytue One',
  'meta.terms.description':
    'Podmienky služby Sytue One: poskytovateľ, rozsah, účty a organizácie, prijateľné používanie, dostupnosť, vaše dáta, duševné vlastníctvo a rozhodné právo.',
  'terms.title': 'Podmienky služby',
  'terms.review.body':
    'Tieto podmienky opisujú službu a jej používanie presne tak, ako dnes funguje. Konkrétne zmluvné dojednania (úroveň služieb, zodpovednosť a príslušnosť súdov) doplní konečná verzia, ktorú zreviduje náš právny tím.',
  'terms.provider.title': 'Kto službu poskytuje',
  'terms.provider.body':
    'Sytue One poskytuje Sytue Projects, S.L. (španielske DIČ B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španielsko; zapísaná v obchodnom registri v Madride, oddiel 8, list M-887153) z infraštruktúry umiestnenej výhradne v Európskej únii (Scaleway, regióny fr-par a nl-ams, a vlastná zóna v Madride); služba sa riadi právom EÚ.',
  'terms.scope.title': 'Rozsah služby',
  'terms.scope.body':
    'Sytue One je balík na produktivitu organizácií: identita (Sytue ID), pošta, súbory, dokumenty, kalendár, kontakty a správy s videohovormi. Služba sa dojednáva pre každú organizáciu.',
  'terms.accounts.title': 'Účty a organizácie',
  'terms.accounts.body':
    'Každá organizácia spravuje svoje účty, skupiny a oprávnenia prostredníctvom Sytue ID (SSO + MFA). Správa organizácie zodpovedá za pridávanie a odoberanie účtov a za spôsob, akým sa služba v rámci týchto účtov používa.',
  'terms.use.title': 'Prijateľné používanie',
  'terms.use.body':
    'Zaväzujete sa používať službu v súlade so zákonom a nepoužívať ju na nezákonnú činnosť, spam, šírenie malvéru, porušovanie práv tretích strán ani na žiadne použitie, ktoré ohrozuje bezpečnosť alebo dostupnosť služby pre iné organizácie.',
  'terms.availability.title': 'Dostupnosť a podpora',
  'terms.availability.body1':
    'Usilujeme sa o vysokú dostupnosť a priebežne vykonávame údržbu a vylepšenia. Konkrétne záväzky úrovne služieb (SLA), ak sa na váš plán vzťahujú, sú uvedené v zmluve o poskytovaní služby. Podpora prebieha prostredníctvom',
  'terms.data.title': 'Vaše dáta',
  'terms.data.body1':
    'Obsah, ktorý vaša organizácia v balíku hostuje, patrí vašej organizácii. Balík stojí na otvorených štandardoch (OIDC, JMAP, CalDAV, CardDAV, WebDAV), takže vaše dáta zostávajú prenosné a môžete si ich vziať so sebou. Spracúvanie osobných údajov opisuje stránka',
  'terms.ip.title': 'Duševné vlastníctvo',
  'terms.ip.body':
    'Softvér Sytue One je vlastné dielo spoločnosti Sytue a je chránený príslušnými právami duševného vlastníctva. Vlastníctvo obsahu, ktorý vaša organizácia v balíku hostuje, zostáva vám; spracúvame ho iba na účely poskytovania služby.',
  'terms.liability.title': 'Zodpovednosť',
  'terms.liability.body':
    'Vynakladáme maximálne úsilie na spoľahlivú a bezpečnú službu. Príslušné záruky a obmedzenia zodpovednosti sú uvedené v zmluve o poskytovaní služby; nič v týchto podmienkach nevylučuje zodpovednosť, ktorej vylúčenie zákon nepripúšťa.',
  'terms.contact.title': 'Dojednanie a kontakt',
  'terms.contact.body1':
    'Ohľadom zmluvných podmienok, ceny pre organizáciu alebo akejkoľvek otázky k službe píšte na',
  'terms.changes.title': 'Zmeny',
  'terms.changes.body':
    'Tieto podmienky môžeme aktualizovať, aby odrážali zmeny služby alebo právnych predpisov. Pri podstatných zmenách vás budeme informovať prostredníctvom kanálov služby ešte pred ich účinnosťou a aktualizujeme dátum „poslednej aktualizácie“.',
  'terms.law.title': 'Rozhodné právo',
  'terms.law.body':
    'Služba sa riadi právom Európskej únie a právom krajiny poskytovateľa. Konkrétnu príslušnosť súdov na riešenie sporov stanoví konečný text. Bez ohľadu na to vám zostáva právo podať sťažnosť dozornému orgánu pre ochranu osobných údajov.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suverénny európsky balík na produktivitu. Identita, pošta, súbory, dokumenty, kalendár, chat, videohovory a PaaS, 100 % v EÚ.',
  'seo.org.slogan': 'Vaša produktivita, suverénna a európska.',
  'seo.website.alternateName': 'Sytue One — Európsky kancelársky balík',
  'seo.office.appName': 'Sytue One — Európsky kancelársky balík',
  'seo.software.description':
    'Suverénny európsky balík na produktivitu: pošta (JMAP), súbory (WebDAV), spoločné dokumenty, kalendár (CalDAV), kontakty (CardDAV), chat, videohovory a PaaS. SSO so Sytue ID.',
  'seo.software.keywords':
    'európsky office, európsky kancelársky balík, textový editor, tabuľky, prezentácie, PDF editor, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Jednotné prihlásenie (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Pošta, súbory, dokumenty, kalendár, kontakty, chat a videohovory',
  'seo.software.f3': 'Platforma na nasadenie a spravované dáta',
  'seo.software.f4': 'Dáta 100 % v EÚ (Scaleway)',
  'seo.offer.description': 'Skúšobná verzia zadarmo, bez platobnej karty.',
  'seo.downloads.description':
    'Natívne aplikácie balíka Sytue One pre počítač (macOS, Windows, Linux) a mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Zadarmo',
  'home.pricing.personal.freeStorage': '5 GB pre jednu osobu',
  'home.pricing.personal.freeBody':
    'Pošta, súbory, fotky, dokumenty, kalendár, kontakty, poznámky a miestnosti. Bez platobnej karty a bez časového obmedzenia.',
  'home.pricing.personal.note':
    'Vašou organizáciou je váš e-mail: bez správy organizácie, ERP ani Dashboards, a všetko ostatné vrátane Sytue Admin pre vaše integrácie a migrácie.',
  'home.pricing.personal.cta': 'Vytvoriť bezplatný účet',
  'grid.orgOnly': 'Len pre organizácie',
  'grid.enDesarrollo': 'Vo vývoji',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na používateľa',
  'home.pricing.paidBody':
    'Pre organizácie aj pre jednotlivca. Celý balík, so Sytue ERP, Sytue Dashboards a Sytue Admin na riadenie vašej organizácie.',
  'home.pricing.thirdParty':
    'Každý plán umožňuje pripojiť vlastné úložisko: Google Drive, Microsoft OneDrive, bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), server WebDAV ako Nextcloud alebo Internxt, alebo váš NAS vo vlastných priestoroch — bez otvorených portov, cez tunel Sytue. Zálohy a obnova dát uložených v pripojených úložiskách sú zodpovednosťou zákazníka (vás) a spoločnosť Sytue® je zbavená akejkoľvek zodpovednosti za stratu dát v úložiskách pripojených k Sytue®.',
  'home.pricing.soon': 'Už čoskoro',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na používateľa',
  'home.pricing.enterprise.support': 'S prémiovou podporou.',
  'home.pricing.education': 'Vzdelávacie inštitúcie: zľava 50 % na Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Európsky kancelársky balík',
  'home.office.title': 'Európsky kancelársky balík napísaný od základov',
  'home.office.body':
    'Docus, Calcus, Diapos a CertiPDF bežia na vlastnom kancelárskom jadre Sytue — bez cudzích jadier — s priamou podporou DOCX, XLSX, PPTX, ODF a PDF v prehliadači aj natívnych aplikáciách.',
  'home.office.cta': 'Preskúmať európsky kancelársky balík Sytue',
  'productPage.officeSuite.title': 'Súčasť európskeho kancelárskeho balíka Sytue',
  'productPage.officeSuite.body':
    'Dokumenty, tabuľky, prezentácie a PDF zdieľajú rovnaké európske jadro, úložisko Drive a úpravy v reálnom čase.',
  'productPage.officeSuite.link': 'Zobraziť celý európsky kancelársky balík',
  'meta.office.title': 'Európsky kancelársky balík — Sytue One (100 % v EÚ)',
  'meta.office.description':
    'Sytue One je suverénny európsky kancelársky balík v EÚ: dokumenty, tabuľky, prezentácie, PDF, e-mail a Drive. Kompatibilný s Wordom, Excelom, PowerPointom a ODF.',
  'office.overline': 'Európsky kancelársky balík',
  'office.h1': 'Európsky kancelársky balík vytvorený od základov v EÚ',
  'office.intro':
    'Dokumenty, tabuľky, prezentácie a PDF v jednom suverénnom európskom kancelárskom balíku prepojenom s e-mailom, súbormi v cloude, kalendárom a videohovormi. Otvárajte a ukladajte súbory Word, Excel, PowerPoint a OpenDocument v prehliadači alebo v natívnych aplikáciách.',
  'office.note':
    'Bezplatný osobný plán (5 GB, bez karty). Vlastné jadro. Infraštruktúra 100 % v EÚ.',
  'office.apps.title': 'Štyri kancelárske editory a kompletné pracovisko',
  'office.apps.subtitle':
    'Každý editor je napísaný od základov v Sytue a ukladá automaticky na európsky Drive s históriou verzií a úpravami v reálnom čase.',
  'office.apps.docs.summary':
    'Textový editor so štýlmi, tabuľkami, odkazmi, hromadnou korešpondenciou, sledovaním zmien a exportom do DOCX, ODT a PDF.',
  'office.apps.sheets.summary':
    'Tabuľkový procesor so vzorcami, kontingenčnými tabuľkami, grafmi, Riešiteľom, makrami a plnou kompatibilitou s XLSX, ODS a PDF.',
  'office.apps.slides.summary':
    'Prezentácie s motívmi organizácie, prvkami SmartArt, zobrazením prezentujúceho a exportom do PPTX, ODP a PDF.',
  'office.apps.pdf.summary':
    'Natívny prehliadač a editor PDF: poznámky, formuláre, podpisy, trvalé začiernenie a správa strán.',
  'office.connected.title': 'Zvyšok kancelárie integrovaný od začiatku',
  'office.compat.title': 'Otvorené formáty a skutočná kompatibilita',
  'office.compat.subtitle':
    'Pracujte plynule so súbormi Microsoft Office a OpenDocument bez kompromisov v európskej suverenite dát a otvorených štandardoch.',
  'office.compat.colApp': 'Aplikácia',
  'office.compat.colRole': 'Kancelárska funkcia',
  'office.compat.colFormats': 'Kompatibilné formáty a štandardy',
  'office.compat.docsRole': 'Textové dokumenty',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Tabuľky',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentácie',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Dokumenty PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formuláre, poznámky, podpisy, začiernenie',
  'office.compat.suiteRole': 'E-mail, súbory, kalendár a kontakty',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrácia z Microsoft 365 a Google Workspace',
  'office.pillars.title': 'Prečo zvoliť Sytue ako európsky kancelársky balík',
  'office.pillars.engine.title': 'Vlastné európske kancelárske jadro',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos a CertiPDF sú pôvodný softvér napísaný od nuly v EÚ spoločnosťou Sytue Projects, S.L. — nie preznačený fork cudzieho jadra.',
  'office.pillars.eu.title': '100 % prevádzkované v Európskej únii',
  'office.pillars.eu.body':
    'Všetky údaje zostávajú v európskych regiónoch Scaleway (Paríž a Amsterdam) a v našej on-premise zóne v Madride podľa GDPR, bez subdodávateľov mimo EHP a bez reklamných profilov.',
  'office.pillars.native.title': 'Web aj skutočné natívne aplikácie',
  'office.pillars.native.body':
    'Pracujte v akomkoľvek prehliadači alebo nainštalujte natívne aplikácie pre Windows, macOS, Ubuntu a Linux a mobilné aplikácie pre iOS a Android.',
  'office.pillars.migration.title': 'Asistovaná migrácia a vlastné úložisko',
  'office.pillars.migration.body':
    'Preneste e-maily, súbory, kalendáre a kontakty z Microsoft 365 alebo Google Workspace, prípadne pripojte Google Drive, Microsoft OneDrive, Nextcloud, S3 alebo lokálny NAS.',
  'office.faq.title': 'Časté otázky k európskemu kancelárskemu balíku Sytue',
  'office.faq.q1': 'Čo zahŕňa európsky kancelársky balík Sytue One?',
  'office.faq.a1':
    'Sytue One spája štyri vlastné editory — Sytue Docus, Sytue Calcus, Sytue Diapos a Sytue CertiPDF — spolu so Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms a Sytue ID pod jedným prihlásením.',
  'office.faq.q2': 'Je kompatibilný s Microsoft Office (Word, Excel, PowerPoint) a OpenDocument?',
  'office.faq.a2':
    'Áno. Docus, Calcus a Diapos otvárajú, upravujú a exportujú formáty Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) aj PDF. CertiPDF pracuje natívne so štandardom PDF ISO 32000.',
  'office.faq.q3': 'Je tento európsky kancelársky balík zadarmo, alebo koľko stojí?',
  'office.faq.a3':
    'K dispozícii je trvalo bezplatný plán pre jednu osobu s 5 GB úložiska bez karty a bez časového obmedzenia. Pre organizácie stojí Pro 5 € na osobu mesačne (200 GB, 50 % zľava pre školy) a Enterprise 25 € na osobu mesačne (1 TB), bez DPH.',
  'office.faq.q4': 'Čím sa kancelárske jadro Sytue líši od iných európskych balíkov?',
  'office.faq.a4':
    'Sytue neprebaľuje ani neforkuje cudzie kancelárske jadrá. Každý editor — Docus, Calcus, Diapos a CertiPDF — a každá služba sú pôvodný európsky softvér na otvorených protokoloch.',
  'office.faq.q5': 'Kde sú uložené dokumenty a ako je zabezpečený súlad s GDPR?',
  'office.faq.a5':
    'Všetka spravovaná infraštruktúra beží výlučne v EÚ: regióny Scaleway v Paríži (fr-par) a Amsterdame (nl-ams) plus zóna on-premise v Madride. Údaje sú šifrované pri prenose (TLS 1.3) aj v pokoji a nikdy sa nepredávajú ani nepoužívajú na reklamu či trénovanie AI.',
  'office.faq.q6': 'Funguje v prehliadači aj ako desktopová aplikácia pre Windows, macOS a Linux?',
  'office.faq.a6':
    'Áno. Celý balík funguje v moderných prehliadačoch s úpravami v reálnom čase a ponúka natívne inštalátory pre Windows, macOS, Ubuntu/Debian a Linux, ako aj aplikácie pre iOS a Android.',
  'office.faq.q7': 'Ako môže organizácia prejsť z Microsoft 365 alebo Google Workspace?',
  'office.faq.a7':
    'Sytue Admin obsahuje nástroje na migráciu e-mailov, súborov, kalendárov a kontaktov z Microsoft 365 alebo Google Workspace a každý plán umožňuje pripojiť aj Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 alebo lokálny NAS.',
};
