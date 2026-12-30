/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const is: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Fara í efni',
  'nav.office': 'Skrifstofa',
  'nav.breadcrumb': 'Brauðmolar',
  'nav.products': 'Vörur',
  'nav.sovereignty': 'Fullveldi',
  'nav.standards': 'Opnir staðlar',
  'nav.pricing': 'Verð',
  'footer.office': 'Evrópsk skrifstofa',
  'footer.pricing': 'Verð',
  'home.pricing.title': 'Þrjár áskriftir, allur pakkinn',
  'home.pricing.body':
    'Sömu vörurnar í öllum þremur: það eina sem breytist er geymsluplássið á hvern notanda. Engar skertar útgáfur.',
  'home.pricing.tax': 'án VSK',
  'home.pricing.per': '/Notanda/Mánuð',
  'home.pricing.cta': 'Hafðu samband við sölu',
  'home.pricing.commitment.title': 'Loforð til lífstíðar',
  'home.pricing.commitment.body':
    'Verðið á hvern notanda hækkar um 0,50 € á fjögurra ára fresti og ekkert annað: til lífstíðar. Þú veist það frá fyrsta degi og það breytist ekki.',
  'home.pricing.included.title': 'Ein útgáfa',
  'home.pricing.included.body':
    'Engar áskriftir eftir eiginleikum, engin þrep, engar skertar útgáfur: allur pakkinn er innifalinn í verðinu á hvern notanda, með sömu eiginleikum fyrir alla.',
  'home.pricing.metered.title': 'Hvað er rukkað sérstaklega',
  'home.pricing.metered.body': 'Aukið geymslupláss: eftir notkun eða í einingum.',
  'home.pricing.storage.title': 'Geymsluplássið er sameiginlegt',
  'home.pricing.storage.body':
    'Kvóti hvers og eins bætist við kvóta fyrirtækisins: ónotaður kvóti nýtist restinni af fyrirtækinu. Og kvótann á hvern notanda er hægt að stilla innan fyrirtækisins.',
  'home.pricing.more': 'Verð í smáatriðum, með reiknivél',
  'meta.pricing.title': 'Verð — Sytue One',
  'meta.pricing.description':
    'Þrjár áskriftarleiðir með allri svítunni, verð á hvern notanda á mánuði. Reiknaðu út hvað Sytue One kostar fyrirtækið þitt.',
  'pricing.calc.title': 'Hvað myndi það kosta?',
  'pricing.calc.body': 'Veldu áskriftarleið og hversu margir munu nota hana.',
  'pricing.calc.plan': 'Áskriftarleið',
  'pricing.calc.seats': 'Fjöldi notenda',
  'pricing.calc.seatsHelp': 'Einn notandi fyrir hvern einstakling með eigin aðgang.',
  'pricing.calc.education': 'Menntastofnun',
  'pricing.calc.perUser': 'Á notanda á mánuði',
  'pricing.calc.total': 'Samtals á mánuði',
  'nav.downloads': 'Niðurhal',
  'nav.aria': 'Leiðsögn á vefnum',
  'nav.ariaMobile': 'Leiðsögn í farsíma',
  'nav.home': 'Sytue One — Forsíða',
  'nav.openMenu': 'Opna valmynd',
  'nav.closeMenu': 'Loka valmynd',
  'theme.toLight': 'Skipta yfir í ljóst útlit',
  'theme.toDark': 'Skipta yfir í dökkt útlit',
  'lang.label': 'Tungumál',
  'cta.start': 'Byrja ókeypis',
  'cta.signIn': 'Innskráning',
  'cta.seeSuite': 'Skoða pakkann',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Fullvalda evrópski framleiðnipakkinn',
  'meta.home.description':
    'Sytue One: fullvalda evrópski framleiðnipakkinn. Auðkenni, tölvupóstur, skrár, skjöl, dagatal og spjall, 100% innan ESB og byggt á opnum stöðlum.',
  'home.hero.lead': 'Framleiðni þín,',
  'home.hero.accent': 'fullvalda og evrópsk',
  'home.hero.subtitle':
    'Tölvupóstur, skrár, skjöl, dagatal, spjall og myndsímtöl — sameinað í eitt forrit og hýst að öllu leyti innan ESB.',
  'home.hero.note': 'Ekkert kort nauðsynlegt. Gögn hjá Scaleway (ESB). Aðstoð við flutning.',
  'home.privacy.title': 'Vinnan þín er þín. Friðhelgin þín líka.',
  'home.privacy.body': 'Við seljum ekki gögnin þín né notum þau til að búa til auglýsingasnið.',
  'home.privacy.anonymity':
    'Sytue Analytics verndar friðhelgi þína með samantekinni tölfræði, án rakningarkaka og með dulnefndum auðkennum gesta sem breytast daglega og eru aðskilin fyrir hvert vefsvæði.',
  'home.privacy.account':
    'Til að nota forritapakkann þurfum við reikningsupplýsingar og aðgangsskrár svo við getum veitt þjónustuna og haldið henni öruggri.',
  'home.privacy.link': 'Hvernig við verndum friðhelgi þína',
  'home.stats.aria': 'Evrópsk viðvera',
  'home.stats.regions': 'Svæði innan ESB (fr-par · nl-ams · eigið svæði í Madríd)',
  'home.stats.apps': 'Forrit á bak við eitt auðkenni',
  'home.stats.standards': 'Opnir staðlar: OIDC, JMAP, CalDAV, CardDAV og WebDAV',
  'home.products.title': 'Einn pakki, ein upplifun',
  'home.products.subtitle':
    'Allar vörurnar deila sömu hönnun, auðkenni og umgjörð. Þær líta út og haga sér eins og eitt forrit.',
  'home.integration.title': 'Samþætting eins og pakki á að virka',
  'home.integration.subtitle': 'Ein skráning opnar allt. Sjálfvirk úthlutun (SCIM) úr Sytue ID.',
  'home.integration.sso.title': 'Ein innskráning',
  'home.integration.sso.body': 'Eitt auðkenni (Sytue ID) fyrir allan pakkann. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Sameiginleg umgjörð',
  'home.integration.shell.body':
    'Efsta stika, forritaskipti, leit og sameiginlegar tilkynningar í öllum vörum.',
  'home.integration.cross.title': 'Aðgerðir milli forrita',
  'home.integration.cross.body':
    'Hengdu við úr Drive í Mail, breyttu tölvupósti í viðburð í Calendar og deildu honum í Rooms án þess að rjúfa vinnuna.',
  'home.sovereignty.title': 'Fullveldi í raun',
  'home.sovereignty.body':
    'Þetta er ekki markaðsloforð: þetta er arkitektúrinn. Innviðirnir keyra eingöngu á evrópskum svæðum og allt er byggt á opnum samskiptareglum sem hægt er að endurskoða, án bakdyra.',
  'home.sovereignty.link': 'Af hverju opnir staðlar',
  'home.sovereignty.eu.title': '100% innan ESB',
  'home.sovereignty.eu.body':
    'Allir innviðir innan ESB: Scaleway (fr-par / nl-ams) auk eigin svæðis í Madríd. Engar bandarískar þjónustuveitur fyrir persónuupplýsingar.',
  'home.sovereignty.gdpr.title': 'Samræmi við GDPR',
  'home.sovereignty.gdpr.body':
    'Vinnslusamningur (DPA), skrá yfir vinnslustarfsemi, verklag fyrir beiðnir hinna skráðu og varðveislutími. Dulkóðað í flutningi (TLS 1.3), í geymslu og með valfrjálsri skammtaþolinni enda-til-enda hvelfingu.',
  'home.sovereignty.lockin.title': 'Engin innlæsing',
  'home.sovereignty.lockin.body':
    'Byggt á opnum stöðlum: OIDC, JMAP, CalDAV, CardDAV og WebDAV. Gögnin þín haldast flytjanleg.',
  'home.standards.overline': 'Eigið verk Sytue',
  'home.standards.title': 'Byggt á opnum stöðlum',
  'home.standards.body':
    'Allar vörur Sytue eru eigið verk, skrifaðar í Go og Astro + Preact ofan á opnar samskiptareglur (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Engar vélar frá þriðju aðilum: gögnin þín eru flytjanleg og pakkinn þinn fullvalda.',
  'home.cta.title': 'Taktu aftur stjórn á vinnunni þinni',
  'home.cta.body':
    'Byrjaðu með fyrirtækinu þínu í dag. Aðstoð við flutning frá Google Workspace eða Microsoft 365.',
  'home.cta.primary': 'Stofna fyrirtækið mitt',
  'home.cta.secondary': 'Hafðu samband við sölu',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Kynna sér',
  'product.mail.blurb': 'Einkapóstur frá Evrópu yfir JMAP — án rekjara og án auglýsinga.',
  'product.drive.blurb': 'Skrár og samvinna undir þínu eigin vörumerki.',
  'product.docs.blurb': 'Samvinnuskjöl með stílum, teikningum, tilvísunum og PDF-útflutningi.',
  'product.calendar.blurb': 'CalDAV-dagatal tengt við restina af pakkanum.',
  'product.contacts.blurb': 'CardDAV-tengiliðir, sameiginlegir í öllu fyrirtækinu.',
  'product.notes.blurb':
    'Glósubækur, dagbók, verkefni og pennateikning — dulkóðað án nettengingar.',
  'product.photos.blurb': 'Myndasafn og óeyðandi myndvinnsla með lögum og vektorum.',
  'product.rooms.blurb': 'Dulkóðaðar rásir, skilaboð og myndsímtöl teymisins á einum stað.',
  'product.cast.blurb':
    'Myndbönd eftir pöntun og bein útsending: hlaða upp, senda út og deila, í ESB.',
  'product.pages.blurb':
    'Vefsíður og netverslanir fyrir fyrirtækið þitt, hannaðar eftir þínu höfði og birtar í ESB.',
  'product.bases.blurb': 'Gagnvirkar skýrslur, ytri gögn og sameiginlegar töflur, í ESB.',
  'product.cloud.blurb': 'Vettvangur fyrir útgáfu og gögn í umsjón, innan ESB.',
  'product.id.blurb': 'Eitt auðkenni (SSO + MFA) með Sytue ID.',
  'product.one.blurb': 'Forsíða pakkans: forrit, flýtiaðgerðir, nýleg virkni og tilkynningar.',
  'product.sheets.blurb': 'Töflureiknar með formúlum, ytri gögnum og gröfum, sem margir vinna í.',
  'product.slides.blurb': 'Kynningar með þínu vörumerki, þemum og kynnisyfirliti.',
  'product.pdf.blurb':
    'Lestu, skrifaðu athugasemdir, undirritaðu og raðaðu PDF-skjölum án þess að þau fari frá Evrópu.',
  'product.console.blurb': 'Stjórnun fyrirtækisins: fólk, aðgangur, regluvarsla og endurskoðun.',
  'product.erp.blurb':
    'Tuttugu og fjórar einingar og tvíhliða bókhald sem gagnagrunnurinn leyfir ekki að fari úr jafnvægi.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Allur pakkinn',
  'productPage.features': 'Allt sem {name} gerir',
  'productPage.featuresPlanned': 'Hvað {name} mun gera',
  'productPage.builtOn': 'Byggt á {standard}',
  'productPage.fromScratch':
    'Ritillinn í Docus, Calcus, Diapos og CertiPDF er skrifaður frá grunni: eigin vél Sytue, ekki samþætting frá þriðja aðila.',
  'productPage.shot': 'Aðalskjár {name}, nákvæmlega eins og hann birtist við innskráningu.',
  'productPage.shotFeatures': '{name} í notkun, með eiginleikana á skjánum.',
  'productPage.open': 'Opna {name}',
  'productPage.enDesarrollo': 'Þessi vara er í þróun: hún er ekki tiltæk enn.',
  'productPage.included':
    'Innifalið í Sytue One: eitt auðkenni (Sytue ID) og ein skráning veita aðgang að öllum vörum. Gögn 100% innan ESB (Scaleway) og flytjanleg með opnum stöðlum.',
  'product.mail.tagline': 'Einkapóstur frá Evrópu, án rekjara og án auglýsinga.',
  'product.mail.standard': 'JMAP (opinn staðall)',
  'product.mail.p1': 'Hraðvirkt innhólf með þráðum, merkjum, síum, frestun og vistuðum leitum.',
  'product.mail.p2': 'Tengdu ytri reikninga (Gmail, Outlook, Yahoo, iCloud, IMAP og POP3).',
  'product.mail.p3':
    'Valfrjáls skammtaþolin dulkóðuð hvelfing, viðhengi úr Drive og tenglar í Calendar.',
  'product.mail.p4':
    'Dulkóðað í flutningi (TLS 1.3). Innviðir Sytue eru innan ESB. Staðsetning ytri þjónustu fer eftir þjónustuveitanda hennar.',
  'product.drive.tagline': 'Skrárnar þínar og samvinna undir vörumerki fyrirtækisins.',
  'product.drive.standard': 'WebDAV (opinn staðall)',
  'product.drive.p1':
    'Hladdu upp, skipuleggðu og deildu með stýrðum tenglum (heimildir og gildistími).',
  'product.drive.p2': 'Skammtaþolin dulkóðuð hvelfing á biðlara, opnuð með Sytue ID.',
  'product.drive.p3':
    'Tengdu ytri geymslu: Google Drive, OneDrive, S3, WebDAV eða NAS-drifið þitt.',
  'product.drive.p4':
    'Geymsla byggð á S3 á evrópskum svæðum, með innbyggðum skoðurum og PDF-verkfærum.',
  'product.docs.tagline': 'Skjöl með samvinnu í rauntíma, fullum umbrotsverkfærum og opnum sniðum.',
  'product.docs.standard': 'ODF/OOXML-snið og samtímis ritvinnsla í rauntíma',
  'product.docs.p1':
    'Skrifaðu með öðrum: viðvera í beinni, athugasemdaþræðir og breytingaskráning.',
  'product.docs.p2': 'Eigin stílar, kaflaskiptar síður, jöfnur, teikningar og tilvísanir.',
  'product.docs.p3': 'Sniðmát fyrirtækisins, vörumerkjaþemu og aðgengilegur PDF/UA-1-útflutningur.',
  'product.docs.p4': 'Opnaðu Word- og OpenDocument-skrár; allt vistast í evrópska Drive-inu þínu.',
  'product.calendar.tagline': 'Dagatalið þitt, tengt við restina af pakkanum.',
  'product.calendar.standard': 'CalDAV (opinn staðall)',
  'product.calendar.p1':
    'Dags-, margra daga, viku-, mánaðar- og dagskráryfirlit með öðru tímabelti.',
  'product.calendar.p2':
    'Endurteknir viðburðir, árekstraviðvaranir, deildur laus tími og kerfisáminningar.',
  'product.calendar.p3': 'Búðu til viðburði beint úr tölvupósti í Mail eða úr glósu.',
  'product.calendar.p4': 'Virkar með hvaða CalDAV-biðlara sem er.',
  'product.contacts.tagline': 'Tengiliðir fyrirtækisins, sameiginlegir og flytjanlegir.',
  'product.contacts.standard': 'CardDAV (opinn staðall)',
  'product.contacts.p1': 'Sameiginleg nafnaskrá fyrir fyrirtækið þitt, með nýlegum samskiptum.',
  'product.contacts.p2': 'Innflutningur og útflutningur í vCard og CSV.',
  'product.contacts.p3':
    'Sameinaðu tvítekningar án þess að tapa gögnum og finndu ófullgerð spjöld.',
  'product.contacts.p4': 'Virkar með hvaða CardDAV-biðlara sem er.',
  'product.notes.tagline': 'Allt sem þú vilt geyma, á einum stað og í þínum höndum.',
  'product.notes.standard': 'Eigið líkan á opnum stöðlum (eigið REST-API)',
  'product.notes.p1':
    'Hreiðraðar glósubækur, dagbók, sameinuð verkefni og frjálst, dálka- eða listayfirlit.',
  'product.notes.p2':
    'Blokkaritill, pennateikning og tenglar í Drive, Docus, Calendar, Rooms og aðrar glósur.',
  'product.notes.p3': 'Enda-til-enda dulkóðun: lykillinn þinn fer aldrei út úr tækinu þínu.',
  'product.notes.p4': 'Skráning án nettengingar og full stjórn á því hvað fer í leit pakkans.',
  'product.rooms.tagline': 'Rásir, skilaboð og myndsímtöl teymisins, sameinuð.',
  'product.rooms.standard': 'Enda-til-enda dulkóðuð skilaboð (Matrix) og WebRTC-símtöl (LiveKit)',
  'product.rooms.p1': 'Enda-til-enda dulkóðaðar rásir, einkaskilaboð og spjall milli fyrirtækja.',
  'product.rooms.p2': 'Myndsímtöl og raddskilaboð innbyggð í hverja rás.',
  'product.rooms.p3': 'Tilvísanir, áminningar, vistuð svör og sameinaðar tilkynningar í pakkanum.',
  'product.rooms.p4':
    'Leitanlegur ferill, lestur án nettengingar og samþætting við Drive í Sytue One.',
  'product.cloud.p4': 'Eigin lén með sjálfvirku TLS.',
  'product.cloud.p3': 'S3-geymsla og föll í umsjón.',
  'product.cloud.p2': 'Postgres-gagnagrunnur með sjálfvirku REST-API.',
  'product.cloud.p1': 'Forskoðun fyrir hverja PR og tafarlaus afturköllun.',
  'product.cloud.standard': 'PaaS byggt fyrir Kubernetes',
  'product.cloud.tagline': 'Kóðinn þinn í loftinu og gögnin þín í umsjón, innan Evrópusambandsins.',
  'product.id.tagline': 'Eitt auðkenni fyrir allan pakkann. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (opinn staðall)',
  'product.id.p1': 'Ein innskráning í allar vörur — opnar einnig dulkóðuðu hvelfinguna.',
  'product.id.p2': 'Aðgangslyklar (WebAuthn), TOTP-MFA og staðfest farsímainnskráning.',
  'product.id.p3': 'Sjálfvirk úthlutun (SCIM) og SAML-samband úr notendaskránni þinni.',
  'product.id.p4':
    'Prófíll, setur, gagnaútflutningur í sjálfsafgreiðslu og stjórn reiknings á einum stað.',
  'product.one.tagline': 'Allt Sytue One í einum smelli, um sömu dyr.',
  'product.one.standard': 'Ein innskráning (Sytue ID) fyrir allan pakkann',
  'product.one.p1':
    'Sérsníðanlegt ræsiforrit með forritunum þínum, ólesnum merkjum og tengdum verkfærum.',
  'product.one.p2': 'Leit í öllum pakkanum og skipanaspjald (⌘K) með síum og reiknivél.',
  'product.one.p3':
    'Fundir dagsins með tenglum, ólesinn póstur, heimsklukkur, geymslumælir og nýleg verk.',
  'product.one.p4':
    'Innbyggð forrit fyrir tölvu og farsíma sem virka líka án nettengingar og án reiknings.',
  'product.sheets.tagline': 'Tölur sem skipta máli, í töflu sem vinnur með þér.',
  'product.sheets.standard': 'ODF/OOXML-snið og samtímis ritvinnsla í rauntíma',
  'product.sheets.p1': 'Yfir 850 formúlur, Heitastjórnun, flýtigreining og endurskoðun formúla.',
  'product.sheets.p2':
    'Sæktu og umbreyttu ytri gögnum úr SQL-gagnagrunnum, API og Sytue Dashboards.',
  'product.sheets.p3': 'Ítarlegar snúningstöflur, tímalínur, sneiðar og yfir 15 gerðir grafa.',
  'product.sheets.p4': 'Útflutningur í ODS, XLSX og PDF; opnaðu Excel-skrár.',
  'product.slides.tagline': 'Segðu söguna; glæran fylgir með.',
  'product.slides.standard': 'ODF/OOXML-snið og samtímis ritvinnsla í rauntíma',
  'product.slides.p1': 'Eigin þemu, uppsetningar og glærugrunnar með vörumerki fyrirtækisins.',
  'product.slides.p2': 'Kynnisyfirlit með glósum, leysibendi, beinum penna og útsendingu í Cast.',
  'product.slides.p3': '62 form, samruni vektora, áhrif, gröf, SmartArt og jöfnur.',
  'product.slides.p4': 'Útflutningur í ODP, PPTX og PDF; opnaðu PowerPoint-skrár.',
  'product.pdf.tagline': 'PDF frá upphafi til enda, í vafranum þínum og innbyggðu forritunum.',
  'product.pdf.standard':
    'PDF (ISO 32000) með stöðluðum athugasemdum, eyðublöðum og eIDAS-undirskriftum',
  'product.pdf.p1':
    'Lestu þægilega, auðkenndu, skráðu athugasemdir, teiknaðu, mældu og berðu saman.',
  'product.pdf.p2':
    'Undirritaðu með skilríki þínu, biddu um ytri undirskriftir og sannreyndu afturköllun.',
  'product.pdf.p3':
    'Sjónræn síðuskipulagning: sameina, skipta, flétta, bæklingur, skera og vatnsmerki.',
  'product.pdf.p4':
    'Eyðublöð, varanleg yfirstrikun, OCR, lykilorð og fullur stuðningur við hvelfinguna.',
  'product.console.tagline': 'Stjórnaðu pakkanum án þess að yfirgefa einn skjá.',
  'product.console.standard': 'SCIM, SAML og OpenID Connect (opnir staðlar)',
  'product.console.p1':
    'Fólk, fastir og breytilegir hópar, hlutverk og ERP-heimildir eftir einingum.',
  'product.console.p2': 'SSO með þjónustuveitunni þinni, SCIM-úthlutun og reglur um ytri aðgang.',
  'product.console.p3':
    'Reglur um skilyrtan aðgang, traust tæki og forréttindaaðgangur með samþykki.',
  'product.console.p4':
    'GDPR-persónuverndarskrár, lagaleg varðveisla og endurskoðunarskrá í SIEM-kerfið þitt.',
  'product.erp.tagline': 'Allt ERP-kerfið, með líkanaskrána sem gagnaskrá.',
  'product.erp.standard': 'Tvíhliða bókhald, JSON-líkanaskrá og eitt REST-API',
  'product.erp.p1':
    'Tuttugu og fjórar einingar og þrjátíu og sex líkön: tengiliðir, sala, innkaup, birgðir, framleiðsla, reikningagerð, bókhald, verkefni og mannauður.',
  'product.erp.p2':
    'VERI*FACTU-keðjun, rafrænir Facturae- og UBL-reikningar, Norma 43-bankamillifærslur og innbyggt afgreiðslukerfi (POS).',
  'product.erp.p3':
    'Upphæðir eru geymdar í heilum sentum, aldrei sem fleytitölur, og gagnagrunnurinn tryggir jafnvægið.',
  'product.erp.p4':
    'Bókaðar færslur eru ósnertanlegar: þær eru leiðréttar með nýrri færslu, og það skilur höfuðbók frá töflureikni.',
  'product.one.f1':
    'Sérsníðanlegt ræsiforrit með öllum forritum pakkans (raða, fela, ólesin merki) og verkfærum þriðju aðila sem fyrirtækið tengir.',
  'product.one.f2':
    'Flýtiaðgerðir: skrifa tölvupóst, nýtt skjal, hlaða upp í Drive, búa til viðburð, tengilið, glósu eða rás.',
  'product.one.f3':
    'Forsíða með fundartenglum, niðurtalningu, morgundeginum og vikunni, ólesnum pósti, heimsklukkum og geymslunotkun.',
  'product.one.f4':
    'Almenn leit og skipanaspjald (⌘K / Ctrl+K) með forrita- og dagsetningarsíum, nýlegum leitum, gáttarskipunum og innbyggðri reiknivél.',
  'product.one.f5':
    'Nýleg virkni í öllum pakkanum með festingu og fjarlægingu, ásamt leit og síun í Virkni.',
  'product.one.f6':
    'Sameiginleg tilkynningamiðstöð fyrir öll fyrirtæki þín, með leit, hóptengingu tvítekninga, fjöldalesningu og sérsniðinni stöðu með gildistíma.',
  'product.one.f7':
    'Sjálfsafgreiðsluleiðsögnin „Komdu með gögnin þín“ til að flytja inn póst, skrár, dagatal og tengiliði frá Google Workspace eða Microsoft 365.',
  'product.one.f8':
    'Ein innskráning opnar skammtaþolnu dulkóðuðu hvelfinguna í Drive, Mail, Photos, Notepads og Rooms.',
  'product.one.f9':
    'Tengdu tækin þín: prófíll fyrir iPhone og Mac, Android og borðtölvu, í tveimur skrefum.',
  'product.one.f10':
    'Innbyggð forrit fyrir tölvu og farsíma með gagnvirkum kerfisgræjum, sjálfvirkum uppfærslum og fullri notkun án nettengingar og reiknings.',
  'product.one.f11': 'Móttökuaðstoð sem gerir fyrirtækið tilbúið án handbóka.',
  'product.mail.f1':
    'Samtalsþræðir með lestri, svari, áframsendingu sem viðhengi, leit innan þráðar og prentun alls þráðarins.',
  'product.mail.f2':
    'Möppur, litamerki, mikilvæg VIP-netföng, vistaðar og nýlegar leitir og leitarvirkjar (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Sjálfvirkar reglur við móttöku eða á núverandi póst, frestun, þöggun þráða, festing samtala og eftirfylgniáminningar.',
  'product.mail.f4':
    'Tímasett sending (einnig senda strax), „Afturkalla sendingu“, senda og skjalavista og biðröð án nettengingar.',
  'product.mail.f5':
    'Margar undirskriftir, vistuð svarsniðmát, aukanetföng og sjálfvirkt sumarleyfissvar.',
  'product.mail.f6': 'Sameiginleg og framseld pósthólf með heimildum til að lesa og senda.',
  'product.mail.f7':
    'Ríkulegur textaritill með viðhengjum úr Drive án tvítekningar skráa, smækkun mynda, draga-og-sleppa og viðvörun vegna ytri netfanga.',
  'product.mail.f8':
    'Ytra efni lokað sjálfgefið, rekjarateljari, viðvaranir vegna villandi tengla og afskráning af póstlistum í einum smelli.',
  'product.mail.f9':
    'Sannvottun uppruna (SPF, DKIM, DMARC) og undirritaður póstur (PGP og S/MIME) yfirfarin og merkt; hráir hausar og upprunaleg .eml-sýn.',
  'product.mail.f10':
    'Valfrjálst pósthólf í skammtaþolnu dulkóðuðu hvelfingunni með öllum leitarvirkjum, reglum og samþættingu við Drive.',
  'product.mail.f11':
    'Ytri reikningar inni í Mail: tengdu Gmail, Outlook, Yahoo, iCloud, IMAP og POP3 við hlið Sytue-pósthólfsins þíns.',
  'product.mail.f12':
    'Aðgangur líka úr Thunderbird, Outlook, Apple Mail eða símanum, með forritalykilorðum.',
  'product.mail.f13':
    'Forskoðun viðhengja beint í pósti, niðurhal allra viðhengja sem ZIP og afritun staðfestingarkóða í einum smelli.',
  'product.mail.f14':
    'Netfangakubbar með Contacts í einum smelli, sjálfvirkur BCC fyrir mörg netföng og viðvörun ef þú nefnir „viðhengi“ án þess að hengja við.',
  'product.mail.f15':
    'Regla á innhólfinu: hreinsaðu allan póst frá sama netfangi, sjáðu hvað tekur mest pláss og færðu eða sæktu í bunka.',
  'product.mail.f16':
    'Reglur beint úr opnum pósti, tæmdu ruslið í einu lagi, þétt listayfirlit og flýtilyklar með „?“.',
  'product.drive.f1':
    'Mitt drif, teymisdrif, deilt með mér, festar möppur, nýlegt, eftirlæti og leitanlegt rusl með fjöldaendurheimt.',
  'product.drive.f2':
    'Dragðu eða límdu til að hlaða upp, árekstraviðvaranir, hætta við upphleðslur, afturkalla færslu/endurnefningu og fjöldaaðgerðir.',
  'product.drive.f3':
    'Deilitenglar á tveimur stigum (skoða eða breyta), lykilorð og gildistími, auk næmismerkja sem hindra opinbera tengla þar sem þeir eiga ekki við.',
  'product.drive.f4': 'Útgáfuferill með endurheimt og samanburði útgáfna hlið við hlið.',
  'product.drive.f5':
    'Innbyggðir skoðarar án niðurhals: myndir með aðdrætti, snúningi og skyggnusýningu, sniðið Markdown, CSV-töflur, PDF og ZIP-forskoðun/afþjöppun.',
  'product.drive.f6':
    'Búðu til og breyttu einföldum textaskrám á staðnum, eða opnaðu skrifstofuskjöl í Docus, Calcus, Diapos og CertiPDF.',
  'product.drive.f7':
    'Raðaðu PDF-síðum beint úr Drive: velja, endurraða, eyða, snúa, tölusetja, vatnsmerki, hausar og fætur.',
  'product.drive.f8':
    'Skammtaþolin dulkóðuð hvelfing á biðlara (age-MLKEM768-X25519), opnuð einu sinni með Sytue ID og sameiginleg í öllum pakkanum.',
  'product.drive.f9':
    'Tengdu þína eigin geymslu: Google Drive, Microsoft OneDrive, S3-fötur, WebDAV eða staðbundið NAS um Sytue-göng.',
  'product.drive.f10':
    'Geymsluverkfæri: sía eftir skráargerð, möppustærðir, tvítekningaleit, hvað tekur mest pláss og útflutningur möppulista í CSV.',
  'product.drive.f11':
    'Deildu á rás í Rooms, hengdu við í Mail án þess að afrita skrána eða afritaðu myndband beint í Sytue Cast.',
  'product.drive.f12':
    'WebDAV-aðgangur og innbyggt borðtölvuforrit samþætt skráastjóra stýrikerfisins.',
  'product.drive.f13': 'S3-geymsla á evrópskum svæðum, með kvótann þinn alltaf sýnilegan.',
  'product.drive.f14': 'Biðröð án nettengingar í innbyggða forritinu og leit um allan pakkann.',
  'product.docs.f1':
    'Samtímis ritvinnsla í rauntíma með viðveru, Virknispjaldi og beinum radd- og myndsímtölum úr skjalinu.',
  'product.docs.f2':
    'Borði með flipum: Heim, Setja inn, Útlit, Tilvísanir, Póstsendingar og Yfirferð.',
  'product.docs.f3':
    'Eigin efnisgreina- og stafastílar, hástafir í lágstafastærð, stafabil, rammar og skygging, undirstrikunarstílar, tvöföld yfirstrikun og textaáhrif.',
  'product.docs.f4':
    'Fullt síðuumbrot: kaflaskiptar síður með eigin stærðum og spássíum, hausar og fætur fyrir fyrstu/sléttar síður, forsíður, upphafsstafir, línunúmer, orðskipting og ósýnileg merki (¶).',
  'product.docs.f5':
    'Vektorteikniritill, 62 Office-form (28 með gulum stillihandföngum og litbrigðafyllingu), SmartArt, gröf, textareitir með textahring og birtustig/birtuskil/endurlitun mynda.',
  'product.docs.f6':
    'Töflur með 24 stíla galleríi, röðun, umbreyting texta í töflu og öfugt, auk innfelldra Power BI-skýrslna.',
  'product.docs.f7':
    'Jöfnuritill, bókamerki, innri tenglar, samanfellanlegt efnisyfirlit, skrár yfir efni, myndir og töflur, neðanmálsgreinar og tilvitnanir í MLA, Chicago, ISO 690 og IEEE.',
  'product.docs.f8': 'Póstsendingar: gagnasamruni fyrir bréf, umslög og merkimiða.',
  'product.docs.f9':
    'Athugasemdaþræðir, breytingaskráning, samanburður útgáfna hlið við hlið og kaflar varðir fyrir einstaklinga.',
  'product.docs.f10':
    'Rit- og aðgengisverkfæri: regex-leit og skipti, sjálfvirk leiðrétting, orðamarkmið, læsileikamat, einbeitingarhamur, upplestur og aðgengiskönnun.',
  'product.docs.f11':
    'Sniðmát fyrirtækis með útgáfustjórnun, endurnýtanlegar blokkir, vörumerkjaþemu uppfærð í einum smelli og opinberir tenglar með lykilorði og gildistíma.',
  'product.docs.f12':
    'Valfrjáls gervigreindaraðstoð til að endurskrifa, þýða eða draga saman, aðeins ef fyrirtækið þitt virkjar hana.',
  'product.docs.f13':
    'Útflutningur í ODT, DOCX, aðgengilegt PDF/UA-1, HTML og Markdown; opnaðu Word- og OpenDocument-skrár úr Drive.',
  'product.docs.f14': 'Hausar, fætur, sérsniðin síðutölusetning, tákn og vatnsmerki.',
  'product.docs.f15': 'Sjálfvirk vistun í evrópska Drive-ið þitt, með fullum útgáfuferli.',
  'product.sheets.f1':
    'Yfir 850 formúlur með samhengishjálp, tafarlausri endurútreikningu og Heitastjórnun (fyrir vinnubók eða blað).',
  'product.sheets.f2':
    'Endurskoðun formúla: sýna formúlur, rekja forsendur og háða reiti, skref-fyrir-skref mat, eftirlitsgluggi, skiptar rúður og Fara í sérstakt.',
  'product.sheets.f3':
    'Snið: reitastílar, skilyrt snið (meðaltöl, dagsetningar, tákn, súlur), tvöföld og bókhaldsundirstrikun, textasnúningur, minnka til að passa og svæðisbundin talnasnið.',
  'product.sheets.f4':
    'Gagnaverkfæri: flýtigreining (Ctrl+Q), flýtiútfylling eftir dæmum, raðútfylling, spáblað, sameina svið, dálkatölfræði, gátreitir og gagnasannprófun.',
  'product.sheets.f5':
    'Persónulegar nefndar síusýnir, ítarleg skilyrðissía, fjöldálkaröðun og röðun/síun eftir lit eða tákni.',
  'product.sheets.f6':
    'Gröf og myndefni: foss, stuðlarit, Pareto, trekt, kassarit, trjákort, sólskífa, bólu-, hlutabréfa- og snúningsgröf, smágröf, leitnilínur, skekkjustikur og aukaásar.',
  'product.sheets.f7':
    'Snúningstöflur með reiknuðum reitum og atriðum, hópun, mismuni, röðun, tímalínum, sneiðum og köfun í smáatriði.',
  'product.sheets.f8':
    'Ytri gögn: sæktu, umbreyttu skref fyrir skref og uppfærðu gögn úr PostgreSQL, MySQL, MariaDB, SQL Server, REST API og Sytue Dashboards.',
  'product.sheets.f9':
    'Lausnari (Solver) til að finna gildið sem uppfyllir markmið, auk notendaskrifta og fjölva.',
  'product.sheets.f10':
    'Form og myndir á blaðinu: 62 Office-form með gulum handföngum, litbrigði, speglun, ljómi, skábrún og myndstillingar.',
  'product.sheets.f11':
    'Varin blöð með breytanlegum svæðum fyrir hvert og eitt, athugasemdir festar við reiti og samvinna í rauntíma með viðveru.',
  'product.sheets.f12':
    'Prentuppsetning: prentsvæði, endurteknar titillínur og -dálkar, spássíur, pappírsstærð og kvörðun á síður.',
  'product.sheets.f13':
    'Leit í allri vinnubókinni, auðkenning virkrar línu og dálks og fela/sýna blöð.',
  'product.sheets.f14': 'Útflutningur í ODS, XLSX og PDF; opnaðu Excel- og Calc-skrár úr Drive.',
  'product.slides.f1':
    'Eigin þemu og litapallettur með vörumerki fyrirtækisins, sérsniðnar glæruuppsetningar, breyting á glærugrunni og birtuskilaviðvaranir.',
  'product.slides.f2':
    '62 Office-form með gulum handföngum, samruni forma og fríhendisteikning, litbrigði, SmartArt, gröf, tengilínur og jöfnur.',
  'product.slides.f3':
    'Sjónræn áhrif á form, myndir og texta: ytri og innri skuggar, ljómi, mjúkar brúnir, speglun, skábrún, textaáhrif, skurður/skipti á myndum og birtustig/birtuskil/endurlitun.',
  'product.slides.f4':
    '24 stíla töflugallerí, nefndir kaflar á glæruborða, efnisyfirlitsýn og endurnýting glærna úr öðrum kynningum með köflum og athugasemdum.',
  'product.slides.f5':
    'Innfelld myndbönd og hljóð með klippingu í forritinu, fjöltyngdum WebVTT-textum og raddlestri á hverja glæru.',
  'product.slides.f6':
    'Sýndu á öllum skjánum með kynnisyfirliti, tímahléi, leysibendi (L), beinum penna og strokleðri (D/E) og glæruneti (G).',
  'product.slides.f7':
    'Sérsniðnar skyggnusýningar, æfing tímasetninga, hreyfingar og skiptingar (þurrka, hylja, afhjúpa, kljúfa, kassi) með lengd og töf.',
  'product.slides.f8':
    'Kynntu í beinni yfir Sytue Cast, tímasettu útsendinguna og samstilltu virku glæruna.',
  'product.slides.f9':
    'Samvinna í rauntíma með viðveru, athugasemdum festum við glærur, afturköllun/endurgerð fyrir alla kynninguna og símtölum beint úr kynningunni.',
  'product.slides.f10':
    'Verndaðu glærur, hluti eða glærugrunninn gegn breytingum, með eða án lykilorðs.',
  'product.slides.f11':
    'Aðgengiskönnun fyrir glærur og grunn, leita og skipta í kynnisglósum og prentun glærublaða eða glósusíðna.',
  'product.slides.f12':
    'Útflutningur í ODP, PPTX og PDF; opnaðu PowerPoint- og Impress-skrár úr Drive.',
  'product.slides.f13': 'Sjálfvirk vistun með fullum útgáfuferli.',
  'product.pdf.f1':
    'Hraður skoðari með efnisyfirliti, smámyndum, auðkenndri leit, aftur á fyrri stað, halda áfram þar sem frá var horfið, dökkum og sepíapappír, sjálfvirku skruni og kynningarham.',
  'product.pdf.f2':
    'Athugasemdir: auðkenna, undirstrika, strika yfir, athugasemdaþræðir, fríhendisteikning, form, örvar, eigin stimplar og stýringar á línu, fyllingu og gagnsæi.',
  'product.pdf.f3':
    'Textareitir, fjarlægðar- og flatarmálsmælingar, svæðisskjáskot og útdráttur mynda.',
  'product.pdf.f4': 'Eyðublöð: fylltu út fyrirliggjandi reiti eða búðu til og breyttu þínum eigin.',
  'product.pdf.f5':
    'Stafrænar undirskriftir: undirritaðu með kerfisskilríki þínu (þar á meðal fullgilt innsigli) og biddu um undirskriftir innan eða utan fyrirtækisins.',
  'product.pdf.f6':
    'Sannprófunarspjald undirskrifta með valfrjálsri OCSP/CRL-afturköllunarkönnun og stuðningi við traustlista ESB.',
  'product.pdf.f7':
    'Varanleg yfirstrikun: það sem þú merkir hverfur úr skránni sjálfri, ekki bara úr sýninni.',
  'product.pdf.f8':
    'Sjónræn síðuskipulagning: sameina, skipta í skrár, taka út, eyða, endurraða, snúa, flétta, kljúfa opnur, margar síður á blað og bæklingaumbrot.',
  'product.pdf.f9':
    'Sjónrænn skurður eða sjálfvirk fjarlæging hvítra spássía, síðutölusetning (einnig Bates), hausar, fætur, vatnsmerki, bakgrunnar og breytanleg lýsigögn.',
  'product.pdf.f10':
    'Samanburður tveggja PDF-skjala hlið við hlið og valin prentun tiltekinna síðna.',
  'product.pdf.f11':
    'OCR-textalag til að gera skönnuð PDF leitanleg (þegar fyrirtækið þitt virkjar Sytue AI).',
  'product.pdf.f12': 'Lykilorðsvarin skjöl og fínkornaðar heimildir.',
  'product.pdf.f13': 'Upplestur með raddstýringu og afturköllun nýlegra breytinga.',
  'product.pdf.f14':
    'Fullur stuðningur í tækinu fyrir PDF í dulkóðuðu Drive-hvelfingunni þinni: vernda, strika út, undirrita, bera saman og votta án þess að fara úr tækinu.',
  'product.calendar.f1':
    'Mánaðar-, viku-, sérsniðið 2–6 daga, dags- og dagskráryfirlit með viðburðapunktum í smámánaðaryfirliti, „Í dag“, 12/24 klst., fyrsta degi viku og sjálfvirkri uppfærslu.',
  'product.calendar.f2': 'Annað tímabelti sýnt við hlið aðaldagskrárinnar þinnar.',
  'product.calendar.f3':
    'Sveigjanleg endurtekning (daglega, vikulega, mánaðarlega á N fresti eða eftir staðsetningu í mánuði); breyttu aðeins þessum, þessum og næstu, eða öllum.',
  'product.calendar.f4':
    'Áminningar á viðburð með frestun, beinn „Taka þátt í fundi“-hnappur og kerfistilkynningar sem hringja þótt forritið sé lokað (einnig í sameiginlegum dagatölum).',
  'product.calendar.f5':
    'Boð með svörum (mæti, kannski, nei), líma mörg netföng með sjálfvirkri útfyllingu úr Contacts og fela hafnaða viðburði.',
  'product.calendar.f6':
    '„Finna lausan tíma“ meðal þátttakenda, laus/upptekin staða, árekstraviðvaranir og deilanlegur laus tími.',
  'product.calendar.f7': 'Bókanleg herbergi og úrræði með lausri stöðu í rauntíma.',
  'product.calendar.f8':
    'Sameiginleg dagatöl með heimildum, dagatalahópar, sjálfgefið dagatal og dagatöl sem deilt er með þér.',
  'product.calendar.f9':
    'Áskrift að ytri dagatölum (ICS), innflutningur .ics-skráa, mörg litakóðuð dagatöl og litur á staka viðburði.',
  'product.calendar.f10':
    'Viðburðasniðmát, flýtiskráning, forstilltar lengdir, smellanlegir tenglar og gerð viðburða beint úr Mail eða Notepads.',
  'product.calendar.f11':
    'Tvöfaldaðu viðburð eða afritaðu á annan dag eða dagatal og flyttu hann út sem .ics eða í kerfisdagatalið þitt.',
  'product.calendar.f12': 'Prentaðu dagskrána þína eða vistaðu hana sem PDF.',
  'product.calendar.f13':
    'Virkar með hvaða CalDAV-biðlara sem er: Apple Calendar, Thunderbird og fleirum.',
  'product.calendar.f14':
    'Biðröð án nettengingar og innbyggðar dagatalsgræjur á tölvu og í farsíma.',
  'product.contacts.f1':
    'Nafnaskrár, þar á meðal sameiginleg skrá fyrirtækisins og flokkun eftir fyrirtæki.',
  'product.contacts.f2':
    'Fullt spjald: símanúmer, netföng, heimilisföng, fyrirtæki, afmæli, tímamót, dagsettar flýtiglósur, tengsl og mynd.',
  'product.contacts.f3':
    'Spjald nýlegra samskipta með nýjustu tölvupóstum og Calendar-viðburðum með viðkomandi, auk samstarfsfólks úr sama fyrirtæki.',
  'product.contacts.f4':
    'Merki (búin til á staðnum við merkingu), eftirlæti og nýlega skoðaðir tengiliðir.',
  'product.contacts.f5':
    'Greining og sameining tvítekninga án gagnataps, viðvörun við stofnun ef nafn er þegar til og sía fyrir ófullgerð spjöld.',
  'product.contacts.f6':
    'Innflutningur og útflutningur í vCard og CSV; tvöfalda, afrita spjald eða tengil, deila með tölvupósti eða flytja út stakan tengilið.',
  'product.contacts.f7':
    'Fjöldaaðgerðir: afrita netföng, skoða símanúmer eða bóka fund fyrir valda, auk rusls með fullri endurheimt.',
  'product.contacts.f8':
    'Tafarlaus leit með virkjum, röðun eftir eftirnafni og sjálfvirk útfylling við skrif í Mail og Calendar.',
  'product.contacts.f9': 'Virkar með hvaða CardDAV-biðlara sem er.',
  'product.contacts.f10':
    'Næstu afmæli og tímamót úr nafnaskránni þinni, bætt í Calendar með einum smelli.',
  'product.contacts.f11':
    'Byrjaðu fund, sendu SMS eða afritaðu netfang án þess að yfirgefa spjaldið.',
  'product.contacts.f12': 'Smellanleg tengsl sem opna tengda spjaldið beint.',
  'product.contacts.f13':
    'Tiltækt án nettengingar á tölvu og í farsíma, með valfrjálsri samstillingu við Sytue.',
  'product.notes.f1':
    'Hreiðraðar glósubækur með tákni, lit, eftirlæti og skjalasafni; fjögur yfirlit: frjáls strigi, dálkar, listi og merkjatafla.',
  'product.notes.f2':
    'Dagbók með dags-, viku- og mánaðaryfirliti, „Á þessum degi“ frá fyrri árum, innbyggðri dagskrá úr Calendar og flýtiskráningu.',
  'product.notes.f3':
    'Sameinuð Verkefnasýn yfir allar glósubækur (ólokin, lokin, hætt við, frestun, yfirfærsla með undirverkefnum) og endurteknar áminningar þótt forritið sé lokað.',
  'product.notes.f4':
    'Ríkulegur blokkaritill með „/“- og „+“-valmyndum: ábendingar, samanfellanlegir kaflar, stöðumerki, ákvarðanir, dagsetningar, dálkar, litakóðaður kóði, myndir og skrár.',
  'product.notes.f5':
    'Fríhendisteikning í hvaða glósu sem er með Apple Pencil, S Pen og öðrum pennum (þrýstingur, strokleður og tvísmellur), vistuð sem PNG með breytanlegum strokum.',
  'product.notes.f6':
    'Tólf glósutegundir: texti, verkefni, tenglar, litur, mynd og lifandi tilvísanir í Drive, Docus, Calendar, Rooms og aðrar glósur.',
  'product.notes.f7':
    'Wiki-tenglar með „[[“, „@“-tilvísanir, baktenglar, innbyggt Markdown, „=“-flýtireikningur, tjáknvalmynd („:“) og handföng til að færa eða breyta blokkum.',
  'product.notes.f8':
    'Raðanlegar töflur með hauslínum, samtölum, sameinuðum reitum og CSV-afritun/límingu, auk gátreita sem má merkja án þess að opna ritilinn.',
  'product.notes.f9':
    'Skrifeinbeiting: lesbreidd, einbeitingarhamur, orðamarkmið, efnisyfirlit, lestími, leita og skipta í glósu eða glósubók og eigin sniðmát.',
  'product.notes.f10':
    'Glósuverkfæri: sameina glósur, skipta eftir fyrirsögnum, breyta gátreitum í verkefni, bera saman útgáfur, vernda glósur og afrita sem Markdown.',
  'product.notes.f11':
    'Sýnileiki á hverja glósubók: einka, persónuleg, fyrirtæki eða opinber tengill.',
  'product.notes.f12':
    'Enda-til-enda dulkóðun fyrir viðkvæmar glósubækur sem opnast óaðfinnanlega með Sytue ID, auk óvirknilæsingar: Sytue getur ekki lesið þær.',
  'product.notes.f13':
    'Þú ákveður hvaða glósubækur fara í leit pakkans, með síum og nýlegum leitum.',
  'product.notes.f14':
    'Flyttu út heila glósubók eða staka glósu í HTML, PDF, Markdown og fleira; flyttu inn afrit.',
  'product.notes.f15':
    'Deildu glósu á rás í Rooms, slepptu eða límdu til að búa til glósur og færðu eða tvöfaldaðu glósubækur.',
  'product.notes.f16': 'Full biðröð án nettengingar og lestur opinna glósubóka án nets.',
  'product.photos.tagline': 'Myndirnar þínar og heildstæð óeyðandi myndvinnsla innan Evrópu.',
  'product.photos.standard':
    'Frumrit í Sytue Drive; sameiginleg vinnsluvél í vafra og innbyggðum forritum',
  'product.photos.p1':
    'Tímalína eftir degi, mánuði eða ári, albúm, samanburður hlið við hlið og enda-til-enda dulkóðað safn.',
  'product.photos.p2':
    'Óeyðandi lög, hópar, grímur, blöndunarhamir, lagáhrif, stillingar og lifandi síur.',
  'product.photos.p3':
    'Full lagfæring, Fljótandi mótun, málun með eigin og ABR-penslum, netbeyging, 360°-vörpun og vektorpenni.',
  'product.photos.p4':
    'Hver breyting er uppskrift: frumritið í Drive er aldrei snert, með greinóttri sögu og skyndimyndum.',
  'product.photos.f1':
    'Tímalína eftir degi, mánuði eða ári með dagsetningarhoppi, jöfnuð uppröðun, fjölval, minningar, tvítekningaleit og samanburður 2 til 10 mynda.',
  'product.photos.f2':
    'Albúm (búa til, endurnefna, festa, leita, raða, forsíða), fullskjásskoðari með stillanlegri skyggnusýningu, valfrjáls gervigreindar-alt-texti og albúmtillögur, og rusl með endurheimt.',
  'product.photos.f3':
    'Frumritin búa í Sytue Drive-inu þínu, EXIF-gögn eru lesin á staðnum, enda-til-enda dulkóðaðar myndir og albúm virka hnökralaust og útflutningur er í fullri upplausn.',
  'product.photos.f4':
    'Óeyðandi uppskriftarvél þýdd einu sinni í Go fyrir nákvæmlega sömu pixla í vafra, innbyggðum tölvu- og farsímaforritum og fullupplausnarútflutningi á þjóni.',
  'product.photos.f5':
    'Fullur lagastafli: hreiðraðir hópar, klippigrímur, gagnsæi, allir blöndunarhamir, tónblöndun, læsing, tenging, litamerki, leit, einangrun, lagastöður og 10 lagáhrif.',
  'product.photos.f6':
    'Settu aðra safnmynd inn sem lag með eigin breytingum: færa, kvarða, halla, snúa, spegla, endurtaka sem mynstur, klippa sem fyllingu eða nota sem hliðrunarkort.',
  'product.photos.f7':
    'Heildstætt val: rétthyrningur/sporaskja, frjáls/marghyrnd/segulsnara, töfrasproti, valpensill, staðbundið viðfangs- og hlutaval, eftir lit, birtu, rás eða lagi, fínstillipensill, vistun og útflutningur.',
  'product.photos.f8':
    'Óeyðandi grímur: pensill, marglita litbrigði, birta, litur, rás, tíðnisvið, lagaform og samsettar grímur — færanlegar, snúanlegar og fínstillanlegar.',
  'product.photos.f9':
    'Ljós- og litastillingar: lýsing, stig, ferlar, HSL á hvern lit, endurlitun, rásablöndun, valinn litur, litbrigðakort, tvítónun, grápunktur, linsuleiðrétting, normalkort, forstillingar og 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Lifandi síur: Gauss-, miðgildis-, tvíhliða-, punkta- og dýptarskerpumóða, skerpa, smáatriði og suð, ryk og rispur, litrófsfjarlæging mynstra, lýsing, upphleyping, rastrun, bjögun, Voronoi, hliðrun og eigin jöfnur.',
  'product.photos.f11':
    'Full lagfæring: staðbundin efnisvitundarfylling, blettahreinsun, bót, klónun og lækning (með kvörðun, snúningi, speglun eða uppruna úr annarri mynd), klessa, lýsa/dekkja tóna, rauð augu, lagfæringarlög og tíðniaðskilnaður.',
  'product.photos.f12':
    'Netbundin Fljótandi mótun: ýta, þenja, klípa, snúa, ókyrrð, klóna, endurgera og frysta svæði með stillanlegum styrk og pensilsniði.',
  'product.photos.f13':
    'Málunarlög með 32 innbyggðum penslum, pixlapensli, ljós- eða litarefnisblöndunarpensli, litaskiptum, fyllingu, bakgrunns- og litastrokleðri, afturköllunarpensli, samhverfu, stöðugleika og tvílitum.',
  'product.photos.f14':
    'Eigin penslaritill og flokkar: smíðaðu pensla frá grunni, úr mynd eða vali, flyttu inn/út .abr-penslapakka og teiknaðu með þrýstingi, strokleðri og tvísmelli á Apple Pencil, S Pen og pennum.',
  'product.photos.f15':
    'Myndstærð (7 endursýnatökuaðferðir, m.a. xBR og EPX fyrir pixlalist, með DPI) og strigastærð; skurður eftir nákvæmri stærð, hlutfalli, vali eða utan ramma með leiðarlínum, sýna skorið og rétta eftir línu.',
  'product.photos.f16':
    'Óeyðandi rúmfræðilög: Bézier-netbeyging, eins og tveggja flata fjarvídd, festipunktar og lifandi vörpun til að breyta hallandi flötum eða 360°-myndum beint framan frá.',
  'product.photos.f17':
    '25 stikuð vektorform með breytanlegum málum, lifandi QR-kóðar, heilar og litbrigðafyllingar og línur, punktalínur, endar, örvaroddar, þrýstisnið og textablokkir.',
  'product.photos.f18':
    'Pennatól og Bézier-hnútavinnsla (oddhvassir, mjúkir og sjálfvirkir hnútar), auk óeyðandi samsettra forma og Boole-aðgerða (leggja saman, draga frá, skera, útiloka, deila og sameina).',
  'product.photos.f19':
    'Reglustikur (með raunkvarða), leiðarlínur, dálkar, spássíur, venjuleg og ísómetrísk net, alhliða festing, fjarlægðar-/horns-/flatarmálsmæling, bendilupplýsingar, litasýni og lifandi mælar (stuðlarit, bylgjuform, parade, vektorsjá, litrófsþéttleiki).',
  'product.photos.f20':
    'Mjúkur aðdráttur, hliðrun og snúningur striga með stækkunargleri, yfirlitsglugga, vistuðum sýnum, annarri sýn, pixlaneti og skiptu fyrir/eftir-tjaldi, auk greinótts sögutrés (valfrjálst vistað með myndinni) og skyndimynda.',
  'product.rooms.f1':
    'Opinberar og einkarásir í flokkum, einkaskilaboð, hópar og samtöl milli fyrirtækja með alþjóðlegu @notandanafni.',
  'product.rooms.f2':
    'Enda-til-enda dulkóðuð skilaboð í tækjum yfir Matrix, opnuð sjálfkrafa með Sytue ID, með sjálfvirkri lyklaendurheimt og lestri án nettengingar við endurtengingu.',
  'product.rooms.f3':
    'Þræðir, viðbrögð, tilvitnanir, tilvísanir, festingar, vistuð skilaboð og svör, drög, áminningar, fjölval og afturköllun eyðingar.',
  'product.rooms.f4':
    'Snið með „Aa“-stiku og flýtilyklum: feitletrað, skáletrað, kóði, tilvitnanir, listar, #rásatenglar og vefslóðir.',
  'product.rooms.f5':
    'Viðhengi, myndir með aðdráttarskoðara, GIF og eigin tjákn; deildu skrám úr Drive eða vistaðu dulkóðuð viðhengi beint í Drive.',
  'product.rooms.f6':
    'Raddskilaboð, tímasett sending, forgangur, lesstaðfesting, „séð af“ og samanfellanleg löng skilaboð.',
  'product.rooms.f7': 'Skástrikskipanir og spjöld: kannanir og úthlutanleg verkefni.',
  'product.rooms.f8':
    'Myndsímtöl í rásinni: myndavél, skjár, rétt upp hönd, spjall, upptaka, ýta til að tala, viðvörun um þaggaðan hljóðnema, flýtilyklar og lengd símtals.',
  'product.rooms.f9':
    'Tímasettir fundir, boðstenglar og ytri tengingar (þar á meðal Google Meet-tenglar).',
  'product.rooms.f10': 'Vélmenni, vefkrókar og samþættingar við önnur verkfæri.',
  'product.rooms.f11':
    'Einstaklingsspjöld (staða, netfang, staðartími, skilaboð, símtal), viðvera, sérsniðin staða, tilkynningar á rás, faldar forskoðanir og hljóðstillingar á tæki.',
  'product.rooms.f12': 'Sía fyrir ólesnar rásir, sérstök Tilvísanir-sýn og hopp á dagsetningu.',
  'product.rooms.f13': 'Leitaðu í ferlinum og hvaðan sem er í pakkanum.',
  'product.rooms.f14':
    'Rauntími yfir WebSocket, með hraðri endurtengingu án þess að skilaboð glatist.',
  'product.rooms.f15':
    'Flýtiskiptir fyrir rásir með Ctrl+G, merkja allt sem lesið og flýtilyklar með „?“.',
  'product.rooms.f16': 'Full innbyggð forrit fyrir tölvu og farsíma með kerfistilkynningum.',
  'product.cast.tagline':
    'Myndböndin þín og beinu útsendingarnar þínar, eftir pöntun og í rauntíma, án þess að yfirgefa Evrópu.',
  'product.cast.standard': 'HLS-spilun í vafranum; RTMP-inntak úr hvaða útsendingarforriti sem er',
  'product.cast.p1': 'Hladdu upp myndbandi, veldu kóðunargæði og umbreyttu í 8 snið.',
  'product.cast.p2':
    'Sendu út í beinni úr útsendingarforriti, vafra eða forriti — eða taktu upp og klipptu án útsendingar.',
  'product.cast.p3':
    'Fjögur sýnileikastig: opinbert, óskráð, fyrirtæki eða tilteknir einstaklingar.',
  'product.cast.p4': 'Kaflar, textar, tímamerktar glósur, beint spjall og ritstýrðar athugasemdir.',
  'product.cast.f1':
    'Hladdu upp myndböndum allt að 8 GiB með biðröð og framvindu, veldu kóðunargæði og sjáðu áætlað pláss meðan frumritið helst óbreytt.',
  'product.cast.f2':
    'Sæktu frumritið eða umbreyttu myndböndum í MP4, WebM, MOV, MKV, GIF, MP3, M4A eða Opus.',
  'product.cast.f3':
    'Aðlögunarhæf spilun sem man gæði, hljóðstyrk og hraða (0,5× til 2×), mynd í mynd, bíóhamur, svefnteljari og eigin textar.',
  'product.cast.f4':
    'Kaflar á spilstiku, smellanleg tímamerki, skref ramma fyrir ramma, endurtekning kafla, vista eða afrita ramma og deila frá tímamerki.',
  'product.cast.f5':
    'Bein útsending úr útsendingarforritum yfir RTMP, með persónulegum útsendingarlykli sem má endurnýja hvenær sem er.',
  'product.cast.f6':
    'Sendu út úr vafra eða forriti með myndavélar- og hljóðnemavali og hljóðmæli, eða taktu upp án útsendingar og klipptu fyrir birtingu.',
  'product.cast.f7':
    'Skjádeiling í studdum vöfrum, borðtölvukerfum og Android; upptökur af beinum útsendingum verða sjálfkrafa myndbönd eftir pöntun.',
  'product.cast.f8': 'Opinber forsíða og skráningarhæf rás fyrir hvert fyrirtæki.',
  'product.cast.f9':
    'Óskráðir tenglar, myndbönd eingöngu fyrir fyrirtækið eða aðgangur fyrir tiltekið fólk með @notandanafni.',
  'product.cast.f10':
    'Beint spjall og tímamerktir athugasemdaþræðir (leitanlegir og raðanlegir), undir umsjón eiganda og stjórnunar fyrirtækisins.',
  'product.cast.f11':
    'Einkasafn: halda áfram að horfa, „Horfa síðar“-biðröð, einkaglósur með tímamerkjum, kaflaritill og fjöldastjórnun myndbanda.',
  'product.cast.f12':
    'Sérsníðanlegur innfellanlegur spilari og oEmbed fyrir opinber og óskráð myndbönd.',
  'product.cast.f13':
    'Geymslupláss telst af Sytue Drive-kvótanum þínum; allt innan Evrópusambandsins.',
  'product.cast.f14':
    '„Hlaða upp í Cast“ úr Sytue Drive: afrit af myndbandinu fer í Cast og skráin verður áfram í Drive.',
  'product.pages.tagline':
    'Vefsíða fyrirtækisins þíns og netverslun þess, hannaðar í sjónrænum ritli og birtar án þess að fara úr Evrópu.',
  'product.pages.standard':
    'Kyrrstætt, aðgengilegt HTML og CSS án vafrakaka þriðju aðila; útflutningur í Astro',
  'product.pages.p1':
    'Sjónrænn ritill með römmum sem aðlaga sig sjálfir að tölvu, spjaldtölvu og síma.',
  'product.pages.p2':
    'Yfir 140 sniðmát eftir atvinnugreinum, með raunverulegum textum og almenningseignarmyndum.',
  'product.pages.p3':
    'Verslun með vörulista, körfu og greiðslum inn á reikning fyrirtækisins þíns.',
  'product.pages.p4': 'Þitt eigið lén með sjálfvirku skilríki, eða slóð á sites.sytue.eu.',
  'product.pages.f1':
    'Sjónrænn rammaritill með sjálfvirkri uppsetningu, endurnýtanlegum einingum og tilbúnum köflum.',
  'product.pages.f2':
    'Þrjú brotmörk (tölva, spjaldtölva og sími), hvert með sínum eigin stillingum.',
  'product.pages.f3': 'Gestagreining án vafrakaka, innan stjórnborðs vefsins.',
  'product.pages.f4':
    'Fjöltyngdar vefsíður með slóðum fyrir hvert tungumál, hreflang og þýðingu með aðstoð Sytue AI.',
  'product.pages.f5':
    'Myndir úr tölvunni þinni, Sytue Drive eða Sytue Photos, með alt-texta sem beðið er um þegar myndin er sett inn.',
  'product.pages.f6':
    'Verslun með afbrigðum, lagerstöðu, virðisaukaskatti á hverja vöru og greiðslum í gegnum Mollie, Adyen, Redsys eða Stripe.',
  'product.pages.f7':
    'Pantanir með einfaldaðan reikning frá Sytue ERP og riftun beint á vefsíðunni sjálfri.',
  'product.pages.f8':
    'Eyðublöð með samþykki, pósthólf fyrir skilaboð og tilkynningar til fólks í skipulagsheildinni þinni.',
  'product.pages.f9':
    'Nefndar útgáfur, forskoðun á bak við leynilegan tengil og afturhvarf í hvaða fyrri birtingu sem er.',
  'product.pages.f10':
    'Útflutningur kóða í Astro, React, Next.js og smáforrit, og vörulista í Shopify, WooCommerce og aðra vettvanga.',
  'product.pages.f11':
    'Felltu inn lifandi skrifvarðar töflur beint úr Sytue Dashboards með afturkallanlegum tengingarauðkennum.',
  'product.bases.tagline':
    'Ytri gögn, tengdar töflur og gagnvirkar skýrslur með heimildum og fullri breytingaskrá.',
  'product.bases.standard':
    'Opnar SQL-, CSV- og JSON-tengingar; gagnagrunnurinn sjálfur tryggir skema og tengsl',
  'product.bases.p1':
    'Gagnvirkar skýrslur á 16:9 striga: gröf, spjöld, töflur, fylki, sneiðar og krosssíun.',
  'product.bases.p2':
    'Fóðraðu töflur úr PostgreSQL, MySQL, MariaDB, SQL Server eða REST API með handvirkri eða tímasettri uppfærslu.',
  'product.bases.p3':
    'Viðskiptavinir, pantanir eða birgðir í tengdum töflum með reiknuðum reitum, yfirlitum, eyðublöðum og skriftum.',
  'product.bases.p4':
    'Hlutverkabundnar heimildir, full breytingaskrá og opinn útflutningur — gögnin þín haldast innan ESB.',
  'product.bases.f1':
    'Töflur með skilgreindum gagnategundum (texti, tala, dagsetning, gátreitur, eitt/margt val, viðhengi, einkunn) og reiknuðum formúlureitum.',
  'product.bases.f2':
    'Tengsl milli taflna: tengdu pöntun við viðskiptavininn og gagnagrunnurinn leyfir ekki að tengingin rofni.',
  'product.bases.f3':
    'Margra síðna gagnvirkar skýrslur á draga-og-sleppa 16:9 striga: dálka-, súlu-, línu-, svæðis-, köku-, kleinuhringja- og dreifigröf, KPI-spjöld, töflur, fylki, sneiðar og texti.',
  'product.bases.f4':
    'Samantektir á þjóni yfir alla töfluna með krosssíun: smelltu á hvaða súlu eða sneið sem er til að sía restina af skýrslunni.',
  'product.bases.f5':
    'Ytri gagnagjafar: fóðraðu skrifvarðar töflur úr PostgreSQL, MySQL, MariaDB, SQL Server eða REST API með forskoðun og handvirkri eða tímasettri uppfærslu.',
  'product.bases.f6':
    'Vistuð yfirlit í töflu-, borð-, gallerí- og grafuppsetningu, með fjöldálkaröðun, hlutfallslegum dagsetningarsíum, samanfellanlegum hópum, línulitum og dálkasamantektum.',
  'product.bases.f7':
    'Opinber eyðublöð með skyldureitum til að safna færslum og einangraðar notendaskriftur til að sjálfvirknivæða vinnu á töflunum.',
  'product.bases.f8':
    'Lyklaborðsdrifin breytanleg tafla með fjöldaaðgerðum á línur, afritun/útfyllingu reitasvæða, afturköllun/endurgerð og athugasemdum með svörum á færslur.',
  'product.bases.f9':
    'Skrifvarðar tengingar með afturkallanlegum auðkennum til að sækja töflur og yfirlit beint úr Sytue Calcus og Sytue Webs.',
  'product.bases.f10':
    'Heimildir á gagnagrunn og töflu: eigandi, ritstjóri, álitsgjafi og lesandi.',
  'product.bases.f11':
    'Gagnagrunnssniðmát, tvöföldun taflna, CSV-innflutningur eða viðbót með dálkasamsvörun og útflutningur í CSV eða JSON.',
  'product.bases.f12':
    'Endurskoðunarskrá yfir hverja breytingu: hver, hvaða færsla og reitur, fyrir og eftir.',
  'product.cloud.f12': 'Notkun, kostnaður og evrópsk reikningagerð í sömu stjórnborði.',
  'product.cloud.f11': 'Fólk, API-tókar og endurskoðunarskrá sem hægt er að flytja út.',
  'product.cloud.f10': 'Vefgreining sem virðir persónuvernd, án vafrakaka.',
  'product.cloud.f9': 'Tímasett verk og verkefnasniðmát.',
  'product.cloud.f8': 'Útstöð inn í gáminn; endurræstu eða settu þjónustuna í bið.',
  'product.cloud.f7': 'Annálar í beinni, mælingar og vöktun með viðvörunum.',
  'product.cloud.f6': 'Umhverfisbreytur og leyndarmál fyrir hvert umhverfi.',
  'product.cloud.f5': 'Eigin lén með sjálfvirku TLS; framsendingar og hausar.',
  'product.cloud.f4': 'S3-geymsla og föll í umsjón.',
  'product.cloud.f3': 'Postgres-gagnagrunnar með sjálfvirku REST-API og SQL-ritli.',
  'product.cloud.f2':
    'Forskoðun fyrir hverja PR og afturköllun í hvaða útgáfu sem er með einum smelli.',
  'product.cloud.f1':
    'Verkefni úr kóðasafninu þínu (GitHub, GitLab eða eigið Git) með útgáfu við hvert push.',
  'product.console.f1': 'Mælaborð með stöðu fyrirtækisins og því sem verðskuldar athygli í dag.',
  'product.console.f2':
    'Reikningar: innleiðing, frysting, endurstilling lykilorðs og MFA, setur, samnefni og pósthólf.',
  'product.console.f3':
    'Fastir hópar og breytilegir hópar byggðir á reglum; hlutverk með heimildum.',
  'product.console.f4': 'Forréttindaaðgangur (PIM): tímabundin virkjun með samþykki.',
  'product.console.f5':
    'SSO með SAML- eða OIDC-þjónustuveitum, með tengingarprófun; úthlutun með SCIM.',
  'product.console.f6': 'Reglur um skilyrtan aðgang og skrá yfir traust tæki.',
  'product.console.f7':
    'Samþættingar: OIDC-biðlarar, SAML og tengingar við þriðju aðila; útskipting vara.',
  'product.console.f8': 'Flutningur efnis: flutningur frá öðrum þjónustuveitum.',
  'product.console.f9':
    'Skjalaritill, Rooms-rásir, reglur fyrir Rooms milli fyrirtækja og stefnur um ytri undirskriftarbeiðnir.',
  'product.console.f10':
    'Stjórnarhættir: lagaleg varðveisla, næmismerki, GDPR-persónuverndar- og DSR-skrár, efnisumsjón og lykilorðastefna.',
  'product.console.f11': 'Aðgangsstjórnun Sytue ERP eftir einingum fyrir allt fyrirtækið þitt.',
  'product.console.f12':
    'Endurskoðunarskrá með CSV-útflutningi og áframsendingu í SIEM-kerfið þitt; þjónustuannálar.',
  'product.console.f13': 'Eigið lén og vörumerki: merki fyrirtækisins, áherslulitur og póstlén.',
  'product.console.f14':
    'Yfirlit yfir raunverulegan aðgang, starfslokaferlar og fjöldaverkfæri fyrir reikninga.',
  'product.id.f1':
    'Ein innskráning (OpenID Connect og OAuth 2.0 með PKCE) fyrir pakkann og forritin þín.',
  'product.id.f2':
    'Innskráning opnar skammtaþolnu dulkóðuðu hvelfinguna í Drive, Mail, Photos, Notepads og Rooms — lykillinn þinn fer aldrei ókóðaður út úr tækinu.',
  'product.id.f3': 'Aðgangslyklar (WebAuthn) og TOTP-MFA með endurheimtarkóðum.',
  'product.id.f4':
    'Skráðu þig inn með netfangi, alþjóðlegu @notandanafni eða staðfestu farsímanúmeri og breyttu persónulegu netfangi en haltu því gamla fráteknu sem samheiti.',
  'product.id.f5': 'Forritalykilorð fyrir IMAP og biðlara sem styðja ekki OIDC.',
  'product.id.f6': 'Setur og tæki: afturkallaðu eina eða allar hinar.',
  'product.id.f7': 'SAML-samband við þinn IdP, og Sytue sem SAML IdP fyrir önnur forrit.',
  'product.id.f8': 'Úthlutun með SCIM úr notendaskránni þinni.',
  'product.id.f9': 'Boð, staðfesting netfangs og SMS og endurheimt lykilorðs.',
  'product.id.f10': 'Prófíll fyrir iPhone og Mac (.mobileconfig) með einni snertingu.',
  'product.id.f11': 'Lykilorðastefnur og aðgangsreglur sem fyrirtækið setur.',
  'product.id.f12':
    'GDPR-gagnaútflutningur í sjálfsafgreiðslu, eyðing reiknings í sjálfsafgreiðslu með 30 daga afturköllunarfresti, kvik skráning biðlara (DCR) og stöðluð uppgötvun.',
  'product.erp.f1':
    'Tuttugu og fjórar einingar og þrjátíu og sex líkön í einni þjónustu og einum gagnagrunni.',
  'product.erp.f2': 'Líkanaskráin er gögn: hver eining lýsir reitum sínum, stöðum og listadálkum.',
  'product.erp.f3':
    'Ný eining er ein JSON-skrá — ekkert DDL, enginn flutningur og engin töflulæsing.',
  'product.erp.f4':
    'Eitt API fyrir öll þrjátíu og sex líkönin og eitt viðmót með vistuðum yfirlitum, Kanban-borðum, dagatalssýn og sérsniðnum dálkum.',
  'product.erp.f5': 'Tvíhliða bókhald með upphæðum í heilum sentum; ekki ein einasta fleytitala.',
  'product.erp.f6':
    'Gagnagrunnurinn kannar jafnvægið þegar færslan er staðfest, ekki kóði forritsins.',
  'product.erp.f7':
    'Lokaðar færslur eru óbreytanlegar: þeim er ekki hægt að breyta, eyða né bæta við þær línum, með lokun reikningstímabils.',
  'product.erp.f8':
    'Eitt fylgiskjal, ein færsla: endurtekin tilraun eða tveir opnir flipar geta ekki tvöfaldað tekjurnar.',
  'product.erp.f9':
    'Spænsk og evrópsk reikningagerð: óbreytanleg VERI*FACTU-keðjun, rafrænir Facturae- og UBL-reikningar, kreditreikningar, PDF-gerð og sending í tölvupósti.',
  'product.erp.f10':
    'Viðskiptakröfur, viðskiptaskuldir og skýrslur: aldursgreining, fjöldagreiðsluáminningar, sjóðstreymisspá, Norma 43-bankainnflutningur, aðalbók, hreyfingalisti, rekstrarreikningur og efnahagsreikningur.',
  'product.erp.f11':
    'Innbyggt afgreiðslukerfi (POS): vörulisti, karfa, strikamerkjalesari, staðgreiðsla og kortagreiðsla, geymdar sölur og uppgjör sjóðskassa.',
  'product.erp.f12':
    'Heimildir eftir einingum og aðgerðum, samþykktarferlar, ytri tengingar (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards og valfrjáls Sytue AI með staðfestingu.',
  'product.erp.f13':
    'Sameiginleg heiti fylgja á öllum 26 tungumálunum, og óþýddur reitur kemur í veg fyrir að þjónustan ræsist.',
  'product.erp.f14':
    'Listar byggðir á vísum: fyrsta síðan af tuttugu þúsund línum berst á innan við millisekúndu.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Niðurhal — Sytue One fyrir tölvu og farsíma',
  'meta.downloads.description':
    'Innbyggð Sytue One-forrit fyrir macOS, Windows, Linux, iOS og Android. Allur pakkinn í tækinu þínu, með samþættingum hvers kerfis.',
  'downloads.overline': 'Forrit',
  'downloads.h1': 'Sytue One í tækinu þínu',
  'downloads.intro':
    'Raunveruleg forrit fyrir tölvu og farsíma: þau eru sett upp, virka 100% án nettengingar og án reiknings (tenging við Sytue er valfrjáls, með leiðsögn um upphleðslu staðbundinna gagna), láta vita í gegnum stýrikerfið og opna skrár beint úr tækinu þínu.',
  'downloads.desktop.title': 'Tölva',
  'downloads.desktop.body':
    'Innbyggð forrit sem teikna beint á skjákortið þitt — enginn innbyggður vafri, hröð ræsing, undirritaðar sjálfvirkar uppfærslur, gagnvirkar kerfisgræjur og full notkun án nettengingar.',
  'downloads.apps.title': 'Bara það sem þú þarft',
  'downloads.apps.body':
    'Sytue One nær yfir allan vinnudaginn. Ef þú vilt aðeins drifið er hægt að setja Sytue Drive upp sérstaklega.',
  'downloads.includes': 'Inniheldur:',
  'downloads.mobile.title': 'Farsími',
  'downloads.mobile.body':
    'Innbyggð iOS- og Android-forrit með ótengdum ham, gagnvirkum heimaskjásgræjum, kerfistilkynningum, stuðningi við Apple Pencil og S Pen og aðlögunarhæfu útliti fyrir spjaldtölvur og samanbrjótanlega síma.',
  'downloads.selfhost.title': 'Er fyrirtækið þitt með eigið lén?',
  'downloads.selfhost.body':
    'Innbyggðu forritin tengjast sytue.eu. Ef fyrirtækið þitt er með eigin uppsetningu skaltu skrá þig inn í vafranum á léni þess: svítan virkar eins á vefnum.',
  'downloads.yourSystem': 'Kerfið þitt',
  'downloads.signInToGet': 'Skráðu þig inn til að sækja',
  'downloads.direct': 'Sækja {format}',
  'downloads.checksums': 'Staðfesta SHA-256 gátsummur',
  'downloads.store': 'Skoða í {format}',
  'downloads.soon': 'Væntanlegt í {format}',
  'downloads.browser.text':
    'Viltu frekar vafrann? Allur pakkinn virkar eins á vefnum, án þess að setja neitt upp:',
  'downloads.browser.link': 'opna Sytue One',
  'platform.macos.req': 'macOS 11 eða nýrra · Apple Silicon og Intel',
  'platform.windows.req': 'Windows 10 eða nýrra · 64 bita',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bita (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bita',
  'platform.ios.req': 'iOS 14 eða nýrra',
  'platform.android.req': 'Android 6.0 eða nýrra',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Hvert forrit í pakkanum er okkar eigin þjónusta, byggð á opnum, birtum samskiptareglum.',
  'footer.products': 'Vörur',
  'footer.resources': 'Úrræði',
  'footer.legal': 'Lagalegt',
  'footer.suite': 'Pakkinn',
  'footer.downloads': 'Sækja forritin',
  'footer.sales': 'Hafðu samband við sölu',
  'footer.privacy': 'Persónuvernd og GDPR',
  'footer.accessibility': 'Aðgengi',
  'footer.openSource': 'Opinn hugbúnaður',
  'footer.legalNotice': 'Lagaleg tilkynning',
  'footer.terms': 'Skilmálar',
  'footer.copyright':
    '© {year} Sytue · Gögn hýst innan ESB (Scaleway fr-par / nl-ams · eigið svæði í Madríd).',
  'footer.privacyNotice':
    'Við seljum ekki gögnin þín og deilum þeim ekki með þriðju aðilum. Við notum þau ekki til að búa til prófíl, til auglýsinga eða til að þjálfa eða bæta okkar þjónustu eða annarra. Þau eru dulkóðuð í flutningi og í geymslu og fara aðeins út fyrir evrópsku innviðina okkar að því marki sem nauðsynlegt er til að rukka þig, til að láta þig vita meðan forritið er lokað (tilkynningaþjónustan sér aðeins tækið þitt og tímann, aldrei efnið) og í þeim samþættingum sem þú kveikir á, þar sem þriðji aðilinn biður þig um samþykki fyrir þeim gögnum sem hann notar.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Síðan fannst ekki — Sytue One',
  'notFound.overline': 'Villa 404',
  'notFound.title': 'Þessi síða fannst ekki',
  'notFound.body': 'Tengillinn gæti hafa breyst. Farðu aftur á forsíðuna eða skoðaðu pakkann.',
  'notFound.home': 'Aftur á forsíðu',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Lagaleg tilkynning — Sytue One',
  'meta.legal.description':
    'Auðkennisupplýsingar eiganda www.sytue.eu og þjónustunnar Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Lagaleg tilkynning',
  'aviso.intro':
    'Í samræmi við 10. grein spænskra laga nr. 34/2002 frá 11. júlí um þjónustu upplýsingasamfélagsins og rafræn viðskipti (LSSI) eru hér auðkennisupplýsingar eiganda þessa vefs og þjónustunnar Sytue One.',
  'aviso.review.body':
    'Skráningarupplýsingarnar í þessari tilkynningu hafa verið sannreyndar í fyrirtækjaskrá. Afgangur textans er í lagalegri yfirferð og orðalag hans getur breyst án þess að það sem hann lýsir breytist.',
  'aviso.owner.title': 'Eigandi',
  'aviso.owner.name': 'Heiti fyrirtækis',
  'aviso.owner.form': 'Rekstrarform',
  'aviso.owner.formValue':
    'Einkahlutafélag með einum eiganda (sociedad limitada unipersonal) samkvæmt spænskum lögum',
  'aviso.owner.nif': 'Skattkennitala (NIF)',
  'aviso.owner.address': 'Skráð aðsetur',
  'aviso.owner.registry': 'Skráning',
  'aviso.owner.registryValue':
    'Fyrirtækjaskrá Madrídar (Registro Mercantil de Madrid), deild 8, blað M-887153, færsla 1',
  'aviso.owner.email': 'Netfang',
  'aviso.owner.web': 'Vefsvæði',
  'aviso.scope.title': 'Tilgangur',
  'aviso.scope.body':
    'Þessi vefur kynnir Sytue One-pakkann og veitir aðgang að forritum hans. Um notkun þjónustunnar gilda þjónustuskilmálarnir og um vinnslu persónuupplýsinga persónuverndarstefnan; tenglar á hvort tveggja eru í síðufæti hverrar síðu.',
  'aviso.ip.title': 'Hugverka- og iðnaðarréttindi',
  'aviso.ip.body':
    'Efni þessa vefs (textar, hönnun, kóði og vörumerki og merki Sytue og Sytue One) tilheyrir Sytue Projects, S.L. eða er notað samkvæmt leyfi. Vöruheiti þriðju aðila sem birtast sem samhæfnistilvísanir eru vörumerki eigenda sinna.',
  'aviso.liability.title': 'Ábyrgð',
  'aviso.liability.body':
    'Sytue Projects, S.L. leitast við að halda þessum vef aðgengilegum og uppfærðum, án þess að ábyrgjast að engar truflanir eða villur komi upp. Félagið ber ekki ábyrgð á efni vefja þriðju aðila sem vísað er á.',
  'aviso.law.title': 'Gildandi lög',
  'aviso.law.body':
    'Um þessa tilkynningu gilda spænsk lög. Neytendur halda þeim réttindum og þeirri lögsögu sem lög búsetulands þeirra innan Evrópusambandsins veita þeim.',
  'aviso.updated': 'Síðast uppfært: september 2026.',
  'meta.accessibility.title': 'Aðgengisyfirlýsing — Sytue One',
  'meta.accessibility.description':
    'Hversu aðgengileg Sytue One-pakkinn og þessi vefur eru, hvað við mælum, hvað vantar enn og hvernig á að láta okkur vita.',
  'a11y.title': 'Aðgengisyfirlýsing',
  'a11y.intro':
    'Sytue vill að allir geti notað Sytue One og þennan vef, hvaða hjálpartækni sem viðkomandi notar. Þessi yfirlýsing nær til www.sytue.eu og vefforrita pakkans.',
  'a11y.standard.title': 'Staðallinn sem við vinnum eftir',
  'a11y.standard.body':
    'Við hönnum og smíðum samkvæmt WCAG 2.1, stigi AA, sem evrópski staðallinn EN 301 549 og evrópska aðgengislöggjöfin (tilskipun (ESB) 2019/882) vísa til.',
  'a11y.status.title': 'Staða samræmis',
  'a11y.status.body':
    'Samræmist að hluta: meginhluti pakkans uppfyllir staðalinn og þeir hlutar sem taldir eru upp hér að neðan uppfylla hann ekki enn að fullu. Óháð úttekt hefur ekki enn verið pöntuð.',
  'a11y.measures.title': 'Það sem við gerum til að ná því',
  'a11y.measures.design':
    'Eitt hönnunarkerfi fyrir allan pakkann: textalitir með prófuðum birtuskilum, sýnilegur fókushringur á hverri stýringu og stjórnun valmynda, glugga og lista með lyklaborði.',
  'a11y.measures.ci':
    'Sjálfvirkar aðgengisúttektir (Lighthouse) keyra í samþættingarferlinu við hverja breytingu á opinbera vefnum.',
  'a11y.measures.system':
    'Viðmótið fylgir stillingum kerfisins þíns: dökkt eða ljóst þema, minni hreyfing og textastærð, án fastra pixlastærða í eyðublaðareitum.',
  'a11y.measures.text':
    'Hver mynd, tákn og tómt ástand hefur textavalkost og hver síða tilgreinir tungumál sitt svo skjálesarar beri hana rétt fram.',
  'a11y.limits.title': 'Þekktar takmarkanir',
  'a11y.limits.body':
    'Hnitanet töflureiknisins, glærustriginn og athugasemdir í PDF eru flóknir ritlar sem enn þarf að vinna í svo hægt sé að nota þá að fullu með lyklaborði og skjálesara. Skjöl og skrár sem notendur hlaða upp birtast eins og þau eru og við lögum þau ekki til.',
  'a11y.feedback.title': 'Láttu okkur vita hvað virkar ekki',
  'a11y.feedback.body':
    'Ef eitthvað í pakkanum eða á þessum vef er erfitt eða ómögulegt fyrir þig að nota skaltu skrifa okkur og við skoðum málið og svörum þér:',
  'a11y.enforcement.title': 'Ef svarið dugar ekki',
  'a11y.enforcement.body':
    'Ef svar okkar við tilkynntri hindrun dugar ekki geturðu leitað til þess yfirvalds sem ber ábyrgð á aðgengi í þínu landi samkvæmt evrópsku aðgengislöggjöfinni.',
  'a11y.updated':
    'Þessi yfirlýsing var skrifuð í september 2026 og er endurskoðuð þegar pakkinn breytist verulega.',
  'meta.openSource.title': 'Opinn hugbúnaður — Sytue One',
  'meta.openSource.description':
    'Sytue byggir nánast allt frá grunni en finnur ekki upp á nýtt það sem þegar virkar vel. Opinn hugbúnaður sem svítan byggir á.',
  'oss.title': 'Opinn hugbúnaður',
  'oss.intro':
    'Sytue byggir nánast allt frá grunni: póstinn, ritlana, dagatalið. En það finnur ekki upp á nýtt það sem þegar virkar vel. Hér eru opinn hugbúnaðar verkefnin sem sumir hlutar svítunnar byggja á.',
  'oss.livekit.body': 'Hljóð og myndband í rauntíma fyrir símtöl í Sytue Rooms keyrir á LiveKit.',
  'oss.postgres.body':
    'Sérhver þjónusta svítunnar geymir gögn sín í PostgreSQL, einn gagnagrunn fyrir hverja stofnun.',
  'meta.privacy.title': 'Persónuvernd og GDPR — Sytue One',
  'meta.privacy.description':
    'Hvernig Sytue One vinnur persónuupplýsingar: ábyrgðaraðili, upplýsingar, lagagrundvöllur, varðveisla, vinnsluaðilar, öryggi, miðlun milli landa og réttindi þín samkvæmt GDPR.',
  'legal.overline': 'Lagalegt',
  'legal.updated': 'Síðast uppfært: júlí 2026.',
  'legal.review.title': 'Í lagalegri yfirferð.',
  'privacy.title': 'Persónuvernd og GDPR',
  'privacy.review.body':
    'Þessi stefna lýsir nákvæmlega hvernig við vinnum gögn í dag. Tilteknum varðveislutíma verður bætt við í lokaútgáfunni, sem lögfræðiteymið okkar fer yfir.',
  'privacy.controller.title': 'Ábyrgðaraðili',
  'privacy.controller.body':
    'Sytue Projects, S.L. (spænsk skattkennitala B88729900; Calle Atenas, 10, 28822 Coslada, Madríd, Spáni; skráð í fyrirtækjaskrá Madrídar, deild 8, blað M-887153) er, sem veitandi Sytue One-pakkans, ábyrgðaraðili gagna um reikninga og fyrirtæki þjónustunnar. Tengiliður vegna persónuverndar:',
  'privacy.data.title': 'Hvaða gögn við vinnum',
  'privacy.data.account.label': 'Reikningsgögn:',
  'privacy.data.account.body': 'nafn, netfang og fyrirtæki, í umsjón Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Efni fyrirtækisins þíns:',
  'privacy.data.content.body':
    'tölvupóstur, skrár, skjöl, dagatal og skilaboð sem fyrirtækið þitt hýsir í pakkanum. Það efni tilheyrir fyrirtækinu þínu.',
  'privacy.data.technical.label': 'Tæknileg rekstrargögn:',
  'privacy.data.technical.body':
    'aðgangsannálar og tengigögn sem eru nauðsynleg fyrir öryggi, varnir gegn misnotkun og rekstur þjónustunnar.',
  'privacy.data.note':
    'Við seljum ekki gögn og notum þau ekki til auglýsinga. Innviðir og gagnageymsla sem Sytue stýrir eru í Evrópusambandinu (Scaleway, svæðin fr-par og nl-ams, og staðbundið svæði í Madríd), með dulkóðun í flutningi (TLS 1.3) og í geymslu. Tengingar við ytri þjónustur senda gögnin sem þú heimilar til þjónustuveitanda þeirra, í samræmi við staðsetningu hans og skilmála.',
  'privacy.basis.title': 'Lagagrundvöllur',
  'privacy.basis.body':
    'Vinnslan byggir á lagagrundvelli 6. greinar GDPR: efndum þjónustusamnings við fyrirtækið þitt, lögmætum hagsmunum okkar af öryggi og vörnum gegn misnotkun, því að uppfylla lagaskyldur og, þar sem sérstaklega er beðið um það, samþykki þínu. Nánari útlistun eftir grundvelli og vinnslu verður hluti af lokatextanum.',
  'privacy.retention.title': 'Varðveisla',
  'privacy.retention.body':
    'Við varðveitum reikningsgögn og efni meðan fyrirtækið þitt heldur þjónustunni virkri. Þegar reikningi eða fyrirtæki er lokað er gögnunum eytt eða þau gerð ópersónugreinanleg innan hæfilegs tíma, nema því sem okkur ber að varðveita samkvæmt lögum (til dæmis reikningum). Tæknilegir rekstrarannálar eru hreinsaðir reglulega. Tiltekinn varðveislutími eftir flokkum kemur fram í lokaútgáfunni. Tilkynningar um efni eru varðveittar á meðan þær eru opnar og þeim eytt tólf mánuðum eftir að þær eru afgreiddar.',
  'privacy.processors.title': 'Vinnsluaðilar og undirvinnsluaðilar',
  'privacy.processors.body':
    'Innviðaþjónustan okkar er Scaleway (svæðin fr-par og nl-ams), sem starfar sem vinnsluaðili eingöngu innan Evrópusambandsins; auk þess rekum við eigið svæði í Madríd (Spáni) í eigin húsnæði. Fyrir áskriftargreiðslur notum við Mollie B.V. (Hollandi), sem vinnur aðeins þau gögn sem þarf fyrir greiðsluna. Við notum enga undirvinnsluaðila utan EES. Listi yfir undirvinnsluaðila verður birtur og uppfærður, með fyrirvara um hverja viðbót.',
  'privacy.security.title': 'Öryggi',
  'privacy.security.body':
    'Við beitum tæknilegum og skipulagslegum ráðstöfunum í samræmi við GDPR: dulkóðun í flutningi (TLS 1.3) og í geymslu, aðskilnaði milli fyrirtækja (fjölleiga með öryggi á línustigi), sterkri auðkenningu (MFA/WebAuthn), skráningu aðgangs og lágmarksheimildum. Ekkert kerfi er óskeikult: ef öryggisbrot hefur áhrif á þig látum við þig vita innan þeirra fresta sem reglugerðin setur.',
  'privacy.cookies.title': 'Vafrakökur',
  'privacy.cookies.body':
    'Við notum aðeins tæknilegar vafrakökur sem eru nauðsynlegar fyrir eina innskráningu og öryggi setunnar. Við notum engar auglýsingakökur eða rakningarkökur frá þriðju aðilum, svo það er enginn samþykkisveggur fyrir rakningu.',
  'privacy.transfers.title': 'Miðlun milli landa',
  'privacy.transfers.body':
    'Vinnsla og hýsing sem Sytue stýrir fer fram á svæðum innan Evrópusambandsins. Ytri tengingar sem notandinn virkjar senda heimiluð gögn til þjónustuveitanda þeirra; staðsetning þeirra fer eftir veitandanum og stillingum hans. Tilkynningar sem sendar eru meðan forritið eða vafrinn er lokaður geta einnig notað ytri þjónustur. Tilkynningaþjónusta tækisins (Google, Mozilla eða Apple, eftir vafranum eða símanum) sér nafnlaust auðkenni tækisins og tíma hverrar tilkynningar — aldrei efnið, sem ferðast dulkóðað enda á milli og er sent tómt á iOS. Þú getur slökkt á tilkynningum og þá fer ekki einu sinni það út.',
  'privacy.rights.title': 'Réttindi þín',
  'privacy.rights.body1':
    'GDPR veitir þér rétt til aðgangs, leiðréttingar, eyðingar, andmæla, takmörkunar á vinnslu og flutnings eigin gagna. Þú getur nýtt þau með því að skrifa á',
  'privacy.rights.body2':
    '; við svörum innan þeirra fresta sem reglugerðin setur. Þú átt einnig rétt á að leggja fram kvörtun til',
  'privacy.rights.authority': 'eftirlitsyfirvalds',
  'privacy.dpo.title': 'Persónuverndarfulltrúi (DPO)',
  'privacy.dpo.body':
    'Fyrir allar spurningar um persónuvernd, eða til að ná í persónuverndarfulltrúann okkar:',
  'privacy.minors.title': 'Börn',
  'privacy.minors.body':
    'Sytue One er þjónusta fyrir fyrirtæki og faglega notkun; hún er ekki ætluð börnum og við söfnum ekki vísvitandi gögnum um börn.',
  'privacy.changes.title': 'Breytingar á þessari stefnu',
  'privacy.changes.body':
    'Ef við uppfærum þessa stefnu breytum við dagsetningunni „síðast uppfært“ og ef breytingarnar eru verulegar látum við þig vita í gegnum rásir þjónustunnar áður en þær taka gildi.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Þjónustuskilmálar — Sytue One',
  'meta.terms.description':
    'Þjónustuskilmálar Sytue One: veitandi, umfang, reikningar og fyrirtæki, ásættanleg notkun, aðgengi, gögnin þín, hugverkaréttur og gildandi lög.',
  'terms.title': 'Þjónustuskilmálar',
  'terms.review.body':
    'Þessir skilmálar lýsa þjónustunni og notkun hennar nákvæmlega eins og hún virkar í dag. Tilteknum samningsákvæðum (þjónustustigi, ábyrgð og lögsögu) verður bætt við í lokaútgáfunni, sem lögfræðiteymið okkar fer yfir.',
  'terms.provider.title': 'Hver veitir þjónustuna',
  'terms.provider.body':
    'Sytue One er veitt af Sytue Projects, S.L. (spænsk skattkennitala B88729900; Calle Atenas, 10, 28822 Coslada, Madríd, Spáni; skráð í fyrirtækjaskrá Madrídar, deild 8, blað M-887153) frá innviðum sem eru eingöngu innan Evrópusambandsins (Scaleway, svæðin fr-par og nl-ams, og eigið svæði í Madríd), og um þjónustuna gilda lög ESB.',
  'terms.scope.title': 'Umfang þjónustunnar',
  'terms.scope.body':
    'Sytue One er framleiðnipakki fyrir fyrirtæki: auðkenni (Sytue ID), tölvupóstur, skrár, skjöl, dagatal, tengiliðir og skilaboð með myndsímtölum. Samið er um þjónustuna fyrir hvert fyrirtæki.',
  'terms.accounts.title': 'Reikningar og fyrirtæki',
  'terms.accounts.body':
    'Hvert fyrirtæki stjórnar reikningum sínum, hópum og heimildum í gegnum Sytue ID (SSO + MFA). Stjórnun fyrirtækisins ber ábyrgð á að bæta við og fjarlægja reikninga og á notkun þjónustunnar í gegnum þá.',
  'terms.use.title': 'Ásættanleg notkun',
  'terms.use.body':
    'Þú samþykkir að nota þjónustuna á löglegan hátt og ekki til ólöglegrar starfsemi, ruslpósts, dreifingar spilliforrita, brota á réttindum þriðju aðila eða neinnar notkunar sem stefnir öryggi eða aðgengi þjónustunnar fyrir önnur fyrirtæki í hættu.',
  'terms.availability.title': 'Aðgengi og aðstoð',
  'terms.availability.body1':
    'Við vinnum að miklu aðgengi og sinnum viðhaldi og úrbótum stöðugt. Tiltekin loforð um þjónustustig (SLA), þar sem þau eiga við áskriftina þína, koma fram í þjónustusamningnum. Aðstoð fer fram í gegnum',
  'terms.data.title': 'Gögnin þín',
  'terms.data.body1':
    'Efnið sem fyrirtækið þitt hýsir í pakkanum tilheyrir fyrirtækinu þínu. Pakkinn er byggður á opnum stöðlum (OIDC, JMAP, CalDAV, CardDAV, WebDAV), svo gögnin þín haldast flytjanleg og þú getur tekið þau með þér. Vinnslu persónuupplýsinga er lýst á síðunni',
  'terms.ip.title': 'Hugverkaréttur',
  'terms.ip.body':
    'Sytue One-hugbúnaðurinn er eigið verk Sytue og er varinn af viðeigandi hugverkaréttindum. Þú heldur eignarrétti á efninu sem fyrirtækið þitt hýsir í pakkanum; við vinnum það aðeins til að veita þjónustuna.',
  'terms.liability.title': 'Ábyrgð',
  'terms.liability.body':
    'Við leggjum allt kapp á áreiðanlega og örugga þjónustu. Gildandi ábyrgðir og takmarkanir á ábyrgð koma fram í þjónustusamningnum; ekkert í þessum skilmálum útilokar ábyrgð sem lög leyfa ekki að sé útilokuð.',
  'terms.contact.title': 'Samningar og samband',
  'terms.contact.body1':
    'Varðandi samningsskilmála, verð fyrir fyrirtæki eða spurningar um þjónustuna skaltu skrifa á',
  'terms.changes.title': 'Breytingar',
  'terms.changes.body':
    'Við getum uppfært þessa skilmála til að endurspegla breytingar á þjónustunni eða lögum. Ef breytingarnar eru verulegar látum við þig vita í gegnum rásir þjónustunnar áður en þær taka gildi og uppfærum dagsetninguna „síðast uppfært“.',
  'terms.law.title': 'Gildandi lög',
  'terms.law.body':
    'Um þjónustuna gilda lög Evrópusambandsins og lög heimalands veitandans. Tiltekin lögsaga til lausnar ágreiningsmála er ákveðin í lokatextanum. Óháð því heldur þú rétti þínum til að leggja fram kvörtun til eftirlitsyfirvalds á sviði persónuverndar.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: fullvalda evrópski framleiðnipakkinn. Auðkenni, tölvupóstur, skrár, skjöl, dagatal, spjall, myndsímtöl og PaaS, 100% innan ESB.',
  'seo.org.slogan': 'Framleiðni þín, fullvalda og evrópsk.',
  'seo.website.alternateName': 'Sytue One — Evrópskur skrifstofupakki',
  'seo.office.appName': 'Sytue One — Evrópskur skrifstofupakki',
  'seo.software.description':
    'Fullvalda evrópskur framleiðnipakki: tölvupóstur (JMAP), skrár (WebDAV), sameiginleg skjöl, dagatal (CalDAV), tengiliðir (CardDAV), spjall, myndsímtöl og PaaS. SSO með Sytue ID.',
  'seo.software.keywords':
    'evrópskt office, evrópskur skrifstofupakki, ritvinnsla, töflureiknir, kynningar, PDF-ritill, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Ein innskráning (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Tölvupóstur, skrár, skjöl, dagatal, tengiliðir, spjall og myndsímtöl',
  'seo.software.f3': 'Vettvangur fyrir útgáfu og gögn í umsjón',
  'seo.software.f4': 'Gögn 100% innan ESB (Scaleway)',
  'seo.offer.description': 'Ókeypis prufa, ekkert kort nauðsynlegt.',
  'seo.downloads.description':
    'Innbyggð forrit Sytue One-pakkans fyrir tölvu (macOS, Windows, Linux) og farsíma (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Ókeypis',
  'home.pricing.personal.freeStorage': '5 GB, fyrir einn einstakling',
  'home.pricing.personal.freeBody':
    'Tölvupóstur, skrár, myndir, skjöl, dagatal, tengiliðir, glósur og herbergi. Ekkert kort og engin tímamörk.',
  'home.pricing.personal.note':
    'Fyrirtækið þitt er netfangið þitt: engin stjórnun fyrirtækis, ekkert ERP né Dashboards, en allt annað, þar á meðal Sytue Admin fyrir samþættingar þínar og flutninga.',
  'home.pricing.personal.cta': 'Stofna ókeypis reikning',
  'grid.orgOnly': 'Aðeins fyrirtæki',
  'grid.enDesarrollo': 'Í þróun',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB á hvern notanda',
  'home.pricing.paidBody':
    'Fyrir fyrirtæki, og líka fyrir einn einstakling. Allur pakkinn, með Sytue ERP, Sytue Dashboards og Sytue Admin til að reka fyrirtækið þitt.',
  'home.pricing.thirdParty':
    'Allar áskriftir leyfa þér að tengja eigin geymslu: Google Drive, Microsoft OneDrive, S3-fötu (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV-þjón á borð við Nextcloud eða Internxt, eða NAS-drifið þitt í eigin húsnæði —án opinna gátta, í gegnum göng Sytue—. Afritun og endurheimt gagna sem geymd eru í tengdum geymslum er á ábyrgð viðskiptavinarins (þín) og Sytue® er leyst undan allri ábyrgð á gagnatapi í geymslum sem tengdar eru Sytue®.',
  'home.pricing.soon': 'Væntanlegt',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB á hvern notanda',
  'home.pricing.enterprise.support': 'Með Premium-aðstoð.',
  'home.pricing.education': 'Menntastofnanir: 50% afsláttur af Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Evrópsk skrifstofa',
  'home.office.title': 'Evrópski skrifstofupakkinn, skrifaður frá grunni',
  'home.office.body':
    'Docus, Calcus, Diapos og CertiPDF keyra á eigin skrifstofuvél Sytue — án véla þriðja aðila — með innbyggðum stuðningi við DOCX, XLSX, PPTX, ODF og PDF í vafra og innfæddum skjáborðsforritum.',
  'home.office.cta': 'Kanna evrópska skrifstofupakka Sytue',
  'productPage.officeSuite.title': 'Hluti af evrópskum skrifstofupakka Sytue',
  'productPage.officeSuite.body':
    'Skjöl, töflureiknar, kynningar og PDF deila sömu evrópsku vélinni, Drive-geymslu og samvinnu í rauntíma.',
  'productPage.officeSuite.link': 'Sjá allan evrópska skrifstofupakkann',
  'meta.office.title': 'Evrópskur skrifstofupakki — Sytue One (100% í ESB)',
  'meta.office.description':
    'Sytue One er fullvalda evrópskur skrifstofupakki í ESB: skjöl, töflureiknir, kynningar, PDF, póstur og Drive. Samhæft við Word, Excel, PowerPoint og ODF.',
  'office.overline': 'Evrópsk skrifstofa',
  'office.h1': 'Evrópski skrifstofupakkinn byggður frá grunni í ESB',
  'office.intro':
    'Skjöl, töflureiknar, kynningar og PDF í einum fullvalda evrópskum skrifstofupakka ásamt pósti, skýjaskrám, dagatali og myndfundum. Opnaðu og vistaðu Word-, Excel-, PowerPoint- og OpenDocument-skrár í vafra eða innfæddum forritum.',
  'office.note': 'Ókeypis einstaklingsáætlun (5 GB, ekkert kort). Eigin vél. 100% ESB-innviðir.',
  'office.apps.title': 'Fjórir skrifstofritlar og allt vinnusvæðið',
  'office.apps.subtitle':
    'Hver ritill er skrifaður frá grunni af Sytue og vistar sjálfkrafa í evrópska Drive-inu þínu með útgáfusögu og samvinnu í rauntíma.',
  'office.apps.docs.summary':
    'Ritvinnsla með stílum, töflum, tilvísunum, bréfblöndun, breytingaskráningu og útflutningi í DOCX, ODT og PDF.',
  'office.apps.sheets.summary':
    'Töflureiknir með formúlum, veltitöflum, línuritum, Leysara, fjölvum og fullri samhæfni við XLSX, ODS og PDF.',
  'office.apps.slides.summary':
    'Kynningar með þemum skipulagsheildar, SmartArt, kynningaryfirliti og útflutningi í PPTX, ODP og PDF.',
  'office.apps.pdf.summary':
    'Innfæddur PDF-lesari og ritill: athugasemdir, eyðublöð, undirskriftir, varanleg afmáun og síðustjórnun.',
  'office.connected.title': 'Restin af skrifstofunni, innbyggð frá upphafi',
  'office.compat.title': 'Opin snið og raunveruleg skrifstofusamhæfni',
  'office.compat.subtitle':
    'Vinndu hnökralaust með Microsoft Office- og OpenDocument-skrár án þess að fórna evrópsku gagnafullveldi eða opnum stöðlum.',
  'office.compat.colApp': 'Forrit',
  'office.compat.colRole': 'Skrifstofuhlutverk',
  'office.compat.colFormats': 'Samhæfð snið og staðlar',
  'office.compat.docsRole': 'Textaskjöl',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Töflureiknar',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Kynningar',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-skjöl',
  'office.compat.pdfFormats': 'PDF (ISO 32000), eyðublöð, athugasemdir, undirskriftir, afmáun',
  'office.compat.suiteRole': 'Póstur, skrár, dagatal og tengiliðir',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — flutningur frá Microsoft 365 og Google Workspace',
  'office.pillars.title': 'Af hverju Sytue sem evrópskur skrifstofupakki',
  'office.pillars.engine.title': 'Eigin evrópsk skrifstofuvél',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos og CertiPDF eru frumsamin forrit skrifuð frá grunni í ESB af Sytue Projects, S.L. — ekki endurmerkt útgáfa af vél þriðja aðila.',
  'office.pillars.eu.title': '100% hýst í Evrópusambandinu',
  'office.pillars.eu.body':
    'Öll gögn dvelja á evrópskum svæðum Scaleway (París og Amsterdam) og á eigin svæði okkar í Madríd samkvæmt GDPR, án undirvinnsluaðila utan EES og án auglýsingasniða.',
  'office.pillars.native.title': 'Vefur og raunveruleg innfædd forrit',
  'office.pillars.native.body':
    'Vinndu í hvaða vafra sem er eða settu upp innfædd skjáborðsforrit fyrir Windows, macOS, Ubuntu og Linux og farsímaforrit fyrir iOS og Android.',
  'office.pillars.migration.title': 'Aðstoðaður flutningur og eigin geymsla',
  'office.pillars.migration.body':
    'Færðu póst, skrár, dagatöl og tengiliði frá Microsoft 365 eða Google Workspace, eða tengdu Google Drive, Microsoft OneDrive, Nextcloud, S3 eða staðbundið NAS.',
  'office.faq.title': 'Algengar spurningar um evrópska skrifstofupakka Sytue',
  'office.faq.q1': 'Hvað felst í evrópskum skrifstofupakka Sytue One?',
  'office.faq.a1':
    'Sytue One sameinar fjóra frumsamda ritla — Sytue Docus (skjöl), Sytue Calcus (töflureikni), Sytue Diapos (kynningar) og Sytue CertiPDF (PDF) — ásamt Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms og Sytue ID með einni innskráningu.',
  'office.faq.q2':
    'Er pakkinn samhæfður við Microsoft Office (Word, Excel, PowerPoint) og OpenDocument?',
  'office.faq.a2':
    'Já. Docus, Calcus og Diapos opna, breyta og flytja út bæði Microsoft Office-snið (DOCX, XLSX, PPTX) og OpenDocument (ODT, ODS, ODP) auk PDF. CertiPDF vinnur innfætt með ISO 32000 PDF.',
  'office.faq.q3': 'Er þessi evrópski skrifstofupakki ókeypis eða hvað kostar hann?',
  'office.faq.a3':
    'Boðið er upp á varanlega ókeypis áætlun fyrir einn einstakling með 5 GB geymslu án korts og tímamarka. Fyrir samtök kostar Pro 5 € á mann á mánuði (200 GB, 50% afsláttur fyrir menntastofnanir) og Enterprise 25 € á mann á mánuði (1 TB), án VSK.',
  'office.faq.q4': 'Hvernig er skrifstofuvél Sytue frábrugðin öðrum evrópskum pökkum?',
  'office.faq.a4':
    'Sytue endurpakkar ekki og greinir ekki frá vélum þriðja aðila. Hver ritill — Docus, Calcus, Diapos og CertiPDF — og hver þjónusta er frumsamin evrópsk hugbúnaðarsmíð á opnum stöðlum.',
  'office.faq.q5': 'Hvar eru skjöl geymd og hvernig er farið eftir GDPR?',
  'office.faq.a5':
    'Allir rekstrarinnviðir og geymslur eru eingöngu innan Evrópusambandsins: Scaleway-svæði í París (fr-par) og Amsterdam (nl-ams) auk eigin svæðis í Madríd (Spáni). Gögn eru dulkóðuð í flutningi (TLS 1.3) og í hvíld, aldrei seld og aldrei notuð til auglýsinga eða þjálfunar gervigreindar.',
  'office.faq.q6': 'Virkar þetta í vafra og sem skjáborðsforrit á Windows, macOS og Linux?',
  'office.faq.a6':
    'Já. Allur pakkinn virkar í nútímalegum vöfrum með samvinnu í rauntíma og býður einnig upp á innfædd uppsetningarforrit fyrir Windows, macOS, Ubuntu/Debian og Linux ásamt iOS- og Android-forritum.',
  'office.faq.q7': 'Hvernig getur skipulagsheild flutt sig frá Microsoft 365 eða Google Workspace?',
  'office.faq.a7':
    'Sytue Admin býður upp á flutningstól fyrir póst, skrár, dagatöl og tengiliði frá Microsoft 365 eða Google Workspace, og í öllum áætlunum er einnig hægt að tengja Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 eða staðbundið NAS.',
};
