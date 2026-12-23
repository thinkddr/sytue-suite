/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const et: AppCatalog<typeof en> = {
  'app.title': 'Minu konto',
  'app.description': 'Minu konto — teie Sytue konto profiil, turvalisus ja juurdepääsud.',
  'app.lead': 'Teie profiil, kuidas te sisse logite ja kontot kaitsete ning kus see on avatud.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Turvakontroll',
  'checkup.all_good': 'Kõik on korras: teie konto on hästi kaitstud.',
  'checkup.dos_pasos': 'Kaheastmeline kinnitamine on väljas: kontole pääseb ainult parooliga.',
  'checkup.recuperacion':
    'Ilma pääsuvõtme või väljaspool Sytuet asuva taastamise e-postita võib unustatud parool teid välja jätta: Sytue postkast ei avane enne sisselogimist. Lisage üks neist kahest; pääsuvõtmega logite sisse ilma paroolita.',
  'checkup.sesiones': 'Teistes seadmetes avatud seansid: {count}',
  'checkup.contrasenas_app': '90 päeva kasutamata rakenduseparoolid: {count}',
  'checkup.dispositivos': '90 päeva nägemata usaldusväärsed seadmed: {count}',
  'checkup.turn_on': 'Lülita sisse',
  'checkup.add': 'Lisa',
  'checkup.review': 'Vaata üle',

  'profile.title': 'Profiil',
  'profile.name': 'Kuvatav nimi',
  'profile.name.hint': 'Nii näete välja kogu komplektis.',
  'profile.username': 'Kasutajanimi',
  'profile.username.hint':
    'Selle järgi leiavad teiste organisatsioonide inimesed Sytue Ones teid üles, et teile kirjutada või helistada.',
  'profile.email': 'E-posti aadress',
  'profile.email.hint': 'Kinnitatud. Selle muutmine on eraldi protsess.',
  'profile.save': 'Salvesta muudatused',
  'profile.saving': 'Salvestamine…',
  'profile.saved': 'Muudatused salvestatud.',
  'profile.failed': 'Muudatusi ei õnnestunud salvestada. Proovige uuesti.',
  'profile.avatarChange': 'Muuda avatari',
  'profile.avatarAdd': 'Lisa avatar',
  'profile.avatarPresets': 'Eelseadistatud värvid',
  'profile.avatarUpload': 'Laadi foto üles…',
  'profile.avatarRemove': 'Eemalda avatar',
  'photo.errorFormat': 'Toetamata vorming. Kasutage JPEG-i, PNG-d, WebP-d või GIF-i.',
  'photo.errorProcess': 'Pilti ei õnnestunud töödelda.',
  'photo.errorTooLarge': 'Pilt on ka pärast optimeerimist liiga suur.',
  'photo.errorRead': 'Pilti ei õnnestunud lugeda.',
  'sessions.title': 'Avatud seansid',
  'sessions.current': 'See seade',
  'sessions.signed_in': 'Sisse logitud {time}',
  'sessions.close_one': 'Sulge see seanss',
  'sessions.close_named': 'Sulge seanss seadmes {device}',
  'sessions.close_one_confirm':
    '{device} logitakse välja ja konto kasutamiseks tuleb uuesti sisse logida.',
  'sessions.close_others': 'Sulge kõik seansid',
  'sessions.close_others_note': 'Kaasa arvatud see: peate uuesti sisse logima.',
  'sessions.close_all_confirm':
    'Kõik seansid suletakse, ka see. Igas seadmes tuleb uuesti sisse logida.',
  'sessions.empty': 'Teisi seansse pole avatud.',
  'sessions.failed': 'Seansse ei õnnestunud laadida.',
  'common.loading': 'Laadimine…',
  'common.retry': 'Proovi uuesti',
  'devices.title': 'Seadmed',
  'devices.current': 'See seade',
  'devices.trusted': 'Usaldusväärne',
  'devices.trust': 'Märgi usaldusväärseks',
  'devices.forget': 'Unusta see seade',
  'devices.forget_named': 'Unusta {device}',
  'devices.forget_confirm':
    '{device} ei ole enam tuntud ja kaotab usaldusväärse staatuse. Uus sisselogimine sellest loetakse uueks seadmeks.',
  'devices.empty': 'Ühtegi seadet pole veel tuvastatud.',
  'devices.failed': 'Seadmeid ei õnnestunud laadida.',
  'signature.title': 'Salvestatud allkiri',
  'signature.help':
    'Allkiri, mille palusite CertiPDF-il käsitsi allkirjastamisel meelde jätta. See on salvestatud krüpteeritult teie kontole.',
  'signature.empty':
    'Teil pole salvestatud allkirja. CertiPDF-is käsitsi allkirjastades märkige «Jäta mu allkiri meelde».',
  'signature.failed': 'Salvestatud allkirja ei õnnestunud laadida.',
  'signature.preview': 'Teie salvestatud allkiri',
  'signature.saved_on': 'Salvestatud {date}',
  'signature.delete': 'Kustuta salvestatud allkiri',
  'signature.delete_confirm':
    'Teie salvestatud allkiri kustutatakse. Juba allkirjastatud dokumendid säilitavad selle; järgmisel käsitsi allkirjastamisel peate selle uuesti joonistama.',
  'security.title': 'Turvalisus',
  'security.failed': 'Midagi läks valesti. Proovige uuesti.',
  'security.too_many': 'Liiga palju katseid. Oodake mõni minut ja proovige uuesti.',
  'security.password.not_valid':
    'Uus parool ei vasta nõuetele. Vaadake loend üle ja proovige uuesti.',
  'security.mfa.not_verified': 'Kood või parool ei ole õige.',
  'security.mfa.already_on':
    'Autentimisrakendus on juba sees. Lülitage see välja, enne kui selle uuesti seadistate.',
  'security.mfa.code_wrong': 'See kood ei ole õige. Kontrollige seadme kella ja proovige uuesti.',
  'security.mfa.no_setup': 'Ühtegi seadistamist pole pooleli. Alustage uuesti.',
  'security.mfa.not_on': 'Autentimisrakendus ei ole sees.',
  'security.session_expired': 'Teie seanss on lõppenud. Jätkamiseks logige uuesti sisse.',
  'security.passkeys.only_way_in':
    'Teie kontol pole parooli, seega on see pääsuvõti teie ainus viis sisse logida. Lisage enne selle eemaldamist veel üks pääsuvõti.',
  'security.mfa.required_by_org':
    'Teie organisatsioon nõuab kaheastmelist kinnitamist, seega peab teil alati jääma viis selle tegemiseks: autentimisrakendus või pääsuvõti.',
  'security.passkeys.last_unlocks':
    'Kui just see võti avab teie krüpteeritud andmed, ei avane need enam seadmetes, kus need pole juba avatud.',
  'security.passkeys.remove_last_confirm':
    'Te ei saa enam võtmega {name} sisse logida. See on teie viimane pääsuvõti ja te ei kasuta autentimisrakendust, seega lülitatakse kaheastmeline kinnitamine välja ja kontot avab jälle ainult parool.',
  'security.mfa.passkeys_off_hint':
    'Selle väljalülitamiseks eemaldage allpool oma pääsuvõtmed. Kui ühtegi ei jää, avab kontot jälle ainult parool.',
  'security.mfa.disable_app_title': 'Eemaldada autentimisrakendus?',
  'security.mfa.disable_warning_passkeys':
    'Taastekoodid lakkavad kehtimast. Kaheastmeline kinnitamine jääb teie pääsuvõtmetega sisse. Toimingute jaoks, mis paluvad kinnitada, et see olete teie, näiteks konto kustutamiseks, vajate võtit, mis küsib PIN-koodi, sõrmejälge või nägu.',
  'security.password.title': 'Parool',
  'security.password.warning': 'Selle muutmine logib teid kõikjalt välja, ka siit.',
  'security.password.current': 'Praegune parool',
  'security.password.new': 'Uus parool',
  'security.password.requirements': 'Uue parooli nõuded:',
  'security.password.req_length': { one: 'Vähemalt {count} märk', other: 'Vähemalt {count} märki' },
  'security.password.req_complexity': 'Tähed ja vähemalt üks number',
  'security.password.req_different': 'Erinev praegusest paroolist',
  'security.password.req_met': 'Täidetud',
  'security.password.req_pending': 'Veel mitte',
  'security.password.submit': 'Muuda parooli',
  'security.password.done': 'Parool muudetud. Kõik seansid suleti, ka see.',
  'security.password.signin_again': 'Logi uuesti sisse',
  'security.mfa.title': 'Kaheastmeline kinnitamine',
  'security.mfa.off': 'Pole seadistatud. Konto avab ainult parool.',
  'security.mfa.required':
    'See toiming nõuab kaheastmelist kinnitamist. Seadistage see allpool ja logige seejärel uuesti sisse.',
  'security.mfa.on': 'Sees. Sisselogimisel küsitakse koodi.',
  'security.mfa.on_passkeys': 'Sees teie pääsuvõtmetega. Võite seadistada ka autentimisrakenduse.',
  'security.mfa.enable': 'Seadista',
  'security.mfa.scan': 'Skannige see oma autentimisrakendusega.',
  'security.mfa.qr_alt': 'QR-kood kaheastmelise kinnitamise seadistamiseks',
  'security.mfa.manual': 'Või sisestage see võti käsitsi:',
  'security.mfa.code': 'Kood rakendusest',
  'security.mfa.confirm': 'Lülita sisse',
  'security.mfa.disable': 'Lülita välja',
  'security.mfa.disable_hint': 'Väljalülitamiseks sisestage kehtiv kood või oma parool.',
  'security.mfa.code_or_password': 'Kood rakendusest',
  'security.mfa.new_codes': 'Uued taastekoodid',
  'security.mfa.reautenticar':
    'Kaheastmelise kinnitamise sisselülitamine või uute taastekoodide loomine on võimalik ainult vahetult pärast sisselogimist. Logige uuesti sisse ja proovige veel kord.',
  'security.codes.title': 'Taastekoodid',
  'security.codes.once':
    'Näidatakse üks kord. Salvestage need turvalisse kohta: iga kood töötab ühe korra.',
  'security.codes.saved': 'Olen need salvestanud',
  'security.codes.regenerate_confirm':
    'Praegused taastekoodid lakkavad kohe kehtimast, ka need, mille olete välja printinud või salvestanud.',
  'security.codes.replaced':
    'Need asendavad teie senised taastekoodid: varasemad ei kehti enam, ka need, mille olete välja printinud või salvestanud.',
  'security.mfa.step.need': 'Enne alustamist',
  'security.mfa.step.need.heading': 'Mida vajate',
  'security.mfa.step.need.desc':
    'Autentimisrakendust telefonis. See näitab iga 30 sekundi järel uut kuuekohalist koodi.',
  'security.mfa.step.need.apps_title': 'Sobib iga autentimisrakendus',
  'security.mfa.step.need.apps':
    'Näiteks: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Kui teil seda pole, paigaldage see enne jätkamist.',
  'security.mfa.step.need.next': 'Alusta',
  'security.mfa.step.scan': 'Skanni',
  'security.mfa.step.scan.heading': 'Lisa oma konto rakendusse',
  'security.mfa.key_label': 'Seadistusvõti',
  'security.mfa.step.code': 'Kood',
  'security.mfa.step.code.heading': 'Sisesta rakenduse kood',
  'security.mfa.step.code.desc':
    'Nii kontrollitakse enne sisselülitamist, et rakendus ja konto klapivad.',
  'security.mfa.code.hint': 'Kuus numbrit. Kui see kirjutamise ajal muutub, kasutage uut.',
  'security.mfa.step.codes.heading': 'Salvesta oma taastekoodid',
  'security.codes.copy': 'Kopeeri kõik',
  'security.codes.copied': 'Koodid kopeeritud.',
  'security.codes.copy_failed':
    'Kopeerimine ei õnnestunud. Valige koodid ja kopeerige need käsitsi.',
  'security.codes.download': 'Laadi alla .txt',
  'security.codes.file_title': 'Sytue taastekoodid',
  'security.codes.file_account': 'Konto: {account}',
  'security.codes.file_date': 'Loodud: {date}',
  'security.codes.file_note':
    'Iga kood kehtib üks kord. Hoia seda faili turvalises kohas, telefonist eraldi.',
  'security.mfa.step.done': 'Valmis',
  'security.mfa.step.done.heading': 'Kaheastmeline kinnitamine on sees',
  'security.mfa.step.done.desc': 'Järgmisel sisselogimisel küsitakse rakendusest koodi.',
  'security.mfa.passkey_tip.title': 'Lisa ka pääsuvõti',
  'security.mfa.passkey_tip':
    'Pääsuvõtmega logid sisse sõrmejälje, näo või ekraanilukuga, koode sisestamata.',
  'security.mfa.passkey_tip.action': 'Lisa pääsuvõti',
  'security.mfa.close': 'Sulge',
  'security.mfa.disable_title': 'Lülitada kaheastmeline kinnitamine välja?',
  'security.mfa.disable_warning': 'Siis avab kontot jälle ainult parool.',
  'common.cancel': 'Loobu',
  'profile.given_name': 'Eesnimi',
  'profile.family_name': 'Perekonnanimi',
  'profile.job_title': 'Ametinimetus',
  'profile.department': 'Osakond',
  'profile.location': 'Asukoht',
  'profile.locale': 'Keel',
  'profile.locale.hint': 'Kasutusel kogu Sytues ja sõnumites, mida teile saadame.',
  'security.passkeys.title': 'Pääsuvõtmed',
  'security.passkeys.remove': 'Eemalda',
  'security.passkeys.remove_named': 'Eemalda {name}',
  'security.passkeys.remove_confirm': 'Te ei saa enam võtmega {name} sisse logida.',
  'security.passkeys.unnamed': 'Nimetu võti',
  'app_passwords.title': 'Rakenduste paroolid',
  'app_passwords.hint':
    'E-posti rakendustele, mis küsivad parooli. Iga parool töötab eraldi ja selle saab tühistada teisi puutumata.',
  'app_passwords.label': 'Milleks see on',
  'app_passwords.label.hint': 'Näiteks: sülearvuti e-post, telefon.',
  'app_passwords.create': 'Loo parool',
  'app_passwords.revoke': 'Tühista',
  'app_passwords.revoke_named': 'Tühista {label}',
  'app_passwords.revoke_confirm':
    'Rakendused, mis kasutavad parooli {label}, ei saa enam sisse logida. Seda ei saa tagasi võtta.',
  'app_passwords.empty': 'Rakenduste paroole pole veel.',
  'app_passwords.failed': 'Rakenduste paroole ei õnnestunud laadida.',
  'app_passwords.unnamed': 'Nimetu',
  'app_passwords.once':
    'Näidatakse üks kord. Kopeerige see kohe rakendusse: seda ei saa uuesti näha.',
  'app_passwords.saved': 'Olen selle kopeerinud',
  'app_passwords.never_used': 'Pole kunagi kasutatud',
  'app_passwords.last_used': 'Viimati kasutatud {date}',
  'app_passwords.reautenticar':
    'Rakenduse parooli saab luua ainult viie minuti jooksul pärast sisselogimist. Logige uuesti sisse ja proovige veel kord.',
  'profile.apple': "Seadista Mail ja Kalender Apple'i seadmetes",
  'profile.apple.hint': "Laadib alla konfiguratsiooniprofiili iPhone'ile, iPadile ja Macile.",
  'security.passkeys.hint': 'Logige sisse sõrmejälje, näo või turvavõtmega, parooli sisestamata.',
  'security.passkeys.add': 'Lisa pääsuvõti',
  'security.passkeys.adding': 'Ootame teie seadet…',
  'security.passkeys.name': 'Andke sellele nimi',
  'security.passkeys.name.hint': 'Näiteks: see sülearvuti, USB-võti.',
  'security.passkeys.duplicada': 'See võti on sellel kontol juba registreeritud.',
  'security.passkeys.no_soportado': 'See brauser ei toeta pääsuvõtmeid.',
  'security.passkeys.error': 'Pääsuvõtit ei õnnestunud lisada. Proovige uuesti.',
  'security.passkeys.reautenticar':
    'Pääsuvõtit saab lisada või eemaldada ainult viie minuti jooksul pärast sisselogimist. Logige uuesti sisse ja proovige veel kord.',
  'security.passkeys.sin_prf':
    'Pääsuvõti on lisatud. Sellega saab sisse logida, kuid see ei saa teie krüpteeritud andmeid avada: see autentija või see brauser ei toeta seda. Lisage teine; selle seadme oma tavaliselt sobib.',
  'security.passkeys.codes':
    'Esimese pääsuvõtmega saate taastekoodid. Kui kaotate oma pääsuvõtmed, sisestage üks neist, kui Sytue ID palub teil kinnitada, et see olete teie. Need ei ava teie krüpteeritud andmeid.',
  'security.passkeys.codes.continue': 'Jätka',
  'plan.title': 'Pakett ja salvestusruum',
  'plan.loading': 'Teie paketi laadimine…',
  'plan.free': 'Tasuta pakett',
  'plan.pro': 'Pro-pakett · 200 GB',
  'plan.enterprise': 'Enterprise-pakett · 1 TB · Premium-tugi',
  'plan.storage': 'Kasutatud salvestusruum',
  'plan.externalNote': 'Ühendatud salvestusruum suurendab teie Sytue salvestusmahtu.',
  'plan.externalCapacity': 'Ühendatud salvestusruum lisab {capacity}.',
  'plan.externalUnknown': 'Teenusepakkuja ei teata oma salvestusmahtu.',
  'plan.baseUsage': 'Sytue: {used} / {total}',
  'plan.paidUntil': 'Makstud kuni',
  'plan.upgrade': 'Rohkem ruumi',
  'plan.upgrade.hint':
    '200 GB hinnaga 5 €/Kasutaja/Kuu (Pro) või 1 TB koos Premium-toega hinnaga 25 €/Kasutaja/Kuu (Enterprise) teie e-posti, failide, fotode ja dokumentide jaoks. Loobuge, millal soovite.',
  'plan.upgrade.soon': 'Tasulised paketid tulevad varsti; neid ei saa veel osta.',
  'plan.unavailable': 'Maksed pole selles paigalduses veel saadaval.',
  'plan.error': 'Teie paketti ei õnnestunud laadida. Proovige mõne hetke pärast uuesti.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Sisselogimine ja taastamine',
  'recovery.hint':
    'Saate sisse logida oma @kasutajanime, Sytue aadressi, mobiilinumbri või taastamise e-postiga, alati sama parooliga. Taastamise e-postile tuleb ka parooli lähtestamise link.',
  'recovery.phone': 'Mobiilinumber',
  'recovery.phone.hint': 'Kinnitatud SMS-iga konto loomisel.',
  'recovery.email': 'Taastamise e-post',
  'recovery.new': 'Uus taastamise e-post',
  'recovery.send': 'Saada kinnituslink',
  'recovery.sent': 'Link on saadetud. Avage see sellelt aadressilt, et aadress kinnitada.',
  'recovery.remove': 'Eemalda',
  'recovery.removed': 'Taastamise e-post on eemaldatud.',
  'recovery.invalid': 'Seda aadressi ei saa kasutada: see peab olema kehtiv ja väljaspool Sytue’t.',
  'recovery.wrong_password': 'Parool pole õige.',
  'recovery.failed': 'Salvestamine ei õnnestunud. Proovige mõne aja pärast uuesti.',
  'recovery.password.hint': 'Iga muudatuse jaoks sellel kaardil on vaja teie praegust parooli.',
  'recovery.username.new': 'Uus kasutajanimi',
  'recovery.username.hint':
    'Vana jääb teile 30 päevaks reserveerituks ja seda saab muuta kord 30 päeva jooksul.',
  'recovery.username.change': 'Muuda kasutajanime',
  'recovery.username.changed': 'Kasutajanimi on muudetud.',
  'recovery.username.invalid':
    'See kasutajanimi ei sobi: kasutage 3–64 tähte, numbrit, punkti või sidekriipsu.',
  'recovery.username.taken': 'See kasutajanimi pole saadaval.',
  'recovery.username.recent': 'Muutsite kasutajanime vähem kui 30 päeva tagasi.',
  'recovery.username.is_address':
    'Teie kasutajanimi on teie Sytue aadress ja selle postkasti ei õnnestunud ümber kolida, seega midagi ei muutunud.',
  'recovery.username.address_hint':
    'Teie kasutajanimi on teie Sytue aadress: selle muutmine muudab teie aadressi. Vana aadressi kirjad jõuavad teieni edasi ja keegi teine ei saa seda endale võtta. Seda saab muuta kord 30 päeva jooksul.',
  'recovery.username.address_changed':
    'Teie aadress on nüüd {address}. Vanale aadressile saadetud kirjad jõuavad teieni endiselt.',
  'recovery.phone.none':
    'Mobiilinumbrit veel pole: lisage see, et saaksite ka sellega sisse logida.',
  'recovery.phone.new': 'Uus mobiilinumber',
  'recovery.phone.format': 'Riigikoodiga, näiteks +372 5000 0000.',
  'recovery.phone.send': 'Saada kood',
  'recovery.phone.sent': 'Saatsime koodi SMS-iga numbrile {phone}.',
  'recovery.phone.code': 'Kood',
  'recovery.phone.confirm': 'Kinnita',
  'recovery.phone.changed': 'Mobiilinumber on salvestatud.',
  'recovery.phone.invalid': 'See number ei sobi: kirjutage see riigikoodiga.',
  'recovery.phone.same': 'See on juba teie mobiilinumber.',
  'recovery.phone.wait': 'Oodake minut, enne kui uue koodi küsite.',
  'recovery.phone.limit': 'Liiga palju koode küsitud. Proovige hiljem uuesti.',
  'recovery.phone.code_wrong': 'Kood ei ole õige.',
  'recovery.phone.code_expired': 'Kood on aegunud. Küsige uus.',
  'recovery.phone.has_account': 'See mobiilinumber kuulub juba teisele kontole.',
  'recovery.phone.unavailable': 'SMS-e ei saa praegu saata. Proovige hiljem uuesti.',
  'delete.title': 'Kustuta minu konto',
  'delete.hint':
    'Kustutatakse teie sisselogimisandmed ja kõik, mis on ainult teie oma; see, mis kuulub teie organisatsioonile, jääb sinna. 30 päeva jooksul saab konto taastada.',
  'delete.link': 'Vaata, mis kustutatakse, ja jätka',
  'common.copy': 'Kopeeri',
  'common.save': 'Salvesta',
  'common.copied': 'Kopeeritud.',
  'common.copy_failed': 'Kopeerimine ei õnnestunud. Valige see ja kopeerige käsitsi.',
  'security.passkeys.added_on': 'Lisatud {date}',
  'security.passkeys.last_used': 'Viimati kasutatud {time}',
  'security.passkeys.never_used': 'Pole veel kasutatud',
  'security.passkeys.rename': 'Nimeta ümber',
  'security.passkeys.rename_named': 'Nimeta {name} ümber',
  'security.passkeys.rename_label': 'Uus nimi',
  'security.passkeys.rename_failed': 'Nime ei õnnestunud muuta. Proovige uuesti.',
  'security.codes.print': 'Prindi',
  'security.password.suggest': 'Soovita tugev parool',
  'security.password.suggested':
    'Salvestage see enne muutmist paroolihaldurisse: vajate seda sisselogimiseks.',
  'activity.title': 'Hiljutine tegevus',
  'activity.hint':
    'Sisselogimised ja turvamuudatused teie kontol viimase {days} päeva jooksul, uuemad eespool.',
  'activity.empty': 'Viimase {days} päeva jooksul pole midagi.',
  'activity.failed': 'Hiljutist tegevust ei õnnestunud laadida.',
  'activity.more': 'Näita kõike',
  'activity.not_you': 'Ei tunne midagi ära? Muutke parooli ja sulgege avatud seansid.',
  'activity.change_password': 'Muuda parooli',
  'activity.see_sessions': 'Vaata avatud seansse',
  'activity.kind.signin': 'Sisselogimine',
  'activity.kind.signin_locked': 'Sisselogimine blokeeriti pärast ebaõnnestunud katseid',
  'activity.kind.password_changed': 'Parool muudetud',
  'activity.kind.mfa_enabled': 'Kaheastmeline kinnitamine sisse lülitatud',
  'activity.kind.mfa_disabled': 'Kaheastmeline kinnitamine välja lülitatud',
  'activity.kind.recovery_codes': 'Uued taastekoodid',
  'activity.kind.passkey_added': 'Pääsuvõti lisatud',
  'activity.kind.passkey_removed': 'Pääsuvõti eemaldatud',
  'activity.kind.passkey_renamed': 'Pääsuvõti ümber nimetatud',
  'activity.kind.app_password_created': 'Rakenduse parool loodud',
  'activity.kind.app_password_revoked': 'Rakenduse parool tühistatud',
  'activity.kind.sessions_closed': 'Seansid suletud',
  'activity.kind.device_trusted': 'Seade märgiti usaldusväärseks',
  'activity.kind.device_removed': 'Seade unustatud',
  'activity.kind.recovery_changed': 'Taastamisvalikuid muudeti',
  'activity.kind.username_changed': 'Kasutajanimi muudetud',
  'activity.kind.other': 'Kontomuudatus',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Korras: {ok}/{total}',
  'checkup.unknown': 'Ei saanud kontrollida: {what}',
  'checkup.ok.recuperacion': 'Saate uuesti sisse, kui parooli unustate',
  'checkup.ok.sesiones': 'Teistes seadmetes seansse pole',
  'checkup.ok.contrasenas_app': 'Pole 90 päeva kasutamata rakenduseparoole',
  'checkup.ok.dispositivos': 'Pole 90 päeva nägemata usaldusväärseid seadmeid',

  // --- Buscador del índice ---
  'search.label': 'Otsi seadet',
  'search.empty': 'Ükski seade ei vasta.',
  'search.results': 'Leitud seaded: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Näita: {field}',
  'password.caps': 'Caps Lock on sees.',
  'password.unset':
    'Sellel kontol pole parooli: logite sisse pääsuvõtmega või oma organisatsiooni kaudu.',
  'password.unknown':
    'Me ei tea, kas parool muudeti. Enne uuesti proovimist proovige uue parooliga sisse logida.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Salvestamata muudatused',
  'profile.discard': 'Loobu muudatustest',
  'profile.email.hint_plain': 'Selle muutmine on eraldi protsess.',
  'verify.pending': 'See aadress pole veel kinnitatud: avage link kirjas, mille teile saadame.',
  'verify.send': 'Saada link uuesti',
  'verify.sent': 'Link on saadetud. Avage see sellest postkastist ja laadige leht uuesti.',
  'verify.failed': 'Linki ei õnnestunud saata. Proovige hiljem.',
  'verify.unknown': 'Me ei tea, kas link saadeti. Vaadake oma postkasti, enne kui uut palute.',

  // --- Tarjeta de contacto ---
  'card.title': 'Teie visiitkaart',
  'card.hint':
    'Fail teie nime, ametikoha ja e-posti aadressiga, mille saate anda, kellele soovite.',
  'card.phone': 'Lisa minu mobiilinumber: {phone}',
  'card.download': 'Laadi alla .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Kadreerige foto',
  'crop.hint': 'Lohistage fotot või kasutage liugureid, mis liiguvad ka nooleklahvidega.',
  'crop.zoom': 'Suurendus',
  'crop.x': 'Horisontaalne asend',
  'crop.y': 'Vertikaalne asend',
  'crop.use': 'Kasuta fotot',

  // --- Organizaciones ---
  'orgs.title': 'Teie organisatsioonid',
  'orgs.hint': 'Liitumist ja lahkumist korraldab organisatsiooni administratsioon.',
  'orgs.in_use': 'Kasutusel',
  'orgs.not_active': 'Pole aktiivne',
  'orgs.personal': 'Isiklik konto',
  'orgs.switch': 'Vaheta',
  'orgs.switch_named': 'Vaheta: {org}',
  'orgs.switch_failed': 'Organisatsiooni ei õnnestunud vahetada. Proovige uuesti.',
  'orgs.failed': 'Teie organisatsioone ei õnnestunud laadida.',
  'orgs.empty': 'See konto ei kuulu ühtegi organisatsiooni.',
  'orgs.role.owner': 'Omanik',
  'orgs.role.admin': 'Administraator',
  'orgs.role.member': 'Liige',
  'orgs.role.billing': 'Arveldus',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Salvestusruum',
  'storage.org_hint':
    'See ruum kuulub kogu organisatsioonile ja seda haldab selle administratsioon.',
  'storage.failed': 'Kasutatud ruumi ei õnnestunud laadida.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Üksikasjad',
  'sessions.close_rest': 'Sulge teised seansid',
  'sessions.close_rest_confirm':
    'Avatud seansid: {total}. Suletakse kõik peale selle, mida praegu kasutate.',
  'sessions.close_rest_done': 'Valmis: teised seansid on suletud.',
  'sessions.close_rest_failed': 'Neid ei suletud. Teised endiselt avatud seansid: {count}',
  'sessions.maybe_this': 'Tundub olevat see brauser',
  'sessions.how': 'Sisselogimisviis',
  'sessions.amr.org': 'Teie organisatsioon',
  'sessions.expires': 'Aegub',
  'sessions.browser': 'Brauser',
  'devices.first_seen': 'Esimest korda nähtud',
  'devices.last_seen': 'Viimati nähtud',
  'devices.forget_old': 'Unusta 90 päeva nägemata seadmed',
  'devices.forget_old_confirm':
    'Unustatavad seadmed: {count}. Need pole enam usaldusväärsed ja küsivad taas kaheastmelist kinnitamist.',
  'devices.forget_old_kept': 'Jäävad alles, sest sarnanevad selle brauseriga: {device}',
  'cleanup.working': 'Töös: {done}/{total}',
  'cleanup.done': 'Eemaldatud: {done}',
  'cleanup.partial': 'Eemaldatud: {done}. Jäänud: {left}.',
  'cleanup.wait': 'Liiga palju päringuid järjest: saate jätkata {seconds} s pärast.',
  'cleanup.unknown': 'Vastust ei tulnud ja me ei tea, kas see tehti.',
  'cleanup.check': 'Kontrolli uuesti',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Tühista 90 päeva kasutamata paroolid',
  'app_passwords.revoke_old_confirm':
    'Tühistatavad paroolid: {count}. Neid kasutavad rakendused ei saa enam ühendust.',
  'connect.title': 'Ühenduse andmed',
  'connect.hint':
    'Mida rakendus peale selle parooli küsib. Mõlemad postiserverid kasutavad SSL/TLS-i.',
  'connect.failed': 'Ühenduse andmeid ei õnnestunud laadida.',
  'connect.user': 'Teie aadress (kasutajanimi)',
  'connect.imap_host': 'Sissetuleva posti server (IMAP)',
  'connect.imap_port': 'Sissetuleva posti port',
  'connect.smtp_host': 'Väljamineva posti server (SMTP)',
  'connect.smtp_port': 'Väljamineva posti port',
  'connect.caldav': 'Kalender (CalDAV)',
  'connect.carddav': 'Kontaktid (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Taastekoode alles: {count}',
  'security.codes.low': 'Küsige uued, enne kui need otsa saavad.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtreeri tüübi järgi',
  'activity.filter.all': 'Kõik',
  'activity.new_ip': 'IP-aadress, mida selles loendis varem pole nähtud',
  'activity.export_hint': 'Ridu: {count}, koos kuupäeva, sündmuse ja IP-aadressiga.',
  'activity.csv.date': 'Kuupäev',
  'activity.csv.event': 'Sündmus',
  'activity.export': 'Laadi alla .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'See polnud mina',
  'notme.sessions':
    'Alustage siit: igaüks, kes on sisse pääsenud, logitakse välja ja avatuks jääb ainult teie seanss.',
  'notme.devices':
    'Märkige need, mida te ära ei tunne: usaldusväärne seade jätab kaheastmelise kinnitamise vahele.',
  'notme.apps':
    'Märkige need, mida te ära ei tunne: need avavad teie posti ilma kaheastmelise kinnitamiseta ja parooli muutmine neid ei tühista.',
  'notme.second':
    'Kontrollige, et kaheastmeline kinnitamine oleks sees ja et kõik siin loetletu oleks teie oma.',
  'notme.elsewhere': 'Eemaldada ja muuta saab vastavas jaotises. Naastes jätkate sellest sammust.',
  'notme.password': 'Jätke see viimaseks: muutmine sulgeb kõik seansid, ka selle.',
  'notme.remove': 'Eemalda märgitud',
};
