/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sl: AppCatalog<typeof en> = {
  'skip.content': 'Preskoči na vsebino',
  'nav.products': 'Izdelki',
  'nav.sovereignty': 'Suverenost',
  'nav.standards': 'Odprti standardi',
  'nav.pricing': 'Cenik',
  'footer.pricing': 'Cenik',
  'home.pricing.title': 'Trije paketi, celoten nabor',
  'home.pricing.body':
    'V vseh treh isti izdelki: spreminja se samo prostor za shranjevanje na uporabnika. Brez okrnjenih izdaj.',
  'home.pricing.tax': 'brez DDV',
  'home.pricing.per': '/Uporabnik/Mesec',
  'home.pricing.cta': 'Pišite prodaji',
  'home.pricing.commitment.title': 'Zaveza za vse življenje',
  'home.pricing.commitment.body':
    'Cena na uporabnika se vsaka štiri leta zviša za 0,50 € in nič več: za vse življenje. To veste od dneva pridružitve in se ne spremeni.',
  'home.pricing.included.title': 'Ena sama izdaja',
  'home.pricing.included.body':
    'Brez paketov po funkcijah, brez stopenj, brez okrnjenih izdaj: celoten nabor je vključen v ceno na uporabnika, z enakimi funkcijami za vse.',
  'home.pricing.metered.title': 'Kaj se zaračunava posebej',
  'home.pricing.metered.body': 'Dodatni prostor za shranjevanje: po porabi ali v blokih.',
  'home.pricing.storage.title': 'Prostor je skupen',
  'home.pricing.storage.body':
    'Kvota vsake osebe se prišteje kvoti organizacije: kar ena oseba ne porabi, je na voljo preostali organizaciji. Kvoto na uporabnika je mogoče tudi prilagoditi v organizaciji.',
  'home.pricing.more': 'Cene podrobno, s kalkulatorjem',
  'meta.pricing.title': 'Cenik — Sytue One',
  'meta.pricing.description':
    'Trije paketi s celotnim kompletom, s ceno na uporabnika in mesec. Izračunajte, koliko bo Sytue One stal vašo organizacijo.',
  'pricing.calc.title': 'Koliko bi stalo?',
  'pricing.calc.body': 'Izberite paket in koliko oseb ga bo uporabljalo.',
  'pricing.calc.plan': 'Paket',
  'pricing.calc.seats': 'Število uporabnikov',
  'pricing.calc.seatsHelp': 'En uporabnik za vsako osebo z lastnim računom.',
  'pricing.calc.education': 'Izobraževalna ustanova',
  'pricing.calc.perUser': 'Na uporabnika na mesec',
  'pricing.calc.total': 'Skupaj na mesec',
  'nav.downloads': 'Prenosi',
  'nav.aria': 'Navigacija po spletnem mestu',
  'nav.ariaMobile': 'Mobilna navigacija',
  'nav.home': 'Sytue One — Domov',
  'nav.openMenu': 'Odpri meni',
  'nav.closeMenu': 'Zapri meni',
  'theme.toLight': 'Preklopi na svetli način',
  'theme.toDark': 'Preklopi na temni način',
  'lang.label': 'Jezik',
  'cta.start': 'Začnite brezplačno',
  'cta.signIn': 'Prijava',
  'cta.seeSuite': 'Oglejte si nabor',
  'meta.home.title': 'Sytue One — Suveren evropski nabor za produktivnost',
  'meta.home.description':
    'Sytue One: suveren evropski nabor za produktivnost. Identiteta, e-pošta, datoteke, dokumenti, koledar in klepet, 100 % v EU in zgrajeno na odprtih standardih.',
  'home.hero.lead': 'Vaša produktivnost,',
  'home.hero.accent': 'suverena in evropska',
  'home.hero.subtitle':
    'E-pošta, datoteke, dokumenti, koledar, klepet in videoklici — združeni v eno aplikacijo in v celoti gostovani v EU.',
  'home.hero.note': 'Brez kartice. Podatki pri Scaleway (EU). Pomoč pri selitvi.',
  'home.privacy.title': 'Vaše delo pripada vam. Tudi vaša zasebnost.',
  'home.privacy.body':
    'Vaših podatkov ne prodajamo in jih ne uporabljamo za ustvarjanje oglaševalskih profilov.',
  'home.privacy.anonymity':
    'Sytue Analytics varuje vašo zasebnost z združeno statistiko, brez sledilnih piškotkov in s psevdonimnimi identifikatorji obiskovalcev, ki se dnevno spreminjajo in so za vsako spletno mesto ločeni.',
  'home.privacy.account':
    'Za uporabo zbirke potrebujemo podatke o računu in dnevnike dostopa, da lahko zagotavljamo storitev in skrbimo za njeno varnost.',
  'home.privacy.link': 'Kako varujemo vašo zasebnost',
  'home.stats.aria': 'Evropska prisotnost',
  'home.stats.regions': 'Regije EU (fr-par · nl-ams · lastna cona v Madridu)',
  'home.stats.apps': 'Aplikacije za eno identiteto',
  'home.stats.standards': 'Odprti standardi: OIDC, JMAP, CalDAV, CardDAV in WebDAV',
  'home.products.title': 'En nabor, ena izkušnja',
  'home.products.subtitle':
    'Vsi izdelki si delijo isti videz, identiteto in okvir. Videti so in delujejo kot ena sama aplikacija.',
  'home.integration.title': 'Integracija, kakršna mora biti v naboru',
  'home.integration.subtitle':
    'Ena registracija odpre vse. Samodejno dodeljevanje dostopa (SCIM) iz Sytue ID.',
  'home.integration.sso.title': 'Enotna prijava',
  'home.integration.sso.body': 'Ena identiteta (Sytue ID) za celoten nabor. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Skupni okvir',
  'home.integration.shell.body':
    'Zgornja vrstica, preklopnik aplikacij, iskanje in globalna obvestila v vsakem izdelku.',
  'home.integration.cross.title': 'Dejanja med aplikacijami',
  'home.integration.cross.body':
    'Pripnite datoteko iz Drive v Mail, iz e-poštnega sporočila naredite dogodek v Calendar in ga delite v Rooms brez prekinjanja dela.',
  'home.sovereignty.title': 'Resnična suverenost',
  'home.sovereignty.body':
    'To ni marketinška obljuba, temveč arhitektura. Infrastruktura teče samo v evropskih regijah, vse pa temelji na odprtih, preverljivih protokolih brez stranskih vrat.',
  'home.sovereignty.link': 'Zakaj odprti standardi',
  'home.sovereignty.eu.title': '100 % v EU',
  'home.sovereignty.eu.body':
    'Vsa infrastruktura v EU: Scaleway (fr-par / nl-ams) in lastna cona v Madridu. Brez ponudnikov iz ZDA za osebne podatke.',
  'home.sovereignty.gdpr.title': 'Skladnost s splošno uredbo o varstvu podatkov',
  'home.sovereignty.gdpr.body':
    'Pogodba o obdelavi, evidenca dejavnosti obdelave, postopek za zahteve posameznikov in roki hrambe. Šifrirano med prenosom (TLS 1.3) in pri shranjevanju.',
  'home.sovereignty.lockin.title': 'Brez vezave na ponudnika',
  'home.sovereignty.lockin.body':
    'Zgrajeno na odprtih standardih: OIDC, JMAP, CalDAV, CardDAV in WebDAV. Vaši podatki ostanejo prenosljivi.',
  'home.standards.overline': 'Izvirno delo Sytue',
  'home.standards.title': 'Zgrajeno na odprtih standardih',
  'home.standards.body':
    'Vsak izdelek Sytue je izvirno delo, napisano v Go in Astro + Preact na odprtih protokolih (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Brez tujih pogonov: vaši podatki so prenosljivi, vaš nabor pa suveren.',
  'home.cta.title': 'Znova prevzemite nadzor nad svojim delom',
  'home.cta.body':
    'Začnite s svojo organizacijo še danes. Pomoč pri selitvi iz Google Workspace ali Microsoft 365.',
  'home.cta.primary': 'Ustvari organizacijo',
  'home.cta.secondary': 'Pišite prodaji',
  'grid.discover': 'Odkrijte',
  'product.mail.blurb': 'Zasebna, evropska e-pošta prek JMAP — brez sledilnikov in brez oglasov.',
  'product.drive.blurb': 'Datoteke in sodelovanje pod vašo lastno blagovno znamko.',
  'product.docs.blurb': 'Dokumenti, preglednice in diapozitivi s skupnim urejanjem v realnem času.',
  'product.calendar.blurb': 'Koledar CalDAV, povezan s preostalim naborom.',
  'product.contacts.blurb': 'Stiki CardDAV v skupni rabi v celotni organizaciji.',
  'product.notes.blurb':
    'Zvezki, v katere gre vse: besedilo, datoteke, dogodki, celotni dokumenti.',
  'product.photos.blurb':
    'Galerija in urejevalnik fotografij: izvirniki v Drive, urejanja kot recept.',
  'product.rooms.blurb': 'Kanali, sporočila in videoklici ekipe na enem mestu.',
  'product.cast.blurb': 'Video na zahtevo in prenos v živo: naložite, oddajajte in delite, v EU.',
  'product.pages.blurb':
    'Spletna mesta in spletne trgovine za vaše podjetje, oblikovane po vaši meri in objavljene v EU.',
  'product.bases.blurb': 'Skupne relacijske tabele za stranke, naročila ali zaloge, v EU.',
  'product.cloud.blurb': 'Platforma za uvajanje in upravljane podatke v EU.',
  'product.id.blurb': 'Ena identiteta (SSO + MFA) s Sytue ID.',
  'product.one.blurb':
    'Začetna stran nabora: aplikacije, hitra dejanja, nedavna dejavnost in obvestila.',
  'product.sheets.blurb':
    'Preglednice s formulami, zunanjimi podatki in grafikoni, ki jih ureja več ljudi.',
  'product.slides.blurb': 'Predstavitve z vašo blagovno znamko, temami in pogledom predavatelja.',
  'product.pdf.blurb': 'Berite, označujte, podpisujte in urejajte PDF-je, ki ostanejo v Evropi.',
  'product.console.blurb': 'Upravljanje organizacije: ljudje, dostop, skladnost in revizija.',
  'product.erp.blurb':
    'Štiriindvajset modulov in dvostavno knjigovodstvo, ki ga zbirka podatkov ne pusti spraviti iz ravnovesja.',
  'productPage.back': 'Celoten nabor',
  'productPage.features': 'Vse, kar zmore {name}',
  'productPage.featuresPlanned': 'Kaj bo {name} zmogel',
  'productPage.builtOn': 'Zgrajeno na {standard}',
  'productPage.fromScratch':
    'Urejevalnik Docus, Calcus, Diapos in CertiPDF je napisan od začetka: lasten pogon Sytue, ne integracija tretje osebe.',
  'productPage.shot': 'Glavni zaslon {name}, natanko tak, kot je videti po prijavi.',
  'productPage.shotFeatures': '{name} pri delu, s funkcijami na zaslonu.',
  'productPage.open': 'Odpri {name}',
  'productPage.enDesarrollo': 'Ta izdelek je v razvoju: še ni na voljo.',
  'productPage.included':
    'Vključeno v Sytue One: ena identiteta (Sytue ID) in ena registracija omogočata dostop do vseh izdelkov. Podatki 100 % v EU (Scaleway), prenosljivi po odprtih standardih.',
  'product.mail.tagline': 'Zasebna, evropska e-pošta brez sledilnikov in brez oglasov.',
  'product.mail.standard': 'JMAP (odprt standard)',
  'product.mail.p1': 'Hiter nabiralnik z nitmi, oznakami, filtri in iskanjem.',
  'product.mail.p2': 'Pripenjanje datotek neposredno iz Sytue Drive.',
  'product.mail.p3': 'E-poštno sporočilo kot dogodek v Calendar.',
  'product.mail.p4':
    'Šifrirano med prenosom (TLS 1.3). Infrastruktura Sytue je v EU. Lokacija zunanjih storitev je odvisna od njihovega ponudnika.',
  'product.drive.tagline': 'Vaše datoteke in sodelovanje pod blagovno znamko vaše organizacije.',
  'product.drive.standard': 'WebDAV (odprt standard)',
  'product.drive.p1':
    'Nalaganje, urejanje in deljenje z nadzorovanimi povezavami (dovoljenja in potek).',
  'product.drive.p2': 'Predogled dokumentov in slik neposredno na strani.',
  'product.drive.p3': 'Pripenjanje v Mail brez podvajanja datoteke.',
  'product.drive.p4': 'Shramba S3 v evropskih regijah.',
  'product.docs.tagline':
    'Dokumenti, preglednice in diapozitivi s skupnim urejanjem v realnem času.',
  'product.docs.standard': 'Skupno urejanje v realnem času',
  'product.docs.p1': 'Pišite skupaj, s prisotnostjo v živo in takojšnjimi spremembami.',
  'product.docs.p2': 'Preglednice s formulami in pogojnim oblikovanjem.',
  'product.docs.p3': 'Predstavitve z vašo blagovno znamko.',
  'product.docs.p4': 'Vse shranjeno v vašem evropskem Drive.',
  'product.calendar.tagline': 'Vaš koledar, povezan s preostalim naborom.',
  'product.calendar.standard': 'CalDAV (odprt standard)',
  'product.calendar.p1': 'Pogledi dneva, tedna in meseca.',
  'product.calendar.p2': 'Ponavljajoči se dogodki in opomniki.',
  'product.calendar.p3': 'Ustvarjanje dogodkov neposredno iz e-poštnega sporočila v Mail.',
  'product.calendar.p4': 'Deluje s katerim koli odjemalcem CalDAV.',
  'product.contacts.tagline': 'Stiki vaše organizacije, v skupni rabi in prenosljivi.',
  'product.contacts.standard': 'CardDAV (odprt standard)',
  'product.contacts.p1': 'Skupni imenik za celotno organizacijo.',
  'product.contacts.p2': 'Uvoz in izvoz v formatu vCard.',
  'product.contacts.p3': 'Združevanje dvojnikov brez izgube podatkov.',
  'product.contacts.p4': 'Deluje s katerim koli odjemalcem CardDAV.',
  'product.notes.tagline': 'Vse, kar želite ohraniti, na enem mestu in v vaših rokah.',
  'product.notes.standard': 'Lasten model na odprtih standardih (lasten REST API)',
  'product.notes.p1': 'Gnezdeni zvezki na prostem platnu, v stolpcih ali kot seznam.',
  'product.notes.p2':
    'Zapiski vseh vrst: besedilo, opravila, povezave, datoteke, dogodki iz Calendar, dokumenti iz Docs.',
  'product.notes.p3': 'Šifriranje od konca do konca: geslo nikoli ne zapusti vašega brskalnika.',
  'product.notes.p4': 'Vi odločate, kaj pride v iskanje — in kaj nikoli.',
  'product.rooms.tagline': 'Kanali, sporočila in videoklici ekipe, združeni.',
  'product.rooms.standard': 'Sporočila in klici v realnem času',
  'product.rooms.p1': 'Kanali po ekipah ali projektih.',
  'product.rooms.p2': 'Videoklic, vgrajen v vsak kanal.',
  'product.rooms.p3': 'Omembe in obvestila, poenotena v celotnem naboru.',
  'product.rooms.p4': 'Zgodovina z iskanjem od kjer koli v Sytue One.',
  'product.cloud.p4': 'Lastne domene s samodejnim TLS.',
  'product.cloud.p3': 'Upravljana shramba S3 in funkcije.',
  'product.cloud.p2': 'Zbirka podatkov Postgres s samodejnim REST API-jem.',
  'product.cloud.p1': 'Predogled za vsak PR in takojšnja povrnitev.',
  'product.cloud.standard': 'PaaS, izvorno za Kubernetes',
  'product.cloud.tagline': 'Vaša koda uvedena in vaši podatki upravljani v Evropski uniji.',
  'product.id.tagline': 'Ena identiteta za celoten nabor. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (odprt standard)',
  'product.id.p1': 'Enotna prijava v vse izdelke.',
  'product.id.p2': 'MFA in ključi za dostop (WebAuthn).',
  'product.id.p3': 'Samodejno dodeljevanje dostopa (SCIM) iz vašega imenika.',
  'product.id.p4': 'Profil in varnost na enem mestu.',
  'product.one.tagline': 'Ves Sytue One na en klik, skozi ista vrata.',
  'product.one.standard': 'Ena prijava (Sytue ID) za celoten nabor',
  'product.one.p1':
    'Zaganjalnik z vsemi vašimi aplikacijami in tistimi, ki jih poveže vaša organizacija.',
  'product.one.p2': 'Iskanje po celotnem naboru (⌘K) s katerega koli zaslona.',
  'product.one.p3':
    'Današnji urnik in neprebrana e-pošta na začetni strani, poleg novosti v naboru in vaših obvestil.',
  'product.one.p4': 'Povežite svoje naprave in prenesite izvorne aplikacije.',
  'product.sheets.tagline': 'Številke, ki imajo smisel, v preglednici, ki dela z vami.',
  'product.sheets.standard': 'Formata ODF/OOXML in skupno urejanje v realnem času',
  'product.sheets.p1': 'Formule, pogojno oblikovanje in preverjanje veljavnosti podatkov.',
  'product.sheets.p2': 'Uvozite zunanje podatke in jih poizvedujte brez zapuščanja preglednice.',
  'product.sheets.p3': 'Grafikoni, grafikoni v celici, razčlenjevalniki in podatkovne tabele.',
  'product.sheets.p4': 'Izvoz v ODS in XLSX; odpiranje datotek Excel.',
  'product.slides.tagline': 'Povejte zgodbo; diapozitiv drži korak.',
  'product.slides.standard': 'Formata ODF/OOXML in skupno urejanje v realnem času',
  'product.slides.p1': 'Teme predstavitev z identiteto vaše organizacije.',
  'product.slides.p2': 'Pogled predavatelja z opombami in naslednjim diapozitivom.',
  'product.slides.p3': 'Slike, oblike, grafikoni in SmartArt.',
  'product.slides.p4': 'Izvoz v ODP, PPTX in PDF; odpiranje datotek PowerPoint.',
  'product.pdf.tagline': 'PDF od začetka do konca, v vašem brskalniku.',
  'product.pdf.standard': 'PDF (ISO 32000) s standardnimi pripombami in obrazci',
  'product.pdf.p1': 'Označevanje, podčrtovanje, komentiranje in risanje po dokumentu.',
  'product.pdf.p2': 'Obrazci: izpolnjevanje polj ali ustvarjanje lastnih.',
  'product.pdf.p3': 'Združevanje, izvlečenje, sukanje, oštevilčenje in vodni žig.',
  'product.pdf.p4': 'Plošča s podpisi, trajno zakrivanje in z geslom zaščiteni dokumenti.',
  'product.console.tagline': 'Upravljajte nabor z enega samega zaslona.',
  'product.console.standard': 'SCIM, SAML in OpenID Connect (odprti standardi)',
  'product.console.p1': 'Osebe, skupine (tudi dinamične) in vloge.',
  'product.console.p2': 'SSO z vašim ponudnikom in dodeljevanje dostopa prek SCIM.',
  'product.console.p3': 'Pravila pogojnega dostopa, naprave in privilegiran dostop z odobritvijo.',
  'product.console.p4': 'Revizijski dnevnik z izvozom v vaš SIEM in pravna zadržanja.',
  'product.erp.tagline': 'Celoten ERP, s katalogom modelov kot podatkovno datoteko.',
  'product.erp.standard': 'Dvostavno knjigovodstvo, katalog modelov v JSON in en sam REST API',
  'product.erp.p1':
    'Štiriindvajset modulov in šestintrideset modelov: stiki, prodaja, nabava, zaloge, proizvodnja, izdajanje računov, računovodstvo, projekti in kadri.',
  'product.erp.p2':
    'Dodajanje modula pomeni pisanje datoteke JSON: brez selitve, brez nove poti in brez dela na vmesniku.',
  'product.erp.p3':
    'Denar se shranjuje v celih centih, nikoli s plavajočo vejico, ravnovesje pa zagotavlja zbirka podatkov.',
  'product.erp.p4':
    'Knjižene postavke so nedotakljive: popravijo se z novo postavko, in to loči glavno knjigo od preglednice.',
  'product.one.f1':
    'Zaganjalnik z aplikacijami nabora in aplikacijami tretjih oseb, ki jih poveže vaša organizacija.',
  'product.one.f2':
    'Hitra dejanja: napiši e-poštno sporočilo, nov dokument, naloži v Drive, ustvari dogodek.',
  'product.one.f3': 'Nedavno v celotnem naboru: zadnji elementi iz Drive, Docus, Mail ali Rooms.',
  'product.one.f4': 'Globalno iskanje s ⌘K ali Ctrl K, z rezultati iz vseh aplikacij.',
  'product.one.f5': 'Središče obvestil in prisotnost, skupna za celoten nabor.',
  'product.one.f6':
    'Povezovanje naprav: profil za iPhone in Mac, Android in računalnik, v dveh korakih.',
  'product.one.f7': 'Prenosi izvornih aplikacij za računalnik in mobilne naprave.',
  'product.one.f8': 'Pozdravni čarovnik, ki pripravi organizacijo brez priročnikov.',
  'product.mail.f1': 'Niti pogovorov z branjem, odgovorom in posredovanjem z enim klikom.',
  'product.mail.f2':
    'Mape, barvne oznake in iskanje z operatorji (from:, has:attachment, is:unread…).',
  'product.mail.f3': 'Samodejna pravila, ki pošto ob prejemu arhivirajo, označijo ali premaknejo.',
  'product.mail.f4': 'Načrtovano pošiljanje in »Razveljavi pošiljanje«.',
  'product.mail.f5': 'Podpisi, vzdevki naslovov in samodejni odgovor v odsotnosti.',
  'product.mail.f6':
    'Nabiralniki v skupni rabi in pooblaščeni nabiralniki z dovoljenji za branje in pošiljanje.',
  'product.mail.f7':
    'Urejevalnik oblikovanega besedila s prilogami iz Sytue Drive brez podvajanja datotek.',
  'product.mail.f8':
    'Oddaljena vsebina je privzeto blokirana: nihče ne izve, kdaj odprete e-poštno sporočilo.',
  'product.mail.f9': 'Podpisana pošta (PGP in S/MIME) je prepoznana in označena; TLS med prenosom.',
  'product.mail.f10':
    'Dostop tudi iz Thunderbirda, Outlooka, Apple Mail ali telefona, z gesli za aplikacije.',
  'product.mail.f11':
    'Naslovi kot oznake z imenikom Contacts na en klik in opozorilo, če napišete »v prilogi«, a ničesar ne pripnete.',
  'product.mail.f12':
    'Pravila neposredno iz odprtega sporočila, praznjenje koša naenkrat in bližnjice na tipkovnici z »?«.',
  'product.drive.f1': 'Moj disk, diski ekip, v skupni rabi z mano, nedavno, priljubljeno in koš.',
  'product.drive.f2':
    'Nalaganje z vlečenjem; mape, premikanje, kopiranje, preimenovanje in večkratna izbira.',
  'product.drive.f3':
    'Povezave za deljenje z dvema ravnema (ogled ali urejanje), geslom in potekom.',
  'product.drive.f4': 'Zgodovina različic z obnovitvijo.',
  'product.drive.f5': 'Predogled dokumentov, slik in PDF-jev brez prenosa.',
  'product.drive.f6':
    'Odpiranje in urejanje pisarniških dokumentov v Docus, Calcus in Diapos; PDF-jev v CertiPDF.',
  'product.drive.f7': 'Oznake občutljivosti, ki blokirajo javne povezave tam, kjer jim ni mesto.',
  'product.drive.f8': 'Deljenje v kanal Rooms ali pripenjanje v Mail brez podvajanja datoteke.',
  'product.drive.f9': 'Dostop WebDAV in namizni odjemalec za ogled datotek v računalniku.',
  'product.drive.f10': 'Shramba S3 v evropskih regijah, s kvoto vedno na vidiku.',
  'product.docs.f1':
    'Skupno urejanje v realnem času, s prisotnostjo in brez medsebojnega oviranja.',
  'product.docs.f2': 'Trak z zavihki: Osnovno, Vstavljanje, Sklici, Pošiljanje in Pregled.',
  'product.docs.f3': 'Tabele, slike, oblike, SmartArt, grafikoni, simboli in vodni žigi.',
  'product.docs.f4': 'Sklici: kazalo vsebine, sprotne opombe, citati in bibliografija.',
  'product.docs.f5': 'Pošiljanje: spajanje dokumentov za pisma in nalepke.',
  'product.docs.f6': 'Komentarji v nitih, pregled sprememb in različice.',
  'product.docs.f7':
    'Neobvezni pomočnik z umetno inteligenco za preoblikovanje, prevajanje ali povzemanje, samo če ga vaša organizacija omogoči.',
  'product.docs.f8': 'Izvoz v ODT, DOCX in PDF; odpiranje datotek Word iz Drive.',
  'product.docs.f9': 'Glave, noge, številčenje strani in bloki za večkratno uporabo.',
  'product.docs.f10': 'Samodejno shranjevanje v vaš evropski Drive, z zgodovino.',
  'product.docs.f11':
    'Prenos z začetne strani kot PDF, HTML, Markdown, OpenDocument ali Microsoft Office.',
  'product.sheets.f1': 'Formule s kontekstno pomočjo in takojšnjim preračunom.',
  'product.sheets.f2':
    'Pogojno oblikovanje, preverjanje veljavnosti podatkov in oblike števil glede na področne nastavitve.',
  'product.sheets.f3': 'Grafikoni različnih vrst, grafikoni v celici in razčlenjevalniki.',
  'product.sheets.f4': 'Podatkovne tabele z vsotami in razvrščanjem; vrtilna tabela.',
  'product.sheets.f5': 'Zunanji podatki: povežite vir in ga poizvedujte iz preglednice.',
  'product.sheets.f6': 'Reševalec za iskanje vrednosti, ki doseže cilj.',
  'product.sheets.f7': 'Makri za avtomatizacijo ponavljajočih se opravil.',
  'product.sheets.f8': 'Sodelovanje v realnem času s prisotnostjo in komentarji.',
  'product.sheets.f9': 'Filtri, razčlenjevalniki in iskanje v preglednici.',
  'product.sheets.f10': 'Izvoz v ODS, XLSX in PDF; odpiranje datotek Excel iz Drive.',
  'product.slides.f1': 'Teme in palete v skladu z blagovno znamko vaše organizacije.',
  'product.slides.f2': 'Platno z oblikami, slikami, grafikoni, SmartArt in povezovalniki.',
  'product.slides.f3': 'Predstavitev na celotnem zaslonu s pogledom predavatelja in opombami.',
  'product.slides.f4': 'Sodelovanje v realnem času s prisotnostjo in komentarji.',
  'product.slides.f5': 'Diapozitivi z ozadji, plakati in postavitvami.',
  'product.slides.f6': 'Izvoz v ODP, PPTX in PDF.',
  'product.slides.f7': 'Odpiranje datotek PowerPoint iz Drive.',
  'product.slides.f8': 'Samodejno shranjevanje z različicami.',
  'product.pdf.f1':
    'Hiter pregledovalnik s strukturo, sličicami, iskanjem in povečavo na stran ali širino.',
  'product.pdf.f2':
    'Pripombe: označevanje, podčrtovanje, prečrtovanje, komentarji, risanje, oblike, puščice in žigi.',
  'product.pdf.f3': 'Polja z besedilom, meritve in posnetki območij.',
  'product.pdf.f4': 'Obrazci: izpolnjevanje obstoječih polj ali dodajanje lastnih.',
  'product.pdf.f5': 'Plošča za podpisovanje dokumentov.',
  'product.pdf.f6': 'Trajno zakrivanje: kar označite, izgine iz datoteke, ne le iz pogleda.',
  'product.pdf.f7':
    'Strani: združevanje, izvlečenje, brisanje, sukanje, oštevilčenje (tudi Bates), glave in noge.',
  'product.pdf.f8': 'Vodni žig, ozadje in metapodatki, ki jih je mogoče urejati.',
  'product.pdf.f9': 'Z geslom zaščiteni dokumenti in dovoljenja.',
  'product.pdf.f10': 'Branje na glas in komentarji v nitih.',
  'product.calendar.f1':
    'Pogledi meseca, tedna, dneva in dnevnega reda, z majhnim koledarjem in gumbom »Danes«.',
  'product.calendar.f2':
    'Dnevno, tedensko ali mesečno ponavljanje s koncem; urejanje samo tega, tega in naslednjih ali vseh.',
  'product.calendar.f3': 'Opomniki za vsak dogodek in obvestila v naboru.',
  'product.calendar.f4': 'Povabila z odgovorom (pridem, morda, ne) in spremljanjem.',
  'product.calendar.f5': '»Poišči termin«, prost za vse povabljene osebe.',
  'product.calendar.f6': 'Rezervacija prostorov in virov z razpoložljivostjo.',
  'product.calendar.f7': 'Koledarji v skupni rabi z dovoljenji in koledarji, deljeni z vami.',
  'product.calendar.f8': 'Naročanje na zunanje koledarje (ICS) in več barvno označenih koledarjev.',
  'product.calendar.f9': 'Ustvarjanje dogodka iz sporočila v Mail ali iz zapiska.',
  'product.calendar.f10':
    'Deluje s katerim koli odjemalcem CalDAV: Apple Calendar, Thunderbird in drugimi.',
  'product.calendar.f11':
    'Podvajanje dogodka ali kopiranje v vaš koledar in prenos kot .ics za osebe zunaj Sytue.',
  'product.contacts.f1': 'Imeniki, vključno s skupnim imenikom vaše organizacije.',
  'product.contacts.f2':
    'Popolna kartica: telefoni, e-poštni naslovi, naslovi, organizacija, rojstni dan, opombe in fotografija.',
  'product.contacts.f3': 'Oznake in priljubljeni za združevanje in iskanje.',
  'product.contacts.f4': 'Zaznavanje in združevanje dvojnikov brez izgube podatkov.',
  'product.contacts.f5': 'Uvoz in izvoz vCard in CSV; izvoz posameznega stika.',
  'product.contacts.f6': 'Množična dejanja in koš z obnovitvijo.',
  'product.contacts.f7': 'Takojšnje iskanje in samodokončanje med pisanjem v Mail.',
  'product.contacts.f8': 'Deluje s katerim koli odjemalcem CardDAV.',
  'product.contacts.f9': 'Bližajoči se rojstni dnevi iz imenika, z označenimi v tem mesecu.',
  'product.contacts.f10':
    'Ustvarjanje sestanka s stikom ali kopiranje e-poštnega naslova stika brez zapuščanja kartice.',
  'product.notes.f1':
    'Gnezdeni zvezki z ikono in barvo; tri postavitve: prosta, stolpci in seznam.',
  'product.notes.f2':
    'Dvanajst vrst zapiskov: besedilo, opravila, povezave, barva, slika in sklici na Drive, Docus, Calendar, Rooms in druge zapiske.',
  'product.notes.f3':
    'Urejevalnik z oblikovanjem (krepko, seznami, povezave), ki shrani ob izhodu.',
  'product.notes.f4':
    'Oznake, pripenjanje, podvajanje, premikanje med zvezki, združevanje in vlečenje po platnu.',
  'product.notes.f5': 'Vidnost za vsak zvezek: zasebno, osebno, organizacija ali javna povezava.',
  'product.notes.f6': 'Šifriranje v brskalniku za občutljive zvezke: Sytue jih ne more brati.',
  'product.notes.f7': 'Vi odločate, kateri zvezki pridejo v iskanje po naboru.',
  'product.notes.f8': 'Povratne povezave: kateri zapiski kažejo na tega.',
  'product.notes.f9': 'Izvoz celotnega zvezka v HTML, PDF, Markdown in drugo; uvoz kopij.',
  'product.notes.f10':
    'Deljenje zapiska v kanal Rooms; ustvarjanje zapiskov z vlečenjem ali lepljenjem.',
  'product.notes.f11':
    'Tabele v urejevalniku in bližnjice Markdown med pisanjem: »- «, »# «, »> « in »```«.',
  'product.notes.f12':
    'Premik zapiska v drug zvezek, izvoz posameznega zapiska in razvrščanje zvezka po želji.',
  'product.photos.tagline': 'Vaše fotografije, urejene in po vašem okusu, ki ostanejo v Evropi.',
  'product.photos.standard': 'Izvirniki v Sytue Drive; pogon za urejanje v vašem brskalniku',
  'product.photos.p1': 'Časovnica po mesecih z iskanjem po imenu.',
  'product.photos.p2': 'Albumi z naslovnico; pregledovalnik na celotnem zaslonu.',
  'product.photos.p3':
    'Urejevalnik svetlobe, barv, sukanja, zrcaljenja in obrezovanja v realnem času.',
  'product.photos.p4': 'Vsako urejanje je recept: izvirnik ostane nedotaknjen.',
  'product.photos.f1': 'Časovnica, združena po mesecih, z iskanjem po imenu in ostrimi sličicami.',
  'product.photos.f2':
    'Albumi: ustvarjanje, preimenovanje, izbira naslovnice, dodajanje iz pregledovalnika in odstranjevanje.',
  'product.photos.f3': 'Pregledovalnik na celotnem zaslonu z navigacijo s tipkovnico.',
  'product.photos.f4':
    'Urejevalnik s štirimi drsniki (osvetlitev, kontrast, nasičenost, temperatura), sukanjem in zrcaljenjem.',
  'product.photos.f5':
    'Obrezovanje z vlečenjem in bližnjice na tipkovnici; predogled na GPU z rezervo na CPU.',
  'product.photos.f6':
    'Vsako urejanje je recept, shranjen posebej: izvirnik v Drive se nikoli ne spremeni.',
  'product.photos.f7':
    'Izvoz v polni ločljivosti, upodobljen na strežniku z enakimi formulami kot v predogledu.',
  'product.photos.f8': 'Koš z obnovitvijo.',
  'product.photos.f9':
    'Izvirniki so v vašem Sytue Drive; izpeljanke so predpomnilnik, ki ga je mogoče znova ustvariti.',
  'product.photos.f10': 'Podatki EXIF, prebrani iz same datoteke; vse v Evropski uniji.',
  'product.photos.f11': 'Večkratna izbira po mesecih: v nov album, v koš ali prenos naenkrat.',
  'product.photos.f12':
    'Diaprojekcija, polna velikost, sukanje iz pregledovalnika in obrezovanje s fiksnim razmerjem.',
  'product.rooms.f1': 'Javni in zasebni kanali v kategorijah; neposredna sporočila in skupine.',
  'product.rooms.f2': 'Niti, odzivi, omembe, pripeta in shranjena sporočila ter osnutki.',
  'product.rooms.f3':
    'Oblikovanje z vrstico »Aa« in bližnjicami: krepko, ležeče, koda, citati, seznami in povezave.',
  'product.rooms.f4': 'Priloge, slike, GIF-i in lastni čustvenčki; datoteke iz Drive.',
  'product.rooms.f5': 'Načrtovano pošiljanje, prednost, potrdilo o branju in »videli«.',
  'product.rooms.f6': 'Ukazi s poševnico in kartice: ankete in opravila za dodelitev.',
  'product.rooms.f7': 'Videoklici v kanalu: kamera, zaslon, dvignjena roka, klepet in snemanje.',
  'product.rooms.f8': 'Načrtovani sestanki in povezave za povabilo.',
  'product.rooms.f9': 'Roboti, spletni kavlji in integracije z drugimi orodji.',
  'product.rooms.f10': 'Prisotnost in stanje po meri; nastavitve obvestil za vsak kanal.',
  'product.rooms.f11': 'Iskanje po zgodovini, tudi iz celotnega nabora.',
  'product.rooms.f12':
    'Realni čas prek WebSocket, s ponovno povezavo in brez izgubljenih sporočil.',
  'product.rooms.f13':
    'Hiter preklop kanalov s Ctrl+G, označitev vsega kot prebranega in bližnjice z »?«.',
  'product.cast.tagline':
    'Vaši videoposnetki in vaši prenosi v živo, na zahtevo in v realnem času, ne da bi zapustili Evropo.',
  'product.cast.standard':
    'Predvajanje HLS v brskalniku; vhod RTMP iz katerega koli programa za oddajanje',
  'product.cast.p1': 'Naložite videoposnetek in prekodira se v več kakovosti za vsak zaslon.',
  'product.cast.p2': 'Oddajajte v živo iz programa za oddajanje, iz brskalnika ali iz aplikacije.',
  'product.cast.p3': 'Štiri ravni vidnosti: javno, skrito, organizacija ali določene osebe.',
  'product.cast.p4':
    'Klepet v živo in komentarji, z osnovnim moderiranjem s strani tistega, ki objavlja.',
  'product.cast.f1': 'Naložite videoposnetke do 8 GiB; izvirnik se ohrani.',
  'product.cast.f2': 'Prilagodljivo predvajanje v treh kakovostih; brskalnik izbere najboljšo.',
  'product.cast.f3':
    'Prenos v živo iz programa za oddajanje prek RTMP, s ključem prenosa za vsako osebo.',
  'product.cast.f4':
    'V živo iz brskalnika ali aplikacije: kamera in mikrofon. Skupna raba zaslona v podprtih brskalnikih, namiznih sistemih in Androidu; ni na voljo v aplikaciji za iOS/iPadOS.',
  'product.cast.f5': 'Posnetki prenosov v živo samodejno postanejo videoposnetki na zahtevo.',
  'product.cast.f6': 'Javna naslovnica in kanal za vsako organizacijo, z možnostjo indeksiranja.',
  'product.cast.f7':
    'Skrite povezave, videoposnetki samo za organizacijo ali dostop za določene osebe po @uporabniškem imenu.',
  'product.cast.f8':
    'Klepet v živo in komentarji v nitih, ki jih moderirata oseba, ki objavlja, in uprava organizacije.',
  'product.cast.f9': 'Vdelani predvajalnik in oEmbed za javne in skrite videoposnetke.',
  'product.cast.f10': 'Prostor se šteje v vašo kvoto v Sytue Drive; vse v Evropski uniji.',
  'product.cast.f11':
    '»Naložite v Cast« iz Sytue Drive: kopija videoposnetka gre v Cast, datoteka pa ostane v Drive.',
  'product.pages.tagline':
    'Spletno mesto in spletna trgovina vašega podjetja, oblikovana v vizualnem urejevalniku in objavljena, ne da bi zapustila Evropo.',
  'product.pages.standard':
    'Statični, dostopni HTML in CSS brez piškotkov tretjih oseb; izvoz v Astro',
  'product.pages.p1':
    'Vizualni urejevalnik z okvirji, ki se sami prilagodijo računalniku, tabličnemu računalniku in telefonu.',
  'product.pages.p2':
    'Deset predlog po panogah, z resničnimi besedili in fotografijami v javni lasti.',
  'product.pages.p3': 'Trgovina s katalogom, košarico in plačili na račun vašega podjetja.',
  'product.pages.p4': 'Lastna domena s samodejnim potrdilom ali naslov na sites.sytue.eu.',
  'product.pages.f1':
    'Vizualni urejevalnik z okvirji, samodejno postavitvijo, ponovno uporabnimi komponentami in pripravljenimi razdelki.',
  'product.pages.f2':
    'Tri prelomne točke (računalnik, tablica in telefon), vsaka z lastnimi prilagoditvami.',
  'product.pages.f3': 'Analitika obiskov brez piškotkov, znotraj nadzorne plošče spletnega mesta.',
  'product.pages.f4':
    'Večjezična spletna mesta z naslovi za vsak jezik, hreflang in prevodom s pomočjo Sytue AI.',
  'product.pages.f5':
    'Slike z vašega računalnika, iz Sytue Drive ali Sytue Photos, z nadomestnim besedilom, ki se zahteva ob vstavljanju.',
  'product.pages.f6':
    'Trgovina z variantami, zalogo, DDV na izdelek in plačilom prek storitev Mollie, Adyen, Redsys ali Stripe.',
  'product.pages.f7':
    'Naročila s poenostavljenim računom, ki ga izda Sytue ERP, in odstopom neposredno s spletnega mesta.',
  'product.pages.f8':
    'Obrazci s privolitvijo, nabiralnik sporočil in obvestila za ljudi v vaši organizaciji.',
  'product.pages.f9':
    'Poimenovane različice, predogled za skrivno povezavo in vrnitev na katero koli prejšnjo objavo.',
  'product.pages.f10':
    'Izvoz kode v Astro, React, Next.js in izvorne aplikacije ter kataloga v Shopify, WooCommerce in druge platforme.',
  'product.bases.tagline':
    'Povezane tabele za vodenje strank, naročil ali zalog, z dovoljenji in zapisom vsake spremembe.',
  'product.bases.standard':
    'Odprta formata CSV in JSON; shemo in povezave varuje sama zbirka podatkov',
  'product.bases.p1':
    'Stranke, naročila ali zaloge v povezanih tabelah, brez znanja o zbirkah podatkov.',
  'product.bases.p2': 'Delite z organizacijo z vlogo, ki jo izberete.',
  'product.bases.p3': 'Vsaka sprememba je zabeležena: kdo jo je naredil in kakšna je bila prej.',
  'product.bases.p4': 'Vaši podatki ostanejo v EU, izvozite jih, kadar želite.',
  'product.bases.f1':
    'Tabele s polji za besedilo, število, datum, potrditveno polje, eno izbiro in več izbir.',
  'product.bases.f2':
    'Povezave med tabelami: povežite naročilo s stranko in zbirka podatkov ne dovoli pretrgati povezave.',
  'product.bases.f3':
    'Urejljiva mreža s tipkovnico, berljiva za bralnike zaslona in uporabna na telefonu.',
  'product.bases.f4':
    'Dovoljenja za zbirko in za tabelo: lastnik, urejevalec, komentator in bralec.',
  'product.bases.f5': 'Uvozite datoteko CSV kot novo tabelo in izvozite v CSV ali JSON.',
  'product.bases.f6': 'Zapis vsake spremembe: kdo, kateri zapis in polje, prej in potem.',
  'product.cloud.f12': 'Poraba, stroški in evropsko obračunavanje v isti konzoli.',
  'product.cloud.f11': 'Osebe, žetoni API in revizijski dnevnik z možnostjo izvoza.',
  'product.cloud.f10': 'Spletna analitika, prijazna do zasebnosti, brez piškotkov.',
  'product.cloud.f9': 'Načrtovana opravila in predloge projektov.',
  'product.cloud.f8': 'Terminal v vsebniku; ponovni zagon ali zaustavitev storitve.',
  'product.cloud.f7': 'Dnevniki v živo, meritve in nadzor z opozorili.',
  'product.cloud.f6': 'Spremenljivke okolja in skrivnosti za vsako okolje.',
  'product.cloud.f5': 'Lastne domene s samodejnim TLS; preusmeritve in glave.',
  'product.cloud.f4': 'Shramba S3 in upravljane funkcije.',
  'product.cloud.f3': 'Zbirke podatkov Postgres s samodejnim REST API-jem in urejevalnikom SQL.',
  'product.cloud.f2': 'Predogled za vsak PR in povrnitev na katero koli uvedbo z enim klikom.',
  'product.cloud.f1':
    'Projekti iz vašega repozitorija (GitHub, GitLab ali lasten Git) z uvedbo ob vsakem pushu.',
  'product.console.f1':
    'Nadzorna plošča s stanjem organizacije in tem, kar si danes zasluži pozornost.',
  'product.console.f2':
    'Računi: uvajanje, začasna ukinitev, ponastavitev gesla in MFA, seje, vzdevki in nabiralnik.',
  'product.console.f3': 'Statične skupine in dinamične skupine po pravilih; vloge z dovoljenji.',
  'product.console.f4': 'Privilegiran dostop (PIM): časovno omejena aktivacija z odobritvijo.',
  'product.console.f5':
    'SSO s ponudniki SAML ali OIDC, s preizkusom povezave; dodeljevanje dostopa prek SCIM.',
  'product.console.f6': 'Pravila pogojnega dostopa in popis zaupanja vrednih naprav.',
  'product.console.f7':
    'Integracije: odjemalci OIDC, SAML in povezave s tretjimi osebami; zamenjava izdelkov.',
  'product.console.f8': 'Prenos vsebine: selitev od drugih ponudnikov.',
  'product.console.f9': 'Urejevalnik dokumentov in kanali Rooms, ki jih je mogoče upravljati.',
  'product.console.f10':
    'Upravljanje: pravna zadržanja, oznake občutljivosti in pravilnik o geslih.',
  'product.console.f11':
    'Revizijski dnevnik z izvozom CSV in posredovanjem v vaš SIEM; dnevniki storitev.',
  'product.console.f12':
    'Lastna domena in blagovna znamka: logotip organizacije in e-poštna domena.',
  'product.id.f1':
    'Enotna prijava (OpenID Connect in OAuth 2.0 s PKCE) za nabor in vaše aplikacije.',
  'product.id.f2': 'Ključi za dostop (WebAuthn) in MFA TOTP s kodami za obnovitev.',
  'product.id.f3': 'Gesla za aplikacije za IMAP in odjemalce, ki ne podpirajo OIDC.',
  'product.id.f4': 'Seje in naprave: prekličite eno ali vse druge.',
  'product.id.f5': 'Federacija SAML z vašim IdP in Sytue kot SAML IdP za druge aplikacije.',
  'product.id.f6': 'Dodeljevanje dostopa prek SCIM iz vašega imenika.',
  'product.id.f7': 'Povabila, preverjanje e-poštnega naslova in obnovitev gesla.',
  'product.id.f8': 'Profil za iPhone in Mac (.mobileconfig) z enim dotikom.',
  'product.id.f9': 'Pravilniki o geslih in pravila dostopa, ki jih določi organizacija.',
  'product.id.f10': 'Dinamična registracija odjemalcev (DCR) in standardno odkrivanje.',
  'product.erp.f1':
    'Štiriindvajset modulov in šestintrideset modelov v eni storitvi in eni zbirki podatkov.',
  'product.erp.f2':
    'Katalog modelov so podatki: vsak modul navede svoja polja, stanja in stolpce seznama.',
  'product.erp.f3':
    'Nov modul je ena datoteka JSON — brez DDL, brez selitve in brez zaklepanja tabel.',
  'product.erp.f4': 'En API za vseh šestintrideset modelov in en vmesnik, ustvarjen iz kataloga.',
  'product.erp.f5':
    'Dvostavno knjigovodstvo z zneski v celih centih; niti ena številka s plavajočo vejico.',
  'product.erp.f6':
    'Ravnovesje preveri zbirka podatkov ob potrditvi transakcije, ne koda aplikacije.',
  'product.erp.f7':
    'Zaključene postavke so nespremenljive: ni jih mogoče urejati, brisati ali jim dodajati vrstic.',
  'product.erp.f8':
    'En dokument, ena postavka: ponovni poskus ali dva odprta zavihka ne moreta podvojiti prihodkov.',
  'product.erp.f9':
    'Skupni nazivi obstajajo v vseh 26 jezikih, neprevedeno polje pa prepreči zagon storitve.',
  'product.erp.f10':
    'Seznami z indeksi: prva stran od dvajset tisoč vrstic je vrnjena v manj kot milisekundi.',
  'meta.downloads.title': 'Prenosi — Sytue One za računalnik in mobilne naprave',
  'meta.downloads.description':
    'Izvorne aplikacije Sytue One za macOS, Windows, Linux, iOS in Android. Celoten nabor v vaši napravi, z integracijami vsakega sistema.',
  'downloads.overline': 'Aplikacije',
  'downloads.h1': 'Sytue One v vaši napravi',
  'downloads.intro':
    'Prave aplikacije za računalnik in mobilne naprave: namestijo se, ostanejo v Docku ali meniju Start, obveščajo s sistemskimi obvestili in odpirajo datoteke iz vaše naprave.',
  'downloads.desktop.title': 'Računalnik',
  'downloads.desktop.body':
    'Ena izvorna aplikacija na izdelek, ki sama riše svoj vmesnik z grafično kartico: brez brskalnika v notranjosti, zato se hitro zažene in porabi kot sistemska aplikacija.',
  'downloads.apps.title': 'Samo tisto, kar potrebujete',
  'downloads.apps.body':
    'Sytue One pokrije celoten delovni dan. Če želite samo disk, je Sytue Drive mogoče namestiti posebej.',
  'downloads.includes': 'Vključuje:',
  'downloads.mobile.title': 'Mobilne naprave',
  'downloads.mobile.body':
    'Izvorne aplikacije za iOS in Android s sistemskimi obvestili, deljenjem ter dostopom do datotek in kamere.',
  'downloads.selfhost.title': 'Ima vaša organizacija lastno domeno?',
  'downloads.selfhost.body':
    'Izvorne aplikacije se povezujejo s sytue.eu. Če ima vaša organizacija lastno namestitev, se v brskalniku prijavite na njeni domeni: paket na spletu deluje enako.',
  'downloads.yourSystem': 'Vaš sistem',
  'downloads.signInToGet': 'Prijavite se za prenos',
  'downloads.direct': 'Prenesi {format}',
  'downloads.checksums': 'Preveri kontrolne vsote SHA-256',
  'downloads.store': 'Oglejte si v {format}',
  'downloads.soon': 'Kmalu v {format}',
  'downloads.browser.text':
    'Imate raje brskalnik? Celoten nabor deluje enako na spletu, brez namestitve:',
  'downloads.browser.link': 'odprite Sytue One',
  'platform.macos.req': 'macOS 11 ali novejši · Apple Silicon in Intel',
  'platform.windows.req': 'Windows 10 ali novejši · 64-bitni',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bitni (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bitni',
  'platform.ios.req': 'iOS 14 ali novejši',
  'platform.android.req': 'Android 6.0 ali novejši',
  'footer.tagline':
    'Vsaka aplikacija v naboru je naša lastna storitev, zgrajena na odprtih, objavljenih protokolih.',
  'footer.products': 'Izdelki',
  'footer.resources': 'Viri',
  'footer.legal': 'Pravno',
  'footer.suite': 'Nabor',
  'footer.downloads': 'Prenesite aplikacije',
  'footer.sales': 'Pišite prodaji',
  'footer.privacy': 'Zasebnost in GDPR',
  'footer.accessibility': 'Dostopnost',
  'footer.openSource': 'Odprta koda',
  'footer.legalNotice': 'Pravno obvestilo',
  'footer.terms': 'Pogoji',
  'footer.copyright':
    '© {year} Sytue · Podatki gostovani v EU (Scaleway fr-par / nl-ams · lastna cona v Madridu).',
  'footer.privacyNotice':
    'Vaših podatkov ne prodajamo in jih ne delimo s tretjimi osebami. Ne uporabljamo jih za profiliranje, oglaševanje ali za učenje oziroma izboljševanje naših ali tujih storitev. Šifrirani so med prenosom in shranjevanjem ter našo evropsko infrastrukturo zapustijo le, kadar je to nujno za izdajo računa, za obvestila, ko je aplikacija zaprta (storitev potisnih obvestil vidi le vašo napravo in čas, nikoli vsebine), in v integracijah, ki jih vklopite, kjer vas tretja oseba zaprosi za soglasje za podatke, ki jih bo uporabila.',
  'meta.notFound.title': 'Strani ni mogoče najti — Sytue One',
  'notFound.overline': 'Napaka 404',
  'notFound.title': 'Te strani ni bilo mogoče najti',
  'notFound.body':
    'Povezava se je morda spremenila. Vrnite se na začetno stran ali raziščite nabor.',
  'notFound.home': 'Nazaj na začetek',
  'meta.legal.title': 'Pravno obvestilo — Sytue One',
  'meta.legal.description':
    'Identifikacijski podatki lastnika www.sytue.eu in storitve Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Pravno obvestilo',
  'aviso.intro':
    'V skladu s 10. členom španskega zakona 34/2002 z dne 11. julija o storitvah informacijske družbe in elektronskem poslovanju (LSSI) navajamo identifikacijske podatke lastnika tega spletnega mesta in storitve Sytue One.',
  'aviso.review.body':
    'Registrski podatki v tem obvestilu so bili preverjeni v poslovnem registru. Preostalo besedilo je v pravnem pregledu in njegovo besedilo se lahko spremeni, ne da bi se spremenilo, kar opisuje.',
  'aviso.owner.title': 'Lastnik',
  'aviso.owner.name': 'Firma',
  'aviso.owner.form': 'Pravnoorganizacijska oblika',
  'aviso.owner.formValue':
    'Enoosebna družba z omejeno odgovornostjo (sociedad limitada unipersonal) po španskem pravu',
  'aviso.owner.nif': 'Davčna številka (NIF)',
  'aviso.owner.address': 'Sedež',
  'aviso.owner.registry': 'Vpis v register',
  'aviso.owner.registryValue':
    'Poslovni register v Madridu (Registro Mercantil de Madrid), oddelek 8, list M-887153, vpis 1',
  'aviso.owner.email': 'E-pošta',
  'aviso.owner.web': 'Spletno mesto',
  'aviso.scope.title': 'Namen',
  'aviso.scope.body':
    'To spletno mesto predstavlja nabor Sytue One in omogoča dostop do njegovih aplikacij. Uporabo storitve urejajo Pogoji storitve, obdelavo osebnih podatkov pa Pravilnik o zasebnosti; povezavi do obeh sta v nogi vsake strani.',
  'aviso.ip.title': 'Intelektualna in industrijska lastnina',
  'aviso.ip.body':
    'Vsebina tega spletnega mesta (besedila, oblikovanje, koda ter blagovni znamki in logotipa Sytue in Sytue One) pripada družbi Sytue Projects, S.L. ali se uporablja na podlagi licence. Imena izdelkov tretjih oseb, prikazana kot sklici na združljivost, so blagovne znamke njihovih imetnikov.',
  'aviso.liability.title': 'Odgovornost',
  'aviso.liability.body':
    'Sytue Projects, S.L. si prizadeva, da je to spletno mesto dostopno in posodobljeno, ne jamči pa, da ne bo prekinitev ali napak. Ne odgovarja za vsebino spletnih mest tretjih oseb, na katera vodijo povezave.',
  'aviso.law.title': 'Veljavno pravo',
  'aviso.law.body':
    'Za to obvestilo velja špansko pravo. Potrošnikom ostanejo pravice in pristojnost, ki jim jih zagotavlja pravo države prebivališča v Evropski uniji.',
  'aviso.updated': 'Zadnja posodobitev: september 2026.',
  'meta.accessibility.title': 'Izjava o dostopnosti — Sytue One',
  'meta.accessibility.description':
    'Kako dostopna sta nabor Sytue One in to spletno mesto, kaj merimo, kaj še ni dovolj dobro in kako nam to sporočiti.',
  'a11y.title': 'Izjava o dostopnosti',
  'a11y.intro':
    'Sytue želi, da lahko Sytue One in to spletno mesto uporablja vsaka oseba, ne glede na podporno tehnologijo, ki jo uporablja. Ta izjava velja za www.sytue.eu in spletne aplikacije nabora.',
  'a11y.standard.title': 'Standard, po katerem delamo',
  'a11y.standard.body':
    'Oblikujemo in razvijamo v skladu s smernicami WCAG 2.1 na ravni AA, na katero se sklicujeta evropski standard EN 301 549 in evropski akt o dostopnosti (Direktiva (EU) 2019/882).',
  'a11y.status.title': 'Stanje skladnosti',
  'a11y.status.body':
    'Delno skladno: večina nabora izpolnjuje standard, spodaj navedeni deli pa ga še ne izpolnjujejo v celoti. Neodvisna revizija še ni bila naročena.',
  'a11y.measures.title': 'Kaj delamo za to',
  'a11y.measures.design':
    'En sistem oblikovanja za celoten nabor: barve besedila s preverjenim kontrastom, viden okvir fokusa na vsakem kontrolniku in upravljanje menijev, pogovornih oken in seznamov s tipkovnico.',
  'a11y.measures.ci':
    'Samodejne revizije dostopnosti (Lighthouse) se izvajajo v integracijskem cevovodu ob vsaki spremembi javnega spletnega mesta.',
  'a11y.measures.system':
    'Vmesnik upošteva nastavitve vašega sistema: temno ali svetlo temo, zmanjšano gibanje in velikost besedila, brez fiksnih velikosti v slikovnih pikah v poljih obrazcev.',
  'a11y.measures.text':
    'Vsaka slika, ikona in prazno stanje ima nadomestno besedilo, vsaka stran pa navaja svoj jezik, da ga bralniki zaslona pravilno izgovorijo.',
  'a11y.limits.title': 'Znane omejitve',
  'a11y.limits.body':
    'Mreža preglednic, platno diapozitivov in pripombe v PDF so zapleteni urejevalniki, ki še potrebujejo delo, da bodo v celoti uporabni s tipkovnico in bralnikom zaslona. Dokumenti in datoteke, ki jih naložijo uporabniki, so prikazani takšni, kot so, in jih ne prilagajamo.',
  'a11y.feedback.title': 'Sporočite nam, kaj ne deluje',
  'a11y.feedback.body':
    'Če je kaj v naboru ali na tem spletnem mestu za vas težko ali nemogoče uporabiti, nam pišite; preverili bomo in vam odgovorili:',
  'a11y.enforcement.title': 'Če odgovor ne zadošča',
  'a11y.enforcement.body':
    'Če naš odgovor na prijavljeno oviro ne zadošča, se lahko obrnete na organ, pristojen za dostopnost v vaši državi, v skladu z evropskim aktom o dostopnosti.',
  'a11y.updated':
    'Ta izjava je bila pripravljena septembra 2026 in se pregleda ob bistvenih spremembah nabora.',
  'meta.openSource.title': 'Odprta koda — Sytue One',
  'meta.openSource.description':
    'Sytue skoraj vse gradi od začetka, vendar ne izumlja znova tega, kar že dobro deluje. Projekti odprte kode, na katerih temelji paket.',
  'oss.title': 'Odprta koda',
  'oss.intro':
    'Sytue skoraj vse gradi od začetka: pošto, urejevalnike, koledar. Vendar ne izumlja znova tega, kar že dobro deluje. To so projekti odprte kode, na katerih temeljijo nekateri deli paketa.',
  'oss.livekit.body': 'Zvok in video v realnem času za klice v Sytue Rooms delujeta na LiveKit.',
  'oss.postgres.body':
    'Vsaka storitev paketa shranjuje svoje podatke v PostgreSQL, eno bazo podatkov na organizacijo.',
  'meta.privacy.title': 'Zasebnost in GDPR — Sytue One',
  'meta.privacy.description':
    'Kako Sytue One obdeluje osebne podatke: upravljavec, podatki, pravne podlage, hramba, obdelovalci, varnost, mednarodni prenosi in vaše pravice po GDPR.',
  'legal.overline': 'Pravno',
  'legal.updated': 'Zadnja posodobitev: julij 2026.',
  'legal.review.title': 'V pravnem pregledu.',
  'privacy.title': 'Zasebnost in GDPR',
  'privacy.review.body':
    'Ta pravilnik natančno opisuje, kako podatke obdelujemo danes. Konkretni roki hrambe bodo dopolnjeni v končni različici, ki jo bo pregledala naša pravna ekipa.',
  'privacy.controller.title': 'Upravljavec podatkov',
  'privacy.controller.body':
    'Sytue Projects, S.L. (španska davčna številka B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španija; vpisana v poslovni register v Madridu, oddelek 8, list M-887153) je kot ponudnik nabora Sytue One upravljavec podatkov računov in organizacij storitve. Kontakt za varstvo podatkov:',
  'privacy.data.title': 'Katere podatke obdelujemo',
  'privacy.data.account.label': 'Podatki računa:',
  'privacy.data.account.body':
    'ime, e-poštni naslov in organizacija, ki jih upravlja Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Vsebina vaše organizacije:',
  'privacy.data.content.body':
    'e-pošta, datoteke, dokumenti, koledar in sporočila, ki jih vaša organizacija gosti v naboru. Ta vsebina pripada vaši organizaciji.',
  'privacy.data.technical.label': 'Tehnični podatki o delovanju:',
  'privacy.data.technical.body':
    'dnevniki dostopa in podatki o povezavah, potrebni za varnost, preprečevanje zlorab in delovanje storitve.',
  'privacy.data.note':
    'Podatkov ne prodajamo in jih ne uporabljamo za oglaševanje. Infrastruktura in shramba, ki ju upravlja Sytue, sta v Evropski uniji (Scaleway, regiji fr-par in nl-ams ter lokalna infrastruktura v Madridu), s šifriranjem med prenosom (TLS 1.3) in hrambo. Povezave z zunanjimi storitvami pošiljajo podatke, ki jih odobrite, njihovemu ponudniku v skladu z njegovo lokacijo in pogoji.',
  'privacy.basis.title': 'Pravna podlaga',
  'privacy.basis.body':
    'Obdelava temelji na pravnih podlagah iz 6. člena GDPR: izvajanju pogodbe o storitvi z vašo organizacijo, našem zakonitem interesu za varnost in preprečevanje zlorab, izpolnjevanju zakonskih obveznosti in, kjer je to izrecno zahtevano, vaši privolitvi. Podrobnosti po posameznih podlagah in obdelavah bodo del končnega besedila.',
  'privacy.retention.title': 'Hramba',
  'privacy.retention.body':
    'Podatke računa in vsebino hranimo, dokler ima vaša organizacija storitev aktivno. Ob zaprtju računa ali organizacije se podatki v razumnem roku izbrišejo ali anonimizirajo, razen tistih, ki jih moramo hraniti po zakonu (na primer za izdajanje računov). Tehnični dnevniki o delovanju se redno čistijo. Konkretni roki po kategorijah bodo navedeni v končni različici. Prijave vsebine hranimo, dokler so odprte, in jih izbrišemo dvanajst mesecev po razrešitvi.',
  'privacy.processors.title': 'Obdelovalci in podobdelovalci',
  'privacy.processors.body':
    'Naš ponudnik infrastrukture je Scaleway (regiji fr-par in nl-ams), ki deluje kot obdelovalec in posluje izključno v Evropski uniji; poleg tega upravljamo lastno cono v Madridu (Španija) v lastnih prostorih. Za plačila naročnin uporabljamo Mollie B.V. (Nizozemska), ki obdeluje le podatke, potrebne za plačilo. Ne uporabljamo podobdelovalcev zunaj EGP. Seznam podobdelovalcev bo objavljen in redno posodobljen, z vnaprejšnjim obvestilom o vsakem dodajanju.',
  'privacy.security.title': 'Varnost',
  'privacy.security.body':
    'Uporabljamo tehnične in organizacijske ukrepe v skladu z GDPR: šifriranje med prenosom (TLS 1.3) in pri shranjevanju, ločevanje organizacij (multi-tenant z varnostjo na ravni vrstic), močno preverjanje pristnosti (MFA/WebAuthn), beleženje dostopa in najmanjše pravice. Noben sistem ni nezmotljiv: če kršitev prizadene vaše podatke, bo obvestilo poslano v rokih, ki jih določa Uredba.',
  'privacy.cookies.title': 'Piškotki',
  'privacy.cookies.body':
    'Uporabljamo samo tehnične piškotke, potrebne za enotno prijavo in varnost seje. Ne uporabljamo oglaševalskih piškotkov ali piškotkov tretjih oseb za sledenje, zato ni zidu za privolitev v sledenje.',
  'privacy.transfers.title': 'Mednarodni prenosi',
  'privacy.transfers.body':
    'Obdelava in gostovanje, ki ju upravlja Sytue, potekata v regijah Evropske unije. Zunanje povezave, ki jih omogoči uporabnik, pošiljajo odobrene podatke njihovemu ponudniku; njihova lokacija je odvisna od ponudnika in njegove konfiguracije. Obvestila, poslana, ko je aplikacija ali brskalnik zaprt, lahko uporabljajo tudi zunanje storitve. Storitev potisnih obvestil naprave (Google, Mozilla ali Apple, odvisno od brskalnika ali telefona) vidi anonimni identifikator vaše naprave in čas vsakega obvestila — nikoli vsebine, ki potuje šifrirana od konca do konca, v sistemu iOS pa se pošlje prazna. Obvestila lahko izklopite in potem ne zapusti EU niti to.',
  'privacy.rights.title': 'Vaše pravice',
  'privacy.rights.body1':
    'GDPR vam zagotavlja pravico do dostopa, popravka, izbrisa, ugovora, omejitve obdelave in prenosljivosti. Uveljavljate jih lahko s pisanjem na',
  'privacy.rights.body2':
    '; odgovorimo v rokih, ki jih določa Uredba. Imate tudi pravico vložiti pritožbo pri',
  'privacy.rights.authority': 'nadzornem organu',
  'privacy.dpo.title': 'Pooblaščena oseba za varstvo podatkov (DPO)',
  'privacy.dpo.body':
    'Za vsa vprašanja o varstvu podatkov ali za stik s pooblaščeno osebo za varstvo podatkov:',
  'privacy.minors.title': 'Mladoletne osebe',
  'privacy.minors.body':
    'Sytue One je storitev za organizacije in poklicno uporabo; ni namenjena mladoletnim osebam in podatkov mladoletnih oseb zavestno ne zbiramo.',
  'privacy.changes.title': 'Spremembe tega pravilnika',
  'privacy.changes.body':
    'Če ta pravilnik posodobimo, bomo spremenili datum »zadnje posodobitve«, ob bistvenih spremembah pa vas bomo o njih obvestili prek kanalov storitve, preden začnejo veljati.',
  'meta.terms.title': 'Pogoji storitve — Sytue One',
  'meta.terms.description':
    'Pogoji storitve Sytue One: ponudnik, obseg, računi in organizacije, sprejemljiva uporaba, razpoložljivost, vaši podatki, intelektualna lastnina in veljavno pravo.',
  'terms.title': 'Pogoji storitve',
  'terms.review.body':
    'Ti pogoji opisujejo storitev in njeno uporabo natanko tako, kot deluje danes. Konkretne pogodbene določbe (raven storitve, odgovornost in pristojnost) bodo dopolnjene v končni različici, ki jo bo pregledala naša pravna ekipa.',
  'terms.provider.title': 'Kdo zagotavlja storitev',
  'terms.provider.body':
    'Sytue One zagotavlja družba Sytue Projects, S.L. (španska davčna številka B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španija; vpisana v poslovni register v Madridu, oddelek 8, list M-887153) iz infrastrukture, ki je izključno v Evropski uniji (Scaleway, regiji fr-par in nl-ams, ter lastna cona v Madridu), za storitev pa velja pravo EU.',
  'terms.scope.title': 'Obseg storitve',
  'terms.scope.body':
    'Sytue One je nabor za produktivnost organizacij: identiteta (Sytue ID), e-pošta, datoteke, dokumenti, koledar, stiki in sporočila z videoklici. Storitev se sklene za vsako organizacijo.',
  'terms.accounts.title': 'Računi in organizacije',
  'terms.accounts.body':
    'Vsaka organizacija upravlja svoje račune, skupine in dovoljenja prek Sytue ID (SSO + MFA). Uprava organizacije je odgovorna za dodajanje in odstranjevanje računov ter za način uporabe storitve prek teh računov.',
  'terms.use.title': 'Sprejemljiva uporaba',
  'terms.use.body':
    'Zavezujete se k zakoniti uporabi storitve; storitve ni dovoljeno uporabljati za nezakonite dejavnosti, neželeno pošto, širjenje zlonamerne programske opreme, kršenje pravic tretjih oseb ali kakršno koli uporabo, ki ogroža varnost ali razpoložljivost storitve za druge organizacije.',
  'terms.availability.title': 'Razpoložljivost in podpora',
  'terms.availability.body1':
    'Prizadevamo si za visoko razpoložljivost ter nenehno izvajamo vzdrževanje in izboljšave. Konkretne zaveze glede ravni storitve (SLA), kadar veljajo za vaš paket, so določene v pogodbi o storitvi. Podpora je na voljo prek',
  'terms.data.title': 'Vaši podatki',
  'terms.data.body1':
    'Vsebina, ki jo vaša organizacija gosti v naboru, pripada vaši organizaciji. Nabor temelji na odprtih standardih (OIDC, JMAP, CalDAV, CardDAV, WebDAV), zato vaši podatki ostanejo prenosljivi in jih lahko odnesete s seboj. Obdelava osebnih podatkov je opisana na strani',
  'terms.ip.title': 'Intelektualna lastnina',
  'terms.ip.body':
    'Programska oprema Sytue One je izvirno delo družbe Sytue in je zaščitena z ustreznimi pravicami intelektualne lastnine. Lastništvo vsebine, ki jo vaša organizacija gosti v naboru, ostane vaše; obdelujemo jo samo za zagotavljanje storitve.',
  'terms.liability.title': 'Odgovornost',
  'terms.liability.body':
    'Po najboljših močeh si prizadevamo za zanesljivo in varno storitev. Veljavna jamstva in omejitve odgovornosti so določeni v pogodbi o storitvi; nič v teh pogojih ne izključuje odgovornosti, ki je zakon ne dovoljuje izključiti.',
  'terms.contact.title': 'Sklenitev in stik',
  'terms.contact.body1':
    'Za pogodbene pogoje, cene za organizacijo ali katero koli vprašanje o storitvi pišite na',
  'terms.changes.title': 'Spremembe',
  'terms.changes.body':
    'Te pogoje lahko posodobimo, da odražajo spremembe storitve ali zakonodaje. Ob bistvenih spremembah vas bomo o njih obvestili prek kanalov storitve, preden začnejo veljati, in posodobili datum »zadnje posodobitve«.',
  'terms.law.title': 'Veljavno pravo',
  'terms.law.body':
    'Za storitev velja pravo Evropske unije in pravo države ponudnika. Konkretna pristojnost za reševanje sporov bo določena v končnem besedilu. Ne glede na to vam ostane pravica do vložitve pritožbe pri nadzornem organu za varstvo podatkov.',
  'seo.org.description':
    'Sytue One: suveren evropski nabor za produktivnost. Identiteta, e-pošta, datoteke, dokumenti, koledar, klepet, videoklici in PaaS, 100 % v EU.',
  'seo.org.slogan': 'Vaša produktivnost, suverena in evropska.',
  'seo.software.description':
    'Suveren evropski nabor za produktivnost: e-pošta (JMAP), datoteke (WebDAV), skupni dokumenti, koledar (CalDAV), stiki (CardDAV), klepet, videoklici in PaaS. SSO s Sytue ID.',
  'seo.software.f1': 'Enotna prijava (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-pošta, datoteke, dokumenti, koledar, stiki, klepet in videoklici',
  'seo.software.f3': 'Platforma za uvajanje in upravljane podatke',
  'seo.software.f4': 'Podatki 100 % v EU (Scaleway)',
  'seo.offer.description': 'Brezplačni preizkus, brez kartice.',
  'seo.downloads.description':
    'Izvorne aplikacije nabora Sytue One za računalnik (macOS, Windows, Linux) in mobilne naprave (iOS, Android).',
  'home.pricing.personal.title': 'Brezplačno',
  'home.pricing.personal.freeStorage': '5 GB za eno osebo',
  'home.pricing.personal.freeBody':
    'E-pošta, datoteke, fotografije, dokumenti, koledar, stiki, zapiski in sobe. Brez kartice in brez časovne omejitve.',
  'home.pricing.personal.note':
    'Vaša organizacija je vaš e-poštni naslov: brez upravljanja organizacije in brez ERP, vse drugo pa vključeno, tudi Sytue Admin za vaše integracije in selitve.',
  'home.pricing.personal.cta': 'Ustvari brezplačen račun',
  'grid.orgOnly': 'Samo za organizacije',
  'grid.enDesarrollo': 'V razvoju',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na uporabnika',
  'home.pricing.paidBody':
    'Za organizacije in tudi za posameznika. Celoten nabor, s Sytue ERP in Sytue Admin za vodenje vaše organizacije.',
  'home.pricing.thirdParty':
    'Vsak paket omogoča povezavo lastne shrambe: Google Drive, Microsoft OneDrive, zbirnik S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), strežnik WebDAV, kot sta Nextcloud ali Internxt, ali vaš NAS v lastnih prostorih — brez odprtih vrat, prek tunela Sytue. Varnostne kopije in obnovitev podatkov v povezanih shrambah so odgovornost stranke (vas), Sytue® pa je oproščen vsakršne odgovornosti za izgubo podatkov v shrambah, povezanih s Sytue®.',
  'home.pricing.soon': 'Kmalu',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na uporabnika',
  'home.pricing.enterprise.support': 'S podporo Premium.',
  'home.pricing.education': 'Izobraževalne ustanove: 50 % popusta za Pro.',
};
