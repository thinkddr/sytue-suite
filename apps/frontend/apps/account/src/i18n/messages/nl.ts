/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const nl: AppCatalog<typeof en> = {
  'app.title': 'Mijn account',
  'app.description': 'Mijn account — profiel, beveiliging en toegang van je Sytue-account.',
  'app.lead': 'Je profiel, hoe je inlogt en het account beschermt, en waar het open staat.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Beveiligingscheck',
  'checkup.all_good': 'Alles in orde: je account is goed beschermd.',
  'checkup.dos_pasos':
    'Verificatie in twee stappen staat uit: alleen je wachtwoord opent het account.',
  'checkup.recuperacion':
    'Zonder passkey of herstel-e-mailadres buiten Sytue kan een vergeten wachtwoord je buitensluiten: een Sytue-mailbox gaat pas open als je bent ingelogd. Voeg een van de twee toe; met een passkey log je in zonder wachtwoord.',
  'checkup.sesiones': 'Open sessies op andere apparaten: {count}',
  'checkup.contrasenas_app': 'App-wachtwoorden 90 dagen ongebruikt: {count}',
  'checkup.dispositivos': 'Vertrouwde apparaten 90 dagen niet gezien: {count}',
  'checkup.turn_on': 'Inschakelen',
  'checkup.add': 'Toevoegen',
  'checkup.review': 'Bekijken',

  'profile.title': 'Profiel',
  'profile.name': 'Weergavenaam',
  'profile.name.hint': 'Hoe je in de hele suite verschijnt.',
  'profile.username': 'Gebruikersnaam',
  'profile.username.hint':
    'Mensen van andere organisaties op Sytue One gebruiken het om je te vinden, je te schrijven of je te bellen.',
  'profile.email': 'E-mailadres',
  'profile.email.hint': 'Geverifieerd. Wijzigen is een apart proces.',
  'profile.save': 'Wijzigingen opslaan',
  'profile.saving': 'Opslaan…',
  'profile.saved': 'Wijzigingen opgeslagen.',
  'profile.failed': 'Je wijzigingen konden niet worden opgeslagen. Probeer het opnieuw.',
  'profile.avatarChange': 'Avatar wijzigen',
  'profile.avatarAdd': 'Avatar toevoegen',
  'profile.avatarPresets': 'Vooraf ingestelde kleuren',
  'profile.avatarUpload': 'Foto uploaden…',
  'profile.avatarRemove': 'Avatar verwijderen',
  'photo.errorFormat': 'Niet-ondersteund formaat. Gebruik JPEG, PNG, WebP of GIF.',
  'photo.errorProcess': 'De afbeelding kon niet worden verwerkt.',
  'photo.errorTooLarge': 'De afbeelding is te groot, zelfs na optimalisatie.',
  'photo.errorRead': 'De afbeelding kon niet worden gelezen.',
  'sessions.title': 'Open sessies',
  'sessions.current': 'Dit apparaat',
  'sessions.signed_in': 'Ingelogd {time}',
  'sessions.close_one': 'Deze sessie sluiten',
  'sessions.close_named': 'Sessie op {device} sluiten',
  'sessions.close_one_confirm':
    '{device} wordt afgemeld en moet opnieuw inloggen om je account te gebruiken.',
  'sessions.close_others': 'Alle sessies sluiten',
  'sessions.close_others_note': 'Deze ook: je moet opnieuw inloggen.',
  'sessions.close_all_confirm':
    'Alle sessies worden gesloten, ook deze. Je moet op elk apparaat opnieuw inloggen.',
  'sessions.empty': 'Er zijn geen andere sessies open.',
  'sessions.failed': 'Je sessies konden niet worden geladen.',
  'common.loading': 'Laden…',
  'common.retry': 'Opnieuw proberen',
  'devices.title': 'Apparaten',
  'devices.current': 'Dit apparaat',
  'devices.trusted': 'Vertrouwd',
  'devices.trust': 'Als vertrouwd markeren',
  'devices.forget': 'Dit apparaat vergeten',
  'devices.forget_named': '{device} vergeten',
  'devices.forget_confirm':
    '{device} wordt niet meer herkend en is niet langer vertrouwd. Opnieuw inloggen vanaf dit apparaat telt als een nieuw apparaat.',
  'devices.empty': 'Nog geen apparaten herkend.',
  'devices.failed': 'Je apparaten konden niet worden geladen.',
  'signature.title': 'Bewaarde handtekening',
  'signature.help':
    'De handtekening die je CertiPDF liet onthouden bij het ondertekenen met de hand. Hij wordt versleuteld in je account bewaard.',
  'signature.empty':
    'Je hebt geen bewaarde handtekening. Vink bij het met de hand ondertekenen in CertiPDF «Mijn handtekening onthouden» aan.',
  'signature.failed': 'Je bewaarde handtekening kon niet worden geladen.',
  'signature.preview': 'Je bewaarde handtekening',
  'signature.saved_on': 'Bewaard op {date}',
  'signature.delete': 'Bewaarde handtekening verwijderen',
  'signature.delete_confirm':
    'Je bewaarde handtekening wordt verwijderd. Documenten die je al hebt ondertekend behouden hem; de volgende keer dat je met de hand ondertekent, moet je hem opnieuw tekenen.',
  'security.title': 'Beveiliging',
  'security.failed': 'Er is iets misgegaan. Probeer het opnieuw.',
  'security.too_many': 'Te veel pogingen. Wacht een paar minuten en probeer het opnieuw.',
  'security.password.not_valid':
    'Het nieuwe wachtwoord voldoet niet aan de eisen. Bekijk de lijst en probeer het opnieuw.',
  'security.mfa.not_verified': 'De code of het wachtwoord klopt niet.',
  'security.mfa.already_on':
    'De authenticator-app staat al aan. Zet die eerst uit voordat je die opnieuw instelt.',
  'security.mfa.code_wrong':
    'Die code klopt niet. Controleer de klok van je apparaat en probeer het opnieuw.',
  'security.mfa.no_setup': 'Er is geen instelling bezig. Begin opnieuw.',
  'security.mfa.not_on': 'De authenticator-app staat niet aan.',
  'security.session_expired': 'Je sessie is verlopen. Meld je opnieuw aan om verder te gaan.',
  'security.passkeys.only_way_in':
    'Je account heeft geen wachtwoord, dus deze passkey is je enige manier om in te loggen. Voeg nog een passkey toe voordat je deze verwijdert.',
  'security.mfa.required_by_org':
    'Je organisatie vereist verificatie in twee stappen, dus je moet altijd een manier houden om die te voltooien: de authenticator-app of een passkey.',
  'security.passkeys.last_unlocks':
    'Als juist deze passkey je versleutelde gegevens opent, gaan ze niet meer open op apparaten waar ze nog niet open zijn.',
  'security.passkeys.remove_last_confirm':
    'Je kunt niet meer inloggen met {name}. Het is je laatste passkey en je gebruikt geen authenticator-app, dus de verificatie in twee stappen wordt uitgeschakeld en dan opent je wachtwoord alleen het account weer.',
  'security.mfa.passkeys_off_hint':
    'Verwijder hieronder je passkeys om deze uit te schakelen. Zonder passkeys opent je wachtwoord alleen het account weer.',
  'security.mfa.disable_app_title': 'Authenticator-app verwijderen?',
  'security.mfa.disable_warning_passkeys':
    'De herstelcodes werken dan niet meer. De verificatie in twee stappen blijft aan met je passkeys. Voor acties waarbij je moet bevestigen dat jij het bent, zoals het account verwijderen, heb je een passkey nodig die om een pincode, vingerafdruk of gezicht vraagt.',
  'security.password.title': 'Wachtwoord',
  'security.password.warning': 'Als je het wijzigt, word je overal afgemeld, ook hier.',
  'security.password.current': 'Huidig wachtwoord',
  'security.password.new': 'Nieuw wachtwoord',
  'security.password.requirements': 'Eisen voor het nieuwe wachtwoord:',
  'security.password.req_length': {
    one: 'Minstens {count} teken',
    other: 'Minstens {count} tekens',
  },
  'security.password.req_complexity': 'Letters en minstens één cijfer',
  'security.password.req_different': 'Anders dan het huidige wachtwoord',
  'security.password.req_met': 'Voldaan',
  'security.password.req_pending': 'Nog niet',
  'security.password.submit': 'Wachtwoord wijzigen',
  'security.password.done': 'Wachtwoord gewijzigd. Alle sessies zijn gesloten, ook deze.',
  'security.password.signin_again': 'Opnieuw aanmelden',
  'security.mfa.title': 'Verificatie in twee stappen',
  'security.mfa.off': 'Niet ingesteld. Alleen je wachtwoord opent het account.',
  'security.mfa.required':
    'Voor deze actie is verificatie in twee stappen vereist. Stel deze hieronder in en meld je daarna opnieuw aan.',
  'security.mfa.on': 'Aan. Bij het aanmelden wordt om een code gevraagd.',
  'security.mfa.on_passkeys': 'Aan met je passkeys. Je kunt ook een authenticator-app instellen.',
  'security.mfa.enable': 'Instellen',
  'security.mfa.scan': 'Scan dit met je authenticatie-app.',
  'security.mfa.qr_alt': 'QR-code voor het instellen van verificatie in twee stappen',
  'security.mfa.manual': 'Of voer deze sleutel handmatig in:',
  'security.mfa.code': 'Code uit de app',
  'security.mfa.confirm': 'Inschakelen',
  'security.mfa.disable': 'Uitschakelen',
  'security.mfa.disable_hint':
    'Om het uit te schakelen geef je een actuele code of je wachtwoord op.',
  'security.mfa.code_or_password': 'Code uit de app',
  'security.mfa.new_codes': 'Nieuwe herstelcodes',
  'security.mfa.reautenticar':
    'Verificatie in twee stappen inschakelen of nieuwe herstelcodes maken kan alleen kort na het aanmelden. Meld je opnieuw aan en probeer het nog eens.',
  'security.codes.title': 'Herstelcodes',
  'security.codes.once':
    'Eenmalig getoond. Bewaar ze op een veilige plek: elke code werkt één keer.',
  'security.codes.saved': 'Ik heb ze bewaard',
  'security.codes.regenerate_confirm':
    'Je huidige herstelcodes werken meteen niet meer, ook de codes die je hebt afgedrukt of bewaard.',
  'security.codes.replaced':
    'Ze vervangen de herstelcodes die je al had: de vorige werken niet meer, ook de codes die je hebt afgedrukt of bewaard.',
  'security.mfa.step.need': 'Voordat je begint',
  'security.mfa.step.need.heading': 'Wat je nodig hebt',
  'security.mfa.step.need.desc':
    'Een authenticatie-app op je telefoon. Die toont elke 30 seconden een nieuwe code van zes cijfers.',
  'security.mfa.step.need.apps_title': 'Elke authenticatie-app werkt',
  'security.mfa.step.need.apps':
    'Bijvoorbeeld: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Heb je er geen, installeer er dan eerst een.',
  'security.mfa.step.need.next': 'Beginnen',
  'security.mfa.step.scan': 'Scannen',
  'security.mfa.step.scan.heading': 'Voeg je account toe aan de app',
  'security.mfa.key_label': 'Instelsleutel',
  'security.mfa.step.code': 'Code',
  'security.mfa.step.code.heading': 'Typ de code uit de app',
  'security.mfa.step.code.desc':
    'Zo wordt gecontroleerd dat app en account overeenkomen voordat het aangaat.',
  'security.mfa.code.hint': 'Zes cijfers. Verandert hij tijdens het typen, gebruik dan de nieuwe.',
  'security.mfa.step.codes.heading': 'Bewaar je herstelcodes',
  'security.codes.copy': 'Alles kopiëren',
  'security.codes.copied': 'Codes gekopieerd.',
  'security.codes.copy_failed':
    'Kopiëren lukte niet. Selecteer de codes en kopieer ze met de hand.',
  'security.codes.download': '.txt downloaden',
  'security.codes.file_title': 'Sytue-herstelcodes',
  'security.codes.file_account': 'Account: {account}',
  'security.codes.file_date': 'Aangemaakt: {date}',
  'security.codes.file_note':
    'Elke code werkt één keer. Bewaar dit bestand op een veilige plek, niet bij je telefoon.',
  'security.mfa.step.done': 'Klaar',
  'security.mfa.step.done.heading': 'Verificatie in twee stappen staat aan',
  'security.mfa.step.done.desc':
    'De volgende keer dat je inlogt, wordt om een code uit de app gevraagd.',
  'security.mfa.passkey_tip.title': 'Voeg ook een passkey toe',
  'security.mfa.passkey_tip':
    'Met een passkey log je in met je vingerafdruk, gezicht of schermvergrendeling, zonder codes te typen.',
  'security.mfa.passkey_tip.action': 'Passkey toevoegen',
  'security.mfa.close': 'Sluiten',
  'security.mfa.disable_title': 'Verificatie in twee stappen uitschakelen?',
  'security.mfa.disable_warning': 'Dan opent je wachtwoord alleen het account weer.',
  'common.cancel': 'Annuleren',
  'profile.given_name': 'Voornaam',
  'profile.family_name': 'Achternaam',
  'profile.job_title': 'Functie',
  'profile.department': 'Afdeling',
  'profile.location': 'Locatie',
  'profile.locale': 'Taal',
  'profile.locale.hint': 'Gebruikt in heel Sytue en in de berichten die we je sturen.',
  'security.passkeys.title': 'Passkeys',
  'security.passkeys.remove': 'Verwijderen',
  'security.passkeys.remove_named': '{name} verwijderen',
  'security.passkeys.remove_confirm': 'Je kunt niet meer inloggen met {name}.',
  'security.passkeys.unnamed': 'Naamloze sleutel',
  'app_passwords.title': 'App-wachtwoorden',
  'app_passwords.hint':
    'Voor mailapps die om een wachtwoord vragen. Elk werkt op zichzelf en kan worden ingetrokken zonder de andere aan te raken.',
  'app_passwords.label': 'Waar is het voor',
  'app_passwords.label.hint': 'Bijvoorbeeld: mail op de laptop, telefoon.',
  'app_passwords.create': 'Wachtwoord aanmaken',
  'app_passwords.revoke': 'Intrekken',
  'app_passwords.revoke_named': '{label} intrekken',
  'app_passwords.revoke_confirm':
    'Apps die {label} gebruiken, kunnen niet meer inloggen. Dit kan niet ongedaan worden gemaakt.',
  'app_passwords.empty': 'Nog geen app-wachtwoorden.',
  'app_passwords.failed': 'Je app-wachtwoorden konden niet worden geladen.',
  'app_passwords.unnamed': 'Zonder naam',
  'app_passwords.once':
    'Eenmalig getoond. Kopieer het nu in de app: het is daarna niet meer te zien.',
  'app_passwords.saved': 'Ik heb het gekopieerd',
  'app_passwords.never_used': 'Nooit gebruikt',
  'app_passwords.last_used': 'Laatst gebruikt {date}',
  'app_passwords.reautenticar':
    'Een app-wachtwoord maken kan alleen binnen vijf minuten na het aanmelden. Meld je opnieuw aan en probeer het nog eens.',
  'profile.apple': 'Mail en Agenda instellen op Apple-apparaten',
  'profile.apple.hint': 'Downloadt een configuratieprofiel voor iPhone, iPad en Mac.',
  'security.passkeys.hint':
    'Meld je aan met je vingerafdruk, gezicht of een beveiligingssleutel, zonder een wachtwoord te typen.',
  'security.passkeys.add': 'Passkey toevoegen',
  'security.passkeys.adding': 'Wachten op je apparaat…',
  'security.passkeys.name': 'Geef een naam',
  'security.passkeys.name.hint': 'Bijvoorbeeld: deze laptop, USB-sleutel.',
  'security.passkeys.duplicada': 'Die sleutel is al op dit account geregistreerd.',
  'security.passkeys.no_soportado': 'Deze browser ondersteunt geen passkeys.',
  'security.passkeys.error': 'De passkey kon niet worden toegevoegd. Probeer het opnieuw.',
  'security.passkeys.reautenticar':
    'Een passkey toevoegen of verwijderen kan alleen binnen vijf minuten na het aanmelden. Meld je opnieuw aan en probeer het nog eens.',
  'security.passkeys.sin_prf':
    'Passkey toegevoegd. Hij werkt om je aan te melden, maar kan je versleutelde gegevens niet openen: deze authenticator of deze browser ondersteunt dat niet. Voeg er nog een toe; die van dit apparaat werkt meestal.',
  'security.passkeys.codes':
    'Bij je eerste passkey horen herstelcodes. Als je je passkeys kwijtraakt, voer je er een in wanneer Sytue ID je vraagt te bevestigen dat jij het bent. Ze ontgrendelen je versleutelde gegevens niet.',
  'security.passkeys.codes.continue': 'Doorgaan',
  'plan.title': 'Abonnement en opslag',
  'plan.loading': 'Je abonnement laden…',
  'plan.free': 'Gratis abonnement',
  'plan.pro': 'Pro-abonnement · 200 GB',
  'plan.enterprise': 'Enterprise-abonnement · 1 TB · Premium Support',
  'plan.storage': 'Gebruikte opslag',
  'plan.externalNote': 'Gekoppelde opslag vergroot je Sytue-capaciteit.',
  'plan.externalCapacity': 'Gekoppelde opslag voegt {capacity} toe.',
  'plan.externalUnknown': 'De aanbieder geeft de capaciteit niet door.',
  'plan.baseUsage': 'Sytue: {used} van {total}',
  'plan.paidUntil': 'Betaald tot',
  'plan.upgrade': 'Meer ruimte',
  'plan.upgrade.hint':
    "200 GB voor € 5/Gebruiker/Maand (Pro) of 1 TB met Premium Support voor € 25/Gebruiker/Maand (Enterprise), voor je e-mail, bestanden, foto's en documenten. Opzeggen kan altijd.",
  'plan.upgrade.soon': 'Betaalde abonnementen komen binnenkort; ze zijn nog niet te koop.',
  'plan.unavailable': 'Betalingen zijn op deze installatie nog niet beschikbaar.',
  'plan.error': 'We konden je abonnement niet laden. Probeer het zo meteen opnieuw.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Inloggen en herstel',
  'recovery.hint':
    'Je kunt inloggen met je @gebruikersnaam, je Sytue-adres, je mobiele nummer of je herstel-e-mailadres, altijd met hetzelfde wachtwoord. Het herstel-e-mailadres krijgt ook de link om het opnieuw in te stellen.',
  'recovery.phone': 'Mobiel nummer',
  'recovery.phone.hint': 'Bevestigd per sms bij het aanmaken van het account.',
  'recovery.email': 'Herstel-e-mailadres',
  'recovery.new': 'Nieuw herstel-e-mailadres',
  'recovery.send': 'Bevestigingslink sturen',
  'recovery.sent': 'Link verstuurd. Open hem vanuit dat adres om het te bevestigen.',
  'recovery.remove': 'Verwijderen',
  'recovery.removed': 'Herstel-e-mailadres verwijderd.',
  'recovery.invalid': 'Dat adres kan niet: het moet geldig zijn en buiten Sytue vallen.',
  'recovery.wrong_password': 'Het wachtwoord klopt niet.',
  'recovery.failed': 'Opslaan is niet gelukt. Probeer het zo opnieuw.',
  'recovery.password.hint': 'Voor elke wijziging op deze kaart is je huidige wachtwoord nodig.',
  'recovery.username.new': 'Nieuwe gebruikersnaam',
  'recovery.username.hint':
    'De oude blijft 30 dagen voor je gereserveerd, en je kunt hem eens per 30 dagen wijzigen.',
  'recovery.username.change': 'Gebruikersnaam wijzigen',
  'recovery.username.changed': 'Gebruikersnaam gewijzigd.',
  'recovery.username.invalid':
    'Die gebruikersnaam is ongeldig: gebruik 3 tot 64 letters, cijfers, punten of streepjes.',
  'recovery.username.taken': 'Die gebruikersnaam is niet beschikbaar.',
  'recovery.username.recent': 'Je hebt je gebruikersnaam minder dan 30 dagen geleden gewijzigd.',
  'recovery.username.is_address':
    'Je gebruikersnaam is je Sytue-adres en de mailbox kon niet worden verhuisd, dus er is niets veranderd.',
  'recovery.username.address_hint':
    'Je gebruikersnaam is je Sytue-adres: als je hem wijzigt, wijzigt je adres. Mail naar het oude adres blijft bij je aankomen en niemand anders kan het overnemen. Je kunt hem eens per 30 dagen wijzigen.',
  'recovery.username.address_changed':
    'Je adres is nu {address}. Mail naar het oude adres komt nog steeds bij je aan.',
  'recovery.phone.none': 'Nog geen mobiel nummer: voeg er een toe om er ook mee in te loggen.',
  'recovery.phone.new': 'Nieuw mobiel nummer',
  'recovery.phone.format': 'Met landcode, bijvoorbeeld +31 6 00000000.',
  'recovery.phone.send': 'Code versturen',
  'recovery.phone.sent': 'We hebben een code per sms naar {phone} gestuurd.',
  'recovery.phone.code': 'Code',
  'recovery.phone.confirm': 'Bevestigen',
  'recovery.phone.changed': 'Mobiel nummer opgeslagen.',
  'recovery.phone.invalid': 'Dat nummer is ongeldig: schrijf het met landcode.',
  'recovery.phone.same': 'Dat is al je mobiele nummer.',
  'recovery.phone.wait': 'Wacht een minuut voordat je een nieuwe code aanvraagt.',
  'recovery.phone.limit': 'Te veel codes aangevraagd. Probeer het later opnieuw.',
  'recovery.phone.code_wrong': 'De code klopt niet.',
  'recovery.phone.code_expired': 'De code is verlopen. Vraag een nieuwe aan.',
  'recovery.phone.has_account': 'Dat mobiele nummer hoort al bij een ander account.',
  'recovery.phone.unavailable':
    'Sms’jes kunnen nu niet worden verstuurd. Probeer het later opnieuw.',
  'delete.title': 'Mijn account verwijderen',
  'delete.hint':
    'Je inloggegevens en alles wat alleen van jou is, worden verwijderd; wat van je organisatie is, blijft daar. Gedurende 30 dagen kan het account worden hersteld.',
  'delete.link': 'Bekijk wat er wordt verwijderd en ga verder',
  'common.copy': 'Kopiëren',
  'common.save': 'Opslaan',
  'common.copied': 'Gekopieerd.',
  'common.copy_failed': 'Kopiëren is mislukt. Selecteer het en kopieer het handmatig.',
  'security.passkeys.added_on': 'Toegevoegd op {date}',
  'security.passkeys.last_used': 'Laatst gebruikt {time}',
  'security.passkeys.never_used': 'Nog niet gebruikt',
  'security.passkeys.rename': 'Naam wijzigen',
  'security.passkeys.rename_named': 'Naam van {name} wijzigen',
  'security.passkeys.rename_label': 'Nieuwe naam',
  'security.passkeys.rename_failed': 'De naam kon niet worden gewijzigd. Probeer het opnieuw.',
  'security.codes.print': 'Afdrukken',
  'security.password.suggest': 'Sterk wachtwoord voorstellen',
  'security.password.suggested':
    'Bewaar het in je wachtwoordbeheerder voordat je het wijzigt: je hebt het nodig om in te loggen.',
  'activity.title': 'Recente activiteit',
  'activity.hint':
    'Aanmeldingen en beveiligingswijzigingen van je account in de afgelopen {days} dagen, nieuwste eerst.',
  'activity.empty': 'Niets in de afgelopen {days} dagen.',
  'activity.failed': 'De recente activiteit kon niet worden geladen.',
  'activity.more': 'Alles tonen',
  'activity.not_you': 'Herken je iets niet? Wijzig je wachtwoord en sluit de open sessies.',
  'activity.change_password': 'Wachtwoord wijzigen',
  'activity.see_sessions': 'Open sessies bekijken',
  'activity.kind.signin': 'Aanmelding',
  'activity.kind.signin_locked': 'Aanmelden geblokkeerd na mislukte pogingen',
  'activity.kind.password_changed': 'Wachtwoord gewijzigd',
  'activity.kind.mfa_enabled': 'Verificatie in twee stappen ingeschakeld',
  'activity.kind.mfa_disabled': 'Verificatie in twee stappen uitgeschakeld',
  'activity.kind.recovery_codes': 'Nieuwe herstelcodes',
  'activity.kind.passkey_added': 'Toegangssleutel toegevoegd',
  'activity.kind.passkey_removed': 'Toegangssleutel verwijderd',
  'activity.kind.passkey_renamed': 'Toegangssleutel hernoemd',
  'activity.kind.app_password_created': 'App-wachtwoord gemaakt',
  'activity.kind.app_password_revoked': 'App-wachtwoord ingetrokken',
  'activity.kind.sessions_closed': 'Sessies gesloten',
  'activity.kind.device_trusted': 'Apparaat als vertrouwd gemarkeerd',
  'activity.kind.device_removed': 'Apparaat vergeten',
  'activity.kind.recovery_changed': 'Herstelopties gewijzigd',
  'activity.kind.username_changed': 'Gebruikersnaam gewijzigd',
  'activity.kind.other': 'Accountwijziging',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'In orde: {ok} van {total}',
  'checkup.unknown': 'Kon niet worden gecontroleerd: {what}',
  'checkup.ok.recuperacion': 'Je kunt weer inloggen als je je wachtwoord vergeet',
  'checkup.ok.sesiones': 'Geen sessies op andere apparaten',
  'checkup.ok.contrasenas_app': 'Geen app-wachtwoorden die 90 dagen ongebruikt zijn',
  'checkup.ok.dispositivos': 'Geen vertrouwde apparaten die 90 dagen niet zijn gezien',

  // --- Buscador del índice ---
  'search.label': 'Een instelling zoeken',
  'search.empty': 'Geen instelling gevonden.',
  'search.results': 'Gevonden instellingen: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Tonen: {field}',
  'password.caps': 'Caps Lock staat aan.',
  'password.unset':
    'Dit account heeft geen wachtwoord: je logt in met een passkey of via je organisatie.',
  'password.unknown':
    'We weten niet of het wachtwoord is gewijzigd. Probeer in te loggen met het nieuwe voordat je het opnieuw doet.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Niet-opgeslagen wijzigingen',
  'profile.discard': 'Wijzigingen verwerpen',
  'profile.email.hint_plain': 'Wijzigen is een apart proces.',
  'verify.pending':
    'Dit adres is nog niet geverifieerd: open de link in de e-mail die we je sturen.',
  'verify.send': 'De link opnieuw sturen',
  'verify.sent': 'Link verstuurd. Open hem in die mailbox en laad deze pagina opnieuw.',
  'verify.failed': 'De link kon niet worden verstuurd. Probeer het later opnieuw.',
  'verify.unknown':
    'We weten niet of de link is verstuurd. Kijk in je inbox voordat je een nieuwe vraagt.',

  // --- Tarjeta de contacto ---
  'card.title': 'Je contactkaart',
  'card.hint': 'Een bestand met je naam, functie en e-mailadres, om te geven aan wie je wilt.',
  'card.phone': 'Mijn mobiele nummer opnemen: {phone}',
  'card.download': '.vcf downloaden',

  // --- Encuadrar la foto ---
  'crop.title': 'Kader je foto af',
  'crop.hint':
    'Sleep de foto of gebruik de schuifregelaars, die ook met de pijltjestoetsen bewegen.',
  'crop.zoom': 'Vergroting',
  'crop.x': 'Horizontale positie',
  'crop.y': 'Verticale positie',
  'crop.use': 'Foto gebruiken',

  // --- Organizaciones ---
  'orgs.title': 'Je organisaties',
  'orgs.hint': 'Lid worden of vertrekken wordt geregeld door het beheer van de organisatie.',
  'orgs.in_use': 'In gebruik',
  'orgs.not_active': 'Niet actief',
  'orgs.personal': 'Persoonlijk account',
  'orgs.switch': 'Overstappen',
  'orgs.switch_named': 'Overstappen naar {org}',
  'orgs.switch_failed':
    'Overstappen naar de andere organisatie is niet gelukt. Probeer het opnieuw.',
  'orgs.failed': 'Je organisaties konden niet worden geladen.',
  'orgs.empty': 'Dit account hoort bij geen enkele organisatie.',
  'orgs.role.owner': 'Eigenaar',
  'orgs.role.admin': 'Beheerder',
  'orgs.role.member': 'Lid',
  'orgs.role.billing': 'Facturering',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Opslag',
  'storage.org_hint': 'Deze ruimte is van de hele organisatie en wordt daar beheerd.',
  'storage.failed': 'De gebruikte opslag kon niet worden geladen.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Details',
  'sessions.close_rest': 'De andere sessies sluiten',
  'sessions.close_rest_confirm':
    'Open sessies: {total}. Ze worden allemaal gesloten, behalve de sessie die je nu gebruikt.',
  'sessions.close_rest_done': 'Klaar: de andere sessies zijn gesloten.',
  'sessions.close_rest_failed': 'Ze zijn niet gesloten. Andere sessies die nog open zijn: {count}',
  'sessions.maybe_this': 'Lijkt deze browser te zijn',
  'sessions.how': 'Ingelogd met',
  'sessions.amr.org': 'Je organisatie',
  'sessions.expires': 'Verloopt',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'Voor het eerst gezien',
  'devices.last_seen': 'Voor het laatst gezien',
  'devices.forget_old': 'Vergeten wat 90 dagen niet is gezien',
  'devices.forget_old_confirm':
    'Apparaten die worden vergeten: {count}. Ze zijn niet meer vertrouwd en vragen weer om verificatie in twee stappen.',
  'devices.forget_old_kept': 'Blijven staan omdat ze op deze browser lijken: {device}',
  'cleanup.working': 'Bezig: {done} van {total}',
  'cleanup.done': 'Verwijderd: {done}',
  'cleanup.partial': 'Verwijderd: {done}. Nog te doen: {left}.',
  'cleanup.wait': 'Te veel verzoeken achter elkaar: je kunt over {seconds} s verder.',
  'cleanup.unknown': 'Er kwam geen antwoord, dus we weten niet of het is gelukt.',
  'cleanup.check': 'Opnieuw controleren',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Intrekken wat 90 dagen ongebruikt is',
  'app_passwords.revoke_old_confirm':
    'Wachtwoorden die worden ingetrokken: {count}. De apps die ze gebruiken, kunnen geen verbinding meer maken.',
  'connect.title': 'Verbindingsgegevens',
  'connect.hint': 'Wat de app vraagt naast dat wachtwoord. Beide mailservers gebruiken SSL/TLS.',
  'connect.failed': 'De verbindingsgegevens konden niet worden geladen.',
  'connect.user': 'Je adres (gebruikersnaam)',
  'connect.imap_host': 'Inkomende server (IMAP)',
  'connect.imap_port': 'Inkomende poort',
  'connect.smtp_host': 'Uitgaande server (SMTP)',
  'connect.smtp_port': 'Uitgaande poort',
  'connect.caldav': 'Agenda (CalDAV)',
  'connect.carddav': 'Contacten (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Resterende herstelcodes: {count}',
  'security.codes.low': 'Vraag nieuwe aan voordat ze op zijn.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filteren op type',
  'activity.filter.all': 'Alles',
  'activity.new_ip': 'IP-adres niet eerder gezien in deze lijst',
  'activity.export_hint': 'Rijen: {count}, met de datum, de gebeurtenis en het IP-adres.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Gebeurtenis',
  'activity.export': '.csv downloaden',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Dit was ik niet',
  'notme.sessions':
    'Begin hier: wie binnen is gekomen, wordt afgemeld en alleen jouw sessie blijft open.',
  'notme.devices':
    'Vink aan wat je niet herkent: een vertrouwd apparaat slaat de verificatie in twee stappen over.',
  'notme.apps':
    'Vink aan wat je niet herkent: ze openen je mail zonder verificatie in twee stappen, en je wachtwoord wijzigen trekt ze niet in.',
  'notme.second':
    'Controleer of verificatie in twee stappen aanstaat en of alles wat hier staat van jou is.',
  'notme.elsewhere':
    'Iets verwijderen of wijzigen doe je in het betreffende onderdeel. Als je terugkomt, ga je verder bij deze stap.',
  'notme.password':
    'Bewaar dit voor het laatst: als je het wijzigt, worden alle sessies gesloten, ook deze.',
  'notme.remove': 'Aangevinkte verwijderen',
};
