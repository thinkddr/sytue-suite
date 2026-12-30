/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hu: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Ugrás a tartalomra',
  'nav.office': 'Iroda',
  'nav.breadcrumb': 'Navigációs útvonal',
  'nav.products': 'Termékek',
  'nav.sovereignty': 'Szuverenitás',
  'nav.standards': 'Nyílt szabványok',
  'nav.pricing': 'Árak',
  'footer.office': 'Európai irodai csomag',
  'footer.pricing': 'Árak',
  'home.pricing.title': 'Három csomag, a teljes programcsomag',
  'home.pricing.body':
    'Mindhárom csomagban ugyanazok a termékek: csak a felhasználónkénti tárhely különbözik. Nincsenek lebutított kiadások.',
  'home.pricing.tax': 'áfa nélkül',
  'home.pricing.per': '/Felhasználó/Hó',
  'home.pricing.cta': 'Kapcsolatfelvétel az értékesítéssel',
  'home.pricing.commitment.title': 'Élethosszig tartó vállalás',
  'home.pricing.commitment.body':
    'A felhasználónkénti ár négyévente 0,50 €-val nő, és semmi más nem változik: élethosszig. Ezt a csatlakozás napjától tudja, és nem változik.',
  'home.pricing.included.title': 'Egyetlen kiadás',
  'home.pricing.included.body':
    'Nincsenek funkciónkénti csomagok, szintek és lebutított kiadások: a teljes programcsomag benne van a felhasználónkénti árban, mindenkinek ugyanazokkal a funkciókkal.',
  'home.pricing.metered.title': 'Mit számlázunk külön',
  'home.pricing.metered.body': 'A többlettárhelyet: használat szerint vagy blokkokban.',
  'home.pricing.storage.title': 'A tárhely közös',
  'home.pricing.storage.body':
    'Minden személy kvótája hozzáadódik a szervezetéhez: amit valaki nem használ ki, azt a többiek használhatják. A felhasználónkénti kvóta a szervezeten belül módosítható is.',
  'home.pricing.more': 'Részletes árak, kalkulátorral',
  'meta.pricing.title': 'Árak — Sytue One',
  'meta.pricing.description':
    'Három csomag a teljes programcsomaggal, felhasználónkénti havi áron. Számolja ki, mennyibe kerül a Sytue One a szervezetének.',
  'pricing.calc.title': 'Mennyibe kerülne?',
  'pricing.calc.body': 'Válasszon csomagot, és adja meg, hányan fogják használni.',
  'pricing.calc.plan': 'Csomag',
  'pricing.calc.seats': 'Felhasználók száma',
  'pricing.calc.seatsHelp': 'Minden saját fiókkal rendelkező személy egy felhasználó.',
  'pricing.calc.education': 'Oktatási intézmény',
  'pricing.calc.perUser': 'Felhasználónként havonta',
  'pricing.calc.total': 'Összesen havonta',
  'nav.downloads': 'Letöltések',
  'nav.aria': 'Webhely-navigáció',
  'nav.ariaMobile': 'Mobilnavigáció',
  'nav.home': 'Sytue One — Kezdőlap',
  'nav.openMenu': 'Menü megnyitása',
  'nav.closeMenu': 'Menü bezárása',
  'theme.toLight': 'Váltás világos módra',
  'theme.toDark': 'Váltás sötét módra',
  'lang.label': 'Nyelv',
  'cta.start': 'Ingyenes kezdés',
  'cta.signIn': 'Bejelentkezés',
  'cta.seeSuite': 'A programcsomag megtekintése',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — A szuverén európai produktivitási programcsomag',
  'meta.home.description':
    'Sytue One: a szuverén európai produktivitási programcsomag. Identitás, levelezés, fájlok, dokumentumok, naptár és csevegés, 100%-ban az EU-ban, nyílt szabványokra építve.',
  'home.hero.lead': 'Az Ön produktivitása,',
  'home.hero.accent': 'szuverén és európai',
  'home.hero.subtitle':
    'Levelezés, fájlok, dokumentumok, naptár, csevegés és videohívások — egyetlen alkalmazásba integrálva, teljes egészében az EU-ban tárolva.',
  'home.hero.note': 'Bankkártya nem szükséges. Adatok a Scalewaynél (EU). Támogatott migráció.',
  'home.privacy.title': 'Az Ön munkája az Öné. Ahogy a magánszférája is.',
  'home.privacy.body':
    'Nem adjuk el az Ön adatait, és nem használjuk őket hirdetési profilok létrehozására.',
  'home.privacy.anonymity':
    'A Sytue Analytics összesített statisztikákkal, követősütik nélkül és naponta változó, webhelyenként elkülönített, álnevesített látogatóazonosítókkal védi az Ön magánszféráját.',
  'home.privacy.account':
    'A programcsomag használatához fiókadatokra és hozzáférési naplókra van szükségünk, hogy biztosíthassuk a szolgáltatást és fenntarthassuk annak biztonságát.',
  'home.privacy.link': 'Így védjük az Ön magánszféráját',
  'home.stats.aria': 'Európai jelenlét',
  'home.stats.regions': 'EU-régiók (fr-par · nl-ams · saját zóna Madridban)',
  'home.stats.apps': 'Alkalmazás egyetlen identitás mögött',
  'home.stats.standards': 'Nyílt szabványok: OIDC, JMAP, CalDAV, CardDAV és WebDAV',
  'home.products.title': 'Egy programcsomag, egy élmény',
  'home.products.subtitle':
    'Minden termék ugyanazt a dizájnt, identitást és keretet használja. Egyetlen alkalmazásként néznek ki és működnek.',
  'home.integration.title': 'Integráció, ahogyan egy programcsomagnak működnie kell',
  'home.integration.subtitle':
    'Egy regisztráció mindent megnyit. Automatikus felhasználókiosztás (SCIM) a Sytue ID-ból.',
  'home.integration.sso.title': 'Egyszeri bejelentkezés',
  'home.integration.sso.body':
    'Egy identitás (Sytue ID) a teljes programcsomaghoz. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Közös keret',
  'home.integration.shell.body':
    'Felső sáv, alkalmazásváltó, keresés és globális értesítések minden termékben.',
  'home.integration.cross.title': 'Alkalmazásokon átívelő műveletek',
  'home.integration.cross.body':
    'Csatoljon fájlt a Drive-ból a Mailben, alakítson egy e-mailt Calendar-eseménnyé, és ossza meg a Roomsban, a munka megszakítása nélkül.',
  'home.sovereignty.title': 'Valódi szuverenitás',
  'home.sovereignty.body':
    'Ez nem marketingígéret, hanem architektúra. Az infrastruktúra kizárólag európai régiókban fut, és minden nyílt, auditálható protokollokra épül, hátsó ajtók nélkül.',
  'home.sovereignty.link': 'Miért nyílt szabványok',
  'home.sovereignty.eu.title': '100%-ban az EU-ban',
  'home.sovereignty.eu.body':
    'A teljes infrastruktúra az EU-ban: Scaleway (fr-par / nl-ams) és egy saját zóna Madridban. Személyes adatokhoz nincsenek amerikai szolgáltatók.',
  'home.sovereignty.gdpr.title': 'GDPR-megfelelés',
  'home.sovereignty.gdpr.body':
    'Adatfeldolgozási szerződés (DPA), adatkezelési nyilvántartás, eljárásrend az érintetti kérelmekhez (DSR) és megőrzési idők. Titkosítás átvitel közben (TLS 1.3), tárolva és opcionális posztkvantum, végpontok között titkosított széffel.',
  'home.sovereignty.lockin.title': 'Nincs bezártság',
  'home.sovereignty.lockin.body':
    'Nyílt szabványokra építve: OIDC, JMAP, CalDAV, CardDAV és WebDAV. Adatai hordozhatók maradnak.',
  'home.standards.overline': 'A Sytue saját fejlesztése',
  'home.standards.title': 'Nyílt szabványokra építve',
  'home.standards.body':
    'Minden Sytue-termék saját fejlesztés, Go és Astro + Preact nyelven írva nyílt protokollokra (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Nincsenek harmadik féltől származó motorok: adatai hordozhatók, programcsomagja szuverén.',
  'home.cta.title': 'Vegye vissza az irányítást a munkája felett',
  'home.cta.body':
    'Kezdje el szervezetével még ma. Támogatott migráció a Google Workspace-ből vagy a Microsoft 365-ből.',
  'home.cta.primary': 'Szervezet létrehozása',
  'home.cta.secondary': 'Kapcsolatfelvétel az értékesítéssel',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Részletek',
  'product.mail.blurb':
    'Privát, európai levelezés JMAP-on keresztül — nyomkövetők és hirdetések nélkül.',
  'product.drive.blurb': 'Fájlok és együttműködés saját márkanév alatt.',
  'product.docs.blurb':
    'Közös dokumentumok stílusokkal, rajzokkal, hivatkozásokkal és PDF-exporttal.',
  'product.calendar.blurb': 'CalDAV-naptár, amely összekapcsolódik a programcsomag többi részével.',
  'product.contacts.blurb': 'CardDAV-névjegyek, az egész szervezetben megosztva.',
  'product.notes.blurb':
    'Jegyzetfüzetek, napló, teendők és tollas rajzolás — titkosítva, offline is.',
  'product.photos.blurb': 'Fotógaléria és roncsolásmentes képszerkesztő rétegekkel és vektorokkal.',
  'product.rooms.blurb': 'Titkosított csatornák, üzenetek és csapat-videohívások egy helyen.',
  'product.cast.blurb':
    'Igény szerinti videó és élő közvetítés: feltöltés, adás és megosztás, az EU-ban.',
  'product.pages.blurb':
    'Weboldalak és webáruházak a vállalkozása számára, az igényei szerint megtervezve és az EU-ban közzétéve.',
  'product.bases.blurb': 'Interaktív jelentések, külső adatok és közös táblák, az EU-ban.',
  'product.cloud.blurb': 'Telepítési és felügyelt adatplatform az EU-ban.',
  'product.id.blurb': 'Egyetlen identitás (SSO + MFA) a Sytue ID-val.',
  'product.one.blurb':
    'A programcsomag kezdőlapja: alkalmazások, gyorsműveletek, legutóbbi tevékenység és értesítések.',
  'product.sheets.blurb':
    'Táblázatok képletekkel, külső adatokkal és diagramokkal, sok kéz általi szerkesztéssel.',
  'product.slides.blurb': 'Bemutatók az Ön márkájával, témákkal és előadói nézettel.',
  'product.pdf.blurb':
    'PDF-ek olvasása, jegyzetelése, aláírása és rendezése úgy, hogy nem hagyják el Európát.',
  'product.console.blurb':
    'Szervezeti adminisztráció: emberek, hozzáférés, megfelelés és naplózás.',
  'product.erp.blurb':
    'Huszonnégy modul és kettős könyvvitel, amelyet az adatbázis nem enged kibillenni az egyensúlyból.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'A teljes programcsomag',
  'productPage.features': 'Minden, amire a(z) {name} képes',
  'productPage.featuresPlanned': 'Mire lesz képes a(z) {name}',
  'productPage.builtOn': 'Alapja: {standard}',
  'productPage.fromScratch':
    'A Docus, Calcus, Diapos és CertiPDF szerkesztője a semmiből íródott: saját Sytue motor, nem harmadik féltől származó integráció.',
  'productPage.shot':
    'A(z) {name} főképernyője, pontosan úgy, ahogy bejelentkezés után megjelenik.',
  'productPage.shotFeatures': 'A(z) {name} munka közben, a funkciókkal a képernyőn.',
  'productPage.open': '{name} megnyitása',
  'productPage.enDesarrollo': 'Ez a termék fejlesztés alatt áll: még nem érhető el.',
  'productPage.included':
    'A Sytue One része: egy identitás (Sytue ID) és egyetlen regisztráció hozzáférést ad minden termékhez. Adatok 100%-ban az EU-ban (Scaleway), nyílt szabványokon keresztül hordozhatóan.',
  'product.mail.tagline': 'Privát, európai levelezés nyomkövetők és hirdetések nélkül.',
  'product.mail.standard': 'JMAP (nyílt szabvány)',
  'product.mail.p1':
    'Gyors beérkező mappa szálakkal, címkékkel, szűrőkkel, szundival és mentett keresésekkel.',
  'product.mail.p2': 'Külső fiókok csatlakoztatása (Gmail, Outlook, Yahoo, iCloud, IMAP és POP3).',
  'product.mail.p3': 'Opcionális posztkvantum széf, Drive-mellékletek és Calendar-hivatkozások.',
  'product.mail.p4':
    'Titkosítás átvitel közben (TLS 1.3). A Sytue infrastruktúrája az EU-ban található. A külső szolgáltatások helye a szolgáltatójuktól függ.',
  'product.drive.tagline': 'Fájljai és együttműködése a szervezete márkaneve alatt.',
  'product.drive.standard': 'WebDAV (nyílt szabvány)',
  'product.drive.p1':
    'Feltöltés, rendszerezés és megosztás ellenőrzött hivatkozásokkal (jogosultság és lejárat).',
  'product.drive.p2': 'Kliensoldali, posztkvantum titkosított széf, a Sytue ID-jával feloldva.',
  'product.drive.p3':
    'Külső tárhely csatlakoztatása: Google Drive, OneDrive, S3, WebDAV vagy saját NAS.',
  'product.drive.p4':
    'Európai régiókban futó S3-tárhely beépített megjelenítőkkel és PDF-eszközökkel.',
  'product.docs.tagline':
    'Dokumentumok valós idejű közös szerkesztéssel, teljes tördeléssel és nyílt formátumokkal.',
  'product.docs.standard': 'ODF/OOXML formátumok és valós idejű közös szerkesztés',
  'product.docs.p1':
    'Közös írás élő jelenléttel, szálakba rendezett megjegyzésekkel és változáskövetéssel.',
  'product.docs.p2': 'Egyéni stílusok, többszakaszos oldalak, egyenletek, rajzok és hivatkozások.',
  'product.docs.p3': 'Szervezeti sablonok, arculati témák és akadálymentes PDF/UA-1 exportálás.',
  'product.docs.p4':
    'Word- és OpenDocument-fájlok megnyitása; minden az Ön európai Drive-jában mentve.',
  'product.calendar.tagline': 'Az Ön naptára, a programcsomag többi részéhez kapcsolva.',
  'product.calendar.standard': 'CalDAV (nyílt szabvány)',
  'product.calendar.p1': 'Napi, egyéni többnapos, heti, havi és napirend nézet második időzónával.',
  'product.calendar.p2':
    'Ismétlődő események, ütközésfigyelmeztetés, megosztott elérhetőség és natív emlékeztetők.',
  'product.calendar.p3': 'Események létrehozása közvetlenül egy Mail-levélből vagy jegyzetből.',
  'product.calendar.p4': 'Bármely CalDAV-klienssel működik.',
  'product.contacts.tagline': 'Szervezete névjegyei, megosztva és hordozhatóan.',
  'product.contacts.standard': 'CardDAV (nyílt szabvány)',
  'product.contacts.p1': 'Közös címjegyzék az egész szervezetben, a legutóbbi kapcsolatokkal.',
  'product.contacts.p2': 'Importálás és exportálás vCard és CSV formátumban.',
  'product.contacts.p3':
    'Ismétlődések egyesítése adatvesztés nélkül és hiányos adatlapok kiszűrése.',
  'product.contacts.p4': 'Bármely CardDAV-klienssel működik.',
  'product.notes.tagline': 'Minden, amit meg szeretne őrizni, egy helyen és a saját kezében.',
  'product.notes.standard': 'Saját modell nyílt szabványokon (saját REST API)',
  'product.notes.p1':
    'Egymásba ágyazott jegyzetfüzetek, napló, egységes teendők és szabad, oszlopos vagy listanézet.',
  'product.notes.p2':
    'Blokkszerkesztő, tollas rajzolás és hivatkozások a Drive, Docus, Calendar, Rooms és más jegyzetek elemeire.',
  'product.notes.p3': 'Végpontok közötti titkosítás: a kulcsa soha nem hagyja el az eszközét.',
  'product.notes.p4':
    'Offline rögzítés és teljes kontroll afelől, mi kerül a programcsomag keresésébe.',
  'product.rooms.tagline': 'Csatornák, üzenetek és csapat-videohívások egységesen.',
  'product.rooms.standard':
    'Végpontok között titkosított üzenetküldés (Matrix) és WebRTC-hívások (LiveKit)',
  'product.rooms.p1':
    'Végpontok között titkosított csatornák, közvetlen üzenetek és szervezetek közötti csevegések.',
  'product.rooms.p2': 'Minden csatornába beépített videohívások és hangüzenetek.',
  'product.rooms.p3':
    'Említések, emlékeztetők, mentett válaszok és egységes értesítések a csomagban.',
  'product.rooms.p4':
    'Kereshető előzmények, offline olvasás és Drive-integráció a teljes Sytue One-ban.',
  'product.cloud.p4': 'Egyéni domainek automatikus TLS-sel.',
  'product.cloud.p3': 'Felügyelt S3-tárhely és függvények.',
  'product.cloud.p2': 'Postgres-adatbázis automatikus REST API-val.',
  'product.cloud.p1': 'Előnézet minden PR-hez és azonnali visszaállítás.',
  'product.cloud.standard': 'Kubernetes-natív PaaS',
  'product.cloud.tagline': 'Kódja telepítve, adatai felügyelve, az Európai Unióban.',
  'product.id.tagline': 'Egy identitás a teljes programcsomaghoz. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (nyílt szabvány)',
  'product.id.p1': 'Egyszeri bejelentkezés minden termékbe — a titkosított széfet is feloldja.',
  'product.id.p2':
    'Hozzáférési kulcsok (WebAuthn), TOTP-alapú MFA és igazolt mobilos bejelentkezés.',
  'product.id.p3': 'Automatikus felhasználókiosztás (SCIM) és SAML-föderáció a címtárából.',
  'product.id.p4': 'Profil, munkamenetek, önkiszolgáló adatexport és fiókkezelés egy helyen.',
  'product.one.tagline': 'A teljes Sytue One egy kattintásnyira, ugyanazon az ajtón át.',
  'product.one.standard': 'Egyetlen bejelentkezés (Sytue ID) a teljes programcsomaghoz',
  'product.one.p1':
    'Testreszabható indító az alkalmazásaival, olvasatlanszámlálókkal és csatlakoztatott eszközökkel.',
  'product.one.p2':
    'Keresés a teljes programcsomagban és parancspaletta (⌘K) szűrőkkel és számológéppel.',
  'product.one.p3':
    'Mai megbeszélések csatlakozási linkkel, olvasatlan levelek, világórák, tárhelymérő és legutóbbi munkák.',
  'product.one.p4': 'Natív asztali és mobilalkalmazások, amelyek fiók nélkül, offline is működnek.',
  'product.sheets.tagline': 'Értelmes számok egy táblázatban, amely együtt dolgozik Önnel.',
  'product.sheets.standard': 'ODF/OOXML formátumok és valós idejű közös szerkesztés',
  'product.sheets.p1': 'Több mint 850 képlet, Névkezelő, Gyorselemzés és képletellenőrzés.',
  'product.sheets.p2':
    'Külső adatok behozatala és átalakítása SQL-adatbázisokból, API-kból és a Sytue Dashboardsból.',
  'product.sheets.p3': 'Haladó kimutatások, idővonalak, szeletelők és több mint 15 diagramtípus.',
  'product.sheets.p4': 'Exportálás ODS, XLSX és PDF formátumba; Excel-fájlok megnyitása.',
  'product.slides.tagline': 'Mesélje el a történetet; a dia lépést tart.',
  'product.slides.standard': 'ODF/OOXML formátumok és valós idejű közös szerkesztés',
  'product.slides.p1': 'Egyéni témák, elrendezések és diaminták a szervezete arculatával.',
  'product.slides.p2':
    'Előadói nézet jegyzetekkel, lézermutatóval, élő tollal és Cast-közvetítéssel.',
  'product.slides.p3':
    '62 alakzat, egyéni vektorösszevonás, effektusok, diagramok, SmartArt és egyenletek.',
  'product.slides.p4': 'Exportálás ODP, PPTX és PDF formátumba; PowerPoint-fájlok megnyitása.',
  'product.pdf.tagline': 'PDF az elejétől a végéig, a böngészőben és a natív alkalmazásokban.',
  'product.pdf.standard':
    'PDF (ISO 32000) szabványos megjegyzésekkel, űrlapokkal és eIDAS-aláírásokkal',
  'product.pdf.p1': 'Kényelmes olvasás, kiemelés, megjegyzés, rajzolás, mérés és összehasonlítás.',
  'product.pdf.p2':
    'Aláírás saját tanúsítvánnyal, külső aláírások kérése és visszavonás-ellenőrzés.',
  'product.pdf.p3':
    'Vizuális oldalrendező: egyesítés, szétválasztás, összefűzés, füzet, vágás és vízjel.',
  'product.pdf.p4': 'Űrlapok, végleges kitakarás, OCR, jelszavak és teljes helyi széftámogatás.',
  'product.console.tagline': 'A programcsomag irányítása egyetlen képernyőről.',
  'product.console.standard': 'SCIM, SAML és OpenID Connect (nyílt szabványok)',
  'product.console.p1':
    'Felhasználók, statikus és dinamikus csoportok, szerepkörök és modulonkénti ERP-jogosultságok.',
  'product.console.p2':
    'SSO a szolgáltatójával, SCIM-felhasználókiosztás és külső hozzáférési szabályzatok.',
  'product.console.p3':
    'Feltételes hozzáférési szabályok, megbízható eszközök és jóváhagyáshoz kötött kiemelt hozzáférés.',
  'product.console.p4':
    'GDPR-adatkezelési nyilvántartások, jogi megőrzési kötelezettségek és SIEM-be exportálható auditnapló.',
  'product.erp.tagline': 'A teljes ERP, a modellkatalógus mint adatfájl.',
  'product.erp.standard': 'Kettős könyvvitel, JSON-modellkatalógus és egyetlen REST API',
  'product.erp.p1':
    'Huszonnégy modul és harminchat modell: partnerek, értékesítés, beszerzés, készlet, gyártás, számlázás, könyvelés, projektek és HR.',
  'product.erp.p2':
    'VERI*FACTU láncolás, Facturae és UBL e-számlák, Norma 43 banki import és beépített kassza (POS).',
  'product.erp.p3':
    'A pénzösszegek egész centben tárolódnak, soha nem lebegőpontosan, és az egyensúlyt az adatbázis kényszeríti ki.',
  'product.erp.p4':
    'A lekönyvelt tételek érinthetetlenek: egy újabb tétellel javíthatók, és éppen ez különbözteti meg a főkönyvet a táblázattól.',
  'product.one.f1':
    'Testreszabható indító a csomag összes alkalmazásával (átrendezés, elrejtés, jelvények) és a szervezete által csatlakoztatott külső eszközökkel.',
  'product.one.f2':
    'Gyorsműveletek: e-mail írása, új dokumentum, feltöltés a Drive-ba, esemény, névjegy, jegyzet vagy csatorna létrehozása.',
  'product.one.f3':
    'Kezdőlap csatlakozható megbeszélésekkel, visszaszámlálóval, holnapi és heti napirenddel, olvasatlan levelekkel, világórákkal és tárhelyhasználattal.',
  'product.one.f4':
    'Globális keresés és parancspaletta (⌘K / Ctrl+K) alkalmazás- és dátumszűrőkkel, legutóbbi keresésekkel, portálparancsokkal és beépített számológéppel.',
  'product.one.f5':
    'Legutóbbi tevékenység a teljes programcsomagban rögzítéssel és eltávolítással, valamint keresés és szűrés a Tevékenység nézetben.',
  'product.one.f6':
    'Közös értesítési központ az összes szervezetében, kereséssel, ismétlődések csoportosításával, tömeges olvasottként jelöléssel és lejáró egyéni állapottal.',
  'product.one.f7':
    'Önkiszolgáló „Adatok áthozatala” varázsló levelek, fájlok, naptár és névjegyek importálásához a Google Workspace-ből vagy a Microsoft 365-ből.',
  'product.one.f8':
    'Egyetlen bejelentkezés feloldja a posztkvantum titkosított széfet a Drive, Mail, Photos, Notepads és Rooms alkalmazásokban.',
  'product.one.f9':
    'Eszközök csatlakoztatása: profil iPhone-ra és Macre, Androidra és asztali gépre két lépésben.',
  'product.one.f10':
    'Natív asztali és mobilalkalmazások interaktív rendszerwidgetekkel, automatikus frissítésekkel és fiók nélküli, teljes offline használattal.',
  'product.one.f11': 'Üdvözlő varázsló, amely kézikönyvek nélkül felkészíti a szervezetet.',
  'product.mail.f1':
    'Beszélgetésszálak olvasással, válasszal, mellékletként továbbítással, szálon belüli kereséssel és teljes szál nyomtatásával.',
  'product.mail.f2':
    'Mappák, színes címkék, kiemelt feladók, mentett és legutóbbi keresések, valamint operátorok (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatikus szabályok beérkezéskor vagy meglévő leveleken, szundi, szálak némítása, beszélgetések kitűzése és válasz nélküli emlékeztetők.',
  'product.mail.f4':
    'Ütemezett küldés (azonnali küldéssel is), „Küldés visszavonása”, küldés és archiválás, valamint offline írási várólista.',
  'product.mail.f5':
    'Több aláírás, mentett válaszsablonok, feladói álnevek és automatikus szabadságüzenet.',
  'product.mail.f6': 'Megosztott és delegált postafiókok olvasási és küldési jogosultsággal.',
  'product.mail.f7':
    'Formázott szerkesztő Drive-mellékletekkel fájlmásolás nélkül, fotók átméretezésével, húzással és külső címzettekre vonatkozó figyelmeztetéssel.',
  'product.mail.f8':
    'Távoli tartalom alapértelmezésben tiltva, nyomkövető-számláló, megtévesztő hivatkozások figyelmeztetése és egykattintásos leiratkozás listákról.',
  'product.mail.f9':
    'Feladó-hitelesítés (SPF, DKIM, DMARC) és aláírt levelek (PGP és S/MIME) ellenőrzése és jelölése; nyers fejlécek és eredeti .eml nézet.',
  'product.mail.f10':
    'Opcionális postafiók a posztkvantum titkosított széfben keresőoperátorokkal, szabályokkal és Drive-integrációval.',
  'product.mail.f11':
    'Külső fiókok a Mailen belül: csatlakoztasson Gmail-, Outlook-, Yahoo-, iCloud-, IMAP- és POP3-fiókokat a Sytue-postafiókja mellé.',
  'product.mail.f12':
    'Hozzáférés Thunderbirdből, Outlookból, Apple Mailből vagy telefonról is, alkalmazásjelszavakkal.',
  'product.mail.f13':
    'Mellékletek előnézete letöltés nélkül, összes melléklet letöltése ZIP-ben és hitelesítő kódok másolása egy kattintással.',
  'product.mail.f14':
    'Címzettcímkék egy kattintásra a Contactstól, automatikus titkos másolat sok címzettnél, és figyelmeztetés, ha melléklet nélkül említi a „csatolva” szót.',
  'product.mail.f15':
    'Postafiók rendbetétele: egy feladó összes levelének törlése, legnagyobb helyfoglalók megtekintése, valamint tömeges áthelyezés vagy letöltés.',
  'product.mail.f16':
    'Szabályok közvetlenül egy megnyitott levélből, a kuka ürítése egy lépésben, kompakt listanézet és billentyűparancsok a „?” billentyűvel.',
  'product.drive.f1':
    'Saját meghajtó, csapatmeghajtók, velem megosztott, kitűzött mappák, legutóbbiak, kedvencek és kereshető kuka tömeges visszaállítással.',
  'product.drive.f2':
    'Feltöltés húzással vagy beillesztéssel, névütközési figyelmeztetés, feltöltés megszakítása, áthelyezés/átnevezés visszavonása és tömeges műveletek.',
  'product.drive.f3':
    'Megosztási hivatkozások két szinttel (megtekintés vagy szerkesztés), jelszóval és lejárattal, valamint érzékenységi címkék a nem kívánt nyilvános linkek tiltásához.',
  'product.drive.f4':
    'Verzióelőzmények visszaállítással és egymás melletti verzió-összehasonlítással.',
  'product.drive.f5':
    'Beépített megjelenítők letöltés nélkül: képek nagyítással, forgatással és diavetítéssel, formázott Markdown, CSV-táblák, PDF és ZIP előnézet/kicsomagolás.',
  'product.drive.f6':
    'Egyszerű szöveges fájlok helyben létrehozása és szerkesztése, vagy irodai dokumentumok megnyitása a Docus, Calcus, Diapos és CertiPDF alkalmazásokban.',
  'product.drive.f7':
    'PDF-oldalak rendezése közvetlenül a Drive-ból: kijelölés, átrendezés, törlés, forgatás, számozás, vízjel, élőfejek és élőlábak.',
  'product.drive.f8':
    'Kliensoldali posztkvantum titkosított széf (age-MLKEM768-X25519), egyszeri feloldással a Sytue ID-val és a csomagban megosztva.',
  'product.drive.f9':
    'Saját tárhely csatlakoztatása: Google Drive, Microsoft OneDrive, S3-tárolók, WebDAV vagy helyi NAS Sytue-alagúton keresztül.',
  'product.drive.f10':
    'Tárhelyeszközök: fájltípus szerinti szűrés, mappaméretek, duplikátumkereső, legnagyobb helyfoglalók és mappalista exportálása CSV-be.',
  'product.drive.f11':
    'Megosztás egy Rooms-csatornára, csatolás a Mailben a fájl megkettőzése nélkül, vagy videó másolása közvetlenül a Sytue Castba.',
  'product.drive.f12':
    'WebDAV-hozzáférés és natív asztali kliens a rendszer fájlkezelőjébe integrálva.',
  'product.drive.f13': 'S3-tárhely európai régiókban, a kvótája mindig látható.',
  'product.drive.f14':
    'Offline várólista a natív alkalmazásban és keresés a teljes programcsomagban.',
  'product.docs.f1':
    'Valós idejű közös szerkesztés élő jelenléttel, Tevékenység panellel és közvetlen hang- vagy videohívásokkal a dokumentumból.',
  'product.docs.f2':
    'Lapfüles menüszalag: Kezdőlap, Beszúrás, Elrendezés, Hivatkozások, Levelezés és Korrektúra.',
  'product.docs.f3':
    'Egyéni bekezdés- és karakterstílusok, kiskapitális, betűköz, szegélyek és árnyékolás, aláhúzási stílusok, dupla áthúzás és szövegeffektusok.',
  'product.docs.f4':
    'Teljes oldaltördelés: többszakaszos oldalak egyéni mérettel és margókkal, első és páros élőfejek/élőlábak, fedőlapok, iniciálék, sorszámozás, automatikus elválasztás és nem látható jelek (¶).',
  'product.docs.f5':
    'Vektoros rajzszerkesztő, 62 Office-alakzat (28 sárga fogantyúval és színátmenettel), SmartArt, diagramok, körbefuttatható szövegdobozok és képek fényerő/kontraszt/átszínezés beállításai.',
  'product.docs.f6':
    'Táblázatok 24 stílusú galériával, rendezéssel, szöveg táblázattá alakításával és viszont, valamint beágyazott Power BI-jelentésekkel.',
  'product.docs.f7':
    'Egyenletszerkesztő, könyvjelzők, belső hivatkozások, összecsukható vázlat, tartalom-, ábra- és táblázatjegyzék, lábjegyzetek és idézetek MLA, Chicago, ISO 690 és IEEE stílusban.',
  'product.docs.f8': 'Levelezés: körlevél-adatösszevonás levelekhez, borítékokhoz és címkékhez.',
  'product.docs.f9':
    'Szálakba rendezett megjegyzések, változáskövetés, két verzió egymás melletti összehasonlítása és személyenként védett szakaszok.',
  'product.docs.f10':
    'Írás és akadálymentesség: reguláris kifejezéses keresés és csere, automatikus javítás, szószámcél, olvashatósági pontszám, fókuszmód, felolvasás és akadálymentesség-ellenőrző.',
  'product.docs.f11':
    'Verziózott szervezeti sablonok, újrahasználható blokkok, egy kattintással frissíthető arculati témák és jelszóval, lejárattal védett nyilvános hivatkozások.',
  'product.docs.f12':
    'Opcionális MI-asszisztens átfogalmazáshoz, fordításhoz vagy összefoglaláshoz, csak ha a szervezete engedélyezi.',
  'product.docs.f13':
    'Exportálás ODT, DOCX, akadálymentes PDF/UA-1, HTML és Markdown formátumba; Word- és OpenDocument-fájlok megnyitása a Drive-ból.',
  'product.docs.f14': 'Élőfejek, élőlábak, egyéni oldalszámozás, szimbólumok és vízjelek.',
  'product.docs.f15': 'Automatikus mentés az Ön európai Drive-jába, teljes verzióelőzményekkel.',
  'product.sheets.f1':
    'Több mint 850 képlet környezetfüggő súgóval, azonnali újraszámítással és Névkezelővel (munkafüzet- vagy munkalapszinten).',
  'product.sheets.f2':
    'Képletellenőrzés: képletek megjelenítése, előzmények és függőségek nyomkövetése, lépésenkénti kiértékelés, Figyelőablak, osztott ablakok és Ugrás irányítottan.',
  'product.sheets.f3':
    'Formázás: cellastílusok, feltételes formázás (átlagok, dátumok, ikonok, sávok), dupla és könyvelési aláhúzás, szövegforgatás, zsugorítás igazításhoz és területi számformátumok.',
  'product.sheets.f4':
    'Adateszközök: Gyorselemzés (Ctrl+Q), példaalapú Villámkitöltés, sorozatkitöltés, Előrejelzési munkalap, konszolidálás, oszlopstatisztikák, jelölőnégyzetek és adatérvényesítés.',
  'product.sheets.f5':
    'Személyes, elnevezett szűrőnézetek, irányított szűrő feltételekkel, többoszlopos rendezés, valamint rendezés és szűrés szín vagy ikon szerint.',
  'product.sheets.f6':
    'Diagramok: vízesés, hisztogram, Pareto, tölcsér, dobozdiagram, fatérkép, napkitörés, buborék, tőzsde, kimutatásdiagramok, értékgörbék, trendvonalak, hibasávok és másodlagos tengelyek.',
  'product.sheets.f7':
    'Kimutatások számított mezőkkel és elemekkel, csoportosítással, eltérésekkel, rangsorokkal, idővonalakkal, szeletelőkkel és részletezéssel.',
  'product.sheets.f8':
    'Külső adatok: adatok behozatala, lépésenkénti átalakítása és frissítése PostgreSQL, MySQL, MariaDB, SQL Server, REST API-k és a Sytue Dashboards forrásaiból.',
  'product.sheets.f9':
    'Solver a célt teljesítő érték megtalálásához, valamint felhasználói szkriptek és makrók.',
  'product.sheets.f10':
    'Alakzatok és képek a munkalapon: 62 Office-alakzat sárga fogantyúkkal, színátmenetek, tükröződés, ragyogás, térhatás és képbeállítások.',
  'product.sheets.f11':
    'Védett munkalapok személyenként szerkeszthető tartományokkal, cellákhoz rögzített megjegyzésekkel és valós idejű együttműködéssel, jelenléttel.',
  'product.sheets.f12':
    'Nyomtatási beállítások: nyomtatási terület, ismétlődő fejlécsorok/-oszlopok, margók, papírméret és oldalakhoz igazított méretezés.',
  'product.sheets.f13':
    'Keresés a teljes munkafüzetben, aktív sor és oszlop kiemelése, valamint munkalapok elrejtése és megjelenítése.',
  'product.sheets.f14':
    'Exportálás ODS, XLSX és PDF formátumba; Excel- és Calc-fájlok megnyitása a Drive-ból.',
  'product.slides.f1':
    'Egyéni témák és paletták a szervezete arculatával, egyéni diaelrendezések, diaminta-szerkesztés és kontrasztfigyelmeztetések.',
  'product.slides.f2':
    '62 Office-alakzat sárga fogantyúkkal, egyéni alakzat-összevonás és szabadkézi rajzolás, színátmenetek, SmartArt, diagramok, összekötők és egyenletek.',
  'product.slides.f3':
    'Vizuális effektusok alakzatokon, képeken és szövegen: külső és belső árnyék, ragyogás, lágy élek, tükröződés, térhatás, szövegeffektusok, vágás/csere és fényerő/kontraszt/átszínezés.',
  'product.slides.f4':
    '24 stílusú táblázatgaléria, elnevezett szakaszok a diasorban, vázlatnézet és diák újrahasználata más bemutatókból szakaszokkal és megjegyzésekkel együtt.',
  'product.slides.f5':
    'Beágyazott videó és hang alkalmazáson belüli vágással, többnyelvű WebVTT-feliratok és diánkénti hangalámondás.',
  'product.slides.f6':
    'Teljes képernyős bemutatás előadói nézettel, időzítő szüneteltetésével, lézermutatóval (L), élő tollal és radírral (D/E), valamint diaráccsal (G).',
  'product.slides.f7':
    'Egyéni diavetítések, időzítések próbája, animációk és áttűnések (törlés, fedés, felfedés, osztás, doboz) időtartammal és késleltetéssel.',
  'product.slides.f8':
    'Élő bemutatás a Sytue Caston keresztül, a közvetítés ütemezésével és az aktív dia szinkronizálásával.',
  'product.slides.f9':
    'Valós idejű együttműködés jelenléttel, diához rögzített megjegyzésekkel, teljes bemutatóra kiterjedő visszavonással/újra végrehajtással és közvetlen hívásokkal.',
  'product.slides.f10':
    'Diák, objektumok vagy a diaminta védelme szerkesztés ellen, jelszóval vagy anélkül.',
  'product.slides.f11':
    'Akadálymentesség-ellenőrző a diákra és a diamintára, keresés és csere az előadói jegyzetekben, valamint emlékeztetők vagy jegyzetoldalak nyomtatása.',
  'product.slides.f12':
    'Exportálás ODP, PPTX és PDF formátumba; PowerPoint- és Impress-fájlok megnyitása a Drive-ból.',
  'product.slides.f13': 'Automatikus mentés teljes verzióelőzményekkel.',
  'product.pdf.f1':
    'Gyors megjelenítő vázlattal, miniatűrökkel, kiemelt kereséssel, előző helyre ugrással, folytatással onnan, ahol abbahagyta, sötét és szépia papírral, automatikus görgetéssel és bemutatómóddal.',
  'product.pdf.f2':
    'Jegyzetelés: kiemelés, aláhúzás, áthúzás, szálakba rendezett megjegyzések, szabadkézi rajz, alakzatok, nyilak, egyéni bélyegzők, valamint körvonal-, kitöltés- és átlátszóság-vezérlés.',
  'product.pdf.f3':
    'Szövegdobozok, távolság- és területmérések, területi pillanatképek és képek kinyerése.',
  'product.pdf.f4':
    'Űrlapok: meglévő mezők kitöltése, vagy saját mezők létrehozása és szerkesztése.',
  'product.pdf.f5':
    'Digitális aláírás: aláírás a rendszertanúsítvánnyal (minősített bélyegzővel is), valamint aláírás kérése a szervezeten belüli és kívüli személyektől.',
  'product.pdf.f6':
    'Aláírás-ellenőrző panel opcionális OCSP/CRL visszavonás-ellenőrzéssel és az EU Megbízható Listájának támogatásával.',
  'product.pdf.f7':
    'Végleges kitakarás: amit megjelöl, magából a fájlból is eltűnik, nem csupán a nézetből.',
  'product.pdf.f8':
    'Vizuális oldalrendező: egyesítés, szétválasztás fájlokra, kivonatolás, törlés, átrendezés, forgatás, összefűzés, dupla oldalak szétvágása, több oldal egy lapra és füzetelrendezés.',
  'product.pdf.f9':
    'Vizuális vágás vagy fehér margók automatikus levágása, oldalszámozás (Bates is), élőfejek, élőlábak, vízjelek, hátterek és szerkeszthető metaadatok.',
  'product.pdf.f10':
    'Két PDF egymás melletti összehasonlítása és kijelölt oldalak célzott nyomtatása.',
  'product.pdf.f11':
    'OCR szövegréteg a szkennelt PDF-ek kereshetőségéhez (ha a szervezete engedélyezi a Sytue AI-t).',
  'product.pdf.f12': 'Jelszóval védett dokumentumok és részletes jogosultságok.',
  'product.pdf.f13': 'Felolvasás hangvezérléssel és a legutóbbi szerkesztések visszavonása.',
  'product.pdf.f14':
    'Teljes, eszközön belüli támogatás a titkosított Drive-széfben tárolt PDF-ekhez: védelem, kitakarás, aláírás, összehasonlítás és hitelesítés az eszköz elhagyása nélkül.',
  'product.calendar.f1':
    'Havi, heti, egyéni 2–6 napos, napi és napirend nézet, mininaptár-pontokkal, „Ma” gombbal, 12/24 órás formátummal, választható hétkezdő nappal és élő frissítéssel.',
  'product.calendar.f2': 'Másodlagos időzóna az elsődleges ütemterve mellett megjelenítve.',
  'product.calendar.f3':
    'Rugalmas ismétlődés (napi, heti, havi minden N. alkalommal vagy hónapon belüli pozíció szerint); csak ennek, ennek és a következőknek, vagy az összesnek a szerkesztése.',
  'product.calendar.f4':
    'Eseményenkénti emlékeztetők szundival, közvetlen „Csatlakozás a megbeszéléshez” gombbal és natív rendszerriasztásokkal zárt alkalmazás mellett is (megosztott naptárakban is).',
  'product.calendar.f5':
    'Meghívók válasszal (részt veszek, talán, nem), több résztvevő beillesztése Contacts-kiegészítéssel és elutasított események elrejtése.',
  'product.calendar.f6':
    '„Időpont keresése” a résztvevők közös szabad sávjaira, szabad/foglalt állapot, ütközésfigyelmeztetés és megosztható elérhetőség.',
  'product.calendar.f7': 'Foglalható termek és erőforrások valós idejű elérhetőséggel.',
  'product.calendar.f8':
    'Megosztott naptárak jogosultságokkal, naptárkészletek, alapértelmezett naptár és az Önnel megosztott naptárak.',
  'product.calendar.f9':
    'Feliratkozás külső naptárakra (ICS), .ics fájlok importálása, több színkódolt naptár és egyedi eseményszínek.',
  'product.calendar.f10':
    'Eseménysablonok, gyorslétrehozás, gyors időtartam-beállítások, kattintható hivatkozások és események létrehozása közvetlenül a Mailből vagy a Notepadsből.',
  'product.calendar.f11':
    'Esemény duplikálása vagy másolása másik napra vagy naptárba, illetve exportálása .ics fájlba vagy a rendszer naptárába.',
  'product.calendar.f12': 'Ütemterve nyomtatása vagy mentése PDF-ként.',
  'product.calendar.f13': 'Bármely CalDAV-klienssel működik: Apple Calendar, Thunderbird és mások.',
  'product.calendar.f14': 'Offline várólista és natív naptárwidgetek asztali gépen és mobilon.',
  'product.contacts.f1':
    'Címjegyzékek, köztük a szervezete közös címtára és szervezet szerinti csoportosítás.',
  'product.contacts.f2':
    'Teljes adatlap: telefonszámok, e-mailek, címek, szervezet, születésnap, évfordulók, dátumozott gyorsjegyzetek, kapcsolatok és fotó.',
  'product.contacts.f3':
    'Legutóbbi interakciók panel az adott személlyel váltott legfrissebb levelekkel és Calendar-eseményekkel, valamint azonos szervezetbeli kollégákkal.',
  'product.contacts.f4':
    'Címkék (címkézés közben menet közben létrehozhatók), kedvencek és nemrég megtekintett névjegyek.',
  'product.contacts.f5':
    'Ismétlődések felismerése és egyesítése adatvesztés nélkül, figyelmeztetés meglévő névjegy létrehozásakor és hiányos adatlapok szűrője.',
  'product.contacts.f6':
    'vCard és CSV importálása és exportálása; adatlap vagy hivatkozás duplikálása és másolása, megosztás e-mailben vagy egyetlen névjegy exportálása.',
  'product.contacts.f7':
    'Tömeges műveletek: e-mail-címek másolása, telefonszámok megtekintése vagy megbeszélés ütemezése kijelöléshez, valamint teljes helyreállítást adó kuka.',
  'product.contacts.f8':
    'Azonnali keresés operátorokkal, vezetéknév szerinti rendezés és automatikus kiegészítés gépelés közben a Mailben és a Calendarban.',
  'product.contacts.f9': 'Bármely CardDAV-klienssel működik.',
  'product.contacts.f10':
    'Közelgő születésnapok és évfordulók a címjegyzékéből, egy kattintással a Calendarba tehetők.',
  'product.contacts.f11':
    'Megbeszélés indítása, SMS küldése vagy e-mail-cím másolása az adatlap elhagyása nélkül.',
  'product.contacts.f12':
    'Kattintható kapcsolatok, amelyek közvetlenül megnyitják a hivatkozott névjegyet.',
  'product.contacts.f13':
    'Offline is elérhető asztali gépen és mobilon, opcionális szinkronizálással a Sytue-val.',
  'product.notes.f1':
    'Egymásba ágyazott jegyzetfüzetek ikonnal, színnel, kedvencekkel és archívummal; négy nézet: szabad vászon, oszlopok, lista és címketábla.',
  'product.notes.f2':
    'Napi napló napi, heti és havi nézettel, „Ezen a napon” korábbi évekből, beágyazott Calendar-napirenddel és gyorsrögzítési szintaxissal.',
  'product.notes.f3':
    'Egységes Teendők nézet minden jegyzetfüzetből (függőben, kész, törölt, szundi, átvitel alfeladatokkal) és ismétlődő emlékeztetők zárt alkalmazásnál is.',
  'product.notes.f4':
    'Gazdag blokkszerkesztő „/” és „+” menükkel: kiemelések, összecsukható szakaszok, állapotjelvények, döntések, dátumok, oszlopok, színezett kód, képek és fájlok.',
  'product.notes.f5':
    'Szabadkézi rajzolás bármely jegyzetben Apple Pencil, S Pen és más digitális tollakkal (nyomás, radír, dupla koppintás), szerkeszthető vonásokkal PNG-ben mentve.',
  'product.notes.f6':
    'Tizenkét jegyzettípus: szöveg, teendők, hivatkozások, szín, kép, valamint élő hivatkozások a Drive, Docus, Calendar, Rooms és más jegyzetek elemeire.',
  'product.notes.f7':
    'Wiki-stílusú „[[” jegyzethivatkozások, „@” említések, visszahivatkozások, beágyazott Markdown, „=” gyorsszámítás, emojiválasztó („:”) és fogantyúk blokkok rendezéséhez vagy átalakításához.',
  'product.notes.f8':
    'Rendezhető táblázatok fejléccel, összesítővel, cellaegyesítéssel és CSV-másolással/beillesztéssel, valamint a szerkesztő megnyitása nélkül pipálható jelölőnégyzetek.',
  'product.notes.f9':
    'Zavartalan írás: olvasási szélesség, fókuszmód, szószámcél, tartalomjegyzék, olvasási idő, keresés és csere jegyzetben vagy jegyzetfüzetben, és egyéni sablonok.',
  'product.notes.f10':
    'Jegyzeteszközök: jegyzetek egyesítése, felosztás címsorok szerint, jelölőnégyzetek teendővé alakítása, verziók összehasonlítása, jegyzetek védelme és másolás Markdownként.',
  'product.notes.f11':
    'Láthatóság jegyzetfüzetenként: privát, személyes, szervezeti vagy nyilvános hivatkozás.',
  'product.notes.f12':
    'Végpontok közötti titkosítás az érzékeny jegyzetfüzetekhez, zökkenőmentesen feloldva a Sytue ID-val, plusz tétlenségi zárolás: a Sytue nem tudja elolvasni őket.',
  'product.notes.f13':
    'Ön dönti el, mely jegyzetfüzetek kerülnek a programcsomag keresésébe, szűrőkkel és legutóbbi keresésekkel.',
  'product.notes.f14':
    'Teljes jegyzetfüzet vagy egyetlen jegyzet exportálása HTML, PDF, Markdown és más formátumba; biztonsági mentések importálása.',
  'product.notes.f15':
    'Jegyzet megosztása Rooms-csatornán, jegyzetek létrehozása ráejtéssel vagy beillesztéssel, és jegyzetfüzetek áthelyezése vagy duplikálása.',
  'product.notes.f16':
    'Teljes offline rögzítési várólista és a megnyitott jegyzetfüzetek olvasása.',
  'product.photos.tagline':
    'Az Ön fotói és egy teljes, roncsolásmentes képszerkesztő, Európa elhagyása nélkül.',
  'product.photos.standard':
    'Eredetik a Sytue Drive-ban; egységes szerkesztőmotor a böngészőben és a natív alkalmazásokban',
  'product.photos.p1':
    'Napi, havi vagy éves idővonal, albumok, egymás melletti összehasonlítás és végpontok között titkosított galéria.',
  'product.photos.p2':
    'Roncsolásmentes rétegek, csoportok, maszkok, keverési módok, rétegeffektusok, korrekciók és élő szűrők.',
  'product.photos.p3':
    'Teljes retusálás, cseppfolyósítás, festés saját és ABR ecsetekkel, hálótorzítás, 360°-os vetítés és vektortoll.',
  'product.photos.p4':
    'Minden szerkesztés egy recept: a Drive-ban lévő eredeti érintetlen marad, elágazó előzményekkel és pillanatképekkel.',
  'product.photos.f1':
    'Napi, havi vagy éves idővonal dátumugrással, igazított ráccsal, többszörös kijelöléssel, emlékekkel, duplikátumkeresővel és 2–10 fotó összehasonlításával.',
  'product.photos.f2':
    'Albumok (létrehozás, átnevezés, kitűzés, keresés, rendezés, borító), diavetítés teljes képernyőn, opcionális MI-leírás és albumjavaslatok, valamint visszaállítható kuka.',
  'product.photos.f3':
    'Az eredetik a Sytue Drive-jában maradnak, az EXIF-adatok helyben olvasódnak, a titkosított fotók és albumok zökkenőmentesen működnek, teljes felbontású exporttal.',
  'product.photos.f4':
    'Egyszer Go-ban lefordított roncsolásmentes receptmotor: azonos képpontok a böngészőben, a natív alkalmazásokban és a teljes felbontású szerverexportnál.',
  'product.photos.f5':
    'Teljes rétegsor: beágyazott csoportok, vágómaszkok, átlátszatlanság, minden keverési mód és tónustartomány, zárolás, csatolás, színcímkék, keresés, izolálás, állapotok és 10 effektus.',
  'product.photos.f6':
    'Másik galériafotó elhelyezése rétegként saját szerkesztéssel: mozgatás, méretezés, döntés, forgatás, tükrözés, mintázás, vágás kitöltésként vagy eltolási térképként.',
  'product.photos.f7':
    'Teljes kijelölések: keretek, lasszók (szabad, sokszög, mágneses), varázspálca, ecset, eszközön futó téma- és objektumkijelölés, szín/fény/csatorna/réteg szerint, finomítás, mentés és export.',
  'product.photos.f8':
    'Roncsolásmentes maszkok: ecset, többpontos színátmenet, fényerő, szín, csatorna, frekvenciasáv, rétegalakzat és összetett maszkok — mozgathatóan, forgathatóan, finomíthatóan.',
  'product.photos.f9':
    'Fény- és színkorrekciók: expozíció, szintek, görbék, HSL, átszínezés, csatornakeverő, szelektív szín, színátmenet-térkép, osztott tónus, szürkepont, objektív, normáltérkép, készletek és 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Élő szűrők: elmosások (Gauss, medián, bilaterális, pont, mélységélesség), élesítés, zaj, por és karcok, spektrális mintaeltávolítás, megvilágítás, domborítás, raszter, torzítás, Voronoi, eltolás és képletek.',
  'product.photos.f11':
    'Teljes retusálás: helyi tartalomérzékeny kitöltés, bőrhibák eltávolítása, javítófolt, klónozás és javítás (méret, forgatás, tükrözés vagy másik fotó), maszatolás, világosítás/sötétítés, vörös szem, retusrétegek és frekvenciaelválasztás.',
  'product.photos.f12':
    'Hálóalapú cseppfolyósítás: tolás, fújás, összehúzás, örvény, turbulencia, klónozás, visszaállítás és területek fagyasztása egyéni erővel és ecsetprofillal.',
  'product.photos.f13':
    'Festőrétegek 32 beépített ecsettel, pixelecset, fény- vagy pigmentkeverő ecset, színcsere, kitöltés, háttér- és színradír, előzményecset, szimmetria, stabilizátor és két szín.',
  'product.photos.f14':
    'Egyéni ecsetszerkesztő és kategóriák: ecsetek létrehozása alapról, képből vagy kijelölésből, .abr csomagok importja/exportja, és nyomás-, radír- és duplakoppintás-támogatás Apple Pencil, S Pen és tollakkal.',
  'product.photos.f15':
    'Képméretezés (7 algoritmus, köztük pixel art xBR és EPX, DPI-vel) és vászonméret; vágás pontos méretre, arányra, kijelölésre vagy kereten kívülre segédvonalakkal és vonal szerinti kiegyenesítéssel.',
  'product.photos.f16':
    'Roncsolásmentes geometriarétegek: Bézier-hálótorzítás, egy- és kétsíkú perspektíva, rögzítőpontok és élő vetítés ferde felületek vagy 360°-os fotók szemből történő szerkesztéséhez.',
  'product.photos.f17':
    '25 parametrikus vektoralakzat szerkeszthető méretekkel, élő QR-kódok, egyszínű és átmenetes kitöltések és körvonalak, szaggatott vonalak, végződések, nyílhegyek, nyomásprofilok és szövegblokkok.',
  'product.photos.f18':
    'Toll eszköz és Bézier-csomópontok szerkesztése (hegyes, sima, automatikus), roncsolásmentes összetett alakzatok és Boole-műveletek (összeadás, kivonás, metszet, kizárás, felosztás és egyesítés).',
  'product.photos.f19':
    'Vonalzók (valós léptékkel), segédvonalak, oszlopok, margók, normál és izometrikus rácsok, univerzális illesztés, mérések, színminták és élő analizátorok (hisztogram, hullámforma, parádé, vektorszkóp, spektrális sűrűség).',
  'product.photos.f20':
    'Sima nagyítás, mozgatás és vászonforgatás nagyítóval, navigátorral, mentett nézetekkel, második nézettel, pixelráccsal, előtte/utána függönnyel, elágazó előzményfával (fotóval menthető) és pillanatképekkel.',
  'product.rooms.f1':
    'Nyilvános és privát csatornák kategóriákban, közvetlen üzenetek, csoportok és szervezetek közötti beszélgetések globális @felhasználónévvel.',
  'product.rooms.f2':
    'Végpontok között titkosított üzenetküldés eszközökön a Matrixon keresztül, automatikus feloldással a Sytue ID-val, kulcs-helyreállítással és offline olvasással újracsatlakozáskor.',
  'product.rooms.f3':
    'Szálak, reakciók, idézetek, említések, kitűzések, mentett üzenetek, mentett válaszok, piszkozatok, emlékeztetők, többszörös kijelölés és törlés visszavonása.',
  'product.rooms.f4':
    'Formázás „Aa” sávval és billentyűparancsokkal: félkövér, dőlt, kód, idézetek, listák, #csatorna hivatkozások és URL-ek.',
  'product.rooms.f5':
    'Mellékletek, nagyítható képek, GIF-ek és egyéni emojik; fájlok megosztása a Drive-ból vagy titkosított mellékletek mentése közvetlenül a Drive-ba.',
  'product.rooms.f6':
    'Hangüzenetek, ütemezett küldés, prioritás, olvasási visszaigazolás, „látták” és összecsukható hosszú üzenetek.',
  'product.rooms.f7': 'Perjeles („/”) parancsok és kártyák: szavazások és kiosztható feladatok.',
  'product.rooms.f8':
    'Videohívások a csatornában: kamera, képernyő, kézfeltartás, csevegés, felvétel, adóvevő-mód, némított mikrofon figyelmeztetés, gyorsbillentyűk és hívásidőtartam.',
  'product.rooms.f9':
    'Ütemezett megbeszélések, meghívási hivatkozások és külső kapcsolatok (beleértve a Google Meet hivatkozásokat).',
  'product.rooms.f10': 'Botok, webhookok és integrációk más eszközökkel.',
  'product.rooms.f11':
    'Személykártyák (állapot, e-mail, helyi idő, üzenet, hívás), jelenlét, egyéni állapot, csatornánkénti értesítések, rejtett előnézetek és eszközönkénti hangbeállítások.',
  'product.rooms.f12': 'Csak olvasatlan csatornák szűrője, külön Említések nézet és dátumra ugrás.',
  'product.rooms.f13': 'Keresés az előzményekben és a teljes programcsomagból.',
  'product.rooms.f14':
    'Valós idő WebSocketen, gyors újracsatlakozással és elveszett üzenetek nélkül.',
  'product.rooms.f15':
    'Gyors csatornaváltás Ctrl+G billentyűvel, minden olvasottként jelölése és billentyűparancsok a „?” billentyűvel.',
  'product.rooms.f16': 'Teljes értékű natív asztali és mobilalkalmazások rendszerértesítésekkel.',
  'product.cast.tagline':
    'Az Ön videói és élő adásai, igény szerint és valós időben, Európa elhagyása nélkül.',
  'product.cast.standard': 'HLS-lejátszás a böngészőben; RTMP-bemenet bármely közvetítőprogramból',
  'product.cast.p1':
    'Videó feltöltése, átkódolási minőségek kiválasztása és konvertálás 8 formátumba.',
  'product.cast.p2':
    'Élő adás közvetítőprogramból, böngészőből vagy alkalmazásból — vagy offline felvétel és vágás.',
  'product.cast.p3':
    'Négy láthatósági szint: nyilvános, nem listázott, szervezet vagy megadott személyek.',
  'product.cast.p4':
    'Fejezetek, feliratok, időbélyeges jegyzetek, élő csevegés és moderált hozzászólások.',
  'product.cast.f1':
    'Legfeljebb 8 GiB-os videók feltöltése várólistával és folyamatsávval, átkódolási minőségek és tárhelybecslés választásával, az eredeti megőrzése mellett.',
  'product.cast.f2':
    'Az eredeti letöltése vagy videók konvertálása MP4, WebM, MOV, MKV, GIF, MP3, M4A vagy Opus formátumba.',
  'product.cast.f3':
    'Adaptív lejátszás megjegyzett minőséggel, hangerővel és sebességgel (0,5×–2×), kép a képben, mozimód, elalváskapcsoló és egyéni feliratok.',
  'product.cast.f4':
    'Fejezetek a csúszkán, kattintható időbélyegek, képkockánkénti léptetés, szakaszismétlés, képkocka mentése vagy másolása és megosztás adott időponttól.',
  'product.cast.f5':
    'Élő közvetítés adásszoftverekből RTMP-n keresztül, bármikor megújítható személyes adáskulccsal.',
  'product.cast.f6':
    'Élő adás a böngészőből vagy alkalmazásból kamera-/mikrofonválasztóval és jelszintmérővel, vagy élő adás nélküli felvétel és vágás közzététel előtt.',
  'product.cast.f7':
    'Képernyőmegosztás támogatott böngészőkben, asztali rendszereken és Androidon; az élő felvételek automatikusan igény szerinti videókká válnak.',
  'product.cast.f8': 'Nyilvános kezdőlap és szervezetenként egy indexelhető csatorna.',
  'product.cast.f9':
    'Nem listázott hivatkozások, csak a szervezetnek szóló videók vagy hozzáférés megadott személyeknek @felhasználónév alapján.',
  'product.cast.f10':
    'Élő csevegés és időbélyeges, szálakba rendezett hozzászólások (kereshetők és rendezhetők), a tulajdonos és a szervezet adminisztrátorai által moderálva.',
  'product.cast.f11':
    'Személyes könyvtár: megtekintés folytatása, „Megnézendő” várólista, privát időbélyeges jegyzetek, fejezetszerkesztő és tömeges videókezelés.',
  'product.cast.f12':
    'Testreszabható beágyazható lejátszó és oEmbed nyilvános és nem listázott videókhoz.',
  'product.cast.f13': 'A tárhely az Ön Sytue Drive-kvótájába számít; minden az Európai Unióban.',
  'product.cast.f14':
    '„Feltöltés a Castba” a Sytue Drive-ból: a videó másolata a Castba kerül, a fájl a Drive-ban marad.',
  'product.pages.tagline':
    'A cége weboldala és webáruháza, vizuális szerkesztőben megtervezve és Európából kilépés nélkül közzétéve.',
  'product.pages.standard':
    'Statikus, akadálymentes HTML és CSS harmadik féltől származó sütik nélkül; Astro-exportálás',
  'product.pages.p1':
    'Vizuális szerkesztő keretekkel, amelyek maguktól alkalmazkodnak az asztali géphez, a táblagéphez és a mobilhoz.',
  'product.pages.p2': 'Több mint 140 ágazati sablon valódi szövegekkel és közkincs fotókkal.',
  'product.pages.p3': 'Webáruház katalógussal, kosárral és a cége számlájára érkező fizetéssel.',
  'product.pages.p4': 'Saját domain automatikus tanúsítvánnyal, vagy cím a sites.sytue.eu alatt.',
  'product.pages.f1':
    'Keretalapú vizuális szerkesztő automatikus elrendezéssel, újrahasználható összetevőkkel és kész szakaszokkal.',
  'product.pages.f2':
    'Három töréspont (asztali gép, táblagép és mobil), mindegyik saját beállításokkal.',
  'product.pages.f3': 'Látogatottsági elemzés sütik nélkül, a webhely irányítópultján belül.',
  'product.pages.f4':
    'Többnyelvű weboldalak nyelvenkénti címekkel, hreflanggal és a Sytue AI által segített fordítással.',
  'product.pages.f5':
    'Képek a számítógépéről, a Sytue Drive-ról vagy a Sytue Photosból, a beszúráskor bekért alternatív szöveggel.',
  'product.pages.f6':
    'Webáruház változatokkal, készlettel, termékenkénti áfával és fizetéssel a Mollie, az Adyen, a Redsys vagy a Stripe segítségével.',
  'product.pages.f7':
    'Rendelések a Sytue ERP által kiállított egyszerűsített számlával, és elállás magáról a weboldalról.',
  'product.pages.f8':
    'Hozzájárulással ellátott űrlapok, üzenet-postaláda és értesítések a szervezete tagjainak.',
  'product.pages.f9':
    'Elnevezett verziók, előnézet titkos hivatkozás mögött és visszatérés bármely korábbi közzétételhez.',
  'product.pages.f10':
    'A kód exportálása Astróba, Reactbe, Next.js-be és natív alkalmazásokba, a katalógusé pedig a Shopifyba, a WooCommerce-be és más platformokra.',
  'product.pages.f11':
    'Élő, csak olvasható táblák beágyazása közvetlenül a Sytue Dashboardsból visszavonható kapcsolati tokenekkel.',
  'product.bases.tagline':
    'Külső adatok, összekapcsolt táblák és interaktív jelentések jogosultságokkal és teljes változásnaplóval.',
  'product.bases.standard':
    'Nyílt SQL-, CSV- és JSON-összekötők; a sémát és a kapcsolatokat maga az adatbázis védi',
  'product.bases.p1':
    'Interaktív jelentések 16:9-es vásznon: diagramok, kártyák, táblák, mátrixok, szeletelők és keresztszűrés.',
  'product.bases.p2':
    'Táblák feltöltése PostgreSQL, MySQL, MariaDB, SQL Server vagy REST API forrásokból, kézi vagy ütemezett frissítéssel.',
  'product.bases.p3':
    'Ügyfelek, rendelések vagy készlet összekapcsolt táblákban számított mezőkkel, nézetekkel, űrlapokkal és szkriptekkel.',
  'product.bases.p4':
    'Szerepköralapú jogosultságok, teljes változásnapló és nyílt export — az adatai az EU-ban maradnak.',
  'product.bases.f1':
    'Táblák típusos mezőkkel (szöveg, szám, dátum, jelölőnégyzet, egyszeres/többszörös választás, melléklet, értékelés) és képletes számított mezőkkel.',
  'product.bases.f2':
    'Kapcsolatok a táblák között: kösse a rendelést az ügyfeléhez, és az adatbázis nem engedi megszakítani a kapcsolatot.',
  'product.bases.f3':
    'Többoldalas interaktív jelentések egérrel rendezhető 16:9-es vásznon: oszlop-, sáv-, vonal-, terület-, kör-, fánk- és pontdiagramok, KPI-kártyák, táblák, mátrixok, szeletelők és szöveg.',
  'product.bases.f4':
    'Szerveroldali összesítések a teljes táblán keresztszűréssel: bármely oszlopra vagy szeletre kattintva szűrhető a jelentés többi része.',
  'product.bases.f5':
    'Külső adatforrások: csak olvasható táblák feltöltése PostgreSQL, MySQL, MariaDB, SQL Server vagy REST API forrásból előnézettel és kézi vagy ütemezett frissítéssel.',
  'product.bases.f6':
    'Mentett nézetek rács, tábla, galéria és diagram elrendezésben, többoszlopos rendezéssel, relatív dátumszűrőkkel, összecsukható csoportokkal, sorszínekkel és oszlopösszesítésekkel.',
  'product.bases.f7':
    'Nyilvános űrlapok kötelező mezőkkel rekordok gyűjtéséhez, és elkülönített felhasználói szkriptek a táblák munkájának automatizálásához.',
  'product.bases.f8':
    'Billentyűzettel szerkeszthető rács többsoros tömeges műveletekkel, cellatartományok másolásával/kitöltésével, visszavonással és újra végrehajtással, valamint válaszolható rekordmegjegyzésekkel.',
  'product.bases.f9':
    'Csak olvasható kapcsolatok visszavonható tokenekkel táblák és nézetek közvetlen lekérdezéséhez a Sytue Calcusból és a Sytue Websből.',
  'product.bases.f10':
    'Jogosultságok adatbázisonként és táblánként: tulajdonos, szerkesztő, hozzászóló és olvasó.',
  'product.bases.f11':
    'Adatbázissablonok, táblák duplikálása, CSV-importálás vagy hozzáfűzés oszloppárosítással, valamint exportálás CSV-be vagy JSON-ba.',
  'product.bases.f12': 'Minden változás naplója: ki, melyik rekord és mező, előtte és utána.',
  'product.cloud.f12': 'Használat, költségek és európai számlázás ugyanabban a konzolban.',
  'product.cloud.f11': 'Tagok, API-tokenek és exportálható auditnapló.',
  'product.cloud.f10': 'Adatvédelmet tiszteletben tartó webanalitika, sütik nélkül.',
  'product.cloud.f9': 'Ütemezett feladatok és projektsablonok.',
  'product.cloud.f8': 'Terminál a konténerbe; a szolgáltatás újraindítása vagy szüneteltetése.',
  'product.cloud.f7': 'Élő naplók, metrikák és riasztásokkal ellátott monitorozás.',
  'product.cloud.f6': 'Környezeti változók és titkos kulcsok környezetenként.',
  'product.cloud.f5': 'Egyéni domainek automatikus TLS-sel; átirányítások és fejlécek.',
  'product.cloud.f4': 'S3-tárhely és felügyelt függvények.',
  'product.cloud.f3': 'Postgres-adatbázisok automatikus REST API-val és SQL-szerkesztővel.',
  'product.cloud.f2':
    'Előnézet minden PR-hez és visszaállítás bármely telepítésre egy kattintással.',
  'product.cloud.f1':
    'Projektek a tárolójából (GitHub, GitLab vagy saját Git), telepítés minden pushnál.',
  'product.console.f1': 'Irányítópult a szervezet állapotával és azzal, ami ma figyelmet érdemel.',
  'product.console.f2':
    'Felhasználók: felvétel, felfüggesztés, jelszó és MFA visszaállítása, munkamenetek, álnevek és postafiók.',
  'product.console.f3':
    'Statikus csoportok és szabályalapú dinamikus csoportok; jogosultságokkal rendelkező szerepkörök.',
  'product.console.f4': 'Kiemelt hozzáférés (PIM): időkorlátos aktiválás jóváhagyással.',
  'product.console.f5':
    'SSO SAML- vagy OIDC-szolgáltatókkal, kapcsolatteszttel; SCIM-alapú felhasználókiosztás.',
  'product.console.f6': 'Feltételes hozzáférési szabályok és a megbízható eszközök nyilvántartása.',
  'product.console.f7':
    'Integrációk: OIDC-kliensek, SAML és külső kapcsolatok; termékek kiváltása.',
  'product.console.f8': 'Tartalom behozása: migráció más szolgáltatóktól.',
  'product.console.f9':
    'Dokumentumszerkesztő, Rooms-csatornák, szervezetek közötti Rooms-szabályok és külső aláíráskérési szabályzatok.',
  'product.console.f10':
    'Irányítás: jogi megőrzési kötelezettségek, érzékenységi címkék, GDPR- és DSR-nyilvántartások, tartalommoderálás és jelszószabályzat.',
  'product.console.f11': 'Modulonkénti Sytue ERP-hozzáférés kezelése a teljes szervezetében.',
  'product.console.f12':
    'Auditnapló CSV-exporttal és továbbítással a SIEM-jébe; szolgáltatásnaplók.',
  'product.console.f13':
    'Saját domain és márka: szervezeti logó, kiemelőszín és levelezési domain.',
  'product.console.f14':
    'Tényleges hozzáférések felülvizsgálata, kiléptetési folyamatok és tömeges fiókkezelő eszközök.',
  'product.id.f1':
    'Egyszeri bejelentkezés (OpenID Connect és OAuth 2.0 PKCE-vel) a programcsomaghoz és az alkalmazásaihoz.',
  'product.id.f2':
    'A bejelentkezés feloldja a posztkvantum titkosított széfet a Drive, Mail, Photos, Notepads és Rooms alkalmazásokban — a kulcsa soha nem hagyja el az eszközét nyílt szövegként.',
  'product.id.f3': 'Hozzáférési kulcsok (WebAuthn) és TOTP-alapú MFA helyreállító kódokkal.',
  'product.id.f4':
    'Bejelentkezés e-mail-címmel, globális @felhasználónévvel vagy igazolt mobilszámmal, és személyes cím módosítása a régi cím álnévként való megtartásával.',
  'product.id.f5': 'Alkalmazásjelszavak IMAP-hoz és OIDC-t nem támogató kliensekhez.',
  'product.id.f6': 'Munkamenetek és eszközök: egy vagy az összes többi visszavonása.',
  'product.id.f7': 'SAML-föderáció az Ön IdP-jével, és a Sytue mint SAML IdP más alkalmazásokhoz.',
  'product.id.f8': 'SCIM-felhasználókiosztás a címtárából.',
  'product.id.f9': 'Meghívók, e-mail- és SMS-megerősítés, valamint jelszó-helyreállítás.',
  'product.id.f10': 'Profil iPhone-ra és Macre (.mobileconfig) egy koppintással.',
  'product.id.f11': 'A szervezet által meghatározott jelszószabályzatok és hozzáférési szabályok.',
  'product.id.f12':
    'Önkiszolgáló GDPR-adatexport, fióktörlés 30 napos visszavonási ablakkal, dinamikus kliensregisztráció (DCR) és szabványos felderítés.',
  'product.erp.f1':
    'Huszonnégy modul és harminchat modell egyetlen szolgáltatásban és egyetlen adatbázisban.',
  'product.erp.f2':
    'A modellkatalógus adat: minden modul deklarálja a mezőit, állapotait és listaoszlopait.',
  'product.erp.f3': 'Egy új modul egyetlen JSON-fájl — DDL, migráció és táblazárolás nélkül.',
  'product.erp.f4':
    'Egyetlen API mind a harminchat modellhez, és egy felület mentett nézetekkel, Kanban-táblákkal, naptárnézettel és egyéni oszlopokkal.',
  'product.erp.f5':
    'Kettős könyvvitel egész centben tárolt összegekkel; egyetlen lebegőpontos szám sincs.',
  'product.erp.f6':
    'Az egyensúlyt az adatbázis ellenőrzi a tranzakció véglegesítésekor, nem az alkalmazás kódja.',
  'product.erp.f7':
    'A lezárt tételek megváltoztathatatlanok: nem szerkeszthetők, nem törölhetők és nem kaphatnak új sorokat, számviteli időszakzárással.',
  'product.erp.f8':
    'Egy bizonylat, egy tétel: egy újrapróbálkozás vagy két nyitott lap sem tudja megkettőzni a bevételt.',
  'product.erp.f9':
    'Spanyol és európai számlázás: manipulációbiztos VERI*FACTU láncolás, Facturae és UBL e-számlák, jóváíró számlák, PDF-generálás és e-mailes küldés.',
  'product.erp.f10':
    'Követelések, kötelezettségek és jelentések: korosítás, tömeges fizetési felszólítások, cashflow-előrejelzés, Norma 43 banki import, főkönyv, főkönyvi kivonat, eredménykimutatás és mérleg.',
  'product.erp.f11':
    'Beépített kassza (POS): katalógus, kosár, vonalkód-beolvasás, készpénzes és kártyás fizetés, félretett eladások és kasszazárási elszámolás.',
  'product.erp.f12':
    'Modul- és műveletszintű jogosultságok, jóváhagyási folyamatok, külső összekötők (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards és opcionális Sytue AI jóváhagyással.',
  'product.erp.f13':
    'A közös megnevezések mind a 26 nyelven elérhetők, és egy lefordítatlan mező megakadályozza a szolgáltatás indulását.',
  'product.erp.f14':
    'Indexelt listák: húszezer sor első oldala egy ezredmásodpercnél rövidebb idő alatt érkezik.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Letöltések — Sytue One asztali gépre és mobilra',
  'meta.downloads.description':
    'Natív Sytue One-alkalmazások macOS-re, Windowsra, Linuxra, iOS-re és Androidra. A teljes programcsomag az Ön eszközén, az egyes rendszerek saját integrációival.',
  'downloads.overline': 'Alkalmazások',
  'downloads.h1': 'Sytue One az Ön eszközén',
  'downloads.intro':
    'Valódi asztali és mobilalkalmazások: telepíthetők, 100%-ban offline működnek fiók nélkül is (a Sytue-hoz való csatlakozás opcionális, irányított helyi adatfeltöltéssel), a rendszeren át értesítenek, és közvetlenül a gépéről nyitják meg a fájlokat.',
  'downloads.desktop.title': 'Asztali gép',
  'downloads.desktop.body':
    'Natív alkalmazások közvetlenül a grafikus kártyáján kirajzolva — beágyazott böngésző nélkül, gyors indítással, aláírt automatikus frissítésekkel, interaktív rendszerwidgetekkel és teljes offline használattal.',
  'downloads.apps.title': 'Csak amire szüksége van',
  'downloads.apps.body':
    'A Sytue One a teljes munkanapot lefedi. Ha csak a meghajtóra van szüksége, a Sytue Drive külön is telepíthető.',
  'downloads.includes': 'Tartalmazza:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Natív iOS- és Android-alkalmazások offline móddal, interaktív kezdőképernyő-widgetekkel, rendszerértesítésekkel, Apple Pencil és S Pen támogatással, valamint táblagépekre és összecsukható telefonokra szabott elrendezéssel.',
  'downloads.selfhost.title': 'Saját domainen van a szervezete?',
  'downloads.selfhost.body':
    'A natív alkalmazások a sytue.eu-hoz csatlakoznak. Ha a szervezetének saját telepítése van, jelentkezzen be böngészőben annak domainjén: a csomag a weben ugyanúgy működik.',
  'downloads.yourSystem': 'Az Ön rendszere',
  'downloads.signInToGet': 'Jelentkezzen be a letöltéshez',
  'downloads.direct': '{format} letöltése',
  'downloads.checksums': 'SHA-256 ellenőrzőösszegek ellenőrzése',
  'downloads.store': 'Megtekintés: {format}',
  'downloads.soon': 'Hamarosan: {format}',
  'downloads.browser.text':
    'A böngészőt részesíti előnyben? A teljes programcsomag ugyanígy működik a weben, telepítés nélkül:',
  'downloads.browser.link': 'Sytue One megnyitása',
  'platform.macos.req': 'macOS 11 vagy újabb · Apple Silicon és Intel',
  'platform.windows.req': 'Windows 10 vagy újabb · 64 bites',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bites (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bites',
  'platform.ios.req': 'iOS 14 vagy újabb',
  'platform.android.req': 'Android 6.0 vagy újabb',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'A programcsomag minden alkalmazása saját szolgáltatásunk, nyílt, nyilvános protokollokra építve.',
  'footer.products': 'Termékek',
  'footer.resources': 'Források',
  'footer.legal': 'Jogi információk',
  'footer.suite': 'A programcsomag',
  'footer.downloads': 'Alkalmazások letöltése',
  'footer.sales': 'Kapcsolatfelvétel az értékesítéssel',
  'footer.privacy': 'Adatvédelem és GDPR',
  'footer.accessibility': 'Akadálymentesség',
  'footer.openSource': 'Nyílt forráskód',
  'footer.legalNotice': 'Jogi nyilatkozat',
  'footer.terms': 'Feltételek',
  'footer.copyright':
    '© {year} Sytue · Adatok az EU-ban tárolva (Scaleway fr-par / nl-ams · saját zóna Madridban).',
  'footer.privacyNotice':
    'Nem adjuk el az adatait, és nem osztjuk meg harmadik felekkel. Nem használjuk profilalkotásra, hirdetésre, sem a saját vagy mások szolgáltatásainak betanítására vagy fejlesztésére. Átvitel közben és nyugalmi állapotban is titkosítva vannak, és csak a számlázáshoz feltétlenül szükséges mértékben, a bezárt alkalmazás melletti értesítésekhez (a push-szolgáltatás csak az eszközét és az időpontot látja, a tartalmat soha), valamint az Ön által bekapcsolt integrációkban hagyják el európai infrastruktúránkat; ott a harmadik fél jóváhagyást kér az általa használt adatokra.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Az oldal nem található — Sytue One',
  'notFound.overline': '404-es hiba',
  'notFound.title': 'Ez az oldal nem található',
  'notFound.body':
    'Lehet, hogy a hivatkozás megváltozott. Térjen vissza a kezdőlapra, vagy fedezze fel a programcsomagot.',
  'notFound.home': 'Vissza a kezdőlapra',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Jogi nyilatkozat — Sytue One',
  'meta.legal.description':
    'A www.sytue.eu és a Sytue One szolgáltatás tulajdonosának azonosító adatai: Sytue Projects, S.L.',
  'aviso.title': 'Jogi nyilatkozat',
  'aviso.intro':
    'Az információs társadalommal összefüggő szolgáltatásokról és az elektronikus kereskedelemről szóló, július 11-i 34/2002. számú spanyol törvény (LSSI) 10. cikkének megfelelően ezek a webhely és a Sytue One szolgáltatás tulajdonosának azonosító adatai.',
  'aviso.review.body':
    'A nyilatkozatban szereplő cégjegyzéki adatokat a cégnyilvántartásban ellenőriztük. A szöveg többi része jogi felülvizsgálat alatt áll, megfogalmazása változhat anélkül, hogy az általa leírtak megváltoznának.',
  'aviso.owner.title': 'Tulajdonos',
  'aviso.owner.name': 'Cégnév',
  'aviso.owner.form': 'Jogi forma',
  'aviso.owner.formValue':
    'Egyszemélyes korlátolt felelősségű társaság (sociedad limitada unipersonal) a spanyol jog szerint',
  'aviso.owner.nif': 'Adóazonosító (NIF)',
  'aviso.owner.address': 'Székhely',
  'aviso.owner.registry': 'Cégjegyzéki bejegyzés',
  'aviso.owner.registryValue':
    'Madridi cégjegyzék (Registro Mercantil de Madrid), 8. szakasz, M-887153. lap, 1. bejegyzés',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Webhely',
  'aviso.scope.title': 'Cél',
  'aviso.scope.body':
    'Ez a webhely a Sytue One programcsomagot mutatja be, és hozzáférést biztosít az alkalmazásaihoz. A szolgáltatás használatára a Szolgáltatási feltételek, a személyes adatok kezelésére az Adatvédelmi szabályzat vonatkozik; mindkettő elérhető minden oldal láblécéből.',
  'aviso.ip.title': 'Szellemi és ipari tulajdon',
  'aviso.ip.body':
    'A webhely tartalma (szövegek, dizájn, kód, valamint a Sytue és a Sytue One védjegyek és logók) a Sytue Projects, S.L. tulajdona, vagy licenc alapján használjuk. A kompatibilitási hivatkozásként feltüntetett, harmadik felekhez tartozó terméknevek a tulajdonosaik védjegyei.',
  'aviso.liability.title': 'Felelősség',
  'aviso.liability.body':
    'A Sytue Projects, S.L. törekszik arra, hogy a webhely elérhető és naprakész legyen, de nem garantálja a kimaradások vagy hibák hiányát. Nem felel a hivatkozott harmadik felek webhelyeinek tartalmáért.',
  'aviso.law.title': 'Irányadó jog',
  'aviso.law.body':
    'Erre a nyilatkozatra a spanyol jog az irányadó. Ha Ön fogyasztó, megilletik azok a jogok és az a joghatóság, amelyeket az Európai Unióban lévő lakóhelye szerinti ország joga biztosít.',
  'aviso.updated': 'Utolsó frissítés: 2026. szeptember.',
  'meta.accessibility.title': 'Akadálymentességi nyilatkozat — Sytue One',
  'meta.accessibility.description':
    'Mennyire akadálymentes a Sytue One programcsomag és ez a webhely, mit mérünk, mi hiányzik még, és hogyan jelezheti nekünk.',
  'a11y.title': 'Akadálymentességi nyilatkozat',
  'a11y.intro':
    'A Sytue azt szeretné, hogy mindenki használhassa a Sytue One-t és ezt a webhelyet, bármilyen segítő technológiára támaszkodik is. A nyilatkozat a www.sytue.eu webhelyre és a programcsomag webes alkalmazásaira vonatkozik.',
  'a11y.standard.title': 'Az alkalmazott szabvány',
  'a11y.standard.body':
    'A WCAG 2.1 AA szintje szerint tervezünk és fejlesztünk; erre a szintre hivatkozik az EN 301 549 európai szabvány és az európai akadálymentesítési jogszabály ((EU) 2019/882 irányelv).',
  'a11y.status.title': 'Megfelelési állapot',
  'a11y.status.body':
    'Részleges megfelelés: a programcsomag nagy része megfelel a szabványnak, az alább felsorolt részek még nem teljesen. Független auditot még nem rendeltünk meg.',
  'a11y.measures.title': 'Mit teszünk ennek érdekében',
  'a11y.measures.design':
    'Egyetlen dizájnrendszer a teljes programcsomaghoz: ellenőrzött kontrasztú szövegszínek, látható fókuszjelzés minden vezérlőn, valamint a menük, párbeszédablakok és listák billentyűzetes kezelése.',
  'a11y.measures.ci':
    'Automatikus akadálymentességi auditok (Lighthouse) futnak az integrációs folyamatban a nyilvános webhely minden módosításakor.',
  'a11y.measures.system':
    'A felület követi a rendszerbeállításait: sötét vagy világos téma, csökkentett mozgás és szövegméret, rögzített képpontméretek nélkül az űrlapmezőkben.',
  'a11y.measures.text':
    'Minden képnek, ikonnak és üres állapotnak van szöveges megfelelője, és minden oldal megadja a nyelvét, hogy a képernyőolvasók helyesen ejtsék ki.',
  'a11y.limits.title': 'Ismert korlátok',
  'a11y.limits.body':
    'A táblázatrács, a diavászon és a PDF-jegyzetelés összetett szerkesztők, amelyeken még dolgozni kell ahhoz, hogy billentyűzettel és képernyőolvasóval teljes mértékben használhatók legyenek. A felhasználók által feltöltött dokumentumokat és fájlokat változtatás nélkül jelenítjük meg, azokat nem alakítjuk át.',
  'a11y.feedback.title': 'Jelezze, mi nem működik',
  'a11y.feedback.body':
    'Ha a programcsomagban vagy ezen a webhelyen valamit nehéz vagy lehetetlen használnia, írjon nekünk, és kivizsgáljuk, majd válaszolunk:',
  'a11y.enforcement.title': 'Ha nem elégedett',
  'a11y.enforcement.body':
    'Ha jelzett egy akadályt, és nem elégedett a válaszunkkal, fordulhat az országában az európai akadálymentesítési jogszabály alapján az akadálymentességért felelős hatósághoz.',
  'a11y.updated':
    'Ez a nyilatkozat 2026 szeptemberében készült, és a programcsomag lényeges változásakor felülvizsgáljuk.',
  'meta.openSource.title': 'Nyílt forráskód — Sytue One',
  'meta.openSource.description':
    'A Sytue szinte mindent a semmiből épít fel, de nem találja fel újra, ami már jól működik. A nyílt forráskódú projektek, amelyekre a csomag támaszkodik.',
  'oss.title': 'Nyílt forráskód',
  'oss.intro':
    'A Sytue szinte mindent a semmiből épít fel: a levelezést, a szerkesztőket, a naptárat. De nem találja fel újra, ami már jól működik. Ezek azok a nyílt forráskódú projektek, amelyekre a csomag egyes részei támaszkodnak.',
  'oss.livekit.body': 'A Sytue Rooms hívásainak valós idejű hangja és videója a LiveKiten fut.',
  'oss.postgres.body':
    'A csomag minden szolgáltatása PostgreSQL-ben tárolja adatait, szervezetenként egy adatbázisban.',
  'meta.privacy.title': 'Adatvédelem és GDPR — Sytue One',
  'meta.privacy.description':
    'Hogyan kezeli a Sytue One a személyes adatokat: adatkezelő, adatok, jogalapok, megőrzés, adatfeldolgozók, biztonság, nemzetközi adattovábbítás és az Ön GDPR szerinti jogai.',
  'legal.overline': 'Jogi információk',
  'legal.updated': 'Utolsó frissítés: 2026. július.',
  'legal.review.title': 'Jogi felülvizsgálat alatt.',
  'privacy.title': 'Adatvédelem és GDPR',
  'privacy.review.body':
    'Ez a szabályzat pontosan leírja, hogyan kezeljük ma az adatokat. A konkrét megőrzési idők a végleges változatba kerülnek, amelyet jogi csapatunk vizsgál felül.',
  'privacy.controller.title': 'Adatkezelő',
  'privacy.controller.body':
    'A Sytue Projects, S.L. (spanyol adóazonosító: B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanyolország; bejegyezve a madridi cégjegyzékbe, 8. szakasz, M-887153. lap) a Sytue One programcsomag szolgáltatójaként a szolgáltatás fiókjaira és szervezeteire vonatkozó adatok kezelője. Adatvédelmi kapcsolattartás:',
  'privacy.data.title': 'Milyen adatokat kezelünk',
  'privacy.data.account.label': 'Fiókadatok:',
  'privacy.data.account.body':
    'név, e-mail-cím és szervezet, amelyeket a Sytue ID (SSO + MFA) kezel.',
  'privacy.data.content.label': 'Szervezete tartalma:',
  'privacy.data.content.body':
    'levelek, fájlok, dokumentumok, naptár és üzenetek, amelyeket szervezete a programcsomagban tárol. Ez a tartalom a szervezetéé.',
  'privacy.data.technical.label': 'Műszaki üzemeltetési adatok:',
  'privacy.data.technical.body':
    'hozzáférési naplók és kapcsolati adatok, amelyek a biztonsághoz, a visszaélések megelőzéséhez és a szolgáltatás működtetéséhez szükségesek.',
  'privacy.data.note':
    'Nem értékesítünk adatokat, és nem használjuk őket hirdetési célokra. A Sytue által kezelt infrastruktúra és adattárolás az Európai Unióban található (Scaleway, fr-par és nl-ams régiók, valamint helyszíni infrastruktúra Madridban), átvitel közbeni (TLS 1.3) és tárolási titkosítással. A külső szolgáltatásokhoz való kapcsolatok az Ön által engedélyezett adatokat a szolgáltatójuknak továbbítják, annak helye és feltételei szerint.',
  'privacy.basis.title': 'Jogalap',
  'privacy.basis.body':
    'Az adatkezelés a GDPR 6. cikkében meghatározott jogalapokon nyugszik: a szervezetével kötött szolgáltatási szerződés teljesítése, a biztonsághoz és a visszaélések megelőzéséhez fűződő jogos érdekünk, a jogi kötelezettségek teljesítése, és ahol kifejezetten kérik, az Ön hozzájárulása. A jogalaponkénti és adatkezelésenkénti részletek a végleges szöveg részei lesznek.',
  'privacy.retention.title': 'Megőrzés',
  'privacy.retention.body':
    'A fiókadatokat és a tartalmat addig őrizzük, amíg szervezete aktívan használja a szolgáltatást. Egy fiók vagy szervezet megszűnésekor az adatokat észszerű határidőn belül töröljük vagy anonimizáljuk, kivéve azokat, amelyeket jogszabály alapján meg kell őriznünk (például számlázás). A műszaki üzemeltetési naplókat rendszeresen töröljük. A kategóriánkénti konkrét határidőket a végleges változat tartalmazza. A tartalomra vonatkozó bejelentéseket megőrizzük, amíg nyitottak, és a lezárásuk után tizenkét hónappal töröljük.',
  'privacy.processors.title': 'Adatfeldolgozók és további adatfeldolgozók',
  'privacy.processors.body':
    'Infrastruktúra-szolgáltatónk a Scaleway (fr-par és nl-ams régió), amely adatfeldolgozóként, kizárólag az Európai Unión belül működik; emellett saját zónát üzemeltetünk Madridban (Spanyolország), saját helyiségeinkben. Az előfizetési díjak fizetéséhez a Mollie B.V.-t (Hollandia) vesszük igénybe, amely csak a fizetéshez szükséges adatokat kezeli. Az EGT-n kívül nem veszünk igénybe további adatfeldolgozókat. A további adatfeldolgozók listáját közzétesszük és naprakészen tartjuk, minden bővítést előzetesen jelezve.',
  'privacy.security.title': 'Biztonság',
  'privacy.security.body':
    'A GDPR-nak megfelelő műszaki és szervezési intézkedéseket alkalmazunk: titkosítás átvitel közben (TLS 1.3) és tárolva, a szervezetek elkülönítése (multi-tenant, sorszintű biztonsággal), erős hitelesítés (MFA/WebAuthn), a hozzáférések naplózása és a legkisebb jogosultság elve. Egyetlen rendszer sem tévedhetetlen: ha egy incidens érinti Önt, a rendeletben meghatározott határidőn belül értesítjük.',
  'privacy.cookies.title': 'Sütik',
  'privacy.cookies.body':
    'Csak az egyszeri bejelentkezéshez és a munkamenet biztonságához szükséges technikai sütiket használunk. Nem használunk hirdetési vagy harmadik féltől származó követő sütiket, ezért nincs követéshez kapcsolódó hozzájárulási fal.',
  'privacy.transfers.title': 'Nemzetközi adattovábbítás',
  'privacy.transfers.body':
    'A Sytue által kezelt adatfeldolgozás és tárhelyszolgáltatás az Európai Unió régióiban történik. A felhasználó által engedélyezett külső kapcsolatok a jóváhagyott adatokat a szolgáltatójuknak küldik; az adatok helye a szolgáltatótól és annak beállításaitól függ. A bezárt alkalmazás vagy böngésző mellett küldött értesítések is használhatnak külső szolgáltatásokat. Az eszköz push-szolgáltatása (Google, Mozilla vagy Apple, böngészőtől vagy telefontól függően) az eszköz névtelen azonosítóját és az egyes értesítések időpontját látja — a tartalmat soha, mert az végpontok között titkosítva utazik, iOS-en pedig üresen kerül elküldésre. Az értesítéseket kikapcsolhatja, és akkor még ez sem hagyja el az EU-t.',
  'privacy.rights.title': 'Az Ön jogai',
  'privacy.rights.body1':
    'A GDPR biztosítja Önnek a hozzáférés, a helyesbítés, a törlés, a tiltakozás, az adatkezelés korlátozása és az adathordozhatóság jogát. Ezeket gyakorolhatja, ha ír a következő címre:',
  'privacy.rights.body2':
    '; a rendeletben meghatározott határidőn belül válaszolunk. Joga van panaszt tenni',
  'privacy.rights.authority': 'a felügyeleti hatóságnál',
  'privacy.dpo.title': 'Adatvédelmi tisztviselő (DPO)',
  'privacy.dpo.body':
    'Bármilyen adatvédelmi kérdés esetén, vagy ha adatvédelmi tisztviselőnkkel szeretne kapcsolatba lépni:',
  'privacy.minors.title': 'Kiskorúak',
  'privacy.minors.body':
    'A Sytue One szervezeteknek és szakmai használatra szánt szolgáltatás; nem kiskorúaknak szól, és tudatosan nem gyűjtünk kiskorúakra vonatkozó adatokat.',
  'privacy.changes.title': 'A szabályzat módosításai',
  'privacy.changes.body':
    'Ha frissítjük ezt a szabályzatot, módosítjuk az „utolsó frissítés” dátumát, lényeges változások esetén pedig a hatálybalépés előtt tájékoztatjuk a szolgáltatás csatornáin.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Szolgáltatási feltételek — Sytue One',
  'meta.terms.description':
    'A Sytue One szolgáltatási feltételei: szolgáltató, hatály, fiókok és szervezetek, elfogadható használat, rendelkezésre állás, az Ön adatai, szellemi tulajdon és irányadó jog.',
  'terms.title': 'Szolgáltatási feltételek',
  'terms.review.body':
    'Ezek a feltételek a szolgáltatást és annak használatát pontosan úgy írják le, ahogyan ma működik. A konkrét szerződési rendelkezések (szolgáltatási szint, felelősség és joghatóság) a végleges változatba kerülnek, amelyet jogi csapatunk vizsgál felül.',
  'terms.provider.title': 'Ki nyújtja a szolgáltatást',
  'terms.provider.body':
    'A Sytue One-t a Sytue Projects, S.L. (spanyol adóazonosító: B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spanyolország; bejegyezve a madridi cégjegyzékbe, 8. szakasz, M-887153. lap) nyújtja, kizárólag az Európai Unióban található infrastruktúráról (Scaleway, fr-par és nl-ams régió, valamint saját zóna Madridban), és a szolgáltatásra az uniós jog az irányadó.',
  'terms.scope.title': 'A szolgáltatás köre',
  'terms.scope.body':
    'A Sytue One szervezeteknek szóló produktivitási programcsomag: identitás (Sytue ID), levelezés, fájlok, dokumentumok, naptár, névjegyek és üzenetküldés videohívásokkal. A szolgáltatást szervezetenként lehet igénybe venni.',
  'terms.accounts.title': 'Fiókok és szervezetek',
  'terms.accounts.body':
    'Minden szervezet a Sytue ID-n (SSO + MFA) keresztül kezeli felhasználóit, csoportjait és jogosultságait. A szervezet adminisztrációja felel a fiókok felvételéért és eltávolításáért, valamint a szolgáltatásnak e fiókokon keresztüli használatáért.',
  'terms.use.title': 'Elfogadható használat',
  'terms.use.body':
    'Ön vállalja, hogy a szolgáltatást jogszerűen használja, és nem használja jogellenes tevékenységre, kéretlen üzenetekre, kártevők terjesztésére, harmadik felek jogainak megsértésére, sem olyan célra, amely más szervezetek számára veszélyezteti a szolgáltatás biztonságát vagy rendelkezésre állását.',
  'terms.availability.title': 'Rendelkezésre állás és támogatás',
  'terms.availability.body1':
    'Magas rendelkezésre állásra törekszünk, és folyamatosan végzünk karbantartást és fejlesztéseket. A konkrét szolgáltatásiszint-vállalásokat (SLA), ha az Ön csomagjára vonatkoznak, a szolgáltatási szerződés rögzíti. Támogatás elérhető itt:',
  'terms.data.title': 'Az Ön adatai',
  'terms.data.body1':
    'A szervezete által a programcsomagban tárolt tartalom a szervezeté. A programcsomag nyílt szabványokra épül (OIDC, JMAP, CalDAV, CardDAV, WebDAV), így adatai hordozhatók maradnak, és magával viheti őket. A személyes adatok kezelését a következő oldal ismerteti:',
  'terms.ip.title': 'Szellemi tulajdon',
  'terms.ip.body':
    'A Sytue One szoftver a Sytue saját fejlesztése, és a vonatkozó szellemi tulajdonjogok védik. A szervezete által a programcsomagban tárolt tartalom tulajdonjoga Önnél marad; azt kizárólag a szolgáltatás nyújtása érdekében kezeljük.',
  'terms.liability.title': 'Felelősség',
  'terms.liability.body':
    'Mindent megteszünk a megbízható és biztonságos szolgáltatásért. Az alkalmazandó garanciákat és felelősségkorlátozásokat a szolgáltatási szerződés rögzíti; e feltételek egyike sem zárja ki azt a felelősséget, amelynek kizárását a jogszabály nem engedi.',
  'terms.contact.title': 'Szerződéskötés és kapcsolat',
  'terms.contact.body1':
    'Szerződési feltételekkel, szervezeti árazással vagy a szolgáltatással kapcsolatos bármely kérdéssel írjon ide:',
  'terms.changes.title': 'Módosítások',
  'terms.changes.body':
    'E feltételeket frissíthetjük, hogy tükrözzék a szolgáltatás vagy a jogszabályok változásait. Lényeges változások esetén a hatálybalépés előtt tájékoztatjuk a szolgáltatás csatornáin, és frissítjük az „utolsó frissítés” dátumát.',
  'terms.law.title': 'Irányadó jog',
  'terms.law.body':
    'A szolgáltatásra az Európai Unió joga és a szolgáltató országának joga az irányadó. A jogviták rendezésére vonatkozó konkrét joghatóságot a végleges szöveg határozza meg. Ettől függetlenül megilleti a jog, hogy panaszt tegyen az adatvédelmi felügyeleti hatóságnál.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: a szuverén európai produktivitási programcsomag. Identitás, levelezés, fájlok, dokumentumok, naptár, csevegés, videohívások és PaaS, 100%-ban az EU-ban.',
  'seo.org.slogan': 'Az Ön produktivitása, szuverén és európai.',
  'seo.website.alternateName': 'Sytue One — Európai irodai csomag',
  'seo.office.appName': 'Sytue One — Európai irodai csomag',
  'seo.software.description':
    'Szuverén európai produktivitási programcsomag: levelezés (JMAP), fájlok (WebDAV), közös dokumentumok, naptár (CalDAV), névjegyek (CardDAV), csevegés, videohívások és PaaS. SSO a Sytue ID-val.',
  'seo.software.keywords':
    'európai office, európai irodai csomag, szövegszerkesztő, táblázatkezelő, bemutatók, PDF-szerkesztő, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Egyszeri bejelentkezés (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Levelezés, fájlok, dokumentumok, naptár, névjegyek, csevegés és videohívások',
  'seo.software.f3': 'Telepítési és felügyelt adatplatform',
  'seo.software.f4': 'Adatok 100%-ban az EU-ban (Scaleway)',
  'seo.offer.description': 'Ingyenes próbaidőszak, bankkártya nélkül.',
  'seo.downloads.description':
    'A Sytue One programcsomag natív alkalmazásai asztali gépre (macOS, Windows, Linux) és mobilra (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Ingyenes',
  'home.pricing.personal.freeStorage': '5 GB, egy személy részére',
  'home.pricing.personal.freeBody':
    'Levelezés, fájlok, fotók, dokumentumok, naptár, névjegyek, jegyzetek és szobák. Bankkártya és időkorlát nélkül.',
  'home.pricing.personal.note':
    'Az Ön szervezete az e-mail-címe: nincs szervezeti adminisztráció, ERP és Dashboards, minden más igen, a Sytue Admint is beleértve az integrációkhoz és migrációkhoz.',
  'home.pricing.personal.cta': 'Ingyenes fiók létrehozása',
  'grid.orgOnly': 'Csak szervezeteknek',
  'grid.enDesarrollo': 'Fejlesztés alatt',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB felhasználónként',
  'home.pricing.paidBody':
    'Szervezeteknek, és egyetlen személynek is. A teljes programcsomag — Sytue ERP, Sytue Dashboards és Sytue Admin a szervezete irányításához.',
  'home.pricing.thirdParty':
    'Minden csomag lehetővé teszi saját tárhely csatlakoztatását: Google Drive, Microsoft OneDrive, S3-tároló (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV-szerver, például Nextcloud vagy Internxt, vagy a saját helyiségeiben lévő NAS — nyitott portok nélkül, a Sytue alagútján keresztül. A csatlakoztatott tárhelyeken tárolt adatok biztonsági mentése és helyreállítása az ügyfél (az Ön) felelőssége, és a Sytue® mentesül a Sytue®-hez csatlakoztatott tárhelyeken bekövetkező adatvesztésért való minden felelősség alól.',
  'home.pricing.soon': 'Hamarosan',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB felhasználónként',
  'home.pricing.enterprise.support': 'Prémium támogatással.',
  'home.pricing.education': 'Oktatási intézmények: 50% kedvezmény a Pro csomagból.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Európai irodai csomag',
  'home.office.title': 'Az európai irodai csomag, alapoktól megírva',
  'home.office.body':
    'A Docus, a Calcus, a Diapos és a CertiPDF a Sytue saját irodai motorján fut — harmadik féltől származó motorok nélkül — natív DOCX, XLSX, PPTX, ODF és PDF támogatással böngészőben és asztali alkalmazásokban.',
  'home.office.cta': 'A Sytue európai irodai csomagjának megismerése',
  'productPage.officeSuite.title': 'A Sytue európai irodai csomagjának része',
  'productPage.officeSuite.body':
    'A dokumentumok, táblázatok, bemutatók és PDF-ek ugyanazon az európai motoron, Drive-tárhelyen és valós idejű közös szerkesztésen osztoznak.',
  'productPage.officeSuite.link': 'A teljes európai irodai csomag megtekintése',
  'meta.office.title': 'Európai irodai csomag — Sytue One (100% az EU-ban)',
  'meta.office.description':
    'A Sytue One szuverén európai irodai csomag az EU-ban: dokumentumok, táblázatok, bemutatók, PDF, levelezés és Drive. Kompatibilis a Word, Excel, PowerPoint és ODF fájlokkal.',
  'office.overline': 'Európai irodai csomag',
  'office.h1': 'Az alapoktól az EU-ban fejlesztett európai irodai csomag',
  'office.intro':
    'Dokumentumok, táblázatok, bemutatók és PDF-ek egyetlen szuverén európai irodai csomagban, levelezéssel, felhőtárhellyel, naptárral és videohívásokkal. Word, Excel, PowerPoint és OpenDocument fájlok nyithatók meg és menthetők böngészőben vagy natív asztali és mobilalkalmazásokban.',
  'office.note':
    'Ingyenes egyéni csomag (5 GB, kártya nélkül). Saját motor. 100% EU-infrastruktúra.',
  'office.apps.title': 'Négy irodai szerkesztő és a teljes munkakörnyezet',
  'office.apps.subtitle':
    'Minden szerkesztőt a Sytue írt alapoktól, és automatikusan az európai Drive-ba ment verzióelőzményekkel és valós idejű közös szerkesztéssel.',
  'office.apps.docs.summary':
    'Szövegszerkesztő stílusokkal, táblázatokkal, hivatkozásokkal, körlevéllel, változáskövetéssel, valamint DOCX, ODT és PDF exporttal.',
  'office.apps.sheets.summary':
    'Táblázatkezelő képletekkel, kimutatásokkal, diagramokkal, Solverrel, makrókkal és teljes XLSX, ODS és PDF kompatibilitással.',
  'office.apps.slides.summary':
    'Bemutatók szervezeti témákkal, SmartArt elemekkel, előadói nézettel és PPTX, ODP és PDF exporttal.',
  'office.apps.pdf.summary':
    'Natív PDF-olvasó és -szerkesztő: megjegyzések, űrlapok, aláírások, végleges kitakarás és oldalkezelés.',
  'office.connected.title': 'Az iroda többi eszköze alapból beépítve',
  'office.compat.title': 'Nyílt formátumok és valódi irodai kompatibilitás',
  'office.compat.subtitle':
    'Zökkenőmentes munka Microsoft Office és OpenDocument fájlokkal az európai adatszuverenitás és a nyílt szabványok megőrzése mellett.',
  'office.compat.colApp': 'Alkalmazás',
  'office.compat.colRole': 'Irodai funkció',
  'office.compat.colFormats': 'Támogatott formátumok és szabványok',
  'office.compat.docsRole': 'Szöveges dokumentumok',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Táblázatok',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Bemutatók',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-dokumentumok',
  'office.compat.pdfFormats': 'PDF (ISO 32000), űrlapok, megjegyzések, aláírások, kitakarás',
  'office.compat.suiteRole': 'Levelezés, fájlok, naptár és névjegyek',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — átállás Microsoft 365-ről és Google Workspace-ről',
  'office.pillars.title': 'Miért a Sytue az európai irodai csomag',
  'office.pillars.engine.title': 'Saját európai irodai motor',
  'office.pillars.engine.body':
    'A Docus, a Calcus, a Diapos és a CertiPDF a Sytue Projects, S.L. által az EU-ban alapoktól fejlesztett eredeti szoftver, nem harmadik fél motorjának átnevezett változata.',
  'office.pillars.eu.title': '100%-ban az Európai Unióban üzemeltetve',
  'office.pillars.eu.body':
    'Minden adat a Scaleway európai régióiban (Párizs és Amszterdam) és a madridi saját zónánkban marad a GDPR szerint, EGT-n kívüli alfeldolgozók és hirdetési profilok nélkül.',
  'office.pillars.native.title': 'Web és valódi natív alkalmazások',
  'office.pillars.native.body':
    'Használható bármely böngészőből, illetve telepíthető natív asztali alkalmazásként Windowsra, macOS-re, Ubuntura és Linuxra, valamint mobilra iOS-en és Androidon.',
  'office.pillars.migration.title': 'Támogatott átállás és saját tárhely',
  'office.pillars.migration.body':
    'Levelek, fájlok, naptárak és névjegyek áthozása Microsoft 365-ből vagy Google Workspace-ből, továbbá Google Drive, Microsoft OneDrive, Nextcloud, S3 vagy helyi NAS csatlakoztatása.',
  'office.faq.title': 'Gyakori kérdések a Sytue európai irodai csomagjáról',
  'office.faq.q1': 'Mit tartalmaz a Sytue One európai irodai csomag?',
  'office.faq.a1':
    'A Sytue One négy alapoktól fejlesztett szerkesztőt egyesít — Sytue Docus, Sytue Calcus, Sytue Diapos és Sytue CertiPDF — a Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms és Sytue ID szolgáltatásokkal egyetlen bejelentkezés alatt.',
  'office.faq.q2':
    'Kompatibilis a Microsoft Office (Word, Excel, PowerPoint) és az OpenDocument fájlokkal?',
  'office.faq.a2':
    'Igen. A Docus, a Calcus és a Diapos egyaránt megnyitja, szerkeszti és exportálja a Microsoft Office (DOCX, XLSX, PPTX), az OpenDocument (ODT, ODS, ODP) és a PDF formátumokat. A CertiPDF natívan kezeli az ISO 32000 PDF szabványt.',
  'office.faq.q3': 'Ingyenes ez az európai irodai csomag, vagy mennyibe kerül?',
  'office.faq.a3':
    'Egy fő részére tartósan ingyenes csomag érhető el 5 GB tárhellyel, bankkártya és időkorlát nélkül. Szervezeteknek a Pro havi 5 € felhasználónként (200 GB, oktatási intézményeknek 50% kedvezmény), az Enterprise havi 25 € (1 TB), áfa nélkül.',
  'office.faq.q4': 'Miben különbözik a Sytue irodai motorja más európai csomagoktól?',
  'office.faq.a4':
    'A Sytue nem csomagol át és nem ágaztat le harmadik féltől származó motorokat. Minden szerkesztő — Docus, Calcus, Diapos és CertiPDF — és minden szolgáltatás eredeti európai fejlesztés nyílt protokollokra építve.',
  'office.faq.q5': 'Hol tárolják a dokumentumokat, és hogyan teljesül a GDPR?',
  'office.faq.a5':
    'A teljes felügyelt infrastruktúra kizárólag az Európai Unióban működik: a Scaleway párizsi (fr-par) és amszterdami (nl-ams) régióiban, valamint egy madridi saját zónában. Az adatok átvitel közben (TLS 1.3) és tároláskor is titkosítottak, nem értékesítik őket, és nem használják hirdetésre vagy MI-tanításra.',
  'office.faq.q6':
    'Működik böngészőben és asztali alkalmazásként is Windows, macOS és Linux rendszereken?',
  'office.faq.a6':
    'Igen. A teljes irodai csomag fut modern böngészőkben valós idejű közös szerkesztéssel, emellett natív telepítőket kínál Windowsra, macOS-re, Ubuntura/Debianra és Linuxra, valamint iOS és Android alkalmazásokat.',
  'office.faq.q7': 'Hogyan állhat át egy szervezet Microsoft 365-ről vagy Google Workspace-ről?',
  'office.faq.a7':
    'A Sytue Admin migrációs eszközöket kínál levelek, fájlok, naptárak és névjegyek áthozásához Microsoft 365-ből vagy Google Workspace-ből, és minden csomag lehetővé teszi Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 vagy helyi NAS csatlakoztatását.',
};
