/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fr: AppCatalog<typeof en> = {
  'app.title': 'Mon compte',
  'app.description': 'Mon compte — profil, sécurité et accès de votre compte Sytue.',
  'app.lead':
    'Votre profil, la façon dont vous vous connectez et protégez le compte, et où il est ouvert.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Contrôle de sécurité',
  'checkup.all_good': 'Tout va bien : votre compte est bien protégé.',
  'checkup.dos_pasos':
    'La validation en deux étapes est désactivée : votre mot de passe suffit pour entrer.',
  'checkup.recuperacion':
    'Sans clé d’accès ni e-mail de récupération hors de Sytue, oublier votre mot de passe peut vous laisser dehors : une boîte Sytue ne s’ouvre pas sans être connecté. Ajoutez l’un des deux ; avec une clé d’accès, vous vous connectez sans mot de passe.',
  'checkup.sesiones': 'Sessions ouvertes sur d’autres appareils : {count}',
  'checkup.contrasenas_app': 'Mots de passe d’application inutilisés depuis 90 jours : {count}',
  'checkup.dispositivos': 'Appareils de confiance non vus depuis 90 jours : {count}',
  'checkup.turn_on': 'Activer',
  'checkup.add': 'Ajouter',
  'checkup.review': 'Vérifier',

  'profile.title': 'Profil',
  'profile.name': 'Nom affiché',
  'profile.name.hint': 'Votre apparence dans toute la suite.',
  'profile.username': 'Nom d’utilisateur',
  'profile.username.hint':
    'Les personnes d’autres organisations sur Sytue One l’utilisent pour vous trouver, vous écrire ou vous appeler.',
  'profile.email': 'Adresse e-mail',
  'profile.email.hint': 'Vérifiée. La modifier est une autre démarche.',
  'profile.save': 'Enregistrer',
  'profile.saving': 'Enregistrement…',
  'profile.saved': 'Modifications enregistrées.',
  'profile.failed': "Impossible d'enregistrer. Réessayez.",
  'profile.avatarChange': "Changer l'avatar",
  'profile.avatarAdd': 'Ajouter un avatar',
  'profile.avatarPresets': 'Couleurs prédéfinies',
  'profile.avatarUpload': 'Importer une photo…',
  'profile.avatarRemove': "Supprimer l'avatar",
  'photo.errorFormat': 'Format non pris en charge. Utilisez JPEG, PNG, WebP ou GIF.',
  'photo.errorProcess': 'Impossible de traiter l’image.',
  'photo.errorTooLarge': 'L’image est trop lourde, même après optimisation.',
  'photo.errorRead': 'Impossible de lire l’image.',

  // --- Sesiones ---
  'sessions.title': 'Sessions ouvertes',
  'sessions.current': 'Cet appareil',
  'sessions.signed_in': 'Connecté {time}',
  'sessions.close_one': 'Fermer cette session',
  'sessions.close_named': 'Fermer la session sur {device}',
  'sessions.close_one_confirm':
    '{device} sera déconnecté et devra se reconnecter pour accéder à votre compte.',
  'sessions.close_others': 'Fermer toutes les sessions',
  'sessions.close_others_note': 'Celle-ci comprise : vous devrez vous reconnecter.',
  'sessions.close_all_confirm':
    'Toutes les sessions seront fermées, y compris celle-ci. Vous devrez vous reconnecter sur chaque appareil.',
  'sessions.empty': 'Aucune autre session ouverte.',
  'sessions.failed': 'Impossible de charger les sessions.',
  'common.loading': 'Chargement…',
  'common.retry': 'Réessayer',

  // --- Dispositivos ---
  'devices.title': 'Appareils',
  'devices.current': 'Cet appareil',
  'devices.trusted': 'De confiance',
  'devices.trust': 'Marquer comme fiable',
  'devices.forget': 'Oublier cet appareil',
  'devices.forget_named': 'Oublier {device}',
  'devices.forget_confirm':
    '{device} ne sera plus reconnu et perdra son statut de confiance. Une nouvelle connexion depuis cet appareil le traitera comme un nouvel appareil.',
  'devices.empty': 'Aucun appareil reconnu pour le moment.',
  'devices.failed': 'Impossible de charger les appareils.',
  'signature.title': 'Signature enregistrée',
  'signature.help':
    'La signature que vous avez demandé à CertiPDF de mémoriser en signant à la main. Elle est stockée chiffrée dans votre compte.',
  'signature.empty':
    'Vous n’avez aucune signature enregistrée. En signant à la main dans CertiPDF, cochez «Mémoriser ma signature».',
  'signature.failed': 'Impossible de charger votre signature enregistrée.',
  'signature.preview': 'Votre signature enregistrée',
  'signature.saved_on': 'Enregistrée le {date}',
  'signature.delete': 'Supprimer la signature enregistrée',
  'signature.delete_confirm':
    'Votre signature enregistrée sera supprimée. Les documents déjà signés la conservent ; la prochaine fois que vous signerez à la main, il faudra la redessiner.',

  // --- Seguridad ---
  'security.title': 'Sécurité',
  'security.failed': 'Une erreur est survenue. Réessayez.',
  'security.too_many': 'Trop de tentatives. Patientez quelques minutes et réessayez.',
  'security.password.not_valid':
    'Le nouveau mot de passe ne remplit pas les conditions. Vérifiez la liste et réessayez.',
  'security.mfa.not_verified': 'Le code ou le mot de passe est incorrect.',
  'security.mfa.already_on':
    "L'application d'authentification est déjà activée. Désactivez-la avant de la configurer à nouveau.",
  'security.mfa.code_wrong':
    "Ce code est incorrect. Vérifiez l'heure de votre appareil et réessayez.",
  'security.mfa.no_setup': "Aucune configuration n'est en cours. Recommencez.",
  'security.mfa.not_on': "L'application d'authentification n'est pas activée.",
  'security.session_expired': 'Votre session a pris fin. Reconnectez-vous pour continuer.',
  'security.passkeys.only_way_in':
    "Votre compte n'a pas de mot de passe : cette clé d'accès est votre seul moyen de vous connecter. Ajoutez une autre clé d'accès avant de supprimer celle-ci.",
  'security.mfa.required_by_org':
    "Votre organisation exige la validation en deux étapes : vous devez toujours garder un moyen de l'effectuer, l'application d'authentification ou une clé d'accès.",
  'security.passkeys.last_unlocks':
    "Si c'est cette clé qui ouvre vos données chiffrées, elles ne s'ouvriront plus sur les appareils où elles ne sont pas déjà ouvertes.",
  'security.passkeys.remove_last_confirm':
    "Vous ne pourrez plus vous connecter avec {name}. C'est votre dernière clé d'accès et vous n'utilisez pas d'application d'authentification : la validation en deux étapes sera désactivée et votre mot de passe suffira de nouveau pour ouvrir le compte.",
  'security.mfa.passkeys_off_hint':
    "Pour la désactiver, supprimez vos clés d'accès ci-dessous. Sans aucune, votre mot de passe suffira de nouveau pour ouvrir le compte.",
  'security.mfa.disable_app_title': "Supprimer l'application d'authentification ?",
  'security.mfa.disable_warning_passkeys':
    "Les codes de secours ne seront plus valables. La validation en deux étapes reste activée avec vos clés d'accès. Pour les actions qui demandent de confirmer votre identité, comme supprimer le compte, il vous faudra une clé qui demande un code PIN, une empreinte ou votre visage.",
  'security.password.title': 'Mot de passe',
  'security.password.warning': 'Le changer ferme la session partout, ici compris.',
  'security.password.current': 'Mot de passe actuel',
  'security.password.new': 'Nouveau mot de passe',
  'security.password.requirements': 'Exigences pour le nouveau mot de passe :',
  'security.password.req_length': {
    one: 'Au moins {count} caractère',
    other: 'Au moins {count} caractères',
  },
  'security.password.req_complexity': 'Des lettres et au moins un chiffre',
  'security.password.req_different': 'Différent du mot de passe actuel',
  'security.password.req_met': 'Respecté',
  'security.password.req_pending': 'Pas encore',
  'security.password.submit': 'Changer le mot de passe',
  'security.password.done':
    'Mot de passe changé. Toutes les sessions ont été fermées, celle-ci comprise.',
  'security.password.signin_again': 'Se reconnecter',
  'security.mfa.title': 'Validation en deux étapes',
  'security.mfa.off': 'Non configurée. Votre mot de passe seul ouvre le compte.',
  'security.mfa.required':
    'Cette opération nécessite la validation en deux étapes. Configurez-la ci-dessous, puis reconnectez-vous.',
  'security.mfa.on': 'Activée. Un code vous est demandé à la connexion.',
  'security.mfa.on_passkeys':
    "Activée avec vos clés d'accès. Vous pouvez aussi configurer une application d'authentification.",
  'security.mfa.enable': 'Configurer',
  'security.mfa.scan': "Scannez ceci avec votre application d'authentification.",
  'security.mfa.qr_alt': 'Code QR de configuration de la validation en deux étapes',
  'security.mfa.manual': 'Ou saisissez cette clé à la main :',
  'security.mfa.code': "Code de l'application",
  'security.mfa.confirm': 'Activer',
  'security.mfa.disable': 'Désactiver',
  'security.mfa.disable_hint':
    'Pour la désactiver, saisissez un code valide ou votre mot de passe.',
  'security.mfa.code_or_password': "Code de l'application",
  'security.mfa.new_codes': 'Nouveaux codes de secours',
  'security.mfa.reautenticar':
    'Activer la validation en deux étapes ou générer de nouveaux codes de récupération n’est possible que peu après la connexion. Reconnectez-vous et recommencez.',
  'security.codes.title': 'Codes de secours',
  'security.codes.once':
    'Affichés une seule fois. Gardez-les en lieu sûr : chacun ne sert qu’une fois.',
  'security.codes.saved': 'Je les ai enregistrés',
  'security.codes.regenerate_confirm':
    'Vos codes de secours actuels cesseront de fonctionner immédiatement, y compris ceux que vous avez imprimés ou enregistrés.',
  'security.codes.replaced':
    'Ils remplacent les codes de secours que vous aviez déjà : les précédents ne fonctionnent plus, y compris ceux que vous avez imprimés ou enregistrés.',
  'security.mfa.step.need': 'Avant de commencer',
  'security.mfa.step.need.heading': 'Ce dont vous avez besoin',
  'security.mfa.step.need.desc':
    'Une application d’authentification sur votre téléphone. Elle affiche un nouveau code à six chiffres toutes les 30 secondes.',
  'security.mfa.step.need.apps_title': 'Toute application d’authentification convient',
  'security.mfa.step.need.apps':
    'Par exemple : Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Si vous n’en avez pas, installez-en une avant de continuer.',
  'security.mfa.step.need.next': 'Commencer',
  'security.mfa.step.scan': 'Scanner',
  'security.mfa.step.scan.heading': 'Ajoutez votre compte à l’application',
  'security.mfa.key_label': 'Clé de configuration',
  'security.mfa.step.code': 'Code',
  'security.mfa.step.code.heading': 'Saisissez le code de l’application',
  'security.mfa.step.code.desc':
    'Cela vérifie que l’application et votre compte concordent avant l’activation.',
  'security.mfa.code.hint': 'Six chiffres. S’il change pendant la saisie, utilisez le nouveau.',
  'security.mfa.step.codes.heading': 'Enregistrez vos codes de secours',
  'security.codes.copy': 'Tout copier',
  'security.codes.copied': 'Codes copiés.',
  'security.codes.copy_failed': 'Copie impossible. Sélectionnez les codes et copiez-les à la main.',
  'security.codes.download': 'Télécharger le .txt',
  'security.codes.file_title': 'Codes de secours Sytue',
  'security.codes.file_account': 'Compte : {account}',
  'security.codes.file_date': 'Créés le : {date}',
  'security.codes.file_note':
    'Chaque code ne sert qu’une fois. Conservez ce fichier en lieu sûr, loin de votre téléphone.',
  'security.mfa.step.done': 'Terminé',
  'security.mfa.step.done.heading': 'La validation en deux étapes est activée',
  'security.mfa.step.done.desc':
    'À votre prochaine connexion, un code de l’application vous sera demandé.',
  'security.mfa.passkey_tip.title': 'Ajoutez aussi une clé d’accès',
  'security.mfa.passkey_tip':
    'Une clé d’accès permet de vous connecter avec votre empreinte, votre visage ou le verrouillage de l’écran, sans saisir de code.',
  'security.mfa.passkey_tip.action': 'Ajouter une clé d’accès',
  'security.mfa.close': 'Fermer',
  'security.mfa.disable_title': 'Désactiver la validation en deux étapes ?',
  'security.mfa.disable_warning': 'Votre mot de passe suffira de nouveau pour ouvrir le compte.',
  'common.cancel': 'Annuler',

  // --- Perfil: el resto de la ficha ---
  'profile.given_name': 'Prénom',
  'profile.family_name': 'Nom',
  'profile.job_title': 'Fonction',
  'profile.department': 'Service',
  'profile.location': 'Lieu',
  'profile.locale': 'Langue',
  'profile.locale.hint':
    'Utilisée dans toute la suite et dans les messages que nous vous envoyons.',

  // --- Passkeys ---
  'security.passkeys.title': "Clés d'accès",
  'security.passkeys.remove': 'Retirer',
  'security.passkeys.remove_named': 'Retirer {name}',
  'security.passkeys.remove_confirm': 'Vous ne pourrez plus vous connecter avec {name}.',
  'security.passkeys.unnamed': 'Clé sans nom',

  // --- Contraseñas de aplicación ---
  'app_passwords.title': "Mots de passe d'application",
  'app_passwords.hint':
    'Pour les applications de messagerie qui demandent un mot de passe. Chacun vaut seul et se révoque sans toucher aux autres.',
  'app_passwords.label': 'À quoi sert-il',
  'app_passwords.label.hint': 'Par exemple : messagerie du portable, téléphone.',
  'app_passwords.create': 'Créer un mot de passe',
  'app_passwords.revoke': 'Révoquer',
  'app_passwords.revoke_named': 'Révoquer {label}',
  'app_passwords.revoke_confirm':
    'Les applications qui utilisent {label} ne pourront plus se connecter. Cette action est irréversible.',
  'app_passwords.empty': "Aucun mot de passe d'application pour le moment.",
  'app_passwords.failed': "Impossible de charger les mots de passe d'application.",
  'app_passwords.unnamed': 'Sans nom',
  'app_passwords.once': 'Affiché une seule fois. Copiez-le maintenant : il ne sera plus visible.',
  'app_passwords.saved': "Je l'ai copié",
  'app_passwords.never_used': 'Jamais utilisé',
  'app_passwords.last_used': 'Dernière utilisation le {date}',
  'app_passwords.reautenticar':
    "Créer un mot de passe d'application n'est possible que dans les cinq minutes qui suivent la connexion. Reconnectez-vous et réessayez.",

  // --- Perfil de configuración de Apple ---
  'profile.apple': 'Configurer Mail et Calendrier sur les appareils Apple',
  'profile.apple.hint': 'Télécharge un profil de configuration pour iPhone, iPad et Mac.',

  // --- Alta de passkeys ---
  'security.passkeys.hint':
    'Connectez-vous avec votre empreinte, votre visage ou une clé de sécurité, sans mot de passe.',
  'security.passkeys.add': "Ajouter une clé d'accès",
  'security.passkeys.adding': 'En attente de votre appareil…',
  'security.passkeys.name': 'Donnez-lui un nom',
  'security.passkeys.name.hint': 'Par exemple : ce portable, clé USB.',
  'security.passkeys.duplicada': 'Cette clé est déjà enregistrée sur ce compte.',
  'security.passkeys.no_soportado': "Ce navigateur ne prend pas en charge les clés d'accès.",
  'security.passkeys.error': "La clé n'a pas pu être ajoutée. Réessayez.",
  'security.passkeys.reautenticar':
    "Ajouter ou retirer une clé d'accès n'est possible que dans les cinq minutes qui suivent la connexion. Reconnectez-vous et réessayez.",
  'security.passkeys.sin_prf':
    "Clé d'accès ajoutée. Elle permet de se connecter, mais elle ne peut pas ouvrir vos données chiffrées : cet authentificateur ou ce navigateur ne le permet pas. Ajoutez-en une autre ; celle de cet appareil convient généralement.",
  'security.passkeys.codes':
    'Votre première clé d’accès s’accompagne de codes de récupération. Si vous perdez vos clés d’accès, saisissez l’un d’eux quand Sytue ID vous demande de confirmer votre identité. Ils ne déverrouillent pas vos données chiffrées.',
  'security.passkeys.codes.continue': 'Continuer',

  // --- Plan y almacenamiento (cuentas personales) ---
  'plan.title': 'Forfait et stockage',
  'plan.loading': 'Chargement de votre forfait…',
  'plan.free': 'Forfait gratuit',
  'plan.pro': 'Forfait Pro · 200 Go',
  'plan.enterprise': 'Forfait Enterprise · 1 To · Support Premium',
  'plan.storage': 'Espace utilisé',
  'plan.externalNote': 'Le stockage connecté augmente votre capacité Sytue.',
  'plan.externalCapacity': 'Le stockage connecté ajoute {capacity}.',
  'plan.externalUnknown': 'Le fournisseur ne communique pas sa capacité.',
  'plan.baseUsage': 'Sytue: {used} sur {total}',
  'plan.paidUntil': 'Payé jusqu’au',
  'plan.upgrade': 'Plus d’espace',
  'plan.upgrade.hint':
    '200 Go pour 5 €/Utilisateur/Mois (Pro) ou 1 To avec Support Premium pour 25 €/Utilisateur/Mois (Enterprise), pour vos e-mails, fichiers, photos et documents. Résiliable à tout moment.',
  'plan.upgrade.soon':
    'Les forfaits payants arrivent bientôt ; ils ne sont pas encore disponibles à l’achat.',
  'plan.unavailable': 'Les paiements ne sont pas encore disponibles sur cette installation.',
  'plan.error': 'Impossible de charger votre forfait. Réessayez dans un instant.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Connexion et récupération',
  'recovery.hint':
    'Vous pouvez vous connecter avec votre @nom d’utilisateur, votre adresse Sytue, votre numéro de mobile ou votre e-mail de récupération, toujours avec le même mot de passe. L’e-mail de récupération reçoit aussi le lien pour le réinitialiser.',
  'recovery.phone': 'Numéro de mobile',
  'recovery.phone.hint': 'Vérifié par SMS à la création du compte.',
  'recovery.email': 'E-mail de récupération',
  'recovery.new': 'Nouvel e-mail de récupération',
  'recovery.send': 'Envoyer le lien de confirmation',
  'recovery.sent': 'Lien envoyé. Ouvrez-le depuis cette adresse pour la confirmer.',
  'recovery.remove': 'Retirer',
  'recovery.removed': 'E-mail de récupération retiré.',
  'recovery.invalid':
    'Cette adresse ne convient pas : elle doit être valide et extérieure à Sytue.',
  'recovery.wrong_password': 'Le mot de passe n’est pas correct.',
  'recovery.failed': 'Impossible d’enregistrer. Réessayez dans un instant.',
  'recovery.password.hint':
    'Votre mot de passe actuel est nécessaire pour toute modification de cette carte.',
  'recovery.username.new': 'Nouveau nom d’utilisateur',
  'recovery.username.hint':
    'Celui que vous quittez vous reste réservé 30 jours, et vous pouvez le changer une fois tous les 30 jours.',
  'recovery.username.change': 'Changer de nom d’utilisateur',
  'recovery.username.changed': 'Nom d’utilisateur modifié.',
  'recovery.username.invalid':
    'Ce nom d’utilisateur n’est pas valide : utilisez de 3 à 64 lettres, chiffres, points ou tirets.',
  'recovery.username.taken': 'Ce nom d’utilisateur n’est pas disponible.',
  'recovery.username.recent': 'Vous avez changé votre nom d’utilisateur il y a moins de 30 jours.',
  'recovery.username.is_address':
    'Votre nom d’utilisateur est votre adresse Sytue et sa boîte n’a pas pu être déplacée : rien n’a changé.',
  'recovery.username.address_hint':
    'Votre nom d’utilisateur est votre adresse Sytue : le changer change votre adresse. L’ancienne continue de recevoir votre courrier et personne d’autre ne pourra la prendre. Vous pouvez le changer une fois tous les 30 jours.',
  'recovery.username.address_changed':
    'Votre adresse est désormais {address}. Le courrier envoyé à l’ancienne vous parvient toujours.',
  'recovery.phone.none':
    'Pas encore de numéro de mobile : ajoutez-en un pour vous connecter aussi avec.',
  'recovery.phone.new': 'Nouveau numéro de mobile',
  'recovery.phone.format': 'Avec l’indicatif du pays, par exemple +33 6 00 00 00 00.',
  'recovery.phone.send': 'Envoyer le code',
  'recovery.phone.sent': 'Nous avons envoyé un code par SMS au {phone}.',
  'recovery.phone.code': 'Code',
  'recovery.phone.confirm': 'Confirmer',
  'recovery.phone.changed': 'Numéro de mobile enregistré.',
  'recovery.phone.invalid': 'Ce numéro n’est pas valide : écrivez-le avec l’indicatif du pays.',
  'recovery.phone.same': 'C’est déjà votre numéro de mobile.',
  'recovery.phone.wait': 'Attendez une minute avant de demander un autre code.',
  'recovery.phone.limit': 'Trop de codes demandés. Réessayez plus tard.',
  'recovery.phone.code_wrong': 'Le code n’est pas correct.',
  'recovery.phone.code_expired': 'Le code a expiré. Demandez-en un autre.',
  'recovery.phone.has_account': 'Ce numéro de mobile appartient déjà à un autre compte.',
  'recovery.phone.unavailable':
    'Les SMS ne sont pas disponibles pour le moment. Réessayez plus tard.',
  'delete.title': 'Supprimer mon compte',
  'delete.hint':
    'Vos identifiants et tout ce qui n’appartient qu’à vous sont supprimés ; ce qui appartient à votre organisation y reste. Le compte peut être récupéré pendant 30 jours.',
  'delete.link': 'Voir ce qui est supprimé et continuer',
  'common.copy': 'Copier',
  'common.save': 'Enregistrer',
  'common.copied': 'Copié.',
  'common.copy_failed': 'Impossible de copier. Sélectionnez-le et copiez-le à la main.',
  'security.passkeys.added_on': 'Ajoutée le {date}',
  'security.passkeys.last_used': 'Dernière utilisation {time}',
  'security.passkeys.never_used': 'Pas encore utilisée',
  'security.passkeys.rename': 'Renommer',
  'security.passkeys.rename_named': 'Renommer {name}',
  'security.passkeys.rename_label': 'Nouveau nom',
  'security.passkeys.rename_failed': 'Impossible de changer le nom. Réessayez.',
  'security.codes.print': 'Imprimer',
  'security.password.suggest': 'Suggérer un mot de passe robuste',
  'security.password.suggested':
    'Enregistrez-le dans votre gestionnaire de mots de passe avant de le changer : il vous servira à vous connecter.',
  'activity.title': 'Activité récente',
  'activity.hint':
    'Les connexions et changements de sécurité de votre compte des {days} derniers jours, les plus récents d’abord.',
  'activity.empty': 'Rien au cours des {days} derniers jours.',
  'activity.failed': 'Impossible de charger l’activité récente.',
  'activity.more': 'Tout afficher',
  'activity.not_you':
    'Vous ne reconnaissez pas quelque chose ? Changez votre mot de passe et fermez les sessions ouvertes.',
  'activity.change_password': 'Changer le mot de passe',
  'activity.see_sessions': 'Voir les sessions ouvertes',
  'activity.kind.signin': 'Connexion',
  'activity.kind.signin_locked': 'Connexion bloquée après des tentatives échouées',
  'activity.kind.password_changed': 'Mot de passe changé',
  'activity.kind.mfa_enabled': 'Validation en deux étapes activée',
  'activity.kind.mfa_disabled': 'Application d’authentification supprimée',
  'activity.kind.recovery_codes': 'Nouveaux codes de récupération',
  'activity.kind.passkey_added': 'Clé d’accès ajoutée',
  'activity.kind.passkey_removed': 'Clé d’accès retirée',
  'activity.kind.passkey_renamed': 'Clé d’accès renommée',
  'activity.kind.app_password_created': 'Mot de passe d’application créé',
  'activity.kind.app_password_revoked': 'Mot de passe d’application révoqué',
  'activity.kind.sessions_closed': 'Sessions fermées',
  'activity.kind.device_trusted': 'Appareil marqué comme fiable',
  'activity.kind.device_removed': 'Appareil oublié',
  'activity.kind.recovery_changed': 'Options de récupération modifiées',
  'activity.kind.username_changed': 'Nom d’utilisateur changé',
  'activity.kind.other': 'Modification du compte',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Points corrects : {ok} sur {total}',
  'checkup.unknown': 'Impossible à vérifier : {what}',
  'checkup.ok.recuperacion': 'Vous pouvez vous reconnecter si vous oubliez votre mot de passe',
  'checkup.ok.sesiones': 'Aucune session sur d’autres appareils',
  'checkup.ok.contrasenas_app': 'Aucun mot de passe d’application inutilisé depuis 90 jours',
  'checkup.ok.dispositivos': 'Aucun appareil de confiance non vu depuis 90 jours',

  // --- Buscador del índice ---
  'search.label': 'Rechercher un réglage',
  'search.empty': 'Aucun réglage ne correspond.',
  'search.results': 'Réglages trouvés : {count}',

  // --- Campos de contraseña ---
  'password.show': 'Afficher : {field}',
  'password.caps': 'Le verrouillage des majuscules est activé.',
  'password.unset':
    'Ce compte n’a pas de mot de passe : la connexion se fait avec une clé d’accès ou par votre organisation.',
  'password.unknown':
    'Nous ne savons pas si le mot de passe a été modifié. Essayez de vous connecter avec le nouveau avant de recommencer.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Modifications non enregistrées',
  'profile.discard': 'Annuler les modifications',
  'profile.email.hint_plain': 'La modifier est une autre démarche.',
  'verify.pending':
    'Cette adresse n’est pas encore vérifiée : ouvrez le lien de l’e-mail que nous vous envoyons.',
  'verify.send': 'Renvoyer le lien',
  'verify.sent': 'Lien envoyé. Ouvrez-le depuis cette boîte, puis rechargez cette page.',
  'verify.failed': 'Le lien n’a pas pu être envoyé. Réessayez plus tard.',
  'verify.unknown':
    'Nous ne savons pas si le lien a été envoyé. Regardez dans votre messagerie avant d’en demander un autre.',

  // --- Tarjeta de contacto ---
  'card.title': 'Votre carte de contact',
  'card.hint':
    'Un fichier avec votre nom, votre fonction et votre adresse e-mail, à donner à qui vous voulez.',
  'card.phone': 'Inclure mon numéro de mobile : {phone}',
  'card.download': 'Télécharger le .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Cadrer la photo',
  'crop.hint':
    'Faites glisser la photo ou utilisez les curseurs, qui se déplacent aussi avec les touches fléchées.',
  'crop.zoom': 'Agrandissement',
  'crop.x': 'Position horizontale',
  'crop.y': 'Position verticale',
  'crop.use': 'Utiliser la photo',

  // --- Organizaciones ---
  'orgs.title': 'Vos organisations',
  'orgs.hint': 'Son administration gère les arrivées et les départs.',
  'orgs.in_use': 'En cours d’utilisation',
  'orgs.not_active': 'Inactive',
  'orgs.personal': 'Compte personnel',
  'orgs.switch': 'Changer',
  'orgs.switch_named': 'Changer pour {org}',
  'orgs.switch_failed': 'Impossible de changer d’organisation. Réessayez.',
  'orgs.failed': 'Impossible de charger vos organisations.',
  'orgs.empty': 'Ce compte n’appartient à aucune organisation.',
  'orgs.role.owner': 'Propriétaire',
  'orgs.role.admin': 'Administrateur',
  'orgs.role.member': 'Membre',
  'orgs.role.billing': 'Facturation',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Stockage',
  'storage.org_hint':
    'Cet espace est celui de toute l’organisation, et son administration le gère.',
  'storage.failed': 'Impossible de charger l’espace utilisé.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Détails',
  'sessions.close_rest': 'Fermer les autres sessions',
  'sessions.close_rest_confirm':
    'Sessions ouvertes : {total}. Toutes sont fermées, sauf celle que vous utilisez en ce moment.',
  'sessions.close_rest_done': 'C’est fait : les autres sessions sont fermées.',
  'sessions.close_rest_failed':
    'Elles n’ont pas été fermées. Autres sessions encore ouvertes : {count}',
  'sessions.maybe_this': 'Semble être ce navigateur',
  'sessions.how': 'Connexion avec',
  'sessions.amr.org': 'Votre organisation',
  'sessions.expires': 'Expiration',
  'sessions.browser': 'Navigateur',
  'devices.first_seen': 'Vu pour la première fois',
  'devices.last_seen': 'Vu pour la dernière fois',
  'devices.forget_old': 'Oublier ceux non vus depuis 90 jours',
  'devices.forget_old_confirm':
    'Appareils qui seront oubliés : {count}. Ils ne seront plus de confiance et redemanderont la validation en deux étapes.',
  'devices.forget_old_kept': 'Conservés car ils ressemblent à ce navigateur : {device}',
  'cleanup.working': 'En cours : {done} sur {total}',
  'cleanup.done': 'Supprimés : {done}',
  'cleanup.partial': 'Supprimés : {done}. Restants : {left}.',
  'cleanup.wait': 'Trop de demandes à la suite : vous pourrez continuer dans {seconds} s.',
  'cleanup.unknown':
    'Aucune réponse n’est arrivée : nous ne savons pas si l’opération a été faite.',
  'cleanup.check': 'Vérifier à nouveau',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Révoquer ceux inutilisés depuis 90 jours',
  'app_passwords.revoke_old_confirm':
    'Mots de passe qui seront révoqués : {count}. Les applications qui les utilisent ne pourront plus se connecter.',
  'connect.title': 'Données de connexion',
  'connect.hint':
    'Ce que l’application demande en plus de ce mot de passe. Les deux serveurs de messagerie utilisent SSL/TLS.',
  'connect.failed': 'Impossible de charger les données de connexion.',
  'connect.user': 'Votre adresse (identifiant)',
  'connect.imap_host': 'Serveur entrant (IMAP)',
  'connect.imap_port': 'Port entrant',
  'connect.smtp_host': 'Serveur sortant (SMTP)',
  'connect.smtp_port': 'Port sortant',
  'connect.caldav': 'Agenda (CalDAV)',
  'connect.carddav': 'Contacts (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Codes de secours restants : {count}',
  'security.codes.low': 'Demandez-en de nouveaux avant de ne plus en avoir.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrer par type',
  'activity.filter.all': 'Tout',
  'activity.new_ip': 'Adresse IP jamais vue auparavant dans cette liste',
  'activity.export_hint': 'Lignes : {count}, avec la date, l’événement et l’adresse IP.',
  'activity.csv.date': 'Date',
  'activity.csv.event': 'Événement',
  'activity.export': 'Télécharger le .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Ce n’était pas moi',
  'notme.sessions':
    'Commencez ici : toute personne entrée dans votre compte est déconnectée, et seule votre session reste ouverte.',
  'notme.devices':
    'Cochez ceux que vous ne reconnaissez pas : un appareil de confiance n’a pas à passer la validation en deux étapes.',
  'notme.apps':
    'Cochez ceux que vous ne reconnaissez pas : ils ouvrent votre messagerie sans validation en deux étapes, et changer de mot de passe ne les révoque pas.',
  'notme.second':
    'Vérifiez que la validation en deux étapes est activée et que tout ce qui figure ici est à vous.',
  'notme.elsewhere':
    'Pour supprimer ou modifier un élément, allez dans sa section. À votre retour, vous reprendrez à cette étape.',
  'notme.password':
    'Gardez-le pour la fin : le changer ferme toutes les sessions, celle-ci comprise.',
  'notme.remove': 'Supprimer les éléments cochés',
};
