/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const lt: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Pereiti prie turinio',
  'nav.office': 'Biuras',
  'nav.breadcrumb': 'Naršymo kelias',
  'nav.products': 'Produktai',
  'nav.sovereignty': 'Suverenumas',
  'nav.standards': 'Atvirieji standartai',
  'nav.pricing': 'Kainos',
  'footer.office': 'Europos biuro paketas',
  'footer.pricing': 'Kainos',
  'home.pricing.title': 'Trys planai, visas rinkinys',
  'home.pricing.body':
    'Visuose trijuose tie patys produktai: skiriasi tik saugyklos dydis vienam naudotojui. Jokių apkarpytų versijų.',
  'home.pricing.tax': 'be PVM',
  'home.pricing.per': '/Naudotojui/Mėn.',
  'home.pricing.cta': 'Susisiekti su pardavimų skyriumi',
  'home.pricing.commitment.title': 'Įsipareigojimas visam laikui',
  'home.pricing.commitment.body':
    'Kaina vienam naudotojui kas ketverius metus padidėja 0,50 € ir nieko daugiau: visam laikui. Tai žinote nuo prisijungimo dienos, ir tai nesikeičia.',
  'home.pricing.included.title': 'Viena vienintelė versija',
  'home.pricing.included.body':
    'Jokių planų pagal funkcijas, jokių lygių, jokių apkarpytų versijų: visas rinkinys įskaičiuotas į kainą vienam naudotojui, su tomis pačiomis funkcijomis visiems.',
  'home.pricing.metered.title': 'Kas apmokestinama atskirai',
  'home.pricing.metered.body': 'Papildoma saugykla: pagal naudojimą arba blokais.',
  'home.pricing.storage.title': 'Saugykla bendra',
  'home.pricing.storage.body':
    'Kiekvieno asmens kvota pridedama prie organizacijos kvotos: nepanaudota kvota atitenka likusiai organizacijai. Be to, kvotą vienam naudotojui galima koreguoti organizacijos lygiu.',
  'home.pricing.more': 'Išsamios kainos ir skaičiuoklė',
  'meta.pricing.title': 'Kainos — Sytue One',
  'meta.pricing.description':
    'Trys planai su visu paketu, kaina už naudotoją per mėnesį. Apskaičiuokite, kiek Sytue One kainuos jūsų organizacijai.',
  'pricing.calc.title': 'Kiek tai kainuotų?',
  'pricing.calc.body': 'Pasirinkite planą ir kiek žmonių juo naudosis.',
  'pricing.calc.plan': 'Planas',
  'pricing.calc.seats': 'Naudotojų skaičius',
  'pricing.calc.seatsHelp': 'Vienas naudotojas kiekvienam asmeniui su savo paskyra.',
  'pricing.calc.education': 'Švietimo įstaiga',
  'pricing.calc.perUser': 'Už naudotoją per mėnesį',
  'pricing.calc.total': 'Iš viso per mėnesį',
  'nav.downloads': 'Atsisiuntimai',
  'nav.aria': 'Svetainės naršymas',
  'nav.ariaMobile': 'Mobilusis naršymas',
  'nav.home': 'Sytue One — Pradžia',
  'nav.openMenu': 'Atidaryti meniu',
  'nav.closeMenu': 'Uždaryti meniu',
  'theme.toLight': 'Perjungti į šviesų režimą',
  'theme.toDark': 'Perjungti į tamsų režimą',
  'lang.label': 'Kalba',
  'cta.start': 'Pradėti nemokamai',
  'cta.signIn': 'Prisijungti',
  'cta.seeSuite': 'Peržiūrėti rinkinį',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — suverenus Europos produktyvumo rinkinys',
  'meta.home.description':
    'Sytue One: suverenus Europos produktyvumo rinkinys. Tapatybė, paštas, failai, dokumentai, kalendorius ir pokalbiai, 100 % ES ir sukurta remiantis atviraisiais standartais.',
  'home.hero.lead': 'Jūsų produktyvumas,',
  'home.hero.accent': 'suverenus ir europietiškas',
  'home.hero.subtitle':
    'Paštas, failai, dokumentai, kalendorius, pokalbiai ir vaizdo skambučiai — sujungti į vieną programą ir talpinami tik ES.',
  'home.hero.note': 'Kortelės nereikia. Duomenys „Scaleway“ (ES). Pagalba perkeliant.',
  'home.privacy.title': 'Jūsų darbas priklauso jums. Jūsų privatumas taip pat.',
  'home.privacy.body': 'Neparduodame jūsų duomenų ir nenaudojame jų reklamos profiliams kurti.',
  'home.privacy.anonymity':
    '„Sytue Analytics“ saugo jūsų privatumą naudodama apibendrintą statistiką, be sekimo slapukų ir su pseudoniminiais lankytojų identifikatoriais, kurie keičiasi kasdien ir yra atskiri kiekvienai svetainei.',
  'home.privacy.account':
    'Norint naudotis programų rinkiniu, reikia paskyros duomenų ir prieigos žurnalų, kad galėtume teikti paslaugą ir užtikrinti jos saugumą.',
  'home.privacy.link': 'Kaip saugome jūsų privatumą',
  'home.stats.aria': 'Europos buvimas',
  'home.stats.regions': 'ES regionai (fr-par · nl-ams · nuosava zona Madride)',
  'home.stats.apps': 'Programos vienos tapatybės pagrindu',
  'home.stats.standards': 'Atvirieji standartai: OIDC, JMAP, CalDAV, CardDAV ir WebDAV',
  'home.products.title': 'Vienas rinkinys, viena patirtis',
  'home.products.subtitle':
    'Visi produktai turi tą patį dizainą, tapatybę ir apvalkalą. Jie atrodo ir veikia kaip viena programa.',
  'home.integration.title': 'Integracija, kokia turi būti rinkinyje',
  'home.integration.subtitle':
    'Viena registracija atveria viską. Automatinis naudotojų teikimas (SCIM) iš Sytue ID.',
  'home.integration.sso.title': 'Vienkartinis prisijungimas',
  'home.integration.sso.body': 'Viena tapatybė (Sytue ID) visam rinkiniui. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Bendras apvalkalas',
  'home.integration.shell.body':
    'Viršutinė juosta, programų perjungiklis, paieška ir bendri pranešimai kiekviename produkte.',
  'home.integration.cross.title': 'Veiksmai tarp programų',
  'home.integration.cross.body':
    'Pridėkite failą iš Drive programoje Mail, paverskite laišką Calendar įvykiu ir pasidalykite juo Rooms, nenutraukiant darbo.',
  'home.sovereignty.title': 'Tikras suverenumas',
  'home.sovereignty.body':
    'Tai ne rinkodaros pažadas, o architektūra. Infrastruktūra veikia tik Europos regionuose, o viskas sukurta remiantis atvirais, audituojamais protokolais be užpakalinių durų.',
  'home.sovereignty.link': 'Kodėl atvirieji standartai',
  'home.sovereignty.eu.title': '100 % ES',
  'home.sovereignty.eu.body':
    'Visa infrastruktūra ES: „Scaleway“ (fr-par / nl-ams) ir nuosava zona Madride. Asmens duomenims – jokių JAV paslaugų teikėjų.',
  'home.sovereignty.gdpr.title': 'BDAR atitiktis',
  'home.sovereignty.gdpr.body':
    'DPA, duomenų tvarkymo veiklos įrašai, duomenų subjektų prašymų tvarka ir saugojimo terminai. Šifravimas perduodant (TLS 1.3), saugant ir pasirenkamas ištisinis pokvantinis seifas.',
  'home.sovereignty.lockin.title': 'Jokio susaistymo',
  'home.sovereignty.lockin.body':
    'Sukurta remiantis atviraisiais standartais: OIDC, JMAP, CalDAV, CardDAV ir WebDAV. Jūsų duomenys lieka perkeliami.',
  'home.standards.overline': 'Originalus Sytue darbas',
  'home.standards.title': 'Sukurta remiantis atviraisiais standartais',
  'home.standards.body':
    'Kiekvienas Sytue produktas yra originalus darbas, parašytas Go ir Astro + Preact kalbomis ant atvirųjų protokolų (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Jokių trečiųjų šalių variklių: jūsų duomenys perkeliami, o rinkinys – suverenus.',
  'home.cta.title': 'Susigrąžinkite savo darbo kontrolę',
  'home.cta.body':
    'Pradėkite su savo organizacija jau šiandien. Pagalba perkeliant iš Google Workspace arba Microsoft 365.',
  'home.cta.primary': 'Sukurti organizaciją',
  'home.cta.secondary': 'Susisiekti su pardavimų skyriumi',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Sužinoti daugiau',
  'product.mail.blurb': 'Privatus europietiškas paštas per JMAP — be sekiklių ir be reklamų.',
  'product.drive.blurb': 'Failai ir bendradarbiavimas su jūsų prekių ženklu.',
  'product.docs.blurb': 'Bendri dokumentai su stiliais, piešiniais, nuorodomis ir PDF eksportu.',
  'product.calendar.blurb': 'CalDAV kalendorius, susietas su visu rinkiniu.',
  'product.contacts.blurb': 'CardDAV kontaktai, bendrinami visoje organizacijoje.',
  'product.notes.blurb':
    'Užrašų knygelės, dienoraštis, užduotys ir piešimas rašikliu — šifruota ir paruošta be ryšio.',
  'product.photos.blurb': 'Galerija ir nedestrukcinė vaizdų rengyklė su sluoksniais ir vektoriais.',
  'product.rooms.blurb': 'Šifruoti kanalai, žinutės ir komandos vaizdo skambučiai vienoje vietoje.',
  'product.cast.blurb':
    'Vaizdo įrašai pagal užklausą ir tiesioginės transliacijos: įkelkite, transliuokite ir dalykitės, ES.',
  'product.pages.blurb':
    'Svetainės ir internetinės parduotuvės jūsų verslui, sukurtos pagal jūsų poreikius ir paskelbtos ES.',
  'product.bases.blurb': 'Interaktyvios ataskaitos, išoriniai duomenys ir bendros lentelės, ES.',
  'product.cloud.blurb': 'Diegimo ir valdomų duomenų platforma ES.',
  'product.id.blurb': 'Viena tapatybė (SSO + MFA) su Sytue ID.',
  'product.one.blurb':
    'Rinkinio pradžios puslapis: programos, greitieji veiksmai, naujausia veikla ir pranešimai.',
  'product.sheets.blurb':
    'Skaičiuoklės su formulėmis, išoriniais duomenimis ir diagramomis, redaguojamos daugelio žmonių.',
  'product.slides.blurb': 'Pristatymai su jūsų prekių ženklu, temomis ir pranešėjo rodiniu.',
  'product.pdf.blurb':
    'Skaitykite, komentuokite, pasirašykite ir tvarkykite PDF failus, jiems neišvykstant iš Europos.',
  'product.console.blurb': 'Organizacijos administravimas: žmonės, prieiga, atitiktis ir auditas.',
  'product.erp.blurb':
    'Dvidešimt keturi moduliai ir dvejybinė apskaita, kurios duomenų bazė neleidžia išbalansuoti.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Visas rinkinys',
  'productPage.features': 'Viskas, ką daro {name}',
  'productPage.featuresPlanned': 'Ką darys {name}',
  'productPage.builtOn': 'Sukurta pagal {standard}',
  'productPage.fromScratch':
    'Docus, Calcus, Diapos ir CertiPDF redaktorius parašytas nuo nulio: nuosavas Sytue variklis, o ne trečiosios šalies integracija.',
  'productPage.shot': 'Pagrindinis {name} ekranas, lygiai toks, koks rodomas prisijungus.',
  'productPage.shotFeatures': '{name} veikia, funkcijos matomos ekrane.',
  'productPage.open': 'Atidaryti {name}',
  'productPage.enDesarrollo': 'Šis produktas dar kuriamas: jis dar nepasiekiamas.',
  'productPage.included':
    'Įtraukta į Sytue One: viena tapatybė (Sytue ID) ir viena registracija suteikia prieigą prie visų produktų. Duomenys 100 % ES („Scaleway“) ir perkeliami naudojant atviruosius standartus.',
  'product.mail.tagline': 'Privatus europietiškas paštas be sekiklių ir be reklamų.',
  'product.mail.standard': 'JMAP (atvirasis standartas)',
  'product.mail.p1':
    'Greita pašto dėžutė su gijomis, žymomis, filtrais, atidėjimu ir išsaugotomis paieškomis.',
  'product.mail.p2': 'Prijunkite išorines paskyras (Gmail, Outlook, Yahoo, iCloud, IMAP ir POP3).',
  'product.mail.p3':
    'Pasirenkamas pokvantinis šifruotas seifas, priedai iš Drive ir nuorodos į Calendar.',
  'product.mail.p4':
    'Šifruojama perduodant (TLS 1.3). „Sytue“ infrastruktūra yra ES. Išorinių paslaugų vieta priklauso nuo jų teikėjo.',
  'product.drive.tagline': 'Jūsų failai ir bendradarbiavimas su jūsų organizacijos prekių ženklu.',
  'product.drive.standard': 'WebDAV (atvirasis standartas)',
  'product.drive.p1':
    'Įkėlimas, tvarkymas ir bendrinimas kontroliuojamomis nuorodomis (teisės ir galiojimo pabaiga).',
  'product.drive.p2': 'Kliento pusės pokvantinis šifruotas seifas, atrakinamas su Sytue ID.',
  'product.drive.p3':
    'Prijunkite išorinę saugyklą: Google Drive, OneDrive, S3, WebDAV arba savo NAS.',
  'product.drive.p4':
    'S3 saugykla Europos regionuose, su įmontuotomis peržiūromis ir PDF įrankiais.',
  'product.docs.tagline':
    'Dokumentai su bendru redagavimu realiuoju laiku, pilnu maketavimu ir atviraisiais formatais.',
  'product.docs.standard': 'ODF/OOXML formatai ir bendras redagavimas realiuoju laiku',
  'product.docs.p1':
    'Rašykite kartu, matant buvimą realiuoju laiku, komentarų gijas ir pakeitimų sekimą.',
  'product.docs.p2': 'Savi stiliai, puslapių skyriai, lygtys, piešiniai ir nuorodos.',
  'product.docs.p3':
    'Organizacijos šablonai, prekių ženklo temos ir prieinamas PDF/UA-1 eksportas.',
  'product.docs.p4':
    'Atidarykite Word ir OpenDocument failus; viskas saugoma jūsų europietiškame Drive.',
  'product.calendar.tagline': 'Jūsų kalendorius, susietas su visu rinkiniu.',
  'product.calendar.standard': 'CalDAV (atvirasis standartas)',
  'product.calendar.p1':
    'Dienos, kelių dienų, savaitės, mėnesio ir darbotvarkės rodiniai su antra laiko juosta.',
  'product.calendar.p2':
    'Pasikartojantys įvykiai, persidengimo įspėjimai, bendras užimtumas ir sistemos priminimai.',
  'product.calendar.p3': 'Kurkite įvykius tiesiai iš laiško programoje Mail arba iš užrašo.',
  'product.calendar.p4': 'Veikia su bet kuria CalDAV kliento programa.',
  'product.contacts.tagline': 'Jūsų organizacijos kontaktai, bendrinami ir perkeliami.',
  'product.contacts.standard': 'CardDAV (atvirasis standartas)',
  'product.contacts.p1':
    'Bendra adresų knyga visoje jūsų organizacijoje su naujausiomis sąveikomis.',
  'product.contacts.p2': 'Importavimas ir eksportavimas vCard ir CSV formatais.',
  'product.contacts.p3':
    'Dublikatų suliejimas neprarandant duomenų ir neišsamių kortelių aptikimas.',
  'product.contacts.p4': 'Veikia su bet kuria CardDAV kliento programa.',
  'product.notes.tagline': 'Viskas, ką norite išsaugoti, vienoje vietoje ir jūsų rankose.',
  'product.notes.standard': 'Nuosavas modelis ant atvirųjų standartų (nuosava REST API)',
  'product.notes.p1':
    'Įdėtinės užrašų knygelės, dienoraštis, bendras užduočių vaizdas ir laisvas, stulpelių arba sąrašo rodinys.',
  'product.notes.p2':
    'Blokų rengyklė, piešimas rašikliu ir nuorodos į Drive, Docus, Calendar, Rooms bei kitus užrašus.',
  'product.notes.p3': 'Ištisinis šifravimas: jūsų raktas niekada nepalieka jūsų įrenginio.',
  'product.notes.p4': 'Užrašymas be ryšio ir visiška kontrolė, kas patenka į rinkinio paiešką.',
  'product.rooms.tagline': 'Kanalai, žinutės ir komandos vaizdo skambučiai vienoje vietoje.',
  'product.rooms.standard': 'Ištisinio šifravimo žinutės (Matrix) ir WebRTC skambučiai (LiveKit)',
  'product.rooms.p1':
    'Ištisiniu šifravimu apsaugoti kanalai, tiesioginės žinutės ir pokalbiai tarp organizacijų.',
  'product.rooms.p2': 'Vaizdo skambučiai ir balso žinutės, integruoti kiekviename kanale.',
  'product.rooms.p3': 'Paminėjimai, priminimai, išsaugoti atsakymai ir bendri rinkinio pranešimai.',
  'product.rooms.p4': 'Ieškoma istorija, skaitymas be ryšio ir Drive integracija visame Sytue One.',
  'product.cloud.p4': 'Nuosavi domenai su automatiniu TLS.',
  'product.cloud.p3': 'Valdoma S3 saugykla ir funkcijos.',
  'product.cloud.p2': 'Postgres duomenų bazė su automatine REST API.',
  'product.cloud.p1': 'Peržiūra kiekvienam PR ir akimirksnio grąžinimas.',
  'product.cloud.standard': 'Kubernetes pagrindu sukurta PaaS',
  'product.cloud.tagline': 'Jūsų kodas įdiegtas, o duomenys valdomi Europos Sąjungoje.',
  'product.id.tagline': 'Viena tapatybė visam rinkiniui. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (atvirasis standartas)',
  'product.id.p1': 'Vienkartinis prisijungimas prie visų produktų — atrakina ir šifruotą seifą.',
  'product.id.p2': 'Prieigos raktai (WebAuthn), TOTP MFA ir patvirtintas prisijungimas mobiliuoju.',
  'product.id.p3': 'Automatinis naudotojų teikimas (SCIM) ir SAML federacija iš jūsų katalogo.',
  'product.id.p4':
    'Profilis, seansai, savitarnos duomenų eksportas ir paskyros valdymas vienoje vietoje.',
  'product.one.tagline': 'Visas Sytue One vieno spustelėjimo atstumu, pro tas pačias duris.',
  'product.one.standard': 'Vienas prisijungimas (Sytue ID) visam rinkiniui',
  'product.one.p1':
    'Tinkinamas paleidiklis su jūsų programomis, neskaitytų skaitikliais ir prijungtais įrankiais.',
  'product.one.p2': 'Paieška visame rinkinyje ir komandų paletė (⌘K) su filtrais ir skaičiuotuvu.',
  'product.one.p3':
    'Šiandienos susitikimai su prisijungimo nuorodomis, neskaitytas paštas, pasaulio laikrodžiai, kvota ir naujausi darbai.',
  'product.one.p4':
    'Vietinės kompiuterio ir mobiliosios programos, veikiančios ir be ryšio bei paskyros.',
  'product.sheets.tagline': 'Prasmingi skaičiai lentelėje, kuri dirba kartu su jumis.',
  'product.sheets.standard': 'ODF/OOXML formatai ir bendras redagavimas realiuoju laiku',
  'product.sheets.p1':
    'Daugiau nei 850 formulių, pavadinimų tvarkytuvė, greitoji analizė ir formulių auditas.',
  'product.sheets.p2':
    'Įkelkite ir transformuokite išorinius duomenis iš SQL duomenų bazių, API ir Sytue Dashboards.',
  'product.sheets.p3':
    'Išplėstinės suvestinės lentelės, laiko juostos, filtravimo juostos ir per 15 diagramų tipų.',
  'product.sheets.p4': 'Eksportavimas į ODS, XLSX ir PDF; Excel failų atidarymas.',
  'product.slides.tagline': 'Pasakokite istoriją; skaidrė neatsilieka.',
  'product.slides.standard': 'ODF/OOXML formatai ir bendras redagavimas realiuoju laiku',
  'product.slides.p1':
    'Pasirinktinės temos, išdėstymai ir skaidrių ruošiniai su jūsų organizacijos prekių ženklu.',
  'product.slides.p2':
    'Pranešėjo rodinys su pastabomis, lazeriniu žymekliu, tiesioginiu rašikliu ir transliavimu per Cast.',
  'product.slides.p3': '62 figūros, vektorinis suliejimas, efektai, diagramos, SmartArt ir lygtys.',
  'product.slides.p4': 'Eksportavimas į ODP, PPTX ir PDF; PowerPoint failų atidarymas.',
  'product.pdf.tagline': 'PDF nuo pradžios iki galo jūsų naršyklėje ir vietinėse programose.',
  'product.pdf.standard':
    'PDF (ISO 32000) su standartinėmis anotacijomis, formomis ir eIDAS parašais',
  'product.pdf.p1': 'Patogus skaitymas, žymėjimas, komentarai, piešimas, matavimas ir palyginimas.',
  'product.pdf.p2':
    'Pasirašykite savo sertifikatu, prašykite išorinių parašų ir tikrinkite atšaukimą.',
  'product.pdf.p3':
    'Vaizdinis puslapių tvarkymas: suliejimas, skaidymas, įterpimas, lankstinukas, apkarpymas ir vandens ženklas.',
  'product.pdf.p4':
    'Formos, negrįžtamas užtušavimas, OCR, slaptažodžiai ir visiškas seifo palaikymas įrenginyje.',
  'product.console.tagline': 'Valdykite rinkinį iš vieno ekrano.',
  'product.console.standard': 'SCIM, SAML ir OpenID Connect (atvirieji standartai)',
  'product.console.p1':
    'Naudotojai, statinės ir dinaminės grupės, vaidmenys ir leidimai pagal ERP modulį.',
  'product.console.p2':
    'SSO su jūsų paslaugų teikėju, SCIM teikimas ir išorinės prieigos taisyklės.',
  'product.console.p3':
    'Sąlyginės prieigos taisyklės, patikimi įrenginiai ir privilegijuota prieiga su patvirtinimu.',
  'product.console.p4':
    'BDAR privatumo įrašai, teisinis sulaikymas ir audito žurnalas, eksportuojamas į jūsų SIEM.',
  'product.erp.tagline': 'Visas ERP, kurio modelių katalogas – duomenų failas.',
  'product.erp.standard': 'Dvejybinė apskaita, JSON modelių katalogas ir viena REST API',
  'product.erp.p1':
    'Dvidešimt keturi moduliai ir trisdešimt šeši modeliai: kontaktai, pardavimas, pirkimas, atsargos, gamyba, sąskaitų išrašymas, apskaita, projektai ir personalas.',
  'product.erp.p2':
    'VERI*FACTU grandinė, Facturae ir UBL e. sąskaitos, Norma 43 bankininkystė ir integruota kasos sistema (POS).',
  'product.erp.p3':
    'Pinigai saugomi sveikaisiais centais, niekada slankiuoju kableliu, o balansą užtikrina duomenų bazė.',
  'product.erp.p4':
    'Užregistruoti įrašai neliečiami: jie taisomi kitu įrašu, ir būtent tai skiria didžiąją knygą nuo skaičiuoklės.',
  'product.one.f1':
    'Tinkinamas paleidiklis su visomis rinkinio programomis (rikiavimas, slėpimas, neskaitytų ženkleliai) ir trečiųjų šalių įrankiais, kuriuos prijungia jūsų organizacija.',
  'product.one.f2':
    'Greitieji veiksmai: rašyti laišką, naujas dokumentas, įkelti į Drive, sukurti įvykį, kontaktą, užrašą ar kanalą.',
  'product.one.f3':
    'Pradžios puslapis su susitikimų nuorodomis, atgaline atskaita, rytojaus ir savaitės darbotvarke, neskaitytu paštu, pasaulio laikrodžiais ir saugyklos užimtumu.',
  'product.one.f4':
    'Visuotinė paieška ir komandų paletė (⌘K / Ctrl+K) su programos ir datos filtrais, naujausiomis paieškomis, portalo komandomis ir integruotu skaičiuotuvu.',
  'product.one.f5':
    'Naujausia veikla visame rinkinyje su prisegimo ir pašalinimo galimybe bei paieška ir filtravimu skyriuje Veikla.',
  'product.one.f6':
    'Pranešimų centras bendras visoms jūsų organizacijoms, su paieška, pasikartojimų grupavimu, masiniu žymėjimu ir būsena su galiojimo pabaiga.',
  'product.one.f7':
    'Savitarnos vedlys „Atsineškite savo duomenis“ paštui, failams, kalendoriui ir kontaktams importuoti iš Google Workspace arba Microsoft 365.',
  'product.one.f8':
    'Vienas prisijungimas atrakina pokvantinį šifruotą seifą Drive, Mail, Photos, Notepads ir Rooms programose.',
  'product.one.f9':
    'Prijunkite savo įrenginius: profilis iPhone ir Mac, Android ir kompiuteriui per du žingsnius.',
  'product.one.f10':
    'Vietinės kompiuterio ir mobiliosios programos su interaktyviais sistemos valdikliais, automatiniais atnaujinimais ir visišku darbu be ryšio bei paskyros.',
  'product.one.f11': 'Pasveikinimo vedlys, kuris paruošia organizaciją be vadovų.',
  'product.mail.f1':
    'Pokalbių gijos su skaitymu, atsakymu, persiuntimu kaip priedu, paieška gijoje ir visos gijos spausdinimu.',
  'product.mail.f2':
    'Aplankai, spalvotos žymos, svarbūs adresai, išsaugotos bei naujausios paieškos ir operatoriai (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatinės taisyklės gaunamiems ar esamiems laiškams, atidėjimas, gijų nutildymas, pokalbių prisegimas ir priminimai apie atsakymą.',
  'product.mail.f4':
    'Suplanuotas siuntimas (įskaitant siuntimą dabar), „Atšaukti siuntimą“, siuntimas su archyvavimu ir rašymo eilė be ryšio.',
  'product.mail.f5':
    'Keli parašai, išsaugoti atsakymų šablonai, adreso slapyvardžiai ir automatinis atostogų atsakymas.',
  'product.mail.f6': 'Bendrinamos ir deleguotos pašto dėžutės su skaitymo ir siuntimo teisėmis.',
  'product.mail.f7':
    'Raiškiojo teksto rengyklė su priedais iš Drive nedubliuojant failų, nuotraukų mažinimu, nuvilkimu ir įspėjimu dėl išorinių adresų.',
  'product.mail.f8':
    'Išorinis turinys blokuojamas pagal numatytuosius nustatymus, sekiklių skaitiklis, įspėjimai apie apgaulingas nuorodas ir vieno spustelėjimo atsisakymas iš sąrašų.',
  'product.mail.f9':
    'Siuntimo adreso patvirtinimas (SPF, DKIM, DMARC) ir pasirašyti laiškai (PGP bei S/MIME) tikrinami ir pažymimi; neapdorotos antraštės ir originalus .eml rodinys.',
  'product.mail.f10':
    'Pasirenkama pašto dėžutė pokvantiniame šifruotame seife su visais paieškos operatoriais, taisyklėmis ir Drive integracija.',
  'product.mail.f11':
    'Išorinės paskyros Mail viduje: prijunkite Gmail, Outlook, Yahoo, iCloud, IMAP ir POP3 šalia savo Sytue dėžutės.',
  'product.mail.f12':
    'Prieiga taip pat iš Thunderbird, Outlook, Apple Mail ar telefono su programų slaptažodžiais.',
  'product.mail.f13':
    'Integruota priedų peržiūra, visų priedų atsisiuntimas ZIP archyve ir patvirtinimo kodų kopijavimas vienu spustelėjimu.',
  'product.mail.f14':
    'Adresų kortelės su Contacts vienu spustelėjimu, automatinė slaptoji kopija esant daug asmenų ir įspėjimas, jei parašote „prisegta“ nepridėjus failo.',
  'product.mail.f15':
    'Tvarka pašto dėžutėje: visų laiškų iš vieno adreso išvalymas, vietos užimtumo peržiūra ir masinis perkėlimas ar atsisiuntimas.',
  'product.mail.f16':
    'Taisyklės tiesiai iš atidaryto laiško, šiukšlinės ištuštinimas vienu veiksmu, kompaktiškas sąrašas ir spartieji klavišai su „?“.',
  'product.drive.f1':
    'Mano diskas, komandos diskai, bendrinta su manimi, prisegti aplankai, naujausi, mėgstamiausi ir ieškoma šiukšlinė su masiniu atkūrimu.',
  'product.drive.f2':
    'Įkėlimas nuvelkant arba įklijuojant, įspėjimai apie sutampančius vardus, įkėlimų atšaukimas, perkėlimo/pervardijimo atšaukimas ir masinis pervardijimas, žymėjimas ar aplankų kūrimas.',
  'product.drive.f3':
    'Bendrinimo nuorodos su dviem lygiais (peržiūra arba redagavimas), slaptažodžiu ir galiojimo pabaiga, taip pat konfidencialumo žymos, blokuojančios viešas nuorodas.',
  'product.drive.f4': 'Versijų istorija su atkūrimu ir gretiniu versijų palyginimu.',
  'product.drive.f5':
    'Integruotos peržiūros neatsisiunčiant: vaizdai su mastelio keitimu, pasukimu ir skaidrių rodymu, formatuotas Markdown, CSV lentelės, PDF ir ZIP peržiūra bei išskleidimas.',
  'product.drive.f6':
    'Paprastojo teksto failų kūrimas ir redagavimas vietoje arba biuro dokumentų atidarymas su Docus, Calcus, Diapos ir CertiPDF.',
  'product.drive.f7':
    'PDF puslapių tvarkymas tiesiai iš Drive: pasirinkimas, rikiavimas, šalinimas, pasukimas, numeravimas, vandens ženklas, antraštės ir poraštės.',
  'product.drive.f8':
    'Kliento pusės pokvantinis šifruotas seifas (age-MLKEM768-X25519), atrakinamas vieną kartą su Sytue ID ir bendras visam rinkiniui.',
  'product.drive.f9':
    'Prijunkite nuosavą saugyklą: Google Drive, Microsoft OneDrive, S3 talpyklas, WebDAV arba vietinį NAS per Sytue tunelį.',
  'product.drive.f10':
    'Saugyklos įrankiai: filtravimas pagal failo tipą, aplankų dydžiai, dublikatų paieška, daugiausia vietos užimantys failai ir aplanko sąrašo CSV eksportas.',
  'product.drive.f11':
    'Bendrinimas į Rooms kanalą, pridėjimas prie Mail nedubliuojant failo arba vaizdo įrašo kopijavimas tiesiai į Sytue Cast.',
  'product.drive.f12':
    'WebDAV prieiga ir vietinė kompiuterio programa, integruota į jūsų sistemos failų tvarkyklę.',
  'product.drive.f13': 'S3 saugykla Europos regionuose, su visada matoma jūsų kvota.',
  'product.drive.f14': 'Eilė be ryšio vietinėje programoje ir paieška visame rinkinyje.',
  'product.docs.f1':
    'Bendras redagavimas realiuoju laiku su tiesioginiu buvimu, Veiklos skydeliu ir balso ar vaizdo skambučiais tiesiai iš dokumento.',
  'product.docs.f2':
    'Juostelė su kortelėmis: Pradžia, Įterpti, Maketas, Nuorodos, Siuntimai ir Peržiūra.',
  'product.docs.f3':
    'Savi pastraipų ir simbolių stiliai, mažosios didžiosios raidės, tarpai tarp raidžių, kraštinės ir šešėliavimas, pabraukimo stiliai, dvigubas perbraukimas ir teksto efektai.',
  'product.docs.f4':
    'Visapusiškas maketavimas: keli skyriai su pasirinktiniais dydžiais ir paraštėmis, pirmo/lyginio puslapio antraštės ir poraštės, viršeliai, inicialai, eilučių numeravimas, automatinis skiemenavimas ir nematomi ženklai (¶).',
  'product.docs.f5':
    'Vektorinių piešinių rengyklė, 62 Office figūros (28 su geltonomis koregavimo rankenėlėmis ir gradientais), SmartArt, diagramos, teksto laukai su apgaubimu ir vaizdų ryškumas/kontrastas/perspalvinimas.',
  'product.docs.f6':
    'Lentelės su 24 stilių galerija, rikiavimu, teksto konvertavimu į lentelę ir atvirkščiai bei įterptomis Power BI ataskaitomis.',
  'product.docs.f7':
    'Lygčių rengyklė, žymės, vidinės nuorodos, sutraukiama struktūra, turinio, iliustracijų ir lentelių rodyklės, išnašos ir citavimas MLA, Chicago, ISO 690 bei IEEE stiliais.',
  'product.docs.f8': 'Siuntimai: duomenų suliejimas laiškams, vokams ir etiketėms.',
  'product.docs.f9':
    'Komentarų gijos, pakeitimų sekimas, gretinis versijų palyginimas ir pagal asmenį apsaugoti skyriai.',
  'product.docs.f10':
    'Rašymo ir prieinamumo įrankiai: paieška ir keitimas reguliariosiomis išraiškomis, automatinis taisymas, žodžių tikslas, skaitomumo balas, susikaupimo režimas, skaitymas balsu ir prieinamumo tikrintuvas.',
  'product.docs.f11':
    'Organizacijos šablonai su versijomis, pakartotinio naudojimo blokai, vienu spustelėjimu atnaujinamos prekių ženklo temos ir viešos nuorodos su slaptažodžiu bei galiojimo pabaiga.',
  'product.docs.f12':
    'Pasirenkamas DI asistentas perrašymui, vertimui ar santraukai — tik jei jūsų organizacija jį įjungia.',
  'product.docs.f13':
    'Eksportavimas į ODT, DOCX, prieinamą PDF/UA-1, HTML ir Markdown; Word ir OpenDocument failų atidarymas iš Drive.',
  'product.docs.f14':
    'Antraštės, poraštės, pasirinktinis puslapių numeravimas, simboliai ir vandens ženklai.',
  'product.docs.f15':
    'Automatinis išsaugojimas jūsų europietiškame Drive su visa versijų istorija.',
  'product.sheets.f1':
    'Daugiau nei 850 formulių su kontekstine pagalba, akimirksnio perskaičiavimu ir pavadinimų tvarkytuve (darbaknygės arba lapo lygiu).',
  'product.sheets.f2':
    'Formulių auditas: formulių rodymas, pirmtakų ir priklausomų langelių sekimas, žingsninis skaičiavimas, stebėjimo langas, padalytos sritys ir Specialusis perėjimas.',
  'product.sheets.f3':
    'Formatavimas: langelių stiliai, sąlyginis formatavimas (vidurkiai, datos, piktogramos, juostos), dvigubas ir buhalterinis pabraukimas, teksto pasukimas, talpinimas į langelį ir regioniniai skaičių formatai.',
  'product.sheets.f4':
    'Duomenų įrankiai: Greitoji analizė (Ctrl+Q), Greitasis užpildymas pagal pavyzdį, sekų pildymas, Prognozės lapas, Konsolidavimas, stulpelių statistika, žymimieji langeliai ir duomenų tikrinimas.',
  'product.sheets.f5':
    'Asmeniniai pavadinti filtrų rodiniai, išplėstinis kriterijų filtras, kelių stulpelių rikiavimas ir rikiavimas ar filtravimas pagal spalvą ar piktogramą.',
  'product.sheets.f6':
    'Diagramos ir vizualizacijos: krioklio, histograma, Pareto, piltuvėlio, stačiakampė, medžio žemėlapio, saulės spindulių, burbulinė, biržos, suvestinės diagramos, mini diagramos, tendencijų linijos, paklaidų juostos ir antrinės ašys.',
  'product.sheets.f7':
    'Suvestinės lentelės su apskaičiuotais laukais ir elementais, grupavimu, skirtumais, reitingais, laiko juostomis, filtravimo juostomis ir detalizavimu.',
  'product.sheets.f8':
    'Išoriniai duomenys: gavimas, nuoseklus transformavimas ir atnaujinimas iš PostgreSQL, MySQL, MariaDB, SQL Server, REST API ir Sytue Dashboards.',
  'product.sheets.f9':
    'Sprendiklis tikslinę reikšmę atitinkančiam rezultatui rasti, taip pat naudotojų scenarijai ir makrokomandos.',
  'product.sheets.f10':
    'Figūros ir vaizdai lape: 62 Office figūros su geltonomis rankenėlėmis, gradientais, atspindžiu, švytėjimu, nuožulna ir vaizdo korekcijomis.',
  'product.sheets.f11':
    'Apsaugoti lapai su redaguojamais diapazonais pagal naudotoją, prie langelių prisegti komentarai ir bendradarbiavimas realiuoju laiku su buvimu.',
  'product.sheets.f12':
    'Spausdinimo sąranka: spausdinimo sritis, pasikartojančios antraštės eilutės ir stulpeliai, paraštės, popieriaus dydis ir mastelio pritaikymas puslapiams.',
  'product.sheets.f13':
    'Paieška visoje darbaknygėje, aktyvios eilutės ir stulpelio paryškinimas bei lapų slėpimas ir rodymas.',
  'product.sheets.f14':
    'Eksportavimas į ODS, XLSX ir PDF; Excel ir Calc failų atidarymas iš Drive.',
  'product.slides.f1':
    'Pasirinktinės temos ir paletės su jūsų organizacijos prekių ženklu, pasirinktiniai skaidrių išdėstymai, ruošinio redagavimas ir kontrasto įspėjimai.',
  'product.slides.f2':
    '62 Office figūros su geltonomis rankenėlėmis, figūrų suliejimas ir piešimas ranka, gradientai, SmartArt, diagramos, jungtys ir lygtys.',
  'product.slides.f3':
    'Vaizdo efektai figūroms, vaizdams ir tekstui: išoriniai ir vidiniai šešėliai, švytėjimas, minkšti kraštai, atspindys, nuožulna, teksto efektai, apkarpymas/keitimas ir ryškumas/kontrastas/perspalvinimas.',
  'product.slides.f4':
    '24 stilių lentelių galerija, pavadinti skyriai skaidrių juostoje, struktūros rodinys ir skaidrių pakartotinis naudojimas iš kitų pristatymų su skyriais ir komentarais.',
  'product.slides.f5':
    'Įterptas vaizdas ir garsas su apkarpymu programoje, daugiakalbiai WebVTT subtitrai ir įgarsinimas kiekvienai skaidrei.',
  'product.slides.f6':
    'Viso ekrano pristatymas su pranešėjo rodiniu, laikmačio pauze, lazeriniu žymekliu (L), tiesioginiu rašikliu ir trintuku (D/E) bei skaidrių tinkleliu (G).',
  'product.slides.f7':
    'Pasirinktiniai pristatymai, laiko repeticija, animacijos ir perėjimai (nuvalymas, uždengimas, atidengimas, padalijimas, langelis) su trukme ir delsa.',
  'product.slides.f8':
    'Tiesioginis pristatymas per Sytue Cast, suplanuojant transliaciją ir sinchronizuojant aktyvią skaidrę.',
  'product.slides.f9':
    'Bendradarbiavimas realiuoju laiku su buvimu, prie skaidrės prisegti komentarai, viso pristatymo atšaukimas/pakartojimas ir skambučiai tiesiai iš pristatymo.',
  'product.slides.f10':
    'Skaidrių, objektų arba ruošinio apsauga nuo keitimų su slaptažodžiu arba be jo.',
  'product.slides.f11':
    'Prieinamumo tikrintuvas skaidrėse ir ruošinyje, paieška ir keitimas pranešėjo pastabose bei dalomosios medžiagos ar pastabų puslapių spausdinimas.',
  'product.slides.f12':
    'Eksportavimas į ODP, PPTX ir PDF; PowerPoint ir Impress failų atidarymas iš Drive.',
  'product.slides.f13': 'Automatinis išsaugojimas su visa versijų istorija.',
  'product.pdf.f1':
    'Greita peržiūra su struktūra, miniatiūromis, paryškinta paieška, grįžimu į ankstesnę vietą, tęsimu nuo ten, kur baigėte, tamsiu ir sepijos popieriumi, automatiniu slinkimu ir pristatymo režimu.',
  'product.pdf.f2':
    'Anotacijos: žymėjimas, pabraukimas, perbraukimas, komentarų gijos, piešimas ranka, figūros, rodyklės, savi antspaudai ir kontūro, užpildo bei nepermatomumo valdikliai.',
  'product.pdf.f3':
    'Teksto laukai, atstumo ir ploto matavimas, srities iškarpų kūrimas ir vaizdų išskyrimas.',
  'product.pdf.f4': 'Formos: esamų laukų pildymas arba savų formų kūrimas ir redagavimas.',
  'product.pdf.f5':
    'Skaitmeniniai parašai: pasirašymas jūsų sistemos sertifikatu (įskaitant kvalifikuotus spaudus) ir parašų prašymas iš asmenų jūsų organizacijoje ar už jos ribų.',
  'product.pdf.f6':
    'Parašų tikrinimo skydelis su pasirenkama OCSP/CRL atšaukimo patikra ir ES patikimų sąrašų palaikymu.',
  'product.pdf.f7':
    'Negrįžtamas užtušavimas: pažymėtas turinys pašalinamas iš paties failo, o ne tik paslepiamas vaizde.',
  'product.pdf.f8':
    'Vaizdinis puslapių tvarkymas: suliejimas, skaidymas į failus, išskyrimas, šalinimas, rikiavimas, pasukimas, įterpimas, dvigubų puslapių dalijimas, keli puslapiai lape ir lankstinuko maketas.',
  'product.pdf.f9':
    'Vaizdinis apkarpymas arba automatinis baltų paraščių pašalinimas, puslapių numeravimas (įskaitant Bates), antraštės, poraštės, vandens ženklai, fonai ir redaguojami metaduomenys.',
  'product.pdf.f10':
    'Dviejų PDF failų gretinis palyginimas ir pasirinktų puslapių atrankinis spausdinimas.',
  'product.pdf.f11':
    'OCR teksto sluoksnis paieškai nuskaitytuose PDF failuose (kai jūsų organizacija įjungia Sytue AI).',
  'product.pdf.f12': 'Slaptažodžiu apsaugoti dokumentai ir detalios teisės.',
  'product.pdf.f13': 'Skaitymas balsu su balso valdikliais ir naujausių pakeitimų atšaukimas.',
  'product.pdf.f14':
    'Visiškas palaikymas įrenginyje PDF failams iš jūsų šifruoto Drive seifo: apsauga, užtušavimas, pasirašymas, palyginimas ir sertifikavimas neišeinant iš įrenginio.',
  'product.calendar.f1':
    'Mėnesio, savaitės, pasirinktinis 2–6 dienų, dienos ir darbotvarkės rodiniai su mini mėnesio taškais, „Šiandien“, 12/24 val. formatu, pasirenkama pirmąja savaitės diena ir automatiniu atnaujinimu.',
  'product.calendar.f2': 'Antroji laiko juosta, rodoma greta jūsų pagrindinės darbotvarkės.',
  'product.calendar.f3':
    'Lankstus kartojimasis (kasdien, kas savaitę, kas mėnesį kas N arba pagal vietą mėnesyje); redaguokite tik šį, šį ir vėlesnius arba visus.',
  'product.calendar.f4':
    'Įvykių priminimai su atidėjimu, tiesioginis mygtukas „Prisijungti prie susitikimo“ ir sistemos įspėjimai net uždarius programą (taip pat bendrintuose kalendoriuose).',
  'product.calendar.f5':
    'Kvietimai su atsakymais (dalyvausiu, galbūt, ne), kelių pakviestų asmenų įklijavimas su Contacts automatiniu užbaigimu ir atmestų įvykių slėpimas.',
  'product.calendar.f6':
    '„Rasti laisvą laiką“ tarp pakviestų asmenų, laisvas/užimtas būsena, persidengimo įspėjimai ir bendrinamas užimtumas.',
  'product.calendar.f7': 'Rezervuojamos salės ir ištekliai su užimtumu realiuoju laiku.',
  'product.calendar.f8':
    'Bendrinami kalendoriai su leidimais, kalendorių rinkiniai, numatytasis kalendorius ir su jumis bendrinti kalendoriai.',
  'product.calendar.f9':
    'Išorinių kalendorių prenumerata (ICS), .ics failų importavimas, keli spalvomis pažymėti kalendoriai ir atskirų įvykių spalvos.',
  'product.calendar.f10':
    'Įvykių šablonai, greitas kūrimas, trukmės parinktys, spustelėjamos nuorodos ir įvykių kūrimas tiesiai iš Mail ar Notepads.',
  'product.calendar.f11':
    'Įvykio dubliavimas arba kopijavimas į kitą dieną ar kalendorių ir eksportavimas kaip .ics arba į sistemos kalendorių.',
  'product.calendar.f12': 'Spausdinkite savo darbotvarkę arba išsaugokite ją kaip PDF.',
  'product.calendar.f13':
    'Veikia su bet kuria CalDAV programa: Apple Calendar, Thunderbird ir kitomis.',
  'product.calendar.f14':
    'Eilė be ryšio ir sistemos kalendoriaus valdikliai kompiuteryje ir mobiliuosiuose įrenginiuose.',
  'product.contacts.f1':
    'Adresų knygos, įskaitant bendrą jūsų organizacijos katalogą ir grupavimą pagal organizaciją.',
  'product.contacts.f2':
    'Išsami kortelė: telefonai, el. paštas, adresai, organizacija, gimtadienis, sukaktys, greitieji užrašai su data, ryšiai ir nuotrauka.',
  'product.contacts.f3':
    'Naujausių sąveikų skydelis su paskutiniais laiškais ir Calendar įvykiais su tuo asmeniu bei asmenimis iš tos pačios organizacijos.',
  'product.contacts.f4':
    'Žymos (kuriamos iš karto žymint), mėgstamiausi ir neseniai peržiūrėti kontaktai.',
  'product.contacts.f5':
    'Dublikatų aptikimas ir suliejimas neprarandant duomenų, įspėjimas kuriant, jei asmuo jau yra, ir neišsamių kortelių filtras.',
  'product.contacts.f6':
    'vCard ir CSV importavimas bei eksportavimas; kortelės ar nuorodos kopijavimas, dubliavimas, bendrinimas el. paštu arba vieno kontakto eksportavimas.',
  'product.contacts.f7':
    'Masiniai veiksmai: atrinktų el. pašto adresų kopijavimas, telefonų peržiūra ar susitikimo planavimas, taip pat šiukšlinė su visišku atkūrimu.',
  'product.contacts.f8':
    'Akimirksnio paieška su operatoriais, rikiavimas pagal pavardę ir automatinis užbaigimas rašant Mail bei Calendar.',
  'product.contacts.f9': 'Veikia su bet kuria CardDAV programa.',
  'product.contacts.f10':
    'Artėjantys gimtadieniai ir sukaktys iš jūsų adresų knygos su pridėjimu į Calendar vienu spustelėjimu.',
  'product.contacts.f11':
    'Pradėkite susitikimą, siųskite SMS arba kopijuokite el. pašto adresą neišeidami iš kortelės.',
  'product.contacts.f12': 'Spustelėjami ryšiai, tiesiogiai atidarantys susietą kontaktą.',
  'product.contacts.f13':
    'Pasiekiama be ryšio kompiuteryje ir mobiliuosiuose įrenginiuose, su pasirenkamu sinchronizavimu su Sytue.',
  'product.notes.f1':
    'Įdėtinės užrašų knygelės su piktograma, spalva, mėgstamiausiais ir archyvu; keturi rodiniai: laisva drobė, stulpeliai, sąrašas ir žymų lenta.',
  'product.notes.f2':
    'Dienoraštis su dienos, savaitės ir mėnesio rodiniais, „Šią dieną“ iš ankstesnių metų, integruota Calendar darbotvarke ir greitojo užrašymo sintakse.',
  'product.notes.f3':
    'Bendras užduočių rodinys iš visų knygelių (laukiančios, atliktos, atšauktos, atidėjimas, perkėlimas su použduotimis) ir pasikartojantys priminimai net uždarius programą.',
  'product.notes.f4':
    'Blokų rengyklė su „/“ ir „+“ meniu: išnašų skydeliai, sutraukiami skyriai, būsenos ženkleliai, sprendimai, datos, stulpeliai, spalvintas kodas, vaizdai ir failai.',
  'product.notes.f5':
    'Piešimas ranka bet kuriame užraše su Apple Pencil, S Pen ir kitais rašikliais (spaudimas, trintukas ir dvigubas bakstelėjimas), išsaugomas PNG formatu su redaguojamais potėpiais.',
  'product.notes.f6':
    'Dvylika užrašų tipų: tekstas, užduotys, nuorodos, spalva, vaizdas ir gyvos nuorodos į Drive, Docus, Calendar, Rooms bei kitus užrašus.',
  'product.notes.f7':
    'Viki stiliaus nuorodos „[[“, paminėjimai „@“, atgalinės nuorodos, integruotas Markdown, greitasis skaičiavimas „=“, jaustukų parinkiklis („:“) ir rankenėlės blokams pertvarkyti ar keisti.',
  'product.notes.f8':
    'Rikiuojamos lentelės su antraštės eilutėmis, sumomis, sujungtais langeliais ir CSV kopijavimu/įklijavimu bei žymimieji langeliai, pažymimi neatidarant rengyklės.',
  'product.notes.f9':
    'Susikaupimas rašant: skaitymo pločio perjungimas, susikaupimo režimas, žodžių tikslas, turinys, skaitymo trukmė, paieška ir keitimas užraše ar knygelėje ir savi šablonai.',
  'product.notes.f10':
    'Užrašų įrankiai: užrašų sujungimas, padalijimas pagal antraštes, žymimųjų langelių pavertimas užduotimis, versijų palyginimas, užrašų apsauga ir kopijavimas kaip Markdown.',
  'product.notes.f11':
    'Matomumas pagal užrašų knygelę: privatus, asmeninis, organizacijos arba vieša nuoroda.',
  'product.notes.f12':
    'Ištisinis šifravimas jautrioms užrašų knygelėms, atrakinamas prisijungus su Sytue ID, ir neaktyvumo užraktas: Sytue negali jų perskaityti.',
  'product.notes.f13':
    'Jūs sprendžiate, kurios užrašų knygelės patenka į rinkinio paiešką, su filtrais ir naujausiomis paieškomis.',
  'product.notes.f14':
    'Visos užrašų knygelės arba vieno užrašo eksportavimas į HTML, PDF, Markdown ir kitus formatus; atsarginių kopijų importavimas.',
  'product.notes.f15':
    'Užrašo bendrinimas į Rooms kanalą, nuvilkimas arba įklijavimas užrašams kurti ir knygelių perkėlimas ar dubliavimas.',
  'product.notes.f16': 'Visavertė užrašymo be ryšio eilė ir atidarytų knygelių skaitymas.',
  'product.photos.tagline':
    'Jūsų nuotraukos ir visavertė nedestrukcinė vaizdų rengyklė, neišvykstant iš Europos.',
  'product.photos.standard':
    'Originalai Sytue Drive; vieningas redagavimo variklis naršyklėje ir vietinėse programose',
  'product.photos.p1':
    'Laiko juosta pagal dieną, mėnesį ar metus, albumai, gretinis palyginimas ir ištisiniu šifravimu apsaugota galerija.',
  'product.photos.p2':
    'Nedestrukciniai sluoksniai, grupės, kaukės, maišymo režimai, sluoksnių efektai, korekcijos ir gyvi filtrai.',
  'product.photos.p3':
    'Visapusiškas retušavimas, Plastika, tapyba savais ir ABR teptukais, tinklelio iškraipymas, 360° projekcija ir vektorinė plunksna.',
  'product.photos.p4':
    'Kiekvienas pakeitimas yra receptas: originalas Drive niekada neliečiamas, su išsišakojančia istorija ir momentinėmis kopijomis.',
  'product.photos.f1':
    'Laiko juosta pagal dieną, mėnesį ar metus su šuoliu į datą, išlygiuotu tinkleliu, kelių pasirinkimu, prisiminimais, dublikatų paieška ir 2–10 nuotraukų gretiniu palyginimu.',
  'product.photos.f2':
    'Albumai (kūrimas, pervardijimas, prisegimas, paieška, rikiavimas, viršelis), viso ekrano peržiūra su skaidrių rodymu, pasirenkami DI alternatyvieji tekstai bei albumų pasiūlymai ir šiukšlinė su atkūrimu.',
  'product.photos.f3':
    'Originalai saugomi jūsų Sytue Drive, EXIF duomenys skaitomi vietoje, ištisiniu šifravimu apsaugotos nuotraukos ir albumai veikia sklandžiai, o eksportas vyksta visa raiška.',
  'product.photos.f4':
    'Nedestrukcinis receptų variklis, vieną kartą sukompiliuotas Go kalba identiškiems pikseliams naršyklėje, vietinėse programose ir serverio eksporte visa raiška.',
  'product.photos.f5':
    'Visavertis sluoksnių rinkinys: įdėtinės grupės, apkarpymo kaukės, nepermatomumas, visi maišymo režimai, toniniai maišymo diapazonai, užrakinimas, susiejimas, spalvų žymos, paieška, izoliavimas, sluoksnių būsenos ir 10 sluoksnių efektų.',
  'product.photos.f6':
    'Įdėkite kitą galerijos nuotrauką kaip sluoksnį su jos pačios redagavimu: perkėlimas, mastelio keitimas, posvyris, pasukimas, apvertimas, kartojimas kaip rašto, užpildas arba poslinkio žemėlapis.',
  'product.photos.f7':
    'Visapusiškas žymėjimas: rėmeliai, laisvasis/daugiakampis/magnetinis lasas, stebuklinga lazdelė, žymėjimo teptukas, objekto parinkimas įrenginyje, pagal spalvą, šviesą, kanalą ar sluoksnį, tikslinimo teptukas, išsaugojimas ir eksportas.',
  'product.photos.f8':
    'Nedestrukcinės kaukės: teptukas, daugiapakopiai gradientai, skaistis, spalva, kanalas, dažnių juosta, sluoksnio forma ir sudėtinės kaukės — perkeliamos, pasukamos ir tikslinamos.',
  'product.photos.f9':
    'Šviesos ir spalvų korekcijos: ekspozicija, lygiai, kreivės, HSL pagal spalvą, perspalvinimas, kanalų maišytuvas, pasirinktinė spalva, gradiento žemėlapis, dvigubas tonavimas, pilkas taškas, objektyvo korekcija, normalių žemėlapis, išankstiniai nustatymai ir 3D LUT (.cube, .3dl, .csp, .look importas ir eksportas).',
  'product.photos.f10':
    'Gyvi filtrai: Gauso, medianos, dvikryptis, taškinis ir lauko gylio suliejimas, ryškinimas, detalės ir triukšmas, dulkės ir įbrėžimai, spektrinių raštų šalinimas, apšvietimas, reljefas, pustoniai, iškraipymas, Voronoi, poslinkis ir savitos lygtys.',
  'product.photos.f11':
    'Visapusiškas retušavimas: kontekstinis užpildymas įrenginyje, dėmelių šalinimas, lopymas, klonavimas ir gydymas (su masteliu, pasukimu, apvertimu ar šaltiniu iš kitos nuotraukos), tepimas, toninis šviesinimas/tamsinimas, raudonos akys, atskiri retušavimo sluoksniai ir dažnių atskyrimas.',
  'product.photos.f12':
    'Tinklelio Plastika: stūmimas, pūtimas, suspaudimas, sukimas, turbulencija, klonavimas, atkūrimas ir sričių užšaldymas su reguliuojamu stiprumu ir teptuko profiliu.',
  'product.photos.f13':
    'Tapybos sluoksniai su 32 integruotais teptukais, pikselių teptuku, šviesos ar pigmento maišymo teptuku, spalvos keitimu, užpildymu, fono ir spalvos trintukais, atšaukimo teptuku, simetrija, stabilizatoriumi ir dviem spalvomis.',
  'product.photos.f14':
    'Savų teptukų rengyklė ir kategorijos: kurkite teptukus nuo nulio, iš vaizdo ar žymėjimo, importuokite ir eksportuokite .abr rinkinius ir pieškite su spaudimu, trintuku bei dvigubu bakstelėjimu naudojant Apple Pencil, S Pen ir kitus rašiklius.',
  'product.photos.f15':
    'Vaizdo dydžio keitimas (7 perskaičiavimo algoritmai, įskaitant xBR ir EPX pikselių menui, su DPI) ir drobės dydis; apkarpymas pagal tikslų dydį, santykį, žymėjimą ar už rėmo su kreiptuvais, apkarpytos srities rodymu ir ištiesinimu pagal liniją.',
  'product.photos.f16':
    'Nedestrukciniai geometrijos sluoksniai: Bézier tinklelio iškraipymas, vienos ir dviejų plokštumų perspektyva, inkariniai taškai ir gyva projekcija pasvirusiems paviršiams ar 360° nuotraukoms redaguoti tiesiai.',
  'product.photos.f17':
    '25 parametrinės vektorinės figūros su redaguojamais matmenimis, gyvi QR kodai, vientisi ir gradientiniai užpildai bei kontūrai, punktyrinės linijos, galai, rodyklės, spaudimo profiliai ir teksto blokai.',
  'product.photos.f18':
    'Plunksnos įrankis ir Bézier mazgų redagavimas (aštrūs, sklandūs ir automatiniai mazgai), taip pat nedestrukcinės sudėtinės figūros ir Būlio operacijos (sudėtis, atimtis, sankirta, pašalinimas, padalijimas ir sujungimas).',
  'product.photos.f19':
    'Liniuotės (su tikruoju masteliu), kreiptuvai, stulpeliai, paraštės, įprasti ir izometriniai tinkleliai, visuotinis pritraukimas, atstumo/kampo/ploto matavimas, žymeklio informacija, spalvos mėginiai ir gyvi analizatoriai (histograma, bangos forma, paradas, vektorskopas, spektrinis tankis).',
  'product.photos.f20':
    'Sklandus mastelio keitimas, slinkimas ir drobės sukimas su didinamuoju stiklu, navigatoriumi, išsaugotais rodiniais, antruoju rodiniu, pikselių tinkleliu ir prieš/po uždanga, taip pat išsišakojančios istorijos medis (pasirenkamai saugomas su nuotrauka) ir momentinės kopijos.',
  'product.rooms.f1':
    'Vieši ir privatūs kanalai kategorijose, tiesioginės žinutės, grupės ir pokalbiai tarp organizacijų per visuotinį @naudotojovardą.',
  'product.rooms.f2':
    'Ištisinio šifravimo žinutės įrenginiuose per Matrix, automatiškai atrakinamos su Sytue ID, su automatiniu raktų atkūrimu ir skaitymu be ryšio prisijungiant iš naujo.',
  'product.rooms.f3':
    'Gijos, reakcijos, citatos, paminėjimai, prisegimai, išsaugotos žinutės, išsaugoti atsakymai, juodraščiai, priminimai, kelių pasirinkimas ir ištrynimo atšaukimas.',
  'product.rooms.f4':
    'Formatavimas su „Aa“ juosta ir sparčiaisiais klavišais: paryškinimas, kursyvas, kodas, citatos, sąrašai, #kanalų nuorodos ir URL.',
  'product.rooms.f5':
    'Priedai, vaizdai su mastelio peržiūra, GIF ir savi jaustukai; failų bendrinimas iš Drive arba šifruotų priedų išsaugojimas tiesiai į Drive.',
  'product.rooms.f6':
    'Balso žinutės, suplanuotas siuntimas, prioritetas, skaitymo patvirtinimas, „matė“ ir sutraukiamos ilgos žinutės.',
  'product.rooms.f7': 'Komandos su „/“ ir kortelės: apklausos ir priskiriamos užduotys.',
  'product.rooms.f8':
    'Vaizdo skambučiai kanale: kamera, ekranas, pakelta ranka, pokalbis, įrašymas, kalbėjimas paspaudus, nutildyto mikrofono įspėjimas, spartieji klavišai ir skambučio trukmė.',
  'product.rooms.f9':
    'Suplanuoti susitikimai, kvietimo nuorodos ir išoriniai ryšiai (įskaitant Google Meet nuorodas).',
  'product.rooms.f10': 'Botai, webhookai ir integracijos su kitais įrankiais.',
  'product.rooms.f11':
    'Asmenų kortelės (būsena, el. paštas, vietos laikas, žinutė, skambutis), buvimas, pasirinktinė būsena, pranešimai pagal kanalą, paslėptos peržiūros ir garso nustatymai pagal įrenginį.',
  'product.rooms.f12':
    'Tik neskaitytų kanalų filtras, atskiras Paminėjimų rodinys ir perėjimas prie pasirinktos datos.',
  'product.rooms.f13': 'Paieška istorijoje ir iš viso rinkinio.',
  'product.rooms.f14':
    'Realusis laikas per WebSocket, su greitu prisijungimu iš naujo be prarastų žinučių.',
  'product.rooms.f15':
    'Greitas kanalų perjungiklis su Ctrl+G, visko pažymėjimas kaip skaityto ir spartieji klavišai su „?“.',
  'product.rooms.f16':
    'Visavertės vietinės kompiuterio ir mobiliosios programos su sistemos pranešimais.',
  'product.cast.tagline':
    'Jūsų vaizdo įrašai ir tiesioginės transliacijos, pagal užklausą ir realiuoju laiku, neišvykstant iš Europos.',
  'product.cast.standard':
    'HLS atkūrimas naršyklėje; RTMP įvestis iš bet kurios transliavimo programos',
  'product.cast.p1': 'Įkelkite vaizdo įrašą, pasirinkite kokybę ir konvertuokite į 8 formatus.',
  'product.cast.p2':
    'Transliuokite tiesiogiai iš transliavimo programos, naršyklės ar programėlės — arba įrašykite ir apkarpykite be ryšio.',
  'product.cast.p3':
    'Keturi matomumo lygiai: viešas, neįtrauktas į sąrašą, organizacija arba konkretūs asmenys.',
  'product.cast.p4':
    'Skyriai, subtitrai, pastabos su laiko žyma, tiesioginis pokalbis ir moderuojami komentarai.',
  'product.cast.f1':
    'Vaizdo įrašų iki 8 GiB įkėlimas su eile ir eiga, renkantis perkodavimo kokybę ir vietos sąmatą bei išsaugant originalą.',
  'product.cast.f2':
    'Originalo atsisiuntimas arba vaizdo įrašų konvertavimas į MP4, WebM, MOV, MKV, GIF, MP3, M4A arba Opus.',
  'product.cast.f3':
    'Adaptyvus atkūrimas su įsimenama kokybe, garsumu ir greičiu (0,5× iki 2×), vaizdas vaizde, kino režimas, miego laikmatis ir savi subtitrai.',
  'product.cast.f4':
    'Skyriai slankiklio juostoje, spustelėjamos laiko žymos, žingsnis po kadro, atkarpos kartojimas, kadro išsaugojimas ar kopijavimas ir bendrinimas nuo pasirinktos akimirkos.',
  'product.cast.f5':
    'Tiesioginė transliacija iš transliavimo programos per RTMP su asmeniniu srauto raktu, kurį galima bet kada atnaujinti.',
  'product.cast.f6':
    'Tiesioginė transliacija iš naršyklės ar programėlės su kameros/mikrofono parinkikliu ir lygio matuokliu, arba įrašymas netransliuojant ir apkarpymas prieš skelbiant.',
  'product.cast.f7':
    'Ekrano bendrinimas palaikomose naršyklėse, kompiuteriuose ir Android; tiesioginių transliacijų įrašai automatiškai tampa vaizdo įrašais pagal užklausą.',
  'product.cast.f8': 'Viešas pradžios puslapis ir indeksuojamas kanalas kiekvienai organizacijai.',
  'product.cast.f9':
    'Neįtrauktos į sąrašą nuorodos, tik organizacijai skirti įrašai arba prieiga konkretiems asmenims pagal @naudotojovardą.',
  'product.cast.f10':
    'Tiesioginis pokalbis ir komentarų gijos su laiko žymomis (ieškomi ir rikiuojami), moderuojami savininko ir organizacijos administracijos.',
  'product.cast.f11':
    'Asmeninės bibliotekos įrankiai: žiūrėjimo tęsimas, sąrašas „Žiūrėti vėliau“, privačios pastabos su laiko žyma, skyrių rengyklė ir masinis vaizdo įrašų valdymas.',
  'product.cast.f12':
    'Tinkinamas įterpiamas grotuvas ir oEmbed viešiems ir neįtrauktiems vaizdo įrašams.',
  'product.cast.f13': 'Saugykla skaičiuojama iš jūsų Sytue Drive kvotos; viskas Europos Sąjungoje.',
  'product.cast.f14':
    '„Įkelti į Cast“ iš Sytue Drive: vaizdo įrašo kopija nukeliauja į Cast, o failas lieka Drive.',
  'product.pages.tagline':
    'Jūsų įmonės svetainė ir jos parduotuvė, sukurtos vaizdiniame redaktoriuje ir paskelbtos nepaliekant Europos.',
  'product.pages.standard':
    'Statinis, prieinamas HTML ir CSS be trečiųjų šalių slapukų; eksportas į Astro',
  'product.pages.p1':
    'Vaizdinis redaktorius su rėmeliais, kurie patys prisitaiko prie kompiuterio, planšetės ir telefono.',
  'product.pages.p2':
    'Daugiau nei 140 šablonų pagal sektorių su tikrais tekstais ir viešojo domeno nuotraukomis.',
  'product.pages.p3': 'Parduotuvė su katalogu, krepšeliu ir mokėjimais į jūsų įmonės sąskaitą.',
  'product.pages.p4': 'Jūsų pačių domenas su automatiniu sertifikatu arba adresas sites.sytue.eu.',
  'product.pages.f1':
    'Rėmeliais pagrįstas vaizdinis redaktorius su automatiniu išdėstymu, pakartotinai naudojamais komponentais ir paruoštomis sekcijomis.',
  'product.pages.f2':
    'Trys lūžio taškai (kompiuteris, planšetė ir telefonas), kiekvienas su savo nustatymais.',
  'product.pages.f3': 'Lankytojų analitika be slapukų, svetainės skydelyje.',
  'product.pages.f4':
    'Daugiakalbės svetainės su kiekvienos kalbos adresais, hreflang ir Sytue AI padedamu vertimu.',
  'product.pages.f5':
    'Vaizdai iš jūsų kompiuterio, Sytue Drive arba Sytue Photos, su alternatyviuoju tekstu, kurio prašoma įterpiant.',
  'product.pages.f6':
    'Parduotuvė su variantais, atsargomis, PVM pagal produktą ir mokėjimu per Mollie, Adyen, Redsys ar Stripe.',
  'product.pages.f7':
    'Užsakymai su supaprastinta sąskaita faktūra, kurią išrašo Sytue ERP, ir atsisakymas tiesiai iš svetainės.',
  'product.pages.f8':
    'Formos su sutikimu, žinučių dėžutė ir pranešimai jūsų organizacijos žmonėms.',
  'product.pages.f9':
    'Pavadintos versijos, peržiūra už slaptos nuorodos ir grįžimas prie bet kurio ankstesnio paskelbimo.',
  'product.pages.f10':
    'Kodo eksportas į Astro, React, Next.js ir savąsias programėles, o katalogo – į Shopify, WooCommerce ir kitas platformas.',
  'product.pages.f11':
    'Įterpkite tik skaitymui skirtas gyvas lenteles tiesiai iš Sytue Dashboards naudodami atšaukiamus prieigos raktus.',
  'product.bases.tagline':
    'Išoriniai duomenys, susietos lentelės ir interaktyvios ataskaitos su leidimais ir visu pakeitimų žurnalu.',
  'product.bases.standard':
    'Atviros SQL, CSV ir JSON jungtys; schemą ir ryšius užtikrina pati duomenų bazė',
  'product.bases.p1':
    'Interaktyvios ataskaitos 16:9 drobėje: diagramos, kortelės, lentelės, matricos, filtravimo juostos ir kryžminis filtravimas.',
  'product.bases.p2':
    'Pildykite lenteles iš PostgreSQL, MySQL, MariaDB, SQL Server arba REST API su rankiniu ar suplanuotu atnaujinimu.',
  'product.bases.p3':
    'Klientai, užsakymai ar atsargos susietose lentelėse su apskaičiuotais laukais, rodiniais, formomis ir naudotojų scenarijais.',
  'product.bases.p4':
    'Leidimai pagal vaidmenį, visas pakeitimų pėdsakas ir atviras eksportas — jūsų duomenys lieka ES.',
  'product.bases.f1':
    'Lentelės su tipizuotais laukais (tekstas, skaičius, data, žymimasis langelis, vienas/keli pasirinkimai, priedas, įvertinimas) ir formulėmis skaičiuojamais laukais.',
  'product.bases.f2':
    'Ryšiai tarp lentelių: susiekite užsakymą su klientu, o duomenų bazė neleis nutraukti ryšio.',
  'product.bases.f3':
    'Kelių puslapių interaktyvios ataskaitos 16:9 drobėje su nuvilkimu: stulpelinės, juostinės, linijinės, ploto, skritulinės, žiedinės ir sklaidos diagramos, KPI kortelės, lentelės, matricos, filtravimo juostos ir tekstas.',
  'product.bases.f4':
    'Serverio agregavimas visoje lentelėje su kryžminiu filtravimu: spustelėkite bet kurią juostą ar sektorių, kad išfiltruotumėte likusią ataskaitą.',
  'product.bases.f5':
    'Išoriniai duomenų šaltiniai: tik skaitymui skirtų lentelių pildymas iš PostgreSQL, MySQL, MariaDB, SQL Server arba REST API su peržiūra ir rankiniu ar suplanuotu atnaujinimu.',
  'product.bases.f6':
    'Išsaugoti rodiniai tinklelio, lentos, galerijos ir diagramos išdėstymuose su kelių stulpelių rikiavimu, santykiniais datos filtrais, sutraukiamomis grupėmis, eilučių spalvomis ir stulpelių suvestinėmis.',
  'product.bases.f7':
    'Viešos formos su privalomais laukais įrašams rinkti ir izoliuoti naudotojų scenarijai darbui su lentelėmis automatizuoti.',
  'product.bases.f8':
    'Klaviatūra redaguojamas tinklelis su masiniais kelių eilučių veiksmais, langelių diapazonų kopijavimu/pildymu, atšaukimu ir pakartojimu bei kiekvieno įrašo komentarais su atsakymais.',
  'product.bases.f9':
    'Tik skaitymui skirtos jungtys su atšaukiamais raktais užklausoms į lenteles ir rodinius tiesiai iš Sytue Calcus ir Sytue Webs.',
  'product.bases.f10':
    'Leidimai pagal duomenų bazę ir lentelę: savininkas, redaktorius, komentatorius ir skaitytojas.',
  'product.bases.f11':
    'Bazių šablonai, lentelių dubliavimas, CSV importavimas ar papildymas suderinant stulpelius ir eksportavimas į CSV ar JSON.',
  'product.bases.f12':
    'Kiekvieno pakeitimo audito žurnalas: kas, kuris įrašas ir laukas, prieš ir po.',
  'product.cloud.f12':
    'Naudojimas, išlaidos ir europietiškas sąskaitų išrašymas toje pačioje konsolėje.',
  'product.cloud.f11': 'Žmonės, API prieigos raktai ir eksportuojamas audito žurnalas.',
  'product.cloud.f10': 'Privatumą gerbianti žiniatinklio analitika be slapukų.',
  'product.cloud.f9': 'Suplanuotos užduotys ir projektų šablonai.',
  'product.cloud.f8': 'Terminalas konteineryje; paslaugos paleidimas iš naujo arba pristabdymas.',
  'product.cloud.f7': 'Tiesioginiai žurnalai, metrikos ir stebėsena su įspėjimais.',
  'product.cloud.f6': 'Aplinkos kintamieji ir paslaptys kiekvienai aplinkai.',
  'product.cloud.f5': 'Nuosavi domenai su automatiniu TLS; peradresavimai ir antraštės.',
  'product.cloud.f4': 'S3 saugykla ir valdomos funkcijos.',
  'product.cloud.f3': 'Postgres duomenų bazės su automatine REST API ir SQL rengykle.',
  'product.cloud.f2': 'Peržiūra kiekvienam PR ir grąžinimas į bet kurį diegimą vienu spustelėjimu.',
  'product.cloud.f1':
    'Projektai iš jūsų saugyklos (GitHub, GitLab ar nuosavo Git) su diegimu po kiekvieno push.',
  'product.console.f1': 'Skydelis su organizacijos būkle ir tuo, kas šiandien verta dėmesio.',
  'product.console.f2':
    'Paskyros: įtraukimas, sustabdymas, slaptažodžio ir MFA atstatymas, seansai, slapyvardžiai ir pašto dėžutė.',
  'product.console.f3':
    'Statinės grupės ir taisyklėmis pagrįstos dinaminės grupės; vaidmenys su teisėmis.',
  'product.console.f4': 'Privilegijuota prieiga (PIM): laikinas aktyvinimas su patvirtinimu.',
  'product.console.f5':
    'SSO su SAML ar OIDC paslaugų teikėjais ir ryšio patikra; naudotojų teikimas per SCIM.',
  'product.console.f6': 'Sąlyginės prieigos taisyklės ir patikimų įrenginių sąrašas.',
  'product.console.f7':
    'Integracijos: OIDC klientai, SAML ir trečiųjų šalių ryšiai; produktų pakeitimas.',
  'product.console.f8': 'Turinio perkėlimas: migracija iš kitų paslaugų teikėjų.',
  'product.console.f9':
    'Dokumentų rengyklė, Rooms kanalai, tarporganizacinės Rooms taisyklės ir išorinių parašo prašymų politika.',
  'product.console.f10':
    'Valdysena: teisinis sulaikymas, konfidencialumo žymos, BDAR privatumo ir DSR įrašai, turinio moderavimas ir slaptažodžių politika.',
  'product.console.f11': 'Sytue ERP prieigos valdymas pagal modulį visoje jūsų organizacijoje.',
  'product.console.f12':
    'Audito žurnalas su CSV eksportu ir persiuntimu į jūsų SIEM; paslaugų žurnalai.',
  'product.console.f13':
    'Jūsų domenas ir prekių ženklas: organizacijos logotipas, akcento spalva ir pašto domenas.',
  'product.console.f14':
    'Faktinės prieigos peržiūra, išėjimo procesai ir masiniai paskyrų įrankiai.',
  'product.id.f1':
    'Vienkartinis prisijungimas (OpenID Connect ir OAuth 2.0 su PKCE) rinkiniui ir jūsų programoms.',
  'product.id.f2':
    'Prisijungus atrakinamas pokvantinis šifruotas seifas Drive, Mail, Photos, Notepads ir Rooms programose — jūsų raktas niekada nepalieka įrenginio nešifruotu tekstu.',
  'product.id.f3': 'Prieigos raktai (WebAuthn) ir TOTP MFA su atkūrimo kodais.',
  'product.id.f4':
    'Prisijungimas el. paštu, visuotiniu @naudotojovardu arba patvirtintu mobiliojo numeriu ir asmeninio adreso keitimas, paliekant senąjį rezervuotą kaip slapyvardį.',
  'product.id.f5': 'Programų slaptažodžiai IMAP ir klientams, kurie nepalaiko OIDC.',
  'product.id.f6': 'Seansai ir įrenginiai: atšaukite vieną arba visus likusius.',
  'product.id.f7': 'SAML federacija su jūsų IdP, ir Sytue kaip SAML IdP kitoms programoms.',
  'product.id.f8': 'SCIM naudotojų teikimas iš jūsų katalogo.',
  'product.id.f9': 'Kvietimai, el. pašto ir SMS patvirtinimas bei slaptažodžio atkūrimas.',
  'product.id.f10': 'Profilis iPhone ir Mac (.mobileconfig) vienu bakstelėjimu.',
  'product.id.f11': 'Organizacijos nustatytos slaptažodžių politikos ir prieigos taisyklės.',
  'product.id.f12':
    'Savitarnos BDAR duomenų eksportas, paskyros ištrynimas su 30 dienų atšaukimo langu, dinaminė klientų registracija (DCR) ir standartinis aptikimas.',
  'product.erp.f1':
    'Dvidešimt keturi moduliai ir trisdešimt šeši modeliai vienoje paslaugoje ir vienoje duomenų bazėje.',
  'product.erp.f2':
    'Modelių katalogas yra duomenys: kiekvienas modulis aprašo savo laukus, būsenas ir sąrašo stulpelius.',
  'product.erp.f3':
    'Naujas modulis – tai vienas JSON failas — be DDL, be migracijos ir be lentelių užrakinimo.',
  'product.erp.f4':
    'Viena API visiems trisdešimt šešiems modeliams ir viena sąsaja su išsaugotais rodiniais, Kanban lentomis, kalendoriaus rodiniu ir pasirinktiniais stulpeliais.',
  'product.erp.f5':
    'Dvejybinė apskaita su sumomis sveikaisiais centais; nė vieno skaičiaus slankiuoju kableliu.',
  'product.erp.f6': 'Balansą tikrina duomenų bazė patvirtinant operaciją, o ne programos kodas.',
  'product.erp.f7':
    'Uždaryti įrašai yra nekintami: jų negalima keisti, ištrinti ar papildyti naujomis eilutėmis, su apskaitos laikotarpio uždarymu.',
  'product.erp.f8':
    'Vienas dokumentas, vienas įrašas: pakartotinis bandymas ar dvi atviros kortelės negali padvigubinti pajamų.',
  'product.erp.f9':
    'Ispanijos ir Europos sąskaitų išrašymas: klastojimui atspari VERI*FACTU grandinė, Facturae ir UBL e. sąskaitos, kreditinės sąskaitos, PDF generavimas ir siuntimas el. paštu.',
  'product.erp.f10':
    'Gautinos, mokėtinos sumos ir ataskaitos: skolos senaties grupės, masiniai mokėjimo priminimai, pinigų srautų prognozė, Norma 43 banko importas, didžioji knyga, bandomasis balansas, pelno ataskaita ir balansas.',
  'product.erp.f11':
    'Integruota kasos sistema (POS): katalogas, krepšelis, brūkšninių kodų skaitytuvas, atsiskaitymas grynaisiais ir kortele, atidėti pardavimai ir kasos uždarymo perskaičiavimas.',
  'product.erp.f12':
    'Leidimai pagal modulį ir veiksmą, tvirtinimo eigos, išorinės jungtys (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards ir pasirenkamas Sytue AI su patvirtinimu.',
  'product.erp.f13':
    'Bendros etiketės pateikiamos visomis 26 kalbomis, o neišverstas laukas sustabdo paslaugos paleidimą.',
  'product.erp.f14':
    'Indeksais pagrįsti sąrašai: pirmasis dvidešimties tūkstančių eilučių puslapis pateikiamas greičiau nei per milisekundę.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Atsisiuntimai — Sytue One kompiuteriui ir mobiliesiems',
  'meta.downloads.description':
    'Vietinės Sytue One programos macOS, Windows, Linux, iOS ir Android sistemoms. Visas rinkinys jūsų įrenginyje, su kiekvienos sistemos integracijomis.',
  'downloads.overline': 'Programos',
  'downloads.h1': 'Sytue One jūsų įrenginyje',
  'downloads.intro':
    'Tikros kompiuterio ir mobiliosios programos: jos įdiegiamos, veikia 100 % be ryšio ir be paskyros (prisijungimas prie Sytue pasirenkamas, su vedlio padedamu vietinių duomenų įkėlimu), praneša per jūsų OS ir atidaro failus tiesiai iš jūsų kompiuterio.',
  'downloads.desktop.title': 'Kompiuteris',
  'downloads.desktop.body':
    'Vietinės programos, piešiamos tiesiai vaizdo plokšte — be įterptos naršyklės, su greitu paleidimu, pasirašytais automatiniais atnaujinimais, interaktyviais sistemos valdikliais ir visišku darbu be ryšio.',
  'downloads.apps.title': 'Tik tai, ko reikia',
  'downloads.apps.body':
    'Sytue One apima visą darbo dieną. Jei norite tik disko, Sytue Drive galima įdiegti atskirai.',
  'downloads.includes': 'Apima:',
  'downloads.mobile.title': 'Mobilieji',
  'downloads.mobile.body':
    'Vietinės iOS ir Android programos su režimu be ryšio, interaktyviais pradžios ekrano valdikliais, sistemos pranešimais, Apple Pencil ir S Pen palaikymu bei planšetėms ir sulankstomiems įrenginiams prisitaikančiu išdėstymu.',
  'downloads.selfhost.title': 'Jūsų organizacija turi nuosavą domeną?',
  'downloads.selfhost.body':
    'Vietinės programos jungiasi prie sytue.eu. Jei jūsų organizacija turi nuosavą diegimą, prisijunkite naršyklėje jos domene: paketas žiniatinklyje veikia taip pat.',
  'downloads.yourSystem': 'Jūsų sistema',
  'downloads.signInToGet': 'Prisijunkite, kad atsisiųstumėte',
  'downloads.direct': 'Atsisiųsti {format}',
  'downloads.checksums': 'Patikrinti SHA-256 kontrolines sumas',
  'downloads.store': 'Žiūrėti: {format}',
  'downloads.soon': 'Netrukus: {format}',
  'downloads.browser.text':
    'Mieliau naudojate naršyklę? Visas rinkinys žiniatinklyje veikia taip pat, nieko neįdiegiant:',
  'downloads.browser.link': 'atidaryti Sytue One',
  'platform.macos.req': 'macOS 11 arba naujesnė · Apple Silicon ir Intel',
  'platform.windows.req': 'Windows 10 arba naujesnė · 64 bitų',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bitų (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bitų',
  'platform.ios.req': 'iOS 14 arba naujesnė',
  'platform.android.req': 'Android 6.0 arba naujesnė',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Kiekviena rinkinio programa yra mūsų pačių paslauga, sukurta remiantis atvirais, paskelbtais protokolais.',
  'footer.products': 'Produktai',
  'footer.resources': 'Ištekliai',
  'footer.legal': 'Teisinė informacija',
  'footer.suite': 'Rinkinys',
  'footer.downloads': 'Atsisiųsti programas',
  'footer.sales': 'Susisiekti su pardavimų skyriumi',
  'footer.privacy': 'Privatumas ir BDAR',
  'footer.accessibility': 'Prieinamumas',
  'footer.openSource': 'Atvirasis kodas',
  'footer.legalNotice': 'Teisinis pranešimas',
  'footer.terms': 'Sąlygos',
  'footer.copyright':
    '© {year} Sytue · Duomenys talpinami ES („Scaleway“ fr-par / nl-ams · nuosava zona Madride).',
  'footer.privacyNotice':
    'Mes neparduodame jūsų duomenų ir nesidalijame jais su trečiosiomis šalimis. Nenaudojame jų profiliavimui, reklamai ar savo arba kitų paslaugų mokymui ar tobulinimui. Jie šifruojami perduodant ir saugant, o mūsų Europos infrastruktūrą palieka tik tiek, kiek būtina sąskaitoms išrašyti, pranešimams siųsti, kai programa uždaryta (tiesioginių pranešimų paslauga mato tik jūsų įrenginį ir laiką, niekada – turinį), ir jūsų įjungtose integracijose, kuriose trečioji šalis paprašys jūsų sutikimo dėl naudojamų duomenų.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Puslapis nerastas — Sytue One',
  'notFound.overline': 'Klaida 404',
  'notFound.title': 'Šis puslapis nerastas',
  'notFound.body':
    'Nuoroda galėjo pasikeisti. Grįžkite į pradžios puslapį arba susipažinkite su rinkiniu.',
  'notFound.home': 'Grįžti į pradžią',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Teisinis pranešimas — Sytue One',
  'meta.legal.description':
    'www.sytue.eu ir Sytue One paslaugos savininko identifikaciniai duomenys: Sytue Projects, S.L.',
  'aviso.title': 'Teisinis pranešimas',
  'aviso.intro':
    'Vadovaujantis Ispanijos liepos 11 d. įstatymo Nr. 34/2002 dėl informacinės visuomenės paslaugų ir elektroninės prekybos (LSSI) 10 straipsniu, pateikiami šios svetainės ir Sytue One paslaugos savininko identifikaciniai duomenys.',
  'aviso.review.body':
    'Šiame pranešime pateikti registro duomenys patikrinti Juridinių asmenų registre. Likęs tekstas yra teisiškai peržiūrimas, ir jo formuluotė gali keistis, nekeičiant to, kas aprašyta.',
  'aviso.owner.title': 'Savininkas',
  'aviso.owner.name': 'Pavadinimas',
  'aviso.owner.form': 'Teisinė forma',
  'aviso.owner.formValue':
    'Vienanarė ribotos atsakomybės bendrovė (sociedad limitada unipersonal) pagal Ispanijos teisę',
  'aviso.owner.nif': 'Mokesčių mokėtojo kodas (NIF)',
  'aviso.owner.address': 'Buveinė',
  'aviso.owner.registry': 'Įrašas registre',
  'aviso.owner.registryValue':
    'Madrido juridinių asmenų registras (Registro Mercantil de Madrid), 8 skyrius, lapas M-887153, 1 įrašas',
  'aviso.owner.email': 'El. paštas',
  'aviso.owner.web': 'Svetainė',
  'aviso.scope.title': 'Paskirtis',
  'aviso.scope.body':
    'Ši svetainė pristato Sytue One rinkinį ir suteikia prieigą prie jo programų. Naudojimąsi paslauga reglamentuoja Paslaugų teikimo sąlygos, o asmens duomenų tvarkymą – Privatumo politika; nuorodos į abu dokumentus pateikiamos kiekvieno puslapio poraštėje.',
  'aviso.ip.title': 'Intelektinė ir pramoninė nuosavybė',
  'aviso.ip.body':
    'Šios svetainės turinys (tekstai, dizainas, kodas, Sytue ir Sytue One prekių ženklai bei logotipai) priklauso Sytue Projects, S.L. arba naudojamas pagal licenciją. Trečiųjų šalių produktų pavadinimai, nurodyti kaip suderinamumo nuorodos, yra jų savininkų prekių ženklai.',
  'aviso.liability.title': 'Atsakomybė',
  'aviso.liability.body':
    'Sytue Projects, S.L. stengiasi, kad ši svetainė būtų pasiekiama ir atnaujinta, tačiau negarantuoja, kad nebus sutrikimų ar klaidų. Bendrovė neatsako už trečiųjų šalių svetainių, į kurias pateikiamos nuorodos, turinį.',
  'aviso.law.title': 'Taikytina teisė',
  'aviso.law.body':
    'Šiam pranešimui taikoma Ispanijos teisė. Vartotojams išlieka teisės ir jurisdikcija, kurias suteikia jų gyvenamosios vietos Europos Sąjungos valstybės teisė.',
  'aviso.updated': 'Paskutinį kartą atnaujinta: 2026 m. rugsėjo mėn.',
  'meta.accessibility.title': 'Prieinamumo pareiškimas — Sytue One',
  'meta.accessibility.description':
    'Kiek prieinami yra Sytue One rinkinys ir ši svetainė, ką matuojame, ko dar trūksta ir kaip mums apie tai pranešti.',
  'a11y.title': 'Prieinamumo pareiškimas',
  'a11y.intro':
    'Sytue siekia, kad Sytue One ir šia svetaine galėtų naudotis kiekvienas, nepriklausomai nuo naudojamų pagalbinių technologijų. Šis pareiškimas taikomas www.sytue.eu ir rinkinio žiniatinklio programoms.',
  'a11y.standard.title': 'Standartas, kurio laikomės',
  'a11y.standard.body':
    'Kuriame ir projektuojame pagal WCAG 2.1 AA lygį, į kurį nurodo Europos standartas EN 301 549 ir Europos prieinamumo aktas (Direktyva (ES) 2019/882).',
  'a11y.status.title': 'Atitikties būsena',
  'a11y.status.body':
    'Iš dalies atitinka: didžioji rinkinio dalis atitinka standartą, o toliau išvardytos dalys dar ne visiškai. Nepriklausomas auditas dar neužsakytas.',
  'a11y.measures.title': 'Ką darome, kad to pasiektume',
  'a11y.measures.design':
    'Viena dizaino sistema visam rinkiniui: teksto spalvos su patikrintu kontrastu, matomas fokusavimo žymeklis ant kiekvieno valdiklio ir meniu, dialogų bei sąrašų valdymas klaviatūra.',
  'a11y.measures.ci':
    'Automatiniai prieinamumo auditai („Lighthouse“) vykdomi integracijos procese po kiekvieno viešosios svetainės pakeitimo.',
  'a11y.measures.system':
    'Sąsaja paiso jūsų sistemos nustatymų: tamsios ar šviesios temos, sumažinto judesio ir teksto dydžio, be fiksuotų pikselių dydžių formų laukuose.',
  'a11y.measures.text':
    'Kiekvienas vaizdas, piktograma ir tuščia būsena turi tekstinę alternatyvą, o kiekvienas puslapis nurodo savo kalbą, kad ekrano skaitytuvai ją ištartų teisingai.',
  'a11y.limits.title': 'Žinomi apribojimai',
  'a11y.limits.body':
    'Skaičiuoklės tinklelis, skaidrių drobė ir PDF anotavimas yra sudėtingi redaktoriai, kuriuos dar reikia tobulinti, kad jais būtų galima visiškai naudotis klaviatūra ir ekrano skaitytuvu. Žmonių įkelti dokumentai ir failai rodomi tokie, kokie yra, ir mes jų nepritaikome.',
  'a11y.feedback.title': 'Praneškite, kas neveikia',
  'a11y.feedback.body':
    'Jei kuo nors rinkinyje ar šioje svetainėje naudotis sunku ar neįmanoma, parašykite mums — išnagrinėsime ir atsakysime:',
  'a11y.enforcement.title': 'Jei atsakymas netenkina',
  'a11y.enforcement.body':
    'Jei atsakymas į praneštą kliūtį netenkina, galite kreiptis į už prieinamumą atsakingą instituciją savo šalyje pagal Europos prieinamumo aktą.',
  'a11y.updated':
    'Šis pareiškimas parengtas 2026 m. rugsėjo mėn. ir peržiūrimas, kai rinkinys iš esmės pasikeičia.',
  'meta.openSource.title': 'Atvirasis kodas — Sytue One',
  'meta.openSource.description':
    'Sytue kuria beveik viską nuo nulio, tačiau iš naujo neišranda to, kas jau gerai veikia. Atvirojo kodo projektai, kuriais remiasi paketas.',
  'oss.title': 'Atvirasis kodas',
  'oss.intro':
    'Sytue kuria beveik viską nuo nulio: paštą, redaktorius, kalendorių. Tačiau iš naujo neišranda to, kas jau gerai veikia. Tai atvirojo kodo projektai, kuriais remiasi kai kurios paketo dalys.',
  'oss.livekit.body':
    'Realaus laiko garsas ir vaizdas Sytue Rooms skambučiams veikia naudojant LiveKit.',
  'oss.postgres.body':
    'Kiekviena paketo paslauga saugo savo duomenis PostgreSQL, atskira duomenų bazė kiekvienai organizacijai.',
  'meta.privacy.title': 'Privatumas ir BDAR — Sytue One',
  'meta.privacy.description':
    'Kaip Sytue One tvarko asmens duomenis: duomenų valdytojas, duomenys, teisiniai pagrindai, saugojimas, duomenų tvarkytojai, sauga, tarptautinis perdavimas ir jūsų teisės pagal BDAR.',
  'legal.overline': 'Teisinė informacija',
  'legal.updated': 'Paskutinį kartą atnaujinta: 2026 m. liepos mėn.',
  'legal.review.title': 'Teisiškai peržiūrima.',
  'privacy.title': 'Privatumas ir BDAR',
  'privacy.review.body':
    'Ši politika tiksliai aprašo, kaip šiandien tvarkome duomenis. Konkretūs saugojimo terminai bus papildyti galutinėje versijoje, kurią peržiūrės mūsų teisininkų komanda.',
  'privacy.controller.title': 'Duomenų valdytojas',
  'privacy.controller.body':
    'Sytue Projects, S.L. (Ispanijos mokesčių mokėtojo kodas B88729900; Calle Atenas, 10, 28822 Coslada, Madridas, Ispanija; įregistruota Madrido juridinių asmenų registre, 8 skyrius, lapas M-887153), kaip Sytue One rinkinio teikėja, yra paslaugos paskyrų ir organizacijų duomenų valdytoja. Duomenų apsaugos kontaktas:',
  'privacy.data.title': 'Kokius duomenis tvarkome',
  'privacy.data.account.label': 'Paskyros duomenys:',
  'privacy.data.account.body':
    'vardas, pavardė, el. pašto adresas ir organizacija, kuriuos valdo Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Jūsų organizacijos turinys:',
  'privacy.data.content.body':
    'paštas, failai, dokumentai, kalendorius ir žinutės, kuriuos jūsų organizacija talpina rinkinyje. Šis turinys priklauso jūsų organizacijai.',
  'privacy.data.technical.label': 'Techniniai veikimo duomenys:',
  'privacy.data.technical.body':
    'prieigos žurnalai ir ryšio duomenys, reikalingi saugai, piktnaudžiavimo prevencijai ir paslaugos veikimui.',
  'privacy.data.note':
    'Neparduodame duomenų ir nenaudojame jų reklamai. „Sytue“ valdoma infrastruktūra ir duomenų saugyklos yra Europos Sąjungoje („Scaleway“, fr-par ir nl-ams regionai bei vietinė infrastruktūra Madride), duomenys šifruojami perduodant (TLS 1.3) ir saugant. Ryšiai su išorinėmis paslaugomis siunčia jūsų leistus duomenis jų teikėjui pagal jo vietą ir sąlygas.',
  'privacy.basis.title': 'Teisinis pagrindas',
  'privacy.basis.body':
    'Duomenys tvarkomi remiantis BDAR 6 straipsnio teisiniais pagrindais: paslaugų sutarties su jūsų organizacija vykdymu, mūsų teisėtu interesu užtikrinti saugą ir užkirsti kelią piktnaudžiavimui, teisinių prievolių vykdymu ir, kai to aiškiai prašoma, jūsų sutikimu. Išsami informacija pagal kiekvieną pagrindą ir tvarkymo veiklą bus pateikta galutiniame tekste.',
  'privacy.retention.title': 'Saugojimas',
  'privacy.retention.body':
    'Paskyros duomenis ir turinį saugome tol, kol jūsų organizacija naudojasi aktyvia paslauga. Uždarius paskyrą ar organizaciją, duomenys per protingą laikotarpį ištrinami arba nuasmeninami, išskyrus tuos, kuriuos privalome saugoti pagal įstatymus (pavyzdžiui, sąskaitas). Techniniai veikimo žurnalai periodiškai valomi. Konkretūs terminai pagal kategorijas nurodomi galutinėje versijoje. Pranešimai apie turinį saugomi, kol yra atviri, ir ištrinami praėjus dvylikai mėnesių po jų išsprendimo.',
  'privacy.processors.title': 'Duomenų tvarkytojai ir subtvarkytojai',
  'privacy.processors.body':
    'Mūsų infrastruktūros teikėja yra „Scaleway“ (fr-par ir nl-ams regionai), veikianti kaip duomenų tvarkytoja tik Europos Sąjungoje; be to, valdome nuosavą zoną Madride (Ispanija) savo patalpose. Prenumeratos mokėjimams naudojame Mollie B.V. (Nyderlandai), kuri tvarko tik mokėjimui reikalingus duomenis. Nenaudojame subtvarkytojų už EEE ribų. Subtvarkytojų sąrašas bus paskelbtas ir nuolat atnaujinamas, apie kiekvieną papildymą pranešant iš anksto.',
  'privacy.security.title': 'Sauga',
  'privacy.security.body':
    'Taikome BDAR atitinkančias technines ir organizacines priemones: šifravimą perduodant (TLS 1.3) ir saugant, organizacijų atskyrimą (multi-tenant su eilutės lygmens sauga), stiprų autentifikavimą (MFA/WebAuthn), prieigos registravimą ir mažiausių privilegijų principą. Nė viena sistema nėra neklystanti: jei pažeidimas palies jus, pranešime per Reglamente nustatytus terminus.',
  'privacy.cookies.title': 'Slapukai',
  'privacy.cookies.body':
    'Naudojame tik techninius slapukus, reikalingus vienkartiniam prisijungimui ir seanso saugai. Nenaudojame reklaminių ar trečiųjų šalių sekimo slapukų, todėl nėra sutikimo sekti sienos.',
  'privacy.transfers.title': 'Tarptautinis perdavimas',
  'privacy.transfers.body':
    '„Sytue“ valdomas duomenų tvarkymas ir talpinimas vyksta Europos Sąjungos regionuose. Naudotojo įjungti išoriniai ryšiai siunčia leistus duomenis jų teikėjui; jų vieta priklauso nuo teikėjo ir jo konfigūracijos. Pranešimai, siunčiami, kai programa ar naršyklė uždaryta, taip pat gali naudoti išorines paslaugas. Įrenginio tiesioginių pranešimų paslauga („Google“, „Mozilla“ arba „Apple“, priklausomai nuo jūsų naršyklės ar telefono) mato anoniminį jūsų įrenginio identifikatorių ir kiekvieno pranešimo laiką — niekada turinio, kuris keliauja ištisai užšifruotas, o iOS sistemoje siunčiamas tuščias. Pranešimus galite išjungti, ir tuomet neišeina net tai.',
  'privacy.rights.title': 'Jūsų teisės',
  'privacy.rights.body1':
    'BDAR suteikia jums teisę susipažinti su duomenimis, juos ištaisyti, ištrinti, nesutikti su tvarkymu, apriboti tvarkymą ir perkelti duomenis. Šiomis teisėmis galima pasinaudoti rašant adresu',
  'privacy.rights.body2':
    '; atsakome per Reglamente nustatytus terminus. Taip pat turite teisę pateikti skundą',
  'privacy.rights.authority': 'priežiūros institucijai',
  'privacy.dpo.title': 'Duomenų apsaugos pareigūnas (DPO)',
  'privacy.dpo.body': 'Dėl bet kokio duomenų apsaugos klausimo arba norint susisiekti su DPO:',
  'privacy.minors.title': 'Nepilnamečiai',
  'privacy.minors.body':
    'Sytue One yra paslauga organizacijoms ir profesiniam naudojimui; ji neskirta nepilnamečiams, ir mes sąmoningai nerenkame nepilnamečių duomenų.',
  'privacy.changes.title': 'Šios politikos pakeitimai',
  'privacy.changes.body':
    'Jei atnaujinsime šią politiką, pakeisime „paskutinio atnaujinimo“ datą, o esant esminiams pakeitimams, apie juos pranešime paslaugos kanalais prieš jiems įsigaliojant.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Paslaugų teikimo sąlygos — Sytue One',
  'meta.terms.description':
    'Sytue One paslaugų teikimo sąlygos: teikėjas, apimtis, paskyros ir organizacijos, priimtinas naudojimas, pasiekiamumas, jūsų duomenys, intelektinė nuosavybė ir taikytina teisė.',
  'terms.title': 'Paslaugų teikimo sąlygos',
  'terms.review.body':
    'Šios sąlygos aprašo paslaugą ir jos naudojimą tiksliai taip, kaip ji veikia šiandien. Konkrečios sutarties nuostatos (paslaugų lygis, atsakomybė ir jurisdikcija) bus papildytos galutinėje versijoje, kurią peržiūrės mūsų teisininkų komanda.',
  'terms.provider.title': 'Kas teikia paslaugą',
  'terms.provider.body':
    'Sytue One teikia Sytue Projects, S.L. (Ispanijos mokesčių mokėtojo kodas B88729900; Calle Atenas, 10, 28822 Coslada, Madridas, Ispanija; įregistruota Madrido juridinių asmenų registre, 8 skyrius, lapas M-887153) iš infrastruktūros, esančios tik Europos Sąjungoje („Scaleway“, fr-par ir nl-ams regionai, ir nuosava zona Madride), o paslaugai taikoma ES teisė.',
  'terms.scope.title': 'Paslaugos apimtis',
  'terms.scope.body':
    'Sytue One yra produktyvumo rinkinys organizacijoms: tapatybė (Sytue ID), paštas, failai, dokumentai, kalendorius, kontaktai ir žinutės su vaizdo skambučiais. Paslauga užsakoma kiekvienai organizacijai.',
  'terms.accounts.title': 'Paskyros ir organizacijos',
  'terms.accounts.body':
    'Kiekviena organizacija valdo savo paskyras, grupes ir teises per Sytue ID (SSO + MFA). Organizacijos administravimas atsako už paskyrų pridėjimą ir šalinimą bei už tai, kaip paslauga naudojama per tas paskyras.',
  'terms.use.title': 'Priimtinas naudojimas',
  'terms.use.body':
    'Įsipareigojate naudotis paslauga teisėtai ir nenaudoti jos neteisėtai veiklai, šlamštui, kenkėjiškų programų platinimui, trečiųjų šalių teisių pažeidimui ar bet kokiam naudojimui, keliančiam grėsmę paslaugos saugai ar pasiekiamumui kitoms organizacijoms.',
  'terms.availability.title': 'Pasiekiamumas ir pagalba',
  'terms.availability.body1':
    'Siekiame aukšto pasiekiamumo ir nuolat atliekame priežiūros darbus bei tobuliname paslaugą. Konkretūs paslaugų lygio įsipareigojimai (SLA), kai jie taikomi jūsų planui, nurodyti paslaugų sutartyje. Pagalba teikiama per',
  'terms.data.title': 'Jūsų duomenys',
  'terms.data.body1':
    'Turinys, kurį jūsų organizacija talpina rinkinyje, priklauso jūsų organizacijai. Rinkinys sukurtas remiantis atviraisiais standartais (OIDC, JMAP, CalDAV, CardDAV, WebDAV), todėl jūsų duomenys lieka perkeliami ir galite juos pasiimti. Asmens duomenų tvarkymas aprašytas puslapyje',
  'terms.ip.title': 'Intelektinė nuosavybė',
  'terms.ip.body':
    'Sytue One programinė įranga yra originalus Sytue kūrinys, saugomas atitinkamų intelektinės nuosavybės teisių. Jums lieka nuosavybė į turinį, kurį jūsų organizacija talpina rinkinyje; jį tvarkome tik paslaugai teikti.',
  'terms.liability.title': 'Atsakomybė',
  'terms.liability.body':
    'Dedame visas pastangas, kad paslauga būtų patikima ir saugi. Taikomos garantijos ir atsakomybės apribojimai nurodyti paslaugų sutartyje; niekas šiose sąlygose nepanaikina atsakomybės, kurios panaikinti įstatymai neleidžia.',
  'terms.contact.title': 'Sutartys ir kontaktai',
  'terms.contact.body1':
    'Dėl sutarties sąlygų, kainų organizacijai ar bet kokio klausimo apie paslaugą rašykite adresu',
  'terms.changes.title': 'Pakeitimai',
  'terms.changes.body':
    'Šias sąlygas galime atnaujinti, kad jos atspindėtų paslaugos ar teisės aktų pokyčius. Esant esminiams pakeitimams, apie juos pranešime paslaugos kanalais prieš jiems įsigaliojant ir atnaujinsime „paskutinio atnaujinimo“ datą.',
  'terms.law.title': 'Taikytina teisė',
  'terms.law.body':
    'Paslaugai taikoma Europos Sąjungos teisė ir teikėjo šalies teisė. Konkreti ginčų sprendimo jurisdikcija nustatoma galutiniame tekste. Nepriklausomai nuo to, išlieka jūsų teisė pateikti skundą duomenų apsaugos priežiūros institucijai.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suverenus Europos produktyvumo rinkinys. Tapatybė, paštas, failai, dokumentai, kalendorius, pokalbiai, vaizdo skambučiai ir PaaS, 100 % ES.',
  'seo.org.slogan': 'Jūsų produktyvumas, suverenus ir europietiškas.',
  'seo.website.alternateName': 'Sytue One — Europos biuro paketas',
  'seo.office.appName': 'Sytue One — Europos biuro paketas',
  'seo.software.description':
    'Suverenus Europos produktyvumo rinkinys: paštas (JMAP), failai (WebDAV), bendri dokumentai, kalendorius (CalDAV), kontaktai (CardDAV), pokalbiai, vaizdo skambučiai ir PaaS. SSO su Sytue ID.',
  'seo.software.keywords':
    'Europos office, Europos biuro paketas, tekstų rengyklė, skaičiuoklės, pristatymai, PDF rengyklė, BDAR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Vienkartinis prisijungimas (SSO) + MFA/WebAuthn',
  'seo.software.f2':
    'Paštas, failai, dokumentai, kalendorius, kontaktai, pokalbiai ir vaizdo skambučiai',
  'seo.software.f3': 'Diegimo ir valdomų duomenų platforma',
  'seo.software.f4': 'Duomenys 100 % ES („Scaleway“)',
  'seo.offer.description': 'Nemokamas bandomasis laikotarpis, kortelės nereikia.',
  'seo.downloads.description':
    'Vietinės Sytue One rinkinio programos kompiuteriui (macOS, Windows, Linux) ir mobiliesiems (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Nemokamas',
  'home.pricing.personal.freeStorage': '5 GB, vienam asmeniui',
  'home.pricing.personal.freeBody':
    'Paštas, failai, nuotraukos, dokumentai, kalendorius, kontaktai, užrašai ir kambariai. Be kortelės ir be laiko apribojimų.',
  'home.pricing.personal.note':
    'Jūsų organizacija yra jūsų el. paštas: be organizacijos administravimo, ERP ar Dashboards, o visa kita — įskaitant Sytue Admin jūsų integracijoms ir perkėlimams.',
  'home.pricing.personal.cta': 'Sukurti nemokamą paskyrą',
  'grid.orgOnly': 'Tik organizacijoms',
  'grid.enDesarrollo': 'Kuriama',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB vienam naudotojui',
  'home.pricing.paidBody':
    'Organizacijoms, taip pat ir vienam asmeniui. Visas rinkinys su Sytue ERP, Sytue Dashboards ir Sytue Admin jūsų organizacijai valdyti.',
  'home.pricing.thirdParty':
    'Kiekvienas planas leidžia prijungti nuosavą saugyklą: Google Drive, Microsoft OneDrive, S3 talpyklą (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV serverį, pvz., Nextcloud ar Internxt, arba jūsų NAS jūsų patalpose — be atvirų prievadų, per Sytue tunelį. Už prijungtose saugyklose laikomų duomenų atsargines kopijas ir atkūrimą atsako klientas (jūs), o Sytue® atleidžiama nuo bet kokios atsakomybės už duomenų praradimą su Sytue® sujungtose saugyklose.',
  'home.pricing.soon': 'Netrukus',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB vienam naudotojui',
  'home.pricing.enterprise.support': 'Su „Premium“ pagalba.',
  'home.pricing.education': 'Švietimo įstaigoms: 50 % nuolaida Pro planui.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europos biuro paketas',
  'home.office.title': 'Europos biuro paketas, parašytas nuo nulio',
  'home.office.body':
    'Docus, Calcus, Diapos ir CertiPDF veikia Sytue nuosavu biuro varikliu — be trečiųjų šalių variklių — su vietiniu DOCX, XLSX, PPTX, ODF ir PDF palaikymu naršyklėje ir kompiuterio programose.',
  'home.office.cta': 'Atraskite Sytue Europos biuro paketą',
  'productPage.officeSuite.title': 'Sytue Europos biuro paketo dalis',
  'productPage.officeSuite.body':
    'Dokumentai, skaičiuoklės, pristatymai ir PDF dalijasi tuo pačiu Europos varikliu, Drive saugykla ir redagavimu realiuoju laiku.',
  'productPage.officeSuite.link': 'Peržiūrėti visą Europos biuro paketą',
  'meta.office.title': 'Europos biuro paketas — Sytue One (100 % ES)',
  'meta.office.description':
    'Sytue One — suverenus Europos biuro paketas ES: dokumentai, skaičiuoklės, pristatymai, PDF, paštas ir Drive. Suderinamas su Word, Excel, PowerPoint ir ODF.',
  'office.overline': 'Europos biuro paketas',
  'office.h1': 'Europos biuro paketas, sukurtas nuo nulio ES',
  'office.intro':
    'Dokumentai, skaičiuoklės, pristatymai ir PDF viename suvereniame Europos biuro pakete kartu su paštu, debesies failais, kalendoriumi ir vaizdo skambučiais. Atidarykite ir saugokite Word, Excel, PowerPoint ir OpenDocument failus naršyklėje arba vietinėse programose.',
  'office.note':
    'Nemokamas asmeninis planas (5 GB, be kortelės). Nuosavas variklis. 100 % ES infrastruktūra.',
  'office.apps.title': 'Keturi biuro redaktoriai ir visa darbo aplinka',
  'office.apps.subtitle':
    'Kiekvieną redaktorių nuo nulio parašė Sytue; failai automatiškai saugomi Europos Drive su versijų istorija ir redagavimu realiuoju laiku.',
  'office.apps.docs.summary':
    'Tekstų rengyklė su stiliais, lentelėmis, nuorodomis, laiškų sujungimu, pakeitimų sekimu ir eksportu į DOCX, ODT bei PDF.',
  'office.apps.sheets.summary':
    'Skaičiuoklės su formulėmis, suvestinėmis lentelėmis, diagramomis, sprendikliu, makrokomandomis ir XLSX, ODS bei PDF suderinamumu.',
  'office.apps.slides.summary':
    'Pristatymai su organizacijos temomis, SmartArt, pranešėjo rodiniu ir eksportu į PPTX, ODP bei PDF.',
  'office.apps.pdf.summary':
    'Vietinis PDF peržiūros įrankis ir rengyklė: pastabos, formos, parašai, negrįžtamas užtušavimas ir puslapių tvarkymas.',
  'office.connected.title': 'Visa kita biuro aplinka — integruota iš karto',
  'office.compat.title': 'Atviri formatai ir tikras biuro suderinamumas',
  'office.compat.subtitle':
    'Dirbkite sklandžiai su Microsoft Office ir OpenDocument failais neatsisakydami Europos duomenų suvereniteto ir atvirų standartų.',
  'office.compat.colApp': 'Programa',
  'office.compat.colRole': 'Biuro funkcija',
  'office.compat.colFormats': 'Suderinami formatai ir standartai',
  'office.compat.docsRole': 'Tekstiniai dokumentai',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Skaičiuoklės',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Pristatymai',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF dokumentai',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formos, pastabos, parašai, užtušavimas',
  'office.compat.suiteRole': 'Paštas, failai, kalendorius ir kontaktai',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — perkėlimas iš Microsoft 365 ir Google Workspace',
  'office.pillars.title': 'Kodėl Sytue kaip Europos biuro paketas',
  'office.pillars.engine.title': 'Nuosavas Europos biuro variklis',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos ir CertiPDF yra originali programinė įranga, nuo nulio sukurta ES bendrovės Sytue Projects, S.L. — ne pervadinta trečiųjų šalių atšaka.',
  'office.pillars.eu.title': '100 % talpinama Europos Sąjungoje',
  'office.pillars.eu.body':
    'Visi duomenys lieka Europos Scaleway regionuose (Paryžiuje ir Amsterdame) bei mūsų vietinėje zonoje Madride pagal BDAR, be subrangovų už EEE ribų ir be reklamos profilių.',
  'office.pillars.native.title': 'Žiniatinklis ir tikros vietinės programos',
  'office.pillars.native.body':
    'Dirbkite bet kurioje naršyklėje arba įsidiekite vietines programas Windows, macOS, Ubuntu ir Linux kompiuteriams bei iOS ir Android įrenginiams.',
  'office.pillars.migration.title': 'Padedamas perkėlimas ir nuosava saugykla',
  'office.pillars.migration.body':
    'Perkelkite paštą, failus, kalendorius ir kontaktus iš Microsoft 365 ar Google Workspace arba prijunkite Google Drive, Microsoft OneDrive, Nextcloud, S3 ar vietinį NAS.',
  'office.faq.title': 'Dažniausi klausimai apie Sytue Europos biuro paketą',
  'office.faq.q1': 'Kas įeina į Sytue One Europos biuro paketą?',
  'office.faq.a1':
    'Sytue One sujungia keturis nuo nulio sukurtus redaktorius — Sytue Docus, Sytue Calcus, Sytue Diapos ir Sytue CertiPDF — su Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms ir Sytue ID vienoje paskyroje.',
  'office.faq.q2':
    'Ar paketas suderinamas su Microsoft Office (Word, Excel, PowerPoint) ir OpenDocument?',
  'office.faq.a2':
    'Taip. Docus, Calcus ir Diapos atidaro, redaguoja ir eksportuoja Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) ir PDF formatus. CertiPDF tiesiogiai palaiko ISO 32000 PDF.',
  'office.faq.q3': 'Ar šis Europos biuro paketas nemokamas ir kiek jis kainuoja?',
  'office.faq.a3':
    'Vienam asmeniui siūlomas nuolat nemokamas planas su 5 GB saugykla be kortelės ir laiko ribojimo. Organizacijoms Pro kainuoja 5 € asmeniui per mėnesį (200 GB, 50 % nuolaida švietimui), o Enterprise — 25 € (1 TB), be PVM.',
  'office.faq.q4': 'Kuo Sytue biuro variklis skiriasi nuo kitų Europos paketų?',
  'office.faq.a4':
    'Sytue neperpakuoja ir neatšakoja trečiųjų šalių biuro variklių. Kiekvienas redaktorius — Docus, Calcus, Diapos ir CertiPDF — ir kiekviena paslauga yra originali Europos programinė įranga atvirų standartų pagrindu.',
  'office.faq.q5': 'Kur saugomi dokumentai ir kaip laikomasi BDAR?',
  'office.faq.a5':
    'Visa valdoma infrastruktūra veikia tik ES: Scaleway regionuose Paryžiuje (fr-par) ir Amsterdame (nl-ams) bei vietinėje zonoje Madride. Duomenys šifruojami perdavimo (TLS 1.3) ir saugojimo metu, niekada neparduodami ir nenaudojami reklamai ar DI mokymui.',
  'office.faq.q6':
    'Ar veikia naršyklėje ir kaip kompiuterio programa Windows, macOS bei Linux sistemose?',
  'office.faq.a6':
    'Taip. Visas paketas veikia šiuolaikinėse naršyklėse su redagavimu realiuoju laiku ir siūlo vietinius diegimo paketus Windows, macOS, Ubuntu/Debian ir Linux sistemoms bei iOS ir Android programėles.',
  'office.faq.q7': 'Kaip organizacija gali pereiti iš Microsoft 365 arba Google Workspace?',
  'office.faq.a7':
    'Sytue Admin turi pašto, failų, kalendorių ir kontaktų perkėlimo įrankius iš Microsoft 365 ar Google Workspace, o kiekviename plane galima prijungti Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 ar vietinį NAS.',
};
