/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const lv: AppCatalog<typeof en> = {
  'app.title': 'Mans konts',
  'app.description': 'Mans konts — jūsu Sytue konta profils, drošība un piekļuves.',
  'app.lead': 'Jūsu profils, kā jūs pierakstāties un aizsargājat kontu un kur tas ir atvērts.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Drošības pārbaude',
  'checkup.all_good': 'Viss kārtībā: jūsu konts ir labi aizsargāts.',
  'checkup.dos_pasos': 'Divpakāpju pārbaude ir izslēgta: kontu atver tikai parole.',
  'checkup.recuperacion':
    'Bez piekļuves atslēgas vai atkopšanas e-pasta ārpus Sytue aizmirsta parole var jūs atstāt ārā: Sytue pastkaste neatveras bez pieteikšanās. Pievienojiet vienu no tiem; ar piekļuves atslēgu piesakāties bez paroles.',
  'checkup.sesiones': 'Citās ierīcēs atvērtās sesijas: {count}',
  'checkup.contrasenas_app': 'Lietotņu paroles, kas nav lietotas 90 dienas: {count}',
  'checkup.dispositivos': 'Uzticamas ierīces, kas nav redzētas 90 dienas: {count}',
  'checkup.turn_on': 'Ieslēgt',
  'checkup.add': 'Pievienot',
  'checkup.review': 'Pārskatīt',

  'profile.title': 'Profils',
  'profile.name': 'Rādāmais vārds',
  'profile.name.hint': 'Kā jūs redz visā komplektā.',
  'profile.username': 'Lietotājvārds',
  'profile.username.hint':
    'Pēc tā cilvēki no citām organizācijām Sytue One var jūs atrast, jums uzrakstīt vai piezvanīt.',
  'profile.email': 'E-pasta adrese',
  'profile.email.hint': 'Verificēta. Tās maiņa ir atsevišķs process.',
  'profile.save': 'Saglabāt izmaiņas',
  'profile.saving': 'Saglabā…',
  'profile.saved': 'Izmaiņas saglabātas.',
  'profile.failed': 'Izmaiņas neizdevās saglabāt. Mēģiniet vēlreiz.',
  'profile.avatarChange': 'Mainīt avatāru',
  'profile.avatarAdd': 'Pievienot avatāru',
  'profile.avatarPresets': 'Iepriekš iestatītas krāsas',
  'profile.avatarUpload': 'Augšupielādēt fotoattēlu…',
  'profile.avatarRemove': 'Noņemt avatāru',
  'photo.errorFormat': 'Neatbalstīts formāts. Izmantojiet JPEG, PNG, WebP vai GIF.',
  'photo.errorProcess': 'Attēlu neizdevās apstrādāt.',
  'photo.errorTooLarge': 'Attēls ir pārāk liels pat pēc optimizēšanas.',
  'photo.errorRead': 'Attēlu neizdevās nolasīt.',
  'sessions.title': 'Atvērtās sesijas',
  'sessions.current': 'Šī ierīce',
  'sessions.signed_in': 'Pieteicies {time}',
  'sessions.close_one': 'Aizvērt šo sesiju',
  'sessions.close_named': 'Aizvērt sesiju ierīcē {device}',
  'sessions.close_one_confirm':
    '{device} tiks izrakstīta, un, lai izmantotu jūsu kontu, būs jāpiesakās vēlreiz.',
  'sessions.close_others': 'Aizvērt visas sesijas',
  'sessions.close_others_note': 'Arī šo: jums būs jāpiesakās vēlreiz.',
  'sessions.close_all_confirm':
    'Tiks aizvērtas visas sesijas, arī šī. Katrā ierīcē būs jāpiesakās vēlreiz.',
  'sessions.empty': 'Nav citu atvērtu sesiju.',
  'sessions.failed': 'Sesijas neizdevās ielādēt.',
  'common.loading': 'Ielādē…',
  'common.retry': 'Mēģināt vēlreiz',
  'devices.title': 'Ierīces',
  'devices.current': 'Šī ierīce',
  'devices.trusted': 'Uzticama',
  'devices.trust': 'Atzīmēt kā uzticamu',
  'devices.forget': 'Aizmirst šo ierīci',
  'devices.forget_named': 'Aizmirst {device}',
  'devices.forget_confirm':
    '{device} vairs netiks atpazīta un zaudēs uzticamas ierīces statusu. Jauna pieteikšanās no tās tiks uzskatīta par jaunu ierīci.',
  'devices.empty': 'Vēl nav atpazītu ierīču.',
  'devices.failed': 'Ierīces neizdevās ielādēt.',
  'signature.title': 'Saglabātais paraksts',
  'signature.help':
    'Paraksts, ko lūdzāt CertiPDF atcerēties, parakstot ar roku. Tas tiek glabāts šifrēts jūsu kontā.',
  'signature.empty':
    'Jums nav saglabāta paraksta. Parakstot ar roku programmā CertiPDF, atzīmējiet «Atcerēties manu parakstu».',
  'signature.failed': 'Neizdevās ielādēt saglabāto parakstu.',
  'signature.preview': 'Jūsu saglabātais paraksts',
  'signature.saved_on': 'Saglabāts {date}',
  'signature.delete': 'Dzēst saglabāto parakstu',
  'signature.delete_confirm':
    'Jūsu saglabātais paraksts tiks dzēsts. Jau parakstītie dokumenti to saglabā; nākamreiz, parakstot ar roku, tas būs jāzīmē no jauna.',
  'security.title': 'Drošība',
  'security.failed': 'Kaut kas nogāja greizi. Mēģiniet vēlreiz.',
  'security.too_many': 'Pārāk daudz mēģinājumu. Uzgaidiet dažas minūtes un mēģiniet vēlreiz.',
  'security.password.not_valid':
    'Jaunā parole neatbilst prasībām. Pārskatiet sarakstu un mēģiniet vēlreiz.',
  'security.mfa.not_verified': 'Kods vai parole nav pareiza.',
  'security.mfa.already_on':
    'Autentifikācijas lietotne jau ir ieslēgta. Izslēdziet to, pirms to iestatāt vēlreiz.',
  'security.mfa.code_wrong':
    'Šis kods nav pareizs. Pārbaudiet ierīces pulksteni un mēģiniet vēlreiz.',
  'security.mfa.no_setup': 'Nekas netiek iestatīts. Sāciet no jauna.',
  'security.mfa.not_on': 'Autentifikācijas lietotne nav ieslēgta.',
  'security.session_expired': 'Jūsu sesija ir beigusies. Lai turpinātu, pierakstieties vēlreiz.',
  'security.passkeys.only_way_in':
    'Jūsu kontam nav paroles, tāpēc šī piekļuves atslēga ir jūsu vienīgais veids, kā pieteikties. Pirms šīs atslēgas noņemšanas pievienojiet vēl vienu piekļuves atslēgu.',
  'security.mfa.required_by_org':
    'Jūsu organizācija pieprasa divpakāpju pārbaudi, tāpēc jums vienmēr jāpaliek veidam, kā to izpildīt: autentifikācijas lietotnei vai piekļuves atslēgai.',
  'security.passkeys.last_unlocks':
    'Ja jūsu šifrētos datus atver tieši šī atslēga, tie vairs neatvērsies ierīcēs, kurās tie jau nav atvērti.',
  'security.passkeys.remove_last_confirm':
    'Ar {name} vairs nevarēsiet pieteikties. Tā ir jūsu pēdējā piekļuves atslēga, un jūs neizmantojat autentifikācijas lietotni, tāpēc divpakāpju pārbaude tiks izslēgta un kontu atkal atvērs tikai parole.',
  'security.mfa.passkeys_off_hint':
    'Lai to izslēgtu, tālāk noņemiet savas piekļuves atslēgas. Ja nepaliks nevienas, kontu atkal atvērs tikai parole.',
  'security.mfa.disable_app_title': 'Noņemt autentifikācijas lietotni?',
  'security.mfa.disable_warning_passkeys':
    'Atkopšanas kodi vairs nebūs derīgi. Divpakāpju pārbaude paliek ieslēgta ar jūsu piekļuves atslēgām. Darbībām, kurās jāapstiprina, ka tas esat jūs, piemēram, konta dzēšanai, būs vajadzīga atslēga, kas prasa PIN, pirkstu nospiedumu vai seju.',
  'security.password.title': 'Parole',
  'security.password.warning': 'Mainot to, jūs tiksiet izrakstīts visur, arī šeit.',
  'security.password.current': 'Pašreizējā parole',
  'security.password.new': 'Jaunā parole',
  'security.password.requirements': 'Prasības jaunajai parolei:',
  'security.password.req_length': {
    zero: 'Vismaz {count} rakstzīmes',
    one: 'Vismaz {count} rakstzīme',
    other: 'Vismaz {count} rakstzīmes',
  },
  'security.password.req_complexity': 'Burti un vismaz viens cipars',
  'security.password.req_different': 'Atšķiras no pašreizējās paroles',
  'security.password.req_met': 'Izpildīts',
  'security.password.req_pending': 'Vēl ne',
  'security.password.submit': 'Mainīt paroli',
  'security.password.done': 'Parole nomainīta. Visas sesijas tika aizvērtas, arī šī.',
  'security.password.signin_again': 'Pierakstīties vēlreiz',
  'security.mfa.title': 'Divpakāpju pārbaude',
  'security.mfa.off': 'Nav iestatīta. Kontu atver tikai parole.',
  'security.mfa.required':
    'Šai darbībai nepieciešama divpakāpju pārbaude. Iestatiet to tālāk un pēc tam piesakieties vēlreiz.',
  'security.mfa.on': 'Ieslēgta. Pierakstoties tiek prasīts kods.',
  'security.mfa.on_passkeys':
    'Ieslēgta ar jūsu piekļuves atslēgām. Varat iestatīt arī autentifikācijas lietotni.',
  'security.mfa.enable': 'Iestatīt',
  'security.mfa.scan': 'Skenējiet to ar autentifikācijas lietotni.',
  'security.mfa.qr_alt': 'QR kods divpakāpju pārbaudes iestatīšanai',
  'security.mfa.manual': 'Vai ievadiet šo atslēgu manuāli:',
  'security.mfa.code': 'Kods no lietotnes',
  'security.mfa.confirm': 'Ieslēgt',
  'security.mfa.disable': 'Izslēgt',
  'security.mfa.disable_hint': 'Lai izslēgtu, norādiet pašreizējo kodu vai savu paroli.',
  'security.mfa.code_or_password': 'Kods no lietotnes',
  'security.mfa.new_codes': 'Jauni atkopšanas kodi',
  'security.mfa.reautenticar':
    'Ieslēgt divpakāpju pārbaudi vai izveidot jaunus atkopšanas kodus var tikai neilgi pēc pierakstīšanās. Pierakstieties vēlreiz un mēģiniet atkārtoti.',
  'security.codes.title': 'Atkopšanas kodi',
  'security.codes.once':
    'Rāda vienreiz. Saglabājiet tos drošā vietā: katrs darbojas tikai vienu reizi.',
  'security.codes.saved': 'Esmu tos saglabājis',
  'security.codes.regenerate_confirm':
    'Pašreizējie atkopšanas kodi uzreiz pārstās darboties, arī izdrukātie vai saglabātie.',
  'security.codes.replaced':
    'Tie aizstāj iepriekšējos atkopšanas kodus: vecie vairs nedarbojas, arī izdrukātie vai saglabātie.',
  'security.mfa.step.need': 'Pirms sākat',
  'security.mfa.step.need.heading': 'Kas jums vajadzīgs',
  'security.mfa.step.need.desc':
    'Autentifikācijas lietotne tālrunī. Tā ik pēc 30 sekundēm rāda jaunu sešciparu kodu.',
  'security.mfa.step.need.apps_title': 'Der jebkura autentifikācijas lietotne',
  'security.mfa.step.need.apps':
    'Piemēram: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ja jums tādas nav, instalējiet to, pirms turpināt.',
  'security.mfa.step.need.next': 'Sākt',
  'security.mfa.step.scan': 'Skenēt',
  'security.mfa.step.scan.heading': 'Pievienojiet kontu lietotnei',
  'security.mfa.key_label': 'Iestatīšanas atslēga',
  'security.mfa.step.code': 'Kods',
  'security.mfa.step.code.heading': 'Ievadiet kodu no lietotnes',
  'security.mfa.step.code.desc': 'Tā pirms ieslēgšanas pārbauda, vai lietotne un konts sakrīt.',
  'security.mfa.code.hint': 'Seši cipari. Ja rakstot tas mainās, izmantojiet jauno.',
  'security.mfa.step.codes.heading': 'Saglabājiet atkopšanas kodus',
  'security.codes.copy': 'Kopēt visus',
  'security.codes.copied': 'Kodi nokopēti.',
  'security.codes.copy_failed': 'Neizdevās nokopēt. Atlasiet kodus un nokopējiet tos manuāli.',
  'security.codes.download': 'Lejupielādēt .txt',
  'security.codes.file_title': 'Sytue atkopšanas kodi',
  'security.codes.file_account': 'Konts: {account}',
  'security.codes.file_date': 'Izveidoti: {date}',
  'security.codes.file_note':
    'Katrs kods der vienu reizi. Glabājiet šo failu drošā vietā, atsevišķi no tālruņa.',
  'security.mfa.step.done': 'Gatavs',
  'security.mfa.step.done.heading': 'Divpakāpju pārbaude ir ieslēgta',
  'security.mfa.step.done.desc': 'Nākamreiz pierakstoties tiks prasīts kods no lietotnes.',
  'security.mfa.passkey_tip.title': 'Pievienojiet arī piekļuves atslēgu',
  'security.mfa.passkey_tip':
    'Ar piekļuves atslēgu pierakstāties ar pirkstu nospiedumu, seju vai ekrāna bloķēšanu, neievadot kodus.',
  'security.mfa.passkey_tip.action': 'Pievienot piekļuves atslēgu',
  'security.mfa.close': 'Aizvērt',
  'security.mfa.disable_title': 'Izslēgt divpakāpju pārbaudi?',
  'security.mfa.disable_warning': 'Kontu atkal atvērs tikai parole.',
  'common.cancel': 'Atcelt',
  'profile.given_name': 'Vārds',
  'profile.family_name': 'Uzvārds',
  'profile.job_title': 'Amats',
  'profile.department': 'Nodaļa',
  'profile.location': 'Atrašanās vieta',
  'profile.locale': 'Valoda',
  'profile.locale.hint': 'Izmanto visā Sytue un ziņās, ko jums sūtām.',
  'security.passkeys.title': 'Piekļuves atslēgas',
  'security.passkeys.remove': 'Noņemt',
  'security.passkeys.remove_named': 'Noņemt {name}',
  'security.passkeys.remove_confirm': 'Ar {name} vairs nevarēsiet pieteikties.',
  'security.passkeys.unnamed': 'Atslēga bez nosaukuma',
  'app_passwords.title': 'Lietotņu paroles',
  'app_passwords.hint':
    'Pasta lietotnēm, kas prasa paroli. Katra darbojas atsevišķi, un to var atsaukt, neaiztiekot pārējās.',
  'app_passwords.label': 'Kam tā paredzēta',
  'app_passwords.label.hint': 'Piemēram: pasts klēpjdatorā, tālrunis.',
  'app_passwords.create': 'Izveidot paroli',
  'app_passwords.revoke': 'Atsaukt',
  'app_passwords.revoke_named': 'Atsaukt {label}',
  'app_passwords.revoke_confirm':
    'Lietotnes, kas izmanto {label}, vairs nevarēs pieteikties. To nevar atsaukt.',
  'app_passwords.empty': 'Vēl nav lietotņu paroļu.',
  'app_passwords.failed': 'Lietotņu paroles neizdevās ielādēt.',
  'app_passwords.unnamed': 'Bez nosaukuma',
  'app_passwords.once': 'Rāda vienreiz. Nokopējiet to lietotnē tagad: to vairs nevarēs redzēt.',
  'app_passwords.saved': 'Esmu to nokopējis',
  'app_passwords.never_used': 'Nekad nav lietota',
  'app_passwords.last_used': 'Pēdējoreiz lietota {date}',
  'app_passwords.reautenticar':
    'Lietotnes paroli var izveidot tikai piecu minūšu laikā pēc pierakstīšanās. Pierakstieties vēlreiz un mēģiniet atkārtoti.',
  'profile.apple': 'Iestatīt Mail un Kalendāru Apple ierīcēs',
  'profile.apple.hint': 'Lejupielādē konfigurācijas profilu iPhone, iPad un Mac.',
  'security.passkeys.hint':
    'Pierakstieties ar pirksta nospiedumu, seju vai drošības atslēgu, neievadot paroli.',
  'security.passkeys.add': 'Pievienot piekļuves atslēgu',
  'security.passkeys.adding': 'Gaida jūsu ierīci…',
  'security.passkeys.name': 'Dodiet tai nosaukumu',
  'security.passkeys.name.hint': 'Piemēram: šis klēpjdators, USB atslēga.',
  'security.passkeys.duplicada': 'Šī atslēga jau ir reģistrēta šajā kontā.',
  'security.passkeys.no_soportado': 'Šī pārlūkprogramma neatbalsta piekļuves atslēgas.',
  'security.passkeys.error': 'Piekļuves atslēgu neizdevās pievienot. Mēģiniet vēlreiz.',
  'security.passkeys.reautenticar':
    'Piekļuves atslēgu var pievienot vai noņemt tikai piecu minūšu laikā pēc pierakstīšanās. Pierakstieties vēlreiz un mēģiniet atkārtoti.',
  'security.passkeys.sin_prf':
    'Piekļuves atslēga pievienota. Ar to var pierakstīties, taču tā nevar atvērt jūsu šifrētos datus: šis autentifikators vai šis pārlūks to neatbalsta. Pievienojiet citu; parasti der šīs ierīces atslēga.',
  'security.passkeys.codes':
    'Ar pirmo piekļuves atslēgu jūs saņemat atkopšanas kodus. Ja pazaudēsiet piekļuves atslēgas, ievadiet vienu no tiem, kad Sytue ID lūgs apstiprināt, ka tas esat jūs. Tie neatbloķē jūsu šifrētos datus.',
  'security.passkeys.codes.continue': 'Turpināt',
  'plan.title': 'Plāns un krātuve',
  'plan.loading': 'Ielādē jūsu plānu…',
  'plan.free': 'Bezmaksas plāns',
  'plan.pro': 'Pro plāns · 200 GB',
  'plan.enterprise': 'Enterprise plāns · 1 TB · Premium atbalsts',
  'plan.storage': 'Izmantotā krātuve',
  'plan.externalNote': 'Pievienotā krātuve palielina jūsu Sytue ietilpību.',
  'plan.externalCapacity': 'Pievienotā krātuve nodrošina papildu {capacity}.',
  'plan.externalUnknown': 'Pakalpojuma sniedzējs nenorāda krātuves ietilpību.',
  'plan.baseUsage': 'Sytue: {used} no {total}',
  'plan.paidUntil': 'Apmaksāts līdz',
  'plan.upgrade': 'Iegūt vairāk vietas',
  'plan.upgrade.hint':
    '200 GB par 5 €/Lietotājam/Mēn. (Pro) vai 1 TB ar Premium atbalstu par 25 €/Lietotājam/Mēn. (Enterprise) jūsu pastam, failiem, fotoattēliem un dokumentiem. Atceliet, kad vēlaties.',
  'plan.upgrade.soon': 'Maksas plāni drīz būs pieejami; tos vēl nevar iegādāties.',
  'plan.unavailable': 'Maksājumi šajā instalācijā vēl nav pieejami.',
  'plan.error': 'Neizdevās ielādēt jūsu plānu. Pēc brīža mēģiniet vēlreiz.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Pieteikšanās un atkopšana',
  'recovery.hint':
    'Varat pieteikties ar savu @lietotājvārdu, Sytue adresi, mobilā tālruņa numuru vai atkopšanas e-pastu, vienmēr ar to pašu paroli. Uz atkopšanas e-pastu tiek sūtīta arī saite paroles atiestatīšanai.',
  'recovery.phone': 'Mobilā tālruņa numurs',
  'recovery.phone.hint': 'Apstiprināts ar īsziņu, izveidojot kontu.',
  'recovery.email': 'Atkopšanas e-pasts',
  'recovery.new': 'Jauns atkopšanas e-pasts',
  'recovery.send': 'Sūtīt apstiprinājuma saiti',
  'recovery.sent': 'Saite nosūtīta. Atveriet to šajā pastkastē, lai apstiprinātu adresi.',
  'recovery.remove': 'Noņemt',
  'recovery.removed': 'Atkopšanas e-pasts noņemts.',
  'recovery.invalid': 'Šo adresi nevar izmantot: tai jābūt derīgai un ārpus Sytue.',
  'recovery.wrong_password': 'Parole nav pareiza.',
  'recovery.failed': 'Neizdevās saglabāt. Pēc brīža mēģiniet vēlreiz.',
  'recovery.password.hint': 'Jebkurām izmaiņām šajā kartē vajadzīga jūsu pašreizējā parole.',
  'recovery.username.new': 'Jauns lietotājvārds',
  'recovery.username.hint':
    'Iepriekšējais 30 dienas paliek rezervēts jums, un to var mainīt reizi 30 dienās.',
  'recovery.username.change': 'Mainīt lietotājvārdu',
  'recovery.username.changed': 'Lietotājvārds nomainīts.',
  'recovery.username.invalid':
    'Šis lietotājvārds nav derīgs: izmantojiet 3–64 burtus, ciparus, punktus vai defises.',
  'recovery.username.taken': 'Šis lietotājvārds nav pieejams.',
  'recovery.username.recent': 'Lietotājvārdu nomainījāt mazāk nekā pirms 30 dienām.',
  'recovery.username.is_address':
    'Lietotājvārds ir jūsu Sytue adrese, un tās pastkasti neizdevās pārvietot, tāpēc nekas nav mainījies.',
  'recovery.username.address_hint':
    'Lietotājvārds ir jūsu Sytue adrese: to mainot, mainās jūsu adrese. Uz veco adresi jums joprojām pienāks pasts, un neviens cits to nevarēs paņemt. To var mainīt reizi 30 dienās.',
  'recovery.username.address_changed':
    'Jūsu adrese tagad ir {address}. Pasts, kas sūtīts uz veco, jums joprojām pienāk.',
  'recovery.phone.none':
    'Mobilā tālruņa numura vēl nav: pievienojiet to, lai varētu pieteikties arī ar to.',
  'recovery.phone.new': 'Jauns mobilā tālruņa numurs',
  'recovery.phone.format': 'Ar valsts kodu, piemēram, +371 20 000 000.',
  'recovery.phone.send': 'Sūtīt kodu',
  'recovery.phone.sent': 'Nosūtījām kodu ar SMS uz {phone}.',
  'recovery.phone.code': 'Kods',
  'recovery.phone.confirm': 'Apstiprināt',
  'recovery.phone.changed': 'Mobilā tālruņa numurs saglabāts.',
  'recovery.phone.invalid': 'Šis numurs nav derīgs: rakstiet to ar valsts kodu.',
  'recovery.phone.same': 'Tas jau ir jūsu mobilā tālruņa numurs.',
  'recovery.phone.wait': 'Pagaidiet minūti, pirms prasāt jaunu kodu.',
  'recovery.phone.limit': 'Pieprasīts pārāk daudz kodu. Mēģiniet vēlāk.',
  'recovery.phone.code_wrong': 'Kods nav pareizs.',
  'recovery.phone.code_expired': 'Koda derīgums beidzies. Pieprasiet jaunu.',
  'recovery.phone.has_account': 'Šis mobilā tālruņa numurs jau pieder citam kontam.',
  'recovery.phone.unavailable': 'Pašlaik SMS nevar nosūtīt. Mēģiniet vēlāk.',
  'delete.title': 'Dzēst manu kontu',
  'delete.hint':
    'Tiek dzēsti jūsu pieteikšanās dati un viss, kas pieder tikai jums; tas, kas pieder jūsu organizācijai, paliek tajā. 30 dienas kontu var atjaunot.',
  'delete.link': 'Skatīt, kas tiek dzēsts, un turpināt',
  'common.copy': 'Kopēt',
  'common.save': 'Saglabāt',
  'common.copied': 'Nokopēts.',
  'common.copy_failed': 'Neizdevās nokopēt. Atlasiet to un nokopējiet manuāli.',
  'security.passkeys.added_on': 'Pievienota {date}',
  'security.passkeys.last_used': 'Pēdējoreiz izmantota {time}',
  'security.passkeys.never_used': 'Vēl nav izmantota',
  'security.passkeys.rename': 'Pārdēvēt',
  'security.passkeys.rename_named': 'Pārdēvēt {name}',
  'security.passkeys.rename_label': 'Jaunais nosaukums',
  'security.passkeys.rename_failed': 'Nosaukumu neizdevās mainīt. Mēģiniet vēlreiz.',
  'security.codes.print': 'Drukāt',
  'security.password.suggest': 'Ieteikt drošu paroli',
  'security.password.suggested':
    'Pirms maiņas saglabājiet to paroļu pārvaldniekā: tā būs vajadzīga, lai pieteiktos.',
  'activity.title': 'Nesenā darbība',
  'activity.hint':
    'Jūsu konta pieteikšanās un drošības izmaiņas pēdējās {days} dienās, jaunākās vispirms.',
  'activity.empty': 'Pēdējās {days} dienās nekā.',
  'activity.failed': 'Neizdevās ielādēt neseno darbību.',
  'activity.more': 'Rādīt visu',
  'activity.not_you': 'Kaut ko neatpazīstat? Nomainiet paroli un aizveriet atvērtās sesijas.',
  'activity.change_password': 'Mainīt paroli',
  'activity.see_sessions': 'Skatīt atvērtās sesijas',
  'activity.kind.signin': 'Pieteikšanās',
  'activity.kind.signin_locked': 'Pieteikšanās bloķēta pēc neveiksmīgiem mēģinājumiem',
  'activity.kind.password_changed': 'Parole nomainīta',
  'activity.kind.mfa_enabled': 'Divpakāpju pārbaude ieslēgta',
  'activity.kind.mfa_disabled': 'Autentifikācijas lietotne noņemta',
  'activity.kind.recovery_codes': 'Jauni atkopšanas kodi',
  'activity.kind.passkey_added': 'Piekļuves atslēga pievienota',
  'activity.kind.passkey_removed': 'Piekļuves atslēga noņemta',
  'activity.kind.passkey_renamed': 'Piekļuves atslēga pārdēvēta',
  'activity.kind.app_password_created': 'Lietotnes parole izveidota',
  'activity.kind.app_password_revoked': 'Lietotnes parole atsaukta',
  'activity.kind.sessions_closed': 'Sesijas aizvērtas',
  'activity.kind.device_trusted': 'Ierīce atzīmēta kā uzticama',
  'activity.kind.device_removed': 'Ierīce aizmirsta',
  'activity.kind.recovery_changed': 'Atkopšanas iespējas mainītas',
  'activity.kind.username_changed': 'Lietotājvārds mainīts',
  'activity.kind.other': 'Konta izmaiņas',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Kārtībā: {ok} no {total}',
  'checkup.unknown': 'Neizdevās pārbaudīt: {what}',
  'checkup.ok.recuperacion': 'Ja aizmirsīsiet paroli, varēsiet atkal pieteikties',
  'checkup.ok.sesiones': 'Nav sesiju citās ierīcēs',
  'checkup.ok.contrasenas_app': 'Nav lietotņu paroļu, kas nav lietotas 90 dienas',
  'checkup.ok.dispositivos': 'Nav uzticamu ierīču, kas nav redzētas 90 dienas',

  // --- Buscador del índice ---
  'search.label': 'Atrast iestatījumu',
  'search.empty': 'Neviens iestatījums neatbilst.',
  'search.results': 'Atrastie iestatījumi: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Rādīt: {field}',
  'password.caps': 'Ir ieslēgts Caps Lock.',
  'password.unset':
    'Šim kontam nav paroles: jūs piesakāties ar piekļuves atslēgu vai caur savu organizāciju.',
  'password.unknown':
    'Mēs nezinām, vai parole ir nomainīta. Pirms mēģināt vēlreiz, pamēģiniet pieteikties ar jauno.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Nesaglabātas izmaiņas',
  'profile.discard': 'Atmest izmaiņas',
  'profile.email.hint_plain': 'Tās maiņa ir atsevišķs process.',
  'verify.pending': 'Šī adrese vēl nav verificēta: atveriet saiti e-pastā, ko jums sūtām.',
  'verify.send': 'Sūtīt saiti vēlreiz',
  'verify.sent': 'Saite nosūtīta. Atveriet to šajā pastkastē un pārlādējiet šo lapu.',
  'verify.failed': 'Saiti neizdevās nosūtīt. Mēģiniet vēlāk.',
  'verify.unknown': 'Mēs nezinām, vai saite ir nosūtīta. Pirms prasāt jaunu, ielūkojieties pastā.',

  // --- Tarjeta de contacto ---
  'card.title': 'Jūsu vizītkarte',
  'card.hint': 'Fails ar jūsu vārdu, amatu un e-pasta adresi, ko iedot, kam vēlaties.',
  'card.phone': 'Iekļaut manu mobilā tālruņa numuru: {phone}',
  'card.download': 'Lejupielādēt .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Kadrēt fotoattēlu',
  'crop.hint':
    'Velciet fotoattēlu vai lietojiet slīdņus, kurus var pārvietot arī ar bulttaustiņiem.',
  'crop.zoom': 'Palielinājums',
  'crop.x': 'Horizontālā pozīcija',
  'crop.y': 'Vertikālā pozīcija',
  'crop.use': 'Izmantot fotoattēlu',

  // --- Organizaciones ---
  'orgs.title': 'Jūsu organizācijas',
  'orgs.hint': 'Pievienošanos organizācijai un aiziešanu no tās kārto tās administrācija.',
  'orgs.in_use': 'Tiek lietota',
  'orgs.not_active': 'Nav aktīva',
  'orgs.personal': 'Personīgais konts',
  'orgs.switch': 'Pārslēgt',
  'orgs.switch_named': 'Pārslēgt uz {org}',
  'orgs.switch_failed': 'Organizāciju neizdevās pārslēgt. Mēģiniet vēlreiz.',
  'orgs.failed': 'Jūsu organizācijas neizdevās ielādēt.',
  'orgs.empty': 'Šis konts nepieder nevienai organizācijai.',
  'orgs.role.owner': 'Īpašnieks',
  'orgs.role.admin': 'Administrators',
  'orgs.role.member': 'Dalībnieks',
  'orgs.role.billing': 'Norēķini',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Krātuve',
  'storage.org_hint': 'Šī vieta ir visas organizācijas, un to pārvalda tās administrācija.',
  'storage.failed': 'Izmantoto vietu neizdevās ielādēt.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Detaļas',
  'sessions.close_rest': 'Aizvērt pārējās sesijas',
  'sessions.close_rest_confirm':
    'Atvērtās sesijas: {total}. Tiek aizvērtas visas, izņemot to, kuru pašlaik lietojat.',
  'sessions.close_rest_done': 'Izdarīts: pārējās sesijas ir aizvērtas.',
  'sessions.close_rest_failed': 'Tās nav aizvērtas. Citas vēl atvērtas sesijas: {count}',
  'sessions.maybe_this': 'Izskatās pēc šīs pārlūkprogrammas',
  'sessions.how': 'Pieteikšanās ar',
  'sessions.amr.org': 'Jūsu organizācija',
  'sessions.expires': 'Derīga līdz',
  'sessions.browser': 'Pārlūkprogramma',
  'devices.first_seen': 'Pirmoreiz redzēta',
  'devices.last_seen': 'Pēdējoreiz redzēta',
  'devices.forget_old': 'Aizmirst 90 dienas neredzētās',
  'devices.forget_old_confirm':
    'Ierīces, kas tiks aizmirstas: {count}. Tās vairs nebūs uzticamas un atkal prasīs divpakāpju pārbaudi.',
  'devices.forget_old_kept': 'Paliek, jo līdzinās šai pārlūkprogrammai: {device}',
  'cleanup.working': 'Notiek: {done} no {total}',
  'cleanup.done': 'Noņemts: {done}',
  'cleanup.partial': 'Noņemts: {done}. Atlicis: {left}.',
  'cleanup.wait': 'Pārāk daudz pieprasījumu pēc kārtas: varēsiet turpināt pēc {seconds} s.',
  'cleanup.unknown': 'Atbilde nepienāca, tāpēc nezinām, vai tas ir izdarīts.',
  'cleanup.check': 'Pārbaudīt vēlreiz',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Atsaukt 90 dienas nelietotās',
  'app_passwords.revoke_old_confirm':
    'Paroles, kas tiks atsauktas: {count}. Lietotnes, kas tās izmanto, vairs nevarēs savienoties.',
  'connect.title': 'Savienojuma dati',
  'connect.hint': 'Ko lietotne prasa papildus šai parolei. Abi pasta serveri izmanto SSL/TLS.',
  'connect.failed': 'Savienojuma datus neizdevās ielādēt.',
  'connect.user': 'Jūsu adrese (lietotājvārds)',
  'connect.imap_host': 'Ienākošā pasta serveris (IMAP)',
  'connect.imap_port': 'Ienākošā pasta ports',
  'connect.smtp_host': 'Izejošā pasta serveris (SMTP)',
  'connect.smtp_port': 'Izejošā pasta ports',
  'connect.caldav': 'Kalendārs (CalDAV)',
  'connect.carddav': 'Kontakti (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Atlikušie atkopšanas kodi: {count}',
  'security.codes.low': 'Pieprasiet jaunus, pirms tie beidzas.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrēt pēc veida',
  'activity.filter.all': 'Viss',
  'activity.new_ip': 'IP adrese, kas šajā sarakstā iepriekš nav redzēta',
  'activity.export_hint': 'Rindas: {count}, ar datumu, notikumu un IP adresi.',
  'activity.csv.date': 'Datums',
  'activity.csv.event': 'Notikums',
  'activity.export': 'Lejupielādēt .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Tas nebiju es',
  'notme.sessions':
    'Sāciet šeit: ikviens, kas iekļuvis, tiek izrakstīts, un atvērta paliek tikai jūsu sesija.',
  'notme.devices':
    'Atzīmējiet tās, kuras neatpazīstat: uzticama ierīce izlaiž divpakāpju pārbaudi.',
  'notme.apps':
    'Atzīmējiet tās, kuras neatpazīstat: tās atver jūsu pastu bez divpakāpju pārbaudes, un paroles maiņa tās neatsauc.',
  'notme.second':
    'Pārbaudiet, vai divpakāpju pārbaude ir ieslēgta un vai viss šeit redzamais ir jūsu.',
  'notme.elsewhere':
    'Noņemšana un maiņa notiek attiecīgajā sadaļā. Atgriežoties turpināsiet no šī soļa.',
  'notme.password': 'Atstājiet to beigām: maiņa aizver visas sesijas, arī šo.',
  'notme.remove': 'Noņemt atzīmētās',
};
