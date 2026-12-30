/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const lv: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Pāriet uz saturu',
  'nav.office': 'Birojs',
  'nav.breadcrumb': 'Navigācijas ceļš',
  'nav.products': 'Produkti',
  'nav.sovereignty': 'Suverenitāte',
  'nav.standards': 'Atvērtie standarti',
  'nav.pricing': 'Cenas',
  'footer.office': 'Eiropas biroja pakotne',
  'footer.pricing': 'Cenas',
  'home.pricing.title': 'Trīs plāni, viss komplekts',
  'home.pricing.body':
    'Visos trijos tie paši produkti: mainās tikai krātuve vienam lietotājam. Nekādu apcirstu versiju.',
  'home.pricing.tax': 'bez PVN',
  'home.pricing.per': '/Lietotājam/Mēn.',
  'home.pricing.cta': 'Sazināties ar pārdošanas nodaļu',
  'home.pricing.commitment.title': 'Apņemšanās uz mūžu',
  'home.pricing.commitment.body':
    'Cena vienam lietotājam ik pēc četriem gadiem pieaug par 0,50 € un ne vairāk: uz mūžu. Tas ir zināms jau pievienošanās dienā un nemainās.',
  'home.pricing.included.title': 'Viena vienīga versija',
  'home.pricing.included.body':
    'Nav plānu pēc funkcijām, nav līmeņu, nav apcirstu versiju: viss komplekts ir iekļauts cenā vienam lietotājam, ar vienādām funkcijām visiem.',
  'home.pricing.metered.title': 'Par ko maksā atsevišķi',
  'home.pricing.metered.body': 'Par papildu krātuvi: pēc lietojuma vai blokos.',
  'home.pricing.storage.title': 'Krātuve ir kopīga',
  'home.pricing.storage.body':
    'Katras personas kvota tiek pieskaitīta organizācijas kvotai: neizmantotā kvota paliek pārējai organizācijai. Kvotu vienam lietotājam var arī pielāgot organizācijas līmenī.',
  'home.pricing.more': 'Cenas sīkāk, ar kalkulatoru',
  'meta.pricing.title': 'Cenas — Sytue One',
  'meta.pricing.description':
    'Trīs plāni ar visu komplektu, cena par lietotāju mēnesī. Aprēķiniet, cik Sytue One izmaksās jūsu organizācijai.',
  'pricing.calc.title': 'Cik tas maksātu?',
  'pricing.calc.body': 'Izvēlieties plānu un cik cilvēku to izmantos.',
  'pricing.calc.plan': 'Plāns',
  'pricing.calc.seats': 'Lietotāju skaits',
  'pricing.calc.seatsHelp': 'Viens lietotājs par katru cilvēku ar savu kontu.',
  'pricing.calc.education': 'Izglītības iestāde',
  'pricing.calc.perUser': 'Par lietotāju mēnesī',
  'pricing.calc.total': 'Kopā mēnesī',
  'nav.downloads': 'Lejupielādes',
  'nav.aria': 'Vietnes navigācija',
  'nav.ariaMobile': 'Mobilā navigācija',
  'nav.home': 'Sytue One — Sākums',
  'nav.openMenu': 'Atvērt izvēlni',
  'nav.closeMenu': 'Aizvērt izvēlni',
  'theme.toLight': 'Pārslēgt uz gaišo režīmu',
  'theme.toDark': 'Pārslēgt uz tumšo režīmu',
  'lang.label': 'Valoda',
  'cta.start': 'Sākt bez maksas',
  'cta.signIn': 'Pierakstīties',
  'cta.seeSuite': 'Apskatīt komplektu',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — suverēns Eiropas produktivitātes komplekts',
  'meta.home.description':
    'Sytue One: suverēns Eiropas produktivitātes komplekts. Identitāte, pasts, faili, dokumenti, kalendārs un tērzēšana, 100% ES un veidota uz atvērtiem standartiem.',
  'home.hero.lead': 'Jūsu produktivitāte,',
  'home.hero.accent': 'suverēna un eiropeiska',
  'home.hero.subtitle':
    'Pasts, faili, dokumenti, kalendārs, tērzēšana un videozvani — apvienoti vienā lietotnē un mitināti tikai ES.',
  'home.hero.note': 'Karte nav vajadzīga. Dati Scaleway (ES). Atbalsts migrācijā.',
  'home.privacy.title': 'Jūsu darbs pieder jums. Arī jūsu privātums.',
  'home.privacy.body': 'Mēs nepārdodam jūsu datus un neizmantojam tos reklāmas profilu veidošanai.',
  'home.privacy.anonymity':
    'Sytue Analytics aizsargā jūsu privātumu ar apkopotu statistiku, bez izsekošanas sīkdatnēm un ar pseidonimizētiem apmeklētāju identifikatoriem, kas mainās katru dienu un katrai vietnei ir atsevišķi.',
  'home.privacy.account':
    'Lai izmantotu komplektu, mums ir nepieciešami konta dati un piekļuves žurnāli, kas ļauj sniegt pakalpojumu un uzturēt tā drošību.',
  'home.privacy.link': 'Kā mēs aizsargājam jūsu privātumu',
  'home.stats.aria': 'Klātbūtne Eiropā',
  'home.stats.regions': 'ES reģioni (fr-par · nl-ams · pašu zona Madridē)',
  'home.stats.apps': 'Lietotnes aiz vienas identitātes',
  'home.stats.standards': 'Atvērtie standarti: OIDC, JMAP, CalDAV, CardDAV un WebDAV',
  'home.products.title': 'Viens komplekts, viena pieredze',
  'home.products.subtitle':
    'Visiem produktiem ir vienāds dizains, identitāte un apvalks. Tie izskatās un darbojas kā viena lietotne.',
  'home.integration.title': 'Integrācija, kādai jābūt komplektā',
  'home.integration.subtitle':
    'Viena reģistrācija atver visu. Automātiska lietotāju nodrošināšana (SCIM) no Sytue ID.',
  'home.integration.sso.title': 'Vienotā pieteikšanās',
  'home.integration.sso.body': 'Viena identitāte (Sytue ID) visam komplektam. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Kopīgs apvalks',
  'home.integration.shell.body':
    'Augšējā josla, lietotņu pārslēdzējs, meklēšana un vispārīgi paziņojumi katrā produktā.',
  'home.integration.cross.title': 'Darbības starp lietotnēm',
  'home.integration.cross.body':
    'Pievienojiet failu no Drive lietotnē Mail, pārvērtiet e-pasta ziņojumu par Calendar notikumu un kopīgojiet to Rooms, nepārtraucot darbu.',
  'home.sovereignty.title': 'Īsta suverenitāte',
  'home.sovereignty.body':
    'Tas nav mārketinga solījums, bet arhitektūra. Infrastruktūra darbojas tikai Eiropas reģionos, un viss ir veidots uz atvērtiem, auditējamiem protokoliem bez sētas durvīm.',
  'home.sovereignty.link': 'Kāpēc atvērtie standarti',
  'home.sovereignty.eu.title': '100% ES',
  'home.sovereignty.eu.body':
    'Visa infrastruktūra ES: Scaleway (fr-par / nl-ams) un pašu zona Madridē. Personas datiem nekādu ASV pakalpojumu sniedzēju.',
  'home.sovereignty.gdpr.title': 'Atbilstība VDAR',
  'home.sovereignty.gdpr.body':
    'DPA, apstrādes darbību reģistrs, datu subjektu pieprasījumu procedūra un glabāšanas termiņi. Šifrēts pārsūtīšanā (TLS 1.3), glabāšanā un ar izvēles pilnībā šifrētu postkvantu seifu.',
  'home.sovereignty.lockin.title': 'Bez piesaistes',
  'home.sovereignty.lockin.body':
    'Veidots uz atvērtiem standartiem: OIDC, JMAP, CalDAV, CardDAV un WebDAV. Jūsu dati paliek pārnesami.',
  'home.standards.overline': 'Sytue oriģināls darbs',
  'home.standards.title': 'Veidots uz atvērtiem standartiem',
  'home.standards.body':
    'Katrs Sytue produkts ir oriģināls darbs, rakstīts Go un Astro + Preact uz atvērtiem protokoliem (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Bez trešo pušu dzinējiem: jūsu dati ir pārnesami, un jūsu komplekts ir suverēns.',
  'home.cta.title': 'Atgūstiet kontroli pār savu darbu',
  'home.cta.body':
    'Sāciet ar savu organizāciju jau šodien. Atbalsts migrācijā no Google Workspace vai Microsoft 365.',
  'home.cta.primary': 'Izveidot organizāciju',
  'home.cta.secondary': 'Sazināties ar pārdošanas nodaļu',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Uzzināt vairāk',
  'product.mail.blurb': 'Privāts Eiropas pasts ar JMAP — bez izsekotājiem un reklāmām.',
  'product.drive.blurb': 'Faili un sadarbība ar jūsu zīmolu.',
  'product.docs.blurb': 'Kopīgi dokumenti ar stiliem, zīmējumiem, atsaucēm un PDF eksportu.',
  'product.calendar.blurb': 'CalDAV kalendārs, kas saistīts ar pārējo komplektu.',
  'product.contacts.blurb': 'CardDAV kontakti, kopīgoti visā organizācijā.',
  'product.notes.blurb':
    'Piezīmju grāmatiņas, dienasgrāmata, uzdevumi un zīmēšana ar irbuli — šifrēti un gatavi bezsaistē.',
  'product.photos.blurb': 'Galerija un nedestruktīvs attēlu redaktors ar slāņiem un vektoriem.',
  'product.rooms.blurb': 'Šifrēti kanāli, ziņojumi un komandas videozvani vienuviet.',
  'product.cast.blurb':
    'Video pēc pieprasījuma un tiešraides: augšupielādējiet, raidiet un kopīgojiet, ES.',
  'product.pages.blurb':
    'Vietnes un tiešsaistes veikali jūsu uzņēmumam, izstrādāti pēc jūsu vēlmēm un publicēti ES.',
  'product.bases.blurb': 'Interaktīvi pārskati, ārējie dati un kopīgas tabulas, ES.',
  'product.cloud.blurb': 'Izvietošanas un pārvaldītu datu platforma ES.',
  'product.id.blurb': 'Viena identitāte (SSO + MFA) ar Sytue ID.',
  'product.one.blurb':
    'Komplekta sākumlapa: lietotnes, ātrās darbības, nesenās darbības un paziņojumi.',
  'product.sheets.blurb':
    'Izklājlapas ar formulām, ārējiem datiem un diagrammām, ko rediģē daudzi.',
  'product.slides.blurb': 'Prezentācijas ar jūsu zīmolu, motīviem un runātāja skatu.',
  'product.pdf.blurb':
    'Lasiet, anotējiet, parakstiet un kārtojiet PDF failus, tiem nepametot Eiropu.',
  'product.console.blurb': 'Organizācijas administrēšana: cilvēki, piekļuve, atbilstība un audits.',
  'product.erp.blurb':
    'Divdesmit četri moduļi un divkāršā grāmatvedība, ko datubāze neļauj izjaukt.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Viss komplekts',
  'productPage.features': 'Viss, ko dara {name}',
  'productPage.featuresPlanned': 'Ko darīs {name}',
  'productPage.builtOn': 'Veidots uz {standard}',
  'productPage.fromScratch':
    'Docus, Calcus, Diapos un CertiPDF redaktors ir uzrakstīts no nulles: pašu Sytue dzinējs, nevis trešās puses integrācija.',
  'productPage.shot': '{name} galvenais ekrāns tieši tāds, kāds tas redzams pēc pierakstīšanās.',
  'productPage.shotFeatures': '{name} darbībā, ar funkcijām ekrānā.',
  'productPage.open': 'Atvērt {name}',
  'productPage.enDesarrollo': 'Šis produkts ir izstrādē: tas vēl nav pieejams.',
  'productPage.included':
    'Iekļauts Sytue One: viena identitāte (Sytue ID) un viena reģistrācija dod piekļuvi visiem produktiem. Dati 100% ES (Scaleway), pārnesami ar atvērtajiem standartiem.',
  'product.mail.tagline': 'Privāts Eiropas pasts bez izsekotājiem un reklāmām.',
  'product.mail.standard': 'JMAP (atvērts standarts)',
  'product.mail.p1':
    'Ātra iesūtne ar pavedieniem, iezīmēm, filtriem, atlikšanu un saglabātiem meklējumiem.',
  'product.mail.p2': 'Pievienojiet ārējos kontus (Gmail, Outlook, Yahoo, iCloud, IMAP un POP3).',
  'product.mail.p3': 'Izvēles postkvantu šifrēts seifs, Drive pielikumi un Calendar saites.',
  'product.mail.p4':
    'Šifrēts pārsūtīšanas laikā (TLS 1.3). Sytue infrastruktūra atrodas ES. Ārējo pakalpojumu atrašanās vieta ir atkarīga no to sniedzēja.',
  'product.drive.tagline': 'Jūsu faili un sadarbība ar jūsu organizācijas zīmolu.',
  'product.drive.standard': 'WebDAV (atvērts standarts)',
  'product.drive.p1':
    'Augšupielāde, kārtošana un kopīgošana ar kontrolētām saitēm (atļaujas un derīguma termiņš).',
  'product.drive.p2': 'Klienta puses postkvantu šifrēts seifs, ko atbloķē ar Sytue ID.',
  'product.drive.p3':
    'Pievienojiet ārējo krātuvi: Google Drive, OneDrive, S3, WebDAV vai savu NAS.',
  'product.drive.p4': 'S3 krātuve Eiropas reģionos ar iebūvētiem skatītājiem un PDF rīkiem.',
  'product.docs.tagline':
    'Dokumenti ar kopīgu rediģēšanu reāllaikā, pilnu maketēšanu un atvērtiem formātiem.',
  'product.docs.standard': 'ODF/OOXML formāti un kopīga rediģēšana reāllaikā',
  'product.docs.p1':
    'Rakstiet kopā ar klātbūtni reāllaikā, komentāru pavedieniem un izmaiņu izsekošanu.',
  'product.docs.p2': 'Pielāgoti stili, lappušu sadaļas, vienādojumi, zīmējumi un atsauces.',
  'product.docs.p3': 'Organizācijas veidnes, zīmola motīvi un pieejams PDF/UA-1 eksports.',
  'product.docs.p4': 'Atveriet Word un OpenDocument failus; viss glabājas jūsu Eiropas Drive.',
  'product.calendar.tagline': 'Jūsu kalendārs, saistīts ar pārējo komplektu.',
  'product.calendar.standard': 'CalDAV (atvērts standarts)',
  'product.calendar.p1':
    'Dienas, vairāku dienu, nedēļas, mēneša un darba kārtības skati ar otro laika joslu.',
  'product.calendar.p2':
    'Atkārtoti notikumi, pārklāšanās brīdinājumi, kopīga pieejamība un sistēmas atgādinājumi.',
  'product.calendar.p3': 'Izveidojiet notikumus tieši no e-pasta ziņojuma Mail vai no piezīmes.',
  'product.calendar.p4': 'Darbojas ar jebkuru CalDAV klientu.',
  'product.contacts.tagline': 'Jūsu organizācijas kontakti, kopīgoti un pārnesami.',
  'product.contacts.standard': 'CardDAV (atvērts standarts)',
  'product.contacts.p1': 'Kopīga adrešu grāmata visā jūsu organizācijā ar nesenajām saziņām.',
  'product.contacts.p2': 'Importēšana un eksportēšana vCard un CSV formātā.',
  'product.contacts.p3': 'Dublikātu apvienošana bez datu zaudēšanas un nepilnīgu kartīšu atrašana.',
  'product.contacts.p4': 'Darbojas ar jebkuru CardDAV klientu.',
  'product.notes.tagline': 'Viss, ko vēlaties saglabāt, vienuviet un jūsu rokās.',
  'product.notes.standard': 'Savs modelis uz atvērtiem standartiem (sava REST API)',
  'product.notes.p1':
    'Ligzdotas piezīmju grāmatiņas, dienasgrāmata, vienoti uzdevumi un brīvs, kolonnu vai saraksta skats.',
  'product.notes.p2':
    'Bloku redaktors, zīmēšana ar irbuli un saites uz Drive, Docus, Calendar, Rooms un citām piezīmēm.',
  'product.notes.p3': 'Pilnīga šifrēšana: jūsu atslēga nekad nepamet jūsu ierīci.',
  'product.notes.p4':
    'Pierakstīšana bezsaistē un pilna kontrole pār to, kas nonāk komplekta meklēšanā.',
  'product.rooms.tagline': 'Kanāli, ziņojumi un komandas videozvani vienuviet.',
  'product.rooms.standard': 'Pilnībā šifrēta ziņapmaiņa (Matrix) un WebRTC zvani (LiveKit)',
  'product.rooms.p1': 'Pilnībā šifrēti kanāli, tiešie ziņojumi un starporganizāciju tērzēšana.',
  'product.rooms.p2': 'Videozvani un balss ziņojumi, iebūvēti katrā kanālā.',
  'product.rooms.p3':
    'Pieminējumi, atgādinājumi, saglabātās atbildes un vienoti komplekta paziņojumi.',
  'product.rooms.p4': 'Meklējama vēsture, lasīšana bezsaistē un Drive integrācija visā Sytue One.',
  'product.cloud.p4': 'Pielāgoti domēni ar automātisku TLS.',
  'product.cloud.p3': 'Pārvaldīta S3 krātuve un funkcijas.',
  'product.cloud.p2': 'Postgres datubāze ar automātisku REST API.',
  'product.cloud.p1': 'Priekšskatījums katram PR un tūlītēja atgriešana.',
  'product.cloud.standard': 'Kubernetes vietējā PaaS',
  'product.cloud.tagline': 'Jūsu kods izvietots un dati pārvaldīti Eiropas Savienībā.',
  'product.id.tagline': 'Viena identitāte visam komplektam. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (atvērts standarts)',
  'product.id.p1': 'Vienotā pieteikšanās visos produktos — atbloķē arī šifrēto seifu.',
  'product.id.p2':
    'Piekļuves atslēgas (WebAuthn), TOTP MFA un verificēta pierakstīšanās mobilajā ierīcē.',
  'product.id.p3': 'Automātiska nodrošināšana (SCIM) un SAML federācija no jūsu direktorija.',
  'product.id.p4': 'Profils, sesijas, pašapkalpošanās datu eksports un konta vadība vienuviet.',
  'product.one.tagline': 'Viss Sytue One viena klikšķa attālumā, pa tām pašām durvīm.',
  'product.one.standard': 'Viena pierakstīšanās (Sytue ID) visam komplektam',
  'product.one.p1':
    'Pielāgojams palaidējs ar jūsu lietotnēm, nelasīto skaitītājiem un pievienotajiem rīkiem.',
  'product.one.p2': 'Meklēšana visā komplektā un komandu palete (⌘K) ar filtriem un kalkulatoru.',
  'product.one.p3':
    'Šodienas sanāksmes ar pievienošanās saitēm, nelasītais pasts, pasaules pulksteņi, kvota un nesenais darbs.',
  'product.one.p4':
    'Vietējās datora un mobilās lietotnes, kas darbojas arī bezsaistē un bez konta.',
  'product.sheets.tagline': 'Jēgpilni skaitļi tabulā, kas strādā kopā ar jums.',
  'product.sheets.standard': 'ODF/OOXML formāti un kopīga rediģēšana reāllaikā',
  'product.sheets.p1':
    'Vairāk nekā 850 formulu, nosaukumu pārvaldnieks, ātrā analīze un formulu audits.',
  'product.sheets.p2':
    'Ienesiet un pārveidojiet ārējos datus no SQL datubāzēm, API un Sytue Dashboards.',
  'product.sheets.p3':
    'Uzlabotas rakurstabulas, laika joslas, sagriezumi un vairāk nekā 15 diagrammu veidu.',
  'product.sheets.p4': 'Eksports uz ODS, XLSX un PDF; Excel failu atvēršana.',
  'product.slides.tagline': 'Stāstiet stāstu; slaids tur līdzi.',
  'product.slides.standard': 'ODF/OOXML formāti un kopīga rediģēšana reāllaikā',
  'product.slides.p1':
    'Pielāgoti motīvi, izkārtojumi un slaidu šabloni ar jūsu organizācijas zīmolu.',
  'product.slides.p2':
    'Runātāja skats ar piezīmēm, lāzerrādītāju, tiešraides pildspalvu un straumēšanu caur Cast.',
  'product.slides.p3':
    '62 formas, vektoru apvienošana, efekti, diagrammas, SmartArt un vienādojumi.',
  'product.slides.p4': 'Eksports uz ODP, PPTX un PDF; PowerPoint failu atvēršana.',
  'product.pdf.tagline': 'PDF no sākuma līdz beigām jūsu pārlūkā un vietējās lietotnēs.',
  'product.pdf.standard': 'PDF (ISO 32000) ar standarta anotācijām, veidlapām un eIDAS parakstiem',
  'product.pdf.p1': 'Ērta lasīšana, iezīmēšana, komentāri, zīmēšana, mērījumi un salīdzināšana.',
  'product.pdf.p2':
    'Parakstiet ar savu sertifikātu, pieprasiet ārējos parakstus un pārbaudiet atsaukšanu.',
  'product.pdf.p3':
    'Vizuāls lappušu kārtotājs: apvienošana, sadalīšana, starplappuses, buklets, apgriešana un ūdenszīme.',
  'product.pdf.p4':
    'Veidlapas, neatgriezeniska aizklāšana, OCR, paroles un pilns seifa atbalsts ierīcē.',
  'product.console.tagline': 'Pārvaldiet komplektu no viena ekrāna.',
  'product.console.standard': 'SCIM, SAML un OpenID Connect (atvērtie standarti)',
  'product.console.p1':
    'Lietotāji, statiskās un dinamiskās grupas, lomas un ERP atļaujas pa moduļiem.',
  'product.console.p2':
    'SSO ar jūsu pakalpojumu sniedzēju, SCIM nodrošināšana un ārējās piekļuves politikas.',
  'product.console.p3':
    'Nosacījumpiekļuves noteikumi, uzticamas ierīces un priviliģēta piekļuve ar apstiprinājumu.',
  'product.console.p4':
    'VDAR privātuma reģistri, juridiskā aizturēšana un audita žurnāls eksportam uz jūsu SIEM.',
  'product.erp.tagline': 'Viss ERP ar modeļu katalogu kā datu failu.',
  'product.erp.standard': 'Divkāršā grāmatvedība, JSON modeļu katalogs un viena REST API',
  'product.erp.p1':
    'Divdesmit četri moduļi un trīsdesmit seši modeļi: kontakti, pārdošana, iepirkumi, krājumi, ražošana, rēķini, grāmatvedība, projekti un personāls.',
  'product.erp.p2':
    'VERI*FACTU ķēdēšana, Facturae un UBL e-rēķini, Norma 43 banku imports un iebūvēta kases sistēma (POS).',
  'product.erp.p3':
    'Naudas summas tiek glabātas veselos centos, nekad peldošajā komatā, un bilanci nodrošina datubāze.',
  'product.erp.p4':
    'Iegrāmatotie ieraksti ir neaizskarami: tos labo ar citu ierakstu, un tieši tas atšķir virsgrāmatu no izklājlapas.',
  'product.one.f1':
    'Pielāgojams palaidējs ar visām komplekta lietotnēm (kārtošana, slēpšana, nelasīto nozīmītes) un trešo pušu rīkiem, ko pievieno jūsu organizācija.',
  'product.one.f2':
    'Ātrās darbības: rakstīt e-pastu, jauns dokuments, augšupielādēt Drive, izveidot notikumu, kontaktu, piezīmi vai kanālu.',
  'product.one.f3':
    'Sākumlapa ar sanāksmju saitēm, atpakaļskaitīšanu, rītdienas un nedēļas grafiku, nelasīto pastu, pasaules pulksteņiem un krātuves lietojumu.',
  'product.one.f4':
    'Vispārējā meklēšana un komandu palete (⌘K / Ctrl+K) ar lietotnes un datuma filtriem, nesenajiem meklējumiem, portāla komandām un iebūvētu kalkulatoru.',
  'product.one.f5':
    'Nesenās darbības visā komplektā ar piespraušanu un noņemšanu, kā arī meklēšana un filtrēšana sadaļā Aktivitātes.',
  'product.one.f6':
    'Paziņojumu centrs visām jūsu organizācijām ar meklēšanu, dublikātu grupēšanu, vairāku atzīmēšanu kā lasītus un pielāgotu statusu ar termiņu.',
  'product.one.f7':
    'Pašapkalpošanās vednis “Pārnesiet savus datus” e-pasta, failu, kalendāra un kontaktu importēšanai no Google Workspace vai Microsoft 365.',
  'product.one.f8':
    'Viena pierakstīšanās atbloķē postkvantu šifrēto seifu lietotnēs Drive, Mail, Photos, Notepads un Rooms.',
  'product.one.f9':
    'Pievienojiet savas ierīces: profils iPhone un Mac, Android un datoram divos soļos.',
  'product.one.f10':
    'Vietējās datora un mobilās lietotnes ar interaktīviem sistēmas logrīkiem, automātiskiem atjauninājumiem un pilnu lietošanu bezsaistē bez konta.',
  'product.one.f11': 'Sagaidīšanas vednis, kas sagatavo organizāciju bez rokasgrāmatām.',
  'product.mail.f1':
    'Sarunu pavedieni ar lasīšanu, atbildēšanu, pārsūtīšanu kā pielikumu, meklēšanu pavedienā un visa pavediena drukāšanu.',
  'product.mail.f2':
    'Mapes, krāsu iezīmes, svarīgas adreses, saglabātie un nesenie meklējumi un operatori (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automātiski noteikumi ienākošajiem vai esošajiem e-pastiem, atlikšana, pavedienu apklusināšana, sarunu piespraušana un atgādinājumi par atbildi.',
  'product.mail.f4':
    'Ieplānota sūtīšana (tostarp tūlītēja nosūtīšana), “Atsaukt sūtīšanu”, nosūtīšana ar arhivēšanu un bezsaistes rakstīšanas rinda.',
  'product.mail.f5':
    'Vairāki paraksti, saglabātas atbilžu veidnes, adreses aizstājvārdi un automātiska atvaļinājuma atbilde.',
  'product.mail.f6': 'Kopīgotas un deleģētas pastkastes ar lasīšanas un sūtīšanas atļaujām.',
  'product.mail.f7':
    'Bagātinātā teksta redaktors ar Drive pielikumiem bez failu dublēšanas, fotoattēlu samazināšanu, vilkšanu un brīdinājumiem par ārējām adresēm.',
  'product.mail.f8':
    'Attālais saturs pēc noklusējuma bloķēts, izsekotāju skaitītājs, brīdinājumi par maldinošām saitēm un atteikšanās no sarakstiem ar vienu klikšķi.',
  'product.mail.f9':
    'Sūtīšanas adreses verifikācija (SPF, DKIM, DMARC) un parakstīti e-pasti (PGP un S/MIME) pārbaudīti un atzīmēti; neapstrādātas galvenes un oriģinālais .eml skats.',
  'product.mail.f10':
    'Izvēles pastkaste postkvantu šifrētajā seifā ar pilniem meklēšanas operatoriem, noteikumiem un Drive integrāciju.',
  'product.mail.f11':
    'Ārējie konti lietotnē Mail: pievienojiet Gmail, Outlook, Yahoo, iCloud, IMAP un POP3 blakus savai Sytue pastkastei.',
  'product.mail.f12':
    'Piekļuve arī no Thunderbird, Outlook, Apple Mail vai tālruņa ar lietotņu parolēm.',
  'product.mail.f13':
    'Iekļauts pielikumu priekšskatījums, visu pielikumu lejupielāde ZIP failā un verifikācijas kodu kopēšana ar vienu klikšķi.',
  'product.mail.f14':
    'Adrešu čipi ar Contacts viena klikšķa attālumā, automātiska diskrētā kopija daudzām personām un brīdinājums, ja rakstāt “pielikums” bez pielikuma.',
  'product.mail.f15':
    'Kārtība iesūtnē: visu e-pastu iztīrīšana no vienas adreses, lielāko failu pārskats un masveida pārvietošana vai lejupielāde.',
  'product.mail.f16':
    'Noteikumi tieši no atvērta e-pasta, atkritnes iztukšošana vienā reizē, kompakts saraksts un īsinājumtaustiņi ar “?”.',
  'product.drive.f1':
    'Mans disks, komandas diski, ar mani kopīgotais, piespraustās mapes, nesenie, izlase un meklējama atkritne ar masveida atjaunošanu.',
  'product.drive.f2':
    'Augšupielāde velkot vai ielīmējot, konfliktu vaicājumi, augšupielāžu atcelšana, pārvietošanas/pārdēvēšanas atsaukšana un masveida pārdēvēšana, atzīmēšana vai mapju veidošana.',
  'product.drive.f3':
    'Kopīgošanas saites ar diviem līmeņiem (skatīšana vai rediģēšana), paroli un termiņu, kā arī konfidencialitātes iezīmes, kas bloķē publiskas saites.',
  'product.drive.f4': 'Versiju vēsture ar atjaunošanu un versiju salīdzināšanu blakus.',
  'product.drive.f5':
    'Iebūvēti skatītāji bez lejupielādes: attēli ar tālummaiņu, pagriešanu un slaidrādi, formatēts Markdown, CSV tabulas, PDF un ZIP priekšskatījums/atpakošana.',
  'product.drive.f6':
    'Vienkārša teksta failu veidošana un rediģēšana uz vietas vai biroja dokumentu atvēršana lietotnēs Docus, Calcus, Diapos un CertiPDF.',
  'product.drive.f7':
    'PDF lappušu kārtošana tieši no Drive: atlase, pārkārtošana, dzēšana, pagriešana, numurēšana, ūdenszīme, galvenes un kājenes.',
  'product.drive.f8':
    'Klienta puses postkvantu šifrēts seifs (age-MLKEM768-X25519), ko vienreiz atbloķē ar Sytue ID un kopīgo visā komplektā.',
  'product.drive.f9':
    'Pievienojiet savu krātuvi: Google Drive, Microsoft OneDrive, S3 konteinerus, WebDAV vai lokālo NAS caur Sytue tuneli.',
  'product.drive.f10':
    'Krātuves rīki: filtrēšana pēc faila tipa, mapju izmēri, dublikātu meklētājs, lielākie patērētāji un mapju saraksta CSV eksports.',
  'product.drive.f11':
    'Kopīgošana Rooms kanālā, pievienošana Mail bez faila dublēšanas vai video kopēšana tieši uz Sytue Cast.',
  'product.drive.f12':
    'WebDAV piekļuve un vietējā datora lietotne, integrēta jūsu sistēmas failu pārvaldniekā.',
  'product.drive.f13': 'S3 krātuve Eiropas reģionos ar vienmēr redzamu jūsu kvotu.',
  'product.drive.f14': 'Bezsaistes rinda vietējā lietotnē un meklēšana no visa komplekta.',
  'product.docs.f1':
    'Kopīga rediģēšana reāllaikā ar klātbūtni, Aktivitāšu paneli un balss vai videozvaniem tieši no dokumenta.',
  'product.docs.f2':
    'Cilņu lente: Sākums, Ievietot, Izkārtojums, Atsauces, Pasta sūtījumi un Pārskatīšana.',
  'product.docs.f3':
    'Pielāgoti rindkopu un rakstzīmju stili, kapiteļraksts, burtu atstarpes, apmales un ēnojums, pasvītrojuma stili, dubultā pārsvītrošana un teksta efekti.',
  'product.docs.f4':
    'Pilns lappuses makets: vairāku sadaļu lappuses ar pielāgotiem izmēriem un malām, pirmās/pāra lappuses galvenes un kājenes, titullapas, iniciāļi, rindu numuri, automātiska pārnešana un neredzamās zīmes (¶).',
  'product.docs.f5':
    'Vektorzīmējumu redaktors, 62 Office formas (28 ar dzeltenajiem pielāgošanas punktiem un gradientiem), SmartArt, diagrammas, tekstlodziņi ar apliekšanu un attēlu spilgtums/kontrasts/pārkrāsošana.',
  'product.docs.f6':
    'Tabulas ar 24 stilu galeriju, kārtošanu, teksta pārveidi par tabulu un otrādi, kā arī iegultiem Power BI pārskatiem.',
  'product.docs.f7':
    'Vienādojumu redaktors, grāmatzīmes, iekšējās saites, sakļaujama struktūra, satura, attēlu un tabulu rādītāji, vēres un atsauces MLA, Chicago, ISO 690 un IEEE stilā.',
  'product.docs.f8': 'Pasta sūtījumi: datu sapludināšana vēstulēm, aploksnēm un uzlīmēm.',
  'product.docs.f9':
    'Komentāru pavedieni, izmaiņu izsekošana, versiju salīdzināšana blakus un pa personām aizsargātas sadaļas.',
  'product.docs.f10':
    'Rakstīšanas un pieejamības rīki: meklēšana un aizstāšana ar regulārajām izteiksmēm, automātiskā labošana, vārdu mērķis, lasāmības rādītājs, koncentrēšanās režīms, nolasīšana balsī un pieejamības pārbaudītājs.',
  'product.docs.f11':
    'Organizācijas veidnes ar versijām, atkārtoti lietojami bloki, viena klikšķa zīmola motīvu atsvaidzināšana un publiskas saites ar paroli un termiņu.',
  'product.docs.f12':
    'Izvēles MI asistents pārrakstīšanai, tulkošanai vai kopsavilkumam — tikai tad, ja jūsu organizācija to iespējo.',
  'product.docs.f13':
    'Eksports uz ODT, DOCX, pieejamu PDF/UA-1, HTML un Markdown; Word un OpenDocument failu atvēršana no Drive.',
  'product.docs.f14': 'Galvenes, kājenes, pielāgota lappušu numurēšana, simboli un ūdenszīmes.',
  'product.docs.f15': 'Automātiska saglabāšana jūsu Eiropas Drive ar pilnu versiju vēsturi.',
  'product.sheets.f1':
    'Vairāk nekā 850 formulu ar konteksta palīdzību, tūlītēju pārrēķinu un nosaukumu pārvaldnieku (darbgrāmatas vai lapas līmenī).',
  'product.sheets.f2':
    'Formulu audits: formulu rādīšana, priekšteču un atkarīgo izsekošana, soli pa solim aprēķins, novērošanas logs, sadalīti rūtiņi un Speciālā pāreja.',
  'product.sheets.f3':
    'Formatēšana: šūnu stili, nosacījumformatēšana (vidējie, datumi, ikonas, joslas), dubultais un grāmatvedības pasvītrojums, teksta pagriešana, samazināšana ietilpināšanai un reģionālie skaitļu formāti.',
  'product.sheets.f4':
    'Datu rīki: Ātrā analīze (Ctrl+Q), Ātrā aizpilde pēc piemēra, sēriju aizpilde, Prognozes lapa, Konsolidēšana, kolonnu statistika, izvēles rūtiņas un datu validācija.',
  'product.sheets.f5':
    'Personiski nosaukti filtru skati, uzlabots kritēriju filtrs, vairāku kolonnu kārtošana un kārtošana vai filtrēšana pēc krāsas vai ikonas.',
  'product.sheets.f6':
    'Diagrammas un vizuāļi: ūdenskrituma, histogramma, Pareto, piltuves, kārbu, koka kartes, saules staru, burbuļu, biržas, rakursdiagrammas, mini diagrammas, tendenču līnijas, kļūdu joslas un sekundārās asis.',
  'product.sheets.f7':
    'Rakurstabulas ar aprēķinātiem laukiem un vienumiem, grupēšanu, starpībām, reitingiem, laika joslām, sagriezumiem un detalizāciju.',
  'product.sheets.f8':
    'Ārējie dati: ieguve, pakāpeniska pārveide un atsvaidzināšana no PostgreSQL, MySQL, MariaDB, SQL Server, REST API un Sytue Dashboards.',
  'product.sheets.f9':
    'Risinātājs mērķa vērtības atrašanai, kā arī lietotāju skripti un makrokomandas.',
  'product.sheets.f10':
    'Formas un attēli lapā: 62 Office formas ar dzeltenajiem punktiem, gradienti, atspulgs, mirdzums, slīpums un attēlu korekcijas.',
  'product.sheets.f11':
    'Aizsargātas lapas ar pa lietotājiem rediģējamiem diapazoniem, šūnām piesaistīti komentāri un sadarbība reāllaikā ar klātbūtni.',
  'product.sheets.f12':
    'Drukāšanas iestatījumi: drukas apgabals, atkārtotas virsrakstu rindas un kolonnas, malas, papīra izmērs un pielāgošana lappusēm.',
  'product.sheets.f13':
    'Meklēšana visā darbgrāmatā, aktīvās rindas un kolonnas izcelšana un lapu slēpšana vai rādīšana.',
  'product.sheets.f14': 'Eksports uz ODS, XLSX un PDF; Excel un Calc failu atvēršana no Drive.',
  'product.slides.f1':
    'Pielāgoti motīvi un paletes ar jūsu organizācijas zīmolu, pielāgoti slaidu izkārtojumi, šablona rediģēšana un kontrasta brīdinājumi.',
  'product.slides.f2':
    '62 Office formas ar dzeltenajiem punktiem, formu apvienošana un brīvrokas zīmēšana, gradienti, SmartArt, diagrammas, savienotāji un vienādojumi.',
  'product.slides.f3':
    'Vizuālie efekti formām, attēliem un tekstam: ārējās un iekšējās ēnas, mirdzums, mīkstās malas, atspulgs, slīpums, teksta efekti, apgriešana/aizstāšana un spilgtums/kontrasts/pārkrāsošana.',
  'product.slides.f4':
    '24 stilu tabulu galerija, nosauktas sadaļas slaidu joslā, struktūras skats un slaidu atkārtota izmantošana no citām prezentācijām ar sadaļām un komentāriem.',
  'product.slides.f5':
    'Iegults video un audio ar apgriešanu lietotnē, daudzvalodu WebVTT subtitri un balss ierunāšana katram slaidam.',
  'product.slides.f6':
    'Pilnekrāna prezentācija ar runātāja skatu, taimera pauzi, lāzerrādītāju (L), tiešraides pildspalvu un dzēšgumiju (D/E) un slaidu režģi (G).',
  'product.slides.f7':
    'Pielāgotas slaidrādes, laika mēģinājumi, animācijas un pārejas (slaucīšana, pārklāšana, atklāšana, sadalīšana, kaste) ar ilgumu un aizkavi.',
  'product.slides.f8':
    'Tiešraides prezentācija caur Sytue Cast, ieplānojot straumi un sinhronizējot aktīvo slaidu.',
  'product.slides.f9':
    'Sadarbība reāllaikā ar klātbūtni, slaidam piesaistīti komentāri, visas prezentācijas atsaukšana/atkārtošana un zvani tieši no prezentācijas.',
  'product.slides.f10':
    'Slaidu, objektu vai šablona aizsardzība pret rediģēšanu ar paroli vai bez tās.',
  'product.slides.f11':
    'Pieejamības pārbaudītājs slaidiem un šablonam, meklēšana un aizstāšana runātāja piezīmēs un izdales materiālu vai piezīmju lappušu drukāšana.',
  'product.slides.f12':
    'Eksports uz ODP, PPTX un PDF; PowerPoint un Impress failu atvēršana no Drive.',
  'product.slides.f13': 'Automātiska saglabāšana ar pilnu versiju vēsturi.',
  'product.pdf.f1':
    'Ātrs skatītājs ar struktūru, sīktēliem, izceltu meklēšanu, atgriešanos iepriekšējā vietā, turpināšanu no pamestās vietas, tumšo un sēpijas papīru, automātisko ritināšanu un prezentācijas režīmu.',
  'product.pdf.f2':
    'Anotācijas: iezīmēšana, pasvītrošana, pārsvītrošana, komentāru pavedieni, brīvrokas zīmēšana, formas, bultas, pielāgoti zīmogi un kontūras, aizpildījuma un necaurredzamības vadīklas.',
  'product.pdf.f3':
    'Tekstlodziņi, attāluma un laukuma mērījumi, apgabala momentuzņēmumi un attēlu izgūšana.',
  'product.pdf.f4':
    'Veidlapas: esošo lauku aizpildīšana vai savu veidlapu veidošana un rediģēšana.',
  'product.pdf.f5':
    'Digitālie paraksti: parakstīšana ar jūsu sistēmas sertifikātu (tostarp kvalificēti zīmogi) un parakstu pieprasīšana personām organizācijā vai ārpus tās.',
  'product.pdf.f6':
    'Parakstu verifikācijas panelis ar izvēles OCSP/CRL atsaukšanas pārbaudi un ES uzticamā saraksta atbalstu.',
  'product.pdf.f7':
    'Neatgriezeniska aizklāšana: atzīmētais pazūd no paša faila, ne tikai no skata.',
  'product.pdf.f8':
    'Vizuāls lappušu kārtotājs: apvienošana, sadalīšana failos, izgūšana, dzēšana, pārkārtošana, pagriešana, starplappuses, dubultlappušu dalīšana, vairākas lapas uz loksnes un buklets.',
  'product.pdf.f9':
    'Vizuāla apgriešana vai automātiska balto malu noņemšana, lappušu numurēšana (arī Bates), galvenes, kājenes, ūdenszīmes, foni un rediģējami metadati.',
  'product.pdf.f10': 'Divu PDF failu salīdzināšana blakus un izvēlēto lappušu selektīva drukāšana.',
  'product.pdf.f11':
    'OCR teksta slānis meklēšanai skenētos PDF failos (kad jūsu organizācija iespējo Sytue AI).',
  'product.pdf.f12': 'Ar paroli aizsargāti dokumenti un detalizētas atļaujas.',
  'product.pdf.f13': 'Nolasīšana balsī ar balss vadību un neseno labojumu atsaukšana.',
  'product.pdf.f14':
    'Pilns atbalsts ierīcē PDF failiem jūsu šifrētajā Drive seifā: aizsardzība, aizklāšana, parakstīšana, salīdzināšana un sertificēšana, nepametot ierīci.',
  'product.calendar.f1':
    'Mēneša, nedēļas, pielāgots 2–6 dienu, dienas un darba kārtības skats ar mini mēneša punktiem, “Šodien”, 12/24 h formātu, pielāgojamu nedēļas sākumu un automātisku atsvaidzināšanu.',
  'product.calendar.f2': 'Sekundārā laika josla redzama blakus jūsu galvenajam grafikam.',
  'product.calendar.f3':
    'Elastīga atkārtošanās (katru dienu, nedēļu, mēnesi ik pēc N vai pēc pozīcijas mēnesī); rediģējiet tikai šo, šo un turpmākos vai visus.',
  'product.calendar.f4':
    'Atgādinājumi katram notikumam ar atlikšanu, tieša poga “Pievienoties sanāksmei” un sistēmas paziņojumi arī aizvērtai lietotnei (arī kopīgotos kalendāros).',
  'product.calendar.f5':
    'Ielūgumi ar atbildēm (piedalīšos, varbūt, nē), vairāku uzaicināto personu ielīmēšana ar Contacts automātisko pabeigšanu un noraidīto notikumu slēpšana.',
  'product.calendar.f6':
    '“Atrast brīvu laiku” starp uzaicinātajām personām, brīvs/aizņemts statuss, pārklāšanās brīdinājumi un kopīgojama pieejamība.',
  'product.calendar.f7': 'Rezervējamas telpas un resursi ar pieejamību reāllaikā.',
  'product.calendar.f8':
    'Kopīgoti kalendāri ar atļaujām, kalendāru kopas, noklusējuma kalendārs un ar jums kopīgoti kalendāri.',
  'product.calendar.f9':
    'Ārējo kalendāru abonēšana (ICS), .ics failu importēšana, vairāki kalendāri ar krāsām un krāsa atsevišķiem notikumiem.',
  'product.calendar.f10':
    'Notikumu veidnes, ātrā izveide, ātrā ilguma izvēles, klikšķināmas saites un notikumu izveide tieši no Mail vai Notepads.',
  'product.calendar.f11':
    'Notikuma dublēšana vai kopēšana uz citu dienu vai kalendāru un eksportēšana kā .ics vai uz sistēmas kalendāru.',
  'product.calendar.f12': 'Drukājiet savu grafiku vai saglabājiet to kā PDF.',
  'product.calendar.f13':
    'Darbojas ar jebkuru CalDAV klientu: Apple Calendar, Thunderbird un citiem.',
  'product.calendar.f14':
    'Bezsaistes rinda un operētājsistēmas kalendāra logrīki datorā un mobilajās ierīcēs.',
  'product.contacts.f1':
    'Adrešu grāmatas, tostarp jūsu organizācijas kopīgais direktorijs un grupēšana pa organizācijām.',
  'product.contacts.f2':
    'Pilna kartīte: tālruņi, e-pasti, adreses, organizācija, dzimšanas diena, gadadienas, ātrās piezīmes ar datumu, attiecības un fotoattēls.',
  'product.contacts.f3':
    'Neseno saziņu panelis ar pēdējiem e-pastiem un Calendar notikumiem ar šo personu, kā arī personas no tās pašas organizācijas.',
  'product.contacts.f4':
    'Iezīmes (veidojamas uzreiz iezīmējot), izlase un nesen skatītie kontakti.',
  'product.contacts.f5':
    'Dublikātu noteikšana un apvienošana bez datu zaudēšanas, brīdinājums izveidojot, ja persona jau pastāv, un nepilnīgu kartīšu filtrs.',
  'product.contacts.f6':
    'vCard un CSV importēšana un eksportēšana; kartītes vai saites kopēšana, dublēšana, kopīgošana pa e-pastu vai atsevišķa kontakta eksports.',
  'product.contacts.f7':
    'Masveida darbības: atlasīto e-pastu kopēšana, tālruņu apskate vai sanāksmes plānošana, kā arī atkritne ar pilnu atjaunošanu.',
  'product.contacts.f8':
    'Tūlītēja meklēšana ar operatoriem, kārtošana pēc uzvārda un automātiskā pabeigšana rakstot Mail un Calendar.',
  'product.contacts.f9': 'Darbojas ar jebkuru CardDAV klientu.',
  'product.contacts.f10':
    'Tuvākās dzimšanas dienas un gadadienas no jūsu adrešu grāmatas ar pievienošanu Calendar ar vienu klikšķi.',
  'product.contacts.f11':
    'Sāciet sanāksmi, nosūtiet SMS vai nokopējiet e-pasta adresi, nepametot kartīti.',
  'product.contacts.f12': 'Klikšķināmas attiecības, kas uzreiz atver piesaistīto kontaktu.',
  'product.contacts.f13':
    'Pieejams bezsaistē datorā un mobilajās ierīcēs ar izvēles sinhronizāciju ar Sytue.',
  'product.notes.f1':
    'Ligzdotas piezīmju grāmatiņas ar ikonu, krāsu, izlasi un arhīvu; četri skati: brīvs audekls, kolonnas, saraksts un iezīmju tāfele.',
  'product.notes.f2':
    'Dienasgrāmata ar dienas, nedēļas un mēneša skatu, “Šajā dienā” no iepriekšējiem gadiem, iebūvētu Calendar darba kārtību un ātrās pierakstīšanas sintaksi.',
  'product.notes.f3':
    'Vienots uzdevumu skats visās grāmatiņās (gaidošie, pabeigtie, atceltie, atlikšana, pārnešana ar apakšuzdevumiem) un atkārtoti atgādinājumi arī aizvērtai lietotnei.',
  'product.notes.f4':
    'Bloku redaktors ar “/” un “+” izvēlnēm: izcēlumi, sakļaujamas sadaļas, statusa nozīmītes, lēmumi, datumi, kolonnas, sintakses izcelts kods, attēli un faili.',
  'product.notes.f5':
    'Brīvrokas zīmēšana jebkurā piezīmē ar Apple Pencil, S Pen un citiem irbuļiem (spiediens, dzēšgumija un dubultpieskāriens), saglabāta PNG ar rediģējamiem vilcieniem.',
  'product.notes.f6':
    'Divpadsmit piezīmju veidi: teksts, uzdevumi, saites, krāsa, attēls un aktīvas atsauces uz Drive, Docus, Calendar, Rooms un citām piezīmēm.',
  'product.notes.f7':
    'Viki stila saites “[[”, pieminējumi “@”, atpakaļsaites, iekļautais Markdown, ātrais aprēķins “=”, emocijzīmju izvēlne (“:”) un rokturi bloku pārkārtošanai vai pārveidošanai.',
  'product.notes.f8':
    'Kārtojamas tabulas ar galvenes rindām, kopsummām, apvienotām šūnām un CSV kopēšanu/ielīmēšanu, kā arī izvēles rūtiņas, ko atzīmē neatverot redaktoru.',
  'product.notes.f9':
    'Koncentrēšanās rakstīšanai: lasīšanas platuma pārslēgs, koncentrēšanās režīms, vārdu mērķis, satura rādītājs, lasīšanas laiks, meklēšana un aizstāšana piezīmē vai grāmatiņā un pielāgotas veidnes.',
  'product.notes.f10':
    'Piezīmju rīki: piezīmju apvienošana, sadalīšana pēc virsrakstiem, izvēles rūtiņu pārvēršana par uzdevumiem, versiju salīdzināšana, piezīmju aizsardzība un kopēšana kā Markdown.',
  'product.notes.f11':
    'Redzamība pa piezīmju grāmatiņai: privāta, personiska, organizācijas vai publiska saite.',
  'product.notes.f12':
    'Pilnīga šifrēšana jutīgām grāmatiņām, ko nemanāmi atbloķē Sytue ID, kā arī neaktivitātes bloķēšana: Sytue tās nevar izlasīt.',
  'product.notes.f13':
    'Jūs izlemjat, kuras piezīmju grāmatiņas nonāk komplekta meklēšanā, ar filtriem un nesenajiem meklējumiem.',
  'product.notes.f14':
    'Visas grāmatiņas vai vienas piezīmes eksports uz HTML, PDF, Markdown un citiem formātiem; dublējumu importēšana.',
  'product.notes.f15':
    'Piezīmes kopīgošana Rooms kanālā, vilkšana vai ielīmēšana piezīmju izveidei un grāmatiņu pārvietošana vai dublēšana.',
  'product.notes.f16': 'Pilna bezsaistes pierakstīšanas rinda un atvērto grāmatiņu lasīšana.',
  'product.photos.tagline':
    'Jūsu fotoattēli un pilnīgs nedestruktīvs attēlu redaktors, nepametot Eiropu.',
  'product.photos.standard':
    'Oriģināli Sytue Drive; vienots rediģēšanas dzinējs pārlūkā un vietējās lietotnēs',
  'product.photos.p1':
    'Laika josla pa dienām, mēnešiem vai gadiem, albumi, salīdzināšana blakus un pilnībā šifrēta galerija.',
  'product.photos.p2':
    'Nedestruktīvi slāņi, grupas, maskas, sapludināšanas režīmi, slāņu efekti, korekcijas un tiešraides filtri.',
  'product.photos.p3':
    'Pilna retuša, Plastika, gleznošana ar pielāgotām un ABR otām, tīkla deformācija, 360° projekcija un vektora spalva.',
  'product.photos.p4':
    'Katrs labojums ir recepte: oriģināls Drive nekad netiek skarts, ar sazarotu vēsturi un momentuzņēmumiem.',
  'product.photos.f1':
    'Laika josla pa dienām, mēnešiem vai gadiem ar pāreju uz datumu, izlīdzinātu izkārtojumu, vairāku atlasi, atmiņām, dublikātu meklētāju un 2–10 fotoattēlu salīdzināšanu blakus.',
  'product.photos.f2':
    'Albumi (izveide, pārdēvēšana, piespraušana, meklēšana, kārtošana, vāks), pilnekrāna skatītājs ar pielāgojamu slaidrādi, izvēles MI alternatīvais teksts un albumu ieteikumi, un atkritne ar atjaunošanu.',
  'product.photos.f3':
    'Oriģināli glabājas jūsu Sytue Drive, EXIF dati tiek lasīti lokāli, pilnībā šifrēti fotoattēli un albumi darbojas nemanāmi un eksports notiek pilnā izšķirtspējā.',
  'product.photos.f4':
    'Nedestruktīvs recepšu dzinējs, vienreiz kompilēts Go valodā identiskiem pikseļiem pārlūkā, vietējās lietotnēs un pilnas izšķirtspējas servera eksportā.',
  'product.photos.f5':
    'Pilna slāņu kaudze: ligzdotas grupas, izgriešanas maskas, necaurredzamība, visi sapludināšanas režīmi, tonālie sapludināšanas diapazoni, bloķēšana, sasaiste, krāsu iezīmes, meklēšana, izolēšana, slāņu stāvokļi un 10 slāņu efekti.',
  'product.photos.f6':
    'Novietojiet citu galerijas fotoattēlu kā slāni ar tā paša rediģēšanu: pārvietošana, mērogošana, slīpums, pagriešana, apmešana, flīzēšana kā raksts, aizpildījums vai nobīdes karte.',
  'product.photos.f7':
    'Pilna atlase: rāmji, brīvrokas/daudzstūra/magnētiskais laso, burvju nūjiņa, atlases ota, objekta un priekšmeta atlase ierīcē, pēc krāsas, gaismas, kanāla vai slāņa, precizēšanas ota, saglabāšana un eksports.',
  'product.photos.f8':
    'Nedestruktīvas maskas: ota, vairākpunktu gradienti, gaišums, krāsa, kanāls, frekvenču josla, slāņa forma un saliktās maskas — pārvietojamas, pagriežamas un precizējamas.',
  'product.photos.f9':
    'Gaismas un krāsas korekcijas: ekspozīcija, līmeņi, līknes, HSL pa krāsām, pārkrāsošana, kanālu mikseris, selektīvā krāsa, gradienta karte, dalītais tonējums, pelēkais punkts, objektīva korekcija, normālu karte, sākotnējie iestatījumi un 3D LUT (.cube, .3dl, .csp, .look imports un eksports).',
  'product.photos.f10':
    'Tiešraides filtri: Gausa, mediānas, divpusējais, punktu un lauka dziļuma izpludinājums, asināšana, detaļas un troksnis, putekļi un skrāpējumi, spektrālo rakstu noņemšana, apgaismojums, reljefs, pustoņi, deformācija, Voronoi, nobīde un pielāgoti vienādojumi.',
  'product.photos.f11':
    'Pilna retuša: saturam atbilstoša aizpilde ierīcē, plankumu noņemšana, ielāps, klonēšana un dziedināšana (ar mērogu, pagriešanu, apmešanu vai avotu no cita fotoattēla), izsmērēšana, tonāla izgaismošana/aptumšošana, sarkanās acis, atsevišķi retušas slāņi un frekvenču atdalīšana.',
  'product.photos.f12':
    'Tīkla Plastika: stumšana, piepūšana, saspiešana, virpulis, turbulence, klonēšana, rekonstrukcija un apgabalu iesaldēšana ar pielāgojamu spēku un otas profilu.',
  'product.photos.f13':
    'Gleznošanas slāņi ar 32 iebūvētām otām, pikseļu otu, gaismas vai pigmentu krāsu jaukšanas otu, krāsas aizstāšanu, aizliešanu, fona un krāsas dzēšgumijām, atsaukšanas otu, simetriju, stabilizatoru un divām krāsām.',
  'product.photos.f14':
    'Pielāgotu otu redaktors un kategorijas: veidojiet otas no nulles, no attēla vai atlases, importējiet un eksportējiet .abr otu komplektus un zīmējiet ar spiedienu, dzēšgumiju un dubultpieskārienu ar Apple Pencil, S Pen un citiem irbuļiem.',
  'product.photos.f15':
    'Attēla izmēra maiņa (7 pārizlases algoritmi, tostarp xBR un EPX pikseļu mākslai, ar DPI) un audekla izmērs; apgriešana pēc precīza izmēra, proporcijas, atlases vai ārpus kadra ar vadlīnijām, apgrieztā parādīšana un taisnošana pēc līnijas.',
  'product.photos.f16':
    'Nedestruktīvi ģeometrijas slāņi: Bézier tīkla deformācija, vienas un divu plakņu perspektīva, enkura punkti un tiešraides projekcija slīpu virsmu vai 360° fotoattēlu rediģēšanai tieši pretī.',
  'product.photos.f17':
    '25 parametriskas vektoru formas ar rediģējamiem izmēriem, tiešraides QR kodi, vienlaidus un gradienta aizpildījumi un kontūras, pārtrauktas līnijas, gali, bultas, spiediena profili un teksta bloki.',
  'product.photos.f18':
    'Spalvas rīks un Bézier mezglu rediģēšana (asi, gludi un automātiski mezgli), kā arī nedestruktīvas saliktās formas un Būla operācijas (saskaitīt, atņemt, šķelt, izslēgt, dalīt un apvienot).',
  'product.photos.f19':
    'Lineāli (ar reālu mērogu), vadlīnijas, kolonnas, malas, standarta un izometriskie režģi, universālā piesaiste, attāluma/leņķa/laukuma mērījumi, rādītāja informācija, krāsu paraugi un tiešraides analizatori (histogramma, viļņu forma, parāde, vektorskops, spektrālais blīvums).',
  'product.photos.f20':
    'Gluda tālummaiņa, panoramēšana un audekla pagriešana ar lupu, navigatoru, saglabātiem skatiem, otro skatu, pikseļu režģi un pirms/pēc aizkaru, kā arī sazarots vēstures koks (pēc izvēles saglabājams ar fotoattēlu) un momentuzņēmumi.',
  'product.rooms.f1':
    'Publiski un privāti kanāli kategorijās, tiešie ziņojumi, grupas un starporganizāciju sarunas ar globālo @lietotājvārdu.',
  'product.rooms.f2':
    'Pilnībā šifrēta ziņapmaiņa ierīcēs caur Matrix, ko automātiski atbloķē Sytue ID, ar automātisku atslēgu atkopšanu un lasīšanu bezsaistē atkārtotas savienošanās laikā.',
  'product.rooms.f3':
    'Pavedieni, reakcijas, citāti, pieminējumi, piespraustie, saglabātie ziņojumi, saglabātās atbildes, melnraksti, atgādinājumi, vairāku atlase un dzēšanas atsaukšana.',
  'product.rooms.f4':
    'Formatēšana ar “Aa” joslu un īsinājumtaustiņiem: treknraksts, slīpraksts, kods, citāti, saraksti, #kanālu saites un URL.',
  'product.rooms.f5':
    'Pielikumi, attēli ar tālummaiņas skatītāju, GIF un pielāgotas emocijzīmes; failu kopīgošana no Drive vai šifrētu pielikumu saglabāšana tieši Drive.',
  'product.rooms.f6':
    'Balss ziņojumi, ieplānota sūtīšana, prioritāte, lasīšanas apstiprinājums, “skatīja” un sakļaujami gari ziņojumi.',
  'product.rooms.f7': 'Slīpsvītras komandas un kartītes: aptaujas un piešķirami uzdevumi.',
  'product.rooms.f8':
    'Videozvani kanālā: kamera, ekrāns, pacelta roka, tērzēšana, ierakstīšana, rācijsaziņa, izslēgta mikrofona brīdinājums, īsinājumtaustiņi un zvana ilgums.',
  'product.rooms.f9':
    'Ieplānotas sanāksmes, ielūguma saites un ārējie savienojumi (tostarp Google Meet saites).',
  'product.rooms.f10': 'Boti, tīmekļa aizķeres un integrācijas ar citiem rīkiem.',
  'product.rooms.f11':
    'Personu kartītes (statuss, e-pasts, vietējais laiks, ziņojums, zvans), klātbūtne, pielāgots statuss, kanālu paziņojumi, slēpti priekšskatījumi un skaņas iestatījumi pa ierīcēm.',
  'product.rooms.f12':
    'Tikai nelasīto kanālu filtrs, atsevišķs Pieminējumu skats un pāreja uz izvēlētu datumu.',
  'product.rooms.f13': 'Meklēšana vēsturē un no visa komplekta.',
  'product.rooms.f14':
    'Reāllaiks caur WebSocket ar ātru atkārtotu savienošanos bez zaudētiem ziņojumiem.',
  'product.rooms.f15':
    'Ātrais kanālu pārslēdzējs ar Ctrl+G, visa atzīmēšana kā lasīta un īsinājumtaustiņi ar “?”.',
  'product.rooms.f16': 'Pilnīgas vietējās datora un mobilās lietotnes ar sistēmas paziņojumiem.',
  'product.cast.tagline':
    'Jūsu video un jūsu tiešraides, pēc pieprasījuma un reāllaikā, nepametot Eiropu.',
  'product.cast.standard': 'HLS atskaņošana pārlūkā; RTMP ievade no jebkuras raidīšanas programmas',
  'product.cast.p1': 'Augšupielādējiet video, izvēlieties kvalitāti un pārveidojiet 8 formātos.',
  'product.cast.p2':
    'Raidiet tiešraidē no apraides programmatūras, pārlūka vai lietotnes — vai ierakstiet un apgrieziet bezsaistē.',
  'product.cast.p3':
    'Četri redzamības līmeņi: publisks, nesarakstīts, organizācija vai konkrētas personas.',
  'product.cast.p4':
    'Nodaļas, subtitri, piezīmes ar laika zīmogu, tiešraides tērzēšana un moderēti komentāri.',
  'product.cast.f1':
    'Līdz 8 GiB video augšupielāde ar rindu un norisi, izvēloties pārkodēšanas kvalitāti un vietas aplēsi, saglabājot oriģinālu.',
  'product.cast.f2':
    'Oriģināla lejupielāde vai video pārveidošana MP4, WebM, MOV, MKV, GIF, MP3, M4A vai Opus formātā.',
  'product.cast.f3':
    'Adaptīva atskaņošana ar iegaumētu kvalitāti, skaļumu un ātrumu (0,5× līdz 2×), attēls attēlā, kino režīms, miega taimeris un pielāgoti subtitri.',
  'product.cast.f4':
    'Nodaļas laika joslā, klikšķināmi laika zīmogi, pāreja pa kadriem, posma atkārtošana, kadra saglabāšana vai kopēšana un kopīgošana no konkrētas minūtes.',
  'product.cast.f5':
    'Tiešraide no apraides programmatūras caur RTMP ar personisku straumes atslēgu, ko var atjaunot jebkurā brīdī.',
  'product.cast.f6':
    'Tiešraide no pārlūka vai lietotnes ar kameras/mikrofona izvēli un līmeņa mērītāju, vai ierakstīšana bez tiešraides un apgriešana pirms publicēšanas.',
  'product.cast.f7':
    'Ekrāna kopīgošana atbalstītajos pārlūkos, datoros un Android; tiešraižu ieraksti automātiski kļūst par video pēc pieprasījuma.',
  'product.cast.f8': 'Publiska sākumlapa un indeksējams kanāls katrai organizācijai.',
  'product.cast.f9':
    'Nereģistrētas saites, video tikai organizācijai vai piekļuve noteiktām personām pēc @lietotājvārda.',
  'product.cast.f10':
    'Tiešraides tērzēšana un komentāru pavedieni ar laika zīmogiem (meklējami un kārtojami), ko moderē īpašnieks un organizācijas administrācija.',
  'product.cast.f11':
    'Personiskās bibliotēkas rīki: skatīšanās turpināšana, saraksts “Skatīties vēlāk”, privātas piezīmes ar laika zīmogu, nodaļu redaktors un masveida video pārvaldība.',
  'product.cast.f12':
    'Pielāgojams iegulstams atskaņotājs un oEmbed publiskiem un nereģistrētiem video.',
  'product.cast.f13':
    'Krātuve tiek skaitīta no jūsu Sytue Drive kvotas; viss atrodas Eiropas Savienībā.',
  'product.cast.f14':
    '“Augšupielādēt Cast” no Sytue Drive: video kopija nonāk Cast, bet fails paliek Drive.',
  'product.pages.tagline':
    'Jūsu uzņēmuma vietne un tās veikals, izveidoti vizuālajā redaktorā un publicēti, neatstājot Eiropu.',
  'product.pages.standard':
    'Statisks, pieejams HTML un CSS bez trešo pušu sīkdatnēm; eksports uz Astro',
  'product.pages.p1':
    'Vizuālais redaktors ar rāmjiem, kas paši pielāgojas datoram, planšetdatoram un tālrunim.',
  'product.pages.p2':
    'Vairāk nekā 140 veidņu pa nozarēm ar īstiem tekstiem un publiskā domēna fotoattēliem.',
  'product.pages.p3': 'Veikals ar katalogu, grozu un maksājumiem uz jūsu uzņēmuma kontu.',
  'product.pages.p4':
    'Jūsu pašu domēns ar automātisku sertifikātu vai adrese vietnē sites.sytue.eu.',
  'product.pages.f1':
    'Uz rāmjiem balstīts vizuālais redaktors ar automātisku izkārtojumu, atkārtoti izmantojamiem komponentiem un gataviem blokiem.',
  'product.pages.f2':
    'Trīs pārtraukuma punkti (dators, planšetdators un tālrunis), katram savi pielāgojumi.',
  'product.pages.f3': 'Apmeklētāju analītika bez sīkdatnēm, vietnes informācijas panelī.',
  'product.pages.f4':
    'Daudzvalodu vietnes ar adresēm katrā valodā, hreflang un tulkojumu ar Sytue AI palīdzību.',
  'product.pages.f5':
    'Attēli no jūsu datora, Sytue Drive vai Sytue Photos, ar alternatīvo tekstu, ko pieprasa ievietošanas brīdī.',
  'product.pages.f6':
    'Veikals ar variantiem, krājumiem, PVN par katru produktu un maksājumu ar Mollie, Adyen, Redsys vai Stripe.',
  'product.pages.f7':
    'Pasūtījumi ar vienkāršotu rēķinu, ko izraksta Sytue ERP, un atteikšanās tieši no pašas vietnes.',
  'product.pages.f8':
    'Veidlapas ar piekrišanu, ziņojumu iesūtne un paziņojumi jūsu organizācijas cilvēkiem.',
  'product.pages.f9':
    'Nosauktas versijas, priekšskatījums aiz slepenas saites un atgriešanās pie jebkuras iepriekšējas publikācijas.',
  'product.pages.f10':
    'Koda eksports uz Astro, React, Next.js un vietējām lietotnēm, kā arī kataloga eksports uz Shopify, WooCommerce un citām platformām.',
  'product.pages.f11':
    'Ieguliet aktīvas tikai lasāmas tabulas tieši no Sytue Dashboards, izmantojot atsaucamas savienojuma pilnvaras.',
  'product.bases.tagline':
    'Ārējie dati, saistītas tabulas un interaktīvi pārskati ar atļaujām un pilnu izmaiņu žurnālu.',
  'product.bases.standard':
    'Atvērti SQL, CSV un JSON savienotāji; shēmu un attiecības nodrošina pati datubāze',
  'product.bases.p1':
    'Interaktīvi pārskati uz 16:9 audekla: diagrammas, kartītes, tabulas, matricas, sagriezumi un krusteniskā filtrēšana.',
  'product.bases.p2':
    'Piepildiet tabulas no PostgreSQL, MySQL, MariaDB, SQL Server vai REST API ar manuālu vai ieplānotu atsvaidzināšanu.',
  'product.bases.p3':
    'Klienti, pasūtījumi vai krājumi saistītās tabulās ar aprēķinātiem laukiem, skatiem, veidlapām un lietotāju skriptiem.',
  'product.bases.p4':
    'Atļaujas pa lomām, pilna izmaiņu vēsture un atvērts eksports — jūsu dati paliek ES.',
  'product.bases.f1':
    'Tabulas ar tipizētiem laukiem (teksts, skaitlis, datums, izvēles rūtiņa, viena/vairākas izvēles, pielikums, vērtējums) un ar formulām aprēķinātiem laukiem.',
  'product.bases.f2':
    'Attiecības starp tabulām: sasaistiet pasūtījumu ar klientu, un datubāze neļauj saiti pārtraukt.',
  'product.bases.f3':
    'Vairāku lappušu interaktīvi pārskati uz 16:9 vilkšanas audekla: stabiņu, joslu, līniju, laukuma, sektoru, gredzena un izkliedes diagrammas, KPI kartītes, tabulas, matricas, sagriezumi un teksts.',
  'product.bases.f4':
    'Servera puses apkopojumi visai tabulai ar krustenisko filtrēšanu: noklikšķiniet uz jebkuras joslas vai sektora, lai filtrētu pārējo pārskatu.',
  'product.bases.f5':
    'Ārējie datu avoti: tikai lasāmu tabulu piepildīšana no PostgreSQL, MySQL, MariaDB, SQL Server vai REST API ar priekšskatījumu un manuālu vai ieplānotu atsvaidzināšanu.',
  'product.bases.f6':
    'Saglabāti skati režģa, tāfeles, galerijas un diagrammas izkārtojumos ar vairāku kolonnu kārtošanu, relatīviem datuma filtriem, sakļaujamām grupām, rindu krāsām un kolonnu kopsavilkumiem.',
  'product.bases.f7':
    'Publiskas veidlapas ar obligātiem laukiem ierakstu vākšanai un izolēti lietotāju skripti darba automatizēšanai tabulās.',
  'product.bases.f8':
    'Ar tastatūru rediģējams režģis ar vairāku rindu masveida darbībām, šūnu diapazonu kopēšanu/aizpildi, atsaukšanu un atkārtošanu, un ierakstu komentāriem ar atbildēm.',
  'product.bases.f9':
    'Tikai lasāmi savienojumi ar atsaucamām pilnvarām tabulu un skatu vaicāšanai tieši no Sytue Calcus un Sytue Webs.',
  'product.bases.f10':
    'Atļaujas pa datubāzei un tabulai: īpašnieks, redaktors, komentētājs un lasītājs.',
  'product.bases.f11':
    'Bāžu veidnes, tabulu dublēšana, CSV importēšana vai pievienošana ar kolonnu saskaņošanu un eksports uz CSV vai JSON.',
  'product.bases.f12': 'Katras izmaiņas audita žurnāls: kas, kurš ieraksts un lauks, pirms un pēc.',
  'product.cloud.f12': 'Lietojums, izmaksas un Eiropas rēķini tajā pašā konsolē.',
  'product.cloud.f11': 'Personas, API marķieri un eksportējams audita žurnāls.',
  'product.cloud.f10': 'Privātumu cienoša tīmekļa analītika bez sīkfailiem.',
  'product.cloud.f9': 'Ieplānoti uzdevumi un projektu veidnes.',
  'product.cloud.f8': 'Terminālis konteinerā; pakalpojuma restartēšana vai apturēšana.',
  'product.cloud.f7': 'Tiešsaistes žurnāli, metrikas un uzraudzība ar brīdinājumiem.',
  'product.cloud.f6': 'Vides mainīgie un noslēpumi katrai videi.',
  'product.cloud.f5': 'Pielāgoti domēni ar automātisku TLS; pāradresācijas un galvenes.',
  'product.cloud.f4': 'S3 krātuve un pārvaldītas funkcijas.',
  'product.cloud.f3': 'Postgres datubāzes ar automātisku REST API un SQL redaktoru.',
  'product.cloud.f2':
    'Priekšskatījums katram PR un atgriešana uz jebkuru izvietošanu ar vienu klikšķi.',
  'product.cloud.f1':
    'Projekti no jūsu repozitorija (GitHub, GitLab vai savs Git) ar izvietošanu pēc katra push.',
  'product.console.f1':
    'Informācijas panelis ar organizācijas stāvokli un to, kam šodien vērts pievērst uzmanību.',
  'product.console.f2':
    'Konti: pievienošana, apturēšana, paroles un MFA atiestatīšana, sesijas, aizstājvārdi un pastkaste.',
  'product.console.f3':
    'Statiskas grupas un uz noteikumiem balstītas dinamiskas grupas; lomas ar atļaujām.',
  'product.console.f4':
    'Priviliģēta piekļuve (PIM): laikā ierobežota aktivizēšana ar apstiprinājumu.',
  'product.console.f5':
    'SSO ar SAML vai OIDC pakalpojumu sniedzējiem, ar savienojuma pārbaudi; nodrošināšana ar SCIM.',
  'product.console.f6': 'Nosacījumpiekļuves noteikumi un uzticamo ierīču saraksts.',
  'product.console.f7':
    'Integrācijas: OIDC klienti, SAML un trešo pušu savienojumi; produktu aizstāšana.',
  'product.console.f8': 'Satura pārnešana: migrācija no citiem pakalpojumu sniedzējiem.',
  'product.console.f9':
    'Dokumentu redaktors, Rooms kanāli, starporganizāciju Rooms noteikumi un ārējo paraksta pieprasījumu politikas.',
  'product.console.f10':
    'Pārvaldība: juridiskā aizturēšana, konfidencialitātes iezīmes, VDAR privātuma un DSR reģistri, satura moderēšana un paroļu politika.',
  'product.console.f11': 'Sytue ERP piekļuves pārvaldība pa moduļiem visā jūsu organizācijā.',
  'product.console.f12':
    'Audita žurnāls ar CSV eksportu un pārsūtīšanu uz jūsu SIEM; pakalpojumu žurnāli.',
  'product.console.f13':
    'Jūsu domēns un zīmols: organizācijas logotips, akcenta krāsa un pasta domēns.',
  'product.console.f14':
    'Faktiskās piekļuves pārskatīšana, darba attiecību pārtraukšanas plūsmas un masveida kontu rīki.',
  'product.id.f1':
    'Vienotā pieteikšanās (OpenID Connect un OAuth 2.0 ar PKCE) komplektam un jūsu lietotnēm.',
  'product.id.f2':
    'Pierakstīšanās atbloķē postkvantu šifrēto seifu lietotnēs Drive, Mail, Photos, Notepads un Rooms — jūsu atslēga nekad nepamet ierīci nešifrētā tekstā.',
  'product.id.f3': 'Piekļuves atslēgas (WebAuthn) un TOTP MFA ar atkopšanas kodiem.',
  'product.id.f4':
    'Pierakstīšanās ar e-pastu, globālo @lietotājvārdu vai verificētu mobilā tālruņa numuru un personiskās adreses maiņa, saglabājot iepriekšējo rezervētu kā aizstājvārdu.',
  'product.id.f5': 'Lietotņu paroles IMAP un klientiem, kas neatbalsta OIDC.',
  'product.id.f6': 'Sesijas un ierīces: atsauciet vienu vai visas pārējās.',
  'product.id.f7': 'SAML federācija ar jūsu IdP un Sytue kā SAML IdP citām lietotnēm.',
  'product.id.f8': 'SCIM lietotāju nodrošināšana no jūsu direktorija.',
  'product.id.f9': 'Ielūgumi, e-pasta un SMS verifikācija un paroles atkopšana.',
  'product.id.f10': 'Profils iPhone un Mac (.mobileconfig) ar vienu pieskārienu.',
  'product.id.f11': 'Organizācijas noteiktās paroļu politikas un piekļuves noteikumi.',
  'product.id.f12':
    'Pašapkalpošanās VDAR datu eksports, konta dzēšana ar 30 dienu atsaukšanas termiņu, dinamiskā klientu reģistrācija (DCR) un standarta atklāšana.',
  'product.erp.f1':
    'Divdesmit četri moduļi un trīsdesmit seši modeļi vienā pakalpojumā un vienā datubāzē.',
  'product.erp.f2':
    'Modeļu katalogs ir dati: katrs modulis deklarē savus laukus, stāvokļus un saraksta kolonnas.',
  'product.erp.f3':
    'Jauns modulis ir viens JSON fails — bez DDL, bez migrācijas un bez tabulu bloķēšanas.',
  'product.erp.f4':
    'Viena API visiem trīsdesmit sešiem modeļiem un viena saskarne ar saglabātiem skatiem, Kanban tāfelēm, kalendāra skatu un pielāgotām kolonnām.',
  'product.erp.f5':
    'Divkāršā grāmatvedība ar summām veselos centos; neviena skaitļa peldošajā komatā.',
  'product.erp.f6':
    'Bilanci pārbauda datubāze transakcijas apstiprināšanas brīdī, nevis lietotnes kods.',
  'product.erp.f7':
    'Slēgtie ieraksti ir nemaināmi: tos nevar rediģēt, dzēst vai papildināt ar jaunām rindām, ar grāmatvedības perioda slēgšanu.',
  'product.erp.f8':
    'Viens dokuments, viens ieraksts: atkārtots mēģinājums vai divas atvērtas cilnes nevar dubultot ieņēmumus.',
  'product.erp.f9':
    'Spānijas un Eiropas rēķinu izrakstīšana: pret viltošanu droša VERI*FACTU ķēdēšana, Facturae un UBL e-rēķini, kredītrēķini, PDF izveide un sūtīšana pa e-pastu.',
  'product.erp.f10':
    'Debitori, kreditori un pārskati: termiņu analīze, masveida maksājumu atgādinājumi, naudas plūsmas prognoze, Norma 43 bankas imports, virsgrāmata, apgrozījuma pārskats, peļņas un zaudējumu aprēķins un bilance.',
  'product.erp.f11':
    'Iebūvēta kases sistēma (POS): katalogs, grozs, svītrkodu skenēšana, norēķini skaidrā naudā un ar karti, atlikti pārdošanas darījumi un kases slēgšanas pārrēķins.',
  'product.erp.f12':
    'Atļaujas pa moduļiem un darbībām, apstiprināšanas plūsmas, ārējie savienotāji (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards un izvēles Sytue AI ar apstiprinājumu.',
  'product.erp.f13':
    'Kopīgās iezīmes pieejamas visās 26 valodās, un netulkots lauks aptur pakalpojuma palaišanu.',
  'product.erp.f14':
    'Indeksēti saraksti: pirmā lapa no divdesmit tūkstošiem rindu tiek pasniegta ātrāk nekā milisekundē.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Lejupielādes — Sytue One datoram un mobilajām ierīcēm',
  'meta.downloads.description':
    'Vietējās Sytue One lietotnes macOS, Windows, Linux, iOS un Android sistēmām. Viss komplekts jūsu ierīcē ar katras sistēmas integrācijām.',
  'downloads.overline': 'Lietotnes',
  'downloads.h1': 'Sytue One jūsu ierīcē',
  'downloads.intro':
    'Īstas datora un mobilās lietotnes: tās tiek instalētas, darbojas 100% bezsaistē bez konta (pieslēgšanās Sytue ir izvēles, ar vadītu lokālo datu augšupielādi), paziņo caur jūsu OS un atver failus tieši no jūsu datora.',
  'downloads.desktop.title': 'Dators',
  'downloads.desktop.body':
    'Vietējās lietotnes, kas zīmētas tieši uz jūsu grafiskās kartes — bez iegulta pārlūka, ar ātru palaišanu, parakstītiem automātiskiem atjauninājumiem, interaktīviem sistēmas logrīkiem un pilnu lietošanu bezsaistē.',
  'downloads.apps.title': 'Tikai tas, kas vajadzīgs',
  'downloads.apps.body':
    'Sytue One aptver visu darba dienu. Ja vajadzīgs tikai disks, Sytue Drive var instalēt atsevišķi.',
  'downloads.includes': 'Ietver:',
  'downloads.mobile.title': 'Mobilās ierīces',
  'downloads.mobile.body':
    'Vietējās iOS un Android lietotnes ar bezsaistes režīmu, interaktīviem sākuma ekrāna logrīkiem, sistēmas paziņojumiem, Apple Pencil un S Pen atbalstu un planšetēm un salokāmām ierīcēm pielāgojamiem izkārtojumiem.',
  'downloads.selfhost.title': 'Jūsu organizācijai ir savs domēns?',
  'downloads.selfhost.body':
    'Vietējās lietotnes savienojas ar sytue.eu. Ja jūsu organizācijai ir sava instalācija, piesakieties pārlūkā tās domēnā: komplekts tīmeklī darbojas tāpat.',
  'downloads.yourSystem': 'Jūsu sistēma',
  'downloads.signInToGet': 'Pierakstieties, lai lejupielādētu',
  'downloads.direct': 'Lejupielādēt {format}',
  'downloads.checksums': 'Pārbaudīt SHA-256 kontrolsummas',
  'downloads.store': 'Skatīt: {format}',
  'downloads.soon': 'Drīzumā: {format}',
  'downloads.browser.text':
    'Dodat priekšroku pārlūkam? Viss komplekts tīmeklī darbojas tāpat, neko neinstalējot:',
  'downloads.browser.link': 'atvērt Sytue One',
  'platform.macos.req': 'macOS 11 vai jaunāka · Apple Silicon un Intel',
  'platform.windows.req': 'Windows 10 vai jaunāka · 64 bitu',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bitu (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bitu',
  'platform.ios.req': 'iOS 14 vai jaunāka',
  'platform.android.req': 'Android 6.0 vai jaunāka',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Katra komplekta lietotne ir mūsu pašu pakalpojums, veidots uz atvērtiem, publicētiem protokoliem.',
  'footer.products': 'Produkti',
  'footer.resources': 'Resursi',
  'footer.legal': 'Juridiskā informācija',
  'footer.suite': 'Komplekts',
  'footer.downloads': 'Lejupielādēt lietotnes',
  'footer.sales': 'Sazināties ar pārdošanas nodaļu',
  'footer.privacy': 'Privātums un VDAR',
  'footer.accessibility': 'Piekļūstamība',
  'footer.openSource': 'Atvērtais kods',
  'footer.legalNotice': 'Juridisks paziņojums',
  'footer.terms': 'Noteikumi',
  'footer.copyright':
    '© {year} Sytue · Dati mitināti ES (Scaleway fr-par / nl-ams · pašu zona Madridē).',
  'footer.privacyNotice':
    'Mēs nepārdodam jūsu datus un nenododam tos trešajām personām. Mēs tos neizmantojam profilēšanai, reklāmai vai savu vai citu pakalpojumu apmācībai vai uzlabošanai. Tie ir šifrēti pārsūtīšanas un glabāšanas laikā un atstāj mūsu Eiropas infrastruktūru tikai tad, ja tas ir noteikti nepieciešams rēķina izrakstīšanai, paziņojumiem, kamēr lietotne ir aizvērta (push pakalpojums redz tikai jūsu ierīci un laiku, nekad saturu), un jūsu ieslēgtajās integrācijās, kurās trešā persona lūgs jūsu piekrišanu datiem, ko tā izmantos.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Lapa nav atrasta — Sytue One',
  'notFound.overline': 'Kļūda 404',
  'notFound.title': 'Šī lapa netika atrasta',
  'notFound.body':
    'Iespējams, saite ir mainījusies. Atgriezieties sākumlapā vai iepazīstiet komplektu.',
  'notFound.home': 'Atpakaļ uz sākumu',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Juridisks paziņojums — Sytue One',
  'meta.legal.description':
    'www.sytue.eu un pakalpojuma Sytue One īpašnieka identifikācijas dati: Sytue Projects, S.L.',
  'aviso.title': 'Juridisks paziņojums',
  'aviso.intro':
    'Saskaņā ar Spānijas 11. jūlija Likuma Nr. 34/2002 par informācijas sabiedrības pakalpojumiem un elektronisko komerciju (LSSI) 10. pantu šeit sniegti šīs tīmekļa vietnes un pakalpojuma Sytue One īpašnieka identifikācijas dati.',
  'aviso.review.body':
    'Reģistra dati šajā paziņojumā ir pārbaudīti Komercreģistrā. Pārējais teksts tiek juridiski pārskatīts, un tā formulējums var mainīties, nemainot aprakstīto.',
  'aviso.owner.title': 'Īpašnieks',
  'aviso.owner.name': 'Nosaukums',
  'aviso.owner.form': 'Juridiskā forma',
  'aviso.owner.formValue':
    'Viena dalībnieka sabiedrība ar ierobežotu atbildību (sociedad limitada unipersonal) saskaņā ar Spānijas tiesībām',
  'aviso.owner.nif': 'Nodokļu maksātāja numurs (NIF)',
  'aviso.owner.address': 'Juridiskā adrese',
  'aviso.owner.registry': 'Reģistra ieraksts',
  'aviso.owner.registryValue':
    'Madrides Komercreģistrs (Registro Mercantil de Madrid), 8. nodaļa, lapa M-887153, 1. ieraksts',
  'aviso.owner.email': 'E-pasts',
  'aviso.owner.web': 'Tīmekļa vietne',
  'aviso.scope.title': 'Mērķis',
  'aviso.scope.body':
    'Šī tīmekļa vietne iepazīstina ar komplektu Sytue One un nodrošina piekļuvi tā lietotnēm. Pakalpojuma lietošanu regulē Pakalpojuma noteikumi, bet personas datu apstrādi — Privātuma politika; saites uz abiem dokumentiem ir katras lapas kājenē.',
  'aviso.ip.title': 'Intelektuālais un rūpnieciskais īpašums',
  'aviso.ip.body':
    'Šīs vietnes saturs (teksti, dizains, kods, kā arī Sytue un Sytue One preču zīmes un logotipi) pieder Sytue Projects, S.L. vai tiek izmantots saskaņā ar licenci. Trešo pušu produktu nosaukumi, kas norādīti kā saderības atsauces, ir to īpašnieku preču zīmes.',
  'aviso.liability.title': 'Atbildība',
  'aviso.liability.body':
    'Sytue Projects, S.L. cenšas uzturēt šo vietni pieejamu un aktuālu, negarantējot, ka nebūs pārtraukumu vai kļūdu. Sabiedrība neatbild par trešo pušu vietņu saturu, uz kurām ved saites.',
  'aviso.law.title': 'Piemērojamās tiesības',
  'aviso.law.body':
    'Šo paziņojumu regulē Spānijas tiesības. Patērētājiem saglabājas tiesības un jurisdikcija, ko piešķir viņu dzīvesvietas valsts tiesības Eiropas Savienībā.',
  'aviso.updated': 'Pēdējoreiz atjaunināts: 2026. gada septembrī.',
  'meta.accessibility.title': 'Piekļūstamības paziņojums — Sytue One',
  'meta.accessibility.description':
    'Cik piekļūstami ir komplekts Sytue One un šī tīmekļa vietne, ko mēs mērām, kas vēl nav pietiekami un kā mums par to paziņot.',
  'a11y.title': 'Piekļūstamības paziņojums',
  'a11y.intro':
    'Sytue vēlas, lai ikviens varētu lietot Sytue One un šo tīmekļa vietni neatkarīgi no izmantotajām palīgtehnoloģijām. Šis paziņojums attiecas uz www.sytue.eu un komplekta tīmekļa lietotnēm.',
  'a11y.standard.title': 'Standarts, pēc kura strādājam',
  'a11y.standard.body':
    'Mēs projektējam un izstrādājam atbilstoši WCAG 2.1 AA līmenim, uz kuru atsaucas Eiropas standarts EN 301 549 un Eiropas Piekļūstamības akts (Direktīva (ES) 2019/882).',
  'a11y.status.title': 'Atbilstības statuss',
  'a11y.status.body':
    'Daļēja atbilstība: lielākā komplekta daļa atbilst standartam, bet tālāk uzskaitītās daļas tam vēl pilnībā neatbilst. Neatkarīgs audits vēl nav pasūtīts.',
  'a11y.measures.title': 'Ko mēs darām, lai to panāktu',
  'a11y.measures.design':
    'Viena dizaina sistēma visam komplektam: teksta krāsas ar pārbaudītu kontrastu, redzams fokusa rāmis uz katras vadīklas un izvēlņu, dialoglodziņu un sarakstu vadība ar tastatūru.',
  'a11y.measures.ci':
    'Automātiski piekļūstamības auditi (Lighthouse) tiek palaisti integrācijas procesā pēc katras publiskās vietnes izmaiņas.',
  'a11y.measures.system':
    'Saskarne ievēro jūsu sistēmas iestatījumus: tumšo vai gaišo motīvu, samazinātu kustību un teksta lielumu, bez fiksētiem pikseļu izmēriem veidlapu laukos.',
  'a11y.measures.text':
    'Katram attēlam, ikonai un tukšam stāvoklim ir teksta alternatīva, un katra lapa norāda savu valodu, lai ekrāna lasītāji to izrunātu pareizi.',
  'a11y.limits.title': 'Zināmie ierobežojumi',
  'a11y.limits.body':
    'Izklājlapu režģis, slaidu audekls un PDF anotēšana ir sarežģīti redaktori, pie kuriem vēl jāstrādā, lai tos varētu pilnībā lietot ar tastatūru un ekrāna lasītāju. Personu augšupielādētie dokumenti un faili tiek rādīti tādi, kādi tie ir, un mēs tos nepielāgojam.',
  'a11y.feedback.title': 'Pastāstiet, kas nedarbojas',
  'a11y.feedback.body':
    'Ja kaut ko komplektā vai šajā vietnē jums ir grūti vai neiespējami lietot, rakstiet mums — mēs to izpētīsim un sniegsim atbildi:',
  'a11y.enforcement.title': 'Ja atbilde neapmierina',
  'a11y.enforcement.body':
    'Ja atbilde uz ziņoto šķērsli neapmierina, varat vērsties iestādē, kas jūsu valstī atbild par piekļūstamību saskaņā ar Eiropas Piekļūstamības aktu.',
  'a11y.updated':
    'Šis paziņojums sagatavots 2026. gada septembrī, un to pārskata, kad komplekts būtiski mainās.',
  'meta.openSource.title': 'Atvērtais kods — Sytue One',
  'meta.openSource.description':
    'Sytue veido gandrīz visu no nulles, taču neizgudro no jauna to, kas jau darbojas labi. Atvērtā koda projekti, uz kuriem balstās komplekts.',
  'oss.title': 'Atvērtais kods',
  'oss.intro':
    'Sytue veido gandrīz visu no nulles: pastu, redaktorus, kalendāru. Taču tas neizgudro no jauna to, kas jau darbojas labi. Šie ir atvērtā koda projekti, uz kuriem balstās dažas komplekta daļas.',
  'oss.livekit.body': 'Reāllaika audio un video Sytue Rooms zvaniem darbojas uz LiveKit.',
  'oss.postgres.body':
    'Katrs komplekta pakalpojums glabā savus datus PostgreSQL, viena datubāze katrai organizācijai.',
  'meta.privacy.title': 'Privātums un VDAR — Sytue One',
  'meta.privacy.description':
    'Kā Sytue One apstrādā personas datus: pārzinis, dati, tiesiskais pamats, glabāšana, apstrādātāji, drošība, starptautiskā nosūtīšana un jūsu tiesības saskaņā ar VDAR.',
  'legal.overline': 'Juridiskā informācija',
  'legal.updated': 'Pēdējoreiz atjaunināts: 2026. gada jūlijā.',
  'legal.review.title': 'Tiek juridiski pārskatīts.',
  'privacy.title': 'Privātums un VDAR',
  'privacy.review.body':
    'Šī politika precīzi apraksta, kā mēs apstrādājam datus šodien. Konkrētie glabāšanas termiņi tiks papildināti galīgajā versijā, ko pārskatīs mūsu juristu komanda.',
  'privacy.controller.title': 'Datu pārzinis',
  'privacy.controller.body':
    'Sytue Projects, S.L. (Spānijas nodokļu maksātāja numurs B88729900; Calle Atenas, 10, 28822 Coslada, Madride, Spānija; reģistrēta Madrides Komercreģistrā, 8. nodaļa, lapa M-887153) kā komplekta Sytue One sniedzēja ir pakalpojuma kontu un organizāciju datu pārzine. Kontakts datu aizsardzības jautājumos:',
  'privacy.data.title': 'Kādus datus mēs apstrādājam',
  'privacy.data.account.label': 'Konta dati:',
  'privacy.data.account.body':
    'vārds, e-pasta adrese un organizācija, ko pārvalda Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Jūsu organizācijas saturs:',
  'privacy.data.content.body':
    'pasts, faili, dokumenti, kalendārs un ziņojumi, ko jūsu organizācija mitina komplektā. Šis saturs pieder jūsu organizācijai.',
  'privacy.data.technical.label': 'Tehniskie darbības dati:',
  'privacy.data.technical.body':
    'piekļuves žurnāli un savienojuma dati, kas nepieciešami drošībai, ļaunprātīgas izmantošanas novēršanai un pakalpojuma darbībai.',
  'privacy.data.note':
    'Mēs nepārdodam datus un neizmantojam tos reklāmai. Sytue pārvaldītā infrastruktūra un datu glabāšana atrodas Eiropas Savienībā (Scaleway, reģionos fr-par un nl-ams, kā arī lokālā infrastruktūrā Madridē), ar šifrēšanu pārsūtīšanas laikā (TLS 1.3) un glabāšanas laikā. Savienojumi ar ārējiem pakalpojumiem nosūta jūsu atļautos datus to sniedzējam saskaņā ar tā atrašanās vietu un noteikumiem.',
  'privacy.basis.title': 'Tiesiskais pamats',
  'privacy.basis.body':
    'Apstrāde balstās uz VDAR 6. panta tiesiskajiem pamatiem: pakalpojuma līguma izpildi ar jūsu organizāciju, mūsu leģitīmajām interesēm drošības un ļaunprātīgas izmantošanas novēršanas jomā, juridisko pienākumu izpildi un, ja tas ir skaidri pieprasīts, jūsu piekrišanu. Sīkāka informācija par katru pamatu un apstrādes darbību būs iekļauta galīgajā tekstā.',
  'privacy.retention.title': 'Glabāšana',
  'privacy.retention.body':
    'Konta datus un saturu glabājam, kamēr jūsu organizācija uztur pakalpojumu aktīvu. Slēdzot kontu vai organizāciju, dati saprātīgā termiņā tiek dzēsti vai anonimizēti, izņemot to, kas mums jāglabā saskaņā ar likumu (piemēram, rēķini). Tehniskie darbības žurnāli tiek periodiski tīrīti. Konkrētie termiņi pa kategorijām tiek norādīti galīgajā versijā. Ziņojumi par saturu tiek glabāti, kamēr tie ir atvērti, un tiek dzēsti divpadsmit mēnešus pēc to atrisināšanas.',
  'privacy.processors.title': 'Apstrādātāji un apakšapstrādātāji',
  'privacy.processors.body':
    'Mūsu infrastruktūras nodrošinātājs ir Scaleway (reģioni fr-par un nl-ams), kas darbojas kā apstrādātājs tikai Eiropas Savienībā; turklāt mēs uzturam pašu zonu Madridē (Spānijā) savās telpās. Abonēšanas maksājumiem izmantojam Mollie B.V. (Nīderlande), kas apstrādā tikai maksājumam nepieciešamos datus. Mēs neizmantojam apakšapstrādātājus ārpus EEZ. Apakšapstrādātāju saraksts tiks publicēts un uzturēts aktuāls, par katru papildinājumu paziņojot iepriekš.',
  'privacy.security.title': 'Drošība',
  'privacy.security.body':
    'Mēs piemērojam VDAR atbilstošus tehniskos un organizatoriskos pasākumus: šifrēšanu pārsūtīšanas (TLS 1.3) un glabāšanas laikā, organizāciju nošķiršanu (multi-tenant ar rindu līmeņa drošību), stipru autentifikāciju (MFA/WebAuthn), piekļuves reģistrēšanu un minimālo privilēģiju principu. Neviena sistēma nav nekļūdīga: ja pārkāpums skars jūs, mēs par to paziņosim Regulā noteiktajos termiņos.',
  'privacy.cookies.title': 'Sīkfaili',
  'privacy.cookies.body':
    'Mēs izmantojam tikai tehniskos sīkfailus, kas nepieciešami vienotajai pieteikšanās sistēmai un sesijas drošībai. Mēs neizmantojam reklāmas vai trešo pušu izsekošanas sīkfailus, tāpēc nav piekrišanas sienas izsekošanai.',
  'privacy.transfers.title': 'Starptautiskā nosūtīšana',
  'privacy.transfers.body':
    'Sytue pārvaldītā apstrāde un mitināšana notiek Eiropas Savienības reģionos. Lietotāja iespējotie ārējie savienojumi nosūta atļautos datus to sniedzējam; to atrašanās vieta ir atkarīga no sniedzēja un tā konfigurācijas. Paziņojumiem, kas tiek sūtīti, kamēr lietotne vai pārlūks ir aizvērts, arī var izmantot ārējus pakalpojumus. Ierīces push pakalpojums (Google, Mozilla vai Apple atkarībā no jūsu pārlūka vai tālruņa) redz jūsu ierīces anonīmu identifikatoru un katra paziņojuma laiku — nekad saturu, kas tiek pārsūtīts ar pilnīgu šifrēšanu un iOS sistēmā tiek nosūtīts tukšs. Paziņojumus var izslēgt, un tad netiek nosūtīts pat tas.',
  'privacy.rights.title': 'Jūsu tiesības',
  'privacy.rights.body1':
    'VDAR piešķir jums tiesības piekļūt datiem, labot tos, dzēst, iebilst, ierobežot apstrādi un pārnest datus. Šīs tiesības varat izmantot, rakstot uz',
  'privacy.rights.body2':
    '; atbildam Regulā noteiktajos termiņos. Jums ir arī tiesības iesniegt sūdzību',
  'privacy.rights.authority': 'uzraudzības iestādei',
  'privacy.dpo.title': 'Datu aizsardzības speciālists (DPO)',
  'privacy.dpo.body': 'Jebkuros datu aizsardzības jautājumos vai lai sazinātos ar DPO:',
  'privacy.minors.title': 'Nepilngadīgie',
  'privacy.minors.body':
    'Sytue One ir pakalpojums organizācijām un profesionālai lietošanai; tas nav paredzēts nepilngadīgajiem, un mēs apzināti nevācam nepilngadīgo datus.',
  'privacy.changes.title': 'Izmaiņas šajā politikā',
  'privacy.changes.body':
    'Ja atjaunināsim šo politiku, mainīsim “pēdējās atjaunināšanas” datumu, un, ja izmaiņas būs būtiskas, paziņosim par tām pakalpojuma kanālos pirms to stāšanās spēkā.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Pakalpojuma noteikumi — Sytue One',
  'meta.terms.description':
    'Sytue One pakalpojuma noteikumi: sniedzējs, apjoms, konti un organizācijas, pieņemama lietošana, pieejamība, jūsu dati, intelektuālais īpašums un piemērojamās tiesības.',
  'terms.title': 'Pakalpojuma noteikumi',
  'terms.review.body':
    'Šie noteikumi apraksta pakalpojumu un tā lietošanu tieši tā, kā tas darbojas šodien. Konkrētās līguma klauzulas (pakalpojuma līmenis, atbildība un jurisdikcija) tiks papildinātas galīgajā versijā, ko pārskatīs mūsu juristu komanda.',
  'terms.provider.title': 'Kas sniedz pakalpojumu',
  'terms.provider.body':
    'Sytue One sniedz Sytue Projects, S.L. (Spānijas nodokļu maksātāja numurs B88729900; Calle Atenas, 10, 28822 Coslada, Madride, Spānija; reģistrēta Madrides Komercreģistrā, 8. nodaļa, lapa M-887153) no infrastruktūras, kas atrodas tikai Eiropas Savienībā (Scaleway, reģioni fr-par un nl-ams, un pašu zona Madridē), un pakalpojumu regulē ES tiesības.',
  'terms.scope.title': 'Pakalpojuma apjoms',
  'terms.scope.body':
    'Sytue One ir produktivitātes komplekts organizācijām: identitāte (Sytue ID), pasts, faili, dokumenti, kalendārs, kontakti un ziņojumi ar videozvaniem. Pakalpojumu līgst katrai organizācijai.',
  'terms.accounts.title': 'Konti un organizācijas',
  'terms.accounts.body':
    'Katra organizācija pārvalda savus kontus, grupas un atļaujas, izmantojot Sytue ID (SSO + MFA). Organizācijas administrācija atbild par kontu pievienošanu un noņemšanu un par to, kā pakalpojums tiek lietots ar šiem kontiem.',
  'terms.use.title': 'Pieņemama lietošana',
  'terms.use.body':
    'Jūs apņematies lietot pakalpojumu likumīgi un neizmantot to nelikumīgām darbībām, surogātpastam, ļaunprogrammatūras izplatīšanai, trešo pušu tiesību pārkāpšanai vai jebkādai lietošanai, kas apdraud pakalpojuma drošību vai pieejamību citām organizācijām.',
  'terms.availability.title': 'Pieejamība un atbalsts',
  'terms.availability.body1':
    'Mēs strādājam, lai nodrošinātu augstu pieejamību, un pastāvīgi veicam apkopi un uzlabojumus. Konkrētās pakalpojuma līmeņa saistības (SLA), ja tās attiecas uz jūsu plānu, ir noteiktas pakalpojuma līgumā. Atbalsts tiek sniegts, izmantojot',
  'terms.data.title': 'Jūsu dati',
  'terms.data.body1':
    'Saturs, ko jūsu organizācija mitina komplektā, pieder jūsu organizācijai. Komplekts ir veidots uz atvērtiem standartiem (OIDC, JMAP, CalDAV, CardDAV, WebDAV), tāpēc jūsu dati paliek pārnesami, un tos var paņemt līdzi. Personas datu apstrāde ir aprakstīta lapā',
  'terms.ip.title': 'Intelektuālais īpašums',
  'terms.ip.body':
    'Programmatūra Sytue One ir Sytue oriģināls darbs, un to aizsargā attiecīgās intelektuālā īpašuma tiesības. Īpašumtiesības uz saturu, ko jūsu organizācija mitina komplektā, paliek jums; mēs to apstrādājam tikai pakalpojuma sniegšanai.',
  'terms.liability.title': 'Atbildība',
  'terms.liability.body':
    'Mēs darām visu, lai pakalpojums būtu uzticams un drošs. Piemērojamās garantijas un atbildības ierobežojumi ir noteikti pakalpojuma līgumā; nekas šajos noteikumos neizslēdz atbildību, kuras izslēgšanu likums neatļauj.',
  'terms.contact.title': 'Līgumi un kontakti',
  'terms.contact.body1':
    'Par līguma nosacījumiem, cenām organizācijai vai jebkuru jautājumu par pakalpojumu rakstiet uz',
  'terms.changes.title': 'Izmaiņas',
  'terms.changes.body':
    'Mēs varam atjaunināt šos noteikumus, lai atspoguļotu izmaiņas pakalpojumā vai tiesību aktos. Ja izmaiņas būs būtiskas, paziņosim par tām pakalpojuma kanālos pirms to stāšanās spēkā un atjaunināsim “pēdējās atjaunināšanas” datumu.',
  'terms.law.title': 'Piemērojamās tiesības',
  'terms.law.body':
    'Pakalpojumu regulē Eiropas Savienības tiesības un sniedzēja valsts tiesības. Konkrētā strīdu izšķiršanas jurisdikcija tiek noteikta galīgajā tekstā. Neatkarīgi no tā jums saglabājas tiesības iesniegt sūdzību datu aizsardzības uzraudzības iestādei.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suverēns Eiropas produktivitātes komplekts. Identitāte, pasts, faili, dokumenti, kalendārs, tērzēšana, videozvani un PaaS, 100% ES.',
  'seo.org.slogan': 'Jūsu produktivitāte, suverēna un eiropeiska.',
  'seo.website.alternateName': 'Sytue One — Eiropas biroja pakotne',
  'seo.office.appName': 'Sytue One — Eiropas biroja pakotne',
  'seo.software.description':
    'Suverēns Eiropas produktivitātes komplekts: pasts (JMAP), faili (WebDAV), kopīgi dokumenti, kalendārs (CalDAV), kontakti (CardDAV), tērzēšana, videozvani un PaaS. SSO ar Sytue ID.',
  'seo.software.keywords':
    'Eiropas office, Eiropas biroja pakotne, tekstapstrāde, izklājlapas, prezentācijas, PDF redaktors, VDAR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Vienotā pieteikšanās (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Pasts, faili, dokumenti, kalendārs, kontakti, tērzēšana un videozvani',
  'seo.software.f3': 'Izvietošanas un pārvaldītu datu platforma',
  'seo.software.f4': 'Dati 100% ES (Scaleway)',
  'seo.offer.description': 'Bezmaksas izmēģinājums, karte nav vajadzīga.',
  'seo.downloads.description':
    'Komplekta Sytue One vietējās lietotnes datoram (macOS, Windows, Linux) un mobilajām ierīcēm (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Bezmaksas',
  'home.pricing.personal.freeStorage': '5 GB vienai personai',
  'home.pricing.personal.freeBody':
    'Pasts, faili, fotoattēli, dokumenti, kalendārs, kontakti, piezīmes un telpas. Bez kartes un bez laika ierobežojuma.',
  'home.pricing.personal.note':
    'Jūsu organizācija ir jūsu e-pasts: bez organizācijas administrēšanas, ERP vai Dashboards, bet viss pārējais, ieskaitot Sytue Admin jūsu integrācijām un migrācijām.',
  'home.pricing.personal.cta': 'Izveidot bezmaksas kontu',
  'grid.orgOnly': 'Tikai organizācijām',
  'grid.enDesarrollo': 'Izstrādē',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB vienam lietotājam',
  'home.pricing.paidBody':
    'Organizācijām, kā arī vienai personai. Viss komplekts ar Sytue ERP, Sytue Dashboards un Sytue Admin jūsu organizācijas vadībai.',
  'home.pricing.thirdParty':
    'Katrs plāns ļauj pievienot savu krātuvi: Google Drive, Microsoft OneDrive, S3 spaini (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV serveri, piemēram, Nextcloud vai Internxt, vai jūsu NAS jūsu telpās — bez atvērtiem portiem, caur Sytue tuneli. Par pievienotajās krātuvēs glabāto datu dublēšanu un atkopšanu atbild klients (jūs), un Sytue® tiek atbrīvots no jebkādas atbildības par datu zudumu ar Sytue® savienotās krātuvēs.',
  'home.pricing.soon': 'Drīzumā',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB vienam lietotājam',
  'home.pricing.enterprise.support': 'Ar Premium atbalstu.',
  'home.pricing.education': 'Izglītības iestādēm: 50% atlaide Pro plānam.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Eiropas biroja pakotne',
  'home.office.title': 'Eiropas biroja pakotne, izstrādāta no nulles',
  'home.office.body':
    'Docus, Calcus, Diapos un CertiPDF darbojas uz Sytue pašu biroja dzinēja — bez trešo pušu dzinējiem — ar vietējo DOCX, XLSX, PPTX, ODF un PDF atbalstu pārlūkā un datora lietotnēs.',
  'home.office.cta': 'Iepazīstiet Sytue Eiropas biroja pakotni',
  'productPage.officeSuite.title': 'Daļa no Sytue Eiropas biroja pakotnes',
  'productPage.officeSuite.body':
    'Dokumenti, izklājlapas, prezentācijas un PDF izmanto vienu Eiropas dzinēju, Drive krātuvi un rediģēšanu reāllaikā.',
  'productPage.officeSuite.link': 'Skatīt visu Eiropas biroja pakotni',
  'meta.office.title': 'Eiropas biroja pakotne — Sytue One (100 % ES)',
  'meta.office.description':
    'Sytue One ir suverēna Eiropas biroja pakotne ES: dokumenti, izklājlapas, prezentācijas, PDF, e-pasts un Drive. Saderīga ar Word, Excel, PowerPoint un ODF.',
  'office.overline': 'Eiropas biroja pakotne',
  'office.h1': 'Eiropas biroja pakotne, radīta no nulles ES',
  'office.intro':
    'Dokumenti, izklājlapas, prezentācijas un PDF vienā suverēnā Eiropas biroja pakotnē ar e-pastu, mākoņdatnēm, kalendāru un videozvaniem. Atveriet un saglabājiet Word, Excel, PowerPoint un OpenDocument datnes pārlūkā vai vietējās lietotnēs.',
  'office.note':
    'Bezmaksas personīgais plāns (5 GB, bez kartes). Pašu dzinējs. 100 % ES infrastruktūra.',
  'office.apps.title': 'Četri biroja redaktori un visa darba vide',
  'office.apps.subtitle':
    'Katru redaktoru no nulles sarakstīja Sytue, un datnes tiek automātiski saglabātas Eiropas Drive ar versiju vēsturi un rediģēšanu reāllaikā.',
  'office.apps.docs.summary':
    'Tekstapstrāde ar stiliem, tabulām, atsaucēm, pasta sapludināšanu, izmaiņu izsekošanu un eksportu uz DOCX, ODT un PDF.',
  'office.apps.sheets.summary':
    'Izklājlapas ar formulām, rakurstabulām, diagrammām, risinātāju, makrokomandām un pilnu XLSX, ODS un PDF saderību.',
  'office.apps.slides.summary':
    'Prezentācijas ar organizācijas motīviem, SmartArt, prezentētāja skatu un eksportu uz PPTX, ODP un PDF.',
  'office.apps.pdf.summary':
    'Vietējais PDF skatītājs un redaktors: piezīmes, veidlapas, paraksti, neatgriezeniska aizklāšana un lapu pārvaldība.',
  'office.connected.title': 'Pārējais birojs, integrēts uzreiz',
  'office.compat.title': 'Atvērti formāti un patiesa biroja saderība',
  'office.compat.subtitle':
    'Strādājiet bez aizķeršanās ar Microsoft Office un OpenDocument datnēm, neatsakoties no Eiropas datu suverenitātes un atvērtiem standartiem.',
  'office.compat.colApp': 'Lietotne',
  'office.compat.colRole': 'Biroja funkcija',
  'office.compat.colFormats': 'Saderīgie formāti un standarti',
  'office.compat.docsRole': 'Teksta dokumenti',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Izklājlapas',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentācijas',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF dokumenti',
  'office.compat.pdfFormats': 'PDF (ISO 32000), veidlapas, piezīmes, paraksti, aizklāšana',
  'office.compat.suiteRole': 'E-pasts, datnes, kalendārs un kontakti',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — pāreja no Microsoft 365 un Google Workspace',
  'office.pillars.title': 'Kāpēc izvēlēties Sytue kā Eiropas biroja pakotni',
  'office.pillars.engine.title': 'Pašu Eiropas biroja dzinējs',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos un CertiPDF ir oriģināla programmatūra, ko ES no nulles izstrādāja Sytue Projects, S.L. — nevis pārpakots trešās puses dzinējs.',
  'office.pillars.eu.title': '100 % izvietots Eiropas Savienībā',
  'office.pillars.eu.body':
    'Visi dati paliek Scaleway Eiropas reģionos (Parīzē un Amsterdamā) un mūsu lokālajā zonā Madridē saskaņā ar VDAR, bez apakšapstrādātājiem ārpus EEZ un bez reklāmas profiliem.',
  'office.pillars.native.title': 'Tīmeklis un īstas vietējās lietotnes',
  'office.pillars.native.body':
    'Strādājiet jebkurā pārlūkā vai instalējiet vietējās lietotnes Windows, macOS, Ubuntu un Linux datoriem, kā arī iOS un Android ierīcēm.',
  'office.pillars.migration.title': 'Atbalstīta migrācija un pašu krātuve',
  'office.pillars.migration.body':
    'Pārnesiet e-pastu, datnes, kalendārus un kontaktus no Microsoft 365 vai Google Workspace, vai pievienojiet Google Drive, Microsoft OneDrive, Nextcloud, S3 vai lokālo NAS.',
  'office.faq.title': 'Biežāk uzdotie jautājumi par Sytue Eiropas biroja pakotni',
  'office.faq.q1': 'Kas ietilpst Sytue One Eiropas biroja pakotnē?',
  'office.faq.a1':
    'Sytue One apvieno četrus no nulles veidotus redaktorus — Sytue Docus, Sytue Calcus, Sytue Diapos un Sytue CertiPDF — kopā ar Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms un Sytue ID ar vienu pieslēgšanos.',
  'office.faq.q2':
    'Vai tā ir saderīga ar Microsoft Office (Word, Excel, PowerPoint) un OpenDocument?',
  'office.faq.a2':
    'Jā. Docus, Calcus un Diapos atver, rediģē un eksportē Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) un PDF formātus. CertiPDF tieši atbalsta ISO 32000 PDF.',
  'office.faq.q3': 'Vai šī Eiropas biroja pakotne ir bezmaksas un cik tā maksā?',
  'office.faq.a3':
    'Vienai personai pieejams pastāvīgs bezmaksas plāns ar 5 GB krātuvi bez kartes un laika ierobežojuma. Organizācijām Pro maksā 5 € par lietotāju mēnesī (200 GB, 50 % atlaide izglītībai), bet Enterprise — 25 € (1 TB), bez PVN.',
  'office.faq.q4': 'Ar ko Sytue biroja dzinējs atšķiras no citām Eiropas pakotnēm?',
  'office.faq.a4':
    'Sytue nepārpako un neatvasina trešo pušu biroja dzinējus. Katrs redaktors — Docus, Calcus, Diapos un CertiPDF — un katrs pakalpojums ir oriģināla Eiropas programmatūra uz atvērtiem protokoliem.',
  'office.faq.q5': 'Kur tiek glabāti dokumenti un kā tiek ievērota VDAR?',
  'office.faq.a5':
    'Visa pārvaldītā infrastruktūra darbojas tikai ES: Scaleway reģionos Parīzē (fr-par) un Amsterdamā (nl-ams), kā arī lokālajā zonā Madridē. Dati ir šifrēti pārsūtīšanā (TLS 1.3) un glabāšanā, netiek pārdoti un netiek izmantoti reklāmai vai MI apmācībai.',
  'office.faq.q6': 'Vai tā darbojas gan pārlūkā, gan kā datora lietotne Windows, macOS un Linux?',
  'office.faq.a6':
    'Jā. Visa pakotne darbojas mūsdienu pārlūkos ar rediģēšanu reāllaikā, un tiek piedāvātas arī vietējās instalācijas pakotnes Windows, macOS, Ubuntu/Debian un Linux, kā arī iOS un Android lietotnes.',
  'office.faq.q7': 'Kā organizācija var pāriet no Microsoft 365 vai Google Workspace?',
  'office.faq.a7':
    'Sytue Admin nodrošina e-pasta, datņu, kalendāru un kontaktu migrācijas rīkus no Microsoft 365 vai Google Workspace, un katrs plāns ļauj pievienot arī Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 vai lokālo NAS.',
};
