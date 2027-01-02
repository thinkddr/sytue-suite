/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const ro: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Salt la conținut',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Cale de navigare',
  'nav.products': 'Produse',
  'nav.sovereignty': 'Suveranitate',
  'nav.standards': 'Standarde deschise',
  'nav.pricing': 'Prețuri',
  'footer.office': 'Suită office europeană',
  'footer.pricing': 'Prețuri',
  'home.pricing.title': 'Trei planuri, suita completă',
  'home.pricing.body':
    'Aceleași produse în toate trei: se schimbă doar spațiul de stocare per utilizator. Fără ediții reduse.',
  'home.pricing.tax': 'fără TVA',
  'home.pricing.per': '/Utilizator/Lună',
  'home.pricing.cta': 'Contactați echipa de vânzări',
  'home.pricing.commitment.title': 'Un angajament pe viață',
  'home.pricing.commitment.body':
    'Prețul per utilizator crește cu 0,50 € la fiecare patru ani și nimic altceva: pe viață. Știți asta din ziua în care vă alăturați și nu se schimbă.',
  'home.pricing.included.title': 'O singură ediție',
  'home.pricing.included.body':
    'Fără planuri pe funcționalități, fără niveluri, fără ediții reduse: suita completă este inclusă în prețul per utilizator, cu aceleași funcționalități pentru toți.',
  'home.pricing.metered.title': 'Ce se facturează separat',
  'home.pricing.metered.body': 'Stocarea suplimentară: în funcție de utilizare sau în blocuri.',
  'home.pricing.storage.title': 'Stocarea este comună',
  'home.pricing.storage.body':
    'Cota fiecărei persoane se adaugă la cea a organizației: ce nu folosește o persoană rămâne disponibil pentru restul organizației. Iar cota per utilizator poate fi ajustată din organizație.',
  'home.pricing.more': 'Prețuri în detaliu, cu calculator',
  'meta.pricing.title': 'Prețuri — Sytue One',
  'meta.pricing.description':
    'Trei planuri cu întreaga suită, cu preț per utilizator și lună. Calculați cât costă Sytue One pentru organizația dvs.',
  'pricing.calc.title': 'Cât ar costa?',
  'pricing.calc.body': 'Alegeți un plan și câte persoane îl vor folosi.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Număr de utilizatori',
  'pricing.calc.seatsHelp': 'Un utilizator pentru fiecare persoană cu cont propriu.',
  'pricing.calc.education': 'Instituție de învățământ',
  'pricing.calc.perUser': 'Per utilizator pe lună',
  'pricing.calc.total': 'Total pe lună',
  'nav.downloads': 'Descărcări',
  'nav.aria': 'Navigarea site-ului',
  'nav.ariaMobile': 'Navigare mobilă',
  'nav.home': 'Sytue One — Acasă',
  'nav.openMenu': 'Deschideți meniul',
  'nav.closeMenu': 'Închideți meniul',
  'theme.toLight': 'Treceți la modul luminos',
  'theme.toDark': 'Treceți la modul întunecat',
  'lang.label': 'Limbă',
  'cta.start': 'Începeți gratuit',
  'cta.signIn': 'Conectare',
  'cta.seeSuite': 'Vedeți suita',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suita de productivitate europeană și suverană',
  'meta.home.description':
    'Sytue One: suita de productivitate europeană și suverană. Identitate, e-mail, fișiere, documente, calendar și chat, 100% în UE și construite pe standarde deschise.',
  'home.hero.lead': 'Productivitatea dumneavoastră,',
  'home.hero.accent': 'suverană și europeană',
  'home.hero.subtitle':
    'E-mail, fișiere, documente, calendar, chat și apeluri video — integrate într-o singură aplicație și găzduite integral în UE.',
  'home.hero.note': 'Fără card. Date în Scaleway (UE). Migrare asistată.',
  'home.privacy.title': 'Munca dumneavoastră vă aparține. La fel și viața privată.',
  'home.privacy.body': 'Nu vă vindem datele și nu le folosim pentru a crea profiluri publicitare.',
  'home.privacy.anonymity':
    'Sytue Analytics vă protejează viața privată prin statistici agregate, fără cookie-uri de urmărire și cu identificatori pseudonimi ai vizitatorilor care se schimbă zilnic și sunt separați pentru fiecare site.',
  'home.privacy.account':
    'Pentru a folosi suita, avem nevoie de datele contului și de jurnale de acces care ne permit să furnizăm serviciul și să îl menținem în siguranță.',
  'home.privacy.link': 'Cum vă protejăm viața privată',
  'home.stats.aria': 'Prezență europeană',
  'home.stats.regions': 'Regiuni UE (fr-par · nl-ams · zonă proprie în Madrid)',
  'home.stats.apps': 'Aplicații sub o singură identitate',
  'home.stats.standards': 'Standarde deschise: OIDC, JMAP, CalDAV, CardDAV și WebDAV',
  'home.products.title': 'O suită, o experiență',
  'home.products.subtitle':
    'Toate produsele au același design, aceeași identitate și același cadru. Arată și funcționează ca o singură aplicație.',
  'home.integration.title': 'Integrare așa cum trebuie să funcționeze o suită',
  'home.integration.subtitle':
    'O singură înregistrare deschide totul. Provizionare automată (SCIM) din Sytue ID.',
  'home.integration.sso.title': 'Autentificare unică',
  'home.integration.sso.body': 'O identitate (Sytue ID) pentru toată suita. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Cadru comun',
  'home.integration.shell.body':
    'Bară superioară, comutator de aplicații, căutare și notificări globale în fiecare produs.',
  'home.integration.cross.title': 'Acțiuni între aplicații',
  'home.integration.cross.body':
    'Atașați din Drive în Mail, transformați un e-mail într-un eveniment în Calendar și partajați-l în Rooms fără să întrerupeți lucrul.',
  'home.sovereignty.title': 'Suveranitate cu adevărat',
  'home.sovereignty.body':
    'Nu este o promisiune de marketing, ci arhitectura. Infrastructura rulează doar în regiuni europene, iar totul este construit pe protocoale deschise, auditabile, fără uși din spate.',
  'home.sovereignty.link': 'De ce standarde deschise',
  'home.sovereignty.eu.title': '100% în UE',
  'home.sovereignty.eu.body':
    'Toată infrastructura în UE: Scaleway (fr-par / nl-ams) plus o zonă proprie în Madrid. Fără furnizori din SUA pentru datele cu caracter personal.',
  'home.sovereignty.gdpr.title': 'Conformitate GDPR',
  'home.sovereignty.gdpr.body':
    'DPA, evidența prelucrărilor, procedură pentru cererile persoanelor vizate (DSR) și păstrare. Criptare în tranzit (TLS 1.3), la stocare și seif opțional post-cuantic end-to-end.',
  'home.sovereignty.lockin.title': 'Fără dependență',
  'home.sovereignty.lockin.body':
    'Construit pe standarde deschise: OIDC, JMAP, CalDAV, CardDAV și WebDAV. Datele dumneavoastră rămân portabile.',
  'home.standards.overline': 'Lucrare originală Sytue',
  'home.standards.title': 'Construit pe standarde deschise',
  'home.standards.body':
    'Fiecare produs Sytue este o lucrare originală, scrisă în Go și Astro + Preact pe protocoale deschise (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Fără motoare de la terți: datele dumneavoastră sunt portabile, iar suita este suverană.',
  'home.cta.title': 'Preluați din nou controlul asupra muncii',
  'home.cta.body':
    'Începeți cu organizația dumneavoastră chiar astăzi. Migrare asistată din Google Workspace sau Microsoft 365.',
  'home.cta.primary': 'Creați organizația',
  'home.cta.secondary': 'Contactați echipa de vânzări',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Descoperiți',
  'product.mail.blurb': 'E-mail privat și european prin JMAP — fără trackere și fără reclame.',
  'product.drive.blurb': 'Fișiere și colaborare, sub propria marcă.',
  'product.docs.blurb': 'Documente colaborative cu stiluri, desene, referințe și export PDF.',
  'product.calendar.blurb': 'Un calendar CalDAV conectat la restul suitei.',
  'product.contacts.blurb': 'Contacte CardDAV, partajate în toată organizația.',
  'product.notes.blurb': 'Carnete, jurnal, sarcini și desen cu creionul — criptate și offline.',
  'product.photos.blurb': 'Galerie foto și editor de imagini nedistructiv cu straturi și vectori.',
  'product.rooms.blurb': 'Canale criptate, mesaje și apeluri video de echipă într-un singur loc.',
  'product.cast.blurb':
    'Video la cerere și transmisiuni în direct: încărcați, transmiteți și partajați, în UE.',
  'product.pages.blurb':
    'Site-uri web și magazine online pentru afacerea dumneavoastră, proiectate după gustul dumneavoastră și publicate în UE.',
  'product.bases.blurb': 'Rapoarte interactive, date externe și tabele colaborative, în UE.',
  'product.cloud.blurb': 'O platformă de implementare și date gestionate, în UE.',
  'product.id.blurb': 'O singură identitate (SSO + MFA) cu Sytue ID.',
  'product.one.blurb':
    'Pagina de start a suitei: aplicații, acțiuni rapide, activitate recentă și anunțuri.',
  'product.sheets.blurb':
    'Foi de calcul cu formule, date externe și diagrame, editate de mai multe persoane.',
  'product.slides.blurb': 'Prezentări cu marca dumneavoastră, teme și vizualizare prezentator.',
  'product.pdf.blurb':
    'Citiți, adnotați, semnați și organizați PDF-urile fără ca acestea să părăsească Europa.',
  'product.console.blurb': 'Administrarea organizației: persoane, acces, conformitate și audit.',
  'product.erp.blurb':
    'Douăzeci și patru de module și o contabilitate în partidă dublă pe care baza de date nu o lasă să se dezechilibreze.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Suita completă',
  'productPage.features': 'Tot ce face {name}',
  'productPage.featuresPlanned': 'Ce va face {name}',
  'productPage.builtOn': 'Construit pe {standard}',
  'productPage.fromScratch':
    'Editorul Docus, Calcus, Diapos și CertiPDF este scris de la zero: un motor propriu Sytue, nu o integrare terță.',
  'productPage.shot': 'Ecranul principal {name}, exact cum arată după conectare.',
  'productPage.shotFeatures': '{name} în acțiune, cu funcționalitățile pe ecran.',
  'productPage.open': 'Deschideți {name}',
  'productPage.enDesarrollo': 'Acest produs este în dezvoltare: încă nu este disponibil.',
  'productPage.included':
    'Inclus în Sytue One: o identitate (Sytue ID) și o singură înregistrare oferă acces la toate produsele. Date 100% în UE (Scaleway), portabile prin standarde deschise.',
  'product.mail.tagline': 'E-mail privat și european, fără trackere și fără reclame.',
  'product.mail.standard': 'JMAP (standard deschis)',
  'product.mail.p1': 'O căsuță rapidă cu fire, etichete, filtre, amânare și căutări salvate.',
  'product.mail.p2': 'Conectați conturi externe (Gmail, Outlook, Yahoo, iCloud, IMAP și POP3).',
  'product.mail.p3':
    'Seif criptat post-cuantic opțional, atașamente din Drive și legături cu Calendar.',
  'product.mail.p4':
    'Criptare în tranzit (TLS 1.3). Infrastructura Sytue se află în UE. Locația serviciilor externe depinde de furnizorul lor.',
  'product.drive.tagline': 'Fișierele și colaborarea, sub marca organizației dumneavoastră.',
  'product.drive.standard': 'WebDAV (standard deschis)',
  'product.drive.p1':
    'Încărcați, organizați și partajați cu linkuri controlate (permisiuni și expirare).',
  'product.drive.p2': 'Seif criptat post-cuantic pe dispozitiv, deblocat cu Sytue ID.',
  'product.drive.p3':
    'Conectați stocare externă: Google Drive, OneDrive, S3, WebDAV sau NAS-ul dvs.',
  'product.drive.p4':
    'Stocare S3 în regiuni europene, cu vizualizatoare integrate și instrumente PDF.',
  'product.docs.tagline':
    'Documente cu editare colaborativă în timp real, machetare completă și formate deschise.',
  'product.docs.standard': 'Formate ODF/OOXML și editare colaborativă în timp real',
  'product.docs.p1':
    'Scrieți împreună, cu prezență live, comentarii în fir și urmărirea modificărilor.',
  'product.docs.p2': 'Stiluri proprii, secțiuni de pagină, ecuații, desene și referințe.',
  'product.docs.p3': 'Șabloane ale organizației, teme de marcă și export accesibil PDF/UA-1.',
  'product.docs.p4':
    'Deschideți fișiere Word și OpenDocument; totul se salvează în Drive-ul dvs. european.',
  'product.calendar.tagline': 'Calendarul dumneavoastră, conectat la restul suitei.',
  'product.calendar.standard': 'CalDAV (standard deschis)',
  'product.calendar.p1':
    'Vizualizări pe zi, mai multe zile, săptămână, lună și agendă, cu al doilea fus orar.',
  'product.calendar.p2':
    'Evenimente recurente, avertizări de suprapunere, disponibilitate partajată și mementouri native.',
  'product.calendar.p3': 'Creați evenimente direct dintr-un e-mail în Mail sau dintr-o notiță.',
  'product.calendar.p4': 'Funcționează cu orice client CalDAV.',
  'product.contacts.tagline': 'Contactele organizației, partajate și portabile.',
  'product.contacts.standard': 'CardDAV (standard deschis)',
  'product.contacts.p1': 'O agendă comună în toată organizația, cu interacțiunile recente.',
  'product.contacts.p2': 'Import și export în vCard și CSV.',
  'product.contacts.p3':
    'Îmbinați duplicatele fără pierdere de date și identificați fișele incomplete.',
  'product.contacts.p4': 'Funcționează cu orice client CardDAV.',
  'product.notes.tagline':
    'Tot ce doriți să păstrați, într-un singur loc și în mâinile dumneavoastră.',
  'product.notes.standard': 'Model propriu pe standarde deschise (API REST propriu)',
  'product.notes.p1':
    'Carnete imbricate, jurnal zilnic, sarcini unificate și vizualizări liberă, pe coloane sau listă.',
  'product.notes.p2':
    'Editor pe blocuri, desen cu creionul și legături către Drive, Docus, Calendar, Rooms și alte notițe.',
  'product.notes.p3':
    'Criptare end-to-end: cheia dumneavoastră nu părăsește niciodată dispozitivul.',
  'product.notes.p4': 'Captură offline și control total asupra a ceea ce intră în căutarea suitei.',
  'product.rooms.tagline': 'Canale, mesaje și apeluri video de echipă, unificate.',
  'product.rooms.standard': 'Mesagerie criptată end-to-end (Matrix) și apeluri WebRTC (LiveKit)',
  'product.rooms.p1': 'Canale criptate end-to-end, mesaje directe și discuții între organizații.',
  'product.rooms.p2': 'Apeluri video și mesaje vocale integrate în fiecare canal.',
  'product.rooms.p3':
    'Mențiuni, mementouri, răspunsuri salvate și notificări unificate ale suitei.',
  'product.rooms.p4': 'Istoric cu căutare, citire offline și integrare cu Drive în tot Sytue One.',
  'product.cloud.p4': 'Domenii proprii cu TLS automat.',
  'product.cloud.p3': 'Stocare S3 și funcții gestionate.',
  'product.cloud.p2': 'Bază de date Postgres cu API REST automat.',
  'product.cloud.p1': 'O previzualizare pentru fiecare PR și revenire instantanee.',
  'product.cloud.standard': 'PaaS nativ Kubernetes',
  'product.cloud.tagline': 'Codul implementat și datele gestionate, în Uniunea Europeană.',
  'product.id.tagline': 'O identitate pentru toată suita. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (standard deschis)',
  'product.id.p1': 'Autentificare unică în toate produsele — deblochează și seiful criptat.',
  'product.id.p2': 'Chei de acces (WebAuthn), MFA TOTP și conectare cu telefon mobil verificat.',
  'product.id.p3': 'Provizionare automată (SCIM) și federare SAML din directorul dumneavoastră.',
  'product.id.p4':
    'Profil, sesiuni, export de date cu autoservire și controlul contului într-un singur loc.',
  'product.one.tagline': 'Tot Sytue One la un clic distanță, prin aceeași ușă.',
  'product.one.standard': 'O singură conectare (Sytue ID) pentru toată suita',
  'product.one.p1':
    'Lansator personalizabil cu aplicațiile dvs., contoare necitite și instrumente conectate.',
  'product.one.p2': 'Căutare în toată suita și paletă de comenzi (⌘K) cu filtre și calculator.',
  'product.one.p3':
    'Întâlnirile de azi cu acces direct, e-mailuri necitite, ceasuri globale, cotă și lucrări recente.',
  'product.one.p4': 'Aplicații native desktop și mobile care funcționează și offline fără cont.',
  'product.sheets.tagline': 'Cifre cu sens, într-o foaie care lucrează cu dumneavoastră.',
  'product.sheets.standard': 'Formate ODF/OOXML și editare comună în timp real',
  'product.sheets.p1':
    'Peste 850 de formule, gestionarea numelor, analiză rapidă și audit al formulelor.',
  'product.sheets.p2':
    'Aduceți și transformați date externe din baze SQL, API-uri și Sytue Dashboards.',
  'product.sheets.p3': 'Tabele pivot avansate, cronologii, slicere și peste 15 tipuri de diagrame.',
  'product.sheets.p4': 'Export în ODS, XLSX și PDF; deschiderea fișierelor Excel.',
  'product.slides.tagline': 'Spuneți povestea; diapozitivul ține pasul.',
  'product.slides.standard': 'Formate ODF/OOXML și editare comună în timp real',
  'product.slides.p1':
    'Teme, aspecte și modele principale de diapozitive proprii cu identitatea organizației.',
  'product.slides.p2':
    'Vizualizare prezentator cu notițe, indicator laser, creion live și difuzare prin Cast.',
  'product.slides.p3':
    '62 de forme, combinare vectorială personalizată, efecte, diagrame, SmartArt și ecuații.',
  'product.slides.p4': 'Export în ODP, PPTX și PDF; deschiderea fișierelor PowerPoint.',
  'product.pdf.tagline': 'PDF de la început până la sfârșit, în browser și în aplicațiile native.',
  'product.pdf.standard': 'PDF (ISO 32000) cu adnotări standard, formulare și semnături eIDAS',
  'product.pdf.p1':
    'Citiți comod, evidențiați, comentați, desenați, măsurați și comparați documente.',
  'product.pdf.p2':
    'Semnați cu certificatul dvs., solicitați semnături externe și verificați revocarea.',
  'product.pdf.p3':
    'Organizator vizual de pagini: îmbinare, împărțire, intercalare, broșură, decupare și filigran.',
  'product.pdf.p4':
    'Formulare, înnegrire permanentă, OCR, parole și suport complet pentru seif pe dispozitiv.',
  'product.console.tagline': 'Guvernați suita fără să părăsiți un singur ecran.',
  'product.console.standard': 'SCIM, SAML și OpenID Connect (standarde deschise)',
  'product.console.p1':
    'Utilizatori, grupuri statice și dinamice, roluri și permisiuni pe module ERP.',
  'product.console.p2': 'SSO cu furnizorul dvs., provizionare SCIM și politici de acces extern.',
  'product.console.p3':
    'Reguli de acces condiționat, dispozitive de încredere și acces privilegiat cu aprobare.',
  'product.console.p4':
    'Evidențe de confidențialitate GDPR, rețineri legale și jurnal de audit pentru SIEM.',
  'product.erp.tagline': 'ERP-ul complet, cu catalogul de modele ca fișier de date.',
  'product.erp.standard':
    'Contabilitate în partidă dublă, catalog de modele JSON și un singur API REST',
  'product.erp.p1':
    'Douăzeci și patru de module și treizeci și șase de modele: contacte, vânzări, achiziții, stocuri, producție, facturare, contabilitate, proiecte și resurse umane.',
  'product.erp.p2':
    'Înlănțuire VERI*FACTU, facturi electronice Facturae și UBL, import bancar Norma 43 și POS integrat.',
  'product.erp.p3':
    'Sumele se stochează în cenți întregi, niciodată în virgulă mobilă, iar baza de date impune echilibrul.',
  'product.erp.p4':
    'Înregistrările contabilizate sunt de neatins: se corectează printr-o altă înregistrare, iar asta deosebește un registru de o foaie de calcul.',
  'product.one.f1':
    'Lansator personalizabil cu toate aplicațiile suitei (reordonare, ascundere, insigne necitite) și instrumentele terților conectate de organizație.',
  'product.one.f2':
    'Acțiuni rapide: scrieți un e-mail, document nou, încărcați în Drive, creați un eveniment, un contact, o notiță sau un canal.',
  'product.one.f3':
    'Pagina de start cu întâlniri de accesat, numărătoare inversă, agenda de mâine și săptămâna curentă, e-mailuri necitite, ceasuri globale și spațiul folosit.',
  'product.one.f4':
    'Căutare globală și paletă de comenzi (⌘K / Ctrl+K) cu filtre pe aplicație și dată, căutări recente, comenzi ale portalului și calculator integrat.',
  'product.one.f5':
    'Activitate recentă în toată suita cu fixare și eliminare, plus căutare și filtrare în Activitate.',
  'product.one.f6':
    'Centru de notificări comun pentru toate organizațiile dvs., cu căutare, gruparea dublurilor, marcare în lot ca citite și stare personalizată cu expirare.',
  'product.one.f7':
    'Asistent cu autoservire „Aduceți-vă datele” pentru importul de e-mail, fișiere, calendar și contacte din Google Workspace sau Microsoft 365.',
  'product.one.f8':
    'O singură conectare deblochează seiful criptat post-cuantic în Drive, Mail, Photos, Notepads și Rooms.',
  'product.one.f9':
    'Conectați dispozitivele: un profil pentru iPhone și Mac, Android și desktop, în doi pași.',
  'product.one.f10':
    'Aplicații native desktop și mobile cu widgeturi interactive de sistem, actualizări automate și utilizare completă offline fără cont.',
  'product.one.f11': 'Un asistent de bun venit care pregătește organizația fără manuale.',
  'product.mail.f1':
    'Conversații în fir cu citire, răspuns, redirecționare ca atașament, căutare în fir și imprimarea întregului fir.',
  'product.mail.f2':
    'Dosare, etichete colorate, expeditori importanți, căutări salvate și recente și operatori (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Reguli automate la sosire sau pe e-mailurile existente, amânare, dezactivarea sunetului pe fire, fixarea conversațiilor și mementouri de urmărire.',
  'product.mail.f4':
    'Trimitere programată (inclusiv trimitere imediată), „Anulați trimiterea”, trimitere cu arhivare și coadă de redactare offline.',
  'product.mail.f5':
    'Semnături multiple, șabloane de răspuns salvate, aliasuri de expeditor și răspuns automat de concediu.',
  'product.mail.f6': 'Căsuțe partajate și delegate cu permisiuni de citire și trimitere.',
  'product.mail.f7':
    'Editor de text formatat cu atașamente din Drive fără duplicarea fișierelor, redimensionare foto, tragere și avertizare pentru adrese externe.',
  'product.mail.f8':
    'Conținut extern blocat implicit, contor de trackere, avertizări de linkuri înșelătoare și dezabonare dintr-un clic de la liste.',
  'product.mail.f9':
    'Autentificarea expeditorului (SPF, DKIM, DMARC) și e-mailurile semnate (PGP și S/MIME) verificate și semnalate; antete brute și vizualizare .eml original.',
  'product.mail.f10':
    'Căsuță opțională în seiful criptat post-cuantic, cu operatori de căutare, reguli și integrare cu Drive.',
  'product.mail.f11':
    'Conturi externe în Mail: conectați Gmail, Outlook, Yahoo, iCloud, IMAP și POP3 alături de căsuța dvs. Sytue.',
  'product.mail.f12':
    'Acces și din Thunderbird, Outlook, Apple Mail sau telefon, cu parole de aplicație.',
  'product.mail.f13':
    'Previzualizare inline a atașamentelor, descărcarea tuturor atașamentelor ca ZIP și copierea codurilor de verificare dintr-un clic.',
  'product.mail.f14':
    'Adrese ca etichete cu Contacts la un clic, trecere automată în BCC la multe persoane și avertizare dacă scrieți „atașat” fără atașament.',
  'product.mail.f15':
    'Ordine în căsuță: curățați toate e-mailurile de la un expeditor, vedeți ce ocupă cel mai mult spațiu și mutați sau descărcați în lot.',
  'product.mail.f16':
    'Reguli direct dintr-un e-mail deschis, golirea coșului dintr-odată, listă compactă și scurtături de tastatură cu „?”.',
  'product.drive.f1':
    'Unitatea mea, unități de echipă, partajate cu mine, dosare fixate, recente, favorite și coș cu căutare și restaurare în lot.',
  'product.drive.f2':
    'Încărcare prin tragere sau lipire, avertizări de conflict, anularea încărcărilor, anularea mutării/redenumirii și acțiuni în lot.',
  'product.drive.f3':
    'Linkuri de partajare cu două niveluri (vizualizare sau editare), parolă și expirare, plus etichete de sensibilitate care blochează linkurile publice unde nu își au locul.',
  'product.drive.f4': 'Istoric al versiunilor cu restaurare și comparare alăturată a versiunilor.',
  'product.drive.f5':
    'Vizualizatoare integrate fără descărcare: imagini cu zoom, rotire și prezentare, Markdown formatat, tabele CSV, PDF-uri și previzualizare/extragere ZIP.',
  'product.drive.f6':
    'Crearea și editarea fișierelor text simplu direct în pagină sau deschiderea documentelor de birou în Docus, Calcus, Diapos și CertiPDF.',
  'product.drive.f7':
    'Organizați paginile PDF direct din Drive: selectare, reordonare, ștergere, rotire, numerotare, filigran, anteturi și subsoluri.',
  'product.drive.f8':
    'Seif criptat post-cuantic pe dispozitiv (age-MLKEM768-X25519), deblocat o singură dată cu Sytue ID și partajat în toată suita.',
  'product.drive.f9':
    'Conectați propria stocare: Google Drive, Microsoft OneDrive, bucketuri S3, WebDAV sau un NAS local prin tunelul Sytue.',
  'product.drive.f10':
    'Instrumente de stocare: filtrare după tip de fișier, dimensiuni de dosare, căutare duplicate, cele mai mari elemente și exportul listei dosarului în CSV.',
  'product.drive.f11':
    'Partajați într-un canal Rooms, atașați în Mail fără duplicarea fișierului sau copiați un videoclip direct în Sytue Cast.',
  'product.drive.f12':
    'Acces WebDAV și client desktop nativ integrat în managerul de fișiere al sistemului.',
  'product.drive.f13': 'Stocare S3 în regiuni europene, cu cota dumneavoastră mereu vizibilă.',
  'product.drive.f14': 'Coadă offline în aplicația nativă și căutare din toată suita.',
  'product.docs.f1':
    'Editare colaborativă în timp real cu prezență live, panou Activitate și apeluri vocale/video directe din document.',
  'product.docs.f2':
    'Panglică cu file: Pornire, Inserare, Aspect, Referințe, Corespondență și Revizuire.',
  'product.docs.f3':
    'Stiluri proprii de paragraf și caracter, majuscule mici, spațiere între litere, borduri și umbrire, stiluri de subliniere, tăiere dublă și efecte de text.',
  'product.docs.f4':
    'Machetare completă: secțiuni cu dimensiuni și margini proprii, anteturi/subsoluri pentru prima pagină și pagini pare, coperte, letrine, numere de rând, despărțire în silabe și marcaje invizibile (¶).',
  'product.docs.f5':
    'Editor vectorial de desene, 62 de forme Office (28 cu mânere galbene și gradienți), SmartArt, diagrame, casete de text cu încadrare și luminozitate/contrast/recolorare pentru imagini.',
  'product.docs.f6':
    'Tabele cu galerie de 24 de stiluri, sortare, conversie text-tabel și invers, plus rapoarte Power BI încorporate.',
  'product.docs.f7':
    'Editor de ecuații, marcaje, linkuri interne, structură pliabilă, cuprins, liste de figuri și tabele, note de subsol și citări în MLA, Chicago, ISO 690 și IEEE.',
  'product.docs.f8': 'Corespondență: îmbinare de date pentru scrisori, plicuri și etichete.',
  'product.docs.f9':
    'Comentarii în fir, urmărirea modificărilor, comparare alăturată a versiunilor și secțiuni protejate pe persoană.',
  'product.docs.f10':
    'Scriere și accesibilitate: căutare și înlocuire cu regex, autocorectare, obiectiv de cuvinte, lizibilitate, mod concentrare, citire cu voce tare și verificator de accesibilitate.',
  'product.docs.f11':
    'Șabloane ale organizației cu versiuni, blocuri reutilizabile, teme de marcă actualizabile dintr-un clic și linkuri publice cu parolă și expirare.',
  'product.docs.f12':
    'Asistent IA opțional pentru rescriere, traducere sau rezumare, doar dacă organizația îl activează.',
  'product.docs.f13':
    'Export în ODT, DOCX, PDF/UA-1 accesibil, HTML și Markdown; deschiderea fișierelor Word și OpenDocument din Drive.',
  'product.docs.f14':
    'Anteturi, subsoluri, numerotare personalizată a paginilor, simboluri și filigrane.',
  'product.docs.f15':
    'Salvare automată în Drive-ul dumneavoastră european, cu istoric complet al versiunilor.',
  'product.sheets.f1':
    'Peste 850 de formule cu ajutor contextual, recalculare instantanee și gestionarea numelor (la nivel de registru sau de foaie).',
  'product.sheets.f2':
    'Auditul formulelor: afișarea formulelor, urmărirea precedentelor și dependenților, evaluare pas cu pas, fereastră de supraveghere, panouri divizate și Salt la special.',
  'product.sheets.f3':
    'Formatare: stiluri de celulă, formatare condiționată (medii, date, pictograme, bare), subliniere dublă și contabilă, rotire text, micșorare la încadrare și formate numerice regionale.',
  'product.sheets.f4':
    'Instrumente de date: Analiză rapidă (Ctrl+Q), completare rapidă după exemplu, serii, foaie de prognoză, consolidare, statistici de coloană, casete de selectare și validare.',
  'product.sheets.f5':
    'Vizualizări de filtrare personale cu nume, filtru avansat pe criterii, sortare pe mai multe coloane și sortare/filtrare după culoare sau pictogramă.',
  'product.sheets.f6':
    'Diagrame și elemente vizuale: cascadă, histogramă, Pareto, pâlnie, cutie cu mustăți, treemap, solară, bule, bursă, diagrame pivot, minidiagrame, linii de tendință, bare de eroare și axe secundare.',
  'product.sheets.f7':
    'Tabele pivot cu câmpuri și elemente calculate, grupare, diferențe, clasamente, cronologii, slicere și detalii la nivel de celulă.',
  'product.sheets.f8':
    'Date externe: aduceți, transformați pas cu pas și reîmprospătați date din PostgreSQL, MySQL, MariaDB, SQL Server, API-uri REST și Sytue Dashboards.',
  'product.sheets.f9':
    'Solver pentru găsirea valorii care atinge un obiectiv, plus scripturi de utilizator și macrocomenzi.',
  'product.sheets.f10':
    'Forme și imagini pe foaie: 62 de forme Office cu mânere galbene, gradienți, reflexie, strălucire, teșire și ajustări de imagine.',
  'product.sheets.f11':
    'Foi protejate cu zone editabile pe persoană, comentarii ancorate de celule și colaborare în timp real cu prezență.',
  'product.sheets.f12':
    'Configurare de imprimare: zonă de imprimare, rânduri/coloane de titlu repetate, margini, dimensiune hârtie și încadrare pe pagini.',
  'product.sheets.f13':
    'Căutare în întregul registru, evidențierea rândului și coloanei active și ascunderea/afișarea foilor.',
  'product.sheets.f14':
    'Export în ODS, XLSX și PDF; deschiderea fișierelor Excel și Calc din Drive.',
  'product.slides.f1':
    'Teme și palete proprii cu marca organizației, aspecte personalizate, editarea modelului principal și avertizări de contrast.',
  'product.slides.f2':
    '62 de forme Office cu mânere galbene, combinare personalizată și desen cu mâna liberă, gradienți, SmartArt, diagrame, conectori și ecuații.',
  'product.slides.f3':
    'Efecte vizuale pe forme, imagini și text: umbre exterioare și interioare, strălucire, margini moi, reflexie, teșire, efecte de text, decupare/înlocuire și luminozitate/contrast/recolorare.',
  'product.slides.f4':
    'Galerie cu 24 de stiluri de tabel, secțiuni cu nume în banda de diapozitive, vizualizare structură și reutilizarea diapozitivelor din alte prezentări cu secțiuni și comentarii.',
  'product.slides.f5':
    'Video și audio încorporate cu decupare în aplicație, subtitrări WebVTT multilingve și narațiune vocală pe diapozitiv.',
  'product.slides.f6':
    'Prezentare pe tot ecranul cu vizualizare prezentator, pauză de cronometru, indicator laser (L), creion și radieră live (D/E) și grilă de diapozitive (G).',
  'product.slides.f7':
    'Prezentări personalizate, repetiția duratelor, animații și tranziții (ștergere, acoperire, descoperire, divizare, casetă) cu durată și întârziere.',
  'product.slides.f8':
    'Prezentați în direct prin Sytue Cast, cu programarea transmisiunii și sincronizarea diapozitivului activ.',
  'product.slides.f9':
    'Colaborare în timp real cu prezență, comentarii ancorate pe diapozitiv, anulare/refacere globală și apeluri direct din prezentare.',
  'product.slides.f10':
    'Protejați diapozitivele, obiectele sau modelul principal împotriva modificărilor, cu sau fără parolă.',
  'product.slides.f11':
    'Verificator de accesibilitate pentru diapozitive și modelul principal, căutare și înlocuire în notițele prezentatorului și imprimare de materiale sau pagini cu notițe.',
  'product.slides.f12':
    'Export în ODP, PPTX și PDF; deschiderea fișierelor PowerPoint și Impress din Drive.',
  'product.slides.f13': 'Salvare automată cu istoric complet al versiunilor.',
  'product.pdf.f1':
    'Vizualizator rapid cu cuprins, miniaturi, căutare evidențiată, revenire la punctul anterior, reluare de unde ați rămas, moduri de hârtie întunecată și sepia, derulare automată și mod prezentare.',
  'product.pdf.f2':
    'Adnotări: evidențiere, subliniere, tăiere, comentarii în fir, desen liber, forme, săgeți, ștampile proprii și controale de contur, umplere și opacitate.',
  'product.pdf.f3':
    'Casete de text, măsurători de distanță și arie, capturi de zone și extragerea imaginilor.',
  'product.pdf.f4':
    'Formulare: completați câmpurile existente sau creați și editați propriile câmpuri.',
  'product.pdf.f5':
    'Semnături digitale: semnați cu certificatul sistemului (inclusiv sigilii calificate) și solicitați semnături de la persoane din interiorul sau exteriorul organizației.',
  'product.pdf.f6':
    'Panou de verificare a semnăturilor cu verificări opționale de revocare OCSP/CRL și suport pentru Lista de încredere a UE.',
  'product.pdf.f7':
    'Înnegrire permanentă: ce marcați dispare din fișierul însuși, nu doar din vizualizare.',
  'product.pdf.f8':
    'Organizator vizual de pagini: îmbinare, împărțire în fișiere, extragere, ștergere, reordonare, rotire, intercalare, împărțirea paginilor duble, mai multe pe coală și broșură.',
  'product.pdf.f9':
    'Decupare vizuală sau tăiere automată a marginilor albe, numerotare de pagini (inclusiv Bates), anteturi, subsoluri, filigrane, fundaluri și metadate editabile.',
  'product.pdf.f10': 'Comparare alăturată a două PDF-uri și imprimare selectivă a paginilor alese.',
  'product.pdf.f11':
    'Strat de text OCR pentru căutare în PDF-uri scanate (când organizația activează Sytue AI).',
  'product.pdf.f12': 'Documente protejate prin parolă și permisiuni granulare.',
  'product.pdf.f13': 'Citire cu voce tare cu controale vocale și anularea modificărilor recente.',
  'product.pdf.f14':
    'Suport complet pe dispozitiv pentru PDF-urile din seiful criptat Drive: protejați, înnegriți, semnați, comparați și certificați fără ca fișierele să părăsească dispozitivul.',
  'product.calendar.f1':
    'Vizualizări pe lună, săptămână, 2–6 zile, zi și agendă, cu puncte de evenimente în minicalendar, „Astăzi”, format 12/24 h, primă zi configurabilă și reîmprospătare automată.',
  'product.calendar.f2': 'Al doilea fus orar afișat alături de programul principal.',
  'product.calendar.f3':
    'Recurență flexibilă (zilnic, săptămânal, lunar la fiecare N sau după poziția în lună); editați doar acesta, acesta și următoarele sau toate.',
  'product.calendar.f4':
    'Mementouri per eveniment cu amânare, buton direct „Participați la întâlnire” și alerte native de sistem care sună și cu aplicația închisă (inclusiv pentru calendare partajate).',
  'product.calendar.f5':
    'Invitații cu răspunsuri (particip, poate, nu), lipirea mai multor participanți cu completare automată din Contacts și ascunderea evenimentelor refuzate.',
  'product.calendar.f6':
    '„Găsiți un interval” liber între persoanele invitate, stare liber/ocupat, avertizări de suprapunere și disponibilitate partajabilă.',
  'product.calendar.f7': 'Săli și resurse rezervabile, cu disponibilitate în timp real.',
  'product.calendar.f8':
    'Calendare partajate cu permisiuni, seturi de calendare, calendar implicit și calendare partajate cu dumneavoastră.',
  'product.calendar.f9':
    'Abonare la calendare externe (ICS), import de fișiere .ics, mai multe calendare colorate și colorarea evenimentelor individuale.',
  'product.calendar.f10':
    'Șabloane de evenimente, creare rapidă, durate predefinite, linkuri clicabile și crearea evenimentelor direct din Mail sau Notepads.',
  'product.calendar.f11':
    'Duplicați un eveniment sau copiați-l în altă zi ori calendar și exportați-l ca .ics sau în calendarul sistemului.',
  'product.calendar.f12': 'Imprimați agenda sau salvați-o ca PDF.',
  'product.calendar.f13':
    'Funcționează cu orice client CalDAV: Apple Calendar, Thunderbird și altele.',
  'product.calendar.f14': 'Coadă offline și widgeturi native de calendar pe desktop și mobil.',
  'product.contacts.f1':
    'Agende, inclusiv directorul comun al organizației și gruparea pe organizație.',
  'product.contacts.f2':
    'Fișă completă: telefoane, e-mailuri, adrese, organizație, zi de naștere, aniversări, notițe rapide cu dată, relații și fotografie.',
  'product.contacts.f3':
    'Panou de interacțiuni recente cu ultimele e-mailuri și evenimente din Calendar cu acea persoană, plus colegi din aceeași organizație.',
  'product.contacts.f4':
    'Etichete (create din mers la etichetare), favorite și contacte vizualizate recent.',
  'product.contacts.f5':
    'Detectarea și îmbinarea duplicatelor fără pierdere de date, avertizare la creare dacă persoana există deja și filtru de fișe incomplete.',
  'product.contacts.f6':
    'Import și export vCard și CSV; duplicare, copierea fișei sau a linkului, partajare prin e-mail sau exportul unui singur contact.',
  'product.contacts.f7':
    'Acțiuni în lot: copierea e-mailurilor, vizualizarea telefoanelor sau programarea unei întâlniri pentru selecție, plus coș cu recuperare completă.',
  'product.contacts.f8':
    'Căutare instantanee cu operatori, sortare după nume de familie și completare automată la scrierea în Mail și Calendar.',
  'product.contacts.f9': 'Funcționează cu orice client CardDAV.',
  'product.contacts.f10':
    'Zile de naștere și aniversări apropiate din agendă, cu adăugare în Calendar dintr-un clic.',
  'product.contacts.f11':
    'Porniți o întâlnire, trimiteți un SMS sau copiați o adresă de e-mail fără a părăsi fișa.',
  'product.contacts.f12': 'Relații clicabile care deschid direct contactul asociat.',
  'product.contacts.f13':
    'Disponibil offline pe desktop și mobil, cu sincronizare opțională cu Sytue.',
  'product.notes.f1':
    'Carnete imbricate cu pictogramă, culoare, favorite și arhivă; patru vizualizări: pânză liberă, coloane, listă și panou pe etichete.',
  'product.notes.f2':
    'Jurnal zilnic pe zi, săptămână și lună, „În această zi” din anii anteriori, agenda Calendar integrată și sintaxă de captură rapidă.',
  'product.notes.f3':
    'Vizualizare unificată Sarcini din toate carnetele (în așteptare, finalizate, anulate, amânare, reportare cu subsarcini) și mementouri recurente active chiar cu aplicația închisă.',
  'product.notes.f4':
    'Editor pe blocuri cu meniuri „/” și „+”: casete evidențiate, secțiuni pliabile, etichete de stare, decizii, date, coloane, cod evidențiat, imagini și fișiere.',
  'product.notes.f5':
    'Desen liber în orice notiță cu Apple Pencil, S Pen și alte creioane digitale (presiune, radieră și dublă atingere), salvat ca PNG cu linii editabile.',
  'product.notes.f6':
    'Douăsprezece tipuri de notițe: text, sarcini, linkuri, culoare, imagine și referințe vii către Drive, Docus, Calendar, Rooms și alte notițe.',
  'product.notes.f7':
    'Linkuri wiki „[[” între notițe, mențiuni „@”, linkuri inverse, Markdown în linie, calcul rapid „=”, selector de emoji („:”) și mânere pentru reordonarea sau conversia blocurilor.',
  'product.notes.f8':
    'Tabele sortabile cu rânduri de antet, totaluri, celule îmbinate și copiere/lipire CSV, plus casete bifabile fără deschiderea editorului.',
  'product.notes.f9':
    'Scriere concentrată: lățime de citire, mod concentrare, obiectiv de cuvinte, cuprins, timp de citire, căutare și înlocuire în notiță sau carnet și șabloane proprii.',
  'product.notes.f10':
    'Instrumente pentru notițe: îmbinarea notițelor, împărțirea după titluri, conversia casetelor în sarcini, compararea versiunilor, protejarea notițelor și copierea ca Markdown.',
  'product.notes.f11': 'Vizibilitate pe carnet: privat, personal, organizație sau link public.',
  'product.notes.f12':
    'Criptare end-to-end pentru carnetele sensibile, deblocată automat cu Sytue ID, plus blocare la inactivitate: Sytue nu le poate citi.',
  'product.notes.f13':
    'Dumneavoastră decideți ce carnete intră în căutarea suitei, cu filtre și căutări recente.',
  'product.notes.f14':
    'Exportați un carnet întreg sau o singură notiță în HTML, PDF, Markdown și altele; importați copii de siguranță.',
  'product.notes.f15':
    'Partajați o notiță într-un canal Rooms, trageți sau lipiți pentru a crea notițe și mutați sau duplicați carnete.',
  'product.notes.f16': 'Coadă completă de captură offline și citirea carnetelor deschise.',
  'product.photos.tagline':
    'Fotografiile dvs. și un editor de imagini nedistructiv complet, fără a părăsi Europa.',
  'product.photos.standard':
    'Originale în Sytue Drive; motor de editare unificat în browser și aplicațiile native',
  'product.photos.p1':
    'Cronologie pe zi, lună sau an, albume, comparare alăturată și galerie criptată end-to-end.',
  'product.photos.p2':
    'Straturi nedistructive, grupuri, măști, moduri de amestec, efecte de strat, ajustări și filtre live.',
  'product.photos.p3':
    'Retușare completă, Liquify, pictură cu pensule proprii și ABR, deformare pe plasă, proiecție 360° și stilou vectorial.',
  'product.photos.p4':
    'Fiecare editare este o rețetă: originalul din Drive nu este atins, cu istoric ramificat și instantanee.',
  'product.photos.f1':
    'Cronologie pe zi, lună sau an cu salt la dată, grilă aliniată, selecție multiplă, amintiri, detectare duplicate și comparare alăturată a 2 până la 10 fotografii.',
  'product.photos.f2':
    'Albume (creare, redenumire, fixare, căutare, sortare, copertă), vizualizator pe tot ecranul cu prezentare, text alternativ și sugestii de albume IA opționale și coș cu restaurare.',
  'product.photos.f3':
    'Originalele stau în Sytue Drive, datele EXIF se citesc local, fotografiile și albumele criptate end-to-end funcționează firesc, iar exportul rulează la rezoluție completă.',
  'product.photos.f4':
    'Motor nedistructiv de rețete compilat o singură dată în Go pentru pixeli identici în browser, aplicațiile native și exportul pe server la rezoluție completă.',
  'product.photos.f5':
    'Stivă completă de straturi: grupuri imbricate, măști de tăiere, opacitate, toate modurile de amestec, intervale tonale, blocare, legare, etichete de culoare, căutare, izolare, stări și 10 efecte de strat.',
  'product.photos.f6':
    'Plasați altă fotografie din galerie ca strat cu propria editare: mutare, scalare, înclinare, rotire, oglindire, repetare ca model, umplere sau hartă de deplasare.',
  'product.photos.f7':
    'Selecții complete: cadre, lasou liber/poligonal/magnetic, baghetă magică, pensulă de selecție, selecție de subiect și obiect pe dispozitiv, după culoare, lumină, canal sau strat, pensulă de rafinare, salvare și export.',
  'product.photos.f8':
    'Măști nedistructive: pensulă, gradienți multipunct, luminozitate, culoare, canal, bandă de frecvență, formă de strat și măști compuse — mobile, rotibile și rafinabile.',
  'product.photos.f9':
    'Ajustări de lumină și culoare: expunere, niveluri, curbe, HSL pe culoare, recolorare, mixer de canale, culoare selectivă, hartă de gradient, tonare divizată, punct gri, corecție obiectiv, hartă de normale, presetări și LUT 3D (import/export .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtre live: estompare gaussiană, mediană, bilaterală, punctuală și de profunzime, claritate, detaliu și zgomot, praf și zgârieturi, eliminarea modelelor spectrale, iluminare, relief, semiton, distorsionare, Voronoi, deplasare și ecuații proprii.',
  'product.photos.f11':
    'Retușare completă: umplere după conținut pe dispozitiv, eliminarea petelor, petic, clonare și vindecare (cu scalare, rotire, oglindire sau altă fotografie), întindere, luminare/întunecare tonală, ochi roșii, straturi de retuș și separare de frecvențe.',
  'product.photos.f12':
    'Liquify pe plasă: împingere, umflare, strângere, vârtej, turbulență, clonare, reconstrucție și înghețare de zone, cu intensitate și profil de pensulă configurabile.',
  'product.photos.f13':
    'Straturi de pictură cu 32 de pensule integrate, pensulă pixel, pensulă de amestec lumină sau pigmenți, înlocuire de culoare, umplere, radiere de fundal și culoare, pensulă de anulare, simetrie, stabilizator și culori duble.',
  'product.photos.f14':
    'Editor și categorii de pensule proprii: creați pensule de la zero, dintr-o imagine sau selecție, importați/exportați pachete .abr și desenați cu presiune, radieră și dublă atingere pe Apple Pencil, S Pen și creioane digitale.',
  'product.photos.f15':
    'Redimensionare imagine (7 algoritmi de reeșantionare, inclusiv xBR și EPX pentru pixel art, cu DPI) și pânză; decupare la dimensiune exactă, raport, selecție sau în afara cadrului cu ghidaje, dezvăluire și îndreptare după linie.',
  'product.photos.f16':
    'Straturi nedistructive de geometrie: deformare pe plasă Bézier, perspectivă cu unul și două planuri, puncte de ancoră și proiecție live pentru editarea directă a suprafețelor înclinate sau a fotografiilor 360°.',
  'product.photos.f17':
    '25 de forme vectoriale parametrice cu dimensiuni editabile, coduri QR vii, umpleri și contururi solide sau cu gradient, linii punctate, capete, săgeți, profile de presiune și blocuri de text.',
  'product.photos.f18':
    'Instrumentul Stilou și editarea nodurilor Bézier (ascuțite, netede și automate), plus forme compuse nedistructive și operații booleene (adunare, scădere, intersecție, excludere, divizare și unire).',
  'product.photos.f19':
    'Rigle (cu scară reală), ghidaje, coloane, margini, grile standard și izometrice, aliniere universală, măsurare distanță/unghi/arie, info indicator, eșantioane de culoare și analizoare live (histogramă, formă de undă, paradă, vectorscop, densitate spectrală).',
  'product.photos.f20':
    'Zoom, deplasare și rotire fluidă a pânzei cu lupă, navigator, vizualizări salvate, a doua vizualizare, grilă de pixeli și perdea înainte/după, plus arbore ramificat de istoric (salvabil cu fotografia) și instantanee.',
  'product.rooms.f1':
    'Canale publice și private pe categorii, mesaje directe, grupuri și conversații între organizații prin @utilizator global.',
  'product.rooms.f2':
    'Mesagerie criptată end-to-end pe dispozitive prin Matrix, deblocată automat cu Sytue ID, cu recuperare automată a cheilor și citire offline la reconectare.',
  'product.rooms.f3':
    'Fire, reacții, citate, mențiuni, mesaje fixate și salvate, răspunsuri salvate, ciorne, mementouri, selecție multiplă și anularea ștergerii.',
  'product.rooms.f4':
    'Formatare cu bara „Aa” și scurtături: aldin, cursiv, cod, citate, liste, linkuri spre #canale și adrese web.',
  'product.rooms.f5':
    'Atașamente, imagini cu zoom, GIF-uri și emoji personalizate; partajați fișiere din Drive sau salvați atașamentele criptate direct în Drive.',
  'product.rooms.f6':
    'Mesaje vocale, trimitere programată, prioritate, confirmare de citire, „văzut de” și mesaje lungi pliabile.',
  'product.rooms.f7': 'Comenzi cu bară oblică „/” și carduri: sondaje și sarcini atribuibile.',
  'product.rooms.f8':
    'Apeluri video în canal: cameră, ecran, mână ridicată, chat, înregistrare, apăsare pentru vorbire, avertizare de microfon oprit, scurtături și durata apelului.',
  'product.rooms.f9':
    'Întâlniri programate, linkuri de invitație și conexiuni externe (inclusiv linkuri Google Meet).',
  'product.rooms.f10': 'Boți, webhookuri și integrări cu alte instrumente.',
  'product.rooms.f11':
    'Fișe de persoană (stare, e-mail, oră locală, mesaj, apel), prezență, stare personalizată, notificări pe canal, previzualizări ascunse și setări de sunet pe dispozitiv.',
  'product.rooms.f12':
    'Filtru de canale cu mesaje necitite, vizualizare dedicată Mențiuni și salt la orice dată.',
  'product.rooms.f13': 'Căutare în istoric, inclusiv din toată suita.',
  'product.rooms.f14': 'Timp real prin WebSocket, cu reconectare rapidă și fără mesaje pierdute.',
  'product.rooms.f15':
    'Comutare rapidă între canale cu Ctrl+G, marcarea tuturor ca citite și scurtături de tastatură cu „?”.',
  'product.rooms.f16': 'Aplicații native complete pentru desktop și mobil cu notificări de sistem.',
  'product.cast.tagline':
    'Videoclipurile și transmisiunile dumneavoastră, la cerere și în timp real, fără a părăsi Europa.',
  'product.cast.standard': 'Redare HLS în navigator; ingest RTMP din orice program de difuzare',
  'product.cast.p1': 'Încărcați un videoclip, alegeți calitățile și convertiți-l în 8 formate.',
  'product.cast.p2':
    'Transmiteți live dintr-un program, browser sau aplicație — ori înregistrați și decupați offline.',
  'product.cast.p3':
    'Patru niveluri de vizibilitate: public, nelistat, organizație sau persoane anume.',
  'product.cast.p4':
    'Capitole, subtitrări, notițe cu marcaj temporal, chat live și comentarii moderate.',
  'product.cast.f1':
    'Încărcați videoclipuri de până la 8 GiB cu coadă și progres, alegerea calităților de transcodare și estimarea spațiului, păstrând originalul.',
  'product.cast.f2':
    'Descărcați originalul sau convertiți videoclipuri în MP4, WebM, MOV, MKV, GIF, MP3, M4A ori Opus.',
  'product.cast.f3':
    'Redare adaptivă care reține calitatea, volumul și viteza (0,5× la 2×), imagine în imagine, mod cinema, temporizator de oprire și subtitrări proprii.',
  'product.cast.f4':
    'Capitole pe bara de derulare, marcaje temporale clicabile, pas cadru cu cadru, buclă pe segment, salvarea/copierea unui cadru și partajare de la un moment ales.',
  'product.cast.f5':
    'Transmisiune live din programe de difuzare prin RTMP, cu o cheie personală de flux ce poate fi schimbată oricând.',
  'product.cast.f6':
    'Intrați în direct din browser sau aplicație cu selector de cameră/microfon și indicator de nivel, ori înregistrați fără difuzare și decupați înainte de publicare.',
  'product.cast.f7':
    'Partajarea ecranului în browsere, sisteme desktop și Android compatibile; înregistrările transmisiunilor devin automat videoclipuri la cerere.',
  'product.cast.f8':
    'O pagină principală publică și un canal indexabil pentru fiecare organizație.',
  'product.cast.f9':
    'Linkuri nelistate, videoclipuri doar pentru organizație sau acces pentru persoane anume după @utilizator.',
  'product.cast.f10':
    'Chat live și comentarii în fir cu marcaj temporal (cu căutare și sortare), moderate de cine publică și de administrația organizației.',
  'product.cast.f11':
    'Bibliotecă personală: continuare vizionare, listă „De văzut mai târziu”, notițe private cu minut, editor de capitole și gestionarea videoclipurilor în lot.',
  'product.cast.f12':
    'Player încorporabil personalizabil și oEmbed pentru videoclipuri publice și nelistate.',
  'product.cast.f13':
    'Spațiul se contorizează în cota dumneavoastră din Sytue Drive; totul în Uniunea Europeană.',
  'product.cast.f14':
    '„Încărcați în Cast” din Sytue Drive: o copie a videoclipului ajunge în Cast, iar fișierul rămâne în Drive.',
  'product.pages.tagline':
    'Site-ul web al companiei dumneavoastră și magazinul său, proiectate într-un editor vizual și publicate fără a ieși din Europa.',
  'product.pages.standard':
    'HTML și CSS statice și accesibile, fără cookie-uri de la terți; export către Astro',
  'product.pages.p1':
    'Un editor vizual cu cadre care se adaptează singure la computer, tabletă și telefon.',
  'product.pages.p2':
    'Peste 140 de șabloane pe domenii, cu texte reale și fotografii din domeniul public.',
  'product.pages.p3': 'Un magazin cu catalog, coș și încasări în contul companiei dumneavoastră.',
  'product.pages.p4':
    'Propriul dumneavoastră domeniu cu certificat automat sau o adresă pe sites.sytue.eu.',
  'product.pages.f1':
    'Editor vizual pe cadre, cu aranjare automată, componente reutilizabile și secțiuni gata făcute.',
  'product.pages.f2':
    'Trei puncte de întrerupere (computer, tabletă și telefon), fiecare cu ajustările sale.',
  'product.pages.f3': 'Analiză a vizitelor fără cookie-uri, în panoul site-ului.',
  'product.pages.f4':
    'Site-uri multilingve cu adrese pe limbă, hreflang și traducere asistată de Sytue AI.',
  'product.pages.f5':
    'Imagini de pe computerul dumneavoastră, din Sytue Drive sau din Sytue Photos, cu text alternativ cerut la inserare.',
  'product.pages.f6':
    'Magazin cu variante, stocuri, TVA pe produs și plată prin Mollie, Adyen, Redsys sau Stripe.',
  'product.pages.f7':
    'Comenzi cu factură simplificată emisă de Sytue ERP și retragere direct din site.',
  'product.pages.f8':
    'Formulare cu consimțământ, o căsuță de mesaje și notificări pentru persoanele din organizația dumneavoastră.',
  'product.pages.f9':
    'Versiuni cu nume, previzualizare în spatele unui link secret și revenire la orice publicare anterioară.',
  'product.pages.f10':
    'Export al codului către Astro, React, Next.js și aplicații native, și al catalogului către Shopify, WooCommerce și alte platforme.',
  'product.pages.f11':
    'Încorporați tabele live doar-citire direct din Sytue Dashboards, cu tokenuri de conexiune revocabile.',
  'product.bases.tagline':
    'Date externe, tabele legate și rapoarte interactive, cu permisiuni și jurnal complet de modificări.',
  'product.bases.standard':
    'Conectori deschiși SQL, CSV și JSON; schema și relațiile sunt garantate de baza de date însăși',
  'product.bases.p1':
    'Rapoarte interactive pe pânză 16:9: diagrame, carduri, tabele, matrice, slicere și filtrare încrucișată.',
  'product.bases.p2':
    'Alimentați tabele din PostgreSQL, MySQL, MariaDB, SQL Server sau API-uri REST, cu reîmprospătare manuală sau programată.',
  'product.bases.p3':
    'Clienți, comenzi sau stocuri în tabele legate, cu câmpuri calculate, vizualizări, formulare și scripturi.',
  'product.bases.p4':
    'Permisiuni pe rol, jurnal complet al modificărilor și export deschis — datele rămân în UE.',
  'product.bases.f1':
    'Tabele cu câmpuri tipizate (text, număr, dată, casetă de selectare, alegere unică/multiplă, atașament, evaluare) și câmpuri calculate cu formule.',
  'product.bases.f2':
    'Relații între tabele: legi o comandă de clientul ei, iar baza de date nu lasă legătura să se rupă.',
  'product.bases.f3':
    'Rapoarte interactive multipagină pe pânză 16:9: diagrame coloană, bară, linie, arie, radială, inel și dispersie, carduri KPI, tabele, matrice, slicere și text.',
  'product.bases.f4':
    'Agregări pe server asupra întregului tabel cu filtrare încrucișată: faceți clic pe orice bară sau sector pentru a filtra restul raportului.',
  'product.bases.f5':
    'Surse externe de date: alimentați tabele doar-citire din PostgreSQL, MySQL, MariaDB, SQL Server sau API-uri REST, cu previzualizare și reîmprospătare manuală sau programată.',
  'product.bases.f6':
    'Vizualizări salvate ca grilă, panou, galerie și diagramă, cu sortare pe mai multe coloane, filtre relative de dată, grupuri pliabile, culori de rând și totaluri pe coloană.',
  'product.bases.f7':
    'Formulare publice cu câmpuri obligatorii pentru colectarea înregistrărilor și scripturi de utilizator izolate pentru automatizarea lucrului pe tabele.',
  'product.bases.f8':
    'Grilă editabilă din tastatură cu acțiuni în lot pe rânduri, copiere/umplere de zone de celule, anulare și refacere și comentarii pe înregistrare cu răspunsuri.',
  'product.bases.f9':
    'Conexiuni doar-citire cu tokenuri revocabile pentru interogarea tabelelor și vizualizărilor direct din Sytue Calcus și Sytue Webs.',
  'product.bases.f10': 'Permisiuni pe bază și pe tabel: proprietar, editor, comentator și cititor.',
  'product.bases.f11':
    'Șabloane de baze, duplicarea tabelelor, import sau adăugare CSV cu potrivire de coloane și export în CSV sau JSON.',
  'product.bases.f12':
    'Jurnal de audit al fiecărei modificări: cine, ce înregistrare și câmp, înainte și după.',
  'product.cloud.f12': 'Consum, costuri și facturare europeană în aceeași consolă.',
  'product.cloud.f11': 'Persoane, tokenuri API și jurnal de audit exportabil.',
  'product.cloud.f10': 'Analiză web care respectă confidențialitatea, fără cookie-uri.',
  'product.cloud.f9': 'Sarcini programate și șabloane de proiect.',
  'product.cloud.f8': 'Terminal în container; repornirea sau suspendarea serviciului.',
  'product.cloud.f7': 'Jurnale în timp real, metrici și monitorizare cu alerte.',
  'product.cloud.f6': 'Variabile de mediu și secrete pentru fiecare mediu.',
  'product.cloud.f5': 'Domenii proprii cu TLS automat; redirecționări și anteturi.',
  'product.cloud.f4': 'Stocare S3 și funcții gestionate.',
  'product.cloud.f3': 'Baze de date Postgres cu API REST automat și editor SQL.',
  'product.cloud.f2':
    'O previzualizare pentru fiecare PR și revenire la orice implementare cu un clic.',
  'product.cloud.f1':
    'Proiecte din depozitul dumneavoastră (GitHub, GitLab sau propriul Git) cu implementare la fiecare push.',
  'product.console.f1': 'Tablou de bord cu starea organizației și ce merită atenție astăzi.',
  'product.console.f2':
    'Conturi: integrare, suspendare, resetarea parolei și a MFA, sesiuni, aliasuri și căsuță de e-mail.',
  'product.console.f3':
    'Grupuri statice și grupuri dinamice pe bază de reguli; roluri cu permisiuni.',
  'product.console.f4': 'Acces privilegiat (PIM): activare temporară cu aprobare.',
  'product.console.f5': 'SSO cu furnizori SAML sau OIDC, cu test de conexiune; provizionare SCIM.',
  'product.console.f6': 'Reguli de acces condiționat și inventarul dispozitivelor de încredere.',
  'product.console.f7':
    'Integrări: clienți OIDC, SAML și conexiuni cu terți; înlocuirea produselor.',
  'product.console.f8': 'Aducerea conținutului: migrare de la alți furnizori.',
  'product.console.f9':
    'Editor de documente, canale Rooms, reguli Rooms între organizații și politici pentru cereri externe de semnătură.',
  'product.console.f10':
    'Guvernanță: rețineri legale, etichete de sensibilitate, evidențe de confidențialitate GDPR și DSR, moderare de conținut și politica parolelor.',
  'product.console.f11': 'Gestionarea accesului pe module Sytue ERP în întreaga organizație.',
  'product.console.f12':
    'Jurnal de audit cu export CSV și redirecționare către SIEM-ul dumneavoastră; jurnalele serviciilor.',
  'product.console.f13':
    'Domeniu și marcă proprii: sigla organizației, culoare de accent și domeniu de e-mail.',
  'product.console.f14':
    'Revizuirea accesului efectiv, fluxuri de închidere a accesului și instrumente în lot pentru conturi.',
  'product.id.f1':
    'Autentificare unică (OpenID Connect și OAuth 2.0 cu PKCE) pentru suită și aplicațiile dumneavoastră.',
  'product.id.f2':
    'Conectarea deblochează seiful criptat post-cuantic în Drive, Mail, Photos, Notepads și Rooms — cheia dvs. nu părăsește niciodată dispozitivul în clar.',
  'product.id.f3': 'Chei de acces (WebAuthn) și MFA TOTP cu coduri de recuperare.',
  'product.id.f4':
    'Conectare cu e-mail, @utilizator global sau număr mobil verificat și schimbarea adresei personale păstrând-o pe cea veche rezervată ca alias.',
  'product.id.f5': 'Parole de aplicație pentru IMAP și clienți care nu acceptă OIDC.',
  'product.id.f6': 'Sesiuni și dispozitive: revocați una sau toate celelalte.',
  'product.id.f7':
    'Federare SAML cu IdP-ul dumneavoastră și Sytue ca IdP SAML pentru alte aplicații.',
  'product.id.f8': 'Provizionare SCIM din directorul dumneavoastră.',
  'product.id.f9': 'Invitații, verificare prin e-mail și SMS și recuperarea parolei.',
  'product.id.f10': 'Profil pentru iPhone și Mac (.mobileconfig) dintr-o atingere.',
  'product.id.f11': 'Politici de parole și reguli de acces stabilite de organizație.',
  'product.id.f12':
    'Export de date GDPR cu autoservire, ștergerea contului cu termen de 30 de zile pentru anulare, înregistrare dinamică a clienților (DCR) și descoperire standard.',
  'product.erp.f1':
    'Douăzeci și patru de module și treizeci și șase de modele într-un singur serviciu și o singură bază de date.',
  'product.erp.f2':
    'Catalogul de modele este date: fiecare modul își declară câmpurile, stările și coloanele listei.',
  'product.erp.f3':
    'Un modul nou este un singur fișier JSON — fără DDL, fără migrare și fără blocarea tabelelor.',
  'product.erp.f4':
    'Un singur API pentru toate cele treizeci și șase de modele și o interfață cu vizualizări salvate, panouri Kanban, vizualizare calendar și coloane personalizate.',
  'product.erp.f5':
    'Contabilitate în partidă dublă cu sume în cenți întregi; nicio cifră în virgulă mobilă.',
  'product.erp.f6':
    'Baza de date verifică echilibrul la confirmarea tranzacției, nu codul aplicației.',
  'product.erp.f7':
    'Înregistrările închise sunt imuabile: nu pot fi editate, șterse sau completate cu rânduri noi, cu închidere de perioadă contabilă.',
  'product.erp.f8':
    'Un document, o înregistrare: o reîncercare sau două file deschise nu pot dubla veniturile.',
  'product.erp.f9':
    'Facturare spaniolă și europeană: lanț inalterabil VERI*FACTU, facturi electronice Facturae și UBL, note de credit, generare PDF și trimitere prin e-mail.',
  'product.erp.f10':
    'Creanțe, datorii și rapoarte: vechimea soldurilor, mementouri de plată în lot, prognoză de flux de numerar, import bancar Norma 43, registru mare, balanță de verificare, cont de profit și pierdere și bilanț.',
  'product.erp.f11':
    'Punct de vânzare (POS) integrat: catalog, coș, scanare coduri de bare, încasare numerar și card, vânzări puse în așteptare și închidere de casă cu inventar.',
  'product.erp.f12':
    'Permisiuni pe modul și acțiune, fluxuri de aprobare, conectori externi (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards și Sytue AI opțional cu confirmare.',
  'product.erp.f13':
    'Denumirile comune sunt disponibile în toate cele 26 de limbi, iar un câmp netradus împiedică pornirea serviciului.',
  'product.erp.f14':
    'Liste bazate pe indecși: prima pagină din douăzeci de mii de rânduri este servită în mai puțin de o milisecundă.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Descărcări — Sytue One pentru desktop și mobil',
  'meta.downloads.description':
    'Aplicații native Sytue One pentru macOS, Windows, Linux, iOS și Android. Suita completă pe dispozitivul dumneavoastră, cu integrările fiecărui sistem.',
  'downloads.overline': 'Aplicații',
  'downloads.h1': 'Sytue One pe dispozitivul dumneavoastră',
  'downloads.intro':
    'Aplicații reale pentru desktop și mobil: se instalează, funcționează 100% offline fără cont necesar (conectarea la Sytue este opțională, cu încărcare ghidată a datelor locale), anunță prin notificările sistemului și deschid fișiere direct de pe dispozitiv.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'Aplicații native care își desenează interfața direct pe placa grafică — fără browser integrat, cu pornire rapidă, actualizări automate semnate, widgeturi interactive de sistem și utilizare completă offline.',
  'downloads.apps.title': 'Doar ce vă trebuie',
  'downloads.apps.body':
    'Sytue One acoperă întreaga zi de lucru. Dacă doriți doar unitatea, Sytue Drive se poate instala separat.',
  'downloads.includes': 'Include:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Aplicații native iOS și Android cu mod offline, widgeturi interactive pe ecranul principal, notificări de sistem, suport Apple Pencil și S Pen și aspect adaptiv pentru tablete și telefoane pliabile.',
  'downloads.selfhost.title': 'Organizația dumneavoastră are domeniu propriu?',
  'downloads.selfhost.body':
    'Aplicațiile native se conectează la sytue.eu. Dacă organizația dumneavoastră are o instalare proprie, autentificați-vă din browser pe domeniul ei: suita funcționează la fel pe web.',
  'downloads.yourSystem': 'Sistemul dumneavoastră',
  'downloads.signInToGet': 'Conectați-vă pentru a descărca',
  'downloads.direct': 'Descarcă {format}',
  'downloads.checksums': 'Verifică sumele SHA-256',
  'downloads.store': 'Vedeți în {format}',
  'downloads.soon': 'În curând în {format}',
  'downloads.browser.text':
    'Preferați browserul? Suita completă funcționează la fel pe web, fără nimic de instalat:',
  'downloads.browser.link': 'deschideți Sytue One',
  'platform.macos.req': 'macOS 11 sau mai nou · Apple Silicon și Intel',
  'platform.windows.req': 'Windows 10 sau mai nou · 64 de biți',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 de biți (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 de biți',
  'platform.ios.req': 'iOS 14 sau mai nou',
  'platform.android.req': 'Android 6.0 sau mai nou',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Fiecare aplicație din suită este un serviciu propriu, construit pe protocoale deschise și publicate.',
  'footer.products': 'Produse',
  'footer.resources': 'Resurse',
  'footer.legal': 'Legal',
  'footer.suite': 'Suita',
  'footer.downloads': 'Descărcați aplicațiile',
  'footer.sales': 'Contactați echipa de vânzări',
  'footer.privacy': 'Confidențialitate și GDPR',
  'footer.accessibility': 'Accesibilitate',
  'footer.openSource': 'Cod deschis',
  'footer.legalNotice': 'Mențiuni legale',
  'footer.terms': 'Termeni',
  'footer.copyright':
    '© {year} Sytue · Date găzduite în UE (Scaleway fr-par / nl-ams · zonă proprie în Madrid).',
  'footer.privacyNotice':
    'Nu vindem datele dumneavoastră și nu le partajăm cu terți. Nu le folosim pentru profilare, publicitate sau pentru antrenarea ori îmbunătățirea serviciilor noastre sau ale altora. Sunt criptate în tranzit și la stocare și părăsesc infrastructura noastră europeană doar când este strict necesar pentru facturare, pentru notificări când aplicația este închisă (serviciul push vede doar dispozitivul și ora, niciodată conținutul) și în integrările pe care le activați, unde terțul vă va cere aprobarea pentru datele pe care le va folosi.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Pagina nu a fost găsită — Sytue One',
  'notFound.overline': 'Eroare 404',
  'notFound.title': 'Această pagină nu a fost găsită',
  'notFound.body':
    'Linkul s-ar putea să se fi schimbat. Reveniți la pagina de start sau explorați suita.',
  'notFound.home': 'Înapoi la pagina de start',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Mențiuni legale — Sytue One',
  'meta.legal.description':
    'Datele de identificare ale titularului www.sytue.eu și ale serviciului Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Mențiuni legale',
  'aviso.intro':
    'În conformitate cu articolul 10 din Legea spaniolă 34/2002 din 11 iulie privind serviciile societății informaționale și comerțul electronic (LSSI), acestea sunt datele de identificare ale titularului acestui site și ale serviciului Sytue One.',
  'aviso.review.body':
    'Datele de registru din aceste mențiuni au fost verificate în Registrul Comerțului. Restul textului se află în revizuire juridică, iar formularea sa se poate schimba fără ca ceea ce descrie să se schimbe.',
  'aviso.owner.title': 'Titular',
  'aviso.owner.name': 'Denumire',
  'aviso.owner.form': 'Formă juridică',
  'aviso.owner.formValue':
    'Societate cu răspundere limitată cu asociat unic (sociedad limitada unipersonal) de drept spaniol',
  'aviso.owner.nif': 'Cod de identificare fiscală (NIF)',
  'aviso.owner.address': 'Sediu social',
  'aviso.owner.registry': 'Înregistrare',
  'aviso.owner.registryValue':
    'Registrul Comerțului din Madrid (Registro Mercantil de Madrid), secțiunea 8, fila M-887153, înscrierea 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Site web',
  'aviso.scope.title': 'Obiect',
  'aviso.scope.body':
    'Acest site prezintă suita Sytue One și oferă acces la aplicațiile sale. Utilizarea serviciului este reglementată de Termenii serviciului, iar prelucrarea datelor cu caracter personal de Politica de confidențialitate, ambele cu link în subsolul fiecărei pagini.',
  'aviso.ip.title': 'Proprietate intelectuală și industrială',
  'aviso.ip.body':
    'Conținutul acestui site (texte, design, cod și mărcile și siglele Sytue și Sytue One) aparține Sytue Projects, S.L. sau este folosit sub licență. Denumirile produselor terților afișate ca referințe de compatibilitate sunt mărci ale titularilor lor.',
  'aviso.liability.title': 'Răspundere',
  'aviso.liability.body':
    'Sytue Projects, S.L. depune eforturi pentru ca acest site să fie disponibil și actualizat, fără a garanta lipsa întreruperilor sau a erorilor. Nu răspunde pentru conținutul site-urilor terților către care trimit linkurile.',
  'aviso.law.title': 'Legea aplicabilă',
  'aviso.law.body':
    'Aceste mențiuni sunt guvernate de legea spaniolă. În cazul consumatorilor, se păstrează drepturile și jurisdicția conferite de legea țării de reședință din Uniunea Europeană.',
  'aviso.updated': 'Ultima actualizare: septembrie 2026.',
  'meta.accessibility.title': 'Declarație de accesibilitate — Sytue One',
  'meta.accessibility.description':
    'Cât de accesibile sunt suita Sytue One și acest site, ce măsurăm, ce încă nu este suficient și cum ne puteți anunța.',
  'a11y.title': 'Declarație de accesibilitate',
  'a11y.intro':
    'Sytue dorește ca orice persoană să poată folosi Sytue One și acest site, indiferent de tehnologia de asistență pe care o folosește. Această declarație acoperă www.sytue.eu și aplicațiile web ale suitei.',
  'a11y.standard.title': 'Standardul după care lucrăm',
  'a11y.standard.body':
    'Proiectăm și dezvoltăm conform WCAG 2.1 nivel AA, nivelul la care fac trimitere standardul european EN 301 549 și Actul european privind accesibilitatea (Directiva (UE) 2019/882).',
  'a11y.status.title': 'Stadiul conformității',
  'a11y.status.body':
    'Parțial conform: cea mai mare parte a suitei respectă standardul, iar părțile enumerate mai jos încă nu îl respectă pe deplin. Nu a fost comandat încă un audit independent.',
  'a11y.measures.title': 'Ce facem pentru a ajunge acolo',
  'a11y.measures.design':
    'Un singur sistem de design pentru toată suita: culori de text cu contrast verificat, indicator de focalizare vizibil pe fiecare control și utilizarea din tastatură a meniurilor, dialogurilor și listelor.',
  'a11y.measures.ci':
    'Audituri automate de accesibilitate (Lighthouse) rulează în fluxul de integrare la fiecare modificare a site-ului public.',
  'a11y.measures.system':
    'Interfața respectă setările sistemului: temă întunecată sau luminoasă, mișcare redusă și dimensiunea textului, fără dimensiuni fixe în pixeli în câmpurile formularelor.',
  'a11y.measures.text':
    'Fiecare imagine, pictogramă și stare goală are o alternativă text, iar fiecare pagină își declară limba, astfel încât cititoarele de ecran să o pronunțe corect.',
  'a11y.limits.title': 'Limitări cunoscute',
  'a11y.limits.body':
    'Grila foilor de calcul, pânza diapozitivelor și adnotarea PDF sunt editoare complexe care mai necesită lucru pentru a fi pe deplin utilizabile cu tastatura și cititorul de ecran. Documentele și fișierele încărcate de persoane sunt afișate așa cum sunt și nu le adaptăm.',
  'a11y.feedback.title': 'Spuneți-ne ce nu funcționează',
  'a11y.feedback.body':
    'Dacă ceva din suită sau de pe acest site este greu sau imposibil de folosit, scrieți-ne și vom analiza și vă vom răspunde:',
  'a11y.enforcement.title': 'Dacă răspunsul nu este suficient',
  'a11y.enforcement.body':
    'Dacă răspunsul nostru la o barieră semnalată nu este suficient, vă puteți adresa autorității responsabile cu accesibilitatea din țara dumneavoastră, în temeiul Actului european privind accesibilitatea.',
  'a11y.updated':
    'Această declarație a fost redactată în septembrie 2026 și este revizuită atunci când suita se schimbă semnificativ.',
  'meta.openSource.title': 'Cod deschis — Sytue One',
  'meta.openSource.description':
    'Sytue construiește aproape totul de la zero, dar nu reinventează ceea ce funcționează deja bine. Proiectele cu cod deschis pe care se bazează suita.',
  'oss.title': 'Cod deschis',
  'oss.intro':
    'Sytue construiește aproape totul de la zero: poșta, editoarele, calendarul. Dar nu reinventează ceea ce funcționează deja bine. Acestea sunt proiectele cu cod deschis pe care se bazează unele părți ale suitei.',
  'oss.livekit.body':
    'Audio și video în timp real pentru apelurile din Sytue Rooms rulează pe LiveKit.',
  'oss.postgres.body':
    'Fiecare serviciu din suită își stochează datele în PostgreSQL, o bază de date per organizație.',
  'meta.privacy.title': 'Confidențialitate și GDPR — Sytue One',
  'meta.privacy.description':
    'Cum prelucrează Sytue One datele cu caracter personal: operator, date, temeiuri juridice, păstrare, persoane împuternicite, securitate, transferuri internaționale și drepturile dumneavoastră conform GDPR.',
  'legal.overline': 'Legal',
  'legal.updated': 'Ultima actualizare: iulie 2026.',
  'legal.review.title': 'În revizuire juridică.',
  'privacy.title': 'Confidențialitate și GDPR',
  'privacy.review.body':
    'Această politică descrie exact cum prelucrăm datele astăzi. Termenele concrete de păstrare vor fi completate în versiunea finală, revizuită de echipa noastră juridică.',
  'privacy.controller.title': 'Operatorul de date',
  'privacy.controller.body':
    'Sytue Projects, S.L. (cod fiscal spaniol B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spania; înregistrată în Registrul Comerțului din Madrid, secțiunea 8, fila M-887153), în calitate de furnizor al suitei Sytue One, este operatorul datelor conturilor și organizațiilor serviciului. Contact pentru protecția datelor:',
  'privacy.data.title': 'Ce date prelucrăm',
  'privacy.data.account.label': 'Datele contului:',
  'privacy.data.account.body':
    'nume, adresă de e-mail și organizație, gestionate de Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Conținutul organizației dumneavoastră:',
  'privacy.data.content.body':
    'e-mail, fișiere, documente, calendar și mesaje pe care organizația le găzduiește în suită. Acest conținut aparține organizației dumneavoastră.',
  'privacy.data.technical.label': 'Date tehnice de funcționare:',
  'privacy.data.technical.body':
    'jurnale de acces și date de conexiune necesare pentru securitate, prevenirea abuzurilor și funcționarea serviciului.',
  'privacy.data.note':
    'Nu vindem date și nu le folosim pentru publicitate. Infrastructura și stocarea gestionate de Sytue se află în Uniunea Europeană (Scaleway, regiunile fr-par și nl-ams și o zonă locală în Madrid), cu criptare în tranzit (TLS 1.3) și în repaus. Conexiunile cu serviciile externe trimit datele pe care le autorizați către furnizorul acestora, conform locației și condițiilor sale.',
  'privacy.basis.title': 'Temei juridic',
  'privacy.basis.body':
    'Prelucrarea se bazează pe temeiurile juridice de la articolul 6 din GDPR: executarea contractului de servicii cu organizația dumneavoastră, interesul nostru legitim privind securitatea și prevenirea abuzurilor, respectarea obligațiilor legale și, acolo unde se solicită în mod expres, consimțământul dumneavoastră. Detaliile pe fiecare temei și fiecare prelucrare vor face parte din textul final.',
  'privacy.retention.title': 'Păstrare',
  'privacy.retention.body':
    'Păstrăm datele contului și conținutul cât timp organizația menține serviciul activ. La închiderea unui cont sau a unei organizații, datele sunt șterse sau anonimizate într-un termen rezonabil, cu excepția celor pe care trebuie să le păstrăm prin lege (de exemplu, facturarea). Jurnalele tehnice de funcționare sunt curățate periodic. Termenele concrete pe categorii sunt stabilite în versiunea finală. Raportările privind conținutul sunt păstrate cât timp sunt deschise și șterse la douăsprezece luni după soluționare.',
  'privacy.processors.title': 'Persoane împuternicite și subîmputerniciți',
  'privacy.processors.body':
    'Furnizorul nostru de infrastructură este Scaleway (regiunile fr-par și nl-ams), care acționează ca persoană împuternicită și operează exclusiv în Uniunea Europeană; în plus, operăm o zonă proprie în Madrid (Spania), în spații proprii. Pentru plățile abonamentelor folosim Mollie B.V. (Țările de Jos), care prelucrează doar datele necesare plății. Nu folosim subîmputerniciți din afara SEE. Lista subîmputerniciților va fi publicată și ținută la zi, cu notificare prealabilă pentru orice adăugare.',
  'privacy.security.title': 'Securitate',
  'privacy.security.body':
    'Aplicăm măsuri tehnice și organizatorice conforme cu GDPR: criptare în tranzit (TLS 1.3) și la stocare, izolare între organizații (multi-tenant cu securitate la nivel de rând), autentificare puternică (MFA/WebAuthn), jurnalizarea accesului și privilegiu minim. Niciun sistem nu este infailibil: dacă o încălcare vă afectează, vă vom notifica în termenele stabilite de Regulament.',
  'privacy.cookies.title': 'Cookie-uri',
  'privacy.cookies.body':
    'Folosim doar cookie-uri tehnice necesare pentru autentificarea unică și securitatea sesiunii. Nu folosim cookie-uri de publicitate sau de urmărire ale terților, deci nu există un zid de consimțământ pentru urmărire.',
  'privacy.transfers.title': 'Transferuri internaționale',
  'privacy.transfers.body':
    'Prelucrarea și găzduirea gestionate de Sytue au loc în regiuni ale Uniunii Europene. Conexiunile externe activate de utilizator trimit datele autorizate către furnizorul lor; locația acestora depinde de furnizor și de configurația sa. Notificările trimise când aplicația sau browserul sunt închise pot folosi și servicii externe. Serviciul push al dispozitivului (Google, Mozilla sau Apple, în funcție de browser sau telefon) vede un identificator anonim al dispozitivului și ora fiecărei notificări — niciodată conținutul, care circulă criptat end-to-end și pe iOS este trimis gol. Puteți dezactiva notificările și atunci nu mai iese nici măcar atât.',
  'privacy.rights.title': 'Drepturile dumneavoastră',
  'privacy.rights.body1':
    'GDPR vă conferă dreptul de acces, rectificare, ștergere, opoziție, restricționarea prelucrării și portabilitate. Le puteți exercita scriind la',
  'privacy.rights.body2':
    '; răspundem în termenele stabilite de Regulament. Aveți, de asemenea, dreptul de a depune o plângere la',
  'privacy.rights.authority': 'autoritatea de supraveghere',
  'privacy.dpo.title': 'Responsabilul cu protecția datelor (DPO)',
  'privacy.dpo.body': 'Pentru orice întrebare privind protecția datelor sau pentru a contacta DPO:',
  'privacy.minors.title': 'Minori',
  'privacy.minors.body':
    'Sytue One este un serviciu pentru organizații și uz profesional; nu se adresează minorilor și nu colectăm în mod conștient date ale minorilor.',
  'privacy.changes.title': 'Modificări ale acestei politici',
  'privacy.changes.body':
    'Dacă actualizăm această politică, vom schimba data „ultimei actualizări” și, când modificările sunt semnificative, vă vom anunța prin canalele serviciului înainte de intrarea lor în vigoare.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Termenii serviciului — Sytue One',
  'meta.terms.description':
    'Termenii serviciului Sytue One: furnizor, domeniu, conturi și organizații, utilizare acceptabilă, disponibilitate, datele dumneavoastră, proprietate intelectuală și legea aplicabilă.',
  'terms.title': 'Termenii serviciului',
  'terms.review.body':
    'Acești termeni descriu serviciul și utilizarea sa exact așa cum funcționează astăzi. Clauzele contractuale concrete (nivel de serviciu, răspundere și jurisdicție) vor fi completate în versiunea finală, revizuită de echipa noastră juridică.',
  'terms.provider.title': 'Cine furnizează serviciul',
  'terms.provider.body':
    'Sytue One este furnizat de Sytue Projects, S.L. (cod fiscal spaniol B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spania; înregistrată în Registrul Comerțului din Madrid, secțiunea 8, fila M-887153) dintr-o infrastructură situată exclusiv în Uniunea Europeană (Scaleway, regiunile fr-par și nl-ams, și o zonă proprie în Madrid) și este guvernat de dreptul UE.',
  'terms.scope.title': 'Domeniul serviciului',
  'terms.scope.body':
    'Sytue One este o suită de productivitate pentru organizații: identitate (Sytue ID), e-mail, fișiere, documente, calendar, contacte și mesagerie cu apeluri video. Serviciul se contractează per organizație.',
  'terms.accounts.title': 'Conturi și organizații',
  'terms.accounts.body':
    'Fiecare organizație își gestionează conturile, grupurile și permisiunile prin Sytue ID (SSO + MFA). Administrarea organizației răspunde de adăugarea și eliminarea conturilor și de modul în care serviciul este folosit prin intermediul acestora.',
  'terms.use.title': 'Utilizare acceptabilă',
  'terms.use.body':
    'Vă angajați să folosiți serviciul în mod legal și să nu îl folosiți pentru activități ilegale, spam, distribuirea de programe malware, încălcarea drepturilor terților sau orice utilizare care compromite securitatea sau disponibilitatea serviciului pentru alte organizații.',
  'terms.availability.title': 'Disponibilitate și asistență',
  'terms.availability.body1':
    'Lucrăm pentru o disponibilitate ridicată și efectuăm continuu lucrări de întreținere și îmbunătățiri. Angajamentele concrete privind nivelul serviciului (SLA), când se aplică planului dumneavoastră, sunt stabilite în contractul de servicii. Asistența se oferă prin',
  'terms.data.title': 'Datele dumneavoastră',
  'terms.data.body1':
    'Conținutul pe care organizația îl găzduiește în suită aparține organizației dumneavoastră. Suita este construită pe standarde deschise (OIDC, JMAP, CalDAV, CardDAV, WebDAV), astfel încât datele rămân portabile și le puteți lua cu dumneavoastră. Prelucrarea datelor cu caracter personal este descrisă pe pagina',
  'terms.ip.title': 'Proprietate intelectuală',
  'terms.ip.body':
    'Software-ul Sytue One este o lucrare originală Sytue și este protejat de drepturile de proprietate intelectuală corespunzătoare. Păstrați proprietatea asupra conținutului pe care organizația îl găzduiește în suită; îl prelucrăm doar pentru a furniza serviciul.',
  'terms.liability.title': 'Răspundere',
  'terms.liability.body':
    'Depunem toate eforturile pentru un serviciu fiabil și sigur. Garanțiile și limitările de răspundere aplicabile sunt stabilite în contractul de servicii; nimic din acești termeni nu exclude răspunderi pe care legea nu permite să fie excluse.',
  'terms.contact.title': 'Contractare și contact',
  'terms.contact.body1':
    'Pentru condiții de contractare, prețuri per organizație sau orice întrebare despre serviciu, scrieți la',
  'terms.changes.title': 'Modificări',
  'terms.changes.body':
    'Putem actualiza acești termeni pentru a reflecta modificări ale serviciului sau ale legislației. Când modificările sunt semnificative, vă vom anunța prin canalele serviciului înainte de intrarea lor în vigoare, actualizând data „ultimei actualizări”.',
  'terms.law.title': 'Legea aplicabilă',
  'terms.law.body':
    'Serviciul este guvernat de dreptul Uniunii Europene și de legea țării furnizorului. Jurisdicția concretă pentru soluționarea litigiilor este stabilită în textul final. Independent de aceasta, vă păstrați dreptul de a depune o plângere la autoritatea de supraveghere a protecției datelor.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: suita de productivitate europeană și suverană. Identitate, e-mail, fișiere, documente, calendar, chat, apeluri video și PaaS, 100% în UE.',
  'seo.org.slogan': 'Productivitatea dumneavoastră, suverană și europeană.',
  'seo.website.alternateName': 'Sytue One — Suită office europeană',
  'seo.office.appName': 'Sytue One — Suită office europeană',
  'seo.software.description':
    'Suită de productivitate europeană și suverană: e-mail (JMAP), fișiere (WebDAV), documente colaborative, calendar (CalDAV), contacte (CardDAV), chat, apeluri video și PaaS. SSO cu Sytue ID.',
  'seo.software.keywords':
    'office european, suită office europeană, procesor de text, foi de calcul, prezentări, editor PDF, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Autentificare unică (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-mail, fișiere, documente, calendar, contacte, chat și apeluri video',
  'seo.software.f3': 'Platformă de implementare și date gestionate',
  'seo.software.f4': 'Date 100% în UE (Scaleway)',
  'seo.offer.description': 'Perioadă de probă gratuită, fără card.',
  'seo.downloads.description':
    'Aplicații native ale suitei Sytue One pentru desktop (macOS, Windows, Linux) și mobil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratuit',
  'home.pricing.personal.freeStorage': '5 GB, pentru o persoană',
  'home.pricing.personal.freeBody':
    'E-mail, fișiere, fotografii, documente, calendar, contacte, notițe și camere. Fără card și fără limită de timp.',
  'home.pricing.personal.note':
    'Organizația dumneavoastră este e-mailul dumneavoastră: fără administrarea organizației, ERP sau Dashboards, și tot restul, inclusiv Sytue Admin pentru integrări și migrări.',
  'home.pricing.personal.cta': 'Creați un cont gratuit',
  'grid.orgOnly': 'Doar organizații',
  'grid.enDesarrollo': 'În dezvoltare',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per utilizator',
  'home.pricing.paidBody':
    'Pentru organizații, dar și pentru o singură persoană. Suita completă, cu Sytue ERP, Sytue Dashboards și Sytue Admin pentru conducerea organizației.',
  'home.pricing.thirdParty':
    'Fiecare plan vă permite să conectați propria stocare: Google Drive, Microsoft OneDrive, un bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), un server WebDAV precum Nextcloud sau Internxt, ori NAS-ul din propriile spații —fără porturi deschise, prin tunelul Sytue—. Copiile de siguranță și recuperarea datelor stocate în spațiile conectate sunt responsabilitatea clientului, iar Sytue® este exonerată de orice răspundere pentru pierderea datelor din stocările conectate la Sytue®.',
  'home.pricing.soon': 'În curând',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per utilizator',
  'home.pricing.enterprise.support': 'Cu asistență Premium.',
  'home.pricing.education': 'Instituții de învățământ: 50% reducere la Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Office european',
  'home.office.title': 'Suita office europeană, scrisă de la zero',
  'home.office.body':
    'Docus, Calcus, Diapos și CertiPDF rulează pe motorul office propriu Sytue — fără motoare terțe — cu suport nativ pentru DOCX, XLSX, PPTX, ODF și PDF în browser și în aplicații desktop native.',
  'home.office.cta': 'Descoperiți suita office europeană Sytue',
  'productPage.officeSuite.title': 'Parte din suita office europeană Sytue',
  'productPage.officeSuite.body':
    'Documentele, foile de calcul, prezentările și PDF-urile împart același motor european, stocarea Drive și editarea în timp real.',
  'productPage.officeSuite.link': 'Vedeți întreaga suită office europeană',
  'meta.office.title': 'Suită office europeană — Sytue One (100% în UE)',
  'meta.office.description':
    'Sytue One este suita office europeană suverană în UE: documente, foi de calcul, prezentări, PDF, e-mail și Drive. Compatibilă cu Word, Excel, PowerPoint și ODF.',
  'office.overline': 'Office european',
  'office.h1': 'Suita office europeană construită de la zero în UE',
  'office.intro':
    'Documente, foi de calcul, prezentări și PDF într-o singură suită office europeană suverană, integrată cu e-mail, fișiere în cloud, calendar și apeluri video. Deschideți și salvați fișiere Word, Excel, PowerPoint și OpenDocument în browser sau în aplicațiile native.',
  'office.note':
    'Plan personal gratuit (5 GB, fără card). Motor propriu. Infrastructură 100% în UE.',
  'office.apps.title': 'Patru editoare office și întregul spațiu de lucru',
  'office.apps.subtitle':
    'Fiecare editor este scris de la zero de Sytue și salvează automat în Drive-ul european, cu istoric de versiuni și editare în timp real.',
  'office.apps.docs.summary':
    'Procesor de text cu stiluri, tabele, referințe, îmbinare corespondență, urmărire modificări și export în DOCX, ODT și PDF.',
  'office.apps.sheets.summary':
    'Foi de calcul cu formule, tabele pivot, grafice, Solver, macrocomenzi și compatibilitate completă cu XLSX, ODS și PDF.',
  'office.apps.slides.summary':
    'Prezentări cu teme ale organizației, SmartArt, vedere prezentator și export în PPTX, ODP și PDF.',
  'office.apps.pdf.summary':
    'Vizualizator și editor PDF nativ: adnotări, formulare, semnături, ascundere definitivă și gestionare pagini.',
  'office.connected.title': 'Restul biroului, integrat din start',
  'office.compat.title': 'Formate deschise și compatibilitate office reală',
  'office.compat.subtitle':
    'Lucrați fără dificultăți cu fișiere Microsoft Office și OpenDocument fără a renunța la suveranitatea europeană a datelor sau la standardele deschise.',
  'office.compat.colApp': 'Aplicație',
  'office.compat.colRole': 'Funcție office',
  'office.compat.colFormats': 'Formate și standarde compatibile',
  'office.compat.docsRole': 'Documente text',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Foi de calcul',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Prezentări',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Documente PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formulare, adnotări, semnături, ascundere',
  'office.compat.suiteRole': 'E-mail, fișiere, calendar și contacte',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrare din Microsoft 365 și Google Workspace',
  'office.pillars.title': 'De ce Sytue ca suită office europeană',
  'office.pillars.engine.title': 'Motor office european propriu',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos și CertiPDF sunt software original scris de la zero în UE de Sytue Projects, S.L. — nu o reambalare a unor motoare terțe.',
  'office.pillars.eu.title': '100% găzduit în Uniunea Europeană',
  'office.pillars.eu.body':
    'Toate datele rămân în regiunile europene Scaleway (Paris și Amsterdam) și în zona noastră on-premise din Madrid, conform GDPR, fără subcontractanți din afara SEE și fără profiluri publicitare.',
  'office.pillars.native.title': 'Web și aplicații native adevărate',
  'office.pillars.native.body':
    'Lucrați din orice browser sau instalați aplicațiile desktop native pentru Windows, macOS, Ubuntu și Linux și aplicațiile mobile pentru iOS și Android.',
  'office.pillars.migration.title': 'Migrare asistată și stocare proprie',
  'office.pillars.migration.body':
    'Aduceți e-mailuri, fișiere, calendare și contacte din Microsoft 365 sau Google Workspace, ori conectați Google Drive, Microsoft OneDrive, Nextcloud, S3 sau un NAS local.',
  'office.faq.title': 'Întrebări frecvente despre suita office europeană Sytue',
  'office.faq.q1': 'Ce include suita office europeană Sytue One?',
  'office.faq.a1':
    'Sytue One reunește patru editoare scrise de la zero — Sytue Docus, Sytue Calcus, Sytue Diapos și Sytue CertiPDF — alături de Sytue Mail, Drive, Calendar, Contacts, Notepads, Rooms și Sytue ID cu o singură autentificare.',
  'office.faq.q2':
    'Este compatibilă cu Microsoft Office (Word, Excel, PowerPoint) și OpenDocument?',
  'office.faq.a2':
    'Da. Docus, Calcus și Diapos deschid, editează și exportă atât formate Microsoft Office (DOCX, XLSX, PPTX), cât și OpenDocument (ODT, ODS, ODP) și PDF. CertiPDF lucrează nativ cu PDF ISO 32000.',
  'office.faq.q3': 'Este gratuită această suită office europeană sau cât costă?',
  'office.faq.a3':
    'Există un plan permanent gratuit pentru o persoană cu 5 GB de stocare, fără card și fără limită de timp. Pentru organizații, Pro costă 5 € per cont pe lună (200 GB, 50% reducere pentru educație), iar Enterprise 25 € (1 TB), fără TVA.',
  'office.faq.q4': 'Prin ce se diferențiază motorul office Sytue de alte suite europene?',
  'office.faq.a4':
    'Sytue nu reambalează și nu derivă motoare office terțe. Fiecare editor — Docus, Calcus, Diapos și CertiPDF — și fiecare serviciu reprezintă software european original pe protocoale deschise.',
  'office.faq.q5': 'Unde sunt stocate documentele și cum este respectat GDPR?',
  'office.faq.a5':
    'Întreaga infrastructură gestionată funcționează exclusiv în UE: regiunile Scaleway din Paris (fr-par) și Amsterdam (nl-ams), plus o zonă on-premise în Madrid. Datele sunt criptate în tranzit (TLS 1.3) și în repaus, nu sunt vândute și nu sunt folosite pentru publicitate sau antrenarea IA.',
  'office.faq.q6': 'Funcționează în browser și ca aplicație desktop pe Windows, macOS și Linux?',
  'office.faq.a6':
    'Da. Întreaga suită funcționează în orice browser modern cu editare în timp real și oferă pachete native pentru Windows, macOS, Ubuntu/Debian și Linux, precum și aplicații pentru iOS și Android.',
  'office.faq.q7': 'Cum poate migra o organizație din Microsoft 365 sau Google Workspace?',
  'office.faq.a7':
    'Sytue Admin oferă instrumente de migrare pentru e-mail, fișiere, calendare și contacte din Microsoft 365 sau Google Workspace, iar fiecare plan permite conectarea Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 sau a unui NAS local.',
};
