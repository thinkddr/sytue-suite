/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sv: AppCatalog<typeof en> = {
  'app.title': 'Mitt konto',
  'app.description': 'Mitt konto — profil, säkerhet och åtkomst för ditt Sytue-konto.',
  'app.lead': 'Din profil, hur du loggar in och skyddar kontot och var det är öppet.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Säkerhetskontroll',
  'checkup.all_good': 'Allt är i ordning: ditt konto är väl skyddat.',
  'checkup.dos_pasos': 'Tvåstegsverifiering är avstängd: bara ditt lösenord öppnar kontot.',
  'checkup.recuperacion':
    'Utan en nyckel eller en e-post för återställning utanför Sytue kan du bli utelåst om du glömmer lösenordet: en Sytue-brevlåda öppnas inte förrän du har loggat in. Lägg till någon av dem; med en nyckel loggar du in utan lösenord.',
  'checkup.sesiones': 'Öppna sessioner på andra enheter: {count}',
  'checkup.contrasenas_app': 'Applösenord oanvända i 90 dagar: {count}',
  'checkup.dispositivos': 'Betrodda enheter som inte setts på 90 dagar: {count}',
  'checkup.turn_on': 'Aktivera',
  'checkup.add': 'Lägg till',
  'checkup.review': 'Granska',

  'profile.title': 'Profil',
  'profile.name': 'Visningsnamn',
  'profile.name.hint': 'Så här visas du i hela sviten.',
  'profile.username': 'Användarnamn',
  'profile.username.hint':
    'Personer i andra organisationer på Sytue One använder det för att hitta dig, skriva till dig eller ringa dig.',
  'profile.email': 'E-postadress',
  'profile.email.hint': 'Verifierad. Att ändra den är en separat process.',
  'profile.save': 'Spara ändringar',
  'profile.saving': 'Sparar…',
  'profile.saved': 'Ändringarna har sparats.',
  'profile.failed': 'Dina ändringar kunde inte sparas. Försök igen.',
  'profile.avatarChange': 'Byt avatar',
  'profile.avatarAdd': 'Lägg till en avatar',
  'profile.avatarPresets': 'Förvalda färger',
  'profile.avatarUpload': 'Ladda upp en bild…',
  'profile.avatarRemove': 'Ta bort avatar',
  'photo.errorFormat': 'Formatet stöds inte. Använd JPEG, PNG, WebP eller GIF.',
  'photo.errorProcess': 'Bilden kunde inte bearbetas.',
  'photo.errorTooLarge': 'Bilden är för stor även efter optimering.',
  'photo.errorRead': 'Bilden kunde inte läsas.',
  'sessions.title': 'Öppna sessioner',
  'sessions.current': 'Den här enheten',
  'sessions.signed_in': 'Inloggad {time}',
  'sessions.close_one': 'Avsluta den här sessionen',
  'sessions.close_named': 'Avsluta sessionen på {device}',
  'sessions.close_one_confirm':
    '{device} loggas ut och måste logga in igen för att använda ditt konto.',
  'sessions.close_others': 'Avsluta alla sessioner',
  'sessions.close_others_note': 'Även den här: du måste logga in igen.',
  'sessions.close_all_confirm':
    'Alla sessioner avslutas, även den här. Du måste logga in igen på varje enhet.',
  'sessions.empty': 'Inga andra sessioner är öppna.',
  'sessions.failed': 'Dina sessioner kunde inte läsas in.',
  'common.loading': 'Läser in…',
  'common.retry': 'Försök igen',
  'devices.title': 'Enheter',
  'devices.current': 'Den här enheten',
  'devices.trusted': 'Betrodd',
  'devices.trust': 'Markera som betrodd',
  'devices.forget': 'Glöm den här enheten',
  'devices.forget_named': 'Glöm {device}',
  'devices.forget_confirm':
    '{device} känns inte längre igen och förlorar sin status som betrodd. En ny inloggning därifrån räknas som en ny enhet.',
  'devices.empty': 'Inga enheter har känts igen ännu.',
  'devices.failed': 'Dina enheter kunde inte läsas in.',
  'signature.title': 'Sparad signatur',
  'signature.help':
    'Signaturen du bad CertiPDF att komma ihåg när du signerade för hand. Den sparas krypterad i ditt konto.',
  'signature.empty':
    'Du har ingen sparad signatur. När du signerar för hand i CertiPDF, markera «Kom ihåg min signatur».',
  'signature.failed': 'Det gick inte att läsa in din sparade signatur.',
  'signature.preview': 'Din sparade signatur',
  'signature.saved_on': 'Sparad {date}',
  'signature.delete': 'Radera sparad signatur',
  'signature.delete_confirm':
    'Din sparade signatur raderas. Dokument du redan har signerat behåller den; nästa gång du signerar för hand måste du rita den igen.',
  'security.title': 'Säkerhet',
  'security.failed': 'Något gick fel. Försök igen.',
  'security.too_many': 'För många försök. Vänta några minuter och försök igen.',
  'security.password.not_valid':
    'Det nya lösenordet uppfyller inte kraven. Titta i listan och försök igen.',
  'security.mfa.not_verified': 'Koden eller lösenordet är inte rätt.',
  'security.mfa.already_on':
    'Autentiseringsappen är redan på. Stäng av den innan du konfigurerar den igen.',
  'security.mfa.code_wrong':
    'Den koden är inte rätt. Kontrollera klockan på enheten och försök igen.',
  'security.mfa.no_setup': 'Ingen konfiguration pågår. Börja om.',
  'security.mfa.not_on': 'Autentiseringsappen är inte på.',
  'security.session_expired': 'Din session har gått ut. Logga in igen för att fortsätta.',
  'security.passkeys.only_way_in':
    'Ditt konto har inget lösenord, så den här nyckeln är ditt enda sätt att logga in. Lägg till en nyckel till innan du tar bort den här.',
  'security.mfa.required_by_org':
    'Din organisation kräver tvåstegsverifiering, så du måste alltid ha ett sätt att slutföra den: autentiseringsappen eller en nyckel.',
  'security.passkeys.last_unlocks':
    'Om det är den här nyckeln som öppnar dina krypterade data slutar de att öppnas på enheter där de inte redan är öppna.',
  'security.passkeys.remove_last_confirm':
    'Du kan inte längre logga in med {name}. Det är din sista nyckel och du använder ingen autentiseringsapp, så tvåstegsverifieringen stängs av och lösenordet ensamt räcker igen för att öppna kontot.',
  'security.mfa.passkeys_off_hint':
    'Ta bort dina nycklar nedan för att stänga av den. Utan någon räcker lösenordet ensamt igen för att öppna kontot.',
  'security.mfa.disable_app_title': 'Ta bort autentiseringsappen?',
  'security.mfa.disable_warning_passkeys':
    'Återställningskoderna slutar gälla. Tvåstegsverifieringen förblir på med dina nycklar. För åtgärder där du måste bekräfta att det är du, som att radera kontot, behöver du en nyckel som ber om pinkod, fingeravtryck eller ansikte.',
  'security.password.title': 'Lösenord',
  'security.password.warning': 'Om du byter det loggas du ut överallt, även här.',
  'security.password.current': 'Nuvarande lösenord',
  'security.password.new': 'Nytt lösenord',
  'security.password.requirements': 'Krav på det nya lösenordet:',
  'security.password.req_length': { one: 'Minst {count} tecken', other: 'Minst {count} tecken' },
  'security.password.req_complexity': 'Bokstäver och minst en siffra',
  'security.password.req_different': 'Annat än det nuvarande lösenordet',
  'security.password.req_met': 'Uppfyllt',
  'security.password.req_pending': 'Inte än',
  'security.password.submit': 'Byt lösenord',
  'security.password.done': 'Lösenordet har bytts. Alla sessioner avslutades, även den här.',
  'security.password.signin_again': 'Logga in igen',
  'security.mfa.title': 'Tvåstegsverifiering',
  'security.mfa.off': 'Inte inställd. Enbart lösenordet öppnar kontot.',
  'security.mfa.required':
    'Den här åtgärden kräver tvåstegsverifiering. Konfigurera den nedan och logga sedan in igen.',
  'security.mfa.on': 'På. Du ombeds ange en kod när du loggar in.',
  'security.mfa.on_passkeys': 'På med dina nycklar. Du kan också konfigurera en autentiseringsapp.',
  'security.mfa.enable': 'Ställ in',
  'security.mfa.scan': 'Skanna det här med din autentiseringsapp.',
  'security.mfa.qr_alt': 'QR-kod för att konfigurera tvåstegsverifiering',
  'security.mfa.manual': 'Eller ange den här nyckeln för hand:',
  'security.mfa.code': 'Kod från appen',
  'security.mfa.confirm': 'Aktivera',
  'security.mfa.disable': 'Inaktivera',
  'security.mfa.disable_hint': 'För att inaktivera anger du en aktuell kod eller ditt lösenord.',
  'security.mfa.code_or_password': 'Kod från appen',
  'security.mfa.new_codes': 'Nya återställningskoder',
  'security.mfa.reautenticar':
    'Det går bara att aktivera tvåstegsverifiering eller skapa nya återställningskoder strax efter inloggningen. Logga in igen och försök en gång till.',
  'security.codes.title': 'Återställningskoder',
  'security.codes.once':
    'Visas en gång. Spara dem på ett säkert ställe: varje kod fungerar bara en gång.',
  'security.codes.saved': 'Jag har sparat dem',
  'security.codes.regenerate_confirm':
    'Dina nuvarande återställningskoder slutar fungera direkt, även de du har skrivit ut eller sparat.',
  'security.codes.replaced':
    'De ersätter återställningskoderna du redan hade: de tidigare slutar fungera, även de du har skrivit ut eller sparat.',
  'security.mfa.step.need': 'Innan du börjar',
  'security.mfa.step.need.heading': 'Det här behöver du',
  'security.mfa.step.need.desc':
    'En autentiseringsapp i telefonen. Den visar en ny sexsiffrig kod var 30:e sekund.',
  'security.mfa.step.need.apps_title': 'Alla autentiseringsappar fungerar',
  'security.mfa.step.need.apps':
    'Till exempel: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Har du ingen, installera en innan du fortsätter.',
  'security.mfa.step.need.next': 'Börja',
  'security.mfa.step.scan': 'Skanna',
  'security.mfa.step.scan.heading': 'Lägg till ditt konto i appen',
  'security.mfa.key_label': 'Konfigurationsnyckel',
  'security.mfa.step.code': 'Kod',
  'security.mfa.step.code.heading': 'Skriv koden från appen',
  'security.mfa.step.code.desc':
    'Det kontrollerar att appen och kontot stämmer överens innan det slås på.',
  'security.mfa.code.hint': 'Sex siffror. Byts den medan du skriver, använd den nya.',
  'security.mfa.step.codes.heading': 'Spara dina återställningskoder',
  'security.codes.copy': 'Kopiera alla',
  'security.codes.copied': 'Koderna har kopierats.',
  'security.codes.copy_failed':
    'Det gick inte att kopiera. Markera koderna och kopiera dem för hand.',
  'security.codes.download': 'Ladda ner .txt',
  'security.codes.file_title': 'Återställningskoder för Sytue',
  'security.codes.file_account': 'Konto: {account}',
  'security.codes.file_date': 'Skapade: {date}',
  'security.codes.file_note':
    'Varje kod fungerar en gång. Förvara filen på ett säkert ställe, skild från telefonen.',
  'security.mfa.step.done': 'Klart',
  'security.mfa.step.done.heading': 'Tvåstegsverifiering är på',
  'security.mfa.step.done.desc': 'Nästa gång du loggar in får du ange en kod från appen.',
  'security.mfa.passkey_tip.title': 'Lägg också till en nyckel',
  'security.mfa.passkey_tip':
    'Med en nyckel loggar du in med fingeravtryck, ansikte eller skärmlås, utan att skriva koder.',
  'security.mfa.passkey_tip.action': 'Lägg till en nyckel',
  'security.mfa.close': 'Stäng',
  'security.mfa.disable_title': 'Inaktivera tvåstegsverifiering?',
  'security.mfa.disable_warning': 'Då räcker lösenordet ensamt igen för att öppna kontot.',
  'common.cancel': 'Avbryt',
  'profile.given_name': 'Förnamn',
  'profile.family_name': 'Efternamn',
  'profile.job_title': 'Befattning',
  'profile.department': 'Avdelning',
  'profile.location': 'Plats',
  'profile.locale': 'Språk',
  'profile.locale.hint': 'Används i hela Sytue och i meddelandena vi skickar till dig.',
  'security.passkeys.title': 'Nycklar',
  'security.passkeys.remove': 'Ta bort',
  'security.passkeys.remove_named': 'Ta bort {name}',
  'security.passkeys.remove_confirm': 'Du kan inte längre logga in med {name}.',
  'security.passkeys.unnamed': 'Namnlös nyckel',
  'app_passwords.title': 'Applösenord',
  'app_passwords.hint':
    'För e-postappar som ber om ett lösenord. Varje lösenord fungerar för sig och kan återkallas utan att röra de andra.',
  'app_passwords.label': 'Vad är det till för',
  'app_passwords.label.hint': 'Till exempel: e-post på laptopen, telefonen.',
  'app_passwords.create': 'Skapa lösenord',
  'app_passwords.revoke': 'Återkalla',
  'app_passwords.revoke_named': 'Återkalla {label}',
  'app_passwords.revoke_confirm':
    'Appar som använder {label} kan inte längre logga in. Det går inte att ångra.',
  'app_passwords.empty': 'Inga applösenord ännu.',
  'app_passwords.failed': 'Dina applösenord kunde inte läsas in.',
  'app_passwords.unnamed': 'Namnlöst',
  'app_passwords.once': 'Visas en gång. Kopiera det till appen nu: det går inte att se igen.',
  'app_passwords.saved': 'Jag har kopierat det',
  'app_passwords.never_used': 'Aldrig använt',
  'app_passwords.last_used': 'Senast använt {date}',
  'app_passwords.reautenticar':
    'Det går bara att skapa ett applösenord inom fem minuter efter inloggningen. Logga in igen och försök en gång till.',
  'profile.apple': 'Ställ in Mail och Kalender på Apple-enheter',
  'profile.apple.hint': 'Laddar ned en konfigurationsprofil för iPhone, iPad och Mac.',
  'security.passkeys.hint':
    'Logga in med fingeravtryck, ansikte eller en säkerhetsnyckel, utan att skriva något lösenord.',
  'security.passkeys.add': 'Lägg till en nyckel',
  'security.passkeys.adding': 'Väntar på din enhet…',
  'security.passkeys.name': 'Ge den ett namn',
  'security.passkeys.name.hint': 'Till exempel: den här laptopen, USB-nyckel.',
  'security.passkeys.duplicada': 'Den nyckeln är redan registrerad på det här kontot.',
  'security.passkeys.no_soportado': 'Den här webbläsaren stöder inte nycklar.',
  'security.passkeys.error': 'Nyckeln kunde inte läggas till. Försök igen.',
  'security.passkeys.reautenticar':
    'Det går bara att lägga till eller ta bort en nyckel inom fem minuter efter inloggningen. Logga in igen och försök en gång till.',
  'security.passkeys.sin_prf':
    'Nyckeln har lagts till. Den fungerar för att logga in, men den kan inte öppna dina krypterade data: den här autentiseraren eller den här webbläsaren stöder det inte. Lägg till en annan; den på den här enheten brukar fungera.',
  'security.passkeys.codes':
    'Med din första nyckel följer återställningskoder. Om du tappar bort dina nycklar anger du en av dem när Sytue ID ber dig bekräfta att det är du. De låser inte upp dina krypterade data.',
  'security.passkeys.codes.continue': 'Fortsätt',
  'plan.title': 'Plan och lagring',
  'plan.loading': 'Läser in din plan…',
  'plan.free': 'Gratisplan',
  'plan.pro': 'Pro-plan · 200 GB',
  'plan.enterprise': 'Enterprise-plan · 1 TB · Premiumsupport',
  'plan.storage': 'Använd lagring',
  'plan.externalNote': 'Ansluten lagring utökar din lagringskapacitet i Sytue.',
  'plan.externalCapacity': 'Ansluten lagring lägger till {capacity}.',
  'plan.externalUnknown': 'Leverantören uppger inte lagringens kapacitet.',
  'plan.baseUsage': 'Sytue: {used} av {total}',
  'plan.paidUntil': 'Betald till',
  'plan.upgrade': 'Få mer utrymme',
  'plan.upgrade.hint':
    '200 GB för 5 €/Användare/Månad (Pro) eller 1 TB med premiumsupport för 25 €/Användare/Månad (Enterprise), för din e-post, dina filer, bilder och dokument. Avsluta när du vill.',
  'plan.upgrade.soon': 'Betalplaner kommer snart; de går inte att köpa ännu.',
  'plan.unavailable': 'Betalningar är inte tillgängliga i den här installationen ännu.',
  'plan.error': 'Vi kunde inte läsa in din plan. Försök igen om en stund.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Inloggning och återställning',
  'recovery.hint':
    'Du kan logga in med ditt @användarnamn, din Sytue-adress, ditt mobilnummer eller din e-post för återställning, alltid med samma lösenord. E-posten för återställning får också länken för att återställa det.',
  'recovery.phone': 'Mobilnummer',
  'recovery.phone.hint': 'Bekräftat via sms när kontot skapades.',
  'recovery.email': 'E-post för återställning',
  'recovery.new': 'Ny e-post för återställning',
  'recovery.send': 'Skicka bekräftelselänk',
  'recovery.sent': 'Länken har skickats. Öppna den från den adressen för att bekräfta den.',
  'recovery.remove': 'Ta bort',
  'recovery.removed': 'E-posten för återställning har tagits bort.',
  'recovery.invalid':
    'Den adressen kan inte användas: den måste vara giltig och ligga utanför Sytue.',
  'recovery.wrong_password': 'Lösenordet stämmer inte.',
  'recovery.failed': 'Det gick inte att spara. Försök igen om en stund.',
  'recovery.password.hint': 'Ditt nuvarande lösenord behövs för alla ändringar på det här kortet.',
  'recovery.username.new': 'Nytt användarnamn',
  'recovery.username.hint':
    'Det du lämnar är reserverat för dig i 30 dagar, och du kan byta det en gång var 30:e dag.',
  'recovery.username.change': 'Byt användarnamn',
  'recovery.username.changed': 'Användarnamnet är bytt.',
  'recovery.username.invalid':
    'Användarnamnet är ogiltigt: använd 3 till 64 bokstäver, siffror, punkter eller bindestreck.',
  'recovery.username.taken': 'Användarnamnet är inte ledigt.',
  'recovery.username.recent': 'Du bytte användarnamn för mindre än 30 dagar sedan.',
  'recovery.username.is_address':
    'Ditt användarnamn är din Sytue-adress och dess brevlåda kunde inte flyttas, så inget har ändrats.',
  'recovery.username.address_hint':
    'Ditt användarnamn är din Sytue-adress: byter du det byter du adress. Den gamla tar fortfarande emot din post och ingen annan kan ta över den. Du kan byta det en gång var 30:e dag.',
  'recovery.username.address_changed':
    'Din adress är nu {address}. Post till den gamla når dig fortfarande.',
  'recovery.phone.none':
    'Inget mobilnummer än: lägg till ett för att kunna logga in med det också.',
  'recovery.phone.new': 'Nytt mobilnummer',
  'recovery.phone.format': 'Med landsnummer, till exempel +46 70 000 00 00.',
  'recovery.phone.send': 'Skicka kod',
  'recovery.phone.sent': 'Vi har skickat en kod via sms till {phone}.',
  'recovery.phone.code': 'Kod',
  'recovery.phone.confirm': 'Bekräfta',
  'recovery.phone.changed': 'Mobilnumret är sparat.',
  'recovery.phone.invalid': 'Numret är ogiltigt: skriv det med landsnummer.',
  'recovery.phone.same': 'Det är redan ditt mobilnummer.',
  'recovery.phone.wait': 'Vänta en minut innan du ber om en ny kod.',
  'recovery.phone.limit': 'För många koder har begärts. Försök igen senare.',
  'recovery.phone.code_wrong': 'Koden är fel.',
  'recovery.phone.code_expired': 'Koden har gått ut. Be om en ny.',
  'recovery.phone.has_account': 'Mobilnumret tillhör redan ett annat konto.',
  'recovery.phone.unavailable': 'Det går inte att skicka sms just nu. Försök igen senare.',
  'delete.title': 'Radera mitt konto',
  'delete.hint':
    'Dina inloggningsuppgifter och allt som bara är ditt raderas; det som tillhör din organisation stannar där. I 30 dagar kan kontot återställas.',
  'delete.link': 'Se vad som raderas och fortsätt',
  'common.copy': 'Kopiera',
  'common.save': 'Spara',
  'common.copied': 'Kopierat.',
  'common.copy_failed': 'Det gick inte att kopiera. Markera texten och kopiera den för hand.',
  'security.passkeys.added_on': 'Tillagd {date}',
  'security.passkeys.last_used': 'Senast använd {time}',
  'security.passkeys.never_used': 'Inte använd än',
  'security.passkeys.rename': 'Byt namn',
  'security.passkeys.rename_named': 'Byt namn på {name}',
  'security.passkeys.rename_label': 'Nytt namn',
  'security.passkeys.rename_failed': 'Namnet kunde inte ändras. Försök igen.',
  'security.codes.print': 'Skriv ut',
  'security.password.suggest': 'Föreslå ett starkt lösenord',
  'security.password.suggested':
    'Spara det i din lösenordshanterare innan du byter: du behöver det för att logga in.',
  'activity.title': 'Senaste aktivitet',
  'activity.hint':
    'Inloggningar och säkerhetsändringar på ditt konto de senaste {days} dagarna, nyast först.',
  'activity.empty': 'Inget de senaste {days} dagarna.',
  'activity.failed': 'Det gick inte att läsa in den senaste aktiviteten.',
  'activity.more': 'Visa allt',
  'activity.not_you': 'Känner du inte igen något? Byt lösenord och stäng öppna sessioner.',
  'activity.change_password': 'Byt lösenord',
  'activity.see_sessions': 'Visa öppna sessioner',
  'activity.kind.signin': 'Inloggning',
  'activity.kind.signin_locked': 'Inloggning spärrad efter misslyckade försök',
  'activity.kind.password_changed': 'Lösenord ändrat',
  'activity.kind.mfa_enabled': 'Tvåstegsverifiering aktiverad',
  'activity.kind.mfa_disabled': 'Tvåstegsverifiering inaktiverad',
  'activity.kind.recovery_codes': 'Nya återställningskoder',
  'activity.kind.passkey_added': 'Nyckel tillagd',
  'activity.kind.passkey_removed': 'Nyckel borttagen',
  'activity.kind.passkey_renamed': 'Nyckel bytte namn',
  'activity.kind.app_password_created': 'Applösenord skapat',
  'activity.kind.app_password_revoked': 'Applösenord återkallat',
  'activity.kind.sessions_closed': 'Sessioner stängda',
  'activity.kind.device_trusted': 'Enheten markerad som betrodd',
  'activity.kind.device_removed': 'Enheten glömd',
  'activity.kind.recovery_changed': 'Återställningsalternativ ändrade',
  'activity.kind.username_changed': 'Användarnamn ändrat',
  'activity.kind.other': 'Kontoändring',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'I ordning: {ok} av {total}',
  'checkup.unknown': 'Kunde inte kontrolleras: {what}',
  'checkup.ok.recuperacion': 'Du kan komma in igen om du glömmer lösenordet',
  'checkup.ok.sesiones': 'Inga sessioner på andra enheter',
  'checkup.ok.contrasenas_app': 'Inga applösenord som varit oanvända i 90 dagar',
  'checkup.ok.dispositivos': 'Inga betrodda enheter som inte setts på 90 dagar',

  // --- Buscador del índice ---
  'search.label': 'Sök en inställning',
  'search.empty': 'Ingen inställning matchar.',
  'search.results': 'Hittade inställningar: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Visa: {field}',
  'password.caps': 'Caps Lock är på.',
  'password.unset':
    'Det här kontot har inget lösenord: du loggar in med en nyckel eller via din organisation.',
  'password.unknown':
    'Vi vet inte om lösenordet ändrades. Prova att logga in med det nya innan du försöker igen.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Osparade ändringar',
  'profile.discard': 'Släng ändringarna',
  'profile.email.hint_plain': 'Att ändra den är en separat process.',
  'verify.pending':
    'Den här adressen är inte verifierad än: öppna länken i mejlet som vi skickar till dig.',
  'verify.send': 'Skicka länken igen',
  'verify.sent': 'Länken har skickats. Öppna den i den brevlådan och ladda om sidan.',
  'verify.failed': 'Länken kunde inte skickas. Försök igen senare.',
  'verify.unknown': 'Vi vet inte om länken skickades. Titta i din inkorg innan du ber om en ny.',

  // --- Tarjeta de contacto ---
  'card.title': 'Ditt kontaktkort',
  'card.hint': 'En fil med ditt namn, din titel och din e-postadress, att ge till vem du vill.',
  'card.phone': 'Ta med mitt mobilnummer: {phone}',
  'card.download': 'Ladda ner .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Beskär fotot',
  'crop.hint': 'Dra fotot eller använd reglagen, som också flyttas med piltangenterna.',
  'crop.zoom': 'Förstoring',
  'crop.x': 'Horisontell position',
  'crop.y': 'Vertikal position',
  'crop.use': 'Använd fotot',

  // --- Organizaciones ---
  'orgs.title': 'Dina organisationer',
  'orgs.hint': 'Att gå med i eller lämna en organisation sköts av dess administration.',
  'orgs.in_use': 'Används',
  'orgs.not_active': 'Inte aktiv',
  'orgs.personal': 'Personligt konto',
  'orgs.switch': 'Byt',
  'orgs.switch_named': 'Byt till {org}',
  'orgs.switch_failed': 'Det gick inte att byta organisation. Försök igen.',
  'orgs.failed': 'Dina organisationer kunde inte läsas in.',
  'orgs.empty': 'Det här kontot tillhör ingen organisation.',
  'orgs.role.owner': 'Ägare',
  'orgs.role.admin': 'Administratör',
  'orgs.role.member': 'Medlem',
  'orgs.role.billing': 'Fakturering',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Lagring',
  'storage.org_hint': 'Utrymmet tillhör hela organisationen och sköts av dess administration.',
  'storage.failed': 'Det använda utrymmet kunde inte läsas in.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Detaljer',
  'sessions.close_rest': 'Avsluta de andra sessionerna',
  'sessions.close_rest_confirm': 'Öppna sessioner: {total}. Alla avslutas utom den du använder nu.',
  'sessions.close_rest_done': 'Klart: de andra sessionerna är avslutade.',
  'sessions.close_rest_failed':
    'De avslutades inte. Andra sessioner som fortfarande är öppna: {count}',
  'sessions.maybe_this': 'Verkar vara den här webbläsaren',
  'sessions.how': 'Inloggad med',
  'sessions.amr.org': 'Din organisation',
  'sessions.expires': 'Upphör',
  'sessions.browser': 'Webbläsare',
  'devices.first_seen': 'Sågs först',
  'devices.last_seen': 'Sågs senast',
  'devices.forget_old': 'Glöm de som inte setts på 90 dagar',
  'devices.forget_old_confirm':
    'Enheter som glöms: {count}. De är inte längre betrodda och kommer att begära tvåstegsverifiering igen.',
  'devices.forget_old_kept': 'Behålls eftersom de liknar den här webbläsaren: {device}',
  'cleanup.working': 'Pågår: {done} av {total}',
  'cleanup.done': 'Borttagna: {done}',
  'cleanup.partial': 'Borttagna: {done}. Kvar: {left}.',
  'cleanup.wait': 'För många förfrågningar i rad: du kan fortsätta om {seconds} s.',
  'cleanup.unknown': 'Inget svar kom, så vi vet inte om det blev gjort.',
  'cleanup.check': 'Kontrollera igen',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Återkalla de som varit oanvända i 90 dagar',
  'app_passwords.revoke_old_confirm':
    'Lösenord som återkallas: {count}. Apparna som använder dem kan inte längre ansluta.',
  'connect.title': 'Anslutningsuppgifter',
  'connect.hint':
    'Det som appen frågar efter utöver det lösenordet. Båda e-postservrarna använder SSL/TLS.',
  'connect.failed': 'Anslutningsuppgifterna kunde inte läsas in.',
  'connect.user': 'Din adress (användarnamn)',
  'connect.imap_host': 'Server för inkommande e-post (IMAP)',
  'connect.imap_port': 'Port för inkommande e-post',
  'connect.smtp_host': 'Server för utgående e-post (SMTP)',
  'connect.smtp_port': 'Port för utgående e-post',
  'connect.caldav': 'Kalender (CalDAV)',
  'connect.carddav': 'Kontakter (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Återställningskoder kvar: {count}',
  'security.codes.low': 'Be om nya innan de tar slut.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrera efter typ',
  'activity.filter.all': 'Allt',
  'activity.new_ip': 'IP-adress som inte setts tidigare i listan',
  'activity.export_hint': 'Rader: {count}, med datum, händelse och IP-adress.',
  'activity.csv.date': 'Datum',
  'activity.csv.event': 'Händelse',
  'activity.export': 'Ladda ner .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Det var inte jag',
  'notme.sessions': 'Börja här: den som tagit sig in loggas ut och bara din session är kvar.',
  'notme.devices':
    'Markera de du inte känner igen: en betrodd enhet hoppar över tvåstegsverifieringen.',
  'notme.apps':
    'Markera de du inte känner igen: de öppnar din e-post utan tvåstegsverifiering, och ett lösenordsbyte återkallar dem inte.',
  'notme.second': 'Kontrollera att tvåstegsverifieringen är på och att allt som visas här är ditt.',
  'notme.elsewhere':
    'Att ta bort eller ändra något gör du i respektive avsnitt. När du kommer tillbaka fortsätter du från det här steget.',
  'notme.password': 'Spara det till sist: ett byte avslutar alla sessioner, även den här.',
  'notme.remove': 'Ta bort markerade',
};
