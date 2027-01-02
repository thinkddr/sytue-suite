/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fi: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Siirry sisältöön',
  'nav.office': 'Toimisto',
  'nav.breadcrumb': 'Murupolku',
  'nav.products': 'Tuotteet',
  'nav.sovereignty': 'Suvereniteetti',
  'nav.standards': 'Avoimet standardit',
  'nav.pricing': 'Hinnat',
  'footer.office': 'Eurooppalainen toimisto',
  'footer.pricing': 'Hinnat',
  'home.pricing.title': 'Kolme pakettia, koko kokonaisuus',
  'home.pricing.body':
    'Samat tuotteet kaikissa kolmessa: vain käyttäjäkohtainen tallennustila vaihtelee. Ei riisuttuja versioita.',
  'home.pricing.tax': 'alv 0 %',
  'home.pricing.per': '/Käyttäjä/Kuukausi',
  'home.pricing.cta': 'Ota yhteyttä myyntiin',
  'home.pricing.commitment.title': 'Sitoumus koko eliniäksi',
  'home.pricing.commitment.body':
    'Käyttäjäkohtainen hinta nousee 0,50 € joka neljäs vuosi eikä mitään muuta: koko eliniän. Tiedät sen liittymispäivästä alkaen, eikä se muutu.',
  'home.pricing.included.title': 'Yksi ainoa versio',
  'home.pricing.included.body':
    'Ei ominaisuuskohtaisia paketteja, ei tasoja, ei riisuttuja versioita: koko kokonaisuus sisältyy käyttäjäkohtaiseen hintaan, samoin ominaisuuksin kaikille.',
  'home.pricing.metered.title': 'Mitä laskutetaan erikseen',
  'home.pricing.metered.body': 'Lisätallennustila: käytön mukaan tai lohkoina.',
  'home.pricing.storage.title': 'Tallennustila on yhteinen',
  'home.pricing.storage.body':
    'Jokaisen henkilön kiintiö lisätään organisaation kiintiöön: minkä yksi jättää käyttämättä, sen muut saavat käyttöönsä. Käyttäjäkohtaista kiintiötä voi myös säätää organisaatiossa.',
  'home.pricing.more': 'Hinnat tarkemmin ja laskuri',
  'meta.pricing.title': 'Hinnat — Sytue One',
  'meta.pricing.description':
    'Kolme pakettia koko ohjelmistolla, hinta käyttäjää ja kuukautta kohden. Laske, mitä Sytue One maksaa organisaatiollesi.',
  'pricing.calc.title': 'Paljonko se maksaisi?',
  'pricing.calc.body': 'Valitse paketti ja kuinka moni sitä käyttää.',
  'pricing.calc.plan': 'Paketti',
  'pricing.calc.seats': 'Käyttäjien määrä',
  'pricing.calc.seatsHelp': 'Yksi käyttäjä jokaista omalla tilillä olevaa henkilöä kohden.',
  'pricing.calc.education': 'Oppilaitos',
  'pricing.calc.perUser': 'Käyttäjää kohden kuukaudessa',
  'pricing.calc.total': 'Yhteensä kuukaudessa',
  'nav.downloads': 'Lataukset',
  'nav.aria': 'Sivuston navigointi',
  'nav.ariaMobile': 'Mobiilinavigointi',
  'nav.home': 'Sytue One — Etusivu',
  'nav.openMenu': 'Avaa valikko',
  'nav.closeMenu': 'Sulje valikko',
  'theme.toLight': 'Vaihda vaaleaan teemaan',
  'theme.toDark': 'Vaihda tummaan teemaan',
  'lang.label': 'Kieli',
  'cta.start': 'Aloita maksutta',
  'cta.signIn': 'Kirjaudu sisään',
  'cta.seeSuite': 'Tutustu kokonaisuuteen',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suvereeni eurooppalainen tuottavuuspaketti',
  'meta.home.description':
    'Sytue One: suvereeni eurooppalainen tuottavuuspaketti. Identiteetti, sähköposti, tiedostot, asiakirjat, kalenteri ja chat, 100 % EU:ssa ja avoimiin standardeihin rakennettuna.',
  'home.hero.lead': 'Tuottavuutesi,',
  'home.hero.accent': 'suvereeni ja eurooppalainen',
  'home.hero.subtitle':
    'Sähköposti, tiedostot, asiakirjat, kalenteri, chat ja videopuhelut — yhdistettynä yhdeksi sovellukseksi ja isännöitynä kokonaan EU:ssa.',
  'home.hero.note': 'Korttia ei tarvita. Tiedot Scalewaylla (EU). Apua siirtoon.',
  'home.privacy.title': 'Työsi kuuluu sinulle. Niin myös yksityisyytesi.',
  'home.privacy.body': 'Emme myy tietojasi emmekä käytä niitä mainosprofiilien luomiseen.',
  'home.privacy.anonymity':
    'Sytue Analytics suojaa yksityisyyttäsi koostetuilla tilastoilla ilman seurantaevästeitä sekä pseudonyymisillä kävijätunnisteilla, jotka vaihtuvat päivittäin ja ovat erilliset jokaiselle sivustolle.',
  'home.privacy.account':
    'Ohjelmistokokonaisuuden käyttö edellyttää tilitietoja ja käyttölokeja, jotta voimme tarjota palvelun ja pitää sen turvallisena.',
  'home.privacy.link': 'Näin suojaamme yksityisyyttäsi',
  'home.stats.aria': 'Eurooppalainen läsnäolo',
  'home.stats.regions': 'EU-alueet (fr-par · nl-ams · oma vyöhyke Madridissa)',
  'home.stats.apps': 'Sovellusta yhden identiteetin takana',
  'home.stats.standards': 'Avoimet standardit: OIDC, JMAP, CalDAV, CardDAV ja WebDAV',
  'home.products.title': 'Yksi kokonaisuus, yksi kokemus',
  'home.products.subtitle':
    'Kaikilla tuotteilla on sama muotoilu, identiteetti ja kehys. Ne näyttävät ja toimivat kuin yksi sovellus.',
  'home.integration.title': 'Integraatio sellaisena kuin kokonaisuuden kuuluu toimia',
  'home.integration.subtitle':
    'Yksi rekisteröityminen avaa kaiken. Automaattinen käyttäjähallinta (SCIM) Sytue ID:stä.',
  'home.integration.sso.title': 'Kertakirjautuminen',
  'home.integration.sso.body':
    'Yksi identiteetti (Sytue ID) koko kokonaisuudelle. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Yhteinen kehys',
  'home.integration.shell.body':
    'Yläpalkki, sovellusvalitsin, haku ja yleiset ilmoitukset jokaisessa tuotteessa.',
  'home.integration.cross.title': 'Toiminnot sovellusten välillä',
  'home.integration.cross.body':
    'Liitä Drivesta Mailiin, muuta sähköposti Calendarin tapahtumaksi ja jaa se Roomsissa keskeyttämättä työtä.',
  'home.sovereignty.title': 'Suvereniteettia oikeasti',
  'home.sovereignty.body':
    'Tämä ei ole markkinointilupaus vaan arkkitehtuuri. Infrastruktuuri toimii vain eurooppalaisilla alueilla, ja kaikki on rakennettu avoimille, auditoitaville protokollille ilman takaovia.',
  'home.sovereignty.link': 'Miksi avoimet standardit',
  'home.sovereignty.eu.title': '100 % EU:ssa',
  'home.sovereignty.eu.body':
    'Koko infrastruktuuri EU:ssa: Scaleway (fr-par / nl-ams) sekä oma vyöhyke Madridissa. Ei yhdysvaltalaisia palveluntarjoajia henkilötiedoille.',
  'home.sovereignty.gdpr.title': 'GDPR-vaatimustenmukaisuus',
  'home.sovereignty.gdpr.body':
    'Käsittelysopimus (DPA), seloste käsittelytoimista, rekisteröityjen pyyntöjen menettely ja säilytysajat. Salattu siirron aikana (TLS 1.3), levossa sekä valinnaisessa kvanttiturvallisessa päästä päähän -holvissa.',
  'home.sovereignty.lockin.title': 'Ei lukittumista',
  'home.sovereignty.lockin.body':
    'Rakennettu avoimille standardeille: OIDC, JMAP, CalDAV, CardDAV ja WebDAV. Tietosi pysyvät siirrettävinä.',
  'home.standards.overline': 'Sytuen omaa työtä',
  'home.standards.title': 'Rakennettu avoimille standardeille',
  'home.standards.body':
    'Jokainen Sytue-tuote on omaa työtämme, kirjoitettu Go:lla ja Astro + Preactilla avoimien protokollien päälle (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Ei kolmansien osapuolten moottoreita: tietosi ovat siirrettäviä ja kokonaisuutesi suvereeni.',
  'home.cta.title': 'Ota työsi hallinta takaisin',
  'home.cta.body':
    'Aloita organisaatiosi kanssa jo tänään. Apua siirtoon Google Workspacesta tai Microsoft 365:stä.',
  'home.cta.primary': 'Luo organisaatio',
  'home.cta.secondary': 'Ota yhteyttä myyntiin',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Tutustu',
  'product.mail.blurb':
    'Yksityinen, eurooppalainen sähköposti JMAP:n kautta — ilman seurantaa ja mainoksia.',
  'product.drive.blurb': 'Tiedostot ja yhteistyö omalla brändilläsi.',
  'product.docs.blurb':
    'Yhteismuokattavat asiakirjat tyylein, piirroksin, viittein ja PDF-viennillä.',
  'product.calendar.blurb': 'CalDAV-kalenteri, joka on kytketty muuhun kokonaisuuteen.',
  'product.contacts.blurb': 'CardDAV-yhteystiedot jaettuna koko organisaatiossasi.',
  'product.notes.blurb':
    'Muistikirjat, päiväkirja, tehtävät ja kynäpiirros, salattuina ilman verkkoa.',
  'product.photos.blurb': 'Kuvagalleria ja tuhoamaton kuvaeditori tasoilla ja vektoreilla.',
  'product.rooms.blurb': 'Salatut kanavat, viestit ja tiimin videopuhelut yhdessä paikassa.',
  'product.cast.blurb': 'Tilausvideo ja suoratoisto: lataa, lähetä ja jaa, EU:ssa.',
  'product.pages.blurb':
    'Verkkosivustot ja verkkokaupat yrityksellesi, suunniteltu sinun tarpeisiisi ja julkaistu EU:ssa.',
  'product.bases.blurb': 'Interaktiiviset raportit, ulkoiset tiedot ja yhteiset taulukot EU:ssa.',
  'product.cloud.blurb': 'Julkaisu- ja hallinnoitujen tietojen alusta EU:ssa.',
  'product.id.blurb': 'Yksi identiteetti (SSO + MFA) Sytue ID:llä.',
  'product.one.blurb':
    'Kokonaisuuden etusivu: sovellukset, pikatoiminnot, viimeaikainen toiminta ja ilmoitukset.',
  'product.sheets.blurb':
    'Laskentataulukot kaavoilla, ulkoisilla tiedoilla ja kaavioilla, monen käden muokattavina.',
  'product.slides.blurb': 'Esitykset brändilläsi, teemoilla ja esittäjänäkymällä.',
  'product.pdf.blurb':
    'Lue, merkitse, allekirjoita ja järjestä PDF-tiedostosi ilman, että ne poistuvat Euroopasta.',
  'product.console.blurb':
    'Organisaation hallinta: ihmiset, käyttöoikeudet, vaatimustenmukaisuus ja auditointi.',
  'product.erp.blurb':
    'Kaksikymmentäneljä moduulia ja kahdenkertainen kirjanpito, jota tietokanta ei päästä epätasapainoon.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Koko kokonaisuus',
  'productPage.features': 'Kaikki, mitä {name} tekee',
  'productPage.featuresPlanned': 'Mitä {name} tulee tekemään',
  'productPage.builtOn': 'Rakennettu standardille {standard}',
  'productPage.fromScratch':
    'Docus-, Calcus-, Diapos- ja CertiPDF-editori on kirjoitettu alusta asti: Sytuen oma moottori, ei kolmannen osapuolen integraatio.',
  'productPage.shot': '{name}-päänäkymä täsmälleen sellaisena kuin se näkyy kirjautumisen jälkeen.',
  'productPage.shotFeatures': '{name} käytössä, ominaisuudet näytöllä.',
  'productPage.open': 'Avaa {name}',
  'productPage.enDesarrollo': 'Tämä tuote on kehitteillä: se ei ole vielä saatavilla.',
  'productPage.included':
    'Sisältyy Sytue Oneen: yksi identiteetti (Sytue ID) ja yksi rekisteröityminen antavat pääsyn kaikkiin tuotteisiin. Tiedot 100 % EU:ssa (Scaleway) ja siirrettävinä avoimien standardien ansiosta.',
  'product.mail.tagline': 'Yksityinen, eurooppalainen sähköposti ilman seurantaa ja mainoksia.',
  'product.mail.standard': 'JMAP (avoin standardi)',
  'product.mail.p1':
    'Nopea saapuneet-kansio ketjuilla, tunnisteilla, suodattimilla, torkulla ja tallennetuilla hauilla.',
  'product.mail.p2': 'Yhdistä ulkoiset tilit (Gmail, Outlook, Yahoo, iCloud, IMAP ja POP3).',
  'product.mail.p3': 'Valinnainen kvanttiturvallinen holvi, Drive-liitteet ja Calendar-linkit.',
  'product.mail.p4':
    'Salattu siirron aikana (TLS 1.3). Sytuen infrastruktuuri sijaitsee EU:ssa. Ulkoisten palvelujen sijainti riippuu niiden tarjoajasta.',
  'product.drive.tagline': 'Tiedostosi ja yhteistyösi organisaatiosi brändillä.',
  'product.drive.standard': 'WebDAV (avoin standardi)',
  'product.drive.p1': 'Lataa, järjestä ja jaa hallituilla linkeillä (oikeudet ja vanhentuminen).',
  'product.drive.p2':
    'Asiakaspuolen kvanttiturvallinen salattu holvi, joka avautuu Sytue ID:lläsi.',
  'product.drive.p3':
    'Yhdistä oma ulkoinen tallennustila: Google Drive, OneDrive, S3, WebDAV tai NAS.',
  'product.drive.p4':
    'S3-tallennus eurooppalaisilla alueilla, sisäänrakennetut katselimet ja PDF-työkalut.',
  'product.docs.tagline':
    'Asiakirjat reaaliaikaisella yhteismuokkauksella, täydellä taitolla ja avoimilla muodoilla.',
  'product.docs.standard': 'ODF/OOXML-muodot ja reaaliaikainen yhteismuokkaus',
  'product.docs.p1':
    'Kirjoita yhdessä: reaaliaikainen läsnäolo, ketjukommentit ja muutosten seuranta.',
  'product.docs.p2': 'Omat tyylit, moniosaiset sivut, kaavat, piirrokset ja viitteet.',
  'product.docs.p3': 'Organisaatiomallit, bränditeemat ja saavutettava PDF/UA-1-vienti.',
  'product.docs.p4':
    'Avaa Word- ja OpenDocument-tiedostot; kaikki tallentuu eurooppalaiseen Driveesi.',
  'product.calendar.tagline': 'Kalenterisi, kytkettynä muuhun kokonaisuuteen.',
  'product.calendar.standard': 'CalDAV (avoin standardi)',
  'product.calendar.p1':
    'Päivä-, usean päivän, viikko-, kuukausi- ja ohjelmanäkymät toisella aikavyöhykkeellä.',
  'product.calendar.p2':
    'Toistuvat tapahtumat, päällekkäisyysvaroitukset, jaettu saatavuus ja natiivimuistutukset.',
  'product.calendar.p3': 'Luo tapahtumia suoraan Mailin sähköpostista tai muistiinpanosta.',
  'product.calendar.p4': 'Toimii minkä tahansa CalDAV-asiakasohjelman kanssa.',
  'product.contacts.tagline': 'Organisaatiosi yhteystiedot, jaettuina ja siirrettävinä.',
  'product.contacts.standard': 'CardDAV (avoin standardi)',
  'product.contacts.p1': 'Yhteinen osoitekirja organisaatiollesi viimeisimpine yhteydenottoineen.',
  'product.contacts.p2': 'Tuonti ja vienti vCard- ja CSV-muodoissa.',
  'product.contacts.p3':
    'Yhdistä kaksoiskappaleet menettämättä tietoja ja tunnista puutteelliset kortit.',
  'product.contacts.p4': 'Toimii minkä tahansa CardDAV-asiakasohjelman kanssa.',
  'product.notes.tagline': 'Kaikki, mitä haluat säilyttää, yhdessä paikassa ja omissa käsissäsi.',
  'product.notes.standard': 'Oma malli avoimien standardien päällä (oma REST-rajapinta)',
  'product.notes.p1':
    'Sisäkkäiset muistikirjat, päiväkirja, kootut tehtävät sekä vapaa-, sarake- ja luettelonäkymä.',
  'product.notes.p2':
    'Lohkoeditori, kynäpiirros sekä linkit Driveen, Docusiin, Calendariin, Roomsiin ja muihin muistiinpanoihin.',
  'product.notes.p3': 'Päästä päähän -salaus: avaimesi ei koskaan poistu laitteeltasi.',
  'product.notes.p4':
    'Tallennus ilman verkkoyhteyttä ja täysi hallinta siitä, mikä päätyy kokonaisuuden hakuun.',
  'product.rooms.tagline': 'Kanavat, viestit ja tiimin videopuhelut yhdessä.',
  'product.rooms.standard': 'Päästä päähän salattu viestintä (Matrix) ja WebRTC-puhelut (LiveKit)',
  'product.rooms.p1':
    'Päästä päähän salatut kanavat, suorat viestit ja organisaatioiden väliset keskustelut.',
  'product.rooms.p2': 'Videopuhelut ja ääniviestit sisäänrakennettuna jokaiseen kanavaan.',
  'product.rooms.p3': 'Maininnat, muistutukset, tallennetut vastaukset ja yhtenäiset ilmoitukset.',
  'product.rooms.p4': 'Haettava historia, offline-luku ja Drive-integraatio koko Sytue Onessa.',
  'product.cloud.p4': 'Omat verkkotunnukset automaattisella TLS:llä.',
  'product.cloud.p3': 'Hallinnoitu S3-tallennus ja funktiot.',
  'product.cloud.p2': 'Postgres-tietokanta automaattisella REST-rajapinnalla.',
  'product.cloud.p1': 'Esikatselu jokaiselle PR:lle ja välitön palautus.',
  'product.cloud.standard': 'Kubernetes-natiivi PaaS',
  'product.cloud.tagline': 'Koodisi julkaistuna ja tietosi hallinnoituna Euroopan unionissa.',
  'product.id.tagline': 'Yksi identiteetti koko kokonaisuudelle. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (avoin standardi)',
  'product.id.p1': 'Kertakirjautuminen jokaiseen tuotteeseen — avaa myös salatun holvin.',
  'product.id.p2': 'Pääsyavaimet (WebAuthn), TOTP-MFA ja vahvistettu mobiilikirjautuminen.',
  'product.id.p3': 'Automaattinen käyttäjähallinta (SCIM) ja SAML-federointi hakemistostasi.',
  'product.id.p4':
    'Profiili, istunnot, itsepalvelun tietovienti ja tilinhallinta yhdessä paikassa.',
  'product.one.tagline': 'Koko Sytue One yhden napsautuksen päässä, saman oven kautta.',
  'product.one.standard': 'Yksi kirjautuminen (Sytue ID) koko kokonaisuudelle',
  'product.one.p1':
    'Muokattava käynnistin sovelluksillesi, lukemattomien määrille ja yhdistetyille työkaluille.',
  'product.one.p2': 'Haku koko kokonaisuudesta ja komentovalikko (⌘K) suodattimilla ja laskimella.',
  'product.one.p3':
    'Päivän tapaamiset liittymislinkkeineen, lukemattomat postit, maailmankellot, tilamittari ja viimeisimmät työt.',
  'product.one.p4':
    'Natiivit työpöytä- ja mobiilisovellukset, jotka toimivat myös offline-tilassa ilman tiliä.',
  'product.sheets.tagline': 'Järkeviä lukuja taulukossa, joka tekee töitä kanssasi.',
  'product.sheets.standard': 'ODF/OOXML-muodot ja reaaliaikainen yhteismuokkaus',
  'product.sheets.p1': 'Yli 850 kaavaa, Nimien hallinta, Pika-analyysi ja kaavojen tarkistus.',
  'product.sheets.p2':
    'Tuo ja muunna ulkoisia tietoja SQL-tietokannoista, rajapinnoista ja Sytue Dashboardsista.',
  'product.sheets.p3': 'Kehittyneet pivot-taulukot, aikajanat, osittajat ja yli 15 kaaviotyyppiä.',
  'product.sheets.p4': 'Vienti ODS-, XLSX- ja PDF-muotoihin; avaa Excel-tiedostoja.',
  'product.slides.tagline': 'Kerro tarina; dia pysyy perässä.',
  'product.slides.standard': 'ODF/OOXML-muodot ja reaaliaikainen yhteismuokkaus',
  'product.slides.p1': 'Omat teemat, asettelut ja diamallit organisaatiosi brändillä.',
  'product.slides.p2':
    'Esittäjänäkymä muistiinpanoilla, laserosoittimella, piirtokynällä ja Cast-lähetyksellä.',
  'product.slides.p3': '62 muotoa, muotojen yhdistäminen, tehosteet, kaaviot, SmartArt ja kaavat.',
  'product.slides.p4': 'Vienti ODP-, PPTX- ja PDF-muotoihin; PowerPoint-tiedostojen avaaminen.',
  'product.pdf.tagline': 'PDF alusta loppuun selaimessasi ja natiivisovelluksissa.',
  'product.pdf.standard':
    'PDF (ISO 32000) vakiomuotoisilla merkinnöillä, lomakkeilla ja eIDAS-allekirjoituksilla',
  'product.pdf.p1': 'Lue mukavasti, korosta, kommentoi, piirrä, mittaa ja vertaa asiakirjoja.',
  'product.pdf.p2':
    'Allekirjoita varmenteellasi, pyydä ulkoisia allekirjoituksia ja tarkista sulkulista.',
  'product.pdf.p3':
    'Visuaalinen sivujärjestäjä: yhdistä, jaa, lomita, vihkotaitto, rajaa ja vesileimaa.',
  'product.pdf.p4':
    'Lomakkeet, pysyvä peittäminen, OCR, salasanat ja täysi tuki laitteen holville.',
  'product.console.tagline': 'Hallitse kokonaisuutta poistumatta yhdeltä näytöltä.',
  'product.console.standard': 'SCIM, SAML ja OpenID Connect (avoimet standardit)',
  'product.console.p1':
    'Käyttäjät, staattiset ja dynaamiset ryhmät, roolit ja moduulikohtaiset ERP-oikeudet.',
  'product.console.p2':
    'SSO palveluntarjoajasi kanssa, SCIM-käyttäjähallinta ja ulkoisen pääsyn säännöt.',
  'product.console.p3':
    'Ehdollisen pääsyn säännöt, luotetut laitteet ja hyväksyntää vaativa etuoikeutettu pääsy.',
  'product.console.p4':
    'GDPR-tietosuojaselosteet, oikeudelliset säilytysvelvoitteet ja SIEM-yhteensopiva auditointiloki.',
  'product.erp.tagline': 'Koko ERP, jonka mallikatalogi on datatiedosto.',
  'product.erp.standard': 'Kahdenkertainen kirjanpito, JSON-mallikatalogi ja yksi REST-rajapinta',
  'product.erp.p1':
    'Kaksikymmentäneljä moduulia ja kolmekymmentäkuusi mallia: yhteystiedot, myynti, ostot, varasto, valmistus, laskutus, kirjanpito, projektit ja henkilöstöhallinto.',
  'product.erp.p2':
    'Ketjutettu VERI*FACTU, Facturae- ja UBL-verkkolaskut, Norma 43 -pankkiaineisto ja sisäänrakennettu kassa (POS).',
  'product.erp.p3':
    'Rahamäärät tallennetaan kokonaisina sentteinä, ei koskaan liukulukuina, ja tietokanta valvoo tasapainoa.',
  'product.erp.p4':
    'Kirjatut viennit ovat koskemattomia: ne korjataan uudella viennillä, ja juuri se erottaa pääkirjan laskentataulukosta.',
  'product.one.f1':
    'Muokattava käynnistin kokonaisuuden sovelluksille (järjestä, piilota, lukemattomien merkit) ja organisaatiosi yhdistämille kolmansien osapuolten työkaluille.',
  'product.one.f2':
    'Pikatoiminnot: kirjoita sähköposti, uusi asiakirja, lataa Driveen tai luo tapahtuma, yhteystieto, muistiinpano tai kanava.',
  'product.one.f3':
    'Etusivu liittymislinkkeineen tapaamisiin, lähtölaskenta, huomisen ja viikon ohjelma, lukemattomat postit, maailmankellot ja tallennustilan käyttö.',
  'product.one.f4':
    'Yleishaku ja komentovalikko (⌘K / Ctrl+K) sovellus- ja päivämääräsuodattimilla, viimeisimmillä hauilla, pikakomennoilla ja laskimella.',
  'product.one.f5':
    'Viimeaikainen toiminta koko kokonaisuudessa kiinnityksellä ja poistolla sekä Toiminta-näkymän haku ja suodatus.',
  'product.one.f6':
    'Kaikkien organisaatioidesi yhteinen ilmoituskeskus haulla, toistojen ryhmittelyllä, massakuittauksella ja vanhentuvalla tilalla.',
  'product.one.f7':
    '”Tuo tietosi” -itsepalveluohjaus sähköpostien, tiedostojen, kalenterin ja yhteystietojen siirtoon Google Workspacesta tai Microsoft 365:stä.',
  'product.one.f8':
    'Yksi kirjautuminen avaa kvanttiturvallisen salatun holvin Drivessa, Mailissa, Photosissa, Notepadsissa ja Roomsissa.',
  'product.one.f9':
    'Yhdistä laitteesi: profiili iPhonelle ja Macille, Androidille ja tietokoneelle kahdessa vaiheessa.',
  'product.one.f10':
    'Natiivit työpöytä- ja mobiilisovellukset interaktiivisilla järjestelmäwidgeteillä, automaattipäivityksillä ja täydellä offline-käytöllä ilman tiliä.',
  'product.one.f11':
    'Tervetuloavustaja, joka valmistelee organisaation käyttövalmiiksi ilman käyttöoppaita.',
  'product.mail.f1':
    'Keskusteluketjut lukemisella, vastauksella, edelleenlähetyksellä liitteenä, ketjuhaulla ja koko ketjun tulostuksella.',
  'product.mail.f2':
    'Kansiot, väritunnisteet, VIP-lähettäjät, tallennetut ja viimeisimmät haut sekä hakuoperaattorit (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automaattiset säännöt saapuville tai olemassa oleville viesteille, torkku, ketjujen mykistys, kiinnitys ja seurantamuistutukset.',
  'product.mail.f4':
    'Ajastettu lähetys (myös lähetä heti), ”Kumoa lähetys”, lähetä ja arkistoi sekä offline-lähetysjono.',
  'product.mail.f5':
    'Useita allekirjoituksia, tallennetut vastausmallit, lähettäjäaliakset ja automaattinen lomavastaaja.',
  'product.mail.f6': 'Jaetut ja delegoidut postilaatikot luku- ja lähetysoikeuksin.',
  'product.mail.f7':
    'Monipuolinen editori Drive-liitteillä ilman tiedostojen kahdentamista, kuvien pienennys, raahaus ja varoitus ulkoisista vastaanottajista.',
  'product.mail.f8':
    'Etäsisältö estetty oletuksena, seurantalaskuri, varoitukset harhaanjohtavista linkeistä ja yhden napsautuksen eroaminen postituslistoilta.',
  'product.mail.f9':
    'Lähettäjän todennus (SPF, DKIM, DMARC) ja allekirjoitetut viestit (PGP ja S/MIME) tarkistettuina ja merkittyinä; raakaotsikot ja .eml-lähde.',
  'product.mail.f10':
    'Valinnainen kvanttiturvallinen holvipostilaatikko täysillä hakuoperaattoreilla, säännöillä ja Drive-integraatiolla.',
  'product.mail.f11':
    'Ulkoiset tilit Mailin sisällä: yhdistä Gmail, Outlook, Yahoo, iCloud, IMAP ja POP3 Sytue-postilaatikkosi rinnalle.',
  'product.mail.f12':
    'Käyttö myös Thunderbirdistä, Outlookista, Apple Mailista tai puhelimesta sovellussalasanoilla.',
  'product.mail.f13':
    'Liitteiden esikatselu suoraan viestissä, kaikkien liitteiden lataus ZIP-pakettina ja vahvistuskoodien kopiointi yhdellä napsautuksella.',
  'product.mail.f14':
    'Vastaanottajatunnisteet, joista Contacts on yhden napsautuksen päässä, automaattinen piilokopio useille vastaanottajille ja muistutus puuttuvasta liitteestä.',
  'product.mail.f15':
    'Saapuneiden siisteys: siivoa yhden lähettäjän viestit, näe eniten tilaa vievät viestit ja siirrä tai lataa eränä.',
  'product.mail.f16':
    'Säännöt suoraan avoimesta viestistä, roskakorin tyhjennys kerralla, tiivis luettelonäkymä ja pikanäppäimet ”?”-näppäimellä.',
  'product.drive.f1':
    'Oma asema, tiimiasemat, kanssani jaetut, kiinnitetyt kansiot, viimeisimmät, suosikit ja haettava roskakori massapalautuksella.',
  'product.drive.f2':
    'Lataa raahaamalla tai liittämällä, nimiristiriitailmoitukset, latausten peruutus, siirron/nimeämisen kumous sekä erätoiminnot.',
  'product.drive.f3':
    'Jakolinkit kahdella tasolla (luku tai muokkaus), salasana ja vanhentuminen sekä luottamuksellisuustunnisteet, jotka estävät julkiset linkit.',
  'product.drive.f4': 'Versiohistoria palautuksella ja versioiden rinnakkaisvertailulla.',
  'product.drive.f5':
    'Sisäänrakennetut katselimet lataamatta: kuvat zoomilla, kierrolla ja diaesityksellä, muotoiltu Markdown, CSV-taulukot, PDF ja ZIP-esikatselu/purku.',
  'product.drive.f6':
    'Luo ja muokkaa tekstitiedostoja suoraan tai avaa toimistoasiakirjat Docusissa, Calcusissa, Diaposissa ja CertiPDF:ssä.',
  'product.drive.f7':
    'Järjestä PDF-sivuja suoraan Drivesta: valitse, järjestä, poista, kierrä, numeroi, vesileimaa sekä lisää ylä- ja alatunnisteet.',
  'product.drive.f8':
    'Asiakaspuolen kvanttiturvallinen salattu holvi (age-MLKEM768-X25519), joka avataan kerran Sytue ID:llä ja jaetaan koko kokonaisuudessa.',
  'product.drive.f9':
    'Yhdistä oma tallennustila: Google Drive, Microsoft OneDrive, S3-säilöt, WebDAV tai paikallinen NAS Sytue-tunnelin kautta.',
  'product.drive.f10':
    'Tilanhallinta: suodatus tiedostotyypin mukaan, kansiokoot, kaksoiskappaleiden etsintä, eniten tilaa vievät kohteet ja CSV-kansioluettelo.',
  'product.drive.f11':
    'Jaa Rooms-kanavalle, liitä Mailiin tiedostoa kopioimatta tai kopioi video suoraan Sytue Castiin.',
  'product.drive.f12':
    'WebDAV-yhteys ja natiivi työpöytäohjelma järjestelmäsi tiedostonhallintaan integroituna.',
  'product.drive.f13': 'S3-tallennus eurooppalaisilla alueilla, tallennuskiintiösi aina näkyvillä.',
  'product.drive.f14': 'Offline-jono natiivisovelluksessa ja haku koko kokonaisuudesta.',
  'product.docs.f1':
    'Reaaliaikainen yhteismuokkaus läsnäololla, Toiminta-paneelilla sekä suorilla ääni- ja videopuheluilla asiakirjasta.',
  'product.docs.f2':
    'Välilehdellinen valintanauha: Aloitus, Lisää, Asettelu, Viittaukset, Postitukset ja Tarkista.',
  'product.docs.f3':
    'Omat kappale- ja merkkityylit, kapiteelit, kirjainvälistys, reunat ja varjostus, alleviivaustyylit, kaksoisyliviivaus ja tekstitehosteet.',
  'product.docs.f4':
    'Täysi sivutaitto: moniosaiset sivut omilla kooilla ja marginaaleilla, ensimmäisen ja parillisten sivujen tunnisteet, kansisivut, anfangit, rivinumerot, tavutus ja muotoilumerkit (¶).',
  'product.docs.f5':
    'Vektoripiirroseditori, 62 Office-muotoa (28 keltaisilla säätökahvoilla ja liukuväreillä), SmartArt, kaaviot, tekstikehykset rivityksellä sekä kuvien kirkkaus, kontrasti ja uudelleenväritys.',
  'product.docs.f6':
    'Taulukot 24 tyylin gallerialla, lajittelu, muunnos tekstistä taulukoksi ja takaisin sekä upotetut Power BI -raportit.',
  'product.docs.f7':
    'Kaavaeditori, kirjanmerkit, sisäiset linkit, taitettava jäsennys, sisällys-, kuva- ja taulukkoluettelot, alaviitteet sekä MLA-, Chicago-, ISO 690- ja IEEE-viittaukset.',
  'product.docs.f8': 'Postitukset: tietojen yhdistäminen kirjeisiin, kirjekuoriin ja tarroihin.',
  'product.docs.f9':
    'Ketjukommentit, muutosten seuranta, versioiden rinnakkaisvertailu ja henkilökohtaisesti suojatut osiot.',
  'product.docs.f10':
    'Kirjoitus- ja saavutettavuustyökalut: regex-etsintä ja korvaus, automaattikorjaus, sanatavoite, luettavuusarvio, keskittymistila, ääneenluku ja saavutettavuustarkistus.',
  'product.docs.f11':
    'Versionoidut organisaatiomallit, uudelleenkäytettävät lohkot, yhdellä napsautuksella päivittyvät bränditeemat sekä salasanalla ja vanhentumisella suojatut julkiset linkit.',
  'product.docs.f12':
    'Valinnainen tekoälyavustaja uudelleenkirjoitukseen, kääntämiseen ja tiivistämiseen vain, jos organisaatiosi ottaa sen käyttöön.',
  'product.docs.f13':
    'Vienti ODT-, DOCX-, saavutettavaan PDF/UA-1-, HTML- ja Markdown-muotoon; avaa Word- ja OpenDocument-tiedostoja Drivesta.',
  'product.docs.f14': 'Ylä- ja alatunnisteet, mukautettu sivunumerointi, symbolit ja vesileimat.',
  'product.docs.f15':
    'Automaattinen tallennus eurooppalaiseen Driveesi täydellä versiohistorialla.',
  'product.sheets.f1':
    'Yli 850 kaavaa tilannekohtaisella ohjeella, välitön uudelleenlaskenta ja Nimien hallinta (työkirja- tai taulukkotasolla).',
  'product.sheets.f2':
    'Kaavojen tarkistus: näytä kaavat, jäljitä edeltäjät ja riippuvat, vaiheittainen laskenta, tarkkailuikkuna, jaetut ruudut ja Siirry määrättyyn.',
  'product.sheets.f3':
    'Muotoilu: solutyylit, ehdollinen muotoilu (keskiarvot, päivämäärät, kuvakkeet, palkit), kaksois- ja kirjanpitoalleviivaus, tekstin kierto, sovitus soluun ja aluekohtaiset lukumuodot.',
  'product.sheets.f4':
    'Tietotyökalut: Pika-analyysi (Ctrl+Q), esimerkkipohjainen pikatäyttö, sarjatäyttö, ennustetaulukko, yhdistäminen, saraketilastot, valintaruudut ja kelpoisuustarkistus.',
  'product.sheets.f5':
    'Omat nimetyt suodatinnäkymät, ehtosuodatin, monisarakkeinen lajittelu sekä lajittelu ja suodatus värin tai kuvakkeen mukaan.',
  'product.sheets.f6':
    'Kaaviot: vesiputous, histogrammi, Pareto, suppilo, laatikko-jana, puukartta, auringonsäde, kupla, kurssi, pivot-kaaviot, minikaaviot, trendiviivat, virhepalkit ja toissijaiset akselit.',
  'product.sheets.f7':
    'Pivot-taulukot lasketuilla kentillä ja alkioilla, ryhmittelyllä, eroilla, sijoituksilla, aikajanoilla, osittajilla ja porautumisella.',
  'product.sheets.f8':
    'Ulkoiset tiedot: nouda, muunna vaiheittain ja päivitä tietoja PostgreSQL-, MySQL-, MariaDB- ja SQL Server -tietokannoista, REST-rajapinnoista ja Sytue Dashboardsista.',
  'product.sheets.f9': 'Ratkaisin tavoitearvon etsimiseen sekä käyttäjän skriptit ja makrot.',
  'product.sheets.f10':
    'Muodot ja kuvat taulukossa: 62 Office-muotoa keltaisilla kahvoilla, liukuvärit, heijastus, hehku, viiste ja kuvasäädöt.',
  'product.sheets.f11':
    'Suojatut taulukot käyttäjäkohtaisesti muokattavilla alueilla, soluihin ankkuroidut kommentit ja reaaliaikainen yhteistyö läsnäololla.',
  'product.sheets.f12':
    'Tulostusasetukset: tulostusalue, toistuvat otsikkorivit ja -sarakkeet, marginaalit, paperikoko ja sovitus sivuille.',
  'product.sheets.f13':
    'Haku koko työkirjasta, aktiivisen rivin ja sarakkeen korostus sekä taulukoiden piilotus ja näyttö.',
  'product.sheets.f14':
    'Vienti ODS-, XLSX- ja PDF-muotoihin; avaa Excel- ja Calc-tiedostoja Drivesta.',
  'product.slides.f1':
    'Omat teemat ja väripaletit organisaatiosi brändillä, mukautetut dia-asettelut, diamallin muokkaus ja kontrastivaroitukset.',
  'product.slides.f2':
    '62 Office-muotoa keltaisilla kahvoilla, muotojen yhdistäminen ja vapaapiirto, liukuvärit, SmartArt, kaaviot, yhdysviivat ja kaavat.',
  'product.slides.f3':
    'Tehosteet muotoihin, kuviin ja tekstiin: ulko- ja sisävarjot, hehku, pehmeät reunat, heijastus, viiste, tekstitehosteet, kuvan rajaus/vaihto sekä kirkkaus, kontrasti ja uudelleenväritys.',
  'product.slides.f4':
    '24 tyylin taulukkogalleria, nimetyt osiot dianauhassa, jäsennysnäkymä ja diojen uudelleenkäyttö muista esityksistä osioineen ja kommentteineen.',
  'product.slides.f5':
    'Upotettu video ja ääni sovelluksen sisäisellä rajauksella, monikieliset WebVTT-tekstitykset ja diakohtainen selostus.',
  'product.slides.f6':
    'Koko näytön esitys esittäjänäkymällä, ajastimen tauolla, laserosoittimella (L), piirtokynällä ja pyyhkimellä (D/E) sekä diaruudukolla (G).',
  'product.slides.f7':
    'Mukautetut diaesitykset, ajoitusten harjoittelu, animaatiot ja siirtymät (pyyhkäisy, peitto, paljastus, jako, laatikko) kestolla ja viiveellä.',
  'product.slides.f8':
    'Esitä suorana Sytue Castin kautta, ajasta lähetys ja synkronoi aktiivinen dia.',
  'product.slides.f9':
    'Reaaliaikainen yhteistyö läsnäololla, dioihin ankkuroidut kommentit, koko esityksen kumoa/tee uudelleen ja puhelut suoraan esityksestä.',
  'product.slides.f10': 'Suojaa diat, objektit tai diamalli muokkauksilta salasanalla tai ilman.',
  'product.slides.f11':
    'Saavutettavuustarkistus dioille ja diamallille, etsi ja korvaa puhujan muistiinpanoissa sekä monidianäkymän ja muistiinpanosivujen tulostus.',
  'product.slides.f12':
    'Vienti ODP-, PPTX- ja PDF-muotoihin; avaa PowerPoint- ja Impress-tiedostoja Drivesta.',
  'product.slides.f13': 'Automaattinen tallennus täydellä versiohistorialla.',
  'product.pdf.f1':
    'Nopea katselin jäsennyksellä, pikkukuvilla, korostetulla haulla, paluulla edelliseen kohtaan, jatkamisella viime kohdasta, tummalla ja sepiapaperilla, automaattivierityksellä ja esitystilalla.',
  'product.pdf.f2':
    'Merkinnät: korostus, alleviivaus, yliviivaus, ketjukommentit, vapaapiirto, muodot, nuolet, omat leimat sekä viivan, täytön ja läpinäkyvyyden säädöt.',
  'product.pdf.f3':
    'Tekstikehykset, etäisyys- ja pinta-alamittaukset, aluekaappaukset ja kuvien poiminta.',
  'product.pdf.f4': 'Lomakkeet: täytä olemassa olevia kenttiä tai luo ja muokkaa omia.',
  'product.pdf.f5':
    'Digitaaliset allekirjoitukset: allekirjoita järjestelmäsi varmenteella (myös hyväksytyt leimat) ja pyydä allekirjoituksia organisaatiosi sisältä tai ulkopuolelta.',
  'product.pdf.f6':
    'Allekirjoitusten tarkistuspaneeli valinnaisella OCSP/CRL-sulkulistahaulla ja EU:n luottamusluettelon tuella.',
  'product.pdf.f7': 'Pysyvä peittäminen: merkitsemäsi katoaa itse tiedostosta, ei vain näkymästä.',
  'product.pdf.f8':
    'Visuaalinen sivujärjestäjä: yhdistä, jaa tiedostoiksi, poimi, poista, järjestä, kierrä, lomita, halkaise aukeamat, monta sivua arkille ja vihkotaitto.',
  'product.pdf.f9':
    'Visuaalinen rajaus tai automaattinen valkoisten marginaalien poisto, sivunumerointi (myös Bates), ylä- ja alatunnisteet, vesileimat, taustat ja muokattavat metatiedot.',
  'product.pdf.f10': 'Kahden PDF-tiedoston rinnakkaisvertailu ja valittujen sivujen tulostus.',
  'product.pdf.f11':
    'OCR-tekstitaso skannattujen PDF-tiedostojen hakuun (kun organisaatiosi ottaa Sytue AI:n käyttöön).',
  'product.pdf.f12': 'Salasanalla suojatut asiakirjat ja tarkat käyttöoikeudet.',
  'product.pdf.f13': 'Ääneenluku äänisäätimillä ja viimeisimpien muokkausten kumoaminen.',
  'product.pdf.f14':
    'Täysi laitekohtainen tuki salatun Drive-holvisi PDF-tiedostoille: suojaa, peitä, allekirjoita, vertaa ja varmenna poistumatta laitteeltasi.',
  'product.calendar.f1':
    'Kuukausi-, viikko-, mukautettu 2–6 päivän, päivä- ja ohjelmanäkymä, pikkukuukauden tapahtumapisteet, ”Tänään”, 12/24 h, viikon ensimmäinen päivä ja automaattinen päivitys.',
  'product.calendar.f2': 'Toissijainen aikavyöhyke näkyvissä pääaikataulusi rinnalla.',
  'product.calendar.f3':
    'Joustava toistuvuus (päivittäin, viikoittain, kuukausittain joka N. tai kuukauden sijainnin mukaan); muokkaa vain tätä, tätä ja seuraavia tai kaikkia.',
  'product.calendar.f4':
    'Tapahtumakohtaiset muistutukset torkulla, suora ”Liity kokoukseen” -painike ja natiivihälytykset, jotka toimivat myös sovelluksen ollessa suljettuna (myös jaetuissa kalentereissa).',
  'product.calendar.f5':
    'Kutsut vastauksilla (osallistun, ehkä, en), useiden osallistujien liittäminen Contacts-ehdotuksilla ja hylättyjen tapahtumien piilotus.',
  'product.calendar.f6':
    '”Etsi vapaa aika” osallistujien kesken, vapaa/varattu-tila, päällekkäisyysvaroitukset ja jaettava saatavuus.',
  'product.calendar.f7': 'Varattavat huoneet ja resurssit reaaliaikaisella saatavuudella.',
  'product.calendar.f8':
    'Jaetut kalenterit käyttöoikeuksineen, kalenteriryhmät, oletuskalenteri ja kanssasi jaetut kalenterit.',
  'product.calendar.f9':
    'Ulkoisten kalenterien tilaus (ICS), .ics-tiedostojen tuonti, useita värikoodattuja kalentereita ja tapahtumakohtaiset värit.',
  'product.calendar.f10':
    'Tapahtumamallit, pikaluonti, kestovalinnat, napsautettavat linkit ja tapahtumien luonti suoraan Mailista tai Notepadsista.',
  'product.calendar.f11':
    'Monista tapahtuma tai kopioi se toiselle päivälle tai kalenteriin ja vie se .ics-muodossa tai järjestelmäsi kalenteriin.',
  'product.calendar.f12': 'Tulosta kalenterisi tai tallenna se PDF-muotoon.',
  'product.calendar.f13':
    'Toimii minkä tahansa CalDAV-asiakasohjelman kanssa: Apple Calendar, Thunderbird ja muut.',
  'product.calendar.f14':
    'Offline-jono ja järjestelmän kalenteriwidgetit tietokoneella ja mobiilissa.',
  'product.contacts.f1':
    'Osoitekirjat, mukaan lukien organisaatiosi yhteinen hakemisto ja ryhmittely organisaation mukaan.',
  'product.contacts.f2':
    'Täysi kortti: puhelinnumerot, sähköpostit, osoitteet, organisaatio, syntymäpäivä, merkkipäivät, päivätyt pikamuistiinpanot, suhteet ja kuva.',
  'product.contacts.f3':
    'Viimeisimpien yhteydenottojen paneeli, joka näyttää uusimmat Mail-viestit ja Calendar-tapahtumat henkilön kanssa sekä kollegat samasta organisaatiosta.',
  'product.contacts.f4':
    'Tunnisteet (luotavissa merkitsemisen yhteydessä), suosikit ja äskettäin katsotut yhteystiedot.',
  'product.contacts.f5':
    'Kaksoiskappaleiden tunnistus ja yhdistäminen tietoja menettämättä, varoitus luotaessa jos henkilö on jo listalla ja puutteellisten korttien suodatin.',
  'product.contacts.f6':
    'Tuonti ja vienti vCard- ja CSV-muodoissa; monista, kopioi kortti tai linkki, jaa sähköpostilla tai vie yksittäinen yhteystieto.',
  'product.contacts.f7':
    'Erätoiminnot: kopioi sähköpostit, katso numerot tai luo tapaaminen valituille, sekä roskakori täydellä palautuksella.',
  'product.contacts.f8':
    'Välitön haku operaattoreilla, lajittelu sukunimen mukaan ja automaattinen täydennys kirjoittaessasi Mailissa ja Calendarissa.',
  'product.contacts.f9': 'Toimii minkä tahansa CardDAV-asiakasohjelman kanssa.',
  'product.contacts.f10':
    'Tulevat syntymäpäivät ja merkkipäivät osoitekirjastasi, lisättävissä Calendariin yhdellä napsautuksella.',
  'product.contacts.f11':
    'Aloita tapaaminen, lähetä tekstiviesti tai kopioi sähköpostiosoite poistumatta kortista.',
  'product.contacts.f12': 'Napsautettavat suhteet, jotka avaavat linkitetyn yhteystiedon suoraan.',
  'product.contacts.f13':
    'Käytettävissä offline-tilassa tietokoneella ja mobiilissa valinnaisella Sytue-synkronoinnilla.',
  'product.notes.f1':
    'Sisäkkäiset muistikirjat kuvakkeella, värillä, suosikeilla ja arkistolla; neljä näkymää: vapaa pohja, sarakkeet, luettelo ja tunnistetaulu.',
  'product.notes.f2':
    'Päiväkirja päivä-, viikko- ja kuukausinäkymillä, ”Tänä päivänä” aiemmilta vuosilta, upotettu Calendar-ohjelma ja pikakirjaussyntaksi.',
  'product.notes.f3':
    'Yhdistetty Tehtävät-näkymä kaikista muistikirjoista (avoimet, valmiit, perutut, torkku, siirto alitehtävineen) ja toistuvat muistutukset myös sovelluksen ollessa suljettuna.',
  'product.notes.f4':
    'Lohkoeditori ”/”- ja ”+”-valikoilla: nostot, taitettavat osiot, tilamerkit, päätökset, päivämäärät, sarakkeet, korostettu koodi, kuvat ja tiedostot.',
  'product.notes.f5':
    'Vapaapiirto muistiinpanoissa Apple Pencilillä, S Penillä ja muilla kynillä (paine, pyyhin ja kaksoisnapautus), tallennettuna PNG-muotoon muokattavilla vedoilla.',
  'product.notes.f6':
    'Kaksitoista muistiinpanotyyppiä: teksti, tehtävät, linkit, väri, kuva sekä elävät viittaukset Driveen, Docusiin, Calendariin, Roomsiin ja muihin muistiinpanoihin.',
  'product.notes.f7':
    'Wiki-tyyliset ”[[”-linkit, ”@”-maininnat, paluulinkit, Markdown, ”=”-pikalaskenta, emojivalitsin (”:”) ja vetokahvat lohkojen järjestämiseen tai muuntamiseen.',
  'product.notes.f8':
    'Lajiteltavat taulukot otsikkoriveillä, summilla, solujen yhdistämisellä ja CSV-kopioinnilla/liittämisellä sekä valintaruudut ilman editorin avaamista.',
  'product.notes.f9':
    'Keskittynyt kirjoittaminen: lukuleveys, keskittymistila, sanatavoite, sisällysluettelo, lukuaika, etsi ja korvaa muistiinpanossa tai muistikirjassa ja omat mallit.',
  'product.notes.f10':
    'Muistiinpanotyökalut: yhdistä muistiinpanoja, jaa otsikoiden mukaan, muunna valintaruudut tehtäviksi, vertaa versioita, suojaa muistiinpanoja ja kopioi Markdownina.',
  'product.notes.f11':
    'Muistikirjakohtainen näkyvyys: yksityinen, henkilökohtainen, organisaatio tai julkinen linkki.',
  'product.notes.f12':
    'Päästä päähän -salaus arkaluonteisille muistikirjoille Sytue ID:llä saumattomasti avautuen sekä joutoaikalukitus: Sytue ei voi lukea niitä.',
  'product.notes.f13':
    'Sinä päätät, mitkä muistikirjat päätyvät kokonaisuuden hakuun, suodattimilla ja viimeisimmillä hauilla.',
  'product.notes.f14':
    'Vie koko muistikirja tai yksittäinen muistiinpano HTML-, PDF-, Markdown- ja muihin muotoihin; tuo varmuuskopioita.',
  'product.notes.f15':
    'Jaa muistiinpano Rooms-kanavalle, luo muistiinpanoja pudottamalla tai liittämällä sekä siirrä tai monista muistikirjoja.',
  'product.notes.f16':
    'Täysi offline-tallennusjono ja avattujen muistikirjojen lukeminen ilman verkkoyhteyttä.',
  'product.photos.tagline': 'Kuvasi ja täysi tuhoamaton kuvaeditori poistumatta Euroopasta.',
  'product.photos.standard':
    'Alkuperäiset Sytue Drivessa; yhtenäinen muokkausmoottori selaimessa ja natiivisovelluksissa',
  'product.photos.p1':
    'Aikajana päivän, kuukauden tai vuoden mukaan, albumit, rinnakkaisvertailu ja päästä päähän salattu galleria.',
  'product.photos.p2':
    'Tuhoamattomat tasot, ryhmät, maskit, sekoitustilat, tasotehosteet, säädöt ja live-suotimet.',
  'product.photos.p3':
    'Täysi retusointi, Nesteytys, maalaus omilla ja ABR-siveltimillä, verkkovääristys, 360°-projektio ja vektorikynä.',
  'product.photos.p4':
    'Jokainen muokkaus on resepti: alkuperäinen Drivessa säilyy koskemattomana, haarautuvalla historialla ja tilannekuvilla.',
  'product.photos.f1':
    'Aikajana päivän, kuukauden tai vuoden mukaan päivämäärähypyllä, tasattu ruudukko, monivalinta, muistot, kaksoiskappaleiden etsintä ja 2–10 kuvan rinnakkaisvertailu.',
  'product.photos.f2':
    'Albumit (luo, nimeä, kiinnitä, hae, lajittele, kansi), koko näytön katselin säädettävällä diaesityksellä, valinnainen tekoälyn alt-teksti ja albumiehdotukset sekä palautettava roskakori.',
  'product.photos.f3':
    'Alkuperäiset pysyvät Sytue Drivessasi, EXIF-tiedot luetaan paikallisesti, päästä päähän salatut kuvat ja albumit toimivat saumattomasti ja vienti tapahtuu täydellä tarkkuudella.',
  'product.photos.f4':
    'Tuhoamaton reseptimoottori kerran Go:lla käännettynä: täsmälleen samat pikselit selaimessa, työpöytä- ja mobiilisovelluksissa sekä palvelimen täysresoluutioviennissä.',
  'product.photos.f5':
    'Täysi tasopino: sisäkkäiset ryhmät, leikkausmaskit, peittävyys, kaikki sekoitustilat, sävysekoitusalueet, lukitus, linkitys, väritunnisteet, haku, eristys, tasotilat ja 10 tasotehostetta.',
  'product.photos.f6':
    'Sijoita toinen galleriakuva tasoksi omalla muokkauksellaan: siirrä, skaalaa, kallista, kierrä, käännä, toista kuviona, leikkaa täytteeksi tai käytä siirtymäkarttana.',
  'product.photos.f7':
    'Täydet valinnat: suorakulmio/ellipsi, vapaa/monikulmio/magneettilasso, taikasauva, valintasivellin, paikallinen kohteen valinta, värin, valon, kanavan tai tason mukaan, tarkennussivellin, tallennus ja vienti.',
  'product.photos.f8':
    'Tuhoamattomat maskit: sivellin, monipisteliukuväri, kirkkaus, väri, kanava, taajuuskaista, tasomuoto ja yhdistelmämaskit — siirrettäviä, kierrettäviä ja tarkennettavia.',
  'product.photos.f9':
    'Valon ja värin säädöt: valotus, tasot, käyrät, HSL väreittäin, uudelleenväritys, kanavasekoitin, valikoiva väri, liukuvärikartta, sävyero, harmaapiste, linssikorjaus, normaalikartta, esiasetukset ja 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Live-suotimet: Gauss-, mediaani-, bilateraali-, piste- ja syväterävyyssumennus, terävöitys, yksityiskohdat ja kohina, pöly ja naarmut, spektrinen kuvionpoisto, valaistus, kohokuvio, rasteri, vääristys, Voronoi, siirtymä ja omat kaavat.',
  'product.photos.f11':
    'Täysi retusointi: laitteella toimiva sisällöntietoinen täyttö, virheiden poisto, paikka, kloonaus ja korjaus (skaalaus, kierto, kääntö tai lähde toisesta kuvasta), sormi, valotus/varjostus, punasilmäisyys, retusointitasot ja taajuuserottelu.',
  'product.photos.f12':
    'Verkkopohjainen Nesteytys: työntö, pullistus, nipistys, pyörre, turbulenssi, kloonaus, palautus ja alueiden jäädytys säädettävällä voimakkuudella ja sivellinprofiililla.',
  'product.photos.f13':
    'Maalaustasot 32 sisäänrakennetulla siveltimellä, pikselisivellin, valo- tai pigmenttisekoitussivellin, värinvaihto, täyttö, tausta- ja väripyyhin, kumoamissivellin, symmetria, vakain ja kaksoisvärit.',
  'product.photos.f14':
    'Oma sivellineditori ja kategoriat: luo siveltimiä tyhjästä, kuvasta tai valinnasta, tuo/vie .abr-sivellinpakkauksia ja piirrä paineella, pyyhkimellä ja kaksoisnapautuksella Apple Pencilillä, S Penillä ja kynillä.',
  'product.photos.f15':
    'Kuvan koon muutto (7 näytteistysalgoritmia, mm. pikselitaiteen xBR ja EPX, DPI:llä) ja piirtoalustan koko; rajaus tarkkaan mittaan, suhteeseen, valintaan tai kehyksen ulkopuolelle ohjaimilla, rajatun paljastus ja suoristus viivalla.',
  'product.photos.f16':
    'Tuhoamattomat geometriatasot: Bézier-verkkovääristys, yhden ja kahden tason perspektiivi, ankkuripisteet ja live-projektio vinopintojen tai 360°-kuvien suoraan muokkaukseen.',
  'product.photos.f17':
    '25 parametristä vektorimuotoa muokattavilla mitoilla, dynaamiset QR-koodit, tasaiset ja liukuväritäytteet sekä viivat, katkoviivat, päädyt, nuolenpäät, paineprofiilit ja tekstilohkot.',
  'product.photos.f18':
    'Kynätyökalu ja Bézier-solmujen muokkaus (terävät, pehmeät ja automaattiset solmut) sekä tuhoamattomat yhdistelmämuodot ja Boolen operaatiot (yhdistä, vähennä, leikkaa, sulje pois, jaa ja sulauta).',
  'product.photos.f19':
    'Viivaimet (todellisella mittakaavalla), apuviivat, palstat, marginaalit, normaali- ja isometrinen ruudukko, yleinen kohdistus, matka-/kulma-/pinta-alamittaus, osoitintiedot, värinäytteet ja live-mittarit (histogrammi, aaltomuoto, paraati, vektoriskooppi, spektritiheys).',
  'product.photos.f20':
    'Sulava zoomaus, panorointi ja piirtoalustan kierto luupilla, navigaattorilla, tallennetuilla näkymillä, toisella näkymällä, pikseliruudukolla ja ennen/jälkeen-verholla sekä haarautuva historiapuu (valinnaisesti kuvan mukana tallennettuna) ja tilannekuvat.',
  'product.rooms.f1':
    'Julkiset ja yksityiset kanavat kategorioissa, suorat viestit, ryhmät sekä organisaatioiden väliset keskustelut maailmanlaajuisella @käyttäjänimellä.',
  'product.rooms.f2':
    'Päästä päähän salattu viestintä laitteilla Matrixin kautta, automaattisesti Sytue ID:llä avautuen, automaattisella avainten palautuksella ja offline-luvulla yhdistettäessä uudelleen.',
  'product.rooms.f3':
    'Ketjut, reaktiot, lainaukset, maininnat, kiinnitykset, tallennetut viestit ja vastaukset, luonnokset, muistutukset, monivalinta ja poiston kumoaminen.',
  'product.rooms.f4':
    'Muotoilu ”Aa”-palkilla ja pikanäppäimillä: lihavointi, kursivointi, koodi, lainaukset, luettelot, #kanavalinkit ja verkko-osoitteet.',
  'product.rooms.f5':
    'Liitteet, kuvat zoom-katselimella, GIFit ja omat emojit; jaa tiedostoja Drivesta tai tallenna salatut liitteet suoraan Driveen.',
  'product.rooms.f6':
    'Ääniviestit, ajastettu lähetys, tärkeys, lukukuittaus, ”nähnyt”-tieto ja taitettavat pitkät viestit.',
  'product.rooms.f7': 'Kauttaviivakomennot ja kortit: kyselyt ja nimettävät tehtävät.',
  'product.rooms.f8':
    'Videopuhelut kanavassa: kamera, näyttö, käden nosto, chat, tallennus, puhepainike, mykistetyn mikrofonin varoitus, pikanäppäimet ja puhelun kesto.',
  'product.rooms.f9':
    'Ajastetut kokoukset, kutsulinkit ja ulkoiset yhteydet (myös Google Meet -linkit).',
  'product.rooms.f10': 'Botit, webhookit ja integraatiot muihin työkaluihin.',
  'product.rooms.f11':
    'Henkilökortit (tila, sähköposti, paikallinen aika, viesti, puhelu), läsnäolo, mukautettu tila, kanavakohtaiset ilmoitukset, piilotetut esikatselut ja laitekohtaiset ääniasetukset.',
  'product.rooms.f12':
    'Vain lukemattomien kanavien suodatin, oma Maininnat-näkymä ja päivämäärään hyppääminen.',
  'product.rooms.f13': 'Hae historiasta ja kaikkialta kokonaisuudesta.',
  'product.rooms.f14':
    'Reaaliaikainen yhteys WebSocketilla, nopea uudelleenyhdistäminen ilman kadonneita viestejä.',
  'product.rooms.f15':
    'Nopea kanavanvaihto Ctrl+G:llä, merkitse kaikki luetuiksi ja pikanäppäimet ”?”-näppäimellä.',
  'product.rooms.f16': 'Täydet natiivit työpöytä- ja mobiilisovellukset järjestelmäilmoituksilla.',
  'product.cast.tagline':
    'Sinun videosi ja suorat lähetyksesi, tilauksesta ja reaaliajassa, poistumatta Euroopasta.',
  'product.cast.standard': 'HLS-toisto selaimessa; RTMP-syöttö mistä tahansa lähetysohjelmasta',
  'product.cast.p1': 'Lataa video, valitse muuntolaadut ja muunna 8 muotoon.',
  'product.cast.p2':
    'Lähetä suoraan lähetysohjelmasta, selaimesta tai sovelluksesta — tai tallenna ja rajaa offline-tilassa.',
  'product.cast.p3': 'Neljä näkyvyystasoa: julkinen, piilotettu, organisaatio tai tietyt henkilöt.',
  'product.cast.p4':
    'Luvut, tekstitykset, aikaleimatut muistiinpanot, live-chat ja moderoidut kommentit.',
  'product.cast.f1':
    'Lataa jopa 8 GiB:n videoita jonolla ja edistymisellä, valitse muuntolaadut ja näe tila-arvio alkuperäisen säilyessä.',
  'product.cast.f2':
    'Lataa alkuperäinen tai muunna videot MP4-, WebM-, MOV-, MKV-, GIF-, MP3-, M4A- tai Opus-muotoon.',
  'product.cast.f3':
    'Mukautuva toisto, joka muistaa laadun, äänenvoimakkuuden ja nopeuden (0,5×–2×), kuva kuvassa, elokuvatila, uniajastin ja omat tekstitykset.',
  'product.cast.f4':
    'Luvut aikajanalla, napsautettavat aikaleimat, siirtyminen ruutu ruudulta, osuuden silmukka, ruudun tallennus tai kopiointi ja jako tietystä kohdasta.',
  'product.cast.f5':
    'Suoratoisto lähetysohjelmista RTMP:llä henkilökohtaisella lähetysavaimella, jonka voit uusia milloin tahansa.',
  'product.cast.f6':
    'Lähetä suoraan selaimesta tai sovelluksesta kamera- ja mikrofonivalinnalla sekä tasomittarilla, tai tallenna ilman lähetystä ja rajaa ennen julkaisua.',
  'product.cast.f7':
    'Näytönjako tuetuissa selaimissa, työpöytäjärjestelmissä ja Androidilla; suorat tallenteet muuttuvat automaattisesti tilausvideoiksi.',
  'product.cast.f8': 'Julkinen etusivu ja indeksoitava kanava jokaiselle organisaatiolle.',
  'product.cast.f9':
    'Piilotetut linkit, vain organisaation videot tai pääsy tietyille henkilöille @käyttäjänimellä.',
  'product.cast.f10':
    'Live-chat ja aikaleimatut ketjukommentit (haettavissa ja lajiteltavissa), joita moderoivat julkaisija ja organisaation hallinto.',
  'product.cast.f11':
    'Oma kirjasto: jatka katselua, Katso myöhemmin -jono, yksityiset aikaleimatut muistiinpanot, lukueditori ja videoiden erähallinta.',
  'product.cast.f12':
    'Muokattava upotettava soitin ja oEmbed julkisille ja piilotetuille videoille.',
  'product.cast.f13':
    'Tallennustila lasketaan Sytue Drive -kiintiöstäsi; kaikki Euroopan unionissa.',
  'product.cast.f14':
    '”Lataa Castiin” Sytue Drivesta: kopio videosta siirtyy Castiin ja alkuperäinen jää Driveen.',
  'product.pages.tagline':
    'Yrityksesi verkkosivusto ja verkkokauppa, suunniteltu visuaalisella editorilla ja julkaistu poistumatta Euroopasta.',
  'product.pages.standard':
    'Staattista, saavutettavaa HTML:ää ja CSS:ää ilman kolmansien osapuolten evästeitä; vienti Astroon',
  'product.pages.p1':
    'Visuaalinen editori kehyksillä, jotka mukautuvat itse työpöydälle, tabletille ja matkapuhelimelle.',
  'product.pages.p2':
    'Yli 140 toimialakohtaista mallia aidolla tekstillä ja vapaasti käytettävillä kuvilla.',
  'product.pages.p3':
    'Verkkokauppa, jossa on tuoteluettelo, ostoskori ja maksut yrityksesi tilille.',
  'product.pages.p4':
    'Oma verkkotunnus automaattisella varmenteella tai osoite sites.sytue.eu-palvelussa.',
  'product.pages.f1':
    'Kehyspohjainen visuaalinen editori automaattisella asettelulla, uudelleenkäytettävillä komponenteilla ja valmiilla osioilla.',
  'product.pages.f2':
    'Kolme katkaisukohtaa (työpöytä, tabletti ja matkapuhelin), joilla jokaisella on omat säätönsä.',
  'product.pages.f3': 'Kävijäanalytiikka ilman evästeitä sivuston hallintanäkymässä.',
  'product.pages.f4':
    'Monikieliset verkkosivustot kielikohtaisine osoitteineen, hreflang-merkintöineen ja Sytue AI:n avustamalla käännöksellä.',
  'product.pages.f5':
    'Kuvat tietokoneeltasi, Sytue Drivesta tai Sytue Photosista, ja vaihtoehtoinen teksti kysytään lisäyksen yhteydessä.',
  'product.pages.f6':
    'Verkkokauppa, jossa on tuotevaihtoehdot, varastosaldo, tuotekohtainen alv ja maksu Mollie-, Adyen-, Redsys- tai Stripe-palvelun kautta.',
  'product.pages.f7':
    'Tilaukset, joihin Sytue ERP laatii yksinkertaistetun laskun, ja peruuttaminen suoraan verkkosivustolta.',
  'product.pages.f8':
    'Lomakkeet suostumuksineen, viestien postilaatikko ja ilmoitukset organisaatiosi jäsenille.',
  'product.pages.f9':
    'Nimetyt versiot, esikatselu salaisen linkin takana ja palaaminen mihin tahansa aiempaan julkaisuun.',
  'product.pages.f10':
    'Koodin vienti Astroon, Reactiin, Next.js:ään ja natiivisovelluksiin sekä tuoteluettelon vienti Shopifyyn, WooCommerceen ja muille alustoille.',
  'product.pages.f11':
    'Upota reaaliaikaisia vain luku -taulukoita suoraan Sytue Dashboardsista peruttavilla yhteystunnisteilla.',
  'product.bases.tagline':
    'Ulkoiset tiedot, linkitetyt taulukot ja interaktiiviset raportit oikeuksineen ja muutoslokeineen.',
  'product.bases.standard':
    'Avoimet SQL-, CSV- ja JSON-liittimet; tietokanta valvoo itse skeemaa ja relaatioita',
  'product.bases.p1':
    'Interaktiiviset raportit 16:9-pohjalla: kaaviot, kortit, taulukot, matriisit, osittajat ja ristisuodatus.',
  'product.bases.p2':
    'Syötä taulukoita PostgreSQL-, MySQL-, MariaDB- ja SQL Server -tietokannoista tai REST-rajapinnoista manuaalisella tai ajastetulla päivityksellä.',
  'product.bases.p3':
    'Asiakkaat, tilaukset tai varasto linkitetyissä taulukoissa laskettuine kenttineen, näkymineen, lomakkeineen ja skripteineen.',
  'product.bases.p4':
    'Roolipohjaiset oikeudet, täysi muutosjälki ja avoin vienti — tietosi pysyvät EU:ssa.',
  'product.bases.f1':
    'Taulukot tyypitetyillä kentillä (teksti, luku, päivämäärä, valintaruutu, yksi/monivalinta, liite, arvio) ja lasketuilla kaavakentillä.',
  'product.bases.f2':
    'Taulukoiden väliset suhteet: linkitä tilaus asiakkaaseensa, eikä tietokanta anna katkaista linkkiä.',
  'product.bases.f3':
    'Monisivuiset interaktiiviset raportit raahattavalla 16:9-pohjalla: pylväs-, palkki-, viiva-, alue-, ympyrä-, rengas- ja hajontakaaviot, KPI-kortit, taulukot, matriisit, osittajat ja teksti.',
  'product.bases.f4':
    'Palvelinpuolen koosteet koko taulukosta ristisuodatuksella: napsauta mitä tahansa palkkia tai sektoria suodattaaksesi muun raportin.',
  'product.bases.f5':
    'Ulkoiset tietolähteet: syötä vain luku -taulukoita PostgreSQL-, MySQL-, MariaDB- ja SQL Server -tietokannoista tai REST-rajapinnoista esikatselulla ja manuaalisella tai ajastetulla päivityksellä.',
  'product.bases.f6':
    'Tallennetut näkymät ruudukko-, taulu-, galleria- ja kaavioasetteluilla, monisarakkeisella lajittelulla, suhteellisilla päivämääräsuodattimilla, taitettavilla ryhmillä, riviväreillä ja sarakeyhteenvedoilla.',
  'product.bases.f7':
    'Julkiset lomakkeet pakollisilla kentillä tietueiden keräämiseen ja eristetyt käyttäjäskriptit taulukoiden automatisointiin.',
  'product.bases.f8':
    'Näppäimistöllä käytettävä muokattava ruudukko erätoiminnoilla, solualueiden kopioinnilla/täytöllä, kumoa/tee uudelleen -toiminnoilla ja tietuekohtaisilla vastattavilla kommenteilla.',
  'product.bases.f9':
    'Vain luku -yhteydet peruttavilla tunnisteilla taulukoiden ja näkymien hakemiseen suoraan Sytue Calcusista ja Sytue Websistä.',
  'product.bases.f10':
    'Oikeudet kanta- ja taulukkokohtaisesti: omistaja, muokkaaja, kommentoija ja lukija.',
  'product.bases.f11':
    'Kantamallit, taulukoiden monistus, CSV-tuonti tai lisäys sarakekohdistuksella ja vienti CSV- tai JSON-muotoon.',
  'product.bases.f12':
    'Auditointijälki jokaisesta muutoksesta: kuka, mikä tietue ja kenttä, ennen ja jälkeen.',
  'product.cloud.f12': 'Käyttö, kustannukset ja eurooppalainen laskutus samassa konsolissa.',
  'product.cloud.f11': 'Jäsenet, API-tunnukset ja vietävä auditointiloki.',
  'product.cloud.f10': 'Yksityisyyttä kunnioittava verkkoanalytiikka ilman evästeitä.',
  'product.cloud.f9': 'Ajastetut tehtävät ja projektipohjat.',
  'product.cloud.f8': 'Pääte konttiin; käynnistä palvelu uudelleen tai keskeytä se.',
  'product.cloud.f7': 'Reaaliaikaiset lokit, mittarit ja valvonta hälytyksineen.',
  'product.cloud.f6': 'Ympäristömuuttujat ja salaisuudet ympäristöittäin.',
  'product.cloud.f5':
    'Omat verkkotunnukset automaattisella TLS:llä; uudelleenohjaukset ja otsakkeet.',
  'product.cloud.f4': 'S3-tallennus ja hallinnoidut funktiot.',
  'product.cloud.f3': 'Postgres-tietokannat automaattisella REST-rajapinnalla ja SQL-editorilla.',
  'product.cloud.f2':
    'Esikatselu jokaiselle PR:lle ja palautus mihin tahansa julkaisuun yhdellä napsautuksella.',
  'product.cloud.f1':
    'Projektit repositoriostasi (GitHub, GitLab tai oma Git), julkaisu jokaisella pushilla.',
  'product.console.f1':
    'Koontinäyttö, jossa näkyy organisaation tila ja se, mikä ansaitsee huomion tänään.',
  'product.console.f2':
    'Käyttäjät: perehdytys, jäädytys, salasanan ja MFA:n nollaus, istunnot, aliakset ja postilaatikko.',
  'product.console.f3':
    'Staattiset ryhmät ja sääntöihin perustuvat dynaamiset ryhmät; roolit oikeuksineen.',
  'product.console.f4': 'Etuoikeutettu pääsy (PIM): määräaikainen aktivointi hyväksynnällä.',
  'product.console.f5':
    'SSO SAML- tai OIDC-palveluntarjoajien kanssa yhteystestillä; käyttäjähallinta SCIM:llä.',
  'product.console.f6': 'Ehdollisen pääsyn säännöt ja luotettujen laitteiden luettelo.',
  'product.console.f7':
    'Integraatiot: OIDC-asiakkaat, SAML ja kolmansien osapuolten yhteydet; tuotteiden korvaaminen.',
  'product.console.f8': 'Sisällön tuonti: siirto muilta palveluntarjoajilta.',
  'product.console.f9':
    'Asiakirjaeditori, Rooms-kanavat, organisaatioiden väliset Rooms-säännöt ja ulkoisten allekirjoituspyyntöjen käytännöt.',
  'product.console.f10':
    'Hallinto: oikeudelliset säilytysvelvoitteet, luottamuksellisuustunnisteet, GDPR-tietosuoja- ja DSR-rekisterit, sisällön moderointi ja salasanakäytäntö.',
  'product.console.f11': 'Moduulikohtainen Sytue ERP -oikeuksien hallinta koko organisaatiollesi.',
  'product.console.f12':
    'Auditointiloki CSV-viennillä ja edelleenlähetyksellä SIEM-järjestelmääsi; palvelulokit.',
  'product.console.f13':
    'Oma verkkotunnus ja brändi: organisaation logo, korostusväri ja sähköpostin verkkotunnus.',
  'product.console.f14':
    'Tosiasiallisten käyttöoikeuksien tarkistus, työsuhteen päättymisprosessit ja tilien erätyökalut.',
  'product.id.f1':
    'Kertakirjautuminen (OpenID Connect ja OAuth 2.0 PKCE:llä) kokonaisuuteen ja sovelluksiisi.',
  'product.id.f2':
    'Kirjautuminen avaa kvanttiturvallisen salatun holvin Drivessa, Mailissa, Photosissa, Notepadsissa ja Roomsissa — avaimesi ei koskaan poistu laitteeltasi salaamattomana.',
  'product.id.f3': 'Pääsyavaimet (WebAuthn) ja TOTP-MFA palautuskoodeineen.',
  'product.id.f4':
    'Kirjaudu sähköpostilla, globaalilla @käyttäjänimellä tai vahvistetulla puhelinnumerolla ja vaihda henkilökohtainen osoitteesi säilyttäen vanhan varattuna aliaksena.',
  'product.id.f5': 'Sovellussalasanat IMAP:lle ja asiakasohjelmille, jotka eivät tue OIDC:tä.',
  'product.id.f6': 'Istunnot ja laitteet: peru yksi tai kaikki muut.',
  'product.id.f7': 'SAML-federointi IdP:si kanssa ja Sytue SAML-IdP:nä muille sovelluksille.',
  'product.id.f8': 'Käyttäjähallinta SCIM:llä hakemistostasi.',
  'product.id.f9': 'Kutsut, sähköposti- ja tekstiviestivahvistus sekä salasanan palautus.',
  'product.id.f10': 'Profiili iPhonelle ja Macille (.mobileconfig) yhdellä napautuksella.',
  'product.id.f11': 'Organisaation asettamat salasanakäytännöt ja pääsysäännöt.',
  'product.id.f12':
    'Itsepalvelun GDPR-tietovienti, itsepalvelun tilin poisto 30 päivän peruutusajalla, dynaaminen asiakasrekisteröinti (DCR) ja standardinmukainen löytäminen.',
  'product.erp.f1':
    'Kaksikymmentäneljä moduulia ja kolmekymmentäkuusi mallia yhdessä palvelussa ja yhdessä tietokannassa.',
  'product.erp.f2':
    'Mallikatalogi on dataa: jokainen moduuli määrittelee kenttänsä, tilansa ja luettelosarakkeensa.',
  'product.erp.f3':
    'Uusi moduuli on yksi JSON-tiedosto — ei DDL:ää, ei migraatiota eikä taululukitusta.',
  'product.erp.f4':
    'Yksi rajapinta kaikille kolmellekymmenellekuudelle mallille ja yksi käyttöliittymä tallennetuilla näkymillä, Kanban-tauluilla, kalenterinäkymällä ja omilla sarakkeilla.',
  'product.erp.f5':
    'Kahdenkertainen kirjanpito, jossa summat ovat kokonaisina sentteinä; ei yhtään liukulukua.',
  'product.erp.f6': 'Tietokanta tarkistaa tasapainon tapahtuman vahvistuksessa, ei sovelluskoodi.',
  'product.erp.f7':
    'Suljetut viennit ovat muuttumattomia: niitä ei voi muokata, poistaa eikä niihin voi lisätä uusia rivejä, kirjanpitokauden sulkemisen kanssa.',
  'product.erp.f8':
    'Yksi tosite, yksi vienti: uusintayritys tai kaksi avointa välilehteä ei voi kahdentaa tuottoja.',
  'product.erp.f9':
    'Espanjalainen ja eurooppalainen laskutus: muuttumaton VERI*FACTU-ketjutus, Facturae- ja UBL-verkkolaskut, hyvityslaskut, PDF-luonti ja sähköpostitoimitus.',
  'product.erp.f10':
    'Myyntisaamiset, ostovelat ja raportit: ikärakenne, erämaksumuistutukset, kassavirtaennuste, Norma 43 -pankkituonti, pääkirja, saldoluettelo, tuloslaskelma ja tase.',
  'product.erp.f11':
    'Sisäänrakennettu kassa (POS): tuoteluettelo, ostoskori, viivakoodinluku, käteis- ja korttimaksu, odottavat myynnit ja kassan sulkemislaskenta.',
  'product.erp.f12':
    'Moduuli- ja toimintokohtaiset oikeudet, hyväksyntätyönkulut, ulkoiset liittimet (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards ja valinnainen Sytue AI vahvistuksella.',
  'product.erp.f13':
    'Yhteiset nimikkeet toimitetaan kaikilla 26 kielellä, ja kääntämätön kenttä estää palvelua käynnistymästä.',
  'product.erp.f14':
    'Indekseihin perustuvat luettelot: kahdenkymmenentuhannen rivin ensimmäinen sivu palautetaan alle millisekunnissa.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Lataukset — Sytue One tietokoneelle ja mobiiliin',
  'meta.downloads.description':
    'Natiivit Sytue One -sovellukset macOS:lle, Windowsille, Linuxille, iOS:lle ja Androidille. Koko kokonaisuus laitteellasi kunkin järjestelmän omin integraatioin.',
  'downloads.overline': 'Sovellukset',
  'downloads.h1': 'Sytue One laitteellasi',
  'downloads.intro':
    'Oikeat työpöytä- ja mobiilisovellukset: ne asennetaan, toimivat 100 % offline-tilassa ilman tiliä (Sytueen yhdistäminen on valinnaista paikallisten tietojen ohjatulla latauksella), ilmoittavat järjestelmäsi kautta ja avaavat tiedostoja suoraan laitteeltasi.',
  'downloads.desktop.title': 'Tietokone',
  'downloads.desktop.body':
    'Natiivisovellukset, jotka piirtävät käyttöliittymänsä suoraan näytönohjaimellasi — ei upotettua selainta, nopea käynnistys, allekirjoitetut automaattipäivitykset, interaktiiviset järjestelmäwidgetit ja täysi offline-käyttö.',
  'downloads.apps.title': 'Vain se, mitä tarvitset',
  'downloads.apps.body':
    'Sytue One kattaa koko työpäivän. Jos haluat vain aseman, Sytue Driven voi asentaa erikseen.',
  'downloads.includes': 'Sisältää:',
  'downloads.mobile.title': 'Mobiili',
  'downloads.mobile.body':
    'Natiivit iOS- ja Android-sovellukset offline-tilalla, interaktiivisilla aloitusnäytön widgeteillä, järjestelmäilmoituksilla, Apple Pencil- ja S Pen -tuella sekä tableteille ja taitettaville laitteille mukautuvilla asetteluilla.',
  'downloads.selfhost.title': 'Onko organisaatiollasi oma verkkotunnus?',
  'downloads.selfhost.body':
    'Natiivisovellukset muodostavat yhteyden osoitteeseen sytue.eu. Jos organisaatiollasi on oma asennus, kirjaudu selaimella sen verkkotunnuksessa: sovelluskokonaisuus toimii verkossa samalla tavalla.',
  'downloads.yourSystem': 'Järjestelmäsi',
  'downloads.signInToGet': 'Kirjaudu sisään ladataksesi',
  'downloads.direct': 'Lataa {format}',
  'downloads.checksums': 'Tarkista SHA-256-tarkistussummat',
  'downloads.store': 'Näytä kaupassa {format}',
  'downloads.soon': 'Tulossa kauppaan {format}',
  'downloads.browser.text':
    'Suositko selainta? Koko kokonaisuus toimii verkossa samoin, mitään asentamatta:',
  'downloads.browser.link': 'avaa Sytue One',
  'platform.macos.req': 'macOS 11 tai uudempi · Apple Silicon ja Intel',
  'platform.windows.req': 'Windows 10 tai uudempi · 64-bittinen',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bittinen (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bittinen',
  'platform.ios.req': 'iOS 14 tai uudempi',
  'platform.android.req': 'Android 6.0 tai uudempi',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Jokainen kokonaisuuden sovellus on oma palvelumme, rakennettu avoimille, julkaistuille protokollille.',
  'footer.products': 'Tuotteet',
  'footer.resources': 'Resurssit',
  'footer.legal': 'Oikeudelliset tiedot',
  'footer.suite': 'Kokonaisuus',
  'footer.downloads': 'Lataa sovellukset',
  'footer.sales': 'Ota yhteyttä myyntiin',
  'footer.privacy': 'Tietosuoja ja GDPR',
  'footer.accessibility': 'Saavutettavuus',
  'footer.openSource': 'Avoin lähdekoodi',
  'footer.legalNotice': 'Oikeudellinen ilmoitus',
  'footer.terms': 'Ehdot',
  'footer.copyright':
    '© {year} Sytue · Tiedot isännöity EU:ssa (Scaleway fr-par / nl-ams · oma vyöhyke Madridissa).',
  'footer.privacyNotice':
    'Emme myy tietojasi emmekä jaa niitä kolmansille osapuolille. Emme käytä niitä profilointiin, mainontaan emmekä omien tai muiden palvelujen kouluttamiseen tai parantamiseen. Ne on salattu siirron aikana ja levossa, ja ne poistuvat eurooppalaisesta infrastruktuuristamme vain siltä osin kuin laskutus välttämättä vaatii, ilmoitusten lähettämiseksi sovelluksen ollessa suljettuna (push-palvelu näkee vain laitteesi ja kellonajan, ei koskaan sisältöä) sekä käyttöön ottamissasi integraatioissa, joissa kolmas osapuoli pyytää hyväksyntäsi käyttämilleen tiedoille.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Sivua ei löytynyt — Sytue One',
  'notFound.overline': 'Virhe 404',
  'notFound.title': 'Tätä sivua ei löytynyt',
  'notFound.body': 'Linkki on voinut muuttua. Palaa etusivulle tai tutustu kokonaisuuteen.',
  'notFound.home': 'Takaisin etusivulle',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Oikeudellinen ilmoitus — Sytue One',
  'meta.legal.description':
    'Sivuston www.sytue.eu ja Sytue One -palvelun omistajan tunnistetiedot: Sytue Projects, S.L.',
  'aviso.title': 'Oikeudellinen ilmoitus',
  'aviso.intro':
    'Espanjan tietoyhteiskunnan palveluista ja sähköisestä kaupankäynnistä 11. heinäkuuta 2002 annetun lain 34/2002 (LSSI) 10 artiklan mukaisesti tässä ovat tämän verkkosivuston ja Sytue One -palvelun omistajan tunnistetiedot.',
  'aviso.review.body':
    'Tämän ilmoituksen rekisteritiedot on tarkistettu kaupparekisteristä. Muu teksti on oikeudellisessa tarkastuksessa, ja sen sanamuoto voi muuttua ilman, että kuvattu asia muuttuu.',
  'aviso.owner.title': 'Omistaja',
  'aviso.owner.name': 'Toiminimi',
  'aviso.owner.form': 'Oikeudellinen muoto',
  'aviso.owner.formValue':
    'Yhden osakkaan osakeyhtiö (sociedad limitada unipersonal) Espanjan lainsäädännön mukaan',
  'aviso.owner.nif': 'Verotunniste (NIF)',
  'aviso.owner.address': 'Kotipaikka',
  'aviso.owner.registry': 'Rekisterimerkintä',
  'aviso.owner.registryValue':
    'Madridin kaupparekisteri (Registro Mercantil de Madrid), osasto 8, lehti M-887153, merkintä 1',
  'aviso.owner.email': 'Sähköposti',
  'aviso.owner.web': 'Verkkosivusto',
  'aviso.scope.title': 'Tarkoitus',
  'aviso.scope.body':
    'Tämä verkkosivusto esittelee Sytue One -kokonaisuuden ja antaa pääsyn sen sovelluksiin. Palvelun käyttöä säätelevät palveluehdot ja henkilötietojen käsittelyä tietosuojakäytäntö; molempiin on linkki jokaisen sivun alatunnisteessa.',
  'aviso.ip.title': 'Immateriaalioikeudet',
  'aviso.ip.body':
    'Tämän sivuston sisältö (tekstit, muotoilu, koodi sekä Sytue- ja Sytue One -tavaramerkit ja -logot) kuuluu Sytue Projects, S.L:lle tai sitä käytetään lisenssillä. Yhteensopivuusviitteinä mainitut kolmansien osapuolten tuotenimet ovat omistajiensa tavaramerkkejä.',
  'aviso.liability.title': 'Vastuu',
  'aviso.liability.body':
    'Sytue Projects, S.L. pyrkii pitämään tämän sivuston saatavilla ja ajan tasalla takaamatta, ettei katkoksia tai virheitä esiinny. Yhtiö ei vastaa niiden kolmansien osapuolten sivustojen sisällöstä, joihin se linkittää.',
  'aviso.law.title': 'Sovellettava laki',
  'aviso.law.body':
    'Tähän ilmoitukseen sovelletaan Espanjan lakia. Jos olet kuluttaja, säilytät oikeudet ja oikeuspaikan, jotka Euroopan unionissa sijaitsevan asuinmaasi laki sinulle antaa.',
  'aviso.updated': 'Päivitetty viimeksi: syyskuu 2026.',
  'meta.accessibility.title': 'Saavutettavuusseloste — Sytue One',
  'meta.accessibility.description':
    'Kuinka saavutettavia Sytue One -kokonaisuus ja tämä verkkosivusto ovat, mitä mittaamme, mikä vielä puuttuu ja miten voit kertoa meille.',
  'a11y.title': 'Saavutettavuusseloste',
  'a11y.intro':
    'Sytue haluaa, että jokainen voi käyttää Sytue Onea ja tätä verkkosivustoa riippumatta käytössä olevasta apuvälineestä. Tämä seloste koskee sivustoa www.sytue.eu ja kokonaisuuden verkkosovelluksia.',
  'a11y.standard.title': 'Standardi, jonka mukaan toimimme',
  'a11y.standard.body':
    'Suunnittelemme ja toteutamme WCAG 2.1 -ohjeiden AA-tason mukaisesti; siihen viittaavat eurooppalainen standardi EN 301 549 ja Euroopan esteettömyyssäädös (direktiivi (EU) 2019/882).',
  'a11y.status.title': 'Vaatimustenmukaisuuden tila',
  'a11y.status.body':
    'Osittain vaatimusten mukainen: suurin osa kokonaisuudesta täyttää standardin, ja alla luetellut osat eivät vielä täytä sitä kokonaan. Riippumatonta auditointia ei ole vielä teetetty.',
  'a11y.measures.title': 'Mitä teemme tavoitteen eteen',
  'a11y.measures.design':
    'Yksi suunnittelujärjestelmä koko kokonaisuudelle: tekstivärit tarkistetulla kontrastilla, näkyvä kohdistuksen korostus jokaisessa säätimessä sekä valikoiden, valintaikkunoiden ja luetteloiden käyttö näppäimistöllä.',
  'a11y.measures.ci':
    'Automaattiset saavutettavuustarkastukset (Lighthouse) ajetaan integraatioputkessa jokaisen julkisen verkkosivuston muutoksen yhteydessä.',
  'a11y.measures.system':
    'Käyttöliittymä noudattaa järjestelmäsi asetuksia: tumma tai vaalea teema, vähennetty liike ja tekstin koko, ilman kiinteitä pikselikokoja lomakekentissä.',
  'a11y.measures.text':
    'Jokaisella kuvalla, kuvakkeella ja tyhjällä tilalla on tekstivastine, ja jokainen sivu ilmoittaa kielensä, jotta ruudunlukijat ääntävät sen oikein.',
  'a11y.limits.title': 'Tunnetut rajoitukset',
  'a11y.limits.body':
    'Laskentataulukon ruudukko, diapohja ja PDF-merkinnät ovat monimutkaisia editoreja, jotka vaativat vielä työtä, jotta niitä voi käyttää täysin näppäimistöllä ja ruudunlukijalla. Käyttäjien lataamat asiakirjat ja tiedostot näytetään sellaisinaan, emmekä muokkaa niitä.',
  'a11y.feedback.title': 'Kerro, mikä ei toimi',
  'a11y.feedback.body':
    'Jos jokin kokonaisuudessa tai tällä sivustolla on sinulle vaikeaa tai mahdotonta käyttää, kirjoita meille, niin selvitämme asian ja palaamme asiaan:',
  'a11y.enforcement.title': 'Jos et ole tyytyväinen',
  'a11y.enforcement.body':
    'Jos olet ilmoittanut esteestä etkä ole tyytyväinen vastaukseemme, voit ottaa yhteyttä maasi saavutettavuudesta vastaavaan viranomaiseen Euroopan esteettömyyssäädöksen mukaisesti.',
  'a11y.updated':
    'Tämä seloste on laadittu syyskuussa 2026, ja se tarkistetaan, kun kokonaisuus muuttuu olennaisesti.',
  'meta.openSource.title': 'Avoin lähdekoodi — Sytue One',
  'meta.openSource.description':
    'Sytue rakentaa lähes kaiken alusta asti, mutta ei keksi uudelleen sitä, mikä jo toimii hyvin. Avoimen lähdekoodin projektit, joihin sarja nojaa.',
  'oss.title': 'Avoin lähdekoodi',
  'oss.intro':
    'Sytue rakentaa lähes kaiken alusta asti: sähköpostin, editorit, kalenterin. Mutta se ei keksi uudelleen sitä, mikä jo toimii hyvin. Nämä ovat avoimen lähdekoodin projekteja, joihin jotkin sarjan osat nojaavat.',
  'oss.livekit.body': 'Sytue Roomsin puheluiden reaaliaikainen ääni ja video toimivat LiveKitillä.',
  'oss.postgres.body':
    'Jokainen sarjan palvelu tallentaa tietonsa PostgreSQL-tietokantaan, yksi tietokanta per organisaatio.',
  'meta.privacy.title': 'Tietosuoja ja GDPR — Sytue One',
  'meta.privacy.description':
    'Miten Sytue One käsittelee henkilötietoja: rekisterinpitäjä, tiedot, oikeusperusteet, säilytys, käsittelijät, tietoturva, kansainväliset siirrot ja GDPR:n mukaiset oikeutesi.',
  'legal.overline': 'Oikeudelliset tiedot',
  'legal.updated': 'Päivitetty viimeksi: heinäkuu 2026.',
  'legal.review.title': 'Oikeudellisessa tarkastuksessa.',
  'privacy.title': 'Tietosuoja ja GDPR',
  'privacy.review.body':
    'Tämä käytäntö kuvaa tarkasti, miten käsittelemme tietoja tänään. Täsmälliset säilytysajat täydennetään lopulliseen versioon, jonka lakitiimimme tarkastaa.',
  'privacy.controller.title': 'Rekisterinpitäjä',
  'privacy.controller.body':
    'Sytue Projects, S.L. (espanjalainen verotunniste B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Espanja; merkitty Madridin kaupparekisteriin, osasto 8, lehti M-887153) on Sytue One -kokonaisuuden tarjoajana palvelun tilien ja organisaatioiden tietojen rekisterinpitäjä. Tietosuojayhteystieto:',
  'privacy.data.title': 'Mitä tietoja käsittelemme',
  'privacy.data.account.label': 'Tilin tiedot:',
  'privacy.data.account.body':
    'nimi, sähköpostiosoite ja organisaatio, joita hallinnoi Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Organisaatiosi sisältö:',
  'privacy.data.content.body':
    'sähköposti, tiedostot, asiakirjat, kalenteri ja viestit, joita organisaatiosi isännöi kokonaisuudessa. Tämä sisältö kuuluu organisaatiollesi.',
  'privacy.data.technical.label': 'Tekniset käyttötiedot:',
  'privacy.data.technical.body':
    'käyttölokit ja yhteystiedot, jotka ovat tarpeen tietoturvan, väärinkäytösten estämisen ja palvelun toiminnan kannalta.',
  'privacy.data.note':
    'Emme myy tietoja emmekä käytä niitä mainontaan. Sytuen hallinnoima infrastruktuuri ja tallennus sijaitsevat Euroopan unionissa (Scaleway, alueet fr-par ja nl-ams sekä paikallinen infrastruktuuri Madridissa), ja tiedot salataan siirron aikana (TLS 1.3) ja tallennettuina. Yhteydet ulkoisiin palveluihin lähettävät hyväksymäsi tiedot niiden palveluntarjoajalle tämän sijainnin ja ehtojen mukaisesti.',
  'privacy.basis.title': 'Oikeusperuste',
  'privacy.basis.body':
    'Käsittely perustuu GDPR:n 6 artiklan oikeusperusteisiin: organisaatiosi kanssa tehdyn palvelusopimuksen täyttäminen, oikeutettu etumme tietoturvaan ja väärinkäytösten estämiseen, lakisääteisten velvoitteiden noudattaminen ja, kun sitä nimenomaisesti pyydetään, suostumuksesi. Yksityiskohdat perusteittain ja käsittelytoimittain sisältyvät lopulliseen tekstiin.',
  'privacy.retention.title': 'Säilytys',
  'privacy.retention.body':
    'Säilytämme tilin tiedot ja sisällön niin kauan kuin organisaatiosi pitää palvelun aktiivisena. Kun tili tai organisaatio suljetaan, tiedot poistetaan tai anonymisoidaan kohtuullisessa ajassa lukuun ottamatta sitä, mitä meidän on säilytettävä lain nojalla (esimerkiksi laskutus). Tekniset käyttölokit tyhjennetään säännöllisesti. Täsmälliset säilytysajat luokittain esitetään lopullisessa versiossa. Sisältöä koskevat ilmoitukset säilytetään niin kauan kuin ne ovat avoinna, ja ne poistetaan kaksitoista kuukautta käsittelyn jälkeen.',
  'privacy.processors.title': 'Käsittelijät ja alikäsittelijät',
  'privacy.processors.body':
    'Infrastruktuuripalvelujen tarjoajamme on Scaleway (alueet fr-par ja nl-ams), joka toimii henkilötietojen käsittelijänä yksinomaan Euroopan unionissa; lisäksi ylläpidämme omaa vyöhykettä Madridissa (Espanja) omissa tiloissamme. Tilausmaksuissa käytämme Mollie B.V:tä (Alankomaat), joka käsittelee vain maksuun tarvittavat tiedot. Emme käytä alikäsittelijöitä ETA:n ulkopuolella. Alikäsittelijöiden luettelo julkaistaan ja pidetään ajan tasalla, ja jokaisesta lisäyksestä ilmoitetaan etukäteen.',
  'privacy.security.title': 'Tietoturva',
  'privacy.security.body':
    'Sovellamme GDPR:n mukaisia teknisiä ja organisatorisia toimenpiteitä: salaus siirron aikana (TLS 1.3) ja levossa, organisaatioiden eristäminen (multi-tenant rivitason suojauksella), vahva tunnistautuminen (MFA/WebAuthn), käytön lokitus ja vähimpien oikeuksien periaate. Mikään järjestelmä ei ole erehtymätön: jos tietoturvaloukkaus koskee sinua, ilmoitamme siitä asetuksen määräajoissa.',
  'privacy.cookies.title': 'Evästeet',
  'privacy.cookies.body':
    'Käytämme vain teknisiä evästeitä, jotka ovat tarpeen kertakirjautumisen ja istunnon suojauksen kannalta. Emme käytä mainosevästeitä emmekä kolmansien osapuolten seurantaevästeitä, joten seurannalle ei tarvita suostumusmuuria.',
  'privacy.transfers.title': 'Kansainväliset siirrot',
  'privacy.transfers.body':
    'Sytuen hallinnoima tietojenkäsittely ja isännöinti tapahtuvat Euroopan unionin alueilla. Käyttäjän käyttöön ottamat ulkoiset yhteydet lähettävät hyväksytyt tiedot palveluntarjoajalleen; niiden sijainti riippuu palveluntarjoajasta ja sen asetuksista. Sovelluksen tai selaimen ollessa suljettuna lähetettävät ilmoitukset voivat myös käyttää ulkoisia palveluja. Laitteen push-palvelu (Google, Mozilla tai Apple selaimesi tai puhelimesi mukaan) näkee laitteesi anonyymin tunnisteen ja kunkin ilmoituksen kellonajan — ei koskaan sisältöä, joka kulkee päästä päähän salattuna ja lähetetään iOS:ssä tyhjänä. Voit poistaa ilmoitukset käytöstä, jolloin EU:sta ei poistu edes tämä.',
  'privacy.rights.title': 'Oikeutesi',
  'privacy.rights.body1':
    'GDPR antaa sinulle oikeuden tarkastaa, oikaista ja poistaa tietosi, vastustaa käsittelyä, rajoittaa sitä sekä siirtää tiedot järjestelmästä toiseen. Voit käyttää oikeuksiasi kirjoittamalla osoitteeseen',
  'privacy.rights.body2':
    '; vastaamme asetuksen määräajoissa. Sinulla on myös oikeus tehdä valitus',
  'privacy.rights.authority': 'valvontaviranomaisellesi',
  'privacy.dpo.title': 'Tietosuojavastaava (DPO)',
  'privacy.dpo.body':
    'Tietosuojaa koskevissa kysymyksissä tai tietosuojavastaavan tavoittamiseksi:',
  'privacy.minors.title': 'Alaikäiset',
  'privacy.minors.body':
    'Sytue One on palvelu organisaatioille ja ammatilliseen käyttöön; sitä ei ole suunnattu alaikäisille, emmekä tietoisesti kerää alaikäisten tietoja.',
  'privacy.changes.title': 'Tämän käytännön muutokset',
  'privacy.changes.body':
    'Jos päivitämme tätä käytäntöä, muutamme ”päivitetty viimeksi” -päivämäärän, ja jos muutokset ovat olennaisia, kerromme niistä palvelun kanavien kautta ennen niiden voimaantuloa.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Palveluehdot — Sytue One',
  'meta.terms.description':
    'Sytue Onen palveluehdot: palveluntarjoaja, laajuus, tilit ja organisaatiot, hyväksyttävä käyttö, saatavuus, tietosi, immateriaalioikeudet ja sovellettava laki.',
  'terms.title': 'Palveluehdot',
  'terms.review.body':
    'Nämä ehdot kuvaavat palvelua ja sen käyttöä täsmälleen sellaisena kuin se tänään toimii. Täsmälliset sopimusehdot (palvelutaso, vastuu ja oikeuspaikka) täydennetään lopulliseen versioon, jonka lakitiimimme tarkastaa.',
  'terms.provider.title': 'Kuka palvelua tarjoaa',
  'terms.provider.body':
    'Sytue Onea tarjoaa Sytue Projects, S.L. (espanjalainen verotunniste B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Espanja; merkitty Madridin kaupparekisteriin, osasto 8, lehti M-887153) yksinomaan Euroopan unionissa sijaitsevasta infrastruktuurista (Scaleway, alueet fr-par ja nl-ams, sekä oma vyöhyke Madridissa), ja palveluun sovelletaan EU:n lainsäädäntöä.',
  'terms.scope.title': 'Palvelun laajuus',
  'terms.scope.body':
    'Sytue One on organisaatioiden tuottavuuspaketti: identiteetti (Sytue ID), sähköposti, tiedostot, asiakirjat, kalenteri, yhteystiedot ja viestintä videopuheluineen. Palvelusta sovitaan organisaatiokohtaisesti.',
  'terms.accounts.title': 'Tilit ja organisaatiot',
  'terms.accounts.body':
    'Jokainen organisaatio hallinnoi käyttäjiään, ryhmiään ja oikeuksiaan Sytue ID:n kautta (SSO + MFA). Organisaation hallinto vastaa tilien lisäämisestä ja poistamisesta sekä palvelun käytöstä niiden kautta.',
  'terms.use.title': 'Hyväksyttävä käyttö',
  'terms.use.body':
    'Sitoudut käyttämään palvelua lainmukaisesti etkä käytä sitä laittomaan toimintaan, roskapostiin, haittaohjelmien levittämiseen, kolmansien osapuolten oikeuksien loukkaamiseen tai mihinkään käyttöön, joka vaarantaa palvelun turvallisuuden tai saatavuuden muille organisaatioille.',
  'terms.availability.title': 'Saatavuus ja tuki',
  'terms.availability.body1':
    'Pyrimme korkeaan saatavuuteen ja teemme ylläpitoa ja parannuksia jatkuvasti. Täsmälliset palvelutasositoumukset (SLA), kun ne koskevat pakettiasi, on määritetty palvelusopimuksessa. Tukea annetaan osoitteessa',
  'terms.data.title': 'Tietosi',
  'terms.data.body1':
    'Sisältö, jota organisaatiosi isännöi kokonaisuudessa, kuuluu organisaatiollesi. Kokonaisuus on rakennettu avoimille standardeille (OIDC, JMAP, CalDAV, CardDAV, WebDAV), joten tietosi pysyvät siirrettävinä ja voit viedä ne mukanasi. Henkilötietojen käsittelyä kuvataan sivulla',
  'terms.ip.title': 'Immateriaalioikeudet',
  'terms.ip.body':
    'Sytue One -ohjelmisto on Sytuen alkuperäistä työtä, ja sitä suojaavat asianmukaiset immateriaalioikeudet. Säilytät omistusoikeuden sisältöön, jota organisaatiosi isännöi kokonaisuudessa; käsittelemme sitä vain palvelun tarjoamiseksi.',
  'terms.liability.title': 'Vastuu',
  'terms.liability.body':
    'Teemme kaikkemme luotettavan ja turvallisen palvelun eteen. Sovellettavat takuut ja vastuunrajoitukset on määritetty palvelusopimuksessa; mikään näissä ehdoissa ei rajaa pois vastuuta, jonka poissulkemista laki ei salli.',
  'terms.contact.title': 'Sopimukset ja yhteystiedot',
  'terms.contact.body1':
    'Sopimusehtoja, organisaatiokohtaisia hintoja tai muita palvelua koskevia kysymyksiä varten kirjoita osoitteeseen',
  'terms.changes.title': 'Muutokset',
  'terms.changes.body':
    'Voimme päivittää näitä ehtoja vastaamaan palvelun tai lainsäädännön muutoksia. Jos muutokset ovat olennaisia, kerromme niistä palvelun kanavien kautta ennen niiden voimaantuloa ja päivitämme ”päivitetty viimeksi” -päivämäärän.',
  'terms.law.title': 'Sovellettava laki',
  'terms.law.body':
    'Palveluun sovelletaan Euroopan unionin lainsäädäntöä ja palveluntarjoajan kotimaan lakia. Riitojen ratkaisun oikeuspaikka määritetään lopullisessa tekstissä. Tästä riippumatta säilytät oikeutesi tehdä valitus tietosuojaa valvovalle viranomaiselle.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suvereeni eurooppalainen tuottavuuspaketti. Identiteetti, sähköposti, tiedostot, asiakirjat, kalenteri, chat, videopuhelut ja PaaS, 100 % EU:ssa.',
  'seo.org.slogan': 'Tuottavuutesi, suvereeni ja eurooppalainen.',
  'seo.website.alternateName': 'Sytue One — Eurooppalainen toimistopaketti',
  'seo.office.appName': 'Sytue One — Eurooppalainen toimistopaketti',
  'seo.software.description':
    'Suvereeni eurooppalainen tuottavuuspaketti: sähköposti (JMAP), tiedostot (WebDAV), yhteismuokattavat asiakirjat, kalenteri (CalDAV), yhteystiedot (CardDAV), chat, videopuhelut ja PaaS. SSO Sytue ID:llä.',
  'seo.software.keywords':
    'eurooppalainen office, eurooppalainen toimistopaketti, tekstinkäsittely, taulukkolaskenta, esitykset, PDF-editori, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Kertakirjautuminen (SSO) + MFA/WebAuthn',
  'seo.software.f2':
    'Sähköposti, tiedostot, asiakirjat, kalenteri, yhteystiedot, chat ja videopuhelut',
  'seo.software.f3': 'Julkaisu- ja hallinnoitujen tietojen alusta',
  'seo.software.f4': 'Tiedot 100 % EU:ssa (Scaleway)',
  'seo.offer.description': 'Maksuton kokeilu, korttia ei tarvita.',
  'seo.downloads.description':
    'Sytue One -kokonaisuuden natiivisovellukset tietokoneelle (macOS, Windows, Linux) ja mobiiliin (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Maksuton',
  'home.pricing.personal.freeStorage': '5 Gt, yhdelle henkilölle',
  'home.pricing.personal.freeBody':
    'Sähköposti, tiedostot, kuvat, asiakirjat, kalenteri, yhteystiedot, muistiinpanot ja huoneet. Ei korttia eikä aikarajaa.',
  'home.pricing.personal.note':
    'Organisaatiosi on sähköpostisi: ei organisaation hallintaa, ERP:tä eikä Dashboardsia, mutta kaikki muu, myös Sytue Admin integraatioillesi ja siirroillesi.',
  'home.pricing.personal.cta': 'Luo maksuton tili',
  'grid.orgOnly': 'Vain organisaatioille',
  'grid.enDesarrollo': 'Kehitteillä',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 Gt käyttäjää kohden',
  'home.pricing.paidBody':
    'Organisaatioille ja myös yksittäiselle henkilölle. Koko kokonaisuus, mukana Sytue ERP, Sytue Dashboards ja Sytue Admin organisaatiosi johtamiseen.',
  'home.pricing.thirdParty':
    'Jokainen paketti antaa yhdistää oman tallennustilan: Google Drive, Microsoft OneDrive, S3-säilö (Scaleway, OVH, Hetzner, Wasabi, MinIO), WebDAV-palvelin kuten Nextcloud tai Internxt, tai NAS omissa tiloissasi — ilman avoimia portteja, Sytuen tunnelin kautta. Yhdistettyihin tallennustiloihin tallennettujen tietojen varmuuskopiointi ja palautus ovat asiakkaan (sinun) vastuulla, ja Sytue® vapautetaan kaikesta vastuusta tietojen menetykseen Sytue®:en yhdistetyissä tallennustiloissa.',
  'home.pricing.soon': 'Tulossa pian',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 Tt käyttäjää kohden',
  'home.pricing.enterprise.support': 'Premium-tuella.',
  'home.pricing.education': 'Oppilaitokset: Pro 50 % edullisemmin.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Eurooppalainen toimisto',
  'home.office.title': 'Eurooppalainen toimistopaketti, kirjoitettu alusta alkaen',
  'home.office.body':
    'Docus, Calcus, Diapos ja CertiPDF toimivat Sytuen omalla toimistomoottorilla — ilman kolmannen osapuolen moottoreita — ja tukevat natiivisti DOCX-, XLSX-, PPTX-, ODF- ja PDF-tiedostoja selaimessa ja työpöytäsovelluksissa.',
  'home.office.cta': 'Tutustu Sytuen eurooppalaiseen toimistopakettiin',
  'productPage.officeSuite.title': 'Osa Sytuen eurooppalaista toimistopakettia',
  'productPage.officeSuite.body':
    'Asiakirjat, taulukot, esitykset ja PDF-tiedostot jakavat saman eurooppalaisen moottorin, Drive-tallennustilan ja reaaliaikaisen yhteismuokkauksen.',
  'productPage.officeSuite.link': 'Katso koko eurooppalainen toimistopaketti',
  'meta.office.title': 'Eurooppalainen toimisto — Sytue One: 100 % EU:ssa',
  'meta.office.description':
    'Sytue One on suvereeni eurooppalainen toimistopaketti EU:ssa: asiakirjat, taulukot, esitykset, PDF, sähköposti ja Drive. Yhteensopiva Word-, Excel-, PowerPoint- ja ODF-tiedostojen kanssa.',
  'office.overline': 'Eurooppalainen toimisto',
  'office.h1': 'Eurooppalainen toimistopaketti, rakennettu alusta alkaen EU:ssa',
  'office.intro':
    'Asiakirjat, laskentataulukot, esitykset ja PDF-tiedostot yhdessä suvereenissa eurooppalaisessa toimistopaketissa yhdessä sähköpostin, pilvitiedostojen, kalenterin ja videopuheluiden kanssa. Avaa ja tallenna Word-, Excel-, PowerPoint- ja OpenDocument-tiedostoja selaimessa tai natiiveissa sovelluksissa.',
  'office.note':
    'Maksuton henkilökohtainen taso (5 Gt, ei korttia). Oma moottori. 100 % EU-infrastruktuuri.',
  'office.apps.title': 'Neljä toimistoeditoria ja koko työympäristö',
  'office.apps.subtitle':
    'Jokainen editori on Sytuen alusta alkaen kirjoittama ja tallentaa automaattisesti eurooppalaiseen Driveesi versiohistorian ja reaaliaikaisen yhteismuokkauksen kanssa.',
  'office.apps.docs.summary':
    'Tekstinkäsittely tyyleillä, taulukoilla, viitteillä, joukkokirjeillä, muutosten seurannalla ja viennillä DOCX-, ODT- ja PDF-muotoon.',
  'office.apps.sheets.summary':
    'Taulukkolaskenta kaavoilla, pivot-taulukoilla, kaavioilla, Ratkaisimella, makroilla ja täydellä XLSX-, ODS- ja PDF-yhteensopivuudella.',
  'office.apps.slides.summary':
    'Esitykset organisaation teemoilla, SmartArt-grafiikalla, esittäjän näkymällä ja viennillä PPTX-, ODP- ja PDF-muotoon.',
  'office.apps.pdf.summary':
    'Natiivi PDF-katselu ja -muokkaus: merkinnät, lomakkeet, allekirjoitukset, pysyvä peittäminen ja sivujen hallinta.',
  'office.connected.title': 'Muu toimisto, valmiiksi yhdistettynä',
  'office.compat.title': 'Avoimet tiedostomuodot ja aito yhteensopivuus',
  'office.compat.subtitle':
    'Työskentele sujuvasti Microsoft Office- ja OpenDocument-tiedostojen kanssa luopumatta eurooppalaisesta tietosuvereniteetista tai avoimista standardeista.',
  'office.compat.colApp': 'Sovellus',
  'office.compat.colRole': 'Toimistotehtävä',
  'office.compat.colFormats': 'Yhteensopivat muodot ja standardit',
  'office.compat.docsRole': 'Tekstiasiakirjat',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Laskentataulukot',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Esitykset',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF-asiakirjat',
  'office.compat.pdfFormats':
    'PDF (ISO 32000), lomakkeet, merkinnät, allekirjoitukset, peittäminen',
  'office.compat.suiteRole': 'Sähköposti, tiedostot, kalenteri ja yhteystiedot',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — siirtyminen Microsoft 365:stä ja Google Workspacesta',
  'office.pillars.title': 'Miksi valita Sytue eurooppalaiseksi toimistopaketiksi',
  'office.pillars.engine.title': 'Oma eurooppalainen toimistomoottori',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos ja CertiPDF ovat Sytue Projects, S.L.:n EU:ssa alusta alkaen kehittämiä alkuperäisiä ohjelmistoja — eivät kolmannen osapuolen moottorin haaraumia.',
  'office.pillars.eu.title': '100 % Euroopan unionissa',
  'office.pillars.eu.body':
    'Kaikki tiedot säilyvät Scalewayn eurooppalaisilla alueilla (Pariisi ja Amsterdam) sekä omassa Madridin konesalissamme GDPR:n mukaisesti ilman ETA:n ulkopuolisia alikäsittelijöitä tai mainosprofiileja.',
  'office.pillars.native.title': 'Selain ja aidot natiivisovellukset',
  'office.pillars.native.body':
    'Työskentele missä tahansa selaimessa tai asenna natiivit työpöytäsovellukset Windowsille, macOS:lle, Ubuntulle ja Linuxille sekä mobiilisovellukset iOS:lle ja Androidille.',
  'office.pillars.migration.title': 'Avustettu siirtyminen ja oma tallennustila',
  'office.pillars.migration.body':
    'Tuo sähköpostit, tiedostot, kalenterit ja yhteystiedot Microsoft 365:stä tai Google Workspacesta tai liitä Google Drive, Microsoft OneDrive, Nextcloud, S3 tai paikallinen NAS.',
  'office.faq.title': 'Usein kysyttyä Sytuen eurooppalaisesta toimistopaketista',
  'office.faq.q1': 'Mitä Sytue Onen eurooppalaiseen toimistopakettiin kuuluu?',
  'office.faq.a1':
    'Sytue One yhdistää neljä alusta alkaen kirjoitettua editoria — Sytue Docus (asiakirjat), Sytue Calcus (taulukot), Sytue Diapos (esitykset) ja Sytue CertiPDF (PDF) — sekä Sytue Mailin, Driven, Calendarin, Contactsin, Notepadsin, Roomsin ja Sytue ID:n yhden kirjautumisen taakse.',
  'office.faq.q2':
    'Onko se yhteensopiva Microsoft Officen (Word, Excel, PowerPoint) ja OpenDocumentin kanssa?',
  'office.faq.a2':
    'Kyllä. Docus, Calcus ja Diapos avaavat, muokkaavat ja vievät sekä Microsoft Office -muotoja (DOCX, XLSX, PPTX) että OpenDocument-muotoja (ODT, ODS, ODP) ja PDF:ää. CertiPDF tukee natiivisti ISO 32000 PDF -standardia.',
  'office.faq.q3': 'Onko tämä eurooppalainen toimistopaketti ilmainen vai mitä se maksaa?',
  'office.faq.a3':
    'Yhdelle henkilölle on pysyvästi ilmainen taso 5 Gt:n tallennustilalla ilman maksukorttia tai aikarajaa. Organisaatioille Pro maksaa 5 € käyttäjää kohden kuukaudessa (200 Gt, oppilaitoksille −50 %) ja Enterprise 25 € käyttäjää kohden kuukaudessa (1 Tt), alv 0 %.',
  'office.faq.q4': 'Miten Sytuen toimistomoottori eroaa muista eurooppalaisista paketeista?',
  'office.faq.a4':
    'Sytue ei paketoi uudelleen eikä haaroita kolmannen osapuolen toimistomoottoreita. Jokainen editori — Docus, Calcus, Diapos ja CertiPDF — ja jokainen palvelu on alkuperäistä eurooppalaista ohjelmistoa avoimilla protokollilla.',
  'office.faq.q5': 'Missä asiakirjat säilytetään ja miten GDPR toteutuu?',
  'office.faq.a5':
    'Kaikki hallittu infrastruktuuri ja tallennus toimivat yksinomaan Euroopan unionissa: Scalewayn alueilla Pariisissa (fr-par) ja Amsterdamissa (nl-ams) sekä Madridin omassa vyöhykkeessä. Tiedot salataan siirrossa (TLS 1.3) ja levossa, eikä niitä koskaan myydä tai käytetä mainontaan tai tekoälyn kouluttamiseen.',
  'office.faq.q6':
    'Toimiiko paketti selaimessa ja työpöytäsovelluksena Windowsissa, macOS:ssa ja Linuxissa?',
  'office.faq.a6':
    'Kyllä. Koko toimistopaketti toimii moderneissa selaimissa reaaliaikaisella yhteismuokkauksella ja tarjoaa myös natiivit asennuspaketit Windowsille, macOS:lle, Ubuntulle/Debianille ja Linuxille sekä iOS- ja Android-sovellukset.',
  'office.faq.q7': 'Miten organisaatio voi siirtyä Microsoft 365:stä tai Google Workspacesta?',
  'office.faq.a7':
    'Sytue Admin sisältää työkalut sähköpostien, tiedostojen, kalenterien ja yhteystietojen tuontiin Microsoft 365:stä tai Google Workspacesta, ja kaikissa tasoissa voi yhdistää myös Google Driven, Microsoft OneDriven, Nextcloud/WebDAV:n, S3:n tai oman NAS:n.',
};
