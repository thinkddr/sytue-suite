/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const cs: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Přejít na obsah',
  'nav.office': 'Kancelář',
  'nav.breadcrumb': 'Drobečková navigace',
  'nav.products': 'Produkty',
  'nav.sovereignty': 'Suverenita',
  'nav.standards': 'Otevřené standardy',
  'nav.pricing': 'Ceny',
  'footer.office': 'Evropská kancelář',
  'footer.pricing': 'Ceny',
  'home.pricing.title': 'Tři tarify, celá sada',
  'home.pricing.body':
    'Ve všech třech stejné produkty: mění se jen úložiště na uživatele. Žádné osekané edice.',
  'home.pricing.tax': 'bez DPH',
  'home.pricing.per': '/Uživatel/Měsíc',
  'home.pricing.cta': 'Kontaktovat obchod',
  'home.pricing.commitment.title': 'Závazek na celý život',
  'home.pricing.commitment.body':
    'Cena za uživatele se každé čtyři roky zvýší o 0,50 € a nic víc: po celý život. Víte to od prvního dne a nemění se to.',
  'home.pricing.included.title': 'Jediná edice',
  'home.pricing.included.body':
    'Žádné tarify podle funkcí, žádné úrovně, žádné osekané edice: celá sada je v ceně za uživatele, se stejnými funkcemi pro všechny.',
  'home.pricing.metered.title': 'Co se účtuje zvlášť',
  'home.pricing.metered.body': 'Dodatečné úložiště: podle spotřeby nebo v blocích.',
  'home.pricing.storage.title': 'Úložiště je sdílené',
  'home.pricing.storage.body':
    'Kvóta každé osoby se přičítá ke kvótě organizace: nevyužitá kapacita jedné osoby připadne ostatním. Kvótu na uživatele lze navíc upravit v rámci organizace.',
  'home.pricing.more': 'Ceny podrobně, s kalkulačkou',
  'meta.pricing.title': 'Ceny — Sytue One',
  'meta.pricing.description':
    'Tři plány s celou sadou, s cenou za uživatele a měsíc. Spočítejte si, kolik bude Sytue One stát vaši organizaci.',
  'pricing.calc.title': 'Kolik by to stálo?',
  'pricing.calc.body': 'Vyberte plán a počet lidí, kteří ho budou používat.',
  'pricing.calc.plan': 'Plán',
  'pricing.calc.seats': 'Počet uživatelů',
  'pricing.calc.seatsHelp': 'Jeden uživatel za každou osobu s vlastním účtem.',
  'pricing.calc.education': 'Vzdělávací instituce',
  'pricing.calc.perUser': 'Za uživatele a měsíc',
  'pricing.calc.total': 'Celkem za měsíc',
  'nav.downloads': 'Ke stažení',
  'nav.aria': 'Navigace webu',
  'nav.ariaMobile': 'Mobilní navigace',
  'nav.home': 'Sytue One — Úvod',
  'nav.openMenu': 'Otevřít nabídku',
  'nav.closeMenu': 'Zavřít nabídku',
  'theme.toLight': 'Přepnout na světlý režim',
  'theme.toDark': 'Přepnout na tmavý režim',
  'lang.label': 'Jazyk',
  'cta.start': 'Začít zdarma',
  'cta.signIn': 'Přihlásit se',
  'cta.seeSuite': 'Prohlédnout sadu',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suverénní evropská sada pro produktivitu',
  'meta.home.description':
    'Sytue One: suverénní evropská sada pro produktivitu. Identita, pošta, soubory, dokumenty, kalendář a chat, 100% v EU a postavené na otevřených standardech.',
  'home.hero.lead': 'Vaše produktivita,',
  'home.hero.accent': 'suverénní a evropská',
  'home.hero.subtitle':
    'Pošta, soubory, dokumenty, kalendář, chat a videohovory — propojené v jedné aplikaci a hostované výhradně v EU.',
  'home.hero.note': 'Bez platební karty. Data ve Scaleway (EU). Asistovaná migrace.',
  'home.privacy.title': 'Vaše práce je vaše. Vaše soukromí také.',
  'home.privacy.body': 'Vaše údaje neprodáváme ani je nepoužíváme k vytváření reklamních profilů.',
  'home.privacy.anonymity':
    'Sytue Analytics chrání vaše soukromí pomocí souhrnných statistik, bez sledovacích cookies a s pseudonymními identifikátory návštěvníků, které se každý den mění a jsou pro každý web samostatné.',
  'home.privacy.account':
    'K používání sady potřebujeme údaje o účtu a záznamy o přístupu, abychom mohli službu poskytovat a udržovat ji bezpečnou.',
  'home.privacy.link': 'Jak chráníme vaše soukromí',
  'home.stats.aria': 'Evropská přítomnost',
  'home.stats.regions': 'Regiony EU (fr-par · nl-ams · vlastní zóna v Madridu)',
  'home.stats.apps': 'Aplikace za jedinou identitou',
  'home.stats.standards': 'Otevřené standardy: OIDC, JMAP, CalDAV, CardDAV a WebDAV',
  'home.products.title': 'Jedna sada, jeden zážitek',
  'home.products.subtitle':
    'Všechny produkty sdílejí stejný design, identitu a rozhraní. Vypadají a chovají se jako jediná aplikace.',
  'home.integration.title': 'Integrace, jaká má sada být',
  'home.integration.subtitle':
    'Jedna registrace otevře vše. Automatické zřizování (SCIM) ze Sytue ID.',
  'home.integration.sso.title': 'Jednotné přihlášení',
  'home.integration.sso.body': 'Jedna identita (Sytue ID) pro celou sadu. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Společné rozhraní',
  'home.integration.shell.body':
    'Horní lišta, přepínač aplikací, vyhledávání a globální oznámení v každém produktu.',
  'home.integration.cross.title': 'Akce napříč aplikacemi',
  'home.integration.cross.body':
    'Přiložte soubor z Drive v Mail, udělejte z e-mailu událost v Calendar a sdílejte ji v Rooms bez přerušení práce.',
  'home.sovereignty.title': 'Skutečná suverenita',
  'home.sovereignty.body':
    'Nejde o marketingový slib, ale o architekturu. Infrastruktura běží pouze v evropských regionech a vše stojí na otevřených, auditovatelných protokolech bez zadních vrátek.',
  'home.sovereignty.link': 'Proč otevřené standardy',
  'home.sovereignty.eu.title': '100% v EU',
  'home.sovereignty.eu.body':
    'Veškerá infrastruktura v EU: Scaleway (fr-par / nl-ams) a vlastní zóna v Madridu. Žádní poskytovatelé z USA pro osobní údaje.',
  'home.sovereignty.gdpr.title': 'Soulad s GDPR',
  'home.sovereignty.gdpr.body':
    'Smlouva o zpracování (DPA), záznamy o činnostech zpracování, postup pro žádosti subjektů údajů (DSR) a doby uchování. Šifrování při přenosu (TLS 1.3), v klidu i volitelný postkvantový koncově šifrovaný trezor.',
  'home.sovereignty.lockin.title': 'Bez závislosti na dodavateli',
  'home.sovereignty.lockin.body':
    'Postaveno na otevřených standardech: OIDC, JMAP, CalDAV, CardDAV a WebDAV. Vaše data zůstávají přenositelná.',
  'home.standards.overline': 'Vlastní vývoj Sytue',
  'home.standards.title': 'Postaveno na otevřených standardech',
  'home.standards.body':
    'Každý produkt Sytue je vlastní vývoj, napsaný v Go a Astro + Preact nad otevřenými protokoly (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Žádná cizí jádra: vaše data jsou přenositelná a vaše sada suverénní.',
  'home.cta.title': 'Převezměte znovu kontrolu nad svou prací',
  'home.cta.body':
    'Začněte se svou organizací ještě dnes. Asistovaná migrace z Google Workspace nebo Microsoft 365.',
  'home.cta.primary': 'Vytvořit organizaci',
  'home.cta.secondary': 'Kontaktovat obchod',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Zjistit více',
  'product.mail.blurb': 'Soukromá evropská pošta přes JMAP — bez sledování a bez reklam.',
  'product.drive.blurb': 'Soubory a spolupráce pod vaší vlastní značkou.',
  'product.docs.blurb': 'Společné dokumenty se styly, kresbami, referencemi a exportem do PDF.',
  'product.calendar.blurb': 'Kalendář přes CalDAV propojený se zbytkem sady.',
  'product.contacts.blurb': 'Kontakty přes CardDAV sdílené v celé organizaci.',
  'product.notes.blurb': 'Sešity, deník, úkoly a kreslení perem — šifrované a připravené offline.',
  'product.photos.blurb': 'Fotogalerie a nedestruktivní editor obrázků s vrstvami a vektory.',
  'product.rooms.blurb': 'Šifrované kanály, zprávy a týmové videohovory na jednom místě.',
  'product.cast.blurb':
    'Video na vyžádání a živé vysílání: nahrávejte, vysílejte a sdílejte, v EU.',
  'product.pages.blurb':
    'Weby a internetové obchody pro vaši firmu, navržené podle vašich představ a publikované v EU.',
  'product.bases.blurb': 'Interaktivní sestavy, externí data a společné tabulky, v EU.',
  'product.cloud.blurb': 'Platforma pro nasazení a spravovaná data v EU.',
  'product.id.blurb': 'Jediná identita (SSO + MFA) se Sytue ID.',
  'product.one.blurb': 'Úvodní stránka sady: aplikace, rychlé akce, nedávná aktivita a upozornění.',
  'product.sheets.blurb': 'Tabulky se vzorci, externími daty a grafy, upravované mnoha lidmi.',
  'product.slides.blurb': 'Prezentace s vaší značkou, motivy a zobrazením přednášejícího.',
  'product.pdf.blurb': 'Čtěte, anotujte, podepisujte a uspořádejte PDF bez opuštění Evropy.',
  'product.console.blurb': 'Správa organizace: lidé, přístupy, dodržování předpisů a audit.',
  'product.erp.blurb':
    'Dvacet čtyři modulů a podvojné účetnictví, které databáze nedovolí rozvážit.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Celá sada',
  'productPage.features': 'Vše, co {name} umí',
  'productPage.featuresPlanned': 'Co bude {name} umět',
  'productPage.builtOn': 'Postaveno na {standard}',
  'productPage.fromScratch':
    'Editor Docus, Calcus, Diapos a CertiPDF je napsaný od nuly: vlastní engine Sytue, ne integrace třetí strany.',
  'productPage.shot': 'Hlavní obrazovka {name} přesně tak, jak vypadá po přihlášení.',
  'productPage.shotFeatures': '{name} v akci, s funkcemi na obrazovce.',
  'productPage.open': 'Otevřít {name}',
  'productPage.enDesarrollo': 'Tento produkt je ve vývoji: zatím není k dispozici.',
  'productPage.included':
    'Součást Sytue One: jedna identita (Sytue ID) a jediná registrace dávají přístup ke všem produktům. Data 100% v EU (Scaleway), přenositelná díky otevřeným standardům.',
  'product.mail.tagline': 'Soukromá evropská pošta bez sledování a bez reklam.',
  'product.mail.standard': 'JMAP (otevřený standard)',
  'product.mail.p1': 'Rychlá schránka s vlákny, štítky, filtry, odložením a uloženým vyhledáváním.',
  'product.mail.p2': 'Připojte externí účty (Gmail, Outlook, Yahoo, iCloud, IMAP a POP3).',
  'product.mail.p3': 'Volitelný postkvantový trezor, přílohy z Drive a propojení s Calendar.',
  'product.mail.p4':
    'Šifrování při přenosu (TLS 1.3). Infrastruktura Sytue je v EU. Umístění externích služeb závisí na jejich poskytovateli.',
  'product.drive.tagline': 'Vaše soubory a spolupráce pod značkou vaší organizace.',
  'product.drive.standard': 'WebDAV (otevřený standard)',
  'product.drive.p1':
    'Nahrávání, třídění a sdílení přes kontrolované odkazy (oprávnění a platnost).',
  'product.drive.p2': 'Postkvantový šifrovaný trezor na straně klienta, odemykaný vaším Sytue ID.',
  'product.drive.p3': 'Připojte externí úložiště: Google Drive, OneDrive, S3, WebDAV nebo váš NAS.',
  'product.drive.p4':
    'Úložiště S3 v evropských regionech, s vestavěnými prohlížeči a nástroji pro PDF.',
  'product.docs.tagline':
    'Dokumenty se společnými úpravami v reálném čase, plnou sazbou a otevřenými formáty.',
  'product.docs.standard': 'Formáty ODF/OOXML a společné úpravy v reálném čase',
  'product.docs.p1':
    'Pište společně, s živou přítomností, komentáři ve vláknech a sledováním změn.',
  'product.docs.p2': 'Vlastní styly, vícesekční stránky, rovnice, kresby a reference.',
  'product.docs.p3': 'Šablony organizace, motivy značky a přístupný export PDF/UA-1.',
  'product.docs.p4':
    'Otevírejte soubory Word a OpenDocument; vše uloženo ve vašem evropském Drive.',
  'product.calendar.tagline': 'Váš kalendář propojený se zbytkem sady.',
  'product.calendar.standard': 'CalDAV (otevřený standard)',
  'product.calendar.p1':
    'Zobrazení dne, vlastního počtu dnů, týdne, měsíce a programu s druhým časovým pásmem.',
  'product.calendar.p2':
    'Opakované události, upozornění na kolize, sdílená dostupnost a nativní připomenutí.',
  'product.calendar.p3': 'Vytvářejte události přímo z e-mailu v Mail nebo z poznámky.',
  'product.calendar.p4': 'Funguje s jakýmkoli klientem CalDAV.',
  'product.contacts.tagline': 'Kontakty vaší organizace, sdílené a přenositelné.',
  'product.contacts.standard': 'CardDAV (otevřený standard)',
  'product.contacts.p1': 'Sdílený adresář v celé vaší organizaci s nedávnými interakcemi.',
  'product.contacts.p2': 'Import a export ve formátech vCard a CSV.',
  'product.contacts.p3': 'Slučujte duplicity bez ztráty dat a odhalujte neúplné karty.',
  'product.contacts.p4': 'Funguje s jakýmkoli klientem CardDAV.',
  'product.notes.tagline': 'Vše, co chcete uchovat, na jednom místě a ve vašich rukou.',
  'product.notes.standard': 'Vlastní model nad otevřenými standardy (vlastní REST API)',
  'product.notes.p1':
    'Vnořené sešity, deník, sjednocené úkoly a zobrazení volného plátna, sloupců či seznamu.',
  'product.notes.p2':
    'Blokový editor, kreslení perem a odkazy na Drive, Docus, Calendar, Rooms i další poznámky.',
  'product.notes.p3': 'Koncové šifrování: váš klíč nikdy neopustí vaše zařízení.',
  'product.notes.p4':
    'Zapisování offline a plná kontrola nad tím, co vstupuje do vyhledávání v sadě.',
  'product.rooms.tagline': 'Kanály, zprávy a týmové videohovory na jednom místě.',
  'product.rooms.standard': 'Koncově šifrované zprávy (Matrix) a hovory WebRTC (LiveKit)',
  'product.rooms.p1': 'Koncově šifrované kanály, přímé zprávy a chaty mezi organizacemi.',
  'product.rooms.p2': 'Videohovory a hlasové zprávy zabudované v každém kanálu.',
  'product.rooms.p3': 'Zmínky, připomenutí, uložené odpovědi a sjednocená oznámení celé sady.',
  'product.rooms.p4':
    'Prohledávatelná historie, čtení offline a integrace s Drive napříč Sytue One.',
  'product.cloud.p4': 'Vlastní domény s automatickým TLS.',
  'product.cloud.p3': 'Spravované úložiště S3 a funkce.',
  'product.cloud.p2': 'Databáze Postgres s automatickým REST API.',
  'product.cloud.p1': 'Náhled pro každý PR a okamžitý návrat zpět.',
  'product.cloud.standard': 'PaaS nativní pro Kubernetes',
  'product.cloud.tagline': 'Váš kód nasazený a vaše data spravovaná v Evropské unii.',
  'product.id.tagline': 'Jedna identita pro celou sadu. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otevřený standard)',
  'product.id.p1': 'Jednotné přihlášení do všech produktů — odemkne i šifrovaný trezor.',
  'product.id.p2': 'Přístupové klíče (WebAuthn), MFA přes TOTP a přihlášení ověřeným mobilem.',
  'product.id.p3': 'Automatické zřizování (SCIM) a federace SAML z vašeho adresáře.',
  'product.id.p4': 'Profil, relace, samoobslužný export dat a kontrola účtu na jednom místě.',
  'product.one.tagline': 'Celý Sytue One na jedno kliknutí, jedněmi dveřmi.',
  'product.one.standard': 'Jedno přihlášení (Sytue ID) pro celou sadu',
  'product.one.p1':
    'Přizpůsobitelný spouštěč s vašimi aplikacemi, počty nepřečtených zpráv a připojenými nástroji.',
  'product.one.p2': 'Vyhledávání v celé sadě a paleta příkazů (⌘K) s filtry a kalkulačkou.',
  'product.one.p3':
    'Dnešní schůzky s odkazy pro připojení, nepřečtená pošta, světové hodiny, kvóta a nedávná práce.',
  'product.one.p4': 'Nativní aplikace pro počítač i mobil, které fungují i offline bez účtu.',
  'product.sheets.tagline': 'Čísla, která dávají smysl, v tabulce, která pracuje s vámi.',
  'product.sheets.standard': 'Formáty ODF/OOXML a společné úpravy v reálném čase',
  'product.sheets.p1': 'Přes 850 vzorců, Správce názvů, Rychlá analýza a kontrola vzorců.',
  'product.sheets.p2':
    'Načítejte a transformujte externí data z databází SQL, API a Sytue Dashboards.',
  'product.sheets.p3': 'Pokročilé kontingenční tabulky, časové osy, průřezy a přes 15 typů grafů.',
  'product.sheets.p4': 'Export do ODS, XLSX a PDF; otevírání souborů Excel.',
  'product.slides.tagline': 'Vyprávějte příběh; snímek drží krok.',
  'product.slides.standard': 'Formáty ODF/OOXML a společné úpravy v reálném čase',
  'product.slides.p1': 'Vlastní motivy, rozvržení a předlohy snímků se značkou vaší organizace.',
  'product.slides.p2':
    'Zobrazení přednášejícího s poznámkami, laserovým ukazovátkem, živým perem a vysíláním přes Cast.',
  'product.slides.p3': '62 tvarů, slučování vektorů, efekty, grafy, SmartArt a rovnice.',
  'product.slides.p4': 'Export do ODP, PPTX a PDF; otevírání souborů PowerPoint.',
  'product.pdf.tagline': 'PDF od začátku do konce, v prohlížeči i v nativních aplikacích.',
  'product.pdf.standard': 'PDF (ISO 32000) se standardními anotacemi, formuláři a podpisy eIDAS',
  'product.pdf.p1':
    'Pohodlně čtěte, zvýrazňujte, komentujte, kreslete, měřte a porovnávejte dokumenty.',
  'product.pdf.p2':
    'Podepisujte vlastním certifikátem, žádejte o externí podpisy a ověřujte odvolání.',
  'product.pdf.p3':
    'Vizuální organizér stránek: sloučení, rozdělení, prokládání, brožura, ořez a vodoznak.',
  'product.pdf.p4': 'Formuláře, trvalé začernění, OCR, hesla a plná podpora lokálního trezoru.',
  'product.console.tagline': 'Spravujte sadu z jediné obrazovky.',
  'product.console.standard': 'SCIM, SAML a OpenID Connect (otevřené standardy)',
  'product.console.p1': 'Lidé, statické a dynamické skupiny, role a oprávnění po modulech ERP.',
  'product.console.p2': 'SSO s vaším poskytovatelem, zřizování SCIM a pravidla externího přístupu.',
  'product.console.p3':
    'Pravidla podmíněného přístupu, důvěryhodná zařízení a privilegovaný přístup se schválením.',
  'product.console.p4':
    'Záznamy soukromí GDPR, právní blokace a auditní protokol exportovatelný do vašeho SIEM.',
  'product.erp.tagline': 'Celý ERP, s katalogem modelů jako datovým souborem.',
  'product.erp.standard': 'Podvojné účetnictví, katalog modelů v JSON a jediné REST API',
  'product.erp.p1':
    'Dvacet čtyři modulů a třicet šest modelů: kontakty, prodej, nákup, sklad, výroba, fakturace, účetnictví, projekty a personalistika.',
  'product.erp.p2':
    'Řetězení VERI*FACTU, elektronické faktury Facturae a UBL, bankovnictví Norma 43 a vestavěná pokladna (POS).',
  'product.erp.p3':
    'Peníze se ukládají v celých centech, nikdy v plovoucí čárce, a vyrovnanost hlídá databáze.',
  'product.erp.p4':
    'Zaúčtované zápisy jsou nedotknutelné: opravují se dalším zápisem, a to odlišuje účetní knihu od tabulky.',
  'product.one.f1':
    'Přizpůsobitelný spouštěč se všemi aplikacemi sady (řazení, skrývání, odznaky nepřečtených) a nástroji třetích stran připojenými organizací.',
  'product.one.f2':
    'Rychlé akce: napsat e-mail, nový dokument, nahrát do Drive, vytvořit událost, kontakt, poznámku nebo kanál.',
  'product.one.f3':
    'Úvodní stránka se schůzkami k připojení, odpočtem, programem na zítřek a týden, nepřečtenou poštou, světovými hodinami a využitím úložiště.',
  'product.one.f4':
    'Globální vyhledávání a paleta příkazů (⌘K / Ctrl+K) s filtry podle aplikace a data, nedávným hledáním, příkazy portálu a vestavěnou kalkulačkou.',
  'product.one.f5':
    'Nedávná aktivita v celé sadě s připnutím a odebráním, plus vyhledávání a filtry v Aktivitě.',
  'product.one.f6':
    'Centrum oznámení sdílené napříč všemi vašimi organizacemi, s vyhledáváním, seskupováním duplicit, hromadným přečtením a vlastním stavem s platností.',
  'product.one.f7':
    'Samoobslužný průvodce „Přeneste svá data“ pro import pošty, souborů, kalendáře a kontaktů z Google Workspace nebo Microsoft 365.',
  'product.one.f8':
    'Jediné přihlášení odemkne postkvantový šifrovaný trezor v Drive, Mail, Photos, Notepads a Rooms.',
  'product.one.f9':
    'Připojte svá zařízení: profil pro iPhone a Mac, Android a počítač ve dvou krocích.',
  'product.one.f10':
    'Nativní aplikace pro počítač a mobil s interaktivními systémovými widgety, automatickými aktualizacemi a plným použitím offline bez účtu.',
  'product.one.f11': 'Uvítací průvodce, který připraví organizaci bez manuálů.',
  'product.mail.f1':
    'Konverzace ve vláknech se čtením, odpovědí, přeposláním jako přílohy, vyhledáváním ve vláknu a tiskem celého vlákna.',
  'product.mail.f2':
    'Složky, barevné štítky, důležité adresy, uložená i nedávná hledání a operátory (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatická pravidla při doručení nebo nad stávající poštou, odložení, ztlumení vláken, připnutí konverzací a připomenutí bez odpovědi.',
  'product.mail.f4':
    'Plánované odeslání (včetně odeslat hned), „Vrátit odeslání“, odeslat a archivovat a offline fronta konceptů.',
  'product.mail.f5':
    'Více podpisů, uložené šablony odpovědí, aliasy adres a automatická odpověď v nepřítomnosti.',
  'product.mail.f6': 'Sdílené a delegované schránky s oprávněním ke čtení a odesílání.',
  'product.mail.f7':
    'Editor formátovaného textu s přílohami z Drive bez duplikování souborů, zmenšováním fotek, přetažením a upozorněním na externí adresy.',
  'product.mail.f8':
    'Vzdálený obsah ve výchozím stavu blokován, počítadlo sledovačů, varování před klamavými odkazy a odhlášení ze seznamů jedním kliknutím.',
  'product.mail.f9':
    'Ověření původu zpráv (SPF, DKIM, DMARC) a podepsané pošty (PGP a S/MIME) s vyznačením; zobrazení hlaviček a originálu (.eml).',
  'product.mail.f10':
    'Volitelná schránka v postkvantovém šifrovaném trezoru s vyhledávacími operátory, pravidly a integrací s Drive.',
  'product.mail.f11':
    'Externí účty uvnitř Mail: připojte Gmail, Outlook, Yahoo, iCloud, IMAP a POP3 vedle své schránky Sytue.',
  'product.mail.f12':
    'Přístup i z Thunderbirdu, Outlooku, Apple Mail nebo telefonu, s hesly pro aplikace.',
  'product.mail.f13':
    'Náhled příloh bez stahování, stažení všech příloh jako ZIP a kopírování ověřovacích kódů jedním kliknutím.',
  'product.mail.f14':
    'Adresy jako štítky s Contacts na jedno kliknutí, automatická skrytá kopie pro více osob a varování, když napíšete „v příloze“ bez přílohy.',
  'product.mail.f15':
    'Úklid schránky: vyčistěte všechnu poštu z jedné adresy, podívejte se, co zabírá nejvíc místa, a hromadně přesouvejte nebo stahujte.',
  'product.mail.f16':
    'Pravidla přímo z otevřeného e-mailu, vysypání koše najednou, kompaktní seznam a klávesové zkratky přes „?“.',
  'product.drive.f1':
    'Můj disk, týmové disky, sdíleno se mnou, připnuté složky, nedávné, oblíbené a prohledávatelný koš s hromadným obnovením.',
  'product.drive.f2':
    'Nahrávání přetažením nebo vložením, řešení kolizí názvů, zrušení nahrávání, vrácení přesunu/přejmenování a hromadné přejmenování, hvězdičkování či tvorba složek.',
  'product.drive.f3':
    'Odkazy ke sdílení se dvěma úrovněmi (zobrazení nebo úpravy), heslem a platností, plus štítky citlivosti blokující nežádoucí veřejné odkazy.',
  'product.drive.f4': 'Historie verzí s obnovením a porovnáním verzí vedle sebe.',
  'product.drive.f5':
    'Vestavěné prohlížeče bez stahování: obrázky se zoomem, otočením a prezentací, formátovaný Markdown, tabulky CSV, PDF a náhled/rozbalení ZIP.',
  'product.drive.f6':
    'Vytvářejte a upravujte prosté textové soubory přímo na místě, nebo otevírejte kancelářské dokumenty v Docus, Calcus, Diapos a CertiPDF.',
  'product.drive.f7':
    'Uspořádejte stránky PDF přímo z Drive: výběr, přeuspořádání, mazání, otáčení, číslování, vodoznak, záhlaví a zápatí.',
  'product.drive.f8':
    'Postkvantový šifrovaný trezor na straně klienta (age-MLKEM768-X25519), odemčený jednou přes Sytue ID a sdílený napříč sadou.',
  'product.drive.f9':
    'Připojte vlastní úložiště: Google Drive, Microsoft OneDrive, buckety S3, WebDAV nebo místní NAS přes tunel Sytue.',
  'product.drive.f10':
    'Nástroje úložiště: filtr podle typu souboru, velikosti složek, vyhledávač duplicit, co zabírá nejvíc místa, a export výpisu složky do CSV.',
  'product.drive.f11':
    'Sdílejte do kanálu Rooms, přiložte v Mail bez duplikování souboru nebo zkopírujte video přímo do Sytue Cast.',
  'product.drive.f12':
    'Přístup WebDAV a nativní desktopový klient integrovaný se správcem souborů vašeho systému.',
  'product.drive.f13': 'Úložiště S3 v evropských regionech, s vaší kvótou vždy na očích.',
  'product.drive.f14': 'Offline fronta v nativní aplikaci a vyhledávání napříč celou sadou.',
  'product.docs.f1':
    'Společné úpravy v reálném čase s živou přítomností, panelem Aktivity a hlasovými či videohovory přímo z dokumentu.',
  'product.docs.f2': 'Pás karet: Domů, Vložení, Rozložení, Reference, Korespondence a Revize.',
  'product.docs.f3':
    'Vlastní styly odstavce a znaků, kapitálky, proložení znaků, ohraničení a stínování, styly podtržení, dvojité přeškrtnutí a textové efekty.',
  'product.docs.f4':
    'Plná sazba stránky: sekce s vlastními rozměry a okraji, záhlaví a zápatí první i sudých stránek, titulní strany, iniciály, čísla řádků, automatické dělení slov a skryté znaky (¶).',
  'product.docs.f5':
    'Vektorový editor kreseb, 62 tvarů Office (28 se žlutými úchyty a přechody), SmartArt, grafy, textová pole s obtékáním a jas/kontrast/přebarvení obrázků.',
  'product.docs.f6':
    'Tabulky s galerií 24 stylů, řazením, převodem textu na tabulku a zpět a vloženými sestavami Power BI.',
  'product.docs.f7':
    'Editor rovnic, záložky, interní odkazy, sbalitelná osnova, obsahy, seznamy obrázků a tabulek, poznámky pod čarou a citace v MLA, Chicago, ISO 690 a IEEE.',
  'product.docs.f8': 'Korespondence: hromadná korespondence pro dopisy, obálky a štítky.',
  'product.docs.f9':
    'Komentáře ve vláknech, sledování změn, porovnání dvou verzí vedle sebe a sekce chráněné pro konkrétní osoby.',
  'product.docs.f10':
    'Psaní a přístupnost: hledání a nahrazování regulárními výrazy, automatické opravy, cíl slov, čitelnost, režim soustředění, předčítání a kontrola přístupnosti.',
  'product.docs.f11':
    'Šablony organizace s verzováním, znovupoužitelné bloky, motivy značky s aktualizací na jedno kliknutí a veřejné odkazy s heslem a platností.',
  'product.docs.f12':
    'Volitelný asistent AI pro přepis, překlad nebo shrnutí, jen pokud ho vaše organizace povolí.',
  'product.docs.f13':
    'Export do ODT, DOCX, přístupného PDF/UA-1, HTML a Markdown; otevírání souborů Word a OpenDocument z Drive.',
  'product.docs.f14': 'Záhlaví, zápatí, vlastní číslování stránek, symboly a vodoznaky.',
  'product.docs.f15': 'Automatické ukládání do vašeho evropského Drive, s úplnou historií verzí.',
  'product.sheets.f1':
    'Přes 850 vzorců s kontextovou nápovědou, okamžitým přepočtem a Správcem názvů (pro sešit nebo list).',
  'product.sheets.f2':
    'Kontrola vzorců: zobrazení vzorců, sledování předchůdců a závislých buněk, vyhodnocení krok za krokem, okno Kukátko, rozdělená okna a Přejít na jinak.',
  'product.sheets.f3':
    'Formátování: styly buněk, podmíněné formátování (průměry, data, ikony, pruhy), dvojité a účetní podtržení, otočení textu, přizpůsobení a národní formáty čísel.',
  'product.sheets.f4':
    'Datové nástroje: Rychlá analýza (Ctrl+Q), dynamické doplňování podle příkladu, řady, list prognózy, konsolidace, statistiky sloupců, zaškrtávací pole a ověření dat.',
  'product.sheets.f5':
    'Osobní pojmenovaná zobrazení filtru, rozšířený filtr s kritérii, vícesloupcové řazení a řazení/filtrování podle barvy nebo ikony.',
  'product.sheets.f6':
    'Grafy: vodopádový, histogram, Pareto, trychtýřový, krabicový, stromová mapa, paprskový, bublinový, burzovní, kontingenční grafy, minigrafy, spojnice trendu, chybové úsečky a vedlejší osy.',
  'product.sheets.f7':
    'Kontingenční tabulky s počítanými poli a položkami, seskupováním, rozdíly, pořadím, časovými osami, průřezy a rozbalením detailu.',
  'product.sheets.f8':
    'Externí data: načítejte, krok za krokem transformujte a aktualizujte data z PostgreSQL, MySQL, MariaDB, SQL Server, REST API a Sytue Dashboards.',
  'product.sheets.f9':
    'Řešitel pro nalezení hodnoty splňující cíl, plus uživatelské skripty a makra.',
  'product.sheets.f10':
    'Tvary a obrázky v listu: 62 tvarů Office se žlutými úchyty, přechody, odraz, záře, zkosení a úpravy obrázků.',
  'product.sheets.f11':
    'Chráněné listy s upravitelnými oblastmi pro jednotlivé osoby, komentáře ukotvené k buňkám a spolupráce v reálném čase s přítomností.',
  'product.sheets.f12':
    'Nastavení tisku: oblast tisku, opakované řádky/sloupce záhlaví, okraje, velikost papíru a přizpůsobení na stránky.',
  'product.sheets.f13':
    'Vyhledávání v celém sešitu, zvýraznění aktivního řádku a sloupce a skrývání/zobrazování listů.',
  'product.sheets.f14': 'Export do ODS, XLSX a PDF; otevírání souborů Excel a Calc z Drive.',
  'product.slides.f1':
    'Vlastní motivy a palety se značkou vaší organizace, vlastní rozvržení snímků, úpravy předlohy a upozornění na kontrast.',
  'product.slides.f2':
    '62 tvarů Office se žlutými úchyty, slučování tvarů a kreslení od ruky, přechody, SmartArt, grafy, spojnice a rovnice.',
  'product.slides.f3':
    'Vizuální efekty na tvarech, obrázcích a textu: vnější a vnitřní stín, záře, měkké okraje, odraz, zkosení, textové efekty, ořez/nahrazení a jas/kontrast/přebarvení.',
  'product.slides.f4':
    'Galerie 24 stylů tabulek, pojmenované oddíly na pásu snímků, zobrazení osnovy a opětovné použití snímků z jiných prezentací včetně oddílů a komentářů.',
  'product.slides.f5':
    'Vložené video a zvuk se střihem v aplikaci, vícejazyčné titulky WebVTT a hlasový komentář k jednotlivým snímkům.',
  'product.slides.f6':
    'Prezentace na celou obrazovku se zobrazením přednášejícího, pozastavením stopek, laserovým ukazovátkem (L), perem a gumou (D/E) a mřížkou snímků (G).',
  'product.slides.f7':
    'Vlastní prezentace, zkoušení časování, animace a přechody (setření, zakrytí, odkrytí, rozdělení, čtverec) s délkou a zpožděním.',
  'product.slides.f8':
    'Prezentujte živě přes Sytue Cast s naplánováním přenosu a synchronizací aktivního snímku.',
  'product.slides.f9':
    'Spolupráce v reálném čase s přítomností, komentáři ukotvenými ke snímku, globálním zpět/znovu a hovory přímo z prezentace.',
  'product.slides.f10':
    'Chraňte snímky, objekty nebo předlohu snímků před úpravami, s heslem nebo bez něj.',
  'product.slides.f11':
    'Kontrola přístupnosti včetně předlohy, hledání a nahrazování v poznámkách přednášejícího a tisk podkladů nebo stránek s poznámkami.',
  'product.slides.f12':
    'Export do ODP, PPTX a PDF; otevírání souborů PowerPoint a Impress z Drive.',
  'product.slides.f13': 'Automatické ukládání s úplnou historií verzí.',
  'product.pdf.f1':
    'Rychlý prohlížeč s osnovou, miniaturami, zvýrazněným hledáním, návratem na místo, pokračováním tam, kde jste skončili, tmavým a sépiovým papírem, autoposuvem a režimem prezentace.',
  'product.pdf.f2':
    'Anotace: zvýraznění, podtržení, přeškrtnutí, komentáře ve vláknech, kresba od ruky, tvary, šipky, vlastní razítka a ovládání tahu, výplně a krytí.',
  'product.pdf.f3': 'Textová pole, měření vzdáleností a ploch, snímky oblasti a extrakce obrázků.',
  'product.pdf.f4': 'Formuláře: vyplňujte existující pole nebo vytvářejte a upravujte vlastní.',
  'product.pdf.f5':
    'Digitální podpisy: podepisujte systémovým certifikátem (včetně kvalifikovaných pečetí) a žádejte o podpisy lidi z organizace i mimo ni.',
  'product.pdf.f6':
    'Panel ověření podpisů s volitelnou kontrolou odvolání OCSP/CRL a podporou Důvěryhodného seznamu EU.',
  'product.pdf.f7':
    'Trvalé začernění: to, co označíte, zmizí přímo ze souboru, nejen ze zobrazení.',
  'product.pdf.f8':
    'Vizuální organizér stránek: sloučení, rozdělení na soubory, extrakce, mazání, přeuspořádání, otočení, prokládání, rozdělení dvojstran, více na list a brožura.',
  'product.pdf.f9':
    'Vizuální ořez nebo automatické oříznutí bílých okrajů, číslování stránek (i Bates), záhlaví, zápatí, vodoznaky, pozadí a upravitelná metadata.',
  'product.pdf.f10': 'Porovnání dvou PDF vedle sebe a výběrový tisk zvolených stránek.',
  'product.pdf.f11':
    'Textová vrstva OCR pro vyhledávání v naskenovaných PDF (když vaše organizace povolí Sytue AI).',
  'product.pdf.f12': 'Dokumenty chráněné heslem a podrobná oprávnění.',
  'product.pdf.f13': 'Předčítání nahlas s ovládáním hlasu a vrácení nedávných úprav.',
  'product.pdf.f14':
    'Plná podpora v zařízení pro PDF z vašeho šifrovaného trezoru Drive: ochrana, začernění, podepisování, porovnávání a certifikace bez opuštění zařízení.',
  'product.calendar.f1':
    'Zobrazení měsíce, týdne, 2 až 6 dnů, dne a programu, s tečkami událostí v minikalendáři, „Dnes“, 12/24h formátem, vlastním prvním dnem týdne a automatickou aktualizací.',
  'product.calendar.f2': 'Druhé časové pásmo zobrazené vedle vašeho hlavního rozvrhu.',
  'product.calendar.f3':
    'Flexibilní opakování (denně, týdně, měsíčně každých N nebo podle pozice v měsíci); úprava jen této, této a následujících, nebo všech.',
  'product.calendar.f4':
    'Připomenutí s odložením, přímé tlačítko „Připojit se ke schůzce“ a nativní systémová upozornění, která zazní i při zavřené aplikaci (včetně sdílených kalendářů).',
  'product.calendar.f5':
    'Pozvánky s odpověďmi (zúčastním se, možná, ne), vložení více adres s doplňováním z Contacts a skrytí odmítnutých událostí.',
  'product.calendar.f6':
    '„Najít termín“ volný pro pozvané osoby, stav volno/obsazeno, upozornění na kolize a sdílená dostupnost.',
  'product.calendar.f7': 'Rezervovatelné místnosti a prostředky s dostupností v reálném čase.',
  'product.calendar.f8':
    'Sdílené kalendáře s oprávněními, sady kalendářů, výchozí kalendář a kalendáře sdílené s vámi.',
  'product.calendar.f9':
    'Odběr externích kalendářů (ICS), import souborů .ics, více barevně odlišených kalendářů a barvy jednotlivých událostí.',
  'product.calendar.f10':
    'Šablony událostí, rychlé vytvoření, rychlé délky trvání, klikací odkazy a vytváření událostí přímo z Mail nebo Notepads.',
  'product.calendar.f11':
    'Duplikujte událost nebo ji zkopírujte na jiný den či do jiného kalendáře a exportujte ji jako .ics nebo do systémového kalendáře.',
  'product.calendar.f12': 'Vytiskněte si rozvrh nebo ho uložte jako PDF.',
  'product.calendar.f13':
    'Funguje s jakýmkoli klientem CalDAV: Apple Calendar, Thunderbird a další.',
  'product.calendar.f14': 'Offline fronta a systémové widgety kalendáře pro počítač i mobil.',
  'product.contacts.f1':
    'Adresáře, včetně sdíleného adresáře vaší organizace a seskupování podle organizace.',
  'product.contacts.f2':
    'Úplná karta: telefony, e-maily, adresy, organizace, narozeniny, výročí, rychlé poznámky s datem, vztahy a fotka.',
  'product.contacts.f3':
    'Panel nedávných interakcí s posledními e-maily a událostmi z Calendar s danou osobou i lidmi ze stejné organizace.',
  'product.contacts.f4':
    'Štítky (vytvářené rovnou při označování), oblíbené a naposledy zobrazené kontakty.',
  'product.contacts.f5':
    'Rozpoznání a sloučení duplicit bez ztráty dat, varování při vytváření existující osoby a filtr neúplných karet.',
  'product.contacts.f6':
    'Import a export vCard a CSV; duplikujte, kopírujte kartu nebo odkaz, sdílejte e-mailem nebo exportujte jediný kontakt.',
  'product.contacts.f7':
    'Hromadné akce: kopírování e-mailů, zobrazení telefonů nebo naplánování schůzky pro výběr, plus koš s plným obnovením.',
  'product.contacts.f8':
    'Okamžité vyhledávání s operátory, řazení podle příjmení a automatické doplňování při psaní v Mail a Calendar.',
  'product.contacts.f9': 'Funguje s jakýmkoli klientem CardDAV.',
  'product.contacts.f10':
    'Blížící se narozeniny a výročí z vašeho adresáře s přidáním do Calendar na jedno kliknutí.',
  'product.contacts.f11':
    'Naplánujte schůzku, pošlete SMS nebo zkopírujte e-mailovou adresu bez opuštění karty.',
  'product.contacts.f12': 'Klikací vztahy, které přímo otevřou propojený kontakt.',
  'product.contacts.f13':
    'K dispozici offline na počítači i mobilu, s volitelnou synchronizací se Sytue.',
  'product.notes.f1':
    'Vnořené sešity s ikonou, barvou, oblíbenými a archivem; čtyři zobrazení: volné plátno, sloupce, seznam a tabule štítků.',
  'product.notes.f2':
    'Denní záznamy se zobrazením dne, týdne a měsíce, „V tento den“ z minulých let, vložený program z Calendar a syntaxe rychlého zápisu.',
  'product.notes.f3':
    'Sjednocené zobrazení Úkolů ze všech sešitů (čekající, hotové, zrušené, odložení, přenos s podúkoly) a opakovaná připomenutí i při zavřené aplikaci.',
  'product.notes.f4':
    'Blokový editor s nabídkami „/“ a „+“: panely, sbalitelné oddíly, stavové štítky, rozhodnutí, data, sloupce, zvýrazněný kód, obrázky a soubory.',
  'product.notes.f5':
    'Kreslení od ruky v jakékoli poznámce pomocí Apple Pencil, S Pen a dalších per (tlak, guma, dvojklepnutí), uložené jako PNG s upravitelnými tahy.',
  'product.notes.f6':
    'Dvanáct typů poznámek: text, úkoly, odkazy, barva, obrázek a živé odkazy na Drive, Docus, Calendar, Rooms a další poznámky.',
  'product.notes.f7':
    'Wiki odkazy „[[“, zmínky „@“, zpětné odkazy, průběžný Markdown, rychlé výpočty „=“, výběr emoji („:“) a úchyty pro přesun nebo převod bloků.',
  'product.notes.f8':
    'Řaditelné tabulky se záhlavím, součty, slučováním buněk a kopírováním/vkládáním CSV, plus zaškrtávací pole ovladatelná bez otevření editoru.',
  'product.notes.f9':
    'Soustředěné psaní: šířka čtení, režim soustředění, cíl slov, obsah, doba čtení, hledání a nahrazování v poznámce či sešitu a vlastní šablony.',
  'product.notes.f10':
    'Nástroje poznámek: slučování poznámek, dělení podle nadpisů, převod zaškrtávacích polí na úkoly, porovnání verzí, ochrana poznámek a kopírování jako Markdown.',
  'product.notes.f11':
    'Viditelnost pro každý sešit: soukromý, osobní, organizace nebo veřejný odkaz.',
  'product.notes.f12':
    'Koncové šifrování pro citlivé sešity odemykané hladce přes Sytue ID, plus zámek při nečinnosti: Sytue je nemůže číst.',
  'product.notes.f13':
    'Sami rozhodujete, které sešity se dostanou do vyhledávání v sadě, s filtry a nedávným hledáním.',
  'product.notes.f14':
    'Exportujte celý sešit nebo jednu poznámku do HTML, PDF, Markdown a dalších formátů; importujte zálohy.',
  'product.notes.f15':
    'Sdílejte poznámku do kanálu Rooms, přetažením nebo vložením vytvářejte poznámky a přesouvejte či duplikujte sešity.',
  'product.notes.f16': 'Úplná offline fronta zápisu a čtení otevřených sešitů.',
  'product.photos.tagline':
    'Vaše fotky a kompletní nedestruktivní editor obrázků, bez opuštění Evropy.',
  'product.photos.standard':
    'Originály v Sytue Drive; jednotné editační jádro v prohlížeči i nativních aplikacích',
  'product.photos.p1':
    'Časová osa po dnech, měsících nebo letech, alba, porovnání vedle sebe a koncově šifrovaná galerie.',
  'product.photos.p2':
    'Nedestruktivní vrstvy, skupiny, masky, režimy prolnutí, efekty vrstev, úpravy a živé filtry.',
  'product.photos.p3':
    'Kompletní retuš, zkapalnění, malování vlastními a ABR štětci, deformace mřížkou, 360° projekce a vektorové pero.',
  'product.photos.p4':
    'Každá úprava je recept: originál v Drive zůstává nedotčený, s větvenou historií a snímky.',
  'product.photos.f1':
    'Časová osa po dnech, měsících či letech se skokem na datum, zarovnanou mřížkou, vícenásobným výběrem, vzpomínkami, hledáním duplicit a porovnáním 2 až 10 fotek.',
  'product.photos.f2':
    'Alba (vytvoření, přejmenování, připnutí, hledání, řazení, obálka), celoobrazovková prezentace, volitelné AI popisky a návrhy alb a koš s obnovením.',
  'product.photos.f3':
    'Originály v Sytue Drive, lokální čtení EXIF, plynulá práce s koncově šifrovanými fotkami a alby a export v plném rozlišení.',
  'product.photos.f4':
    'Nedestruktivní jádro receptů zkompilované jednou v Go pro totožné pixely v prohlížeči, nativních aplikacích i serverovém exportu.',
  'product.photos.f5':
    'Úplný zásobník vrstev: vnořené skupiny, ořezové masky, krytí, všechny režimy a tonální rozsahy prolnutí, zámek, vazba, štítky, hledání, izolace, stavy a 10 efektů.',
  'product.photos.f6':
    'Vložte jinou fotku z galerie jako vrstvu s vlastní úpravou: posun, měřítko, zkosení, otočení, překlopení, dlaždicový vzor, ořez jako výplň či mapa posunutí.',
  'product.photos.f7':
    'Úplné výběry: rámečky, lasa (volné, mnohoúhelníkové, magnetické), hůlka, štětec, lokální výběr objektu a subjektu, dle barvy, světla, kanálu či vrstvy, zpřesnění a export.',
  'product.photos.f8':
    'Nedestruktivní masky: štětec, vícekrokové přechody, jas, barva, kanál, frekvenční pásmo, tvar vrstvy a složené masky — posuvné, otočné a zpřesňovatelné.',
  'product.photos.f9':
    'Úpravy světla a barev: expozice, úrovně, křivky, HSL, přebarvení, míchání kanálů, selektivní barva, mapa přechodu, tónování, šedý bod, objektiv, mapa normál, presety a 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Živé filtry: rozostření (Gaussovo, medián, bilaterální, bodové, hloubka ostrosti), doostření, šum, prach a škrábance, spektrální vzory, osvětlení, reliéf, polotón, deformace, Voronoi, posunutí a rovnice.',
  'product.photos.f11':
    'Kompletní retuš: lokální výplň podle obsahu, odstranění vad, záplata, klonování a retušování (měřítko, otočení, překlopení či zdroj z jiné fotky), rozmazání, zesvětlení/ztmavení, červené oči, retušovací vrstvy a frekvenční separace.',
  'product.photos.f12':
    'Zkapalnění mřížkou: posun, nafouknutí, zúžení, vír, turbulence, klonování, rekonstrukce a zmrazení oblastí s vlastní silou a profilem štětce.',
  'product.photos.f13':
    'Malířské vrstvy s 32 štětci, pixelový štětec, štětec míchání světla či pigmentů, náhrada barvy, plechovka, guma pozadí a barvy, štětec historie, symetrie, stabilizátor a dvě barvy.',
  'product.photos.f14':
    'Editor a kategorie vlastních štětců: tvorba od nuly, z obrázku či výběru, import/export balíčků .abr a kreslení s tlakem, gumou a dvojklepnutím na Apple Pencil, S Pen a perech.',
  'product.photos.f15':
    'Změna velikosti obrázku (7 algoritmů včetně xBR a EPX pro pixel art, s DPI) a plátna; ořez na rozměr, poměr, výběr či mimo rám s vodítky, odkrytím a srovnáním podle čáry.',
  'product.photos.f16':
    'Nedestruktivní vrstvy geometrie: Bézierova mřížka, jedno- a dvouplošná perspektiva, kotvící body a živá projekce pro přímou úpravu šikmých ploch či 360° fotek.',
  'product.photos.f17':
    '25 parametrických vektorových tvarů s upravitelnými rozměry, živé QR kódy, plné a přechodové výplně i tahy, čárkované čáry, zakončení, šipky, profily tlaku a textové bloky.',
  'product.photos.f18':
    'Pero a úprava Bézierových uzlů (ostré, hladké, automatické), nedestruktivní složené tvary a booleovské operace (sečíst, odečíst, průnik, vyloučit, rozdělit a sloučit).',
  'product.photos.f19':
    'Pravítka (se skutečným měřítkem), vodítka, sloupce, okraje, běžné a izometrické mřížky, univerzální přichytávání, měření, vzorkovače barev a živé analyzátory (histogram, průběh, parada, vektoroskop, spektrální hustota).',
  'product.photos.f20':
    'Plynulý zoom, posun a otáčení plátna s lupou, navigátorem, uloženými pohledy, druhým pohledem, pixelovou mřížkou a oponou před/po, plus větvená historie (uložitelná s fotkou) a snímky.',
  'product.rooms.f1':
    'Veřejné a soukromé kanály v kategoriích, přímé zprávy, skupiny a konverzace mezi organizacemi přes globální @uživatelské jméno.',
  'product.rooms.f2':
    'Koncově šifrované zprávy v zařízeních přes Matrix, automaticky odemčené přes Sytue ID, s automatickou obnovou klíčů a čtením offline při znovupřipojení.',
  'product.rooms.f3':
    'Vlákna, reakce, citace, zmínky, připnutí, uložené zprávy, uložené odpovědi, koncepty, připomenutí, vícenásobný výběr a vrácení smazání.',
  'product.rooms.f4':
    'Formátování s lištou „Aa“ a zkratkami: tučné písmo, kurzíva, kód, citace, seznamy, odkazy na #kanály a adresy URL.',
  'product.rooms.f5':
    'Přílohy, obrázky s lupou, GIFy a vlastní emoji; sdílejte soubory z Drive nebo ukládejte šifrované přílohy rovnou do Drive.',
  'product.rooms.f6':
    'Hlasové zprávy, plánované odeslání, priorita, potvrzení přečtení, „zobrazeno“ a sbalitelné dlouhé zprávy.',
  'product.rooms.f7': 'Příkazy s lomítkem „/“ a karty: ankety a přiřaditelné úkoly.',
  'product.rooms.f8':
    'Videohovory v kanálu: kamera, obrazovka, zvednutá ruka, chat, nahrávání, stisknout pro mluvení, upozornění na ztlumený mikrofon, zkratky a délka hovoru.',
  'product.rooms.f9':
    'Plánované schůzky, odkazy s pozvánkou a externí připojení (včetně odkazů Google Meet).',
  'product.rooms.f10': 'Boti, webhooky a integrace s dalšími nástroji.',
  'product.rooms.f11':
    'Karty osob (stav, e-mail, místní čas, zpráva, hovor), přítomnost, vlastní stav, oznámení pro každý kanál, skryté náhledy a nastavení zvuku pro každé zařízení.',
  'product.rooms.f12':
    'Filtr jen nepřečtených kanálů, samostatný pohled Zmínek a skok na libovolné datum.',
  'product.rooms.f13': 'Vyhledávání v historii i odkudkoli v celé sadě.',
  'product.rooms.f14': 'Reálný čas přes WebSocket s rychlým znovupřipojením bez ztracených zpráv.',
  'product.rooms.f15':
    'Rychlý přepínač kanálů přes Ctrl+G, označení všeho jako přečteného a klávesové zkratky přes „?“.',
  'product.rooms.f16':
    'Plnohodnotné nativní aplikace pro počítač a mobil se systémovými oznámeními.',
  'product.cast.tagline':
    'Vaše videa a vaše živé přenosy, na vyžádání i v reálném čase, aniž byste opustili Evropu.',
  'product.cast.standard':
    'Přehrávání HLS v prohlížeči; příjem RTMP z libovolného vysílacího programu',
  'product.cast.p1': 'Nahrajte video, vyberte kvality překódování a převeďte ho do 8 formátů.',
  'product.cast.p2':
    'Vysílejte živě z vysílacího programu, prohlížeče či aplikace — nebo nahrávejte a stříhejte offline.',
  'product.cast.p3':
    'Čtyři úrovně viditelnosti: veřejné, nezařazené, organizace nebo konkrétní osoby.',
  'product.cast.p4': 'Kapitoly, titulky, poznámky s časem, živý chat a moderované komentáře.',
  'product.cast.f1':
    'Nahrávejte videa až do 8 GiB s frontou a průběhem, volbou kvalit překódování a odhadem místa při zachování originálu.',
  'product.cast.f2':
    'Stáhněte originál nebo převeďte videa do MP4, WebM, MOV, MKV, GIF, MP3, M4A či Opus.',
  'product.cast.f3':
    'Adaptivní přehrávání se zapamatovanou kvalitou, hlasitostí a rychlostí (0,5× až 2×), obraz v obraze, režim kina, časovač vypnutí a vlastní titulky.',
  'product.cast.f4':
    'Kapitoly na časové ose, klikací časové značky, krokování po snímcích, smyčka úseku, uložení či kopírování snímku a sdílení od vybrané minuty.',
  'product.cast.f5':
    'Živé vysílání z vysílacích programů přes RTMP, s osobním vysílacím klíčem kdykoli vyměnitelným.',
  'product.cast.f6':
    'Vysílejte živě z prohlížeče nebo aplikace s výběrem kamery/mikrofonu a ukazatelem úrovně, nebo nahrávejte bez vysílání a před zveřejněním video sestříhejte.',
  'product.cast.f7':
    'Sdílení obrazovky v podporovaných prohlížečích, počítačových systémech a Androidu; záznamy přenosů se samy stávají videi na vyžádání.',
  'product.cast.f8': 'Veřejná úvodní stránka a indexovatelný kanál pro každou organizaci.',
  'product.cast.f9':
    'Nezařazené odkazy, videa jen pro organizaci nebo přístup pro konkrétní osoby podle @uživatelského jména.',
  'product.cast.f10':
    'Živý chat a komentáře ve vláknech s časovou značkou (prohledávatelné a řaditelné), moderované osobou, která zveřejňuje, a správou organizace.',
  'product.cast.f11':
    'Osobní knihovna: pokračovat ve sledování, fronta „Přehrát později“, soukromé poznámky s časem, editor kapitol a hromadná správa videí.',
  'product.cast.f12':
    'Přizpůsobitelný vložitelný přehrávač a oEmbed pro veřejná a nezařazená videa.',
  'product.cast.f13': 'Úložiště se počítá do vaší kvóty v Sytue Drive; vše v Evropské unii.',
  'product.cast.f14':
    '„Nahrát do Cast“ ze Sytue Drive: kopie videa se přenese do Cast a soubor zůstane v Drive.',
  'product.pages.tagline':
    'Web vaší firmy a jeho obchod, navržené ve vizuálním editoru a publikované, aniž by opustily Evropu.',
  'product.pages.standard':
    'Statické přístupné HTML a CSS bez cookies třetích stran; export do Astro',
  'product.pages.p1':
    'Vizuální editor s rámy, které se samy přizpůsobí počítači, tabletu i mobilu.',
  'product.pages.p2':
    'Přes 140 šablon podle oboru, se skutečnými texty a fotografiemi z public domain.',
  'product.pages.p3': 'Obchod s katalogem, košíkem a platbou na účet vaší firmy.',
  'product.pages.p4': 'Vlastní doména s automatickým certifikátem, nebo adresa na sites.sytue.eu.',
  'product.pages.f1':
    'Vizuální editor s rámy, automatickým rozvržením, opakovaně použitelnými komponentami a hotovými sekcemi.',
  'product.pages.f2': 'Tři zlomové body (počítač, tablet a mobil), každý s vlastním nastavením.',
  'product.pages.f3': 'Analytika návštěvnosti bez cookies, přímo v panelu webu.',
  'product.pages.f4':
    'Vícejazyčné weby s adresami pro každý jazyk, hreflang a překladem s pomocí Sytue AI.',
  'product.pages.f5':
    'Obrázky z vašeho počítače, ze Sytue Drive nebo ze Sytue Photos, s alternativním textem, na který se ptáme při vkládání.',
  'product.pages.f6':
    'Obchod s variantami, zásobami, DPH podle produktu a platbou přes Mollie, Adyen, Redsys nebo Stripe.',
  'product.pages.f7':
    'Objednávky se zjednodušenou fakturou vystavenou Sytue ERP a odstoupením od smlouvy přímo z webu.',
  'product.pages.f8':
    'Formuláře se souhlasem, schránka zpráv a upozornění pro lidi ve vaší organizaci.',
  'product.pages.f9':
    'Pojmenované verze, náhled za tajným odkazem a návrat k jakémukoli dřívějšímu zveřejnění.',
  'product.pages.f10':
    'Export kódu do Astro, Reactu, Next.js a nativních aplikací a katalogu do Shopify, WooCommerce a dalších platforem.',
  'product.pages.f11':
    'Vkládejte živé tabulky jen pro čtení přímo ze Sytue Dashboards pomocí odvolatelných připojovacích tokenů.',
  'product.bases.tagline':
    'Externí data, propojené tabulky a interaktivní sestavy, s oprávněními a úplným záznamem změn.',
  'product.bases.standard':
    'Otevřené konektory SQL, CSV a JSON; schéma a vazby hlídá sama databáze',
  'product.bases.p1':
    'Interaktivní sestavy na plátně 16:9: grafy, karty, tabulky, matice, průřezy a křížové filtry.',
  'product.bases.p2':
    'Napájejte tabulky z PostgreSQL, MySQL, MariaDB, SQL Server nebo REST API, s ruční či plánovanou aktualizací.',
  'product.bases.p3':
    'Zákazníci, objednávky nebo zásoby v propojených tabulkách s počítanými poli, pohledy, formuláři a skripty.',
  'product.bases.p4':
    'Oprávnění podle rolí, úplný záznam změn a otevřený export — vaše data zůstávají v EU.',
  'product.bases.f1':
    'Tabulky s typovanými poli (text, číslo, datum, zaškrtávací pole, jedna či více voleb, příloha, hodnocení) a počítanými poli se vzorci.',
  'product.bases.f2':
    'Vazby mezi tabulkami: propojte objednávku se zákazníkem a databáze nedovolí vazbu přetrhnout.',
  'product.bases.f3':
    'Vícestránkové interaktivní sestavy na plátně 16:9 s přetahováním: sloupcové, pruhové, spojnicové, plošné, výsečové, prstencové a bodové grafy, karty KPI, tabulky, matice, průřezy a text.',
  'product.bases.f4':
    'Agregace na serveru nad celou tabulkou s křížovým filtrováním: kliknutím na libovolný sloupec či výseč vyfiltrujete zbytek sestavy.',
  'product.bases.f5':
    'Externí zdroje dat: napájejte tabulky jen pro čtení z PostgreSQL, MySQL, MariaDB, SQL Server nebo REST API, s náhledem a ruční či plánovanou aktualizací.',
  'product.bases.f6':
    'Uložené pohledy v mřížce, tabuli, galerii a grafu s vícesloupcovým řazením, relativními filtry data, sbalitelnými skupinami, barvami řádků a souhrny sloupců.',
  'product.bases.f7':
    'Veřejné formuláře s povinnými poli pro sběr záznamů a izolované uživatelské skripty pro automatizaci práce s tabulkami.',
  'product.bases.f8':
    'Upravitelná mřížka ovládaná klávesnicí s hromadnými akcemi nad řádky, kopírováním/vyplňováním oblastí, zpět a znovu a komentáři u záznamů s odpověďmi.',
  'product.bases.f9':
    'Připojení jen pro čtení s odvolatelnými tokeny pro dotazování tabulek a pohledů přímo ze Sytue Calcus a Sytue Webs.',
  'product.bases.f10':
    'Oprávnění pro databázi i pro tabulku: vlastník, editor, komentující a čtenář.',
  'product.bases.f11':
    'Šablony databází, duplikování tabulek, import nebo připojení CSV s párováním sloupců a export do CSV nebo JSON.',
  'product.bases.f12': 'Záznam každé změny: kdo, který záznam a pole, před a po.',
  'product.cloud.f12': 'Spotřeba, náklady a evropská fakturace v jedné konzoli.',
  'product.cloud.f11': 'Lidé, tokeny API a exportovatelný auditní protokol.',
  'product.cloud.f10': 'Webová analytika šetrná k soukromí, bez cookies.',
  'product.cloud.f9': 'Plánované úlohy a šablony projektů.',
  'product.cloud.f8': 'Terminál do kontejneru; restart nebo pozastavení služby.',
  'product.cloud.f7': 'Živé protokoly, metriky a monitorování s upozorněními.',
  'product.cloud.f6': 'Proměnné prostředí a tajné klíče pro každé prostředí.',
  'product.cloud.f5': 'Vlastní domény s automatickým TLS; přesměrování a hlavičky.',
  'product.cloud.f4': 'Úložiště S3 a spravované funkce.',
  'product.cloud.f3': 'Databáze Postgres s automatickým REST API a editorem SQL.',
  'product.cloud.f2': 'Náhled pro každý PR a návrat k libovolnému nasazení jedním kliknutím.',
  'product.cloud.f1':
    'Projekty z vašeho repozitáře (GitHub, GitLab nebo vlastní Git) s nasazením při každém push.',
  'product.console.f1': 'Přehled se stavem organizace a tím, co si dnes zaslouží pozornost.',
  'product.console.f2': 'Účty: nástup, pozastavení, reset hesla a MFA, relace, aliasy a schránka.',
  'product.console.f3': 'Statické skupiny a dynamické skupiny podle pravidel; role s oprávněními.',
  'product.console.f4': 'Privilegovaný přístup (PIM): časově omezená aktivace se schválením.',
  'product.console.f5':
    'SSO s poskytovateli SAML nebo OIDC, s testem připojení; zřizování přes SCIM.',
  'product.console.f6': 'Pravidla podmíněného přístupu a přehled důvěryhodných zařízení.',
  'product.console.f7':
    'Integrace: klienti OIDC, SAML a připojení třetích stran; náhrada produktů.',
  'product.console.f8': 'Převod obsahu: migrace od jiných poskytovatelů.',
  'product.console.f9':
    'Editor dokumentů, kanály Rooms, pravidla Rooms mezi organizacemi a zásady externích žádostí o podpis.',
  'product.console.f10':
    'Správa: právní blokace, štítky citlivosti, záznamy GDPR a DSR, moderování obsahu a zásady hesel.',
  'product.console.f11': 'Správa přístupů po modulech Sytue ERP v celé vaší organizaci.',
  'product.console.f12':
    'Auditní protokol s exportem CSV a přeposíláním do vašeho SIEM; protokoly služeb.',
  'product.console.f13':
    'Vlastní doména a značka: logo organizace, akcentová barva a poštovní doména.',
  'product.console.f14':
    'Kontrola efektivního přístupu, postupy při odchodu lidí (offboarding) a hromadné nástroje pro účty.',
  'product.id.f1':
    'Jednotné přihlášení (OpenID Connect a OAuth 2.0 s PKCE) pro sadu i vaše aplikace.',
  'product.id.f2':
    'Přihlášení odemkne postkvantový šifrovaný trezor v Drive, Mail, Photos, Notepads a Rooms — váš klíč nikdy neopustí zařízení v čitelné podobě.',
  'product.id.f3': 'Přístupové klíče (WebAuthn) a MFA přes TOTP s kódy pro obnovení.',
  'product.id.f4':
    'Přihlášení e-mailem, globálním @uživatelským jménem nebo ověřeným mobilem a změna osobní adresy se zachováním původní jako aliasu.',
  'product.id.f5': 'Hesla pro aplikace pro IMAP a klienty, kteří neumí OIDC.',
  'product.id.f6': 'Relace a zařízení: odvolejte jednu nebo všechny ostatní.',
  'product.id.f7': 'Federace SAML s vaším IdP a Sytue jako SAML IdP pro další aplikace.',
  'product.id.f8': 'Zřizování SCIM z vašeho adresáře.',
  'product.id.f9': 'Pozvánky, ověření e-mailu a SMS a obnovení hesla.',
  'product.id.f10': 'Profil pro iPhone a Mac (.mobileconfig) jedním klepnutím.',
  'product.id.f11': 'Zásady hesel a pravidla přístupu stanovená organizací.',
  'product.id.f12':
    'Samoobslužný export dat GDPR, smazání účtu s 30denní lhůtou na vrácení, dynamická registrace klientů (DCR) a standardní zjišťování.',
  'product.erp.f1': 'Dvacet čtyři modulů a třicet šest modelů v jediné službě a jediné databázi.',
  'product.erp.f2':
    'Katalog modelů jsou data: každý modul deklaruje svá pole, stavy a sloupce seznamu.',
  'product.erp.f3':
    'Nový modul je jeden soubor JSON — bez DDL, bez migrace a bez zamykání tabulek.',
  'product.erp.f4':
    'Jedno API pro všech třicet šest modelů a jedno rozhraní s uloženými pohledy, tabulemi Kanban, zobrazením kalendáře a vlastními sloupci.',
  'product.erp.f5':
    'Podvojné účetnictví s částkami v celých centech; ani jedno číslo v plovoucí čárce.',
  'product.erp.f6': 'Vyrovnanost kontroluje databáze při potvrzení transakce, ne kód aplikace.',
  'product.erp.f7':
    'Uzavřené zápisy jsou neměnné: nelze je upravit, smazat ani do nich přidat řádky, včetně uzavření účetního období.',
  'product.erp.f8':
    'Jeden doklad, jeden zápis: opakovaný pokus ani dvě otevřené karty nemohou zdvojit výnos.',
  'product.erp.f9':
    'Španělská a evropská fakturace: nezměnitelné řetězení VERI*FACTU, e-faktury Facturae a UBL, dobropisy, generování PDF a odesílání e-mailem.',
  'product.erp.f10':
    'Pohledávky, závazky a sestavy: stáří pohledávek, hromadné upomínky, předpověď cashflow, bankovní import Norma 43, hlavní kniha, obratová předvaha, výsledovka a rozvaha.',
  'product.erp.f11':
    'Vestavěná pokladna (POS): katalog, košík, čtečka čárových kódů, platba hotově i kartou, zaparkované prodeje a uzávěrka pokladny s výčtem.',
  'product.erp.f12':
    'Oprávnění po modulech a akcích, schvalovací procesy, externí konektory (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards a volitelné Sytue AI s potvrzením.',
  'product.erp.f13':
    'Společné popisky jsou ve všech 26 jazycích a nepřeložené pole zabrání spuštění služby.',
  'product.erp.f14':
    'Výpisy nad indexy: první stránka z dvaceti tisíc řádků se vrátí za méně než milisekundu.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Ke stažení — Sytue One pro počítač a mobil',
  'meta.downloads.description':
    'Nativní aplikace Sytue One pro macOS, Windows, Linux, iOS a Android. Celá sada ve vašem zařízení, s integracemi každého systému.',
  'downloads.overline': 'Aplikace',
  'downloads.h1': 'Sytue One ve vašem zařízení',
  'downloads.intro':
    'Skutečné aplikace pro počítač a mobil: nainstalují se, fungují ze 100 % offline bez nutnosti účtu (připojení k Sytue je volitelné, s průvodcem nahrání místních dat), upozorňují přes váš systém a otevírají soubory přímo z vašeho počítače.',
  'downloads.desktop.title': 'Počítač',
  'downloads.desktop.body':
    'Nativní aplikace vykreslované přímo vaší grafickou kartou — bez vestavěného prohlížeče, rychlý start, podepsané automatické aktualizace, interaktivní systémové widgety a plné použití offline.',
  'downloads.apps.title': 'Jen to, co potřebujete',
  'downloads.apps.body':
    'Sytue One pokryje celý pracovní den. Pokud chcete jen disk, Sytue Drive se nainstaluje samostatně.',
  'downloads.includes': 'Obsahuje:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Nativní aplikace pro iOS a Android s režimem offline, interaktivními widgety na domovské obrazovce, systémovými oznámeními, podporou Apple Pencil a S Pen a adaptivním rozvržením pro tablety a skládací telefony.',
  'downloads.selfhost.title': 'Je vaše organizace na vlastní doméně?',
  'downloads.selfhost.body':
    'Nativní aplikace se připojují k sytue.eu. Pokud má vaše organizace vlastní instalaci, přihlaste se v prohlížeči na její doméně: sada funguje na webu stejně.',
  'downloads.yourSystem': 'Váš systém',
  'downloads.signInToGet': 'Přihlaste se ke stažení',
  'downloads.direct': 'Stáhnout {format}',
  'downloads.checksums': 'Ověřit kontrolní součty SHA-256',
  'downloads.store': 'Zobrazit v {format}',
  'downloads.soon': 'Brzy v {format}',
  'downloads.browser.text':
    'Dáváte přednost prohlížeči? Celá sada funguje na webu stejně, bez instalace:',
  'downloads.browser.link': 'otevřít Sytue One',
  'platform.macos.req': 'macOS 11 nebo novější · Apple Silicon a Intel',
  'platform.windows.req': 'Windows 10 nebo novější · 64 bitů',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bitů (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bitů',
  'platform.ios.req': 'iOS 14 nebo novější',
  'platform.android.req': 'Android 6.0 nebo novější',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Každá aplikace sady je naše vlastní služba postavená na otevřených, zveřejněných protokolech.',
  'footer.products': 'Produkty',
  'footer.resources': 'Zdroje',
  'footer.legal': 'Právní informace',
  'footer.suite': 'Sada',
  'footer.downloads': 'Stáhnout aplikace',
  'footer.sales': 'Kontaktovat obchod',
  'footer.privacy': 'Soukromí a GDPR',
  'footer.accessibility': 'Přístupnost',
  'footer.openSource': 'Otevřený zdrojový kód',
  'footer.legalNotice': 'Právní upozornění',
  'footer.terms': 'Podmínky',
  'footer.copyright':
    '© {year} Sytue · Data hostovaná v EU (Scaleway fr-par / nl-ams · vlastní zóna v Madridu).',
  'footer.privacyNotice':
    'Vaše údaje neprodáváme ani je nepředáváme třetím stranám. Nepoužíváme je k profilování, k reklamě ani k trénování či vylepšování našich služeb nebo služeb kohokoli jiného. Jsou šifrované při přenosu i v klidu a naši evropskou infrastrukturu opouštějí jen v nezbytně nutném rozsahu kvůli fakturaci, kvůli oznámením při zavřené aplikaci (služba push vidí jen vaše zařízení a čas, nikdy obsah) a v integracích, které si zapnete — v nich vás třetí strana požádá o souhlas s údaji, které použije.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Stránka nenalezena — Sytue One',
  'notFound.overline': 'Chyba 404',
  'notFound.title': 'Tuto stránku se nepodařilo najít',
  'notFound.body': 'Odkaz se mohl změnit. Vraťte se na úvod nebo prozkoumejte sadu.',
  'notFound.home': 'Zpět na úvod',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Právní upozornění — Sytue One',
  'meta.legal.description':
    'Identifikační údaje provozovatele www.sytue.eu a služby Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Právní upozornění',
  'aviso.intro':
    'V souladu s článkem 10 španělského zákona 34/2002 ze dne 11. července o službách informační společnosti a elektronickém obchodu (LSSI) uvádíme identifikační údaje provozovatele tohoto webu a služby Sytue One.',
  'aviso.review.body':
    'Rejstříkové údaje v tomto upozornění byly ověřeny v obchodním rejstříku. Zbytek textu prochází právní revizí a jeho znění se může změnit, aniž by se změnilo to, co popisuje.',
  'aviso.owner.title': 'Provozovatel',
  'aviso.owner.name': 'Obchodní firma',
  'aviso.owner.form': 'Právní forma',
  'aviso.owner.formValue':
    'Jednočlenná společnost s ručením omezeným (sociedad limitada unipersonal) podle španělského práva',
  'aviso.owner.nif': 'Daňové identifikační číslo (NIF)',
  'aviso.owner.address': 'Sídlo',
  'aviso.owner.registry': 'Zápis v rejstříku',
  'aviso.owner.registryValue':
    'Obchodní rejstřík v Madridu (Registro Mercantil de Madrid), oddíl 8, list M-887153, zápis 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Web',
  'aviso.scope.title': 'Účel',
  'aviso.scope.body':
    'Tento web představuje sadu Sytue One a zpřístupňuje její aplikace. Používání služby se řídí Podmínkami služby a zpracování osobních údajů Zásadami ochrany osobních údajů; oba dokumenty jsou odkázány v zápatí každé stránky.',
  'aviso.ip.title': 'Duševní a průmyslové vlastnictví',
  'aviso.ip.body':
    'Obsah tohoto webu (texty, design, kód a ochranné známky a loga Sytue a Sytue One) patří společnosti Sytue Projects, S.L. nebo je užíván na základě licence. Názvy produktů třetích stran uvedené jako odkazy na kompatibilitu jsou ochrannými známkami jejich vlastníků.',
  'aviso.liability.title': 'Odpovědnost',
  'aviso.liability.body':
    'Společnost Sytue Projects, S.L. usiluje o to, aby byl tento web dostupný a aktuální, aniž by zaručovala absenci výpadků či chyb. Neodpovídá za obsah webů třetích stran, na které odkazuje.',
  'aviso.law.title': 'Rozhodné právo',
  'aviso.law.body':
    'Toto upozornění se řídí španělským právem. Spotřebitelům zůstávají práva a příslušnost soudů, které jim přiznává právo země jejich bydliště v Evropské unii.',
  'aviso.updated': 'Poslední aktualizace: září 2026.',
  'meta.accessibility.title': 'Prohlášení o přístupnosti — Sytue One',
  'meta.accessibility.description':
    'Jak přístupné jsou sada Sytue One a tento web, co měříme, co zatím nestačí a jak nám dát vědět.',
  'a11y.title': 'Prohlášení o přístupnosti',
  'a11y.intro':
    'Sytue chce, aby Sytue One a tento web mohl používat každý, bez ohledu na asistivní technologie. Toto prohlášení se vztahuje na www.sytue.eu a webové aplikace sady.',
  'a11y.standard.title': 'Standard, podle kterého pracujeme',
  'a11y.standard.body':
    'Navrhujeme a vyvíjíme podle WCAG 2.1 na úrovni AA, na kterou odkazují evropská norma EN 301 549 a evropský akt o přístupnosti (směrnice (EU) 2019/882).',
  'a11y.status.title': 'Stav souladu',
  'a11y.status.body':
    'Částečný soulad: většina sady standard splňuje a níže uvedené části jej zatím nesplňují zcela. Nezávislý audit zatím nebyl zadán.',
  'a11y.measures.title': 'Co pro to děláme',
  'a11y.measures.design':
    'Jeden designový systém pro celou sadu: barvy textu s ověřeným kontrastem, viditelný fokus na každém ovládacím prvku a ovládání nabídek, dialogů a seznamů klávesnicí.',
  'a11y.measures.ci':
    'Automatické audity přístupnosti (Lighthouse) běží v integrační pipeline při každé změně veřejného webu.',
  'a11y.measures.system':
    'Rozhraní respektuje nastavení systému: tmavý nebo světlý motiv, omezený pohyb a velikost textu, bez pevných velikostí v pixelech ve formulářových polích.',
  'a11y.measures.text':
    'Každý obrázek, ikona i prázdný stav má textovou alternativu a každá stránka deklaruje svůj jazyk, aby jej čtečky obrazovky vyslovovaly správně.',
  'a11y.limits.title': 'Známá omezení',
  'a11y.limits.body':
    'Mřížka tabulek, plátno snímků a anotace PDF jsou složité editory, které ještě vyžadují práci, aby byly plně ovladatelné klávesnicí a čtečkou obrazovky. Dokumenty a soubory, které lidé nahrají, se zobrazují tak, jak jsou, a neupravujeme je.',
  'a11y.feedback.title': 'Dejte nám vědět, co nefunguje',
  'a11y.feedback.body':
    'Pokud je pro vás něco v sadě nebo na tomto webu obtížně použitelné nebo nepoužitelné, napište nám; prověříme to a ozveme se:',
  'a11y.enforcement.title': 'Pokud odpověď nestačí',
  'a11y.enforcement.body':
    'Pokud po nahlášení překážky naše odpověď nebude uspokojivá, můžete se obrátit na orgán odpovědný za přístupnost ve vaší zemi podle evropského aktu o přístupnosti.',
  'a11y.updated':
    'Toto prohlášení vzniklo v září 2026 a reviduje se, když se sada podstatně změní.',
  'meta.openSource.title': 'Otevřený zdrojový kód — Sytue One',
  'meta.openSource.description':
    'Sytue staví téměř vše od nuly, ale znovu nevymýšlí to, co už dobře funguje. Open source projekty, na kterých balík staví.',
  'oss.title': 'Otevřený zdrojový kód',
  'oss.intro':
    'Sytue staví téměř vše od nuly: poštu, editory, kalendář. Ale znovu nevymýšlí to, co už dobře funguje. Toto jsou open source projekty, na kterých staví některé části balíku.',
  'oss.livekit.body': 'Zvuk a video v reálném čase pro hovory v Sytue Rooms běží na LiveKit.',
  'oss.postgres.body':
    'Každá služba balíku ukládá svá data do PostgreSQL, jedna databáze na organizaci.',
  'meta.privacy.title': 'Soukromí a GDPR — Sytue One',
  'meta.privacy.description':
    'Jak Sytue One zpracovává osobní údaje: správce, údaje, právní základy, uchovávání, zpracovatelé, zabezpečení, mezinárodní předávání a vaše práva podle GDPR.',
  'legal.overline': 'Právní informace',
  'legal.updated': 'Poslední aktualizace: červenec 2026.',
  'legal.review.title': 'Prochází právní revizí.',
  'privacy.title': 'Soukromí a GDPR',
  'privacy.review.body':
    'Tyto zásady přesně popisují, jak údaje zpracováváme dnes. Konkrétní doby uchování doplní konečná verze, kterou zreviduje náš právní tým.',
  'privacy.controller.title': 'Správce údajů',
  'privacy.controller.body':
    'Sytue Projects, S.L. (španělské DIČ B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španělsko; zapsaná v obchodním rejstříku v Madridu, oddíl 8, list M-887153) je jako poskytovatel sady Sytue One správcem údajů účtů a organizací služby. Kontakt pro ochranu údajů:',
  'privacy.data.title': 'Jaké údaje zpracováváme',
  'privacy.data.account.label': 'Údaje o účtu:',
  'privacy.data.account.body':
    'jméno, e-mailová adresa a organizace, spravované službou Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Obsah vaší organizace:',
  'privacy.data.content.body':
    'pošta, soubory, dokumenty, kalendář a zprávy, které vaše organizace v sadě hostuje. Tento obsah patří vaší organizaci.',
  'privacy.data.technical.label': 'Technické provozní údaje:',
  'privacy.data.technical.body':
    'přístupové protokoly a údaje o připojení nezbytné pro zabezpečení, prevenci zneužití a provoz služby.',
  'privacy.data.note':
    'Data neprodáváme ani je nepoužíváme k reklamě. Infrastruktura a úložiště spravované společností Sytue se nacházejí v Evropské unii (Scaleway, regiony fr-par a nl-ams a vlastní infrastruktura v Madridu), se šifrováním při přenosu (TLS 1.3) i při uložení. Připojení k externím službám odesílají vámi schválená data jejich poskytovateli, podle jeho umístění a podmínek.',
  'privacy.basis.title': 'Právní základ',
  'privacy.basis.body':
    'Zpracování se opírá o právní základy podle článku 6 GDPR: plnění smlouvy o poskytování služby s vaší organizací, náš oprávněný zájem na zabezpečení a prevenci zneužití, plnění právních povinností a tam, kde je o to výslovně požádáno, váš souhlas. Podrobnosti podle jednotlivých základů a činností zpracování budou součástí konečného textu.',
  'privacy.retention.title': 'Uchovávání',
  'privacy.retention.body':
    'Údaje o účtu a obsah uchováváme, dokud má vaše organizace službu aktivní. Po zrušení účtu nebo organizace se údaje v přiměřené lhůtě smažou nebo anonymizují, s výjimkou toho, co musíme uchovávat ze zákona (například fakturace). Technické provozní protokoly se pravidelně mažou. Konkrétní lhůty podle kategorií uvede konečná verze. Hlášení obsahu uchováváme, dokud jsou otevřená, a mažeme je dvanáct měsíců po jejich vyřízení.',
  'privacy.processors.title': 'Zpracovatelé a další zpracovatelé',
  'privacy.processors.body':
    'Poskytovatelem naší infrastruktury je Scaleway (regiony fr-par a nl-ams), který jedná jako zpracovatel a působí výhradně v Evropské unii; kromě toho provozujeme vlastní zónu v Madridu (Španělsko) ve vlastních prostorách. Pro platby předplatného využíváme Mollie B.V. (Nizozemsko), která zpracovává pouze údaje nezbytné pro platbu. Nevyužíváme žádné další zpracovatele mimo EHP. Seznam dalších zpracovatelů bude zveřejněn a aktualizován, s předchozím oznámením každého doplnění.',
  'privacy.security.title': 'Zabezpečení',
  'privacy.security.body':
    'Uplatňujeme technická a organizační opatření v souladu s GDPR: šifrování při přenosu (TLS 1.3) i v klidu, oddělení organizací (multi-tenant se zabezpečením na úrovni řádků), silné ověřování (MFA/WebAuthn), protokolování přístupů a minimální oprávnění. Žádný systém není neomylný: pokud by se vás týkalo porušení zabezpečení, oznámíme vám to ve lhůtách stanovených nařízením.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Používáme pouze technické cookies nezbytné pro jednotné přihlášení a zabezpečení relace. Nepoužíváme reklamní ani sledovací cookies třetích stran, takže není potřeba žádná souhlasová lišta pro sledování.',
  'privacy.transfers.title': 'Mezinárodní předávání',
  'privacy.transfers.body':
    'Zpracování a hostování spravované společností Sytue probíhá v regionech Evropské unie. Externí připojení povolená uživatelem odesílají schválená data jejich poskytovateli; jejich umístění závisí na poskytovateli a jeho konfiguraci. Oznámení odeslaná při zavřené aplikaci nebo prohlížeči mohou také využívat externí služby. Služba push zařízení (Google, Mozilla nebo Apple, podle prohlížeče nebo telefonu) vidí anonymní identifikátor vašeho zařízení a čas každého oznámení — nikdy obsah, který putuje koncově šifrovaný a v iOS se odesílá prázdný. Oznámení můžete vypnout a pak neodchází ani to.',
  'privacy.rights.title': 'Vaše práva',
  'privacy.rights.body1':
    'GDPR vám přiznává právo na přístup, opravu, výmaz, vznesení námitky, omezení zpracování a přenositelnost. Uplatnit je můžete na adrese',
  'privacy.rights.body2':
    '; odpovídáme ve lhůtách stanovených nařízením. Máte také právo podat stížnost u',
  'privacy.rights.authority': 'vašeho dozorového úřadu',
  'privacy.dpo.title': 'Pověřenec pro ochranu osobních údajů (DPO)',
  'privacy.dpo.body': 'S jakýmkoli dotazem k ochraně osobních údajů nebo pro kontakt s DPO:',
  'privacy.minors.title': 'Nezletilí',
  'privacy.minors.body':
    'Sytue One je služba pro organizace a profesní použití; není určena nezletilým a údaje nezletilých vědomě neshromažďujeme.',
  'privacy.changes.title': 'Změny těchto zásad',
  'privacy.changes.body':
    'Pokud tyto zásady aktualizujeme, změníme datum „poslední aktualizace“ a u podstatných změn vás budeme informovat prostřednictvím kanálů služby ještě před jejich účinností.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Podmínky služby — Sytue One',
  'meta.terms.description':
    'Podmínky služby Sytue One: poskytovatel, rozsah, účty a organizace, přijatelné použití, dostupnost, vaše data, duševní vlastnictví a rozhodné právo.',
  'terms.title': 'Podmínky služby',
  'terms.review.body':
    'Tyto podmínky popisují službu a její používání přesně tak, jak dnes funguje. Konkrétní smluvní ujednání (úroveň služeb, odpovědnost a příslušnost soudů) doplní konečná verze, kterou zreviduje náš právní tým.',
  'terms.provider.title': 'Kdo službu poskytuje',
  'terms.provider.body':
    'Sytue One poskytuje Sytue Projects, S.L. (španělské DIČ B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španělsko; zapsaná v obchodním rejstříku v Madridu, oddíl 8, list M-887153) z infrastruktury umístěné výhradně v Evropské unii (Scaleway, regiony fr-par a nl-ams, a vlastní zóna v Madridu); služba se řídí právem EU.',
  'terms.scope.title': 'Rozsah služby',
  'terms.scope.body':
    'Sytue One je sada pro produktivitu organizací: identita (Sytue ID), pošta, soubory, dokumenty, kalendář, kontakty a zprávy s videohovory. Služba se sjednává pro každou organizaci.',
  'terms.accounts.title': 'Účty a organizace',
  'terms.accounts.body':
    'Každá organizace spravuje své účty, skupiny a oprávnění prostřednictvím Sytue ID (SSO + MFA). Správa organizace odpovídá za přidávání a odebírání účtů a za způsob, jakým se služba v rámci těchto účtů používá.',
  'terms.use.title': 'Přijatelné použití',
  'terms.use.body':
    'Zavazujete se používat službu v souladu se zákonem a nepoužívat ji k nezákonné činnosti, spamu, šíření malwaru, porušování práv třetích stran ani k žádnému použití, které ohrožuje zabezpečení nebo dostupnost služby pro jiné organizace.',
  'terms.availability.title': 'Dostupnost a podpora',
  'terms.availability.body1':
    'Usilujeme o vysokou dostupnost a průběžně provádíme údržbu a vylepšení. Konkrétní závazky úrovně služeb (SLA), pokud se na váš tarif vztahují, jsou uvedeny ve smlouvě o poskytování služby. Podpora probíhá prostřednictvím',
  'terms.data.title': 'Vaše data',
  'terms.data.body1':
    'Obsah, který vaše organizace v sadě hostuje, patří vaší organizaci. Sada stojí na otevřených standardech (OIDC, JMAP, CalDAV, CardDAV, WebDAV), takže vaše data zůstávají přenositelná a můžete si je odnést. Zpracování osobních údajů popisuje stránka',
  'terms.ip.title': 'Duševní vlastnictví',
  'terms.ip.body':
    'Software Sytue One je vlastní dílo společnosti Sytue a je chráněn příslušnými právy duševního vlastnictví. Vlastnictví obsahu, který vaše organizace v sadě hostuje, zůstává vám; zpracováváme jej pouze za účelem poskytování služby.',
  'terms.liability.title': 'Odpovědnost',
  'terms.liability.body':
    'Vynakládáme veškeré úsilí na spolehlivou a bezpečnou službu. Příslušné záruky a omezení odpovědnosti jsou uvedeny ve smlouvě o poskytování služby; nic v těchto podmínkách nevylučuje odpovědnost, jejíž vyloučení zákon nepřipouští.',
  'terms.contact.title': 'Sjednání a kontakt',
  'terms.contact.body1':
    'Ohledně smluvních podmínek, ceny pro organizaci nebo jakéhokoli dotazu ke službě pište na',
  'terms.changes.title': 'Změny',
  'terms.changes.body':
    'Tyto podmínky můžeme aktualizovat, aby odrážely změny služby nebo právních předpisů. U podstatných změn vás budeme informovat prostřednictvím kanálů služby ještě před jejich účinností a aktualizujeme datum „poslední aktualizace“.',
  'terms.law.title': 'Rozhodné právo',
  'terms.law.body':
    'Služba se řídí právem Evropské unie a právem země poskytovatele. Konkrétní příslušnost soudů pro řešení sporů stanoví konečný text. Bez ohledu na to vám zůstává právo podat stížnost u dozorového úřadu pro ochranu osobních údajů.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suverénní evropská sada pro produktivitu. Identita, pošta, soubory, dokumenty, kalendář, chat, videohovory a PaaS, 100% v EU.',
  'seo.org.slogan': 'Vaše produktivita, suverénní a evropská.',
  'seo.website.alternateName': 'Sytue One — Evropský kancelářský balík',
  'seo.office.appName': 'Sytue One — Evropský kancelářský balík',
  'seo.software.description':
    'Suverénní evropská sada pro produktivitu: pošta (JMAP), soubory (WebDAV), společné dokumenty, kalendář (CalDAV), kontakty (CardDAV), chat, videohovory a PaaS. SSO se Sytue ID.',
  'seo.software.keywords':
    'evropský office, evropský kancelářský balík, textový editor, tabulky, prezentace, PDF editor, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Jednotné přihlášení (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Pošta, soubory, dokumenty, kalendář, kontakty, chat a videohovory',
  'seo.software.f3': 'Platforma pro nasazení a spravovaná data',
  'seo.software.f4': 'Data 100% v EU (Scaleway)',
  'seo.offer.description': 'Zkušební verze zdarma, bez platební karty.',
  'seo.downloads.description':
    'Nativní aplikace sady Sytue One pro počítač (macOS, Windows, Linux) a mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Zdarma',
  'home.pricing.personal.freeStorage': '5 GB pro jednu osobu',
  'home.pricing.personal.freeBody':
    'Pošta, soubory, fotky, dokumenty, kalendář, kontakty, poznámky a místnosti. Bez platební karty a bez časového omezení.',
  'home.pricing.personal.note':
    'Vaší organizací je váš e-mail: bez správy organizace, ERP ani Dashboards, a vše ostatní včetně Sytue Admin pro vaše integrace a migrace.',
  'home.pricing.personal.cta': 'Vytvořit bezplatný účet',
  'grid.orgOnly': 'Jen pro organizace',
  'grid.enDesarrollo': 'Ve vývoji',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na uživatele',
  'home.pricing.paidBody':
    'Pro organizace i pro jednotlivce. Celá sada, se Sytue ERP, Sytue Dashboards a Sytue Admin pro řízení vaší organizace.',
  'home.pricing.thirdParty':
    'Každý tarif umožňuje připojit vlastní úložiště: Google Drive, Microsoft OneDrive, bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), server WebDAV jako Nextcloud nebo Internxt, nebo váš NAS ve vlastních prostorách — bez otevřených portů, přes tunel Sytue. Zálohy a obnova dat uložených v připojených úložištích jsou odpovědností zákazníka (vás) a společnost Sytue® je zproštěna jakékoli odpovědnosti za ztrátu dat v úložištích připojených k Sytue®.',
  'home.pricing.soon': 'Již brzy',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na uživatele',
  'home.pricing.enterprise.support': 'S prémiovou podporou.',
  'home.pricing.education': 'Vzdělávací instituce: sleva 50 % na Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Evropský kancelářský balík',
  'home.office.title': 'Evropský kancelářský balík napsaný od základů',
  'home.office.body':
    'Docus, Calcus, Diapos a CertiPDF běží na vlastním kancelářském jádru Sytue — bez cizích jader — s přímou podporou DOCX, XLSX, PPTX, ODF a PDF v prohlížeči i nativních aplikacích.',
  'home.office.cta': 'Prozkoumat evropský kancelářský balík Sytue',
  'productPage.officeSuite.title': 'Součást evropského kancelářského balíku Sytue',
  'productPage.officeSuite.body':
    'Dokumenty, tabulky, prezentace i PDF sdílejí stejné evropské jádro, úložiště Drive a úpravy v reálném čase.',
  'productPage.officeSuite.link': 'Zobrazit celý evropský kancelářský balík',
  'meta.office.title': 'Evropský kancelářský balík — Sytue One (100 % v EU)',
  'meta.office.description':
    'Sytue One je suverénní evropský kancelářský balík v EU: dokumenty, tabulky, prezentace, PDF, e-mail a Drive. Kompatibilní s Wordem, Excelem, PowerPointem a ODF.',
  'office.overline': 'Evropský kancelářský balík',
  'office.h1': 'Evropský kancelářský balík vytvořený od základů v EU',
  'office.intro':
    'Dokumenty, tabulky, prezentace a PDF v jednom suverénním evropském kancelářském balíku propojeném s e-mailem, soubory v cloudu, kalendářem a videohovory. Otevírejte a ukládejte soubory Word, Excel, PowerPoint a OpenDocument v prohlížeči nebo nativních aplikacích.',
  'office.note':
    'Bezplatný osobní tarif (5 GB, bez karty). Vlastní jádro. Infrastruktura 100 % v EU.',
  'office.apps.title': 'Čtyři kancelářské editory a kompletní pracovní prostředí',
  'office.apps.subtitle':
    'Každý editor je napsán od základů v Sytue a ukládá automaticky na evropský Drive s historií verzí a společnými úpravami v reálném čase.',
  'office.apps.docs.summary':
    'Textový editor se styly, tabulkami, odkazy, hromadnou korespondencí, sledováním změn a exportem do DOCX, ODT a PDF.',
  'office.apps.sheets.summary':
    'Tabulkový procesor se vzorci, kontingenčními tabulkami, grafy, Řešitelem, makry a plnou kompatibilitou s XLSX, ODS a PDF.',
  'office.apps.slides.summary':
    'Prezentace s motivy organizace, prvky SmartArt, zobrazením prezentujícího a exportem do PPTX, ODP a PDF.',
  'office.apps.pdf.summary':
    'Nativní prohlížeč a editor PDF: poznámky, formuláře, podpisy, trvalá anonymizace a správa stránek.',
  'office.connected.title': 'Zbytek kanceláře integrovaný v základu',
  'office.compat.title': 'Otevřené formáty a skutečná kompatibilita',
  'office.compat.subtitle':
    'Pracujte plynule se soubory Microsoft Office a OpenDocument bez kompromisů v evropské suverenitě dat a otevřených standardech.',
  'office.compat.colApp': 'Aplikace',
  'office.compat.colRole': 'Kancelářská funkce',
  'office.compat.colFormats': 'Podporované formáty a standardy',
  'office.compat.docsRole': 'Textové dokumenty',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Tabulky',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentace',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Dokumenty PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formuláře, poznámky, podpisy, anonymizace',
  'office.compat.suiteRole': 'E-mail, soubory, kalendář a kontakty',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrace z Microsoft 365 a Google Workspace',
  'office.pillars.title': 'Proč zvolit Sytue jako evropský kancelářský balík',
  'office.pillars.engine.title': 'Vlastní evropské kancelářské jádro',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos a CertiPDF jsou původní software napsaný od nuly v EU společností Sytue Projects, S.L. — nikoli přeznačený fork cizího jádra.',
  'office.pillars.eu.title': '100 % provozováno v Evropské unii',
  'office.pillars.eu.body':
    'Všechna data zůstávají v evropských regionech Scaleway (Paříž a Amsterdam) a v naší on-premise zóně v Madridu podle GDPR, bez poddodavatelů mimo EHP a bez reklamních profilů.',
  'office.pillars.native.title': 'Web i skutečné nativní aplikace',
  'office.pillars.native.body':
    'Pracujte v libovolném prohlížeči nebo nainstalujte nativní aplikace pro Windows, macOS, Ubuntu a Linux a mobilní aplikace pro iOS a Android.',
  'office.pillars.migration.title': 'Asistovaná migrace a vlastní úložiště',
  'office.pillars.migration.body':
    'Přeneste e-maily, soubory, kalendáře a kontakty z Microsoft 365 nebo Google Workspace, případně připojte Google Drive, Microsoft OneDrive, Nextcloud, S3 nebo lokální NAS.',
  'office.faq.title': 'Časté otázky k evropskému kancelářskému balíku Sytue',
  'office.faq.q1': 'Co zahrnuje evropský kancelářský balík Sytue One?',
  'office.faq.a1':
    'Sytue One spojuje čtyři vlastní editory — Sytue Docus, Sytue Calcus, Sytue Diapos a Sytue CertiPDF — společně se Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms a Sytue ID pod jedním přihlášením.',
  'office.faq.q2': 'Je kompatibilní s Microsoft Office (Word, Excel, PowerPoint) a OpenDocument?',
  'office.faq.a2':
    'Ano. Docus, Calcus a Diapos otevírají, upravují a exportují formáty Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) i PDF. CertiPDF pracuje nativně se standardem PDF ISO 32000.',
  'office.faq.q3': 'Je tento evropský kancelářský balík zdarma, nebo kolik stojí?',
  'office.faq.a3':
    'K dispozici je trvale bezplatný tarif pro jednu osobu s 5 GB úložiště bez karty a bez časového omezení. Pro organizace stojí Pro 5 € na osobu měsíčně (200 GB, 50 % sleva pro školy) a Enterprise 25 € na osobu měsíčně (1 TB), bez DPH.',
  'office.faq.q4': 'Čím se kancelářské jádro Sytue liší od jiných evropských balíků?',
  'office.faq.a4':
    'Sytue nepřebaluje ani neforkuje cizí kancelářská jádra. Každý editor — Docus, Calcus, Diapos i CertiPDF — a každá služba jsou původní evropský software na otevřených protokolech.',
  'office.faq.q5': 'Kde jsou uloženy dokumenty a jak je zajištěn soulad s GDPR?',
  'office.faq.a5':
    'Veškerá spravovaná infrastruktura běží výhradně v EU: regiony Scaleway v Paříži (fr-par) a Amsterdamu (nl-ams) plus zóna on-premise v Madridu. Data jsou šifrována při přenosu (TLS 1.3) i v klidu a nikdy se neprodávají ani nepoužívají pro reklamu či trénování AI.',
  'office.faq.q6': 'Funguje v prohlížeči i jako desktopová aplikace pro Windows, macOS a Linux?',
  'office.faq.a6':
    'Ano. Celý balík funguje v moderních prohlížečích se společnými úpravami v reálném čase a nabízí nativní instalátory pro Windows, macOS, Ubuntu/Debian a Linux i aplikace pro iOS a Android.',
  'office.faq.q7': 'Jak může organizace přejít z Microsoft 365 nebo Google Workspace?',
  'office.faq.a7':
    'Sytue Admin obsahuje nástroje pro migraci e-mailů, souborů, kalendářů a kontaktů z Microsoft 365 nebo Google Workspace a každý tarif dovoluje připojit Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 nebo lokální NAS.',
};
