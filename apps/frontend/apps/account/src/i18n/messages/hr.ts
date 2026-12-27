/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const hr: AppCatalog<typeof en> = {
  'app.title': 'Moj račun',
  'app.description': 'Moj račun — profil, sigurnost i pristupi vašeg Sytue računa.',
  'app.lead': 'Vaš profil, kako se prijavljujete i štitite račun te gdje je otvoren.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Sigurnosna provjera',
  'checkup.all_good': 'Sve je u redu: vaš je račun dobro zaštićen.',
  'checkup.dos_pasos': 'Provjera u dva koraka je isključena: za ulaz je dovoljna lozinka.',
  'checkup.recuperacion':
    'Bez pristupnog ključa ili e-pošte za oporavak izvan Sytuea zaboravljena lozinka može vas ostaviti vani: Sytue sandučić ne otvara se bez prijave. Dodajte jedno od toga; s pristupnim ključem prijavljujete se bez lozinke.',
  'checkup.sesiones': 'Sesije otvorene na drugim uređajima: {count}',
  'checkup.contrasenas_app': 'Lozinke aplikacija nekorištene 90 dana: {count}',
  'checkup.dispositivos': 'Pouzdani uređaji neviđeni 90 dana: {count}',
  'checkup.turn_on': 'Uključi',
  'checkup.add': 'Dodaj',
  'checkup.review': 'Pregledaj',

  'profile.title': 'Profil',
  'profile.name': 'Prikazano ime',
  'profile.name.hint': 'Kako se prikazujete u cijelom paketu.',
  'profile.username': 'Korisničko ime',
  'profile.username.hint':
    'Po njemu vas osobe iz drugih organizacija u Sytue One pronalaze, pišu vam ili vas zovu.',
  'profile.email': 'Adresa e-pošte',
  'profile.email.hint': 'Potvrđena. Promjena je zaseban postupak.',
  'profile.save': 'Spremi promjene',
  'profile.saving': 'Spremanje…',
  'profile.saved': 'Promjene spremljene.',
  'profile.failed': 'Promjene nije bilo moguće spremiti. Pokušajte ponovno.',
  'profile.avatarChange': 'Promijeni avatar',
  'profile.avatarAdd': 'Dodaj avatar',
  'profile.avatarPresets': 'Unaprijed postavljene boje',
  'profile.avatarUpload': 'Prenesi fotografiju…',
  'profile.avatarRemove': 'Ukloni avatar',
  'photo.errorFormat': 'Nepodržani format. Upotrijebite JPEG, PNG, WebP ili GIF.',
  'photo.errorProcess': 'Sliku nije moguće obraditi.',
  'photo.errorTooLarge': 'Slika je prevelika i nakon optimizacije.',
  'photo.errorRead': 'Sliku nije moguće pročitati.',
  'sessions.title': 'Otvorene sesije',
  'sessions.current': 'Ovaj uređaj',
  'sessions.signed_in': 'Prijava {time}',
  'sessions.close_one': 'Zatvori ovu sesiju',
  'sessions.close_named': 'Zatvori sesiju na uređaju {device}',
  'sessions.close_one_confirm':
    '{device} bit će odjavljen i morat će se ponovno prijaviti za korištenje vašeg računa.',
  'sessions.close_others': 'Zatvori sve sesije',
  'sessions.close_others_note': 'Uključujući ovu: morat ćete se ponovno prijaviti.',
  'sessions.close_all_confirm':
    'Zatvorit će se sve sesije, uključujući ovu. Morat ćete se ponovno prijaviti na svakom uređaju.',
  'sessions.empty': 'Nema drugih otvorenih sesija.',
  'sessions.failed': 'Sesije nije bilo moguće učitati.',
  'common.loading': 'Učitavanje…',
  'common.retry': 'Pokušaj ponovno',
  'devices.title': 'Uređaji',
  'devices.current': 'Ovaj uređaj',
  'devices.trusted': 'Pouzdan',
  'devices.trust': 'Označi kao pouzdan',
  'devices.forget': 'Zaboravi ovaj uređaj',
  'devices.forget_named': 'Zaboravi {device}',
  'devices.forget_confirm':
    '{device} više se neće prepoznavati i izgubit će status pouzdanog. Nova prijava s njega smatrat će se novim uređajem.',
  'devices.empty': 'Još nema prepoznatih uređaja.',
  'devices.failed': 'Uređaje nije bilo moguće učitati.',
  'signature.title': 'Spremljeni potpis',
  'signature.help':
    'Potpis koji ste zatražili da CertiPDF zapamti pri ručnom potpisivanju. Sprema se šifrirano u vašem računu.',
  'signature.empty':
    'Nemate spremljen potpis. Pri ručnom potpisivanju u CertiPDF-u označite «Zapamti moj potpis».',
  'signature.failed': 'Spremljeni potpis nije moguće učitati.',
  'signature.preview': 'Vaš spremljeni potpis',
  'signature.saved_on': 'Spremljeno {date}',
  'signature.delete': 'Izbriši spremljeni potpis',
  'signature.delete_confirm':
    'Vaš spremljeni potpis bit će izbrisan. Već potpisani dokumenti ga zadržavaju; sljedeći put kad budete ručno potpisivali morat ćete ga ponovno nacrtati.',
  'security.title': 'Sigurnost',
  'security.failed': 'Nešto je pošlo po zlu. Pokušajte ponovno.',
  'security.too_many': 'Previše pokušaja. Pričekajte nekoliko minuta i pokušajte ponovno.',
  'security.password.not_valid':
    'Nova lozinka ne ispunjava zahtjeve. Provjerite popis i pokušajte ponovno.',
  'security.mfa.not_verified': 'Kôd ili lozinka nisu točni.',
  'security.mfa.already_on':
    'Aplikacija za autentifikaciju već je uključena. Isključite je prije nego što je ponovno postavite.',
  'security.mfa.code_wrong': 'Taj kôd nije točan. Provjerite sat na uređaju i pokušajte ponovno.',
  'security.mfa.no_setup': 'Nijedno postavljanje nije u tijeku. Počnite ispočetka.',
  'security.mfa.not_on': 'Aplikacija za autentifikaciju nije uključena.',
  'security.session_expired': 'Vaša je sesija istekla. Prijavite se ponovno za nastavak.',
  'security.passkeys.only_way_in':
    'Vaš račun nema lozinku, pa je ovaj pristupni ključ jedini način da se prijavite. Dodajte još jedan pristupni ključ prije nego što uklonite ovaj.',
  'security.mfa.required_by_org':
    'Vaša organizacija zahtijeva provjeru u dva koraka, pa vam uvijek mora ostati način da je dovršite: aplikacija za autentifikaciju ili pristupni ključ.',
  'security.passkeys.last_unlocks':
    'Ako vaše šifrirane podatke otvara upravo ovaj ključ, prestat će se otvarati na uređajima na kojima već nisu otvoreni.',
  'security.passkeys.remove_last_confirm':
    'Više se nećete moći prijaviti s {name}. To je vaš posljednji pristupni ključ i ne koristite aplikaciju za autentifikaciju, pa će se provjera u dva koraka isključiti, a za otvaranje računa opet će biti dovoljna samo lozinka.',
  'security.mfa.passkeys_off_hint':
    'Za isključivanje uklonite svoje pristupne ključeve u nastavku. Bez njih će za otvaranje računa opet biti dovoljna samo lozinka.',
  'security.mfa.disable_app_title': 'Ukloniti aplikaciju za autentifikaciju?',
  'security.mfa.disable_warning_passkeys':
    'Kodovi za oporavak prestat će vrijediti. Provjera u dva koraka ostaje uključena s vašim pristupnim ključevima. Za radnje koje traže potvrdu da ste to vi, poput brisanja računa, trebat će vam ključ koji traži PIN, otisak prsta ili lice.',
  'security.password.title': 'Lozinka',
  'security.password.warning': 'Promjena vas odjavljuje posvuda, uključujući ovdje.',
  'security.password.current': 'Trenutačna lozinka',
  'security.password.new': 'Nova lozinka',
  'security.password.requirements': 'Zahtjevi za novu lozinku:',
  'security.password.req_length': {
    one: 'Najmanje {count} znak',
    few: 'Najmanje {count} znaka',
    other: 'Najmanje {count} znakova',
  },
  'security.password.req_complexity': 'Slova i barem jedna znamenka',
  'security.password.req_different': 'Različita od trenutačne lozinke',
  'security.password.req_met': 'Ispunjeno',
  'security.password.req_pending': 'Još ne',
  'security.password.submit': 'Promijeni lozinku',
  'security.password.done': 'Lozinka promijenjena. Sve sesije su zatvorene, uključujući ovu.',
  'security.password.signin_again': 'Prijavite se ponovno',
  'security.mfa.title': 'Provjera u dva koraka',
  'security.mfa.off': 'Nije postavljena. Sama lozinka otvara račun.',
  'security.mfa.required':
    'Ova radnja zahtijeva potvrdu u dva koraka. Postavite je u nastavku, a zatim se ponovno prijavite.',
  'security.mfa.on': 'Uključena. Pri prijavi se traži kôd.',
  'security.mfa.on_passkeys':
    'Uključena s vašim pristupnim ključevima. Možete postaviti i aplikaciju za autentifikaciju.',
  'security.mfa.enable': 'Postavi',
  'security.mfa.scan': 'Skenirajte ovo aplikacijom za autentifikaciju.',
  'security.mfa.qr_alt': 'QR kôd za postavljanje provjere u dva koraka',
  'security.mfa.manual': 'Ili ručno unesite ovaj ključ:',
  'security.mfa.code': 'Kôd iz aplikacije',
  'security.mfa.confirm': 'Uključi',
  'security.mfa.disable': 'Isključi',
  'security.mfa.disable_hint': 'Za isključivanje unesite trenutačni kôd ili svoju lozinku.',
  'security.mfa.code_or_password': 'Kôd iz aplikacije',
  'security.mfa.new_codes': 'Novi kodovi za oporavak',
  'security.mfa.reautenticar':
    'Provjeru u dva koraka moguće je uključiti ili izraditi nove kodove za oporavak samo nedugo nakon prijave. Prijavite se ponovno i pokušajte još jednom.',
  'security.codes.title': 'Kodovi za oporavak',
  'security.codes.once': 'Prikazuju se jednom. Spremite ih na sigurno: svaki radi samo jednom.',
  'security.codes.saved': 'Spremio sam ih',
  'security.codes.regenerate_confirm':
    'Vaši trenutačni kodovi za oporavak odmah prestaju vrijediti, uključujući one koje ste ispisali ili spremili.',
  'security.codes.replaced':
    'Zamjenjuju vaše dosadašnje kodove za oporavak: prethodni više ne vrijede, uključujući one koje ste ispisali ili spremili.',
  'security.mfa.step.need': 'Prije nego što počnete',
  'security.mfa.step.need.heading': 'Što vam treba',
  'security.mfa.step.need.desc':
    'Aplikacija za autentifikaciju na mobitelu. Svakih 30 sekundi prikazuje novi šesteroznamenkasti kôd.',
  'security.mfa.step.need.apps_title': 'Odgovara bilo koja aplikacija za autentifikaciju',
  'security.mfa.step.need.apps':
    'Na primjer: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ako je nemate, instalirajte je prije nastavka.',
  'security.mfa.step.need.next': 'Započni',
  'security.mfa.step.scan': 'Skeniraj',
  'security.mfa.step.scan.heading': 'Dodajte račun u aplikaciju',
  'security.mfa.key_label': 'Ključ za postavljanje',
  'security.mfa.step.code': 'Kôd',
  'security.mfa.step.code.heading': 'Upišite kôd iz aplikacije',
  'security.mfa.step.code.desc':
    'Tako se prije uključivanja provjerava da se aplikacija i račun slažu.',
  'security.mfa.code.hint': 'Šest znamenki. Ako se promijeni dok pišete, upotrijebite novi.',
  'security.mfa.step.codes.heading': 'Spremite kodove za oporavak',
  'security.codes.copy': 'Kopiraj sve',
  'security.codes.copied': 'Kodovi su kopirani.',
  'security.codes.copy_failed': 'Kopiranje nije uspjelo. Označite kodove i kopirajte ih ručno.',
  'security.codes.download': 'Preuzmi .txt',
  'security.codes.file_title': 'Sytue kodovi za oporavak',
  'security.codes.file_account': 'Račun: {account}',
  'security.codes.file_date': 'Stvoreno: {date}',
  'security.codes.file_note':
    'Svaki kôd vrijedi jednom. Čuvajte ovu datoteku na sigurnom, odvojeno od mobitela.',
  'security.mfa.step.done': 'Gotovo',
  'security.mfa.step.done.heading': 'Provjera u dva koraka je uključena',
  'security.mfa.step.done.desc': 'Pri sljedećoj prijavi tražit će se kôd iz aplikacije.',
  'security.mfa.passkey_tip.title': 'Dodajte i pristupni ključ',
  'security.mfa.passkey_tip':
    'Pristupnim ključem prijavljujete se otiskom prsta, licem ili zaključavanjem zaslona, bez upisivanja kodova.',
  'security.mfa.passkey_tip.action': 'Dodaj pristupni ključ',
  'security.mfa.close': 'Zatvori',
  'security.mfa.disable_title': 'Isključiti provjeru u dva koraka?',
  'security.mfa.disable_warning': 'Za otvaranje računa opet će biti dovoljna samo lozinka.',
  'common.cancel': 'Odustani',
  'profile.given_name': 'Ime',
  'profile.family_name': 'Prezime',
  'profile.job_title': 'Radno mjesto',
  'profile.department': 'Odjel',
  'profile.location': 'Lokacija',
  'profile.locale': 'Jezik',
  'profile.locale.hint': 'Koristi se u cijelom Sytueu i u porukama koje vam šaljemo.',
  'security.passkeys.title': 'Pristupni ključevi',
  'security.passkeys.remove': 'Ukloni',
  'security.passkeys.remove_named': 'Ukloni {name}',
  'security.passkeys.remove_confirm': 'Više se nećete moći prijaviti s {name}.',
  'security.passkeys.unnamed': 'Ključ bez naziva',
  'app_passwords.title': 'Lozinke aplikacija',
  'app_passwords.hint':
    'Za aplikacije e-pošte koje traže lozinku. Svaka radi samostalno i može se opozvati bez diranja ostalih.',
  'app_passwords.label': 'Čemu služi',
  'app_passwords.label.hint': 'Na primjer: pošta na prijenosniku, telefon.',
  'app_passwords.create': 'Stvori lozinku',
  'app_passwords.revoke': 'Opozovi',
  'app_passwords.revoke_named': 'Opozovi {label}',
  'app_passwords.revoke_confirm':
    'Aplikacije koje koriste {label} više se neće moći prijaviti. To se ne može poništiti.',
  'app_passwords.empty': 'Još nema lozinki aplikacija.',
  'app_passwords.failed': 'Lozinke aplikacija nije bilo moguće učitati.',
  'app_passwords.unnamed': 'Bez naziva',
  'app_passwords.once':
    'Prikazuje se jednom. Odmah je kopirajte u aplikaciju: više se ne može vidjeti.',
  'app_passwords.saved': 'Kopirao sam je',
  'app_passwords.never_used': 'Nikad korištena',
  'app_passwords.last_used': 'Zadnje korištena {date}',
  'app_passwords.reautenticar':
    'Lozinku aplikacije moguće je stvoriti samo unutar pet minuta od prijave. Prijavite se ponovno i pokušajte još jednom.',
  'profile.apple': 'Postavite Mail i Kalendar na Apple uređajima',
  'profile.apple.hint': 'Preuzima konfiguracijski profil za iPhone, iPad i Mac.',
  'security.passkeys.hint':
    'Prijavite se otiskom prsta, licem ili sigurnosnim ključem, bez upisivanja lozinke.',
  'security.passkeys.add': 'Dodaj pristupni ključ',
  'security.passkeys.adding': 'Čekanje vašeg uređaja…',
  'security.passkeys.name': 'Dajte mu naziv',
  'security.passkeys.name.hint': 'Na primjer: ovaj prijenosnik, USB ključ.',
  'security.passkeys.duplicada': 'Taj je ključ već registriran na ovom računu.',
  'security.passkeys.no_soportado': 'Ovaj preglednik ne podržava pristupne ključeve.',
  'security.passkeys.error': 'Pristupni ključ nije bilo moguće dodati. Pokušajte ponovno.',
  'security.passkeys.reautenticar':
    'Pristupni ključ moguće je dodati ili ukloniti samo unutar pet minuta od prijave. Prijavite se ponovno i pokušajte još jednom.',
  'security.passkeys.sin_prf':
    'Pristupni ključ je dodan. Služi za prijavu, ali ne može otvoriti vaše šifrirane podatke: ovaj autentifikator ili ovaj preglednik to ne podržava. Dodajte drugi; ključ ovog uređaja obično odgovara.',
  'security.passkeys.codes':
    'Uz prvi pristupni ključ dobivate kodove za oporavak. Ako izgubite pristupne ključeve, upišite jedan od njih kada vas Sytue ID zatraži da potvrdite svoj identitet. Ne otključavaju vaše šifrirane podatke.',
  'security.passkeys.codes.continue': 'Nastavi',
  'plan.title': 'Plan i prostor za pohranu',
  'plan.loading': 'Učitavanje vašeg plana…',
  'plan.free': 'Besplatni plan',
  'plan.pro': 'Plan Pro · 200 GB',
  'plan.enterprise': 'Plan Enterprise · 1 TB · Premium podrška',
  'plan.storage': 'Iskorišten prostor',
  'plan.externalNote': 'Povezana pohrana povećava vaš kapacitet u Sytueu.',
  'plan.externalCapacity': 'Povezana pohrana dodaje {capacity}.',
  'plan.externalUnknown': 'Pružatelj ne navodi kapacitet pohrane.',
  'plan.baseUsage': 'Sytue: {used} od {total}',
  'plan.paidUntil': 'Plaćeno do',
  'plan.upgrade': 'Više prostora',
  'plan.upgrade.hint':
    '200 GB za 5 €/Korisnik/Mjesec (Pro) ili 1 TB s Premium podrškom za 25 €/Korisnik/Mjesec (Enterprise) za vašu poštu, datoteke, fotografije i dokumente. Otkažite kad god želite.',
  'plan.upgrade.soon': 'Plaćeni planovi stižu uskoro; još se ne mogu kupiti.',
  'plan.unavailable': 'Plaćanja još nisu dostupna na ovoj instalaciji.',
  'plan.error': 'Vaš plan nije bilo moguće učitati. Pokušajte ponovno za koji trenutak.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Prijava i oporavak',
  'recovery.hint':
    'Možete se prijaviti svojim @korisničkim imenom, adresom u Sytueu, brojem mobitela ili e-poštom za oporavak, uvijek istom lozinkom. Na e-poštu za oporavak stiže i poveznica za ponovno postavljanje lozinke.',
  'recovery.phone': 'Broj mobitela',
  'recovery.phone.hint': 'Potvrđen SMS-om pri stvaranju računa.',
  'recovery.email': 'E-pošta za oporavak',
  'recovery.new': 'Nova e-pošta za oporavak',
  'recovery.send': 'Pošalji poveznicu za potvrdu',
  'recovery.sent': 'Poveznica je poslana. Otvorite je s te adrese kako biste je potvrdili.',
  'recovery.remove': 'Ukloni',
  'recovery.removed': 'E-pošta za oporavak je uklonjena.',
  'recovery.invalid': 'Ta se adresa ne može upotrijebiti: mora biti valjana i izvan Sytuea.',
  'recovery.wrong_password': 'Lozinka nije točna.',
  'recovery.failed': 'Spremanje nije uspjelo. Pokušajte ponovno za trenutak.',
  'recovery.password.hint':
    'Za svaku promjenu na ovoj kartici potrebna je vaša trenutačna lozinka.',
  'recovery.username.new': 'Novo korisničko ime',
  'recovery.username.hint':
    'Ono koje napuštate ostaje rezervirano za vas 30 dana, a mijenjati ga možete jednom u 30 dana.',
  'recovery.username.change': 'Promijeni korisničko ime',
  'recovery.username.changed': 'Korisničko ime je promijenjeno.',
  'recovery.username.invalid':
    'To korisničko ime nije valjano: koristite od 3 do 64 slova, brojke, točke ili crtice.',
  'recovery.username.taken': 'To korisničko ime nije dostupno.',
  'recovery.username.recent': 'Korisničko ime promijenili ste prije manje od 30 dana.',
  'recovery.username.is_address':
    'Korisničko ime je vaša Sytue adresa, a njezin se sandučić nije mogao premjestiti pa se ništa nije promijenilo.',
  'recovery.username.address_hint':
    'Korisničko ime je vaša Sytue adresa: promjenom imena mijenjate adresu. Pošta na staru adresu i dalje vam stiže i nitko drugi je ne može preuzeti. Može se mijenjati jednom u 30 dana.',
  'recovery.username.address_changed':
    'Vaša je adresa sada {address}. Pošta poslana na staru i dalje vam stiže.',
  'recovery.phone.none': 'Još nemate broj mobitela: dodajte ga da biste se prijavljivali i njime.',
  'recovery.phone.new': 'Novi broj mobitela',
  'recovery.phone.format': 'S pozivnim brojem države, na primjer +385 91 000 0000.',
  'recovery.phone.send': 'Pošalji kôd',
  'recovery.phone.sent': 'Poslali smo kôd SMS-om na {phone}.',
  'recovery.phone.code': 'Kôd',
  'recovery.phone.confirm': 'Potvrdi',
  'recovery.phone.changed': 'Broj mobitela je spremljen.',
  'recovery.phone.invalid': 'Taj broj nije valjan: napišite ga s pozivnim brojem države.',
  'recovery.phone.same': 'To je već vaš broj mobitela.',
  'recovery.phone.wait': 'Pričekajte minutu prije nego što zatražite novi kôd.',
  'recovery.phone.limit': 'Zatraženo je previše kodova. Pokušajte kasnije.',
  'recovery.phone.code_wrong': 'Kôd nije točan.',
  'recovery.phone.code_expired': 'Kôd je istekao. Zatražite novi.',
  'recovery.phone.has_account': 'Taj broj mobitela već pripada drugom računu.',
  'recovery.phone.unavailable': 'SMS se trenutačno ne može poslati. Pokušajte kasnije.',
  'delete.title': 'Izbriši moj račun',
  'delete.hint':
    'Brišu se vaši podaci za prijavu i sve što pripada samo vama; ono što pripada vašoj organizaciji ostaje u njoj. Račun se može vratiti 30 dana.',
  'delete.link': 'Pogledajte što se briše i nastavite',
  'common.copy': 'Kopiraj',
  'common.save': 'Spremi',
  'common.copied': 'Kopirano.',
  'common.copy_failed': 'Kopiranje nije uspjelo. Označite tekst i kopirajte ga ručno.',
  'security.passkeys.added_on': 'Dodano {date}',
  'security.passkeys.last_used': 'Zadnja upotreba {time}',
  'security.passkeys.never_used': 'Još nije korišteno',
  'security.passkeys.rename': 'Preimenuj',
  'security.passkeys.rename_named': 'Preimenuj {name}',
  'security.passkeys.rename_label': 'Novi naziv',
  'security.passkeys.rename_failed': 'Naziv nije moguće promijeniti. Pokušajte ponovno.',
  'security.codes.print': 'Ispiši',
  'security.password.suggest': 'Predloži jaku lozinku',
  'security.password.suggested':
    'Spremite je u aplikaciju za lozinke prije promjene: trebat će vam za prijavu.',
  'activity.title': 'Nedavna aktivnost',
  'activity.hint':
    'Prijave i sigurnosne promjene na vašem računu u posljednjih {days} dana, najnovije prve.',
  'activity.empty': 'Ništa u posljednjih {days} dana.',
  'activity.failed': 'Nedavnu aktivnost nije moguće učitati.',
  'activity.more': 'Prikaži sve',
  'activity.not_you': 'Ne prepoznajete nešto? Promijenite lozinku i zatvorite otvorene sesije.',
  'activity.change_password': 'Promijeni lozinku',
  'activity.see_sessions': 'Pogledaj otvorene sesije',
  'activity.kind.signin': 'Prijava',
  'activity.kind.signin_locked': 'Prijava blokirana nakon neuspjelih pokušaja',
  'activity.kind.password_changed': 'Lozinka promijenjena',
  'activity.kind.mfa_enabled': 'Provjera u dva koraka uključena',
  'activity.kind.mfa_disabled': 'Aplikacija za autentifikaciju uklonjena',
  'activity.kind.recovery_codes': 'Novi kodovi za oporavak',
  'activity.kind.passkey_added': 'Pristupni ključ dodan',
  'activity.kind.passkey_removed': 'Pristupni ključ uklonjen',
  'activity.kind.passkey_renamed': 'Pristupni ključ preimenovan',
  'activity.kind.app_password_created': 'Lozinka aplikacije stvorena',
  'activity.kind.app_password_revoked': 'Lozinka aplikacije opozvana',
  'activity.kind.sessions_closed': 'Sesije zatvorene',
  'activity.kind.device_trusted': 'Uređaj označen kao pouzdan',
  'activity.kind.device_removed': 'Uređaj zaboravljen',
  'activity.kind.recovery_changed': 'Mogućnosti oporavka promijenjene',
  'activity.kind.username_changed': 'Korisničko ime promijenjeno',
  'activity.kind.other': 'Promjena računa',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'U redu: {ok} od {total}',
  'checkup.unknown': 'Nije bilo moguće provjeriti: {what}',
  'checkup.ok.recuperacion': 'Možete se vratiti u račun ako zaboravite lozinku',
  'checkup.ok.sesiones': 'Nema sesija na drugim uređajima',
  'checkup.ok.contrasenas_app': 'Nema lozinki aplikacija nekorištenih 90 dana',
  'checkup.ok.dispositivos': 'Nema pouzdanih uređaja neviđenih 90 dana',

  // --- Buscador del índice ---
  'search.label': 'Pronađi postavku',
  'search.empty': 'Nijedna postavka ne odgovara.',
  'search.results': 'Pronađene postavke: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Prikaži: {field}',
  'password.caps': 'Uključen je Caps Lock.',
  'password.unset':
    'Ovaj račun nema lozinku: prijavljujete se pristupnim ključem ili putem svoje organizacije.',
  'password.unknown':
    'Ne znamo je li lozinka promijenjena. Prije ponovnog pokušaja isprobajte prijavu s novom.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Nespremljene promjene',
  'profile.discard': 'Odbaci promjene',
  'profile.email.hint_plain': 'Promjena je zaseban postupak.',
  'verify.pending':
    'Ova adresa još nije potvrđena: otvorite poveznicu u e-poruci koju vam šaljemo.',
  'verify.send': 'Ponovno pošalji poveznicu',
  'verify.sent':
    'Poveznica je poslana. Otvorite je u tom sandučiću i ponovno učitajte ovu stranicu.',
  'verify.failed': 'Poveznicu nije bilo moguće poslati. Pokušajte kasnije.',
  'verify.unknown':
    'Ne znamo je li poveznica poslana. Pogledajte poštu prije nego što zatražite novu.',

  // --- Tarjeta de contacto ---
  'card.title': 'Vaša posjetnica',
  'card.hint':
    'Datoteka s vašim imenom, radnim mjestom i adresom e-pošte, koju možete dati kome želite.',
  'card.phone': 'Uključi moj broj mobitela: {phone}',
  'card.download': 'Preuzmi .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Kadrirajte fotografiju',
  'crop.hint':
    'Povucite fotografiju ili upotrijebite klizače, koji se pomiču i tipkama sa strelicama.',
  'crop.zoom': 'Povećanje',
  'crop.x': 'Vodoravni položaj',
  'crop.y': 'Okomiti položaj',
  'crop.use': 'Upotrijebi fotografiju',

  // --- Organizaciones ---
  'orgs.title': 'Vaše organizacije',
  'orgs.hint': 'Ulazak u organizaciju i izlazak iz nje rješava njezina administracija.',
  'orgs.in_use': 'U upotrebi',
  'orgs.not_active': 'Nije aktivna',
  'orgs.personal': 'Osobni račun',
  'orgs.switch': 'Prebaci',
  'orgs.switch_named': 'Prebaci na {org}',
  'orgs.switch_failed': 'Organizaciju nije bilo moguće promijeniti. Pokušajte ponovno.',
  'orgs.failed': 'Vaše organizacije nije bilo moguće učitati.',
  'orgs.empty': 'Ovaj račun ne pripada nijednoj organizaciji.',
  'orgs.role.owner': 'Vlasnik',
  'orgs.role.admin': 'Administrator',
  'orgs.role.member': 'Član',
  'orgs.role.billing': 'Naplata',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Pohrana',
  'storage.org_hint':
    'Ovaj prostor pripada cijeloj organizaciji i njime upravlja njezina administracija.',
  'storage.failed': 'Iskorišteni prostor nije bilo moguće učitati.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Pojedinosti',
  'sessions.close_rest': 'Zatvori ostale sesije',
  'sessions.close_rest_confirm':
    'Otvorene sesije: {total}. Zatvaraju se sve osim one koju sada koristite.',
  'sessions.close_rest_done': 'Gotovo: ostale su sesije zatvorene.',
  'sessions.close_rest_failed': 'Nisu zatvorene. Druge sesije koje su još otvorene: {count}',
  'sessions.maybe_this': 'Izgleda kao ovaj preglednik',
  'sessions.how': 'Prijava putem',
  'sessions.amr.org': 'Vaša organizacija',
  'sessions.expires': 'Istječe',
  'sessions.browser': 'Preglednik',
  'devices.first_seen': 'Prvi put viđeno',
  'devices.last_seen': 'Zadnji put viđeno',
  'devices.forget_old': 'Zaboravi neviđene 90 dana',
  'devices.forget_old_confirm':
    'Uređaji koji će biti zaboravljeni: {count}. Više neće biti pouzdani i ponovno će tražiti provjeru u dva koraka.',
  'devices.forget_old_kept': 'Ostaju jer nalikuju ovom pregledniku: {device}',
  'cleanup.working': 'U tijeku: {done} od {total}',
  'cleanup.done': 'Uklonjeno: {done}',
  'cleanup.partial': 'Uklonjeno: {done}. Preostalo: {left}.',
  'cleanup.wait': 'Previše zahtjeva zaredom: možete nastaviti za {seconds} s.',
  'cleanup.unknown': 'Odgovor nije stigao pa ne znamo je li provedeno.',
  'cleanup.check': 'Provjeri ponovno',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Opozovi nekorištene 90 dana',
  'app_passwords.revoke_old_confirm':
    'Lozinke koje će biti opozvane: {count}. Aplikacije koje ih koriste više se neće povezivati.',
  'connect.title': 'Podaci za povezivanje',
  'connect.hint': 'Ono što aplikacija traži uz tu lozinku. Oba poslužitelja pošte koriste SSL/TLS.',
  'connect.failed': 'Podatke za povezivanje nije bilo moguće učitati.',
  'connect.user': 'Vaša adresa (korisničko ime)',
  'connect.imap_host': 'Poslužitelj dolazne pošte (IMAP)',
  'connect.imap_port': 'Priključak dolazne pošte',
  'connect.smtp_host': 'Poslužitelj odlazne pošte (SMTP)',
  'connect.smtp_port': 'Priključak odlazne pošte',
  'connect.caldav': 'Kalendar (CalDAV)',
  'connect.carddav': 'Kontakti (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Preostali kodovi za oporavak: {count}',
  'security.codes.low': 'Zatražite nove prije nego što ostanete bez njih.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtriraj po vrsti',
  'activity.filter.all': 'Sve',
  'activity.new_ip': 'IP adresa koja prije nije viđena na ovom popisu',
  'activity.export_hint': 'Retci: {count}, s datumom, događajem i IP adresom.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Događaj',
  'activity.export': 'Preuzmi .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'To nisam ja',
  'notme.sessions':
    'Počnite ovdje: odjavljuje svakoga tko je ušao, a otvorena ostaje samo vaša sesija.',
  'notme.devices':
    'Označite one koje ne prepoznajete: pouzdani uređaj preskače provjeru u dva koraka.',
  'notme.apps':
    'Označite one koje ne prepoznajete: otvaraju vašu poštu bez provjere u dva koraka, a promjena lozinke ih ne opoziva.',
  'notme.second':
    'Provjerite je li provjera u dva koraka uključena i je li sve što ovdje vidite vaše.',
  'notme.elsewhere':
    'Uklanjanje i promjene obavljaju se u odgovarajućem odjeljku. Kad se vratite, nastavljate od ovog koraka.',
  'notme.password': 'Ostavite to za kraj: promjena zatvara sve sesije, uključujući ovu.',
  'notme.remove': 'Ukloni označeno',
};
