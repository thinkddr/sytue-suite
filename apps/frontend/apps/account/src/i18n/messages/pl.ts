/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const pl: AppCatalog<typeof en> = {
  'app.title': 'Moje konto',
  'app.description': 'Moje konto — profil, bezpieczeństwo i dostępy Twojego konta Sytue.',
  'app.lead': 'Twój profil, sposób logowania i ochrony konta oraz miejsca, w których jest otwarte.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Kontrola bezpieczeństwa',
  'checkup.all_good': 'Wszystko w porządku: Twoje konto jest dobrze chronione.',
  'checkup.dos_pasos': 'Weryfikacja dwuetapowa jest wyłączona: samo hasło otwiera konto.',
  'checkup.recuperacion':
    'Bez klucza dostępu ani e-maila do odzyskiwania konta spoza Sytue zapomniane hasło może cię zostawić za drzwiami: skrzynka w Sytue nie otworzy się bez zalogowania. Dodaj jedno z nich; kluczem dostępu logujesz się bez hasła.',
  'checkup.sesiones': 'Sesje otwarte na innych urządzeniach: {count}',
  'checkup.contrasenas_app': 'Hasła aplikacji nieużywane od 90 dni: {count}',
  'checkup.dispositivos': 'Zaufane urządzenia niewidziane od 90 dni: {count}',
  'checkup.turn_on': 'Włącz',
  'checkup.add': 'Dodaj',
  'checkup.review': 'Sprawdź',

  'profile.title': 'Profil',
  'profile.name': 'Wyświetlana nazwa',
  'profile.name.hint': 'Tak wyglądasz w całym pakiecie.',
  'profile.username': 'Nazwa użytkownika',
  'profile.username.hint':
    'Dzięki niej osoby z innych organizacji w Sytue One mogą Cię znaleźć, napisać do Ciebie lub zadzwonić.',
  'profile.email': 'Adres e-mail',
  'profile.email.hint': 'Zweryfikowany. Jego zmiana to osobny proces.',
  'profile.save': 'Zapisz zmiany',
  'profile.saving': 'Zapisywanie…',
  'profile.saved': 'Zmiany zapisane.',
  'profile.failed': 'Nie udało się zapisać zmian. Spróbuj ponownie.',
  'profile.avatarChange': 'Zmień awatar',
  'profile.avatarAdd': 'Dodaj awatar',
  'profile.avatarPresets': 'Domyślne kolory',
  'profile.avatarUpload': 'Prześlij zdjęcie…',
  'profile.avatarRemove': 'Usuń awatar',
  'photo.errorFormat': 'Nieobsługiwany format. Użyj JPEG, PNG, WebP lub GIF.',
  'photo.errorProcess': 'Nie udało się przetworzyć obrazu.',
  'photo.errorTooLarge': 'Obraz jest za duży nawet po optymalizacji.',
  'photo.errorRead': 'Nie udało się odczytać obrazu.',
  'sessions.title': 'Otwarte sesje',
  'sessions.current': 'To urządzenie',
  'sessions.signed_in': 'Zalogowano {time}',
  'sessions.close_one': 'Zamknij tę sesję',
  'sessions.close_named': 'Zamknij sesję na urządzeniu {device}',
  'sessions.close_one_confirm':
    '{device} zostanie wylogowane i będzie musiało zalogować się ponownie, aby korzystać z Twojego konta.',
  'sessions.close_others': 'Zamknij wszystkie sesje',
  'sessions.close_others_note': 'Wraz z tą: trzeba będzie zalogować się ponownie.',
  'sessions.close_all_confirm':
    'Zostaną zamknięte wszystkie sesje, także ta. Na każdym urządzeniu trzeba będzie zalogować się ponownie.',
  'sessions.empty': 'Nie ma innych otwartych sesji.',
  'sessions.failed': 'Nie udało się wczytać Twoich sesji.',
  'common.loading': 'Wczytywanie…',
  'common.retry': 'Spróbuj ponownie',
  'devices.title': 'Urządzenia',
  'devices.current': 'To urządzenie',
  'devices.trusted': 'Zaufane',
  'devices.trust': 'Oznacz jako zaufane',
  'devices.forget': 'Zapomnij to urządzenie',
  'devices.forget_named': 'Zapomnij {device}',
  'devices.forget_confirm':
    '{device} nie będzie już rozpoznawane i straci status zaufanego. Ponowne logowanie z niego będzie traktowane jak nowe urządzenie.',
  'devices.empty': 'Nie rozpoznano jeszcze żadnych urządzeń.',
  'devices.failed': 'Nie udało się wczytać Twoich urządzeń.',
  'signature.title': 'Zapisany podpis',
  'signature.help':
    'Podpis, który poprosiłeś CertiPDF o zapamiętanie przy podpisywaniu odręcznym. Jest przechowywany w postaci zaszyfrowanej na Twoim koncie.',
  'signature.empty':
    'Nie masz zapisanego podpisu. Podpisując odręcznie w CertiPDF, zaznacz «Zapamiętaj mój podpis».',
  'signature.failed': 'Nie udało się wczytać zapisanego podpisu.',
  'signature.preview': 'Twój zapisany podpis',
  'signature.saved_on': 'Zapisano {date}',
  'signature.delete': 'Usuń zapisany podpis',
  'signature.delete_confirm':
    'Twój zapisany podpis zostanie usunięty. Dokumenty już podpisane go zachowają; następnym razem przy podpisie odręcznym trzeba będzie narysować go od nowa.',
  'security.title': 'Bezpieczeństwo',
  'security.failed': 'Coś poszło nie tak. Spróbuj ponownie.',
  'security.too_many': 'Zbyt wiele prób. Odczekaj kilka minut i spróbuj ponownie.',
  'security.password.not_valid':
    'Nowe hasło nie spełnia wymagań. Sprawdź listę i spróbuj ponownie.',
  'security.mfa.not_verified': 'Kod lub hasło są nieprawidłowe.',
  'security.mfa.already_on':
    'Aplikacja uwierzytelniająca jest już włączona. Wyłącz ją, zanim skonfigurujesz ją ponownie.',
  'security.mfa.code_wrong':
    'Ten kod jest nieprawidłowy. Sprawdź zegar na urządzeniu i spróbuj ponownie.',
  'security.mfa.no_setup': 'Żadna konfiguracja nie jest w toku. Zacznij od nowa.',
  'security.mfa.not_on': 'Aplikacja uwierzytelniająca nie jest włączona.',
  'security.session_expired': 'Sesja wygasła. Zaloguj się ponownie, aby kontynuować.',
  'security.passkeys.only_way_in':
    'Twoje konto nie ma hasła, więc ten klucz dostępu to jedyny sposób logowania. Zanim go usuniesz, dodaj kolejny klucz dostępu.',
  'security.mfa.required_by_org':
    'Twoja organizacja wymaga weryfikacji dwuetapowej, więc zawsze musi zostać sposób, by ją przejść: aplikacja uwierzytelniająca albo klucz dostępu.',
  'security.passkeys.last_unlocks':
    'Jeśli to ten klucz otwiera Twoje zaszyfrowane dane, przestaną się one otwierać na urządzeniach, na których nie są już otwarte.',
  'security.passkeys.remove_last_confirm':
    'Nie będzie już można logować się za pomocą {name}. To Twój ostatni klucz dostępu i nie używasz aplikacji uwierzytelniającej, więc weryfikacja dwuetapowa zostanie wyłączona, a do otwarcia konta znów wystarczy samo hasło.',
  'security.mfa.passkeys_off_hint':
    'Aby ją wyłączyć, usuń poniżej swoje klucze dostępu. Bez żadnego do otwarcia konta znów wystarczy samo hasło.',
  'security.mfa.disable_app_title': 'Usunąć aplikację uwierzytelniającą?',
  'security.mfa.disable_warning_passkeys':
    'Kody odzyskiwania przestaną działać. Weryfikacja dwuetapowa pozostaje włączona dzięki Twoim kluczom dostępu. Do czynności wymagających potwierdzenia, że to Ty, takich jak usunięcie konta, potrzebny będzie klucz, który prosi o PIN, odcisk palca lub twarz.',
  'security.password.title': 'Hasło',
  'security.password.warning': 'Zmiana wylogowuje Cię wszędzie, także tutaj.',
  'security.password.current': 'Bieżące hasło',
  'security.password.new': 'Nowe hasło',
  'security.password.requirements': 'Wymagania dotyczące nowego hasła:',
  'security.password.req_length': {
    one: 'Co najmniej {count} znak',
    few: 'Co najmniej {count} znaki',
    many: 'Co najmniej {count} znaków',
    other: 'Co najmniej {count} znaku',
  },
  'security.password.req_complexity': 'Litery i co najmniej jedna cyfra',
  'security.password.req_different': 'Inne niż obecne hasło',
  'security.password.req_met': 'Spełnione',
  'security.password.req_pending': 'Jeszcze nie',
  'security.password.submit': 'Zmień hasło',
  'security.password.done': 'Hasło zmienione. Wszystkie sesje zostały zamknięte, łącznie z tą.',
  'security.password.signin_again': 'Zaloguj się ponownie',
  'security.mfa.title': 'Weryfikacja dwuetapowa',
  'security.mfa.off': 'Nieskonfigurowana. Samo hasło otwiera konto.',
  'security.mfa.required':
    'Ta czynność wymaga weryfikacji dwuetapowej. Skonfiguruj ją poniżej, a następnie zaloguj się ponownie.',
  'security.mfa.on': 'Włączona. Przy logowaniu prosimy o kod.',
  'security.mfa.on_passkeys':
    'Włączona za pomocą Twoich kluczy dostępu. Możesz też skonfigurować aplikację uwierzytelniającą.',
  'security.mfa.enable': 'Skonfiguruj',
  'security.mfa.scan': 'Zeskanuj to aplikacją uwierzytelniającą.',
  'security.mfa.qr_alt': 'Kod QR do konfiguracji weryfikacji dwuetapowej',
  'security.mfa.manual': 'Albo wpisz ten klucz ręcznie:',
  'security.mfa.code': 'Kod z aplikacji',
  'security.mfa.confirm': 'Włącz',
  'security.mfa.disable': 'Wyłącz',
  'security.mfa.disable_hint': 'Aby wyłączyć, podaj aktualny kod lub swoje hasło.',
  'security.mfa.code_or_password': 'Kod z aplikacji',
  'security.mfa.new_codes': 'Nowe kody odzyskiwania',
  'security.mfa.reautenticar':
    'Włączyć weryfikację dwuetapową lub wygenerować nowe kody odzyskiwania można tylko krótko po zalogowaniu. Zaloguj się ponownie i spróbuj jeszcze raz.',
  'security.codes.title': 'Kody odzyskiwania',
  'security.codes.once':
    'Pokazywane raz. Zapisz je w bezpiecznym miejscu: każdy działa tylko jeden raz.',
  'security.codes.saved': 'Zapisałem je',
  'security.codes.regenerate_confirm':
    'Obecne kody odzyskiwania natychmiast przestaną działać, także te wydrukowane lub zapisane.',
  'security.codes.replaced':
    'Zastępują dotychczasowe kody odzyskiwania: poprzednie już nie działają, także te wydrukowane lub zapisane.',
  'security.mfa.step.need': 'Zanim zaczniesz',
  'security.mfa.step.need.heading': 'Czego potrzebujesz',
  'security.mfa.step.need.desc':
    'Aplikacji uwierzytelniającej w telefonie. Co 30 sekund pokazuje nowy sześciocyfrowy kod.',
  'security.mfa.step.need.apps_title': 'Działa każda aplikacja uwierzytelniająca',
  'security.mfa.step.need.apps':
    'Na przykład: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Jeśli żadnej nie masz, zainstaluj ją przed kontynuacją.',
  'security.mfa.step.need.next': 'Zacznij',
  'security.mfa.step.scan': 'Zeskanuj',
  'security.mfa.step.scan.heading': 'Dodaj konto do aplikacji',
  'security.mfa.key_label': 'Klucz konfiguracji',
  'security.mfa.step.code': 'Kod',
  'security.mfa.step.code.heading': 'Wpisz kod z aplikacji',
  'security.mfa.step.code.desc':
    'W ten sposób przed włączeniem sprawdzamy, czy aplikacja i konto są zgodne.',
  'security.mfa.code.hint': 'Sześć cyfr. Jeśli zmieni się w trakcie pisania, użyj nowego.',
  'security.mfa.step.codes.heading': 'Zapisz kody odzyskiwania',
  'security.codes.copy': 'Kopiuj wszystkie',
  'security.codes.copied': 'Kody skopiowane.',
  'security.codes.copy_failed': 'Nie udało się skopiować. Zaznacz kody i skopiuj je ręcznie.',
  'security.codes.download': 'Pobierz .txt',
  'security.codes.file_title': 'Kody odzyskiwania Sytue',
  'security.codes.file_account': 'Konto: {account}',
  'security.codes.file_date': 'Utworzono: {date}',
  'security.codes.file_note':
    'Każdy kod działa raz. Przechowuj ten plik w bezpiecznym miejscu, z dala od telefonu.',
  'security.mfa.step.done': 'Gotowe',
  'security.mfa.step.done.heading': 'Weryfikacja dwuetapowa jest włączona',
  'security.mfa.step.done.desc': 'Przy następnym logowaniu poprosimy o kod z aplikacji.',
  'security.mfa.passkey_tip.title': 'Dodaj też klucz dostępu',
  'security.mfa.passkey_tip':
    'Klucz dostępu pozwala logować się odciskiem palca, twarzą lub blokadą ekranu, bez wpisywania kodów.',
  'security.mfa.passkey_tip.action': 'Dodaj klucz dostępu',
  'security.mfa.close': 'Zamknij',
  'security.mfa.disable_title': 'Wyłączyć weryfikację dwuetapową?',
  'security.mfa.disable_warning': 'Do otwarcia konta znów wystarczy samo hasło.',
  'common.cancel': 'Anuluj',
  'profile.given_name': 'Imię',
  'profile.family_name': 'Nazwisko',
  'profile.job_title': 'Stanowisko',
  'profile.department': 'Dział',
  'profile.location': 'Lokalizacja',
  'profile.locale': 'Język',
  'profile.locale.hint': 'Używany w całym Sytue i w wiadomościach, które do Ciebie wysyłamy.',
  'security.passkeys.title': 'Klucze dostępu',
  'security.passkeys.remove': 'Usuń',
  'security.passkeys.remove_named': 'Usuń {name}',
  'security.passkeys.remove_confirm': 'Nie będzie już można logować się za pomocą {name}.',
  'security.passkeys.unnamed': 'Klucz bez nazwy',
  'app_passwords.title': 'Hasła aplikacji',
  'app_passwords.hint':
    'Dla aplikacji pocztowych, które proszą o hasło. Każde działa niezależnie i można je unieważnić bez ruszania pozostałych.',
  'app_passwords.label': 'Do czego służy',
  'app_passwords.label.hint': 'Na przykład: poczta na laptopie, telefon.',
  'app_passwords.create': 'Utwórz hasło',
  'app_passwords.revoke': 'Unieważnij',
  'app_passwords.revoke_named': 'Unieważnij {label}',
  'app_passwords.revoke_confirm':
    'Aplikacje używające {label} nie będą mogły się już logować. Tej operacji nie można cofnąć.',
  'app_passwords.empty': 'Nie ma jeszcze haseł aplikacji.',
  'app_passwords.failed': 'Nie udało się wczytać Twoich haseł aplikacji.',
  'app_passwords.unnamed': 'Bez nazwy',
  'app_passwords.once':
    'Pokazywane raz. Skopiuj je teraz do aplikacji: nie da się go zobaczyć ponownie.',
  'app_passwords.saved': 'Skopiowałem je',
  'app_passwords.never_used': 'Nigdy nie użyte',
  'app_passwords.last_used': 'Ostatnio użyte {date}',
  'app_passwords.reautenticar':
    'Utworzyć hasło aplikacji można tylko w ciągu pięciu minut od zalogowania. Zaloguj się ponownie i spróbuj jeszcze raz.',
  'profile.apple': 'Skonfiguruj Pocztę i Kalendarz na urządzeniach Apple',
  'profile.apple.hint': "Pobiera profil konfiguracyjny dla iPhone'a, iPada i Maca.",
  'security.passkeys.hint':
    'Loguj się odciskiem palca, twarzą lub kluczem bezpieczeństwa, bez wpisywania hasła.',
  'security.passkeys.add': 'Dodaj klucz dostępu',
  'security.passkeys.adding': 'Oczekiwanie na Twoje urządzenie…',
  'security.passkeys.name': 'Nadaj nazwę',
  'security.passkeys.name.hint': 'Na przykład: ten laptop, klucz USB.',
  'security.passkeys.duplicada': 'Ten klucz jest już zarejestrowany na tym koncie.',
  'security.passkeys.no_soportado': 'Ta przeglądarka nie obsługuje kluczy dostępu.',
  'security.passkeys.error': 'Nie udało się dodać klucza dostępu. Spróbuj ponownie.',
  'security.passkeys.reautenticar':
    'Dodać lub usunąć klucz dostępu można tylko w ciągu pięciu minut od zalogowania. Zaloguj się ponownie i spróbuj jeszcze raz.',
  'security.passkeys.sin_prf':
    'Klucz dostępu został dodany. Służy do logowania, ale nie może otworzyć Twoich zaszyfrowanych danych: ten uwierzytelniacz lub ta przeglądarka tego nie obsługuje. Dodaj kolejny; zwykle wystarczy klucz tego urządzenia.',
  'security.passkeys.codes':
    'Wraz z pierwszym kluczem dostępu otrzymujesz kody odzyskiwania. Jeśli stracisz klucze dostępu, wpisz jeden z nich, gdy Sytue ID poprosi o potwierdzenie tożsamości. Nie odblokowują Twoich zaszyfrowanych danych.',
  'security.passkeys.codes.continue': 'Dalej',
  'plan.title': 'Plan i miejsce',
  'plan.loading': 'Wczytywanie Twojego planu…',
  'plan.free': 'Plan bezpłatny',
  'plan.pro': 'Plan Pro · 200 GB',
  'plan.enterprise': 'Plan Enterprise · 1 TB · Wsparcie Premium',
  'plan.storage': 'Wykorzystane miejsce',
  'plan.externalNote': 'Podłączona przestrzeń dyskowa zwiększa pojemność Twojego konta Sytue.',
  'plan.externalCapacity': 'Podłączona przestrzeń dyskowa dodaje {capacity}.',
  'plan.externalUnknown': 'Dostawca nie podaje pojemności przestrzeni dyskowej.',
  'plan.baseUsage': 'Sytue: {used} z {total}',
  'plan.paidUntil': 'Opłacony do',
  'plan.upgrade': 'Zdobądź więcej miejsca',
  'plan.upgrade.hint':
    '200 GB za 5 €/Użytkownik/Miesiąc (Pro) lub 1 TB ze Wsparciem Premium za 25 €/Użytkownik/Miesiąc (Enterprise) na pocztę, pliki, zdjęcia i dokumenty. Rezygnujesz, kiedy chcesz.',
  'plan.upgrade.soon': 'Plany płatne pojawią się wkrótce; nie można ich jeszcze kupić.',
  'plan.unavailable': 'Płatności nie są jeszcze dostępne w tej instalacji.',
  'plan.error': 'Nie udało się wczytać Twojego planu. Spróbuj ponownie za chwilę.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Logowanie i odzyskiwanie konta',
  'recovery.hint':
    'Możesz logować się @nazwą użytkownika, adresem w Sytue, numerem komórki lub adresem do odzyskiwania konta, zawsze tym samym hasłem. Na adres do odzyskiwania trafia też link do resetowania hasła.',
  'recovery.phone': 'Numer komórki',
  'recovery.phone.hint': 'Potwierdzony SMS-em przy zakładaniu konta.',
  'recovery.email': 'E-mail do odzyskiwania konta',
  'recovery.new': 'Nowy e-mail do odzyskiwania konta',
  'recovery.send': 'Wyślij link potwierdzający',
  'recovery.sent': 'Link wysłany. Otwórz go z tej skrzynki, aby potwierdzić adres.',
  'recovery.remove': 'Usuń',
  'recovery.removed': 'Usunięto e-mail do odzyskiwania konta.',
  'recovery.invalid': 'Tego adresu nie można użyć: musi być prawidłowy i spoza Sytue.',
  'recovery.wrong_password': 'Hasło jest nieprawidłowe.',
  'recovery.failed': 'Nie udało się zapisać. Spróbuj ponownie za chwilę.',
  'recovery.password.hint': 'Do każdej zmiany na tej karcie potrzebne jest obecne hasło.',
  'recovery.username.new': 'Nowa nazwa użytkownika',
  'recovery.username.hint':
    'Ta, którą zostawiasz, pozostaje zarezerwowana dla Ciebie przez 30 dni, a zmieniać ją można raz na 30 dni.',
  'recovery.username.change': 'Zmień nazwę użytkownika',
  'recovery.username.changed': 'Nazwa użytkownika została zmieniona.',
  'recovery.username.invalid':
    'Ta nazwa użytkownika jest nieprawidłowa: użyj od 3 do 64 liter, cyfr, kropek lub łączników.',
  'recovery.username.taken': 'Ta nazwa użytkownika jest niedostępna.',
  'recovery.username.recent': 'Nazwę użytkownika zmieniono mniej niż 30 dni temu.',
  'recovery.username.is_address':
    'Nazwa użytkownika jest Twoim adresem Sytue i nie udało się przenieść jej skrzynki, więc nic się nie zmieniło.',
  'recovery.username.address_hint':
    'Nazwa użytkownika jest Twoim adresem Sytue: jej zmiana zmienia Twój adres. Na stary adres nadal będzie docierać Twoja poczta i nikt inny nie będzie mógł go zająć. Można ją zmienić raz na 30 dni.',
  'recovery.username.address_changed':
    'Twój adres to teraz {address}. Poczta wysłana na stary adres nadal do Ciebie trafia.',
  'recovery.phone.none':
    'Nie masz jeszcze numeru telefonu komórkowego: dodaj go, aby logować się także nim.',
  'recovery.phone.new': 'Nowy numer telefonu komórkowego',
  'recovery.phone.format': 'Z numerem kierunkowym kraju, na przykład +48 600 000 000.',
  'recovery.phone.send': 'Wyślij kod',
  'recovery.phone.sent': 'Wysłaliśmy kod SMS-em na numer {phone}.',
  'recovery.phone.code': 'Kod',
  'recovery.phone.confirm': 'Potwierdź',
  'recovery.phone.changed': 'Numer telefonu komórkowego zapisany.',
  'recovery.phone.invalid': 'Ten numer jest nieprawidłowy: wpisz go z numerem kierunkowym kraju.',
  'recovery.phone.same': 'To już jest Twój numer telefonu komórkowego.',
  'recovery.phone.wait': 'Poczekaj minutę, zanim poprosisz o kolejny kod.',
  'recovery.phone.limit': 'Poproszono o zbyt wiele kodów. Spróbuj później.',
  'recovery.phone.code_wrong': 'Kod jest nieprawidłowy.',
  'recovery.phone.code_expired': 'Kod wygasł. Poproś o nowy.',
  'recovery.phone.has_account': 'Ten numer telefonu komórkowego należy już do innego konta.',
  'recovery.phone.unavailable': 'Obecnie nie można wysyłać SMS-ów. Spróbuj później.',
  'delete.title': 'Usuń moje konto',
  'delete.hint':
    'Usuwane są Twoje dane logowania i wszystko, co należy tylko do Ciebie; to, co należy do Twojej organizacji, w niej zostaje. Przez 30 dni konto można odzyskać.',
  'delete.link': 'Zobacz, co zostanie usunięte, i kontynuuj',
  'common.copy': 'Kopiuj',
  'common.save': 'Zapisz',
  'common.copied': 'Skopiowano.',
  'common.copy_failed': 'Nie udało się skopiować. Zaznacz tekst i skopiuj go ręcznie.',
  'security.passkeys.added_on': 'Dodano {date}',
  'security.passkeys.last_used': 'Ostatnio użyto {time}',
  'security.passkeys.never_used': 'Jeszcze nieużywany',
  'security.passkeys.rename': 'Zmień nazwę',
  'security.passkeys.rename_named': 'Zmień nazwę {name}',
  'security.passkeys.rename_label': 'Nowa nazwa',
  'security.passkeys.rename_failed': 'Nie udało się zmienić nazwy. Spróbuj ponownie.',
  'security.codes.print': 'Drukuj',
  'security.password.suggest': 'Zaproponuj silne hasło',
  'security.password.suggested':
    'Zapisz je w menedżerze haseł, zanim je zmienisz: będzie potrzebne do logowania.',
  'activity.title': 'Ostatnia aktywność',
  'activity.hint': 'Logowania i zmiany zabezpieczeń konta z ostatnich {days} dni, od najnowszych.',
  'activity.empty': 'Nic z ostatnich {days} dni.',
  'activity.failed': 'Nie udało się wczytać ostatniej aktywności.',
  'activity.more': 'Pokaż wszystko',
  'activity.not_you': 'Nie rozpoznajesz czegoś? Zmień hasło i zamknij otwarte sesje.',
  'activity.change_password': 'Zmień hasło',
  'activity.see_sessions': 'Zobacz otwarte sesje',
  'activity.kind.signin': 'Logowanie',
  'activity.kind.signin_locked': 'Logowanie zablokowane po nieudanych próbach',
  'activity.kind.password_changed': 'Zmieniono hasło',
  'activity.kind.mfa_enabled': 'Włączono weryfikację dwuetapową',
  'activity.kind.mfa_disabled': 'Usunięto aplikację uwierzytelniającą',
  'activity.kind.recovery_codes': 'Nowe kody odzyskiwania',
  'activity.kind.passkey_added': 'Dodano klucz dostępu',
  'activity.kind.passkey_removed': 'Usunięto klucz dostępu',
  'activity.kind.passkey_renamed': 'Zmieniono nazwę klucza dostępu',
  'activity.kind.app_password_created': 'Utworzono hasło aplikacji',
  'activity.kind.app_password_revoked': 'Unieważniono hasło aplikacji',
  'activity.kind.sessions_closed': 'Zamknięto sesje',
  'activity.kind.device_trusted': 'Oznaczono urządzenie jako zaufane',
  'activity.kind.device_removed': 'Zapomniano urządzenie',
  'activity.kind.recovery_changed': 'Zmieniono opcje odzyskiwania',
  'activity.kind.username_changed': 'Zmieniono nazwę użytkownika',
  'activity.kind.other': 'Zmiana konta',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'W porządku: {ok} z {total}',
  'checkup.unknown': 'Nie udało się sprawdzić: {what}',
  'checkup.ok.recuperacion': 'Możesz odzyskać dostęp, jeśli zapomnisz hasła',
  'checkup.ok.sesiones': 'Brak sesji na innych urządzeniach',
  'checkup.ok.contrasenas_app': 'Brak haseł aplikacji nieużywanych od 90 dni',
  'checkup.ok.dispositivos': 'Brak zaufanych urządzeń niewidzianych od 90 dni',

  // --- Buscador del índice ---
  'search.label': 'Znajdź ustawienie',
  'search.empty': 'Żadne ustawienie nie pasuje.',
  'search.results': 'Znalezione ustawienia: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Pokaż: {field}',
  'password.caps': 'Caps Lock jest włączony.',
  'password.unset':
    'To konto nie ma hasła: logujesz się kluczem dostępu lub przez swoją organizację.',
  'password.unknown':
    'Nie wiemy, czy hasło zostało zmienione. Zanim spróbujesz ponownie, sprawdź, czy da się zalogować nowym.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Niezapisane zmiany',
  'profile.discard': 'Odrzuć zmiany',
  'profile.email.hint_plain': 'Jego zmiana to osobny proces.',
  'verify.pending':
    'Ten adres nie jest jeszcze zweryfikowany: otwórz link z wiadomości, którą wysyłamy.',
  'verify.send': 'Wyślij link ponownie',
  'verify.sent': 'Link wysłany. Otwórz go z tej skrzynki i odśwież tę stronę.',
  'verify.failed': 'Nie udało się wysłać linku. Spróbuj później.',
  'verify.unknown':
    'Nie wiemy, czy link został wysłany. Sprawdź pocztę, zanim poprosisz o kolejny.',

  // --- Tarjeta de contacto ---
  'card.title': 'Twoja wizytówka',
  'card.hint':
    'Plik z Twoim imieniem i nazwiskiem, stanowiskiem i adresem e-mail, do przekazania, komu chcesz.',
  'card.phone': 'Dołącz mój numer komórkowy: {phone}',
  'card.download': 'Pobierz .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Wykadruj zdjęcie',
  'crop.hint':
    'Przeciągnij zdjęcie lub użyj suwaków, które można też przesuwać klawiszami strzałek.',
  'crop.zoom': 'Powiększenie',
  'crop.x': 'Położenie w poziomie',
  'crop.y': 'Położenie w pionie',
  'crop.use': 'Użyj zdjęcia',

  // --- Organizaciones ---
  'orgs.title': 'Twoje organizacje',
  'orgs.hint': 'Dołączaniem do organizacji i odchodzeniem z niej zajmuje się jej administracja.',
  'orgs.in_use': 'W użyciu',
  'orgs.not_active': 'Nieaktywna',
  'orgs.personal': 'Konto osobiste',
  'orgs.switch': 'Przełącz',
  'orgs.switch_named': 'Przełącz na {org}',
  'orgs.switch_failed': 'Nie udało się zmienić organizacji. Spróbuj ponownie.',
  'orgs.failed': 'Nie udało się wczytać Twoich organizacji.',
  'orgs.empty': 'To konto nie należy do żadnej organizacji.',
  'orgs.role.owner': 'Właściciel',
  'orgs.role.admin': 'Administrator',
  'orgs.role.member': 'Członek',
  'orgs.role.billing': 'Rozliczenia',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Miejsce na dane',
  'storage.org_hint': 'To miejsce należy do całej organizacji i zarządza nim jej administracja.',
  'storage.failed': 'Nie udało się wczytać zajętego miejsca.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Szczegóły',
  'sessions.close_rest': 'Zamknij pozostałe sesje',
  'sessions.close_rest_confirm':
    'Otwarte sesje: {total}. Zostaną zamknięte wszystkie oprócz tej, z której teraz korzystasz.',
  'sessions.close_rest_done': 'Gotowe: pozostałe sesje są zamknięte.',
  'sessions.close_rest_failed':
    'Nie zostały zamknięte. Inne sesje, które są nadal otwarte: {count}',
  'sessions.maybe_this': 'Wygląda na tę przeglądarkę',
  'sessions.how': 'Zalogowano przez',
  'sessions.amr.org': 'Twoja organizacja',
  'sessions.expires': 'Wygasa',
  'sessions.browser': 'Przeglądarka',
  'devices.first_seen': 'Widziane po raz pierwszy',
  'devices.last_seen': 'Widziane ostatnio',
  'devices.forget_old': 'Zapomnij niewidziane od 90 dni',
  'devices.forget_old_confirm':
    'Urządzenia, które zostaną zapomniane: {count}. Przestaną być zaufane i znów poproszą o weryfikację dwuetapową.',
  'devices.forget_old_kept': 'Pozostają, bo przypominają tę przeglądarkę: {device}',
  'cleanup.working': 'W toku: {done} z {total}',
  'cleanup.done': 'Usunięte: {done}',
  'cleanup.partial': 'Usunięte: {done}. Pozostało: {left}.',
  'cleanup.wait': 'Zbyt wiele żądań z rzędu: można kontynuować za {seconds} s.',
  'cleanup.unknown': 'Nie nadeszła odpowiedź i nie wiemy, czy operacja się powiodła.',
  'cleanup.check': 'Sprawdź ponownie',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Unieważnij nieużywane od 90 dni',
  'app_passwords.revoke_old_confirm':
    'Hasła, które zostaną unieważnione: {count}. Aplikacje, które ich używają, przestaną się łączyć.',
  'connect.title': 'Dane połączenia',
  'connect.hint': 'O to aplikacja prosi oprócz tego hasła. Oba serwery poczty używają SSL/TLS.',
  'connect.failed': 'Nie udało się wczytać danych połączenia.',
  'connect.user': 'Twój adres (nazwa użytkownika)',
  'connect.imap_host': 'Serwer poczty przychodzącej (IMAP)',
  'connect.imap_port': 'Port poczty przychodzącej',
  'connect.smtp_host': 'Serwer poczty wychodzącej (SMTP)',
  'connect.smtp_port': 'Port poczty wychodzącej',
  'connect.caldav': 'Kalendarz (CalDAV)',
  'connect.carddav': 'Kontakty (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Pozostałe kody odzyskiwania: {count}',
  'security.codes.low': 'Poproś o nowe, zanim się skończą.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtruj według typu',
  'activity.filter.all': 'Wszystko',
  'activity.new_ip': 'Adres IP niewidziany wcześniej na tej liście',
  'activity.export_hint': 'Wiersze: {count}, z datą, zdarzeniem i adresem IP.',
  'activity.csv.date': 'Data',
  'activity.csv.event': 'Zdarzenie',
  'activity.export': 'Pobierz .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'To nie ja',
  'notme.sessions':
    'Zacznij tutaj: każda osoba, która weszła na konto, zostanie wylogowana, a otwarta zostanie tylko Twoja sesja.',
  'notme.devices':
    'Zaznacz te, których nie rozpoznajesz: zaufane urządzenie pomija weryfikację dwuetapową.',
  'notme.apps':
    'Zaznacz te, których nie rozpoznajesz: otwierają Twoją pocztę bez weryfikacji dwuetapowej, a zmiana hasła ich nie unieważnia.',
  'notme.second':
    'Sprawdź, czy weryfikacja dwuetapowa jest włączona i czy wszystko, co tu widać, należy do Ciebie.',
  'notme.elsewhere':
    'Usuwanie i zmiany odbywają się w odpowiedniej sekcji. Po powrocie zaczniesz od tego kroku.',
  'notme.password': 'Zostaw to na koniec: zmiana zamyka wszystkie sesje, także tę.',
  'notme.remove': 'Usuń zaznaczone',
};
