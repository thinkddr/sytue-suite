/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const ro: AppCatalog<typeof en> = {
  'app.title': 'Contul meu',
  'app.description': 'Contul meu — profilul, securitatea și accesele contului dumneavoastră Sytue.',
  'app.lead':
    'Profilul dumneavoastră, cum vă conectați și vă protejați contul și unde este deschis.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Verificare de securitate',
  'checkup.all_good': 'Totul este în regulă: contul dvs. este bine protejat.',
  'checkup.dos_pasos': 'Verificarea în doi pași este dezactivată: doar parola deschide contul.',
  'checkup.recuperacion':
    'Fără o cheie de acces sau un e-mail de recuperare din afara Sytue, o parolă uitată vă poate lăsa pe dinafară: o căsuță poștală Sytue nu se deschide fără să fiți autentificat. Adăugați una dintre ele; cu cheia de acces intrați fără parolă.',
  'checkup.sesiones': 'Sesiuni deschise pe alte dispozitive: {count}',
  'checkup.contrasenas_app': 'Parole de aplicație nefolosite de 90 de zile: {count}',
  'checkup.dispositivos': 'Dispozitive de încredere nevăzute de 90 de zile: {count}',
  'checkup.turn_on': 'Activați',
  'checkup.add': 'Adăugați',
  'checkup.review': 'Verificați',

  'profile.title': 'Profil',
  'profile.name': 'Nume afișat',
  'profile.name.hint': 'Cum apăreți în toată suita.',
  'profile.username': 'Nume de utilizator',
  'profile.username.hint':
    'Persoanele din alte organizații din Sytue One îl folosesc ca să vă găsească, să vă scrie sau să vă sune.',
  'profile.email': 'Adresă de e-mail',
  'profile.email.hint': 'Verificată. Schimbarea ei este un proces separat.',
  'profile.save': 'Salvează modificările',
  'profile.saving': 'Se salvează…',
  'profile.saved': 'Modificări salvate.',
  'profile.failed': 'Modificările nu au putut fi salvate. Încercați din nou.',
  'profile.avatarChange': 'Schimbă avatarul',
  'profile.avatarAdd': 'Adaugă un avatar',
  'profile.avatarPresets': 'Culori predefinite',
  'profile.avatarUpload': 'Încarcă o fotografie…',
  'profile.avatarRemove': 'Elimină avatarul',
  'photo.errorFormat': 'Format neacceptat. Folosiți JPEG, PNG, WebP sau GIF.',
  'photo.errorProcess': 'Imaginea nu a putut fi procesată.',
  'photo.errorTooLarge': 'Imaginea este prea mare chiar și după optimizare.',
  'photo.errorRead': 'Imaginea nu a putut fi citită.',
  'sessions.title': 'Sesiuni deschise',
  'sessions.current': 'Acest dispozitiv',
  'sessions.signed_in': 'Autentificat {time}',
  'sessions.close_one': 'Închide această sesiune',
  'sessions.close_named': 'Închide sesiunea de pe {device}',
  'sessions.close_one_confirm':
    '{device} va fi deconectat și va trebui să se autentifice din nou pentru a folosi contul dumneavoastră.',
  'sessions.close_others': 'Închide toate sesiunile',
  'sessions.close_others_note': 'Inclusiv aceasta: va trebui să vă autentificați din nou.',
  'sessions.close_all_confirm':
    'Vor fi închise toate sesiunile, inclusiv aceasta. Va trebui să vă autentificați din nou pe fiecare dispozitiv.',
  'sessions.empty': 'Nu sunt alte sesiuni deschise.',
  'sessions.failed': 'Sesiunile nu au putut fi încărcate.',
  'common.loading': 'Se încarcă…',
  'common.retry': 'Încearcă din nou',
  'devices.title': 'Dispozitive',
  'devices.current': 'Acest dispozitiv',
  'devices.trusted': 'De încredere',
  'devices.trust': 'Marchează ca de încredere',
  'devices.forget': 'Uită acest dispozitiv',
  'devices.forget_named': 'Uită {device}',
  'devices.forget_confirm':
    '{device} nu va mai fi recunoscut și își va pierde statutul de dispozitiv de încredere. O nouă autentificare de pe el va conta ca un dispozitiv nou.',
  'devices.empty': 'Niciun dispozitiv recunoscut încă.',
  'devices.failed': 'Dispozitivele nu au putut fi încărcate.',
  'signature.title': 'Semnătură salvată',
  'signature.help':
    'Semnătura pe care ați cerut CertiPDF să o țină minte când ați semnat de mână. Este stocată criptată în contul dumneavoastră.',
  'signature.empty':
    'Nu aveți nicio semnătură salvată. Când semnați de mână în CertiPDF, bifați «Ține minte semnătura mea».',
  'signature.failed': 'Semnătura salvată nu a putut fi încărcată.',
  'signature.preview': 'Semnătura dumneavoastră salvată',
  'signature.saved_on': 'Salvată pe {date}',
  'signature.delete': 'Șterge semnătura salvată',
  'signature.delete_confirm':
    'Semnătura dumneavoastră salvată va fi ștearsă. Documentele deja semnate o păstrează; data viitoare când semnați de mână va trebui s-o desenați din nou.',
  'security.title': 'Securitate',
  'security.failed': 'Ceva nu a mers bine. Încercați din nou.',
  'security.too_many': 'Prea multe încercări. Așteptați câteva minute și încercați din nou.',
  'security.password.not_valid':
    'Parola nouă nu îndeplinește cerințele. Verificați lista și încercați din nou.',
  'security.mfa.not_verified': 'Codul sau parola nu sunt corecte.',
  'security.mfa.already_on':
    'Aplicația de autentificare este deja activată. Dezactivați-o înainte de a o configura din nou.',
  'security.mfa.code_wrong':
    'Codul nu este corect. Verificați ora dispozitivului și încercați din nou.',
  'security.mfa.no_setup': 'Nu este nicio configurare în curs. Începeți din nou.',
  'security.mfa.not_on': 'Aplicația de autentificare nu este activată.',
  'security.session_expired':
    'Sesiunea dvs. s-a încheiat. Autentificați-vă din nou pentru a continua.',
  'security.passkeys.only_way_in':
    'Contul dvs. nu are parolă, așa că această cheie de acces este singura modalitate de a vă autentifica. Adăugați o altă cheie de acces înainte de a o elimina pe aceasta.',
  'security.mfa.required_by_org':
    'Organizația dvs. impune verificarea în doi pași, așa că trebuie să vă rămână mereu o modalitate de a o face: aplicația de autentificare sau o cheie de acces.',
  'security.passkeys.last_unlocks':
    'Dacă această cheie vă deschide datele criptate, ele nu se vor mai deschide pe dispozitivele unde nu sunt deja deschise.',
  'security.passkeys.remove_last_confirm':
    'Nu vă veți mai putea autentifica cu {name}. Este ultima dvs. cheie de acces și nu folosiți o aplicație de autentificare, așa că verificarea în doi pași va fi dezactivată, iar parola singură va deschide din nou contul.',
  'security.mfa.passkeys_off_hint':
    'Pentru a o dezactiva, eliminați mai jos cheile dvs. de acces. Fără niciuna, parola singură va deschide din nou contul.',
  'security.mfa.disable_app_title': 'Eliminați aplicația de autentificare?',
  'security.mfa.disable_warning_passkeys':
    'Codurile de recuperare nu vor mai fi valabile. Verificarea în doi pași rămâne activată cu cheile dvs. de acces. Pentru acțiunile care vă cer să confirmați că sunteți dvs., cum ar fi ștergerea contului, veți avea nevoie de o cheie care cere PIN, amprentă sau față.',
  'security.password.title': 'Parolă',
  'security.password.warning': 'Schimbarea ei vă deconectează de peste tot, inclusiv de aici.',
  'security.password.current': 'Parola curentă',
  'security.password.new': 'Parolă nouă',
  'security.password.requirements': 'Cerințe pentru parola nouă:',
  'security.password.req_length': {
    one: 'Cel puțin {count} caracter',
    few: 'Cel puțin {count} caractere',
    other: 'Cel puțin {count} de caractere',
  },
  'security.password.req_complexity': 'Litere și cel puțin o cifră',
  'security.password.req_different': 'Diferită de parola curentă',
  'security.password.req_met': 'Îndeplinit',
  'security.password.req_pending': 'Încă nu',
  'security.password.submit': 'Schimbă parola',
  'security.password.done':
    'Parola a fost schimbată. Toate sesiunile au fost închise, inclusiv aceasta.',
  'security.password.signin_again': 'Autentificați-vă din nou',
  'security.mfa.title': 'Verificare în doi pași',
  'security.mfa.off': 'Neconfigurată. Doar parola deschide contul.',
  'security.mfa.required':
    'Această acțiune necesită verificare în doi pași. Configurați-o mai jos, apoi autentificați-vă din nou.',
  'security.mfa.on': 'Activată. Vi se cere un cod la autentificare.',
  'security.mfa.on_passkeys':
    'Activată cu cheile dvs. de acces. Puteți configura și o aplicație de autentificare.',
  'security.mfa.enable': 'Configurează',
  'security.mfa.scan': 'Scanați acest cod cu aplicația de autentificare.',
  'security.mfa.qr_alt': 'Cod QR pentru configurarea verificării în doi pași',
  'security.mfa.manual': 'Sau introduceți această cheie manual:',
  'security.mfa.code': 'Cod din aplicație',
  'security.mfa.confirm': 'Activează',
  'security.mfa.disable': 'Dezactivează',
  'security.mfa.disable_hint': 'Pentru a o dezactiva, introduceți un cod curent sau parola.',
  'security.mfa.code_or_password': 'Cod din aplicație',
  'security.mfa.new_codes': 'Coduri de recuperare noi',
  'security.mfa.reautenticar':
    'Puteți activa verificarea în doi pași sau genera coduri de recuperare noi doar la scurt timp după autentificare. Autentificați-vă din nou și încercați încă o dată.',
  'security.codes.title': 'Coduri de recuperare',
  'security.codes.once':
    'Afișate o singură dată. Păstrați-le într-un loc sigur: fiecare funcționează o singură dată.',
  'security.codes.saved': 'Le-am salvat',
  'security.codes.regenerate_confirm':
    'Codurile de recuperare actuale nu vor mai funcționa imediat, inclusiv cele tipărite sau salvate.',
  'security.codes.replaced':
    'Înlocuiesc codurile de recuperare pe care le aveați deja: cele anterioare nu mai funcționează, inclusiv cele tipărite sau salvate.',
  'security.mfa.step.need': 'Înainte să începeți',
  'security.mfa.step.need.heading': 'De ce aveți nevoie',
  'security.mfa.step.need.desc':
    'O aplicație de autentificare pe telefon. Afișează un cod nou din șase cifre la fiecare 30 de secunde.',
  'security.mfa.step.need.apps_title': 'Merge orice aplicație de autentificare',
  'security.mfa.step.need.apps':
    'De exemplu: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Dacă nu aveți una, instalați-o înainte să continuați.',
  'security.mfa.step.need.next': 'Începe',
  'security.mfa.step.scan': 'Scanează',
  'security.mfa.step.scan.heading': 'Adaugă contul în aplicație',
  'security.mfa.key_label': 'Cheie de configurare',
  'security.mfa.step.code': 'Cod',
  'security.mfa.step.code.heading': 'Scrie codul din aplicație',
  'security.mfa.step.code.desc':
    'Astfel se verifică, înainte de activare, că aplicația și contul se potrivesc.',
  'security.mfa.code.hint': 'Șase cifre. Dacă se schimbă cât scrieți, folosiți-l pe cel nou.',
  'security.mfa.step.codes.heading': 'Salvează codurile de recuperare',
  'security.codes.copy': 'Copiază tot',
  'security.codes.copied': 'Coduri copiate.',
  'security.codes.copy_failed': 'Copierea nu a reușit. Selectați codurile și copiați-le manual.',
  'security.codes.download': 'Descarcă .txt',
  'security.codes.file_title': 'Coduri de recuperare Sytue',
  'security.codes.file_account': 'Cont: {account}',
  'security.codes.file_date': 'Create: {date}',
  'security.codes.file_note':
    'Fiecare cod funcționează o singură dată. Păstrați fișierul într-un loc sigur, departe de telefon.',
  'security.mfa.step.done': 'Gata',
  'security.mfa.step.done.heading': 'Verificarea în doi pași este activată',
  'security.mfa.step.done.desc':
    'Data viitoare când vă conectați, vi se va cere un cod din aplicație.',
  'security.mfa.passkey_tip.title': 'Adaugă și o cheie de acces',
  'security.mfa.passkey_tip':
    'Cu o cheie de acces vă conectați cu amprenta, fața sau blocarea ecranului, fără să scrieți coduri.',
  'security.mfa.passkey_tip.action': 'Adaugă o cheie de acces',
  'security.mfa.close': 'Închide',
  'security.mfa.disable_title': 'Dezactivați verificarea în doi pași?',
  'security.mfa.disable_warning': 'Parola singură va deschide din nou contul.',
  'common.cancel': 'Anulează',
  'profile.given_name': 'Prenume',
  'profile.family_name': 'Nume de familie',
  'profile.job_title': 'Funcție',
  'profile.department': 'Departament',
  'profile.location': 'Locație',
  'profile.locale': 'Limbă',
  'profile.locale.hint': 'Folosită în tot Sytue și în mesajele pe care vi le trimitem.',
  'security.passkeys.title': 'Chei de acces',
  'security.passkeys.remove': 'Elimină',
  'security.passkeys.remove_named': 'Elimină {name}',
  'security.passkeys.remove_confirm': 'Nu vă veți mai putea autentifica cu {name}.',
  'security.passkeys.unnamed': 'Cheie fără nume',
  'app_passwords.title': 'Parole de aplicație',
  'app_passwords.hint':
    'Pentru aplicații de e-mail care cer o parolă. Fiecare funcționează independent și poate fi revocată fără a le atinge pe celelalte.',
  'app_passwords.label': 'Pentru ce este',
  'app_passwords.label.hint': 'De exemplu: e-mail laptop, telefon.',
  'app_passwords.create': 'Creează parola',
  'app_passwords.revoke': 'Revocă',
  'app_passwords.revoke_named': 'Revocă {label}',
  'app_passwords.revoke_confirm':
    'Aplicațiile care folosesc {label} nu se vor mai putea autentifica. Acțiunea nu poate fi anulată.',
  'app_passwords.empty': 'Nicio parolă de aplicație încă.',
  'app_passwords.failed': 'Parolele de aplicație nu au putut fi încărcate.',
  'app_passwords.unnamed': 'Fără nume',
  'app_passwords.once':
    'Afișată o singură dată. Copiați-o acum în aplicație: nu mai poate fi văzută.',
  'app_passwords.saved': 'Am copiat-o',
  'app_passwords.never_used': 'Niciodată folosită',
  'app_passwords.last_used': 'Ultima utilizare {date}',
  'app_passwords.reautenticar':
    'Puteți crea o parolă de aplicație doar în cele cinci minute de după autentificare. Autentificați-vă din nou și încercați încă o dată.',
  'profile.apple': 'Configurați Mail și Calendar pe dispozitive Apple',
  'profile.apple.hint': 'Descarcă un profil de configurare pentru iPhone, iPad și Mac.',
  'security.passkeys.hint':
    'Autentificați-vă cu amprenta, chipul sau o cheie de securitate, fără a tasta o parolă.',
  'security.passkeys.add': 'Adaugă o cheie de acces',
  'security.passkeys.adding': 'Se așteaptă dispozitivul dvs.…',
  'security.passkeys.name': 'Dați-i un nume',
  'security.passkeys.name.hint': 'De exemplu: acest laptop, cheie USB.',
  'security.passkeys.duplicada': 'Această cheie este deja înregistrată pe acest cont.',
  'security.passkeys.no_soportado': 'Acest browser nu acceptă chei de acces.',
  'security.passkeys.error': 'Cheia de acces nu a putut fi adăugată. Încercați din nou.',
  'security.passkeys.reautenticar':
    'Puteți adăuga sau elimina o cheie de acces doar în cele cinci minute de după autentificare. Autentificați-vă din nou și încercați încă o dată.',
  'security.passkeys.sin_prf':
    'Cheia de acces a fost adăugată. Merge pentru autentificare, dar nu vă poate deschide datele criptate: acest autentificator sau acest browser nu permite asta. Adăugați alta; cea a acestui dispozitiv merge de obicei.',
  'security.passkeys.codes':
    'Prima dumneavoastră cheie de acces vine cu coduri de recuperare. Dacă vă pierdeți cheile de acces, introduceți unul dintre ele când Sytue ID vă cere să confirmați că sunteți dumneavoastră. Nu vă deblochează datele criptate.',
  'security.passkeys.codes.continue': 'Continuă',
  'plan.title': 'Plan și stocare',
  'plan.loading': 'Se încarcă planul dvs.…',
  'plan.free': 'Plan gratuit',
  'plan.pro': 'Plan Pro · 200 GB',
  'plan.enterprise': 'Plan Enterprise · 1 TB · Asistență Premium',
  'plan.storage': 'Spațiu folosit',
  'plan.externalNote': 'Stocarea conectată vă mărește capacitatea în Sytue.',
  'plan.externalCapacity': 'Stocarea conectată adaugă {capacity}.',
  'plan.externalUnknown': 'Furnizorul nu raportează capacitatea de stocare.',
  'plan.baseUsage': 'Sytue: {used} din {total}',
  'plan.paidUntil': 'Plătit până la',
  'plan.upgrade': 'Obțineți mai mult spațiu',
  'plan.upgrade.hint':
    '200 GB pentru 5 €/Utilizator/Lună (Pro) sau 1 TB cu Asistență Premium pentru 25 €/Utilizator/Lună (Enterprise), pentru e-mail, fișiere, fotografii și documente. Anulați oricând doriți.',
  'plan.upgrade.soon': 'Planurile plătite vin în curând; nu pot fi cumpărate încă.',
  'plan.unavailable': 'Plățile nu sunt încă disponibile pe această instalare.',
  'plan.error': 'Nu am putut încărca planul dvs. Încercați din nou peste puțin timp.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Autentificare și recuperare',
  'recovery.hint':
    'Vă puteți autentifica cu @numele de utilizator, adresa Sytue, numărul de mobil sau e-mailul de recuperare, mereu cu aceeași parolă. Pe e-mailul de recuperare primiți și linkul pentru resetarea ei.',
  'recovery.phone': 'Număr de mobil',
  'recovery.phone.hint': 'Verificat prin SMS la crearea contului.',
  'recovery.email': 'E-mail de recuperare',
  'recovery.new': 'E-mail de recuperare nou',
  'recovery.send': 'Trimite linkul de confirmare',
  'recovery.sent': 'Linkul a fost trimis. Deschideți-l din acea adresă pentru a o confirma.',
  'recovery.remove': 'Elimină',
  'recovery.removed': 'E-mailul de recuperare a fost eliminat.',
  'recovery.invalid':
    'Această adresă nu poate fi folosită: trebuie să fie validă și din afara Sytue.',
  'recovery.wrong_password': 'Parola nu este corectă.',
  'recovery.failed': 'Nu s-a putut salva. Încercați din nou peste câteva momente.',
  'recovery.password.hint':
    'Pentru orice modificare pe acest card este nevoie de parola dumneavoastră actuală.',
  'recovery.username.new': 'Nume de utilizator nou',
  'recovery.username.hint':
    'Cel pe care îl lăsați rămâne rezervat pentru dumneavoastră 30 de zile și îl puteți schimba o dată la 30 de zile.',
  'recovery.username.change': 'Schimbă numele de utilizator',
  'recovery.username.changed': 'Numele de utilizator a fost schimbat.',
  'recovery.username.invalid':
    'Acest nume de utilizator nu este valid: folosiți între 3 și 64 de litere, cifre, puncte sau cratime.',
  'recovery.username.taken': 'Acest nume de utilizator nu este disponibil.',
  'recovery.username.recent': 'V-ați schimbat numele de utilizator acum mai puțin de 30 de zile.',
  'recovery.username.is_address':
    'Numele dumneavoastră de utilizator este adresa dumneavoastră Sytue, iar căsuța ei poștală nu a putut fi mutată, așa că nu s-a schimbat nimic.',
  'recovery.username.address_hint':
    'Numele dumneavoastră de utilizator este adresa dumneavoastră Sytue: dacă îl schimbați, se schimbă adresa. Cea veche primește în continuare corespondența dumneavoastră și nimeni altcineva nu o poate lua. Îl puteți schimba o dată la 30 de zile.',
  'recovery.username.address_changed':
    'Adresa dumneavoastră este acum {address}. Ce se trimite la cea veche vă ajunge în continuare.',
  'recovery.phone.none':
    'Încă nu aveți un număr de mobil: adăugați unul ca să vă puteți conecta și cu el.',
  'recovery.phone.new': 'Număr de mobil nou',
  'recovery.phone.format': 'Cu prefixul țării, de exemplu +40 700 000 000.',
  'recovery.phone.send': 'Trimite codul',
  'recovery.phone.sent': 'V-am trimis un cod prin SMS la {phone}.',
  'recovery.phone.code': 'Cod',
  'recovery.phone.confirm': 'Confirmă',
  'recovery.phone.changed': 'Numărul de mobil a fost salvat.',
  'recovery.phone.invalid': 'Acest număr nu este valid: scrieți-l cu prefixul țării.',
  'recovery.phone.same': 'Acesta este deja numărul dumneavoastră de mobil.',
  'recovery.phone.wait': 'Așteptați un minut înainte să cereți alt cod.',
  'recovery.phone.limit': 'Au fost cerute prea multe coduri. Încercați mai târziu.',
  'recovery.phone.code_wrong': 'Codul nu este corect.',
  'recovery.phone.code_expired': 'Codul a expirat. Cereți altul.',
  'recovery.phone.has_account': 'Acest număr de mobil aparține deja altui cont.',
  'recovery.phone.unavailable': 'Momentan nu se pot trimite SMS-uri. Încercați mai târziu.',
  'delete.title': 'Șterge contul meu',
  'delete.hint':
    'Se șterg datele dvs. de autentificare și tot ce vă aparține doar dvs.; ce aparține organizației dvs. rămâne acolo. Timp de 30 de zile contul poate fi recuperat.',
  'delete.link': 'Vedeți ce se șterge și continuați',
  'common.copy': 'Copiază',
  'common.save': 'Salvează',
  'common.copied': 'Copiat.',
  'common.copy_failed': 'Nu s-a putut copia. Selectați textul și copiați-l manual.',
  'security.passkeys.added_on': 'Adăugată pe {date}',
  'security.passkeys.last_used': 'Ultima utilizare {time}',
  'security.passkeys.never_used': 'Neutilizată încă',
  'security.passkeys.rename': 'Redenumește',
  'security.passkeys.rename_named': 'Redenumește {name}',
  'security.passkeys.rename_label': 'Nume nou',
  'security.passkeys.rename_failed': 'Numele nu a putut fi schimbat. Încercați din nou.',
  'security.codes.print': 'Tipărește',
  'security.password.suggest': 'Sugerează o parolă puternică',
  'security.password.suggested':
    'Salvați-o în managerul de parole înainte să o schimbați: vă va trebui la conectare.',
  'activity.title': 'Activitate recentă',
  'activity.hint':
    'Conectările și modificările de securitate ale contului din ultimele {days} zile, cele mai noi primele.',
  'activity.empty': 'Nimic în ultimele {days} zile.',
  'activity.failed': 'Activitatea recentă nu a putut fi încărcată.',
  'activity.more': 'Arată tot',
  'activity.not_you': 'Nu recunoașteți ceva? Schimbați parola și închideți sesiunile deschise.',
  'activity.change_password': 'Schimbă parola',
  'activity.see_sessions': 'Vezi sesiunile deschise',
  'activity.kind.signin': 'Conectare',
  'activity.kind.signin_locked': 'Conectare blocată după încercări eșuate',
  'activity.kind.password_changed': 'Parolă schimbată',
  'activity.kind.mfa_enabled': 'Verificarea în doi pași a fost activată',
  'activity.kind.mfa_disabled': 'Aplicația de autentificare a fost eliminată',
  'activity.kind.recovery_codes': 'Coduri noi de recuperare',
  'activity.kind.passkey_added': 'Cheie de acces adăugată',
  'activity.kind.passkey_removed': 'Cheie de acces eliminată',
  'activity.kind.passkey_renamed': 'Cheie de acces redenumită',
  'activity.kind.app_password_created': 'Parolă de aplicație creată',
  'activity.kind.app_password_revoked': 'Parolă de aplicație revocată',
  'activity.kind.sessions_closed': 'Sesiuni închise',
  'activity.kind.device_trusted': 'Dispozitiv marcat ca de încredere',
  'activity.kind.device_removed': 'Dispozitiv uitat',
  'activity.kind.recovery_changed': 'Opțiuni de recuperare modificate',
  'activity.kind.username_changed': 'Nume de utilizator schimbat',
  'activity.kind.other': 'Modificare a contului',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'În regulă: {ok} din {total}',
  'checkup.unknown': 'Nu s-a putut verifica: {what}',
  'checkup.ok.recuperacion': 'Puteți intra din nou dacă uitați parola',
  'checkup.ok.sesiones': 'Nicio sesiune pe alte dispozitive',
  'checkup.ok.contrasenas_app': 'Nicio parolă de aplicație nefolosită de 90 de zile',
  'checkup.ok.dispositivos': 'Niciun dispozitiv de încredere nevăzut de 90 de zile',

  // --- Buscador del índice ---
  'search.label': 'Căutați o setare',
  'search.empty': 'Nicio setare nu corespunde.',
  'search.results': 'Setări găsite: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Afișează: {field}',
  'password.caps': 'Tasta Caps Lock este activată.',
  'password.unset':
    'Acest cont nu are parolă: vă autentificați cu o cheie de acces sau prin organizația dvs.',
  'password.unknown':
    'Nu știm dacă parola a fost schimbată. Încercați să vă autentificați cu cea nouă înainte de a repeta.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Modificări nesalvate',
  'profile.discard': 'Renunță la modificări',
  'profile.email.hint_plain': 'Schimbarea ei este un proces separat.',
  'verify.pending':
    'Această adresă nu este încă verificată: deschideți linkul din e-mailul pe care vi-l trimitem.',
  'verify.send': 'Trimite din nou linkul',
  'verify.sent':
    'Linkul a fost trimis. Deschideți-l din acea căsuță poștală și reîncărcați această pagină.',
  'verify.failed': 'Linkul nu a putut fi trimis. Încercați mai târziu.',
  'verify.unknown':
    'Nu știm dacă linkul a fost trimis. Verificați e-mailul înainte de a cere altul.',

  // --- Tarjeta de contacto ---
  'card.title': 'Cartea dvs. de vizită',
  'card.hint': 'Un fișier cu numele, funcția și adresa dvs. de e-mail, de dat cui doriți.',
  'card.phone': 'Include numărul meu de mobil: {phone}',
  'card.download': 'Descarcă .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Încadrați fotografia',
  'crop.hint': 'Trageți fotografia sau folosiți glisoarele, care se mișcă și cu tastele săgeată.',
  'crop.zoom': 'Mărire',
  'crop.x': 'Poziție orizontală',
  'crop.y': 'Poziție verticală',
  'crop.use': 'Folosește fotografia',

  // --- Organizaciones ---
  'orgs.title': 'Organizațiile dvs.',
  'orgs.hint':
    'Intrarea într-o organizație și ieșirea din ea sunt gestionate de administrația acesteia.',
  'orgs.in_use': 'În uz',
  'orgs.not_active': 'Inactivă',
  'orgs.personal': 'Cont personal',
  'orgs.switch': 'Comută',
  'orgs.switch_named': 'Comută la {org}',
  'orgs.switch_failed': 'Organizația nu a putut fi schimbată. Încercați din nou.',
  'orgs.failed': 'Organizațiile dvs. nu au putut fi încărcate.',
  'orgs.empty': 'Acest cont nu aparține niciunei organizații.',
  'orgs.role.owner': 'Proprietar',
  'orgs.role.admin': 'Administrator',
  'orgs.role.member': 'Membru',
  'orgs.role.billing': 'Facturare',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Stocare',
  'storage.org_hint':
    'Acest spațiu este al întregii organizații și este gestionat de administrația ei.',
  'storage.failed': 'Spațiul folosit nu a putut fi încărcat.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Detalii',
  'sessions.close_rest': 'Închide celelalte sesiuni',
  'sessions.close_rest_confirm':
    'Sesiuni deschise: {total}. Se închid toate, în afară de cea pe care o folosiți acum.',
  'sessions.close_rest_done': 'Gata: celelalte sesiuni sunt închise.',
  'sessions.close_rest_failed': 'Nu au fost închise. Alte sesiuni încă deschise: {count}',
  'sessions.maybe_this': 'Pare a fi acest browser',
  'sessions.how': 'Autentificare cu',
  'sessions.amr.org': 'Organizația dvs.',
  'sessions.expires': 'Expiră',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'Văzut prima dată',
  'devices.last_seen': 'Văzut ultima dată',
  'devices.forget_old': 'Uită-le pe cele nevăzute de 90 de zile',
  'devices.forget_old_confirm':
    'Dispozitive care vor fi uitate: {count}. Nu vor mai fi de încredere și vor cere din nou verificarea în doi pași.',
  'devices.forget_old_kept': 'Rămân pentru că seamănă cu acest browser: {device}',
  'cleanup.working': 'În curs: {done} din {total}',
  'cleanup.done': 'Eliminate: {done}',
  'cleanup.partial': 'Eliminate: {done}. Rămase: {left}.',
  'cleanup.wait': 'Prea multe cereri la rând: puteți continua peste {seconds} s.',
  'cleanup.unknown': 'Nu a sosit niciun răspuns și nu știm dacă s-a efectuat.',
  'cleanup.check': 'Verifică din nou',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Revocă-le pe cele nefolosite de 90 de zile',
  'app_passwords.revoke_old_confirm':
    'Parole care vor fi revocate: {count}. Aplicațiile care le folosesc nu se vor mai conecta.',
  'connect.title': 'Date de conectare',
  'connect.hint':
    'Ce cere aplicația pe lângă acea parolă. Ambele servere de e-mail folosesc SSL/TLS.',
  'connect.failed': 'Datele de conectare nu au putut fi încărcate.',
  'connect.user': 'Adresa dumneavoastră (nume de utilizator)',
  'connect.imap_host': 'Server de intrare (IMAP)',
  'connect.imap_port': 'Port de intrare',
  'connect.smtp_host': 'Server de ieșire (SMTP)',
  'connect.smtp_port': 'Port de ieșire',
  'connect.caldav': 'Calendar (CalDAV)',
  'connect.carddav': 'Contacte (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Coduri de recuperare rămase: {count}',
  'security.codes.low': 'Cereți altele noi înainte să se termine.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrează după tip',
  'activity.filter.all': 'Tot',
  'activity.new_ip': 'Adresă IP nevăzută înainte în această listă',
  'activity.export_hint': 'Rânduri: {count}, cu data, evenimentul și adresa IP.',
  'activity.csv.date': 'Dată',
  'activity.csv.event': 'Eveniment',
  'activity.export': 'Descarcă .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Nu am fost eu',
  'notme.sessions':
    'Începeți aici: oricine a intrat este deconectat și rămâne deschisă doar sesiunea dvs.',
  'notme.devices':
    'Bifați-le pe cele pe care nu le recunoașteți: un dispozitiv de încredere sare peste verificarea în doi pași.',
  'notme.apps':
    'Bifați-le pe cele pe care nu le recunoașteți: vă deschid e-mailul fără verificarea în doi pași, iar schimbarea parolei nu le revocă.',
  'notme.second':
    'Verificați că verificarea în doi pași este activată și că tot ce apare aici vă aparține.',
  'notme.elsewhere':
    'Eliminarea sau modificarea se face în secțiunea respectivă. La întoarcere, continuați de la acest pas.',
  'notme.password': 'Lăsați-o la sfârșit: schimbarea ei închide toate sesiunile, inclusiv aceasta.',
  'notme.remove': 'Elimină elementele bifate',
};
