/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sl: AppCatalog<typeof en> = {
  'app.title': 'Moj račun',
  'app.description': 'Moj račun — profil, varnost in dostopi vašega računa Sytue.',
  'app.lead': 'Vaš profil, kako se prijavljate in varujete račun ter kje je odprt.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Varnostni pregled',
  'checkup.all_good': 'Vse je v redu: vaš račun je dobro zaščiten.',
  'checkup.dos_pasos': 'Preverjanje v dveh korakih je izklopljeno: za vstop zadošča geslo.',
  'checkup.recuperacion':
    'Brez dostopnega ključa ali e-pošte za obnovitev zunaj Sytue vas lahko pozabljeno geslo pusti zunaj: poštni predal Sytue se brez prijave ne odpre. Dodajte enega od obeh; z dostopnim ključem se prijavite brez gesla.',
  'checkup.sesiones': 'Seje, odprte v drugih napravah: {count}',
  'checkup.contrasenas_app': 'Gesla za aplikacije, neuporabljena 90 dni: {count}',
  'checkup.dispositivos': 'Zaupanja vredne naprave, ki jih ni bilo 90 dni: {count}',
  'checkup.turn_on': 'Vklopi',
  'checkup.add': 'Dodaj',
  'checkup.review': 'Preglej',

  'profile.title': 'Profil',
  'profile.name': 'Prikazno ime',
  'profile.name.hint': 'Tako ste prikazani v celotnem paketu.',
  'profile.username': 'Uporabniško ime',
  'profile.username.hint':
    'Po njem vas ljudje iz drugih organizacij v Sytue One najdejo, vam pišejo ali vas pokličejo.',
  'profile.email': 'E-poštni naslov',
  'profile.email.hint': 'Preverjen. Sprememba je ločen postopek.',
  'profile.save': 'Shrani spremembe',
  'profile.saving': 'Shranjevanje…',
  'profile.saved': 'Spremembe shranjene.',
  'profile.failed': 'Sprememb ni bilo mogoče shraniti. Poskusite znova.',
  'profile.avatarChange': 'Spremeni avatar',
  'profile.avatarAdd': 'Dodaj avatar',
  'profile.avatarPresets': 'Vnaprej določene barve',
  'profile.avatarUpload': 'Naloži fotografijo…',
  'profile.avatarRemove': 'Odstrani avatar',
  'photo.errorFormat': 'Nepodprta oblika. Uporabite JPEG, PNG, WebP ali GIF.',
  'photo.errorProcess': 'Slike ni bilo mogoče obdelati.',
  'photo.errorTooLarge': 'Slika je prevelika tudi po optimizaciji.',
  'photo.errorRead': 'Slike ni bilo mogoče prebrati.',
  'sessions.title': 'Odprte seje',
  'sessions.current': 'Ta naprava',
  'sessions.signed_in': 'Prijava {time}',
  'sessions.close_one': 'Zapri to sejo',
  'sessions.close_named': 'Zapri sejo v napravi {device}',
  'sessions.close_one_confirm':
    '{device} bo odjavljena in se bo morala za uporabo vašega računa znova prijaviti.',
  'sessions.close_others': 'Zapri vse seje',
  'sessions.close_others_note': 'Tudi to: znova se boste morali prijaviti.',
  'sessions.close_all_confirm':
    'Zaprle se bodo vse seje, tudi ta. V vsaki napravi se boste morali znova prijaviti.',
  'sessions.empty': 'Ni drugih odprtih sej.',
  'sessions.failed': 'Sej ni bilo mogoče naložiti.',
  'common.loading': 'Nalaganje…',
  'common.retry': 'Poskusi znova',
  'devices.title': 'Naprave',
  'devices.current': 'Ta naprava',
  'devices.trusted': 'Zaupanja vredna',
  'devices.trust': 'Označi kot zaupanja vredno',
  'devices.forget': 'Pozabi to napravo',
  'devices.forget_named': 'Pozabi {device}',
  'devices.forget_confirm':
    '{device} ne bo več prepoznana in bo izgubila status zaupanja vredne naprave. Nova prijava iz nje bo štela kot nova naprava.',
  'devices.empty': 'Nobena naprava še ni prepoznana.',
  'devices.failed': 'Naprav ni bilo mogoče naložiti.',
  'signature.title': 'Shranjeni podpis',
  'signature.help':
    'Podpis, ki ste ga pri ročnem podpisovanju prosili CertiPDF, naj si ga zapomni. Shranjen je šifrirano v vašem računu.',
  'signature.empty':
    'Nimate shranjenega podpisa. Pri ročnem podpisovanju v CertiPDF označite «Zapomni si moj podpis».',
  'signature.failed': 'Shranjenega podpisa ni bilo mogoče naložiti.',
  'signature.preview': 'Vaš shranjeni podpis',
  'signature.saved_on': 'Shranjeno {date}',
  'signature.delete': 'Izbriši shranjeni podpis',
  'signature.delete_confirm':
    'Vaš shranjeni podpis bo izbrisan. Že podpisani dokumenti ga ohranijo; ko boste naslednjič podpisovali ročno, ga boste morali narisati znova.',
  'security.title': 'Varnost',
  'security.failed': 'Nekaj je šlo narobe. Poskusite znova.',
  'security.too_many': 'Preveč poskusov. Počakajte nekaj minut in poskusite znova.',
  'security.password.not_valid':
    'Novo geslo ne izpolnjuje zahtev. Preglejte seznam in poskusite znova.',
  'security.mfa.not_verified': 'Koda ali geslo ni pravilno.',
  'security.mfa.already_on':
    'Aplikacija za preverjanje pristnosti je že vklopljena. Izklopite jo, preden jo znova nastavite.',
  'security.mfa.code_wrong': 'Ta koda ni pravilna. Preverite uro naprave in poskusite znova.',
  'security.mfa.no_setup': 'Nobena nastavitev ni v teku. Začnite znova.',
  'security.mfa.not_on': 'Aplikacija za preverjanje pristnosti ni vklopljena.',
  'security.session_expired': 'Vaša seja je potekla. Za nadaljevanje se znova prijavite.',
  'security.passkeys.only_way_in':
    'Vaš račun nima gesla, zato je ta dostopni ključ vaš edini način za prijavo. Preden ga odstranite, dodajte še en dostopni ključ.',
  'security.mfa.required_by_org':
    'Vaša organizacija zahteva preverjanje v dveh korakih, zato vam mora vedno ostati način, da ga opravite: aplikacija za preverjanje pristnosti ali dostopni ključ.',
  'security.passkeys.last_unlocks':
    'Če vaše šifrirane podatke odpira prav ta ključ, se ne bodo več odpirali v napravah, kjer še niso odprti.',
  'security.passkeys.remove_last_confirm':
    'S {name} se ne boste več mogli prijaviti. To je vaš zadnji dostopni ključ in ne uporabljate aplikacije za preverjanje pristnosti, zato se bo preverjanje v dveh korakih izklopilo, za odpiranje računa pa bo spet dovolj samo geslo.',
  'security.mfa.passkeys_off_hint':
    'Za izklop spodaj odstranite svoje dostopne ključe. Brez njih bo za odpiranje računa spet dovolj samo geslo.',
  'security.mfa.disable_app_title': 'Želite odstraniti aplikacijo za preverjanje pristnosti?',
  'security.mfa.disable_warning_passkeys':
    'Obnovitvene kode ne bodo več veljale. Preverjanje v dveh korakih ostane vklopljeno z vašimi dostopnimi ključi. Za dejanja, pri katerih morate potrditi, da ste to vi, na primer za izbris računa, boste potrebovali ključ, ki zahteva PIN, prstni odtis ali obraz.',
  'security.password.title': 'Geslo',
  'security.password.warning': 'Sprememba vas odjavi povsod, tudi tukaj.',
  'security.password.current': 'Trenutno geslo',
  'security.password.new': 'Novo geslo',
  'security.password.requirements': 'Zahteve za novo geslo:',
  'security.password.req_length': {
    one: 'Vsaj {count} znak',
    two: 'Vsaj {count} znaka',
    few: 'Vsaj {count} znaki',
    other: 'Vsaj {count} znakov',
  },
  'security.password.req_complexity': 'Črke in vsaj ena številka',
  'security.password.req_different': 'Drugačno od trenutnega gesla',
  'security.password.req_met': 'Izpolnjeno',
  'security.password.req_pending': 'Še ne',
  'security.password.submit': 'Spremeni geslo',
  'security.password.done': 'Geslo spremenjeno. Vse seje so bile zaprte, tudi ta.',
  'security.password.signin_again': 'Znova se prijavite',
  'security.mfa.title': 'Preverjanje v dveh korakih',
  'security.mfa.off': 'Ni nastavljeno. Račun odpre samo geslo.',
  'security.mfa.required':
    'To dejanje zahteva preverjanje v dveh korakih. Nastavite ga spodaj in se nato znova prijavite.',
  'security.mfa.on': 'Vklopljeno. Ob prijavi vas prosimo za kodo.',
  'security.mfa.on_passkeys':
    'Vklopljeno z vašimi dostopnimi ključi. Nastavite lahko tudi aplikacijo za preverjanje pristnosti.',
  'security.mfa.enable': 'Nastavi',
  'security.mfa.scan': 'Skenirajte to z aplikacijo za preverjanje pristnosti.',
  'security.mfa.qr_alt': 'Koda QR za nastavitev preverjanja v dveh korakih',
  'security.mfa.manual': 'Ali ročno vnesite ta ključ:',
  'security.mfa.code': 'Koda iz aplikacije',
  'security.mfa.confirm': 'Vklopi',
  'security.mfa.disable': 'Izklopi',
  'security.mfa.disable_hint': 'Za izklop vnesite trenutno kodo ali svoje geslo.',
  'security.mfa.code_or_password': 'Koda iz aplikacije',
  'security.mfa.new_codes': 'Nove obnovitvene kode',
  'security.mfa.reautenticar':
    'Preverjanje v dveh korakih je mogoče vklopiti ali ustvariti nove obnovitvene kode le kmalu po prijavi. Znova se prijavite in poskusite še enkrat.',
  'security.codes.title': 'Obnovitvene kode',
  'security.codes.once': 'Prikazane enkrat. Shranite jih na varno: vsaka deluje samo enkrat.',
  'security.codes.saved': 'Shranil sem jih',
  'security.codes.regenerate_confirm':
    'Trenutne obnovitvene kode bodo takoj prenehale veljati, tudi natisnjene ali shranjene.',
  'security.codes.replaced':
    'Nadomestijo dosedanje obnovitvene kode: prejšnje ne veljajo več, tudi natisnjene ali shranjene.',
  'security.mfa.step.need': 'Preden začnete',
  'security.mfa.step.need.heading': 'Kaj potrebujete',
  'security.mfa.step.need.desc':
    'Aplikacijo za preverjanje pristnosti v telefonu. Vsakih 30 sekund prikaže novo šestmestno kodo.',
  'security.mfa.step.need.apps_title': 'Deluje katera koli aplikacija za preverjanje pristnosti',
  'security.mfa.step.need.apps':
    'Na primer: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Če je nimate, jo namestite, preden nadaljujete.',
  'security.mfa.step.need.next': 'Začni',
  'security.mfa.step.scan': 'Skeniraj',
  'security.mfa.step.scan.heading': 'Dodajte račun v aplikacijo',
  'security.mfa.key_label': 'Ključ za nastavitev',
  'security.mfa.step.code': 'Koda',
  'security.mfa.step.code.heading': 'Vnesite kodo iz aplikacije',
  'security.mfa.step.code.desc': 'Tako se pred vklopom preveri, da se aplikacija in račun ujemata.',
  'security.mfa.code.hint': 'Šest števk. Če se med pisanjem spremeni, uporabite novo.',
  'security.mfa.step.codes.heading': 'Shranite obnovitvene kode',
  'security.codes.copy': 'Kopiraj vse',
  'security.codes.copied': 'Kode so kopirane.',
  'security.codes.copy_failed': 'Kopiranje ni uspelo. Označite kode in jih kopirajte ročno.',
  'security.codes.download': 'Prenesi .txt',
  'security.codes.file_title': 'Obnovitvene kode Sytue',
  'security.codes.file_account': 'Račun: {account}',
  'security.codes.file_date': 'Ustvarjeno: {date}',
  'security.codes.file_note':
    'Vsaka koda deluje enkrat. To datoteko hranite na varnem, ločeno od telefona.',
  'security.mfa.step.done': 'Končano',
  'security.mfa.step.done.heading': 'Preverjanje v dveh korakih je vklopljeno',
  'security.mfa.step.done.desc': 'Ob naslednji prijavi boste morali vnesti kodo iz aplikacije.',
  'security.mfa.passkey_tip.title': 'Dodajte še dostopni ključ',
  'security.mfa.passkey_tip':
    'Z dostopnim ključem se prijavite s prstnim odtisom, obrazom ali zaklepanjem zaslona, brez vnašanja kod.',
  'security.mfa.passkey_tip.action': 'Dodaj dostopni ključ',
  'security.mfa.close': 'Zapri',
  'security.mfa.disable_title': 'Želite izklopiti preverjanje v dveh korakih?',
  'security.mfa.disable_warning': 'Za odpiranje računa bo spet dovolj samo geslo.',
  'common.cancel': 'Prekliči',
  'profile.given_name': 'Ime',
  'profile.family_name': 'Priimek',
  'profile.job_title': 'Delovno mesto',
  'profile.department': 'Oddelek',
  'profile.location': 'Lokacija',
  'profile.locale': 'Jezik',
  'profile.locale.hint': 'Uporablja se v celotnem Sytue in v sporočilih, ki vam jih pošiljamo.',
  'security.passkeys.title': 'Dostopni ključi',
  'security.passkeys.remove': 'Odstrani',
  'security.passkeys.remove_named': 'Odstrani {name}',
  'security.passkeys.remove_confirm': 'S {name} se ne boste več mogli prijaviti.',
  'security.passkeys.unnamed': 'Ključ brez imena',
  'app_passwords.title': 'Gesla za aplikacije',
  'app_passwords.hint':
    'Za poštne aplikacije, ki zahtevajo geslo. Vsako deluje samostojno in ga je mogoče preklicati, ne da bi se dotaknili drugih.',
  'app_passwords.label': 'Čemu je namenjeno',
  'app_passwords.label.hint': 'Na primer: pošta na prenosniku, telefon.',
  'app_passwords.create': 'Ustvari geslo',
  'app_passwords.revoke': 'Prekliči',
  'app_passwords.revoke_named': 'Prekliči {label}',
  'app_passwords.revoke_confirm':
    'Aplikacije, ki uporabljajo {label}, se ne bodo več mogle prijaviti. Tega ni mogoče razveljaviti.',
  'app_passwords.empty': 'Še ni gesel za aplikacije.',
  'app_passwords.failed': 'Gesel za aplikacije ni bilo mogoče naložiti.',
  'app_passwords.unnamed': 'Brez imena',
  'app_passwords.once':
    'Prikazano enkrat. Takoj ga kopirajte v aplikacijo: ne bo ga več mogoče videti.',
  'app_passwords.saved': 'Kopiral sem ga',
  'app_passwords.never_used': 'Nikoli uporabljeno',
  'app_passwords.last_used': 'Nazadnje uporabljeno {date}',
  'app_passwords.reautenticar':
    'Geslo za aplikacijo je mogoče ustvariti le v petih minutah po prijavi. Znova se prijavite in poskusite še enkrat.',
  'profile.apple': 'Nastavite Mail in Koledar na napravah Apple',
  'profile.apple.hint': 'Prenese konfiguracijski profil za iPhone, iPad in Mac.',
  'security.passkeys.hint':
    'Prijavite se s prstnim odtisom, obrazom ali varnostnim ključem, brez tipkanja gesla.',
  'security.passkeys.add': 'Dodaj dostopni ključ',
  'security.passkeys.adding': 'Čakanje na vašo napravo…',
  'security.passkeys.name': 'Poimenujte ga',
  'security.passkeys.name.hint': 'Na primer: ta prenosnik, ključ USB.',
  'security.passkeys.duplicada': 'Ta ključ je že registriran v tem računu.',
  'security.passkeys.no_soportado': 'Ta brskalnik ne podpira dostopnih ključev.',
  'security.passkeys.error': 'Dostopnega ključa ni bilo mogoče dodati. Poskusite znova.',
  'security.passkeys.reautenticar':
    'Dostopni ključ je mogoče dodati ali odstraniti le v petih minutah po prijavi. Znova se prijavite in poskusite še enkrat.',
  'security.passkeys.sin_prf':
    'Dostopni ključ je dodan. Uporabljate ga lahko za prijavo, ne more pa odpreti vaših šifriranih podatkov: ta overitelj ali ta brskalnik tega ne podpira. Dodajte drugega; ključ te naprave običajno ustreza.',
  'security.passkeys.codes':
    'S prvim dostopnim ključem dobite obnovitvene kode. Če izgubite dostopne ključe, vnesite eno od njih, ko vas Sytue ID prosi, da potrdite svojo istovetnost. Ne odklenejo vaših šifriranih podatkov.',
  'security.passkeys.codes.continue': 'Nadaljuj',
  'plan.title': 'Paket in prostor',
  'plan.loading': 'Nalaganje vašega paketa…',
  'plan.free': 'Brezplačni paket',
  'plan.pro': 'Paket Pro · 200 GB',
  'plan.enterprise': 'Paket Enterprise · 1 TB · Podpora Premium',
  'plan.storage': 'Porabljen prostor',
  'plan.externalNote': 'Povezana shramba poveča vašo zmogljivost shranjevanja v Sytue.',
  'plan.externalCapacity': 'Povezana shramba doda {capacity}.',
  'plan.externalUnknown': 'Ponudnik ne sporoča zmogljivosti shrambe.',
  'plan.baseUsage': 'Sytue: {used} od {total}',
  'plan.paidUntil': 'Plačano do',
  'plan.upgrade': 'Več prostora',
  'plan.upgrade.hint':
    '200 GB za 5 €/Uporabnik/Mesec (Pro) ali 1 TB s podporo Premium za 25 €/Uporabnik/Mesec (Enterprise) za pošto, datoteke, fotografije in dokumente. Prekličete, kadar želite.',
  'plan.upgrade.soon': 'Plačljivi paketi prihajajo kmalu; še jih ni mogoče kupiti.',
  'plan.unavailable': 'Plačila v tej namestitvi še niso na voljo.',
  'plan.error': 'Vašega paketa ni bilo mogoče naložiti. Poskusite znova čez nekaj trenutkov.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Prijava in obnovitev',
  'recovery.hint':
    'Prijavite se lahko z @uporabniškim imenom, naslovom v Sytue, številko mobilnega telefona ali e-pošto za obnovitev, vedno z istim geslom. Na e-pošto za obnovitev prejmete tudi povezavo za ponastavitev gesla.',
  'recovery.phone': 'Številka mobilnega telefona',
  'recovery.phone.hint': 'Potrjena po SMS-u ob ustvarjanju računa.',
  'recovery.email': 'E-pošta za obnovitev',
  'recovery.new': 'Nova e-pošta za obnovitev',
  'recovery.send': 'Pošlji povezavo za potrditev',
  'recovery.sent': 'Povezava je poslana. Odprite jo s tega naslova, da ga potrdite.',
  'recovery.remove': 'Odstrani',
  'recovery.removed': 'E-pošta za obnovitev je odstranjena.',
  'recovery.invalid': 'Tega naslova ni mogoče uporabiti: biti mora veljaven in zunaj Sytue.',
  'recovery.wrong_password': 'Geslo ni pravilno.',
  'recovery.failed': 'Shranjevanje ni uspelo. Poskusite znova čez trenutek.',
  'recovery.password.hint': 'Za vsako spremembo na tej kartici potrebujete trenutno geslo.',
  'recovery.username.new': 'Novo uporabniško ime',
  'recovery.username.hint':
    'Tisto, ki ga opustite, ostane 30 dni rezervirano za vas, spremenite pa ga lahko enkrat na 30 dni.',
  'recovery.username.change': 'Spremeni uporabniško ime',
  'recovery.username.changed': 'Uporabniško ime je spremenjeno.',
  'recovery.username.invalid':
    'To uporabniško ime ni veljavno: uporabite od 3 do 64 črk, številk, pik ali vezajev.',
  'recovery.username.taken': 'To uporabniško ime ni na voljo.',
  'recovery.username.recent': 'Uporabniško ime ste spremenili pred manj kot 30 dnevi.',
  'recovery.username.is_address':
    'Uporabniško ime je vaš naslov Sytue in njegovega poštnega predala ni bilo mogoče preseliti, zato se ni nič spremenilo.',
  'recovery.username.address_hint':
    'Uporabniško ime je vaš naslov Sytue: če ga spremenite, se spremeni vaš naslov. Pošta na stari naslov vam še naprej prihaja in nihče drug ga ne more prevzeti. Spremenite ga lahko enkrat na 30 dni.',
  'recovery.username.address_changed':
    'Vaš naslov je zdaj {address}. Pošta, poslana na stari naslov, vam še vedno prihaja.',
  'recovery.phone.none':
    'Še nimate mobilne številke: dodajte jo, da se boste lahko prijavljali tudi z njo.',
  'recovery.phone.new': 'Nova mobilna številka',
  'recovery.phone.format': 'S klicno kodo države, na primer +386 40 000 000.',
  'recovery.phone.send': 'Pošlji kodo',
  'recovery.phone.sent': 'Kodo smo poslali s SMS-om na {phone}.',
  'recovery.phone.code': 'Koda',
  'recovery.phone.confirm': 'Potrdi',
  'recovery.phone.changed': 'Mobilna številka je shranjena.',
  'recovery.phone.invalid': 'Ta številka ni veljavna: napišite jo s klicno kodo države.',
  'recovery.phone.same': 'To je že vaša mobilna številka.',
  'recovery.phone.wait': 'Počakajte minuto, preden zahtevate novo kodo.',
  'recovery.phone.limit': 'Zahtevanih je bilo preveč kod. Poskusite pozneje.',
  'recovery.phone.code_wrong': 'Koda ni pravilna.',
  'recovery.phone.code_expired': 'Koda je potekla. Zahtevajte novo.',
  'recovery.phone.has_account': 'Ta mobilna številka že pripada drugemu računu.',
  'recovery.phone.unavailable': 'SMS-ov trenutno ni mogoče pošiljati. Poskusite pozneje.',
  'delete.title': 'Izbriši moj račun',
  'delete.hint':
    'Izbrišejo se vaši podatki za prijavo in vse, kar pripada samo vam; kar pripada vaši organizaciji, ostane v njej. Račun je mogoče obnoviti 30 dni.',
  'delete.link': 'Oglejte si, kaj se izbriše, in nadaljujte',
  'common.copy': 'Kopiraj',
  'common.save': 'Shrani',
  'common.copied': 'Kopirano.',
  'common.copy_failed': 'Kopiranje ni uspelo. Označite besedilo in ga kopirajte ročno.',
  'security.passkeys.added_on': 'Dodano {date}',
  'security.passkeys.last_used': 'Nazadnje uporabljeno {time}',
  'security.passkeys.never_used': 'Še ni bilo uporabljeno',
  'security.passkeys.rename': 'Preimenuj',
  'security.passkeys.rename_named': 'Preimenuj {name}',
  'security.passkeys.rename_label': 'Novo ime',
  'security.passkeys.rename_failed': 'Imena ni bilo mogoče spremeniti. Poskusite znova.',
  'security.codes.print': 'Natisni',
  'security.password.suggest': 'Predlagaj močno geslo',
  'security.password.suggested':
    'Preden ga spremenite, ga shranite v aplikacijo za gesla: potrebovali ga boste za prijavo.',
  'activity.title': 'Nedavna dejavnost',
  'activity.hint':
    'Prijave in varnostne spremembe vašega računa v zadnjih {days} dneh, najnovejše najprej.',
  'activity.empty': 'V zadnjih {days} dneh nič.',
  'activity.failed': 'Nedavne dejavnosti ni bilo mogoče naložiti.',
  'activity.more': 'Pokaži vse',
  'activity.not_you': 'Česa ne prepoznate? Spremenite geslo in zaprite odprte seje.',
  'activity.change_password': 'Spremeni geslo',
  'activity.see_sessions': 'Poglej odprte seje',
  'activity.kind.signin': 'Prijava',
  'activity.kind.signin_locked': 'Prijava blokirana po neuspelih poskusih',
  'activity.kind.password_changed': 'Geslo spremenjeno',
  'activity.kind.mfa_enabled': 'Preverjanje v dveh korakih vklopljeno',
  'activity.kind.mfa_disabled': 'Aplikacija za preverjanje pristnosti odstranjena',
  'activity.kind.recovery_codes': 'Nove obnovitvene kode',
  'activity.kind.passkey_added': 'Ključ za dostop dodan',
  'activity.kind.passkey_removed': 'Ključ za dostop odstranjen',
  'activity.kind.passkey_renamed': 'Ključ za dostop preimenovan',
  'activity.kind.app_password_created': 'Geslo za aplikacijo ustvarjeno',
  'activity.kind.app_password_revoked': 'Geslo za aplikacijo preklicano',
  'activity.kind.sessions_closed': 'Seje zaprte',
  'activity.kind.device_trusted': 'Naprava označena kot zaupanja vredna',
  'activity.kind.device_removed': 'Naprava pozabljena',
  'activity.kind.recovery_changed': 'Možnosti obnovitve spremenjene',
  'activity.kind.username_changed': 'Uporabniško ime spremenjeno',
  'activity.kind.other': 'Sprememba računa',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'V redu: {ok} od {total}',
  'checkup.unknown': 'Ni bilo mogoče preveriti: {what}',
  'checkup.ok.recuperacion': 'Če pozabite geslo, lahko znova vstopite',
  'checkup.ok.sesiones': 'Ni sej v drugih napravah',
  'checkup.ok.contrasenas_app': 'Ni gesel za aplikacije, neuporabljenih 90 dni',
  'checkup.ok.dispositivos': 'Ni zaupanja vrednih naprav, ki jih ni bilo 90 dni',

  // --- Buscador del índice ---
  'search.label': 'Poišči nastavitev',
  'search.empty': 'Nobena nastavitev se ne ujema.',
  'search.results': 'Najdene nastavitve: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Prikaži: {field}',
  'password.caps': 'Tipka Caps Lock je vklopljena.',
  'password.unset':
    'Ta račun nima gesla: prijavite se z dostopnim ključem ali prek svoje organizacije.',
  'password.unknown':
    'Ne vemo, ali je bilo geslo spremenjeno. Preden poskusite znova, se poskusite prijaviti z novim.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Neshranjene spremembe',
  'profile.discard': 'Zavrzi spremembe',
  'profile.email.hint_plain': 'Sprememba je ločen postopek.',
  'verify.pending': 'Ta naslov še ni preverjen: odprite povezavo v e-pošti, ki vam jo pošljemo.',
  'verify.send': 'Znova pošlji povezavo',
  'verify.sent': 'Povezava je poslana. Odprite jo v tem nabiralniku in znova naložite to stran.',
  'verify.failed': 'Povezave ni bilo mogoče poslati. Poskusite pozneje.',
  'verify.unknown':
    'Ne vemo, ali je bila povezava poslana. Preden zahtevate novo, poglejte v svojo pošto.',

  // --- Tarjeta de contacto ---
  'card.title': 'Vaša vizitka',
  'card.hint':
    'Datoteka z vašim imenom, delovnim mestom in e-poštnim naslovom, ki jo lahko daste, komur želite.',
  'card.phone': 'Vključi mojo mobilno številko: {phone}',
  'card.download': 'Prenesi .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Izrežite fotografijo',
  'crop.hint':
    'Povlecite fotografijo ali uporabite drsnike, ki se premikajo tudi s puščičnimi tipkami.',
  'crop.zoom': 'Povečava',
  'crop.x': 'Vodoravni položaj',
  'crop.y': 'Navpični položaj',
  'crop.use': 'Uporabi fotografijo',

  // --- Organizaciones ---
  'orgs.title': 'Vaše organizacije',
  'orgs.hint': 'Vstop v organizacijo in izstop iz nje ureja njena uprava.',
  'orgs.in_use': 'V uporabi',
  'orgs.not_active': 'Neaktivna',
  'orgs.personal': 'Osebni račun',
  'orgs.switch': 'Preklopi',
  'orgs.switch_named': 'Preklopi na {org}',
  'orgs.switch_failed': 'Organizacije ni bilo mogoče zamenjati. Poskusite znova.',
  'orgs.failed': 'Vaših organizacij ni bilo mogoče naložiti.',
  'orgs.empty': 'Ta račun ne pripada nobeni organizaciji.',
  'orgs.role.owner': 'Lastnik',
  'orgs.role.admin': 'Skrbnik',
  'orgs.role.member': 'Član',
  'orgs.role.billing': 'Obračunavanje',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Shramba',
  'storage.org_hint': 'Ta prostor je od celotne organizacije in ga upravlja njena uprava.',
  'storage.failed': 'Zasedenega prostora ni bilo mogoče naložiti.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Podrobnosti',
  'sessions.close_rest': 'Zapri druge seje',
  'sessions.close_rest_confirm':
    'Odprte seje: {total}. Zaprejo se vse razen tiste, ki jo zdaj uporabljate.',
  'sessions.close_rest_done': 'Končano: druge seje so zaprte.',
  'sessions.close_rest_failed': 'Niso bile zaprte. Druge seje, ki so še odprte: {count}',
  'sessions.maybe_this': 'Videti je kot ta brskalnik',
  'sessions.how': 'Prijava z',
  'sessions.amr.org': 'Vaša organizacija',
  'sessions.expires': 'Poteče',
  'sessions.browser': 'Brskalnik',
  'devices.first_seen': 'Prvič opažena',
  'devices.last_seen': 'Nazadnje opažena',
  'devices.forget_old': 'Pozabi tiste, ki jih ni bilo 90 dni',
  'devices.forget_old_confirm':
    'Naprave, ki bodo pozabljene: {count}. Ne bodo več zaupanja vredne in bodo znova zahtevale preverjanje v dveh korakih.',
  'devices.forget_old_kept': 'Ostanejo, ker so podobne temu brskalniku: {device}',
  'cleanup.working': 'V teku: {done} od {total}',
  'cleanup.done': 'Odstranjeno: {done}',
  'cleanup.partial': 'Odstranjeno: {done}. Preostalo: {left}.',
  'cleanup.wait': 'Preveč zaporednih zahtev: nadaljujete lahko čez {seconds} s.',
  'cleanup.unknown': 'Odgovora ni bilo, zato ne vemo, ali je bilo opravljeno.',
  'cleanup.check': 'Preveri znova',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Prekliči tista, neuporabljena 90 dni',
  'app_passwords.revoke_old_confirm':
    'Gesla, ki bodo preklicana: {count}. Aplikacije, ki jih uporabljajo, se ne bodo več povezale.',
  'connect.title': 'Podatki za povezavo',
  'connect.hint':
    'Kar aplikacija zahteva poleg tega gesla. Oba poštna strežnika uporabljata SSL/TLS.',
  'connect.failed': 'Podatkov za povezavo ni bilo mogoče naložiti.',
  'connect.user': 'Vaš naslov (uporabniško ime)',
  'connect.imap_host': 'Strežnik za dohodno pošto (IMAP)',
  'connect.imap_port': 'Vrata za dohodno pošto',
  'connect.smtp_host': 'Strežnik za odhodno pošto (SMTP)',
  'connect.smtp_port': 'Vrata za odhodno pošto',
  'connect.caldav': 'Koledar (CalDAV)',
  'connect.carddav': 'Stiki (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Preostale obnovitvene kode: {count}',
  'security.codes.low': 'Zahtevajte nove, preden vam zmanjkajo.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtriraj po vrsti',
  'activity.filter.all': 'Vse',
  'activity.new_ip': 'Naslov IP, ki ga prej ni bilo na tem seznamu',
  'activity.export_hint': 'Vrstice: {count}, z datumom, dogodkom in naslovom IP.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Dogodek',
  'activity.export': 'Prenesi .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'To nisem jaz',
  'notme.sessions': 'Začnite tukaj: odjavi vse, ki so vstopili, odprta ostane samo vaša seja.',
  'notme.devices':
    'Označite tiste, ki jih ne prepoznate: zaupanja vredna naprava preskoči preverjanje v dveh korakih.',
  'notme.apps':
    'Označite tista, ki jih ne prepoznate: odprejo vašo pošto brez preverjanja v dveh korakih, sprememba gesla pa jih ne prekliče.',
  'notme.second':
    'Preverite, ali je preverjanje v dveh korakih vklopljeno in ali je vse, kar je tukaj, vaše.',
  'notme.elsewhere':
    'Odstranjevanje in spreminjanje poteka v ustreznem razdelku. Ko se vrnete, nadaljujete pri tem koraku.',
  'notme.password': 'To pustite za konec: sprememba zapre vse seje, tudi to.',
  'notme.remove': 'Odstrani označene',
};
