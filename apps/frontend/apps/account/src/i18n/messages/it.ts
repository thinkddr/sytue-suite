/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const it: AppCatalog<typeof en> = {
  'app.title': 'Il mio account',
  'app.description': 'Il mio account — profilo, sicurezza e accessi del tuo account Sytue.',
  'app.lead': "Il tuo profilo, come accedi e proteggi l'account e dove è aperto.",

  // --- Revisión de seguridad ---
  'checkup.title': 'Controllo di sicurezza',
  'checkup.all_good': 'Tutto a posto: il tuo account è ben protetto.',
  'checkup.dos_pasos': 'La verifica in due passaggi è disattivata: basta la password per entrare.',
  'checkup.recuperacion':
    'Senza una passkey né un’e-mail di recupero fuori da Sytue, dimenticare la password può lasciarti fuori: una casella Sytue non si apre senza aver effettuato l’accesso. Aggiungi una delle due; con la passkey accedi senza password.',
  'checkup.sesiones': 'Sessioni aperte su altri dispositivi: {count}',
  'checkup.contrasenas_app': 'Password per app inutilizzate da 90 giorni: {count}',
  'checkup.dispositivos': 'Dispositivi attendibili non visti da 90 giorni: {count}',
  'checkup.turn_on': 'Attiva',
  'checkup.add': 'Aggiungi',
  'checkup.review': 'Controlla',

  'profile.title': 'Profilo',
  'profile.name': 'Nome visualizzato',
  'profile.name.hint': 'Come appari in tutta la suite.',
  'profile.username': 'Nome utente',
  'profile.username.hint':
    'Le persone di altre organizzazioni su Sytue One lo usano per trovarti, scriverti o chiamarti.',
  'profile.email': 'Indirizzo e-mail',
  'profile.email.hint': 'Verificato. Modificarlo è una procedura a parte.',
  'profile.save': 'Salva modifiche',
  'profile.saving': 'Salvataggio…',
  'profile.saved': 'Modifiche salvate.',
  'profile.failed': 'Impossibile salvare le modifiche. Riprova.',
  'profile.avatarChange': 'Cambia avatar',
  'profile.avatarAdd': 'Aggiungi avatar',
  'profile.avatarPresets': 'Colori predefiniti',
  'profile.avatarUpload': 'Carica una foto…',
  'profile.avatarRemove': 'Rimuovi avatar',
  'photo.errorFormat': 'Formato non supportato. Usa JPEG, PNG, WebP o GIF.',
  'photo.errorProcess': 'Impossibile elaborare l’immagine.',
  'photo.errorTooLarge': 'L’immagine è troppo grande anche dopo l’ottimizzazione.',
  'photo.errorRead': 'Impossibile leggere l’immagine.',

  // --- Sesiones ---
  'sessions.title': 'Sessioni aperte',
  'sessions.current': 'Questo dispositivo',
  'sessions.signed_in': 'Accesso {time}',
  'sessions.close_one': 'Chiudi questa sessione',
  'sessions.close_named': 'Chiudi la sessione su {device}',
  'sessions.close_one_confirm':
    '{device} verrà disconnesso e dovrà accedere di nuovo per usare il tuo account.',
  'sessions.close_others': 'Chiudi tutte le sessioni',
  'sessions.close_others_note': 'Questa compresa: dovrai accedere di nuovo.',
  'sessions.close_all_confirm':
    'Verranno chiuse tutte le sessioni, compresa questa. Dovrai accedere di nuovo su ogni dispositivo.',
  'sessions.empty': 'Nessuna altra sessione aperta.',
  'sessions.failed': 'Impossibile caricare le sessioni.',
  'common.loading': 'Caricamento…',
  'common.retry': 'Riprova',

  // --- Dispositivos ---
  'devices.title': 'Dispositivi',
  'devices.current': 'Questo dispositivo',
  'devices.trusted': 'Attendibile',
  'devices.trust': 'Segna come attendibile',
  'devices.forget': 'Dimentica questo dispositivo',
  'devices.forget_named': 'Dimentica {device}',
  'devices.forget_confirm':
    '{device} non sarà più riconosciuto e perderà lo stato di dispositivo attendibile. Un nuovo accesso da lì varrà come nuovo dispositivo.',
  'devices.empty': 'Nessun dispositivo riconosciuto per ora.',
  'devices.failed': 'Impossibile caricare i dispositivi.',
  'signature.title': 'Firma salvata',
  'signature.help':
    'La firma che hai chiesto a CertiPDF di ricordare firmando a mano. È conservata cifrata nel tuo account.',
  'signature.empty':
    'Non hai nessuna firma salvata. Quando firmi a mano in CertiPDF, spunta «Ricorda la mia firma».',
  'signature.failed': 'Impossibile caricare la firma salvata.',
  'signature.preview': 'La tua firma salvata',
  'signature.saved_on': 'Salvata il {date}',
  'signature.delete': 'Elimina la firma salvata',
  'signature.delete_confirm':
    'La tua firma salvata verrà eliminata. I documenti già firmati la mantengono; la prossima volta che firmi a mano dovrai disegnarla di nuovo.',

  // --- Seguridad ---
  'security.title': 'Sicurezza',
  'security.failed': 'Qualcosa è andato storto. Riprova.',
  'security.too_many': 'Troppi tentativi. Attendi qualche minuto e riprova.',
  'security.password.not_valid':
    'La nuova password non soddisfa i requisiti. Controlla l’elenco e riprova.',
  'security.mfa.not_verified': 'Il codice o la password non sono corretti.',
  'security.mfa.already_on':
    'L’app di autenticazione è già attiva. Disattivala prima di configurarla di nuovo.',
  'security.mfa.code_wrong':
    'Questo codice non è corretto. Controlla l’ora del dispositivo e riprova.',
  'security.mfa.no_setup': 'Nessuna configurazione in corso. Ricomincia.',
  'security.mfa.not_on': 'L’app di autenticazione non è attiva.',
  'security.session_expired': 'La sessione è terminata. Accedi di nuovo per continuare.',
  'security.passkeys.only_way_in':
    'Il tuo account non ha una password, quindi questa passkey è il tuo unico modo per accedere. Aggiungi un’altra passkey prima di rimuovere questa.',
  'security.mfa.required_by_org':
    'La tua organizzazione richiede la verifica in due passaggi, quindi devi sempre mantenere un modo per completarla: l’app di autenticazione o una passkey.',
  'security.passkeys.last_unlocks':
    'Se è questa passkey ad aprire i tuoi dati crittografati, smetteranno di aprirsi sui dispositivi dove non sono già aperti.',
  'security.passkeys.remove_last_confirm':
    'Non potrai più accedere con {name}. È la tua ultima passkey e non usi un’app di autenticazione: la verifica in due passaggi verrà disattivata e basterà di nuovo la sola password per aprire l’account.',
  'security.mfa.passkeys_off_hint':
    'Per disattivarla, rimuovi qui sotto le tue passkey. Senza nessuna, basterà di nuovo la sola password per aprire l’account.',
  'security.mfa.disable_app_title': 'Rimuovere l’app di autenticazione?',
  'security.mfa.disable_warning_passkeys':
    'I codici di recupero smetteranno di valere. La verifica in due passaggi resta attiva con le tue passkey. Per le azioni che chiedono di confermare che sei tu, come eliminare l’account, ti servirà una passkey che chieda PIN, impronta o volto.',
  'security.password.title': 'Password',
  'security.password.warning': 'Cambiarla chiude la sessione ovunque, anche qui.',
  'security.password.current': 'Password attuale',
  'security.password.new': 'Nuova password',
  'security.password.requirements': 'Requisiti della nuova password:',
  'security.password.req_length': {
    one: 'Almeno {count} carattere',
    other: 'Almeno {count} caratteri',
  },
  'security.password.req_complexity': 'Lettere e almeno un numero',
  'security.password.req_different': 'Diversa dalla password attuale',
  'security.password.req_met': 'Soddisfatto',
  'security.password.req_pending': 'Non ancora',
  'security.password.submit': 'Cambia la password',
  'security.password.done':
    'Password cambiata. Tutte le sessioni sono state chiuse, questa compresa.',
  'security.password.signin_again': 'Accedi di nuovo',
  'security.mfa.title': 'Verifica in due passaggi',
  'security.mfa.off': 'Non configurata. La sola password apre l’account.',
  'security.mfa.required':
    'Questa operazione richiede la verifica in due passaggi. Configurala qui sotto, poi accedi di nuovo.',
  'security.mfa.on': 'Attiva. All’accesso ti viene chiesto un codice.',
  'security.mfa.on_passkeys':
    'Attiva con le tue passkey. Puoi anche configurare un’app di autenticazione.',
  'security.mfa.enable': 'Configura',
  'security.mfa.scan': 'Inquadra questo con la tua app di autenticazione.',
  'security.mfa.qr_alt': 'Codice QR per configurare la verifica in due passaggi',
  'security.mfa.manual': 'Oppure inserisci questa chiave a mano:',
  'security.mfa.code': 'Codice dell’app',
  'security.mfa.confirm': 'Attiva',
  'security.mfa.disable': 'Disattiva',
  'security.mfa.disable_hint': 'Per disattivarla, inserisci un codice valido o la tua password.',
  'security.mfa.code_or_password': 'Codice dell’app',
  'security.mfa.new_codes': 'Nuovi codici di recupero',
  'security.mfa.reautenticar':
    'Attivare la verifica in due passaggi o generare nuovi codici di recupero è possibile solo poco dopo l’accesso. Accedi di nuovo e riprova.',
  'security.codes.title': 'Codici di recupero',
  'security.codes.once': 'Mostrati una sola volta. Conservali al sicuro: ognuno vale una volta.',
  'security.codes.saved': 'Li ho salvati',
  'security.codes.regenerate_confirm':
    'I codici di recupero attuali smetteranno subito di funzionare, compresi quelli stampati o salvati.',
  'security.codes.replaced':
    'Sostituiscono i codici di recupero che avevi già: quelli precedenti non funzionano più, compresi quelli stampati o salvati.',
  'security.mfa.step.need': 'Prima di iniziare',
  'security.mfa.step.need.heading': 'Cosa ti serve',
  'security.mfa.step.need.desc':
    'Un’app di autenticazione sul telefono. Mostra un nuovo codice di sei cifre ogni 30 secondi.',
  'security.mfa.step.need.apps_title': 'Va bene qualsiasi app di autenticazione',
  'security.mfa.step.need.apps':
    'Per esempio: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Se non ne hai una, installala prima di continuare.',
  'security.mfa.step.need.next': 'Inizia',
  'security.mfa.step.scan': 'Scansiona',
  'security.mfa.step.scan.heading': 'Aggiungi il tuo account all’app',
  'security.mfa.key_label': 'Chiave di configurazione',
  'security.mfa.step.code': 'Codice',
  'security.mfa.step.code.heading': 'Scrivi il codice dell’app',
  'security.mfa.step.code.desc':
    'Serve a verificare che app e account corrispondano prima di attivarla.',
  'security.mfa.code.hint': 'Sei cifre. Se cambia mentre scrivi, usa quello nuovo.',
  'security.mfa.step.codes.heading': 'Salva i codici di recupero',
  'security.codes.copy': 'Copia tutti',
  'security.codes.copied': 'Codici copiati.',
  'security.codes.copy_failed': 'Impossibile copiare. Seleziona i codici e copiali a mano.',
  'security.codes.download': 'Scarica .txt',
  'security.codes.file_title': 'Codici di recupero Sytue',
  'security.codes.file_account': 'Account: {account}',
  'security.codes.file_date': 'Generati: {date}',
  'security.codes.file_note':
    'Ogni codice vale una sola volta. Conserva questo file in un luogo sicuro, lontano dal telefono.',
  'security.mfa.step.done': 'Fatto',
  'security.mfa.step.done.heading': 'La verifica in due passaggi è attiva',
  'security.mfa.step.done.desc': 'Al prossimo accesso ti verrà chiesto un codice dell’app.',
  'security.mfa.passkey_tip.title': 'Aggiungi anche una passkey',
  'security.mfa.passkey_tip':
    'Una passkey ti fa entrare con impronta, volto o blocco schermo, senza digitare codici.',
  'security.mfa.passkey_tip.action': 'Aggiungi passkey',
  'security.mfa.close': 'Chiudi',
  'security.mfa.disable_title': 'Disattivare la verifica in due passaggi?',
  'security.mfa.disable_warning': 'Basterà di nuovo la sola password per aprire l’account.',
  'common.cancel': 'Annulla',

  // --- Perfil: el resto de la ficha ---
  'profile.given_name': 'Nome',
  'profile.family_name': 'Cognome',
  'profile.job_title': 'Ruolo',
  'profile.department': 'Reparto',
  'profile.location': 'Sede',
  'profile.locale': 'Lingua',
  'profile.locale.hint': 'Vale in tutta la suite e nei messaggi che ti inviamo.',

  // --- Passkeys ---
  'security.passkeys.title': 'Passkey',
  'security.passkeys.remove': 'Rimuovi',
  'security.passkeys.remove_named': 'Rimuovi {name}',
  'security.passkeys.remove_confirm': 'Non potrai più accedere con {name}.',
  'security.passkeys.unnamed': 'Chiave senza nome',

  // --- Contraseñas de aplicación ---
  'app_passwords.title': 'Password per le app',
  'app_passwords.hint':
    'Per le app di posta che chiedono una password. Ognuna vale da sola e si revoca senza toccare le altre.',
  'app_passwords.label': 'A cosa serve',
  'app_passwords.label.hint': 'Per esempio: posta del portatile, telefono.',
  'app_passwords.create': 'Crea password',
  'app_passwords.revoke': 'Revoca',
  'app_passwords.revoke_named': 'Revoca {label}',
  'app_passwords.revoke_confirm':
    'Le app che usano {label} non potranno più accedere. Non si può annullare.',
  'app_passwords.empty': 'Ancora nessuna password per le app.',
  'app_passwords.failed': 'Impossibile caricare le password per le app.',
  'app_passwords.unnamed': 'Senza nome',
  'app_passwords.once': 'Mostrata una sola volta. Copiala subito nell’app: non sarà più visibile.',
  'app_passwords.saved': 'L’ho copiata',
  'app_passwords.never_used': 'Mai usata',
  'app_passwords.last_used': 'Usata l’ultima volta il {date}',
  'app_passwords.reautenticar':
    "Creare una password per app è possibile solo nei cinque minuti successivi all'accesso. Accedi di nuovo e riprova.",

  // --- Perfil de configuración de Apple ---
  'profile.apple': 'Configura Mail e Calendario sui dispositivi Apple',
  'profile.apple.hint': 'Scarica un profilo di configurazione per iPhone, iPad e Mac.',

  // --- Alta de passkeys ---
  'security.passkeys.hint':
    'Accedi con impronta, volto o una chiave di sicurezza, senza scrivere la password.',
  'security.passkeys.add': 'Aggiungi passkey',
  'security.passkeys.adding': 'In attesa del tuo dispositivo…',
  'security.passkeys.name': 'Dalle un nome',
  'security.passkeys.name.hint': 'Per esempio: questo portatile, chiave USB.',
  'security.passkeys.duplicada': 'Quella chiave è già registrata su questo account.',
  'security.passkeys.no_soportado': 'Questo browser non supporta le passkey.',
  'security.passkeys.error': 'Non è stato possibile aggiungere la passkey. Riprova.',
  'security.passkeys.reautenticar':
    "Aggiungere o rimuovere una passkey è possibile solo nei cinque minuti successivi all'accesso. Accedi di nuovo e riprova.",
  'security.passkeys.sin_prf':
    "Passkey aggiunta. Serve per accedere, ma non può aprire i tuoi dati crittografati: questo autenticatore o questo browser non lo supportano. Aggiungine un'altra; quella di questo dispositivo di solito va bene.",
  'security.passkeys.codes':
    'La tua prima passkey include dei codici di recupero. Se perdi le tue passkey, inseriscine uno quando Sytue ID ti chiede di confermare la tua identità. Non sbloccano i tuoi dati crittografati.',
  'security.passkeys.codes.continue': 'Continua',

  // --- Plan y almacenamiento (cuentas personales) ---
  'plan.title': 'Piano e spazio',
  'plan.loading': 'Caricamento del piano…',
  'plan.free': 'Piano gratuito',
  'plan.pro': 'Piano Pro · 200 GB',
  'plan.enterprise': 'Piano Enterprise · 1 TB · Supporto Premium',
  'plan.storage': 'Spazio usato',
  'plan.externalNote': 'Lo spazio di archiviazione collegato aumenta la tua capacità Sytue.',
  'plan.externalCapacity': 'Lo spazio di archiviazione collegato aggiunge {capacity}.',
  'plan.externalUnknown': 'Il fornitore non comunica la sua capacità.',
  'plan.baseUsage': 'Sytue: {used} di {total}',
  'plan.paidUntil': 'Pagato fino al',
  'plan.upgrade': 'Più spazio',
  'plan.upgrade.hint':
    '200 GB a 5 €/Utente/Mese (Pro) o 1 TB con Supporto Premium a 25 €/Utente/Mese (Enterprise), per posta, file, foto e documenti. Disdici quando vuoi.',
  'plan.upgrade.soon': 'I piani a pagamento arriveranno presto; per ora non si possono acquistare.',
  'plan.unavailable': 'I pagamenti non sono ancora disponibili su questa installazione.',
  'plan.error': 'Non è stato possibile caricare il piano. Riprova tra un momento.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Accesso e recupero',
  'recovery.hint':
    'Puoi accedere con il tuo @nome utente, il tuo indirizzo Sytue, il tuo cellulare o la tua e-mail di recupero, sempre con la stessa password. L’e-mail di recupero riceve anche il link per reimpostarla.',
  'recovery.phone': 'Numero di cellulare',
  'recovery.phone.hint': 'Verificato via SMS alla creazione dell’account.',
  'recovery.email': 'E-mail di recupero',
  'recovery.new': 'Nuova e-mail di recupero',
  'recovery.send': 'Invia link di conferma',
  'recovery.sent': 'Link inviato. Aprilo da quell’indirizzo per confermarlo.',
  'recovery.remove': 'Rimuovi',
  'recovery.removed': 'E-mail di recupero rimossa.',
  'recovery.invalid': 'Questo indirizzo non va bene: deve essere valido ed esterno a Sytue.',
  'recovery.wrong_password': 'La password non è corretta.',
  'recovery.failed': 'Non è stato possibile salvare. Riprova tra poco.',
  'recovery.password.hint':
    'Per qualsiasi modifica in questa scheda serve la tua password attuale.',
  'recovery.username.new': 'Nuovo nome utente',
  'recovery.username.hint':
    'Quello che lasci resta riservato a te per 30 giorni, e puoi cambiarlo una volta ogni 30 giorni.',
  'recovery.username.change': 'Cambia nome utente',
  'recovery.username.changed': 'Nome utente cambiato.',
  'recovery.username.invalid':
    'Questo nome utente non è valido: usa da 3 a 64 lettere, numeri, punti o trattini.',
  'recovery.username.taken': 'Questo nome utente non è disponibile.',
  'recovery.username.recent': 'Hai cambiato il nome utente meno di 30 giorni fa.',
  'recovery.username.is_address':
    'Il tuo nome utente è il tuo indirizzo Sytue e non è stato possibile spostarne la casella: non è cambiato nulla.',
  'recovery.username.address_hint':
    'Il tuo nome utente è il tuo indirizzo Sytue: cambiarlo cambia il tuo indirizzo. Quello vecchio continua a ricevere la tua posta e nessun altro potrà prenderlo. Puoi cambiarlo una volta ogni 30 giorni.',
  'recovery.username.address_changed':
    'Ora il tuo indirizzo è {address}. La posta inviata a quello vecchio ti arriva ancora.',
  'recovery.phone.none':
    'Non hai ancora un numero di cellulare: aggiungine uno per accedere anche con quello.',
  'recovery.phone.new': 'Nuovo numero di cellulare',
  'recovery.phone.format': 'Con il prefisso internazionale, per esempio +39 300 000 0000.',
  'recovery.phone.send': 'Invia codice',
  'recovery.phone.sent': 'Ti abbiamo inviato un codice via SMS al {phone}.',
  'recovery.phone.code': 'Codice',
  'recovery.phone.confirm': 'Conferma',
  'recovery.phone.changed': 'Numero di cellulare salvato.',
  'recovery.phone.invalid': 'Questo numero non è valido: scrivilo con il prefisso internazionale.',
  'recovery.phone.same': 'È già il tuo numero di cellulare.',
  'recovery.phone.wait': 'Aspetta un minuto prima di chiedere un altro codice.',
  'recovery.phone.limit': 'Troppi codici richiesti. Riprova più tardi.',
  'recovery.phone.code_wrong': 'Il codice non è corretto.',
  'recovery.phone.code_expired': 'Il codice è scaduto. Chiedine un altro.',
  'recovery.phone.has_account': 'Questo numero di cellulare appartiene già a un altro account.',
  'recovery.phone.unavailable': 'Al momento non è possibile inviare SMS. Riprova più tardi.',
  'delete.title': 'Elimina il mio account',
  'delete.hint':
    'Vengono eliminate le tue credenziali e tutto ciò che è solo tuo; ciò che appartiene alla tua organizzazione resta lì. Per 30 giorni si può recuperare.',
  'delete.link': 'Vedi cosa viene eliminato e continua',
  'common.copy': 'Copia',
  'common.save': 'Salva',
  'common.copied': 'Copiato.',
  'common.copy_failed': 'Impossibile copiare. Selezionalo e copialo a mano.',
  'security.passkeys.added_on': 'Aggiunta il {date}',
  'security.passkeys.last_used': 'Ultimo utilizzo {time}',
  'security.passkeys.never_used': 'Non ancora utilizzata',
  'security.passkeys.rename': 'Rinomina',
  'security.passkeys.rename_named': 'Rinomina {name}',
  'security.passkeys.rename_label': 'Nuovo nome',
  'security.passkeys.rename_failed': 'Impossibile cambiare il nome. Riprova.',
  'security.codes.print': 'Stampa',
  'security.password.suggest': 'Suggerisci una password sicura',
  'security.password.suggested':
    'Salvala nel tuo gestore di password prima di cambiarla: ti servirà per accedere.',
  'activity.title': 'Attività recente',
  'activity.hint':
    'Accessi e modifiche di sicurezza del tuo account negli ultimi {days} giorni, dai più recenti.',
  'activity.empty': 'Niente negli ultimi {days} giorni.',
  'activity.failed': 'Impossibile caricare l’attività recente.',
  'activity.more': 'Mostra tutto',
  'activity.not_you': 'Non riconosci qualcosa? Cambia la password e chiudi le sessioni aperte.',
  'activity.change_password': 'Cambia password',
  'activity.see_sessions': 'Vedi le sessioni aperte',
  'activity.kind.signin': 'Accesso',
  'activity.kind.signin_locked': 'Accesso bloccato dopo tentativi falliti',
  'activity.kind.password_changed': 'Password cambiata',
  'activity.kind.mfa_enabled': 'Verifica in due passaggi attivata',
  'activity.kind.mfa_disabled': 'Verifica in due passaggi disattivata',
  'activity.kind.recovery_codes': 'Nuovi codici di recupero',
  'activity.kind.passkey_added': 'Passkey aggiunta',
  'activity.kind.passkey_removed': 'Passkey rimossa',
  'activity.kind.passkey_renamed': 'Passkey rinominata',
  'activity.kind.app_password_created': 'Password per app creata',
  'activity.kind.app_password_revoked': 'Password per app revocata',
  'activity.kind.sessions_closed': 'Sessioni chiuse',
  'activity.kind.device_trusted': 'Dispositivo segnato come attendibile',
  'activity.kind.device_removed': 'Dispositivo dimenticato',
  'activity.kind.recovery_changed': 'Opzioni di recupero modificate',
  'activity.kind.username_changed': 'Nome utente cambiato',
  'activity.kind.other': 'Modifica dell’account',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Corretti: {ok} di {total}',
  'checkup.unknown': 'Impossibile verificare: {what}',
  'checkup.ok.recuperacion': 'Puoi rientrare se dimentichi la password',
  'checkup.ok.sesiones': 'Nessuna sessione su altri dispositivi',
  'checkup.ok.contrasenas_app': 'Nessuna password per app inutilizzata da 90 giorni',
  'checkup.ok.dispositivos': 'Nessun dispositivo attendibile non visto da 90 giorni',

  // --- Buscador del índice ---
  'search.label': 'Cerca un’impostazione',
  'search.empty': 'Nessuna impostazione corrisponde.',
  'search.results': 'Impostazioni trovate: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Mostra: {field}',
  'password.caps': 'Il blocco maiuscole è attivo.',
  'password.unset':
    'Questo account non ha una password: accedi con una passkey o tramite la tua organizzazione.',
  'password.unknown':
    'Non sappiamo se la password è stata cambiata. Prova ad accedere con quella nuova prima di riprovare.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Modifiche non salvate',
  'profile.discard': 'Annulla le modifiche',
  'profile.email.hint_plain': 'Modificarlo è una procedura a parte.',
  'verify.pending':
    'Questo indirizzo non è ancora verificato: apri il link nell’email che ti inviamo.',
  'verify.send': 'Invia di nuovo il link',
  'verify.sent': 'Link inviato. Aprilo da quella casella e ricarica questa pagina.',
  'verify.failed': 'Impossibile inviare il link. Riprova più tardi.',
  'verify.unknown':
    'Non sappiamo se il link è stato inviato. Controlla la posta prima di chiederne un altro.',

  // --- Tarjeta de contacto ---
  'card.title': 'La tua scheda di contatto',
  'card.hint': 'Un file con il tuo nome, il tuo ruolo e la tua email, da dare a chi vuoi.',
  'card.phone': 'Includi il mio cellulare: {phone}',
  'card.download': 'Scarica .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Inquadra la foto',
  'crop.hint': 'Trascina la foto o usa i cursori, che si spostano anche con i tasti freccia.',
  'crop.zoom': 'Ingrandimento',
  'crop.x': 'Posizione orizzontale',
  'crop.y': 'Posizione verticale',
  'crop.use': 'Usa la foto',

  // --- Organizaciones ---
  'orgs.title': 'Le tue organizzazioni',
  'orgs.hint': 'Entrare in un’organizzazione o lasciarla dipende dalla sua amministrazione.',
  'orgs.in_use': 'In uso',
  'orgs.not_active': 'Non attiva',
  'orgs.personal': 'Account personale',
  'orgs.switch': 'Passa',
  'orgs.switch_named': 'Passa a {org}',
  'orgs.switch_failed': 'Impossibile cambiare organizzazione. Riprova.',
  'orgs.failed': 'Impossibile caricare le tue organizzazioni.',
  'orgs.empty': 'Questo account non appartiene a nessuna organizzazione.',
  'orgs.role.owner': 'Proprietario',
  'orgs.role.admin': 'Amministratore',
  'orgs.role.member': 'Membro',
  'orgs.role.billing': 'Fatturazione',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Spazio di archiviazione',
  'storage.org_hint':
    'Questo spazio è di tutta l’organizzazione e lo gestisce la sua amministrazione.',
  'storage.failed': 'Impossibile caricare lo spazio usato.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Dettagli',
  'sessions.close_rest': 'Chiudi le altre sessioni',
  'sessions.close_rest_confirm':
    'Sessioni aperte: {total}. Si chiudono tutte tranne quella che stai usando ora.',
  'sessions.close_rest_done': 'Fatto: le altre sessioni sono chiuse.',
  'sessions.close_rest_failed': 'Non sono state chiuse. Altre sessioni ancora aperte: {count}',
  'sessions.maybe_this': 'Sembra questo browser',
  'sessions.how': 'Accesso con',
  'sessions.amr.org': 'La tua organizzazione',
  'sessions.expires': 'Scade',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'Visto la prima volta',
  'devices.last_seen': 'Visto l’ultima volta',
  'devices.forget_old': 'Dimentica quelli non visti da 90 giorni',
  'devices.forget_old_confirm':
    'Dispositivi che verranno dimenticati: {count}. Non saranno più attendibili e chiederanno di nuovo la verifica in due passaggi.',
  'devices.forget_old_kept': 'Restano perché somigliano a questo browser: {device}',
  'cleanup.working': 'In corso: {done} di {total}',
  'cleanup.done': 'Rimossi: {done}',
  'cleanup.partial': 'Rimossi: {done}. Da fare: {left}.',
  'cleanup.wait': 'Troppe richieste di seguito: potrai continuare tra {seconds} s.',
  'cleanup.unknown': 'Non è arrivata risposta e non sappiamo se l’operazione è stata eseguita.',
  'cleanup.check': 'Controlla di nuovo',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Revoca quelle inutilizzate da 90 giorni',
  'app_passwords.revoke_old_confirm':
    'Password che verranno revocate: {count}. Le app che le usano smetteranno di connettersi.',
  'connect.title': 'Dati di connessione',
  'connect.hint':
    'Ciò che l’app chiede oltre a quella password. Entrambi i server di posta usano SSL/TLS.',
  'connect.failed': 'Impossibile caricare i dati di connessione.',
  'connect.user': 'Il tuo indirizzo (nome utente)',
  'connect.imap_host': 'Server in entrata (IMAP)',
  'connect.imap_port': 'Porta in entrata',
  'connect.smtp_host': 'Server in uscita (SMTP)',
  'connect.smtp_port': 'Porta in uscita',
  'connect.caldav': 'Calendario (CalDAV)',
  'connect.carddav': 'Contatti (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Codici di recupero rimasti: {count}',
  'security.codes.low': 'Chiedine di nuovi prima di esaurirli.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtra per tipo',
  'activity.filter.all': 'Tutto',
  'activity.new_ip': 'Indirizzo IP mai visto prima in questo elenco',
  'activity.export_hint': 'Righe: {count}, con la data, l’evento e l’indirizzo IP.',
  'activity.csv.date': 'Data',
  'activity.csv.event': 'Evento',
  'activity.export': 'Scarica .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Non è opera mia',
  'notme.sessions':
    'Inizia da qui: disconnette chi è entrato e lascia aperta solo la tua sessione.',
  'notme.devices':
    'Seleziona quelli che non riconosci: un dispositivo attendibile salta la verifica in due passaggi.',
  'notme.apps':
    'Seleziona quelle che non riconosci: aprono la tua posta senza la verifica in due passaggi, e cambiare la password non le revoca.',
  'notme.second':
    'Controlla che la verifica in due passaggi sia attiva e che tutto ciò che vedi qui sia tuo.',
  'notme.elsewhere':
    'Per rimuovere o modificare qualcosa, vai alla sua sezione. Quando torni, riprendi da questo passaggio.',
  'notme.password': 'Lasciala per ultima: cambiarla chiude tutte le sessioni, anche questa.',
  'notme.remove': 'Rimuovi gli elementi selezionati',
};
