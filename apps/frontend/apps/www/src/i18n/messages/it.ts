/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo ITALIANO del sitio público. Traducción del inglés (`en.ts`), que es la
 * fuente de verdad: el tipo se deriva de él y una clave de más o de menos rompe
 * la compilación (docs/CONVENTIONS.md §13.1).
 *
 * Vocabulario GDPR oficial italiano, con el falso amigo de rigor: «titolare del
 * trattamento» = responsable (controller) y «responsabile del trattamento» =
 * encargado (processor). No intercambiarlos.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const it: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Vai al contenuto',
  'nav.office': 'Office europeo',
  'nav.breadcrumb': 'Percorso di navigazione',
  'nav.products': 'Prodotti',
  'nav.sovereignty': 'Sovranità',
  'nav.standards': 'Standard aperti',
  'nav.pricing': 'Prezzi',
  'footer.office': 'Office europeo',
  'footer.pricing': 'Prezzi',
  'home.pricing.title': 'Tre piani, tutta la suite',
  'home.pricing.body':
    'Gli stessi prodotti in tutti e tre: cambia solo lo spazio per utente. Nessuna edizione ridotta.',
  'home.pricing.tax': 'IVA esclusa',
  'home.pricing.per': '/Utente/Mese',
  'home.pricing.cta': 'Parla con le vendite',
  'home.pricing.commitment.title': 'Un impegno per sempre',
  'home.pricing.commitment.body':
    'Il prezzo per utente sale di 0,50 € ogni quattro anni, e nient’altro: per sempre. Lo sai il giorno in cui entri e non cambia.',
  'home.pricing.included.title': 'Un’unica edizione',
  'home.pricing.included.body':
    'Nessun piano per funzione, nessun livello, nessuna edizione ridotta: l’intera suite è compresa nel prezzo per utente, con le stesse funzioni per tutti.',
  'home.pricing.metered.title': 'Cosa si paga a parte',
  'home.pricing.metered.body': 'Lo spazio aggiuntivo: a consumo o a blocchi.',
  'home.pricing.storage.title': 'Lo spazio è condiviso',
  'home.pricing.storage.body':
    'La quota di ogni persona si somma a quella dell’organizzazione: ciò che una non usa, lo usano le altre. E la quota per utente si può regolare dall’organizzazione.',
  'home.pricing.more': 'Prezzi nel dettaglio, con calcolatore',
  'meta.pricing.title': 'Prezzi — Sytue One',
  'meta.pricing.description':
    'Tre piani con tutta la suite, con prezzo per utente al mese. Calcola quanto costa Sytue One alla tua organizzazione.',
  'pricing.calc.title': 'Quanto costerebbe?',
  'pricing.calc.body': 'Scegli un piano e quante persone lo useranno.',
  'pricing.calc.plan': 'Piano',
  'pricing.calc.seats': 'Numero di utenti',
  'pricing.calc.seatsHelp': 'Un utente per ogni persona con un proprio account.',
  'pricing.calc.education': 'Istituto di istruzione',
  'pricing.calc.perUser': 'Per utente al mese',
  'pricing.calc.total': 'Totale al mese',
  'nav.downloads': 'Download',
  'nav.aria': 'Navigazione del sito',
  'nav.ariaMobile': 'Navigazione mobile',
  'nav.home': 'Sytue One — Home',
  'nav.openMenu': 'Apri il menu',
  'nav.closeMenu': 'Chiudi il menu',
  'theme.toLight': 'Passa alla modalità chiara',
  'theme.toDark': 'Passa alla modalità scura',
  'lang.label': 'Lingua',
  'cta.start': 'Inizia gratis',
  'cta.signIn': 'Accedi',
  'cta.seeSuite': 'Scopri la suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Office europeo e suite di produttività sovrana',
  'meta.home.description':
    'Sytue One: l’office europeo 100 % nell’UE. Documenti, fogli di calcolo, presentazioni, PDF, posta, file, calendario e videochiamate su standard aperti.',
  'home.hero.lead': 'La tua produttività,',
  'home.hero.accent': 'sovrana ed europea',
  'home.hero.subtitle':
    'Posta, file, documenti, calendario, chat e videochiamate: integrati come una sola applicazione e ospitati interamente nell’UE.',
  'home.hero.note': 'Senza carta di credito. Dati su Scaleway (UE). Migrazione assistita.',
  'home.privacy.title': 'Il tuo lavoro è tuo. Anche la tua privacy.',
  'home.privacy.body': 'Non vendiamo i tuoi dati né li usiamo per creare profili pubblicitari.',
  'home.privacy.anonymity':
    'Sytue Analytics protegge la tua privacy con statistiche aggregate, senza cookie di tracciamento e con identificatori pseudonimi dei visitatori che cambiano ogni giorno e sono separati per ciascun sito.',
  'home.privacy.account':
    'Per usare la suite servono dati dell’account e registri di accesso che ci consentano di fornire il servizio e mantenerlo sicuro.',
  'home.privacy.link': 'Come proteggiamo la tua privacy',
  'home.stats.aria': 'Presenza europea',
  'home.stats.regions': 'Regioni UE (fr-par · nl-ams · on-premise Madrid)',
  'home.stats.apps': 'App con una sola identità',
  'home.stats.standards': 'Standard aperti: OIDC, JMAP, CalDAV, CardDAV e WebDAV',
  'home.products.title': 'Una suite, un’esperienza',
  'home.products.subtitle':
    'Ogni prodotto condivide design, identità e interfaccia. Si usano come una sola applicazione.',
  'home.integration.title': 'L’integrazione che una suite deve avere',
  'home.integration.subtitle':
    'Una sola registrazione apre tutto. Provisioning automatico (SCIM) da Sytue ID.',
  'home.integration.sso.title': 'Accesso unico',
  'home.integration.sso.body': 'Un’identità (Sytue ID) per tutta la suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Interfaccia comune',
  'home.integration.shell.body':
    'Topbar, selettore di app, ricerca e notifiche globali in ogni prodotto.',
  'home.integration.cross.title': 'Azioni trasversali',
  'home.integration.cross.body':
    'Allega da Drive dentro Mail, trasforma un’email in un evento di Calendar e condividilo in Rooms senza uscire dal flusso.',
  'home.sovereignty.title': 'Sovranità, davvero',
  'home.sovereignty.body':
    'Non è una promessa di marketing: è l’architettura. L’infrastruttura vive solo in regioni europee e tutto è costruito su protocolli aperti e verificabili, senza backdoor.',
  'home.sovereignty.link': 'Perché standard aperti',
  'home.sovereignty.eu.title': '100 % nell’UE',
  'home.sovereignty.eu.body':
    'Tutta l’infrastruttura nell’UE: Scaleway (fr-par / nl-ams) e una zona on-premise a Madrid. Nessun fornitore statunitense per i dati personali.',
  'home.sovereignty.gdpr.title': 'Conformità GDPR',
  'home.sovereignty.gdpr.body':
    'DPA, registro dei trattamenti, runbook per i diritti degli interessati e conservazione. Cifratura in transito (TLS 1.3), a riposo e cassaforte post-quantistica end-to-end opzionale.',
  'home.sovereignty.lockin.title': 'Nessun lock-in',
  'home.sovereignty.lockin.body':
    'Costruita su standard aperti: OIDC, JMAP, CalDAV, CardDAV e WebDAV. I tuoi dati restano portabili.',
  'home.standards.overline': 'Opera originale di Sytue',
  'home.standards.title': 'Costruita su standard aperti',
  'home.standards.body':
    'Ogni prodotto Sytue è opera originale, scritta in Go e in Astro + Preact su protocolli aperti (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Nessun motore di terze parti: i tuoi dati sono portabili e la tua suite è sovrana.',
  'home.cta.title': 'Riprendi il controllo del tuo lavoro',
  'home.cta.body':
    'Parti oggi con la tua organizzazione. Migrazione assistita da Google Workspace o Microsoft 365.',
  'home.cta.primary': 'Crea la mia organizzazione',
  'home.cta.secondary': 'Parla con il commerciale',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Scopri',
  'product.mail.blurb': 'Posta privata ed europea su JMAP, senza tracker né pubblicità.',
  'product.drive.blurb': 'File e collaborazione, con il marchio della tua organizzazione.',
  'product.docs.blurb':
    'Documenti collaborativi con stili, disegni, riferimenti ed esportazione PDF.',
  'product.calendar.blurb': 'Un calendario CalDAV integrato con il resto della suite.',
  'product.contacts.blurb': 'Contatti CardDAV, condivisi nella tua organizzazione.',
  'product.notes.blurb':
    'Taccuini, diario, attività e disegno con penna — cifrati e pronti offline.',
  'product.photos.blurb':
    'Galleria foto ed editor di immagini non distruttivo con livelli e vettori.',
  'product.rooms.blurb': 'Canali cifrati, messaggi e videochiamate di squadra in un unico posto.',
  'product.cast.blurb': 'Video on demand e diretta: carica, trasmetti e condividi, nell’UE.',
  'product.pages.blurb':
    'Siti web e negozi online per la tua azienda, progettati su misura e pubblicati nell’UE.',
  'product.bases.blurb': 'Report interattivi, dati esterni e tabelle collaborative, nell’UE.',
  'product.cloud.blurb': 'Piattaforma di deploy e dati gestiti, nell’UE.',
  'product.id.blurb': 'Un’unica identità (SSO + MFA) con Sytue ID.',
  'product.one.blurb':
    'La tua pagina iniziale della suite: applicazioni, accessi rapidi, attività recente e avvisi.',
  'product.sheets.blurb':
    'Fogli di calcolo con formule, dati esterni e grafici, modificati a più mani.',
  'product.slides.blurb': 'Presentazioni con il tuo marchio, temi e vista relatore.',
  'product.pdf.blurb': 'Leggi, annota, firma e ordina i tuoi PDF senza che lascino l’Europa.',
  'product.console.blurb':
    'Amministrazione dell’organizzazione: persone, accessi, conformità e audit.',
  'product.erp.blurb':
    'Ventiquattro moduli e un libro in partita doppia che il database non lascia sbilanciare.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Tutta la suite',
  'productPage.features': 'Tutto quello che fa {name}',
  'productPage.featuresPlanned': 'Che cosa farà {name}',
  'productPage.builtOn': 'Costruito su {standard}',
  'productPage.fromScratch':
    "L'editor di Docus, Calcus, Diapos e CertiPDF è scritto da zero: un motore proprio di Sytue, non un'integrazione di terze parti.",
  'productPage.shot': 'La schermata principale di {name}, esattamente come appare all’accesso.',
  'productPage.shotFeatures': '{name} al lavoro, con le sue funzioni in vista.',
  'productPage.open': 'Apri {name}',
  'productPage.enDesarrollo': 'Questo prodotto è in sviluppo: non è ancora disponibile.',
  'productPage.included':
    'Incluso in Sytue One: una sola identità (Sytue ID) e una sola registrazione danno accesso a tutti i prodotti. Dati al 100 % nell’UE (Scaleway) e portabili grazie agli standard aperti.',
  'product.mail.tagline': 'Posta privata ed europea, senza tracker né pubblicità.',
  'product.mail.standard': 'JMAP (standard aperto)',
  'product.mail.p1':
    'Casella veloce con conversazioni, etichette, filtri, posticipo e ricerche salvate.',
  'product.mail.p2': 'Collega account esterni (Gmail, Outlook, Yahoo, iCloud, IMAP e POP3).',
  'product.mail.p3':
    'Cassaforte post-quantistica opzionale, allegati da Drive e collegamento con Calendar.',
  'product.mail.p4':
    'Cifratura in transito (TLS 1.3). L’infrastruttura di Sytue si trova nell’UE. La posizione dei servizi esterni dipende dal loro fornitore.',
  'product.drive.tagline':
    'I tuoi file e la tua collaborazione, con il marchio della tua organizzazione.',
  'product.drive.standard': 'WebDAV (standard aperto)',
  'product.drive.p1': 'Carica, organizza e condividi con link controllati (permessi e scadenza).',
  'product.drive.p2':
    'Cassaforte cifrata post-quantistica lato client, sbloccata con il tuo Sytue ID.',
  'product.drive.p3': 'Collega storage esterno: Google Drive, OneDrive, S3, WebDAV o il tuo NAS.',
  'product.drive.p4':
    'Storage basato su S3 in regioni europee, con visualizzatori integrati e strumenti PDF.',
  'product.docs.tagline':
    'Documenti con co-editing in tempo reale, impaginazione completa e formati aperti.',
  'product.docs.standard': 'Formati ODF/OOXML e modifica collaborativa in tempo reale',
  'product.docs.p1': 'Scrivi a più mani, con presenza dal vivo, commenti in thread e revisioni.',
  'product.docs.p2': 'Stili personalizzati, sezioni di pagina, equazioni, disegni e riferimenti.',
  'product.docs.p3':
    'Modelli dell’organizzazione, temi di marca ed esportazione accessibile PDF/UA-1.',
  'product.docs.p4': 'Apri file Word e OpenDocument; tutto salvato nel tuo Drive europeo.',
  'product.calendar.tagline': 'Il tuo calendario, integrato con il resto della suite.',
  'product.calendar.standard': 'CalDAV (standard aperto)',
  'product.calendar.p1':
    'Viste giorno, più giorni, settimana, mese e agenda con secondo fuso orario.',
  'product.calendar.p2':
    'Eventi ricorrenti, avvisi di conflitto, disponibilità condivisa e promemoria nativi.',
  'product.calendar.p3': 'Crea eventi direttamente da un’email in Mail o da una nota.',
  'product.calendar.p4': 'Compatibile con qualsiasi client CalDAV.',
  'product.contacts.tagline': 'I contatti della tua organizzazione, condivisi e portabili.',
  'product.contacts.standard': 'CardDAV (standard aperto)',
  'product.contacts.p1': 'Rubrica condivisa in tutta l’organizzazione, con interazioni recenti.',
  'product.contacts.p2': 'Importa ed esporta in vCard e CSV.',
  'product.contacts.p3': 'Unisci i duplicati senza perdere dati e individua le schede incomplete.',
  'product.contacts.p4': 'Compatibile con qualsiasi client CardDAV.',
  'product.notes.tagline': 'Tutto ciò che vuoi conservare, in un posto e nelle tue mani.',
  'product.notes.standard': 'Modello proprio su standard aperti (API REST propria)',
  'product.notes.p1':
    'Taccuini annidati, diario quotidiano, attività unificate e viste libera, a colonne o a elenco.',
  'product.notes.p2':
    'Editor a blocchi, disegno con penna e collegamenti a Drive, Docus, Calendar, Rooms e altre note.',
  'product.notes.p3': 'Cifratura end-to-end: la tua chiave non esce mai dal tuo dispositivo.',
  'product.notes.p4':
    'Acquisizione offline e controllo totale su ciò che entra nella ricerca della suite.',
  'product.rooms.tagline': 'Canali, messaggi e videochiamate di squadra, uniti.',
  'product.rooms.standard': 'Messaggistica cifrata end-to-end (Matrix) e chiamate WebRTC (LiveKit)',
  'product.rooms.p1': 'Canali cifrati end-to-end, messaggi diretti e chat tra organizzazioni.',
  'product.rooms.p2': 'Videochiamate e messaggi vocali integrati in ogni canale.',
  'product.rooms.p3': 'Menzioni, promemoria, risposte salvate e notifiche unificate della suite.',
  'product.rooms.p4':
    'Cronologia ricercabile, lettura offline e integrazione con Drive in tutta Sytue One.',
  'product.cloud.p4': 'Domini personalizzati con TLS automatico.',
  'product.cloud.p3': 'Storage S3 e funzioni gestite.',
  'product.cloud.p2': 'Database Postgres con API REST automatica.',
  'product.cloud.p1': 'Un’anteprima per ogni PR e rollback istantaneo.',
  'product.cloud.standard': 'PaaS Kubernetes-native',
  'product.cloud.tagline': 'Il tuo codice in deploy e i tuoi dati gestiti, nell’Unione europea.',
  'product.id.tagline': 'Un’identità per tutta la suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (standard aperto)',
  'product.id.p1': 'Accesso unico su tutti i prodotti — sblocca anche la cassaforte cifrata.',
  'product.id.p2': 'Passkey (WebAuthn), MFA via TOTP e accesso con cellulare verificato.',
  'product.id.p3': 'Provisioning automatico (SCIM) e federazione SAML dalla tua directory.',
  'product.id.p4':
    'Profilo, sessioni, esportazione autonoma dei dati e controllo dell’account in un solo posto.',
  'product.one.tagline': 'Tutta Sytue One a un clic, dalla stessa porta.',
  'product.one.standard': 'Un solo accesso (Sytue ID) per tutta la suite',
  'product.one.p1':
    'Launcher personalizzabile con le tue app, contatori non letti e strumenti collegati.',
  'product.one.p2': 'Ricerca in tutta la suite e palette comandi (⌘K) con filtri e calcolatrice.',
  'product.one.p3':
    'Riunioni di oggi con link di accesso, posta non letta, orologi del mondo, spazio e lavori recenti.',
  'product.one.p4': 'App native desktop e mobile che funzionano anche offline senza account.',
  'product.sheets.tagline': 'Numeri che si capiscono, in un foglio che lavora con te.',
  'product.sheets.standard': 'Formati ODF/OOXML e modifica collaborativa in tempo reale',
  'product.sheets.p1': 'Oltre 850 formule, Gestione nomi, Analisi rapida e verifica formule.',
  'product.sheets.p2': 'Importa e trasforma dati esterni da database SQL, API e Sytue Dashboards.',
  'product.sheets.p3':
    'Tabelle pivot avanzate, sequenze temporali, filtri dati e oltre 15 tipi di grafico.',
  'product.sheets.p4': 'Esporta in ODS, XLSX e PDF; apri file Excel.',
  'product.slides.tagline': 'Racconta la storia; la diapositiva tiene il passo.',
  'product.slides.standard': 'Formati ODF/OOXML e modifica collaborativa in tempo reale',
  'product.slides.p1':
    'Temi, layout e schemi diapositiva personalizzati con l’identità della tua organizzazione.',
  'product.slides.p2':
    'Vista relatore con note, puntatore laser, penna dal vivo e trasmissione con Cast.',
  'product.slides.p3': '62 forme, unione vettoriale, effetti, grafici, SmartArt ed equazioni.',
  'product.slides.p4': 'Esporta in ODP, PPTX e PDF; apre i file PowerPoint.',
  'product.pdf.tagline': 'Il PDF, dall’inizio alla fine, nel tuo browser e nelle app native.',
  'product.pdf.standard': 'PDF (ISO 32000) con annotazioni, moduli standard e firme eIDAS',
  'product.pdf.p1':
    'Leggi comodamente, evidenzia, commenta, disegna, misura e confronta documenti.',
  'product.pdf.p2': 'Firma con il tuo certificato, richiedi firme esterne e verifica la revoca.',
  'product.pdf.p3':
    'Organizzatore visivo di pagine: unisci, dividi, intercala, opuscolo, ritaglia e filigrana.',
  'product.pdf.p4':
    'Moduli, oscuramento definitivo, OCR, password e supporto completo della cassaforte sul dispositivo.',
  'product.console.tagline': 'Governa la suite senza uscire da una schermata.',
  'product.console.standard': 'SCIM, SAML e OpenID Connect (standard aperti)',
  'product.console.p1': 'Persone, gruppi statici e dinamici, ruoli e permessi per modulo dell’ERP.',
  'product.console.p2':
    'SSO con il tuo provider, provisioning SCIM e politiche di accesso esterno.',
  'product.console.p3':
    'Regole di accesso condizionale, dispositivi affidabili e accesso privilegiato con approvazione.',
  'product.console.p4':
    'Registri GDPR, conservazioni legali e registro di audit esportabile nel tuo SIEM.',
  'product.erp.tagline': 'Tutto l’ERP, e il catalogo dei modelli è un file di dati.',
  'product.erp.standard': 'Partita doppia, catalogo dei modelli in JSON e una sola API REST',
  'product.erp.p1':
    'Ventiquattro moduli e trentasei modelli: contatti, vendite, acquisti, magazzino, produzione, fatturazione, contabilità, progetti e risorse umane.',
  'product.erp.p2':
    'Concatenamento VERI*FACTU, fatture elettroniche Facturae e UBL, banca Norma 43 e POS integrato.',
  'product.erp.p3':
    'Gli importi sono in centesimi interi, mai in virgola mobile, e il pareggio lo impone il database.',
  'product.erp.p4':
    'Ciò che è registrato non si tocca: si corregge con un’altra scrittura, ed è questo che distingue un libro da un foglio di calcolo.',
  'product.one.f1':
    'Launcher personalizzabile con tutte le app della suite (riordina, nascondi, badge non letti) e gli strumenti di terze parti collegati dalla tua organizzazione.',
  'product.one.f2':
    'Azioni rapide: scrivi un’email, nuovo documento, carica su Drive, crea un evento, un contatto, una nota o un canale.',
  'product.one.f3':
    'Prima pagina con riunioni a cui partecipare, conto alla rovescia, domani e questa settimana, posta non letta, orologi del mondo e spazio usato.',
  'product.one.f4':
    'Ricerca globale e palette comandi (⌘K / Ctrl+K) con filtri per app e data, ricerche recenti, comandi del portale e calcolatrice integrata.',
  'product.one.f5':
    'Attività recente in tutta la suite con fissa e rimuovi, più ricerca e filtri in Attività.',
  'product.one.f6':
    'Centro notifiche condiviso tra tutte le tue organizzazioni, con ricerca, raggruppamento dei doppioni, lettura in blocco e stato personalizzato con scadenza.',
  'product.one.f7':
    'Procedura guidata «Porta i tuoi dati» per importare posta, file, calendario e contatti da Google Workspace o Microsoft 365.',
  'product.one.f8':
    'Un solo accesso sblocca la cassaforte cifrata post-quantistica in Drive, Mail, Photos, Notepads e Rooms.',
  'product.one.f9':
    'Collega i tuoi dispositivi: profilo per iPhone e Mac, Android e desktop, in due passi.',
  'product.one.f10':
    'App native desktop e mobile con widget interattivi di sistema, aggiornamenti automatici e uso completo offline senza account.',
  'product.one.f11': 'Assistente di benvenuto che prepara l’organizzazione senza manuali.',
  'product.mail.f1':
    'Conversazioni in thread con lettura, risposta, inoltro come allegato, ricerca nel thread e stampa completa.',
  'product.mail.f2':
    'Cartelle, etichette colorate, mittenti importanti, ricerche recenti e salvate e operatori (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Regole automatiche all’arrivo o sulla posta esistente, posticipo, silenzia conversazioni, fissa in alto e promemoria di risposta.',
  'product.mail.f4':
    'Invio programmato (anche invio immediato), «Annulla invio», invia e archivia e coda di scrittura offline.',
  'product.mail.f5':
    'Firme multiple, modelli di risposta salvati, alias del mittente e risposta automatica di assenza.',
  'product.mail.f6': 'Caselle condivise e delegate con permessi di lettura e invio.',
  'product.mail.f7':
    'Editor avanzato con allegati da Drive senza duplicare file, riduzione foto, trascinamento e avviso per indirizzi esterni.',
  'product.mail.f8':
    'Contenuti remoti bloccati per impostazione predefinita, contatore di tracker, avvisi di link ingannevoli e disiscrizione in un clic.',
  'product.mail.f9':
    'Autenticazione del mittente (SPF, DKIM, DMARC) e posta firmata (PGP e S/MIME) verificati e segnalati; intestazioni grezze e vista originale (.eml).',
  'product.mail.f10':
    'Casella opzionale nella cassaforte cifrata post-quantistica con operatori di ricerca, regole e integrazione con Drive.',
  'product.mail.f11':
    'Account esterni dentro Mail: collega Gmail, Outlook, Yahoo, iCloud, IMAP e POP3 accanto alla tua casella Sytue.',
  'product.mail.f12':
    'Accesso anche da Thunderbird, Outlook, Apple Mail o dal telefono, con password per app.',
  'product.mail.f13':
    'Anteprima integrata degli allegati, scaricamento di tutti gli allegati in ZIP e copia in un clic dei codici di verifica.',
  'product.mail.f14':
    'Indirizzi in chip con Contacts a un clic, passaggio automatico in CCN con molte persone e avviso se scrivi «allegato» senza allegare nulla.',
  'product.mail.f15':
    'Igiene della casella: ripulisci tutta la posta di un mittente, vedi cosa occupa più spazio e sposta o scarica in blocco.',
  'product.mail.f16':
    'Regole direttamente da un’email aperta, svuota il cestino in un colpo, vista elenco compatta e scorciatoie da tastiera con «?».',
  'product.drive.f1':
    'Il mio Drive, unità di team, condivisi con me, cartelle fissate, recenti, preferiti e cestino ricercabile con ripristino in blocco.',
  'product.drive.f2':
    'Trascina o incolla per caricare, gestione conflitti, annullamento caricamenti, annulla sposta/rinomina e azioni in blocco.',
  'product.drive.f3':
    'Link di condivisione a due livelli (visualizzazione o modifica), password e scadenza, più etichette di riservatezza che bloccano i link pubblici.',
  'product.drive.f4':
    'Cronologia delle versioni con ripristino e confronto affiancato tra versioni.',
  'product.drive.f5':
    'Visualizzatori integrati senza scaricare: immagini con zoom, rotazione e presentazione, Markdown formattato, tabelle CSV, PDF e anteprima/estrazione ZIP.',
  'product.drive.f6':
    'Crea e modifica file di testo sul posto, oppure apri documenti d’ufficio in Docus, Calcus, Diapos e CertiPDF.',
  'product.drive.f7':
    'Organizza le pagine di un PDF direttamente da Drive: seleziona, riordina, elimina, ruota, numera, filigrana, intestazioni e piè di pagina.',
  'product.drive.f8':
    'Cassaforte cifrata post-quantistica lato client (age-MLKEM768-X25519), sbloccata una sola volta con Sytue ID e condivisa in tutta la suite.',
  'product.drive.f9':
    'Collega il tuo storage: Google Drive, Microsoft OneDrive, bucket S3, WebDAV o un NAS locale tramite tunnel Sytue.',
  'product.drive.f10':
    'Strumenti di spazio: filtro per tipo di file, dimensione cartelle, trova duplicati, elementi più pesanti ed esportazione CSV della cartella.',
  'product.drive.f11':
    'Condividi in un canale di Rooms, allega a Mail senza duplicare il file o copia un video direttamente su Sytue Cast.',
  'product.drive.f12':
    'Accesso WebDAV e client desktop nativo integrato nel gestore file del sistema.',
  'product.drive.f13': 'Storage S3 in regioni europee, con la quota sempre visibile.',
  'product.drive.f14': 'Coda offline nell’app nativa e ricerca da tutta la suite.',
  'product.docs.f1':
    'Modifica collaborativa in tempo reale con presenza dal vivo, pannello Attività e chiamate vocali o video direttamente dal documento.',
  'product.docs.f2':
    'Barra multifunzione a schede: Home, Inserisci, Layout, Riferimenti, Lettere e Revisione.',
  'product.docs.f3':
    'Stili di paragrafo e carattere personalizzati, maiuscoletto, spaziatura caratteri, bordi e sfondo, stili di sottolineatura, barrato doppio ed effetti di testo.',
  'product.docs.f4':
    'Impaginazione completa: sezioni con formato e margini propri, intestazioni e piè di pagina prima/pari, copertine, capolettera, numeri di riga, sillabazione automatica e segni invisibili (¶).',
  'product.docs.f5':
    'Editor vettoriale di disegni, 62 forme Office (28 con maniglie gialle e sfumature), SmartArt, grafici, caselle di testo con disposizione testo e luminosità/contrasto/ricolora sulle immagini.',
  'product.docs.f6':
    'Tabelle con galleria di 24 stili, ordinamento, conversione testo-tabella e tabella-testo, più report Power BI incorporati.',
  'product.docs.f7':
    'Editor di equazioni, segnalibri, collegamenti interni, struttura comprimibile, sommari, indici di figure e tabelle, note a piè di pagina e citazioni MLA, Chicago, ISO 690 e IEEE.',
  'product.docs.f8': 'Lettere: stampa unione per lettere, buste ed etichette.',
  'product.docs.f9':
    'Commenti in thread, revisioni, confronto affiancato di due versioni e sezioni protette per persona.',
  'product.docs.f10':
    'Scrittura e accessibilità: trova e sostituisci regex, correzione automatica, obiettivo parole, leggibilità, modalità concentrazione, lettura ad alta voce e verifica accessibilità.',
  'product.docs.f11':
    'Modelli di organizzazione con versioni, blocchi riutilizzabili, temi di marca aggiornabili in un clic e link pubblici con password e scadenza.',
  'product.docs.f12':
    'Assistente IA opzionale per riscrivere, tradurre o riassumere, solo se attivato dalla tua organizzazione.',
  'product.docs.f13':
    'Esporta in ODT, DOCX, PDF/UA-1 accessibile, HTML e Markdown; apri file Word e OpenDocument da Drive.',
  'product.docs.f14':
    'Intestazioni, piè di pagina, numerazione personalizzata, simboli e filigrane.',
  'product.docs.f15':
    'Salvataggio automatico nel tuo Drive europeo, con cronologia completa delle versioni.',
  'product.sheets.f1':
    'Oltre 850 formule con guida contestuale, ricalcolo istantaneo e Gestione nomi (cartella di lavoro o foglio).',
  'product.sheets.f2':
    'Verifica formule: mostra formule, individua precedenti e dipendenti, valutazione passo passo, finestra Controllo, riquadri divisi e Vai a formato speciale.',
  'product.sheets.f3':
    'Formattazione: stili cella, formattazione condizionale (medie, date, icone, barre), sottolineatura doppia e contabile, rotazione testo, riduci e adatta e formati numerici locali.',
  'product.sheets.f4':
    'Strumenti dati: Analisi rapida (Ctrl+Q), anteprima suggerimenti, serie, foglio di previsione, consolida, statistiche di colonna, caselle di controllo e convalida dati.',
  'product.sheets.f5':
    'Viste filtro personali con nome, filtro avanzato con criteri, ordinamento multicolonna e ordina o filtra per colore o icona.',
  'product.sheets.f6':
    'Grafici: cascata, istogramma, Pareto, imbuto, scatola e baffi, mappa ad albero, raggi solari, bolle, azionario, grafico pivot, sparkline, linee di tendenza, barre di errore e assi secondari.',
  'product.sheets.f7':
    'Tabelle pivot con campi ed elementi calcolati, raggruppamenti, differenze, classifiche, sequenze temporali, filtri dati ed esplorazione del dettaglio.',
  'product.sheets.f8':
    'Dati esterni: importa, trasforma passo dopo passo e aggiorna dati da PostgreSQL, MySQL, MariaDB, SQL Server, API REST e Sytue Dashboards.',
  'product.sheets.f9':
    'Risolutore per trovare il valore che raggiunge un obiettivo, più script utente e macro.',
  'product.sheets.f10':
    'Forme e immagini sul foglio: 62 forme Office con maniglie gialle, sfumature, riflesso, alone, smusso e correzioni d’immagine.',
  'product.sheets.f11':
    'Fogli protetti con intervalli modificabili per persona, commenti ancorati alle celle e collaborazione in tempo reale con presenza.',
  'product.sheets.f12':
    'Impostazione stampa: area di stampa, righe o colonne di titolo ripetute, margini, formato carta e adattamento alle pagine.',
  'product.sheets.f13':
    'Ricerca nell’intera cartella di lavoro, evidenziazione di riga e colonna attive e nascondi/mostra fogli.',
  'product.sheets.f14': 'Esporta in ODS, XLSX e PDF; apri file Excel e Calc da Drive.',
  'product.slides.f1':
    'Temi e palette personalizzati con il marchio della tua organizzazione, layout su misura, modifica dello schema diapositiva e avvisi di contrasto.',
  'product.slides.f2':
    '62 forme Office con maniglie gialle, unione forme e disegno a mano libera, sfumature, SmartArt, grafici, connettori ed equazioni.',
  'product.slides.f3':
    'Effetti visivi su forme, immagini e testo: ombre esterne e interne, alone, bordi sfumati, riflesso, smusso, effetti di testo, ritaglio/sostituzione e luminosità/contrasto/ricolora.',
  'product.slides.f4':
    'Galleria di 24 stili di tabella, sezioni con nome nella pellicola, vista struttura e riutilizzo di diapositive da altre presentazioni con sezioni e commenti.',
  'product.slides.f5':
    'Video e audio incorporati con ritaglio nell’app, sottotitoli WebVTT multilingua e narrazione vocale per diapositiva.',
  'product.slides.f6':
    'Presentazione a schermo intero con vista relatore, pausa timer, puntatore laser (L), penna e gomma dal vivo (D/E) e griglia diapositive (G).',
  'product.slides.f7':
    'Presentazioni personalizzate, prova intervalli, animazioni e transizioni (comparsa, copri, scopri, dividi, riquadro) con durata e ritardo.',
  'product.slides.f8':
    'Presenta dal vivo su Sytue Cast, programmando la diretta e sincronizzando la diapositiva attiva.',
  'product.slides.f9':
    'Collaborazione in tempo reale con presenza, commenti ancorati alla diapositiva, annulla/ripeti globale e chiamate direttamente dalla presentazione.',
  'product.slides.f10':
    'Proteggi diapositive, oggetti o lo schema diapositiva dalle modifiche, con o senza password.',
  'product.slides.f11':
    'Verifica accessibilità inclusa la diapositiva schema, trova e sostituisci nelle note relatore e stampa di stampati o pagine note.',
  'product.slides.f12': 'Esporta in ODP, PPTX e PDF; apri file PowerPoint e Impress da Drive.',
  'product.slides.f13': 'Salvataggio automatico con cronologia completa delle versioni.',
  'product.pdf.f1':
    'Visualizzatore veloce con indice, miniature, ricerca evidenziata, torna al punto precedente, riprendi da dove avevi lasciato, carta scura e seppia, scorrimento automatico e modalità presentazione.',
  'product.pdf.f2':
    'Annotazioni: evidenzia, sottolinea, barra, commenti in thread, disegno a mano libera, forme, frecce, timbri personalizzati e controlli di tratto, riempimento e opacità.',
  'product.pdf.f3':
    'Caselle di testo, misure di distanza e area, catture di zona ed estrazione immagini.',
  'product.pdf.f4': 'Moduli: compila i campi esistenti oppure crea e modifica i tuoi.',
  'product.pdf.f5':
    'Firme digitali: firma con il certificato di sistema (inclusi sigilli qualificati) e richiedi firme a persone dentro o fuori la tua organizzazione.',
  'product.pdf.f6':
    'Pannello di verifica firme con controllo opzionale di revoca OCSP/CRL e supporto dell’Elenco di fiducia UE.',
  'product.pdf.f7':
    'Oscuramento definitivo: ciò che segni scompare dal file stesso, non solo dalla vista.',
  'product.pdf.f8':
    'Organizzatore visivo di pagine: unisci, dividi in file, estrai, elimina, riordina, ruota, intercala, dividi pagine doppie, più pagine per foglio e opuscolo.',
  'product.pdf.f9':
    'Ritaglio visivo o rimozione automatica dei margini bianchi, numerazione (anche Bates), intestazioni, piè di pagina, filigrane, sfondi e metadati modificabili.',
  'product.pdf.f10': 'Confronto affiancato di due PDF e stampa selettiva delle pagine scelte.',
  'product.pdf.f11':
    'Livello di testo OCR per rendere ricercabili i PDF scansionati (quando Sytue AI è attivato dalla tua organizzazione).',
  'product.pdf.f12': 'Documenti protetti da password e permessi granulari.',
  'product.pdf.f13':
    'Lettura ad alta voce con comandi vocali e annullamento delle ultime modifiche.',
  'product.pdf.f14':
    'Supporto completo sul dispositivo per i PDF della tua cassaforte cifrata di Drive: proteggi, oscura, firma, confronta e certifica senza uscire dal dispositivo.',
  'product.calendar.f1':
    'Viste mese, settimana, 2-6 giorni, giorno e agenda, con pallini nel mini-mese, «Oggi», formato 12/24 h, primo giorno personalizzabile e aggiornamento automatico.',
  'product.calendar.f2': 'Secondo fuso orario mostrato accanto al tuo calendario principale.',
  'product.calendar.f3':
    'Ricorrenza flessibile (giornaliera, settimanale, mensile ogni N o per posizione nel mese); modifica solo questo, questo e i seguenti, o tutti.',
  'product.calendar.f4':
    'Promemoria per evento con posticipo, pulsante diretto «Partecipa alla riunione» e avvisi nativi di sistema anche a app chiusa (anche per calendari condivisi).',
  'product.calendar.f5':
    'Inviti con risposta (sì, forse, no), incolla più indirizzi con completamento automatico da Contacts e nascondi gli eventi rifiutati.',
  'product.calendar.f6':
    '«Trova uno spazio» libero tra le persone invitate, stato libero/occupato, avvisi di conflitto e disponibilità condivisibile.',
  'product.calendar.f7': 'Sale e risorse prenotabili con disponibilità in tempo reale.',
  'product.calendar.f8':
    'Calendari condivisi con permessi, insiemi di calendari, calendario predefinito e calendari condivisi con te.',
  'product.calendar.f9':
    'Abbonamento a calendari esterni (ICS), importazione file .ics, più calendari colorati e colore per singolo evento.',
  'product.calendar.f10':
    'Modelli di evento, creazione rapida, durate predefinite, link cliccabili e creazione diretta da Mail o Notepads.',
  'product.calendar.f11':
    'Duplica un evento o copialo in un altro giorno o calendario, ed esportalo in .ics o nel calendario di sistema.',
  'product.calendar.f12': 'Stampa la tua agenda o salvala in PDF.',
  'product.calendar.f13':
    'Funziona con qualsiasi client CalDAV: Apple Calendario, Thunderbird e altri.',
  'product.calendar.f14': 'Coda offline e widget nativi del calendario su desktop e mobile.',
  'product.contacts.f1':
    'Rubriche, inclusa la directory condivisa della tua organizzazione e il raggruppamento per organizzazione.',
  'product.contacts.f2':
    'Scheda completa: telefoni, email, indirizzi, organizzazione, compleanno, ricorrenze, note rapide datate, relazioni e foto.',
  'product.contacts.f3':
    'Pannello delle interazioni recenti con le ultime email e gli eventi Calendar con quella persona, più le persone della stessa organizzazione.',
  'product.contacts.f4':
    'Etichette (creabili al volo mentre etichetti), preferiti e contatti visti di recente.',
  'product.contacts.f5':
    'Rilevamento e unione duplicati senza perdere dati, avviso in creazione se la persona esiste già e filtro per schede incomplete.',
  'product.contacts.f6':
    'Importa ed esporta vCard e CSV; duplica, copia scheda o link, condividi via email o esporta un singolo contatto.',
  'product.contacts.f7':
    'Azioni in blocco: copia email, vedi telefoni o pianifica una riunione per una selezione, più cestino con recupero completo.',
  'product.contacts.f8':
    'Ricerca istantanea con operatori, ordinamento per cognome e completamento automatico in Mail e Calendar.',
  'product.contacts.f9': 'Funziona con qualsiasi client CardDAV.',
  'product.contacts.f10':
    'Prossimi compleanni e ricorrenze dalla tua rubrica, con aggiunta in un clic a Calendar.',
  'product.contacts.f11':
    'Avvia una riunione, invia un SMS o copia un indirizzo email senza uscire dalla scheda.',
  'product.contacts.f12': 'Relazioni cliccabili che aprono direttamente il contatto collegato.',
  'product.contacts.f13':
    'Disponibile offline su desktop e mobile, con sincronizzazione opzionale verso Sytue.',
  'product.notes.f1':
    'Taccuini annidati con icona, colore, preferiti e archivio; quattro viste: tela libera, colonne, elenco e bacheca per etichetta.',
  'product.notes.f2':
    'Diario quotidiano con viste giorno, settimana e mese, «In questo giorno» degli anni passati, agenda di Calendar integrata e sintassi di cattura rapida.',
  'product.notes.f3':
    'Vista Attività unificata per tutti i taccuini (in sospeso, completate, annullate, posticipo, riporto con sottoattività) e promemoria ricorrenti attivi anche a app chiusa.',
  'product.notes.f4':
    'Editor a blocchi con menu «/» e «+»: riquadri, sezioni comprimibili, badge di stato, decisioni, date, colonne, codice evidenziato, immagini e file.',
  'product.notes.f5':
    'Disegno a mano libera in qualsiasi nota con Apple Pencil, S Pen e altre penne (pressione, gomma, doppio tocco), salvato in PNG con tratti modificabili.',
  'product.notes.f6':
    'Dodici tipi di nota: testo, attività, link, colore, immagine e riferimenti vivi a Drive, Docus, Calendar, Rooms e altre note.',
  'product.notes.f7':
    'Link wiki «[[», menzioni «@», backlink, Markdown in linea, calcolo rapido «=», selettore emoji («:») e maniglie per spostare o convertire blocchi.',
  'product.notes.f8':
    'Tabelle ordinabili con intestazioni, totali, celle unite e copia/incolla CSV, più caselle attivabili senza aprire l’editor.',
  'product.notes.f9':
    'Scrittura concentrata: larghezza di lettura, modalità concentrazione, obiettivo parole, sommario, tempo di lettura, trova e sostituisci nella nota o nel taccuino e modelli personali.',
  'product.notes.f10':
    'Strumenti nota: unisci note, dividi per titoli, converti caselle in attività, confronta versioni, proteggi note e copia in Markdown.',
  'product.notes.f11':
    'Visibilità per taccuino: privato, personale, organizzazione o link pubblico.',
  'product.notes.f12':
    'Cifratura end-to-end per i taccuini sensibili, sbloccata senza attrito con Sytue ID, più blocco per inattività: Sytue non può leggerli.',
  'product.notes.f13':
    'Decidi tu quali taccuini entrano nella ricerca della suite, con filtri e ricerche recenti.',
  'product.notes.f14':
    'Esporta un intero taccuino o una singola nota in HTML, PDF, Markdown e altro; importa backup.',
  'product.notes.f15':
    'Condividi una nota in un canale Rooms, trascina o incolla per creare note e sposta o duplica taccuini.',
  'product.notes.f16': 'Coda completa di cattura offline e lettura dei taccuini aperti.',
  'product.photos.tagline':
    'Le tue foto e un editor di immagini non distruttivo completo, senza uscire dall’Europa.',
  'product.photos.standard':
    'Originali su Sytue Drive; motore di editing unificato nel browser e nelle app native',
  'product.photos.p1':
    'Cronologia per giorno, mese o anno, album, confronto affiancato e galleria cifrata end-to-end.',
  'product.photos.p2':
    'Livelli non distruttivi, gruppi, maschere, metodi di fusione, effetti di livello, regolazioni e filtri live.',
  'product.photos.p3':
    'Ritocco completo, Fluidifica, pittura con pennelli personalizzati e ABR, deformazione a griglia, proiezione 360° e penna vettoriale.',
  'product.photos.p4':
    'Ogni modifica è una ricetta: l’originale in Drive non viene mai toccato, con cronologia ramificata e istantanee.',
  'product.photos.f1':
    'Cronologia per giorno, mese o anno con salto alla data, griglia giustificata, selezione multipla, ricordi, trova duplicati e confronto affiancato da 2 a 10 foto.',
  'product.photos.f2':
    'Album (crea, rinomina, fissa, cerca, ordina, copertina), visualizzatore a schermo intero con presentazione configurabile, testo alternativo e suggerimenti album con IA opzionale, e cestino con ripristino.',
  'product.photos.f3':
    'Gli originali restano nel tuo Sytue Drive, i dati EXIF sono letti in locale, foto e album cifrati end-to-end funzionano allo stesso modo e l’esportazione esce a piena risoluzione.',
  'product.photos.f4':
    'Motore di ricette non distruttivo compilato una sola volta in Go per pixel identici nel browser, nelle app native e nell’esportazione server a piena risoluzione.',
  'product.photos.f5':
    'Pila livelli completa: gruppi annidati, maschere di ritaglio, opacità, tutti i metodi di fusione, intervalli tonali, blocco, collegamento, tag colore, ricerca, isolamento, stati e 10 effetti di livello.',
  'product.photos.f6':
    'Inserisci un’altra foto della galleria come livello con la sua modifica: sposta, scala, inclina, ruota, rifletti, ripeti come motivo, usa come riempimento o mappa di spostamento.',
  'product.photos.f7':
    'Selezioni complete: riquadri, lazo libero/poligonale/magnetico, bacchetta magica, pennello selezione, selezione soggetto e oggetto sul dispositivo, per colore, luce, canale o livello, pennello rifinisci, salva ed esporta.',
  'product.photos.f8':
    'Maschere non distruttive: pennello, sfumature multipunto, luminosità, colore, canale, banda di frequenza, forma livello e maschere composte — spostabili, ruotabili e rifinibili.',
  'product.photos.f9':
    'Regolazioni luce e colore: esposizione, livelli, curve, HSL per colore, ricolora, miscelatore canali, colore selettivo, mappa sfumatura, divisione toni, punto grigio, correzione lente, mappa normali, preset e LUT 3D (import/export .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtri live: sfocature gaussiana, mediana, bilaterale, puntuale e profondità di campo, nitidezza, dettaglio e rumore, polvere e graffi, rimozione spettrale di trame, illuminazione, rilievo, mezzatinta, distorsione, Voronoi, sposta ed equazioni personalizzate.',
  'product.photos.f11':
    'Ritocco completo: riempimento in base al contenuto sul dispositivo, rimozione imperfezioni, toppa, clona e correggi (con scala, rotazione, riflessione o sorgente da un’altra foto), sfumino, scherma/brucia tonale, occhi rossi, livelli di ritocco e separazione delle frequenze.',
  'product.photos.f12':
    'Fluidifica a griglia: spingi, gonfia, restringi, vortice, turbolenza, clona, ricostruisci e congela aree con forza e profilo pennello personalizzati.',
  'product.photos.f13':
    'Livelli di pittura con 32 pennelli inclusi, pennello pixel, pennello miscela luce o pigmenti, sostituzione colore, secchiello, gomme sfondo e colore, pennello storia, simmetria, stabilizzatore e doppio colore.',
  'product.photos.f14':
    'Editor e categorie di pennelli personalizzati: crea pennelli da zero, da un’immagine o una selezione, importa/esporta pacchetti .abr e disegna con pressione, gomma e doppio tocco su Apple Pencil, S Pen e penne digitali.',
  'product.photos.f15':
    'Ridimensionamento immagine (7 algoritmi inclusi xBR ed EPX per pixel art, con DPI) e tela; ritaglio per misura, proporzione, selezione o fuori cornice con guide, mostra ritagliato e raddrizza per linea.',
  'product.photos.f16':
    'Livelli geometrici non distruttivi: deformazione a griglia Bézier, prospettiva a uno o due piani, perni di ancoraggio e proiezione live per modificare frontalmente superfici inclinate o foto a 360°.',
  'product.photos.f17':
    '25 forme vettoriali parametriche con misure modificabili, codici QR live, riempimenti e tratti pieni o sfumati, tratteggi, estremità, frecce, profili di pressione e blocchi di testo.',
  'product.photos.f18':
    'Strumento Penna e modifica nodi Bézier (acuti, morbidi, automatici), più forme composte non distruttive e operazioni booleane (aggiungi, sottrai, interseca, escludi, dividi e unisci).',
  'product.photos.f19':
    'Righelli (con scala reale), guide, colonne, margini, griglie classiche e isometriche, aggancio universale, misure di distanza/angolo/area, info puntatore, campionatori colore e scope live (istogramma, forma d’onda, parata, vettorscopio, densità spettrale).',
  'product.photos.f20':
    'Zoom, spostamento e rotazione fluidi con lente, navigatore, viste salvate, seconda vista, griglia pixel e tendina prima/dopo, più cronologia ad albero (salvabile con la foto) e istantanee.',
  'product.rooms.f1':
    'Canali pubblici e privati in categorie, messaggi diretti, gruppi e conversazioni tra organizzazioni tramite @utente globale.',
  'product.rooms.f2':
    'Messaggistica cifrata end-to-end sui dispositivi via Matrix, sbloccata automaticamente con Sytue ID, con recupero automatico chiavi e lettura offline durante la riconnessione.',
  'product.rooms.f3':
    'Thread, reazioni, citazioni, menzioni, messaggi fissati e salvati, risposte salvate, bozze, promemoria, selezione multipla e annulla eliminazione.',
  'product.rooms.f4':
    'Formattazione con barra «Aa» e scorciatoie: grassetto, corsivo, codice, citazioni, elenchi, link a #canali e URL.',
  'product.rooms.f5':
    'Allegati, immagini con visualizzatore zoom, GIF ed emoji personalizzati; condividi file da Drive o salva allegati cifrati direttamente in Drive.',
  'product.rooms.f6':
    'Messaggi vocali, invio programmato, priorità, conferma di lettura, «visto da» e messaggi lunghi comprimibili.',
  'product.rooms.f7': 'Comandi slash e schede: sondaggi e attività assegnabili.',
  'product.rooms.f8':
    'Videochiamate nel canale: fotocamera, schermo, mano alzata, chat, registrazione, premi per parlare, avviso microfono muto, scorciatoie e durata.',
  'product.rooms.f9':
    'Riunioni programmate, link d’invito e connessioni esterne (inclusi link Google Meet).',
  'product.rooms.f10': 'Bot, webhook e integrazioni con altri strumenti.',
  'product.rooms.f11':
    'Schede persona (stato, email, ora locale, messaggio, chiamata), presenza, stato personalizzato, notifiche per canale, anteprime nascoste e audio per dispositivo.',
  'product.rooms.f12':
    'Filtro canali non letti, vista Menzioni dedicata e salto diretto a qualsiasi data.',
  'product.rooms.f13': 'Ricerca nella cronologia e da tutta la suite.',
  'product.rooms.f14': 'Tempo reale su WebSocket, con riconnessione rapida senza perdere messaggi.',
  'product.rooms.f15':
    'Selettore rapido di canali con Ctrl+G, segna tutto come letto e scorciatoie da tastiera con «?».',
  'product.rooms.f16': 'App native complete per desktop e mobile con notifiche di sistema.',
  'product.cast.tagline':
    'I tuoi video e le tue dirette, on demand e in tempo reale, senza uscire dall’Europa.',
  'product.cast.standard':
    'Riproduzione HLS nel browser; ingestione RTMP da qualsiasi programma di trasmissione',
  'product.cast.p1':
    'Carica un video, scegli le qualità di transcodifica e convertilo in 8 formati.',
  'product.cast.p2':
    'Vai in diretta da software di trasmissione, browser o app — oppure registra e taglia offline.',
  'product.cast.p3':
    'Quattro livelli di visibilità: pubblico, non in elenco, organizzazione o persone specifiche.',
  'product.cast.p4': 'Capitoli, sottotitoli, note con minuto, chat in diretta e commenti moderati.',
  'product.cast.f1':
    'Carica video fino a 8 GiB con coda e avanzamento, scegli le qualità di transcodifica e la stima spazio conservando l’originale.',
  'product.cast.f2':
    'Scarica l’originale o converti i video in MP4, WebM, MOV, MKV, GIF, MP3, M4A o Opus.',
  'product.cast.f3':
    'Riproduzione adattiva che ricorda qualità, volume e velocità (0,5× a 2×), picture-in-picture, modalità cinema, timer spegnimento e sottotitoli personalizzati.',
  'product.cast.f4':
    'Capitoli sulla barra, timestamp cliccabili, avanzamento fotogramma per fotogramma, loop di un tratto, salva o copia un fotogramma e condividi da un minuto.',
  'product.cast.f5':
    'Diretta da software di trasmissione via RTMP, con chiave di stream personale rinnovabile in ogni momento.',
  'product.cast.f6':
    'Vai in diretta dal browser o dall’app con selettore fotocamera/microfono e indicatore livello, o registra offline e taglia prima di pubblicare.',
  'product.cast.f7':
    'Condivisione schermo su browser, desktop e Android supportati; le registrazioni delle dirette diventano automaticamente video on demand.',
  'product.cast.f8': 'Home pubblica e canale indicizzabile per organizzazione.',
  'product.cast.f9':
    'Link non in elenco, video solo per l’organizzazione o accesso per persone specifiche tramite @utente.',
  'product.cast.f10':
    'Chat dal vivo e commenti in thread con timestamp (ricercabili e ordinabili), moderati da chi pubblica e dall’amministrazione dell’organizzazione.',
  'product.cast.f11':
    'Libreria personale: continua a guardare, coda «Guarda più tardi», note private con timestamp, editor capitoli e gestione video in blocco.',
  'product.cast.f12':
    'Player incorporabile personalizzabile e oEmbed per video pubblici e non in elenco.',
  'product.cast.f13': 'Lo spazio conta nella tua quota di Sytue Drive; tutto nell’Unione europea.',
  'product.cast.f14':
    '«Carica su Cast» da Sytue Drive: una copia del video va su Cast e il file resta in Drive.',
  'product.pages.tagline':
    'Il sito web della tua azienda e il suo negozio, progettati in un editor visuale e pubblicati senza uscire dall’Europa.',
  'product.pages.standard':
    'HTML e CSS statici e accessibili, senza cookie di terze parti; esportazione in Astro',
  'product.pages.p1':
    'Un editor visuale con riquadri che si adattano da soli a desktop, tablet e smartphone.',
  'product.pages.p2': 'Oltre 140 modelli per settore, con testi reali e foto di pubblico dominio.',
  'product.pages.p3': 'Un negozio con catalogo, carrello e incassi sul conto della tua azienda.',
  'product.pages.p4':
    'Il tuo dominio con certificato automatico, oppure un indirizzo su sites.sytue.eu.',
  'product.pages.f1':
    'Editor visuale a riquadri con layout automatico, componenti riutilizzabili e sezioni già pronte.',
  'product.pages.f2':
    'Tre breakpoint (desktop, tablet e smartphone), ciascuno con le proprie regolazioni.',
  'product.pages.f3': 'Analisi delle visite senza cookie, nella dashboard del sito.',
  'product.pages.f4':
    'Siti multilingue con indirizzi per lingua, hreflang e traduzione assistita da Sytue AI.',
  'product.pages.f5':
    'Immagini dal tuo computer, da Sytue Drive o da Sytue Photos, con testo alternativo richiesto al momento dell’inserimento.',
  'product.pages.f6':
    'Negozio con varianti, scorte, IVA per prodotto e pagamento con Mollie, Adyen, Redsys o Stripe.',
  'product.pages.f7':
    'Ordini con fattura semplificata emessa da Sytue ERP e recesso dal sito stesso.',
  'product.pages.f8':
    'Moduli con consenso, una casella dei messaggi e notifiche alle persone della tua organizzazione.',
  'product.pages.f9':
    'Versioni con nome, anteprima dietro un link segreto e ripristino di qualsiasi pubblicazione precedente.',
  'product.pages.f10':
    'Esportazione del codice in Astro, React, Next.js e app native, e del catalogo in Shopify, WooCommerce e altre piattaforme.',
  'product.pages.f11':
    'Incorpora tabelle live in sola lettura direttamente da Sytue Dashboards con token revocabili.',
  'product.bases.tagline':
    'Dati esterni, tabelle collegate e report interattivi, con permessi e registro completo delle modifiche.',
  'product.bases.standard':
    'Connettori SQL, CSV e JSON aperti; schema e relazioni garantiti dal database stesso',
  'product.bases.p1':
    'Report interattivi su tela 16:9: grafici, schede, tabelle, matrici, filtri dati e filtro incrociato.',
  'product.bases.p2':
    'Alimenta tabelle da PostgreSQL, MySQL, MariaDB, SQL Server o API REST, con aggiornamento manuale o programmato.',
  'product.bases.p3':
    'Clienti, ordini o scorte in tabelle collegate con campi calcolati, viste, moduli e script utente.',
  'product.bases.p4':
    'Permessi per ruolo, cronologia completa delle modifiche ed esportazione aperta — i tuoi dati restano nell’UE.',
  'product.bases.f1':
    'Tabelle con campi tipizzati (testo, numero, data, casella, scelta singola/multipla, allegato, valutazione) e campi formula calcolati.',
  'product.bases.f2':
    'Relazioni tra tabelle: collega un ordine al suo cliente e il database non permette di spezzare il legame.',
  'product.bases.f3':
    'Report interattivi multipagina su tela 16:9 drag-and-drop: grafici a colonne, barre, linee, area, torta, anello e dispersione, schede KPI, tabelle, matrici, filtri dati e testo.',
  'product.bases.f4':
    'Aggregazioni lato server sull’intera tabella con filtro incrociato: clicca una barra o uno spicchio per filtrare il resto del report.',
  'product.bases.f5':
    'Fonti dati esterne: alimenta tabelle in sola lettura da PostgreSQL, MySQL, MariaDB, SQL Server o API REST, con anteprima e aggiornamento manuale o programmato.',
  'product.bases.f6':
    'Viste salvate a griglia, bacheca, galleria e grafico, con ordinamento multicolonna, filtri data relativi, gruppi comprimibili, colori riga e totali di colonna.',
  'product.bases.f7':
    'Moduli pubblici con campi obbligatori per raccogliere record e script utente isolati per automatizzare il lavoro sulle tabelle.',
  'product.bases.f8':
    'Griglia modificabile da tastiera con azioni in blocco su più righe, copia/riempimento intervalli, annulla e ripeti e commenti per record con risposte.',
  'product.bases.f9':
    'Connessioni in sola lettura con token revocabili per interrogare tabelle e viste direttamente da Sytue Calcus e Sytue Webs.',
  'product.bases.f10':
    'Permessi per base e per tabella: proprietario, editor, commentatore e lettore.',
  'product.bases.f11':
    'Modelli di base, duplicazione tabelle, importazione o aggiunta CSV con associazione colonne ed esportazione in CSV o JSON.',
  'product.bases.f12':
    'Registro di audit di ogni modifica: chi, quale record e campo, prima e dopo.',
  'product.cloud.f12': 'Utilizzo, costi e fatturazione europea nella stessa console.',
  'product.cloud.f11': 'Persone, token API e audit esportabile.',
  'product.cloud.f10': 'Analisi web rispettosa della privacy, senza cookie.',
  'product.cloud.f9': 'Attività pianificate e modelli di progetto.',
  'product.cloud.f8': 'Terminale nel container; riavvia o metti in pausa il servizio.',
  'product.cloud.f7': 'Log in diretta, metriche e monitoraggio con avvisi.',
  'product.cloud.f6': 'Variabili d’ambiente e segreti per ambiente.',
  'product.cloud.f5': 'Domini personalizzati con TLS automatico; redirect e intestazioni.',
  'product.cloud.f4': 'Archiviazione S3 e funzioni gestite.',
  'product.cloud.f3': 'Database Postgres con API REST automatica ed editor SQL.',
  'product.cloud.f2': 'Anteprima per ogni PR e ritorno a qualsiasi deploy in un clic.',
  'product.cloud.f1':
    'Progetti dal tuo repository (GitHub, GitLab o Git proprio) con deploy a ogni push.',
  'product.console.f1':
    'Un pannello con lo stato dell’organizzazione e ciò che merita uno sguardo oggi.',
  'product.console.f2':
    'Account: creazione, sospensione, reimpostazione di password e MFA, sessioni, alias e casella.',
  'product.console.f3': 'Gruppi statici e dinamici per regole; ruoli con permessi.',
  'product.console.f4': 'Accesso privilegiato (PIM): attivazione temporanea con approvazione.',
  'product.console.f5': 'SSO con provider SAML o OIDC, con test di connessione; provisioning SCIM.',
  'product.console.f6': 'Regole di accesso condizionale e inventario dei dispositivi fidati.',
  'product.console.f7':
    'Integrazioni: client OIDC, SAML e connessioni con terzi; sostituzione dei prodotti.',
  'product.console.f8': 'Porta i contenuti: migrazione da altri provider.',
  'product.console.f9':
    'Editor di documenti, canali Rooms, regole Rooms tra organizzazioni e politiche per richieste di firma esterne.',
  'product.console.f10':
    'Governance: conservazioni legali, etichette di riservatezza, registri GDPR e DSR, moderazione contenuti e politica password.',
  'product.console.f11': 'Gestione accessi per modulo di Sytue ERP in tutta la tua organizzazione.',
  'product.console.f12':
    'Registro di audit con esportazione CSV e inoltro al tuo SIEM; log di servizio.',
  'product.console.f13':
    'Dominio e marchio propri: logo dell’organizzazione, colore d’accento e dominio di posta.',
  'product.console.f14':
    'Revisione degli accessi effettivi, flussi di offboarding e strumenti per account in blocco.',
  'product.id.f1':
    'Accesso unico (OpenID Connect e OAuth 2.0 con PKCE) per la suite e le tue applicazioni.',
  'product.id.f2':
    'L’accesso sblocca la cassaforte cifrata post-quantistica in Drive, Mail, Photos, Notepads e Rooms — la tua chiave non lascia mai il dispositivo in chiaro.',
  'product.id.f3': 'Passkey (WebAuthn) e MFA via TOTP con codici di recupero.',
  'product.id.f4':
    'Accedi con email, @utente globale o cellulare verificato e cambia indirizzo personale mantenendo il vecchio riservato come alias.',
  'product.id.f5': 'Password per app per IMAP e client che non parlano OIDC.',
  'product.id.f6': 'Sessioni e dispositivi: revocane uno o tutti gli altri.',
  'product.id.f7': 'Federazione SAML con il tuo IdP, e Sytue come IdP SAML per altre applicazioni.',
  'product.id.f8': 'Provisioning SCIM dalla tua directory.',
  'product.id.f9': 'Inviti, verifica email e SMS e recupero password.',
  'product.id.f10': 'Profilo per iPhone e Mac (.mobileconfig) in un tocco.',
  'product.id.f11': 'Politiche password e regole di accesso stabilite dall’organizzazione.',
  'product.id.f12':
    'Esportazione autonoma dati GDPR, eliminazione account con 30 giorni per annullare, registrazione dinamica client (DCR) e discovery standard.',
  'product.erp.f1':
    'Ventiquattro moduli e trentasei modelli in un solo servizio e un solo database.',
  'product.erp.f2':
    'Il catalogo dei modelli è dato: ogni modulo dichiara campi, stati e colonne dell’elenco.',
  'product.erp.f3':
    'Un modulo nuovo è un file JSON — senza DDL, senza migrazione e senza bloccare una tabella.',
  'product.erp.f4':
    'Una sola API per tutti i trentasei modelli e un’unica interfaccia con viste salvate, bacheche Kanban, vista calendario e colonne personalizzate.',
  'product.erp.f5':
    'Contabilità in partita doppia con importi in centesimi interi; nemmeno un numero in virgola mobile.',
  'product.erp.f6':
    'Il pareggio lo verifica il database al commit della transazione, non il codice applicativo.',
  'product.erp.f7':
    'Le registrazioni chiuse sono immutabili: non si modificano, non si eliminano né accettano nuove righe, con chiusura del periodo contabile.',
  'product.erp.f8':
    'Un documento, una scrittura: un nuovo tentativo o due schede non possono duplicare un ricavo.',
  'product.erp.f9':
    'Fatturazione spagnola ed europea: concatenamento inalterabile VERI*FACTU, fatture elettroniche Facturae e UBL, note di credito, PDF e invio via email.',
  'product.erp.f10':
    'Crediti, debiti e report: scadenzario per fascia, solleciti in blocco, previsione di cassa, importazione bancaria Norma 43, libro mastro, bilancio di verifica, conto economico e stato patrimoniale.',
  'product.erp.f11':
    'Punto vendita (POS) integrato: catalogo, carrello, lettore codici a barre, incasso contanti e carta, vendite sospese e chiusura di cassa con conteggio.',
  'product.erp.f12':
    'Permessi per modulo e azione, flussi di approvazione, connettori esterni (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards e Sytue AI opzionale con conferma.',
  'product.erp.f13':
    'Le etichette condivise sono in tutte le 26 lingue, e un campo non tradotto impedisce l’avvio del servizio.',
  'product.erp.f14':
    'Elenchi su indice: la prima pagina di ventimila righe viene servita in meno di un millisecondo.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Download — Sytue One per desktop e mobile',
  'meta.downloads.description':
    'App native di Sytue One per macOS, Windows, Linux, iOS e Android. Tutta la suite sul tuo dispositivo, con le integrazioni di ciascun sistema.',
  'downloads.overline': 'App',
  'downloads.h1': 'Sytue One sul tuo dispositivo',
  'downloads.intro':
    'Vere applicazioni desktop e mobile: si installano, funzionano al 100 % offline senza account (collegarsi a Sytue è opzionale, con caricamento guidato dei dati locali), notificano tramite il sistema e aprono file direttamente dal tuo computer.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'Applicazioni native disegnate direttamente dalla scheda grafica — senza browser integrato, avvio rapido, aggiornamenti automatici firmati, widget interattivi di sistema e pieno uso offline.',
  'downloads.apps.title': 'Solo quello che serve',
  'downloads.apps.body':
    'Sytue One porta l’intera giornata di lavoro. Se vuoi solo il disco, Sytue Drive si installa per conto suo.',
  'downloads.includes': 'Include:',
  'downloads.mobile.title': 'Mobile',
  'downloads.mobile.body':
    'App native iOS e Android con modalità offline, widget interattivi sulla schermata Home, notifiche di sistema, supporto Apple Pencil e S Pen e layout adattivi per tablet e pieghevoli.',
  'downloads.selfhost.title': 'La tua organizzazione è su un dominio proprio?',
  'downloads.selfhost.body':
    'Le applicazioni native si collegano a sytue.eu. Se la tua organizzazione ha un’installazione propria, accedi dal browser sul suo dominio: la suite funziona allo stesso modo sul web.',
  'downloads.yourSystem': 'Il tuo sistema',
  'downloads.signInToGet': 'Accedi per scaricare',
  'downloads.direct': 'Scarica {format}',
  'downloads.checksums': 'Verifica checksum SHA-256',
  'downloads.store': 'Vedi su {format}',
  'downloads.soon': 'Presto su {format}',
  'downloads.browser.text':
    'Preferisci il browser? Tutta la suite funziona allo stesso modo sul web, senza installare nulla:',
  'downloads.browser.link': 'apri Sytue One',
  'platform.macos.req': 'macOS 11 o successivo · Apple Silicon e Intel',
  'platform.windows.req': 'Windows 10 o successivo · 64 bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bit',
  'platform.ios.req': 'iOS 14 o successivo',
  'platform.android.req': 'Android 6.0 o successivo',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Ogni app della suite è un servizio nostro, costruito su protocolli aperti e pubblicati.',
  'footer.products': 'Prodotti',
  'footer.resources': 'Risorse',
  'footer.legal': 'Note legali',
  'footer.suite': 'La suite',
  'footer.downloads': 'Scarica le app',
  'footer.sales': 'Parla con il commerciale',
  'footer.privacy': 'Privacy e GDPR',
  'footer.accessibility': 'Accessibilità',
  'footer.openSource': 'Open source',
  'footer.legalNotice': 'Note legali',
  'footer.terms': 'Termini',
  'footer.copyright':
    '© {year} Sytue · Dati ospitati nell’UE (Scaleway fr-par / nl-ams · on-premise Madrid).',
  'footer.privacyNotice':
    'Non vendiamo i tuoi dati né li cediamo a terzi. Non li usiamo per profilarti, per pubblicità, né per addestrare o migliorare i nostri servizi o quelli di altri. Sono cifrati in transito e a riposo, e lasciano la nostra infrastruttura europea solo per lo stretto necessario alla fatturazione, per avvisarti con l’app chiusa (il servizio di push vede solo il tuo dispositivo e l’ora, mai il contenuto) e nelle integrazioni che attivi tu, in cui il terzo ti chiederà l’approvazione sui dati che userà.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Pagina non trovata — Sytue One',
  'notFound.overline': 'Errore 404',
  'notFound.title': 'Non abbiamo trovato questa pagina',
  'notFound.body': 'Forse il link è cambiato. Torna alla home o esplora la suite.',
  'notFound.home': 'Torna alla home',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Note legali — Sytue One',
  'meta.legal.description':
    'Dati identificativi del titolare di www.sytue.eu e del servizio Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Note legali',
  'aviso.intro':
    'In conformità all’articolo 10 della legge spagnola 34/2002, dell’11 luglio, sui servizi della società dell’informazione e il commercio elettronico (LSSI), questi sono i dati identificativi del titolare di questo sito e del servizio Sytue One.',
  'aviso.review.body':
    'I dati di registro di questa nota sono verificati nel Registro delle imprese. Il resto del testo è in revisione legale e la sua formulazione può cambiare senza che cambi ciò che descrive.',
  'aviso.owner.title': 'Titolare',
  'aviso.owner.name': 'Denominazione sociale',
  'aviso.owner.form': 'Forma giuridica',
  'aviso.owner.formValue': 'Società a responsabilità limitata unipersonale di diritto spagnolo',
  'aviso.owner.nif': 'Codice fiscale (NIF)',
  'aviso.owner.address': 'Sede legale',
  'aviso.owner.registry': 'Iscrizione al registro',
  'aviso.owner.registryValue':
    'Registro delle imprese di Madrid (Registro Mercantil de Madrid), sezione 8, foglio M-887153, iscrizione 1',
  'aviso.owner.email': 'E-mail',
  'aviso.owner.web': 'Sito web',
  'aviso.scope.title': 'Oggetto',
  'aviso.scope.body':
    'Questo sito presenta la suite Sytue One e dà accesso alle sue applicazioni. L’uso del servizio è regolato dai Termini del servizio e il trattamento dei dati personali dall’Informativa sulla privacy, entrambi linkati a piè di pagina.',
  'aviso.ip.title': 'Proprietà intellettuale e industriale',
  'aviso.ip.body':
    'I contenuti di questo sito (testi, design, codice, marchi e loghi Sytue e Sytue One) appartengono a Sytue Projects, S.L. o sono usati su licenza. I nomi di prodotti di terzi citati come riferimento di compatibilità sono marchi dei rispettivi titolari.',
  'aviso.liability.title': 'Responsabilità',
  'aviso.liability.body':
    'Sytue Projects, S.L. si impegna a mantenere questo sito disponibile e aggiornato, senza garantire l’assenza di interruzioni o errori. Non risponde dei contenuti dei siti di terzi a cui rimanda.',
  'aviso.law.title': 'Legge applicabile',
  'aviso.law.body':
    'Questa nota è regolata dalla legge spagnola. Se sei un consumatore, conservi i diritti e il foro che ti riconosce la normativa del tuo paese di residenza nell’Unione europea.',
  'aviso.updated': 'Ultimo aggiornamento: settembre 2026.',
  'meta.accessibility.title': 'Dichiarazione di accessibilità — Sytue One',
  'meta.accessibility.description':
    'Quanto sono accessibili la suite Sytue One e questo sito, cosa misuriamo, cosa manca ancora e come segnalarcelo.',
  'a11y.title': 'Dichiarazione di accessibilità',
  'a11y.intro':
    'Sytue vuole che ogni persona possa usare Sytue One e questo sito, con qualunque tecnologia assistiva le serva. Questa dichiarazione riguarda www.sytue.eu e le applicazioni web della suite.',
  'a11y.standard.title': 'Standard di riferimento',
  'a11y.standard.body':
    'Progettiamo e sviluppiamo secondo le WCAG 2.1 livello AA, il livello a cui rimandano la norma europea EN 301 549 e l’Atto europeo sull’accessibilità (direttiva (UE) 2019/882).',
  'a11y.status.title': 'Stato di conformità',
  'a11y.status.body':
    'Parzialmente conforme: la maggior parte della suite rispetta lo standard, e le parti elencate più sotto non lo rispettano ancora del tutto. Non abbiamo ancora commissionato un audit indipendente.',
  'a11y.measures.title': 'Cosa facciamo per arrivarci',
  'a11y.measures.design':
    'Un solo sistema di design per tutta la suite: colori del testo con contrasto verificato, anello di focus visibile su ogni controllo e uso da tastiera di menu, finestre di dialogo ed elenchi.',
  'a11y.measures.ci':
    'Verifiche automatiche di accessibilità (Lighthouse) nella catena di integrazione a ogni modifica del sito pubblico.',
  'a11y.measures.system':
    'L’interfaccia segue le impostazioni del tuo sistema: tema scuro o chiaro, animazioni ridotte e dimensione del testo, senza dimensioni fisse in pixel nei campi dei moduli.',
  'a11y.measures.text':
    'Ogni immagine, icona e stato vuoto ha un’alternativa testuale, e ogni pagina dichiara la propria lingua perché gli screen reader la pronuncino correttamente.',
  'a11y.limits.title': 'Limiti noti',
  'a11y.limits.body':
    'La griglia del foglio di calcolo, la tela delle presentazioni e l’annotazione dei PDF sono editor complessi su cui c’è ancora lavoro da fare perché siano pienamente usabili con tastiera e screen reader. I documenti e i file caricati dalle persone vengono mostrati così come sono, senza correzioni da parte nostra.',
  'a11y.feedback.title': 'Dicci cosa non funziona',
  'a11y.feedback.body':
    'Se qualcosa nella suite o in questo sito ti risulta difficile o impossibile da usare, scrivici: lo esaminiamo e ti rispondiamo.',
  'a11y.enforcement.title': 'Se non sei soddisfatto',
  'a11y.enforcement.body':
    'Se hai segnalato una barriera e la nostra risposta non ti soddisfa, puoi rivolgerti all’autorità competente per l’accessibilità del tuo paese ai sensi dell’Atto europeo sull’accessibilità.',
  'a11y.updated':
    'Questa dichiarazione è stata redatta nel settembre 2026 e viene rivista quando la suite cambia in modo sostanziale.',
  'meta.openSource.title': 'Open source — Sytue One',
  'meta.openSource.description':
    'Sytue costruisce quasi tutto da zero, ma non reinventa ciò che già funziona bene. I progetti open source su cui si basa la suite.',
  'oss.title': 'Open source',
  'oss.intro':
    'Sytue costruisce quasi tutto da zero: la posta, gli editor, il calendario. Ma non reinventa ciò che già funziona bene. Questi sono i progetti open source su cui si basano alcune parti della suite.',
  'oss.livekit.body':
    "L'audio e il video in tempo reale delle chiamate di Sytue Rooms funzionano su LiveKit.",
  'oss.postgres.body':
    'Ogni servizio della suite salva i propri dati in PostgreSQL, un database per organizzazione.',
  'meta.privacy.title': 'Privacy e GDPR — Sytue One',
  'meta.privacy.description':
    'Come Sytue One tratta i dati personali: titolare, dati, basi giuridiche, conservazione, responsabili, sicurezza, trasferimenti internazionali e i tuoi diritti GDPR.',
  'legal.overline': 'Note legali',
  'legal.updated': 'Ultimo aggiornamento: luglio 2026.',
  'legal.review.title': 'In revisione legale.',
  'privacy.title': 'Privacy e GDPR',
  'privacy.review.body':
    'Questa informativa descrive con esattezza come trattiamo i dati oggi. I termini di conservazione specifici saranno completati nella versione finale, rivista dal nostro team legale.',
  'privacy.controller.title': 'Titolare del trattamento',
  'privacy.controller.body':
    'Sytue Projects, S.L. (codice fiscale spagnolo B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spagna; iscritta al Registro delle imprese di Madrid, sezione 8, foglio M-887153), in qualità di fornitore della suite Sytue One, è il titolare del trattamento dei dati degli account e delle organizzazioni del servizio. Contatto in materia di protezione dei dati:',
  'privacy.data.title': 'Quali dati trattiamo',
  'privacy.data.account.label': 'Dati dell’account:',
  'privacy.data.account.body':
    'nome, indirizzo email e organizzazione, gestiti con Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Contenuti della tua organizzazione:',
  'privacy.data.content.body':
    'posta, file, documenti, calendario e messaggi che la tua organizzazione ospita nella suite. Quei contenuti appartengono alla tua organizzazione.',
  'privacy.data.technical.label': 'Dati tecnici di esercizio:',
  'privacy.data.technical.body':
    'registri di accesso e dati di connessione necessari alla sicurezza, alla prevenzione degli abusi e al funzionamento del servizio.',
  'privacy.data.note':
    'Non vendiamo i dati né li usiamo per la pubblicità. L’infrastruttura e l’archiviazione gestite da Sytue si trovano nell’Unione europea (Scaleway, regioni fr-par e nl-ams, e una zona on-premise a Madrid), con crittografia in transito (TLS 1.3) e a riposo. Le connessioni ai servizi esterni inviano i dati che autorizzi al loro fornitore, secondo la sua ubicazione e le sue condizioni.',
  'privacy.basis.title': 'Base giuridica',
  'privacy.basis.body':
    'I trattamenti si fondano sulle basi dell’articolo 6 del GDPR: l’esecuzione del contratto di servizio con la tua organizzazione, il legittimo interesse alla sicurezza e alla prevenzione degli abusi, l’adempimento di obblighi di legge e, quando espressamente richiesto, il tuo consenso. Il dettaglio base per base, trattamento per trattamento, farà parte del testo definitivo.',
  'privacy.retention.title': 'Conservazione',
  'privacy.retention.body':
    'Conserviamo i dati dell’account e i contenuti finché la tua organizzazione mantiene attivo il servizio. Alla chiusura di un account o di un’organizzazione, i dati vengono cancellati o anonimizzati entro un termine ragionevole, salvo quanto dobbiamo conservare per obbligo di legge (ad esempio la fatturazione). I registri tecnici di esercizio vengono ripuliti periodicamente. I termini specifici per categoria sono indicati nella versione finale. Le segnalazioni di contenuti sono conservate finché restano aperte e cancellate dodici mesi dopo essere state risolte.',
  'privacy.processors.title': 'Responsabili e sub-responsabili',
  'privacy.processors.body':
    'Il nostro fornitore di infrastruttura è Scaleway (regioni fr-par e nl-ams), che agisce come responsabile del trattamento e opera esclusivamente nell’Unione europea; gestiamo inoltre una zona on-premise a Madrid (Spagna), in locali propri. Per l’incasso degli abbonamenti ci avvaliamo di Mollie B.V. (Paesi Bassi), che tratta solo i dati necessari al pagamento. Per inviare l’SMS con il codice che verifica il numero di cellulare alla creazione di un account ci avvaliamo di Sweego (Mindbaz SAS, Francia), che riceve solo quel numero e il codice. Non ricorriamo a sub-responsabili fuori dallo SEE. L’elenco dei responsabili sarà pubblicato e tenuto aggiornato, con preavviso di ogni nuovo inserimento.',
  'privacy.security.title': 'Sicurezza',
  'privacy.security.body':
    'Applichiamo misure tecniche e organizzative conformi al GDPR: cifratura in transito (TLS 1.3) e a riposo, isolamento tra organizzazioni (multi-tenant con sicurezza a livello di riga), autenticazione forte (MFA/WebAuthn), registrazione degli accessi e principio del minimo privilegio. Nessun sistema è infallibile: se si verificasse una violazione che ti riguarda, te lo notificheremo nei termini previsti dal Regolamento.',
  'privacy.cookies.title': 'Cookie',
  'privacy.cookies.body':
    'Usiamo solo cookie tecnici necessari all’accesso unico e alla sicurezza della sessione. Non usiamo cookie pubblicitari né di tracciamento di terze parti: per questo non ti mostriamo alcun banner di consenso al tracciamento.',
  'privacy.transfers.title': 'Trasferimenti internazionali',
  'privacy.transfers.body':
    'Il trattamento e l’hosting gestiti da Sytue avvengono in regioni dell’Unione europea. Le connessioni esterne attivate dall’utente inviano i dati autorizzati al loro fornitore; la loro ubicazione dipende dal fornitore e dalla sua configurazione. Anche le notifiche inviate con l’app o il browser chiusi possono utilizzare servizi esterni. Il servizio di push del tuo dispositivo (Google, Mozilla o Apple, a seconda del browser o del telefono) vede un identificatore anonimo del dispositivo e l’ora di ogni notifica; mai il contenuto, che viaggia cifrato end-to-end e su iOS parte addirittura vuoto. Puoi disattivare le notifiche, e allora non esce nemmeno quello.',
  'privacy.rights.title': 'I tuoi diritti',
  'privacy.rights.body1':
    'Il GDPR ti riconosce i diritti di accesso, rettifica, cancellazione, opposizione, limitazione del trattamento e portabilità. Puoi esercitarli scrivendo a',
  'privacy.rights.body2':
    '; rispondiamo nei termini previsti dal Regolamento. Hai inoltre il diritto di proporre reclamo alla',
  'privacy.rights.authority': 'tua autorità di controllo',
  'privacy.dpo.title': 'Responsabile della protezione dei dati (DPO)',
  'privacy.dpo.body':
    'Per qualsiasi domanda sulla protezione dei dati o per contattare il nostro responsabile della protezione dei dati:',
  'privacy.minors.title': 'Minori',
  'privacy.minors.body':
    'Sytue One è un servizio per organizzazioni e per le persone che ci lavorano; non è rivolto a minori e non raccogliamo consapevolmente dati di minori.',
  'privacy.changes.title': 'Modifiche a questa informativa',
  'privacy.changes.body':
    'Se aggiorniamo questa informativa cambieremo la data di «ultimo aggiornamento» e, quando le modifiche saranno rilevanti, te lo comunicheremo attraverso i canali del servizio prima che abbiano effetto.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Termini del servizio — Sytue One',
  'meta.terms.description':
    'Termini del servizio di Sytue One: fornitore, oggetto, account e organizzazioni, uso accettabile, disponibilità, i tuoi dati, proprietà intellettuale e legge applicabile.',
  'terms.title': 'Termini del servizio',
  'terms.review.body':
    'Questi termini descrivono con esattezza il servizio e il suo uso. Le clausole contrattuali specifiche (livello di servizio, responsabilità e foro competente) saranno completate nella versione finale, rivista dal nostro team legale.',
  'terms.provider.title': 'Chi eroga il servizio',
  'terms.provider.body':
    'Sytue One è erogato da Sytue Projects, S.L. (codice fiscale spagnolo B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spagna; iscritta al Registro delle imprese di Madrid, sezione 8, foglio M-887153) da un’infrastruttura situata esclusivamente nell’Unione europea (Scaleway, regioni fr-par e nl-ams, e una zona on-premise a Madrid), ed è regolato dal diritto dell’UE.',
  'terms.scope.title': 'Oggetto del servizio',
  'terms.scope.body':
    'Sytue One è una suite di produttività per organizzazioni: identità (Sytue ID), posta, file, documenti, calendario, contatti e messaggistica con videochiamate. Il servizio si sottoscrive per organizzazione.',
  'terms.accounts.title': 'Account e organizzazioni',
  'terms.accounts.body':
    'Ogni organizzazione amministra i propri account, gruppi e permessi tramite Sytue ID (SSO + MFA). L’amministrazione dell’organizzazione è responsabile delle attivazioni, delle disattivazioni e dell’uso che si fa del servizio con quegli account.',
  'terms.use.title': 'Uso accettabile',
  'terms.use.body':
    'Ti impegni a usare il servizio nel rispetto della legge e a non impiegarlo per attività illecite, invio di spam, distribuzione di malware, violazione di diritti altrui o qualsiasi uso che comprometta la sicurezza o la disponibilità del servizio per altre organizzazioni.',
  'terms.availability.title': 'Disponibilità e assistenza',
  'terms.availability.body1':
    'Lavoriamo per offrire un’alta disponibilità ed eseguiamo manutenzioni e migliorie in modo continuo. Gli impegni specifici sul livello di servizio (SLA), se si applicano al tuo piano, sono fissati nel contratto di servizio. L’assistenza è erogata tramite',
  'terms.data.title': 'I tuoi dati',
  'terms.data.body1':
    'I contenuti che la tua organizzazione ospita nella suite appartengono alla tua organizzazione. Sono costruiti su standard aperti (OIDC, JMAP, CalDAV, CardDAV, WebDAV), così i tuoi dati restano sempre portabili e puoi portarteli via. Il trattamento dei dati personali è descritto nella pagina',
  'terms.ip.title': 'Proprietà intellettuale',
  'terms.ip.body':
    'Il software di Sytue One è opera originale di Sytue ed è protetto dai relativi diritti di proprietà intellettuale. Conservi la titolarità dei contenuti che la tua organizzazione ospita nella suite; noi li trattiamo solo per erogarti il servizio.',
  'terms.liability.title': 'Responsabilità',
  'terms.liability.body':
    'Mettiamo il massimo impegno in un servizio affidabile e sicuro. Le garanzie e le limitazioni di responsabilità applicabili sono fissate nel contratto di servizio; nulla in questi termini esclude responsabilità che la legge non consente di escludere.',
  'terms.contact.title': 'Sottoscrizione e contatti',
  'terms.contact.body1':
    'Per condizioni di sottoscrizione, prezzi per organizzazione o qualsiasi domanda sul servizio, scrivici a',
  'terms.changes.title': 'Modifiche',
  'terms.changes.body':
    'Possiamo aggiornare questi termini per riflettere cambiamenti nel servizio o nella normativa. Quando le modifiche saranno rilevanti te lo comunicheremo attraverso i canali del servizio prima che abbiano effetto, aggiornando la data di «ultimo aggiornamento».',
  'terms.law.title': 'Legge applicabile',
  'terms.law.body':
    'Il servizio è regolato dal diritto dell’Unione europea e dalla normativa del Paese del fornitore. Il foro competente per la risoluzione delle controversie sarà indicato nel testo definitivo. Indipendentemente da ciò, conservi il diritto di proporre reclamo alla tua autorità di controllo in materia di protezione dei dati.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: la suite di produttività sovrana europea. Identità, posta, file, documenti, calendario, chat, videochiamate e una PaaS, al 100 % nell’UE.',
  'seo.org.slogan': 'La tua produttività, sovrana ed europea.',
  'seo.website.alternateName': 'Sytue One — Office europeo',
  'seo.office.appName': 'Sytue One — Office europeo',
  'seo.software.description':
    'Suite di produttività sovrana europea: posta (JMAP), file (WebDAV), documenti collaborativi, calendario (CalDAV), contatti (CardDAV), chat, videochiamate e PaaS. SSO con Sytue ID.',
  'seo.software.keywords':
    'office europeo, suite da ufficio europea, videoscrittura, fogli di calcolo, presentazioni, editor PDF, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Accesso unico (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Posta, file, documenti, calendario, contatti, chat e videochiamate',
  'seo.software.f3': 'Piattaforma di deploy e dati gestiti',
  'seo.software.f4': 'Dati al 100 % nell’UE (Scaleway)',
  'seo.offer.description': 'Prova gratuita, senza carta di credito.',
  'seo.downloads.description':
    'App native della suite Sytue One per desktop (macOS, Windows, Linux) e mobile (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, per una persona',
  'home.pricing.personal.freeBody':
    'Posta, file, foto, documenti, calendario, contatti, note e stanze. Senza carta e senza limiti di tempo.',
  'home.pricing.personal.note':
    'La tua organizzazione è la tua email: niente amministrazione dell’organizzazione, ERP né Dashboards, e sì a tutto il resto, incluso Sytue Admin per integrazioni e migrazioni.',
  'home.pricing.personal.cta': 'Crea un account gratis',
  'grid.orgOnly': 'Solo per organizzazioni',
  'grid.enDesarrollo': 'In sviluppo',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per utente',
  'home.pricing.paidBody':
    'Per le organizzazioni e anche per una persona sola. Tutta la suite, con Sytue ERP, Sytue Dashboards e Sytue Admin per gestire la tua organizzazione.',
  'home.pricing.thirdParty':
    'Tutti i piani permettono di collegare il tuo storage: Google Drive, Microsoft OneDrive, un bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), un server WebDAV come Nextcloud o Internxt, o il tuo NAS nella tua sede —senza aprire porte, tramite un tunnel Sytue—. I backup e il ripristino dei dati salvati in uno storage collegato sono responsabilità del cliente (lei), e Sytue® è sollevata da ogni responsabilità per la perdita di dati negli storage collegati a Sytue®.',
  'home.pricing.soon': 'Presto',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per utente',
  'home.pricing.enterprise.support': 'Con Supporto Premium.',
  'home.pricing.education': 'Istituzioni educative: 50 % di sconto su Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Office europeo',
  'home.office.title': 'L’office europeo, scritto da zero',
  'home.office.body':
    'Docus, Calcus, Diapos e CertiPDF usano il motore da ufficio proprietario di Sytue — senza motori di terze parti — con supporto nativo per DOCX, XLSX, PPTX, ODF e PDF, nel browser e nelle app desktop native.',
  'home.office.cta': 'Scopri l’office europeo di Sytue',
  'productPage.officeSuite.title': 'Parte dell’office europeo di Sytue',
  'productPage.officeSuite.body':
    'Documenti, fogli di calcolo, presentazioni e PDF condividono lo stesso motore europeo, lo spazio su Drive e la modifica condivisa in tempo reale.',
  'productPage.officeSuite.link': 'Vedi tutto l’office europeo',
  'meta.office.title': 'Office europeo — Sytue One: suite da ufficio 100 % UE',
  'meta.office.description':
    'Sytue One è l’office europeo 100 % nell’UE: documenti, fogli di calcolo, presentazioni, PDF, posta e Drive. Compatibile con Word, Excel, PowerPoint e ODF.',
  'office.overline': 'Office europeo',
  'office.h1': 'L’office europeo sviluppato da zero nell’UE',
  'office.intro':
    'Documenti, fogli di calcolo, presentazioni e PDF in un unico office europeo sovrano, integrato con posta, file cloud, calendario e videochiamate. Apri e salva file Word, Excel, PowerPoint e OpenDocument dal browser o con le app native desktop e mobili.',
  'office.note':
    'Piano personale gratuito (5 GB, senza carta). Motore proprio. Infrastruttura 100 % UE.',
  'office.apps.title': 'Quattro editor da ufficio e l’intera suite connessa',
  'office.apps.subtitle':
    'Ogni editor è scritto da zero da Sytue e salva automaticamente nel tuo Drive europeo, con cronologia delle versioni e modifica in tempo reale.',
  'office.apps.docs.summary':
    'Videoscrittura con stili, tabelle, riferimenti, stampa unione, revisioni ed esportazione in DOCX, ODT e PDF.',
  'office.apps.sheets.summary':
    'Fogli di calcolo con formule, tabelle pivot, grafici, Risolutore, macro e piena compatibilità con XLSX, ODS e PDF.',
  'office.apps.slides.summary':
    'Presentazioni con temi della tua organizzazione, SmartArt, vista relatore ed esportazione in PPTX, ODP e PDF.',
  'office.apps.pdf.summary':
    'Visualizzatore ed editor PDF nativo: annotazioni, moduli, firme, oscuramento definitivo e gestione pagine.',
  'office.connected.title': 'Il resto dell’ufficio, già integrato',
  'office.compat.title': 'Formati aperti e reale compatibilità d’ufficio',
  'office.compat.subtitle':
    'Lavora senza intoppi con file Microsoft Office e OpenDocument senza rinunciare alla sovranità europea né agli standard aperti.',
  'office.compat.colApp': 'Applicazione',
  'office.compat.colRole': 'Funzione d’ufficio',
  'office.compat.colFormats': 'Formati e standard compatibili',
  'office.compat.docsRole': 'Documenti di testo',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Fogli di calcolo',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentazioni',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Documenti PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), moduli, annotazioni, firme, oscuramento',
  'office.compat.suiteRole': 'Posta, file, calendario e contatti',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migrazione da Microsoft 365 e Google Workspace',
  'office.pillars.title': 'Perché scegliere Sytue come office europeo',
  'office.pillars.engine.title': 'Motore da ufficio europeo proprietario',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos e CertiPDF sono software originale scritto da zero nell’UE da Sytue Projects, S.L., non un involucro né un fork di motori di terze parti.',
  'office.pillars.eu.title': 'Ospitato al 100 % nell’Unione europea',
  'office.pillars.eu.body':
    'Tutti i dati restano nelle regioni europee di Scaleway (Parigi e Amsterdam) e nella nostra zona on-premise a Madrid, secondo il GDPR, senza sub-responsabili fuori dal SEE né profili pubblicitari.',
  'office.pillars.native.title': 'Web e vere app native',
  'office.pillars.native.body':
    'Lavora da qualsiasi browser o installa le app desktop native per Windows, macOS, Ubuntu e Linux e mobili per iOS e Android: avvio rapido senza browser incorporato.',
  'office.pillars.migration.title': 'Migrazione assistita e spazio tuo',
  'office.pillars.migration.body':
    'Porta posta, file, calendari e contatti da Microsoft 365 o Google Workspace, oppure collega Google Drive, Microsoft OneDrive, Nextcloud, un bucket S3 o il tuo NAS locale.',
  'office.faq.title': 'Domande frequenti sull’office europeo di Sytue',
  'office.faq.q1': 'Che cosa include l’office europeo di Sytue One?',
  'office.faq.a1':
    'Sytue One riunisce quattro editor scritti da zero — Sytue Docus (documenti), Sytue Calcus (fogli di calcolo), Sytue Diapos (presentazioni) e Sytue CertiPDF (PDF) — insieme a Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (chat e videochiamate) e Sytue ID con un solo accesso.',
  'office.faq.q2': 'È compatibile con Microsoft Office (Word, Excel, PowerPoint) e OpenDocument?',
  'office.faq.a2':
    'Sì. Docus, Calcus e Diapos aprono, modificano ed esportano sia i formati Microsoft Office (DOCX, XLSX, PPTX) sia OpenDocument (ODT, ODS, ODP) oltre al PDF. CertiPDF gestisce nativamente il PDF standard ISO 32000.',
  'office.faq.q3': 'Questo office europeo è gratuito o quanto costa?',
  'office.faq.a3':
    'Esiste un piano gratuito permanente per una persona con 5 GB di spazio, senza carta e senza limiti di tempo. Per le organizzazioni, Pro costa 5 € per utente al mese (200 GB, sconto 50 % per enti educativi) ed Enterprise 25 € per utente al mese (1 TB), IVA esclusa.',
  'office.faq.q4': 'In cosa si distingue il motore di Sytue dalle altre suite europee?',
  'office.faq.a4':
    'Sytue non riconfeziona né biforca motori da ufficio di terze parti. Ogni editor — Docus, Calcus, Diapos e CertiPDF — e ogni servizio della suite è software europeo originale basato su protocolli e formati aperti.',
  'office.faq.q5': 'Dove vengono archiviati i documenti e come rispetta il GDPR?',
  'office.faq.a5':
    'Tutta l’infrastruttura gestita opera esclusivamente nell’Unione europea: regioni Scaleway a Parigi (fr-par) e Amsterdam (nl-ams) più una zona on-premise a Madrid (Spagna). I dati sono cifrati in transito (TLS 1.3) e a riposo, mai venduti, mai usati per pubblicità o per addestrare modelli di IA.',
  'office.faq.q6': 'Funziona sia nel browser sia come app desktop su Windows, macOS e Linux?',
  'office.faq.a6':
    'Sì. L’intera suite funziona in qualsiasi browser moderno con modifica in tempo reale e offre programmi di installazione nativi per Windows, macOS, Ubuntu/Debian e Linux, oltre alle app per iOS e Android.',
  'office.faq.q7': 'Come può un’organizzazione migrare da Microsoft 365 o Google Workspace?',
  'office.faq.a7':
    'Sytue Admin include strumenti di migrazione per trasferire posta, file, calendari e contatti da Microsoft 365 o Google Workspace, e ogni piano consente anche di collegare Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 o un NAS locale.',
};
