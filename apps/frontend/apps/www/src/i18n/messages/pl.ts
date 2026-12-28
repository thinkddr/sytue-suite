/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const pl: AppCatalog<typeof en> = {
  'skip.content': 'Przejdź do treści',
  'nav.products': 'Produkty',
  'nav.sovereignty': 'Suwerenność',
  'nav.standards': 'Otwarte standardy',
  'nav.pricing': 'Cennik',
  'footer.pricing': 'Cennik',
  'home.pricing.title': 'Trzy plany, cały pakiet',
  'home.pricing.body':
    'We wszystkich trzech te same produkty: zmienia się tylko przestrzeń dyskowa na użytkownika. Żadnych okrojonych wersji.',
  'home.pricing.tax': 'bez VAT',
  'home.pricing.per': '/Użytkownik/Miesiąc',
  'home.pricing.cta': 'Porozmawiaj z działem sprzedaży',
  'home.pricing.commitment.title': 'Zobowiązanie na całe życie',
  'home.pricing.commitment.body':
    'Cena za użytkownika rośnie o 0,50 € co cztery lata i nic poza tym: dożywotnio. Wiesz o tym od dnia dołączenia i to się nie zmienia.',
  'home.pricing.included.title': 'Jedna jedyna wersja',
  'home.pricing.included.body':
    'Żadnych planów według funkcji, żadnych poziomów, żadnych okrojonych wersji: cały pakiet jest w cenie za użytkownika, z tymi samymi funkcjami dla wszystkich.',
  'home.pricing.metered.title': 'Co jest rozliczane osobno',
  'home.pricing.metered.body': 'Dodatkowa przestrzeń dyskowa: według zużycia lub w pakietach.',
  'home.pricing.storage.title': 'Przestrzeń jest wspólna',
  'home.pricing.storage.body':
    'Limit każdej osoby dolicza się do limitu organizacji: niewykorzystana część trafia do reszty organizacji. Limit na użytkownika można też dostosować w ramach organizacji.',
  'home.pricing.more': 'Szczegółowy cennik z kalkulatorem',
  'meta.pricing.title': 'Cennik — Sytue One',
  'meta.pricing.description':
    'Trzy plany z całym pakietem, w cenie za użytkownika miesięcznie. Oblicz, ile Sytue One będzie kosztować Twoją organizację.',
  'pricing.calc.title': 'Ile by to kosztowało?',
  'pricing.calc.body': 'Wybierz plan i liczbę osób, które będą z niego korzystać.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Liczba użytkowników',
  'pricing.calc.seatsHelp': 'Jeden użytkownik na każdą osobę z własnym kontem.',
  'pricing.calc.education': 'Instytucja edukacyjna',
  'pricing.calc.perUser': 'Za użytkownika miesięcznie',
  'pricing.calc.total': 'Razem miesięcznie',
  'nav.downloads': 'Pobieranie',
  'nav.aria': 'Nawigacja w witrynie',
  'nav.ariaMobile': 'Nawigacja mobilna',
  'nav.home': 'Sytue One — Strona główna',
  'nav.openMenu': 'Otwórz menu',
  'nav.closeMenu': 'Zamknij menu',
  'theme.toLight': 'Przełącz na tryb jasny',
  'theme.toDark': 'Przełącz na tryb ciemny',
  'lang.label': 'Język',
  'cta.start': 'Zacznij za darmo',
  'cta.signIn': 'Zaloguj się',
  'cta.seeSuite': 'Zobacz pakiet',
  'meta.home.title': 'Sytue One — Suwerenny europejski pakiet do pracy',
  'meta.home.description':
    'Sytue One: suwerenny europejski pakiet do pracy. Tożsamość, poczta, pliki, dokumenty, kalendarz i czat, w 100% w UE i oparte na otwartych standardach.',
  'home.hero.lead': 'Twoja produktywność,',
  'home.hero.accent': 'suwerenna i europejska',
  'home.hero.subtitle':
    'Poczta, pliki, dokumenty, kalendarz, czat i wideorozmowy — połączone w jedną aplikację i hostowane w całości w UE.',
  'home.hero.note': 'Bez karty. Dane w Scaleway (UE). Wsparcie przy migracji.',
  'home.privacy.title': 'Twoja praca należy do Ciebie. Twoja prywatność też.',
  'home.privacy.body':
    'Nie sprzedajemy Twoich danych ani nie używamy ich do tworzenia profili reklamowych.',
  'home.privacy.anonymity':
    'Sytue Analytics chroni Twoją prywatność dzięki zagregowanym statystykom, bez śledzących plików cookie i z pseudonimowymi identyfikatorami odwiedzających, które zmieniają się codziennie i są oddzielne dla każdej witryny.',
  'home.privacy.account':
    'Korzystanie z pakietu wymaga danych konta i dzienników dostępu, abyśmy mogli świadczyć usługę i zapewniać jej bezpieczeństwo.',
  'home.privacy.link': 'Jak chronimy Twoją prywatność',
  'home.stats.aria': 'Europejska obecność',
  'home.stats.regions': 'Regiony UE (fr-par · nl-ams · własna strefa w Madrycie)',
  'home.stats.apps': 'Aplikacje za jedną tożsamością',
  'home.stats.standards': 'Otwarte standardy: OIDC, JMAP, CalDAV, CardDAV i WebDAV',
  'home.products.title': 'Jeden pakiet, jedno doświadczenie',
  'home.products.subtitle':
    'Wszystkie produkty mają ten sam wygląd, tożsamość i ramę. Wyglądają i działają jak jedna aplikacja.',
  'home.integration.title': 'Integracja taka, jaka powinna być w pakiecie',
  'home.integration.subtitle':
    'Jedna rejestracja otwiera wszystko. Automatyczne udostępnianie kont (SCIM) z Sytue ID.',
  'home.integration.sso.title': 'Jednokrotne logowanie',
  'home.integration.sso.body': 'Jedna tożsamość (Sytue ID) dla całego pakietu. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Wspólna rama',
  'home.integration.shell.body':
    'Górny pasek, przełącznik aplikacji, wyszukiwanie i wspólne powiadomienia w każdym produkcie.',
  'home.integration.cross.title': 'Działania między aplikacjami',
  'home.integration.cross.body':
    'Dołącz plik z Dysku w Poczcie, zamień e-mail w wydarzenie w Kalendarzu i udostępnij je w Rooms bez przerywania pracy.',
  'home.sovereignty.title': 'Suwerenność naprawdę',
  'home.sovereignty.body':
    'To nie jest obietnica marketingowa, tylko architektura. Infrastruktura działa wyłącznie w europejskich regionach, a wszystko opiera się na otwartych, audytowalnych protokołach bez tylnych furtek.',
  'home.sovereignty.link': 'Dlaczego otwarte standardy',
  'home.sovereignty.eu.title': '100% w UE',
  'home.sovereignty.eu.body':
    'Cała infrastruktura w UE: Scaleway (fr-par / nl-ams) oraz własna strefa w Madrycie. Żadnych dostawców z USA dla danych osobowych.',
  'home.sovereignty.gdpr.title': 'Zgodność z RODO',
  'home.sovereignty.gdpr.body':
    'Umowa powierzenia, rejestr czynności przetwarzania, procedura obsługi żądań osób, których dane dotyczą, i okresy przechowywania. Szyfrowanie w transmisji (TLS 1.3) i w spoczynku.',
  'home.sovereignty.lockin.title': 'Bez uzależnienia od dostawcy',
  'home.sovereignty.lockin.body':
    'Oparte na otwartych standardach: OIDC, JMAP, CalDAV, CardDAV i WebDAV. Twoje dane pozostają przenośne.',
  'home.standards.overline': 'Oryginalne dzieło Sytue',
  'home.standards.title': 'Oparte na otwartych standardach',
  'home.standards.body':
    'Każdy produkt Sytue to oryginalne dzieło, napisane w Go oraz Astro + Preact na otwartych protokołach (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Żadnych silników firm trzecich: Twoje dane są przenośne, a Twój pakiet suwerenny.',
  'home.cta.title': 'Odzyskaj kontrolę nad swoją pracą',
  'home.cta.body':
    'Zacznij ze swoją organizacją już dziś. Wsparcie przy migracji z Google Workspace lub Microsoft 365.',
  'home.cta.primary': 'Utwórz organizację',
  'home.cta.secondary': 'Porozmawiaj z działem sprzedaży',
  'grid.discover': 'Poznaj',
  'product.mail.blurb': 'Prywatna, europejska poczta przez JMAP — bez śledzenia i bez reklam.',
  'product.drive.blurb': 'Pliki i współpraca pod Twoją własną marką.',
  'product.docs.blurb': 'Dokumenty, arkusze i prezentacje ze wspólną edycją w czasie rzeczywistym.',
  'product.calendar.blurb': 'Kalendarz CalDAV połączony z resztą pakietu.',
  'product.contacts.blurb': 'Kontakty CardDAV udostępnione w całej organizacji.',
  'product.notes.blurb':
    'Notesy, które pomieszczą wszystko: tekst, pliki, wydarzenia, całe dokumenty.',
  'product.photos.blurb': 'Galeria i edytor zdjęć: oryginały na Dysku, zmiany jako przepis.',
  'product.rooms.blurb': 'Kanały, wiadomości i wideorozmowy zespołu w jednym miejscu.',
  'product.cast.blurb':
    'Wideo na żądanie i transmisje na żywo: przesyłaj, nadawaj i udostępniaj, w UE.',
  'product.pages.blurb':
    'Strony internetowe i sklepy online dla Twojej firmy, zaprojektowane po Twojemu i publikowane w UE.',
  'product.bases.blurb': 'Wspólne tabele relacyjne dla klientów, zamówień lub zapasów, w UE.',
  'product.cloud.blurb': 'Platforma do wdrażania i zarządzanych danych, w UE.',
  'product.id.blurb': 'Jedna tożsamość (SSO + MFA) z Sytue ID.',
  'product.one.blurb':
    'Strona startowa pakietu: aplikacje, szybkie działania, ostatnia aktywność i powiadomienia.',
  'product.sheets.blurb':
    'Arkusze z formułami, danymi zewnętrznymi i wykresami, edytowane przez wiele osób.',
  'product.slides.blurb': 'Prezentacje z Twoją marką, motywami i widokiem prezentera.',
  'product.pdf.blurb':
    'Czytaj, adnotuj, podpisuj i porządkuj swoje PDF-y bez wysyłania ich poza Europę.',
  'product.console.blurb': 'Administracja organizacją: ludzie, dostęp, zgodność i audyt.',
  'product.erp.blurb':
    'Dwadzieścia cztery moduły i księgowość podwójna, której baza danych nie pozwoli rozbilansować.',
  'productPage.back': 'Cały pakiet',
  'productPage.features': 'Wszystko, co potrafi {name}',
  'productPage.featuresPlanned': 'Co będzie potrafić {name}',
  'productPage.builtOn': 'Oparte na {standard}',
  'productPage.fromScratch':
    'Edytor Docus, Calcus, Diapos i CertiPDF jest napisany od zera: własny silnik Sytue, a nie integracja zewnętrzna.',
  'productPage.shot': 'Główny ekran {name} dokładnie taki, jaki widać po zalogowaniu.',
  'productPage.shotFeatures': '{name} w działaniu, z funkcjami na ekranie.',
  'productPage.open': 'Otwórz {name}',
  'productPage.enDesarrollo': 'Ten produkt jest w przygotowaniu: nie jest jeszcze dostępny.',
  'productPage.included':
    'W ramach Sytue One: jedna tożsamość (Sytue ID) i jedna rejestracja dają dostęp do wszystkich produktów. Dane w 100% w UE (Scaleway), przenośne dzięki otwartym standardom.',
  'product.mail.tagline': 'Prywatna, europejska poczta bez śledzenia i bez reklam.',
  'product.mail.standard': 'JMAP (otwarty standard)',
  'product.mail.p1': 'Szybka skrzynka z wątkami, etykietami, filtrami i wyszukiwaniem.',
  'product.mail.p2': 'Załączniki prosto z Sytue Drive.',
  'product.mail.p3': 'Zamiana e-maila w wydarzenie w Kalendarzu.',
  'product.mail.p4':
    'Szyfrowanie w transmisji (TLS 1.3). Infrastruktura Sytue znajduje się w UE. Lokalizacja usług zewnętrznych zależy od ich dostawcy.',
  'product.drive.tagline': 'Twoje pliki i współpraca pod marką Twojej organizacji.',
  'product.drive.standard': 'WebDAV (otwarty standard)',
  'product.drive.p1':
    'Przesyłanie, porządkowanie i udostępnianie kontrolowanymi linkami (uprawnienia i ważność).',
  'product.drive.p2': 'Podgląd dokumentów i obrazów bezpośrednio na stronie.',
  'product.drive.p3': 'Załączanie w Poczcie bez duplikowania pliku.',
  'product.drive.p4': 'Magazyn S3 w europejskich regionach.',
  'product.docs.tagline':
    'Dokumenty, arkusze i prezentacje ze wspólną edycją w czasie rzeczywistym.',
  'product.docs.standard': 'Wspólna edycja w czasie rzeczywistym',
  'product.docs.p1': 'Piszcie razem, z obecnością na żywo i natychmiastowymi zmianami.',
  'product.docs.p2': 'Arkusze z formułami i formatowaniem warunkowym.',
  'product.docs.p3': 'Prezentacje z Twoją marką.',
  'product.docs.p4': 'Wszystko zapisane na Twoim europejskim Dysku.',
  'product.calendar.tagline': 'Twój kalendarz połączony z resztą pakietu.',
  'product.calendar.standard': 'CalDAV (otwarty standard)',
  'product.calendar.p1': 'Widoki dnia, tygodnia i miesiąca.',
  'product.calendar.p2': 'Wydarzenia cykliczne i przypomnienia.',
  'product.calendar.p3': 'Tworzenie wydarzeń prosto z e-maila w Poczcie.',
  'product.calendar.p4': 'Działa z każdym klientem CalDAV.',
  'product.contacts.tagline': 'Kontakty Twojej organizacji, wspólne i przenośne.',
  'product.contacts.standard': 'CardDAV (otwarty standard)',
  'product.contacts.p1': 'Wspólna książka adresowa dla całej organizacji.',
  'product.contacts.p2': 'Import i eksport w formacie vCard.',
  'product.contacts.p3': 'Scalanie duplikatów bez utraty danych.',
  'product.contacts.p4': 'Działa z każdym klientem CardDAV.',
  'product.notes.tagline': 'Wszystko, co chcesz zachować, w jednym miejscu i w Twoich rękach.',
  'product.notes.standard': 'Własny model na otwartych standardach (własne REST API)',
  'product.notes.p1': 'Zagnieżdżone notesy na swobodnej tablicy, w kolumnach lub jako lista.',
  'product.notes.p2':
    'Notatki każdego rodzaju: tekst, zadania, linki, pliki, wydarzenia z Kalendarza, dokumenty z Docs.',
  'product.notes.p3': 'Szyfrowanie end-to-end: hasło nigdy nie opuszcza Twojej przeglądarki.',
  'product.notes.p4': 'To Ty decydujesz, co trafia do wyszukiwania — a co nigdy.',
  'product.rooms.tagline': 'Kanały, wiadomości i wideorozmowy zespołu w jednym.',
  'product.rooms.standard': 'Wiadomości i rozmowy w czasie rzeczywistym',
  'product.rooms.p1': 'Kanały dla zespołów lub projektów.',
  'product.rooms.p2': 'Wideorozmowa wbudowana w każdy kanał.',
  'product.rooms.p3': 'Wzmianki i powiadomienia ujednolicone w całym pakiecie.',
  'product.rooms.p4': 'Przeszukiwalna historia z dowolnego miejsca w Sytue One.',
  'product.cloud.p4': 'Własne domeny z automatycznym TLS.',
  'product.cloud.p3': 'Zarządzany magazyn S3 i funkcje.',
  'product.cloud.p2': 'Baza Postgres z automatycznym REST API.',
  'product.cloud.p1': 'Podgląd dla każdego PR i natychmiastowe wycofanie.',
  'product.cloud.standard': 'PaaS natywny dla Kubernetes',
  'product.cloud.tagline': 'Twój kod wdrożony, a dane zarządzane w Unii Europejskiej.',
  'product.id.tagline': 'Jedna tożsamość dla całego pakietu. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otwarty standard)',
  'product.id.p1': 'Jednokrotne logowanie we wszystkich produktach.',
  'product.id.p2': 'MFA i klucze dostępu (WebAuthn).',
  'product.id.p3': 'Automatyczne udostępnianie kont (SCIM) z Twojego katalogu.',
  'product.id.p4': 'Profil i bezpieczeństwo w jednym miejscu.',
  'product.one.tagline': 'Całe Sytue One o jedno kliknięcie, przez te same drzwi.',
  'product.one.standard': 'Jedno logowanie (Sytue ID) dla całego pakietu',
  'product.one.p1':
    'Program uruchamiający ze wszystkimi Twoimi aplikacjami i tymi, które podłącza organizacja.',
  'product.one.p2': 'Wyszukiwanie w całym pakiecie (⌘K) z każdego ekranu.',
  'product.one.p3':
    'Dzisiejszy plan i nieprzeczytana poczta na stronie startowej, obok ostatnich zdarzeń w pakiecie i Twoich powiadomień.',
  'product.one.p4': 'Podłącz swoje urządzenia i pobierz natywne aplikacje.',
  'product.sheets.tagline': 'Liczby, które mają sens, w arkuszu, który pracuje z Tobą.',
  'product.sheets.standard': 'Formaty ODF/OOXML i wspólna edycja w czasie rzeczywistym',
  'product.sheets.p1': 'Formuły, formatowanie warunkowe i sprawdzanie poprawności danych.',
  'product.sheets.p2': 'Pobieraj dane zewnętrzne i odpytuj je bez opuszczania arkusza.',
  'product.sheets.p3': 'Wykresy, wykresy mini, fragmentatory i tabele danych.',
  'product.sheets.p4': 'Eksport do ODS i XLSX; otwieranie plików Excela.',
  'product.slides.tagline': 'Opowiedz historię; slajd nadąży.',
  'product.slides.standard': 'Formaty ODF/OOXML i wspólna edycja w czasie rzeczywistym',
  'product.slides.p1': 'Motywy prezentacji z identyfikacją wizualną Twojej organizacji.',
  'product.slides.p2': 'Widok prezentera z notatkami i następnym slajdem.',
  'product.slides.p3': 'Obrazy, kształty, wykresy i SmartArt.',
  'product.slides.p4': 'Eksport do ODP, PPTX i PDF; otwieranie plików PowerPointa.',
  'product.pdf.tagline': 'PDF od początku do końca, w przeglądarce.',
  'product.pdf.standard': 'PDF (ISO 32000) ze standardowymi adnotacjami i formularzami',
  'product.pdf.p1': 'Zakreślanie, podkreślanie, komentowanie i rysowanie na dokumencie.',
  'product.pdf.p2': 'Formularze: wypełnianie pól lub tworzenie własnych.',
  'product.pdf.p3': 'Scalanie, wyodrębnianie, obracanie, numerowanie i znak wodny.',
  'product.pdf.p4': 'Panel podpisów, trwałe zaczernianie i dokumenty chronione hasłem.',
  'product.console.tagline': 'Zarządzaj pakietem z jednego ekranu.',
  'product.console.standard': 'SCIM, SAML i OpenID Connect (otwarte standardy)',
  'product.console.p1': 'Osoby, grupy (także dynamiczne) i role.',
  'product.console.p2': 'SSO z Twoim dostawcą i udostępnianie kont przez SCIM.',
  'product.console.p3':
    'Reguły dostępu warunkowego, urządzenia i dostęp uprzywilejowany z zatwierdzaniem.',
  'product.console.p4': 'Dziennik audytu z eksportem do Twojego SIEM i blokady prawne.',
  'product.erp.tagline': 'Cały ERP, z katalogiem modeli jako plikiem danych.',
  'product.erp.standard': 'Księgowość podwójna, katalog modeli w JSON i jedno REST API',
  'product.erp.p1':
    'Dwadzieścia cztery moduły i trzydzieści sześć modeli: kontakty, sprzedaż, zakupy, magazyn, produkcja, fakturowanie, księgowość, projekty i kadry.',
  'product.erp.p2':
    'Dodanie modułu to napisanie pliku JSON: bez migracji, bez nowej ścieżki i bez pracy przy interfejsie.',
  'product.erp.p3':
    'Kwoty są zapisywane w pełnych centach, nigdy jako liczby zmiennoprzecinkowe, a bilans pilnuje baza danych.',
  'product.erp.p4':
    'Zaksięgowane zapisy są nienaruszalne: koryguje się je kolejnym zapisem, i to odróżnia księgę główną od arkusza.',
  'product.one.f1':
    'Program uruchamiający z aplikacjami pakietu i aplikacjami innych firm podłączonymi przez organizację.',
  'product.one.f2':
    'Szybkie działania: napisz e-mail, nowy dokument, prześlij na Dysk, utwórz wydarzenie.',
  'product.one.f3': 'Ostatnio w pakiecie: najnowsze elementy z Dysku, Docus, Poczty lub Rooms.',
  'product.one.f4':
    'Globalne wyszukiwanie skrótem ⌘K lub Ctrl K, z wynikami ze wszystkich aplikacji.',
  'product.one.f5': 'Centrum powiadomień i obecność wspólne dla całego pakietu.',
  'product.one.f6':
    'Podłączanie urządzeń: profil dla iPhone’a i Maca, Androida i komputera, w dwóch krokach.',
  'product.one.f7': 'Pobieranie natywnych aplikacji na komputer i telefon.',
  'product.one.f8': 'Kreator powitalny, który przygotowuje organizację bez instrukcji.',
  'product.mail.f1': 'Wątki rozmów z czytaniem, odpowiadaniem i przekazywaniem jednym kliknięciem.',
  'product.mail.f2':
    'Foldery, kolorowe etykiety i wyszukiwanie z operatorami (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatyczne reguły, które archiwizują, oznaczają lub przenoszą pocztę zaraz po nadejściu.',
  'product.mail.f4': 'Zaplanowane wysyłanie i „Cofnij wysłanie”.',
  'product.mail.f5': 'Podpisy, aliasy adresów i automatyczna odpowiedź podczas nieobecności.',
  'product.mail.f6': 'Wspólne i delegowane skrzynki z uprawnieniami do odczytu i wysyłania.',
  'product.mail.f7':
    'Edytor tekstu sformatowanego z załącznikami z Sytue Drive bez duplikowania plików.',
  'product.mail.f8':
    'Treści zewnętrzne domyślnie blokowane: nikt nie dowie się, kiedy otwierasz e-mail.',
  'product.mail.f9': 'Podpisana poczta (PGP i S/MIME) rozpoznawana i oznaczana; TLS w transmisji.',
  'product.mail.f10':
    'Dostęp także z Thunderbirda, Outlooka, Apple Mail lub telefonu, z hasłami aplikacji.',
  'product.mail.f11':
    'Adresy jako znaczniki, książka adresowa Kontaktów o jedno kliknięcie i ostrzeżenie, jeśli napiszesz „w załączniku”, a nic nie dołączysz.',
  'product.mail.f12':
    'Reguły prosto z otwartego e-maila, opróżnianie kosza jednym ruchem i skróty klawiszowe pod „?”.',
  'product.drive.f1': 'Mój dysk, dyski zespołów, udostępnione mi, ostatnie, ulubione i kosz.',
  'product.drive.f2':
    'Przesyłanie przeciągnięciem; foldery, przenoszenie, kopiowanie, zmiana nazwy i wielokrotny wybór.',
  'product.drive.f3':
    'Linki udostępniania z dwoma poziomami (podgląd lub edycja), hasłem i datą ważności.',
  'product.drive.f4': 'Historia wersji z przywracaniem.',
  'product.drive.f5': 'Podgląd dokumentów, obrazów i PDF-ów bez pobierania.',
  'product.drive.f6':
    'Otwieranie i edycja dokumentów biurowych w Docus, Calcus i Diapos; PDF-ów w CertiPDF.',
  'product.drive.f7':
    'Etykiety poufności, które blokują publiczne linki tam, gdzie nie powinno ich być.',
  'product.drive.f8':
    'Udostępnianie na kanale Rooms lub załączanie w Poczcie bez duplikowania pliku.',
  'product.drive.f9':
    'Dostęp przez WebDAV i klient na komputer, żeby widzieć pliki na swoim komputerze.',
  'product.drive.f10': 'Magazyn S3 w europejskich regionach, z limitem zawsze na widoku.',
  'product.docs.f1':
    'Wspólna edycja w czasie rzeczywistym, z obecnością i bez wchodzenia sobie w drogę.',
  'product.docs.f2':
    'Wstążka z kartami: Narzędzia główne, Wstawianie, Odwołania, Korespondencja i Recenzja.',
  'product.docs.f3': 'Tabele, obrazy, kształty, SmartArt, wykresy, symbole i znaki wodne.',
  'product.docs.f4': 'Odwołania: spis treści, przypisy, cytaty i bibliografia.',
  'product.docs.f5': 'Korespondencja: korespondencja seryjna dla listów i etykiet.',
  'product.docs.f6': 'Komentarze w wątkach, przegląd zmian i wersje.',
  'product.docs.f7':
    'Opcjonalny asystent AI do przeredagowania, tłumaczenia lub streszczania, tylko jeśli organizacja go włączy.',
  'product.docs.f8': 'Eksport do ODT, DOCX i PDF; otwieranie plików Worda z Dysku.',
  'product.docs.f9': 'Nagłówki, stopki, numeracja stron i bloki wielokrotnego użytku.',
  'product.docs.f10': 'Automatyczny zapis na Twoim europejskim Dysku, z historią.',
  'product.docs.f11':
    'Pobieranie ze strony startowej jako PDF, HTML, Markdown, OpenDocument lub Microsoft Office.',
  'product.sheets.f1': 'Formuły z pomocą kontekstową i natychmiastowym przeliczaniem.',
  'product.sheets.f2':
    'Formatowanie warunkowe, sprawdzanie poprawności danych i formaty liczb zależne od ustawień regionalnych.',
  'product.sheets.f3': 'Wykresy różnych typów, wykresy mini i fragmentatory.',
  'product.sheets.f4': 'Tabele danych z sumami i sortowaniem; tabela przestawna.',
  'product.sheets.f5': 'Dane zewnętrzne: podłącz źródło i odpytuj je z arkusza.',
  'product.sheets.f6': 'Solver do znalezienia wartości spełniającej cel.',
  'product.sheets.f7': 'Makra do automatyzacji powtarzalnych zadań.',
  'product.sheets.f8': 'Współpraca w czasie rzeczywistym z obecnością i komentarzami.',
  'product.sheets.f9': 'Filtry, fragmentatory i wyszukiwanie w arkuszu.',
  'product.sheets.f10': 'Eksport do ODS, XLSX i PDF; otwieranie plików Excela z Dysku.',
  'product.slides.f1': 'Motywy i palety zgodne z marką Twojej organizacji.',
  'product.slides.f2': 'Tablica z kształtami, obrazami, wykresami, SmartArt i łącznikami.',
  'product.slides.f3': 'Prezentacja na pełnym ekranie z widokiem prezentera i notatkami.',
  'product.slides.f4': 'Współpraca w czasie rzeczywistym z obecnością i komentarzami.',
  'product.slides.f5': 'Slajdy z tłami, plakatami i układami.',
  'product.slides.f6': 'Eksport do ODP, PPTX i PDF.',
  'product.slides.f7': 'Otwieranie plików PowerPointa z Dysku.',
  'product.slides.f8': 'Automatyczny zapis z wersjami.',
  'product.pdf.f1':
    'Szybka przeglądarka z konspektem, miniaturami, wyszukiwaniem i powiększeniem do strony lub szerokości.',
  'product.pdf.f2':
    'Adnotacje: zakreślanie, podkreślanie, przekreślanie, komentarze, rysunki, kształty, strzałki i pieczątki.',
  'product.pdf.f3': 'Pola tekstowe, pomiary i zrzuty obszarów.',
  'product.pdf.f4': 'Formularze: wypełnianie istniejących pól lub dodawanie własnych.',
  'product.pdf.f5': 'Panel podpisywania dokumentów.',
  'product.pdf.f6': 'Trwałe zaczernianie: zaznaczona treść znika z pliku, a nie tylko z widoku.',
  'product.pdf.f7':
    'Strony: scalanie, wyodrębnianie, usuwanie, obracanie, numerowanie (także Bates), nagłówki i stopki.',
  'product.pdf.f8': 'Znak wodny, tło i edytowalne metadane.',
  'product.pdf.f9': 'Dokumenty i uprawnienia chronione hasłem.',
  'product.pdf.f10': 'Czytanie na głos i komentarze w wątkach.',
  'product.calendar.f1':
    'Widoki miesiąca, tygodnia, dnia i planu, z minikalendarzem i przyciskiem „Dziś”.',
  'product.calendar.f2':
    'Powtarzanie codzienne, cotygodniowe lub comiesięczne z zakończeniem; edycja tylko tego, tego i kolejnych albo wszystkich.',
  'product.calendar.f3': 'Przypomnienia dla każdego wydarzenia i powiadomienia w pakiecie.',
  'product.calendar.f4': 'Zaproszenia z odpowiedzią (będę, może, nie) i śledzeniem.',
  'product.calendar.f5': '„Znajdź termin” wolny dla wszystkich zaproszonych osób.',
  'product.calendar.f6': 'Sale i zasoby do rezerwacji z dostępnością.',
  'product.calendar.f7': 'Wspólne kalendarze z uprawnieniami i kalendarze udostępnione Tobie.',
  'product.calendar.f8':
    'Subskrypcja kalendarzy zewnętrznych (ICS) i kilka kalendarzy oznaczonych kolorami.',
  'product.calendar.f9': 'Tworzenie wydarzenia z wiadomości w Poczcie lub z notatki.',
  'product.calendar.f10': 'Działa z każdym klientem CalDAV: Apple Calendar, Thunderbird i innymi.',
  'product.calendar.f11':
    'Duplikowanie wydarzenia lub kopiowanie go do swojego kalendarza i pobieranie jako .ics dla osób spoza Sytue.',
  'product.contacts.f1': 'Książki adresowe, w tym wspólna książka organizacji.',
  'product.contacts.f2':
    'Pełna karta: telefony, e-maile, adresy, organizacja, urodziny, notatki i zdjęcie.',
  'product.contacts.f3': 'Etykiety i ulubione do grupowania i wyszukiwania.',
  'product.contacts.f4': 'Wykrywanie i scalanie duplikatów bez utraty danych.',
  'product.contacts.f5': 'Import i eksport vCard i CSV; eksport pojedynczego kontaktu.',
  'product.contacts.f6': 'Działania zbiorcze i kosz z odzyskiwaniem.',
  'product.contacts.f7':
    'Natychmiastowe wyszukiwanie i autouzupełnianie podczas pisania w Poczcie.',
  'product.contacts.f8': 'Działa z każdym klientem CardDAV.',
  'product.contacts.f9':
    'Nadchodzące urodziny z książki adresowej, z wyróżnieniem tych w bieżącym miesiącu.',
  'product.contacts.f10':
    'Utworzenie spotkania z kontaktem lub skopiowanie adresu e-mail kontaktu bez opuszczania karty.',
  'product.notes.f1':
    'Zagnieżdżone notesy z ikoną i kolorem; trzy układy: swobodny, kolumny i lista.',
  'product.notes.f2':
    'Dwanaście typów notatek: tekst, zadania, linki, kolor, obraz i odwołania do Dysku, Docus, Kalendarza, Rooms i innych notatek.',
  'product.notes.f3':
    'Edytor z formatowaniem (pogrubienie, listy, linki), który zapisuje przy wyjściu.',
  'product.notes.f4':
    'Tagi, przypinanie, duplikowanie, przenoszenie między notesami, grupowanie i przeciąganie na tablicy.',
  'product.notes.f5':
    'Widoczność każdego notesu: prywatny, osobisty, organizacji lub publiczny link.',
  'product.notes.f6':
    'Szyfrowanie w przeglądarce dla poufnych notesów: Sytue nie może ich odczytać.',
  'product.notes.f7': 'To Ty decydujesz, które notesy trafiają do wyszukiwania w pakiecie.',
  'product.notes.f8': 'Linki zwrotne: które notatki odsyłają do tej.',
  'product.notes.f9':
    'Eksport całego notesu do HTML, PDF, Markdown i innych formatów; import kopii.',
  'product.notes.f10':
    'Udostępnianie notatki na kanale Rooms; tworzenie notatek przez upuszczenie lub wklejenie.',
  'product.notes.f11':
    'Tabele w edytorze i skróty Markdown podczas pisania: „- ”, „# ”, „> ” i „```”.',
  'product.notes.f12':
    'Przenoszenie notatki do innego notesu, eksport pojedynczej notatki i sortowanie notesu według uznania.',
  'product.photos.tagline': 'Twoje zdjęcia uporządkowane i po Twojemu, bez opuszczania Europy.',
  'product.photos.standard': 'Oryginały w Sytue Drive; silnik edycji w przeglądarce',
  'product.photos.p1': 'Oś czasu według miesięcy z wyszukiwaniem po nazwie.',
  'product.photos.p2': 'Albumy z okładką; przeglądarka pełnoekranowa.',
  'product.photos.p3':
    'Edytor światła, koloru, obrotu, odbicia i kadrowania w czasie rzeczywistym.',
  'product.photos.p4': 'Każda zmiana to przepis: oryginał pozostaje nietknięty.',
  'product.photos.f1':
    'Oś czasu pogrupowana według miesięcy, z wyszukiwaniem po nazwie i ostrymi miniaturami.',
  'product.photos.f2':
    'Albumy: tworzenie, zmiana nazwy, wybór okładki, dodawanie z przeglądarki i usuwanie.',
  'product.photos.f3': 'Przeglądarka pełnoekranowa z nawigacją klawiaturą.',
  'product.photos.f4':
    'Edytor z czterema suwakami (ekspozycja, kontrast, nasycenie, temperatura), obrotem i odbiciem.',
  'product.photos.f5':
    'Kadrowanie przeciąganiem i skróty klawiszowe; podgląd na GPU z rezerwą na CPU.',
  'product.photos.f6':
    'Każda zmiana to przepis zapisany osobno: oryginał na Dysku nigdy się nie zmienia.',
  'product.photos.f7':
    'Eksport w pełnej rozdzielczości, renderowany na serwerze tymi samymi formułami co podgląd.',
  'product.photos.f8': 'Kosz z przywracaniem.',
  'product.photos.f9':
    'Oryginały są na Twoim Sytue Drive; wersje pochodne to pamięć podręczna, którą można odtworzyć.',
  'product.photos.f10': 'Dane EXIF odczytywane z samego pliku; wszystko w Unii Europejskiej.',
  'product.photos.f11':
    'Wielokrotny wybór według miesiąca: do nowego albumu, do kosza lub do pobrania za jednym razem.',
  'product.photos.f12':
    'Pokaz slajdów, pełny rozmiar, obrót z przeglądarki i kadrowanie ze stałymi proporcjami.',
  'product.rooms.f1': 'Kanały publiczne i prywatne w kategoriach; wiadomości bezpośrednie i grupy.',
  'product.rooms.f2':
    'Wątki, reakcje, wzmianki, przypięte i zapisane wiadomości oraz wersje robocze.',
  'product.rooms.f3':
    'Formatowanie paskiem „Aa” i skrótami: pogrubienie, kursywa, kod, cytaty, listy i linki.',
  'product.rooms.f4': 'Załączniki, obrazy, GIF-y i własne emoji; pliki z Dysku.',
  'product.rooms.f5':
    'Zaplanowane wysyłanie, priorytet, potwierdzenie przeczytania i „wyświetlone przez”.',
  'product.rooms.f6': 'Polecenia z ukośnikiem i karty: ankiety i zadania do przypisania.',
  'product.rooms.f7': 'Wideorozmowy w kanale: kamera, ekran, podniesiona ręka, czat i nagrywanie.',
  'product.rooms.f8': 'Zaplanowane spotkania i linki z zaproszeniem.',
  'product.rooms.f9': 'Boty, webhooki i integracje z innymi narzędziami.',
  'product.rooms.f10': 'Obecność i własny status; ustawienia powiadomień dla każdego kanału.',
  'product.rooms.f11': 'Wyszukiwanie w historii, także z całego pakietu.',
  'product.rooms.f12':
    'Czas rzeczywisty przez WebSocket, z ponownym łączeniem i bez utraconych wiadomości.',
  'product.rooms.f13':
    'Szybkie przełączanie kanałów skrótem Ctrl+G, oznaczanie wszystkiego jako przeczytane i skróty pod „?”.',
  'product.cast.tagline':
    'Twoje filmy i twoje transmisje, na żądanie i w czasie rzeczywistym, bez opuszczania Europy.',
  'product.cast.standard':
    'Odtwarzanie HLS w przeglądarce; wejście RTMP z dowolnego programu do nadawania',
  'product.cast.p1': 'Prześlij film, a zostanie przekodowany w kilku jakościach na każdy ekran.',
  'product.cast.p2': 'Nadawaj na żywo z programu do nadawania, z przeglądarki lub z aplikacji.',
  'product.cast.p3':
    'Cztery poziomy widoczności: publiczny, niepubliczny, organizacja lub konkretne osoby.',
  'product.cast.p4': 'Czat na żywo i komentarze, z podstawową moderacją przez osobę publikującą.',
  'product.cast.f1': 'Przesyłaj filmy do 8 GiB; oryginał jest zachowywany.',
  'product.cast.f2': 'Odtwarzanie adaptacyjne w trzech jakościach; przeglądarka wybiera najlepszą.',
  'product.cast.f3':
    'Transmisja z programu do nadawania przez RTMP, z kluczem strumienia na osobę.',
  'product.cast.f4':
    'Na żywo z przeglądarki lub aplikacji: kamera i mikrofon. Udostępnianie ekranu w obsługiwanych przeglądarkach, systemach komputerowych i Androidzie; niedostępne w aplikacji iOS/iPadOS.',
  'product.cast.f5': 'Nagrania transmisji same stają się filmami na żądanie.',
  'product.cast.f6': 'Publiczna strona główna i kanał na organizację, indeksowalne.',
  'product.cast.f7':
    'Linki niepubliczne, filmy tylko dla organizacji lub dostęp dla konkretnych osób przez @nazwę.',
  'product.cast.f8':
    'Czat na żywo i komentarze w wątkach, moderowane przez osobę publikującą i administrację organizacji.',
  'product.cast.f9': 'Odtwarzacz do osadzania i oEmbed dla filmów publicznych i niepublicznych.',
  'product.cast.f10':
    'Miejsce liczy się do twojego limitu w Sytue Drive; wszystko w Unii Europejskiej.',
  'product.cast.f11':
    '„Prześlij do Cast” z Sytue Drive: kopia filmu trafia do Cast, a plik zostaje w Drive.',
  'product.pages.tagline':
    'Strona internetowa Twojej firmy i jej sklep, zaprojektowane w edytorze wizualnym i opublikowane bez opuszczania Europy.',
  'product.pages.standard':
    'Statyczny, dostępny HTML i CSS bez plików cookie podmiotów trzecich; eksport do Astro',
  'product.pages.p1':
    'Edytor wizualny z ramkami, które same dopasowują się do komputera, tabletu i telefonu.',
  'product.pages.p2':
    'Dziesięć szablonów branżowych, z prawdziwymi tekstami i zdjęciami z domeny publicznej.',
  'product.pages.p3': 'Sklep z katalogiem, koszykiem i płatnościami na konto Twojej firmy.',
  'product.pages.p4': 'Własna domena z automatycznym certyfikatem lub adres w sites.sytue.eu.',
  'product.pages.f1':
    'Edytor wizualny oparty na ramkach, z automatycznym układem, komponentami wielokrotnego użytku i gotowymi sekcjami.',
  'product.pages.f2':
    'Trzy punkty graniczne (komputer, tablet i telefon), każdy z własnymi ustawieniami.',
  'product.pages.f3': 'Analityka odwiedzin bez plików cookie, w panelu serwisu.',
  'product.pages.f4':
    'Wielojęzyczne strony z adresami dla każdego języka, hreflang i tłumaczeniem wspomaganym przez Sytue AI.',
  'product.pages.f5':
    'Obrazy z Twojego komputera, z Sytue Drive lub Sytue Photos, z tekstem alternatywnym, o który system pyta przy wstawianiu.',
  'product.pages.f6':
    'Sklep z wariantami, stanami magazynowymi, VAT dla każdego produktu i płatnością przez Mollie, Adyen, Redsys lub Stripe.',
  'product.pages.f7':
    'Zamówienia z fakturą uproszczoną wystawianą przez Sytue ERP i odstąpieniem od umowy bezpośrednio na stronie.',
  'product.pages.f8':
    'Formularze ze zgodą, skrzynka wiadomości i powiadomienia dla osób w Twojej organizacji.',
  'product.pages.f9':
    'Wersje z nazwami, podgląd za tajnym linkiem i powrót do dowolnej wcześniejszej publikacji.',
  'product.pages.f10':
    'Eksport kodu do Astro, Reacta, Next.js i aplikacji natywnych oraz katalogu do Shopify, WooCommerce i innych platform.',
  'product.bases.tagline':
    'Powiązane tabele do prowadzenia klientów, zamówień lub zapasów, z uprawnieniami i zapisem każdej zmiany.',
  'product.bases.standard':
    'Otwarte formaty CSV i JSON; schemat i relacje chronione przez samą bazę danych',
  'product.bases.p1':
    'Klienci, zamówienia lub zapasy w powiązanych tabelach, bez znajomości baz danych.',
  'product.bases.p2': 'Udostępniaj swojej organizacji z wybraną rolą.',
  'product.bases.p3':
    'Każda zmiana jest zapisana: kto ją wprowadził i jaka była wcześniej wartość.',
  'product.bases.p4': 'Twoje dane zostają w UE i możesz je wyeksportować, kiedy chcesz.',
  'product.bases.f1':
    'Tabele z polami tekstu, liczby, daty, pola wyboru oraz wyboru pojedynczego i wielokrotnego.',
  'product.bases.f2':
    'Relacje między tabelami: powiąż zamówienie z klientem, a baza danych nie pozwoli zerwać powiązania.',
  'product.bases.f3':
    'Edytowalna siatka obsługiwana klawiaturą, czytelna dla czytników ekranu i wygodna na telefonie.',
  'product.bases.f4':
    'Uprawnienia na poziomie bazy i tabeli: właściciel, edytor, komentujący i czytelnik.',
  'product.bases.f5': 'Zaimportuj plik CSV jako nową tabelę i eksportuj do CSV lub JSON.',
  'product.bases.f6': 'Rejestr każdej zmiany: kto, który rekord i pole, przed i po.',
  'product.cloud.f12': 'Zużycie, koszty i europejskie rozliczenia w tej samej konsoli.',
  'product.cloud.f11': 'Osoby, tokeny API i dziennik audytu z możliwością eksportu.',
  'product.cloud.f10': 'Analityka internetowa szanująca prywatność, bez plików cookie.',
  'product.cloud.f9': 'Zadania zaplanowane i szablony projektów.',
  'product.cloud.f8': 'Terminal w kontenerze; restart lub wstrzymanie usługi.',
  'product.cloud.f7': 'Logi na żywo, metryki i monitorowanie z alertami.',
  'product.cloud.f6': 'Zmienne środowiskowe i sekrety dla każdego środowiska.',
  'product.cloud.f5': 'Własne domeny z automatycznym TLS; przekierowania i nagłówki.',
  'product.cloud.f4': 'Magazyn S3 i zarządzane funkcje.',
  'product.cloud.f3': 'Bazy Postgres z automatycznym REST API i edytorem SQL.',
  'product.cloud.f2': 'Podgląd dla każdego PR i powrót do dowolnego wdrożenia jednym kliknięciem.',
  'product.cloud.f1':
    'Projekty z Twojego repozytorium (GitHub, GitLab lub własny Git) z wdrożeniem przy każdym pushu.',
  'product.console.f1': 'Pulpit ze stanem organizacji i tym, co dziś wymaga uwagi.',
  'product.console.f2':
    'Konta: wdrażanie, zawieszanie, reset hasła i MFA, sesje, aliasy i skrzynka.',
  'product.console.f3': 'Grupy statyczne i dynamiczne według reguł; role z uprawnieniami.',
  'product.console.f4': 'Dostęp uprzywilejowany (PIM): czasowa aktywacja z zatwierdzeniem.',
  'product.console.f5':
    'SSO z dostawcami SAML lub OIDC, z testem połączenia; udostępnianie kont przez SCIM.',
  'product.console.f6': 'Reguły dostępu warunkowego i spis zaufanych urządzeń.',
  'product.console.f7':
    'Integracje: klienci OIDC, SAML i połączenia z usługami innych firm; zastępowanie produktów.',
  'product.console.f8': 'Przenoszenie treści: migracja od innych dostawców.',
  'product.console.f9': 'Edytor dokumentów i kanały Rooms, którymi można zarządzać.',
  'product.console.f10': 'Nadzór: blokady prawne, etykiety poufności i zasady haseł.',
  'product.console.f11':
    'Dziennik audytu z eksportem do CSV i przekazywaniem do Twojego SIEM; logi usług.',
  'product.console.f12': 'Własna domena i marka: logo organizacji i domena poczty.',
  'product.id.f1':
    'Jednokrotne logowanie (OpenID Connect i OAuth 2.0 z PKCE) dla pakietu i Twoich aplikacji.',
  'product.id.f2': 'Klucze dostępu (WebAuthn) i MFA TOTP z kodami odzyskiwania.',
  'product.id.f3': 'Hasła aplikacji dla IMAP i klientów, które nie obsługują OIDC.',
  'product.id.f4': 'Sesje i urządzenia: unieważnij jedną lub wszystkie pozostałe.',
  'product.id.f5': 'Federacja SAML z Twoim IdP i Sytue jako SAML IdP dla innych aplikacji.',
  'product.id.f6': 'Udostępnianie kont przez SCIM z Twojego katalogu.',
  'product.id.f7': 'Zaproszenia, weryfikacja adresu e-mail i odzyskiwanie hasła.',
  'product.id.f8': 'Profil dla iPhone’a i Maca (.mobileconfig) jednym dotknięciem.',
  'product.id.f9': 'Zasady haseł i reguły dostępu ustalane przez organizację.',
  'product.id.f10': 'Dynamiczna rejestracja klientów (DCR) i standardowe wykrywanie.',
  'product.erp.f1':
    'Dwadzieścia cztery moduły i trzydzieści sześć modeli w jednej usłudze i jednej bazie danych.',
  'product.erp.f2':
    'Katalog modeli to dane: każdy moduł deklaruje swoje pola, stany i kolumny listy.',
  'product.erp.f3': 'Nowy moduł to jeden plik JSON — bez DDL, bez migracji i bez blokowania tabel.',
  'product.erp.f4':
    'Jedno API dla wszystkich trzydziestu sześciu modeli i jeden interfejs wygenerowany z katalogu.',
  'product.erp.f5':
    'Księgowość podwójna z kwotami w pełnych centach; ani jednej liczby zmiennoprzecinkowej.',
  'product.erp.f6':
    'Bilans sprawdza baza danych przy zatwierdzaniu transakcji, a nie kod aplikacji.',
  'product.erp.f7':
    'Zamknięte zapisy są niezmienne: nie można ich edytować, usuwać ani dopisywać do nich wierszy.',
  'product.erp.f8':
    'Jeden dokument, jeden zapis: ponowna próba ani dwie otwarte karty nie zdublują przychodu.',
  'product.erp.f9':
    'Wspólne etykiety są we wszystkich 26 językach, a nieprzetłumaczone pole nie pozwala usłudze wystartować.',
  'product.erp.f10':
    'Listy oparte na indeksach: pierwsza strona z dwudziestu tysięcy wierszy trafia na ekran w mniej niż milisekundę.',
  'meta.downloads.title': 'Pobieranie — Sytue One na komputer i telefon',
  'meta.downloads.description':
    'Natywne aplikacje Sytue One na macOS, Windows, Linux, iOS i Android. Cały pakiet na Twoim urządzeniu, z integracjami każdego systemu.',
  'downloads.overline': 'Aplikacje',
  'downloads.h1': 'Sytue One na Twoim urządzeniu',
  'downloads.intro':
    'Prawdziwe aplikacje na komputer i telefon: instalują się, mieszkają w Docku lub menu Start, powiadamiają przez system i otwierają pliki z urządzenia.',
  'downloads.desktop.title': 'Komputer',
  'downloads.desktop.body':
    'Jedna natywna aplikacja na każdy produkt, która sama rysuje swój interfejs kartą graficzną: bez przeglądarki w środku, więc uruchamia się szybko i zużywa tyle, co aplikacja systemowa.',
  'downloads.apps.title': 'Tylko to, czego potrzebujesz',
  'downloads.apps.body':
    'Sytue One obejmuje cały dzień pracy. Jeśli chcesz tylko dysku, Sytue Drive można zainstalować osobno.',
  'downloads.includes': 'Zawiera:',
  'downloads.mobile.title': 'Telefon',
  'downloads.mobile.body':
    'Natywne aplikacje na iOS i Android, z powiadomieniami systemowymi, udostępnianiem i dostępem do plików i aparatu.',
  'downloads.selfhost.title': 'Twoja organizacja ma własną domenę?',
  'downloads.selfhost.body':
    'Aplikacje natywne łączą się z sytue.eu. Jeśli twoja organizacja ma własną instalację, zaloguj się w przeglądarce w jej domenie: pakiet działa w sieci tak samo.',
  'downloads.yourSystem': 'Twój system',
  'downloads.signInToGet': 'Zaloguj się, aby pobrać',
  'downloads.direct': 'Pobierz {format}',
  'downloads.checksums': 'Zweryfikuj sumy kontrolne SHA-256',
  'downloads.store': 'Zobacz w {format}',
  'downloads.soon': 'Wkrótce w {format}',
  'downloads.browser.text':
    'Wolisz przeglądarkę? Cały pakiet działa tak samo w sieci, bez instalowania czegokolwiek:',
  'downloads.browser.link': 'otwórz Sytue One',
  'platform.macos.req': 'macOS 11 lub nowszy · Apple Silicon i Intel',
  'platform.windows.req': 'Windows 10 lub nowszy · 64-bitowy',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bitowy (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bitowy',
  'platform.ios.req': 'iOS 14 lub nowszy',
  'platform.android.req': 'Android 6.0 lub nowszy',
  'footer.tagline':
    'Każda aplikacja w pakiecie to nasza własna usługa, zbudowana na otwartych, opublikowanych protokołach.',
  'footer.products': 'Produkty',
  'footer.resources': 'Zasoby',
  'footer.legal': 'Informacje prawne',
  'footer.suite': 'Pakiet',
  'footer.downloads': 'Pobierz aplikacje',
  'footer.sales': 'Porozmawiaj z działem sprzedaży',
  'footer.privacy': 'Prywatność i RODO',
  'footer.accessibility': 'Dostępność',
  'footer.openSource': 'Otwarte oprogramowanie',
  'footer.legalNotice': 'Nota prawna',
  'footer.terms': 'Warunki',
  'footer.copyright':
    '© {year} Sytue · Dane hostowane w UE (Scaleway fr-par / nl-ams · własna strefa w Madrycie).',
  'footer.privacyNotice':
    'Nie sprzedajemy Twoich danych ani nie udostępniamy ich podmiotom trzecim. Nie używamy ich do profilowania, reklamy ani do trenowania czy ulepszania naszych lub cudzych usług. Są szyfrowane podczas przesyłania i przechowywania i opuszczają naszą europejską infrastrukturę tylko wtedy, gdy jest to absolutnie konieczne do wystawienia faktury, do powiadomień przy zamkniętej aplikacji (usługa push widzi tylko Twoje urządzenie i godzinę, nigdy treść) oraz w integracjach, które włączysz — wtedy podmiot trzeci poprosi o zgodę na dane, których użyje.',
  'meta.notFound.title': 'Nie znaleziono strony — Sytue One',
  'notFound.overline': 'Błąd 404',
  'notFound.title': 'Nie znaleziono tej strony',
  'notFound.body': 'Link mógł się zmienić. Wróć na stronę główną lub poznaj pakiet.',
  'notFound.home': 'Wróć na stronę główną',
  'meta.legal.title': 'Nota prawna — Sytue One',
  'meta.legal.description':
    'Dane identyfikacyjne właściciela www.sytue.eu i usługi Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Nota prawna',
  'aviso.intro':
    'Zgodnie z art. 10 hiszpańskiej ustawy 34/2002 z 11 lipca o usługach społeczeństwa informacyjnego i handlu elektronicznym (LSSI) przedstawiamy dane identyfikacyjne właściciela tej witryny i usługi Sytue One.',
  'aviso.review.body':
    'Dane rejestrowe w tej nocie zostały sprawdzone w rejestrze handlowym. Pozostała część tekstu jest w trakcie weryfikacji prawnej i jej brzmienie może się zmienić bez zmiany tego, co opisuje.',
  'aviso.owner.title': 'Właściciel',
  'aviso.owner.name': 'Firma',
  'aviso.owner.form': 'Forma prawna',
  'aviso.owner.formValue':
    'Jednoosobowa spółka z ograniczoną odpowiedzialnością (sociedad limitada unipersonal) prawa hiszpańskiego',
  'aviso.owner.nif': 'Numer identyfikacji podatkowej (NIF)',
  'aviso.owner.address': 'Siedziba',
  'aviso.owner.registry': 'Wpis do rejestru',
  'aviso.owner.registryValue':
    'Rejestr handlowy w Madrycie (Registro Mercantil de Madrid), dział 8, karta M-887153, wpis 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Witryna',
  'aviso.scope.title': 'Cel',
  'aviso.scope.body':
    'Ta witryna przedstawia pakiet Sytue One i daje dostęp do jego aplikacji. Korzystanie z usługi regulują Warunki świadczenia usługi, a przetwarzanie danych osobowych — Polityka prywatności; linki do obu dokumentów znajdują się w stopce każdej strony.',
  'aviso.ip.title': 'Własność intelektualna i przemysłowa',
  'aviso.ip.body':
    'Treści tej witryny (teksty, projekt graficzny, kod oraz znaki towarowe i logo Sytue i Sytue One) należą do Sytue Projects, S.L. lub są wykorzystywane na podstawie licencji. Nazwy produktów innych firm podane jako odniesienia do zgodności są znakami towarowymi ich właścicieli.',
  'aviso.liability.title': 'Odpowiedzialność',
  'aviso.liability.body':
    'Sytue Projects, S.L. dokłada starań, aby witryna była dostępna i aktualna, nie gwarantując braku przerw ani błędów. Nie odpowiada za treści witryn osób trzecich, do których prowadzą linki.',
  'aviso.law.title': 'Prawo właściwe',
  'aviso.law.body':
    'Niniejsza nota podlega prawu hiszpańskiemu. Konsumentom przysługują prawa i jurysdykcja przewidziane w prawie państwa ich zamieszkania w Unii Europejskiej.',
  'aviso.updated': 'Ostatnia aktualizacja: wrzesień 2026 r.',
  'meta.accessibility.title': 'Deklaracja dostępności — Sytue One',
  'meta.accessibility.description':
    'Jak dostępne są pakiet Sytue One i ta witryna, co mierzymy, czego jeszcze brakuje i jak nam to zgłosić.',
  'a11y.title': 'Deklaracja dostępności',
  'a11y.intro':
    'Sytue chce, aby każda osoba mogła korzystać z Sytue One i tej witryny niezależnie od używanej technologii wspomagającej. Deklaracja obejmuje www.sytue.eu i aplikacje internetowe pakietu.',
  'a11y.standard.title': 'Standard, według którego pracujemy',
  'a11y.standard.body':
    'Projektujemy i tworzymy zgodnie z WCAG 2.1 na poziomie AA, do którego odsyłają norma europejska EN 301 549 i Europejski akt w sprawie dostępności (dyrektywa (UE) 2019/882).',
  'a11y.status.title': 'Stan zgodności',
  'a11y.status.body':
    'Częściowa zgodność: większość pakietu spełnia standard, a części wymienione poniżej jeszcze nie spełniają go w pełni. Niezależny audyt nie został jeszcze zlecony.',
  'a11y.measures.title': 'Co robimy, aby to osiągnąć',
  'a11y.measures.design':
    'Jeden system projektowy dla całego pakietu: kolory tekstu ze sprawdzonym kontrastem, widoczne obramowanie fokusu na każdym elemencie sterującym oraz obsługa menu, okien dialogowych i list z klawiatury.',
  'a11y.measures.ci':
    'Automatyczne audyty dostępności (Lighthouse) uruchamiają się w procesie integracji przy każdej zmianie publicznej witryny.',
  'a11y.measures.system':
    'Interfejs stosuje się do ustawień systemu: ciemny lub jasny motyw, ograniczenie ruchu i rozmiar tekstu, bez stałych rozmiarów w pikselach w polach formularzy.',
  'a11y.measures.text':
    'Każdy obraz, ikona i pusty stan mają tekst alternatywny, a każda strona deklaruje swój język, aby czytniki ekranu wymawiały ją poprawnie.',
  'a11y.limits.title': 'Znane ograniczenia',
  'a11y.limits.body':
    'Siatka arkusza, tablica slajdów i adnotacje PDF to złożone edytory, które wciąż wymagają pracy, aby dało się je w pełni obsługiwać klawiaturą i czytnikiem ekranu. Dokumenty i pliki przesłane przez osoby korzystające z usługi są wyświetlane w oryginalnej postaci i nie dostosowujemy ich.',
  'a11y.feedback.title': 'Daj nam znać, co nie działa',
  'a11y.feedback.body':
    'Jeśli coś w pakiecie lub w tej witrynie jest dla Ciebie trudne lub niemożliwe w użyciu, napisz do nas — sprawdzimy to i odpowiemy:',
  'a11y.enforcement.title': 'Jeśli odpowiedź nie wystarcza',
  'a11y.enforcement.body':
    'Jeśli odpowiedź na zgłoszoną barierę nie jest wystarczająca, możesz zwrócić się do organu odpowiedzialnego za dostępność w Twoim kraju na podstawie Europejskiego aktu w sprawie dostępności.',
  'a11y.updated':
    'Deklaracja została sporządzona we wrześniu 2026 r. i jest aktualizowana, gdy pakiet istotnie się zmienia.',
  'meta.openSource.title': 'Otwarte oprogramowanie — Sytue One',
  'meta.openSource.description':
    'Sytue buduje niemal wszystko od zera, ale nie wymyśla na nowo tego, co już dobrze działa. Projekty open source, na których opiera się pakiet.',
  'oss.title': 'Otwarte oprogramowanie',
  'oss.intro':
    'Sytue buduje niemal wszystko od zera: pocztę, edytory, kalendarz. Ale nie wymyśla na nowo tego, co już dobrze działa. Oto projekty open source, na których opierają się niektóre elementy pakietu.',
  'oss.livekit.body':
    'Dźwięk i obraz w czasie rzeczywistym podczas rozmów w Sytue Rooms działają na LiveKit.',
  'oss.postgres.body':
    'Każda usługa pakietu przechowuje dane w PostgreSQL, osobna baza danych dla każdej organizacji.',
  'meta.privacy.title': 'Prywatność i RODO — Sytue One',
  'meta.privacy.description':
    'Jak Sytue One przetwarza dane osobowe: administrator, dane, podstawy prawne, przechowywanie, podmioty przetwarzające, bezpieczeństwo, przekazywanie do państw trzecich i Twoje prawa wynikające z RODO.',
  'legal.overline': 'Informacje prawne',
  'legal.updated': 'Ostatnia aktualizacja: lipiec 2026 r.',
  'legal.review.title': 'W trakcie weryfikacji prawnej.',
  'privacy.title': 'Prywatność i RODO',
  'privacy.review.body':
    'Ta polityka opisuje dokładnie, jak dziś przetwarzamy dane. Konkretne okresy przechowywania zostaną uzupełnione w ostatecznej wersji, zweryfikowanej przez nasz zespół prawny.',
  'privacy.controller.title': 'Administrator danych',
  'privacy.controller.body':
    'Sytue Projects, S.L. (hiszpański NIP B88729900; Calle Atenas, 10, 28822 Coslada, Madryt, Hiszpania; wpisana do rejestru handlowego w Madrycie, dział 8, karta M-887153), jako dostawca pakietu Sytue One, jest administratorem danych kont i organizacji korzystających z usługi. Kontakt w sprawie ochrony danych:',
  'privacy.data.title': 'Jakie dane przetwarzamy',
  'privacy.data.account.label': 'Dane konta:',
  'privacy.data.account.body':
    'imię i nazwisko, adres e-mail i organizacja, zarządzane przez Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Treści Twojej organizacji:',
  'privacy.data.content.body':
    'poczta, pliki, dokumenty, kalendarz i wiadomości, które Twoja organizacja przechowuje w pakiecie. Te treści należą do Twojej organizacji.',
  'privacy.data.technical.label': 'Techniczne dane eksploatacyjne:',
  'privacy.data.technical.body':
    'logi dostępu i dane połączeń niezbędne do zapewnienia bezpieczeństwa, zapobiegania nadużyciom i działania usługi.',
  'privacy.data.note':
    'Nie sprzedajemy danych ani nie wykorzystujemy ich do reklam. Infrastruktura i pamięć masowa zarządzane przez Sytue znajdują się w Unii Europejskiej (Scaleway, regiony fr-par i nl-ams oraz infrastruktura lokalna w Madrycie), z szyfrowaniem podczas przesyłania (TLS 1.3) i przechowywania. Połączenia z usługami zewnętrznymi wysyłają zatwierdzone przez Ciebie dane do ich dostawcy, zgodnie z jego lokalizacją i warunkami.',
  'privacy.basis.title': 'Podstawa prawna',
  'privacy.basis.body':
    'Przetwarzanie opiera się na podstawach prawnych z art. 6 RODO: wykonaniu umowy o świadczenie usługi z Twoją organizacją, naszym prawnie uzasadnionym interesie w zakresie bezpieczeństwa i zapobiegania nadużyciom, wypełnianiu obowiązków prawnych oraz — gdy wyraźnie o nią prosimy — Twojej zgodzie. Szczegóły dla każdej podstawy i każdej czynności przetwarzania znajdą się w ostatecznym tekście.',
  'privacy.retention.title': 'Przechowywanie',
  'privacy.retention.body':
    'Dane konta i treści przechowujemy tak długo, jak Twoja organizacja utrzymuje aktywną usługę. Po zamknięciu konta lub organizacji dane są usuwane lub anonimizowane w rozsądnym terminie, z wyjątkiem tych, które musimy przechowywać na mocy prawa (na przykład dokumentacji rozliczeniowej). Techniczne logi eksploatacyjne są okresowo czyszczone. Konkretne terminy dla poszczególnych kategorii określi ostateczna wersja. Zgłoszenia treści przechowujemy, dopóki są otwarte, i usuwamy dwanaście miesięcy po ich rozpatrzeniu.',
  'privacy.processors.title': 'Podmioty przetwarzające i podprzetwarzające',
  'privacy.processors.body':
    'Naszym dostawcą infrastruktury jest Scaleway (regiony fr-par i nl-ams), działający jako podmiot przetwarzający wyłącznie na terenie Unii Europejskiej; ponadto utrzymujemy własną strefę w Madrycie (Hiszpania) we własnych pomieszczeniach. Płatności za subskrypcje obsługuje Mollie B.V. (Holandia), która przetwarza tylko dane niezbędne do płatności. Nie korzystamy z podmiotów podprzetwarzających spoza EOG. Lista podmiotów podprzetwarzających zostanie opublikowana i będzie aktualizowana, z wcześniejszym powiadomieniem o każdym dodaniu.',
  'privacy.security.title': 'Bezpieczeństwo',
  'privacy.security.body':
    'Stosujemy środki techniczne i organizacyjne zgodne z RODO: szyfrowanie w transmisji (TLS 1.3) i w spoczynku, izolację organizacji (multi-tenant z zabezpieczeniem na poziomie wierszy), silne uwierzytelnianie (MFA/WebAuthn), rejestrowanie dostępu i zasadę minimalnych uprawnień. Żaden system nie jest nieomylny: jeśli naruszenie Cię dotknie, powiadomimy Cię w terminach określonych w Rozporządzeniu.',
  'privacy.cookies.title': 'Pliki cookie',
  'privacy.cookies.body':
    'Używamy wyłącznie technicznych plików cookie niezbędnych do jednokrotnego logowania i bezpieczeństwa sesji. Nie używamy reklamowych ani śledzących plików cookie podmiotów trzecich, więc nie ma ściany zgody na śledzenie.',
  'privacy.transfers.title': 'Przekazywanie danych za granicę',
  'privacy.transfers.body':
    'Przetwarzanie i hosting zarządzane przez Sytue odbywają się w regionach Unii Europejskiej. Połączenia zewnętrzne włączone przez użytkownika wysyłają zatwierdzone dane do ich dostawcy; ich lokalizacja zależy od dostawcy i jego konfiguracji. Powiadomienia wysyłane, gdy aplikacja lub przeglądarka jest zamknięta, mogą również korzystać z usług zewnętrznych. Usługa push urządzenia (Google, Mozilla lub Apple, zależnie od przeglądarki lub telefonu) widzi anonimowy identyfikator Twojego urządzenia i godzinę każdego powiadomienia — nigdy treść, która jest szyfrowana end-to-end, a na iOS wysyłana pusta. Możesz wyłączyć powiadomienia i wtedy nie wychodzi nawet to.',
  'privacy.rights.title': 'Twoje prawa',
  'privacy.rights.body1':
    'RODO daje Ci prawo dostępu do danych, ich sprostowania, usunięcia, wniesienia sprzeciwu, ograniczenia przetwarzania i przenoszenia. Możesz z nich skorzystać, pisząc na adres',
  'privacy.rights.body2':
    '; odpowiadamy w terminach określonych w Rozporządzeniu. Masz też prawo wnieść skargę do',
  'privacy.rights.authority': 'organu nadzorczego',
  'privacy.dpo.title': 'Inspektor ochrony danych (IOD)',
  'privacy.dpo.body': 'W każdej sprawie dotyczącej ochrony danych lub aby skontaktować się z IOD:',
  'privacy.minors.title': 'Osoby niepełnoletnie',
  'privacy.minors.body':
    'Sytue One to usługa dla organizacji i do użytku zawodowego; nie jest skierowana do osób niepełnoletnich i świadomie nie zbieramy danych osób niepełnoletnich.',
  'privacy.changes.title': 'Zmiany tej polityki',
  'privacy.changes.body':
    'Jeśli zaktualizujemy tę politykę, zmienimy datę „ostatniej aktualizacji”, a przy istotnych zmianach poinformujemy Cię kanałami usługi, zanim wejdą w życie.',
  'meta.terms.title': 'Warunki świadczenia usługi — Sytue One',
  'meta.terms.description':
    'Warunki świadczenia usługi Sytue One: dostawca, zakres, konta i organizacje, dopuszczalne korzystanie, dostępność, Twoje dane, własność intelektualna i prawo właściwe.',
  'terms.title': 'Warunki świadczenia usługi',
  'terms.review.body':
    'Te warunki opisują usługę i korzystanie z niej dokładnie tak, jak działa dziś. Konkretne postanowienia umowne (poziom usług, odpowiedzialność i jurysdykcja) zostaną uzupełnione w ostatecznej wersji, zweryfikowanej przez nasz zespół prawny.',
  'terms.provider.title': 'Kto świadczy usługę',
  'terms.provider.body':
    'Sytue One świadczy Sytue Projects, S.L. (hiszpański NIP B88729900; Calle Atenas, 10, 28822 Coslada, Madryt, Hiszpania; wpisana do rejestru handlowego w Madrycie, dział 8, karta M-887153) z infrastruktury znajdującej się wyłącznie w Unii Europejskiej (Scaleway, regiony fr-par i nl-ams, oraz własna strefa w Madrycie), a usługa podlega prawu UE.',
  'terms.scope.title': 'Zakres usługi',
  'terms.scope.body':
    'Sytue One to pakiet do pracy dla organizacji: tożsamość (Sytue ID), poczta, pliki, dokumenty, kalendarz, kontakty i wiadomości z wideorozmowami. Usługa jest zamawiana dla każdej organizacji.',
  'terms.accounts.title': 'Konta i organizacje',
  'terms.accounts.body':
    'Każda organizacja zarządza swoimi kontami, grupami i uprawnieniami przez Sytue ID (SSO + MFA). Administracja organizacji odpowiada za dodawanie i usuwanie kont oraz za sposób korzystania z usługi za ich pośrednictwem.',
  'terms.use.title': 'Dopuszczalne korzystanie',
  'terms.use.body':
    'Zobowiązujesz się korzystać z usługi zgodnie z prawem i nie używać jej do działań niezgodnych z prawem, spamu, rozpowszechniania złośliwego oprogramowania, naruszania praw osób trzecich ani w żaden sposób zagrażający bezpieczeństwu lub dostępności usługi dla innych organizacji.',
  'terms.availability.title': 'Dostępność i wsparcie',
  'terms.availability.body1':
    'Dbamy o wysoką dostępność i na bieżąco prowadzimy prace konserwacyjne i ulepszenia. Konkretne zobowiązania dotyczące poziomu usług (SLA), jeśli dotyczą Twojego planu, określa umowa o świadczenie usługi. Wsparcie jest udzielane za pośrednictwem',
  'terms.data.title': 'Twoje dane',
  'terms.data.body1':
    'Treści, które Twoja organizacja przechowuje w pakiecie, należą do Twojej organizacji. Pakiet opiera się na otwartych standardach (OIDC, JMAP, CalDAV, CardDAV, WebDAV), więc Twoje dane pozostają przenośne i możesz je zabrać ze sobą. Przetwarzanie danych osobowych opisuje strona',
  'terms.ip.title': 'Własność intelektualna',
  'terms.ip.body':
    'Oprogramowanie Sytue One jest oryginalnym dziełem Sytue i jest chronione odpowiednimi prawami własności intelektualnej. Zachowujesz własność treści, które Twoja organizacja przechowuje w pakiecie; przetwarzamy je wyłącznie w celu świadczenia usługi.',
  'terms.liability.title': 'Odpowiedzialność',
  'terms.liability.body':
    'Dokładamy wszelkich starań, aby usługa była niezawodna i bezpieczna. Obowiązujące gwarancje i ograniczenia odpowiedzialności określa umowa o świadczenie usługi; nic w tych warunkach nie wyłącza odpowiedzialności, której wyłączenia prawo nie dopuszcza.',
  'terms.contact.title': 'Zamówienia i kontakt',
  'terms.contact.body1':
    'W sprawie warunków umowy, cen dla organizacji lub dowolnych pytań o usługę napisz na adres',
  'terms.changes.title': 'Zmiany',
  'terms.changes.body':
    'Możemy aktualizować te warunki, aby odzwierciedlały zmiany w usłudze lub w przepisach. Przy istotnych zmianach poinformujemy Cię kanałami usługi, zanim wejdą w życie, i zaktualizujemy datę „ostatniej aktualizacji”.',
  'terms.law.title': 'Prawo właściwe',
  'terms.law.body':
    'Usługa podlega prawu Unii Europejskiej i prawu państwa dostawcy. Konkretną jurysdykcję dla rozstrzygania sporów określi ostateczny tekst. Niezależnie od tego zachowujesz prawo do wniesienia skargi do organu nadzorczego ds. ochrony danych.',
  'seo.org.description':
    'Sytue One: suwerenny europejski pakiet do pracy. Tożsamość, poczta, pliki, dokumenty, kalendarz, czat, wideorozmowy i PaaS, w 100% w UE.',
  'seo.org.slogan': 'Twoja produktywność, suwerenna i europejska.',
  'seo.software.description':
    'Suwerenny europejski pakiet do pracy: poczta (JMAP), pliki (WebDAV), wspólne dokumenty, kalendarz (CalDAV), kontakty (CardDAV), czat, wideorozmowy i PaaS. SSO z Sytue ID.',
  'seo.software.f1': 'Jednokrotne logowanie (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Poczta, pliki, dokumenty, kalendarz, kontakty, czat i wideorozmowy',
  'seo.software.f3': 'Platforma do wdrażania i zarządzanych danych',
  'seo.software.f4': 'Dane w 100% w UE (Scaleway)',
  'seo.offer.description': 'Bezpłatny okres próbny, bez karty.',
  'seo.downloads.description':
    'Natywne aplikacje pakietu Sytue One na komputer (macOS, Windows, Linux) i telefon (iOS, Android).',
  'home.pricing.personal.title': 'Darmowy',
  'home.pricing.personal.freeStorage': '5 GB dla jednej osoby',
  'home.pricing.personal.freeBody':
    'Poczta, pliki, zdjęcia, dokumenty, kalendarz, kontakty, notatki i pokoje. Bez karty i bez limitu czasu.',
  'home.pricing.personal.note':
    'Twoją organizacją jest Twój e-mail: bez administracji organizacją i bez ERP, a cała reszta w komplecie, łącznie z Sytue Admin do integracji i migracji.',
  'home.pricing.personal.cta': 'Utwórz darmowe konto',
  'grid.orgOnly': 'Tylko dla organizacji',
  'grid.enDesarrollo': 'W przygotowaniu',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na użytkownika',
  'home.pricing.paidBody':
    'Dla organizacji, a także dla pojedynczej osoby. Cały pakiet, z Sytue ERP i Sytue Admin do prowadzenia organizacji.',
  'home.pricing.thirdParty':
    'Każdy plan pozwala podłączyć własną przestrzeń dyskową: Google Drive, Microsoft OneDrive, zasobnik S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), serwer WebDAV, taki jak Nextcloud czy Internxt, albo Twój NAS we własnej siedzibie — bez otwartych portów, przez tunel Sytue. Kopie zapasowe i odzyskiwanie danych w podłączonych magazynach należą do klienta (Ciebie), a Sytue® jest zwolniona z wszelkiej odpowiedzialności za utratę danych w magazynach podłączonych do Sytue®.',
  'home.pricing.soon': 'Wkrótce',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na użytkownika',
  'home.pricing.enterprise.support': 'Ze wsparciem Premium.',
  'home.pricing.education': 'Placówki edukacyjne: 50% zniżki na Pro.',
};
