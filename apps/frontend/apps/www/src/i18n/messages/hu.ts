/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hu: AppCatalog<typeof en> = {
  'skip.content': 'Ugrás a tartalomra',
  'nav.products': 'Termékek',
  'nav.sovereignty': 'Szuverenitás',
  'nav.standards': 'Nyílt szabványok',
  'nav.pricing': 'Árak',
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
    'Adatfeldolgozási szerződés, adatkezelési nyilvántartás, eljárásrend az érintetti kérelmekhez és megőrzési idők. Titkosítás átvitel közben (TLS 1.3) és tárolva.',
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
  'grid.discover': 'Részletek',
  'product.mail.blurb':
    'Privát, európai levelezés JMAP-on keresztül — nyomkövetők és hirdetések nélkül.',
  'product.drive.blurb': 'Fájlok és együttműködés saját márkanév alatt.',
  'product.docs.blurb': 'Dokumentumok, táblázatok és diák valós idejű közös szerkesztéssel.',
  'product.calendar.blurb': 'CalDAV-naptár, amely összekapcsolódik a programcsomag többi részével.',
  'product.contacts.blurb': 'CardDAV-névjegyek, az egész szervezetben megosztva.',
  'product.notes.blurb':
    'Jegyzetfüzetek, amelyekbe bármi belefér: szöveg, fájlok, események, teljes dokumentumok.',
  'product.photos.blurb':
    'Fotógaléria és -szerkesztő: az eredetik a Drive-ban, a szerkesztések receptként.',
  'product.rooms.blurb': 'Csatornák, üzenetek és csapat-videohívások egy helyen.',
  'product.cast.blurb':
    'Igény szerinti videó és élő közvetítés: feltöltés, adás és megosztás, az EU-ban.',
  'product.pages.blurb':
    'Weboldalak és webáruházak a vállalkozása számára, az igényei szerint megtervezve és az EU-ban közzétéve.',
  'product.bases.blurb':
    'Közös relációs táblák ügyfelekhez, rendelésekhez vagy készlethez, az EU-ban.',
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
  'product.mail.p1': 'Gyors beérkező levelek szálakkal, címkékkel, szűrőkkel és kereséssel.',
  'product.mail.p2': 'Fájlok csatolása közvetlenül a Sytue Drive-ból.',
  'product.mail.p3': 'E-mail átalakítása Calendar-eseménnyé.',
  'product.mail.p4':
    'Titkosítás átvitel közben (TLS 1.3). A Sytue infrastruktúrája az EU-ban található. A külső szolgáltatások helye a szolgáltatójuktól függ.',
  'product.drive.tagline': 'Fájljai és együttműködése a szervezete márkaneve alatt.',
  'product.drive.standard': 'WebDAV (nyílt szabvány)',
  'product.drive.p1':
    'Feltöltés, rendszerezés és megosztás ellenőrzött hivatkozásokkal (jogosultság és lejárat).',
  'product.drive.p2': 'Dokumentumok és képek előnézete közvetlenül az oldalon.',
  'product.drive.p3': 'Csatolás a Mailben a fájl megkettőzése nélkül.',
  'product.drive.p4': 'S3-alapú tárhely európai régiókban.',
  'product.docs.tagline': 'Dokumentumok, táblázatok és diák valós idejű közös szerkesztéssel.',
  'product.docs.standard': 'Valós idejű közös szerkesztés',
  'product.docs.p1': 'Közös írás élő jelenléttel és azonnali változásokkal.',
  'product.docs.p2': 'Táblázatok képletekkel és feltételes formázással.',
  'product.docs.p3': 'Bemutatók az Ön márkájával.',
  'product.docs.p4': 'Minden az Ön európai Drive-jában mentve.',
  'product.calendar.tagline': 'Az Ön naptára, a programcsomag többi részéhez kapcsolva.',
  'product.calendar.standard': 'CalDAV (nyílt szabvány)',
  'product.calendar.p1': 'Napi, heti és havi nézet.',
  'product.calendar.p2': 'Ismétlődő események és emlékeztetők.',
  'product.calendar.p3': 'Események létrehozása közvetlenül egy Mail-levélből.',
  'product.calendar.p4': 'Bármely CalDAV-klienssel működik.',
  'product.contacts.tagline': 'Szervezete névjegyei, megosztva és hordozhatóan.',
  'product.contacts.standard': 'CardDAV (nyílt szabvány)',
  'product.contacts.p1': 'Közös címjegyzék az egész szervezet számára.',
  'product.contacts.p2': 'Importálás és exportálás vCard formátumban.',
  'product.contacts.p3': 'Ismétlődések egyesítése adatvesztés nélkül.',
  'product.contacts.p4': 'Bármely CardDAV-klienssel működik.',
  'product.notes.tagline': 'Minden, amit meg szeretne őrizni, egy helyen és a saját kezében.',
  'product.notes.standard': 'Saját modell nyílt szabványokon (saját REST API)',
  'product.notes.p1':
    'Egymásba ágyazott jegyzetfüzetek szabad vásznon, oszlopokban vagy listaként.',
  'product.notes.p2':
    'Bármilyen jegyzet: szöveg, teendők, hivatkozások, fájlok, Calendar-események, Docs-dokumentumok.',
  'product.notes.p3': 'Végpontok közötti titkosítás: a jelmondat soha nem hagyja el a böngészőjét.',
  'product.notes.p4': 'Ön dönti el, mi kerül a keresésbe — és mi soha.',
  'product.rooms.tagline': 'Csatornák, üzenetek és csapat-videohívások egységesen.',
  'product.rooms.standard': 'Valós idejű üzenetek és hívások',
  'product.rooms.p1': 'Csatornák csapatonként vagy projektenként.',
  'product.rooms.p2': 'Minden csatornába beépített videohívás.',
  'product.rooms.p3': 'Említések és értesítések egységesen a teljes programcsomagban.',
  'product.rooms.p4': 'Kereshető előzmények a Sytue One bármely pontjáról.',
  'product.cloud.p4': 'Egyéni domainek automatikus TLS-sel.',
  'product.cloud.p3': 'Felügyelt S3-tárhely és függvények.',
  'product.cloud.p2': 'Postgres-adatbázis automatikus REST API-val.',
  'product.cloud.p1': 'Előnézet minden PR-hez és azonnali visszaállítás.',
  'product.cloud.standard': 'Kubernetes-natív PaaS',
  'product.cloud.tagline': 'Kódja telepítve, adatai felügyelve, az Európai Unióban.',
  'product.id.tagline': 'Egy identitás a teljes programcsomaghoz. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (nyílt szabvány)',
  'product.id.p1': 'Egyszeri bejelentkezés minden termékbe.',
  'product.id.p2': 'MFA és hozzáférési kulcsok (WebAuthn).',
  'product.id.p3': 'Automatikus felhasználókiosztás (SCIM) a címtárából.',
  'product.id.p4': 'Profil és biztonság egy helyen.',
  'product.one.tagline': 'A teljes Sytue One egy kattintásnyira, ugyanazon az ajtón át.',
  'product.one.standard': 'Egyetlen bejelentkezés (Sytue ID) a teljes programcsomaghoz',
  'product.one.p1':
    'Indító az összes alkalmazásával és azokkal, amelyeket szervezete csatlakoztat.',
  'product.one.p2': 'Keresés a teljes programcsomagban (⌘K) bármely képernyőről.',
  'product.one.p3':
    'A mai napirend és az olvasatlan levelek a kezdőlapon, a programcsomag legutóbbi eseményei és az értesítései mellett.',
  'product.one.p4': 'Csatlakoztassa eszközeit, és töltse le a natív alkalmazásokat.',
  'product.sheets.tagline': 'Értelmes számok egy táblázatban, amely együtt dolgozik Önnel.',
  'product.sheets.standard': 'ODF/OOXML formátumok és valós idejű közös szerkesztés',
  'product.sheets.p1': 'Képletek, feltételes formázás és adatérvényesítés.',
  'product.sheets.p2': 'Külső adatok behozása és lekérdezése a táblázat elhagyása nélkül.',
  'product.sheets.p3': 'Diagramok, értékgörbék, szeletelők és adattáblák.',
  'product.sheets.p4': 'Exportálás ODS és XLSX formátumba; Excel-fájlok megnyitása.',
  'product.slides.tagline': 'Mesélje el a történetet; a dia lépést tart.',
  'product.slides.standard': 'ODF/OOXML formátumok és valós idejű közös szerkesztés',
  'product.slides.p1': 'Bemutatótémák a szervezete arculatával.',
  'product.slides.p2': 'Előadói nézet jegyzetekkel és a következő diával.',
  'product.slides.p3': 'Képek, alakzatok, diagramok és SmartArt.',
  'product.slides.p4': 'Exportálás ODP, PPTX és PDF formátumba; PowerPoint-fájlok megnyitása.',
  'product.pdf.tagline': 'PDF az elejétől a végéig, a böngészőjében.',
  'product.pdf.standard': 'PDF (ISO 32000) szabványos megjegyzésekkel és űrlapokkal',
  'product.pdf.p1': 'Kiemelés, aláhúzás, megjegyzés és rajzolás a dokumentumon.',
  'product.pdf.p2': 'Űrlapok: mezők kitöltése vagy saját űrlap készítése.',
  'product.pdf.p3': 'Egyesítés, kivonatolás, forgatás, számozás és vízjel.',
  'product.pdf.p4': 'Aláírási panel, végleges kitakarás és jelszóval védett dokumentumok.',
  'product.console.tagline': 'A programcsomag irányítása egyetlen képernyőről.',
  'product.console.standard': 'SCIM, SAML és OpenID Connect (nyílt szabványok)',
  'product.console.p1': 'Felhasználók, csoportok (dinamikusak is) és szerepkörök.',
  'product.console.p2': 'SSO a szolgáltatójával és SCIM-alapú felhasználókiosztás.',
  'product.console.p3':
    'Feltételes hozzáférési szabályok, eszközök és jóváhagyáshoz kötött kiemelt hozzáférés.',
  'product.console.p4': 'SIEM-be exportálható auditnapló és jogi megőrzési kötelezettségek.',
  'product.erp.tagline': 'A teljes ERP, a modellkatalógus mint adatfájl.',
  'product.erp.standard': 'Kettős könyvvitel, JSON-modellkatalógus és egyetlen REST API',
  'product.erp.p1':
    'Huszonnégy modul és harminchat modell: partnerek, értékesítés, beszerzés, készlet, gyártás, számlázás, könyvelés, projektek és HR.',
  'product.erp.p2':
    'Egy modul hozzáadása egy JSON-fájl megírását jelenti: nincs migráció, nincs új útvonal és nincs felületi munka.',
  'product.erp.p3':
    'A pénzösszegek egész centben tárolódnak, soha nem lebegőpontosan, és az egyensúlyt az adatbázis kényszeríti ki.',
  'product.erp.p4':
    'A lekönyvelt tételek érinthetetlenek: egy újabb tétellel javíthatók, és éppen ez különbözteti meg a főkönyvet a táblázattól.',
  'product.one.f1':
    'Indító a programcsomag alkalmazásaival és a szervezete által csatlakoztatott külső alkalmazásokkal.',
  'product.one.f2':
    'Gyorsműveletek: e-mail írása, új dokumentum, feltöltés a Drive-ba, esemény létrehozása.',
  'product.one.f3':
    'Legutóbbiak a programcsomagban: a legutóbbi elemek a Drive-ból, Docusból, Mailből vagy Roomsból.',
  'product.one.f4': 'Globális keresés ⌘K vagy Ctrl K billentyűvel, minden alkalmazás találataival.',
  'product.one.f5': 'Értesítési központ és jelenlét, közösen a teljes programcsomagban.',
  'product.one.f6':
    'Eszközök csatlakoztatása: profil iPhone-ra és Macre, Androidra és asztali gépre, két lépésben.',
  'product.one.f7': 'A natív asztali és mobilalkalmazások letöltése.',
  'product.one.f8': 'Üdvözlő varázsló, amely kézikönyvek nélkül készíti fel a szervezetet.',
  'product.mail.f1': 'Beszélgetésszálak olvasással, válasszal és továbbítással egy kattintásra.',
  'product.mail.f2':
    'Mappák, színes címkék és keresés operátorokkal (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatikus szabályok, amelyek érkezéskor archiválják, címkézik vagy áthelyezik a leveleket.',
  'product.mail.f4': 'Ütemezett küldés és „Küldés visszavonása”.',
  'product.mail.f5': 'Aláírások, feladói álnevek és automatikus szabadságüzenet.',
  'product.mail.f6': 'Megosztott és delegált postafiókok olvasási és küldési jogosultsággal.',
  'product.mail.f7':
    'Formázott szöveges szerkesztő, mellékletek a Sytue Drive-ból fájlmásolatok nélkül.',
  'product.mail.f8':
    'A távoli tartalom alapértelmezésben tiltva: senki sem tudja meg, mikor nyit meg egy e-mailt.',
  'product.mail.f9':
    'Az aláírt levelek (PGP és S/MIME) felismerése és jelölése; TLS átvitel közben.',
  'product.mail.f10':
    'Hozzáférés Thunderbirdből, Outlookból, Apple Mailből vagy telefonról is, alkalmazásjelszavakkal.',
  'product.mail.f11':
    'Címzettek címkeként, a Contacts címjegyzéke egy kattintásra, és figyelmeztetés, ha azt írja, „mellékelem”, de nem csatol semmit.',
  'product.mail.f12':
    'Szabályok közvetlenül egy megnyitott levélből, a kuka ürítése egy lépésben és billentyűparancsok a „?” billentyűvel.',
  'product.drive.f1':
    'Saját meghajtó, csapatmeghajtók, velem megosztott, legutóbbiak, kedvencek és kuka.',
  'product.drive.f2':
    'Feltöltés húzással; mappák, áthelyezés, másolás, átnevezés és többszörös kijelölés.',
  'product.drive.f3':
    'Megosztási hivatkozások két szinttel (megtekintés vagy szerkesztés), jelszóval és lejárattal.',
  'product.drive.f4': 'Verzióelőzmények visszaállítással.',
  'product.drive.f5': 'Dokumentumok, képek és PDF-ek előnézete letöltés nélkül.',
  'product.drive.f6':
    'Irodai dokumentumok megnyitása és szerkesztése a Docusban, Calcusban és Diaposban; PDF-ek a CertiPDF-ben.',
  'product.drive.f7':
    'Érzékenységi címkék, amelyek letiltják a nyilvános hivatkozásokat ott, ahová nem valók.',
  'product.drive.f8':
    'Megosztás egy Rooms-csatornán vagy csatolás a Mailben a fájl megkettőzése nélkül.',
  'product.drive.f9': 'WebDAV-hozzáférés és asztali kliens, hogy fájljait a számítógépén lássa.',
  'product.drive.f10': 'S3-tárhely európai régiókban, a kvóta mindig látható.',
  'product.docs.f1':
    'Valós idejű közös szerkesztés jelenléttel, egymás munkájának zavarása nélkül.',
  'product.docs.f2':
    'Lapfüles menüszalag: Kezdőlap, Beszúrás, Hivatkozások, Levelezés és Korrektúra.',
  'product.docs.f3': 'Táblázatok, képek, alakzatok, SmartArt, diagramok, szimbólumok és vízjelek.',
  'product.docs.f4': 'Hivatkozások: tartalomjegyzék, lábjegyzetek, idézetek és irodalomjegyzék.',
  'product.docs.f5': 'Levelezés: körlevél leveleken és címkéken.',
  'product.docs.f6': 'Szálakba rendezett megjegyzések, változások áttekintése és verziók.',
  'product.docs.f7':
    'Opcionális MI-asszisztens átfogalmazáshoz, fordításhoz vagy összefoglaláshoz, csak ha szervezete engedélyezi.',
  'product.docs.f8': 'Exportálás ODT, DOCX és PDF formátumba; Word-fájlok megnyitása a Drive-ból.',
  'product.docs.f9': 'Élőfejek, élőlábak, oldalszámozás és újrahasznosítható blokkok.',
  'product.docs.f10': 'Automatikus mentés az Ön európai Drive-jába, előzményekkel.',
  'product.docs.f11':
    'Letöltés a kezdőlapról PDF, HTML, Markdown, OpenDocument vagy Microsoft Office formátumban.',
  'product.sheets.f1': 'Képletek környezetfüggő súgóval és azonnali újraszámolással.',
  'product.sheets.f2':
    'Feltételes formázás, adatérvényesítés és területi beállítás szerinti számformátumok.',
  'product.sheets.f3': 'Többféle diagram, értékgörbék és szeletelők.',
  'product.sheets.f4': 'Adattáblák összegekkel és rendezéssel; kimutatás.',
  'product.sheets.f5': 'Külső adatok: csatlakoztasson egy forrást, és kérdezze le a táblázatból.',
  'product.sheets.f6': 'Solver a célt teljesítő érték megtalálásához.',
  'product.sheets.f7': 'Makrók az ismétlődő feladatok automatizálásához.',
  'product.sheets.f8': 'Valós idejű együttműködés jelenléttel és megjegyzésekkel.',
  'product.sheets.f9': 'Szűrők, szeletelők és keresés a táblázaton belül.',
  'product.sheets.f10':
    'Exportálás ODS, XLSX és PDF formátumba; Excel-fájlok megnyitása a Drive-ból.',
  'product.slides.f1': 'Témák és paletták a szervezete márkájához igazítva.',
  'product.slides.f2': 'Vászon alakzatokkal, képekkel, diagramokkal, SmartArttal és összekötőkkel.',
  'product.slides.f3': 'Teljes képernyős bemutatás előadói nézettel és jegyzetekkel.',
  'product.slides.f4': 'Valós idejű együttműködés jelenléttel és megjegyzésekkel.',
  'product.slides.f5': 'Diák hátterekkel, plakátokkal és elrendezésekkel.',
  'product.slides.f6': 'Exportálás ODP, PPTX és PDF formátumba.',
  'product.slides.f7': 'PowerPoint-fájlok megnyitása a Drive-ból.',
  'product.slides.f8': 'Automatikus mentés verziókkal.',
  'product.pdf.f1':
    'Gyors megjelenítő vázlattal, miniatűrökkel, kereséssel és oldalhoz vagy szélességhez igazított nagyítással.',
  'product.pdf.f2':
    'Megjegyzések: kiemelés, aláhúzás, áthúzás, megjegyzés, rajz, alakzatok, nyilak és bélyegzők.',
  'product.pdf.f3': 'Szövegdobozok, mérések és területi pillanatképek.',
  'product.pdf.f4': 'Űrlapok: meglévő mezők kitöltése vagy saját mezők hozzáadása.',
  'product.pdf.f5': 'Dokumentum-aláírási panel.',
  'product.pdf.f6':
    'Végleges kitakarás: amit megjelöl, az a fájlból tűnik el, nem csak a nézetből.',
  'product.pdf.f7':
    'Oldalak: egyesítés, kivonatolás, törlés, forgatás, számozás (Bates is), élőfejek és élőlábak.',
  'product.pdf.f8': 'Vízjel, háttér és szerkeszthető metaadatok.',
  'product.pdf.f9': 'Jelszóval védett dokumentumok és jogosultságok.',
  'product.pdf.f10': 'Felolvasás és szálakba rendezett megjegyzések.',
  'product.calendar.f1': 'Havi, heti, napi és napirend nézet, mininaptárral és „Ma” gombbal.',
  'product.calendar.f2':
    'Napi, heti vagy havi ismétlődés befejezéssel; csak ennek, ennek és a következőknek, vagy az összesnek a szerkesztése.',
  'product.calendar.f3': 'Eseményenkénti emlékeztetők és értesítések a programcsomagban.',
  'product.calendar.f4': 'Meghívók válasszal (részt veszek, talán, nem) és nyomon követéssel.',
  'product.calendar.f5': '„Időpont keresése”, amely minden résztvevőnek szabad.',
  'product.calendar.f6': 'Foglalható termek és erőforrások elérhetőséggel.',
  'product.calendar.f7': 'Megosztott naptárak jogosultságokkal, és az Önnel megosztott naptárak.',
  'product.calendar.f8': 'Feliratkozás külső naptárakra (ICS) és több, színkóddal jelölt naptár.',
  'product.calendar.f9': 'Esemény létrehozása Mail-üzenetből vagy jegyzetből.',
  'product.calendar.f10': 'Bármely CalDAV-klienssel működik: Apple Calendar, Thunderbird és mások.',
  'product.calendar.f11':
    'Esemény duplikálása vagy másolása a saját naptárba, és letöltése .ics fájlként a Sytue-n kívüliek számára.',
  'product.contacts.f1': 'Címjegyzékek, köztük a szervezet közös címjegyzéke.',
  'product.contacts.f2':
    'Teljes adatlap: telefonszámok, e-mailek, címek, szervezet, születésnap, jegyzetek és fotó.',
  'product.contacts.f3': 'Címkék és kedvencek a csoportosításhoz és a kereséshez.',
  'product.contacts.f4': 'Ismétlődések felismerése és egyesítése adatvesztés nélkül.',
  'product.contacts.f5': 'vCard és CSV importálása és exportálása; egyetlen névjegy exportálása.',
  'product.contacts.f6': 'Tömeges műveletek és helyreállítható kuka.',
  'product.contacts.f7': 'Azonnali keresés és automatikus kiegészítés gépelés közben a Mailben.',
  'product.contacts.f8': 'Bármely CardDAV-klienssel működik.',
  'product.contacts.f9': 'Közelgő születésnapok a címjegyzékből, a hónap születésnapjai kiemelve.',
  'product.contacts.f10':
    'Megbeszélés létrehozása egy névjeggyel vagy a névjegy e-mail-címének másolása az adatlap elhagyása nélkül.',
  'product.notes.f1':
    'Egymásba ágyazott jegyzetfüzetek ikonnal és színnel; három elrendezés: szabad, oszlopok és lista.',
  'product.notes.f2':
    'Tizenkét jegyzettípus: szöveg, teendők, hivatkozások, szín, kép, valamint hivatkozások a Drive, Docus, Calendar, Rooms elemeire és más jegyzetekre.',
  'product.notes.f3':
    'Formázást támogató szerkesztő (félkövér, listák, hivatkozások), amely kilépéskor ment.',
  'product.notes.f4':
    'Címkék, rögzítés, duplikálás, áthelyezés jegyzetfüzetek között, csoportosítás és húzás a vásznon.',
  'product.notes.f5':
    'Láthatóság jegyzetfüzetenként: privát, személyes, szervezeti vagy nyilvános hivatkozás.',
  'product.notes.f6':
    'Titkosítás a böngészőben az érzékeny jegyzetfüzetekhez: a Sytue nem tudja elolvasni őket.',
  'product.notes.f7': 'Ön dönti el, mely jegyzetfüzetek kerüljenek a programcsomag keresésébe.',
  'product.notes.f8': 'Visszahivatkozások: mely jegyzetek mutatnak erre.',
  'product.notes.f9':
    'Teljes jegyzetfüzet exportálása HTML, PDF, Markdown és más formátumba; másolatok importálása.',
  'product.notes.f10':
    'Jegyzet megosztása Rooms-csatornán; jegyzetek létrehozása ráejtéssel vagy beillesztéssel.',
  'product.notes.f11':
    'Táblázatok a szerkesztőben és Markdown-rövidítések gépelés közben: „- ”, „# ”, „> ” és „```”.',
  'product.notes.f12':
    'Jegyzet áthelyezése másik jegyzetfüzetbe, egyetlen jegyzet exportálása és a jegyzetfüzet tetszés szerinti rendezése.',
  'product.photos.tagline': 'Az Ön fotói rendezetten és ízlése szerint, Európa elhagyása nélkül.',
  'product.photos.standard': 'Eredetik a Sytue Drive-ban; szerkesztőmotor a böngészőjében',
  'product.photos.p1': 'Havonkénti idővonal név szerinti kereséssel.',
  'product.photos.p2': 'Albumok borítóképpel; teljes képernyős megjelenítő.',
  'product.photos.p3':
    'Szerkesztő fényhez, színhez, forgatáshoz, tükrözéshez és vágáshoz, valós időben.',
  'product.photos.p4': 'Minden szerkesztés egy recept: az eredetihez soha nem nyúlunk.',
  'product.photos.f1':
    'Havonként csoportosított idővonal név szerinti kereséssel és éles miniatűrökkel.',
  'product.photos.f2':
    'Albumok: létrehozás, átnevezés, borítókép választása, hozzáadás a megjelenítőből és eltávolítás.',
  'product.photos.f3': 'Teljes képernyős megjelenítő billentyűzetes navigációval.',
  'product.photos.f4':
    'Szerkesztő négy csúszkával (expozíció, kontraszt, telítettség, színhőmérséklet), forgatással és tükrözéssel.',
  'product.photos.f5': 'Vágás húzással és billentyűparancsok; GPU-előnézet CPU-tartalékkal.',
  'product.photos.f6':
    'Minden szerkesztés külön tárolt recept: a Drive-ban lévő eredeti soha nem módosul.',
  'product.photos.f7':
    'Exportálás teljes felbontásban, a szerveren az előnézettel azonos képletekkel renderelve.',
  'product.photos.f8': 'Kuka visszaállítással.',
  'product.photos.f9':
    'Az eredetik az Ön Sytue Drive-jában vannak; a származékok újragenerálható gyorsítótárat alkotnak.',
  'product.photos.f10': 'Az EXIF-adatokat magából a fájlból olvassuk; minden az Európai Unióban.',
  'product.photos.f11':
    'Többszörös kijelölés hónaponként: új albumba, a kukába vagy egyszerre letöltve.',
  'product.photos.f12':
    'Diavetítés, teljes méret, forgatás a megjelenítőből és vágás rögzített képaránnyal.',
  'product.rooms.f1':
    'Nyilvános és privát csatornák kategóriákban; közvetlen üzenetek és csoportok.',
  'product.rooms.f2':
    'Szálak, reakciók, említések, kitűzött és mentett üzenetek, valamint piszkozatok.',
  'product.rooms.f3':
    'Formázás „Aa” sávval és billentyűparancsokkal: félkövér, dőlt, kód, idézetek, listák és hivatkozások.',
  'product.rooms.f4': 'Mellékletek, képek, GIF-ek és egyéni emojik; fájlok a Drive-ból.',
  'product.rooms.f5': 'Ütemezett küldés, prioritás, olvasási visszaigazolás és „látták”.',
  'product.rooms.f6': 'Perjeles parancsok és kártyák: szavazások és kiosztható feladatok.',
  'product.rooms.f7':
    'Videohívások a csatornán belül: kamera, képernyő, kézfeltartás, csevegés és felvétel.',
  'product.rooms.f8': 'Ütemezett megbeszélések és meghívási hivatkozások.',
  'product.rooms.f9': 'Botok, webhookok és integrációk más eszközökkel.',
  'product.rooms.f10': 'Jelenlét és egyéni állapot; csatornánkénti értesítési beállítások.',
  'product.rooms.f11': 'Keresés az előzményekben, a teljes programcsomagból is.',
  'product.rooms.f12': 'Valós idő WebSocketen, újracsatlakozással és elveszett üzenetek nélkül.',
  'product.rooms.f13':
    'Gyors csatornaváltás Ctrl+G billentyűvel, minden olvasottként jelölése és billentyűparancsok a „?” billentyűvel.',
  'product.cast.tagline':
    'Az Ön videói és élő adásai, igény szerint és valós időben, Európa elhagyása nélkül.',
  'product.cast.standard': 'HLS-lejátszás a böngészőben; RTMP-bemenet bármely közvetítőprogramból',
  'product.cast.p1': 'Töltsön fel egy videót, és több minőségben átkódoljuk bármilyen képernyőre.',
  'product.cast.p2': 'Adjon élőben közvetítőprogramból, a böngészőből vagy az alkalmazásból.',
  'product.cast.p3':
    'Négy láthatósági szint: nyilvános, nem listázott, szervezet vagy megadott személyek.',
  'product.cast.p4': 'Élő csevegés és hozzászólások, a közzétevő alapvető moderálásával.',
  'product.cast.f1': 'Töltsön fel legfeljebb 8 GiB-os videókat; az eredeti megmarad.',
  'product.cast.f2': 'Adaptív lejátszás három minőségben; a böngésző választja a legjobbat.',
  'product.cast.f3': 'Élő közvetítés közvetítőprogramból RTMP-n, személyenkénti adáskulccsal.',
  'product.cast.f4':
    'Élőben a böngészőből vagy az alkalmazásból: kamera és mikrofon. Képernyőmegosztás támogatott böngészőkben, asztali rendszereken és Androidon; az iOS/iPadOS-alkalmazásban nem érhető el.',
  'product.cast.f5': 'Az élő adások felvételei automatikusan igény szerinti videókká válnak.',
  'product.cast.f6': 'Nyilvános kezdőlap és szervezetenként egy csatorna, indexelhetően.',
  'product.cast.f7':
    'Nem listázott hivatkozások, csak a szervezetnek szóló videók vagy hozzáférés megadott személyeknek @felhasználónév alapján.',
  'product.cast.f8':
    'Élő csevegés és szálakba rendezett hozzászólások, a közzétevő és a szervezet adminisztrátorai által moderálva.',
  'product.cast.f9': 'Beágyazható lejátszó és oEmbed a nyilvános és nem listázott videókhoz.',
  'product.cast.f10': 'A tárhely az Ön Sytue Drive-kvótájába számít; minden az Európai Unióban.',
  'product.cast.f11':
    '„Feltöltés a Castba” a Sytue Drive-ból: a videó másolata a Castba kerül, a fájl a Drive-ban marad.',
  'product.pages.tagline':
    'A cége weboldala és webáruháza, vizuális szerkesztőben megtervezve és Európából kilépés nélkül közzétéve.',
  'product.pages.standard':
    'Statikus, akadálymentes HTML és CSS harmadik féltől származó sütik nélkül; Astro-exportálás',
  'product.pages.p1':
    'Vizuális szerkesztő keretekkel, amelyek maguktól alkalmazkodnak az asztali géphez, a táblagéphez és a mobilhoz.',
  'product.pages.p2': 'Tíz ágazati sablon valódi szövegekkel és közkincs fotókkal.',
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
  'product.bases.tagline':
    'Összekapcsolt táblák ügyfelek, rendelések vagy készlet vezetéséhez, jogosultságokkal és minden változás naplójával.',
  'product.bases.standard': 'Nyílt CSV és JSON; a sémát és a kapcsolatokat maga az adatbázis védi',
  'product.bases.p1':
    'Ügyfelek, rendelések vagy készlet összekapcsolt táblákban, adatbázis-ismeret nélkül.',
  'product.bases.p2': 'Ossza meg a szervezetével az Ön által választott szereppel.',
  'product.bases.p3': 'Minden változás naplózva van: ki végezte, és mi volt korábban.',
  'product.bases.p4': 'Az adatai az EU-ban maradnak, és bármikor exportálhatja őket.',
  'product.bases.f1':
    'Táblák szöveg-, szám-, dátum-, jelölőnégyzet-, egyszeres és többszörös választású mezőkkel.',
  'product.bases.f2':
    'Kapcsolatok a táblák között: kösse a rendelést az ügyfeléhez, és az adatbázis nem engedi megszakítani a kapcsolatot.',
  'product.bases.f3':
    'Billentyűzettel szerkeszthető rács, képernyőolvasóval olvasható és telefonon is használható.',
  'product.bases.f4':
    'Jogosultságok adatbázisonként és táblánként: tulajdonos, szerkesztő, hozzászóló és olvasó.',
  'product.bases.f5': 'CSV-fájl importálása új táblaként, exportálás CSV-be vagy JSON-ba.',
  'product.bases.f6': 'Minden változás naplója: ki, melyik rekord és mező, előtte és utána.',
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
  'product.console.f9': 'Dokumentumszerkesztő és felügyelhető Rooms-csatornák.',
  'product.console.f10':
    'Irányítás: jogi megőrzési kötelezettségek, érzékenységi címkék és jelszószabályzat.',
  'product.console.f11': 'Auditnapló CSV-exporttal és továbbítással a SIEM-be; szolgáltatásnaplók.',
  'product.console.f12': 'Saját domain és márka: a szervezet logója és levelezési domainje.',
  'product.id.f1':
    'Egyszeri bejelentkezés (OpenID Connect és OAuth 2.0 PKCE-vel) a programcsomaghoz és az alkalmazásaihoz.',
  'product.id.f2': 'Hozzáférési kulcsok (WebAuthn) és TOTP-alapú MFA helyreállító kódokkal.',
  'product.id.f3': 'Alkalmazásjelszavak IMAP-hoz és OIDC-t nem támogató kliensekhez.',
  'product.id.f4': 'Munkamenetek és eszközök: egy vagy az összes többi visszavonása.',
  'product.id.f5': 'SAML-föderáció az Ön IdP-jével, és a Sytue mint SAML IdP más alkalmazásokhoz.',
  'product.id.f6': 'SCIM-alapú felhasználókiosztás a címtárából.',
  'product.id.f7': 'Meghívók, e-mail-cím megerősítése és jelszó-helyreállítás.',
  'product.id.f8': 'Profil iPhone-ra és Macre (.mobileconfig) egy koppintással.',
  'product.id.f9': 'A szervezet által meghatározott jelszószabályzatok és hozzáférési szabályok.',
  'product.id.f10': 'Dinamikus kliensregisztráció (DCR) és szabványos felderítés.',
  'product.erp.f1':
    'Huszonnégy modul és harminchat modell egyetlen szolgáltatásban és egyetlen adatbázisban.',
  'product.erp.f2':
    'A modellkatalógus adat: minden modul deklarálja a mezőit, állapotait és listaoszlopait.',
  'product.erp.f3': 'Egy új modul egyetlen JSON-fájl — DDL, migráció és táblazárolás nélkül.',
  'product.erp.f4': 'Egy API mind a harminchat modellhez és egy, a katalógusból generált felület.',
  'product.erp.f5':
    'Kettős könyvvitel egész centben tárolt összegekkel; egyetlen lebegőpontos szám sincs.',
  'product.erp.f6':
    'Az egyensúlyt az adatbázis ellenőrzi a tranzakció véglegesítésekor, nem az alkalmazás kódja.',
  'product.erp.f7':
    'A lezárt tételek megváltoztathatatlanok: nem szerkeszthetők, nem törölhetők, és nem kaphatnak új sorokat.',
  'product.erp.f8':
    'Egy bizonylat, egy tétel: egy újrapróbálkozás vagy két nyitott lap sem tudja megkettőzni a bevételt.',
  'product.erp.f9':
    'A közös megnevezések mind a 26 nyelven elérhetők, és egy lefordítatlan mező megakadályozza a szolgáltatás indulását.',
  'product.erp.f10':
    'Indexelt listák: húszezer sor első oldala egy ezredmásodpercnél rövidebb idő alatt érkezik.',
  'meta.downloads.title': 'Letöltések — Sytue One asztali gépre és mobilra',
  'meta.downloads.description':
    'Natív Sytue One-alkalmazások macOS-re, Windowsra, Linuxra, iOS-re és Androidra. A teljes programcsomag az Ön eszközén, az egyes rendszerek saját integrációival.',
  'downloads.overline': 'Alkalmazások',
  'downloads.h1': 'Sytue One az Ön eszközén',
  'downloads.intro':
    'Valódi asztali és mobilalkalmazások: telepíthetők, a Dockban vagy a Start menüben kapnak helyet, rendszerértesítésekkel jeleznek, és az eszközén lévő fájlokat nyitják meg.',
  'downloads.desktop.title': 'Asztali gép',
  'downloads.desktop.body':
    'Termékenként egy natív alkalmazás, amely a grafikus kártyával maga rajzolja meg a felületét: nincs benne böngésző, ezért gyorsan indul, és annyit fogyaszt, mint egy rendszeralkalmazás.',
  'downloads.apps.title': 'Csak amire szüksége van',
  'downloads.apps.body':
    'A Sytue One a teljes munkanapot lefedi. Ha csak a meghajtóra van szüksége, a Sytue Drive külön is telepíthető.',
  'downloads.includes': 'Tartalmazza:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Natív iOS- és Android-alkalmazások rendszerértesítésekkel, megosztással, valamint fájl- és kamerahozzáféréssel.',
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
  'meta.notFound.title': 'Az oldal nem található — Sytue One',
  'notFound.overline': '404-es hiba',
  'notFound.title': 'Ez az oldal nem található',
  'notFound.body':
    'Lehet, hogy a hivatkozás megváltozott. Térjen vissza a kezdőlapra, vagy fedezze fel a programcsomagot.',
  'notFound.home': 'Vissza a kezdőlapra',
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
  'seo.org.description':
    'Sytue One: a szuverén európai produktivitási programcsomag. Identitás, levelezés, fájlok, dokumentumok, naptár, csevegés, videohívások és PaaS, 100%-ban az EU-ban.',
  'seo.org.slogan': 'Az Ön produktivitása, szuverén és európai.',
  'seo.software.description':
    'Szuverén európai produktivitási programcsomag: levelezés (JMAP), fájlok (WebDAV), közös dokumentumok, naptár (CalDAV), névjegyek (CardDAV), csevegés, videohívások és PaaS. SSO a Sytue ID-val.',
  'seo.software.f1': 'Egyszeri bejelentkezés (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Levelezés, fájlok, dokumentumok, naptár, névjegyek, csevegés és videohívások',
  'seo.software.f3': 'Telepítési és felügyelt adatplatform',
  'seo.software.f4': 'Adatok 100%-ban az EU-ban (Scaleway)',
  'seo.offer.description': 'Ingyenes próbaidőszak, bankkártya nélkül.',
  'seo.downloads.description':
    'A Sytue One programcsomag natív alkalmazásai asztali gépre (macOS, Windows, Linux) és mobilra (iOS, Android).',
  'home.pricing.personal.title': 'Ingyenes',
  'home.pricing.personal.freeStorage': '5 GB, egy személy részére',
  'home.pricing.personal.freeBody':
    'Levelezés, fájlok, fotók, dokumentumok, naptár, névjegyek, jegyzetek és szobák. Bankkártya és időkorlát nélkül.',
  'home.pricing.personal.note':
    'Az Ön szervezete az e-mail-címe: nincs szervezeti adminisztráció és ERP, minden más igen, a Sytue Admint is beleértve az integrációkhoz és migrációkhoz.',
  'home.pricing.personal.cta': 'Ingyenes fiók létrehozása',
  'grid.orgOnly': 'Csak szervezeteknek',
  'grid.enDesarrollo': 'Fejlesztés alatt',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB felhasználónként',
  'home.pricing.paidBody':
    'Szervezeteknek, és egyetlen személynek is. A teljes programcsomag, a Sytue ERP-vel és a Sytue Adminnal a szervezete irányításához.',
  'home.pricing.thirdParty':
    'Minden csomag lehetővé teszi saját tárhely csatlakoztatását: Google Drive, Microsoft OneDrive, S3-tároló (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV-szerver, például Nextcloud vagy Internxt, vagy a saját helyiségeiben lévő NAS — nyitott portok nélkül, a Sytue alagútján keresztül. A csatlakoztatott tárhelyeken tárolt adatok biztonsági mentése és helyreállítása az ügyfél (az Ön) felelőssége, és a Sytue® mentesül a Sytue®-hez csatlakoztatott tárhelyeken bekövetkező adatvesztésért való minden felelősség alól.',
  'home.pricing.soon': 'Hamarosan',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB felhasználónként',
  'home.pricing.enterprise.support': 'Prémium támogatással.',
  'home.pricing.education': 'Oktatási intézmények: 50% kedvezmény a Pro csomagból.',
};
