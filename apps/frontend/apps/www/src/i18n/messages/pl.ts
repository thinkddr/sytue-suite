/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const pl: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Przejdź do treści',
  'nav.office': 'Pakiet biurowy',
  'nav.breadcrumb': 'Ścieżka nawigacji',
  'nav.products': 'Produkty',
  'nav.sovereignty': 'Suwerenność',
  'nav.standards': 'Otwarte standardy',
  'nav.pricing': 'Cennik',
  'footer.office': 'Europejski pakiet biurowy',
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

  // --- Portada -----------------------------------------------------------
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
    'Umowa powierzenia, rejestr czynności przetwarzania, procedura obsługi żądań osób (DSR) i okresy przechowywania. Szyfrowanie w transmisji (TLS 1.3), w spoczynku oraz opcjonalny postkwantowy sejf end-to-end.',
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

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Poznaj',
  'product.mail.blurb': 'Prywatna, europejska poczta przez JMAP — bez śledzenia i bez reklam.',
  'product.drive.blurb': 'Pliki i współpraca pod Twoją własną marką.',
  'product.docs.blurb': 'Wspólne dokumenty ze stylami, rysunkami, odwołaniami i eksportem PDF.',
  'product.calendar.blurb': 'Kalendarz CalDAV połączony z resztą pakietu.',
  'product.contacts.blurb': 'Kontakty CardDAV udostępnione w całej organizacji.',
  'product.notes.blurb': 'Notesy, dziennik, zadania i rysowanie rysikiem — szyfrowane i offline.',
  'product.photos.blurb': 'Galeria zdjęć i nieniszczący edytor obrazów z warstwami i wektorami.',
  'product.rooms.blurb': 'Szyfrowane kanały, wiadomości i wideorozmowy zespołu w jednym miejscu.',
  'product.cast.blurb':
    'Wideo na żądanie i transmisje na żywo: przesyłaj, nadawaj i udostępniaj, w UE.',
  'product.pages.blurb':
    'Strony internetowe i sklepy online dla Twojej firmy, zaprojektowane po Twojemu i publikowane w UE.',
  'product.bases.blurb': 'Interaktywne raporty, dane zewnętrzne i wspólne tabele, w UE.',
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

  // --- Fichas de producto -------------------------------------------------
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
  'product.mail.p1':
    'Szybka skrzynka z wątkami, etykietami, filtrami, odkładaniem i zapisanymi wyszukiwaniami.',
  'product.mail.p2': 'Podłącz konta zewnętrzne (Gmail, Outlook, Yahoo, iCloud, IMAP i POP3).',
  'product.mail.p3': 'Opcjonalny postkwantowy sejf, załączniki z Drive i łączenie z Calendar.',
  'product.mail.p4':
    'Szyfrowanie w transmisji (TLS 1.3). Infrastruktura Sytue znajduje się w UE. Lokalizacja usług zewnętrznych zależy od ich dostawcy.',
  'product.drive.tagline': 'Twoje pliki i współpraca pod marką Twojej organizacji.',
  'product.drive.standard': 'WebDAV (otwarty standard)',
  'product.drive.p1':
    'Przesyłanie, porządkowanie i udostępnianie kontrolowanymi linkami (uprawnienia i ważność).',
  'product.drive.p2': 'Szyfrowany postkwantowo sejf po stronie klienta, otwierany Twoim Sytue ID.',
  'product.drive.p3': 'Podłącz własny magazyn: Google Drive, OneDrive, S3, WebDAV lub swój NAS.',
  'product.drive.p4':
    'Magazyn S3 w europejskich regionach, z wbudowanymi podglądami i narzędziami PDF.',
  'product.docs.tagline':
    'Dokumenty ze wspólną edycją w czasie rzeczywistym, pełnym składem i otwartymi formatami.',
  'product.docs.standard': 'Formaty ODF/OOXML i wspólna edycja w czasie rzeczywistym',
  'product.docs.p1':
    'Pisz wspólnie, z obecnością na żywo, komentarzami w wątkach i śledzeniem zmian.',
  'product.docs.p2': 'Własne style, sekcje strony, równania, rysunki i odwołania.',
  'product.docs.p3': 'Szablony organizacji, motywy marki i dostępny eksport PDF/UA-1.',
  'product.docs.p4':
    'Otwieraj pliki Word i OpenDocument; wszystko zapisane w Twoim europejskim Drive.',
  'product.calendar.tagline': 'Twój kalendarz połączony z resztą pakietu.',
  'product.calendar.standard': 'CalDAV (otwarty standard)',
  'product.calendar.p1':
    'Widoki dnia, kilku dni, tygodnia, miesiąca i planu z drugą strefą czasową.',
  'product.calendar.p2':
    'Wydarzenia cykliczne, ostrzeżenia o kolizjach, wspólna dostępność i natywne przypomnienia.',
  'product.calendar.p3': 'Twórz wydarzenia prosto z wiadomości w Mail lub z notatki.',
  'product.calendar.p4': 'Działa z każdym klientem CalDAV.',
  'product.contacts.tagline': 'Kontakty Twojej organizacji, wspólne i przenośne.',
  'product.contacts.standard': 'CardDAV (otwarty standard)',
  'product.contacts.p1': 'Wspólna książka adresowa w całej organizacji, z ostatnimi interakcjami.',
  'product.contacts.p2': 'Import i eksport w formatach vCard i CSV.',
  'product.contacts.p3': 'Scalaj duplikaty bez utraty danych i wykrywaj niepełne karty.',
  'product.contacts.p4': 'Działa z każdym klientem CardDAV.',
  'product.notes.tagline': 'Wszystko, co chcesz zachować, w jednym miejscu i w Twoich rękach.',
  'product.notes.standard': 'Własny model na otwartych standardach (własne REST API)',
  'product.notes.p1':
    'Zagnieżdżone notesy, dziennik, wspólne zadania i widoki: swobodny, kolumny lub lista.',
  'product.notes.p2':
    'Edytor blokowy, rysowanie rysikiem i linki do Drive, Docus, Calendar, Rooms i innych notatek.',
  'product.notes.p3': 'Szyfrowanie end-to-end: Twój klucz nigdy nie opuszcza urządzenia.',
  'product.notes.p4':
    'Notowanie offline i pełna kontrola nad tym, co trafia do wyszukiwania w pakiecie.',
  'product.rooms.tagline': 'Kanały, wiadomości i wideorozmowy zespołu w jednym.',
  'product.rooms.standard': 'Wiadomości szyfrowane end-to-end (Matrix) i rozmowy WebRTC (LiveKit)',
  'product.rooms.p1':
    'Szyfrowane end-to-end kanały, wiadomości bezpośrednie i czaty między organizacjami.',
  'product.rooms.p2': 'Wideorozmowy i wiadomości głosowe wbudowane w każdy kanał.',
  'product.rooms.p3':
    'Wzmianki, przypomnienia, zapisane odpowiedzi i ujednolicone powiadomienia pakietu.',
  'product.rooms.p4':
    'Przeszukiwalna historia, czytanie offline i integracja z Drive w całym Sytue One.',
  'product.cloud.p4': 'Własne domeny z automatycznym TLS.',
  'product.cloud.p3': 'Zarządzany magazyn S3 i funkcje.',
  'product.cloud.p2': 'Baza Postgres z automatycznym REST API.',
  'product.cloud.p1': 'Podgląd dla każdego PR i natychmiastowe wycofanie.',
  'product.cloud.standard': 'PaaS natywny dla Kubernetes',
  'product.cloud.tagline': 'Twój kod wdrożony, a dane zarządzane w Unii Europejskiej.',
  'product.id.tagline': 'Jedna tożsamość dla całego pakietu. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (otwarty standard)',
  'product.id.p1':
    'Jednokrotne logowanie we wszystkich produktach — otwiera też zaszyfrowany sejf.',
  'product.id.p2':
    'Klucze dostępu (WebAuthn), MFA przez TOTP i logowanie zweryfikowanym telefonem.',
  'product.id.p3': 'Automatyczne udostępnianie kont (SCIM) i federacja SAML z Twojego katalogu.',
  'product.id.p4': 'Profil, sesje, samoobsługowy eksport danych i kontrola konta w jednym miejscu.',
  'product.one.tagline': 'Całe Sytue One o jedno kliknięcie, przez te same drzwi.',
  'product.one.standard': 'Jedno logowanie (Sytue ID) dla całego pakietu',
  'product.one.p1':
    'Konfigurowalny program uruchamiający z Twoimi aplikacjami, licznikami nieprzeczytanych i podłączonymi narzędziami.',
  'product.one.p2':
    'Wyszukiwanie w całym pakiecie i paleta poleceń (⌘K) z filtrami i kalkulatorem.',
  'product.one.p3':
    'Dzisiejsze spotkania z linkami do dołączenia, nieprzeczytana poczta, zegary świata, limit przestrzeni i ostatnia praca.',
  'product.one.p4': 'Natywne aplikacje na komputer i telefon, działające też offline bez konta.',
  'product.sheets.tagline': 'Liczby, które mają sens, w arkuszu, który pracuje z Tobą.',
  'product.sheets.standard': 'Formaty ODF/OOXML i wspólna edycja w czasie rzeczywistym',
  'product.sheets.p1': 'Ponad 850 formuł, menedżer nazw, szybka analiza i inspekcja formuł.',
  'product.sheets.p2':
    'Pobieraj i przekształcaj dane zewnętrzne z baz SQL, API i Sytue Dashboards.',
  'product.sheets.p3':
    'Zaawansowane tabele przestawne, osie czasu, fragmentatory i ponad 15 typów wykresów.',
  'product.sheets.p4': 'Eksport do ODS, XLSX i PDF; otwieranie plików Excel.',
  'product.slides.tagline': 'Opowiedz historię; slajd nadąży.',
  'product.slides.standard': 'Formaty ODF/OOXML i wspólna edycja w czasie rzeczywistym',
  'product.slides.p1': 'Własne motywy, układy i wzorce slajdów z marką Twojej organizacji.',
  'product.slides.p2':
    'Widok prezentera z notatkami, wskaźnikiem laserowym, pisakiem na żywo i transmisją przez Cast.',
  'product.slides.p3': '62 kształty, łączenie wektorów, efekty, wykresy, SmartArt i równania.',
  'product.slides.p4': 'Eksport do ODP, PPTX i PDF; otwieranie plików PowerPointa.',
  'product.pdf.tagline': 'PDF od początku do końca, w przeglądarce i natywnych aplikacjach.',
  'product.pdf.standard':
    'PDF (ISO 32000) ze standardowymi adnotacjami, formularzami i podpisem eIDAS',
  'product.pdf.p1': 'Wygodnie czytaj, zakreślaj, komentuj, rysuj, mierz i porównuj dokumenty.',
  'product.pdf.p2':
    'Podpisuj swoim certyfikatem, proś o podpisy zewnętrzne i weryfikuj unieważnienia.',
  'product.pdf.p3':
    'Wizualny organizer stron: scalanie, dzielenie, przeplatanie, broszura, kadrowanie i znak wodny.',
  'product.pdf.p4': 'Formularze, trwałe zaczernianie, OCR, hasła i pełna obsługa lokalnego sejfu.',
  'product.console.tagline': 'Zarządzaj pakietem z jednego ekranu.',
  'product.console.standard': 'SCIM, SAML i OpenID Connect (otwarte standardy)',
  'product.console.p1':
    'Osoby, grupy statyczne i dynamiczne, role oraz uprawnienia do modułów ERP.',
  'product.console.p2': 'SSO z Twoim dostawcą, udostępnianie SCIM i zasady dostępu zewnętrznego.',
  'product.console.p3':
    'Reguły dostępu warunkowego, zaufane urządzenia i dostęp uprzywilejowany z zatwierdzaniem.',
  'product.console.p4':
    'Rejestr RODO, blokady prawne i dziennik audytu eksportowalny do Twojego SIEM.',
  'product.erp.tagline': 'Cały ERP, z katalogiem modeli jako plikiem danych.',
  'product.erp.standard': 'Księgowość podwójna, katalog modeli w JSON i jedno REST API',
  'product.erp.p1':
    'Dwadzieścia cztery moduły i trzydzieści sześć modeli: kontakty, sprzedaż, zakupy, magazyn, produkcja, fakturowanie, księgowość, projekty i kadry.',
  'product.erp.p2':
    'Łańcuch VERI*FACTU, e-faktury Facturae i UBL, bankowość Norma 43 i wbudowany punkt sprzedaży (POS).',
  'product.erp.p3':
    'Kwoty są zapisywane w pełnych centach, nigdy jako liczby zmiennoprzecinkowe, a bilans pilnuje baza danych.',
  'product.erp.p4':
    'Zaksięgowane zapisy są nienaruszalne: koryguje się je kolejnym zapisem, i to odróżnia księgę główną od arkusza.',
  'product.one.f1':
    'Konfigurowalny program uruchamiający ze wszystkimi aplikacjami pakietu (zmiana kolejności, ukrywanie, liczniki) i narzędziami zewnętrznymi organizacji.',
  'product.one.f2':
    'Szybkie działania: napisz e-mail, nowy dokument, prześlij do Drive, utwórz wydarzenie, kontakt, notatkę lub kanał.',
  'product.one.f3':
    'Strona startowa ze spotkaniami i odliczaniem, planem na jutro i tydzień, nieprzeczytaną pocztą, zegarami świata i zużyciem przestrzeni.',
  'product.one.f4':
    'Globalne wyszukiwanie i paleta poleceń (⌘K / Ctrl+K) z filtrami aplikacji i daty, ostatnimi wyszukiwaniami, poleceniami portalu i kalkulatorem.',
  'product.one.f5':
    'Ostatnia aktywność w całym pakiecie z przypinaniem i usuwaniem oraz wyszukiwaniem i filtrami w Aktywności.',
  'product.one.f6':
    'Centrum powiadomień wspólne dla wszystkich Twoich organizacji, z wyszukiwaniem, grupowaniem powtórek, zbiorczym oznaczaniem i statusem z wygasaniem.',
  'product.one.f7':
    'Samoobsługowy kreator „Przenieś swoje dane” do importu poczty, plików, kalendarza i kontaktów z Google Workspace lub Microsoft 365.',
  'product.one.f8':
    'Jedno logowanie odblokowuje postkwantowy sejf w Drive, Mail, Photos, Notepads i Rooms.',
  'product.one.f9':
    'Podłącz urządzenia: profil dla iPhone’a i Maca, Androida i komputera w dwóch krokach.',
  'product.one.f10':
    'Natywne aplikacje na komputer i telefon z interaktywnymi widżetami systemu, automatycznymi aktualizacjami i pełnym trybem offline bez konta.',
  'product.one.f11': 'Asystent powitalny, który przygotowuje organizację bez instrukcji.',
  'product.mail.f1':
    'Wątki rozmów z czytaniem, odpowiadaniem, przekazywaniem jako załącznik, wyszukiwaniem w wątku i wydrukiem całego wątku.',
  'product.mail.f2':
    'Foldery, kolorowe etykiety, ważne adresy, ostatnie i zapisane wyszukiwania oraz operatory (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatyczne reguły dla nowej lub istniejącej poczty, odkładanie, wyciszanie wątków, przypinanie rozmów i przypomnienia o braku odpowiedzi.',
  'product.mail.f4':
    'Zaplanowane wysyłanie (z opcją wyślij teraz), „Cofnij wysłanie”, wyślij i zarchiwizuj oraz kolejka redagowania offline.',
  'product.mail.f5':
    'Wiele podpisów, zapisane szablony odpowiedzi, aliasy adresów i automatyczna odpowiedź urlopowa.',
  'product.mail.f6': 'Wspólne i delegowane skrzynki z uprawnieniami do odczytu i wysyłania.',
  'product.mail.f7':
    'Edytor tekstu sformatowanego z załącznikami z Drive bez duplikowania plików, zmniejszaniem zdjęć, przeciąganiem i ostrzeżeniem o zewnętrznych adresach.',
  'product.mail.f8':
    'Treści zdalne domyślnie blokowane, licznik trackerów, ostrzeżenia przed zwodniczymi linkami i wypisywanie z list jednym kliknięciem.',
  'product.mail.f9':
    'Weryfikacja pochodzenia poczty (SPF, DKIM, DMARC) i podpisanych wiadomości (PGP i S/MIME); podgląd nagłówków i źródła (.eml).',
  'product.mail.f10':
    'Opcjonalna skrzynka w postkwantowym sejfie z operatorami wyszukiwania, regułami i integracją z Drive.',
  'product.mail.f11':
    'Konta zewnętrzne w Mail: podłącz Gmail, Outlook, Yahoo, iCloud, IMAP i POP3 obok swojej skrzynki Sytue.',
  'product.mail.f12':
    'Dostęp także z Thunderbirda, Outlooka, Apple Mail lub telefonu z hasłami aplikacji.',
  'product.mail.f13':
    'Podgląd załączników bez pobierania, pobranie wszystkich jako ZIP i kopiowanie kodów weryfikacyjnych jednym kliknięciem.',
  'product.mail.f14':
    'Adresy jako znaczniki z Contacts pod ręką, automatyczne UDW przy wielu osobach i ostrzeżenie, gdy napiszesz „w załączniku” bez załącznika.',
  'product.mail.f15':
    'Porządek w skrzynce: usuń całą pocztę z jednego adresu, sprawdź, co zajmuje najwięcej miejsca, i przenoś lub pobieraj zbiorczo.',
  'product.mail.f16':
    'Reguły prosto z otwartego e-maila, opróżnianie kosza jednym ruchem, widok kompaktowy i skróty klawiszowe pod „?”.',
  'product.drive.f1':
    'Mój dysk, dyski zespołów, udostępnione mi, przypięte foldery, ostatnie, ulubione i przeszukiwalny kosz z przywracaniem zbiorczym.',
  'product.drive.f2':
    'Przesyłanie przeciągnięciem lub wklejeniem, obsługa konfliktów nazw, anulowanie przesyłania, cofanie przenoszenia/zmiany nazwy i operacje zbiorcze.',
  'product.drive.f3':
    'Linki udostępniania z dwoma poziomami (podgląd lub edycja), hasłem i ważnością oraz etykiety poufności blokujące niechciane linki publiczne.',
  'product.drive.f4': 'Historia wersji z przywracaniem i porównywaniem wersji obok siebie.',
  'product.drive.f5':
    'Wbudowane podglądy bez pobierania: obrazy z powiększeniem, obrotem i pokazem, sformatowany Markdown, tabele CSV, PDF oraz podgląd i rozpakowanie ZIP.',
  'product.drive.f6':
    'Twórz i edytuj pliki tekstowe na miejscu lub otwieraj dokumenty biurowe w Docus, Calcus, Diapos i CertiPDF.',
  'product.drive.f7':
    'Porządkuj strony PDF prosto z Drive: wybieranie, zmiana kolejności, usuwanie, obracanie, numeracja, znak wodny, nagłówki i stopki.',
  'product.drive.f8':
    'Postkwantowy sejf szyfrowany po stronie klienta (age-MLKEM768-X25519), odblokowywany raz przez Sytue ID i wspólny dla pakietu.',
  'product.drive.f9':
    'Podłącz własny magazyn: Google Drive, Microsoft OneDrive, zasobniki S3, WebDAV lub lokalny NAS przez tunel Sytue.',
  'product.drive.f10':
    'Narzędzia przestrzeni: filtrowanie po typie pliku, rozmiary folderów, wyszukiwarka duplikatów, największe pliki i eksport listy folderu do CSV.',
  'product.drive.f11':
    'Udostępnij na kanale Rooms, dołącz w Mail bez duplikowania pliku lub prześlij kopię wideo prosto do Sytue Cast.',
  'product.drive.f12':
    'Dostęp WebDAV i natywny klient na komputer zintegrowany z systemowym menedżerem plików.',
  'product.drive.f13': 'Magazyn S3 w europejskich regionach, z Twoim limitem zawsze na widoku.',
  'product.drive.f14': 'Kolejka offline w natywnej aplikacji i wyszukiwanie w całym pakiecie.',
  'product.docs.f1':
    'Wspólna edycja w czasie rzeczywistym z obecnością na żywo, panelem Aktywności i bezpośrednimi rozmowami głosowymi lub wideo z dokumentu.',
  'product.docs.f2':
    'Wstążka z kartami: Narzędzia główne, Wstawianie, Układ, Odwołania, Korespondencja i Recenzja.',
  'product.docs.f3':
    'Własne style akapitowe i znakowe, kapitaliki, odstępy między znakami, obramowanie i cieniowanie, style podkreślenia, podwójne przekreślenie i efekty tekstu.',
  'product.docs.f4':
    'Pełny skład strony: sekcje z własnym papierem i marginesami, nagłówki i stopki pierwszej i parzystych stron, strony tytułowe, inicjały, numery wierszy, dzielenie wyrazów i znaki formatowania (¶).',
  'product.docs.f5':
    'Edytor rysunków wektorowych, 62 kształty Office (28 z żółtymi uchwytami i gradientami), SmartArt, wykresy, pola tekstowe z zawijaniem oraz jasność, kontrast i barwienie obrazów.',
  'product.docs.f6':
    'Tabele z galerią 24 stylów, sortowaniem, zamianą tekstu na tabelę i odwrotnie oraz osadzaniem raportów Power BI.',
  'product.docs.f7':
    'Edytor równań, zakładki, linki wewnętrzne, zwijany konspekt, spisy treści, ilustracji i tabel, przypisy dolne oraz cytaty MLA, Chicago, ISO 690 i IEEE.',
  'product.docs.f8': 'Korespondencja: korespondencja seryjna dla listów, kopert i etykiet.',
  'product.docs.f9':
    'Komentarze w wątkach, śledzenie zmian, porównywanie dwóch wersji obok siebie i sekcje chronione na osobę.',
  'product.docs.f10':
    'Pisanie i dostępność: znajdź i zamień z wyrażeniami regularnymi, autokorekta, cel liczby słów, czytelność, tryb skupienia, czytanie na głos i kontroler dostępności.',
  'product.docs.f11':
    'Szablony organizacji z wersjonowaniem, bloki wielokrotnego użytku, motywy marki odświeżane jednym kliknięciem i linki publiczne z hasłem i ważnością.',
  'product.docs.f12':
    'Opcjonalny asystent AI do przeredagowania, tłumaczenia lub streszczania, tylko jeśli Twoja organizacja go włączy.',
  'product.docs.f13':
    'Eksport do ODT, DOCX, dostępnego PDF/UA-1, HTML i Markdown; otwieranie plików Word i OpenDocument z Drive.',
  'product.docs.f14': 'Nagłówki, stopki, własna numeracja stron, symbole i znaki wodne.',
  'product.docs.f15': 'Automatyczny zapis w Twoim europejskim Drive, z pełną historią wersji.',
  'product.sheets.f1':
    'Ponad 850 formuł z pomocą kontekstową, natychmiastowym przeliczaniem i menedżerem nazw (zakres skoroszytu lub arkusza).',
  'product.sheets.f2':
    'Inspekcja formuł: pokazywanie formuł, śledzenie poprzedników i zależności, szacowanie krok po kroku, okno czujki, dzielenie okien i Przejdź do specjalnie.',
  'product.sheets.f3':
    'Formatowanie: style komórek, formatowanie warunkowe (średnie, daty, ikony, paski), podkreślenie podwójne i księgowe, obrót tekstu, dopasowanie do szerokości i formaty regionalne.',
  'product.sheets.f4':
    'Narzędzia danych: Szybka analiza (Ctrl+Q), wypełnianie błyskawiczne na przykładach, serie, arkusz prognozy, konsolidacja, statystyki kolumn, pola wyboru i poprawność danych.',
  'product.sheets.f5':
    'Osobiste nazwane widoki filtrów, filtr zaawansowany z kryteriami, sortowanie wielokolumnowe oraz sortowanie i filtrowanie po kolorze lub ikonie.',
  'product.sheets.f6':
    'Wykresy: kaskadowy, histogram, Pareto, lejkowy, pudełkowy, mapa drzewa, pierścieniowo-hierarchiczny, bąbelkowy, giełdowy, przestawny, wykresy mini, linie trendu, słupki błędów i oś pomocnicza.',
  'product.sheets.f7':
    'Tabele przestawne z polami i elementami obliczeniowymi, grupowaniem, różnicami, rankingami, osiami czasu, fragmentatorami i drążeniem szczegółów.',
  'product.sheets.f8':
    'Dane zewnętrzne: pobieraj, przekształcaj krok po kroku i odświeżaj dane z PostgreSQL, MySQL, MariaDB, SQL Server, REST API i Sytue Dashboards.',
  'product.sheets.f9':
    'Solver do wyznaczania wartości spełniającej cel oraz skrypty użytkownika i makra.',
  'product.sheets.f10':
    'Kształty i obrazy w arkuszu: 62 kształty Office z żółtymi uchwytami, gradienty, odbicie, poświata, faza i korekty obrazu.',
  'product.sheets.f11':
    'Chronione arkusze z zakresami edytowalnymi na osobę, komentarze przypięte do komórek i współpraca w czasie rzeczywistym z obecnością.',
  'product.sheets.f12':
    'Ustawienia wydruku: obszar wydruku, powtarzane wiersze/kolumny tytułów, marginesy, format papieru i skalowanie do stron.',
  'product.sheets.f13':
    'Wyszukiwanie w całym skoroszycie, podświetlanie aktywnego wiersza i kolumny oraz ukrywanie i pokazywanie arkuszy.',
  'product.sheets.f14': 'Eksport do ODS, XLSX i PDF; otwieranie plików Excel i Calc z Drive.',
  'product.slides.f1':
    'Własne motywy i palety z marką Twojej organizacji, własne układy slajdów, edycja wzorca slajdów i ostrzeżenia o kontraście.',
  'product.slides.f2':
    '62 kształty Office z żółtymi uchwytami, łączenie kształtów i rysowanie odręczne, gradienty, SmartArt, wykresy, łączniki i równania.',
  'product.slides.f3':
    'Efekty dla kształtów, obrazów i tekstu: cienie zewnętrzne i wewnętrzne, poświata, miękkie krawędzie, odbicie, faza, efekty tekstu, przycinanie/podmiana i jasność/kontrast/barwienie.',
  'product.slides.f4':
    'Galeria 24 stylów tabel, nazwane sekcje na pasku slajdów, widok konspektu i ponowne używanie slajdów z innych prezentacji z sekcjami i komentarzami.',
  'product.slides.f5':
    'Osadzone wideo i audio z przycinaniem w aplikacji, wielojęzyczne napisy WebVTT i narracja głosowa dla poszczególnych slajdów.',
  'product.slides.f6':
    'Prezentacja pełnoekranowa z widokiem prezentera, pauzą stopera, wskaźnikiem laserowym (L), pisakiem i gumką (D/E) oraz siatką slajdów (G).',
  'product.slides.f7':
    'Niestandardowe pokazy slajdów, próba tempa, animacje i przejścia (ścieranie, zakrywanie, odkrywanie, podział, prostokąt) z czasem trwania i opóźnieniem.',
  'product.slides.f8':
    'Prezentuj na żywo przez Sytue Cast, planując transmisję i synchronizując aktywny slajd.',
  'product.slides.f9':
    'Współpraca w czasie rzeczywistym z obecnością, komentarzami przypiętymi do slajdu, globalnym cofaniem/ponawianiem i rozmowami prosto z prezentacji.',
  'product.slides.f10':
    'Chroń slajdy, obiekty lub wzorzec slajdów przed zmianami, z hasłem lub bez.',
  'product.slides.f11':
    'Kontroler dostępności obejmujący slajdy i wzorzec, znajdź i zamień w notatkach prelegenta oraz wydruk materiałów informacyjnych lub stron notatek.',
  'product.slides.f12':
    'Eksport do ODP, PPTX i PDF; otwieranie plików PowerPoint i Impress z Drive.',
  'product.slides.f13': 'Automatyczny zapis z pełną historią wersji.',
  'product.pdf.f1':
    'Szybka przeglądarka z konspektem, miniaturami, podświetlanym wyszukiwaniem, powrotem do miejsca, wznawianiem lektury, trybem nocnym i sepią, autoprzewijaniem i trybem prezentacji.',
  'product.pdf.f2':
    'Adnotacje: zakreślanie, podkreślanie, przekreślanie, komentarze w wątkach, rysowanie odręczne, kształty, strzałki, własne pieczątki oraz obrys, wypełnienie i krycie.',
  'product.pdf.f3':
    'Pola tekstowe, pomiary odległości i powierzchni, zrzuty obszarów i wyodrębnianie obrazów.',
  'product.pdf.f4': 'Formularze: wypełniaj istniejące pola lub twórz i edytuj własne.',
  'product.pdf.f5':
    'Podpis cyfrowy: podpisuj certyfikatem systemowym (w tym kwalifikowaną pieczęcią) i proś o podpisy osoby z organizacji i spoza niej.',
  'product.pdf.f6':
    'Panel weryfikacji podpisów z opcjonalnym sprawdzaniem unieważnień OCSP/CRL i obsługą Zaufanej Listy UE.',
  'product.pdf.f7':
    'Trwałe zaczernianie: zaznaczona treść znika z samego pliku, a nie tylko z widoku.',
  'product.pdf.f8':
    'Wizualny organizer stron: scalanie, dzielenie na pliki, wyodrębnianie, usuwanie, zmiana kolejności, obracanie, przeplatanie, podział stron podwójnych, kilka na arkusz i układ broszury.',
  'product.pdf.f9':
    'Wizualne kadrowanie lub automatyczne przycinanie białych marginesów, numeracja stron (także Bates), nagłówki, stopki, znaki wodne, tła i edytowalne metadane.',
  'product.pdf.f10':
    'Porównywanie dwóch plików PDF obok siebie i selektywne drukowanie wybranych stron.',
  'product.pdf.f11':
    'Warstwa tekstowa OCR umożliwiająca wyszukiwanie w skanach PDF (gdy Twoja organizacja włączy Sytue AI).',
  'product.pdf.f12': 'Dokumenty chronione hasłem i szczegółowe uprawnienia.',
  'product.pdf.f13': 'Czytanie na głos z regulacją głosu i cofanie ostatnich zmian.',
  'product.pdf.f14':
    'Pełna lokalna obsługa plików PDF z zaszyfrowanego sejfu Drive: ochrona, zaczernianie, podpisywanie, porównywanie i poświadczanie bez opuszczania urządzenia.',
  'product.calendar.f1':
    'Widoki miesiąca, tygodnia, 2–6 dni, dnia i planu, z kropkami w minikalendarzu, przyciskiem „Dziś”, formatem 12/24 h, wyborem pierwszego dnia tygodnia i autoodświeżaniem.',
  'product.calendar.f2': 'Druga strefa czasowa wyświetlana obok Twojego głównego harmonogramu.',
  'product.calendar.f3':
    'Elastyczne powtarzanie (codziennie, co tydzień, co miesiąc co N lub według dnia miesiąca); edycja tylko tego, tego i kolejnych albo wszystkich.',
  'product.calendar.f4':
    'Przypomnienia z odkładaniem, przycisk „Dołącz do spotkania” i natywne alerty systemu działające przy zamkniętej aplikacji (także dla wspólnych kalendarzy).',
  'product.calendar.f5':
    'Zaproszenia z odpowiedziami (będę, może, nie), wklejanie wielu adresów z podpowiedziami Contacts i ukrywanie odrzuconych wydarzeń.',
  'product.calendar.f6':
    '„Znajdź termin” wolny dla zaproszonych osób, status wolny/zajęty, ostrzeżenia o kolizjach i udostępniana dostępność.',
  'product.calendar.f7': 'Sale i zasoby do rezerwacji z dostępnością w czasie rzeczywistym.',
  'product.calendar.f8':
    'Wspólne kalendarze z uprawnieniami, zestawy kalendarzy, kalendarz domyślny i kalendarze udostępnione Tobie.',
  'product.calendar.f9':
    'Subskrypcja kalendarzy zewnętrznych (ICS), import plików .ics, wiele kalendarzy z kolorami i kolory pojedynczych wydarzeń.',
  'product.calendar.f10':
    'Szablony wydarzeń, szybkie tworzenie, szybkie czasy trwania, klikalne linki i tworzenie wydarzeń prosto z Mail lub Notepads.',
  'product.calendar.f11':
    'Duplikuj wydarzenie lub skopiuj je na inny dzień czy do innego kalendarza, wyeksportuj jako .ics albo do kalendarza systemowego.',
  'product.calendar.f12': 'Wydrukuj swój plan lub zapisz go jako PDF.',
  'product.calendar.f13': 'Działa z każdym klientem CalDAV: Apple Calendar, Thunderbird i innymi.',
  'product.calendar.f14': 'Kolejka offline i systemowe widżety kalendarza na komputer i telefon.',
  'product.contacts.f1':
    'Książki adresowe, w tym wspólny katalog Twojej organizacji oraz grupowanie według organizacji.',
  'product.contacts.f2':
    'Pełna karta: telefony, e-maile, adresy, organizacja, urodziny, rocznice, szybkie notatki z datą, relacje i zdjęcie.',
  'product.contacts.f3':
    'Panel ostatnich interakcji z ostatnimi e-mailami i wydarzeniami z Calendar z tą osobą oraz osobami z tej samej organizacji.',
  'product.contacts.f4':
    'Etykiety (tworzone w locie podczas oznaczania), ulubione i ostatnio przeglądane kontakty.',
  'product.contacts.f5':
    'Wykrywanie i scalanie duplikatów bez utraty danych, ostrzeżenie przy tworzeniu istniejącej osoby i filtr niepełnych kart.',
  'product.contacts.f6':
    'Import i eksport vCard i CSV; duplikuj, kopiuj kartę lub link, udostępnij e-mailem albo wyeksportuj pojedynczy kontakt.',
  'product.contacts.f7':
    'Działania zbiorcze: kopiowanie adresów e-mail, podgląd telefonów lub zaplanowanie spotkania dla zaznaczenia oraz kosz z odzyskiwaniem.',
  'product.contacts.f8':
    'Natychmiastowe wyszukiwanie z operatorami, sortowanie według nazwiska i autouzupełnianie podczas pisania w Mail i Calendar.',
  'product.contacts.f9': 'Działa z każdym klientem CardDAV.',
  'product.contacts.f10':
    'Nadchodzące urodziny i rocznice z Twojej książki adresowej, dodawane do Calendar jednym kliknięciem.',
  'product.contacts.f11':
    'Utwórz spotkanie, wyślij SMS lub skopiuj adres e-mail bez opuszczania karty.',
  'product.contacts.f12': 'Klikalne relacje otwierające bezpośrednio powiązany kontakt.',
  'product.contacts.f13':
    'Dostępne offline na komputerze i telefonie, z opcjonalną synchronizacją z Sytue.',
  'product.notes.f1':
    'Zagnieżdżone notesy z ikoną, kolorem, ulubionymi i archiwum; cztery widoki: swobodne płótno, kolumny, lista i tablica etykiet.',
  'product.notes.f2':
    'Dziennik z widokami dnia, tygodnia i miesiąca, „Tego dnia” z poprzednich lat, wbudowanym planem z Calendar i składnią szybkiego zapisu.',
  'product.notes.f3':
    'Wspólny widok Zadań ze wszystkich notesów (do zrobienia, ukończone, anulowane, odkładanie, przenoszenie z podzadaniami) i cykliczne przypomnienia przy zamkniętej aplikacji.',
  'product.notes.f4':
    'Edytor blokowy z menu „/” i „+”: ramki, zwijane sekcje, statusy, decyzje, daty, kolumny, kod z kolorowaniem składni, obrazy i pliki.',
  'product.notes.f5':
    'Rysowanie odręczne w dowolnej notatce z Apple Pencil, S Pen i innymi rysikami (nacisk, gumka, podwójne stuknięcie), zapisane jako PNG z edytowalnymi pociągnięciami.',
  'product.notes.f6':
    'Dwanaście typów notatek: tekst, zadania, linki, kolor, obraz i żywe odwołania do Drive, Docus, Calendar, Rooms i innych notatek.',
  'product.notes.f7':
    'Linki wiki „[[”, wzmianki „@”, linki zwrotne, Markdown w locie, szybkie obliczenia „=”, wybór emoji („:”) i uchwyty do przestawiania lub konwersji bloków.',
  'product.notes.f8':
    'Sortowalne tabele z nagłówkami, sumami, scalaniem komórek i kopiowaniem/wklejaniem CSV oraz pola wyboru klikalne bez otwierania edytora.',
  'product.notes.f9':
    'Skupienie na pisaniu: szerokość czytania, tryb skupienia, cel słów, spis treści, czas czytania, znajdź i zamień w notatce lub notesie i własne szablony.',
  'product.notes.f10':
    'Narzędzia notatek: łączenie notatek, podział według nagłówków, zamiana pól wyboru na zadania, porównywanie wersji, ochrona i kopiowanie jako Markdown.',
  'product.notes.f11':
    'Widoczność każdego notesu: prywatny, osobisty, organizacji lub publiczny link.',
  'product.notes.f12':
    'Szyfrowanie end-to-end poufnych notesów odblokowywane z Sytue ID plus blokada po bezczynności: Sytue nie może ich odczytać.',
  'product.notes.f13':
    'To Ty decydujesz, które notesy trafiają do wyszukiwania w pakiecie, z filtrami i ostatnimi wyszukiwaniami.',
  'product.notes.f14':
    'Eksportuj cały notes lub pojedynczą notatkę do HTML, PDF, Markdown i innych formatów; importuj kopie zapasowe.',
  'product.notes.f15':
    'Udostępnij notatkę na kanale Rooms, upuść lub wklej, aby utworzyć notatkę, i przenoś lub duplikuj notesy.',
  'product.notes.f16': 'Pełna kolejka zapisu offline i czytanie otwartych notesów.',
  'product.photos.tagline':
    'Twoje zdjęcia i pełny nieniszczący edytor obrazów, bez opuszczania Europy.',
  'product.photos.standard':
    'Oryginały w Sytue Drive; wspólny silnik edycji w przeglądarce i aplikacjach natywnych',
  'product.photos.p1':
    'Oś czasu według dnia, miesiąca lub roku, albumy, porównywanie obok siebie i szyfrowana end-to-end galeria.',
  'product.photos.p2':
    'Nieniszczące warstwy, grupy, maski, tryby mieszania, efekty warstw, korekty i filtry na żywo.',
  'product.photos.p3':
    'Pełny retusz, skraplanie, malowanie własnymi pędzlami i ABR, siatka deformacji, projekcja 360° i pióro wektorowe.',
  'product.photos.p4':
    'Każda zmiana to przepis: oryginał w Drive pozostaje nietknięty, z rozgałęzioną historią i migawkami.',
  'product.photos.f1':
    'Oś czasu wg dnia, miesiąca lub roku ze skokiem do daty, wyrównanym układem, wielokrotnym wyborem, wspomnieniami, szukaniem duplikatów i porównaniem 2–10 zdjęć.',
  'product.photos.f2':
    'Albumy (tworzenie, zmiana nazwy, przypinanie, szukanie, sortowanie, okładka), pełnoekranowy pokaz slajdów, opcjonalne opisy alt i sugestie albumów AI oraz kosz z przywracaniem.',
  'product.photos.f3':
    'Oryginały w Twoim Sytue Drive, lokalny odczyt EXIF, pełna obsługa szyfrowanych end-to-end zdjęć i albumów oraz eksport w pełnej rozdzielczości.',
  'product.photos.f4':
    'Nieniszczący silnik przepisów skompilowany raz w Go zapewnia identyczne piksele w przeglądarce, aplikacjach natywnych i eksporcie serwerowym.',
  'product.photos.f5':
    'Pełny stos warstw: zagnieżdżone grupy, maski przycinające, krycie, wszystkie tryby i zakresy tonalne mieszania, blokowanie, łączenie, kolory, szukanie, izolacja, stany i 10 efektów.',
  'product.photos.f6':
    'Wstaw inne zdjęcie z galerii jako warstwę z własną edycją: przesuwaj, skaluj, pochylaj, obracaj, odbijaj, kafelkuj jako wzór, przytnij jako wypełnienie lub użyj jako mapy przemieszczeń.',
  'product.photos.f7':
    'Pełne zaznaczenia: ramki, lassa (odręcz., wielokątne, magnetyczne), różdżka, pędzel, lokalne zaznaczanie obiektu i tła, wg koloru, światła, kanału lub warstwy, dopracowanie i eksport.',
  'product.photos.f8':
    'Nieniszczące maski: pędzel, gradienty wielopunktowe, jasność, kolor, kanał, pasmo częstotliwości, kształt warstwy i maski złożone — przesuwane, obracane i dopracowywane.',
  'product.photos.f9':
    'Korekty światła i koloru: ekspozycja, poziomy, krzywe, HSL, barwienie, mikser kanałów, kolor selektywny, mapa gradientu, tonowanie, punkt szarości, obiektyw, mapa normalnych, presety i 3D LUT (.cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtry na żywo: rozmycia (Gaussa, medianowe, bilateralne, punktowe, głębia ostrości), wyostrzanie, szum, kurz i rysy, usuwanie wzorów widmowych, oświetlenie, płaskorzeźba, raster, zniekształcenia, Voronoi, przemieszczenie i równania.',
  'product.photos.f11':
    'Pełny retusz: lokalne wypełnianie z uwzględnieniem zawartości, usuwanie skaz, łatka, klonowanie i korygowanie (skala, obrót, odbicie lub źródło z innego zdjęcia), rozmywanie, rozjaśnianie/ściemnianie, czerwone oczy, warstwy retuszu i separacja częstotliwości.',
  'product.photos.f12':
    'Skraplanie na siatce: przesuwanie, uwypuklanie, wklęsłość, wirowanie, turbulencja, klonowanie, rekonstrukcja i zamrażanie obszarów z regulacją siły i pędzla.',
  'product.photos.f13':
    'Warstwy malarskie: 32 pędzle, pędzel pikselowy, pędzel mieszający światło lub pigmenty, zamiana koloru, wypełnienie, gumki tła i koloru, pędzel historii, symetria, stabilizator i dwa kolory.',
  'product.photos.f14':
    'Edytor i kategorie własnych pędzli: twórz od zera, z obrazu lub zaznaczenia, importuj/eksportuj paczki .abr i rysuj z naciskiem, gumką i podwójnym stuknięciem na Apple Pencil, S Pen i rysikach.',
  'product.photos.f15':
    'Zmiana rozmiaru obrazu (7 algorytmów, w tym xBR i EPX do pixel artu, z DPI) i płótna; kadrowanie wg wymiaru, proporcji, zaznaczenia lub poza kadr z prowadnicami, odkrywaniem i prostowaniem linią.',
  'product.photos.f16':
    'Nieniszczące warstwy geometrii: siatka Béziera, perspektywa jedno- i dwupłaszczyznowa, pinezki i projekcja na żywo do edycji pochyłych powierzchni lub zdjęć 360° na wprost.',
  'product.photos.f17':
    '25 parametrycznych kształtów wektorowych z edytowalnymi wymiarami, żywe kody QR, wypełnienia i obrysy jednolite lub gradientowe, linie przerywane, zakończenia, groty, profile nacisku i bloki tekstu.',
  'product.photos.f18':
    'Pióro i edycja węzłów Béziera (ostre, gładkie, automatyczne), nieniszczące kształty złożone oraz operacje logiczne (dodaj, odejmij, część wspólna, wyklucz, podziel i scal).',
  'product.photos.f19':
    'Linijki (ze skalą rzeczywistą), prowadnice, kolumny, marginesy, siatki zwykłe i izometryczne, uniwersalne przyciąganie, pomiary, próbki kolorów i analizatory na żywo (histogram, przebieg, parada, wektoroskop, gęstość widmowa).',
  'product.photos.f20':
    'Płynny zoom, przesuwanie i obrót płótna z lupą, nawigatorem, zapisanymi widokami, drugim widokiem, siatką pikseli i kurtyną przed/po oraz drzewiasta historia (zapisywana ze zdjęciem) i migawki.',
  'product.rooms.f1':
    'Kanały publiczne i prywatne w kategoriach, wiadomości bezpośrednie, grupy i rozmowy między organizacjami przez globalną @nazwę.',
  'product.rooms.f2':
    'Wiadomości szyfrowane end-to-end na urządzeniach przez Matrix, odblokowywane automatycznie z Sytue ID, z odzyskiwaniem kluczy i czytaniem offline przy ponownym łączeniu.',
  'product.rooms.f3':
    'Wątki, reakcje, cytaty, wzmianki, przypięcia, zapisane wiadomości, gotowe odpowiedzi, szkice, przypomnienia, wielokrotny wybór i cofanie usuwania.',
  'product.rooms.f4':
    'Formatowanie paskiem „Aa” i skrótami: pogrubienie, kursywa, kod, cytaty, listy, linki do #kanałów i adresy URL.',
  'product.rooms.f5':
    'Załączniki, obrazy z powiększeniem, GIF-y i własne emoji; udostępniaj pliki z Drive lub zapisuj zaszyfrowane załączniki prosto w Drive.',
  'product.rooms.f6':
    'Wiadomości głosowe, zaplanowane wysyłanie, priorytet, potwierdzenie przeczytania, „wyświetlone przez” i zwijane długie wiadomości.',
  'product.rooms.f7': 'Polecenia z „/” i karty: ankiety i zadania do przypisania.',
  'product.rooms.f8':
    'Wideorozmowy w kanale: kamera, ekran, podniesiona ręka, czat, nagrywanie, naciśnij i mów, ostrzeżenie o wyciszonym mikrofonie, skróty i czas trwania.',
  'product.rooms.f9':
    'Zaplanowane spotkania, linki z zaproszeniem i połączenia zewnętrzne (w tym linki Google Meet).',
  'product.rooms.f10': 'Boty, webhooki i integracje z innymi narzędziami.',
  'product.rooms.f11':
    'Karty osób (status, e-mail, czas lokalny, wiadomość, połączenie), obecność, własny status, powiadomienia na kanał, ukryte podglądy i dźwięki na urządzenie.',
  'product.rooms.f12':
    'Filtr kanałów z nieprzeczytanymi, dedykowany widok Wzmianek i skok do wybranej daty.',
  'product.rooms.f13': 'Przeszukuj historię — także z dowolnego miejsca w pakiecie.',
  'product.rooms.f14':
    'Czas rzeczywisty przez WebSocket, z szybkim ponownym łączeniem bez utraty wiadomości.',
  'product.rooms.f15':
    'Szybkie przełączanie kanałów skrótem Ctrl+G, oznaczanie wszystkiego jako przeczytane i skróty klawiszowe pod „?”.',
  'product.rooms.f16':
    'Pełne natywne aplikacje na komputer i telefon z powiadomieniami systemowymi.',
  'product.cast.tagline':
    'Twoje filmy i twoje transmisje, na żądanie i w czasie rzeczywistym, bez opuszczania Europy.',
  'product.cast.standard':
    'Odtwarzanie HLS w przeglądarce; wejście RTMP z dowolnego programu do nadawania',
  'product.cast.p1': 'Prześlij wideo, wybierz jakości przekodowania i konwertuj do 8 formatów.',
  'product.cast.p2':
    'Nadawaj na żywo z programu, przeglądarki lub aplikacji — albo nagrywaj i przycinaj offline.',
  'product.cast.p3':
    'Cztery poziomy widoczności: publiczny, niepubliczny, organizacja lub konkretne osoby.',
  'product.cast.p4':
    'Rozdziały, napisy, notatki ze znacznikiem czasu, czat na żywo i moderowane komentarze.',
  'product.cast.f1':
    'Przesyłaj filmy do 8 GiB z kolejką i postępem, wybierając jakości przekodowania i szacunek miejsca przy zachowaniu oryginału.',
  'product.cast.f2':
    'Pobierz oryginał lub skonwertuj wideo do MP4, WebM, MOV, MKV, GIF, MP3, M4A lub Opus.',
  'product.cast.f3':
    'Odtwarzanie adaptacyjne z pamiętaniem jakości, głośności i prędkości (0,5× do 2×), obraz w obrazie, tryb kinowy, wyłącznik czasowy i własne napisy.',
  'product.cast.f4':
    'Rozdziały na osi, klikalne znaczniki czasu, przesuwanie klatka po klatce, pętla fragmentu, zapis lub kopiowanie klatki i udostępnianie od wybranej minuty.',
  'product.cast.f5':
    'Transmisje na żywo z programów do nadawania przez RTMP, z osobistym kluczem strumienia wymienialnym w każdej chwili.',
  'product.cast.f6':
    'Nadawaj z przeglądarki lub aplikacji z wyborem kamery/mikrofonu i wskaźnikiem poziomu albo nagrywaj bez emisji i przytnij przed publikacją.',
  'product.cast.f7':
    'Udostępnianie ekranu w obsługiwanych przeglądarkach, systemach komputerowych i Androidzie; nagrania transmisji same stają się filmami na żądanie.',
  'product.cast.f8': 'Publiczna strona główna i indeksowalny kanał dla każdej organizacji.',
  'product.cast.f9':
    'Linki niepubliczne, filmy tylko dla organizacji lub dostęp dla konkretnych osób przez @nazwę.',
  'product.cast.f10':
    'Czat na żywo i przeszukiwalne, sortowalne komentarze w wątkach ze znacznikami czasu, moderowane przez osobę publikującą i administrację organizacji.',
  'product.cast.f11':
    'Biblioteka osobista: oglądaj dalej, kolejka „Do obejrzenia”, prywatne notatki ze znacznikiem czasu, edytor rozdziałów i zbiorcze zarządzanie filmami.',
  'product.cast.f12':
    'Konfigurowalny odtwarzacz do osadzania i oEmbed dla filmów publicznych i niepublicznych.',
  'product.cast.f13':
    'Miejsce liczy się do Twojego limitu Sytue Drive; wszystko w Unii Europejskiej.',
  'product.cast.f14':
    '„Prześlij do Cast” z Sytue Drive: kopia wideo trafia do Cast, a plik zostaje w Drive.',
  'product.pages.tagline':
    'Strona internetowa Twojej firmy i jej sklep, zaprojektowane w edytorze wizualnym i opublikowane bez opuszczania Europy.',
  'product.pages.standard':
    'Statyczny, dostępny HTML i CSS bez plików cookie podmiotów trzecich; eksport do Astro',
  'product.pages.p1':
    'Edytor wizualny z ramkami, które same dopasowują się do komputera, tabletu i telefonu.',
  'product.pages.p2':
    'Ponad 140 szablonów branżowych, z prawdziwymi tekstami i zdjęciami z domeny publicznej.',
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
  'product.pages.f11':
    'Osadzaj żywe tabele tylko do odczytu prosto z Sytue Dashboards za pomocą odwoływalnych tokenów połączenia.',
  'product.bases.tagline':
    'Dane zewnętrzne, powiązane tabele i interaktywne raporty, z uprawnieniami i pełnym rejestrem zmian.',
  'product.bases.standard':
    'Otwarte konektory SQL, CSV i JSON; schemat i relacje pilnowane przez samą bazę danych',
  'product.bases.p1':
    'Interaktywne raporty na płótnie 16:9: wykresy, karty, tabele, macierze, fragmentatory i filtry krzyżowe.',
  'product.bases.p2':
    'Zasilaj tabele z PostgreSQL, MySQL, MariaDB, SQL Server lub REST API, z odświeżaniem ręcznym lub harmonogramem.',
  'product.bases.p3':
    'Klienci, zamówienia lub zapasy w powiązanych tabelach z polami obliczeniowymi, widokami, formularzami i skryptami.',
  'product.bases.p4':
    'Uprawnienia oparte na rolach, pełna ścieżka zmian i otwarty eksport — Twoje dane zostają w UE.',
  'product.bases.f1':
    'Tabele z typowanymi polami (tekst, liczba, data, pole wyboru, wybór jedno-/wielokrotny, załącznik, ocena) i polami obliczeniowymi z formułami.',
  'product.bases.f2':
    'Relacje między tabelami: powiąż zamówienie z klientem, a baza danych nie pozwoli zerwać powiązania.',
  'product.bases.f3':
    'Wielostronicowe interaktywne raporty na płótnie 16:9 metodą przeciągnij i upuść: wykresy kolumnowe, słupkowe, liniowe, warstwowe, kołowe, pierścieniowe i punktowe, karty KPI, tabele, macierze, fragmentatory i tekst.',
  'product.bases.f4':
    'Agregacje po stronie serwera na całej tabeli z filtrowaniem krzyżowym: kliknij dowolny słupek lub wycinek, aby przefiltrować resztę raportu.',
  'product.bases.f5':
    'Zewnętrzne źródła danych: zasilaj tabele tylko do odczytu z PostgreSQL, MySQL, MariaDB, SQL Server lub REST API, z podglądem i odświeżaniem ręcznym lub według harmonogramu.',
  'product.bases.f6':
    'Zapisane widoki siatki, tablicy, galerii i wykresu z sortowaniem wielokolumnowym, względnymi filtrami dat, zwijanymi grupami, kolorami wierszy i podsumowaniami kolumn.',
  'product.bases.f7':
    'Publiczne formularze z polami wymaganymi do zbierania rekordów oraz izolowane skrypty użytkownika do automatyzacji pracy na tabelach.',
  'product.bases.f8':
    'Edytowalna siatka obsługiwana klawiaturą z działaniami zbiorczymi, kopiowaniem i wypełnianiem zakresów, cofaniem/ponawianiem oraz komentarzami do rekordów z odpowiedziami.',
  'product.bases.f9':
    'Połączenia tylko do odczytu z odwoływalnymi tokenami do odpytywania tabel i widoków prosto z Sytue Calcus i Sytue Webs.',
  'product.bases.f10':
    'Uprawnienia na bazę i na tabelę: właściciel, edytor, komentujący i czytelnik.',
  'product.bases.f11':
    'Szablony baz, duplikowanie tabel, import lub dopisywanie CSV z dopasowaniem kolumn oraz eksport do CSV lub JSON.',
  'product.bases.f12': 'Rejestr każdej zmiany: kto, który rekord i pole, przed i po.',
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
  'product.console.f9':
    'Edytor dokumentów, kanały Rooms, reguły Rooms między organizacjami oraz zasady zewnętrznych próśb o podpis.',
  'product.console.f10':
    'Nadzór: blokady prawne, etykiety poufności, rejestr RODO i DSR, moderacja treści i zasady haseł.',
  'product.console.f11': 'Zarządzanie dostępem do modułów Sytue ERP w całej organizacji.',
  'product.console.f12':
    'Dziennik audytu z eksportem CSV i przekazywaniem do Twojego SIEM; logi usług.',
  'product.console.f13': 'Własna domena i marka: logo organizacji, kolor akcentu i domena poczty.',
  'product.console.f14':
    'Przegląd efektywnego dostępu, procesy zakończenia współpracy (offboarding) i zbiorcze narzędzia do kont.',
  'product.id.f1':
    'Jednokrotne logowanie (OpenID Connect i OAuth 2.0 z PKCE) dla pakietu i Twoich aplikacji.',
  'product.id.f2':
    'Logowanie odblokowuje postkwantowy sejf w Drive, Mail, Photos, Notepads i Rooms — Twój klucz nigdy nie opuszcza urządzenia w formie jawnej.',
  'product.id.f3': 'Klucze dostępu (WebAuthn) i MFA TOTP z kodami odzyskiwania.',
  'product.id.f4':
    'Logowanie przez e-mail, globalną @nazwę lub zweryfikowany telefon oraz zmiana adresu osobistego z zachowaniem poprzedniego jako aliasu.',
  'product.id.f5': 'Hasła aplikacji dla IMAP i klientów nieobsługujących OIDC.',
  'product.id.f6': 'Sesje i urządzenia: unieważnij jedną lub wszystkie pozostałe.',
  'product.id.f7': 'Federacja SAML z Twoim IdP i Sytue jako SAML IdP dla innych aplikacji.',
  'product.id.f8': 'Udostępnianie kont przez SCIM z Twojego katalogu.',
  'product.id.f9': 'Zaproszenia, weryfikacja e-maila i SMS oraz odzyskiwanie hasła.',
  'product.id.f10': 'Profil dla iPhone’a i Maca (.mobileconfig) jednym dotknięciem.',
  'product.id.f11': 'Zasady haseł i reguły dostępu ustalane przez organizację.',
  'product.id.f12':
    'Samoobsługowy eksport danych RODO, usuwanie konta z 30-dniowym oknem cofnięcia, dynamiczna rejestracja klientów (DCR) i standardowe wykrywanie.',
  'product.erp.f1':
    'Dwadzieścia cztery moduły i trzydzieści sześć modeli w jednej usłudze i jednej bazie danych.',
  'product.erp.f2':
    'Katalog modeli to dane: każdy moduł deklaruje swoje pola, stany i kolumny listy.',
  'product.erp.f3': 'Nowy moduł to jeden plik JSON — bez DDL, bez migracji i bez blokowania tabel.',
  'product.erp.f4':
    'Jedno API dla wszystkich trzydziestu sześciu modeli i jeden interfejs z zapisanymi widokami, tablicami Kanban, widokiem kalendarza i własnymi kolumnami.',
  'product.erp.f5':
    'Księgowość podwójna z kwotami w pełnych centach; ani jednej liczby zmiennoprzecinkowej.',
  'product.erp.f6':
    'Bilans sprawdza baza danych przy zatwierdzaniu transakcji, a nie kod aplikacji.',
  'product.erp.f7':
    'Zamknięte zapisy są niezmienne: nie można ich edytować, usuwać ani dopisywać do nich wierszy, wraz z zamknięciem okresu księgowego.',
  'product.erp.f8':
    'Jeden dokument, jeden zapis: ponowna próba ani dwie otwarte karty nie zdublują przychodu.',
  'product.erp.f9':
    'Fakturowanie hiszpańskie i europejskie: nienaruszalny łańcuch VERI*FACTU, e-faktury Facturae i UBL, korekty, generowanie PDF i wysyłka e-mailem.',
  'product.erp.f10':
    'Należności, zobowiązania i raporty: wiekowanie, zbiorcze przypomnienia o płatności, prognoza przepływów, import bankowy Norma 43, księga główna, obroty i salda, rachunek zysków i strat oraz bilans.',
  'product.erp.f11':
    'Wbudowany punkt sprzedaży (POS): katalog, koszyk, skanowanie kodów kreskowych, płatność gotówką i kartą, zawieszone sprzedaże i rozliczenie zamknięcia kasy.',
  'product.erp.f12':
    'Uprawnienia na moduł i czynność, obiegi zatwierdzania, konektory zewnętrzne (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards i opcjonalne Sytue AI z potwierdzeniem.',
  'product.erp.f13':
    'Wspólne etykiety są we wszystkich 26 językach, a nieprzetłumaczone pole uniemożliwia uruchomienie usługi.',
  'product.erp.f14':
    'Listy oparte na indeksach: pierwsza strona z dwudziestu tysięcy wierszy jest serwowana w mniej niż milisekundę.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Pobieranie — Sytue One na komputer i telefon',
  'meta.downloads.description':
    'Natywne aplikacje Sytue One na macOS, Windows, Linux, iOS i Android. Cały pakiet na Twoim urządzeniu, z integracjami każdego systemu.',
  'downloads.overline': 'Aplikacje',
  'downloads.h1': 'Sytue One na Twoim urządzeniu',
  'downloads.intro':
    'Prawdziwe aplikacje na komputer i telefon: instalują się, działają w 100% offline bez wymaganego konta (połączenie z Sytue jest opcjonalne, z prowadzonym przesłaniem danych lokalnych), powiadamiają przez system i otwierają pliki prosto z Twojego urządzenia.',
  'downloads.desktop.title': 'Komputer',
  'downloads.desktop.body':
    'Natywne aplikacje rysowane bezpośrednio na karcie graficznej — bez wbudowanej przeglądarki, szybki start, podpisane automatyczne aktualizacje, interaktywne widżety systemowe i pełny tryb offline.',
  'downloads.apps.title': 'Tylko to, czego potrzebujesz',
  'downloads.apps.body':
    'Sytue One obejmuje cały dzień pracy. Jeśli chcesz tylko dysku, Sytue Drive można zainstalować osobno.',
  'downloads.includes': 'Zawiera:',
  'downloads.mobile.title': 'Telefon',
  'downloads.mobile.body':
    'Natywne aplikacje na iOS i Android z trybem offline, interaktywnymi widżetami ekranu głównego, powiadomieniami systemowymi, obsługą Apple Pencil i S Pen oraz układem dopasowanym do tabletów i telefonów składanych.',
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

  // --- Pie ----------------------------------------------------------------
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

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Nie znaleziono strony — Sytue One',
  'notFound.overline': 'Błąd 404',
  'notFound.title': 'Nie znaleziono tej strony',
  'notFound.body': 'Link mógł się zmienić. Wróć na stronę główną lub poznaj pakiet.',
  'notFound.home': 'Wróć na stronę główną',

  // --- Legal: privacidad ---------------------------------------------------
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

  // --- Legal: términos -----------------------------------------------------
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

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suwerenny europejski pakiet do pracy. Tożsamość, poczta, pliki, dokumenty, kalendarz, czat, wideorozmowy i PaaS, w 100% w UE.',
  'seo.org.slogan': 'Twoja produktywność, suwerenna i europejska.',
  'seo.website.alternateName': 'Sytue One — Europejski pakiet biurowy',
  'seo.office.appName': 'Sytue One — Europejski pakiet biurowy',
  'seo.software.description':
    'Suwerenny europejski pakiet do pracy: poczta (JMAP), pliki (WebDAV), wspólne dokumenty, kalendarz (CalDAV), kontakty (CardDAV), czat, wideorozmowy i PaaS. SSO z Sytue ID.',
  'seo.software.keywords':
    'europejski pakiet biurowy, europejski office, edytor tekstu, arkusze kalkulacyjne, prezentacje, edytor PDF, RODO, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Jednokrotne logowanie (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Poczta, pliki, dokumenty, kalendarz, kontakty, czat i wideorozmowy',
  'seo.software.f3': 'Platforma do wdrażania i zarządzanych danych',
  'seo.software.f4': 'Dane w 100% w UE (Scaleway)',
  'seo.offer.description': 'Bezpłatny okres próbny, bez karty.',
  'seo.downloads.description':
    'Natywne aplikacje pakietu Sytue One na komputer (macOS, Windows, Linux) i telefon (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Darmowy',
  'home.pricing.personal.freeStorage': '5 GB dla jednej osoby',
  'home.pricing.personal.freeBody':
    'Poczta, pliki, zdjęcia, dokumenty, kalendarz, kontakty, notatki i pokoje. Bez karty i bez limitu czasu.',
  'home.pricing.personal.note':
    'Twoją organizacją jest Twój e-mail: bez administracji organizacją, ERP ani Dashboards, a cała reszta w komplecie, łącznie z Sytue Admin do integracji i migracji.',
  'home.pricing.personal.cta': 'Utwórz darmowe konto',
  'grid.orgOnly': 'Tylko dla organizacji',
  'grid.enDesarrollo': 'W przygotowaniu',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB na użytkownika',
  'home.pricing.paidBody':
    'Dla organizacji, a także dla pojedynczej osoby. Cały pakiet, z Sytue ERP, Sytue Dashboards i Sytue Admin do prowadzenia organizacji.',
  'home.pricing.thirdParty':
    'Każdy plan pozwala podłączyć własną przestrzeń dyskową: Google Drive, Microsoft OneDrive, zasobnik S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), serwer WebDAV, taki jak Nextcloud czy Internxt, albo Twój NAS we własnej siedzibie — bez otwartych portów, przez tunel Sytue. Kopie zapasowe i odzyskiwanie danych w podłączonych magazynach należą do klienta (Ciebie), a Sytue® jest zwolniona z wszelkiej odpowiedzialności za utratę danych w magazynach podłączonych do Sytue®.',
  'home.pricing.soon': 'Wkrótce',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB na użytkownika',
  'home.pricing.enterprise.support': 'Ze wsparciem Premium.',
  'home.pricing.education': 'Placówki edukacyjne: 50% zniżki na Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Europejski pakiet biurowy',
  'home.office.title': 'Europejski pakiet biurowy napisany od podstaw',
  'home.office.body':
    'Docus, Calcus, Diapos i CertiPDF działają na własnym silniku biurowym Sytue — bez silników firm trzecich — z natywną obsługą DOCX, XLSX, PPTX, ODF i PDF w przeglądarce oraz natywnych aplikacjach.',
  'home.office.cta': 'Poznaj europejski pakiet biurowy Sytue',
  'productPage.officeSuite.title': 'Część europejskiego pakietu biurowego Sytue',
  'productPage.officeSuite.body':
    'Dokumenty, arkusze kalkulacyjne, prezentacje i PDF współdzielą ten sam europejski silnik, przestrzeń Drive i wspólną edycję w czasie rzeczywistym.',
  'productPage.officeSuite.link': 'Zobacz cały europejski pakiet biurowy',
  'meta.office.title': 'Europejski pakiet biurowy — Sytue One (100% w UE)',
  'meta.office.description':
    'Sytue One to suwerenny europejski pakiet biurowy w UE: dokumenty, arkusze, prezentacje, PDF, poczta i Drive. Zgodność z Word, Excel, PowerPoint i ODF.',
  'office.overline': 'Europejski pakiet biurowy',
  'office.h1': 'Europejski pakiet biurowy stworzony od zera w UE',
  'office.intro':
    'Dokumenty, arkusze kalkulacyjne, prezentacje i PDF w jednym suwerennym europejskim pakiecie biurowym, połączonym z pocztą, plikami w chmurze, kalendarzem i wideorozmowami. Otwieraj i zapisuj pliki Word, Excel, PowerPoint i OpenDocument w przeglądarce lub w natywnych aplikacjach na komputer i telefon.',
  'office.note':
    'Bezpłatny plan osobisty (5 GB, bez karty). Własny silnik. Infrastruktura w 100% w UE.',
  'office.apps.title': 'Cztery edytory biurowe i pełne środowisko pracy',
  'office.apps.subtitle':
    'Każdy edytor powstał od podstaw w Sytue i automatycznie zapisuje pliki na Twoim europejskim Drive, z historią wersji i edycją w czasie rzeczywistym.',
  'office.apps.docs.summary':
    'Edytor tekstu ze stylami, tabelami, przypisami, korespondencją seryjną, śledzeniem zmian i eksportem do DOCX, ODT i PDF.',
  'office.apps.sheets.summary':
    'Arkusze kalkulacyjne z formułami, tabelami przestawnymi, wykresami, Solverem, makrami i pełną zgodnością z XLSX, ODS i PDF.',
  'office.apps.slides.summary':
    'Prezentacje z motywami organizacji, SmartArt, widokiem prezentera i eksportem do PPTX, ODP i PDF.',
  'office.apps.pdf.summary':
    'Natywny czytnik i edytor PDF: adnotacje, formularze, podpisy, trwała redakcja i zarządzanie stronami.',
  'office.connected.title': 'Reszta biura wbudowana od razu',
  'office.compat.title': 'Otwarte formaty i pełna zgodność biurowa',
  'office.compat.subtitle':
    'Pracuj swobodnie z plikami Microsoft Office i OpenDocument, nie rezygnując z europejskiej suwerenności danych ani otwartych standardów.',
  'office.compat.colApp': 'Aplikacja',
  'office.compat.colRole': 'Funkcja biurowa',
  'office.compat.colFormats': 'Zgodne formaty i standardy',
  'office.compat.docsRole': 'Dokumenty tekstowe',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Arkusze kalkulacyjne',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentacje',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Dokumenty PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formularze, adnotacje, podpisy, trwała redakcja',
  'office.compat.suiteRole': 'Poczta, pliki, kalendarz i kontakty',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migracja z Microsoft 365 i Google Workspace',
  'office.pillars.title': 'Dlaczego Sytue jako europejski pakiet biurowy',
  'office.pillars.engine.title': 'Własny europejski silnik biurowy',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos i CertiPDF to autorskie oprogramowanie napisane od podstaw w UE przez Sytue Projects, S.L., a nie nakładka ani fork obcego silnika.',
  'office.pillars.eu.title': 'W 100% hostowane w Unii Europejskiej',
  'office.pillars.eu.body':
    'Wszystkie dane pozostają w europejskich regionach Scaleway (Paryż i Amsterdam) oraz naszej strefie on-premise w Madrycie, zgodnie z RODO, bez podwykonawców spoza EOG i bez profilowania reklamowego.',
  'office.pillars.native.title': 'Przeglądarka i prawdziwe aplikacje natywne',
  'office.pillars.native.body':
    'Pracuj w dowolnej przeglądarce lub zainstaluj natywne aplikacje na Windows, macOS, Ubuntu i Linux oraz mobilne na iOS i Android — szybki start bez wbudowanej przeglądarki.',
  'office.pillars.migration.title': 'Wspomagana migracja i własna przestrzeń',
  'office.pillars.migration.body':
    'Przenieś pocztę, pliki, kalendarze i kontakty z Microsoft 365 lub Google Workspace albo podłącz Google Drive, Microsoft OneDrive, Nextcloud, S3 lub lokalny serwer NAS.',
  'office.faq.title': 'Najczęstsze pytania o europejski pakiet biurowy Sytue',
  'office.faq.q1': 'Co zawiera europejski pakiet biurowy Sytue One?',
  'office.faq.a1':
    'Sytue One łączy cztery autorskie edytory — Sytue Docus (dokumenty), Sytue Calcus (arkusze), Sytue Diapos (prezentacje) i Sytue CertiPDF (PDF) — wraz z Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms i Sytue ID pod jednym logowaniem.',
  'office.faq.q2':
    'Czy pakiet jest zgodny z Microsoft Office (Word, Excel, PowerPoint) i OpenDocument?',
  'office.faq.a2':
    'Tak. Docus, Calcus i Diapos otwierają, edytują i eksportują formaty Microsoft Office (DOCX, XLSX, PPTX), OpenDocument (ODT, ODS, ODP) oraz PDF. CertiPDF obsługuje natywnie standard PDF ISO 32000.',
  'office.faq.q3': 'Czy ten europejski pakiet biurowy jest darmowy i ile kosztuje?',
  'office.faq.a3':
    'Dostępny jest bezpłatny plan bez limitu czasu dla jednej osoby z 5 GB przestrzeni i bez karty. Dla organizacji plan Pro kosztuje 5 € za osobę miesięcznie (200 GB, 50% zniżki dla edukacji), a Enterprise 25 € za osobę miesięcznie (1 TB), bez VAT.',
  'office.faq.q4': 'Czym silnik biurowy Sytue różni się od innych europejskich pakietów?',
  'office.faq.a4':
    'Sytue nie przepakowuje ani nie forkuje silników firm trzecich. Każdy edytor — Docus, Calcus, Diapos i CertiPDF — oraz każda usługa pakietu to oryginalne europejskie oprogramowanie oparte na otwartych protokołach i formatach.',
  'office.faq.q5': 'Gdzie przechowywane są dokumenty i jak spełniane jest RODO?',
  'office.faq.a5':
    'Cała zarządzana infrastruktura działa wyłącznie w Unii Europejskiej: regiony Scaleway w Paryżu (fr-par) i Amsterdamie (nl-ams) oraz strefa on-premise w Madrycie (Hiszpania). Dane są szyfrowane podczas przesyłania (TLS 1.3) i w spoczynku, nigdy nie są sprzedawane ani używane do reklam czy trenowania AI.',
  'office.faq.q6':
    'Czy działa w przeglądarce oraz jako aplikacja desktopowa na Windows, macOS i Linux?',
  'office.faq.a6':
    'Tak. Cały pakiet działa w nowoczesnej przeglądarce z edycją w czasie rzeczywistym, a dodatkowo udostępnia natywne instalatory na Windows, macOS, Ubuntu/Debian i Linux oraz aplikacje mobilne na iOS i Android.',
  'office.faq.q7': 'Jak organizacja może przejść z Microsoft 365 lub Google Workspace?',
  'office.faq.a7':
    'Sytue Admin zawiera narzędzia migracji poczty, plików, kalendarzy i kontaktów z Microsoft 365 lub Google Workspace, a każdy plan pozwala też podłączyć Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 lub lokalny NAS.',
};
