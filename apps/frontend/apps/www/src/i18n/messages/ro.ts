/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const ro: AppCatalog<typeof en> = {
  'skip.content': 'Salt la conținut',
  'nav.products': 'Produse',
  'nav.sovereignty': 'Suveranitate',
  'nav.standards': 'Standarde deschise',
  'nav.pricing': 'Prețuri',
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
    'Acord de prelucrare a datelor, evidența activităților de prelucrare, procedură pentru cererile persoanelor vizate și termene de păstrare. Criptare în tranzit (TLS 1.3) și la stocare.',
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
  'grid.discover': 'Descoperiți',
  'product.mail.blurb': 'E-mail privat și european prin JMAP — fără trackere și fără reclame.',
  'product.drive.blurb': 'Fișiere și colaborare, sub propria marcă.',
  'product.docs.blurb': 'Documente, foi de calcul și diapozitive cu editare comună în timp real.',
  'product.calendar.blurb': 'Un calendar CalDAV conectat la restul suitei.',
  'product.contacts.blurb': 'Contacte CardDAV, partajate în toată organizația.',
  'product.notes.blurb':
    'Carnete care cuprind orice: text, fișiere, evenimente, documente întregi.',
  'product.photos.blurb': 'Galerie și editor foto: originalele în Drive, editările ca rețetă.',
  'product.rooms.blurb': 'Canale, mesaje și apeluri video de echipă într-un singur loc.',
  'product.cast.blurb':
    'Video la cerere și transmisiuni în direct: încărcați, transmiteți și partajați, în UE.',
  'product.pages.blurb':
    'Site-uri web și magazine online pentru afacerea dumneavoastră, proiectate după gustul dumneavoastră și publicate în UE.',
  'product.bases.blurb':
    'Tabele relaționale colaborative pentru clienți, comenzi sau stocuri, în UE.',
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
  'product.mail.p1': 'O căsuță rapidă cu conversații, etichete, filtre și căutare.',
  'product.mail.p2': 'Atașați fișiere direct din Sytue Drive.',
  'product.mail.p3': 'Transformați un e-mail într-un eveniment în Calendar.',
  'product.mail.p4':
    'Criptare în tranzit (TLS 1.3). Infrastructura Sytue se află în UE. Locația serviciilor externe depinde de furnizorul lor.',
  'product.drive.tagline': 'Fișierele și colaborarea, sub marca organizației dumneavoastră.',
  'product.drive.standard': 'WebDAV (standard deschis)',
  'product.drive.p1':
    'Încărcați, organizați și partajați cu linkuri controlate (permisiuni și expirare).',
  'product.drive.p2': 'Previzualizare de documente și imagini direct în pagină.',
  'product.drive.p3': 'Atașare în Mail fără duplicarea fișierului.',
  'product.drive.p4': 'Stocare S3 în regiuni europene.',
  'product.docs.tagline': 'Documente, foi de calcul și diapozitive cu editare comună în timp real.',
  'product.docs.standard': 'Editare comună în timp real',
  'product.docs.p1': 'Scrieți împreună, cu prezență live și modificări instantanee.',
  'product.docs.p2': 'Foi de calcul cu formule și formatare condiționată.',
  'product.docs.p3': 'Prezentări cu marca dumneavoastră.',
  'product.docs.p4': 'Totul salvat în Drive-ul dumneavoastră european.',
  'product.calendar.tagline': 'Calendarul dumneavoastră, conectat la restul suitei.',
  'product.calendar.standard': 'CalDAV (standard deschis)',
  'product.calendar.p1': 'Vizualizări pe zi, săptămână și lună.',
  'product.calendar.p2': 'Evenimente recurente și mementouri.',
  'product.calendar.p3': 'Creați evenimente direct dintr-un e-mail în Mail.',
  'product.calendar.p4': 'Funcționează cu orice client CalDAV.',
  'product.contacts.tagline': 'Contactele organizației, partajate și portabile.',
  'product.contacts.standard': 'CardDAV (standard deschis)',
  'product.contacts.p1': 'O agendă comună pentru toată organizația.',
  'product.contacts.p2': 'Import și export în vCard.',
  'product.contacts.p3': 'Îmbinarea duplicatelor fără pierdere de date.',
  'product.contacts.p4': 'Funcționează cu orice client CardDAV.',
  'product.notes.tagline':
    'Tot ce doriți să păstrați, într-un singur loc și în mâinile dumneavoastră.',
  'product.notes.standard': 'Model propriu pe standarde deschise (API REST propriu)',
  'product.notes.p1': 'Carnete imbricate, pe o pânză liberă, în coloane sau ca listă.',
  'product.notes.p2':
    'Notițe de orice fel: text, sarcini, linkuri, fișiere, evenimente din Calendar, documente din Docs.',
  'product.notes.p3': 'Criptare end-to-end: fraza de acces nu părăsește niciodată browserul.',
  'product.notes.p4': 'Dumneavoastră decideți ce intră în căutare — și ce nu intră niciodată.',
  'product.rooms.tagline': 'Canale, mesaje și apeluri video de echipă, unificate.',
  'product.rooms.standard': 'Mesagerie și apeluri în timp real',
  'product.rooms.p1': 'Canale pe echipă sau proiect.',
  'product.rooms.p2': 'Un apel video integrat în fiecare canal.',
  'product.rooms.p3': 'Mențiuni și notificări unificate în toată suita.',
  'product.rooms.p4': 'Istoric în care se poate căuta din orice punct al Sytue One.',
  'product.cloud.p4': 'Domenii proprii cu TLS automat.',
  'product.cloud.p3': 'Stocare S3 și funcții gestionate.',
  'product.cloud.p2': 'Bază de date Postgres cu API REST automat.',
  'product.cloud.p1': 'O previzualizare pentru fiecare PR și revenire instantanee.',
  'product.cloud.standard': 'PaaS nativ Kubernetes',
  'product.cloud.tagline': 'Codul implementat și datele gestionate, în Uniunea Europeană.',
  'product.id.tagline': 'O identitate pentru toată suita. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (standard deschis)',
  'product.id.p1': 'Autentificare unică în toate produsele.',
  'product.id.p2': 'MFA și chei de acces (WebAuthn).',
  'product.id.p3': 'Provizionare automată (SCIM) din directorul dumneavoastră.',
  'product.id.p4': 'Profil și securitate într-un singur loc.',
  'product.one.tagline': 'Tot Sytue One la un clic distanță, prin aceeași ușă.',
  'product.one.standard': 'O singură conectare (Sytue ID) pentru toată suita',
  'product.one.p1':
    'Un lansator cu toate aplicațiile dumneavoastră și cele pe care le conectează organizația.',
  'product.one.p2': 'Căutare în toată suita (⌘K) din orice ecran.',
  'product.one.p3':
    'Agenda zilei și e-mailurile necitite pe pagina de start, lângă noutățile din suită și notificările dumneavoastră.',
  'product.one.p4': 'Conectați-vă dispozitivele și descărcați aplicațiile native.',
  'product.sheets.tagline': 'Cifre cu sens, într-o foaie care lucrează cu dumneavoastră.',
  'product.sheets.standard': 'Formate ODF/OOXML și editare comună în timp real',
  'product.sheets.p1': 'Formule, formatare condiționată și validarea datelor.',
  'product.sheets.p2': 'Aduceți date externe și interogați-le fără să părăsiți foaia.',
  'product.sheets.p3': 'Diagrame, minidiagrame, slicere și tabele de date.',
  'product.sheets.p4': 'Export în ODS și XLSX; deschiderea fișierelor Excel.',
  'product.slides.tagline': 'Spuneți povestea; diapozitivul ține pasul.',
  'product.slides.standard': 'Formate ODF/OOXML și editare comună în timp real',
  'product.slides.p1': 'Teme de prezentare cu identitatea organizației.',
  'product.slides.p2': 'Vizualizare prezentator cu notițe și diapozitivul următor.',
  'product.slides.p3': 'Imagini, forme, diagrame și SmartArt.',
  'product.slides.p4': 'Export în ODP, PPTX și PDF; deschiderea fișierelor PowerPoint.',
  'product.pdf.tagline': 'PDF de la început până la sfârșit, în browser.',
  'product.pdf.standard': 'PDF (ISO 32000) cu adnotări și formulare standard',
  'product.pdf.p1': 'Evidențiere, subliniere, comentarii și desen pe document.',
  'product.pdf.p2': 'Formulare: completarea câmpurilor sau crearea propriilor formulare.',
  'product.pdf.p3': 'Îmbinare, extragere, rotire, numerotare și filigran.',
  'product.pdf.p4': 'Panou de semnături, înnegrire permanentă și documente protejate prin parolă.',
  'product.console.tagline': 'Guvernați suita fără să părăsiți un singur ecran.',
  'product.console.standard': 'SCIM, SAML și OpenID Connect (standarde deschise)',
  'product.console.p1': 'Persoane, grupuri (inclusiv dinamice) și roluri.',
  'product.console.p2': 'SSO cu furnizorul dumneavoastră și provizionare SCIM.',
  'product.console.p3':
    'Reguli de acces condiționat, dispozitive și acces privilegiat cu aprobare.',
  'product.console.p4': 'Jurnal de audit exportabil în SIEM-ul dumneavoastră și rețineri legale.',
  'product.erp.tagline': 'ERP-ul complet, cu catalogul de modele ca fișier de date.',
  'product.erp.standard':
    'Contabilitate în partidă dublă, catalog de modele JSON și un singur API REST',
  'product.erp.p1':
    'Douăzeci și patru de module și treizeci și șase de modele: contacte, vânzări, achiziții, stocuri, producție, facturare, contabilitate, proiecte și resurse umane.',
  'product.erp.p2':
    'Adăugarea unui modul înseamnă scrierea unui fișier JSON: fără migrare, fără rută nouă și fără muncă la interfață.',
  'product.erp.p3':
    'Sumele se stochează în cenți întregi, niciodată în virgulă mobilă, iar baza de date impune echilibrul.',
  'product.erp.p4':
    'Înregistrările contabilizate sunt de neatins: se corectează printr-o altă înregistrare, iar asta deosebește un registru de o foaie de calcul.',
  'product.one.f1':
    'Un lansator cu aplicațiile suitei și cele ale terților pe care le conectează organizația.',
  'product.one.f2':
    'Acțiuni rapide: scrieți un e-mail, document nou, încărcați în Drive, creați un eveniment.',
  'product.one.f3': 'Recente în toată suita: ultimele elemente din Drive, Docus, Mail sau Rooms.',
  'product.one.f4': 'Căutare globală cu ⌘K sau Ctrl K, cu rezultate din toate aplicațiile.',
  'product.one.f5': 'Centru de notificări și prezență comune în toată suita.',
  'product.one.f6':
    'Conectarea dispozitivelor: un profil pentru iPhone și Mac, Android și desktop, în doi pași.',
  'product.one.f7': 'Descărcarea aplicațiilor native pentru desktop și mobil.',
  'product.one.f8': 'Un asistent de bun venit care pregătește organizația fără manuale.',
  'product.mail.f1': 'Conversații cu citire, răspuns și redirecționare dintr-un clic.',
  'product.mail.f2':
    'Dosare, etichete colorate și căutare cu operatori (from:, has:attachment, is:unread…).',
  'product.mail.f3': 'Reguli automate care arhivează, etichetează sau mută e-mailurile la sosire.',
  'product.mail.f4': 'Trimitere programată și „Anulați trimiterea”.',
  'product.mail.f5': 'Semnături, aliasuri de expeditor și răspuns automat de absență.',
  'product.mail.f6': 'Căsuțe partajate și delegate cu permisiuni de citire și trimitere.',
  'product.mail.f7':
    'Editor de text formatat cu atașamente din Sytue Drive fără duplicarea fișierelor.',
  'product.mail.f8':
    'Conținutul extern este blocat implicit: nimeni nu află când deschideți un e-mail.',
  'product.mail.f9':
    'E-mailurile semnate (PGP și S/MIME) sunt recunoscute și marcate; TLS în tranzit.',
  'product.mail.f10':
    'Acces și din Thunderbird, Outlook, Apple Mail sau telefon, cu parole de aplicație.',
  'product.mail.f11':
    'Adrese afișate ca etichete, cu agenda din Contacts la un clic și un avertisment dacă scrieți „atașat” fără să atașați nimic.',
  'product.mail.f12':
    'Reguli direct dintr-un e-mail deschis, golirea coșului dintr-odată și scurtături de tastatură cu „?”.',
  'product.drive.f1':
    'Unitatea mea, unități de echipă, partajate cu mine, recente, favorite și coș.',
  'product.drive.f2':
    'Tragere pentru încărcare; dosare, mutare, copiere, redenumire și selecție multiplă.',
  'product.drive.f3':
    'Linkuri de partajare cu două niveluri (vizualizare sau editare), parolă și expirare.',
  'product.drive.f4': 'Istoric al versiunilor cu restaurare.',
  'product.drive.f5': 'Previzualizarea documentelor, imaginilor și PDF-urilor fără descărcare.',
  'product.drive.f6':
    'Deschiderea și editarea documentelor de birou în Docus, Calcus și Diapos; PDF-uri în CertiPDF.',
  'product.drive.f7':
    'Etichete de sensibilitate care blochează linkurile publice acolo unde nu își au locul.',
  'product.drive.f8':
    'Partajare într-un canal Rooms sau atașare în Mail fără duplicarea fișierului.',
  'product.drive.f9': 'Acces WebDAV și client desktop pentru a vedea fișierele pe computer.',
  'product.drive.f10': 'Stocare S3 în regiuni europene, cu cota mereu vizibilă.',
  'product.docs.f1': 'Editare comună în timp real, cu prezență și fără suprapuneri.',
  'product.docs.f2': 'Panglică cu file: Pornire, Inserare, Referințe, Corespondență și Revizuire.',
  'product.docs.f3': 'Tabele, imagini, forme, SmartArt, diagrame, simboluri și filigrane.',
  'product.docs.f4': 'Referințe: cuprins, note de subsol, citări și bibliografie.',
  'product.docs.f5': 'Corespondență: îmbinare de date pentru scrisori și etichete.',
  'product.docs.f6': 'Comentarii în fir, revizuirea modificărilor și versiuni.',
  'product.docs.f7':
    'Asistent IA opțional pentru reformulare, traducere sau rezumare, doar dacă organizația îl activează.',
  'product.docs.f8': 'Export în ODT, DOCX și PDF; deschiderea fișierelor Word din Drive.',
  'product.docs.f9': 'Anteturi, subsoluri, numerotarea paginilor și blocuri reutilizabile.',
  'product.docs.f10': 'Salvare automată în Drive-ul european, cu istoric.',
  'product.docs.f11':
    'Descărcare de pe pagina de start ca PDF, HTML, Markdown, OpenDocument sau Microsoft Office.',
  'product.sheets.f1': 'Formule cu ajutor contextual și recalculare instantanee.',
  'product.sheets.f2':
    'Formatare condiționată, validarea datelor și formate numerice în funcție de setările regionale.',
  'product.sheets.f3': 'Diagrame de mai multe tipuri, minidiagrame și slicere.',
  'product.sheets.f4': 'Tabele de date cu totaluri și sortare; tabel pivot.',
  'product.sheets.f5': 'Date externe: conectați o sursă și interogați-o din foaie.',
  'product.sheets.f6': 'Solver pentru a găsi valoarea care atinge un obiectiv.',
  'product.sheets.f7': 'Macrocomenzi pentru automatizarea sarcinilor repetitive.',
  'product.sheets.f8': 'Colaborare în timp real cu prezență și comentarii.',
  'product.sheets.f9': 'Filtre, slicere și căutare în foaie.',
  'product.sheets.f10': 'Export în ODS, XLSX și PDF; deschiderea fișierelor Excel din Drive.',
  'product.slides.f1': 'Teme și palete conforme cu marca organizației.',
  'product.slides.f2': 'O pânză cu forme, imagini, diagrame, SmartArt și conectori.',
  'product.slides.f3': 'Prezentare pe tot ecranul cu vizualizare prezentator și notițe.',
  'product.slides.f4': 'Colaborare în timp real cu prezență și comentarii.',
  'product.slides.f5': 'Diapozitive cu fundaluri, afișe și aspecte.',
  'product.slides.f6': 'Export în ODP, PPTX și PDF.',
  'product.slides.f7': 'Deschiderea fișierelor PowerPoint din Drive.',
  'product.slides.f8': 'Salvare automată cu versiuni.',
  'product.pdf.f1':
    'Vizualizator rapid cu cuprins, miniaturi, căutare și zoom pe pagină sau lățime.',
  'product.pdf.f2':
    'Adnotări: evidențiere, subliniere, tăiere, comentarii, desen, forme, săgeți și ștampile.',
  'product.pdf.f3': 'Casete de text, măsurători și capturi de zone.',
  'product.pdf.f4':
    'Formulare: completarea câmpurilor existente sau adăugarea unor câmpuri proprii.',
  'product.pdf.f5': 'Panou de semnare a documentelor.',
  'product.pdf.f6': 'Înnegrire permanentă: ce marcați dispare din fișier, nu doar din vizualizare.',
  'product.pdf.f7':
    'Pagini: îmbinare, extragere, ștergere, rotire, numerotare (inclusiv Bates), anteturi și subsoluri.',
  'product.pdf.f8': 'Filigran, fundal și metadate editabile.',
  'product.pdf.f9': 'Documente și permisiuni protejate prin parolă.',
  'product.pdf.f10': 'Citire cu voce tare și comentarii în fir.',
  'product.calendar.f1':
    'Vizualizări pe lună, săptămână, zi și agendă, cu minicalendar și „Astăzi”.',
  'product.calendar.f2':
    'Repetare zilnică, săptămânală sau lunară cu final; editați doar acesta, acesta și următoarele sau toate.',
  'product.calendar.f3': 'Mementouri pentru fiecare eveniment și notificări în suită.',
  'product.calendar.f4': 'Invitații cu răspuns (particip, poate, nu) și urmărire.',
  'product.calendar.f5': '„Găsiți un interval” liber pentru toate persoanele invitate.',
  'product.calendar.f6': 'Săli și resurse rezervabile, cu disponibilitate.',
  'product.calendar.f7': 'Calendare partajate cu permisiuni și cele partajate cu dumneavoastră.',
  'product.calendar.f8':
    'Abonare la calendare externe (ICS) și mai multe calendare cu coduri de culoare.',
  'product.calendar.f9': 'Crearea unui eveniment dintr-un mesaj Mail sau dintr-o notiță.',
  'product.calendar.f10':
    'Funcționează cu orice client CalDAV: Apple Calendar, Thunderbird și altele.',
  'product.calendar.f11':
    'Duplicarea unui eveniment sau copierea lui în calendarul dumneavoastră și descărcarea ca .ics pentru persoane din afara Sytue.',
  'product.contacts.f1': 'Agende, inclusiv agenda comună a organizației.',
  'product.contacts.f2':
    'Fișă completă: telefoane, e-mailuri, adrese, organizație, zi de naștere, notițe și fotografie.',
  'product.contacts.f3': 'Etichete și favorite pentru grupare și găsire.',
  'product.contacts.f4': 'Detectarea și îmbinarea duplicatelor fără pierdere de date.',
  'product.contacts.f5': 'Import și export vCard și CSV; exportul unui singur contact.',
  'product.contacts.f6': 'Acțiuni în masă și coș cu recuperare.',
  'product.contacts.f7': 'Căutare instantanee și completare automată în timp ce scrieți în Mail.',
  'product.contacts.f8': 'Funcționează cu orice client CardDAV.',
  'product.contacts.f9':
    'Zile de naștere apropiate din agendă, cu cele din luna curentă evidențiate.',
  'product.contacts.f10':
    'Crearea unei întâlniri cu un contact sau copierea adresei de e-mail a contactului fără a părăsi fișa.',
  'product.notes.f1':
    'Carnete imbricate cu pictogramă și culoare; trei aspecte: liber, coloane și listă.',
  'product.notes.f2':
    'Douăsprezece tipuri de notițe: text, sarcini, linkuri, culoare, imagine și referințe către Drive, Docus, Calendar, Rooms și alte notițe.',
  'product.notes.f3': 'Un editor cu formatare (aldin, liste, linkuri) care salvează la ieșire.',
  'product.notes.f4':
    'Etichete, fixare, duplicare, mutare între carnete, grupare și tragere pe pânză.',
  'product.notes.f5': 'Vizibilitate pe carnet: privat, personal, organizație sau link public.',
  'product.notes.f6': 'Criptare în browser pentru carnetele sensibile: Sytue nu le poate citi.',
  'product.notes.f7': 'Dumneavoastră decideți ce carnete intră în căutarea suitei.',
  'product.notes.f8': 'Linkuri inverse: vedeți ce notițe trimit la aceasta.',
  'product.notes.f9':
    'Exportul unui carnet întreg în HTML, PDF, Markdown și altele; importul de copii.',
  'product.notes.f10':
    'Partajarea unei notițe într-un canal Rooms; plasare sau lipire pentru a crea notițe.',
  'product.notes.f11':
    'Tabele în editor și scurtături Markdown în timp ce scrieți: „- ”, „# ”, „> ” și „```”.',
  'product.notes.f12':
    'Mutarea unei notițe în alt carnet, exportul unei singure notițe și sortarea carnetului după preferință.',
  'product.photos.tagline':
    'Fotografiile dumneavoastră, ordonate și pe gustul dumneavoastră, fără să părăsească Europa.',
  'product.photos.standard': 'Originale în Sytue Drive; motor de editare în browser',
  'product.photos.p1': 'Cronologie pe luni cu căutare după nume.',
  'product.photos.p2': 'Albume cu copertă; vizualizator pe tot ecranul.',
  'product.photos.p3':
    'Editor pentru lumină, culoare, rotire, oglindire și decupare, în timp real.',
  'product.photos.p4': 'Fiecare editare este o rețetă: originalul nu este atins niciodată.',
  'product.photos.f1': 'Cronologie grupată pe luni, cu căutare după nume și miniaturi clare.',
  'product.photos.f2':
    'Albume: creare, redenumire, alegerea copertei, adăugare din vizualizator și eliminare.',
  'product.photos.f3': 'Vizualizator pe tot ecranul cu navigare din tastatură.',
  'product.photos.f4':
    'Editor cu patru glisoare (expunere, contrast, saturație, temperatură), rotire și oglindire.',
  'product.photos.f5':
    'Decupare prin tragere și scurtături de tastatură; previzualizare pe GPU cu rezervă pe CPU.',
  'product.photos.f6':
    'Fiecare editare este o rețetă stocată separat: originalul din Drive nu se modifică niciodată.',
  'product.photos.f7':
    'Export la rezoluție completă, randat pe server cu aceleași formule ca în previzualizare.',
  'product.photos.f8': 'Coș cu restaurare.',
  'product.photos.f9':
    'Originalele se află în Sytue Drive; derivatele sunt un cache care se poate regenera.',
  'product.photos.f10': 'Date EXIF citite din fișierul însuși; totul în Uniunea Europeană.',
  'product.photos.f11':
    'Selecție multiplă pe luni: într-un album nou, în coș sau descărcare dintr-odată.',
  'product.photos.f12':
    'Prezentare, dimensiune completă, rotire din vizualizator și decupare cu raport fix.',
  'product.rooms.f1': 'Canale publice și private pe categorii; mesaje directe și grupuri.',
  'product.rooms.f2': 'Fire, reacții, mențiuni, mesaje fixate și salvate și ciorne.',
  'product.rooms.f3':
    'Formatare cu bara „Aa” și scurtături: aldin, cursiv, cod, citate, liste și linkuri.',
  'product.rooms.f4': 'Atașamente, imagini, GIF-uri și emoji personalizate; fișiere din Drive.',
  'product.rooms.f5': 'Trimitere programată, prioritate, confirmare de citire și „văzut de”.',
  'product.rooms.f6': 'Comenzi cu bară oblică și carduri: sondaje și sarcini atribuibile.',
  'product.rooms.f7': 'Apeluri video în canal: cameră, ecran, mână ridicată, chat și înregistrare.',
  'product.rooms.f8': 'Întâlniri programate și linkuri de invitație.',
  'product.rooms.f9': 'Boți, webhookuri și integrări cu alte instrumente.',
  'product.rooms.f10':
    'Prezență și stare personalizată; setări de notificare pentru fiecare canal.',
  'product.rooms.f11': 'Căutare în istoric, inclusiv din toată suita.',
  'product.rooms.f12': 'Timp real prin WebSocket, cu reconectare și fără mesaje pierdute.',
  'product.rooms.f13':
    'Comutare rapidă între canale cu Ctrl+G, marcarea tuturor ca citite și scurtături cu „?”.',
  'product.cast.tagline':
    'Videoclipurile și transmisiunile dumneavoastră, la cerere și în timp real, fără a părăsi Europa.',
  'product.cast.standard': 'Redare HLS în navigator; ingest RTMP din orice program de difuzare',
  'product.cast.p1':
    'Încărcați un videoclip și este transcodat în mai multe calități pentru orice ecran.',
  'product.cast.p2':
    'Intrați în direct dintr-un program de difuzare, din navigator sau din aplicație.',
  'product.cast.p3':
    'Patru niveluri de vizibilitate: public, nelistat, organizație sau persoane anume.',
  'product.cast.p4': 'Chat în direct și comentarii, cu moderare de bază de către cine publică.',
  'product.cast.f1': 'Încărcați videoclipuri de până la 8 GiB; originalul se păstrează.',
  'product.cast.f2': 'Redare adaptivă în trei calități; navigatorul o alege pe cea mai bună.',
  'product.cast.f3':
    'Transmisiune dintr-un program de difuzare prin RTMP, cu o cheie de flux pentru fiecare persoană.',
  'product.cast.f4':
    'În direct din navigator sau aplicație: cameră și microfon. Partajarea ecranului în navigatoare, sisteme desktop și Android compatibile; indisponibilă în aplicația iOS/iPadOS.',
  'product.cast.f5': 'Înregistrările transmisiunilor devin automat videoclipuri la cerere.',
  'product.cast.f6':
    'O pagină principală publică și un canal pentru fiecare organizație, indexabile.',
  'product.cast.f7':
    'Linkuri nelistate, videoclipuri doar pentru organizație sau acces pentru persoane anume după @utilizator.',
  'product.cast.f8':
    'Chat în direct și comentarii în fire, moderate de cine publică și de administrația organizației.',
  'product.cast.f9': 'Player încorporabil și oEmbed pentru videoclipurile publice și nelistate.',
  'product.cast.f10':
    'Spațiul se contorizează în cota dumneavoastră din Sytue Drive; totul în Uniunea Europeană.',
  'product.cast.f11':
    '„Încărcați în Cast” din Sytue Drive: o copie a videoclipului ajunge în Cast, iar fișierul rămâne în Drive.',
  'product.pages.tagline':
    'Site-ul web al companiei dumneavoastră și magazinul său, proiectate într-un editor vizual și publicate fără a ieși din Europa.',
  'product.pages.standard':
    'HTML și CSS statice și accesibile, fără cookie-uri de la terți; export către Astro',
  'product.pages.p1':
    'Un editor vizual cu cadre care se adaptează singure la computer, tabletă și telefon.',
  'product.pages.p2': 'Zece șabloane pe domenii, cu texte reale și fotografii din domeniul public.',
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
  'product.bases.tagline':
    'Tabele legate pentru a ține clienți, comenzi sau stocuri, cu permisiuni și jurnal al fiecărei modificări.',
  'product.bases.standard':
    'CSV și JSON deschise; schema și relațiile sunt garantate de baza de date însăși',
  'product.bases.p1':
    'Clienți, comenzi sau stocuri în tabele legate, fără să știți nimic despre baze de date.',
  'product.bases.p2': 'Partajați cu organizația dumneavoastră, cu rolul pe care îl alegeți.',
  'product.bases.p3': 'Fiecare modificare este înregistrată: cine a făcut-o și cum era înainte.',
  'product.bases.p4': 'Datele dumneavoastră rămân în UE și le exportați oricând doriți.',
  'product.bases.f1':
    'Tabele cu câmpuri de text, număr, dată, casetă de selectare, alegere unică și alegere multiplă.',
  'product.bases.f2':
    'Relații între tabele: legi o comandă de clientul ei, iar baza de date nu lasă legătura să se rupă.',
  'product.bases.f3':
    'Grilă editabilă de la tastatură, lizibilă pentru cititoarele de ecran și utilizabilă pe telefon.',
  'product.bases.f4': 'Permisiuni pe bază și pe tabel: proprietar, editor, comentator și cititor.',
  'product.bases.f5': 'Importă un CSV ca tabel nou și exportă în CSV sau JSON.',
  'product.bases.f6':
    'Jurnal al fiecărei modificări: cine, ce înregistrare și câmp, înainte și după.',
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
  'product.console.f9': 'Editor de documente și canale Rooms administrabile.',
  'product.console.f10':
    'Guvernanță: rețineri legale, etichete de sensibilitate și politica parolelor.',
  'product.console.f11':
    'Jurnal de audit cu export CSV și redirecționare către SIEM-ul dumneavoastră; jurnalele serviciilor.',
  'product.console.f12': 'Domeniu și marcă proprii: sigla organizației și domeniul de e-mail.',
  'product.id.f1':
    'Autentificare unică (OpenID Connect și OAuth 2.0 cu PKCE) pentru suită și aplicațiile dumneavoastră.',
  'product.id.f2': 'Chei de acces (WebAuthn) și MFA TOTP cu coduri de recuperare.',
  'product.id.f3': 'Parole de aplicație pentru IMAP și clienți care nu acceptă OIDC.',
  'product.id.f4': 'Sesiuni și dispozitive: revocați una sau toate celelalte.',
  'product.id.f5':
    'Federare SAML cu IdP-ul dumneavoastră și Sytue ca IdP SAML pentru alte aplicații.',
  'product.id.f6': 'Provizionare SCIM din directorul dumneavoastră.',
  'product.id.f7': 'Invitații, verificarea e-mailului și recuperarea parolei.',
  'product.id.f8': 'Profil pentru iPhone și Mac (.mobileconfig) dintr-o atingere.',
  'product.id.f9': 'Politici de parole și reguli de acces stabilite de organizație.',
  'product.id.f10': 'Înregistrare dinamică a clienților (DCR) și descoperire standard.',
  'product.erp.f1':
    'Douăzeci și patru de module și treizeci și șase de modele într-un singur serviciu și o singură bază de date.',
  'product.erp.f2':
    'Catalogul de modele este date: fiecare modul își declară câmpurile, stările și coloanele listei.',
  'product.erp.f3':
    'Un modul nou este un singur fișier JSON — fără DDL, fără migrare și fără blocarea tabelelor.',
  'product.erp.f4':
    'Un singur API pentru toate cele treizeci și șase de modele și o interfață generată din catalog.',
  'product.erp.f5':
    'Contabilitate în partidă dublă cu sume în cenți întregi; nicio cifră în virgulă mobilă.',
  'product.erp.f6':
    'Baza de date verifică echilibrul la confirmarea tranzacției, nu codul aplicației.',
  'product.erp.f7':
    'Înregistrările închise sunt imuabile: nu pot fi editate, șterse și nu pot primi rânduri noi.',
  'product.erp.f8':
    'Un document, o înregistrare: o reîncercare sau două file deschise nu pot dubla veniturile.',
  'product.erp.f9':
    'Denumirile comune există în toate cele 26 de limbi, iar un câmp netradus împiedică pornirea serviciului.',
  'product.erp.f10':
    'Liste pe indecși: prima pagină din douăzeci de mii de rânduri este servită în mai puțin de o milisecundă.',
  'meta.downloads.title': 'Descărcări — Sytue One pentru desktop și mobil',
  'meta.downloads.description':
    'Aplicații native Sytue One pentru macOS, Windows, Linux, iOS și Android. Suita completă pe dispozitivul dumneavoastră, cu integrările fiecărui sistem.',
  'downloads.overline': 'Aplicații',
  'downloads.h1': 'Sytue One pe dispozitivul dumneavoastră',
  'downloads.intro':
    'Aplicații reale pentru desktop și mobil: se instalează, stau în Dock sau în meniul Start, anunță prin notificările sistemului și deschid fișiere de pe dispozitiv.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'O aplicație nativă pentru fiecare produs, care își desenează singură interfața cu placa grafică: fără browser înăuntru, așa că pornește repede și consumă cât o aplicație de sistem.',
  'downloads.apps.title': 'Doar ce vă trebuie',
  'downloads.apps.body':
    'Sytue One acoperă întreaga zi de lucru. Dacă doriți doar unitatea, Sytue Drive se poate instala separat.',
  'downloads.includes': 'Include:',
  'downloads.mobile.title': 'Mobil',
  'downloads.mobile.body':
    'Aplicații native pentru iOS și Android, cu notificări de sistem, partajare și acces la fișiere și cameră.',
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
  'meta.notFound.title': 'Pagina nu a fost găsită — Sytue One',
  'notFound.overline': 'Eroare 404',
  'notFound.title': 'Această pagină nu a fost găsită',
  'notFound.body':
    'Linkul s-ar putea să se fi schimbat. Reveniți la pagina de start sau explorați suita.',
  'notFound.home': 'Înapoi la pagina de start',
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
  'seo.org.description':
    'Sytue One: suita de productivitate europeană și suverană. Identitate, e-mail, fișiere, documente, calendar, chat, apeluri video și PaaS, 100% în UE.',
  'seo.org.slogan': 'Productivitatea dumneavoastră, suverană și europeană.',
  'seo.software.description':
    'Suită de productivitate europeană și suverană: e-mail (JMAP), fișiere (WebDAV), documente colaborative, calendar (CalDAV), contacte (CardDAV), chat, apeluri video și PaaS. SSO cu Sytue ID.',
  'seo.software.f1': 'Autentificare unică (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'E-mail, fișiere, documente, calendar, contacte, chat și apeluri video',
  'seo.software.f3': 'Platformă de implementare și date gestionate',
  'seo.software.f4': 'Date 100% în UE (Scaleway)',
  'seo.offer.description': 'Perioadă de probă gratuită, fără card.',
  'seo.downloads.description':
    'Aplicații native ale suitei Sytue One pentru desktop (macOS, Windows, Linux) și mobil (iOS, Android).',
  'home.pricing.personal.title': 'Gratuit',
  'home.pricing.personal.freeStorage': '5 GB, pentru o persoană',
  'home.pricing.personal.freeBody':
    'E-mail, fișiere, fotografii, documente, calendar, contacte, notițe și camere. Fără card și fără limită de timp.',
  'home.pricing.personal.note':
    'Organizația dumneavoastră este e-mailul dumneavoastră: fără administrarea organizației și fără ERP, și tot restul, inclusiv Sytue Admin pentru integrări și migrări.',
  'home.pricing.personal.cta': 'Creați un cont gratuit',
  'grid.orgOnly': 'Doar organizații',
  'grid.enDesarrollo': 'În dezvoltare',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per utilizator',
  'home.pricing.paidBody':
    'Pentru organizații, dar și pentru o singură persoană. Suita completă, cu Sytue ERP și Sytue Admin pentru conducerea organizației.',
  'home.pricing.thirdParty':
    'Fiecare plan vă permite să conectați propria stocare: Google Drive, Microsoft OneDrive, un bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), un server WebDAV precum Nextcloud sau Internxt, ori NAS-ul din propriile spații —fără porturi deschise, prin tunelul Sytue—. Copiile de siguranță și recuperarea datelor stocate în spațiile conectate sunt responsabilitatea clientului, iar Sytue® este exonerată de orice răspundere pentru pierderea datelor din stocările conectate la Sytue®.',
  'home.pricing.soon': 'În curând',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per utilizator',
  'home.pricing.enterprise.support': 'Cu asistență Premium.',
  'home.pricing.education': 'Instituții de învățământ: 50% reducere la Pro.',
};
