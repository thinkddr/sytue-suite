/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const mt: AppCatalog<typeof en> = {
  'app.title': 'Il-kont tiegħi',
  'app.description': 'Il-kont tiegħi — profil, sigurtà u aċċess tal-kont Sytue tiegħek.',
  'app.lead': 'Il-profil tiegħek, kif tidħol u tipproteġi l-kont, u fejn huwa miftuħ.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Kontroll tas-sigurtà',
  'checkup.all_good': 'Kollox sew: il-kont tiegħek huwa protett tajjeb.',
  'checkup.dos_pasos': 'Il-verifika f’żewġ passi hija mitfija: il-password waħedha tiftaħ il-kont.',
  'checkup.recuperacion':
    'Mingħajr passkey jew email ta’ rkupru barra minn Sytue, jekk tinsa l-password tista’ tibqa’ barra: kaxxa postali ta’ Sytue ma tinfetaħx jekk ma tkunx dħalt. Żid waħda minnhom; bil-passkey tidħol mingħajr password.',
  'checkup.sesiones': 'Sessjonijiet miftuħa fuq apparati oħra: {count}',
  'checkup.contrasenas_app': 'Passwords tal-apps mhux użati għal 90 jum: {count}',
  'checkup.dispositivos': 'Apparati fdati mhux osservati għal 90 jum: {count}',
  'checkup.turn_on': 'Ixgħel',
  'checkup.add': 'Żid',
  'checkup.review': 'Irrevedi',

  'profile.title': 'Profil',
  'profile.name': 'Isem li jintwera',
  'profile.name.hint': 'Kif tidher fis-suite kollha.',
  'profile.username': 'Isem tal-utent',
  'profile.username.hint':
    'Nies minn organizzazzjonijiet oħra fuq Sytue One jużawh biex isibuk, jiktbulek jew iċemplulek.',
  'profile.email': 'Indirizz tal-email',
  'profile.email.hint': 'Ivverifikat. Il-bidla tiegħu hija proċess separat.',
  'profile.save': 'Issejvja l-bidliet',
  'profile.saving': 'Qed jissejvja…',
  'profile.saved': 'Il-bidliet ġew issejvjati.',
  'profile.failed': "Il-bidliet tiegħek ma setgħux jiġu ssejvjati. Erġa' pprova.",
  'profile.avatarChange': 'Biddel l-avatar',
  'profile.avatarAdd': 'Żid avatar',
  'profile.avatarPresets': 'Kuluri predefiniti',
  'profile.avatarUpload': "Ittella' ritratt…",
  'profile.avatarRemove': 'Neħħi l-avatar',
  'photo.errorFormat': 'Format mhux appoġġjat. Uża JPEG, PNG, WebP jew GIF.',
  'photo.errorProcess': 'L-immaġni ma setgħetx tiġi pproċessata.',
  'photo.errorTooLarge': 'L-immaġni hija kbira wisq anke wara l-ottimizzazzjoni.',
  'photo.errorRead': 'L-immaġni ma setgħetx tinqara.',
  'sessions.title': 'Sessjonijiet miftuħa',
  'sessions.current': 'Dan l-apparat',
  'sessions.signed_in': 'Dħalt {time}',
  'sessions.close_one': 'Agħlaq din is-sessjoni',
  'sessions.close_named': 'Agħlaq is-sessjoni fuq {device}',
  'sessions.close_one_confirm':
    '{device} se joħroġ u jkollu jerġa’ jidħol biex juża l-kont tiegħek.',
  'sessions.close_others': 'Agħlaq is-sessjonijiet kollha',
  'sessions.close_others_note': "Inkluża din: ikollok terġa' tidħol.",
  'sessions.close_all_confirm':
    'Is-sessjonijiet kollha se jingħalqu, inkluża din. Ikollok terġa’ tidħol fuq kull apparat.',
  'sessions.empty': "M'hemm l-ebda sessjoni oħra miftuħa.",
  'sessions.failed': 'Is-sessjonijiet tiegħek ma setgħux jitgħabbew.',
  'common.loading': 'Qed jitgħabba…',
  'common.retry': 'Erġa’ pprova',
  'devices.title': 'Apparati',
  'devices.current': 'Dan l-apparat',
  'devices.trusted': 'Fdat',
  'devices.trust': 'Immarka bħala fdat',
  'devices.forget': 'Insa dan l-apparat',
  'devices.forget_named': 'Insa {device}',
  'devices.forget_confirm':
    '{device} mhux se jibqa’ jingħaraf u jitlef l-istatus ta’ fdat. Dħul ġdid minnu jgħodd bħala apparat ġdid.',
  'devices.empty': "Għad m'hemm l-ebda apparat rikonoxxut.",
  'devices.failed': 'L-apparati tiegħek ma setgħux jitgħabbew.',
  'signature.title': 'Firma ssejvjata',
  'signature.help':
    'Il-firma li tlabt lil CertiPDF jiftakar meta ffirmajt bl-idejn. Tinħażen kriptata fil-kont tiegħek.',
  'signature.empty':
    'M’għandek l-ebda firma ssejvjata. Meta tiffirma bl-idejn f’CertiPDF, immarka «Ftakar il-firma tiegħi».',
  'signature.failed': 'Ma setgħetx titgħabba l-firma ssejvjata tiegħek.',
  'signature.preview': 'Il-firma ssejvjata tiegħek',
  'signature.saved_on': 'Issejvjata fi {date}',
  'signature.delete': 'Ħassar il-firma ssejvjata',
  'signature.delete_confirm':
    'Il-firma ssejvjata tiegħek se titħassar. Id-dokumenti li diġà ffirmajt iżommuha; id-darba li jmiss li tiffirma bl-idejn ikollok terġa’ tpinġiha.',
  'security.title': 'Sigurtà',
  'security.failed': "Xi ħaġa marret ħażin. Erġa' pprova.",
  'security.too_many': "Wisq tentattivi. Stenna ftit minuti u erġa' pprova.",
  'security.password.not_valid':
    "Il-password il-ġdida ma tissodisfax ir-rekwiżiti. Iċċekkja l-lista u erġa' pprova.",
  'security.mfa.not_verified': 'Il-kodiċi jew il-password mhumiex korretti.',
  'security.mfa.already_on':
    "L-app tal-awtentikazzjoni diġà attiva. Itfiha qabel ma terġa' tissettjaha.",
  'security.mfa.code_wrong':
    "Dak il-kodiċi mhuwiex korrett. Iċċekkja l-arloġġ tal-apparat tiegħek u erġa' pprova.",
  'security.mfa.no_setup': "M'hemm l-ebda konfigurazzjoni għaddejja. Ibda mill-ġdid.",
  'security.mfa.not_on': 'L-app tal-awtentikazzjoni mhix attiva.',
  'security.session_expired': "Is-sessjoni tiegħek spiċċat. Erġa' idħol biex tkompli.",
  'security.passkeys.only_way_in':
    "Il-kont tiegħek m'għandux password, għalhekk din il-passkey hija l-uniku mod tiegħek biex tidħol. Żid passkey oħra qabel ma tneħħi din.",
  'security.mfa.required_by_org':
    "L-organizzazzjoni tiegħek titlob il-verifika f'żewġ passi, għalhekk dejjem irid jibqagħlek mod kif tagħmilha: l-app tal-awtentikazzjoni jew passkey.",
  'security.passkeys.last_unlocks':
    'Jekk hija din il-passkey li tiftaħ id-data kriptata tiegħek, ma tibqax tinfetaħ fuq l-apparati fejn mhix diġà miftuħa.',
  'security.passkeys.remove_last_confirm':
    'Ma tkunx tista’ tidħol aktar b’{name}. Hija l-aħħar passkey tiegħek u ma tużax app tal-awtentikazzjoni, għalhekk il-verifika f’żewġ passi tintefa u l-password waħedha terġa’ tiftaħ il-kont.',
  'security.mfa.passkeys_off_hint':
    'Biex titfiha, neħħi l-passkeys tiegħek hawn taħt. Mingħajr l-ebda waħda, il-password waħedha terġa’ tiftaħ il-kont.',
  'security.mfa.disable_app_title': 'Tneħħi l-app tal-awtentikazzjoni?',
  'security.mfa.disable_warning_passkeys':
    "Il-kodiċijiet ta' rkupru ma jibqgħux validi. Il-verifika f’żewġ passi tibqa’ attiva bil-passkeys tiegħek. Għal azzjonijiet li jitolbuk tikkonferma li int, bħal li tħassar il-kont, ikollok bżonn passkey li titlob PIN, marka tas-swaba' jew wiċċ.",
  'security.password.title': 'Password',
  'security.password.warning': 'Il-bidla tagħha toħorġok minn kullimkien, inkluż minn hawn.',
  'security.password.current': 'Password attwali',
  'security.password.new': 'Password ġdida',
  'security.password.requirements': 'Rekwiżiti għall-password il-ġdida:',
  'security.password.req_length': {
    one: 'Mill-inqas {count} karattru',
    two: 'Mill-inqas {count} karattri',
    few: 'Mill-inqas {count} karattri',
    many: 'Mill-inqas {count} karattru',
    other: 'Mill-inqas {count} karattru',
  },
  'security.password.req_complexity': 'Ittri u mill-inqas numru wieħed',
  'security.password.req_different': 'Differenti mill-password attwali',
  'security.password.req_met': 'Issodisfat',
  'security.password.req_pending': 'Għadu le',
  'security.password.submit': 'Ibdel il-password',
  'security.password.done': 'Il-password inbidlet. Is-sessjonijiet kollha ngħalqu, inkluż din.',
  'security.password.signin_again': "Erġa' idħol",
  'security.mfa.title': "Verifika f'żewġ passi",
  'security.mfa.off': 'Mhux issettjata. Il-password waħedha tiftaħ il-kont.',
  'security.mfa.required':
    "Din l-azzjoni teħtieġ verifika f'żewġ passi. Issettjaha hawn taħt, imbagħad erġa' idħol.",
  'security.mfa.on': 'Attiva. Jintalab kodiċi meta tidħol.',
  'security.mfa.on_passkeys':
    "Attiva bil-passkeys tiegħek. Tista' tissettja wkoll app tal-awtentikazzjoni.",
  'security.mfa.enable': 'Issettja',
  'security.mfa.scan': 'Skennja dan bl-app tal-awtentikazzjoni tiegħek.',
  'security.mfa.qr_alt': "Kodiċi QR għas-setup tal-verifika f'żewġ passi",
  'security.mfa.manual': 'Jew daħħal din iċ-ċavetta bl-idejn:',
  'security.mfa.code': 'Kodiċi mill-app',
  'security.mfa.confirm': 'Attiva',
  'security.mfa.disable': 'Itfi',
  'security.mfa.disable_hint': 'Biex titfiha, agħti kodiċi attwali jew il-password tiegħek.',
  'security.mfa.code_or_password': 'Kodiċi mill-app',
  'security.mfa.new_codes': "Kodiċijiet ta' rkupru ġodda",
  'security.mfa.reautenticar':
    'Tista’ tixgħel il-verifika f’żewġ passi jew toħloq kodiċijiet ta’ rkupru ġodda biss ftit wara li tidħol. Erġa’ idħol u pprova mill-ġdid.',
  'security.codes.title': "Kodiċijiet ta' rkupru",
  'security.codes.once':
    "Jintwerew darba biss. Issejvjahom f'post sigur: kull wieħed jaħdem darba waħda.",
  'security.codes.saved': 'Issejvjajthom',
  'security.codes.regenerate_confirm':
    'Il-kodiċijiet ta’ rkupru attwali tiegħek jieqfu jaħdmu minnufih, inklużi dawk li stampajt jew issejvjajt.',
  'security.codes.replaced':
    'Dawn jieħdu post il-kodiċijiet ta’ rkupru li kellek diġà: dawk ta’ qabel ma jibqgħux jaħdmu, inklużi dawk li stampajt jew issejvjajt.',
  'security.mfa.step.need': 'Qabel tibda',
  'security.mfa.step.need.heading': 'X’għandek bżonn',
  'security.mfa.step.need.desc':
    'App tal-awtentikazzjoni fuq il-mowbajl. Turi kodiċi ġdid ta’ sitt ċifri kull 30 sekonda.',
  'security.mfa.step.need.apps_title': 'Kull app tal-awtentikazzjoni taħdem',
  'security.mfa.step.need.apps':
    'Pereżempju: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Jekk m’għandekx waħda, installaha qabel tkompli.',
  'security.mfa.step.need.next': 'Ibda',
  'security.mfa.step.scan': 'Skennja',
  'security.mfa.step.scan.heading': 'Żid il-kont tiegħek mal-app',
  'security.mfa.key_label': 'Ċavetta tas-setup',
  'security.mfa.step.code': 'Kodiċi',
  'security.mfa.step.code.heading': 'Ikteb il-kodiċi mill-app',
  'security.mfa.step.code.desc': 'B’hekk jiġi ċċekkjat li l-app u l-kont jaqblu qabel jinxtegħel.',
  'security.mfa.code.hint': 'Sitt ċifri. Jekk jinbidel waqt li tikteb, uża l-ġdid.',
  'security.mfa.step.codes.heading': 'Issejvja l-kodiċijiet ta’ rkupru',
  'security.codes.copy': 'Ikkopja kollox',
  'security.codes.copied': 'Il-kodiċijiet ġew ikkupjati.',
  'security.codes.copy_failed': 'Ma setax jiġi kkupjat. Agħżel il-kodiċijiet u kkopjahom bl-idejn.',
  'security.codes.download': 'Niżżel .txt',
  'security.codes.file_title': 'Kodiċijiet ta’ rkupru ta’ Sytue',
  'security.codes.file_account': 'Kont: {account}',
  'security.codes.file_date': 'Maħluqa: {date}',
  'security.codes.file_note':
    'Kull kodiċi jaħdem darba. Żomm dan il-fajl f’post sigur, ’il bogħod mill-mowbajl.',
  'security.mfa.step.done': 'Lest',
  'security.mfa.step.done.heading': 'Il-verifika f’żewġ passi hija mixgħula',
  'security.mfa.step.done.desc': 'Id-darba li jmiss li tidħol, jintalab kodiċi mill-app.',
  'security.mfa.passkey_tip.title': 'Żid ukoll passkey',
  'security.mfa.passkey_tip':
    'B’passkey tidħol bil-marki tas-swaba’, bil-wiċċ jew bis-serratura tal-iskrin, mingħajr ma tikteb kodiċijiet.',
  'security.mfa.passkey_tip.action': 'Żid passkey',
  'security.mfa.close': 'Agħlaq',
  'security.mfa.disable_title': 'Titfi l-verifika f’żewġ passi?',
  'security.mfa.disable_warning': 'Il-password waħedha terġa’ tiftaħ il-kont.',
  'common.cancel': 'Ikkanċella',
  'profile.given_name': 'Isem',
  'profile.family_name': 'Kunjom',
  'profile.job_title': 'Titlu tax-xogħol',
  'profile.department': 'Dipartiment',
  'profile.location': 'Post',
  'profile.locale': 'Lingwa',
  'profile.locale.hint': "Użata f'Sytue kollu u fil-messaġġi li nibagħtulek.",
  'security.passkeys.title': 'Passkeys',
  'security.passkeys.remove': 'Neħħi',
  'security.passkeys.remove_named': 'Neħħi {name}',
  'security.passkeys.remove_confirm': 'Ma tkunx tista’ tidħol aktar b’{name}.',
  'security.passkeys.unnamed': 'Ċavetta bla isem',
  'app_passwords.title': 'Passwords tal-apps',
  'app_passwords.hint':
    "Għal apps tal-email li jitolbu password. Kull waħda taħdem waħedha u tista' tiġi rrevokata mingħajr ma tmiss l-oħrajn.",
  'app_passwords.label': 'Għal xiex hi',
  'app_passwords.label.hint': 'Pereżempju: email tal-laptop, mowbajl.',
  'app_passwords.create': 'Oħloq password',
  'app_passwords.revoke': 'Irrevoka',
  'app_passwords.revoke_named': 'Irrevoka {label}',
  'app_passwords.revoke_confirm':
    'L-apps li jużaw {label} ma jkunux jistgħu jidħlu aktar. Dan ma jistax jitreġġa’ lura.',
  'app_passwords.empty': "Għad m'hemm l-ebda password tal-apps.",
  'app_passwords.failed': 'Il-passwords tal-apps tiegħek ma setgħux jitgħabbew.',
  'app_passwords.unnamed': 'Bla isem',
  'app_passwords.once': "Tintwera darba biss. Ikkopjaha fl-app issa: ma tistax terġa' tidher.",
  'app_passwords.saved': 'Ikkupjajtha',
  'app_passwords.never_used': 'Qatt użata',
  'app_passwords.last_used': 'L-aħħar użata {date}',
  'app_passwords.reautenticar':
    "Tista' toħloq password tal-app biss fi żmien ħames minuti mid-dħul. Erġa' idħol u pprova mill-ġdid.",
  'profile.apple': 'Issettja Mail u Kalendarju fuq apparati Apple',
  'profile.apple.hint': "Iniżżel profil ta' konfigurazzjoni għal iPhone, iPad u Mac.",
  'security.passkeys.hint':
    "Idħol bil-marka tas-saba', wiċċek jew ċavetta tas-sigurtà, mingħajr ma tittajpja password.",
  'security.passkeys.add': 'Żid passkey',
  'security.passkeys.adding': 'Qed nistennew l-apparat tiegħek…',
  'security.passkeys.name': 'Agħtiha isem',
  'security.passkeys.name.hint': 'Pereżempju: dan il-laptop, ċavetta USB.',
  'security.passkeys.duplicada': 'Dik iċ-ċavetta diġà reġistrata fuq dan il-kont.',
  'security.passkeys.no_soportado': 'Dan il-browser ma jappoġġjax passkeys.',
  'security.passkeys.error': "Il-passkey ma setgħetx tiżdied. Erġa' pprova.",
  'security.passkeys.reautenticar':
    "Tista' żżid jew tneħħi passkey biss fi żmien ħames minuti mid-dħul. Erġa' idħol u pprova mill-ġdid.",
  'security.passkeys.sin_prf':
    "Il-passkey ġiet miżjuda. Isservi biex tidħol, iżda ma tistax tiftaħ id-data kriptata tiegħek: dan l-awtentikatur jew dan il-browser ma jappoġġjawhx. Żid oħra; dik ta' dan l-apparat normalment taħdem.",
  'security.passkeys.codes':
    'Mal-ewwel passkey tiegħek jiġu kodiċijiet tal-irkupru. Jekk titlef il-passkeys tiegħek, daħħal wieħed minnhom meta Sytue ID jitolbok tikkonferma li int. Ma jiftħux id-data kriptata tiegħek.',
  'security.passkeys.codes.continue': 'Kompli',
  'plan.title': 'Pjan u ħażna',
  'plan.loading': 'Qed jitgħabba l-pjan tiegħek…',
  'plan.free': "Pjan b'xejn",
  'plan.pro': 'Pjan Pro · 200 GB',
  'plan.enterprise': 'Pjan Enterprise · 1 TB · Appoġġ Premium',
  'plan.storage': 'Ħażna użata',
  'plan.externalNote': "Il-ħażna konnessa żżid il-kapaċità tiegħek f'Sytue.",
  'plan.externalCapacity': 'Il-ħażna konnessa żżid {capacity}.',
  'plan.externalUnknown': 'Il-fornitur ma jirrapportax il-kapaċità tiegħu.',
  'plan.baseUsage': 'Sytue: {used} minn {total}',
  'plan.paidUntil': 'Imħallas sa',
  'plan.upgrade': 'Ikseb aktar spazju',
  'plan.upgrade.hint':
    "200 GB għal €5/Utent/Xahar (Pro) jew 1 TB b'Appoġġ Premium għal €25/Utent/Xahar (Enterprise), għall-email, fajls, ritratti u dokumenti tiegħek. Ikkanċella meta trid.",
  'plan.upgrade.soon': 'Il-pjanijiet imħallsa ġejjin dalwaqt; għadhom ma jistgħux jinxtraw.',
  'plan.unavailable': "Il-ħlasijiet għadhom mhux disponibbli f'din l-installazzjoni.",
  'plan.error': "Ma stajniex intellgħu l-pjan tiegħek. Erġa' pprova ftit ieħor.",

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Dħul u rkupru',
  'recovery.hint':
    'Tista’ tidħol bl-@isem tal-utent tiegħek, bl-indirizz ta’ Sytue, bin-numru tal-mowbajl jew bl-email ta’ rkupru, dejjem bl-istess password. L-email ta’ rkupru tirċievi wkoll il-link biex terġa’ tissettjaha.',
  'recovery.phone': 'Numru tal-mowbajl',
  'recovery.phone.hint': 'Ivverifikat b’SMS meta nħoloq il-kont.',
  'recovery.email': 'Email ta’ rkupru',
  'recovery.new': 'Email ta’ rkupru ġdida',
  'recovery.send': 'Ibgħat link ta’ konferma',
  'recovery.sent': 'Il-link intbagħat. Iftħu minn dak l-indirizz biex tikkonfermah.',
  'recovery.remove': 'Neħħi',
  'recovery.removed': 'L-email ta’ rkupru tneħħiet.',
  'recovery.invalid': 'Dan l-indirizz ma jistax jintuża: irid ikun validu u barra minn Sytue.',
  'recovery.wrong_password': 'Il-password mhijiex korretta.',
  'recovery.failed': 'Ma setax tiġi ssejvjata. Erġa’ pprova ftit wara.',
  'recovery.password.hint':
    'Il-password attwali tiegħek hija meħtieġa għal kull bidla f’din il-karta.',
  'recovery.username.new': 'Isem tal-utent ġdid',
  'recovery.username.hint':
    'Dak li tħalli jibqa’ riżervat għalik għal 30 jum, u tista’ tbiddlu darba kull 30 jum.',
  'recovery.username.change': 'Ibdel l-isem tal-utent',
  'recovery.username.changed': 'L-isem tal-utent inbidel.',
  'recovery.username.invalid':
    'Dan l-isem tal-utent mhuwiex validu: uża minn 3 sa 64 ittra, numru, tikka jew sing.',
  'recovery.username.taken': 'Dan l-isem tal-utent mhuwiex disponibbli.',
  'recovery.username.recent': 'Biddilt l-isem tal-utent inqas minn 30 jum ilu.',
  'recovery.username.is_address':
    'L-isem tal-utent tiegħek huwa l-indirizz Sytue tiegħek u l-kaxxa postali tiegħu ma setgħetx tiġi mċaqalqa, għalhekk ma nbidel xejn.',
  'recovery.username.address_hint':
    'L-isem tal-utent tiegħek huwa l-indirizz Sytue tiegħek: jekk tbiddlu, jinbidel l-indirizz tiegħek. Dak il-qadim jibqa’ jirċievi l-posta tiegħek u ħadd ieħor ma jista’ jieħdu. Tista’ tbiddlu darba kull 30 jum.',
  'recovery.username.address_changed':
    'L-indirizz tiegħek issa huwa {address}. Il-posta mibgħuta lil dak il-qadim għadha tasallek.',
  'recovery.phone.none': 'Għad m’għandekx numru tal-mowbajl: żid wieħed biex tidħol ukoll bih.',
  'recovery.phone.new': 'Numru tal-mowbajl ġdid',
  'recovery.phone.format': 'Bil-kodiċi tal-pajjiż, pereżempju +356 7900 0000.',
  'recovery.phone.send': 'Ibgħat il-kodiċi',
  'recovery.phone.sent': 'Bgħatnielek kodiċi b’messaġġ SMS fuq {phone}.',
  'recovery.phone.code': 'Kodiċi',
  'recovery.phone.confirm': 'Ikkonferma',
  'recovery.phone.changed': 'In-numru tal-mowbajl ġie ssejvjat.',
  'recovery.phone.invalid': 'Dan in-numru mhuwiex validu: iktbu bil-kodiċi tal-pajjiż.',
  'recovery.phone.same': 'Dan diġà huwa n-numru tal-mowbajl tiegħek.',
  'recovery.phone.wait': 'Stenna minuta qabel ma titlob kodiċi ieħor.',
  'recovery.phone.limit': 'Intalbu wisq kodiċijiet. Erġa’ pprova aktar tard.',
  'recovery.phone.code_wrong': 'Il-kodiċi mhuwiex korrett.',
  'recovery.phone.code_expired': 'Il-kodiċi skada. Itlob ieħor.',
  'recovery.phone.has_account': 'Dan in-numru tal-mowbajl diġà jappartjeni għal kont ieħor.',
  'recovery.phone.unavailable':
    'Bħalissa ma jistgħux jintbagħtu messaġġi SMS. Erġa’ pprova aktar tard.',
  'delete.title': 'Ħassar il-kont tiegħi',
  'delete.hint':
    'Jitħassru d-dettalji tad-dħul tiegħek u dak kollu li hu tiegħek biss; dak li hu tal-organizzazzjoni tiegħek jibqa’ hemm. Għal 30 jum il-kont jista’ jiġi rkuprat.',
  'delete.link': 'Ara x’jitħassar u kompli',
  'common.copy': 'Ikkopja',
  'common.save': 'Issejvja',
  'common.copied': 'Ikkupjat.',
  'common.copy_failed': 'Ma setax jiġi kkupjat. Agħżlu u kkupjah bl-idejn.',
  'security.passkeys.added_on': 'Miżjuda fil-{date}',
  'security.passkeys.last_used': 'L-aħħar użu {time}',
  'security.passkeys.never_used': 'Għadha ma ntużatx',
  'security.passkeys.rename': 'Semmi mill-ġdid',
  'security.passkeys.rename_named': 'Semmi mill-ġdid {name}',
  'security.passkeys.rename_label': 'Isem ġdid',
  'security.passkeys.rename_failed': "L-isem ma setax jinbidel. Erġa' pprova.",
  'security.codes.print': 'Ipprintja',
  'security.password.suggest': "Issuġġerixxi password b'saħħitha",
  'security.password.suggested':
    'Issejvjaha fil-maniġer tal-passwords qabel tibdilha: se jkollok bżonnha biex tidħol.',
  'activity.title': 'Attività riċenti',
  'activity.hint':
    'Id-dħul u l-bidliet tas-sigurtà fil-kont tiegħek fl-aħħar {days} jum, l-aktar riċenti l-ewwel.',
  'activity.empty': 'Xejn fl-aħħar {days} jum.',
  'activity.failed': 'L-attività riċenti ma setgħetx titgħabba.',
  'activity.more': 'Uri kollox',
  'activity.not_you': 'Ma tagħrafx xi ħaġa? Ibdel il-password u agħlaq is-sessjonijiet miftuħa.',
  'activity.change_password': 'Ibdel il-password',
  'activity.see_sessions': 'Ara s-sessjonijiet miftuħa',
  'activity.kind.signin': 'Dħul',
  'activity.kind.signin_locked': 'Id-dħul ġie mblukkat wara tentattivi falluti',
  'activity.kind.password_changed': 'Il-password inbidlet',
  'activity.kind.mfa_enabled': "Il-verifika f'żewġ passi ġiet attivata",
  'activity.kind.mfa_disabled': "Il-verifika f'żewġ passi ġiet diżattivata",
  'activity.kind.recovery_codes': "Kodiċi ta' rkupru ġodda",
  'activity.kind.passkey_added': 'Passkey miżjuda',
  'activity.kind.passkey_removed': 'Passkey imneħħija',
  'activity.kind.passkey_renamed': "Passkey b'isem ġdid",
  'activity.kind.app_password_created': 'Password tal-app maħluqa',
  'activity.kind.app_password_revoked': 'Password tal-app revokata',
  'activity.kind.sessions_closed': 'Sessjonijiet magħluqa',
  'activity.kind.device_trusted': 'Apparat immarkat bħala fdat',
  'activity.kind.device_removed': 'Apparat minsi',
  'activity.kind.recovery_changed': 'L-għażliet tal-irkupru nbidlu',
  'activity.kind.username_changed': 'L-isem tal-utent inbidel',
  'activity.kind.other': 'Bidla fil-kont',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Tajbin: {ok} minn {total}',
  'checkup.unknown': 'Ma setax jiġi ċċekkjat: {what}',
  'checkup.ok.recuperacion': 'Tista’ terġa’ tidħol jekk tinsa l-password',
  'checkup.ok.sesiones': 'L-ebda sessjoni fuq apparati oħra',
  'checkup.ok.contrasenas_app': 'L-ebda password tal-apps mhux użata għal 90 jum',
  'checkup.ok.dispositivos': 'L-ebda apparat fdat mhux osservat għal 90 jum',

  // --- Buscador del índice ---
  'search.label': 'Sib setting',
  'search.empty': 'L-ebda setting ma jaqbel.',
  'search.results': 'Settings misjuba: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Uri: {field}',
  'password.caps': 'Caps Lock mixgħul.',
  'password.unset':
    'Dan il-kont m’għandux password: tidħol b’passkey jew permezz tal-organizzazzjoni tiegħek.',
  'password.unknown':
    'Ma nafux jekk il-password inbidlitx. Ipprova idħol bil-ġdida qabel ma terġa’ tipprova.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Bidliet mhux salvati',
  'profile.discard': 'Armi l-bidliet',
  'profile.email.hint_plain': 'Il-bidla tiegħu hija proċess separat.',
  'verify.pending': 'Dan l-indirizz għadu mhux ivverifikat: iftaħ il-link fl-email li nibagħtulek.',
  'verify.send': 'Erġa’ ibgħat il-link',
  'verify.sent': 'Il-link intbagħat. Iftħu minn dik il-kaxxa postali u erġa’ għabbi din il-paġna.',
  'verify.failed': 'Il-link ma setax jintbagħat. Erġa’ pprova aktar tard.',
  'verify.unknown': 'Ma nafux jekk il-link intbagħatx. Ara l-inbox tiegħek qabel ma titlob ieħor.',

  // --- Tarjeta de contacto ---
  'card.title': 'Il-karta tal-kuntatt tiegħek',
  'card.hint': 'Fajl b’ismek, il-kariga u l-email tiegħek, biex tagħtih lil min trid.',
  'card.phone': 'Inkludi n-numru tal-mowbajl tiegħi: {phone}',
  'card.download': 'Niżżel .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Irranġa r-ritratt',
  'crop.hint': 'Kaxkar ir-ritratt jew uża l-islajders, li jiċċaqalqu wkoll bit-tasti tal-vleġeġ.',
  'crop.zoom': 'Tkabbir',
  'crop.x': 'Pożizzjoni orizzontali',
  'crop.y': 'Pożizzjoni vertikali',
  'crop.use': 'Uża r-ritratt',

  // --- Organizaciones ---
  'orgs.title': 'L-organizzazzjonijiet tiegħek',
  'orgs.hint':
    'Id-dħul f’organizzazzjoni u t-tluq minnha jieħu ħsiebhom l-amministrazzjoni tagħha.',
  'orgs.in_use': 'Qed tintuża',
  'orgs.not_active': 'Mhux attiva',
  'orgs.personal': 'Kont personali',
  'orgs.switch': 'Aqleb',
  'orgs.switch_named': 'Aqleb għal {org}',
  'orgs.switch_failed': 'Ma stajniex nibdlu l-organizzazzjoni. Erġa’ pprova.',
  'orgs.failed': 'L-organizzazzjonijiet tiegħek ma setgħux jitgħabbew.',
  'orgs.empty': 'Dan il-kont ma jappartjeni għall-ebda organizzazzjoni.',
  'orgs.role.owner': 'Sid',
  'orgs.role.admin': 'Amministratur',
  'orgs.role.member': 'Membru',
  'orgs.role.billing': 'Kontijiet',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Ħażna',
  'storage.org_hint':
    'Dan l-ispazju huwa tal-organizzazzjoni kollha u tmexxih l-amministrazzjoni tagħha.',
  'storage.failed': 'L-ispazju użat ma setax jitgħabba.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Dettalji',
  'sessions.close_rest': 'Agħlaq is-sessjonijiet l-oħra',
  'sessions.close_rest_confirm':
    'Sessjonijiet miftuħa: {total}. Jingħalqu kollha ħlief dik li qed tuża bħalissa.',
  'sessions.close_rest_done': 'Lest: is-sessjonijiet l-oħra ngħalqu.',
  'sessions.close_rest_failed': 'Ma ngħalqux. Sessjonijiet oħra li għadhom miftuħa: {count}',
  'sessions.maybe_this': 'Jidher li hu dan il-browser',
  'sessions.how': 'Dħul permezz ta’',
  'sessions.amr.org': 'L-organizzazzjoni tiegħek',
  'sessions.expires': 'Jiskadi',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'Osservat l-ewwel darba',
  'devices.last_seen': 'Osservat l-aħħar',
  'devices.forget_old': 'Insa dawk mhux osservati għal 90 jum',
  'devices.forget_old_confirm':
    'Apparati li se jintnesew: {count}. Ma jibqgħux fdati u jerġgħu jitolbu l-verifika f’żewġ passi.',
  'devices.forget_old_kept': 'Jibqgħu għax jixbhu lil dan il-browser: {device}',
  'cleanup.working': 'Għaddej: {done} minn {total}',
  'cleanup.done': 'Imneħħija: {done}',
  'cleanup.partial': 'Imneħħija: {done}. Għad fadal: {left}.',
  'cleanup.wait': 'Wisq talbiet wara xulxin: tista’ tkompli fi {seconds} s.',
  'cleanup.unknown': 'Ma waslitx risposta u ma nafux jekk sarx.',
  'cleanup.check': 'Erġa’ ċċekkja',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Irrevoka dawk mhux użati għal 90 jum',
  'app_passwords.revoke_old_confirm':
    'Passwords li se jiġu rrevokati: {count}. L-apps li jużawhom jieqfu jikkonnettjaw.',
  'connect.title': 'Dettalji tal-konnessjoni',
  'connect.hint':
    'Dak li titlob l-app flimkien ma’ dik il-password. Iż-żewġ servers tal-posta jużaw SSL/TLS.',
  'connect.failed': 'Id-dettalji tal-konnessjoni ma setgħux jitgħabbew.',
  'connect.user': 'L-indirizz tiegħek (isem tal-utent)',
  'connect.imap_host': 'Server tad-dħul (IMAP)',
  'connect.imap_port': 'Port tad-dħul',
  'connect.smtp_host': 'Server tal-ħruġ (SMTP)',
  'connect.smtp_port': 'Port tal-ħruġ',
  'connect.caldav': 'Kalendarju (CalDAV)',
  'connect.carddav': 'Kuntatti (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Kodiċijiet ta’ rkupru li fadal: {count}',
  'security.codes.low': 'Itlob oħrajn ġodda qabel ma jispiċċaw.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Iffiltra skont it-tip',
  'activity.filter.all': 'Kollox',
  'activity.new_ip': 'Indirizz IP mhux osservat qabel f’din il-lista',
  'activity.export_hint': 'Ringieli: {count}, bid-data, l-avveniment u l-indirizz IP.',
  'activity.csv.date': 'Data',
  'activity.csv.event': 'Avveniment',
  'activity.export': 'Niżżel .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Ma kontx jien',
  'notme.sessions':
    'Ibda minn hawn: joħroġ lil min ikun daħal u tibqa’ miftuħa biss is-sessjoni tiegħek.',
  'notme.devices': 'Immarka dawk li ma tagħrafx: apparat fdat jaqbeż il-verifika f’żewġ passi.',
  'notme.apps':
    'Immarka dawk li ma tagħrafx: jiftħu l-posta tiegħek mingħajr il-verifika f’żewġ passi, u l-bidla tal-password ma tirrevokahomx.',
  'notme.second':
    'Iċċekkja li l-verifika f’żewġ passi hija mixgħula u li dak kollu li jidher hawn huwa tiegħek.',
  'notme.elsewhere':
    'It-tneħħija jew il-bidla ssir fit-taqsima tagħha. Meta terġa’ lura, tkompli minn dan il-pass.',
  'notme.password':
    'Ħalliha għall-aħħar: il-bidla tagħha tagħlaq is-sessjonijiet kollha, inkluża din.',
  'notme.remove': 'Neħħi dawk immarkati',
};
