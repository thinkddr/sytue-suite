/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fi: AppCatalog<typeof en> = {
  'app.title': 'Oma tili',
  'app.description': 'Oma tili — Sytue-tilisi profiili, tietoturva ja käyttöoikeudet.',
  'app.lead': 'Profiilisi, miten kirjaudut ja suojaat tilin ja missä se on auki.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Tietoturvatarkistus',
  'checkup.all_good': 'Kaikki kunnossa: tilisi on hyvin suojattu.',
  'checkup.dos_pasos': 'Kaksivaiheinen vahvistus on pois päältä: pelkkä salasana avaa tilin.',
  'checkup.recuperacion':
    'Ilman pääsyavainta tai Sytuen ulkopuolista palautussähköpostia unohtunut salasana voi jättää sinut ulos: Sytue-postilaatikko ei aukea ennen kuin olet kirjautunut. Lisää jompikumpi; pääsyavaimella kirjaudut ilman salasanaa.',
  'checkup.sesiones': 'Avoimet istunnot muilla laitteilla: {count}',
  'checkup.contrasenas_app': 'Sovellussalasanat käyttämättä 90 päivää: {count}',
  'checkup.dispositivos': 'Luotetut laitteet näkemättä 90 päivää: {count}',
  'checkup.turn_on': 'Ota käyttöön',
  'checkup.add': 'Lisää',
  'checkup.review': 'Tarkista',

  'profile.title': 'Profiili',
  'profile.name': 'Näyttönimi',
  'profile.name.hint': 'Näin näyt koko paketissa.',
  'profile.username': 'Käyttäjänimi',
  'profile.username.hint':
    'Muiden organisaatioiden ihmiset löytävät sinut Sytue Onessa sen avulla ja voivat kirjoittaa tai soittaa sinulle.',
  'profile.email': 'Sähköpostiosoite',
  'profile.email.hint': 'Vahvistettu. Sen vaihtaminen on erillinen prosessi.',
  'profile.save': 'Tallenna muutokset',
  'profile.saving': 'Tallennetaan…',
  'profile.saved': 'Muutokset tallennettu.',
  'profile.failed': 'Muutoksia ei voitu tallentaa. Yritä uudelleen.',
  'profile.avatarChange': 'Vaihda avatar',
  'profile.avatarAdd': 'Lisää avatar',
  'profile.avatarPresets': 'Esiasetetut värit',
  'profile.avatarUpload': 'Lataa kuva…',
  'profile.avatarRemove': 'Poista avatar',
  'photo.errorFormat': 'Muotoa ei tueta. Käytä JPEG-, PNG-, WebP- tai GIF-muotoa.',
  'photo.errorProcess': 'Kuvaa ei voitu käsitellä.',
  'photo.errorTooLarge': 'Kuva on liian suuri optimoinnin jälkeenkin.',
  'photo.errorRead': 'Kuvaa ei voitu lukea.',
  'sessions.title': 'Avoimet istunnot',
  'sessions.current': 'Tämä laite',
  'sessions.signed_in': 'Kirjauduttu {time}',
  'sessions.close_one': 'Sulje tämä istunto',
  'sessions.close_named': 'Sulje istunto laitteella {device}',
  'sessions.close_one_confirm':
    '{device} kirjataan ulos, ja sen on kirjauduttava uudelleen käyttääkseen tiliäsi.',
  'sessions.close_others': 'Sulje kaikki istunnot',
  'sessions.close_others_note': 'Myös tämä: sinun täytyy kirjautua uudelleen sisään.',
  'sessions.close_all_confirm':
    'Kaikki istunnot suljetaan, myös tämä. Sinun on kirjauduttava uudelleen jokaisella laitteella.',
  'sessions.empty': 'Muita istuntoja ei ole avoinna.',
  'sessions.failed': 'Istuntojasi ei voitu ladata.',
  'common.loading': 'Ladataan…',
  'common.retry': 'Yritä uudelleen',
  'devices.title': 'Laitteet',
  'devices.current': 'Tämä laite',
  'devices.trusted': 'Luotettu',
  'devices.trust': 'Merkitse luotetuksi',
  'devices.forget': 'Unohda tämä laite',
  'devices.forget_named': 'Unohda {device}',
  'devices.forget_confirm':
    '{device} ei ole enää tunnettu ja menettää luotetun tilansa. Uusi kirjautuminen siltä lasketaan uudeksi laitteeksi.',
  'devices.empty': 'Laitteita ei ole vielä tunnistettu.',
  'devices.failed': 'Laitteitasi ei voitu ladata.',
  'signature.title': 'Tallennettu allekirjoitus',
  'signature.help':
    'Allekirjoitus, jonka pyysit CertiPDF:ää muistamaan käsin allekirjoittaessa. Se on tallennettu salattuna tiliisi.',
  'signature.empty':
    'Sinulla ei ole tallennettua allekirjoitusta. Kun allekirjoitat käsin CertiPDF:ssä, valitse «Muista allekirjoitukseni».',
  'signature.failed': 'Tallennettua allekirjoitusta ei voitu ladata.',
  'signature.preview': 'Tallennettu allekirjoituksesi',
  'signature.saved_on': 'Tallennettu {date}',
  'signature.delete': 'Poista tallennettu allekirjoitus',
  'signature.delete_confirm':
    'Tallennettu allekirjoituksesi poistetaan. Jo allekirjoitetut asiakirjat säilyttävät sen; kun seuraavan kerran allekirjoitat käsin, sinun on piirrettävä se uudelleen.',
  'security.title': 'Tietoturva',
  'security.failed': 'Jokin meni pieleen. Yritä uudelleen.',
  'security.too_many': 'Liian monta yritystä. Odota muutama minuutti ja yritä uudelleen.',
  'security.password.not_valid':
    'Uusi salasana ei täytä vaatimuksia. Tarkista luettelo ja yritä uudelleen.',
  'security.mfa.not_verified': 'Koodi tai salasana ei ole oikein.',
  'security.mfa.already_on':
    'Todennussovellus on jo käytössä. Poista se käytöstä ennen kuin otat sen uudelleen käyttöön.',
  'security.mfa.code_wrong': 'Koodi ei ole oikein. Tarkista laitteesi kello ja yritä uudelleen.',
  'security.mfa.no_setup': 'Käyttöönottoa ei ole kesken. Aloita alusta.',
  'security.mfa.not_on': 'Todennussovellus ei ole käytössä.',
  'security.session_expired': 'Istuntosi on päättynyt. Jatka kirjautumalla uudelleen.',
  'security.passkeys.only_way_in':
    'Tililläsi ei ole salasanaa, joten tämä pääsyavain on ainoa tapasi kirjautua sisään. Lisää toinen pääsyavain ennen kuin poistat tämän.',
  'security.mfa.required_by_org':
    'Organisaatiosi vaatii kaksivaiheisen vahvistuksen, joten sinulla on aina oltava tapa tehdä se: todennussovellus tai pääsyavain.',
  'security.passkeys.last_unlocks':
    'Jos juuri tämä avain avaa salatut tietosi, ne eivät enää aukea laitteilla, joilla ne eivät jo ole auki.',
  'security.passkeys.remove_last_confirm':
    'Et voi enää kirjautua avaimella {name}. Se on viimeinen pääsyavaimesi, etkä käytä todennussovellusta, joten kaksivaiheinen vahvistus poistetaan käytöstä ja pelkkä salasana avaa tilin taas.',
  'security.mfa.passkeys_off_hint':
    'Poista se käytöstä poistamalla pääsyavaimesi alta. Kun yhtään ei ole jäljellä, pelkkä salasana avaa tilin taas.',
  'security.mfa.disable_app_title': 'Poistetaanko todennussovellus?',
  'security.mfa.disable_warning_passkeys':
    'Palautuskoodit lakkaavat toimimasta. Kaksivaiheinen vahvistus pysyy käytössä pääsyavaintesi avulla. Toimintoihin, joissa sinun pitää vahvistaa henkilöllisyytesi, kuten tilin poistamiseen, tarvitset avaimen, joka kysyy PIN-koodia, sormenjälkeä tai kasvoja.',
  'security.password.title': 'Salasana',
  'security.password.warning': 'Vaihto kirjaa sinut ulos kaikkialta, myös täältä.',
  'security.password.current': 'Nykyinen salasana',
  'security.password.new': 'Uusi salasana',
  'security.password.requirements': 'Uuden salasanan vaatimukset:',
  'security.password.req_length': {
    one: 'Vähintään {count} merkki',
    other: 'Vähintään {count} merkkiä',
  },
  'security.password.req_complexity': 'Kirjaimia ja vähintään yksi numero',
  'security.password.req_different': 'Eri kuin nykyinen salasana',
  'security.password.req_met': 'Täyttyy',
  'security.password.req_pending': 'Ei vielä',
  'security.password.submit': 'Vaihda salasana',
  'security.password.done': 'Salasana vaihdettu. Kaikki istunnot suljettiin, myös tämä.',
  'security.password.signin_again': 'Kirjaudu uudelleen',
  'security.mfa.title': 'Kaksivaiheinen vahvistus',
  'security.mfa.off': 'Ei käytössä. Pelkkä salasana avaa tilin.',
  'security.mfa.required':
    'Tämä toiminto vaatii kaksivaiheisen vahvistuksen. Määritä se alla ja kirjaudu sitten uudelleen sisään.',
  'security.mfa.on': 'Käytössä. Kirjautuessa pyydetään koodi.',
  'security.mfa.on_passkeys':
    'Käytössä pääsyavaintesi avulla. Voit ottaa käyttöön myös todennussovelluksen.',
  'security.mfa.enable': 'Ota käyttöön',
  'security.mfa.scan': 'Skannaa tämä todennussovelluksellasi.',
  'security.mfa.qr_alt': 'QR-koodi kaksivaiheisen vahvistuksen määritykseen',
  'security.mfa.manual': 'Tai syötä tämä avain käsin:',
  'security.mfa.code': 'Sovelluksen koodi',
  'security.mfa.confirm': 'Kytke päälle',
  'security.mfa.disable': 'Kytke pois',
  'security.mfa.disable_hint': 'Poistaaksesi sen käytöstä anna nykyinen koodi tai salasanasi.',
  'security.mfa.code_or_password': 'Sovelluksen koodi',
  'security.mfa.new_codes': 'Uudet palautuskoodit',
  'security.mfa.reautenticar':
    'Kaksivaiheisen vahvistuksen voi ottaa käyttöön tai uudet palautuskoodit luoda vain pian kirjautumisen jälkeen. Kirjaudu uudelleen ja yritä uudestaan.',
  'security.codes.title': 'Palautuskoodit',
  'security.codes.once':
    'Näytetään kerran. Tallenna ne turvalliseen paikkaan: kukin toimii vain yhden kerran.',
  'security.codes.saved': 'Olen tallentanut ne',
  'security.codes.regenerate_confirm':
    'Nykyiset palautuskoodisi lakkaavat toimimasta heti, myös tulostetut tai tallennetut.',
  'security.codes.replaced':
    'Nämä korvaavat aiemmat palautuskoodisi: vanhat eivät enää toimi, eivät myöskään tulostetut tai tallennetut.',
  'security.mfa.step.need': 'Ennen kuin aloitat',
  'security.mfa.step.need.heading': 'Mitä tarvitset',
  'security.mfa.step.need.desc':
    'Todennussovelluksen puhelimeesi. Se näyttää uuden kuusinumeroisen koodin 30 sekunnin välein.',
  'security.mfa.step.need.apps_title': 'Mikä tahansa todennussovellus käy',
  'security.mfa.step.need.apps':
    'Esimerkiksi: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Jos sinulla ei ole sellaista, asenna se ennen kuin jatkat.',
  'security.mfa.step.need.next': 'Aloita',
  'security.mfa.step.scan': 'Skannaa',
  'security.mfa.step.scan.heading': 'Lisää tilisi sovellukseen',
  'security.mfa.key_label': 'Määritysavain',
  'security.mfa.step.code': 'Koodi',
  'security.mfa.step.code.heading': 'Kirjoita sovelluksen koodi',
  'security.mfa.step.code.desc':
    'Näin tarkistetaan ennen käyttöönottoa, että sovellus ja tili täsmäävät.',
  'security.mfa.code.hint': 'Kuusi numeroa. Jos se vaihtuu kirjoittaessasi, käytä uutta.',
  'security.mfa.step.codes.heading': 'Tallenna palautuskoodisi',
  'security.codes.copy': 'Kopioi kaikki',
  'security.codes.copied': 'Koodit kopioitu.',
  'security.codes.copy_failed': 'Kopiointi ei onnistunut. Valitse koodit ja kopioi ne käsin.',
  'security.codes.download': 'Lataa .txt',
  'security.codes.file_title': 'Sytuen palautuskoodit',
  'security.codes.file_account': 'Tili: {account}',
  'security.codes.file_date': 'Luotu: {date}',
  'security.codes.file_note':
    'Kukin koodi toimii kerran. Säilytä tiedosto turvallisessa paikassa, erillään puhelimesta.',
  'security.mfa.step.done': 'Valmis',
  'security.mfa.step.done.heading': 'Kaksivaiheinen vahvistus on käytössä',
  'security.mfa.step.done.desc':
    'Seuraavalla kirjautumiskerralla sinulta kysytään sovelluksen koodia.',
  'security.mfa.passkey_tip.title': 'Lisää myös pääsyavain',
  'security.mfa.passkey_tip':
    'Pääsyavaimella kirjaudut sormenjäljellä, kasvoilla tai näytön lukituksella ilman koodeja.',
  'security.mfa.passkey_tip.action': 'Lisää pääsyavain',
  'security.mfa.close': 'Sulje',
  'security.mfa.disable_title': 'Poistetaanko kaksivaiheinen vahvistus käytöstä?',
  'security.mfa.disable_warning': 'Silloin pelkkä salasana avaa tilin taas.',
  'common.cancel': 'Peruuta',
  'profile.given_name': 'Etunimi',
  'profile.family_name': 'Sukunimi',
  'profile.job_title': 'Tehtävänimike',
  'profile.department': 'Osasto',
  'profile.location': 'Sijainti',
  'profile.locale': 'Kieli',
  'profile.locale.hint': 'Käytössä koko Sytuessa ja viesteissä, joita lähetämme sinulle.',
  'security.passkeys.title': 'Pääsyavaimet',
  'security.passkeys.remove': 'Poista',
  'security.passkeys.remove_named': 'Poista {name}',
  'security.passkeys.remove_confirm': 'Et voi enää kirjautua avaimella {name}.',
  'security.passkeys.unnamed': 'Nimetön avain',
  'app_passwords.title': 'Sovellussalasanat',
  'app_passwords.hint':
    'Sähköpostisovelluksille, jotka pyytävät salasanaa. Jokainen toimii itsenäisesti, ja sen voi perua koskematta muihin.',
  'app_passwords.label': 'Mihin se on tarkoitettu',
  'app_passwords.label.hint': 'Esimerkiksi: kannettavan sähköposti, puhelin.',
  'app_passwords.create': 'Luo salasana',
  'app_passwords.revoke': 'Peru',
  'app_passwords.revoke_named': 'Peru {label}',
  'app_passwords.revoke_confirm':
    'Sovellukset, jotka käyttävät salasanaa {label}, eivät voi enää kirjautua. Tätä ei voi perua.',
  'app_passwords.empty': 'Ei vielä sovellussalasanoja.',
  'app_passwords.failed': 'Sovellussalasanojasi ei voitu ladata.',
  'app_passwords.unnamed': 'Nimetön',
  'app_passwords.once':
    'Näytetään kerran. Kopioi se sovellukseen nyt: sitä ei voi nähdä uudelleen.',
  'app_passwords.saved': 'Olen kopioinut sen',
  'app_passwords.never_used': 'Ei koskaan käytetty',
  'app_passwords.last_used': 'Viimeksi käytetty {date}',
  'app_passwords.reautenticar':
    'Sovellussalasanan voi luoda vain viiden minuutin kuluessa kirjautumisesta. Kirjaudu uudelleen ja yritä uudestaan.',
  'profile.apple': 'Määritä Mail ja Kalenteri Apple-laitteille',
  'profile.apple.hint': 'Lataa määritysprofiilin iPhonelle, iPadille ja Macille.',
  'security.passkeys.hint':
    'Kirjaudu sormenjäljellä, kasvoilla tai suojausavaimella ilman salasanan kirjoittamista.',
  'security.passkeys.add': 'Lisää pääsyavain',
  'security.passkeys.adding': 'Odotetaan laitettasi…',
  'security.passkeys.name': 'Anna nimi',
  'security.passkeys.name.hint': 'Esimerkiksi: tämä kannettava, USB-avain.',
  'security.passkeys.duplicada': 'Tämä avain on jo rekisteröity tälle tilille.',
  'security.passkeys.no_soportado': 'Tämä selain ei tue pääsyavaimia.',
  'security.passkeys.error': 'Pääsyavainta ei voitu lisätä. Yritä uudelleen.',
  'security.passkeys.reautenticar':
    'Pääsyavaimen voi lisätä tai poistaa vain viiden minuutin kuluessa kirjautumisesta. Kirjaudu uudelleen ja yritä uudestaan.',
  'security.passkeys.sin_prf':
    'Pääsyavain lisätty. Sillä voi kirjautua, mutta se ei voi avata salattuja tietojasi: tämä todentaja tai tämä selain ei tue sitä. Lisää toinen; tämän laitteen avain yleensä käy.',
  'security.passkeys.codes':
    'Ensimmäisen pääsyavaimesi mukana tulee palautuskoodit. Jos kadotat pääsyavaimesi, syötä yksi niistä, kun Sytue ID pyytää vahvistamaan henkilöllisyytesi. Ne eivät avaa salattuja tietojasi.',
  'security.passkeys.codes.continue': 'Jatka',
  'plan.title': 'Paketti ja tallennustila',
  'plan.loading': 'Ladataan pakettiasi…',
  'plan.free': 'Ilmainen paketti',
  'plan.pro': 'Pro-paketti · 200 Gt',
  'plan.enterprise': 'Enterprise-paketti · 1 Tt · Premium-tuki',
  'plan.storage': 'Käytetty tallennustila',
  'plan.externalNote': 'Yhdistetty tallennustila kasvattaa Sytue-tallennuskapasiteettiasi.',
  'plan.externalCapacity': 'Yhdistetty tallennustila lisää kapasiteettia {capacity}.',
  'plan.externalUnknown': 'Palveluntarjoaja ei ilmoita tallennuskapasiteettiaan.',
  'plan.baseUsage': 'Sytue: {used} / {total}',
  'plan.paidUntil': 'Maksettu asti',
  'plan.upgrade': 'Hanki lisää tilaa',
  'plan.upgrade.hint':
    '200 Gt hintaan 5 €/Käyttäjä/Kuukausi (Pro) tai 1 Tt ja Premium-tuki hintaan 25 €/Käyttäjä/Kuukausi (Enterprise) sähköpostille, tiedostoille, kuville ja asiakirjoille. Peru milloin haluat.',
  'plan.upgrade.soon': 'Maksulliset paketit tulevat pian; niitä ei voi vielä ostaa.',
  'plan.unavailable': 'Maksut eivät ole vielä käytettävissä tässä asennuksessa.',
  'plan.error': 'Pakettiasi ei voitu ladata. Yritä hetken kuluttua uudelleen.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Kirjautuminen ja palautus',
  'recovery.hint':
    'Voit kirjautua @käyttäjänimelläsi, Sytue-osoitteellasi, matkapuhelinnumerollasi tai palautussähköpostillasi, aina samalla salasanalla. Palautussähköpostiin tulee myös linkki salasanan palauttamiseen.',
  'recovery.phone': 'Matkapuhelinnumero',
  'recovery.phone.hint': 'Vahvistettu tekstiviestillä tiliä luotaessa.',
  'recovery.email': 'Palautussähköposti',
  'recovery.new': 'Uusi palautussähköposti',
  'recovery.send': 'Lähetä vahvistuslinkki',
  'recovery.sent': 'Linkki lähetetty. Avaa se kyseisestä osoitteesta vahvistaaksesi sen.',
  'recovery.remove': 'Poista',
  'recovery.removed': 'Palautussähköposti poistettu.',
  'recovery.invalid':
    'Tätä osoitetta ei voi käyttää: sen on oltava kelvollinen ja Sytuen ulkopuolinen.',
  'recovery.wrong_password': 'Salasana ei ole oikein.',
  'recovery.failed': 'Tallennus epäonnistui. Yritä hetken päästä uudelleen.',
  'recovery.password.hint': 'Kaikkiin tämän kortin muutoksiin tarvitaan nykyinen salasanasi.',
  'recovery.username.new': 'Uusi käyttäjänimi',
  'recovery.username.hint':
    'Jättämäsi nimi pysyy varattuna sinulle 30 päivää, ja sen voi vaihtaa kerran 30 päivässä.',
  'recovery.username.change': 'Vaihda käyttäjänimi',
  'recovery.username.changed': 'Käyttäjänimi vaihdettu.',
  'recovery.username.invalid':
    'Käyttäjänimi ei kelpaa: käytä 3–64 kirjainta, numeroa, pistettä tai yhdysmerkkiä.',
  'recovery.username.taken': 'Käyttäjänimi ei ole vapaana.',
  'recovery.username.recent': 'Vaihdoit käyttäjänimesi alle 30 päivää sitten.',
  'recovery.username.is_address':
    'Käyttäjänimesi on Sytue-osoitteesi, eikä sen postilaatikkoa voitu siirtää, joten mikään ei muuttunut.',
  'recovery.username.address_hint':
    'Käyttäjänimesi on Sytue-osoitteesi: sen vaihtaminen vaihtaa osoitteesi. Vanhaan osoitteeseen lähetetyt viestit tulevat edelleen sinulle, eikä kukaan muu voi ottaa sitä. Voit vaihtaa sen kerran 30 päivässä.',
  'recovery.username.address_changed':
    'Osoitteesi on nyt {address}. Vanhaan osoitteeseen lähetetyt viestit tulevat yhä sinulle.',
  'recovery.phone.none':
    'Sinulla ei ole vielä matkapuhelinnumeroa: lisää se, niin voit kirjautua myös sillä.',
  'recovery.phone.new': 'Uusi matkapuhelinnumero',
  'recovery.phone.format': 'Maatunnuksen kanssa, esimerkiksi +358 40 000 0000.',
  'recovery.phone.send': 'Lähetä koodi',
  'recovery.phone.sent': 'Lähetimme koodin tekstiviestillä numeroon {phone}.',
  'recovery.phone.code': 'Koodi',
  'recovery.phone.confirm': 'Vahvista',
  'recovery.phone.changed': 'Matkapuhelinnumero tallennettu.',
  'recovery.phone.invalid': 'Numero ei kelpaa: kirjoita se maatunnuksen kanssa.',
  'recovery.phone.same': 'Tämä on jo matkapuhelinnumerosi.',
  'recovery.phone.wait': 'Odota minuutti ennen kuin pyydät uuden koodin.',
  'recovery.phone.limit': 'Liian monta koodia pyydetty. Yritä myöhemmin uudelleen.',
  'recovery.phone.code_wrong': 'Koodi on väärä.',
  'recovery.phone.code_expired': 'Koodi on vanhentunut. Pyydä uusi.',
  'recovery.phone.has_account': 'Tämä matkapuhelinnumero kuuluu jo toiselle tilille.',
  'recovery.phone.unavailable':
    'Tekstiviestejä ei voi lähettää juuri nyt. Yritä myöhemmin uudelleen.',
  'delete.title': 'Poista tilini',
  'delete.hint':
    'Kirjautumistietosi ja kaikki vain sinulle kuuluva poistetaan; organisaatiollesi kuuluva jää sinne. Tilin voi palauttaa 30 päivän ajan.',
  'delete.link': 'Katso, mitä poistetaan, ja jatka',
  'common.copy': 'Kopioi',
  'common.save': 'Tallenna',
  'common.copied': 'Kopioitu.',
  'common.copy_failed': 'Kopiointi ei onnistunut. Valitse teksti ja kopioi se käsin.',
  'security.passkeys.added_on': 'Lisätty {date}',
  'security.passkeys.last_used': 'Viimeksi käytetty {time}',
  'security.passkeys.never_used': 'Ei vielä käytetty',
  'security.passkeys.rename': 'Nimeä uudelleen',
  'security.passkeys.rename_named': 'Nimeä {name} uudelleen',
  'security.passkeys.rename_label': 'Uusi nimi',
  'security.passkeys.rename_failed': 'Nimen vaihtaminen ei onnistunut. Yritä uudelleen.',
  'security.codes.print': 'Tulosta',
  'security.password.suggest': 'Ehdota vahvaa salasanaa',
  'security.password.suggested':
    'Tallenna se salasanojen hallintaan ennen vaihtamista: tarvitset sitä kirjautumiseen.',
  'activity.title': 'Viimeaikainen toiminta',
  'activity.hint':
    'Tilisi kirjautumiset ja suojausmuutokset viimeisten {days} päivän ajalta, uusimmat ensin.',
  'activity.empty': 'Ei mitään viimeisten {days} päivän ajalta.',
  'activity.failed': 'Viimeaikaista toimintaa ei voitu ladata.',
  'activity.more': 'Näytä kaikki',
  'activity.not_you': 'Etkö tunnista jotain? Vaihda salasana ja sulje avoimet istunnot.',
  'activity.change_password': 'Vaihda salasana',
  'activity.see_sessions': 'Näytä avoimet istunnot',
  'activity.kind.signin': 'Kirjautuminen',
  'activity.kind.signin_locked': 'Kirjautuminen estetty epäonnistuneiden yritysten jälkeen',
  'activity.kind.password_changed': 'Salasana vaihdettu',
  'activity.kind.mfa_enabled': 'Kaksivaiheinen vahvistus otettu käyttöön',
  'activity.kind.mfa_disabled': 'Kaksivaiheinen vahvistus poistettu käytöstä',
  'activity.kind.recovery_codes': 'Uudet palautuskoodit',
  'activity.kind.passkey_added': 'Pääsyavain lisätty',
  'activity.kind.passkey_removed': 'Pääsyavain poistettu',
  'activity.kind.passkey_renamed': 'Pääsyavain nimetty uudelleen',
  'activity.kind.app_password_created': 'Sovellussalasana luotu',
  'activity.kind.app_password_revoked': 'Sovellussalasana peruttu',
  'activity.kind.sessions_closed': 'Istunnot suljettu',
  'activity.kind.device_trusted': 'Laite merkitty luotetuksi',
  'activity.kind.device_removed': 'Laite unohdettu',
  'activity.kind.recovery_changed': 'Palautusvaihtoehtoja muutettu',
  'activity.kind.username_changed': 'Käyttäjänimi vaihdettu',
  'activity.kind.other': 'Tilin muutos',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Kunnossa: {ok}/{total}',
  'checkup.unknown': 'Ei voitu tarkistaa: {what}',
  'checkup.ok.recuperacion': 'Pääset takaisin, jos unohdat salasanasi',
  'checkup.ok.sesiones': 'Ei istuntoja muilla laitteilla',
  'checkup.ok.contrasenas_app': 'Ei sovellussalasanoja, jotka ovat olleet käyttämättä 90 päivää',
  'checkup.ok.dispositivos': 'Ei luotettuja laitteita, joita ei ole nähty 90 päivään',

  // --- Buscador del índice ---
  'search.label': 'Etsi asetus',
  'search.empty': 'Mikään asetus ei vastaa hakua.',
  'search.results': 'Löytyneet asetukset: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Näytä: {field}',
  'password.caps': 'Caps Lock on päällä.',
  'password.unset':
    'Tällä tilillä ei ole salasanaa: kirjaudut pääsyavaimella tai organisaatiosi kautta.',
  'password.unknown':
    'Emme tiedä, vaihtuiko salasana. Kokeile kirjautua uudella ennen kuin yrität uudelleen.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Tallentamattomia muutoksia',
  'profile.discard': 'Hylkää muutokset',
  'profile.email.hint_plain': 'Sen vaihtaminen on erillinen prosessi.',
  'verify.pending':
    'Tätä osoitetta ei ole vielä vahvistettu: avaa linkki viestistä, jonka lähetämme sinulle.',
  'verify.send': 'Lähetä linkki uudelleen',
  'verify.sent':
    'Linkki lähetetty. Avaa se kyseisestä postilaatikosta ja lataa tämä sivu uudelleen.',
  'verify.failed': 'Linkkiä ei voitu lähettää. Yritä myöhemmin.',
  'verify.unknown': 'Emme tiedä, lähtikö linkki. Katso postisi ennen kuin pyydät uuden.',

  // --- Tarjeta de contacto ---
  'card.title': 'Yhteystietokorttisi',
  'card.hint':
    'Tiedosto, jossa on nimesi, tehtävänimikkeesi ja sähköpostiosoitteesi ja jonka voit antaa kenelle haluat.',
  'card.phone': 'Lisää matkapuhelinnumeroni: {phone}',
  'card.download': 'Lataa .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Rajaa kuva',
  'crop.hint': 'Vedä kuvaa tai käytä liukusäätimiä, jotka liikkuvat myös nuolinäppäimillä.',
  'crop.zoom': 'Suurennus',
  'crop.x': 'Vaakasijainti',
  'crop.y': 'Pystysijainti',
  'crop.use': 'Käytä kuvaa',

  // --- Organizaciones ---
  'orgs.title': 'Organisaatiosi',
  'orgs.hint': 'Liittymisen ja lähtemisen hoitaa organisaation ylläpito.',
  'orgs.in_use': 'Käytössä',
  'orgs.not_active': 'Ei aktiivinen',
  'orgs.personal': 'Henkilökohtainen tili',
  'orgs.switch': 'Vaihda',
  'orgs.switch_named': 'Vaihda: {org}',
  'orgs.switch_failed': 'Organisaation vaihto ei onnistunut. Yritä uudelleen.',
  'orgs.failed': 'Organisaatioitasi ei voitu ladata.',
  'orgs.empty': 'Tämä tili ei kuulu mihinkään organisaatioon.',
  'orgs.role.owner': 'Omistaja',
  'orgs.role.admin': 'Ylläpitäjä',
  'orgs.role.member': 'Jäsen',
  'orgs.role.billing': 'Laskutus',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Tallennustila',
  'storage.org_hint':
    'Tila on koko organisaation yhteinen, ja sitä hallinnoi organisaation ylläpito.',
  'storage.failed': 'Käytettyä tilaa ei voitu ladata.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Tiedot',
  'sessions.close_rest': 'Sulje muut istunnot',
  'sessions.close_rest_confirm':
    'Avoimet istunnot: {total}. Kaikki suljetaan paitsi se, jota käytät nyt.',
  'sessions.close_rest_done': 'Valmis: muut istunnot on suljettu.',
  'sessions.close_rest_failed': 'Niitä ei suljettu. Muita yhä avoimia istuntoja: {count}',
  'sessions.maybe_this': 'Näyttää olevan tämä selain',
  'sessions.how': 'Kirjautumistapa',
  'sessions.amr.org': 'Organisaatiosi',
  'sessions.expires': 'Vanhenee',
  'sessions.browser': 'Selain',
  'devices.first_seen': 'Nähty ensimmäisen kerran',
  'devices.last_seen': 'Nähty viimeksi',
  'devices.forget_old': 'Unohda 90 päivää näkemättä olleet',
  'devices.forget_old_confirm':
    'Unohdettavat laitteet: {count}. Ne eivät ole enää luotettuja ja pyytävät taas kaksivaiheisen vahvistuksen.',
  'devices.forget_old_kept': 'Säilyvät, koska ne muistuttavat tätä selainta: {device}',
  'cleanup.working': 'Käynnissä: {done}/{total}',
  'cleanup.done': 'Poistettu: {done}',
  'cleanup.partial': 'Poistettu: {done}. Jäljellä: {left}.',
  'cleanup.wait': 'Liian monta pyyntöä peräkkäin: voit jatkaa {seconds} s kuluttua.',
  'cleanup.unknown': 'Vastausta ei tullut, joten emme tiedä, onnistuiko se.',
  'cleanup.check': 'Tarkista uudelleen',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Peru 90 päivää käyttämättä olleet',
  'app_passwords.revoke_old_confirm':
    'Peruttavat salasanat: {count}. Niitä käyttävät sovellukset eivät enää saa yhteyttä.',
  'connect.title': 'Yhteysasetukset',
  'connect.hint':
    'Mitä sovellus kysyy tämän salasanan lisäksi. Molemmat postipalvelimet käyttävät SSL/TLS-salausta.',
  'connect.failed': 'Yhteysasetuksia ei voitu ladata.',
  'connect.user': 'Osoitteesi (käyttäjänimi)',
  'connect.imap_host': 'Saapuvan postin palvelin (IMAP)',
  'connect.imap_port': 'Saapuvan postin portti',
  'connect.smtp_host': 'Lähtevän postin palvelin (SMTP)',
  'connect.smtp_port': 'Lähtevän postin portti',
  'connect.caldav': 'Kalenteri (CalDAV)',
  'connect.carddav': 'Yhteystiedot (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Palautuskoodeja jäljellä: {count}',
  'security.codes.low': 'Pyydä uudet ennen kuin ne loppuvat.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Suodata tyypin mukaan',
  'activity.filter.all': 'Kaikki',
  'activity.new_ip': 'IP-osoite, jota ei ole aiemmin nähty tässä luettelossa',
  'activity.export_hint': 'Rivejä: {count}, joissa päivämäärä, tapahtuma ja IP-osoite.',
  'activity.csv.date': 'Päivämäärä',
  'activity.csv.event': 'Tapahtuma',
  'activity.export': 'Lataa .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'En ollut minä',
  'notme.sessions': 'Aloita tästä: sisään päässyt kirjataan ulos ja vain oma istuntosi jää auki.',
  'notme.devices':
    'Merkitse ne, joita et tunnista: luotettu laite ohittaa kaksivaiheisen vahvistuksen.',
  'notme.apps':
    'Merkitse ne, joita et tunnista: ne avaavat postisi ilman kaksivaiheista vahvistusta, eikä salasanan vaihto peru niitä.',
  'notme.second':
    'Tarkista, että kaksivaiheinen vahvistus on käytössä ja että kaikki tässä näkyvä on sinun.',
  'notme.elsewhere':
    'Poistaminen ja muuttaminen tehdään kyseisessä osiossa. Kun palaat, jatkat tästä vaiheesta.',
  'notme.password': 'Jätä tämä viimeiseksi: vaihto sulkee kaikki istunnot, myös tämän.',
  'notme.remove': 'Poista merkityt',
};
