/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const lt: AppCatalog<typeof en> = {
  'app.title': 'Mano paskyra',
  'app.description': 'Mano paskyra — jūsų Sytue paskyros profilis, sauga ir prieigos.',
  'app.lead': 'Jūsų profilis, kaip prisijungiate ir saugote paskyrą bei kur ji atidaryta.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Saugos patikra',
  'checkup.all_good': 'Viskas gerai: jūsų paskyra gerai apsaugota.',
  'checkup.dos_pasos': 'Dviejų žingsnių patvirtinimas išjungtas: paskyrą atveria vien slaptažodis.',
  'checkup.recuperacion':
    'Be prieigos rakto ar atkūrimo el. pašto ne Sytue pamirštas slaptažodis gali palikti jus už durų: Sytue pašto dėžutė neatsidaro neprisijungus. Pridėkite vieną iš jų; su prieigos raktu prisijungiate be slaptažodžio.',
  'checkup.sesiones': 'Kituose įrenginiuose atidarytos sesijos: {count}',
  'checkup.contrasenas_app': '90 dienų nenaudoti programų slaptažodžiai: {count}',
  'checkup.dispositivos': '90 dienų nematyti patikimi įrenginiai: {count}',
  'checkup.turn_on': 'Įjungti',
  'checkup.add': 'Pridėti',
  'checkup.review': 'Peržiūrėti',

  'profile.title': 'Profilis',
  'profile.name': 'Rodomas vardas',
  'profile.name.hint': 'Kaip esate rodomi visame pakete.',
  'profile.username': 'Naudotojo vardas',
  'profile.username.hint':
    'Pagal jį kitų organizacijų žmonės Sytue One gali jus rasti, jums parašyti ar paskambinti.',
  'profile.email': 'El. pašto adresas',
  'profile.email.hint': 'Patvirtintas. Jo keitimas – atskiras procesas.',
  'profile.save': 'Išsaugoti pakeitimus',
  'profile.saving': 'Išsaugoma…',
  'profile.saved': 'Pakeitimai išsaugoti.',
  'profile.failed': 'Nepavyko išsaugoti pakeitimų. Bandykite dar kartą.',
  'profile.avatarChange': 'Keisti avatarą',
  'profile.avatarAdd': 'Pridėti avatarą',
  'profile.avatarPresets': 'Numatytosios spalvos',
  'profile.avatarUpload': 'Įkelti nuotrauką…',
  'profile.avatarRemove': 'Pašalinti avatarą',
  'photo.errorFormat': 'Nepalaikomas formatas. Naudokite JPEG, PNG, WebP arba GIF.',
  'photo.errorProcess': 'Nepavyko apdoroti paveikslėlio.',
  'photo.errorTooLarge': 'Paveikslėlis per didelis net ir po optimizavimo.',
  'photo.errorRead': 'Nepavyko perskaityti paveikslėlio.',
  'sessions.title': 'Atviri seansai',
  'sessions.current': 'Šis įrenginys',
  'sessions.signed_in': 'Prisijungta {time}',
  'sessions.close_one': 'Uždaryti šį seansą',
  'sessions.close_named': 'Uždaryti seansą įrenginyje {device}',
  'sessions.close_one_confirm':
    '{device} bus atjungtas ir norėdamas naudotis jūsų paskyra turės prisijungti iš naujo.',
  'sessions.close_others': 'Uždaryti visus seansus',
  'sessions.close_others_note': 'Įskaitant šį: turėsite prisijungti iš naujo.',
  'sessions.close_all_confirm':
    'Bus uždaryti visi seansai, įskaitant šį. Kiekviename įrenginyje turėsite prisijungti iš naujo.',
  'sessions.empty': 'Kitų atvirų seansų nėra.',
  'sessions.failed': 'Nepavyko įkelti seansų.',
  'common.loading': 'Įkeliama…',
  'common.retry': 'Bandyti dar kartą',
  'devices.title': 'Įrenginiai',
  'devices.current': 'Šis įrenginys',
  'devices.trusted': 'Patikimas',
  'devices.trust': 'Pažymėti kaip patikimą',
  'devices.forget': 'Pamiršti šį įrenginį',
  'devices.forget_named': 'Pamiršti {device}',
  'devices.forget_confirm':
    '{device} nebebus atpažįstamas ir praras patikimo įrenginio statusą. Naujas prisijungimas iš jo bus laikomas nauju įrenginiu.',
  'devices.empty': 'Kol kas neatpažinta jokių įrenginių.',
  'devices.failed': 'Nepavyko įkelti įrenginių.',
  'signature.title': 'Išsaugotas parašas',
  'signature.help':
    'Parašas, kurį paprašėte CertiPDF įsiminti pasirašant ranka. Jis saugomas užšifruotas jūsų paskyroje.',
  'signature.empty':
    'Neturite išsaugoto parašo. Pasirašydami ranka CertiPDF pažymėkite «Įsiminti mano parašą».',
  'signature.failed': 'Nepavyko įkelti išsaugoto parašo.',
  'signature.preview': 'Jūsų išsaugotas parašas',
  'signature.saved_on': 'Išsaugota {date}',
  'signature.delete': 'Ištrinti išsaugotą parašą',
  'signature.delete_confirm':
    'Jūsų išsaugotas parašas bus ištrintas. Jau pasirašyti dokumentai jį išsaugo; kitą kartą pasirašydami ranka turėsite jį nupiešti iš naujo.',
  'security.title': 'Saugumas',
  'security.failed': 'Kažkas nutiko. Bandykite dar kartą.',
  'security.too_many': 'Per daug bandymų. Palaukite kelias minutes ir bandykite dar kartą.',
  'security.password.not_valid':
    'Naujas slaptažodis neatitinka reikalavimų. Peržiūrėkite sąrašą ir bandykite dar kartą.',
  'security.mfa.not_verified': 'Kodas arba slaptažodis neteisingas.',
  'security.mfa.already_on':
    'Autentifikavimo programėlė jau įjungta. Išjunkite ją prieš nustatydami iš naujo.',
  'security.mfa.code_wrong':
    'Šis kodas neteisingas. Patikrinkite įrenginio laikrodį ir bandykite dar kartą.',
  'security.mfa.no_setup': 'Jokio nustatymo nevykdoma. Pradėkite iš naujo.',
  'security.mfa.not_on': 'Autentifikavimo programėlė neįjungta.',
  'security.session_expired': 'Jūsų seansas baigėsi. Prisijunkite iš naujo ir tęskite.',
  'security.passkeys.only_way_in':
    'Jūsų paskyra neturi slaptažodžio, todėl šis prieigos raktas yra vienintelis būdas prisijungti. Pirma pridėkite dar vieną prieigos raktą, tada pašalinkite šį.',
  'security.mfa.required_by_org':
    'Jūsų organizacija reikalauja dviejų žingsnių patvirtinimo, todėl visada turi likti būdas jį atlikti: autentifikavimo programėlė arba prieigos raktas.',
  'security.passkeys.last_unlocks':
    'Jei jūsų šifruotus duomenis atveria būtent šis raktas, jie nebeatsivers įrenginiuose, kuriuose dar nėra atverti.',
  'security.passkeys.remove_last_confirm':
    'Nebegalėsite prisijungti naudodami {name}. Tai paskutinis jūsų prieigos raktas, o autentifikavimo programėlės nenaudojate, todėl dviejų žingsnių patvirtinimas bus išjungtas ir paskyrą vėl atvers vien slaptažodis.',
  'security.mfa.passkeys_off_hint':
    'Kad jį išjungtumėte, toliau pašalinkite savo prieigos raktus. Nelikus nė vieno, paskyrą vėl atvers vien slaptažodis.',
  'security.mfa.disable_app_title': 'Pašalinti autentifikavimo programėlę?',
  'security.mfa.disable_warning_passkeys':
    'Atkūrimo kodai nebegalios. Dviejų žingsnių patvirtinimas lieka įjungtas su jūsų prieigos raktais. Veiksmams, kuriems reikia patvirtinti, kad tai jūs, pavyzdžiui, paskyrai ištrinti, reikės rakto, kuris prašo PIN kodo, piršto atspaudo ar veido.',
  'security.password.title': 'Slaptažodis',
  'security.password.warning': 'Pakeitus jį būsite atjungti visur, taip pat ir čia.',
  'security.password.current': 'Dabartinis slaptažodis',
  'security.password.new': 'Naujas slaptažodis',
  'security.password.requirements': 'Reikalavimai naujam slaptažodžiui:',
  'security.password.req_length': {
    one: 'Bent {count} simbolis',
    few: 'Bent {count} simboliai',
    many: 'Bent {count} simbolio',
    other: 'Bent {count} simbolių',
  },
  'security.password.req_complexity': 'Raidės ir bent vienas skaitmuo',
  'security.password.req_different': 'Skiriasi nuo dabartinio slaptažodžio',
  'security.password.req_met': 'Įvykdyta',
  'security.password.req_pending': 'Dar ne',
  'security.password.submit': 'Keisti slaptažodį',
  'security.password.done': 'Slaptažodis pakeistas. Visi seansai uždaryti, įskaitant šį.',
  'security.password.signin_again': 'Prisijungti iš naujo',
  'security.mfa.title': 'Dviejų žingsnių patvirtinimas',
  'security.mfa.off': 'Nenustatyta. Paskyrą atveria vien slaptažodis.',
  'security.mfa.required':
    'Šiam veiksmui reikia patvirtinimo dviem veiksmais. Nustatykite jį toliau ir prisijunkite iš naujo.',
  'security.mfa.on': 'Įjungta. Prisijungiant prašoma kodo.',
  'security.mfa.on_passkeys':
    'Įjungta su jūsų prieigos raktais. Taip pat galite nustatyti autentifikavimo programėlę.',
  'security.mfa.enable': 'Nustatyti',
  'security.mfa.scan': 'Nuskaitykite tai autentifikavimo programėle.',
  'security.mfa.qr_alt': 'QR kodas dviejų žingsnių patvirtinimui nustatyti',
  'security.mfa.manual': 'Arba įveskite šį raktą ranka:',
  'security.mfa.code': 'Kodas iš programėlės',
  'security.mfa.confirm': 'Įjungti',
  'security.mfa.disable': 'Išjungti',
  'security.mfa.disable_hint': 'Norint išjungti, pateikite dabartinį kodą arba slaptažodį.',
  'security.mfa.code_or_password': 'Kodas iš programėlės',
  'security.mfa.new_codes': 'Nauji atkūrimo kodai',
  'security.mfa.reautenticar':
    'Įjungti dviejų žingsnių patvirtinimą ar sukurti naujus atkūrimo kodus galima tik netrukus po prisijungimo. Prisijunkite dar kartą ir bandykite vėl.',
  'security.codes.title': 'Atkūrimo kodai',
  'security.codes.once':
    'Rodomi vieną kartą. Išsaugokite juos saugioje vietoje: kiekvienas veikia tik kartą.',
  'security.codes.saved': 'Išsaugojau juos',
  'security.codes.regenerate_confirm':
    'Dabartiniai atkūrimo kodai iškart nustos galioti, įskaitant atspausdintus ar išsaugotus.',
  'security.codes.replaced':
    'Jie pakeičia ankstesnius atkūrimo kodus: senieji nebegalioja, įskaitant atspausdintus ar išsaugotus.',
  'security.mfa.step.need': 'Prieš pradedant',
  'security.mfa.step.need.heading': 'Ko jums reikia',
  'security.mfa.step.need.desc':
    'Autentifikavimo programėlės telefone. Ji kas 30 sekundžių rodo naują šešių skaitmenų kodą.',
  'security.mfa.step.need.apps_title': 'Tinka bet kuri autentifikavimo programėlė',
  'security.mfa.step.need.apps':
    'Pavyzdžiui: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Jei jos neturite, įdiekite prieš tęsdami.',
  'security.mfa.step.need.next': 'Pradėti',
  'security.mfa.step.scan': 'Nuskaityti',
  'security.mfa.step.scan.heading': 'Pridėkite paskyrą prie programėlės',
  'security.mfa.key_label': 'Sąrankos raktas',
  'security.mfa.step.code': 'Kodas',
  'security.mfa.step.code.heading': 'Įveskite kodą iš programėlės',
  'security.mfa.step.code.desc':
    'Taip prieš įjungiant patikrinama, ar programėlė ir paskyra sutampa.',
  'security.mfa.code.hint': 'Šeši skaitmenys. Jei rašant pasikeičia, naudokite naują.',
  'security.mfa.step.codes.heading': 'Išsaugokite atkūrimo kodus',
  'security.codes.copy': 'Kopijuoti visus',
  'security.codes.copied': 'Kodai nukopijuoti.',
  'security.codes.copy_failed':
    'Nepavyko nukopijuoti. Pažymėkite kodus ir nukopijuokite rankiniu būdu.',
  'security.codes.download': 'Atsisiųsti .txt',
  'security.codes.file_title': 'Sytue atkūrimo kodai',
  'security.codes.file_account': 'Paskyra: {account}',
  'security.codes.file_date': 'Sukurta: {date}',
  'security.codes.file_note':
    'Kiekvienas kodas veikia vieną kartą. Laikykite šį failą saugioje vietoje, atskirai nuo telefono.',
  'security.mfa.step.done': 'Atlikta',
  'security.mfa.step.done.heading': 'Dviejų žingsnių patvirtinimas įjungtas',
  'security.mfa.step.done.desc': 'Kitą kartą jungiantis bus prašoma kodo iš programėlės.',
  'security.mfa.passkey_tip.title': 'Pridėkite ir prieigos raktą',
  'security.mfa.passkey_tip':
    'Su prieigos raktu prisijungiate piršto atspaudu, veidu ar ekrano užraktu, neįvesdami kodų.',
  'security.mfa.passkey_tip.action': 'Pridėti prieigos raktą',
  'security.mfa.close': 'Uždaryti',
  'security.mfa.disable_title': 'Išjungti dviejų žingsnių patvirtinimą?',
  'security.mfa.disable_warning': 'Paskyrą vėl atvers vien slaptažodis.',
  'common.cancel': 'Atšaukti',
  'profile.given_name': 'Vardas',
  'profile.family_name': 'Pavardė',
  'profile.job_title': 'Pareigos',
  'profile.department': 'Skyrius',
  'profile.location': 'Vieta',
  'profile.locale': 'Kalba',
  'profile.locale.hint': 'Naudojama visame Sytue ir jums siunčiamuose laiškuose.',
  'security.passkeys.title': 'Prieigos raktai',
  'security.passkeys.remove': 'Pašalinti',
  'security.passkeys.remove_named': 'Pašalinti {name}',
  'security.passkeys.remove_confirm': 'Nebegalėsite prisijungti naudodami {name}.',
  'security.passkeys.unnamed': 'Raktas be pavadinimo',
  'app_passwords.title': 'Programų slaptažodžiai',
  'app_passwords.hint':
    'Pašto programoms, kurios prašo slaptažodžio. Kiekvienas veikia atskirai ir gali būti atšauktas neliečiant kitų.',
  'app_passwords.label': 'Kam jis skirtas',
  'app_passwords.label.hint': 'Pavyzdžiui: paštas nešiojamajame, telefonas.',
  'app_passwords.create': 'Sukurti slaptažodį',
  'app_passwords.revoke': 'Atšaukti',
  'app_passwords.revoke_named': 'Atšaukti {label}',
  'app_passwords.revoke_confirm':
    'Programos, naudojančios {label}, nebegalės prisijungti. To atšaukti negalima.',
  'app_passwords.empty': 'Programų slaptažodžių dar nėra.',
  'app_passwords.failed': 'Nepavyko įkelti programų slaptažodžių.',
  'app_passwords.unnamed': 'Be pavadinimo',
  'app_passwords.once':
    'Rodomas vieną kartą. Dabar nukopijuokite jį į programą: jo nebebus galima pamatyti.',
  'app_passwords.saved': 'Nukopijavau',
  'app_passwords.never_used': 'Niekada nenaudotas',
  'app_passwords.last_used': 'Paskutinį kartą naudotas {date}',
  'app_passwords.reautenticar':
    'Sukurti programos slaptažodį galima tik per penkias minutes nuo prisijungimo. Prisijunkite dar kartą ir bandykite vėl.',
  'profile.apple': 'Nustatyti „Mail“ ir „Calendar“ „Apple“ įrenginiuose',
  'profile.apple.hint': 'Atsisiunčia konfigūracijos profilį „iPhone“, „iPad“ ir „Mac“.',
  'security.passkeys.hint':
    'Prisijunkite piršto atspaudu, veidu arba saugos raktu – be slaptažodžio.',
  'security.passkeys.add': 'Pridėti prieigos raktą',
  'security.passkeys.adding': 'Laukiama jūsų įrenginio…',
  'security.passkeys.name': 'Pavadinkite jį',
  'security.passkeys.name.hint': 'Pavyzdžiui: šis nešiojamasis, USB raktas.',
  'security.passkeys.duplicada': 'Šis raktas jau užregistruotas šioje paskyroje.',
  'security.passkeys.no_soportado': 'Ši naršyklė nepalaiko prieigos raktų.',
  'security.passkeys.error': 'Nepavyko pridėti prieigos rakto. Bandykite dar kartą.',
  'security.passkeys.reautenticar':
    'Pridėti ar pašalinti prieigos raktą galima tik per penkias minutes nuo prisijungimo. Prisijunkite dar kartą ir bandykite vėl.',
  'security.passkeys.sin_prf':
    'Prieigos raktas pridėtas. Juo galima prisijungti, bet jis negali atverti jūsų šifruotų duomenų: šis autentifikatorius arba ši naršyklė to nepalaiko. Pridėkite kitą; paprastai tinka šio įrenginio raktas.',
  'security.passkeys.codes':
    'Su pirmuoju prieigos raktu gaunate atkūrimo kodus. Jei prarasite prieigos raktus, įveskite vieną iš jų, kai Sytue ID paprašys patvirtinti, kad tai jūs. Jie neatrakina jūsų šifruotų duomenų.',
  'security.passkeys.codes.continue': 'Tęsti',
  'plan.title': 'Planas ir saugykla',
  'plan.loading': 'Įkeliamas jūsų planas…',
  'plan.free': 'Nemokamas planas',
  'plan.pro': 'Pro planas · 200 GB',
  'plan.enterprise': 'Enterprise planas · 1 TB · Premium pagalba',
  'plan.storage': 'Panaudota vieta',
  'plan.externalNote': 'Prijungta saugykla padidina jūsų „Sytue“ talpą.',
  'plan.externalCapacity': 'Prijungta saugykla prideda {capacity}.',
  'plan.externalUnknown': 'Teikėjas nenurodo saugyklos talpos.',
  'plan.baseUsage': 'Sytue: {used} iš {total}',
  'plan.paidUntil': 'Apmokėta iki',
  'plan.upgrade': 'Gauti daugiau vietos',
  'plan.upgrade.hint':
    '200 GB už 5 €/Naudotojui/Mėn. (Pro) arba 1 TB su Premium pagalba už 25 €/Naudotojui/Mėn. (Enterprise) paštui, failams, nuotraukoms ir dokumentams. Atšaukite, kada norite.',
  'plan.upgrade.soon': 'Mokami planai pasirodys netrukus; jų dar negalima įsigyti.',
  'plan.unavailable': 'Mokėjimai šiame diegime dar negalimi.',
  'plan.error': 'Nepavyko įkelti jūsų plano. Netrukus bandykite dar kartą.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Prisijungimas ir atkūrimas',
  'recovery.hint':
    'Galite prisijungti su savo @naudotojo vardu, Sytue adresu, mobiliojo telefono numeriu arba atkūrimo el. paštu, visada su tuo pačiu slaptažodžiu. Į atkūrimo el. paštą ateina ir nuoroda slaptažodžiui atkurti.',
  'recovery.phone': 'Mobiliojo telefono numeris',
  'recovery.phone.hint': 'Patvirtintas SMS žinute kuriant paskyrą.',
  'recovery.email': 'Atkūrimo el. paštas',
  'recovery.new': 'Naujas atkūrimo el. paštas',
  'recovery.send': 'Siųsti patvirtinimo nuorodą',
  'recovery.sent': 'Nuoroda išsiųsta. Atidarykite ją tame pašte, kad patvirtintumėte adresą.',
  'recovery.remove': 'Pašalinti',
  'recovery.removed': 'Atkūrimo el. paštas pašalintas.',
  'recovery.invalid': 'Šio adreso naudoti negalima: jis turi būti tinkamas ir ne Sytue.',
  'recovery.wrong_password': 'Slaptažodis neteisingas.',
  'recovery.failed': 'Nepavyko išsaugoti. Po akimirkos bandykite dar kartą.',
  'recovery.password.hint':
    'Bet kokiam pakeitimui šioje kortelėje reikia jūsų dabartinio slaptažodžio.',
  'recovery.username.new': 'Naujas naudotojo vardas',
  'recovery.username.hint':
    'Paliktas vardas 30 dienų lieka rezervuotas jums, o keisti jį galima kartą per 30 dienų.',
  'recovery.username.change': 'Keisti naudotojo vardą',
  'recovery.username.changed': 'Naudotojo vardas pakeistas.',
  'recovery.username.invalid':
    'Šis naudotojo vardas netinka: naudokite nuo 3 iki 64 raidžių, skaitmenų, taškų ar brūkšnelių.',
  'recovery.username.taken': 'Šis naudotojo vardas neprieinamas.',
  'recovery.username.recent': 'Naudotojo vardą pakeitėte mažiau nei prieš 30 dienų.',
  'recovery.username.is_address':
    'Naudotojo vardas yra jūsų Sytue adresas, o jo pašto dėžutės perkelti nepavyko, todėl niekas nepasikeitė.',
  'recovery.username.address_hint':
    'Naudotojo vardas yra jūsų Sytue adresas: jį pakeitę pakeisite adresą. Senuoju adresu jums ir toliau ateis paštas, ir niekas kitas jo negalės užimti. Jį galima keisti kartą per 30 dienų.',
  'recovery.username.address_changed':
    'Dabar jūsų adresas yra {address}. Senuoju adresu siųstas paštas jums vis dar ateina.',
  'recovery.phone.none':
    'Mobiliojo numerio dar neturite: pridėkite jį, kad galėtumėte prisijungti ir juo.',
  'recovery.phone.new': 'Naujas mobiliojo telefono numeris',
  'recovery.phone.format': 'Su šalies kodu, pavyzdžiui, +370 600 00000.',
  'recovery.phone.send': 'Siųsti kodą',
  'recovery.phone.sent': 'Išsiuntėme kodą SMS žinute numeriu {phone}.',
  'recovery.phone.code': 'Kodas',
  'recovery.phone.confirm': 'Patvirtinti',
  'recovery.phone.changed': 'Mobiliojo telefono numeris išsaugotas.',
  'recovery.phone.invalid': 'Šis numeris netinka: parašykite jį su šalies kodu.',
  'recovery.phone.same': 'Tai jau jūsų mobiliojo telefono numeris.',
  'recovery.phone.wait': 'Palaukite minutę prieš prašydami kito kodo.',
  'recovery.phone.limit': 'Paprašyta per daug kodų. Bandykite vėliau.',
  'recovery.phone.code_wrong': 'Kodas neteisingas.',
  'recovery.phone.code_expired': 'Kodo galiojimas baigėsi. Paprašykite naujo.',
  'recovery.phone.has_account': 'Šis mobiliojo telefono numeris jau priklauso kitai paskyrai.',
  'recovery.phone.unavailable': 'Šiuo metu SMS siųsti negalima. Bandykite vėliau.',
  'delete.title': 'Ištrinti mano paskyrą',
  'delete.hint':
    'Ištrinami jūsų prisijungimo duomenys ir viskas, kas priklauso tik jums; tai, kas priklauso jūsų organizacijai, joje lieka. 30 dienų paskyrą galima atkurti.',
  'delete.link': 'Peržiūrėti, kas ištrinama, ir tęsti',
  'common.copy': 'Kopijuoti',
  'common.save': 'Išsaugoti',
  'common.copied': 'Nukopijuota.',
  'common.copy_failed': 'Nepavyko nukopijuoti. Pažymėkite ir nukopijuokite rankiniu būdu.',
  'security.passkeys.added_on': 'Pridėta {date}',
  'security.passkeys.last_used': 'Paskutinį kartą naudota {time}',
  'security.passkeys.never_used': 'Dar nenaudota',
  'security.passkeys.rename': 'Pervadinti',
  'security.passkeys.rename_named': 'Pervadinti {name}',
  'security.passkeys.rename_label': 'Naujas pavadinimas',
  'security.passkeys.rename_failed': 'Nepavyko pakeisti pavadinimo. Bandykite dar kartą.',
  'security.codes.print': 'Spausdinti',
  'security.password.suggest': 'Pasiūlyti stiprų slaptažodį',
  'security.password.suggested':
    'Prieš keisdami išsaugokite jį slaptažodžių tvarkyklėje: jo reikės prisijungiant.',
  'activity.title': 'Naujausia veikla',
  'activity.hint':
    'Jūsų paskyros prisijungimai ir saugos pakeitimai per paskutines {days} dienas, naujausi viršuje.',
  'activity.empty': 'Per paskutines {days} dienas nieko.',
  'activity.failed': 'Nepavyko įkelti naujausios veiklos.',
  'activity.more': 'Rodyti viską',
  'activity.not_you':
    'Kažko neatpažįstate? Pakeiskite slaptažodį ir uždarykite atidarytas sesijas.',
  'activity.change_password': 'Keisti slaptažodį',
  'activity.see_sessions': 'Peržiūrėti atidarytas sesijas',
  'activity.kind.signin': 'Prisijungimas',
  'activity.kind.signin_locked': 'Prisijungimas užblokuotas po nesėkmingų bandymų',
  'activity.kind.password_changed': 'Slaptažodis pakeistas',
  'activity.kind.mfa_enabled': 'Dviejų žingsnių patvirtinimas įjungtas',
  'activity.kind.mfa_disabled': 'Dviejų žingsnių patvirtinimas išjungtas',
  'activity.kind.recovery_codes': 'Nauji atkūrimo kodai',
  'activity.kind.passkey_added': 'Prieigos raktas pridėtas',
  'activity.kind.passkey_removed': 'Prieigos raktas pašalintas',
  'activity.kind.passkey_renamed': 'Prieigos raktas pervadintas',
  'activity.kind.app_password_created': 'Programos slaptažodis sukurtas',
  'activity.kind.app_password_revoked': 'Programos slaptažodis atšauktas',
  'activity.kind.sessions_closed': 'Sesijos uždarytos',
  'activity.kind.device_trusted': 'Įrenginys pažymėtas kaip patikimas',
  'activity.kind.device_removed': 'Įrenginys pamirštas',
  'activity.kind.recovery_changed': 'Atkūrimo parinktys pakeistos',
  'activity.kind.username_changed': 'Naudotojo vardas pakeistas',
  'activity.kind.other': 'Paskyros pakeitimas',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Tvarkoje: {ok} iš {total}',
  'checkup.unknown': 'Nepavyko patikrinti: {what}',
  'checkup.ok.recuperacion': 'Pamiršę slaptažodį galėsite vėl prisijungti',
  'checkup.ok.sesiones': 'Nėra seansų kituose įrenginiuose',
  'checkup.ok.contrasenas_app': 'Nėra 90 dienų nenaudotų programų slaptažodžių',
  'checkup.ok.dispositivos': 'Nėra 90 dienų nematytų patikimų įrenginių',

  // --- Buscador del índice ---
  'search.label': 'Rasti nustatymą',
  'search.empty': 'Nė vienas nustatymas neatitinka.',
  'search.results': 'Rasta nustatymų: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Rodyti: {field}',
  'password.caps': 'Įjungtas „Caps Lock“.',
  'password.unset':
    'Ši paskyra neturi slaptažodžio: prisijungiate prieigos raktu arba per savo organizaciją.',
  'password.unknown':
    'Nežinome, ar slaptažodis pakeistas. Prieš kartodami pabandykite prisijungti su nauju.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Neįrašyti pakeitimai',
  'profile.discard': 'Atmesti pakeitimus',
  'profile.email.hint_plain': 'Jo keitimas – atskiras procesas.',
  'verify.pending': 'Šis adresas dar nepatvirtintas: atidarykite nuorodą jums siunčiamame laiške.',
  'verify.send': 'Siųsti nuorodą dar kartą',
  'verify.sent': 'Nuoroda išsiųsta. Atidarykite ją tame pašte ir įkelkite šį puslapį iš naujo.',
  'verify.failed': 'Nepavyko išsiųsti nuorodos. Bandykite vėliau.',
  'verify.unknown': 'Nežinome, ar nuoroda išsiųsta. Prieš prašydami kitos, patikrinkite paštą.',

  // --- Tarjeta de contacto ---
  'card.title': 'Jūsų vizitinė kortelė',
  'card.hint': 'Failas su jūsų vardu, pareigomis ir el. paštu, kurį galite duoti kam norite.',
  'card.phone': 'Įtraukti mano mobiliojo numerį: {phone}',
  'card.download': 'Atsisiųsti .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Kadruoti nuotrauką',
  'crop.hint': 'Vilkite nuotrauką arba naudokite slankiklius, kurie juda ir rodyklių klavišais.',
  'crop.zoom': 'Didinimas',
  'crop.x': 'Horizontali padėtis',
  'crop.y': 'Vertikali padėtis',
  'crop.use': 'Naudoti nuotrauką',

  // --- Organizaciones ---
  'orgs.title': 'Jūsų organizacijos',
  'orgs.hint': 'Prisijungimą prie organizacijos ir išėjimą iš jos tvarko jos administracija.',
  'orgs.in_use': 'Naudojama',
  'orgs.not_active': 'Neaktyvi',
  'orgs.personal': 'Asmeninė paskyra',
  'orgs.switch': 'Perjungti',
  'orgs.switch_named': 'Perjungti į {org}',
  'orgs.switch_failed': 'Nepavyko perjungti organizacijos. Bandykite dar kartą.',
  'orgs.failed': 'Nepavyko įkelti jūsų organizacijų.',
  'orgs.empty': 'Ši paskyra nepriklauso jokiai organizacijai.',
  'orgs.role.owner': 'Savininkas',
  'orgs.role.admin': 'Administratorius',
  'orgs.role.member': 'Narys',
  'orgs.role.billing': 'Atsiskaitymai',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Saugykla',
  'storage.org_hint': 'Ši vieta priklauso visai organizacijai, ją tvarko jos administracija.',
  'storage.failed': 'Nepavyko įkelti užimtos vietos.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Išsami informacija',
  'sessions.close_rest': 'Uždaryti kitus seansus',
  'sessions.close_rest_confirm':
    'Atidaryti seansai: {total}. Uždaromi visi, išskyrus tą, kurį dabar naudojate.',
  'sessions.close_rest_done': 'Atlikta: kiti seansai uždaryti.',
  'sessions.close_rest_failed': 'Jie neuždaryti. Kiti vis dar atidaryti seansai: {count}',
  'sessions.maybe_this': 'Panašu, kad tai ši naršyklė',
  'sessions.how': 'Prisijungta naudojant',
  'sessions.amr.org': 'Jūsų organizacija',
  'sessions.expires': 'Galioja iki',
  'sessions.browser': 'Naršyklė',
  'devices.first_seen': 'Pirmą kartą matytas',
  'devices.last_seen': 'Paskutinį kartą matytas',
  'devices.forget_old': 'Pamiršti 90 dienų nematytus',
  'devices.forget_old_confirm':
    'Įrenginiai, kurie bus pamiršti: {count}. Jie nebebus patikimi ir vėl prašys dviejų žingsnių patvirtinimo.',
  'devices.forget_old_kept': 'Paliekami, nes panašūs į šią naršyklę: {device}',
  'cleanup.working': 'Vykdoma: {done} iš {total}',
  'cleanup.done': 'Pašalinta: {done}',
  'cleanup.partial': 'Pašalinta: {done}. Liko: {left}.',
  'cleanup.wait': 'Per daug užklausų iš eilės: tęsti galėsite po {seconds} s.',
  'cleanup.unknown': 'Atsakymo negauta, todėl nežinome, ar tai atlikta.',
  'cleanup.check': 'Tikrinti dar kartą',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Atšaukti 90 dienų nenaudotus',
  'app_passwords.revoke_old_confirm':
    'Slaptažodžiai, kurie bus atšaukti: {count}. Juos naudojančios programos nebeprisijungs.',
  'connect.title': 'Prisijungimo duomenys',
  'connect.hint': 'Ko programa prašo be šio slaptažodžio. Abu pašto serveriai naudoja SSL/TLS.',
  'connect.failed': 'Nepavyko įkelti prisijungimo duomenų.',
  'connect.user': 'Jūsų adresas (naudotojo vardas)',
  'connect.imap_host': 'Gaunamųjų serveris (IMAP)',
  'connect.imap_port': 'Gaunamųjų prievadas',
  'connect.smtp_host': 'Siunčiamųjų serveris (SMTP)',
  'connect.smtp_port': 'Siunčiamųjų prievadas',
  'connect.caldav': 'Kalendorius (CalDAV)',
  'connect.carddav': 'Kontaktai (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Likę atkūrimo kodai: {count}',
  'security.codes.low': 'Paprašykite naujų, kol jie nesibaigė.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtruoti pagal tipą',
  'activity.filter.all': 'Viskas',
  'activity.new_ip': 'IP adresas, anksčiau nematytas šiame sąraše',
  'activity.export_hint': 'Eilutės: {count}, su data, įvykiu ir IP adresu.',
  'activity.csv.date': 'Data',
  'activity.csv.event': 'Įvykis',
  'activity.export': 'Atsisiųsti .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Tai ne aš',
  'notme.sessions':
    'Pradėkite čia: atjungiami visi, kas pateko, ir lieka atidarytas tik jūsų seansas.',
  'notme.devices':
    'Pažymėkite tuos, kurių neatpažįstate: patikimas įrenginys praleidžia dviejų žingsnių patvirtinimą.',
  'notme.apps':
    'Pažymėkite tuos, kurių neatpažįstate: jie atidaro jūsų paštą be dviejų žingsnių patvirtinimo, o pakeitus slaptažodį jie neatšaukiami.',
  'notme.second':
    'Patikrinkite, ar dviejų žingsnių patvirtinimas įjungtas ir ar viskas, kas čia rodoma, yra jūsų.',
  'notme.elsewhere': 'Šalinama ir keičiama atitinkamoje skiltyje. Grįžę tęsite nuo šio žingsnio.',
  'notme.password': 'Palikite tai pabaigai: pakeitus uždaromi visi seansai, taip pat ir šis.',
  'notme.remove': 'Pašalinti pažymėtus',
};
