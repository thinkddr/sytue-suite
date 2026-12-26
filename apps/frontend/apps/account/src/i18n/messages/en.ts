/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo INGLÉS de Mi cuenta — es la FUENTE DE VERDAD: los otros cuatro
 * idiomas derivan su tipo de él, así que una clave nueva aquí rompe la
 * compilación de es/fr/de/it en vez de salir sin traducir.
 */
export const en = {
  'app.title': 'My account',
  'app.description': 'My account — profile, security and access for your Sytue account.',
  'app.lead': "Your profile, how you sign in and keep the account safe, and where it's in use.",

  // --- Revisión de seguridad ---
  'checkup.title': 'Security checkup',
  'checkup.all_good': 'All good: your account is well protected.',
  'checkup.dos_pasos': 'Two-step verification is off: your password alone opens the account.',
  'checkup.recuperacion':
    'Without a passkey or a recovery email outside Sytue, forgetting your password can lock you out: a Sytue mailbox doesn’t open until you sign in. Add either one; a passkey signs you in without a password.',
  'checkup.sesiones': 'Sessions open on other devices: {count}',
  'checkup.contrasenas_app': 'App passwords unused for 90 days: {count}',
  'checkup.dispositivos': 'Trusted devices not seen for 90 days: {count}',
  'checkup.turn_on': 'Turn on',
  'checkup.add': 'Add',
  'checkup.review': 'Review',

  // --- Perfil ---
  'profile.title': 'Profile',
  'profile.name': 'Display name',
  'profile.name.hint': 'How you appear across the suite.',
  'profile.username': 'Username',
  'profile.username.hint':
    'People from other organisations on Sytue One use it to find you, message you or call you.',
  'profile.email': 'Email address',
  'profile.email.hint': 'Verified. Changing it is a separate process.',
  'profile.save': 'Save changes',
  'profile.saving': 'Saving…',
  'profile.saved': 'Changes saved.',
  'profile.failed': 'Could not save your changes. Try again.',
  'profile.avatarChange': 'Change avatar',
  'profile.avatarAdd': 'Add an avatar',
  'profile.avatarPresets': 'Preset colours',
  'profile.avatarUpload': 'Upload a photo…',
  'profile.avatarRemove': 'Remove avatar',
  'photo.errorFormat': 'Unsupported format. Use JPEG, PNG, WebP or GIF.',
  'photo.errorProcess': 'The image could not be processed.',
  'photo.errorTooLarge': 'The image is too large even after optimising it.',
  'photo.errorRead': 'The image could not be read.',

  // --- Sesiones ---
  'sessions.title': 'Open sessions',
  'sessions.current': 'This device',
  'sessions.signed_in': 'Signed in {time}',
  'sessions.close_one': 'Close this session',
  'sessions.close_named': 'Close the session on {device}',
  'sessions.close_one_confirm':
    '{device} will be signed out and will have to sign in again to use your account.',
  'sessions.close_others': 'Close all sessions',
  'sessions.close_others_note': 'This one included: you will have to sign in again.',
  'sessions.close_all_confirm':
    'Every session will be closed, this one included. You will have to sign in again on every device.',
  'sessions.empty': 'No other sessions are open.',
  'sessions.failed': 'Could not load your sessions.',
  'common.loading': 'Loading…',
  'common.retry': 'Try again',

  // --- Dispositivos ---
  'devices.title': 'Devices',
  'devices.current': 'This device',
  'devices.trusted': 'Trusted',
  'devices.trust': 'Mark as trusted',
  'devices.forget': 'Forget this device',
  'devices.forget_named': 'Forget {device}',
  'devices.forget_confirm':
    '{device} will no longer be recognised and will lose its trusted status. Signing in from it again will count as a new device.',
  'devices.empty': 'No devices recognised yet.',
  'devices.failed': 'Could not load your devices.',
  'signature.title': 'Saved signature',
  'signature.help':
    'The signature you asked CertiPDF to remember when signing by hand. It is stored encrypted in your account.',
  'signature.empty':
    'You have no saved signature. When signing by hand in CertiPDF, tick «Remember my signature».',
  'signature.failed': 'Could not load your saved signature.',
  'signature.preview': 'Your saved signature',
  'signature.saved_on': 'Saved on {date}',
  'signature.delete': 'Delete saved signature',
  'signature.delete_confirm':
    'Your saved signature will be deleted. Documents you have already signed keep it; next time you sign by hand you will have to draw it again.',

  // --- Seguridad ---
  'security.title': 'Security',
  'security.failed': 'Something went wrong. Try again.',
  'security.too_many': 'Too many attempts. Wait a few minutes and try again.',
  'security.password.not_valid':
    'The new password doesn’t meet the requirements. Check the list and try again.',
  'security.mfa.not_verified': 'The code or the password isn’t correct.',
  'security.mfa.already_on':
    'The authenticator app is already on. Turn it off before setting it up again.',
  'security.mfa.code_wrong': 'That code isn’t correct. Check your device’s clock and try again.',
  'security.mfa.no_setup': 'There’s no setup in progress. Start again.',
  'security.mfa.not_on': 'The authenticator app isn’t on.',
  'security.session_expired': 'Your session has ended. Sign in again to continue.',
  'security.passkeys.only_way_in':
    'Your account has no password, so this passkey is your only way to sign in. Add another passkey before removing this one.',
  'security.mfa.required_by_org':
    'Your organization requires two-step verification, so you must always keep a way to complete it: an authenticator app or a passkey.',
  'security.passkeys.last_unlocks':
    'If this passkey is what opens your encrypted data, that data will stop opening on devices where it isn’t open already.',
  'security.passkeys.remove_last_confirm':
    'You will no longer be able to sign in with {name}. It’s your last passkey and you don’t use an authenticator app, so two-step verification will be turned off and your password alone will open the account again.',
  'security.mfa.passkeys_off_hint':
    'To turn it off, remove your passkeys below. With none left, your password alone will open the account again.',
  'security.mfa.disable_app_title': 'Remove the authenticator app?',
  'security.mfa.disable_warning_passkeys':
    'Your recovery codes will stop working. Two-step verification stays on with your passkeys. For actions that ask you to confirm it’s you, such as deleting the account, you’ll need a passkey that asks for a PIN, fingerprint or face.',
  'security.password.title': 'Password',
  'security.password.warning': 'Changing it signs you out everywhere, including here.',
  'security.password.current': 'Current password',
  'security.password.new': 'New password',
  'security.password.requirements': 'Requirements for the new password:',
  'security.password.req_length': {
    one: 'At least {count} character',
    other: 'At least {count} characters',
  },
  'security.password.req_complexity': 'Letters and at least one number',
  'security.password.req_different': 'Different from your current password',
  'security.password.req_met': 'Met',
  'security.password.req_pending': 'Not yet',
  'security.password.submit': 'Change password',
  'security.password.done': 'Password changed. All sessions were closed, including this one.',
  'security.password.signin_again': 'Sign in again',
  'security.mfa.title': 'Two-step verification',
  'security.mfa.off': 'Not set up. Your password alone opens the account.',
  'security.mfa.required':
    'This action requires two-step verification. Set it up below, then sign in again.',
  'security.mfa.on': 'On. You are asked for a code when you sign in.',
  'security.mfa.on_passkeys': 'On with your passkeys. You can also set up an authenticator app.',
  'security.mfa.enable': 'Set up',
  'security.mfa.scan': 'Scan this with your authenticator app.',
  'security.mfa.qr_alt': 'QR code for two-step verification setup',
  'security.mfa.manual': 'Or enter this key by hand:',
  'security.mfa.code': 'Code from the app',
  'security.mfa.confirm': 'Turn on',
  'security.mfa.disable': 'Turn off',
  'security.mfa.disable_hint': 'To turn it off, give a current code or your password.',
  'security.mfa.code_or_password': 'Code from the app',
  'security.mfa.new_codes': 'New recovery codes',
  'security.mfa.reautenticar':
    'Turning on two-step verification or getting new recovery codes is only possible shortly after signing in. Sign in again and try once more.',
  'security.codes.title': 'Recovery codes',
  'security.codes.once': 'Shown once. Save them somewhere safe: each one works a single time.',
  'security.codes.saved': 'I have saved them',
  'security.codes.regenerate_confirm':
    'Your current recovery codes will stop working straight away, including any you have printed or saved.',
  // D4: el TOTP activado después de la primera passkey de una cuenta SSO sustituye
  // sus códigos; el asistente lo dice (DosPasosWizard, replaced_recovery_codes).
  'security.codes.replaced':
    'These replace the recovery codes you already had: the previous ones no longer work, including any you have printed or saved.',
  'security.mfa.step.need': 'Before you start',
  'security.mfa.step.need.heading': 'What you need',
  'security.mfa.step.need.desc':
    'An authenticator app on your phone. It shows a new six-digit code every 30 seconds.',
  'security.mfa.step.need.apps_title': 'Any authenticator app works',
  'security.mfa.step.need.apps':
    'For example: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. If you do not have one, install it before you continue.',
  'security.mfa.step.need.next': 'Start',
  'security.mfa.step.scan': 'Scan',
  'security.mfa.step.scan.heading': 'Add your account to the app',
  'security.mfa.key_label': 'Setup key',
  'security.mfa.step.code': 'Code',
  'security.mfa.step.code.heading': 'Type the code from the app',
  'security.mfa.step.code.desc':
    'This checks that the app and your account agree before turning it on.',
  'security.mfa.code.hint': 'Six digits. If it changes while you type, use the new one.',
  'security.mfa.step.codes.heading': 'Save your recovery codes',
  'security.codes.copy': 'Copy all',
  'security.codes.copied': 'Codes copied.',
  'security.codes.copy_failed': 'Could not copy. Select the codes and copy them by hand.',
  'security.codes.download': 'Download .txt',
  'security.codes.file_title': 'Sytue recovery codes',
  'security.codes.file_account': 'Account: {account}',
  'security.codes.file_date': 'Created: {date}',
  'security.codes.file_note':
    'Each code works once. Keep this file somewhere safe, away from your phone.',
  'security.mfa.step.done': 'Done',
  'security.mfa.step.done.heading': 'Two-step verification is on',
  'security.mfa.step.done.desc':
    'Next time you sign in, you will be asked for a code from the app.',
  'security.mfa.passkey_tip.title': 'Add a passkey too',
  'security.mfa.passkey_tip':
    'A passkey lets you sign in with your fingerprint, face or screen lock, without typing codes.',
  'security.mfa.passkey_tip.action': 'Add a passkey',
  'security.mfa.close': 'Close',
  'security.mfa.disable_title': 'Turn off two-step verification?',
  'security.mfa.disable_warning': 'Your password alone will open the account again.',
  'common.cancel': 'Cancel',

  // --- Perfil: el resto de la ficha ---
  'profile.given_name': 'First name',
  'profile.family_name': 'Last name',
  'profile.job_title': 'Job title',
  'profile.department': 'Department',
  'profile.location': 'Location',
  'profile.locale': 'Language',
  'profile.locale.hint': 'Used across Sytue and in the messages we send you.',

  // --- Passkeys ---
  'security.passkeys.title': 'Passkeys',
  'security.passkeys.remove': 'Remove',
  'security.passkeys.remove_named': 'Remove {name}',
  'security.passkeys.remove_confirm': 'You will no longer be able to sign in with {name}.',
  'security.passkeys.unnamed': 'Unnamed key',

  // --- Contraseñas de aplicación ---
  'app_passwords.title': 'App passwords',
  'app_passwords.hint':
    'For mail apps that ask for a password. Each one works on its own and can be revoked without touching the others.',
  'app_passwords.label': 'What is it for',
  'app_passwords.label.hint': 'For example: laptop mail, phone.',
  'app_passwords.create': 'Create password',
  'app_passwords.revoke': 'Revoke',
  'app_passwords.revoke_named': 'Revoke {label}',
  'app_passwords.revoke_confirm':
    'Apps using {label} will no longer be able to sign in. This cannot be undone.',
  'app_passwords.empty': 'No app passwords yet.',
  'app_passwords.failed': 'Could not load your app passwords.',
  'app_passwords.unnamed': 'Unnamed',
  'app_passwords.once': 'Shown once. Copy it into the app now: it cannot be seen again.',
  'app_passwords.saved': 'I have copied it',
  'app_passwords.never_used': 'Never used',
  'app_passwords.last_used': 'Last used {date}',
  'app_passwords.reautenticar':
    'Creating an app password is only possible within five minutes of signing in. Sign in again and try once more.',

  // --- Perfil de configuración de Apple ---
  'profile.apple': 'Set up Mail and Calendar on Apple devices',
  'profile.apple.hint': 'Downloads a configuration profile for iPhone, iPad and Mac.',

  // --- Alta de passkeys ---
  'security.passkeys.hint':
    'Sign in with your fingerprint, face or a security key, without typing a password.',
  'security.passkeys.add': 'Add a passkey',
  'security.passkeys.adding': 'Waiting for your device…',
  'security.passkeys.name': 'Name it',
  'security.passkeys.name.hint': 'For example: this laptop, USB key.',
  'security.passkeys.duplicada': 'That key is already registered on this account.',
  'security.passkeys.no_soportado': 'This browser does not support passkeys.',
  'security.passkeys.error': 'The passkey could not be added. Try again.',
  'security.passkeys.reautenticar':
    'Adding or removing a passkey is only possible within five minutes of signing in. Sign in again and try once more.',
  // D4: la passkey se añadió, pero su autenticador no da PRF: sirve para entrar y
  // no abrirá los datos cifrados. Se dice en vez de dar el alta por buena sin más.
  'security.passkeys.sin_prf':
    'Passkey added. It works for signing in, but it cannot open your encrypted data: this authenticator or this browser does not support it. Add another one; the one on this device usually works.',
  // D4: los códigos de la primera passkey de una cuenta SSO (SeguridadCard).
  'security.passkeys.codes':
    'Your first passkey comes with recovery codes. If you lose your passkeys, enter one of them when Sytue ID asks you to confirm it’s you. They don’t unlock your encrypted data.',
  'security.passkeys.codes.continue': 'Continue',

  // --- Plan y almacenamiento (cuentas personales) ---
  'plan.title': 'Plan and storage',
  'plan.loading': 'Loading your plan…',
  'plan.free': 'Free plan',
  'plan.pro': 'Pro plan · 200 GB',
  'plan.enterprise': 'Enterprise plan · 1 TB · Premium Support',
  'plan.storage': 'Storage used',
  'plan.externalNote': 'Connected storage extends your Sytue capacity.',
  'plan.externalCapacity': 'Connected storage adds {capacity}.',
  'plan.externalUnknown': 'The provider does not report its capacity.',
  'plan.baseUsage': 'Sytue: {used} of {total}',
  'plan.paidUntil': 'Paid until',
  'plan.upgrade': 'Get more space',
  'plan.upgrade.hint':
    '200 GB for €5/User/Month (Pro) or 1 TB with Premium Support for €25/User/Month (Enterprise), for your mail, files, photos and documents. Cancel whenever you like.',
  'plan.upgrade.soon': 'Paid plans are coming soon; they cannot be purchased yet.',
  'plan.unavailable': 'Payments are not available on this installation yet.',
  'plan.error': 'We couldn’t load your plan. Try again in a moment.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Sign-in and recovery',
  'recovery.hint':
    'You can sign in with your @username, your Sytue address, your mobile number or your recovery email, always with the same password. The recovery email also receives the link to reset it.',
  'recovery.phone': 'Mobile number',
  'recovery.phone.hint': 'Verified by text message when the account was created.',
  'recovery.email': 'Recovery email',
  'recovery.new': 'New recovery email',
  'recovery.send': 'Send confirmation link',
  'recovery.sent': 'Link sent. Open it from that address to confirm it.',
  'recovery.remove': 'Remove',
  'recovery.removed': 'Recovery email removed.',
  'recovery.invalid': 'That address can’t be used: it must be a valid address outside Sytue.',
  'recovery.wrong_password': 'The password isn’t correct.',
  'recovery.failed': 'It couldn’t be saved. Try again in a moment.',
  'recovery.password.hint': 'Your current password is needed for any change on this card.',
  'recovery.username.new': 'New username',
  'recovery.username.hint':
    'The one you leave stays reserved for you for 30 days, and you can change it once every 30 days.',
  'recovery.username.change': 'Change username',
  'recovery.username.changed': 'Username changed.',
  'recovery.username.invalid':
    'That username is not valid: use 3 to 64 letters, numbers, dots or hyphens.',
  'recovery.username.taken': 'That username is not available.',
  'recovery.username.recent': 'You changed your username less than 30 days ago.',
  'recovery.username.is_address':
    'Your username is your Sytue address and its mailbox could not be moved, so nothing has changed.',
  'recovery.username.address_hint':
    'Your username is your Sytue address, so changing it changes your address. The old one keeps receiving your mail and nobody else can take it. You can change it once every 30 days.',
  'recovery.username.address_changed':
    'Your address is now {address}. Mail sent to the old one still reaches you.',
  'recovery.phone.none': 'No mobile number yet: add one to sign in with it.',
  'recovery.phone.new': 'New mobile number',
  'recovery.phone.format': 'With the country code, for example +34 600 000 000.',
  'recovery.phone.send': 'Send code',
  'recovery.phone.sent': 'We have sent a code by text message to {phone}.',
  'recovery.phone.code': 'Code',
  'recovery.phone.confirm': 'Confirm',
  'recovery.phone.changed': 'Mobile number saved.',
  'recovery.phone.invalid': 'That number is not valid: write it with its country code.',
  'recovery.phone.same': 'That is already your mobile number.',
  'recovery.phone.wait': 'Wait a minute before asking for another code.',
  'recovery.phone.limit': 'Too many codes requested. Try again later.',
  'recovery.phone.code_wrong': 'The code is not correct.',
  'recovery.phone.code_expired': 'The code has expired. Ask for a new one.',
  'recovery.phone.has_account': 'That mobile number already belongs to another account.',
  'recovery.phone.unavailable': 'Text messages are not available right now. Try again later.',
  'delete.title': 'Delete my account',
  'delete.hint':
    'Your sign-in details and everything that is yours alone are deleted; what belongs to your organisation stays with it. For 30 days it can be recovered.',
  'delete.link': 'See what is deleted and continue',
  'common.copy': 'Copy',
  'common.save': 'Save',
  'common.copied': 'Copied.',
  'common.copy_failed': 'Could not copy it. Select it and copy it by hand.',
  'security.passkeys.added_on': 'Added on {date}',
  'security.passkeys.last_used': 'Last used {time}',
  'security.passkeys.never_used': 'Not used yet',
  'security.passkeys.rename': 'Rename',
  'security.passkeys.rename_named': 'Rename {name}',
  'security.passkeys.rename_label': 'New name',
  'security.passkeys.rename_failed': 'The name could not be changed. Try again.',
  'security.codes.print': 'Print',
  'security.password.suggest': 'Suggest a strong password',
  'security.password.suggested':
    'Save it in your password manager before you change it: you will need it to sign in.',
  'activity.title': 'Recent activity',
  'activity.hint':
    'Sign-ins and security changes on your account in the last {days} days, newest first.',
  'activity.empty': 'Nothing in the last {days} days.',
  'activity.failed': 'Could not load your recent activity.',
  'activity.more': 'Show all',
  'activity.not_you':
    'Don’t recognise something? Change your password and close your open sessions.',
  'activity.change_password': 'Change password',
  'activity.see_sessions': 'See open sessions',
  'activity.kind.signin': 'Signed in',
  'activity.kind.signin_locked': 'Sign-in blocked after failed attempts',
  'activity.kind.password_changed': 'Password changed',
  'activity.kind.mfa_enabled': 'Two-step verification turned on',
  'activity.kind.mfa_disabled': 'Two-step verification turned off',
  'activity.kind.recovery_codes': 'New recovery codes',
  'activity.kind.passkey_added': 'Passkey added',
  'activity.kind.passkey_removed': 'Passkey removed',
  'activity.kind.passkey_renamed': 'Passkey renamed',
  'activity.kind.app_password_created': 'App password created',
  'activity.kind.app_password_revoked': 'App password revoked',
  'activity.kind.sessions_closed': 'Sessions closed',
  'activity.kind.device_trusted': 'Device marked as trusted',
  'activity.kind.device_removed': 'Device forgotten',
  'activity.kind.recovery_changed': 'Recovery options changed',
  'activity.kind.username_changed': 'Username changed',
  'activity.kind.other': 'Account change',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Correct: {ok} of {total}',
  'checkup.unknown': 'Could not be checked: {what}',
  'checkup.ok.recuperacion': 'You can get back in if you forget your password',
  'checkup.ok.sesiones': 'No sessions on other devices',
  'checkup.ok.contrasenas_app': 'No app passwords unused for 90 days',
  'checkup.ok.dispositivos': 'No trusted devices unseen for 90 days',

  // --- Buscador del índice ---
  'search.label': 'Find a setting',
  'search.empty': 'No setting matches.',
  'search.results': 'Settings found: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Show: {field}',
  'password.caps': 'Caps Lock is on.',
  'password.unset':
    'This account has no password: you sign in with a passkey or through your organisation.',
  'password.unknown':
    'We don’t know whether the password was changed. Try signing in with the new one before trying again.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Unsaved changes',
  'profile.discard': 'Discard changes',
  'profile.email.hint_plain': 'Changing it is a separate process.',
  'verify.pending': 'This address isn’t verified yet: open the link in the email we send you.',
  'verify.send': 'Send the link again',
  'verify.sent': 'Link sent. Open it from that mailbox and reload this page.',
  'verify.failed': 'The link could not be sent. Try again later.',
  'verify.unknown':
    'We don’t know whether the link was sent. Check your inbox before asking for another.',

  // --- Tarjeta de contacto ---
  'card.title': 'Your contact card',
  'card.hint': 'A file with your name, job title and email address, to give to whoever you like.',
  'card.phone': 'Include my mobile number: {phone}',
  'card.download': 'Download .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Frame your photo',
  'crop.hint': 'Drag the photo or use the sliders, which also move with the arrow keys.',
  'crop.zoom': 'Zoom',
  'crop.x': 'Horizontal position',
  'crop.y': 'Vertical position',
  'crop.use': 'Use photo',

  // --- Organizaciones ---
  'orgs.title': 'Your organisations',
  'orgs.hint': 'Joining or leaving one is handled by its administration.',
  'orgs.in_use': 'In use',
  'orgs.not_active': 'Not active',
  'orgs.personal': 'Personal account',
  'orgs.switch': 'Switch',
  'orgs.switch_named': 'Switch to {org}',
  'orgs.switch_failed': 'Could not switch organisation. Try again.',
  'orgs.failed': 'Could not load your organisations.',
  'orgs.empty': 'This account doesn’t belong to any organisation.',
  'orgs.role.owner': 'Owner',
  'orgs.role.admin': 'Administrator',
  'orgs.role.member': 'Member',
  'orgs.role.billing': 'Billing',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Storage',
  'storage.org_hint':
    'This space is shared by the whole organisation, and its administration manages it.',
  'storage.failed': 'Could not load the storage used.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Details',
  'sessions.close_rest': 'Close the other sessions',
  'sessions.close_rest_confirm':
    'Open sessions: {total}. All of them are closed except the one you are using now.',
  'sessions.close_rest_done': 'Done: the other sessions are closed.',
  'sessions.close_rest_failed': 'They have not been closed. Other sessions still open: {count}',
  'sessions.maybe_this': 'Looks like this browser',
  'sessions.how': 'Signed in with',
  'sessions.amr.org': 'Your organisation',
  'sessions.expires': 'Expires',
  'sessions.browser': 'Browser',
  'devices.first_seen': 'First seen',
  'devices.last_seen': 'Last seen',
  'devices.forget_old': 'Forget the ones not seen for 90 days',
  'devices.forget_old_confirm':
    'Devices that will be forgotten: {count}. They stop being trusted and will ask for two-step verification again.',
  'devices.forget_old_kept': 'Kept because they look like this browser: {device}',
  'cleanup.working': 'Working: {done} of {total}',
  'cleanup.done': 'Removed: {done}',
  'cleanup.partial': 'Removed: {done}. Still to do: {left}.',
  'cleanup.wait': 'Too many requests in a row: you can continue in {seconds} s.',
  'cleanup.unknown': 'No answer arrived, so we don’t know whether it was done.',
  'cleanup.check': 'Check again',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Revoke the ones unused for 90 days',
  'app_passwords.revoke_old_confirm':
    'Passwords that will be revoked: {count}. The apps that use them will stop connecting.',
  'connect.title': 'Connection details',
  'connect.hint': 'What the app asks for along with that password. Both mail servers use SSL/TLS.',
  'connect.failed': 'Could not load the connection details.',
  'connect.user': 'Your address (username)',
  'connect.imap_host': 'Incoming server (IMAP)',
  'connect.imap_port': 'Incoming port',
  'connect.smtp_host': 'Outgoing server (SMTP)',
  'connect.smtp_port': 'Outgoing port',
  'connect.caldav': 'Calendar (CalDAV)',
  'connect.carddav': 'Contacts (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Recovery codes left: {count}',
  'security.codes.low': 'Ask for new ones before you run out.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filter by type',
  'activity.filter.all': 'Everything',
  'activity.new_ip': 'IP address not seen before in this list',
  'activity.export_hint': 'Rows: {count}, with the date, the event and the IP address.',
  'activity.csv.date': 'Date',
  'activity.csv.event': 'Event',
  'activity.export': 'Download .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'It wasn’t me',
  'notme.sessions': 'Start here: this signs out whoever got in and leaves only you.',
  'notme.devices':
    'Tick the ones you don’t recognise: a trusted device skips two-step verification.',
  'notme.apps':
    'Tick the ones you don’t recognise: they open your mail without two-step verification, and changing your password does not revoke them.',
  'notme.second': 'Check that two-step verification is on and that everything listed is yours.',
  'notme.elsewhere':
    'Removing or changing something is done in its section. When you come back, you carry on from this step.',
  'notme.password': 'Leave this for last: changing it closes every session, including this one.',
  'notme.remove': 'Remove the ticked ones',
} as const;
