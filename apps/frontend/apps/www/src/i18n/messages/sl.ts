/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sl: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Preskoči na vsebino',
  'nav.office': 'Pisarna',
  'nav.breadcrumb': 'Drobtinice',
  'nav.products': 'Izdelki',
  'nav.sovereignty': 'Suverenost',
  'nav.standards': 'Odprti standardi',
  'nav.pricing': 'Cenik',
  'footer.office': 'Evropski pisarniški paket',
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

  // --- Portada -----------------------------------------------------------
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
    'Pogodba o obdelavi, evidenca dejavnosti obdelave, postopek za zahteve posameznikov in roki hrambe. Šifrirano med prenosom (TLS 1.3), pri shranjevanju in z izbirnim postkvantnim trezorjem od konca do konca.',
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

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Odkrijte',
  'product.mail.blurb': 'Zasebna, evropska e-pošta prek JMAP — brez sledilnikov in brez oglasov.',
  'product.drive.blurb': 'Datoteke in sodelovanje pod vašo lastno blagovno znamko.',
  'product.docs.blurb': 'Skupni dokumenti s slogi, risbami, sklici in izvozom v PDF.',
  'product.calendar.blurb': 'Koledar CalDAV, povezan s preostalim naborom.',
  'product.contacts.blurb': 'Stiki CardDAV v skupni rabi v celotni organizaciji.',
  'product.notes.blurb':
    'Zvezki, dnevnik, opravila in risanje s pisalom — šifrirano in brez povezave.',
  'product.photos.blurb': 'Fotogalerija in nedestruktivni urejevalnik slik s plastmi in vektorji.',
  'product.rooms.blurb': 'Šifrirani kanali, sporočila in videoklici ekipe na enem mestu.',
  'product.cast.blurb': 'Video na zahtevo in prenos v živo: naložite, oddajajte in delite, v EU.',
  'product.pages.blurb':
    'Spletna mesta in spletne trgovine za vaše podjetje, oblikovane po vaši meri in objavljene v EU.',
  'product.bases.blurb': 'Interaktivna poročila, zunanji podatki in skupne tabele, v EU.',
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

  // --- Fichas de producto -------------------------------------------------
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
  'product.mail.p1':
    'Hiter nabiralnik z nitmi, oznakami, filtri, preložitvijo in shranjenimi iskanji.',
  'product.mail.p2': 'Povežite zunanje račune (Gmail, Outlook, Yahoo, iCloud, IMAP in POP3).',
  'product.mail.p3':
    'Izbirni postkvantni šifrirani trezor, priloge iz Drive in povezave s Calendar.',
  'product.mail.p4':
    'Šifrirano med prenosom (TLS 1.3). Infrastruktura Sytue je v EU. Lokacija zunanjih storitev je odvisna od njihovega ponudnika.',
  'product.drive.tagline': 'Vaše datoteke in sodelovanje pod blagovno znamko vaše organizacije.',
  'product.drive.standard': 'WebDAV (odprt standard)',
  'product.drive.p1':
    'Nalaganje, urejanje in deljenje z nadzorovanimi povezavami (dovoljenja in potek).',
  'product.drive.p2': 'Postkvantni šifrirani trezor na napravi, odklenjen s Sytue ID.',
  'product.drive.p3': 'Povežite zunanjo shrambo: Google Drive, OneDrive, S3, WebDAV ali vaš NAS.',
  'product.drive.p4':
    'Shramba S3 v evropskih regijah, z vgrajenimi pregledovalniki in orodji za PDF.',
  'product.docs.tagline':
    'Dokumenti s skupnim urejanjem v realnem času, popolnim prelomom in odprtimi formati.',
  'product.docs.standard': 'Formata ODF/OOXML in skupno urejanje v realnem času',
  'product.docs.p1':
    'Pišite skupaj, s prisotnostjo v živo, komentarji v nitih in sledenjem spremembam.',
  'product.docs.p2': 'Lastni slogi, razdelki strani, enačbe, risbe in sklici.',
  'product.docs.p3': 'Predloge organizacije, teme blagovne znamke in dostopen izvoz v PDF/UA-1.',
  'product.docs.p4':
    'Odpirajte datoteke Word in OpenDocument; vse je shranjeno v vašem evropskem Drive.',
  'product.calendar.tagline': 'Vaš koledar, povezan s preostalim naborom.',
  'product.calendar.standard': 'CalDAV (odprt standard)',
  'product.calendar.p1':
    'Pogledi dneva, več dni po meri, tedna, meseca in dnevnega reda z drugim časovnim pasom.',
  'product.calendar.p2':
    'Ponavljajoči se dogodki, opozorila o prekrivanju, deljena razpoložljivost in sistemski opomniki.',
  'product.calendar.p3':
    'Ustvarjajte dogodke neposredno iz e-poštnega sporočila v Mail ali iz zapiska.',
  'product.calendar.p4': 'Deluje s katerim koli odjemalcem CalDAV.',
  'product.contacts.tagline': 'Stiki vaše organizacije, v skupni rabi in prenosljivi.',
  'product.contacts.standard': 'CardDAV (odprt standard)',
  'product.contacts.p1': 'Skupni imenik v celotni organizaciji, z nedavnimi stiki in dogodki.',
  'product.contacts.p2': 'Uvoz in izvoz v formatih vCard in CSV.',
  'product.contacts.p3': 'Združevanje dvojnikov brez izgube podatkov in iskanje nepopolnih kartic.',
  'product.contacts.p4': 'Deluje s katerim koli odjemalcem CardDAV.',
  'product.notes.tagline': 'Vse, kar želite ohraniti, na enem mestu in v vaših rokah.',
  'product.notes.standard': 'Lasten model na odprtih standardih (lasten REST API)',
  'product.notes.p1':
    'Gnezdeni zvezki, dnevnik, poenotena opravila ter prosti, stolpčni ali seznamski pogled.',
  'product.notes.p2':
    'Urejevalnik blokov, risanje s pisalom ter povezave do Drive, Docus, Calendar, Rooms in drugih zapiskov.',
  'product.notes.p3': 'Šifriranje od konca do konca: vaš ključ nikoli ne zapusti vaše naprave.',
  'product.notes.p4':
    'Zajem brez povezave in popoln nadzor nad tem, kaj vstopa v iskanje po naboru.',
  'product.rooms.tagline': 'Kanali, sporočila in videoklici ekipe, združeni.',
  'product.rooms.standard':
    'Sporočila s šifriranjem od konca do konca (Matrix) in klici WebRTC (LiveKit)',
  'product.rooms.p1':
    'Kanali s šifriranjem od konca do konca, neposredna sporočila in klepeti med organizacijami.',
  'product.rooms.p2': 'Videoklici in glasovna sporočila, vgrajeni v vsak kanal.',
  'product.rooms.p3': 'Omembe, opomniki, shranjeni odgovori in poenotena obvestila nabora.',
  'product.rooms.p4':
    'Zgodovina z iskanjem, branje brez povezave in integracija z Drive v celotnem Sytue One.',
  'product.cloud.p4': 'Lastne domene s samodejnim TLS.',
  'product.cloud.p3': 'Upravljana shramba S3 in funkcije.',
  'product.cloud.p2': 'Zbirka podatkov Postgres s samodejnim REST API-jem.',
  'product.cloud.p1': 'Predogled za vsak PR in takojšnja povrnitev.',
  'product.cloud.standard': 'PaaS, izvorno za Kubernetes',
  'product.cloud.tagline': 'Vaša koda uvedena in vaši podatki upravljani v Evropski uniji.',
  'product.id.tagline': 'Ena identiteta za celoten nabor. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (odprt standard)',
  'product.id.p1': 'Enotna prijava v vse izdelke — odklene tudi šifrirani trezor.',
  'product.id.p2': 'Ključi za dostop (WebAuthn), TOTP MFA in prijava s potrjenim telefonom.',
  'product.id.p3': 'Samodejno dodeljevanje dostopa (SCIM) in federacija SAML iz vašega imenika.',
  'product.id.p4': 'Profil, seje, samopostrežni izvoz podatkov in nadzor računa na enem mestu.',
  'product.one.tagline': 'Ves Sytue One na en klik, skozi ista vrata.',
  'product.one.standard': 'Ena prijava (Sytue ID) za celoten nabor',
  'product.one.p1':
    'Prilagodljiv zaganjalnik z vašimi aplikacijami, števcem neprebranih in povezanimi orodji.',
  'product.one.p2': 'Iskanje po celotnem naboru in paleta ukazov (⌘K) s filtri in kalkulatorjem.',
  'product.one.p3':
    'Današnji sestanki s povezavo za pridružitev, neprebrana pošta, svetovne ure, kvota in nedavno delo.',
  'product.one.p4':
    'Izvorne aplikacije za računalnik in mobilne naprave, ki delujejo tudi brez povezave in računa.',
  'product.sheets.tagline': 'Številke, ki imajo smisel, v preglednici, ki dela z vami.',
  'product.sheets.standard': 'Formata ODF/OOXML in skupno urejanje v realnem času',
  'product.sheets.p1': 'Več kot 850 formul, upravljanje imen, hitra analiza in revizija formul.',
  'product.sheets.p2':
    'Uvozite in preoblikujte zunanje podatke iz zbirk SQL, API-jev in Sytue Dashboards.',
  'product.sheets.p3':
    'Napredne vrtilne tabele, časovnice, razčlenjevalniki in več kot 15 vrst grafikonov.',
  'product.sheets.p4': 'Izvoz v ODS, XLSX in PDF; odpiranje datotek Excel.',
  'product.slides.tagline': 'Povejte zgodbo; diapozitiv drži korak.',
  'product.slides.standard': 'Formata ODF/OOXML in skupno urejanje v realnem času',
  'product.slides.p1':
    'Lastne teme, postavitve in matrice diapozitivov z identiteto vaše organizacije.',
  'product.slides.p2':
    'Pogled predavatelja z opombami, laserskim kazalnikom, pisalom v živo in oddajanjem prek Cast.',
  'product.slides.p3':
    '62 oblik, združevanje vektorjev po meri, učinki, grafikoni, SmartArt in enačbe.',
  'product.slides.p4': 'Izvoz v ODP, PPTX in PDF; odpiranje datotek PowerPoint.',
  'product.pdf.tagline': 'PDF od začetka do konca, v brskalniku in izvornih aplikacijah.',
  'product.pdf.standard': 'PDF (ISO 32000) s standardnimi pripombami, obrazci in podpisi eIDAS',
  'product.pdf.p1':
    'Berite udobno, označujte, komentirajte, rišite, merite in primerjajte dokumente.',
  'product.pdf.p2':
    'Podpisujte s svojim potrdilom, zahtevajte zunanje podpise in preverite preklic.',
  'product.pdf.p3':
    'Vizualni organizator strani: združevanje, deljenje, prepletanje, knjižica, obrezovanje in vodni žig.',
  'product.pdf.p4':
    'Obrazci, trajno zakrivanje, OCR, gesla in popolna podpora za trezor v napravi.',
  'product.console.tagline': 'Upravljajte nabor z enega samega zaslona.',
  'product.console.standard': 'SCIM, SAML in OpenID Connect (odprti standardi)',
  'product.console.p1':
    'Uporabniki, statične in dinamične skupine, vloge in dovoljenja po modulih ERP.',
  'product.console.p2':
    'SSO z vašim ponudnikom, dodeljevanje dostopa SCIM in pravila zunanjega dostopa.',
  'product.console.p3':
    'Pravila pogojnega dostopa, zaupanja vredne naprave in privilegiran dostop z odobritvijo.',
  'product.console.p4':
    'Evidence zasebnosti GDPR, pravna zadržanja in revizijski dnevnik za vaš SIEM.',
  'product.erp.tagline': 'Celoten ERP, s katalogom modelov kot podatkovno datoteko.',
  'product.erp.standard': 'Dvostavno knjigovodstvo, katalog modelov v JSON in en sam REST API',
  'product.erp.p1':
    'Štiriindvajset modulov in šestintrideset modelov: stiki, prodaja, nabava, zaloge, proizvodnja, izdajanje računov, računovodstvo, projekti in kadri.',
  'product.erp.p2':
    'Veriženje VERI*FACTU, e-računi Facturae in UBL, bančništvo Norma 43 in vgrajena blagajna (POS).',
  'product.erp.p3':
    'Denar se shranjuje v celih centih, nikoli s plavajočo vejico, ravnovesje pa zagotavlja zbirka podatkov.',
  'product.erp.p4':
    'Knjižene postavke so nedotakljive: popravijo se z novo postavko, in to loči glavno knjigo od preglednice.',
  'product.one.f1':
    'Prilagodljiv zaganjalnik z vsemi aplikacijami nabora (razvrščanje, skrivanje, značke neprebranih) in orodji tretjih oseb, ki jih poveže vaša organizacija.',
  'product.one.f2':
    'Hitra dejanja: napišite e-poštno sporočilo, nov dokument, nalaganje v Drive, ustvarite dogodek, stik, zapisek ali kanal.',
  'product.one.f3':
    'Začetna stran s sestanki za pridružitev, odštevanjem, urnikom za jutri in ta teden, neprebrano pošto, svetovnimi urami in porabo shrambe.',
  'product.one.f4':
    'Globalno iskanje in paleta ukazov (⌘K / Ctrl+K) s filtri po aplikaciji in datumu, nedavnimi iskanji, ukazi portala in vgrajenim kalkulatorjem.',
  'product.one.f5':
    'Nedavna dejavnost v celotnem naboru s pripenjanjem in odstranjevanjem ter iskanjem in filtriranjem v Dejavnosti.',
  'product.one.f6':
    'Središče obvestil, skupno za vse vaše organizacije, z iskanjem, združevanjem dvojnikov, množičnim označevanjem prebranega in stanjem po meri s potekom.',
  'product.one.f7':
    'Samopostrežni čarovnik »Prinesite svoje podatke« za uvoz pošte, datotek, koledarja in stikov iz Google Workspace ali Microsoft 365.',
  'product.one.f8':
    'Ena prijava odklene postkvantni šifrirani trezor v Drive, Mail, Photos, Notepads in Rooms.',
  'product.one.f9':
    'Povežite svoje naprave: profil za iPhone in Mac, Android in računalnik, v dveh korakih.',
  'product.one.f10':
    'Izvorne aplikacije za računalnik in mobilne naprave z interaktivnimi sistemskimi pripomočki, samodejnimi posodobitvami in popolno uporabo brez povezave in računa.',
  'product.one.f11': 'Pozdravni čarovnik, ki pripravi organizacijo brez priročnikov.',
  'product.mail.f1':
    'Niti pogovorov z branjem, odgovorom, posredovanjem kot priloge, iskanjem v niti in tiskanjem celotne niti.',
  'product.mail.f2':
    'Mape, barvne oznake, pomembni stiki, shranjena in nedavna iskanja ter operatorji (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Samodejna pravila ob prejemu ali za obstoječo pošto, preložitev, utišanje niti, pripenjanje pogovorov in opomniki za nadaljnje ukrepanje.',
  'product.mail.f4':
    'Načrtovano pošiljanje (tudi takojšnje pošiljanje), »Razveljavi pošiljanje«, pošiljanje z arhiviranjem in čakalna vrsta za pisanje brez povezave.',
  'product.mail.f5':
    'Več podpisov, shranjene predloge odgovorov, vzdevki naslovov in samodejni odgovor v času dopusta.',
  'product.mail.f6':
    'Nabiralniki v skupni rabi in pooblaščeni nabiralniki z dovoljenji za branje in pošiljanje.',
  'product.mail.f7':
    'Urejevalnik oblikovanega besedila s prilogami iz Drive brez podvajanja datotek, pomanjšanjem fotografij, vlečenjem in opozorilom za zunanje naslove.',
  'product.mail.f8':
    'Oddaljena vsebina je privzeto blokirana, števec sledilnikov, opozorila o zavajajočih povezavah in odjava s seznamov z enim klikom.',
  'product.mail.f9':
    'Preverjanje pristnosti izvora (SPF, DKIM, DMARC) in podpisana pošta (PGP in S/MIME) sta preverjeni in označeni; surove glave in izvirni pogled .eml.',
  'product.mail.f10':
    'Izbirni nabiralnik v postkvantnem šifriranem trezorju z iskalnimi operatorji, pravili in integracijo z Drive.',
  'product.mail.f11':
    'Zunanji računi v Mail: povežite Gmail, Outlook, Yahoo, iCloud, IMAP in POP3 poleg vašega nabiralnika Sytue.',
  'product.mail.f12':
    'Dostop tudi iz Thunderbirda, Outlooka, Apple Mail ali telefona, z gesli za aplikacije.',
  'product.mail.f13':
    'Predogled prilog brez prenosa, prenos vseh prilog kot ZIP in kopiranje potrditvenih kod z enim klikom.',
  'product.mail.f14':
    'Naslovi kot oznake s Contacts na en klik, samodejni SKP (BCC) za veliko oseb in opozorilo, če napišete »v prilogi« brez priloge.',
  'product.mail.f15':
    'Čiščenje nabiralnika: počistite vso pošto z enega naslova, preverite, kaj zavzame največ prostora, ter množično premikajte ali prenašajte.',
  'product.mail.f16':
    'Pravila neposredno iz odprtega sporočila, praznjenje koša naenkrat, strnjen seznam in bližnjice na tipkovnici z »?«.',
  'product.drive.f1':
    'Moj disk, diski ekip, v skupni rabi z mano, pripete mape, nedavno, priljubljeno in koš z iskanjem in množično obnovitvijo.',
  'product.drive.f2':
    'Nalaganje z vlečenjem ali lepljenjem, opozorila o podvojenem imenu, preklic nalaganj, razveljavitev premika/preimenovanja in množična dejanja.',
  'product.drive.f3':
    'Povezave za deljenje z dvema ravnema (ogled ali urejanje), geslom in potekom ter oznake občutljivosti, ki blokirajo javne povezave tam, kjer jim ni mesto.',
  'product.drive.f4': 'Zgodovina različic z obnovitvijo in vzporedno primerjavo različic.',
  'product.drive.f5':
    'Vgrajeni pregledovalniki brez prenosa: slike s povečavo, sukanjem in diaprojekcijo, oblikovani Markdown, tabele CSV, PDF-ji ter predogled/razpakiranje ZIP.',
  'product.drive.f6':
    'Ustvarjanje in urejanje besedilnih datotek neposredno na mestu ali odpiranje pisarniških dokumentov v Docus, Calcus, Diapos in CertiPDF.',
  'product.drive.f7':
    'Urejajte strani PDF neposredno iz Drive: izbira, razvrščanje, brisanje, sukanje, oštevilčenje, vodni žig, glave in noge.',
  'product.drive.f8':
    'Postkvantni šifrirani trezor na napravi (age-MLKEM768-X25519), enkrat odklenjen s Sytue ID in skupen celotnemu naboru.',
  'product.drive.f9':
    'Povežite lastno shrambo: Google Drive, Microsoft OneDrive, zbirnike S3, WebDAV ali lokalni NAS prek tunela Sytue.',
  'product.drive.f10':
    'Orodja za shrambo: filtriranje po vrsti datoteke, velikosti map, iskalnik dvojnikov, poraba prostora in izvoz seznama mape v CSV.',
  'product.drive.f11':
    'Delite v kanal Rooms, pripnite v Mail brez podvajanja datoteke ali kopirajte videoposnetek neposredno v Sytue Cast.',
  'product.drive.f12':
    'Dostop WebDAV in izvorni namizni odjemalec, vgrajen v sistemski upravljalnik datotek.',
  'product.drive.f13': 'Shramba S3 v evropskih regijah, z vašo kvoto vedno na vidiku.',
  'product.drive.f14':
    'Čakalna vrsta brez povezave v izvorni aplikaciji in iskanje po celotnem naboru.',
  'product.docs.f1':
    'Skupno urejanje v realnem času s prisotnostjo v živo, ploščo Dejavnost in neposrednimi glasovnimi/videoklici iz dokumenta.',
  'product.docs.f2':
    'Trak z zavihki: Osnovno, Vstavljanje, Postavitev, Sklici, Pošiljanje in Pregled.',
  'product.docs.f3':
    'Lastni slogi odstavkov in znakov, kapitelke, razmik črk, obrobe in senčenje, slogi podčrtavanja, dvojno prečrtavanje in učinki besedila.',
  'product.docs.f4':
    'Popoln prelom strani: več razdelkov z lastno velikostjo in robovi, glave/noge za prvo in sode strani, naslovnice, inicialke, številke vrstic, deljenje besed in nevidni znaki (¶).',
  'product.docs.f5':
    'Vektorski urejevalnik risb, 62 oblik Office (28 z rumenimi ročicami in prelivi), SmartArt, grafikoni, polja z besedilom z oblivanji ter svetlost/kontrast/prebarvanje slik.',
  'product.docs.f6':
    'Tabele z galerijo 24 slogov, razvrščanjem, pretvorbo besedila v tabelo in obratno ter vdelanimi poročili Power BI.',
  'product.docs.f7':
    'Urejevalnik enačb, zaznamki, notranje povezave, strnljiv oris, kazala vsebine, slik in tabel, sprotne opombe ter citati v slogih MLA, Chicago, ISO 690 in IEEE.',
  'product.docs.f8': 'Pošiljanje: spajanje podatkov za pisma, ovojnice in nalepke.',
  'product.docs.f9':
    'Komentarji v nitih, sledenje spremembam, vzporedna primerjava različic in razdelki, zaščiteni po osebah.',
  'product.docs.f10':
    'Pisanje in dostopnost: iskanje in zamenjava z regularnimi izrazi, samopopravki, ciljno število besed, berljivost, način osredotočenosti, branje na glas in preverjanje dostopnosti.',
  'product.docs.f11':
    'Predloge organizacije z različicami, ponovno uporabni bloki, teme blagovne znamke z osvežitvijo z enim klikom ter javne povezave z geslom in potekom.',
  'product.docs.f12':
    'Izbirni pomočnik z UI za preoblikovanje, prevajanje ali povzemanje, samo če ga vaša organizacija omogoči.',
  'product.docs.f13':
    'Izvoz v ODT, DOCX, dostopen PDF/UA-1, HTML in Markdown; odpiranje datotek Word in OpenDocument iz Drive.',
  'product.docs.f14': 'Glave, noge, prilagojeno oštevilčenje strani, simboli in vodni žigi.',
  'product.docs.f15': 'Samodejno shranjevanje v vaš evropski Drive, s popolno zgodovino različic.',
  'product.sheets.f1':
    'Več kot 850 formul s kontekstno pomočjo, takojšnjim preračunom in upravljanjem imen (na ravni delovnega zvezka ali lista).',
  'product.sheets.f2':
    'Revizija formul: prikaz formul, sledenje predhodnikom in odvisnikom, postopno vrednotenje, nadzorno okno, razdeljena podokna in Pojdi na posebno.',
  'product.sheets.f3':
    'Oblikovanje: slogi celic, pogojno oblikovanje (povprečja, datumi, ikone, vrstice), dvojno in računovodsko podčrtavanje, sukanje besedila, pomanjšanje po meri in področne oblike števil.',
  'product.sheets.f4':
    'Podatkovna orodja: Hitra analiza (Ctrl+Q), hitro zapolnjevanje po primeru, zapolnjevanje nizov, napovedni list, združevanje, statistika stolpca, potrditvena polja in preverjanje veljavnosti.',
  'product.sheets.f5':
    'Osebni poimenovani pogledi filtrov, napredni filter s kriteriji, razvrščanje po več stolpcih ter razvrščanje in filtriranje po barvi ali ikoni.',
  'product.sheets.f6':
    'Grafikoni in prikazi: slapovni, histogram, Pareto, lijak, škatlasti, drevesni zemljevid, sončni, mehurčni, borzni, vrtilni grafikoni, grafikoni v celici, trendi, stolpci napak in sekundarne osi.',
  'product.sheets.f7':
    'Vrtilne tabele z izračunanimi polji in postavkami, združevanjem, razlikami, razvrstitvami, časovnicami, razčlenjevalniki in poglobljenim vpogledom.',
  'product.sheets.f8':
    'Zunanji podatki: pridobite, po korakih preoblikujte in osvežujte podatke iz PostgreSQL, MySQL, MariaDB, SQL Server, REST API in Sytue Dashboards.',
  'product.sheets.f9':
    'Reševalec za iskanje vrednosti, ki doseže cilj, ter uporabniški skripti in makri.',
  'product.sheets.f10':
    'Oblike in slike na listu: 62 oblik Office z rumenimi ročicami, prelivi, odsev, sij, posnetje in popravki slik.',
  'product.sheets.f11':
    'Zaščiteni listi z obsegi za urejanje po osebah, komentarji, pripeti celicam, in sodelovanje v realnem času s prisotnostjo.',
  'product.sheets.f12':
    'Nastavitev tiskanja: območje tiskanja, ponavljajoče se naslovne vrstice/stolpci, robovi, velikost papirja in prilagoditev na strani.',
  'product.sheets.f13':
    'Iskanje po celotnem delovnem zvezku, označevanje aktivne vrstice in stolpca ter skrivanje in prikazovanje listov.',
  'product.sheets.f14': 'Izvoz v ODS, XLSX in PDF; odpiranje datotek Excel in Calc iz Drive.',
  'product.slides.f1':
    'Lastne teme in palete z blagovno znamko vaše organizacije, prilagojene postavitve, urejanje matrice diapozitivov in opozorila o kontrastu.',
  'product.slides.f2':
    '62 oblik Office z rumenimi ročicami, združevanje oblik po meri in prostoročno risanje, prelivi, SmartArt, grafikoni, povezovalniki in enačbe.',
  'product.slides.f3':
    'Vizualni učinki na oblikah, slikah in besedilu: zunanje in notranje sence, sij, mehki robovi, odsev, posnetje, učinki besedila, obrezovanje/zamenjava slik ter svetlost/kontrast/prebarvanje.',
  'product.slides.f4':
    'Galerija 24 slogov tabel, poimenovani razdelki v traku diapozitivov, pogled orisa in ponovna uporaba diapozitivov iz drugih predstavitev z razdelki in komentarji.',
  'product.slides.f5':
    'Vdelani video in zvok z obrezovanjem v aplikaciji, večjezični podnapisi WebVTT in glasovno pripovedovanje po diapozitivih.',
  'product.slides.f6':
    'Predstavitev na celotnem zaslonu s pogledom predavatelja, premorom časovnika, laserskim kazalnikom (L), pisalom in radirko v živo (D/E) ter mrežo diapozitivov (G).',
  'product.slides.f7':
    'Prilagojene predstavitve, vaja časovnih intervalov, animacije in prehodi (brisanje, prekrivanje, odkrivanje, razdelitev, okvir) s trajanjem in zakasnitvijo.',
  'product.slides.f8':
    'Predstavljajte v živo prek Sytue Cast, z načrtovanjem prenosa in sinhronizacijo aktivnega diapozitiva.',
  'product.slides.f9':
    'Sodelovanje v realnem času s prisotnostjo, komentarji, pripetimi diapozitivu, razveljavitvijo/ponovitvijo v celotni predstavitvi in klici neposredno iz predstavitve.',
  'product.slides.f10':
    'Zaščitite diapozitive, predmete ali matrico diapozitivov pred urejanjem, z geslom ali brez njega.',
  'product.slides.f11':
    'Preverjanje dostopnosti za diapozitive in matrico, iskanje in zamenjava v opombah govorca ter tiskanje izročkov ali strani z opombami.',
  'product.slides.f12':
    'Izvoz v ODP, PPTX in PDF; odpiranje datotek PowerPoint in Impress iz Drive.',
  'product.slides.f13': 'Samodejno shranjevanje s popolno zgodovino različic.',
  'product.pdf.f1':
    'Hiter pregledovalnik s kazalom, sličicami, označenim iskanjem, vrnitvijo na prejšnje mesto, nadaljevanjem tam, kjer ste končali, temnim in sepija papirjem, samodejnim drsenjem in načinom predstavitve.',
  'product.pdf.f2':
    'Pripombe: označevanje, podčrtovanje, prečrtovanje, komentarji v nitih, prostoročno risanje, oblike, puščice, lastni žigi ter nadzor obrobe, polnila in prosojnosti.',
  'product.pdf.f3':
    'Polja z besedilom, meritve razdalj in površin, posnetki območij in izvlečenje slik.',
  'product.pdf.f4': 'Obrazci: izpolnite obstoječa polja ali ustvarite in uredite lastna.',
  'product.pdf.f5':
    'Digitalni podpisi: podpišite s sistemskim potrdilom (vključno s kvalificiranimi žigi) in zahtevajte podpise oseb v organizaciji ali zunaj nje.',
  'product.pdf.f6':
    'Plošča za preverjanje podpisov z izbirnim preverjanjem preklica OCSP/CRL in podporo za seznam zaupanja EU.',
  'product.pdf.f7': 'Trajno zakrivanje: kar označite, izgine iz same datoteke, ne le iz pogleda.',
  'product.pdf.f8':
    'Vizualni organizator strani: združevanje, deljenje v datoteke, izvlečenje, brisanje, preurejanje, sukanje, prepletanje, deljenje dvojnih strani, več na list in knjižica.',
  'product.pdf.f9':
    'Vizualno obrezovanje ali samodejno odstranjevanje belih robov, oštevilčenje strani (tudi Bates), glave, noge, vodni žigi, ozadja in metapodatki za urejanje.',
  'product.pdf.f10': 'Vzporedna primerjava dveh PDF-jev in selektivno tiskanje izbranih strani.',
  'product.pdf.f11':
    'Besedilna plast OCR za iskanje po optično prebranih PDF-jih (kadar vaša organizacija omogoči Sytue AI).',
  'product.pdf.f12': 'Z geslom zaščiteni dokumenti in podrobna dovoljenja.',
  'product.pdf.f13': 'Branje na glas z glasovnimi kontrolniki in razveljavitev nedavnih sprememb.',
  'product.pdf.f14':
    'Popolna podpora na napravi za PDF-je v vašem šifriranem trezorju Drive: zaščitite, zakrijte, podpišite, primerjajte in potrdite, ne da bi zapustili napravo.',
  'product.calendar.f1':
    'Pogledi meseca, tedna, 2 do 6 dni, dneva in dnevnega reda, s pikami dogodkov v malem koledarju, gumbom »Danes«, 12/24-urnim zapisom, prvim dnem tedna po meri in samodejnim osveževanjem.',
  'product.calendar.f2': 'Drugi časovni pas, prikazan poleg vašega glavnega urnika.',
  'product.calendar.f3':
    'Prilagodljivo ponavljanje (dnevno, tedensko, mesečno vsakih N ali po položaju v mesecu); uredite samo tega, tega in naslednje ali vse.',
  'product.calendar.f4':
    'Opomniki po dogodku s preložitvijo, neposredni gumb »Pridruži se sestanku« in sistemska obvestila, ki zazvonijo tudi ob zaprti aplikaciji (tudi za koledarje v skupni rabi).',
  'product.calendar.f5':
    'Povabila z odgovori (pridem, morda, ne), lepljenje več povabljenih s samodokončanjem iz Contacts in skrivanje zavrnjenih dogodkov.',
  'product.calendar.f6':
    '»Poišči termin«, prost med povabljenimi osebami, stanje prosto/zasedeno, opozorila o prekrivanju in deljiva razpoložljivost.',
  'product.calendar.f7': 'Prostori in viri za rezervacijo z razpoložljivostjo v realnem času.',
  'product.calendar.f8':
    'Koledarji v skupni rabi z dovoljenji, nabori koledarjev, privzeti koledar in koledarji, deljeni z vami.',
  'product.calendar.f9':
    'Naročanje na zunanje koledarje (ICS), uvoz datotek .ics, več barvno označenih koledarjev in barvanje posameznih dogodkov.',
  'product.calendar.f10':
    'Predloge dogodkov, hitro ustvarjanje, hitra trajanja, klikljive povezave in ustvarjanje dogodkov neposredno iz Mail ali Notepads.',
  'product.calendar.f11':
    'Podvojite dogodek ali ga kopirajte na drug dan ali koledar ter ga izvozite kot .ics ali v sistemski koledar.',
  'product.calendar.f12': 'Natisnite svoj urnik ali ga shranite kot PDF.',
  'product.calendar.f13':
    'Deluje s katerim koli odjemalcem CalDAV: Apple Calendar, Thunderbird in drugimi.',
  'product.calendar.f14':
    'Čakalna vrsta brez povezave in sistemski pripomočki koledarja na računalniku in mobilnih napravah.',
  'product.contacts.f1':
    'Imeniki, vključno s skupnim imenikom vaše organizacije in združevanjem po organizaciji.',
  'product.contacts.f2':
    'Popolna kartica: telefoni, e-poštni naslovi, naslovi, organizacija, rojstni dan, obletnice, hitre opombe z datumom, odnosi in fotografija.',
  'product.contacts.f3':
    'Plošča nedavnih interakcij z zadnjimi e-poštnimi sporočili in dogodki Calendar s to osebo ter kolegi iz iste organizacije.',
  'product.contacts.f4':
    'Oznake (ustvarjene sproti pri označevanju), priljubljeni in nedavno ogledani stiki.',
  'product.contacts.f5':
    'Zaznavanje in združevanje dvojnikov brez izgube podatkov, opozorilo ob ustvarjanju, če oseba že obstaja, in filter nepopolnih kartic.',
  'product.contacts.f6':
    'Uvoz in izvoz vCard in CSV; podvajanje, kopiranje kartice ali povezave, deljenje po e-pošti ali izvoz posameznega stika.',
  'product.contacts.f7':
    'Množična dejanja: kopiranje e-poštnih naslovov, ogled telefonov ali načrtovanje sestanka za izbor ter koš s popolno obnovitvijo.',
  'product.contacts.f8':
    'Takojšnje iskanje z operatorji, razvrščanje po priimku in samodokončanje med pisanjem v Mail in Calendar.',
  'product.contacts.f9': 'Deluje s katerim koli odjemalcem CardDAV.',
  'product.contacts.f10':
    'Bližajoči se rojstni dnevi in obletnice iz vašega imenika, z dodajanjem v Calendar z enim klikom.',
  'product.contacts.f11':
    'Začnite sestanek, pošljite SMS ali kopirajte e-poštni naslov brez zapuščanja kartice.',
  'product.contacts.f12': 'Klikljivi odnosi, ki neposredno odprejo povezani stik.',
  'product.contacts.f13':
    'Na voljo brez povezave na računalniku in mobilnih napravah, z izbirno sinhronizacijo s Sytue.',
  'product.notes.f1':
    'Gnezdeni zvezki z ikono, barvo, priljubljenimi in arhivom; štirje pogledi: prosto platno, stolpci, seznam in tabla z oznakami.',
  'product.notes.f2':
    'Dnevnik s pogledi dneva, tedna in meseca, »Na ta dan« iz preteklih let, vgrajenim urnikom Calendar in skladnjo za hitri zajem.',
  'product.notes.f3':
    'Poenoten pogled Opravil vseh zvezkov (čakajoča, dokončana, preklicana, preložitev, prenos s podopravili) in ponavljajoči se opomniki, ki delujejo tudi ob zaprti aplikaciji.',
  'product.notes.f4':
    'Bogat urejevalnik blokov z menijema »/« in »+«: oblački, strnljivi razdelki, značke stanja, odločitve, datumi, stolpci, koda z označevanjem skladnje, slike in datoteke.',
  'product.notes.f5':
    'Prostoročno risanje v katerem koli zapisku z Apple Pencil, S Pen in drugimi pisali (pritisk, radirka in dvojni dotik), shranjeno kot PNG z urejljivimi potezami.',
  'product.notes.f6':
    'Dvanajst vrst zapiskov: besedilo, opravila, povezave, barva, slika in živi sklici na Drive, Docus, Calendar, Rooms in druge zapiske.',
  'product.notes.f7':
    'Wiki povezave »[[« med zapiski, omembe »@«, povratne povezave, vmesni Markdown, hiter izračun »=«, izbirnik čustvenčkov (»:«) in ročice za premikanje ali pretvorbo blokov.',
  'product.notes.f8':
    'Razvrstljive tabele z naslovnimi vrsticami, vsotami, združenimi celicami in kopiranjem/lepljenjem CSV ter potrditvena polja brez odpiranja urejevalnika.',
  'product.notes.f9':
    'Osredotočeno pisanje: širina branja, način osredotočenosti, ciljno število besed, kazalo, čas branja, iskanje in zamenjava v zapisku ali zvezku ter lastne predloge.',
  'product.notes.f10':
    'Orodja za zapiske: združevanje zapiskov, deljenje po naslovih, pretvorba polj v opravila, primerjava različic, zaščita zapiskov in kopiranje kot Markdown.',
  'product.notes.f11': 'Vidnost za vsak zvezek: zasebno, osebno, organizacija ali javna povezava.',
  'product.notes.f12':
    'Šifriranje od konca do konca za občutljive zvezke, odklenjeno s Sytue ID, plus zaklepanje ob nedejavnosti: Sytue jih ne more brati.',
  'product.notes.f13':
    'Vi odločate, kateri zvezki vstopajo v iskanje po naboru, s filtri in nedavnimi iskanji.',
  'product.notes.f14':
    'Izvozite celoten zvezek ali posamezen zapisek v HTML, PDF, Markdown in druge formate; uvozite varnostne kopije.',
  'product.notes.f15':
    'Delite zapisek v kanal Rooms, povlecite ali prilepite za ustvarjanje zapiskov ter premikajte ali podvajajte zvezke.',
  'product.notes.f16': 'Popolna čakalna vrsta za zajem brez povezave in branje odprtih zvezkov.',
  'product.photos.tagline':
    'Vaše fotografije in popoln nedestruktivni urejevalnik slik, brez zapuščanja Evrope.',
  'product.photos.standard':
    'Izvirniki v Sytue Drive; poenoten pogon urejanja v brskalniku in izvornih aplikacijah',
  'product.photos.p1':
    'Časovnica po dnevih, mesecih ali letih, albumi, vzporedna primerjava in galerija s šifriranjem od konca do konca.',
  'product.photos.p2':
    'Nedestruktivne plasti, skupine, maske, načini zlivanja, učinki plasti, prilagoditve in filtri v živo.',
  'product.photos.p3':
    'Popolno retuširanje, Liquify, slikanje z lastnimi in ABR čopiči, mrežno ukrivljanje, 360° projekcija in vektorsko pero.',
  'product.photos.p4':
    'Vsako urejanje je recept: izvirnik v Drive ostane nedotaknjen, z razvejano zgodovino in posnetki.',
  'product.photos.f1':
    'Časovnica po dnevih, mesecih ali letih s skokom na datum, poravnano mrežo, večkratno izbiro, spomini, iskalnikom dvojnikov in primerjavo 2 do 10 fotografij.',
  'product.photos.f2':
    'Albumi (ustvarjanje, preimenovanje, pripenjanje, iskanje, razvrščanje, naslovnica), pregledovalnik na celotnem zaslonu z diaprojekcijo, izbirno nadomestno besedilo in predlogi albumov UI ter koš z obnovitvijo.',
  'product.photos.f3':
    'Izvirniki so v vašem Sytue Drive, EXIF se bere lokalno, fotografije in albumi s šifriranjem od konca do konca delujejo brezhibno, izvoz pa poteka v polni ločljivosti.',
  'product.photos.f4':
    'Nedestruktivni pogon receptov, enkrat preveden v Go za enake slikovne pike v brskalniku, izvornih aplikacijah in strežniškem izvozu v polni ločljivosti.',
  'product.photos.f5':
    'Celoten sklad plasti: gnezdene skupine, maske obrezovanja, prosojnost, vsi načini zlivanja, tonski razponi, zaklepanje, povezovanje, barvne oznake, iskanje, osamljanje, stanja plasti in 10 učinkov plasti.',
  'product.photos.f6':
    'Vstavite drugo fotografijo iz galerije kot plast z lastnim urejanjem: premik, merilo, nagib, sukanje, zrcaljenje, ponavljanje kot vzorec, polnilo ali zemljevid premika.',
  'product.photos.f7':
    'Popolni izbori: okviri, prosti/poligonalni/magnetni laso, čarobna paličica, čopič za izbor, izbor subjekta in predmeta v napravi, po barvi, svetlobi, kanalu ali plasti, čopič za izpopolnitev, shranjevanje in izvoz.',
  'product.photos.f8':
    'Nedestruktivne maske: čopič, večstopenjski prelivi, svetlost, barva, kanal, frekvenčni pas, oblika plasti in sestavljene maske — premične, sukane in izpopolnljive.',
  'product.photos.f9':
    'Prilagoditve svetlobe in barv: osvetlitev, ravni, krivulje, HSL po barvah, prebarvanje, mešalnik kanalov, izbirna barva, preslikava preliva, deljeno toniranje, siva točka, popravek objektiva, normalni zemljevid, prednastavitve in 3D LUT (uvoz/izvoz .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtri v živo: Gaussova, medijska, bilateralna, točkovna in globinska zameglitev, ostrenje, podrobnosti in šum, prah in praske, odstranjevanje spektralnih vzorcev, osvetlitev, relief, raster, popačenje, Voronoi, premik in lastne enačbe.',
  'product.photos.f11':
    'Popolno retuširanje: polnjenje glede na vsebino v napravi, odstranjevanje nepravilnosti, krpanje, kloniranje in popravljanje (z merilom, sukanjem, zrcaljenjem ali drugo fotografijo), razmazovanje, tonsko osvetljevanje/temnenje, rdeče oči, plasti za retuširanje in ločitev frekvenc.',
  'product.photos.f12':
    'Mrežni Liquify: potiskanje, napihovanje, stiskanje, vrtinec, turbulenca, kloniranje, obnova in zamrznitev območij s prilagodljivo močjo in profilom čopiča.',
  'product.photos.f13':
    'Slikarske plasti z 32 vgrajenimi čopiči, slikovni čopič, čopič za mešanje svetlobe ali pigmentov, zamenjava barve, zalivanje, radirki za ozadje in barvo, čopič za razveljavitev, simetrija, stabilizator in dvojne barve.',
  'product.photos.f14':
    'Urejevalnik lastnih čopičev in kategorije: ustvarjajte čopiče iz nič, iz slike ali izbora, uvažajte/izvažajte pakete .abr ter rišite s pritiskom, radirko in dvojnim dotikom na Apple Pencil, S Pen in pisalih.',
  'product.photos.f15':
    'Sprememba velikosti slike (7 algoritmov prevzorčenja, vključno z xBR in EPX za pixel art, z DPI) in platna; obrezovanje po meri, razmerju, izboru ali zunaj okvirja z vodili, razkritje obrezanega in poravnava po črti.',
  'product.photos.f16':
    'Nedestruktivne plasti geometrije: Bézierjeva mreža ukrivljanja, eno- in dvoravninska perspektiva, sidrne točke in projekcija v živo za neposredno urejanje poševnih površin ali 360° fotografij.',
  'product.photos.f17':
    '25 parametričnih vektorskih oblik z urejljivimi merami, žive kode QR, enobarvna in prelivna polnila ter poteze, črtkane črte, zaključki, puščice, profili pritiska in besedilni bloki.',
  'product.photos.f18':
    'Orodje Pero in urejanje Bézierjevih vozlišč (ostra, gladka in samodejna), plus nedestruktivne sestavljene oblike in Boolove operacije (seštevanje, odštevanje, presek, izključitev, delitev in združitev).',
  'product.photos.f19':
    'Ravnila (z dejanskim merilom), vodila, stolpci, robovi, običajne in izometrične mreže, univerzalno pripenjanje, merjenje razdalje/kota/površine, podatki kazalca, vzorčevalniki barv in živi prikazi (histogram, valovna oblika, parada, vektorskop, spektralna gostota).',
  'product.photos.f20':
    'Gladka povečava, pomik in sukanje platna z lupo, navigatorjem, shranjenimi pogledi, drugim pogledom, mrežo slikovnih pik in deljeno zaveso prej/potem ter razvejano drevo zgodovine (izbirno shranjeno s fotografijo) in posnetki.',
  'product.rooms.f1':
    'Javni in zasebni kanali v kategorijah, neposredna sporočila, skupine in pogovori med organizacijami prek globalnega @uporabniškega imena.',
  'product.rooms.f2':
    'Sporočila s šifriranjem od konca do konca v napravah prek Matrix, samodejno odklenjena s Sytue ID, s samodejno obnovitvijo ključev in branjem brez povezave ob ponovnem povezovanju.',
  'product.rooms.f3':
    'Niti, odzivi, citati, omembe, pripeta in shranjena sporočila, shranjeni odgovori, osnutki, opomniki, večkratna izbira in razveljavitev brisanja.',
  'product.rooms.f4':
    'Oblikovanje z vrstico »Aa« in bližnjicami: krepko, ležeče, koda, citati, seznami, povezave na #kanale in spletni naslovi.',
  'product.rooms.f5':
    'Priloge, slike s povečavo, GIF-i in lastni čustvenčki; delite datoteke iz Drive ali shranite šifrirane priloge neposredno v Drive.',
  'product.rooms.f6':
    'Glasovna sporočila, načrtovano pošiljanje, prednost, potrdilo o branju, »videli« in strnljiva dolga sporočila.',
  'product.rooms.f7': 'Ukazi s poševnico »/« in kartice: ankete in dodeljiva opravila.',
  'product.rooms.f8':
    'Videoklici v kanalu: kamera, zaslon, dvignjena roka, klepet, snemanje, pritisk za govor, opozorilo ob utišanem mikrofonu, bližnjice in trajanje klica.',
  'product.rooms.f9':
    'Načrtovani sestanki, povezave za povabilo in zunanje povezave (vključno s povezavami Google Meet).',
  'product.rooms.f10': 'Roboti, spletni kavlji in integracije z drugimi orodji.',
  'product.rooms.f11':
    'Kartice oseb (stanje, e-pošta, krajevni čas, sporočilo, klic), prisotnost, stanje po meri, obvestila po kanalih, skriti predogledi in nastavitve zvoka po napravah.',
  'product.rooms.f12':
    'Filter kanalov z neprebranimi sporočili, namenski pogled Omemb in skok na poljuben datum.',
  'product.rooms.f13': 'Iskanje po zgodovini, tudi iz celotnega nabora.',
  'product.rooms.f14':
    'Realni čas prek WebSocket, s hitro ponovno povezavo in brez izgubljenih sporočil.',
  'product.rooms.f15':
    'Hiter preklop kanalov s Ctrl+G, označitev vsega kot prebranega in bližnjice na tipkovnici z »?«.',
  'product.rooms.f16':
    'Popolne izvorne aplikacije za računalnik in mobilne naprave s sistemskimi obvestili.',
  'product.cast.tagline':
    'Vaši videoposnetki in vaši prenosi v živo, na zahtevo in v realnem času, ne da bi zapustili Evropo.',
  'product.cast.standard':
    'Predvajanje HLS v brskalniku; vhod RTMP iz katerega koli programa za oddajanje',
  'product.cast.p1':
    'Naložite videoposnetek, izberite kakovosti prekodiranja in ga pretvorite v 8 formatov.',
  'product.cast.p2':
    'Oddajajte v živo iz programa, brskalnika ali aplikacije — ali snemajte in obrezujte brez povezave.',
  'product.cast.p3': 'Štiri ravni vidnosti: javno, skrito, organizacija ali določene osebe.',
  'product.cast.p4': 'Poglavja, podnapisi, opombe s časom, klepet v živo in moderirani komentarji.',
  'product.cast.f1':
    'Naložite videoposnetke do 8 GiB s čakalno vrsto in napredkom, izbiro kakovosti prekodiranja in oceno prostora, pri čemer se izvirnik ohrani.',
  'product.cast.f2':
    'Prenesite izvirnik ali pretvorite videoposnetke v MP4, WebM, MOV, MKV, GIF, MP3, M4A ali Opus.',
  'product.cast.f3':
    'Prilagodljivo predvajanje s pomnjenjem kakovosti, glasnosti in hitrosti (0,5× do 2×), slika v sliki, kinematografski način, časovnik izklopa in lastni podnapisi.',
  'product.cast.f4':
    'Poglavja na časovni vrstici, klikljive časovne oznake, koračno predvajanje po sličicah, ponavljanje odseka, shranjevanje/kopiranje sličice in deljenje od določenega trenutka.',
  'product.cast.f5':
    'Prenos v živo iz programa za oddajanje prek RTMP, z osebnim ključem prenosa, ki ga lahko kadar koli zamenjate.',
  'product.cast.f6':
    'Oddajajte v živo iz brskalnika ali aplikacije z izbiro kamere/mikrofona in merilnikom ravni, ali snemajte brez oddajanja in obrežite pred objavo.',
  'product.cast.f7':
    'Skupna raba zaslona v podprtih brskalnikih, namiznih sistemih in Androidu; posnetki prenosov v živo samodejno postanejo videoposnetki na zahtevo.',
  'product.cast.f8': 'Javna naslovnica in kanal z možnostjo indeksiranja za vsako organizacijo.',
  'product.cast.f9':
    'Skrite povezave, videoposnetki samo za organizacijo ali dostop za določene osebe po @uporabniškem imenu.',
  'product.cast.f10':
    'Klepet v živo in komentarji v nitih s časovno oznako (z iskanjem in razvrščanjem), ki jih moderirata oseba, ki objavlja, in uprava organizacije.',
  'product.cast.f11':
    'Orodja osebne knjižnice: nadaljevanje gledanja, seznam »Ogled pozneje«, zasebne opombe s časom, urejevalnik poglavij in množično upravljanje videoposnetkov.',
  'product.cast.f12':
    'Prilagodljiv vdelani predvajalnik in oEmbed za javne in skrite videoposnetke.',
  'product.cast.f13': 'Prostor se šteje v vašo kvoto v Sytue Drive; vse v Evropski uniji.',
  'product.cast.f14':
    '»Naložite v Cast« iz Sytue Drive: kopija videoposnetka gre v Cast, datoteka pa ostane v Drive.',
  'product.pages.tagline':
    'Spletno mesto in spletna trgovina vašega podjetja, oblikovana v vizualnem urejevalniku in objavljena, ne da bi zapustila Evropo.',
  'product.pages.standard':
    'Statični, dostopni HTML in CSS brez piškotkov tretjih oseb; izvoz v Astro',
  'product.pages.p1':
    'Vizualni urejevalnik z okvirji, ki se sami prilagodijo računalniku, tabličnemu računalniku in telefonu.',
  'product.pages.p2':
    'Več kot 140 predlog po panogah, z resničnimi besedili in fotografijami v javni lasti.',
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
  'product.pages.f11':
    'Vdelajte žive tabele samo za branje neposredno iz Sytue Dashboards s preklicnimi žetoni povezave.',
  'product.bases.tagline':
    'Zunanji podatki, povezane tabele in interaktivna poročila, z dovoljenji in popolnim dnevnikom sprememb.',
  'product.bases.standard':
    'Odprti priključki SQL, CSV in JSON; shemo in povezave varuje sama zbirka podatkov',
  'product.bases.p1':
    'Interaktivna poročila na platnu 16:9: grafikoni, kartice, tabele, matrike, razčlenjevalniki in navzkrižni filtri.',
  'product.bases.p2':
    'Polnite tabele iz PostgreSQL, MySQL, MariaDB, SQL Server ali REST API, z ročnim ali načrtovanim osveževanjem.',
  'product.bases.p3':
    'Stranke, naročila ali zaloge v povezanih tabelah z izračunanimi polji, pogledi, obrazci in skripti.',
  'product.bases.p4':
    'Dovoljenja po vlogah, popolna sled sprememb in odprt izvoz — vaši podatki ostanejo v EU.',
  'product.bases.f1':
    'Tabele s tipiziranimi polji (besedilo, število, datum, potrditveno polje, ena/več izbir, priloga, ocena) in izračunanimi polji s formulami.',
  'product.bases.f2':
    'Povezave med tabelami: povežite naročilo s stranko in zbirka podatkov ne dovoli pretrgati povezave.',
  'product.bases.f3':
    'Večstranska interaktivna poročila na grafičnem platnu 16:9: stolpčni, palični, črtni, ploščinski, tortni, kolobarni in raztreseni grafikoni, kartice KPI, tabele, matrike, razčlenjevalniki in besedilo.',
  'product.bases.f4':
    'Strežniške agregacije nad celotno tabelo z navzkrižnim filtriranjem: kliknite poljuben stolpec ali izsek za filtriranje preostalega poročila.',
  'product.bases.f5':
    'Zunanji viri podatkov: polnite tabele samo za branje iz PostgreSQL, MySQL, MariaDB, SQL Server ali REST API, s predogledom in ročnim ali načrtovanim osveževanjem.',
  'product.bases.f6':
    'Shranjeni pogledi v mreži, tabli, galeriji in grafikonu, z razvrščanjem po več stolpcih, relativnimi filtri datumov, strnljivimi skupinami, barvami vrstic in povzetki stolpcev.',
  'product.bases.f7':
    'Javni obrazci z obveznimi polji za zbiranje zapisov in izolirani uporabniški skripti za avtomatizacijo dela v vaših tabelah.',
  'product.bases.f8':
    'Urejljiva mreža s tipkovnico, množičnimi dejanji nad vrsticami, kopiranjem/zapolnjevanjem obsegov celic, razveljavitvijo in ponovitvijo ter komentarji pri zapisih z odgovori.',
  'product.bases.f9':
    'Povezave samo za branje s preklicnimi žetoni za poizvedovanje po tabelah in pogledih neposredno iz Sytue Calcus in Sytue Webs.',
  'product.bases.f10':
    'Dovoljenja za zbirko in za tabelo: lastnik, urejevalec, komentator in bralec.',
  'product.bases.f11':
    'Predloge zbirk, podvajanje tabel, uvoz ali dodajanje CSV z ujemanjem stolpcev ter izvoz v CSV ali JSON.',
  'product.bases.f12':
    'Revizijska sled vsake spremembe: kdo, kateri zapis in polje, prej in potem.',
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
  'product.console.f9':
    'Urejevalnik dokumentov, kanali Rooms, pravila Rooms med organizacijami in pravilniki za zunanje zahteve za podpis.',
  'product.console.f10':
    'Upravljanje: pravna zadržanja, oznake občutljivosti, evidence zasebnosti GDPR in DSR, moderiranje vsebine in pravilnik o geslih.',
  'product.console.f11': 'Upravljanje dostopa po modulih Sytue ERP v celotni organizaciji.',
  'product.console.f12':
    'Revizijski dnevnik z izvozom CSV in posredovanjem v vaš SIEM; dnevniki storitev.',
  'product.console.f13':
    'Lastna domena in blagovna znamka: logotip organizacije, poudarna barva in e-poštna domena.',
  'product.console.f14':
    'Pregled dejanskega dostopa, postopki odhoda oseb in množična orodja za račune.',
  'product.id.f1':
    'Enotna prijava (OpenID Connect in OAuth 2.0 s PKCE) za nabor in vaše aplikacije.',
  'product.id.f2':
    'Prijava odklene postkvantni šifrirani trezor v Drive, Mail, Photos, Notepads in Rooms — vaš ključ nikoli ne zapusti naprave v nešifrirani obliki.',
  'product.id.f3': 'Ključi za dostop (WebAuthn) in TOTP MFA s kodami za obnovitev.',
  'product.id.f4':
    'Prijava z e-pošto, globalnim @uporabniškim imenom ali potrjenim mobilnim telefonom ter sprememba osebnega naslova ob ohranitvi starega kot rezerviranega vzdevka.',
  'product.id.f5': 'Gesla za aplikacije za IMAP in odjemalce, ki ne podpirajo OIDC.',
  'product.id.f6': 'Seje in naprave: prekličite eno ali vse druge.',
  'product.id.f7': 'Federacija SAML z vašim IdP in Sytue kot SAML IdP za druge aplikacije.',
  'product.id.f8': 'Dodeljevanje dostopa prek SCIM iz vašega imenika.',
  'product.id.f9': 'Povabila, preverjanje e-pošte in SMS ter obnovitev gesla.',
  'product.id.f10': 'Profil za iPhone in Mac (.mobileconfig) z enim dotikom.',
  'product.id.f11': 'Pravilniki o geslih in pravila dostopa, ki jih določi organizacija.',
  'product.id.f12':
    'Samopostrežni izvoz podatkov GDPR, brisanje računa s 30-dnevnim rokom za razveljavitev, dinamična registracija odjemalcev (DCR) in standardno odkrivanje.',
  'product.erp.f1':
    'Štiriindvajset modulov in šestintrideset modelov v eni storitvi in eni zbirki podatkov.',
  'product.erp.f2':
    'Katalog modelov so podatki: vsak modul navede svoja polja, stanja in stolpce seznama.',
  'product.erp.f3':
    'Nov modul je ena datoteka JSON — brez DDL, brez selitve in brez zaklepanja tabel.',
  'product.erp.f4':
    'En API za vseh šestintrideset modelov in en vmesnik s shranjenimi pogledi, tablami Kanban, koledarskim pogledom in stolpci po meri.',
  'product.erp.f5':
    'Dvostavno knjigovodstvo z zneski v celih centih; niti ena številka s plavajočo vejico.',
  'product.erp.f6':
    'Ravnovesje preveri zbirka podatkov ob potrditvi transakcije, ne koda aplikacije.',
  'product.erp.f7':
    'Zaključene postavke so nespremenljive: ni jih mogoče urejati, brisati ali jim dodajati vrstic, z zaključkom obračunskega obdobja.',
  'product.erp.f8':
    'En dokument, ena postavka: ponovni poskus ali dva odprta zavihka ne moreta podvojiti prihodkov.',
  'product.erp.f9':
    'Špansko in evropsko fakturiranje: nespremenljivo veriženje VERI*FACTU, e-računi Facturae in UBL, dobropisi, ustvarjanje PDF in pošiljanje po e-pošti.',
  'product.erp.f10':
    'Terjatve, obveznosti in poročila: starostna struktura, množični opomini za plačilo, napoved denarnega toka, bančni uvoz Norma 43, glavna knjiga, bruto bilanca, izkaz poslovnega izida in bilanca stanja.',
  'product.erp.f11':
    'Vgrajeno prodajno mesto (POS): katalog, košarica, bralnik črtnih kod, plačilo z gotovino in kartico, odložene prodaje in zaključek blagajne s popisom.',
  'product.erp.f12':
    'Dovoljenja po modulih in dejanjih, poteki odobritev, zunanji priključki (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards in izbirni Sytue AI s potrditvijo.',
  'product.erp.f13':
    'Skupni nazivi obstajajo v vseh 26 jezikih, neprevedeno polje pa prepreči zagon storitve.',
  'product.erp.f14':
    'Seznami na podlagi indeksov: prva stran dvajset tisoč vrstic je vrnjena v manj kot milisekundi.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Prenosi — Sytue One za računalnik in mobilne naprave',
  'meta.downloads.description':
    'Izvorne aplikacije Sytue One za macOS, Windows, Linux, iOS in Android. Celoten nabor v vaši napravi, z integracijami vsakega sistema.',
  'downloads.overline': 'Aplikacije',
  'downloads.h1': 'Sytue One v vaši napravi',
  'downloads.intro':
    'Prave aplikacije za računalnik in mobilne naprave: namestijo se, delujejo 100 % brez povezave in brez računa (povezava s Sytue je izbirna, z vodenim prenosom lokalnih podatkov), obveščajo prek vašega sistema in odpirajo datoteke neposredno z vaše naprave.',
  'downloads.desktop.title': 'Računalnik',
  'downloads.desktop.body':
    'Izvorne aplikacije, ki svoj vmesnik rišejo neposredno z grafično kartico — brez vgrajenega brskalnika, s hitrim zagonom, podpisanimi samodejnimi posodobitvami, interaktivnimi sistemskimi pripomočki in popolno uporabo brez povezave.',
  'downloads.apps.title': 'Samo tisto, kar potrebujete',
  'downloads.apps.body':
    'Sytue One pokrije celoten delovni dan. Če želite samo disk, je Sytue Drive mogoče namestiti posebej.',
  'downloads.includes': 'Vključuje:',
  'downloads.mobile.title': 'Mobilne naprave',
  'downloads.mobile.body':
    'Izvorne aplikacije za iOS in Android z načinom brez povezave, interaktivnimi pripomočki začetnega zaslona, sistemskimi obvestili, podporo za Apple Pencil in S Pen ter prilagodljivo postavitvijo za tablice in zložljive naprave.',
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

  // --- Pie ----------------------------------------------------------------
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

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Strani ni mogoče najti — Sytue One',
  'notFound.overline': 'Napaka 404',
  'notFound.title': 'Te strani ni bilo mogoče najti',
  'notFound.body':
    'Povezava se je morda spremenila. Vrnite se na začetno stran ali raziščite nabor.',
  'notFound.home': 'Nazaj na začetek',

  // --- Legal: privacidad ---------------------------------------------------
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

  // --- Legal: términos -----------------------------------------------------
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

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suveren evropski nabor za produktivnost. Identiteta, e-pošta, datoteke, dokumenti, koledar, klepet, videoklici in PaaS, 100 % v EU.',
  'seo.org.slogan': 'Vaša produktivnost, suverena in evropska.',
  'seo.website.alternateName': 'Sytue One — Evropski pisarniški paket',
  'seo.office.appName': 'Sytue One — Evropski pisarniški paket',
  'seo.software.description':
    'Suveren evropski nabor za produktivnost: e-pošta (JMAP), datoteke (WebDAV), skupni dokumenti, koledar (CalDAV), stiki (CardDAV), klepet, videoklici in PaaS. SSO s Sytue ID.',
  'seo.software.keywords':
    'evropski office, evropski pisarniški paket, urejevalnik besedil, preglednice, predstavitve, urejevalnik PDF, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Enotna prijava (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-pošta, datoteke, dokumenti, koledar, stiki, klepet in videoklici',
  'seo.software.f3': 'Platforma za uvajanje in upravljane podatke',
  'seo.software.f4': 'Podatki 100 % v EU (Scaleway)',
  'seo.offer.description': 'Brezplačni preizkus, brez kartice.',
  'seo.downloads.description':
    'Izvorne aplikacije nabora Sytue One za računalnik (macOS, Windows, Linux) in mobilne naprave (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Brezplačno',
  'home.pricing.personal.freeStorage': '5 GB za eno osebo',
  'home.pricing.personal.freeBody':
    'E-pošta, datoteke, fotografije, dokumenti, koledar, stiki, zapiski in sobe. Brez kartice in brez časovne omejitve.',
  'home.pricing.personal.note':
    'Vaša organizacija je vaš e-poštni naslov: brez upravljanja organizacije, ERP ali Dashboards, vse drugo pa vključeno, tudi Sytue Admin za vaše integracije in selitve.',
  'home.pricing.personal.cta': 'Ustvari brezplačen račun',
  'grid.orgOnly': 'Samo za organizacije',
  'grid.enDesarrollo': 'V razvoju',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na uporabnika',
  'home.pricing.paidBody':
    'Za organizacije in tudi za posameznika. Celoten nabor, s Sytue ERP, Sytue Dashboards in Sytue Admin za vodenje vaše organizacije.',
  'home.pricing.thirdParty':
    'Vsak paket omogoča povezavo lastne shrambe: Google Drive, Microsoft OneDrive, zbirnik S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), strežnik WebDAV, kot sta Nextcloud ali Internxt, ali vaš NAS v lastnih prostorih — brez odprtih vrat, prek tunela Sytue. Varnostne kopije in obnovitev podatkov v povezanih shrambah so odgovornost stranke (vas), Sytue® pa je oproščen vsakršne odgovornosti za izgubo podatkov v shrambah, povezanih s Sytue®.',
  'home.pricing.soon': 'Kmalu',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na uporabnika',
  'home.pricing.enterprise.support': 'S podporo Premium.',
  'home.pricing.education': 'Izobraževalne ustanove: 50 % popusta za Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Evropski pisarniški paket',
  'home.office.title': 'Evropski pisarniški paket, napisan od začetka',
  'home.office.body':
    'Docus, Calcus, Diapos in CertiPDF poganja lasten pisarniški pogon Sytue — brez tujih pogonov — z neposredno podporo za DOCX, XLSX, PPTX, ODF in PDF v brskalniku ter domorodnih namiznih aplikacijah.',
  'home.office.cta': 'Raziščite evropski pisarniški paket Sytue',
  'productPage.officeSuite.title': 'Del evropskega pisarniškega paketa Sytue',
  'productPage.officeSuite.body':
    'Dokumenti, preglednice, predstavitve in PDF-ji delijo isti evropski pogon, shrambo Drive in sprotno skupno urejanje.',
  'productPage.officeSuite.link': 'Ogled celotnega evropskega pisarniškega paketa',
  'meta.office.title': 'Evropski pisarniški paket — Sytue One (100 % v EU)',
  'meta.office.description':
    'Sytue One je suveren evropski pisarniški paket v EU: dokumenti, preglednice, predstavitve, PDF, pošta in Drive. Združljiv z Wordom, Excelom, PowerPointom in ODF.',
  'office.overline': 'Evropski pisarniški paket',
  'office.h1': 'Evropski pisarniški paket, zgrajen iz nič v EU',
  'office.intro':
    'Dokumenti, preglednice, predstavitve in PDF v enem suverenem evropskem pisarniškem paketu, povezanem z e-pošto, datotekami v oblaku, koledarjem in videoklici. Odpirajte in shranjujte datoteke Word, Excel, PowerPoint in OpenDocument v brskalniku ali domorodnih aplikacijah.',
  'office.note':
    'Brezplačen osebni paket (5 GB, brez kartice). Lasten pogon. 100 % infrastruktura EU.',
  'office.apps.title': 'Štirje pisarniški urejevalniki in celotno delovno okolje',
  'office.apps.subtitle':
    'Vsak urejevalnik je Sytue napisal od začetka in samodejno shranjuje v evropski Drive z zgodovino različic ter sprotnim urejanjem.',
  'office.apps.docs.summary':
    'Urejevalnik besedil s slogi, tabelami, sklici, spajanjem pošte, sledenjem spremembam ter izvozom v DOCX, ODT in PDF.',
  'office.apps.sheets.summary':
    'Preglednice s formulami, vrtilnimi tabelami, grafikoni, reševalnikom, makri in polno združljivostjo z XLSX, ODS in PDF.',
  'office.apps.slides.summary':
    'Predstavitve s temami organizacije, SmartArt, pogledom govorca ter izvozom v PPTX, ODP in PDF.',
  'office.apps.pdf.summary':
    'Domorodni pregledovalnik in urejevalnik PDF: opombe, obrazci, podpisi, trajno zakrivanje in urejanje strani.',
  'office.connected.title': 'Preostanek pisarne, vgrajen že na začetku',
  'office.compat.title': 'Odprti zapisi in resnična pisarniška združljivost',
  'office.compat.subtitle':
    'Delajte brez zapletov z datotekami Microsoft Office in OpenDocument, ne da bi se odrekli evropski podatkovni suverenosti ali odprtim standardom.',
  'office.compat.colApp': 'Aplikacija',
  'office.compat.colRole': 'Pisarniška vloga',
  'office.compat.colFormats': 'Združljivi zapisi in standardi',
  'office.compat.docsRole': 'Besedilni dokumenti',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Preglednice',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Predstavitve',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Dokumenti PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), obrazci, opombe, podpisi, zakrivanje',
  'office.compat.suiteRole': 'E-pošta, datoteke, koledar in stiki',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — selitev iz Microsoft 365 in Google Workspace',
  'office.pillars.title': 'Zakaj Sytue kot evropski pisarniški paket',
  'office.pillars.engine.title': 'Lasten evropski pisarniški pogon',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos in CertiPDF so izvirna programska oprema, ki jo je v EU iz nič razvila družba Sytue Projects, S.L. — brez preoblačenja tujih pogonov.',
  'office.pillars.eu.title': '100 % gostovano v Evropski uniji',
  'office.pillars.eu.body':
    'Vsi podatki ostajajo v evropskih regijah Scaleway (Pariz in Amsterdam) ter naši lokalni coni v Madridu skladno z GDPR, brez podobdelovalcev zunaj EGP in brez oglasnih profilov.',
  'office.pillars.native.title': 'Splet in prave domorodne aplikacije',
  'office.pillars.native.body':
    'Delajte v katerem koli brskalniku ali namestite domorodne namizne aplikacije za Windows, macOS, Ubuntu in Linux ter mobilne za iOS in Android.',
  'office.pillars.migration.title': 'Vodena selitev in lastna shramba',
  'office.pillars.migration.body':
    'Prenesite pošto, datoteke, koledarje in stike iz Microsoft 365 ali Google Workspace, ali povežite Google Drive, Microsoft OneDrive, Nextcloud, S3 ali lokalni NAS.',
  'office.faq.title': 'Pogosta vprašanja o evropskem pisarniškem paketu Sytue',
  'office.faq.q1': 'Kaj vključuje evropski pisarniški paket Sytue One?',
  'office.faq.a1':
    'Sytue One združuje štiri lastne urejevalnike — Sytue Docus, Sytue Calcus, Sytue Diapos in Sytue CertiPDF — skupaj s Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms in Sytue ID pod eno prijavo.',
  'office.faq.q2': 'Ali je združljiv z Microsoft Office (Word, Excel, PowerPoint) in OpenDocument?',
  'office.faq.a2':
    'Da. Docus, Calcus in Diapos odpirajo, urejajo in izvažajo zapise Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) ter PDF. CertiPDF izvorno podpira standard PDF ISO 32000.',
  'office.faq.q3': 'Ali je ta evropski pisarniški paket brezplačen ali koliko stane?',
  'office.faq.a3':
    'Na voljo je trajno brezplačen paket za eno osebo s 5 GB shrambe, brez kartice in brez časovne omejitve. Za organizacije stane Pro 5 € na osebo mesečno (200 GB, 50 % popust za izobraževanje), Enterprise pa 25 € (1 TB), brez DDV.',
  'office.faq.q4': 'V čem se pisarniški pogon Sytue razlikuje od drugih evropskih paketov?',
  'office.faq.a4':
    'Sytue ne prepakira in ne razceplja tujih pisarniških pogonov. Vsak urejevalnik — Docus, Calcus, Diapos in CertiPDF — ter vsaka storitev sta izvirna evropska programska oprema na odprtih protokolih.',
  'office.faq.q5': 'Kje so shranjeni dokumenti in kako se spoštuje GDPR?',
  'office.faq.a5':
    'Celotna upravljana infrastruktura deluje izključno v EU: regiji Scaleway v Parizu (fr-par) in Amsterdamu (nl-ams) ter lastna cona v Madridu. Podatki so šifrirani med prenosom (TLS 1.3) in v mirovanju ter se nikoli ne prodajajo ali uporabljajo za oglaševanje ali učenje UI.',
  'office.faq.q6':
    'Ali deluje v brskalniku in kot namizna aplikacija v sistemih Windows, macOS in Linux?',
  'office.faq.a6':
    'Da. Celoten paket deluje v sodobnih brskalnikih s sprotnim skupnim urejanjem ter ponuja domorodne namestitvene pakete za Windows, macOS, Ubuntu/Debian in Linux ter aplikacije za iOS in Android.',
  'office.faq.q7': 'Kako lahko organizacija preide z Microsoft 365 ali Google Workspace?',
  'office.faq.a7':
    'Sytue Admin vključuje orodja za selitev pošte, datotek, koledarjev in stikov iz Microsoft 365 ali Google Workspace, vsak paket pa omogoča tudi povezavo z Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 ali lokalnim NAS-om.',
};
