/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const is: AppCatalog<typeof en> = {
  'skip.content': 'Fara í efni',
  'nav.products': 'Vörur',
  'nav.sovereignty': 'Fullveldi',
  'nav.standards': 'Opnir staðlar',
  'nav.pricing': 'Verð',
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
    'Vinnslusamningur, skrá yfir vinnslustarfsemi, verklag fyrir beiðnir hinna skráðu og varðveislutími. Dulkóðað í flutningi (TLS 1.3) og í geymslu.',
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
  'grid.discover': 'Kynna sér',
  'product.mail.blurb': 'Einkapóstur frá Evrópu yfir JMAP — án rekjara og án auglýsinga.',
  'product.drive.blurb': 'Skrár og samvinna undir þínu eigin vörumerki.',
  'product.docs.blurb': 'Skjöl, töflureiknar og glærur með samtímis ritvinnslu í rauntíma.',
  'product.calendar.blurb': 'CalDAV-dagatal tengt við restina af pakkanum.',
  'product.contacts.blurb': 'CardDAV-tengiliðir, sameiginlegir í öllu fyrirtækinu.',
  'product.notes.blurb': 'Glósubækur sem rúma hvað sem er: texta, skrár, viðburði, heil skjöl.',
  'product.photos.blurb':
    'Myndasafn og myndvinnsla: frumritin í Drive, breytingarnar sem uppskrift.',
  'product.rooms.blurb': 'Rásir, skilaboð og myndsímtöl teymisins á einum stað.',
  'product.cast.blurb':
    'Myndbönd eftir pöntun og bein útsending: hlaða upp, senda út og deila, í ESB.',
  'product.pages.blurb':
    'Vefsíður og netverslanir fyrir fyrirtækið þitt, hannaðar eftir þínu höfði og birtar í ESB.',
  'product.bases.blurb':
    'Sameiginlegar venslatöflur fyrir viðskiptavini, pantanir eða birgðir, í ESB.',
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
  'product.mail.p1': 'Hraðvirkt innhólf með þráðum, merkjum, síum og leit.',
  'product.mail.p2': 'Hengdu við skrár beint úr Sytue Drive.',
  'product.mail.p3': 'Breyttu tölvupósti í viðburð í Calendar.',
  'product.mail.p4':
    'Dulkóðað í flutningi (TLS 1.3). Innviðir Sytue eru innan ESB. Staðsetning ytri þjónustu fer eftir þjónustuveitanda hennar.',
  'product.drive.tagline': 'Skrárnar þínar og samvinna undir vörumerki fyrirtækisins.',
  'product.drive.standard': 'WebDAV (opinn staðall)',
  'product.drive.p1':
    'Hladdu upp, skipuleggðu og deildu með stýrðum tenglum (heimildir og gildistími).',
  'product.drive.p2': 'Forskoðun skjala og mynda beint á síðunni.',
  'product.drive.p3': 'Hengdu við í Mail án þess að afrita skrána.',
  'product.drive.p4': 'Geymsla byggð á S3 á evrópskum svæðum.',
  'product.docs.tagline': 'Skjöl, töflureiknar og glærur með samtímis ritvinnslu í rauntíma.',
  'product.docs.standard': 'Samtímis ritvinnsla í rauntíma',
  'product.docs.p1': 'Skrifið saman, með viðveru í beinni og breytingum samstundis.',
  'product.docs.p2': 'Töflureiknar með formúlum og skilyrtu sniði.',
  'product.docs.p3': 'Kynningar sem bera vörumerkið þitt.',
  'product.docs.p4': 'Allt vistað í evrópska Drive-inu þínu.',
  'product.calendar.tagline': 'Dagatalið þitt, tengt við restina af pakkanum.',
  'product.calendar.standard': 'CalDAV (opinn staðall)',
  'product.calendar.p1': 'Dags-, viku- og mánaðaryfirlit.',
  'product.calendar.p2': 'Endurteknir viðburðir og áminningar.',
  'product.calendar.p3': 'Búðu til viðburði beint úr tölvupósti í Mail.',
  'product.calendar.p4': 'Virkar með hvaða CalDAV-biðlara sem er.',
  'product.contacts.tagline': 'Tengiliðir fyrirtækisins, sameiginlegir og flytjanlegir.',
  'product.contacts.standard': 'CardDAV (opinn staðall)',
  'product.contacts.p1': 'Sameiginleg nafnaskrá fyrir allt fyrirtækið.',
  'product.contacts.p2': 'Innflutningur og útflutningur á vCard-sniði.',
  'product.contacts.p3': 'Sameinaðu tvítekningar án þess að tapa gögnum.',
  'product.contacts.p4': 'Virkar með hvaða CardDAV-biðlara sem er.',
  'product.notes.tagline': 'Allt sem þú vilt geyma, á einum stað og í þínum höndum.',
  'product.notes.standard': 'Eigið líkan á opnum stöðlum (eigið REST-API)',
  'product.notes.p1': 'Hreiðraðar glósubækur á frjálsum striga, í dálkum eða sem listi.',
  'product.notes.p2':
    'Glósur af öllu tagi: texti, verkefni, tenglar, skrár, viðburðir úr Calendar, skjöl úr Docs.',
  'product.notes.p3': 'Enda-til-enda dulkóðun: lykilsetningin fer aldrei úr vafranum þínum.',
  'product.notes.p4': 'Þú ræður hvað fer í leitina — og hvað aldrei.',
  'product.rooms.tagline': 'Rásir, skilaboð og myndsímtöl teymisins, sameinuð.',
  'product.rooms.standard': 'Skilaboð og símtöl í rauntíma',
  'product.rooms.p1': 'Rásir eftir teymum eða verkefnum.',
  'product.rooms.p2': 'Myndsímtal innbyggt í hverja rás.',
  'product.rooms.p3': 'Tilvísanir og tilkynningar sameinaðar í öllum pakkanum.',
  'product.rooms.p4': 'Leitanlegur ferill hvaðan sem er í Sytue One.',
  'product.cloud.p4': 'Eigin lén með sjálfvirku TLS.',
  'product.cloud.p3': 'S3-geymsla og föll í umsjón.',
  'product.cloud.p2': 'Postgres-gagnagrunnur með sjálfvirku REST-API.',
  'product.cloud.p1': 'Forskoðun fyrir hverja PR og tafarlaus afturköllun.',
  'product.cloud.standard': 'PaaS byggt fyrir Kubernetes',
  'product.cloud.tagline': 'Kóðinn þinn í loftinu og gögnin þín í umsjón, innan Evrópusambandsins.',
  'product.id.tagline': 'Eitt auðkenni fyrir allan pakkann. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (opinn staðall)',
  'product.id.p1': 'Ein innskráning í allar vörur.',
  'product.id.p2': 'MFA og aðgangslyklar (WebAuthn).',
  'product.id.p3': 'Sjálfvirk úthlutun (SCIM) úr notendaskránni þinni.',
  'product.id.p4': 'Prófíll og öryggi á einum stað.',
  'product.one.tagline': 'Allt Sytue One í einum smelli, um sömu dyr.',
  'product.one.standard': 'Ein innskráning (Sytue ID) fyrir allan pakkann',
  'product.one.p1': 'Ræsiforrit með öllum forritunum þínum og þeim sem fyrirtækið tengir.',
  'product.one.p2': 'Leit í öllum pakkanum (⌘K) af hvaða skjá sem er.',
  'product.one.p3':
    'Dagskrá dagsins og ólesinn póstur á forsíðunni, við hlið þess nýjasta í pakkanum og tilkynninganna þinna.',
  'product.one.p4': 'Tengdu tækin þín og sæktu innbyggðu forritin.',
  'product.sheets.tagline': 'Tölur sem skipta máli, í töflu sem vinnur með þér.',
  'product.sheets.standard': 'ODF/OOXML-snið og samtímis ritvinnsla í rauntíma',
  'product.sheets.p1': 'Formúlur, skilyrt snið og gagnasannprófun.',
  'product.sheets.p2': 'Sæktu ytri gögn og keyrðu fyrirspurnir án þess að fara úr töflunni.',
  'product.sheets.p3': 'Gröf, smágröf, sneiðar og gagnatöflur.',
  'product.sheets.p4': 'Útflutningur í ODS og XLSX; opnaðu Excel-skrár.',
  'product.slides.tagline': 'Segðu söguna; glæran fylgir með.',
  'product.slides.standard': 'ODF/OOXML-snið og samtímis ritvinnsla í rauntíma',
  'product.slides.p1': 'Kynningarþemu með auðkenni fyrirtækisins.',
  'product.slides.p2': 'Kynnisyfirlit með glósum og næstu glæru.',
  'product.slides.p3': 'Myndir, form, gröf og SmartArt.',
  'product.slides.p4': 'Útflutningur í ODP, PPTX og PDF; opnaðu PowerPoint-skrár.',
  'product.pdf.tagline': 'PDF frá upphafi til enda, í vafranum þínum.',
  'product.pdf.standard': 'PDF (ISO 32000) með stöðluðum athugasemdum og eyðublöðum',
  'product.pdf.p1': 'Auðkenndu, undirstrikaðu, skrifaðu athugasemdir og teiknaðu á skjalið.',
  'product.pdf.p2': 'Eyðublöð: fylltu út reiti eða búðu til þína eigin.',
  'product.pdf.p3': 'Sameinaðu, taktu út, snúðu, tölusettu og settu vatnsmerki.',
  'product.pdf.p4': 'Undirskriftaspjald, varanleg yfirstrikun og lykilorðsvarin skjöl.',
  'product.console.tagline': 'Stjórnaðu pakkanum án þess að yfirgefa einn skjá.',
  'product.console.standard': 'SCIM, SAML og OpenID Connect (opnir staðlar)',
  'product.console.p1': 'Fólk, hópar (líka breytilegir) og hlutverk.',
  'product.console.p2': 'SSO með þinni þjónustuveitu og úthlutun með SCIM.',
  'product.console.p3': 'Reglur um skilyrtan aðgang, tæki og forréttindaaðgangur með samþykki.',
  'product.console.p4':
    'Endurskoðunarskrá sem hægt er að flytja í SIEM-kerfið þitt, og lagaleg varðveisla.',
  'product.erp.tagline': 'Allt ERP-kerfið, með líkanaskrána sem gagnaskrá.',
  'product.erp.standard': 'Tvíhliða bókhald, JSON-líkanaskrá og eitt REST-API',
  'product.erp.p1':
    'Tuttugu og fjórar einingar og þrjátíu og sex líkön: tengiliðir, sala, innkaup, birgðir, framleiðsla, reikningagerð, bókhald, verkefni og mannauður.',
  'product.erp.p2':
    'Að bæta við einingu þýðir að skrifa JSON-skrá: enginn flutningur, engin ný leið og engin vinna við viðmótið.',
  'product.erp.p3':
    'Upphæðir eru geymdar í heilum sentum, aldrei sem fleytitölur, og gagnagrunnurinn tryggir jafnvægið.',
  'product.erp.p4':
    'Bókaðar færslur eru ósnertanlegar: þær eru leiðréttar með nýrri færslu, og það skilur höfuðbók frá töflureikni.',
  'product.one.f1':
    'Ræsiforrit með forritum pakkans og forritum þriðju aðila sem fyrirtækið tengir.',
  'product.one.f2':
    'Flýtiaðgerðir: skrifa tölvupóst, nýtt skjal, hlaða upp í Drive, búa til viðburð.',
  'product.one.f3': 'Nýlegt í pakkanum: það síðasta úr Drive, Docus, Mail eða Rooms.',
  'product.one.f4': 'Almenn leit með ⌘K eða Ctrl K, með niðurstöðum úr öllum forritum.',
  'product.one.f5': 'Tilkynningamiðstöð og viðvera sameiginleg í öllum pakkanum.',
  'product.one.f6':
    'Tengdu tækin þín: prófíll fyrir iPhone og Mac, Android og tölvu, í tveimur skrefum.',
  'product.one.f7': 'Niðurhal á innbyggðum forritum fyrir tölvu og farsíma.',
  'product.one.f8': 'Móttökuleiðsögn sem undirbýr fyrirtækið án handbóka.',
  'product.mail.f1': 'Samtalsþræðir með lestri, svari og áframsendingu í einum smelli.',
  'product.mail.f2': 'Möppur, lituð merki og leit með virkjum (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Sjálfvirkar reglur sem setja póst í safn, merkja hann eða færa um leið og hann berst.',
  'product.mail.f4': 'Tímasett sending og „Afturkalla sendingu“.',
  'product.mail.f5': 'Undirskriftir, samnefni netfanga og sjálfvirkt fjarvistarsvar.',
  'product.mail.f6': 'Sameiginleg og framseld pósthólf með heimildum til að lesa og senda.',
  'product.mail.f7': 'Ritill með sniðnum texta og viðhengjum úr Sytue Drive án afritunar skráa.',
  'product.mail.f8': 'Ytra efni er sjálfgefið lokað: enginn fær að vita hvenær þú opnar tölvupóst.',
  'product.mail.f9': 'Undirritaður póstur (PGP og S/MIME) er greindur og merktur; TLS í flutningi.',
  'product.mail.f10':
    'Aðgangur líka úr Thunderbird, Outlook, Apple Mail eða símanum, með forritalykilorðum.',
  'product.mail.f11':
    'Netföng sem merki, nafnaskrá Contacts í einum smelli og viðvörun ef þú skrifar „í viðhengi“ án þess að hengja neitt við.',
  'product.mail.f12':
    'Reglur beint úr opnum tölvupósti, tæmdu ruslið í einu og flýtilyklar með „?“.',
  'product.drive.f1': 'Drifið mitt, teymisdrif, deilt með mér, nýlegt, eftirlæti og rusl.',
  'product.drive.f2': 'Dragðu til að hlaða upp; möppur, færa, afrita, endurnefna og velja margt.',
  'product.drive.f3':
    'Deilitenglar með tveimur stigum (skoða eða breyta), lykilorði og gildistíma.',
  'product.drive.f4': 'Útgáfuferill með endurheimt.',
  'product.drive.f5': 'Forskoðun skjala, mynda og PDF-skjala án niðurhals.',
  'product.drive.f6':
    'Opnaðu og breyttu skrifstofuskjölum í Docus, Calcus og Diapos; PDF í CertiPDF.',
  'product.drive.f7': 'Næmismerki sem loka á opinbera tengla þar sem þeir eiga ekki heima.',
  'product.drive.f8': 'Deildu í rás í Rooms eða hengdu við í Mail án þess að afrita skrána.',
  'product.drive.f9': 'WebDAV-aðgangur og tölvuforrit til að sjá skrárnar þínar í tölvunni.',
  'product.drive.f10': 'S3-geymsla á evrópskum svæðum, með kvótann alltaf sýnilegan.',
  'product.docs.f1':
    'Samtímis ritvinnsla í rauntíma, með viðveru og án þess að rekast hvert á annað.',
  'product.docs.f2': 'Borði með flipum: Heim, Setja inn, Tilvísanir, Póstsendingar og Yfirferð.',
  'product.docs.f3': 'Töflur, myndir, form, SmartArt, gröf, tákn og vatnsmerki.',
  'product.docs.f4': 'Tilvísanir: efnisyfirlit, neðanmálsgreinar, tilvitnanir og heimildaskrá.',
  'product.docs.f5': 'Póstsendingar: gagnasamruni fyrir bréf og merkimiða.',
  'product.docs.f6': 'Athugasemdaþræðir, yfirferð breytinga og útgáfur.',
  'product.docs.f7':
    'Valfrjáls gervigreindaraðstoð til að umorða, þýða eða draga saman, aðeins ef fyrirtækið kveikir á henni.',
  'product.docs.f8': 'Útflutningur í ODT, DOCX og PDF; opnaðu Word-skrár úr Drive.',
  'product.docs.f9': 'Síðuhausar, síðufætur, blaðsíðutal og endurnýtanlegar einingar.',
  'product.docs.f10': 'Sjálfvirk vistun í evrópska Drive-inu þínu, með ferli.',
  'product.docs.f11':
    'Niðurhal af forsíðunni sem PDF, HTML, Markdown, OpenDocument eða Microsoft Office.',
  'product.sheets.f1': 'Formúlur með samhengishjálp og tafarlausum endurreikningi.',
  'product.sheets.f2': 'Skilyrt snið, gagnasannprófun og talnasnið eftir staðarstillingum.',
  'product.sheets.f3': 'Gröf af ýmsum gerðum, smágröf og sneiðar.',
  'product.sheets.f4': 'Gagnatöflur með samtölum og röðun; veltitafla.',
  'product.sheets.f5': 'Ytri gögn: tengdu gagnaveitu og keyrðu fyrirspurnir úr töflunni.',
  'product.sheets.f6': 'Leysir til að finna gildið sem nær markmiði.',
  'product.sheets.f7': 'Fjölvar til að sjálfvirknivæða endurtekin verkefni.',
  'product.sheets.f8': 'Samvinna í rauntíma með viðveru og athugasemdum.',
  'product.sheets.f9': 'Síur, sneiðar og leit innan töflunnar.',
  'product.sheets.f10': 'Útflutningur í ODS, XLSX og PDF; opnaðu Excel-skrár úr Drive.',
  'product.slides.f1': 'Þemu og litaspjöld í samræmi við vörumerki fyrirtækisins.',
  'product.slides.f2': 'Strigi með formum, myndum, gröfum, SmartArt og tengilínum.',
  'product.slides.f3': 'Kynntu á öllum skjánum með kynnisyfirliti og glósum.',
  'product.slides.f4': 'Samvinna í rauntíma með viðveru og athugasemdum.',
  'product.slides.f5': 'Glærur með bakgrunnum, veggspjöldum og útlitum.',
  'product.slides.f6': 'Útflutningur í ODP, PPTX og PDF.',
  'product.slides.f7': 'Opnaðu PowerPoint-skrár úr Drive.',
  'product.slides.f8': 'Sjálfvirk vistun með útgáfum.',
  'product.pdf.f1':
    'Hraðvirkur skoðari með efnisyfirliti, smámyndum, leit og aðdrætti að síðu eða breidd.',
  'product.pdf.f2':
    'Athugasemdir: auðkenna, undirstrika, yfirstrika, skrifa athugasemdir, teikna, form, örvar og stimplar.',
  'product.pdf.f3': 'Textareitir, mælingar og skjámyndir af svæðum.',
  'product.pdf.f4': 'Eyðublöð: fylltu út reiti sem fyrir eru eða bættu við þínum eigin.',
  'product.pdf.f5': 'Spjald til að undirrita skjöl.',
  'product.pdf.f6':
    'Varanleg yfirstrikun: það sem þú merkir hverfur úr skránni, ekki bara úr yfirlitinu.',
  'product.pdf.f7':
    'Síður: sameina, taka út, eyða, snúa, tölusetja (líka Bates), síðuhausar og síðufætur.',
  'product.pdf.f8': 'Vatnsmerki, bakgrunnur og lýsigögn sem hægt er að breyta.',
  'product.pdf.f9': 'Lykilorðsvarin skjöl og heimildir.',
  'product.pdf.f10': 'Upplestur og athugasemdaþræðir.',
  'product.calendar.f1':
    'Mánaðar-, viku-, dags- og dagskráryfirlit, með litlu dagatali og „Í dag“.',
  'product.calendar.f2':
    'Dagleg, vikuleg eða mánaðarleg endurtekning með lokum; breyttu aðeins þessum, þessum og þeim næstu, eða öllum.',
  'product.calendar.f3': 'Áminningar fyrir hvern viðburð og tilkynningar innan pakkans.',
  'product.calendar.f4': 'Boð með svari (mæti, kannski, nei) og eftirfylgni.',
  'product.calendar.f5': '„Finna tíma“ sem hentar öllum sem er boðið.',
  'product.calendar.f6': 'Bókanleg herbergi og tilföng með lausum tímum.',
  'product.calendar.f7': 'Sameiginleg dagatöl með heimildum og dagatöl sem deilt er með þér.',
  'product.calendar.f8': 'Áskrift að ytri dagatölum (ICS) og nokkur dagatöl með litakóðum.',
  'product.calendar.f9': 'Búðu til viðburð úr skilaboðum í Mail eða úr glósu.',
  'product.calendar.f10':
    'Virkar með hvaða CalDAV-biðlara sem er: Apple Calendar, Thunderbird og fleiri.',
  'product.calendar.f11':
    'Tvítaktu viðburð eða afritaðu hann í dagatalið þitt og sæktu hann sem .ics fyrir fólk utan Sytue.',
  'product.contacts.f1': 'Nafnaskrár, þar á meðal sameiginleg nafnaskrá fyrirtækisins.',
  'product.contacts.f2':
    'Fullkomið spjald: símanúmer, netföng, heimilisföng, fyrirtæki, afmælisdagur, glósur og mynd.',
  'product.contacts.f3': 'Merki og eftirlæti til að flokka og finna.',
  'product.contacts.f4': 'Greining og sameining tvítekninga án þess að tapa gögnum.',
  'product.contacts.f5':
    'Innflutningur og útflutningur á vCard og CSV; útflutningur á stökum tengilið.',
  'product.contacts.f6': 'Fjöldaaðgerðir og rusl með endurheimt.',
  'product.contacts.f7': 'Tafarlaus leit og sjálfvirk útfylling meðan þú skrifar í Mail.',
  'product.contacts.f8': 'Virkar með hvaða CardDAV-biðlara sem er.',
  'product.contacts.f9':
    'Væntanlegir afmælisdagar úr nafnaskránni, með afmælum mánaðarins merktum.',
  'product.contacts.f10':
    'Búðu til fund með tengilið eða afritaðu netfang tengiliðarins án þess að fara af spjaldinu.',
  'product.notes.f1':
    'Hreiðraðar glósubækur með tákni og lit; þrjú útlit: frjálst, dálkar og listi.',
  'product.notes.f2':
    'Tólf tegundir glósa: texti, verkefni, tenglar, litur, mynd og tilvísanir í Drive, Docus, Calendar, Rooms og aðrar glósur.',
  'product.notes.f3': 'Ritill með sniði (feitletrun, listar, tenglar) sem vistar þegar þú ferð út.',
  'product.notes.f4': 'Merki, festa, tvítaka, færa milli glósubóka, flokka og draga á striganum.',
  'product.notes.f5':
    'Sýnileiki fyrir hverja glósubók: einkamál, persónuleg, fyrirtæki eða opinber tengill.',
  'product.notes.f6': 'Dulkóðun í vafranum fyrir viðkvæmar glósubækur: Sytue getur ekki lesið þær.',
  'product.notes.f7': 'Þú ræður hvaða glósubækur fara í leit pakkans.',
  'product.notes.f8': 'Baktenglar: sjáðu hvaða glósur vísa á þessa.',
  'product.notes.f9': 'Fluttu heila glósubók út í HTML, PDF, Markdown og fleira; fluttu inn afrit.',
  'product.notes.f10': 'Deildu glósu í rás í Rooms; slepptu eða límdu til að búa til glósur.',
  'product.notes.f11':
    'Töflur í ritlinum og Markdown-flýtileiðir meðan þú skrifar: „- “, „# “, „> “ og „```“.',
  'product.notes.f12':
    'Færðu glósu í aðra glósubók, fluttu út staka glósu og raðaðu glósubókinni eins og þér hentar.',
  'product.photos.tagline':
    'Myndirnar þínar, í röð og reglu og eftir þínum smekk, án þess að fara frá Evrópu.',
  'product.photos.standard': 'Frumrit í Sytue Drive; myndvinnsluvél í vafranum þínum',
  'product.photos.p1': 'Tímalína eftir mánuðum með leit eftir nafni.',
  'product.photos.p2': 'Albúm með forsíðumynd; skoðun á öllum skjánum.',
  'product.photos.p3': 'Ritill fyrir birtu, lit, snúning, speglun og skurð, í rauntíma.',
  'product.photos.p4': 'Hver breyting er uppskrift: frumritið er aldrei snert.',
  'product.photos.f1': 'Tímalína flokkuð eftir mánuðum, með leit eftir nafni og skörpum smámyndum.',
  'product.photos.f2':
    'Albúm: búa til, endurnefna, velja forsíðumynd, bæta við úr skoðaranum og fjarlægja.',
  'product.photos.f3': 'Skoðari á öllum skjánum með leiðsögn á lyklaborði.',
  'product.photos.f4':
    'Ritill með fjórum sleðum (lýsing, birtuskil, litmettun, litahiti), snúningi og speglun.',
  'product.photos.f5': 'Dragðu til að skera og flýtilyklar; forskoðun á GPU með CPU til vara.',
  'product.photos.f6':
    'Hver breyting er uppskrift sem geymd er sér: frumritinu í Drive er aldrei breytt.',
  'product.photos.f7':
    'Útflutningur í fullri upplausn, unninn á þjóninum með sömu formúlum og í forskoðuninni.',
  'product.photos.f8': 'Rusl með endurheimt.',
  'product.photos.f9':
    'Frumritin eru í Sytue Drive-inu þínu; afleiddar útgáfur eru skyndiminni sem hægt er að endurgera.',
  'product.photos.f10': 'EXIF-gögn lesin úr skránni sjálfri; allt innan Evrópusambandsins.',
  'product.photos.f11': 'Val á mörgum eftir mánuðum: í nýtt albúm, í ruslið eða niðurhal í einu.',
  'product.photos.f12':
    'Skyggnusýning, full stærð, snúningur úr skoðaranum og skurður með föstu hlutfalli.',
  'product.rooms.f1': 'Opnar rásir og einkarásir í flokkum; bein skilaboð og hópar.',
  'product.rooms.f2': 'Þræðir, viðbrögð, tilvísanir, festingar, vistuð skilaboð og drög.',
  'product.rooms.f3':
    'Snið með „Aa“-stiku og flýtileiðum: feitletrað, skáletrað, kóði, tilvitnanir, listar og tenglar.',
  'product.rooms.f4': 'Viðhengi, myndir, GIF og sérsniðin tjáningartákn; skrár úr Drive.',
  'product.rooms.f5': 'Tímasett sending, forgangur, lesstaðfesting og „séð af“.',
  'product.rooms.f6': 'Skástrikaskipanir og spjöld: kannanir og verkefni sem hægt er að úthluta.',
  'product.rooms.f7':
    'Myndsímtöl innan rásarinnar: myndavél, skjár, rétt upp hönd, spjall og upptaka.',
  'product.rooms.f8': 'Tímasettir fundir og boðstenglar.',
  'product.rooms.f9': 'Vélmenni, vefkrókar og samþættingar við önnur verkfæri.',
  'product.rooms.f10': 'Viðvera og sérsniðin staða; tilkynningastillingar fyrir hverja rás.',
  'product.rooms.f11': 'Leitaðu í ferlinum, líka úr öllum pakkanum.',
  'product.rooms.f12': 'Rauntími yfir WebSocket, með endurtengingu og án glataðra skilaboða.',
  'product.rooms.f13': 'Hröð rásaskipti með Ctrl+G, merkja allt sem lesið og flýtilyklar með „?“.',
  'product.cast.tagline':
    'Myndböndin þín og beinu útsendingarnar þínar, eftir pöntun og í rauntíma, án þess að yfirgefa Evrópu.',
  'product.cast.standard': 'HLS-spilun í vafranum; RTMP-inntak úr hvaða útsendingarforriti sem er',
  'product.cast.p1':
    'Hladdu upp myndbandi og það er umkóðað í nokkrum gæðum fyrir hvaða skjá sem er.',
  'product.cast.p2':
    'Farðu í beina útsendingu úr útsendingarforriti, úr vafranum eða úr forritinu.',
  'product.cast.p3':
    'Fjögur sýnileikastig: opinbert, óskráð, fyrirtæki eða tilteknir einstaklingar.',
  'product.cast.p4': 'Spjall í beinni og athugasemdir, með grunnstýringu þess sem birtir.',
  'product.cast.f1': 'Hladdu upp myndböndum allt að 8 GiB; upprunalega skráin er geymd.',
  'product.cast.f2': 'Aðlagandi spilun í þremur gæðum; vafrinn velur þau bestu.',
  'product.cast.f3':
    'Bein útsending úr útsendingarforriti um RTMP, með straumlykli fyrir hvern einstakling.',
  'product.cast.f4':
    'Í beinni úr vafranum eða forritinu: myndavél og hljóðnemi. Skjádeiling í studdum vöfrum, tölvukerfum og Android; ekki í boði í iOS/iPadOS-forritinu.',
  'product.cast.f5': 'Upptökur af beinum útsendingum verða sjálfkrafa að myndböndum eftir pöntun.',
  'product.cast.f6': 'Opinber forsíða og rás fyrir hvert fyrirtæki, skráanlegar í leitarvélum.',
  'product.cast.f7':
    'Óskráðir tenglar, myndbönd aðeins fyrir fyrirtækið eða aðgangur fyrir tiltekna einstaklinga eftir @notandanafni.',
  'product.cast.f8':
    'Spjall í beinni og athugasemdir í þráðum, stýrt af þeim sem birtir og stjórnendum fyrirtækisins.',
  'product.cast.f9': 'Innfellanlegur spilari og oEmbed fyrir opinber og óskráð myndbönd.',
  'product.cast.f10':
    'Geymslan telst með í kvóta þínum í Sytue Drive; allt innan Evrópusambandsins.',
  'product.cast.f11':
    '„Hlaða upp í Cast“ úr Sytue Drive: afrit af myndbandinu fer í Cast og skráin verður áfram í Drive.',
  'product.pages.tagline':
    'Vefsíða fyrirtækisins þíns og netverslun þess, hannaðar í sjónrænum ritli og birtar án þess að fara úr Evrópu.',
  'product.pages.standard':
    'Kyrrstætt, aðgengilegt HTML og CSS án vafrakaka þriðju aðila; útflutningur í Astro',
  'product.pages.p1':
    'Sjónrænn ritill með römmum sem aðlaga sig sjálfir að tölvu, spjaldtölvu og síma.',
  'product.pages.p2':
    'Tíu sniðmát eftir atvinnugreinum, með raunverulegum textum og ljósmyndum í almenningseigu.',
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
  'product.bases.tagline':
    'Tengdar töflur til að halda utan um viðskiptavini, pantanir eða birgðir, með heimildum og skrá yfir hverja breytingu.',
  'product.bases.standard': 'Opin CSV og JSON; gagnagrunnurinn sjálfur tryggir skema og tengsl',
  'product.bases.p1':
    'Viðskiptavinir, pantanir eða birgðir í tengdum töflum, án þekkingar á gagnagrunnum.',
  'product.bases.p2': 'Deildu með stofnuninni þinni með því hlutverki sem þú velur.',
  'product.bases.p3': 'Hver breyting er skráð: hver gerði hana og hvað var áður.',
  'product.bases.p4': 'Gögnin þín haldast innan ESB og þú flytur þau út þegar þú vilt.',
  'product.bases.f1':
    'Töflur með reitum fyrir texta, tölu, dagsetningu, gátreit, eitt val og mörg val.',
  'product.bases.f2':
    'Tengsl milli taflna: tengdu pöntun við viðskiptavininn og gagnagrunnurinn leyfir ekki að tengingin rofni.',
  'product.bases.f3':
    'Breytanlegt rit með lyklaborði, læsilegt fyrir skjálesara og nothæft í síma.',
  'product.bases.f4': 'Heimildir á gagnagrunn og töflu: eigandi, ritstjóri, álitsgjafi og lesandi.',
  'product.bases.f5': 'Fluttu inn CSV-skrá sem nýja töflu og fluttu út í CSV eða JSON.',
  'product.bases.f6': 'Skrá yfir hverja breytingu: hver, hvaða færsla og reitur, fyrir og eftir.',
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
  'product.console.f9': 'Skjalaritill og rásir í Rooms sem hægt er að stjórna.',
  'product.console.f10': 'Stjórnarhættir: lagaleg varðveisla, næmismerki og lykilorðastefna.',
  'product.console.f11':
    'Endurskoðunarskrá með CSV-útflutningi og áframsendingu í SIEM-kerfið þitt; þjónustuannálar.',
  'product.console.f12': 'Eigið lén og vörumerki: merki fyrirtækisins og póstlén.',
  'product.id.f1':
    'Ein innskráning (OpenID Connect og OAuth 2.0 með PKCE) fyrir pakkann og forritin þín.',
  'product.id.f2': 'Aðgangslyklar (WebAuthn) og TOTP-MFA með endurheimtarkóðum.',
  'product.id.f3': 'Forritalykilorð fyrir IMAP og biðlara sem styðja ekki OIDC.',
  'product.id.f4': 'Setur og tæki: afturkallaðu eitt eða öll hin.',
  'product.id.f5': 'SAML-samband við þinn IdP, og Sytue sem SAML IdP fyrir önnur forrit.',
  'product.id.f6': 'Úthlutun með SCIM úr notendaskránni þinni.',
  'product.id.f7': 'Boð, staðfesting netfangs og endurheimt lykilorðs.',
  'product.id.f8': 'Prófíll fyrir iPhone og Mac (.mobileconfig) með einni snertingu.',
  'product.id.f9': 'Lykilorðastefnur og aðgangsreglur sem fyrirtækið setur.',
  'product.id.f10': 'Kvik skráning biðlara (DCR) og stöðluð uppgötvun.',
  'product.erp.f1':
    'Tuttugu og fjórar einingar og þrjátíu og sex líkön í einni þjónustu og einum gagnagrunni.',
  'product.erp.f2': 'Líkanaskráin er gögn: hver eining lýsir reitum sínum, stöðum og listadálkum.',
  'product.erp.f3':
    'Ný eining er ein JSON-skrá — ekkert DDL, enginn flutningur og engin töflulæsing.',
  'product.erp.f4': 'Eitt API fyrir öll þrjátíu og sex líkönin og eitt viðmót útbúið úr skránni.',
  'product.erp.f5': 'Tvíhliða bókhald með upphæðum í heilum sentum; ekki ein einasta fleytitala.',
  'product.erp.f6':
    'Gagnagrunnurinn kannar jafnvægið þegar færslan er staðfest, ekki kóði forritsins.',
  'product.erp.f7':
    'Lokaðar færslur eru óbreytanlegar: þeim er ekki hægt að breyta, eyða né bæta línum við þær.',
  'product.erp.f8':
    'Eitt fylgiskjal, ein færsla: endurtekin tilraun eða tveir opnir flipar geta ekki tvöfaldað tekjurnar.',
  'product.erp.f9':
    'Sameiginleg heiti eru til á öllum 26 tungumálunum, og óþýddur reitur kemur í veg fyrir að þjónustan ræsist.',
  'product.erp.f10':
    'Listar byggðir á vísum: fyrsta síðan af tuttugu þúsund línum berst á innan við millisekúndu.',
  'meta.downloads.title': 'Niðurhal — Sytue One fyrir tölvu og farsíma',
  'meta.downloads.description':
    'Innbyggð Sytue One-forrit fyrir macOS, Windows, Linux, iOS og Android. Allur pakkinn í tækinu þínu, með samþættingum hvers kerfis.',
  'downloads.overline': 'Forrit',
  'downloads.h1': 'Sytue One í tækinu þínu',
  'downloads.intro':
    'Raunveruleg forrit fyrir tölvu og farsíma: þau eru sett upp, eiga heima í Dock eða Start-valmyndinni, láta vita með kerfistilkynningum og opna skrár úr tækinu þínu.',
  'downloads.desktop.title': 'Tölva',
  'downloads.desktop.body':
    'Eitt innbyggt forrit fyrir hverja vöru, sem teiknar sitt eigið viðmót með skjákortinu: enginn vafri inni í því, svo það ræsist hratt og notar tilföng eins og kerfisforrit.',
  'downloads.apps.title': 'Bara það sem þú þarft',
  'downloads.apps.body':
    'Sytue One nær yfir allan vinnudaginn. Ef þú vilt aðeins drifið er hægt að setja Sytue Drive upp sérstaklega.',
  'downloads.includes': 'Inniheldur:',
  'downloads.mobile.title': 'Farsími',
  'downloads.mobile.body':
    'Innbyggð forrit fyrir iOS og Android, með kerfistilkynningum, deilingu og aðgangi að skrám og myndavél.',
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
  'meta.notFound.title': 'Síðan fannst ekki — Sytue One',
  'notFound.overline': 'Villa 404',
  'notFound.title': 'Þessi síða fannst ekki',
  'notFound.body': 'Tengillinn gæti hafa breyst. Farðu aftur á forsíðuna eða skoðaðu pakkann.',
  'notFound.home': 'Aftur á forsíðu',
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
  'seo.org.description':
    'Sytue One: fullvalda evrópski framleiðnipakkinn. Auðkenni, tölvupóstur, skrár, skjöl, dagatal, spjall, myndsímtöl og PaaS, 100% innan ESB.',
  'seo.org.slogan': 'Framleiðni þín, fullvalda og evrópsk.',
  'seo.software.description':
    'Fullvalda evrópskur framleiðnipakki: tölvupóstur (JMAP), skrár (WebDAV), sameiginleg skjöl, dagatal (CalDAV), tengiliðir (CardDAV), spjall, myndsímtöl og PaaS. SSO með Sytue ID.',
  'seo.software.f1': 'Ein innskráning (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Tölvupóstur, skrár, skjöl, dagatal, tengiliðir, spjall og myndsímtöl',
  'seo.software.f3': 'Vettvangur fyrir útgáfu og gögn í umsjón',
  'seo.software.f4': 'Gögn 100% innan ESB (Scaleway)',
  'seo.offer.description': 'Ókeypis prufa, ekkert kort nauðsynlegt.',
  'seo.downloads.description':
    'Innbyggð forrit Sytue One-pakkans fyrir tölvu (macOS, Windows, Linux) og farsíma (iOS, Android).',
  'home.pricing.personal.title': 'Ókeypis',
  'home.pricing.personal.freeStorage': '5 GB, fyrir einn einstakling',
  'home.pricing.personal.freeBody':
    'Tölvupóstur, skrár, myndir, skjöl, dagatal, tengiliðir, glósur og herbergi. Ekkert kort og engin tímamörk.',
  'home.pricing.personal.note':
    'Fyrirtækið þitt er netfangið þitt: engin stjórnun fyrirtækis og ekkert ERP, en allt annað, þar á meðal Sytue Admin fyrir samþættingar þínar og flutninga.',
  'home.pricing.personal.cta': 'Stofna ókeypis reikning',
  'grid.orgOnly': 'Aðeins fyrirtæki',
  'grid.enDesarrollo': 'Í þróun',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB á hvern notanda',
  'home.pricing.paidBody':
    'Fyrir fyrirtæki, og líka fyrir einn einstakling. Allur pakkinn, með Sytue ERP og Sytue Admin til að reka fyrirtækið þitt.',
  'home.pricing.thirdParty':
    'Allar áskriftir leyfa þér að tengja eigin geymslu: Google Drive, Microsoft OneDrive, S3-fötu (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV-þjón á borð við Nextcloud eða Internxt, eða NAS-drifið þitt í eigin húsnæði —án opinna gátta, í gegnum göng Sytue—. Afritun og endurheimt gagna sem geymd eru í tengdum geymslum er á ábyrgð viðskiptavinarins (þín) og Sytue® er leyst undan allri ábyrgð á gagnatapi í geymslum sem tengdar eru Sytue®.',
  'home.pricing.soon': 'Væntanlegt',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB á hvern notanda',
  'home.pricing.enterprise.support': 'Með Premium-aðstoð.',
  'home.pricing.education': 'Menntastofnanir: 50% afsláttur af Pro.',
};
