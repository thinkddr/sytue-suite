/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hr: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Preskoči na sadržaj',
  'nav.office': 'Uredski paket',
  'nav.breadcrumb': 'Putanja navigacije',
  'nav.products': 'Proizvodi',
  'nav.sovereignty': 'Suverenost',
  'nav.standards': 'Otvoreni standardi',
  'nav.pricing': 'Cijene',
  'footer.office': 'Europski uredski paket',
  'footer.pricing': 'Cijene',
  'home.pricing.title': 'Tri plana, cijeli paket',
  'home.pricing.body':
    'Isti proizvodi u sva tri: mijenja se samo prostor za pohranu po korisniku. Bez okrnjenih izdanja.',
  'home.pricing.tax': 'bez PDV-a',
  'home.pricing.per': '/Korisnik/Mjesec',
  'home.pricing.cta': 'Obratite se prodaji',
  'home.pricing.commitment.title': 'Obveza za cijeli život',
  'home.pricing.commitment.body':
    'Cijena po korisniku raste za 0,50 € svake četiri godine i ništa više: doživotno. Znate to od dana pridruživanja i to se ne mijenja.',
  'home.pricing.included.title': 'Jedno jedino izdanje',
  'home.pricing.included.body':
    'Bez planova po značajkama, bez razina, bez okrnjenih izdanja: cijeli paket uključen je u cijenu po korisniku, s istim značajkama za sve.',
  'home.pricing.metered.title': 'Što se naplaćuje zasebno',
  'home.pricing.metered.body': 'Dodatni prostor za pohranu: prema potrošnji ili u blokovima.',
  'home.pricing.storage.title': 'Pohrana je zajednička',
  'home.pricing.storage.body':
    'Kvota svake osobe pribraja se kvoti organizacije: ono što jedna osoba ne iskoristi, dostupno je ostatku organizacije. Kvota po korisniku može se prilagoditi unutar organizacije.',
  'home.pricing.more': 'Cijene u detalje, s kalkulatorom',
  'meta.pricing.title': 'Cijene — Sytue One',
  'meta.pricing.description':
    'Tri plana s cijelim paketom, s cijenom po korisniku i mjesecu. Izračunajte koliko Sytue One stoji vašu organizaciju.',
  'pricing.calc.title': 'Koliko bi to koštalo?',
  'pricing.calc.body': 'Odaberite plan i koliko će ga osoba koristiti.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Broj korisnika',
  'pricing.calc.seatsHelp': 'Jedan korisnik za svaku osobu s vlastitim računom.',
  'pricing.calc.education': 'Obrazovna ustanova',
  'pricing.calc.perUser': 'Po korisniku mjesečno',
  'pricing.calc.total': 'Ukupno mjesečno',
  'nav.downloads': 'Preuzimanja',
  'nav.aria': 'Navigacija web-mjesta',
  'nav.ariaMobile': 'Mobilna navigacija',
  'nav.home': 'Sytue One — Početna',
  'nav.openMenu': 'Otvori izbornik',
  'nav.closeMenu': 'Zatvori izbornik',
  'theme.toLight': 'Prebaci na svijetli način',
  'theme.toDark': 'Prebaci na tamni način',
  'lang.label': 'Jezik',
  'cta.start': 'Započnite besplatno',
  'cta.signIn': 'Prijava',
  'cta.seeSuite': 'Pogledajte paket',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suvereni europski paket za produktivnost',
  'meta.home.description':
    'Sytue One: suvereni europski paket za produktivnost. Identitet, e-pošta, datoteke, dokumenti, kalendar i chat, 100 % u EU-u i izgrađeni na otvorenim standardima.',
  'home.hero.lead': 'Vaša produktivnost,',
  'home.hero.accent': 'suverena i europska',
  'home.hero.subtitle':
    'E-pošta, datoteke, dokumenti, kalendar, chat i videopozivi — objedinjeni u jednu aplikaciju i u potpunosti smješteni u EU-u.',
  'home.hero.note': 'Bez kartice. Podaci u Scalewayu (EU). Potpomognuta migracija.',
  'home.privacy.title': 'Vaš rad pripada vama. I vaša privatnost.',
  'home.privacy.body':
    'Ne prodajemo vaše podatke niti ih upotrebljavamo za izradu oglašivačkih profila.',
  'home.privacy.anonymity':
    'Sytue Analytics štiti vašu privatnost objedinjenom statistikom, bez kolačića za praćenje i s pseudonimnim identifikatorima posjetitelja koji se svakodnevno mijenjaju i odvojeni su za svaku stranicu.',
  'home.privacy.account':
    'Za upotrebu paketa potrebni su podaci o računu i zapisi pristupa kako bismo mogli pružati uslugu i održavati je sigurnom.',
  'home.privacy.link': 'Kako štitimo vašu privatnost',
  'home.stats.aria': 'Europska prisutnost',
  'home.stats.regions': 'Regije EU-a (fr-par · nl-ams · vlastita zona u Madridu)',
  'home.stats.apps': 'Aplikacije iza jednog identiteta',
  'home.stats.standards': 'Otvoreni standardi: OIDC, JMAP, CalDAV, CardDAV i WebDAV',
  'home.products.title': 'Jedan paket, jedno iskustvo',
  'home.products.subtitle':
    'Svi proizvodi dijele isti dizajn, identitet i okvir. Izgledaju i ponašaju se kao jedna aplikacija.',
  'home.integration.title': 'Integracija kakva paketu i priliči',
  'home.integration.subtitle':
    'Jedna registracija otvara sve. Automatska dodjela pristupa (SCIM) iz Sytue ID-a.',
  'home.integration.sso.title': 'Jedinstvena prijava',
  'home.integration.sso.body': 'Jedan identitet (Sytue ID) za cijeli paket. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Zajednički okvir',
  'home.integration.shell.body':
    'Gornja traka, izmjenjivač aplikacija, pretraživanje i globalne obavijesti u svakom proizvodu.',
  'home.integration.cross.title': 'Radnje među aplikacijama',
  'home.integration.cross.body':
    'Priložite iz Drivea u Mailu, pretvorite e-poruku u događaj u Calendaru i podijelite ga u Roomsu bez prekidanja rada.',
  'home.sovereignty.title': 'Suverenost u pravom smislu',
  'home.sovereignty.body':
    'Ovo nije marketinško obećanje, nego arhitektura. Infrastruktura radi samo u europskim regijama, a sve je izgrađeno na otvorenim protokolima koji se mogu revidirati, bez stražnjih vrata.',
  'home.sovereignty.link': 'Zašto otvoreni standardi',
  'home.sovereignty.eu.title': '100 % u EU-u',
  'home.sovereignty.eu.body':
    'Cijela infrastruktura u EU-u: Scaleway (fr-par / nl-ams) i vlastita zona u Madridu. Bez američkih pružatelja za osobne podatke.',
  'home.sovereignty.gdpr.title': 'Usklađenost s GDPR-om',
  'home.sovereignty.gdpr.body':
    'Ugovor o obradi, evidencija obrade, postupak za zahtjeve ispitanika i rokovi čuvanja. Šifrirano u prijenosu (TLS 1.3), u mirovanju i uz neobavezni sveobuhvatno šifrirani postkvantni trezor.',
  'home.sovereignty.lockin.title': 'Bez vezivanja uz dobavljača',
  'home.sovereignty.lockin.body':
    'Izgrađeno na otvorenim standardima: OIDC, JMAP, CalDAV, CardDAV i WebDAV. Vaši podaci ostaju prenosivi.',
  'home.standards.overline': 'Izvorni rad tvrtke Sytue',
  'home.standards.title': 'Izgrađeno na otvorenim standardima',
  'home.standards.body':
    'Svaki Sytue proizvod izvorni je rad, napisan u Go-u i Astro + Preactu na otvorenim protokolima (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Bez tuđih pogona: vaši su podaci prenosivi, a vaš paket suveren.',
  'home.cta.title': 'Preuzmite ponovno kontrolu nad svojim radom',
  'home.cta.body':
    'Započnite sa svojom organizacijom već danas. Potpomognuta migracija s Google Workspacea ili Microsofta 365.',
  'home.cta.primary': 'Stvori organizaciju',
  'home.cta.secondary': 'Obratite se prodaji',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Saznajte više',
  'product.mail.blurb': 'Privatna, europska e-pošta preko JMAP-a — bez praćenja i bez oglasa.',
  'product.drive.blurb': 'Datoteke i suradnja pod vašim vlastitim brendom.',
  'product.docs.blurb': 'Zajednički dokumenti sa stilovima, crtežima, referencama i izvozom u PDF.',
  'product.calendar.blurb': 'Kalendar CalDAV povezan s ostatkom paketa.',
  'product.contacts.blurb': 'Kontakti CardDAV, dijeljeni u cijeloj vašoj organizaciji.',
  'product.notes.blurb':
    'Bilježnice, dnevnik, zadaci i crtanje olovkom — šifrirano i bez interneta.',
  'product.photos.blurb':
    'Galerija fotografija i nedestruktivni uređivač sa slojevima i vektorima.',
  'product.rooms.blurb': 'Šifrirani kanali, poruke i timski videopozivi na jednom mjestu.',
  'product.cast.blurb':
    'Video na zahtjev i prijenos uživo: prenesite, emitirajte i dijelite, u EU-u.',
  'product.pages.blurb':
    'Web-stranice i web-trgovine za vaše poslovanje, oblikovane po vašoj mjeri i objavljene u EU-u.',
  'product.bases.blurb': 'Interaktivna izvješća, vanjski podaci i zajedničke tablice, u EU-u.',
  'product.cloud.blurb': 'Platforma za implementaciju i upravljane podatke u EU-u.',
  'product.id.blurb': 'Jedan identitet (SSO + MFA) uz Sytue ID.',
  'product.one.blurb':
    'Naslovnica paketa: aplikacije, brze radnje, nedavna aktivnost i obavijesti.',
  'product.sheets.blurb':
    'Proračunske tablice s formulama, vanjskim podacima i grafikonima koje uređuje više ljudi.',
  'product.slides.blurb': 'Prezentacije s vašim brendom, temama i prikazom za izlagača.',
  'product.pdf.blurb': 'Čitajte, bilježite, potpisujte i slažite PDF-ove, a da ne napuste Europu.',
  'product.console.blurb': 'Administracija organizacije: ljudi, pristup, usklađenost i revizija.',
  'product.erp.blurb':
    'Dvadeset i četiri modula i dvojno knjigovodstvo koje baza podataka ne dopušta izbaciti iz ravnoteže.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Cijeli paket',
  'productPage.features': 'Sve što {name} može',
  'productPage.featuresPlanned': 'Što će {name} moći',
  'productPage.builtOn': 'Izgrađeno na {standard}',
  'productPage.fromScratch':
    'Uređivač za Docus, Calcus, Diapos i CertiPDF napisan je od nule: vlastiti Sytueov pogon, a ne integracija treće strane.',
  'productPage.shot': 'Glavni zaslon {name}, točno onako kako izgleda nakon prijave.',
  'productPage.shotFeatures': '{name} na djelu, sa značajkama na zaslonu.',
  'productPage.open': 'Otvori {name}',
  'productPage.enDesarrollo': 'Ovaj je proizvod u razvoju: još nije dostupan.',
  'productPage.included':
    'Uključeno u Sytue One: jedan identitet (Sytue ID) i jedna registracija daju pristup svim proizvodima. Podaci 100 % u EU-u (Scaleway) i prenosivi zahvaljujući otvorenim standardima.',
  'product.mail.tagline': 'Privatna, europska e-pošta bez praćenja i bez oglasa.',
  'product.mail.standard': 'JMAP (otvoreni standard)',
  'product.mail.p1':
    'Brza ulazna pošta s nitima, oznakama, filtrima, odgodom i spremljenim pretraživanjima.',
  'product.mail.p2': 'Povežite vanjske račune (Gmail, Outlook, Yahoo, iCloud, IMAP i POP3).',
  'product.mail.p3':
    'Neobavezni postkvantni šifrirani trezor, privici iz Drivea i veze s Calendarom.',
  'product.mail.p4':
    'Šifrirano u prijenosu (TLS 1.3). Infrastruktura Sytuea nalazi se u EU-u. Lokacija vanjskih usluga ovisi o njihovu pružatelju.',
  'product.drive.tagline': 'Vaše datoteke i suradnja pod brendom vaše organizacije.',
  'product.drive.standard': 'WebDAV (otvoreni standard)',
  'product.drive.p1':
    'Prijenos, organizacija i dijeljenje uz kontrolirane poveznice (dopuštenja i istek).',
  'product.drive.p2': 'Postkvantni šifrirani trezor na klijentu, otključan vašim Sytue ID-om.',
  'product.drive.p3': 'Povežite vanjsku pohranu: Google Drive, OneDrive, S3, WebDAV ili svoj NAS.',
  'product.drive.p4':
    'Pohrana na S3 u europskim regijama, s ugrađenim preglednicima i PDF alatima.',
  'product.docs.tagline':
    'Dokumenti sa zajedničkim uređivanjem u stvarnom vremenu, potpunim prijelomom i otvorenim formatima.',
  'product.docs.standard': 'Formati ODF/OOXML i zajedničko uređivanje u stvarnom vremenu',
  'product.docs.p1': 'Pišite zajedno, uz prisutnost uživo, komentare u nitima i praćenje promjena.',
  'product.docs.p2': 'Vlastiti stilovi, odjeljci stranica, jednadžbe, crteži i reference.',
  'product.docs.p3': 'Predlošci organizacije, teme brenda i pristupačni izvoz u PDF/UA-1.',
  'product.docs.p4': 'Otvarajte datoteke Word i OpenDocument; sve se sprema u vaš europski Drive.',
  'product.calendar.tagline': 'Vaš kalendar, povezan s ostatkom paketa.',
  'product.calendar.standard': 'CalDAV (otvoreni standard)',
  'product.calendar.p1':
    'Prikazi dana, više dana po izboru, tjedna, mjeseca i rasporeda s drugom vremenskom zonom.',
  'product.calendar.p2':
    'Ponavljajući događaji, upozorenja na preklapanja, dijeljena dostupnost i izvorni podsjetnici.',
  'product.calendar.p3': 'Stvarajte događaje izravno iz e-poruke u Mailu ili iz bilješke.',
  'product.calendar.p4': 'Radi sa svakim klijentom CalDAV.',
  'product.contacts.tagline': 'Kontakti vaše organizacije, dijeljeni i prenosivi.',
  'product.contacts.standard': 'CardDAV (otvoreni standard)',
  'product.contacts.p1':
    'Zajednički adresar u cijeloj vašoj organizaciji, s nedavnim interakcijama.',
  'product.contacts.p2': 'Uvoz i izvoz u formatima vCard i CSV.',
  'product.contacts.p3': 'Spajanje duplikata bez gubitka podataka i otkrivanje nepotpunih kartica.',
  'product.contacts.p4': 'Radi sa svakim klijentom CardDAV.',
  'product.notes.tagline': 'Sve što želite sačuvati, na jednom mjestu i u vašim rukama.',
  'product.notes.standard': 'Vlastiti model na otvorenim standardima (vlastiti REST API)',
  'product.notes.p1':
    'Ugniježđene bilježnice, dnevnik, objedinjeni zadaci i slobodni, stupčasti ili popisni prikaz.',
  'product.notes.p2':
    'Blokovni uređivač, crtanje olovkom i poveznice na Drive, Docus, Calendar, Rooms i druge bilješke.',
  'product.notes.p3': 'Sveobuhvatno šifriranje: vaš ključ nikad ne napušta vaš uređaj.',
  'product.notes.p4':
    'Bilježenje bez interneta i potpuna kontrola nad time što ulazi u pretraživanje paketa.',
  'product.rooms.tagline': 'Kanali, poruke i timski videopozivi, objedinjeni.',
  'product.rooms.standard': 'Sveobuhvatno šifrirane poruke (Matrix) i pozivi WebRTC (LiveKit)',
  'product.rooms.p1':
    'Sveobuhvatno šifrirani kanali, izravne poruke i razgovori među organizacijama.',
  'product.rooms.p2': 'Videopozivi i glasovne poruke ugrađeni u svaki kanal.',
  'product.rooms.p3':
    'Spominjanja, podsjetnici, spremljeni odgovori i objedinjene obavijesti paketa.',
  'product.rooms.p4':
    'Pretraživa povijest, čitanje bez interneta i integracija s Driveom u cijelom Sytue Oneu.',
  'product.cloud.p4': 'Prilagođene domene s automatskim TLS-om.',
  'product.cloud.p3': 'Upravljana pohrana S3 i funkcije.',
  'product.cloud.p2': 'Baza podataka Postgres s automatskim REST API-jem.',
  'product.cloud.p1': 'Pretpregled za svaki PR i trenutačno vraćanje.',
  'product.cloud.standard': 'PaaS izvorno izgrađen za Kubernetes',
  'product.cloud.tagline': 'Vaš kod implementiran i podaci upravljani u Europskoj uniji.',
  'product.id.tagline': 'Jedan identitet za cijeli paket. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otvoreni standard)',
  'product.id.p1': 'Jedinstvena prijava u sve proizvode — otključava i šifrirani trezor.',
  'product.id.p2':
    'Pristupni ključevi (WebAuthn), TOTP MFA i prijava s potvrđenim brojem mobitela.',
  'product.id.p3': 'Automatska dodjela pristupa (SCIM) i federacija SAML iz vašeg imenika.',
  'product.id.p4': 'Profil, sesije, samoposlužni izvoz podataka i nadzor računa na jednom mjestu.',
  'product.one.tagline': 'Cijeli Sytue One na jedan klik, kroz ista vrata.',
  'product.one.standard': 'Jedna prijava (Sytue ID) za cijeli paket',
  'product.one.p1':
    'Prilagodljivi pokretač s vašim aplikacijama, brojem nepročitanih i povezanim alatima.',
  'product.one.p2': 'Pretraživanje cijelog paketa i paleta naredbi (⌘K) s filtrima i kalkulatorom.',
  'product.one.p3':
    'Današnji sastanci s izravnim pristupom, nepročitana pošta, svjetski satovi, kvota i nedavni rad.',
  'product.one.p4':
    'Izvorne aplikacije za računalo i mobitel koje rade i bez interneta i bez računa.',
  'product.sheets.tagline': 'Brojke koje imaju smisla, u tablici koja radi s vama.',
  'product.sheets.standard': 'Formati ODF/OOXML i zajedničko uređivanje u stvarnom vremenu',
  'product.sheets.p1':
    'Više od 850 formula, upravljanje nazivima, brza analiza i revizija formula.',
  'product.sheets.p2':
    'Uvezite i transformirajte vanjske podatke iz SQL baza, API-ja i Sytue Dashboardsa.',
  'product.sheets.p3':
    'Napredne zaokretne tablice, vremenske crte, rezači i više od 15 vrsta grafikona.',
  'product.sheets.p4': 'Izvoz u ODS, XLSX i PDF; otvaranje datoteka programa Excel.',
  'product.slides.tagline': 'Ispričajte priču; slajd prati tempo.',
  'product.slides.standard': 'Formati ODF/OOXML i zajedničko uređivanje u stvarnom vremenu',
  'product.slides.p1':
    'Vlastite teme, rasporedi i matrice slajdova s identitetom vaše organizacije.',
  'product.slides.p2':
    'Prikaz za izlagača s bilješkama, laserskim pokazivačem, olovkom uživo i emitiranjem preko Casta.',
  'product.slides.p3':
    '62 oblika, prilagođeno spajanje vektora, efekti, grafikoni, SmartArt i jednadžbe.',
  'product.slides.p4': 'Izvoz u ODP, PPTX i PDF; otvaranje datoteka programa PowerPoint.',
  'product.pdf.tagline': 'PDF od početka do kraja, u vašem pregledniku i izvornim aplikacijama.',
  'product.pdf.standard': 'PDF (ISO 32000) sa standardnim bilješkama, obrascima i potpisima eIDAS',
  'product.pdf.p1':
    'Čitajte ugodno, ističite, komentirajte, crtajte, mjerite i uspoređujte dokumente.',
  'product.pdf.p2':
    'Potpisujte vlastitim certifikatom, zatražite vanjske potpise i provjerite opoziv.',
  'product.pdf.p3':
    'Vizualni organizator stranica: spajanje, dijeljenje, preplitanje, knjižica, obrezivanje i vodeni žig.',
  'product.pdf.p4':
    'Obrasci, trajno zatamnjivanje, OCR, zaporke i potpuna podrška za trezor na uređaju.',
  'product.console.tagline': 'Upravljajte paketom s jednog zaslona.',
  'product.console.standard': 'SCIM, SAML i OpenID Connect (otvoreni standardi)',
  'product.console.p1':
    'Korisnici, statične i dinamične grupe, uloge i dopuštenja po modulu ERP-a.',
  'product.console.p2':
    'SSO s vašim pružateljem, dodjela pristupa SCIM i pravila vanjskog pristupa.',
  'product.console.p3':
    'Pravila uvjetnog pristupa, pouzdani uređaji i povlašteni pristup uz odobrenje.',
  'product.console.p4':
    'GDPR evidencije privatnosti, pravna zadržavanja i revizijski zapisnik za vaš SIEM.',
  'product.erp.tagline': 'Cijeli ERP, s katalogom modela kao datotekom podataka.',
  'product.erp.standard': 'Dvojno knjigovodstvo, katalog modela u JSON-u i jedan REST API',
  'product.erp.p1':
    'Dvadeset i četiri modula i trideset i šest modela: kontakti, prodaja, nabava, skladište, proizvodnja, fakturiranje, računovodstvo, projekti i ljudski resursi.',
  'product.erp.p2':
    'Ulančani VERI*FACTU, e-računi Facturae i UBL, bankarstvo Norma 43 i ugrađeni POS.',
  'product.erp.p3':
    'Novac se pohranjuje u cijelim centima, nikad u pomičnom zarezu, a ravnotežu jamči baza podataka.',
  'product.erp.p4':
    'Proknjižene stavke su nedodirljive: ispravljaju se novom stavkom, i to razlikuje glavnu knjigu od proračunske tablice.',
  'product.one.f1':
    'Prilagodljivi pokretač sa svim aplikacijama paketa (poredak, skrivanje, oznake nepročitanog) i alatima trećih strana koje poveže vaša organizacija.',
  'product.one.f2':
    'Brze radnje: napišite e-poruku, novi dokument, prijenos u Drive, stvorite događaj, kontakt, bilješku ili kanal.',
  'product.one.f3':
    'Naslovnica sa sastancima za pridruživanje, odbrojavanjem, rasporedom za sutra i ovaj tjedan, nepročitanom poštom, svjetskim satovima i zauzećem pohrane.',
  'product.one.f4':
    'Globalno pretraživanje i paleta naredbi (⌘K / Ctrl+K) s filtrima po aplikaciji i datumu, nedavnim pretraživanjima, naredbama portala i ugrađenim kalkulatorom.',
  'product.one.f5':
    'Nedavne aktivnosti u cijelom paketu uz prikvačivanje i uklanjanje, plus pretraživanje i filtriranje Aktivnosti.',
  'product.one.f6':
    'Centar za obavijesti zajednički za sve vaše organizacije, s pretraživanjem, grupiranjem duplikata, skupnim označavanjem pročitanog i statusom s istekom.',
  'product.one.f7':
    'Samoposlužni čarobnjak „Prenesite svoje podatke” za uvoz pošte, datoteka, kalendara i kontakata iz Google Workspacea ili Microsofta 365.',
  'product.one.f8':
    'Jedna prijava otključava postkvantni šifrirani trezor u Driveu, Mailu, Photosu, Notepadsu i Roomsu.',
  'product.one.f9':
    'Povežite svoje uređaje: profil za iPhone i Mac, Android i računalo, u dva koraka.',
  'product.one.f10':
    'Izvorne aplikacije za računalo i mobitel s interaktivnim widgetima sustava, automatskim ažuriranjima i potpunim radom bez interneta i bez računa.',
  'product.one.f11': 'Pomoćnik dobrodošlice koji priprema organizaciju bez priručnika.',
  'product.mail.f1':
    'Niti razgovora s čitanjem, odgovorom, prosljeđivanjem kao privitka, pretraživanjem unutar niti i ispisom cijele niti.',
  'product.mail.f2':
    'Mape, obojene oznake, važni kontakti, spremljena i nedavna pretraživanja te operatori (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatska pravila pri dolasku ili nad postojećom poštom, odgoda, utišavanje niti, prikvačivanje razgovora i podsjetnici ako nema odgovora.',
  'product.mail.f4':
    'Zakazano slanje (uz opciju slanje odmah), „Poništi slanje”, slanje s arhiviranjem i red slanja bez interneta.',
  'product.mail.f5':
    'Više potpisa, spremljeni predlošci odgovora, pseudonimi adresa i automatski odgovor za vrijeme godišnjeg odmora.',
  'product.mail.f6': 'Dijeljeni i delegirani sandučići s dopuštenjima za čitanje i slanje.',
  'product.mail.f7':
    'Uređivač oblikovanog teksta s privicima iz Drivea bez dupliciranja datoteka, smanjivanjem fotografija, povlačenjem i upozorenjem o vanjskim adresama.',
  'product.mail.f8':
    'Udaljeni sadržaj zadano je blokiran, brojač pratitelja, upozorenja na lažne poveznice i odjava s lista jednim klikom.',
  'product.mail.f9':
    'Provjera izvornosti pošte (SPF, DKIM, DMARC) i potpisana pošta (PGP i S/MIME) provjerene i označene; sirova zaglavlja i prikaz izvornog .eml-a.',
  'product.mail.f10':
    'Neobavezni sandučić u postkvantnom šifriranom trezoru s operatorima pretraživanja, pravilima i integracijom s Driveom.',
  'product.mail.f11':
    'Vanjski računi unutar Maila: povežite Gmail, Outlook, Yahoo, iCloud, IMAP i POP3 uz svoj Sytue sandučić.',
  'product.mail.f12':
    'Pristup i iz Thunderbirda, Outlooka, Apple Maila ili s mobitela, uz zaporke aplikacija.',
  'product.mail.f13':
    'Izravan pretpregled privitaka bez preuzimanja, preuzimanje svih privitaka kao ZIP i kopiranje verifikacijskih kodova jednim klikom.',
  'product.mail.f14':
    'Adrese kao oznake s Contactsom na jedan klik, automatski BCC za mnogo osoba i upozorenje ako napišete „u privitku” bez privitka.',
  'product.mail.f15':
    'Čišćenje ulazne pošte: uklonite svu poštu s jedne adrese, vidite što zauzima najviše prostora i skupno premještajte ili preuzimajte.',
  'product.mail.f16':
    'Pravila izravno iz otvorene e-poruke, pražnjenje smeća jednim potezom, sažeti popis i tipkovni prečaci uz „?”.',
  'product.drive.f1':
    'Moj disk, timski diskovi, podijeljeno sa mnom, prikvačene mape, nedavno, favoriti i pretraživo smeće sa skupnim vraćanjem.',
  'product.drive.f2':
    'Prijenos povlačenjem ili lijepljenjem, upozorenja na sukob naziva, otkazivanje prijenosa, poništavanje premještanja/preimenovanja i skupne radnje.',
  'product.drive.f3':
    'Poveznice za dijeljenje s dvije razine (pregled ili uređivanje), zaporkom i istekom te oznake osjetljivosti koje blokiraju javne poveznice gdje im nije mjesto.',
  'product.drive.f4': 'Povijest verzija s vraćanjem i usporedbom dviju verzija jednu uz drugu.',
  'product.drive.f5':
    'Ugrađeni preglednici bez preuzimanja: slike sa zumiranjem, zakretanjem i dijaprojekcijom, oblikovani Markdown, tablice CSV, PDF-ovi te pregled i raspakiravanje ZIP-a.',
  'product.drive.f6':
    'Izrada i uređivanje običnih tekstnih datoteka izravno na mjestu ili otvaranje uredskih dokumenata u Docusu, Calcusu, Diaposu i CertiPDF-u.',
  'product.drive.f7':
    'Organizirajte stranice PDF-a izravno iz Drivea: odabir, promjena redoslijeda, brisanje, zakretanje, numeriranje, vodeni žig, zaglavlja i podnožja.',
  'product.drive.f8':
    'Postkvantni šifrirani trezor na klijentu (age-MLKEM768-X25519), jednom otključan Sytue ID-om i zajednički za cijeli paket.',
  'product.drive.f9':
    'Povežite vlastitu pohranu: Google Drive, Microsoft OneDrive, S3 spremnike, WebDAV ili lokalni NAS kroz tunel Sytue.',
  'product.drive.f10':
    'Alati za pohranu: filtriranje po vrsti datoteke, veličine mapa, tražilica duplikata, što zauzima najviše prostora i izvoz popisa mape u CSV.',
  'product.drive.f11':
    'Podijelite u kanal Roomsa, priložite u Mailu bez dupliciranja datoteke ili kopirajte videozapis izravno u Sytue Cast.',
  'product.drive.f12':
    'Pristup WebDAV i izvorni klijent za računalo integriran u preglednik datoteka sustava.',
  'product.drive.f13': 'Pohrana S3 u europskim regijama, s vašom kvotom uvijek na vidiku.',
  'product.drive.f14':
    'Red za rad bez interneta u izvornoj aplikaciji i pretraživanje iz cijelog paketa.',
  'product.docs.f1':
    'Zajedničko uređivanje u stvarnom vremenu uz prisutnost uživo, ploču Aktivnost i izravne glasovne/videopozive iz dokumenta.',
  'product.docs.f2':
    'Vrpca s karticama: Polazno, Umetanje, Raspored, Reference, Skupno slanje i Pregled.',
  'product.docs.f3':
    'Vlastiti stilovi odlomka i znakova, mala kapitala, razmak slova, obrubi i sjenčanje, stilovi podcrtavanja, dvostruko precrtavanje i efekti teksta.',
  'product.docs.f4':
    'Potpuni prijelom stranice: odjeljci s vlastitim formatom i marginama, zaglavlja/podnožja za prvu i parne stranice, naslovnice, inicijali, brojevi redaka, rastavljanje riječi i nevidljive oznake (¶).',
  'product.docs.f5':
    'Vektorski uređivač crteža, 62 Office oblika (28 sa žutim ručicama i prijelazima boja), SmartArt, grafikoni, tekstni okviri s omatanjem teksta te svjetlina/kontrast/prebojavanje slika.',
  'product.docs.f6':
    'Tablice s galerijom od 24 stila, sortiranjem, pretvorbom teksta u tablicu i obrnuto te ugradnjom izvješća Power BI.',
  'product.docs.f7':
    'Uređivač jednadžbi, knjižne oznake, interne poveznice, sklopivi pregled strukture, kazala sadržaja, slika i tablica, fusnote te citati u stilovima MLA, Chicago, ISO 690 i IEEE.',
  'product.docs.f8': 'Skupno slanje: spajanje podataka za pisma, omotnice i naljepnice.',
  'product.docs.f9':
    'Komentari u nitima, praćenje promjena, usporedba verzija jednu uz drugu i odjeljci zaštićeni po osobi.',
  'product.docs.f10':
    'Pisanje i pristupačnost: pretraživanje i zamjena regexom, automatski ispravak, cilj broja riječi, čitljivost, način usredotočenosti, čitanje naglas i provjera pristupačnosti.',
  'product.docs.f11':
    'Predlošci organizacije s verzijama, blokovi za višekratnu upotrebu, teme brenda s osvježavanjem jednim klikom i javne poveznice sa zaporkom i istekom.',
  'product.docs.f12':
    'Neobavezni AI pomoćnik za preoblikovanje, prevođenje ili sažimanje, samo ako ga vaša organizacija uključi.',
  'product.docs.f13':
    'Izvoz u ODT, DOCX, pristupačni PDF/UA-1, HTML i Markdown; otvaranje datoteka Word i OpenDocument iz Drivea.',
  'product.docs.f14':
    'Zaglavlja, podnožja, prilagođeno numeriranje stranica, simboli i vodeni žigovi.',
  'product.docs.f15': 'Automatsko spremanje u vaš europski Drive, s potpunom poviješću verzija.',
  'product.sheets.f1':
    'Više od 850 formula s kontekstnom pomoći, trenutačnim izračunom i upravljanjem nazivima (na razini radne knjige ili lista).',
  'product.sheets.f2':
    'Revizija formula: prikaz formula, praćenje prethodnika i ovisnika, postupna procjena, prozor nadzora, podijeljena okna i Idi na posebno.',
  'product.sheets.f3':
    'Oblikovanje: stilovi ćelija, uvjetno oblikovanje (prosjek, datumi, ikone, trake), dvostruko i računovodstveno podcrtavanje, zakretanje teksta, smanjenje za prilagodbu i regionalni oblici brojeva.',
  'product.sheets.f4':
    'Alati za podatke: Brza analiza (Ctrl+Q), brza ispuna po primjeru, popunjavanje nizova, list predviđanja, objedinjavanje, statistika stupca, potvrdni okviri i provjera valjanosti.',
  'product.sheets.f5':
    'Osobni imenovani prikazi filtara, napredni filtar s kriterijima, višestupčano sortiranje te sortiranje i filtriranje po boji ili ikoni.',
  'product.sheets.f6':
    'Grafikoni i vizuali: slap, histogram, Pareto, lijevak, kutija s brkovima, treemap, sunčev dijagram, mjehurići, burzovni, zaokretni grafikoni, minigrafikoni, trendovi, trake pogreške i sekundarne osi.',
  'product.sheets.f7':
    'Zaokretne tablice s izračunatim poljima i stavkama, grupiranjem, razlikama, poretkom, vremenskim crtama, rezačima i dubinskim pregledom.',
  'product.sheets.f8':
    'Vanjski podaci: dohvatite, korak po korak transformirajte i osvježavajte podatke iz PostgreSQL-a, MySQL-a, MariaDB-a, SQL Servera, REST API-ja i Sytue Dashboardsa.',
  'product.sheets.f9':
    'Rješavač za pronalazak vrijednosti koja ispunjava cilj, plus korisničke skripte i makronaredbe.',
  'product.sheets.f10':
    'Oblici i slike na listu: 62 Office oblika sa žutim ručicama, prijelazi, odraz, sjaj, zakošenje i prilagodbe slika.',
  'product.sheets.f11':
    'Zaštićeni listovi s rasponima za uređivanje po osobi, komentari vezani uz ćelije i suradnja u stvarnom vremenu s prisutnošću.',
  'product.sheets.f12':
    'Postavke ispisa: područje ispisa, ponavljajući naslovni reci/stupci, margine, veličina papira i prilagodba stranicama.',
  'product.sheets.f13':
    'Pretraživanje cijele radne knjige, isticanje aktivnog retka i stupca te skrivanje i prikazivanje listova.',
  'product.sheets.f14': 'Izvoz u ODS, XLSX i PDF; otvaranje datoteka Excel i Calc iz Drivea.',
  'product.slides.f1':
    'Vlastite teme i palete s brendom vaše organizacije, prilagođeni rasporedi, uređivanje matrice slajdova i upozorenja na kontrast.',
  'product.slides.f2':
    '62 Office oblika sa žutim ručicama, prilagođeno spajanje oblika i prostoručno crtanje, prijelazi, SmartArt, grafikoni, spojnice i jednadžbe.',
  'product.slides.f3':
    'Vizualni efekti na oblicima, slikama i tekstu: vanjske i unutarnje sjene, sjaj, meki rubovi, odraz, zakošenje, efekti teksta, obrezivanje/zamjena slika te svjetlina/kontrast/prebojavanje.',
  'product.slides.f4':
    'Galerija od 24 stila tablica, imenovani odjeljci u traci slajdova, prikaz strukture i ponovna upotreba slajdova iz drugih prezentacija s odjeljcima i komentarima.',
  'product.slides.f5':
    'Ugrađeni video i zvuk s rezanjem u aplikaciji, višejezični titlovi WebVTT i glasovna naracija po slajdu.',
  'product.slides.f6':
    'Izlaganje preko cijelog zaslona s prikazom za izlagača, pauzom štoperice, laserskim pokazivačem (L), olovkom i gumicom uživo (D/E) i mrežom slajdova (G).',
  'product.slides.f7':
    'Prilagođene prezentacije, proba vremena, animacije i prijelazi (brisanje, prekrivanje, otkrivanje, podjela, okvir) s trajanjem i kašnjenjem.',
  'product.slides.f8':
    'Izlažite uživo putem Sytue Casta, uz zakazivanje prijenosa i sinkronizaciju aktivnog slajda.',
  'product.slides.f9':
    'Suradnja u stvarnom vremenu s prisutnošću, komentarima vezanima uz slajd, globalnim poništavanjem/ponavljanjem i pozivima izravno iz prezentacije.',
  'product.slides.f10':
    'Zaštitite slajdove, objekte ili matricu slajdova od izmjena, sa zaporkom ili bez nje.',
  'product.slides.f11':
    'Provjera pristupačnosti za slajdove i matricu, pretraživanje i zamjena u bilješkama izlagača te ispis brošura ili stranica s bilješkama.',
  'product.slides.f12':
    'Izvoz u ODP, PPTX i PDF; otvaranje datoteka PowerPoint i Impress iz Drivea.',
  'product.slides.f13': 'Automatsko spremanje s potpunom poviješću verzija.',
  'product.pdf.f1':
    'Brzi preglednik s kazalom, minijaturama, istaknutim pretraživanjem, povratkom na prethodno mjesto, nastavkom gdje ste stali, tamnim i sepija papirom, automatskim klizanjem i načinom prezentacije.',
  'product.pdf.f2':
    'Bilješke: isticanje, podcrtavanje, precrtavanje, komentari u nitima, prostoručno crtanje, oblici, strelice, vlastiti žigovi te kontrole poteza, ispune i prozirnosti.',
  'product.pdf.f3':
    'Tekstni okviri, mjerenja udaljenosti i površine, snimke područja i izdvajanje slika.',
  'product.pdf.f4': 'Obrasci: ispunite postojeća polja ili izradite i uredite vlastita.',
  'product.pdf.f5':
    'Digitalni potpisi: potpišite certifikatom svog sustava (uključujući kvalificirane pečate) i zatražite potpise od osoba unutar ili izvan organizacije.',
  'product.pdf.f6':
    'Ploča za provjeru potpisa s neobaveznom provjerom opoziva OCSP/CRL i podrškom za Popis pouzdanih pružatelja EU-a.',
  'product.pdf.f7':
    'Trajno zatamnjivanje: ono što označite nestaje iz same datoteke, ne samo iz prikaza.',
  'product.pdf.f8':
    'Vizualni organizator stranica: spajanje, dijeljenje u datoteke, izdvajanje, brisanje, promjena redoslijeda, zakretanje, preplitanje, razdvajanje dvostrukih stranica, više po listu i knjižica.',
  'product.pdf.f9':
    'Vizualno obrezivanje ili automatsko uklanjanje bijelih margina, numeriranje stranica (i Bates), zaglavlja, podnožja, vodeni žigovi, pozadine i metapodaci koji se mogu uređivati.',
  'product.pdf.f10':
    'Usporedba dvaju PDF-ova jedan uz drugi i selektivni ispis odabranih stranica.',
  'product.pdf.f11':
    'Tekstni sloj OCR za pretraživanje skeniranih PDF-ova (kad vaša organizacija uključi Sytue AI).',
  'product.pdf.f12': 'Dokumenti zaštićeni zaporkom i detaljna dopuštenja.',
  'product.pdf.f13': 'Čitanje naglas s glasovnim kontrolama i poništavanje nedavnih izmjena.',
  'product.pdf.f14':
    'Potpuna podrška na uređaju za PDF-ove u vašem šifriranom trezoru Drivea: štitite, zatamnjujte, potpisujte, uspoređujte i ovjeravajte bez napuštanja uređaja.',
  'product.calendar.f1':
    'Prikazi mjeseca, tjedna, 2 do 6 dana, dana i rasporeda, s točkicama događaja u malom kalendaru, gumbom „Danas”, 12/24 h formatom, prilagođenim prvim danom tjedna i automatskim osvježavanjem.',
  'product.calendar.f2': 'Druga vremenska zona prikazana uz vaš glavni raspored.',
  'product.calendar.f3':
    'Fleksibilno ponavljanje (dnevno, tjedno, mjesečno svakih N ili po položaju u mjesecu); uređivanje samo ovog, ovog i sljedećih ili svih.',
  'product.calendar.f4':
    'Podsjetnici po događaju s odgodom, gumb „Pridruži se sastanku” i izvorne obavijesti sustava koje zvone i dok je aplikacija zatvorena (i za dijeljene kalendare).',
  'product.calendar.f5':
    'Pozivnice s odgovorima (dolazim, možda, ne), lijepljenje više pozvanih uz automatsko dovršavanje iz Contactsa i skrivanje odbijenih događaja.',
  'product.calendar.f6':
    '„Pronađi termin” slobodan među pozvanim osobama, status slobodno/zauzeto, upozorenja na preklapanja i dijeljiva dostupnost.',
  'product.calendar.f7': 'Dvorane i resursi za rezervaciju s dostupnošću u stvarnom vremenu.',
  'product.calendar.f8':
    'Dijeljeni kalendari s dopuštenjima, skupovi kalendara, zadani kalendar i kalendari podijeljeni s vama.',
  'product.calendar.f9':
    'Pretplata na vanjske kalendare (ICS), uvoz .ics datoteka, više kalendara u bojama i bojanje pojedinih događaja.',
  'product.calendar.f10':
    'Predlošci događaja, brza izrada, brza trajanja, klikabilne poveznice i stvaranje događaja izravno iz Maila ili Notepadsa.',
  'product.calendar.f11':
    'Duplicirajte događaj ili ga kopirajte na drugi dan ili kalendar te ga izvezite kao .ics ili u kalendar sustava.',
  'product.calendar.f12': 'Ispišite svoj raspored ili ga spremite kao PDF.',
  'product.calendar.f13': 'Radi sa svakim klijentom CalDAV: Apple Calendar, Thunderbird i drugi.',
  'product.calendar.f14':
    'Red za rad bez interneta i izvorni widgeti kalendara na računalu i mobitelu.',
  'product.contacts.f1':
    'Adresari, uključujući zajednički imenik vaše organizacije i grupiranje po organizaciji.',
  'product.contacts.f2':
    'Potpuna kartica: telefoni, e-adrese, adrese, organizacija, rođendan, godišnjice, brze bilješke s datumom, odnosi i fotografija.',
  'product.contacts.f3':
    'Ploča nedavnih interakcija s posljednjim e-porukama i događajima u Calendaru s tom osobom, plus kolege iz iste organizacije.',
  'product.contacts.f4':
    'Oznake (izrađuju se u hodu pri označavanju), favoriti i nedavno pregledani kontakti.',
  'product.contacts.f5':
    'Otkrivanje i spajanje duplikata bez gubitka podataka, upozorenje pri izradi ako netko već postoji i filtar nepotpunih kartica.',
  'product.contacts.f6':
    'Uvoz i izvoz vCard i CSV; dupliciranje, kopiranje kartice ili poveznice, dijeljenje e-poštom ili izvoz pojedinog kontakta.',
  'product.contacts.f7':
    'Skupne radnje: kopiranje e-adresa, pregled telefona ili zakazivanje sastanka za odabrane kontakte, plus smeće s potpunim oporavkom.',
  'product.contacts.f8':
    'Trenutačno pretraživanje s operatorima, sortiranje po prezimenu i automatsko dovršavanje pri pisanju u Mailu i Calendaru.',
  'product.contacts.f9': 'Radi sa svakim klijentom CardDAV.',
  'product.contacts.f10':
    'Nadolazeći rođendani i godišnjice iz vašeg adresara, s dodavanjem u Calendar jednim klikom.',
  'product.contacts.f11':
    'Zakažite sastanak, pošaljite SMS ili kopirajte e-adresu bez napuštanja kartice.',
  'product.contacts.f12': 'Klikabilni odnosi koji izravno otvaraju povezani kontakt.',
  'product.contacts.f13':
    'Dostupno bez interneta na računalu i mobitelu, uz neobaveznu sinkronizaciju sa Sytueom.',
  'product.notes.f1':
    'Ugniježđene bilježnice s ikonom, bojom, favoritima i arhivom; četiri prikaza: slobodno platno, stupci, popis i ploča s oznakama.',
  'product.notes.f2':
    'Dnevnik s prikazima dana, tjedna i mjeseca, „Na današnji dan” iz prošlih godina, ugrađenim rasporedom Calendara i sintaksom brzog bilježenja.',
  'product.notes.f3':
    'Objedinjeni prikaz Zadataka iz svih bilježnica (na čekanju, dovršeni, otkazani, odgoda, prijenos s podzadacima) i ponavljajući podsjetnici koji rade i dok je aplikacija zatvorena.',
  'product.notes.f4':
    'Bogati blokovni uređivač s izbornicima „/” i „+”: istaknuti okviri, sklopivi odjeljci, statusi, odluke, datumi, stupci, kod s isticanjem sintakse, slike i datoteke.',
  'product.notes.f5':
    'Prostoručno crtanje u svakoj bilješci s Apple Pencilom, S Penom i drugim olovkama (pritisak, gumica i dvostruki dodir), spremljeno kao PNG s uredljivim potezima.',
  'product.notes.f6':
    'Dvanaest vrsta bilješki: tekst, zadaci, poveznice, boja, slika i žive reference na Drive, Docus, Calendar, Rooms i druge bilješke.',
  'product.notes.f7':
    'Wiki poveznice među bilješkama „[[”, spominjanja „@”, povratne poveznice, ugrađeni Markdown, brzi izračun „=”, birač emotikona („:”) i ručice za premještanje ili pretvaranje blokova.',
  'product.notes.f8':
    'Tablice sa sortiranjem, zaglavljima, zbrojevima, spajanjem ćelija i kopiranjem/lijepljenjem CSV-a, plus potvrdni okviri bez otvaranja uređivača.',
  'product.notes.f9':
    'Usredotočeno pisanje: širina čitanja, način usredotočenosti, cilj broja riječi, sadržaj, vrijeme čitanja, pretraživanje i zamjena u bilješci ili bilježnici te vlastiti predlošci.',
  'product.notes.f10':
    'Alati za bilješke: spajanje bilješki, podjela po naslovima, pretvorba okvira u zadatke, usporedba verzija, zaštita bilješki i kopiranje kao Markdown.',
  'product.notes.f11':
    'Vidljivost po bilježnici: privatna, osobna, organizacijska ili javna poveznica.',
  'product.notes.f12':
    'Sveobuhvatno šifriranje osjetljivih bilježnica otključano putem Sytue ID-a, plus zaključavanje pri neaktivnosti: Sytue ih ne može čitati.',
  'product.notes.f13':
    'Vi odlučujete koje bilježnice ulaze u pretraživanje paketa, s filtrima i nedavnim pretraživanjima.',
  'product.notes.f14':
    'Izvezite cijelu bilježnicu ili pojedinu bilješku u HTML, PDF, Markdown i druge formate; uvezite sigurnosne kopije.',
  'product.notes.f15':
    'Podijelite bilješku u kanal Roomsa, ispustite ili zalijepite za izradu bilješki te premještajte ili duplicirajte bilježnice.',
  'product.notes.f16': 'Potpuni red za bilježenje bez interneta i čitanje otvorenih bilježnica.',
  'product.photos.tagline':
    'Vaše fotografije i potpuni nedestruktivni uređivač slika, bez napuštanja Europe.',
  'product.photos.standard':
    'Izvornici u Sytue Driveu; jedinstveni pogon uređivanja u pregledniku i izvornim aplikacijama',
  'product.photos.p1':
    'Vremenska crta po danu, mjesecu ili godini, albumi, usporedba jednu uz drugu i sveobuhvatno šifrirana galerija.',
  'product.photos.p2':
    'Nedestruktivni slojevi, grupe, maske, načini stapanja, efekti sloja, prilagodbe i filtri uživo.',
  'product.photos.p3':
    'Potpuno retuširanje, Liquify, slikanje vlastitim i ABR kistovima, mreža deformacije, 360° projekcija i vektorsko pero.',
  'product.photos.p4':
    'Svaka je izmjena recept: izvornik u Driveu nikad se ne dira, uz razgranatu povijest i snimke.',
  'product.photos.f1':
    'Vremenska crta po danu, mjesecu ili godini sa skokom na datum, poravnatom mrežom, višestrukim odabirom, uspomenama, tražilicom duplikata i usporedbom 2 do 10 fotografija.',
  'product.photos.f2':
    'Albumi (izrada, preimenovanje, prikvačivanje, pretraživanje, sortiranje, naslovnica), preglednik preko cijelog zaslona s dijaprojekcijom, neobavezni AI alt-tekst i prijedlozi albuma te smeće s vraćanjem.',
  'product.photos.f3':
    'Izvornici su u vašem Sytue Driveu, EXIF se čita lokalno, sveobuhvatno šifrirane fotografije i albumi rade neprimjetno, a izvoz je u punoj razlučivosti.',
  'product.photos.f4':
    'Nedestruktivni pogon recepata jednom kompajliran u Go-u za identične piksele u pregledniku, izvornim aplikacijama i izvozu na poslužitelju.',
  'product.photos.f5':
    'Potpuni stog slojeva: ugniježđene grupe, maske izrezivanja, prozirnost, svi načini stapanja, rasponi tonova, zaključavanje, povezivanje, oznake bojama, pretraživanje, izolacija, stanja i 10 efekata sloja.',
  'product.photos.f6':
    'Umetnite drugu fotografiju iz galerije kao sloj s vlastitim izmjenama: pomicanje, skaliranje, nagib, zakretanje, zrcaljenje, popločavanje kao uzorak, ispuna ili mapa pomaka.',
  'product.photos.f7':
    'Potpuni odabiri: okviri, slobodni/poligonalni/magnetski laso, čarobni štapić, kist za odabir, odabir subjekta i objekta na uređaju, po boji, svjetlu, kanalu ili sloju, kist za fino podešavanje, spremanje i izvoz.',
  'product.photos.f8':
    'Nedestruktivne maske: kist, višestupnjeviti prijelazi, svjetlina, boja, kanal, frekvencijski pojas, oblik sloja i složene maske — pomične, zakretljive i podesive.',
  'product.photos.f9':
    'Prilagodbe svjetla i boja: ekspozicija, razine, krivulje, HSL po boji, prebojavanje, miješalica kanala, selektivna boja, mapa prijelaza, podijeljeno toniranje, siva točka, korekcija objektiva, mapa normala, predlošci i 3D LUT-ovi (uvoz i izvoz .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtri uživo: Gaussovo, medijansko, bilateralno, točkasto i dubinsko zamućenje, izoštravanje, detalji i šum, prašina i ogrebotine, uklanjanje spektralnih uzoraka, osvjetljenje, reljef, raster, izobličenje, Voronoi, pomak i vlastite jednadžbe.',
  'product.photos.f11':
    'Potpuno retuširanje: ispuna prema sadržaju na uređaju, uklanjanje nepravilnosti, zakrpa, kloniranje i zacjeljivanje (uz skalu, zakretanje, zrcaljenje ili drugu fotografiju), razmazivanje, tonsko posvjetljivanje/potamnjivanje, crvene oči, slojevi retuširanja i razdvajanje frekvencija.',
  'product.photos.f12':
    'Mrežni Liquify: guranje, napuhavanje, skupljanje, vrtlog, turbulencija, kloniranje, rekonstrukcija i zamrzavanje zona uz prilagodljivu jačinu i profil kista.',
  'product.photos.f13':
    'Slojevi slikanja s 32 ugrađena kista, piksel kist, kist za miješanje svjetla ili pigmenata, zamjena boje, ispuna bojom, gumice za pozadinu i boju, kist poništavanja, simetrija, stabilizator i dvostruke boje.',
  'product.photos.f14':
    'Uređivač vlastitih kistova i kategorije: izrađujte kistove od nule, iz slike ili odabira, uvozite/izvozite pakete .abr i crtajte uz pritisak, gumicu i dvostruki dodir na Apple Pencilu, S Penu i olovkama.',
  'product.photos.f15':
    'Promjena veličine slike (7 algoritama uzorkovanja, uključujući xBR i EPX za pixel art, s DPI) i platna; obrezivanje po mjeri, omjeru, odabiru ili izvan okvira s vodilicama, otkrivanje obrezanog i ravnanje po liniji.',
  'product.photos.f16':
    'Nedestruktivni slojevi geometrije: Bézierova mreža deformacije, perspektiva jednog i dvaju planova, sidrene točke i projekcija uživo za izravno uređivanje nakošenih površina ili 360° fotografija.',
  'product.photos.f17':
    '25 parametarskih vektorskih oblika s uredljivim dimenzijama, živi QR kodovi, pune i prijelazne ispune i potezi, isprekidane linije, završeci, strelice, profili pritiska i tekstni blokovi.',
  'product.photos.f18':
    'Alat Pero i uređivanje Bézierovih čvorova (oštri, glatki i automatski), plus nedestruktivni složeni oblici i Booleove operacije (zbrajanje, oduzimanje, presjek, isključivanje, dijeljenje i spajanje).',
  'product.photos.f19':
    'Ravnala (sa stvarnim mjerilom), vodilice, stupci, margine, klasične i izometrijske mreže, univerzalno prianjanje, mjerenje udaljenosti/kuta/površine, info pokazivača, uzorkivači boja i prikazi uživo (histogram, valni oblik, parada, vektorskop, spektralna gustoća).',
  'product.photos.f20':
    'Glatko zumiranje, pomicanje i zakretanje platna s lupom, navigatorom, spremljenim prikazima, drugim prikazom, mrežom piksela i zastorom prije/poslije, plus razgranato stablo povijesti (po želji spremljeno sa slikom) i snimke.',
  'product.rooms.f1':
    'Javni i privatni kanali u kategorijama, izravne poruke, grupe i razgovori među organizacijama putem globalnog @korisničkog imena.',
  'product.rooms.f2':
    'Sveobuhvatno šifrirane poruke na uređajima putem Matrixa, automatski otključane Sytue ID-om, uz automatski oporavak ključeva i čitanje bez interneta pri ponovnom povezivanju.',
  'product.rooms.f3':
    'Niti, reakcije, citati, spominjanja, prikvačene i spremljene poruke, spremljeni odgovori, skice, podsjetnici, višestruki odabir i poništavanje brisanja.',
  'product.rooms.f4':
    'Oblikovanje trakom „Aa” i prečacima: podebljano, kurziv, kod, citati, popisi, poveznice na #kanale i web-adrese.',
  'product.rooms.f5':
    'Privici, slike sa zumiranjem, GIF-ovi i vlastiti emotikoni; dijelite datoteke iz Drivea ili spremajte šifrirane privitke izravno u Drive.',
  'product.rooms.f6':
    'Glasovne poruke, zakazano slanje, prioritet, potvrda čitanja, „vidjeli su” i sklopive duge poruke.',
  'product.rooms.f7': 'Naredbe s kosom crtom „/” i kartice: ankete i dodjeljivi zadaci.',
  'product.rooms.f8':
    'Videopozivi unutar kanala: kamera, zaslon, podignuta ruka, chat, snimanje, pritisak za govor, upozorenje na utišan mikrofon, prečaci i trajanje poziva.',
  'product.rooms.f9':
    'Zakazani sastanci, poveznice za pozivnice i vanjske veze (uključujući poveznice Google Meeta).',
  'product.rooms.f10': 'Botovi, webhookovi i integracije s drugim alatima.',
  'product.rooms.f11':
    'Kartice osoba (status, e-pošta, lokalno vrijeme, poruka, poziv), prisutnost, vlastiti status, obavijesti po kanalu, skriveni pretpregledi i postavke zvuka po uređaju.',
  'product.rooms.f12':
    'Filtar kanala s nepročitanim porukama, zaseban prikaz Spominjanja i skok na bilo koji datum.',
  'product.rooms.f13': 'Pretraživanje povijesti, i iz cijelog paketa.',
  'product.rooms.f14':
    'Stvarno vrijeme preko WebSocketa, s brzim ponovnim povezivanjem bez izgubljenih poruka.',
  'product.rooms.f15':
    'Brzo prebacivanje kanala tipkama Ctrl+G, označavanje svega kao pročitanog i tipkovni prečaci uz „?”.',
  'product.rooms.f16':
    'Potpune izvorne aplikacije za računalo i mobitel sa sistemskim obavijestima.',
  'product.cast.tagline':
    'Vaši videozapisi i vaši prijenosi uživo, na zahtjev i u stvarnom vremenu, bez napuštanja Europe.',
  'product.cast.standard':
    'HLS reprodukcija u pregledniku; RTMP ulaz iz bilo kojeg programa za emitiranje',
  'product.cast.p1':
    'Prenesite videozapis, odaberite kvalitete transkodiranja i pretvorite ga u 8 formata.',
  'product.cast.p2':
    'Emitirajte uživo iz programa, preglednika ili aplikacije — ili snimajte i režite bez mreže.',
  'product.cast.p3':
    'Četiri razine vidljivosti: javno, neuvršteno, organizacija ili određene osobe.',
  'product.cast.p4': 'Poglavlja, titlovi, bilješke s minutom, chat uživo i moderirani komentari.',
  'product.cast.f1':
    'Prenesite videozapise do 8 GiB s redom čekanja i napretkom, uz izbor kvaliteta transkodiranja i procjenu prostora dok se original čuva.',
  'product.cast.f2':
    'Preuzmite original ili pretvorite videozapise u MP4, WebM, MOV, MKV, GIF, MP3, M4A ili Opus.',
  'product.cast.f3':
    'Prilagodljiva reprodukcija s pamćenjem kvalitete, glasnoće i brzine (0,5× do 2×), slika u slici, kino način, mjerač spavanja i vlastiti titlovi.',
  'product.cast.f4':
    'Poglavlja na traci napretka, klikabilne vremenske oznake, korak po sličicu, ponavljanje isječka, spremanje ili kopiranje kadra i dijeljenje od određene minute.',
  'product.cast.f5':
    'Prijenos uživo iz programa za emitiranje putem RTMP-a, s osobnim ključem prijenosa koji se može zamijeniti u bilo kojem trenutku.',
  'product.cast.f6':
    'Emitirajte uživo iz preglednika ili aplikacije uz odabir kamere/mikrofona i mjerač razine, ili snimite bez emitiranja i skratite prije objave.',
  'product.cast.f7':
    'Dijeljenje zaslona u podržanim preglednicima, stolnim sustavima i Androidu; snimke prijenosa uživo automatski postaju videozapisi na zahtjev.',
  'product.cast.f8': 'Javna naslovnica i indeksibilan kanal za svaku organizaciju.',
  'product.cast.f9':
    'Neuvrštene poveznice, videozapisi samo za organizaciju ili pristup određenim osobama po @korisničkom imenu.',
  'product.cast.f10':
    'Chat uživo i komentari u nitima s vremenskom oznakom (pretraživi i sortirljivi), koje moderiraju osoba koja objavljuje i administracija organizacije.',
  'product.cast.f11':
    'Alati osobne zbirke: nastavak gledanja, popis „Gledaj kasnije”, privatne bilješke s minutom, uređivač poglavlja i skupno upravljanje videozapisima.',
  'product.cast.f12':
    'Prilagodljivi ugradivi reproduktor i oEmbed za javne i neuvrštene videozapise.',
  'product.cast.f13': 'Pohrana se računa u vašu kvotu Sytue Drivea; sve u Europskoj uniji.',
  'product.cast.f14':
    '„Prenesi u Cast” iz Sytue Drivea: kopija videozapisa ide u Cast, a datoteka ostaje u Driveu.',
  'product.pages.tagline':
    'Web-stranica vaše tvrtke i njezina trgovina, oblikovane u vizualnom uređivaču i objavljene bez izlaska iz Europe.',
  'product.pages.standard':
    'Statični, pristupačni HTML i CSS bez kolačića trećih strana; izvoz u Astro',
  'product.pages.p1':
    'Vizualni uređivač s okvirima koji se sami prilagođavaju računalu, tabletu i mobitelu.',
  'product.pages.p2':
    'Više od 140 predložaka po djelatnosti, sa stvarnim tekstovima i fotografijama iz javne domene.',
  'product.pages.p3': 'Trgovina s katalogom, košaricom i naplatom na račun vaše tvrtke.',
  'product.pages.p4': 'Vlastita domena s automatskim certifikatom ili adresa na sites.sytue.eu.',
  'product.pages.f1':
    'Vizualni uređivač s okvirima, automatskim rasporedom, višekratno uporabljivim komponentama i gotovim odjeljcima.',
  'product.pages.f2':
    'Tri prijelomne točke (računalo, tablet i mobitel), svaka s vlastitim prilagodbama.',
  'product.pages.f3': 'Analitika posjeta bez kolačića, unutar nadzorne ploče stranice.',
  'product.pages.f4':
    'Višejezične web-stranice s adresama po jeziku, hreflangom i prijevodom uz pomoć Sytue AI.',
  'product.pages.f5':
    'Slike s vašeg računala, iz Sytue Drivea ili Sytue Photosa, uz alternativni tekst koji se traži pri umetanju.',
  'product.pages.f6':
    'Trgovina s varijantama, zalihama, PDV-om po proizvodu i plaćanjem preko usluga Mollie, Adyen, Redsys ili Stripe.',
  'product.pages.f7':
    'Narudžbe s pojednostavljenim računom koji izdaje Sytue ERP i odustajanjem izravno s web-stranice.',
  'product.pages.f8':
    'Obrasci s privolom, pretinac poruka i obavijesti osobama u vašoj organizaciji.',
  'product.pages.f9':
    'Imenovane verzije, pregled iza tajne poveznice i povratak na bilo koju raniju objavu.',
  'product.pages.f10':
    'Izvoz koda u Astro, React, Next.js i izvorne aplikacije te kataloga u Shopify, WooCommerce i druge platforme.',
  'product.pages.f11':
    'Ugradite žive tablice samo za čitanje izravno iz Sytue Dashboardsa s opozivim tokenima veze.',
  'product.bases.tagline':
    'Vanjski podaci, povezane tablice i interaktivna izvješća, s dopuštenjima i potpunim zapisom promjena.',
  'product.bases.standard':
    'Otvoreni SQL, CSV i JSON priključci; shemu i veze čuva sama baza podataka',
  'product.bases.p1':
    'Interaktivna izvješća na platnu 16:9: grafikoni, kartice, tablice, matrice, rezači i unakrsni filtri.',
  'product.bases.p2':
    'Punite tablice iz PostgreSQL-a, MySQL-a, MariaDB-a, SQL Servera ili REST API-ja, uz ručno ili zakazano osvježavanje.',
  'product.bases.p3':
    'Klijenti, narudžbe ili zalihe u povezanim tablicama s izračunatim poljima, prikazima, obrascima i skriptama.',
  'product.bases.p4':
    'Dopuštenja po ulozi, potpuni trag promjena i otvoreni izvoz — vaši podaci ostaju u EU-u.',
  'product.bases.f1':
    'Tablice s tipiziranim poljima (tekst, broj, datum, potvrdni okvir, jedan/više izbora, privitak, ocjena) i izračunatim poljima s formulama.',
  'product.bases.f2':
    'Veze među tablicama: povežite narudžbu s klijentom, a baza podataka ne dopušta prekid veze.',
  'product.bases.f3':
    'Višestranična interaktivna izvješća na grafičkom platnu 16:9: stupčasti, trakasti, linijski, površinski, tortni, prstenasti i raspršeni grafikoni, KPI kartice, tablice, matrice, rezači i tekst.',
  'product.bases.f4':
    'Agregacije na poslužitelju nad cijelom tablicom uz unakrsno filtriranje: kliknite bilo koji stupac ili isječak da filtrirate ostatak izvješća.',
  'product.bases.f5':
    'Vanjski izvori podataka: punite tablice samo za čitanje iz PostgreSQL-a, MySQL-a, MariaDB-a, SQL Servera ili REST API-ja, s pretpregledom i ručnim ili zakazanim osvježavanjem.',
  'product.bases.f6':
    'Spremljeni prikazi u mreži, ploči, galeriji i grafikonu, s višestupčanim sortiranjem, relativnim filtrima datuma, sklopivim grupama, bojama redaka i zbrojevima po stupcu.',
  'product.bases.f7':
    'Javni obrasci s obaveznim poljima za prikupljanje zapisa i izolirane korisničke skripte za automatizaciju rada na vašim tablicama.',
  'product.bases.f8':
    'Uredljiva mreža upravljana tipkovnicom sa skupnim radnjama nad redovima, kopiranjem/popunjavanjem raspona ćelija, poništavanjem i ponavljanjem te komentarima po zapisu s odgovorima.',
  'product.bases.f9':
    'Veze samo za čitanje s opozivim tokenima za upite nad tablicama i prikazima izravno iz Sytue Calcusa i Sytue Websa.',
  'product.bases.f10': 'Dopuštenja po bazi i po tablici: vlasnik, urednik, komentator i čitatelj.',
  'product.bases.f11':
    'Predlošci baza, dupliciranje tablica, uvoz ili dodavanje CSV-a uz uparivanje stupaca i izvoz u CSV ili JSON.',
  'product.bases.f12': 'Revizijski trag svake promjene: tko, koji zapis i polje, prije i poslije.',
  'product.cloud.f12': 'Potrošnja, troškovi i europsko fakturiranje u istoj konzoli.',
  'product.cloud.f11': 'Osobe, API tokeni i revizijski zapisnik koji se može izvesti.',
  'product.cloud.f10': 'Web-analitika koja poštuje privatnost, bez kolačića.',
  'product.cloud.f9': 'Zakazani zadaci i predlošci projekata.',
  'product.cloud.f8': 'Terminal u spremniku; ponovno pokretanje ili pauziranje usluge.',
  'product.cloud.f7': 'Zapisnici uživo, metrike i nadzor s upozorenjima.',
  'product.cloud.f6': 'Varijable okruženja i tajne po okruženju.',
  'product.cloud.f5': 'Prilagođene domene s automatskim TLS-om; preusmjeravanja i zaglavlja.',
  'product.cloud.f4': 'Pohrana S3 i upravljane funkcije.',
  'product.cloud.f3': 'Baze podataka Postgres s automatskim REST API-jem i uređivačem SQL-a.',
  'product.cloud.f2':
    'Pretpregled za svaki PR i vraćanje na bilo koju implementaciju jednim klikom.',
  'product.cloud.f1':
    'Projekti iz vašeg repozitorija (GitHub, GitLab ili vlastiti Git) s implementacijom pri svakom pushu.',
  'product.console.f1':
    'Nadzorna ploča sa stanjem organizacije i onim što danas zaslužuje pozornost.',
  'product.console.f2':
    'Računi: uvođenje, suspenzija, ponovno postavljanje zaporke i MFA-a, sesije, pseudonimi i sandučić.',
  'product.console.f3': 'Statične grupe i dinamične grupe prema pravilima; uloge s dopuštenjima.',
  'product.console.f4': 'Povlašteni pristup (PIM): vremenski ograničena aktivacija uz odobrenje.',
  'product.console.f5':
    'SSO s pružateljima SAML-a ili OIDC-a, s testom veze; dodjela pristupa putem SCIM-a.',
  'product.console.f6': 'Pravila uvjetnog pristupa i popis pouzdanih uređaja.',
  'product.console.f7':
    'Integracije: klijenti OIDC-a, SAML i veze s trećim stranama; zamjena proizvoda.',
  'product.console.f8': 'Prijenos sadržaja: migracija s drugih pružatelja.',
  'product.console.f9':
    'Uređivač dokumenata, kanali Roomsa, pravila Roomsa među organizacijama i pravila vanjskih zahtjeva za potpis.',
  'product.console.f10':
    'Upravljanje: pravna zadržavanja, oznake osjetljivosti, GDPR i DSR evidencije, moderiranje sadržaja i pravila za zaporke.',
  'product.console.f11':
    'Upravljanje pristupom po modulu Sytue ERP-a u cijeloj vašoj organizaciji.',
  'product.console.f12':
    'Revizijski zapisnik s izvozom u CSV i prosljeđivanjem u vaš SIEM; zapisnici usluga.',
  'product.console.f13':
    'Vlastita domena i brend: logotip organizacije, naglasna boja i domena e-pošte.',
  'product.console.f14':
    'Pregled stvarnog pristupa, postupci odjave osoba i skupni alati za račune.',
  'product.id.f1':
    'Jedinstvena prijava (OpenID Connect i OAuth 2.0 s PKCE-om) za paket i vaše aplikacije.',
  'product.id.f2':
    'Prijava otključava postkvantni šifrirani trezor u Driveu, Mailu, Photosu, Notepadsu i Roomsu — vaš ključ nikad ne napušta uređaj u nešifriranom obliku.',
  'product.id.f3': 'Pristupni ključevi (WebAuthn) i TOTP MFA s kodovima za oporavak.',
  'product.id.f4':
    'Prijava e-poštom, globalnim @korisničkim imenom ili potvrđenim brojem mobitela te promjena osobne adrese uz zadržavanje stare kao rezerviranog pseudonima.',
  'product.id.f5': 'Zaporke aplikacija za IMAP i klijente koji ne podržavaju OIDC.',
  'product.id.f6': 'Sesije i uređaji: opozovite jednu ili sve ostale.',
  'product.id.f7': 'SAML federacija s vašim IdP-om i Sytue kao SAML IdP za druge aplikacije.',
  'product.id.f8': 'Dodjela pristupa putem SCIM-a iz vašeg imenika.',
  'product.id.f9': 'Pozivnice, potvrda e-pošte i SMS-a te oporavak zaporke.',
  'product.id.f10': 'Profil za iPhone i Mac (.mobileconfig) jednim dodirom.',
  'product.id.f11': 'Pravila za zaporke i pravila pristupa koja postavlja organizacija.',
  'product.id.f12':
    'Samoposlužni izvoz GDPR podataka, brisanje računa s rokom od 30 dana za poništenje, dinamička registracija klijenata (DCR) i standardno otkrivanje.',
  'product.erp.f1':
    'Dvadeset i četiri modula i trideset i šest modela u jednoj usluzi i jednoj bazi podataka.',
  'product.erp.f2':
    'Katalog modela su podaci: svaki modul navodi svoja polja, stanja i stupce popisa.',
  'product.erp.f3':
    'Novi modul je jedna datoteka JSON — bez DDL-a, bez migracije i bez zaključavanja tablica.',
  'product.erp.f4':
    'Jedan API za svih trideset i šest modela i jedno sučelje sa spremljenim prikazima, Kanban pločama, prikazom kalendara i prilagođenim stupcima.',
  'product.erp.f5':
    'Dvojno knjigovodstvo s iznosima u cijelim centima; nijedan broj s pomičnim zarezom.',
  'product.erp.f6':
    'Baza podataka provjerava ravnotežu pri potvrdi transakcije, a ne kod aplikacije.',
  'product.erp.f7':
    'Zatvorene stavke su nepromjenjive: ne mogu se uređivati, brisati niti dobiti nove retke, uz zatvaranje obračunskog razdoblja.',
  'product.erp.f8':
    'Jedan dokument, jedna stavka: ponovni pokušaj ili dvije otvorene kartice ne mogu udvostručiti prihod.',
  'product.erp.f9':
    'Španjolsko i europsko fakturiranje: nepromjenjivi lanac VERI*FACTU, e-računi Facturae i UBL, odobrenja, izrada PDF-a i slanje e-poštom.',
  'product.erp.f10':
    'Potraživanja, obveze i izvješća: starosna struktura, skupni podsjetnici za plaćanje, predviđanje novčanog toka, bankovni uvoz Norma 43, glavna knjiga, bruto bilanca, račun dobiti i gubitka te bilanca.',
  'product.erp.f11':
    'Ugrađeno prodajno mjesto (POS): katalog, košarica, čitač crtičnih kodova, naplata gotovinom i karticom, odgođene prodaje i zaključivanje blagajne s obračunom.',
  'product.erp.f12':
    'Dopuštenja po modulu i radnji, tijekovi odobravanja, vanjski priključci (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards i neobavezni Sytue AI uz potvrdu.',
  'product.erp.f13':
    'Zajednički nazivi dostupni su na svih 26 jezika, a neprevedeno polje sprečava pokretanje usluge.',
  'product.erp.f14':
    'Popisi temeljeni na indeksima: prva stranica od dvadeset tisuća redaka poslužuje se za manje od milisekunde.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Preuzimanja — Sytue One za računalo i mobitel',
  'meta.downloads.description':
    'Izvorne aplikacije Sytue One za macOS, Windows, Linux, iOS i Android. Cijeli paket na vašem uređaju, s integracijama svakog sustava.',
  'downloads.overline': 'Aplikacije',
  'downloads.h1': 'Sytue One na vašem uređaju',
  'downloads.intro':
    'Prave aplikacije za računalo i mobitel: instaliraju se, rade 100 % bez interneta i bez potrebe za računom (povezivanje sa Sytueom je neobavezno, uz vođeni prijenos lokalnih podataka), šalju obavijesti sustava i otvaraju datoteke izravno s vašeg uređaja.',
  'downloads.desktop.title': 'Računalo',
  'downloads.desktop.body':
    'Izvorne aplikacije koje svoje sučelje crtaju izravno grafičkom karticom — bez ugrađenog preglednika, uz brzo pokretanje, potpisana automatska ažuriranja, interaktivne widgete sustava i potpuni rad bez interneta.',
  'downloads.apps.title': 'Samo ono što vam treba',
  'downloads.apps.body':
    'Sytue One obuhvaća cijeli radni dan. Ako želite samo disk, Sytue Drive instalira se zasebno.',
  'downloads.includes': 'Uključuje:',
  'downloads.mobile.title': 'Mobitel',
  'downloads.mobile.body':
    'Izvorne aplikacije za iOS i Android s načinom rada bez interneta, interaktivnim widgetima početnog zaslona, obavijestima sustava, podrškom za Apple Pencil i S Pen te prilagodljivim prikazom za tablete i preklopne uređaje.',
  'downloads.selfhost.title': 'Ima li vaša organizacija vlastitu domenu?',
  'downloads.selfhost.body':
    'Izvorne aplikacije spajaju se na sytue.eu. Ako vaša organizacija ima vlastitu instalaciju, prijavite se u pregledniku na njezinoj domeni: paket na webu radi jednako.',
  'downloads.yourSystem': 'Vaš sustav',
  'downloads.signInToGet': 'Prijavite se za preuzimanje',
  'downloads.direct': 'Preuzmi {format}',
  'downloads.checksums': 'Provjeri SHA-256 kontrolne zbrojeve',
  'downloads.store': 'Pogledaj u trgovini {format}',
  'downloads.soon': 'Uskoro u trgovini {format}',
  'downloads.browser.text':
    'Više volite preglednik? Cijeli paket radi jednako na webu, bez instalacije:',
  'downloads.browser.link': 'otvorite Sytue One',
  'platform.macos.req': 'macOS 11 ili noviji · Apple Silicon i Intel',
  'platform.windows.req': 'Windows 10 ili noviji · 64-bitni',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bitni (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bitni',
  'platform.ios.req': 'iOS 14 ili noviji',
  'platform.android.req': 'Android 6.0 ili noviji',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Svaka aplikacija u paketu naša je vlastita usluga, izgrađena na otvorenim, objavljenim protokolima.',
  'footer.products': 'Proizvodi',
  'footer.resources': 'Resursi',
  'footer.legal': 'Pravne informacije',
  'footer.suite': 'Paket',
  'footer.downloads': 'Preuzmite aplikacije',
  'footer.sales': 'Obratite se prodaji',
  'footer.privacy': 'Privatnost i GDPR',
  'footer.accessibility': 'Pristupačnost',
  'footer.openSource': 'Otvoreni kod',
  'footer.legalNotice': 'Pravna obavijest',
  'footer.terms': 'Uvjeti',
  'footer.copyright':
    '© {year} Sytue · Podaci smješteni u EU-u (Scaleway fr-par / nl-ams · vlastita zona u Madridu).',
  'footer.privacyNotice':
    'Ne prodajemo vaše podatke niti ih ustupamo trećim stranama. Ne koristimo ih za profiliranje, za oglašavanje ni za treniranje ili poboljšavanje naših ili bilo čijih usluga. Šifrirani su u prijenosu i u mirovanju te napuštaju našu europsku infrastrukturu samo u mjeri nužnoj za naplatu, za obavijesti dok je aplikacija zatvorena (usluga push vidi samo vaš uređaj i vrijeme, nikad sadržaj) i u integracijama koje uključite, u kojima će vas treća strana pitati za odobrenje podataka koje će upotrijebiti.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Stranica nije pronađena — Sytue One',
  'notFound.overline': 'Pogreška 404',
  'notFound.title': 'Ova stranica nije pronađena',
  'notFound.body':
    'Poveznica se možda promijenila. Vratite se na početnu stranicu ili istražite paket.',
  'notFound.home': 'Natrag na početnu',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Pravna obavijest — Sytue One',
  'meta.legal.description':
    'Identifikacijski podaci vlasnika www.sytue.eu i usluge Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Pravna obavijest',
  'aviso.intro':
    'U skladu s člankom 10. španjolskog Zakona 34/2002 od 11. srpnja o uslugama informacijskog društva i elektroničkoj trgovini (LSSI), ovo su identifikacijski podaci vlasnika ovog web-mjesta i usluge Sytue One.',
  'aviso.review.body':
    'Registarski podaci u ovoj obavijesti provjereni su u trgovačkom registru. Ostatak teksta u postupku je pravne provjere i njegova se formulacija može promijeniti, a da se ne promijeni ono što opisuje.',
  'aviso.owner.title': 'Vlasnik',
  'aviso.owner.name': 'Tvrtka',
  'aviso.owner.form': 'Pravni oblik',
  'aviso.owner.formValue':
    'Jednostavno društvo s ograničenom odgovornošću s jednim članom (sociedad limitada unipersonal) prema španjolskom pravu',
  'aviso.owner.nif': 'Porezni identifikacijski broj (NIF)',
  'aviso.owner.address': 'Sjedište',
  'aviso.owner.registry': 'Upis u registar',
  'aviso.owner.registryValue':
    'Trgovački registar u Madridu (Registro Mercantil de Madrid), odjeljak 8, list M-887153, upis 1',
  'aviso.owner.email': 'E-pošta',
  'aviso.owner.web': 'Web-mjesto',
  'aviso.scope.title': 'Svrha',
  'aviso.scope.body':
    'Ovo web-mjesto predstavlja paket Sytue One i omogućuje pristup njegovim aplikacijama. Korištenje usluge uređeno je Uvjetima pružanja usluge, a obrada osobnih podataka Pravilima privatnosti; poveznice na oba dokumenta nalaze se u podnožju svake stranice.',
  'aviso.ip.title': 'Intelektualno i industrijsko vlasništvo',
  'aviso.ip.body':
    'Sadržaj ovog web-mjesta (tekstovi, dizajn, kod te žigovi i logotipi Sytue i Sytue One) pripada tvrtki Sytue Projects, S.L. ili se koristi uz licenciju. Nazivi proizvoda trećih strana prikazani kao reference za kompatibilnost žigovi su njihovih nositelja.',
  'aviso.liability.title': 'Odgovornost',
  'aviso.liability.body':
    'Sytue Projects, S.L. nastoji održavati ovo web-mjesto dostupnim i ažurnim, ne jamčeći izostanak prekida ili pogrešaka. Ne odgovara za sadržaj web-mjesta trećih strana na koja upućuje.',
  'aviso.law.title': 'Mjerodavno pravo',
  'aviso.law.body':
    'Ova je obavijest uređena španjolskim pravom. Potrošači zadržavaju prava i nadležnost koje im daje pravo države boravišta u Europskoj uniji.',
  'aviso.updated': 'Posljednje ažuriranje: rujan 2026.',
  'meta.accessibility.title': 'Izjava o pristupačnosti — Sytue One',
  'meta.accessibility.description':
    'Koliko su pristupačni paket Sytue One i ovo web-mjesto, što mjerimo, što još nedostaje i kako nam to javiti.',
  'a11y.title': 'Izjava o pristupačnosti',
  'a11y.intro':
    'Sytue želi da svaka osoba može koristiti Sytue One i ovo web-mjesto, bez obzira na pomoćnu tehnologiju koju koristi. Ova se izjava odnosi na www.sytue.eu i web-aplikacije paketa.',
  'a11y.standard.title': 'Standard kojim se vodimo',
  'a11y.standard.body':
    'Dizajniramo i razvijamo prema WCAG-u 2.1, razina AA, na koju upućuju europska norma EN 301 549 i Europski akt o pristupačnosti (Direktiva (EU) 2019/882).',
  'a11y.status.title': 'Stanje usklađenosti',
  'a11y.status.body':
    'Djelomično usklađeno: većina paketa ispunjava standard, a dijelovi navedeni u nastavku još ga ne ispunjavaju u potpunosti. Neovisna revizija još nije naručena.',
  'a11y.measures.title': 'Što činimo da to postignemo',
  'a11y.measures.design':
    'Jedan sustav dizajna za cijeli paket: boje teksta s provjerenim kontrastom, vidljiv fokus na svakoj kontroli i upravljanje izbornicima, dijalozima i popisima s pomoću tipkovnice.',
  'a11y.measures.ci':
    'Automatske provjere pristupačnosti (Lighthouse) izvode se u integracijskom procesu pri svakoj promjeni javnog web-mjesta.',
  'a11y.measures.system':
    'Sučelje prati postavke vašeg sustava: tamnu ili svijetlu temu, smanjeno kretanje i veličinu teksta, bez fiksnih veličina u pikselima u poljima obrazaca.',
  'a11y.measures.text':
    'Svaka slika, ikona i prazno stanje ima tekstnu alternativu, a svaka stranica navodi svoj jezik kako bi ga čitači zaslona ispravno izgovarali.',
  'a11y.limits.title': 'Poznata ograničenja',
  'a11y.limits.body':
    'Mreža proračunskih tablica, platno slajdova i bilježenje po PDF-u složeni su uređivači na kojima treba još raditi kako bi se mogli u potpunosti koristiti tipkovnicom i čitačem zaslona. Dokumenti i datoteke koje prenesu korisnici prikazuju se kakvi jesu i ne prilagođavamo ih.',
  'a11y.feedback.title': 'Javite nam što ne radi',
  'a11y.feedback.body':
    'Ako vam je nešto u paketu ili na ovom web-mjestu teško ili nemoguće koristiti, pišite nam — istražit ćemo i javiti vam se:',
  'a11y.enforcement.title': 'Ako odgovor nije zadovoljavajući',
  'a11y.enforcement.body':
    'Ako odgovor na prijavljenu prepreku nije zadovoljavajući, možete se obratiti tijelu nadležnom za pristupačnost u vašoj državi u skladu s Europskim aktom o pristupačnosti.',
  'a11y.updated':
    'Ova je izjava sastavljena u rujnu 2026. i preispituje se kad se paket bitno promijeni.',
  'meta.openSource.title': 'Otvoreni kod — Sytue One',
  'meta.openSource.description':
    'Sytue gradi gotovo sve od nule, ali ne izmišlja iznova ono što već dobro radi. Projekti otvorenog koda na kojima se temelji paket.',
  'oss.title': 'Otvoreni kod',
  'oss.intro':
    'Sytue gradi gotovo sve od nule: poštu, uređivače, kalendar. No ne izmišlja iznova ono što već dobro radi. Ovo su projekti otvorenog koda na kojima se temelje pojedini dijelovi paketa.',
  'oss.livekit.body': 'Zvuk i video u stvarnom vremenu za pozive u Sytue Rooms rade na LiveKitu.',
  'oss.postgres.body':
    'Svaka usluga paketa pohranjuje svoje podatke u PostgreSQL, jednu bazu podataka po organizaciji.',
  'meta.privacy.title': 'Privatnost i GDPR — Sytue One',
  'meta.privacy.description':
    'Kako Sytue One obrađuje osobne podatke: voditelj obrade, podaci, pravne osnove, čuvanje, izvršitelji obrade, sigurnost, međunarodni prijenosi i vaša prava prema GDPR-u.',
  'legal.overline': 'Pravne informacije',
  'legal.updated': 'Posljednje ažuriranje: srpanj 2026.',
  'legal.review.title': 'U postupku pravne provjere.',
  'privacy.title': 'Privatnost i GDPR',
  'privacy.review.body':
    'Ova pravila točno opisuju kako danas obrađujemo podatke. Konkretni rokovi čuvanja bit će dopunjeni u konačnoj verziji, koju će pregledati naš pravni tim.',
  'privacy.controller.title': 'Voditelj obrade',
  'privacy.controller.body':
    'Sytue Projects, S.L. (španjolski porezni broj B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španjolska; upisan u Trgovački registar u Madridu, odjeljak 8, list M-887153), kao pružatelj paketa Sytue One, voditelj je obrade podataka računa i organizacija usluge. Kontakt za zaštitu podataka:',
  'privacy.data.title': 'Koje podatke obrađujemo',
  'privacy.data.account.label': 'Podaci o računu:',
  'privacy.data.account.body':
    'ime, adresa e-pošte i organizacija, kojima upravlja Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Sadržaj vaše organizacije:',
  'privacy.data.content.body':
    'e-pošta, datoteke, dokumenti, kalendar i poruke koje vaša organizacija smješta u paket. Taj sadržaj pripada vašoj organizaciji.',
  'privacy.data.technical.label': 'Tehnički podaci o radu:',
  'privacy.data.technical.body':
    'zapisnici pristupa i podaci o vezi potrebni za sigurnost, sprečavanje zlouporabe i rad usluge.',
  'privacy.data.note':
    'Ne prodajemo podatke niti ih upotrebljavamo za oglašavanje. Infrastruktura i pohrana kojima upravlja Sytue nalaze se u Europskoj uniji (Scaleway, regije fr-par i nl-ams te lokalna infrastruktura u Madridu), uz šifriranje u prijenosu (TLS 1.3) i mirovanju. Veze s vanjskim uslugama šalju podatke koje odobrite njihovom pružatelju, u skladu s njegovom lokacijom i uvjetima.',
  'privacy.basis.title': 'Pravna osnova',
  'privacy.basis.body':
    'Obrada se temelji na pravnim osnovama iz članka 6. GDPR-a: izvršenju ugovora o usluzi s vašom organizacijom, našem legitimnom interesu za sigurnost i sprečavanje zlouporabe, ispunjavanju pravnih obveza i, kada se to izričito zatraži, vašoj privoli. Pojedinosti po osnovi i po obradi bit će dio konačnog teksta.',
  'privacy.retention.title': 'Čuvanje',
  'privacy.retention.body':
    'Podatke o računu i sadržaj čuvamo dok vaša organizacija ima aktivnu uslugu. Pri zatvaranju računa ili organizacije podaci se brišu ili anonimiziraju u razumnom roku, osim onoga što moramo čuvati po zakonu (primjerice fakturiranje). Tehnički zapisnici o radu povremeno se brišu. Konkretni rokovi po kategorijama navedeni su u konačnoj verziji. Prijave sadržaja čuvaju se dok su otvorene i brišu se dvanaest mjeseci nakon rješavanja.',
  'privacy.processors.title': 'Izvršitelji i podizvršitelji obrade',
  'privacy.processors.body':
    'Pružatelj naše infrastrukture je Scaleway (regije fr-par i nl-ams), koji djeluje kao izvršitelj obrade i posluje isključivo u Europskoj uniji; osim toga, upravljamo vlastitom zonom u Madridu (Španjolska) u vlastitim prostorima. Za plaćanja pretplata oslanjamo se na Mollie B.V. (Nizozemska), koji obrađuje samo podatke potrebne za plaćanje. Ne koristimo podizvršitelje izvan EGP-a. Popis podizvršitelja bit će objavljen i redovito ažuriran, uz prethodnu obavijest o svakom dodavanju.',
  'privacy.security.title': 'Sigurnost',
  'privacy.security.body':
    'Primjenjujemo tehničke i organizacijske mjere u skladu s GDPR-om: šifriranje u prijenosu (TLS 1.3) i u mirovanju, izolaciju među organizacijama (multi-tenant sa sigurnošću na razini retka), snažnu autentifikaciju (MFA/WebAuthn), bilježenje pristupa i najmanje ovlasti. Nijedan sustav nije nepogrešiv: ako vas povreda zahvati, obavijestit ćemo vas u rokovima propisanima Uredbom.',
  'privacy.cookies.title': 'Kolačići',
  'privacy.cookies.body':
    'Koristimo samo tehničke kolačiće potrebne za jedinstvenu prijavu i sigurnost sesije. Ne koristimo oglašivačke kolačiće niti kolačiće trećih strana za praćenje, pa nema zida privole za praćenje.',
  'privacy.transfers.title': 'Međunarodni prijenosi',
  'privacy.transfers.body':
    'Obrada i smještaj kojima upravlja Sytue odvijaju se u regijama Europske unije. Vanjske veze koje korisnik omogući šalju odobrene podatke njihovom pružatelju; njihova lokacija ovisi o pružatelju i njegovoj konfiguraciji. Obavijesti poslane dok je aplikacija ili preglednik zatvoren također mogu upotrebljavati vanjske usluge. Usluga push uređaja (Google, Mozilla ili Apple, ovisno o vašem pregledniku ili telefonu) vidi anonimni identifikator vašeg uređaja i vrijeme svake obavijesti — nikad sadržaj, koji putuje sveobuhvatno šifriran, a na iOS-u se šalje prazan. Obavijesti možete isključiti i tada ni to ne izlazi.',
  'privacy.rights.title': 'Vaša prava',
  'privacy.rights.body1':
    'GDPR vam daje prava na pristup, ispravak, brisanje, prigovor, ograničenje obrade i prenosivost. Možete ih ostvariti pisanjem na',
  'privacy.rights.body2':
    '; odgovaramo u rokovima propisanima Uredbom. Također imate pravo podnijeti pritužbu',
  'privacy.rights.authority': 'nadzornom tijelu',
  'privacy.dpo.title': 'Službenik za zaštitu podataka (DPO)',
  'privacy.dpo.body':
    'Za sva pitanja o zaštiti podataka ili za kontakt sa službom za zaštitu podataka (DPO):',
  'privacy.minors.title': 'Maloljetnici',
  'privacy.minors.body':
    'Sytue One je usluga za organizacije i profesionalnu upotrebu; nije namijenjen maloljetnicima i svjesno ne prikupljamo podatke maloljetnika.',
  'privacy.changes.title': 'Promjene ovih pravila',
  'privacy.changes.body':
    'Ako ažuriramo ova pravila, promijenit ćemo datum „posljednjeg ažuriranja”, a ako su promjene bitne, obavijestit ćemo vas putem kanala usluge prije nego što stupe na snagu.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Uvjeti pružanja usluge — Sytue One',
  'meta.terms.description':
    'Uvjeti pružanja usluge Sytue One: pružatelj, opseg, računi i organizacije, prihvatljiva upotreba, dostupnost, vaši podaci, intelektualno vlasništvo i mjerodavno pravo.',
  'terms.title': 'Uvjeti pružanja usluge',
  'terms.review.body':
    'Ovi uvjeti opisuju uslugu i njezino korištenje točno onako kako danas radi. Konkretne ugovorne odredbe (razina usluge, odgovornost i nadležnost) bit će dopunjene u konačnoj verziji, koju će pregledati naš pravni tim.',
  'terms.provider.title': 'Tko pruža uslugu',
  'terms.provider.body':
    'Sytue One pruža Sytue Projects, S.L. (španjolski porezni broj B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Španjolska; upisan u Trgovački registar u Madridu, odjeljak 8, list M-887153) s infrastrukture smještene isključivo u Europskoj uniji (Scaleway, regije fr-par i nl-ams, i vlastita zona u Madridu), a usluga je uređena pravom EU-a.',
  'terms.scope.title': 'Opseg usluge',
  'terms.scope.body':
    'Sytue One je paket za produktivnost organizacija: identitet (Sytue ID), e-pošta, datoteke, dokumenti, kalendar, kontakti i poruke s videopozivima. Usluga se ugovara po organizaciji.',
  'terms.accounts.title': 'Računi i organizacije',
  'terms.accounts.body':
    'Svaka organizacija upravlja svojim računima, grupama i dopuštenjima putem Sytue ID-a (SSO + MFA). Administracija organizacije odgovorna je za dodavanje i uklanjanje računa i za način na koji se usluga koristi putem tih računa.',
  'terms.use.title': 'Prihvatljiva upotreba',
  'terms.use.body':
    'Obvezujete se uslugu koristiti zakonito i ne koristiti je za nezakonite aktivnosti, neželjenu poštu, širenje zlonamjernog softvera, povredu prava trećih strana ni za bilo kakvu upotrebu koja ugrožava sigurnost ili dostupnost usluge drugim organizacijama.',
  'terms.availability.title': 'Dostupnost i podrška',
  'terms.availability.body1':
    'Radimo na visokoj dostupnosti i kontinuirano provodimo održavanje i poboljšanja. Konkretne obveze razine usluge (SLA), kada se primjenjuju na vaš plan, utvrđene su u ugovoru o usluzi. Podrška se pruža putem',
  'terms.data.title': 'Vaši podaci',
  'terms.data.body1':
    'Sadržaj koji vaša organizacija smješta u paket pripada vašoj organizaciji. Paket je izgrađen na otvorenim standardima (OIDC, JMAP, CalDAV, CardDAV, WebDAV), pa vaši podaci ostaju prenosivi i možete ih ponijeti sa sobom. Obrada osobnih podataka opisana je na stranici',
  'terms.ip.title': 'Intelektualno vlasništvo',
  'terms.ip.body':
    'Softver Sytue One izvorni je rad tvrtke Sytue i zaštićen je odgovarajućim pravima intelektualnog vlasništva. Zadržavate vlasništvo nad sadržajem koji vaša organizacija smješta u paket; obrađujemo ga samo radi pružanja usluge.',
  'terms.liability.title': 'Odgovornost',
  'terms.liability.body':
    'Ulažemo sav trud u pouzdanu i sigurnu uslugu. Primjenjiva jamstva i ograničenja odgovornosti utvrđena su u ugovoru o usluzi; ništa u ovim uvjetima ne isključuje odgovornosti čije isključenje zakon ne dopušta.',
  'terms.contact.title': 'Ugovaranje i kontakt',
  'terms.contact.body1':
    'Za uvjete ugovaranja, cijene po organizaciji ili bilo koje pitanje o usluzi pišite na',
  'terms.changes.title': 'Promjene',
  'terms.changes.body':
    'Ove uvjete možemo ažurirati kako bismo odrazili promjene usluge ili propisa. Ako su promjene bitne, obavijestit ćemo vas putem kanala usluge prije nego što stupe na snagu i ažurirati datum „posljednjeg ažuriranja”.',
  'terms.law.title': 'Mjerodavno pravo',
  'terms.law.body':
    'Usluga je uređena pravom Europske unije i pravom države pružatelja. Konkretna nadležnost za rješavanje sporova utvrđuje se u konačnom tekstu. Neovisno o tome, zadržavate pravo podnijeti pritužbu nadzornom tijelu za zaštitu podataka.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suvereni europski paket za produktivnost. Identitet, e-pošta, datoteke, dokumenti, kalendar, chat, videopozivi i PaaS, 100 % u EU-u.',
  'seo.org.slogan': 'Vaša produktivnost, suverena i europska.',
  'seo.website.alternateName': 'Sytue One — Europski uredski paket',
  'seo.office.appName': 'Sytue One — Europski uredski paket',
  'seo.software.description':
    'Suvereni europski paket za produktivnost: e-pošta (JMAP), datoteke (WebDAV), zajednički dokumenti, kalendar (CalDAV), kontakti (CardDAV), chat, videopozivi i PaaS. SSO uz Sytue ID.',
  'seo.software.keywords':
    'europski office, europski uredski paket, obrada teksta, proračunske tablice, prezentacije, PDF uređivač, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Jedinstvena prijava (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-pošta, datoteke, dokumenti, kalendar, kontakti, chat i videopozivi',
  'seo.software.f3': 'Platforma za implementaciju i upravljane podatke',
  'seo.software.f4': 'Podaci 100 % u EU-u (Scaleway)',
  'seo.offer.description': 'Besplatno probno razdoblje, bez kartice.',
  'seo.downloads.description':
    'Izvorne aplikacije paketa Sytue One za računalo (macOS, Windows, Linux) i mobitel (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Besplatno',
  'home.pricing.personal.freeStorage': '5 GB, za jednu osobu',
  'home.pricing.personal.freeBody':
    'E-pošta, datoteke, fotografije, dokumenti, kalendar, kontakti, bilješke i sobe. Bez kartice i bez vremenskog ograničenja.',
  'home.pricing.personal.note':
    'Vaša je organizacija vaša e-pošta: bez administracije organizacije, ERP-a ili Dashboardsa, a sve ostalo uključeno, pa i Sytue Admin za vaše integracije i migracije.',
  'home.pricing.personal.cta': 'Stvori besplatni račun',
  'grid.orgOnly': 'Samo za organizacije',
  'grid.enDesarrollo': 'U razvoju',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB po korisniku',
  'home.pricing.paidBody':
    'Za organizacije, ali i za jednu osobu. Cijeli paket, uz Sytue ERP, Sytue Dashboards i Sytue Admin za vođenje vaše organizacije.',
  'home.pricing.thirdParty':
    'Svaki plan omogućuje povezivanje vlastite pohrane: Google Drive, Microsoft OneDrive, S3 spremnik (Scaleway, OVH, Hetzner, Wasabi, MinIO), poslužitelj WebDAV poput Nextclouda ili Internxta, ili vaš NAS u vlastitim prostorima — bez otvorenih priključaka, kroz tunel Sytue. Sigurnosne kopije i oporavak podataka u povezanim pohranama odgovornost su korisnika usluge (vas), a Sytue® je oslobođen svake odgovornosti za gubitak podataka u pohranama povezanima sa Sytue®.',
  'home.pricing.soon': 'Uskoro',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB po korisniku',
  'home.pricing.enterprise.support': 'Uz premium podršku.',
  'home.pricing.education': 'Obrazovne ustanove: 50 % popusta na Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europski uredski paket',
  'home.office.title': 'Europski uredski paket napisan od nule',
  'home.office.body':
    'Docus, Calcus, Diapos i CertiPDF rade na vlastitom uredskom pogonu Sytue — bez tuđih pogona — s izravnom podrškom za DOCX, XLSX, PPTX, ODF i PDF u pregledniku i izvornim aplikacijama.',
  'home.office.cta': 'Istražite europski uredski paket Sytue',
  'productPage.officeSuite.title': 'Dio europskog uredskog paketa Sytue',
  'productPage.officeSuite.body':
    'Dokumenti, proračunske tablice, prezentacije i PDF dijele isti europski pogon, pohranu na Driveu i zajedničko uređivanje u stvarnom vremenu.',
  'productPage.officeSuite.link': 'Pogledajte cijeli europski uredski paket',
  'meta.office.title': 'Europski uredski paket — Sytue One (100 % u EU)',
  'meta.office.description':
    'Sytue One je suvereni europski uredski paket u EU: dokumenti, tablice, prezentacije, PDF, pošta i Drive. Kompatibilan s Wordom, Excelom, PowerPointom i ODF-om.',
  'office.overline': 'Europski uredski paket',
  'office.h1': 'Europski uredski paket izgrađen od nule u EU',
  'office.intro':
    'Dokumenti, proračunske tablice, prezentacije i PDF u jednom suverenom europskom uredskom paketu s e-poštom, datotekama u oblaku, kalendarom i videopozivima. Otvarajte i spremajte datoteke Word, Excel, PowerPoint i OpenDocument u pregledniku ili u izvornim aplikacijama.',
  'office.note':
    'Besplatan osobni plan (5 GB, bez kartice). Vlastiti pogon. 100 % EU infrastruktura.',
  'office.apps.title': 'Četiri uredska uređivača i cjelovito radno okruženje',
  'office.apps.subtitle':
    'Svaki je uređivač napisan od nule u Sytueu i automatski sprema na europski Drive uz povijest verzija i uređivanje u stvarnom vremenu.',
  'office.apps.docs.summary':
    'Obrada teksta sa stilovima, tablicama, referencama, cirkularnim pismima, praćenjem promjena i izvozom u DOCX, ODT i PDF.',
  'office.apps.sheets.summary':
    'Proračunske tablice s formulama, zaokretnim tablicama, grafikonima, Solverom, makronaredbama i punom kompatibilnošću s XLSX, ODS i PDF.',
  'office.apps.slides.summary':
    'Prezentacije s temama organizacije, SmartArtom, prikazom za izlagača i izvozom u PPTX, ODP i PDF.',
  'office.apps.pdf.summary':
    'Izvorni PDF preglednik i uređivač: bilješke, obrasci, potpisi, trajno zatamnjivanje i organizacija stranica.',
  'office.connected.title': 'Ostatak ureda, ugrađen od početka',
  'office.compat.title': 'Otvoreni formati i stvarna uredska kompatibilnost',
  'office.compat.subtitle':
    'Radite bez zapreka s datotekama Microsoft Office i OpenDocument bez odricanja od europske suverenosti podataka i otvorenih standarda.',
  'office.compat.colApp': 'Aplikacija',
  'office.compat.colRole': 'Uredska funkcija',
  'office.compat.colFormats': 'Kompatibilni formati i standardi',
  'office.compat.docsRole': 'Tekstualni dokumenti',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Proračunske tablice',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentacije',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF dokumenti',
  'office.compat.pdfFormats': 'PDF (ISO 32000), obrasci, bilješke, potpisi, zatamnjivanje',
  'office.compat.suiteRole': 'E-pošta, datoteke, kalendar i kontakti',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migracija s Microsoft 365 i Google Workspacea',
  'office.pillars.title': 'Zašto Sytue kao europski uredski paket',
  'office.pillars.engine.title': 'Vlastiti europski uredski pogon',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos i CertiPDF izvorni su softver koji je od nule u EU razvila tvrtka Sytue Projects, S.L. — bez prepakiranja tuđih pogona.',
  'office.pillars.eu.title': '100 % smješteno u Europskoj uniji',
  'office.pillars.eu.body':
    'Svi podaci ostaju u europskim regijama Scalewaya (Pariz i Amsterdam) i našoj lokalnoj zoni u Madridu u skladu s GDPR-om, bez podizvršitelja izvan EGP-a i bez oglasnih profila.',
  'office.pillars.native.title': 'Web i prave izvorne aplikacije',
  'office.pillars.native.body':
    'Radite u bilo kojem pregledniku ili instalirajte izvorne aplikacije za Windows, macOS, Ubuntu i Linux te mobilne aplikacije za iOS i Android.',
  'office.pillars.migration.title': 'Vođena migracija i vlastita pohrana',
  'office.pillars.migration.body':
    'Prenesite poštu, datoteke, kalendare i kontakte s Microsoft 365 ili Google Workspacea, ili povežite Google Drive, Microsoft OneDrive, Nextcloud, S3 ili lokalni NAS.',
  'office.faq.title': 'Česta pitanja o europskom uredskom paketu Sytue',
  'office.faq.q1': 'Što uključuje europski uredski paket Sytue One?',
  'office.faq.a1':
    'Sytue One objedinjuje četiri vlastita uređivača — Sytue Docus, Sytue Calcus, Sytue Diapos i Sytue CertiPDF — zajedno sa Sytue Mailom, Driveom, Calendarom, Contactsom, Notepadsom, Roomsima i Sytue ID-om uz jednu prijavu.',
  'office.faq.q2':
    'Je li kompatibilan s Microsoft Officeom (Word, Excel, PowerPoint) i OpenDocumentom?',
  'office.faq.a2':
    'Da. Docus, Calcus i Diapos otvaraju, uređuju i izvoze formate Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) i PDF. CertiPDF izvorno podržava standard PDF ISO 32000.',
  'office.faq.q3': 'Je li ovaj europski uredski paket besplatan ili koliko stoji?',
  'office.faq.a3':
    'Dostupan je trajan besplatni plan za jednu osobu s 5 GB pohrane, bez kartice i bez vremenskog ograničenja. Za organizacije Pro stoji 5 € po osobi mjesečno (200 GB, 50 % popusta za obrazovanje), a Enterprise 25 € (1 TB), bez PDV-a.',
  'office.faq.q4': 'Po čemu se uredski pogon Sytue razlikuje od drugih europskih paketa?',
  'office.faq.a4':
    'Sytue ne prepakira niti razdvaja tuđe uredske pogone. Svaki uređivač — Docus, Calcus, Diapos i CertiPDF — i svaka usluga izvorni su europski softver na otvorenim protokolima.',
  'office.faq.q5': 'Gdje se pohranjuju dokumenti i kako se poštuje GDPR?',
  'office.faq.a5':
    'Sva upravljana infrastruktura radi isključivo u EU: regije Scaleway u Parizu (fr-par) i Amsterdamu (nl-ams) te vlastita zona u Madridu. Podaci su šifrirani u prijenosu (TLS 1.3) i u mirovanju te se nikad ne prodaju niti koriste za oglašavanje ili treniranje AI-ja.',
  'office.faq.q6': 'Radi li u pregledniku i kao aplikacija za Windows, macOS i Linux?',
  'office.faq.a6':
    'Da. Cijeli paket radi u modernim preglednicima s uređivanjem u stvarnom vremenu te nudi izvorne instalacijske pakete za Windows, macOS, Ubuntu/Debian i Linux i aplikacije za iOS i Android.',
  'office.faq.q7': 'Kako organizacija može prijeći s Microsoft 365 ili Google Workspacea?',
  'office.faq.a7':
    'Sytue Admin sadrži alate za prijenos pošte, datoteka, kalendara i kontakata s Microsoft 365 ili Google Workspacea, a svaki plan omogućuje i povezivanje Google Drivea, Microsoft OneDrivea, Nextcloud/WebDAV-a, S3-a ili lokalnog NAS-a.',
};
