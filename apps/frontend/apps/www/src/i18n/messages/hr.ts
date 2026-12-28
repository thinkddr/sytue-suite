/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hr: AppCatalog<typeof en> = {
  'skip.content': 'Preskoči na sadržaj',
  'nav.products': 'Proizvodi',
  'nav.sovereignty': 'Suverenost',
  'nav.standards': 'Otvoreni standardi',
  'nav.pricing': 'Cijene',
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
    'Ugovor o obradi, evidencija aktivnosti obrade, postupak za zahtjeve ispitanika i rokovi čuvanja. Šifrirano u prijenosu (TLS 1.3) i u mirovanju.',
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
  'grid.discover': 'Saznajte više',
  'product.mail.blurb': 'Privatna, europska e-pošta preko JMAP-a — bez praćenja i bez oglasa.',
  'product.drive.blurb': 'Datoteke i suradnja pod vašim vlastitim brendom.',
  'product.docs.blurb':
    'Dokumenti, proračunske tablice i prezentacije sa zajedničkim uređivanjem u stvarnom vremenu.',
  'product.calendar.blurb': 'Kalendar CalDAV povezan s ostatkom paketa.',
  'product.contacts.blurb': 'Kontakti CardDAV, dijeljeni u cijeloj vašoj organizaciji.',
  'product.notes.blurb':
    'Bilježnice u koje stane sve: tekst, datoteke, događaji, cijeli dokumenti.',
  'product.photos.blurb':
    'Galerija i uređivač fotografija: izvornici u Driveu, izmjene kao recept.',
  'product.rooms.blurb': 'Kanali, poruke i timski videopozivi na jednom mjestu.',
  'product.cast.blurb':
    'Video na zahtjev i prijenos uživo: prenesite, emitirajte i dijelite, u EU-u.',
  'product.pages.blurb':
    'Web-stranice i web-trgovine za vaše poslovanje, oblikovane po vašoj mjeri i objavljene u EU-u.',
  'product.bases.blurb': 'Zajedničke relacijske tablice za klijente, narudžbe ili zalihe, u EU.',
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
  'product.mail.p1': 'Brza ulazna pošta s nitima, oznakama, filtrima i pretraživanjem.',
  'product.mail.p2': 'Prilaganje datoteka izravno iz Sytue Drivea.',
  'product.mail.p3': 'Pretvaranje e-poruke u događaj u Calendaru.',
  'product.mail.p4':
    'Šifrirano u prijenosu (TLS 1.3). Infrastruktura Sytuea nalazi se u EU-u. Lokacija vanjskih usluga ovisi o njihovu pružatelju.',
  'product.drive.tagline': 'Vaše datoteke i suradnja pod brendom vaše organizacije.',
  'product.drive.standard': 'WebDAV (otvoreni standard)',
  'product.drive.p1':
    'Prijenos, organizacija i dijeljenje uz kontrolirane poveznice (dopuštenja i istek).',
  'product.drive.p2': 'Pretpregled dokumenata i slika izravno na stranici.',
  'product.drive.p3': 'Prilaganje u Mailu bez dupliciranja datoteke.',
  'product.drive.p4': 'Pohrana na S3 u europskim regijama.',
  'product.docs.tagline':
    'Dokumenti, proračunske tablice i prezentacije sa zajedničkim uređivanjem u stvarnom vremenu.',
  'product.docs.standard': 'Zajedničko uređivanje u stvarnom vremenu',
  'product.docs.p1': 'Pišite zajedno, uz prisutnost uživo i trenutačne promjene.',
  'product.docs.p2': 'Proračunske tablice s formulama i uvjetnim oblikovanjem.',
  'product.docs.p3': 'Prezentacije s vašim brendom.',
  'product.docs.p4': 'Sve spremljeno u vašem europskom Driveu.',
  'product.calendar.tagline': 'Vaš kalendar, povezan s ostatkom paketa.',
  'product.calendar.standard': 'CalDAV (otvoreni standard)',
  'product.calendar.p1': 'Prikazi dana, tjedna i mjeseca.',
  'product.calendar.p2': 'Ponavljajući događaji i podsjetnici.',
  'product.calendar.p3': 'Stvaranje događaja izravno iz e-poruke u Mailu.',
  'product.calendar.p4': 'Radi sa svakim klijentom CalDAV.',
  'product.contacts.tagline': 'Kontakti vaše organizacije, dijeljeni i prenosivi.',
  'product.contacts.standard': 'CardDAV (otvoreni standard)',
  'product.contacts.p1': 'Zajednički adresar za cijelu organizaciju.',
  'product.contacts.p2': 'Uvoz i izvoz u formatu vCard.',
  'product.contacts.p3': 'Spajanje duplikata bez gubitka podataka.',
  'product.contacts.p4': 'Radi sa svakim klijentom CardDAV.',
  'product.notes.tagline': 'Sve što želite sačuvati, na jednom mjestu i u vašim rukama.',
  'product.notes.standard': 'Vlastiti model na otvorenim standardima (vlastiti REST API)',
  'product.notes.p1': 'Ugniježđene bilježnice na slobodnom platnu, u stupcima ili kao popis.',
  'product.notes.p2':
    'Bilješke svih vrsta: tekst, zadaci, poveznice, datoteke, događaji iz Calendara, dokumenti iz Docsa.',
  'product.notes.p3': 'Sveobuhvatno šifriranje: zaporka nikad ne napušta vaš preglednik.',
  'product.notes.p4': 'Vi odlučujete što ulazi u pretraživanje — i što nikad.',
  'product.rooms.tagline': 'Kanali, poruke i timski videopozivi, objedinjeni.',
  'product.rooms.standard': 'Poruke i pozivi u stvarnom vremenu',
  'product.rooms.p1': 'Kanali po timu ili projektu.',
  'product.rooms.p2': 'Videopoziv ugrađen u svaki kanal.',
  'product.rooms.p3': 'Spominjanja i obavijesti objedinjeni u cijelom paketu.',
  'product.rooms.p4': 'Pretraživa povijest s bilo kojeg mjesta u Sytue Oneu.',
  'product.cloud.p4': 'Prilagođene domene s automatskim TLS-om.',
  'product.cloud.p3': 'Upravljana pohrana S3 i funkcije.',
  'product.cloud.p2': 'Baza podataka Postgres s automatskim REST API-jem.',
  'product.cloud.p1': 'Pretpregled za svaki PR i trenutačno vraćanje.',
  'product.cloud.standard': 'PaaS izvorno izgrađen za Kubernetes',
  'product.cloud.tagline': 'Vaš kod implementiran i podaci upravljani u Europskoj uniji.',
  'product.id.tagline': 'Jedan identitet za cijeli paket. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otvoreni standard)',
  'product.id.p1': 'Jedinstvena prijava u sve proizvode.',
  'product.id.p2': 'MFA i pristupni ključevi (WebAuthn).',
  'product.id.p3': 'Automatska dodjela pristupa (SCIM) iz vašeg imenika.',
  'product.id.p4': 'Profil i sigurnost na jednom mjestu.',
  'product.one.tagline': 'Cijeli Sytue One na jedan klik, kroz ista vrata.',
  'product.one.standard': 'Jedna prijava (Sytue ID) za cijeli paket',
  'product.one.p1': 'Pokretač sa svim vašim aplikacijama i onima koje poveže vaša organizacija.',
  'product.one.p2': 'Pretraživanje cijelog paketa (⌘K) s bilo kojeg zaslona.',
  'product.one.p3':
    'Današnji raspored i nepročitana pošta na naslovnici, uz nedavne aktivnosti u paketu i vaše obavijesti.',
  'product.one.p4': 'Povežite svoje uređaje i preuzmite izvorne aplikacije.',
  'product.sheets.tagline': 'Brojke koje imaju smisla, u tablici koja radi s vama.',
  'product.sheets.standard': 'Formati ODF/OOXML i zajedničko uređivanje u stvarnom vremenu',
  'product.sheets.p1': 'Formule, uvjetno oblikovanje i provjera valjanosti podataka.',
  'product.sheets.p2': 'Uvezite vanjske podatke i postavljajte upite bez napuštanja tablice.',
  'product.sheets.p3': 'Grafikoni, minigrafikoni, rezači i tablice podataka.',
  'product.sheets.p4': 'Izvoz u ODS i XLSX; otvaranje datoteka programa Excel.',
  'product.slides.tagline': 'Ispričajte priču; slajd prati tempo.',
  'product.slides.standard': 'Formati ODF/OOXML i zajedničko uređivanje u stvarnom vremenu',
  'product.slides.p1': 'Teme prezentacija s identitetom vaše organizacije.',
  'product.slides.p2': 'Prikaz za izlagača s bilješkama i sljedećim slajdom.',
  'product.slides.p3': 'Slike, oblici, grafikoni i SmartArt.',
  'product.slides.p4': 'Izvoz u ODP, PPTX i PDF; otvaranje datoteka programa PowerPoint.',
  'product.pdf.tagline': 'PDF od početka do kraja, u vašem pregledniku.',
  'product.pdf.standard': 'PDF (ISO 32000) sa standardnim bilješkama i obrascima',
  'product.pdf.p1': 'Isticanje, podcrtavanje, komentari i crtanje po dokumentu.',
  'product.pdf.p2': 'Obrasci: ispunjavanje polja ili izrada vlastitih.',
  'product.pdf.p3': 'Spajanje, izdvajanje, zakretanje, numeriranje i vodeni žig.',
  'product.pdf.p4': 'Ploča s potpisima, trajno zatamnjivanje i dokumenti zaštićeni zaporkom.',
  'product.console.tagline': 'Upravljajte paketom s jednog zaslona.',
  'product.console.standard': 'SCIM, SAML i OpenID Connect (otvoreni standardi)',
  'product.console.p1': 'Osobe, grupe (i dinamičke) i uloge.',
  'product.console.p2': 'SSO s vašim pružateljem i dodjela pristupa putem SCIM-a.',
  'product.console.p3': 'Pravila uvjetnog pristupa, uređaji i povlašteni pristup uz odobrenje.',
  'product.console.p4': 'Revizijski zapisnik koji možete izvesti u svoj SIEM i pravna zadržavanja.',
  'product.erp.tagline': 'Cijeli ERP, s katalogom modela kao datotekom podataka.',
  'product.erp.standard': 'Dvojno knjigovodstvo, katalog modela u JSON-u i jedan REST API',
  'product.erp.p1':
    'Dvadeset i četiri modula i trideset i šest modela: kontakti, prodaja, nabava, skladište, proizvodnja, fakturiranje, računovodstvo, projekti i ljudski resursi.',
  'product.erp.p2':
    'Dodavanje modula znači pisanje datoteke JSON: bez migracije, bez nove rute i bez rada na sučelju.',
  'product.erp.p3':
    'Novac se pohranjuje u cijelim centima, nikad u pomičnom zarezu, a ravnotežu jamči baza podataka.',
  'product.erp.p4':
    'Proknjižene stavke su nedodirljive: ispravljaju se novom stavkom, i to razlikuje glavnu knjigu od proračunske tablice.',
  'product.one.f1':
    'Pokretač s aplikacijama paketa i aplikacijama trećih strana koje poveže vaša organizacija.',
  'product.one.f2': 'Brze radnje: napiši e-poruku, novi dokument, prenesi u Drive, stvori događaj.',
  'product.one.f3':
    'Nedavno u cijelom paketu: posljednje stavke iz Drivea, Docusa, Maila ili Roomsa.',
  'product.one.f4':
    'Globalno pretraživanje tipkama ⌘K ili Ctrl K, s rezultatima iz svih aplikacija.',
  'product.one.f5': 'Centar za obavijesti i prisutnost zajednički za cijeli paket.',
  'product.one.f6':
    'Povezivanje uređaja: profil za iPhone i Mac, Android i računalo, u dva koraka.',
  'product.one.f7': 'Preuzimanja izvornih aplikacija za računalo i mobitel.',
  'product.one.f8': 'Pomoćnik dobrodošlice koji priprema organizaciju bez priručnika.',
  'product.mail.f1': 'Niti razgovora s čitanjem, odgovorom i prosljeđivanjem jednim klikom.',
  'product.mail.f2':
    'Mape, obojene oznake i pretraživanje s operatorima (from:, has:attachment, is:unread…).',
  'product.mail.f3': 'Automatska pravila koja poštu pri dolasku arhiviraju, označe ili premjeste.',
  'product.mail.f4': 'Zakazano slanje i „Poništi slanje”.',
  'product.mail.f5': 'Potpisi, pseudonimi adresa i automatski odgovor o odsutnosti.',
  'product.mail.f6': 'Dijeljeni i delegirani sandučići s dopuštenjima za čitanje i slanje.',
  'product.mail.f7':
    'Uređivač oblikovanog teksta s privicima iz Sytue Drivea bez dupliciranja datoteka.',
  'product.mail.f8':
    'Udaljeni sadržaj zadano je blokiran: nitko ne saznaje kada otvorite e-poruku.',
  'product.mail.f9': 'Potpisana pošta (PGP i S/MIME) prepoznaje se i označava; TLS u prijenosu.',
  'product.mail.f10':
    'Pristup i iz Thunderbirda, Outlooka, Apple Maila ili s telefona, uz zaporke aplikacija.',
  'product.mail.f11':
    'Adrese kao oznake, adresar Contactsa na jedan klik i upozorenje ako napišete „u privitku” bez privitka.',
  'product.mail.f12':
    'Pravila izravno iz otvorene e-poruke, pražnjenje smeća odjednom i tipkovni prečaci uz „?”.',
  'product.drive.f1': 'Moj disk, timski diskovi, podijeljeno sa mnom, nedavno, favoriti i smeće.',
  'product.drive.f2':
    'Prijenos povlačenjem; mape, premještanje, kopiranje, preimenovanje i višestruki odabir.',
  'product.drive.f3':
    'Poveznice za dijeljenje s dvije razine (pregled ili uređivanje), zaporkom i istekom.',
  'product.drive.f4': 'Povijest verzija s vraćanjem.',
  'product.drive.f5': 'Pretpregled dokumenata, slika i PDF-ova bez preuzimanja.',
  'product.drive.f6':
    'Otvaranje i uređivanje uredskih dokumenata u Docusu, Calcusu i Diaposu; PDF-ova u CertiPDF-u.',
  'product.drive.f7':
    'Oznake osjetljivosti koje blokiraju javne poveznice tamo gdje im nije mjesto.',
  'product.drive.f8': 'Dijeljenje u kanal Roomsa ili prilaganje u Mailu bez dupliciranja datoteke.',
  'product.drive.f9':
    'Pristup putem WebDAV-a i klijent za računalo za pregled datoteka na računalu.',
  'product.drive.f10': 'Pohrana S3 u europskim regijama, s kvotom uvijek na vidiku.',
  'product.docs.f1':
    'Zajedničko uređivanje u stvarnom vremenu, uz prisutnost i bez međusobnog ometanja.',
  'product.docs.f2': 'Vrpca s karticama: Polazno, Umetanje, Reference, Skupno slanje i Pregled.',
  'product.docs.f3': 'Tablice, slike, oblici, SmartArt, grafikoni, simboli i vodeni žigovi.',
  'product.docs.f4': 'Reference: sadržaj, fusnote, citati i bibliografija.',
  'product.docs.f5': 'Skupno slanje: spajanje podataka za pisma i naljepnice.',
  'product.docs.f6': 'Komentari u nitima, pregled promjena i verzije.',
  'product.docs.f7':
    'Neobavezni pomoćnik s umjetnom inteligencijom za preoblikovanje, prijevod ili sažimanje, samo ako ga vaša organizacija omogući.',
  'product.docs.f8': 'Izvoz u ODT, DOCX i PDF; otvaranje datoteka programa Word iz Drivea.',
  'product.docs.f9': 'Zaglavlja, podnožja, numeriranje stranica i blokovi za višekratnu upotrebu.',
  'product.docs.f10': 'Automatsko spremanje u vaš europski Drive, s poviješću.',
  'product.docs.f11':
    'Preuzimanje s naslovnice kao PDF, HTML, Markdown, OpenDocument ili Microsoft Office.',
  'product.sheets.f1': 'Formule s kontekstnom pomoći i trenutačnim ponovnim izračunom.',
  'product.sheets.f2':
    'Uvjetno oblikovanje, provjera valjanosti podataka i oblici brojeva prema regionalnim postavkama.',
  'product.sheets.f3': 'Grafikoni raznih vrsta, minigrafikoni i rezači.',
  'product.sheets.f4': 'Tablice podataka sa zbrojevima i sortiranjem; zaokretna tablica.',
  'product.sheets.f5': 'Vanjski podaci: povežite izvor i postavljajte upite iz tablice.',
  'product.sheets.f6': 'Rješavač za pronalaženje vrijednosti koja ispunjava cilj.',
  'product.sheets.f7': 'Makronaredbe za automatizaciju ponavljajućih zadataka.',
  'product.sheets.f8': 'Suradnja u stvarnom vremenu s prisutnošću i komentarima.',
  'product.sheets.f9': 'Filtri, rezači i pretraživanje unutar tablice.',
  'product.sheets.f10': 'Izvoz u ODS, XLSX i PDF; otvaranje datoteka programa Excel iz Drivea.',
  'product.slides.f1': 'Teme i palete usklađene s brendom vaše organizacije.',
  'product.slides.f2': 'Platno s oblicima, slikama, grafikonima, SmartArtom i poveznim crtama.',
  'product.slides.f3': 'Izlaganje preko cijelog zaslona s prikazom za izlagača i bilješkama.',
  'product.slides.f4': 'Suradnja u stvarnom vremenu s prisutnošću i komentarima.',
  'product.slides.f5': 'Slajdovi s pozadinama, plakatima i rasporedima.',
  'product.slides.f6': 'Izvoz u ODP, PPTX i PDF.',
  'product.slides.f7': 'Otvaranje datoteka programa PowerPoint iz Drivea.',
  'product.slides.f8': 'Automatsko spremanje s verzijama.',
  'product.pdf.f1':
    'Brzi preglednik sa strukturom, minijaturama, pretraživanjem i zumiranjem na stranicu ili širinu.',
  'product.pdf.f2':
    'Bilješke: isticanje, podcrtavanje, precrtavanje, komentari, crtanje, oblici, strelice i žigovi.',
  'product.pdf.f3': 'Tekstni okviri, mjerenja i snimke područja.',
  'product.pdf.f4': 'Obrasci: ispunjavanje postojećih polja ili dodavanje vlastitih.',
  'product.pdf.f5': 'Ploča za potpisivanje dokumenata.',
  'product.pdf.f6':
    'Trajno zatamnjivanje: označeni sadržaj nestaje iz datoteke, a ne samo iz prikaza.',
  'product.pdf.f7':
    'Stranice: spajanje, izdvajanje, brisanje, zakretanje, numeriranje (i Bates), zaglavlja i podnožja.',
  'product.pdf.f8': 'Vodeni žig, pozadina i metapodaci koji se mogu uređivati.',
  'product.pdf.f9': 'Dokumenti i dopuštenja zaštićeni zaporkom.',
  'product.pdf.f10': 'Čitanje naglas i komentari u nitima.',
  'product.calendar.f1':
    'Prikazi mjeseca, tjedna, dana i rasporeda, s malim kalendarom i gumbom „Danas”.',
  'product.calendar.f2':
    'Dnevno, tjedno ili mjesečno ponavljanje sa završetkom; uređivanje samo ovog, ovog i sljedećih ili svih.',
  'product.calendar.f3': 'Podsjetnici po događaju i obavijesti unutar paketa.',
  'product.calendar.f4': 'Pozivnice s odgovorom (dolazim, možda, ne) i praćenjem.',
  'product.calendar.f5': '„Pronađi termin” slobodan za sve pozvane osobe.',
  'product.calendar.f6': 'Dvorane i resursi za rezervaciju s dostupnošću.',
  'product.calendar.f7': 'Dijeljeni kalendari s dopuštenjima i kalendari podijeljeni s vama.',
  'product.calendar.f8': 'Pretplata na vanjske kalendare (ICS) i više kalendara označenih bojama.',
  'product.calendar.f9': 'Stvaranje događaja iz poruke u Mailu ili iz bilješke.',
  'product.calendar.f10': 'Radi sa svakim klijentom CalDAV: Apple Calendar, Thunderbird i drugi.',
  'product.calendar.f11':
    'Dupliciranje događaja ili kopiranje u vaš kalendar te preuzimanje kao .ics za osobe izvan Sytuea.',
  'product.contacts.f1': 'Adresari, uključujući zajednički adresar vaše organizacije.',
  'product.contacts.f2':
    'Potpuna kartica: telefoni, e-adrese, adrese, organizacija, rođendan, bilješke i fotografija.',
  'product.contacts.f3': 'Oznake i favoriti za grupiranje i pronalaženje.',
  'product.contacts.f4': 'Otkrivanje i spajanje duplikata bez gubitka podataka.',
  'product.contacts.f5': 'Uvoz i izvoz vCard i CSV; izvoz jednog kontakta.',
  'product.contacts.f6': 'Skupne radnje i smeće s oporavkom.',
  'product.contacts.f7': 'Trenutačno pretraživanje i automatsko dovršavanje pri pisanju u Mailu.',
  'product.contacts.f8': 'Radi sa svakim klijentom CardDAV.',
  'product.contacts.f9': 'Nadolazeći rođendani iz adresara, uz istaknute rođendane ovog mjeseca.',
  'product.contacts.f10':
    'Zakazivanje sastanka s kontaktom ili kopiranje e-adrese kontakta bez napuštanja kartice.',
  'product.notes.f1':
    'Ugniježđene bilježnice s ikonom i bojom; tri rasporeda: slobodni, stupci i popis.',
  'product.notes.f2':
    'Dvanaest vrsta bilješki: tekst, zadaci, poveznice, boja, slika i reference na Drive, Docus, Calendar, Rooms i druge bilješke.',
  'product.notes.f3':
    'Uređivač s oblikovanjem (podebljano, popisi, poveznice) koji sprema pri izlasku.',
  'product.notes.f4':
    'Oznake, prikvačivanje, dupliciranje, premještanje među bilježnicama, grupiranje i povlačenje po platnu.',
  'product.notes.f5':
    'Vidljivost po bilježnici: privatna, osobna, organizacijska ili javna poveznica.',
  'product.notes.f6': 'Šifriranje u pregledniku za osjetljive bilježnice: Sytue ih ne može čitati.',
  'product.notes.f7': 'Vi odlučujete koje bilježnice ulaze u pretraživanje paketa.',
  'product.notes.f8': 'Povratne poveznice: koje bilješke upućuju na ovu.',
  'product.notes.f9': 'Izvoz cijele bilježnice u HTML, PDF, Markdown i druge formate; uvoz kopija.',
  'product.notes.f10':
    'Dijeljenje bilješke u kanal Roomsa; ispuštanje ili lijepljenje za stvaranje bilješki.',
  'product.notes.f11':
    'Tablice u uređivaču i prečaci Markdowna pri pisanju: „- ”, „# ”, „> ” i „```”.',
  'product.notes.f12':
    'Premještanje bilješke u drugu bilježnicu, izvoz jedne bilješke i sortiranje bilježnice po želji.',
  'product.photos.tagline': 'Vaše fotografije, složene i po vašem ukusu, bez napuštanja Europe.',
  'product.photos.standard': 'Izvornici u Sytue Driveu; pogon za uređivanje u vašem pregledniku',
  'product.photos.p1': 'Vremenska crta po mjesecima s pretraživanjem po nazivu.',
  'product.photos.p2': 'Albumi s naslovnicom; preglednik preko cijelog zaslona.',
  'product.photos.p3':
    'Uređivač svjetla, boje, zakretanja, zrcaljenja i obrezivanja u stvarnom vremenu.',
  'product.photos.p4': 'Svaka izmjena je recept: izvornik ostaje netaknut.',
  'product.photos.f1':
    'Vremenska crta grupirana po mjesecima, s pretraživanjem po nazivu i oštrim minijaturama.',
  'product.photos.f2':
    'Albumi: stvaranje, preimenovanje, odabir naslovnice, dodavanje iz preglednika i uklanjanje.',
  'product.photos.f3': 'Preglednik preko cijelog zaslona s navigacijom tipkovnicom.',
  'product.photos.f4':
    'Uređivač s četiri klizača (ekspozicija, kontrast, zasićenost, temperatura), zakretanjem i zrcaljenjem.',
  'product.photos.f5':
    'Obrezivanje povlačenjem i tipkovni prečaci; pretpregled na GPU-u s rezervom na CPU-u.',
  'product.photos.f6':
    'Svaka izmjena je recept spremljen zasebno: izvornik u Driveu nikad se ne mijenja.',
  'product.photos.f7':
    'Izvoz u punoj razlučivosti, iscrtan na poslužitelju istim formulama kao u pretpregledu.',
  'product.photos.f8': 'Smeće s vraćanjem.',
  'product.photos.f9':
    'Izvornici su u vašem Sytue Driveu; izvedenice su predmemorija koja se može ponovno stvoriti.',
  'product.photos.f10': 'Podaci EXIF čitaju se iz same datoteke; sve u Europskoj uniji.',
  'product.photos.f11':
    'Višestruki odabir po mjesecu: u novi album, u smeće ili preuzimanje odjednom.',
  'product.photos.f12':
    'Dijaprojekcija, puna veličina, zakretanje iz preglednika i obrezivanje s fiksnim omjerom.',
  'product.rooms.f1': 'Javni i privatni kanali u kategorijama; izravne poruke i grupe.',
  'product.rooms.f2': 'Niti, reakcije, spominjanja, prikvačene i spremljene poruke te skice.',
  'product.rooms.f3':
    'Oblikovanje trakom „Aa” i prečacima: podebljano, kurziv, kod, citati, popisi i poveznice.',
  'product.rooms.f4': 'Privici, slike, GIF-ovi i prilagođeni emotikoni; datoteke iz Drivea.',
  'product.rooms.f5': 'Zakazano slanje, prioritet, potvrda čitanja i „vidjeli su”.',
  'product.rooms.f6': 'Naredbe s kosom crtom i kartice: ankete i zadaci koji se mogu dodijeliti.',
  'product.rooms.f7': 'Videopozivi unutar kanala: kamera, zaslon, podignuta ruka, chat i snimanje.',
  'product.rooms.f8': 'Zakazani sastanci i poveznice za pozivnice.',
  'product.rooms.f9': 'Botovi, webhookovi i integracije s drugim alatima.',
  'product.rooms.f10': 'Prisutnost i prilagođeni status; postavke obavijesti po kanalu.',
  'product.rooms.f11': 'Pretraživanje povijesti, i iz cijelog paketa.',
  'product.rooms.f12':
    'Stvarno vrijeme preko WebSocketa, s ponovnim povezivanjem i bez izgubljenih poruka.',
  'product.rooms.f13':
    'Brzi prelazak među kanalima tipkama Ctrl+G, označavanje svega kao pročitanog i prečaci uz „?”.',
  'product.cast.tagline':
    'Vaši videozapisi i vaši prijenosi uživo, na zahtjev i u stvarnom vremenu, bez napuštanja Europe.',
  'product.cast.standard':
    'HLS reprodukcija u pregledniku; RTMP ulaz iz bilo kojeg programa za emitiranje',
  'product.cast.p1': 'Prenesite videozapis i transkodira se u više kvaliteta za svaki zaslon.',
  'product.cast.p2':
    'Emitirajte uživo iz programa za emitiranje, iz preglednika ili iz aplikacije.',
  'product.cast.p3':
    'Četiri razine vidljivosti: javno, neuvršteno, organizacija ili određene osobe.',
  'product.cast.p4':
    'Chat uživo i komentari, s osnovnom moderacijom od strane onoga tko objavljuje.',
  'product.cast.f1': 'Prenesite videozapise do 8 GiB; original se čuva.',
  'product.cast.f2': 'Prilagodljiva reprodukcija u tri kvalitete; preglednik bira najbolju.',
  'product.cast.f3':
    'Prijenos uživo iz programa za emitiranje putem RTMP-a, s ključem prijenosa po osobi.',
  'product.cast.f4':
    'Uživo iz preglednika ili aplikacije: kamera i mikrofon. Dijeljenje zaslona u podržanim preglednicima, stolnim sustavima i Androidu; nije dostupno u aplikaciji za iOS/iPadOS.',
  'product.cast.f5': 'Snimke prijenosa uživo automatski postaju videozapisi na zahtjev.',
  'product.cast.f6': 'Javna naslovnica i kanal za svaku organizaciju, s mogućnošću indeksiranja.',
  'product.cast.f7':
    'Neuvrštene poveznice, videozapisi samo za organizaciju ili pristup određenim osobama po @korisničkom imenu.',
  'product.cast.f8':
    'Chat uživo i komentari u nitima, koje moderiraju onaj tko objavljuje i administracija organizacije.',
  'product.cast.f9': 'Ugradivi player i oEmbed za javne i neuvrštene videozapise.',
  'product.cast.f10': 'Pohrana se računa u vašu kvotu u Sytue Driveu; sve u Europskoj uniji.',
  'product.cast.f11':
    '„Prenesi u Cast” iz Sytue Drivea: kopija videozapisa ide u Cast, a datoteka ostaje u Driveu.',
  'product.pages.tagline':
    'Web-stranica vaše tvrtke i njezina trgovina, oblikovane u vizualnom uređivaču i objavljene bez izlaska iz Europe.',
  'product.pages.standard':
    'Statični, pristupačni HTML i CSS bez kolačića trećih strana; izvoz u Astro',
  'product.pages.p1':
    'Vizualni uređivač s okvirima koji se sami prilagođavaju računalu, tabletu i mobitelu.',
  'product.pages.p2':
    'Deset predložaka po djelatnosti, sa stvarnim tekstovima i fotografijama iz javne domene.',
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
  'product.bases.tagline':
    'Povezane tablice za vođenje klijenata, narudžbi ili zaliha, s dopuštenjima i zapisom svake promjene.',
  'product.bases.standard': 'Otvoreni formati CSV i JSON; shemu i veze čuva sama baza podataka',
  'product.bases.p1':
    'Klijenti, narudžbe ili zalihe u povezanim tablicama, bez znanja o bazama podataka.',
  'product.bases.p2': 'Dijelite s organizacijom s ulogom koju odaberete.',
  'product.bases.p3': 'Svaka je promjena zabilježena: tko ju je napravio i što je bilo prije.',
  'product.bases.p4': 'Vaši podaci ostaju u EU, a izvozite ih kad god želite.',
  'product.bases.f1':
    'Tablice s poljima za tekst, broj, datum, potvrdni okvir te jedan i više izbora.',
  'product.bases.f2':
    'Veze među tablicama: povežite narudžbu s klijentom, a baza podataka ne dopušta prekid veze.',
  'product.bases.f3':
    'Uredljiva mreža s tipkovnicom, čitljiva čitačima zaslona i upotrebljiva na mobitelu.',
  'product.bases.f4': 'Dopuštenja po bazi i po tablici: vlasnik, urednik, komentator i čitatelj.',
  'product.bases.f5': 'Uvezite CSV datoteku kao novu tablicu i izvezite u CSV ili JSON.',
  'product.bases.f6': 'Zapis svake promjene: tko, koji zapis i polje, prije i poslije.',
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
  'product.console.f9': 'Uređivač dokumenata i kanali Roomsa kojima možete upravljati.',
  'product.console.f10':
    'Upravljanje: pravna zadržavanja, oznake osjetljivosti i pravila za zaporke.',
  'product.console.f11':
    'Revizijski zapisnik s izvozom u CSV i prosljeđivanjem u vaš SIEM; zapisnici usluga.',
  'product.console.f12': 'Vlastita domena i brend: logotip organizacije i domena e-pošte.',
  'product.id.f1':
    'Jedinstvena prijava (OpenID Connect i OAuth 2.0 s PKCE-om) za paket i vaše aplikacije.',
  'product.id.f2': 'Pristupni ključevi (WebAuthn) i MFA s TOTP-om uz kodove za oporavak.',
  'product.id.f3': 'Zaporke aplikacija za IMAP i klijente koji ne podržavaju OIDC.',
  'product.id.f4': 'Sesije i uređaji: opoziv jedne ili svih ostalih.',
  'product.id.f5': 'SAML federacija s vašim IdP-om i Sytue kao SAML IdP za druge aplikacije.',
  'product.id.f6': 'Dodjela pristupa putem SCIM-a iz vašeg imenika.',
  'product.id.f7': 'Pozivnice, potvrda e-adrese i oporavak zaporke.',
  'product.id.f8': 'Profil za iPhone i Mac (.mobileconfig) jednim dodirom.',
  'product.id.f9': 'Pravila za zaporke i pravila pristupa koja postavlja organizacija.',
  'product.id.f10': 'Dinamička registracija klijenata (DCR) i standardno otkrivanje.',
  'product.erp.f1':
    'Dvadeset i četiri modula i trideset i šest modela u jednoj usluzi i jednoj bazi podataka.',
  'product.erp.f2':
    'Katalog modela su podaci: svaki modul navodi svoja polja, stanja i stupce popisa.',
  'product.erp.f3':
    'Novi modul je jedna datoteka JSON — bez DDL-a, bez migracije i bez zaključavanja tablica.',
  'product.erp.f4':
    'Jedan API za svih trideset i šest modela i jedno sučelje generirano iz kataloga.',
  'product.erp.f5':
    'Dvojno knjigovodstvo s iznosima u cijelim centima; nijedan broj s pomičnim zarezom.',
  'product.erp.f6':
    'Baza podataka provjerava ravnotežu pri potvrdi transakcije, a ne kod aplikacije.',
  'product.erp.f7':
    'Zatvorene stavke su nepromjenjive: ne mogu se uređivati, brisati niti dobiti nove retke.',
  'product.erp.f8':
    'Jedan dokument, jedna stavka: ponovni pokušaj ili dvije otvorene kartice ne mogu udvostručiti prihod.',
  'product.erp.f9':
    'Zajednički nazivi dostupni su na svih 26 jezika, a neprevedeno polje sprečava pokretanje usluge.',
  'product.erp.f10':
    'Popisi s indeksima: prva stranica od dvadeset tisuća redaka poslužuje se za manje od milisekunde.',
  'meta.downloads.title': 'Preuzimanja — Sytue One za računalo i mobitel',
  'meta.downloads.description':
    'Izvorne aplikacije Sytue One za macOS, Windows, Linux, iOS i Android. Cijeli paket na vašem uređaju, s integracijama svakog sustava.',
  'downloads.overline': 'Aplikacije',
  'downloads.h1': 'Sytue One na vašem uređaju',
  'downloads.intro':
    'Prave aplikacije za računalo i mobitel: instaliraju se, nalaze se u Docku ili izborniku Start, šalju obavijesti sustava i otvaraju datoteke s vašeg uređaja.',
  'downloads.desktop.title': 'Računalo',
  'downloads.desktop.body':
    'Jedna izvorna aplikacija po proizvodu, koja sama crta svoje sučelje grafičkom karticom: bez preglednika unutra, pa se brzo pokreće i troši kao aplikacija sustava.',
  'downloads.apps.title': 'Samo ono što vam treba',
  'downloads.apps.body':
    'Sytue One obuhvaća cijeli radni dan. Ako želite samo disk, Sytue Drive instalira se zasebno.',
  'downloads.includes': 'Uključuje:',
  'downloads.mobile.title': 'Mobitel',
  'downloads.mobile.body':
    'Izvorne aplikacije za iOS i Android, s obavijestima sustava, dijeljenjem i pristupom datotekama i kameri.',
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
  'meta.notFound.title': 'Stranica nije pronađena — Sytue One',
  'notFound.overline': 'Pogreška 404',
  'notFound.title': 'Ova stranica nije pronađena',
  'notFound.body':
    'Poveznica se možda promijenila. Vratite se na početnu stranicu ili istražite paket.',
  'notFound.home': 'Natrag na početnu',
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
  'seo.org.description':
    'Sytue One: suvereni europski paket za produktivnost. Identitet, e-pošta, datoteke, dokumenti, kalendar, chat, videopozivi i PaaS, 100 % u EU-u.',
  'seo.org.slogan': 'Vaša produktivnost, suverena i europska.',
  'seo.software.description':
    'Suvereni europski paket za produktivnost: e-pošta (JMAP), datoteke (WebDAV), zajednički dokumenti, kalendar (CalDAV), kontakti (CardDAV), chat, videopozivi i PaaS. SSO uz Sytue ID.',
  'seo.software.f1': 'Jedinstvena prijava (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-pošta, datoteke, dokumenti, kalendar, kontakti, chat i videopozivi',
  'seo.software.f3': 'Platforma za implementaciju i upravljane podatke',
  'seo.software.f4': 'Podaci 100 % u EU-u (Scaleway)',
  'seo.offer.description': 'Besplatno probno razdoblje, bez kartice.',
  'seo.downloads.description':
    'Izvorne aplikacije paketa Sytue One za računalo (macOS, Windows, Linux) i mobitel (iOS, Android).',
  'home.pricing.personal.title': 'Besplatno',
  'home.pricing.personal.freeStorage': '5 GB, za jednu osobu',
  'home.pricing.personal.freeBody':
    'E-pošta, datoteke, fotografije, dokumenti, kalendar, kontakti, bilješke i sobe. Bez kartice i bez vremenskog ograničenja.',
  'home.pricing.personal.note':
    'Vaša je organizacija vaša e-pošta: bez administracije organizacije i bez ERP-a, a sve ostalo uključeno, pa i Sytue Admin za vaše integracije i migracije.',
  'home.pricing.personal.cta': 'Stvori besplatni račun',
  'grid.orgOnly': 'Samo za organizacije',
  'grid.enDesarrollo': 'U razvoju',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB po korisniku',
  'home.pricing.paidBody':
    'Za organizacije, ali i za jednu osobu. Cijeli paket, uz Sytue ERP i Sytue Admin za vođenje vaše organizacije.',
  'home.pricing.thirdParty':
    'Svaki plan omogućuje povezivanje vlastite pohrane: Google Drive, Microsoft OneDrive, S3 spremnik (Scaleway, OVH, Hetzner, Wasabi, MinIO), poslužitelj WebDAV poput Nextclouda ili Internxta, ili vaš NAS u vlastitim prostorima — bez otvorenih priključaka, kroz tunel Sytue. Sigurnosne kopije i oporavak podataka u povezanim pohranama odgovornost su korisnika usluge (vas), a Sytue® je oslobođen svake odgovornosti za gubitak podataka u pohranama povezanima sa Sytue®.',
  'home.pricing.soon': 'Uskoro',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB po korisniku',
  'home.pricing.enterprise.support': 'Uz premium podršku.',
  'home.pricing.education': 'Obrazovne ustanove: 50 % popusta na Pro.',
};
