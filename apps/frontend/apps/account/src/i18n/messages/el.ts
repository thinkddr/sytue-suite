/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const el: AppCatalog<typeof en> = {
  'app.title': 'Ο λογαριασμός μου',
  'app.description':
    'Ο λογαριασμός μου — προφίλ, ασφάλεια και πρόσβαση του λογαριασμού σας στο Sytue.',
  'app.lead':
    'Το προφίλ σας, πώς συνδέεστε και προστατεύετε τον λογαριασμό και πού είναι ανοιχτός.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Έλεγχος ασφαλείας',
  'checkup.all_good': 'Όλα καλά: ο λογαριασμός σας είναι καλά προστατευμένος.',
  'checkup.dos_pasos':
    'Η επαλήθευση σε δύο βήματα είναι ανενεργή: μόνο ο κωδικός ανοίγει τον λογαριασμό.',
  'checkup.recuperacion':
    'Χωρίς κλειδί πρόσβασης ή email ανάκτησης εκτός Sytue, αν ξεχάσετε τον κωδικό πρόσβασης μπορεί να μείνετε έξω: ένα γραμματοκιβώτιο στο Sytue δεν ανοίγει χωρίς να έχετε συνδεθεί. Προσθέστε ένα από τα δύο· με κλειδί πρόσβασης συνδέεστε χωρίς κωδικό.',
  'checkup.sesiones': 'Ανοιχτές συνεδρίες σε άλλες συσκευές: {count}',
  'checkup.contrasenas_app': 'Κωδικοί εφαρμογών αχρησιμοποίητοι 90 ημέρες: {count}',
  'checkup.dispositivos': 'Αξιόπιστες συσκευές που δεν εμφανίστηκαν 90 ημέρες: {count}',
  'checkup.turn_on': 'Ενεργοποίηση',
  'checkup.add': 'Προσθήκη',
  'checkup.review': 'Έλεγχος',

  'profile.title': 'Προφίλ',
  'profile.name': 'Εμφανιζόμενο όνομα',
  'profile.name.hint': 'Πώς εμφανίζεστε σε όλη τη σουίτα.',
  'profile.username': 'Όνομα χρήστη',
  'profile.username.hint':
    'Άτομα από άλλους οργανισμούς στο Sytue One το χρησιμοποιούν για να σας βρουν, να σας γράψουν ή να σας καλέσουν.',
  'profile.email': 'Διεύθυνση email',
  'profile.email.hint': 'Επαληθευμένη. Η αλλαγή της είναι ξεχωριστή διαδικασία.',
  'profile.save': 'Αποθήκευση αλλαγών',
  'profile.saving': 'Αποθήκευση…',
  'profile.saved': 'Οι αλλαγές αποθηκεύτηκαν.',
  'profile.failed': 'Δεν ήταν δυνατή η αποθήκευση των αλλαγών. Δοκιμάστε ξανά.',
  'profile.avatarChange': 'Αλλαγή avatar',
  'profile.avatarAdd': 'Προσθήκη avatar',
  'profile.avatarPresets': 'Προκαθορισμένα χρώματα',
  'profile.avatarUpload': 'Μεταφόρτωση φωτογραφίας…',
  'profile.avatarRemove': 'Αφαίρεση avatar',
  'photo.errorFormat': 'Μη υποστηριζόμενη μορφή. Χρησιμοποιήστε JPEG, PNG, WebP ή GIF.',
  'photo.errorProcess': 'Δεν ήταν δυνατή η επεξεργασία της εικόνας.',
  'photo.errorTooLarge': 'Η εικόνα είναι πολύ μεγάλη ακόμη και μετά τη βελτιστοποίηση.',
  'photo.errorRead': 'Δεν ήταν δυνατή η ανάγνωση της εικόνας.',
  'sessions.title': 'Ανοιχτές συνεδρίες',
  'sessions.current': 'Αυτή η συσκευή',
  'sessions.signed_in': 'Σύνδεση {time}',
  'sessions.close_one': 'Κλείσιμο αυτής της συνεδρίας',
  'sessions.close_named': 'Κλείσιμο της συνεδρίας στη συσκευή {device}',
  'sessions.close_one_confirm':
    'Η συσκευή {device} θα αποσυνδεθεί και θα πρέπει να συνδεθεί ξανά για να χρησιμοποιήσει τον λογαριασμό σας.',
  'sessions.close_others': 'Κλείσιμο όλων των συνεδριών',
  'sessions.close_others_note': 'Και αυτής: θα χρειαστεί να συνδεθείτε ξανά.',
  'sessions.close_all_confirm':
    'Θα κλείσουν όλες οι συνεδρίες, μαζί και αυτή. Θα πρέπει να συνδεθείτε ξανά σε κάθε συσκευή.',
  'sessions.empty': 'Δεν υπάρχουν άλλες ανοιχτές συνεδρίες.',
  'sessions.failed': 'Δεν ήταν δυνατή η φόρτωση των συνεδριών σας.',
  'common.loading': 'Φόρτωση…',
  'common.retry': 'Δοκιμάστε ξανά',
  'devices.title': 'Συσκευές',
  'devices.current': 'Αυτή η συσκευή',
  'devices.trusted': 'Αξιόπιστη',
  'devices.trust': 'Σήμανση ως αξιόπιστης',
  'devices.forget': 'Διαγραφή αυτής της συσκευής',
  'devices.forget_named': 'Διαγραφή της συσκευής {device}',
  'devices.forget_confirm':
    'Η συσκευή {device} δεν θα αναγνωρίζεται πλέον και θα χάσει την ιδιότητα της αξιόπιστης. Μια νέα σύνδεση από αυτήν θα μετρά ως νέα συσκευή.',
  'devices.empty': 'Δεν έχουν αναγνωριστεί συσκευές ακόμη.',
  'devices.failed': 'Δεν ήταν δυνατή η φόρτωση των συσκευών σας.',
  'signature.title': 'Αποθηκευμένη υπογραφή',
  'signature.help':
    'Η υπογραφή που ζητήσατε από το CertiPDF να θυμάται όταν υπογράφετε με το χέρι. Αποθηκεύεται κρυπτογραφημένη στον λογαριασμό σας.',
  'signature.empty':
    'Δεν έχετε αποθηκευμένη υπογραφή. Όταν υπογράφετε με το χέρι στο CertiPDF, επιλέξτε «Απομνημόνευση της υπογραφής μου».',
  'signature.failed': 'Δεν ήταν δυνατή η φόρτωση της αποθηκευμένης υπογραφής σας.',
  'signature.preview': 'Η αποθηκευμένη υπογραφή σας',
  'signature.saved_on': 'Αποθηκεύτηκε στις {date}',
  'signature.delete': 'Διαγραφή αποθηκευμένης υπογραφής',
  'signature.delete_confirm':
    'Η αποθηκευμένη υπογραφή σας θα διαγραφεί. Τα έγγραφα που έχετε ήδη υπογράψει τη διατηρούν· την επόμενη φορά που θα υπογράψετε με το χέρι θα πρέπει να τη σχεδιάσετε ξανά.',
  'security.title': 'Ασφάλεια',
  'security.failed': 'Κάτι πήγε στραβά. Δοκιμάστε ξανά.',
  'security.too_many': 'Πάρα πολλές προσπάθειες. Περιμένετε λίγα λεπτά και δοκιμάστε ξανά.',
  'security.password.not_valid':
    'Ο νέος κωδικός πρόσβασης δεν πληροί τις απαιτήσεις. Ελέγξτε τη λίστα και δοκιμάστε ξανά.',
  'security.mfa.not_verified': 'Ο κωδικός από την εφαρμογή ή ο κωδικός πρόσβασης δεν είναι σωστός.',
  'security.mfa.already_on':
    'Η εφαρμογή ελέγχου ταυτότητας είναι ήδη ενεργή. Απενεργοποιήστε την πριν τη ρυθμίσετε ξανά.',
  'security.mfa.code_wrong':
    'Αυτός ο κωδικός δεν είναι σωστός. Ελέγξτε την ώρα της συσκευής σας και δοκιμάστε ξανά.',
  'security.mfa.no_setup': 'Δεν υπάρχει ρύθμιση σε εξέλιξη. Ξεκινήστε από την αρχή.',
  'security.mfa.not_on': 'Η εφαρμογή ελέγχου ταυτότητας δεν είναι ενεργή.',
  'security.session_expired': 'Η συνεδρία σας έληξε. Συνδεθείτε ξανά για να συνεχίσετε.',
  'security.passkeys.only_way_in':
    'Ο λογαριασμός σας δεν έχει κωδικό πρόσβασης, οπότε αυτό το κλειδί πρόσβασης είναι ο μόνος τρόπος σας για να συνδέεστε. Προσθέστε άλλο κλειδί πρόσβασης πριν αφαιρέσετε αυτό.',
  'security.mfa.required_by_org':
    'Ο οργανισμός σας απαιτεί επαλήθευση σε δύο βήματα, οπότε πρέπει πάντα να σας μένει ένας τρόπος να την ολοκληρώνετε: η εφαρμογή ελέγχου ταυτότητας ή ένα κλειδί πρόσβασης.',
  'security.passkeys.last_unlocks':
    'Αν αυτό το κλειδί είναι που ανοίγει τα κρυπτογραφημένα δεδομένα σας, θα πάψουν να ανοίγουν στις συσκευές όπου δεν είναι ήδη ανοιχτά.',
  'security.passkeys.remove_last_confirm':
    'Δεν θα μπορείτε πλέον να συνδέεστε με το {name}. Είναι το τελευταίο κλειδί πρόσβασής σας και δεν χρησιμοποιείτε εφαρμογή ελέγχου ταυτότητας, οπότε η επαλήθευση σε δύο βήματα θα απενεργοποιηθεί και ο κωδικός πρόσβασης μόνος του θα ανοίγει ξανά τον λογαριασμό.',
  'security.mfa.passkeys_off_hint':
    'Για να την απενεργοποιήσετε, αφαιρέστε τα κλειδιά πρόσβασής σας παρακάτω. Χωρίς κανένα, ο κωδικός πρόσβασης μόνος του θα ανοίγει ξανά τον λογαριασμό.',
  'security.mfa.disable_app_title': 'Αφαίρεση της εφαρμογής ελέγχου ταυτότητας;',
  'security.mfa.disable_warning_passkeys':
    'Οι κωδικοί ανάκτησης θα πάψουν να ισχύουν. Η επαλήθευση σε δύο βήματα παραμένει ενεργή με τα κλειδιά πρόσβασής σας. Για ενέργειες που ζητούν να επιβεβαιώσετε ότι είστε εσείς, όπως η διαγραφή του λογαριασμού, θα χρειαστείτε κλειδί που ζητά PIN, δακτυλικό αποτύπωμα ή πρόσωπο.',
  'security.password.title': 'Κωδικός πρόσβασης',
  'security.password.warning': 'Η αλλαγή του σας αποσυνδέει παντού, και εδώ.',
  'security.password.current': 'Τρέχων κωδικός',
  'security.password.new': 'Νέος κωδικός',
  'security.password.requirements': 'Απαιτήσεις για τον νέο κωδικό:',
  'security.password.req_length': {
    one: 'Τουλάχιστον {count} χαρακτήρας',
    other: 'Τουλάχιστον {count} χαρακτήρες',
  },
  'security.password.req_complexity': 'Γράμματα και τουλάχιστον ένας αριθμός',
  'security.password.req_different': 'Διαφορετικός από τον τρέχοντα κωδικό',
  'security.password.req_met': 'Ικανοποιείται',
  'security.password.req_pending': 'Όχι ακόμη',
  'security.password.submit': 'Αλλαγή κωδικού',
  'security.password.done': 'Ο κωδικός άλλαξε. Όλες οι συνεδρίες έκλεισαν, και αυτή.',
  'security.password.signin_again': 'Συνδεθείτε ξανά',
  'security.mfa.title': 'Επαλήθευση σε δύο βήματα',
  'security.mfa.off': 'Δεν έχει ρυθμιστεί. Ο κωδικός μόνος του ανοίγει τον λογαριασμό.',
  'security.mfa.required':
    'Αυτή η ενέργεια απαιτεί επαλήθευση σε δύο βήματα. Ρυθμίστε την παρακάτω και συνδεθείτε ξανά.',
  'security.mfa.on': 'Ενεργή. Σας ζητείται κωδικός κατά τη σύνδεση.',
  'security.mfa.on_passkeys':
    'Ενεργή με τα κλειδιά πρόσβασής σας. Μπορείτε επίσης να ρυθμίσετε μια εφαρμογή ελέγχου ταυτότητας.',
  'security.mfa.enable': 'Ρύθμιση',
  'security.mfa.scan': 'Σαρώστε το με την εφαρμογή ελέγχου ταυτότητας.',
  'security.mfa.qr_alt': 'Κωδικός QR για τη ρύθμιση της επαλήθευσης σε δύο βήματα',
  'security.mfa.manual': 'Ή εισαγάγετε αυτό το κλειδί χειροκίνητα:',
  'security.mfa.code': 'Κωδικός από την εφαρμογή',
  'security.mfa.confirm': 'Ενεργοποίηση',
  'security.mfa.disable': 'Απενεργοποίηση',
  'security.mfa.disable_hint':
    'Για απενεργοποίηση, δώστε έναν τρέχοντα κωδικό ή τον κωδικό πρόσβασής σας.',
  'security.mfa.code_or_password': 'Κωδικός από την εφαρμογή',
  'security.mfa.new_codes': 'Νέοι κωδικοί ανάκτησης',
  'security.mfa.reautenticar':
    'Η ενεργοποίηση της επαλήθευσης δύο βημάτων ή η δημιουργία νέων κωδικών ανάκτησης είναι δυνατή μόνο λίγο μετά τη σύνδεση. Συνδεθείτε ξανά και δοκιμάστε πάλι.',
  'security.codes.title': 'Κωδικοί ανάκτησης',
  'security.codes.once':
    'Εμφανίζονται μία φορά. Φυλάξτε τους σε ασφαλές μέρος: καθένας λειτουργεί μόνο μία φορά.',
  'security.codes.saved': 'Τους αποθήκευσα',
  'security.codes.regenerate_confirm':
    'Οι τρέχοντες κωδικοί ανάκτησης θα πάψουν να ισχύουν αμέσως, ακόμη και όσοι έχετε εκτυπώσει ή αποθηκεύσει.',
  'security.codes.replaced':
    'Αντικαθιστούν τους κωδικούς ανάκτησης που είχατε ήδη: οι προηγούμενοι δεν ισχύουν πια, ακόμη και όσοι έχετε εκτυπώσει ή αποθηκεύσει.',
  'security.mfa.step.need': 'Πριν ξεκινήσετε',
  'security.mfa.step.need.heading': 'Τι χρειάζεστε',
  'security.mfa.step.need.desc':
    'Μια εφαρμογή επαλήθευσης στο κινητό σας. Δείχνει νέο εξαψήφιο κωδικό κάθε 30 δευτερόλεπτα.',
  'security.mfa.step.need.apps_title': 'Κάνει οποιαδήποτε εφαρμογή επαλήθευσης',
  'security.mfa.step.need.apps':
    'Για παράδειγμα: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Αν δεν έχετε, εγκαταστήστε μία πριν συνεχίσετε.',
  'security.mfa.step.need.next': 'Έναρξη',
  'security.mfa.step.scan': 'Σάρωση',
  'security.mfa.step.scan.heading': 'Προσθέστε τον λογαριασμό σας στην εφαρμογή',
  'security.mfa.key_label': 'Κλειδί ρύθμισης',
  'security.mfa.step.code': 'Κωδικός',
  'security.mfa.step.code.heading': 'Πληκτρολογήστε τον κωδικό της εφαρμογής',
  'security.mfa.step.code.desc':
    'Έτσι ελέγχεται ότι η εφαρμογή και ο λογαριασμός συμφωνούν πριν από την ενεργοποίηση.',
  'security.mfa.code.hint': 'Έξι ψηφία. Αν αλλάξει ενώ γράφετε, χρησιμοποιήστε τον νέο.',
  'security.mfa.step.codes.heading': 'Αποθηκεύστε τους κωδικούς ανάκτησης',
  'security.codes.copy': 'Αντιγραφή όλων',
  'security.codes.copied': 'Οι κωδικοί αντιγράφηκαν.',
  'security.codes.copy_failed':
    'Η αντιγραφή απέτυχε. Επιλέξτε τους κωδικούς και αντιγράψτε τους με το χέρι.',
  'security.codes.download': 'Λήψη .txt',
  'security.codes.file_title': 'Κωδικοί ανάκτησης Sytue',
  'security.codes.file_account': 'Λογαριασμός: {account}',
  'security.codes.file_date': 'Δημιουργήθηκαν: {date}',
  'security.codes.file_note':
    'Κάθε κωδικός ισχύει μία φορά. Φυλάξτε αυτό το αρχείο σε ασφαλές μέρος, μακριά από το κινητό.',
  'security.mfa.step.done': 'Τέλος',
  'security.mfa.step.done.heading': 'Η επαλήθευση σε δύο βήματα είναι ενεργή',
  'security.mfa.step.done.desc':
    'Την επόμενη φορά που θα συνδεθείτε, θα σας ζητηθεί κωδικός από την εφαρμογή.',
  'security.mfa.passkey_tip.title': 'Προσθέστε και κλειδί πρόσβασης',
  'security.mfa.passkey_tip':
    'Με κλειδί πρόσβασης συνδέεστε με δακτυλικό αποτύπωμα, πρόσωπο ή κλείδωμα οθόνης, χωρίς κωδικούς.',
  'security.mfa.passkey_tip.action': 'Προσθήκη κλειδιού πρόσβασης',
  'security.mfa.close': 'Κλείσιμο',
  'security.mfa.disable_title': 'Απενεργοποίηση της επαλήθευσης σε δύο βήματα;',
  'security.mfa.disable_warning': 'Ο κωδικός πρόσβασης μόνος του θα ανοίγει ξανά τον λογαριασμό.',
  'common.cancel': 'Ακύρωση',
  'profile.given_name': 'Όνομα',
  'profile.family_name': 'Επώνυμο',
  'profile.job_title': 'Θέση εργασίας',
  'profile.department': 'Τμήμα',
  'profile.location': 'Τοποθεσία',
  'profile.locale': 'Γλώσσα',
  'profile.locale.hint': 'Χρησιμοποιείται σε όλο το Sytue και στα μηνύματα που σας στέλνουμε.',
  'security.passkeys.title': 'Κλειδιά πρόσβασης',
  'security.passkeys.remove': 'Αφαίρεση',
  'security.passkeys.remove_named': 'Αφαίρεση του {name}',
  'security.passkeys.remove_confirm': 'Δεν θα μπορείτε πλέον να συνδέεστε με το {name}.',
  'security.passkeys.unnamed': 'Κλειδί χωρίς όνομα',
  'app_passwords.title': 'Κωδικοί εφαρμογών',
  'app_passwords.hint':
    'Για εφαρμογές αλληλογραφίας που ζητούν κωδικό. Καθένας λειτουργεί ανεξάρτητα και μπορεί να ανακληθεί χωρίς να επηρεαστούν οι υπόλοιποι.',
  'app_passwords.label': 'Για ποιον σκοπό',
  'app_passwords.label.hint': 'Για παράδειγμα: αλληλογραφία φορητού, τηλέφωνο.',
  'app_passwords.create': 'Δημιουργία κωδικού',
  'app_passwords.revoke': 'Ανάκληση',
  'app_passwords.revoke_named': 'Ανάκληση του {label}',
  'app_passwords.revoke_confirm':
    'Οι εφαρμογές που χρησιμοποιούν το {label} δεν θα μπορούν πλέον να συνδεθούν. Η ενέργεια δεν αναιρείται.',
  'app_passwords.empty': 'Δεν υπάρχουν κωδικοί εφαρμογών ακόμη.',
  'app_passwords.failed': 'Δεν ήταν δυνατή η φόρτωση των κωδικών εφαρμογών σας.',
  'app_passwords.unnamed': 'Χωρίς όνομα',
  'app_passwords.once':
    'Εμφανίζεται μία φορά. Αντιγράψτε τον τώρα στην εφαρμογή: δεν θα εμφανιστεί ξανά.',
  'app_passwords.saved': 'Τον αντέγραψα',
  'app_passwords.never_used': 'Δεν χρησιμοποιήθηκε ποτέ',
  'app_passwords.last_used': 'Τελευταία χρήση {date}',
  'app_passwords.reautenticar':
    'Η δημιουργία κωδικού εφαρμογής είναι δυνατή μόνο μέσα σε πέντε λεπτά από τη σύνδεση. Συνδεθείτε ξανά και δοκιμάστε πάλι.',
  'profile.apple': 'Ρύθμιση Mail και Ημερολογίου σε συσκευές Apple',
  'profile.apple.hint': 'Κατεβάζει ένα προφίλ ρύθμισης για iPhone, iPad και Mac.',
  'security.passkeys.hint':
    'Συνδεθείτε με το δακτυλικό αποτύπωμα, το πρόσωπο ή ένα κλειδί ασφαλείας, χωρίς να πληκτρολογείτε κωδικό.',
  'security.passkeys.add': 'Προσθήκη κλειδιού πρόσβασης',
  'security.passkeys.adding': 'Αναμονή για τη συσκευή σας…',
  'security.passkeys.name': 'Δώστε του όνομα',
  'security.passkeys.name.hint': 'Για παράδειγμα: αυτός ο φορητός, κλειδί USB.',
  'security.passkeys.duplicada': 'Αυτό το κλειδί είναι ήδη καταχωρισμένο σε αυτόν τον λογαριασμό.',
  'security.passkeys.no_soportado':
    'Αυτό το πρόγραμμα περιήγησης δεν υποστηρίζει κλειδιά πρόσβασης.',
  'security.passkeys.error': 'Δεν ήταν δυνατή η προσθήκη του κλειδιού πρόσβασης. Δοκιμάστε ξανά.',
  'security.passkeys.reautenticar':
    'Η προσθήκη ή η αφαίρεση κλειδιού πρόσβασης είναι δυνατή μόνο μέσα σε πέντε λεπτά από τη σύνδεση. Συνδεθείτε ξανά και δοκιμάστε πάλι.',
  'security.passkeys.sin_prf':
    'Το κλειδί πρόσβασης προστέθηκε. Χρησιμεύει για σύνδεση, αλλά δεν μπορεί να ανοίξει τα κρυπτογραφημένα δεδομένα σας: αυτός ο επαληθευτής ή αυτό το πρόγραμμα περιήγησης δεν το υποστηρίζει. Προσθέστε άλλο· συνήθως αρκεί αυτό της συσκευής.',
  'security.passkeys.codes':
    'Με το πρώτο σας κλειδί πρόσβασης λαμβάνετε κωδικούς ανάκτησης. Αν χάσετε τα κλειδιά πρόσβασής σας, πληκτρολογήστε έναν από αυτούς όταν το Sytue ID σας ζητήσει να επιβεβαιώσετε ότι είστε εσείς. Δεν ξεκλειδώνουν τα κρυπτογραφημένα δεδομένα σας.',
  'security.passkeys.codes.continue': 'Συνέχεια',
  'plan.title': 'Πρόγραμμα και αποθηκευτικός χώρος',
  'plan.loading': 'Φόρτωση του προγράμματός σας…',
  'plan.free': 'Δωρεάν πρόγραμμα',
  'plan.pro': 'Πρόγραμμα Pro · 200 GB',
  'plan.enterprise': 'Πρόγραμμα Enterprise · 1 TB · Υποστήριξη Premium',
  'plan.storage': 'Χώρος σε χρήση',
  'plan.externalNote': 'Ο συνδεδεμένος αποθηκευτικός χώρος αυξάνει τη χωρητικότητά σας στο Sytue.',
  'plan.externalCapacity': 'Ο συνδεδεμένος αποθηκευτικός χώρος προσθέτει {capacity}.',
  'plan.externalUnknown': 'Ο πάροχος δεν αναφέρει τη χωρητικότητά του.',
  'plan.baseUsage': 'Sytue: {used} από {total}',
  'plan.paidUntil': 'Πληρωμένο έως',
  'plan.upgrade': 'Περισσότερος χώρος',
  'plan.upgrade.hint':
    '200 GB για 5 €/Χρήστη/Μήνα (Pro) ή 1 TB με Υποστήριξη Premium για 25 €/Χρήστη/Μήνα (Enterprise), για την αλληλογραφία, τα αρχεία, τις φωτογραφίες και τα έγγραφά σας. Ακυρώστε όποτε θέλετε.',
  'plan.upgrade.soon':
    'Τα προγράμματα επί πληρωμή έρχονται σύντομα· δεν μπορούν να αγοραστούν ακόμη.',
  'plan.unavailable': 'Οι πληρωμές δεν είναι διαθέσιμες ακόμη σε αυτή την εγκατάσταση.',
  'plan.error': 'Δεν ήταν δυνατή η φόρτωση του προγράμματός σας. Δοκιμάστε ξανά σε λίγο.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Σύνδεση και ανάκτηση',
  'recovery.hint':
    'Μπορείτε να συνδέεστε με το @όνομα χρήστη, τη διεύθυνση Sytue, τον αριθμό κινητού ή το email ανάκτησης, πάντα με τον ίδιο κωδικό πρόσβασης. Στο email ανάκτησης έρχεται και ο σύνδεσμος για την επαναφορά του.',
  'recovery.phone': 'Αριθμός κινητού',
  'recovery.phone.hint': 'Επαληθεύτηκε με SMS κατά τη δημιουργία του λογαριασμού.',
  'recovery.email': 'Email ανάκτησης',
  'recovery.new': 'Νέο email ανάκτησης',
  'recovery.send': 'Αποστολή συνδέσμου επιβεβαίωσης',
  'recovery.sent':
    'Ο σύνδεσμος στάλθηκε. Ανοίξτε τον από εκείνη τη διεύθυνση για να την επιβεβαιώσετε.',
  'recovery.remove': 'Αφαίρεση',
  'recovery.removed': 'Το email ανάκτησης αφαιρέθηκε.',
  'recovery.invalid':
    'Αυτή η διεύθυνση δεν μπορεί να χρησιμοποιηθεί: πρέπει να είναι έγκυρη και εκτός Sytue.',
  'recovery.wrong_password': 'Ο κωδικός πρόσβασης δεν είναι σωστός.',
  'recovery.failed': 'Δεν ήταν δυνατή η αποθήκευση. Δοκιμάστε ξανά σε λίγο.',
  'recovery.password.hint':
    'Για κάθε αλλαγή σε αυτή την κάρτα χρειάζεται ο τρέχων κωδικός πρόσβασής σας.',
  'recovery.username.new': 'Νέο όνομα χρήστη',
  'recovery.username.hint':
    'Αυτό που αφήνετε μένει δεσμευμένο για εσάς 30 ημέρες και μπορείτε να το αλλάζετε μία φορά κάθε 30 ημέρες.',
  'recovery.username.change': 'Αλλαγή ονόματος χρήστη',
  'recovery.username.changed': 'Το όνομα χρήστη άλλαξε.',
  'recovery.username.invalid':
    'Αυτό το όνομα χρήστη δεν είναι έγκυρο: χρησιμοποιήστε 3 έως 64 γράμματα, αριθμούς, τελείες ή παύλες.',
  'recovery.username.taken': 'Αυτό το όνομα χρήστη δεν είναι διαθέσιμο.',
  'recovery.username.recent': 'Αλλάξατε το όνομα χρήστη πριν από λιγότερες από 30 ημέρες.',
  'recovery.username.is_address':
    'Το όνομα χρήστη είναι η διεύθυνσή σας στο Sytue και το γραμματοκιβώτιό της δεν μπόρεσε να μεταφερθεί, οπότε δεν άλλαξε τίποτα.',
  'recovery.username.address_hint':
    'Το όνομα χρήστη είναι η διεύθυνσή σας στο Sytue: αν το αλλάξετε, αλλάζει η διεύθυνσή σας. Η παλιά συνεχίζει να λαμβάνει την αλληλογραφία σας και κανείς άλλος δεν μπορεί να την πάρει. Μπορείτε να το αλλάζετε μία φορά κάθε 30 ημέρες.',
  'recovery.username.address_changed':
    'Η διεύθυνσή σας είναι πλέον {address}. Ό,τι στέλνεται στην παλιά σάς φτάνει ακόμη.',
  'recovery.phone.none': 'Δεν έχετε ακόμη κινητό: προσθέστε ένα για να συνδέεστε και με αυτό.',
  'recovery.phone.new': 'Νέο κινητό',
  'recovery.phone.format': 'Με τον κωδικό χώρας, για παράδειγμα +30 690 000 0000.',
  'recovery.phone.send': 'Αποστολή κωδικού',
  'recovery.phone.sent': 'Στείλαμε κωδικό με SMS στο {phone}.',
  'recovery.phone.code': 'Κωδικός',
  'recovery.phone.confirm': 'Επιβεβαίωση',
  'recovery.phone.changed': 'Το κινητό αποθηκεύτηκε.',
  'recovery.phone.invalid': 'Αυτός ο αριθμός δεν είναι έγκυρος: γράψτε τον με τον κωδικό χώρας.',
  'recovery.phone.same': 'Αυτό είναι ήδη το κινητό σας.',
  'recovery.phone.wait': 'Περιμένετε ένα λεπτό πριν ζητήσετε νέο κωδικό.',
  'recovery.phone.limit': 'Ζητήθηκαν πάρα πολλοί κωδικοί. Δοκιμάστε αργότερα.',
  'recovery.phone.code_wrong': 'Ο κωδικός δεν είναι σωστός.',
  'recovery.phone.code_expired': 'Ο κωδικός έληξε. Ζητήστε νέο.',
  'recovery.phone.has_account': 'Αυτό το κινητό ανήκει ήδη σε άλλον λογαριασμό.',
  'recovery.phone.unavailable': 'Αυτή τη στιγμή δεν μπορούν να σταλούν SMS. Δοκιμάστε αργότερα.',
  'delete.title': 'Διαγραφή του λογαριασμού μου',
  'delete.hint':
    'Διαγράφονται τα στοιχεία σύνδεσής σας και ό,τι είναι μόνο δικό σας· ό,τι ανήκει στον οργανισμό σας παραμένει σε αυτόν. Για 30 ημέρες ο λογαριασμός μπορεί να ανακτηθεί.',
  'delete.link': 'Δείτε τι διαγράφεται και συνεχίστε',
  'common.copy': 'Αντιγραφή',
  'common.save': 'Αποθήκευση',
  'common.copied': 'Αντιγράφηκε.',
  'common.copy_failed': 'Δεν ήταν δυνατή η αντιγραφή. Επιλέξτε το και αντιγράψτε το χειροκίνητα.',
  'security.passkeys.added_on': 'Προστέθηκε στις {date}',
  'security.passkeys.last_used': 'Τελευταία χρήση {time}',
  'security.passkeys.never_used': 'Δεν έχει χρησιμοποιηθεί ακόμη',
  'security.passkeys.rename': 'Μετονομασία',
  'security.passkeys.rename_named': 'Μετονομασία του {name}',
  'security.passkeys.rename_label': 'Νέο όνομα',
  'security.passkeys.rename_failed': 'Δεν ήταν δυνατή η αλλαγή ονόματος. Δοκιμάστε ξανά.',
  'security.codes.print': 'Εκτύπωση',
  'security.password.suggest': 'Πρόταση ισχυρού κωδικού',
  'security.password.suggested':
    'Αποθηκεύστε τον στη διαχείριση κωδικών πριν τον αλλάξετε: θα τον χρειαστείτε για να συνδεθείτε.',
  'activity.title': 'Πρόσφατη δραστηριότητα',
  'activity.hint':
    'Συνδέσεις και αλλαγές ασφαλείας στον λογαριασμό σας τις τελευταίες {days} ημέρες, πρώτα οι πιο πρόσφατες.',
  'activity.empty': 'Τίποτα τις τελευταίες {days} ημέρες.',
  'activity.failed': 'Δεν ήταν δυνατή η φόρτωση της πρόσφατης δραστηριότητας.',
  'activity.more': 'Εμφάνιση όλων',
  'activity.not_you':
    'Δεν αναγνωρίζετε κάτι; Αλλάξτε τον κωδικό και κλείστε τις ανοιχτές συνεδρίες.',
  'activity.change_password': 'Αλλαγή κωδικού',
  'activity.see_sessions': 'Δείτε τις ανοιχτές συνεδρίες',
  'activity.kind.signin': 'Σύνδεση',
  'activity.kind.signin_locked': 'Η σύνδεση αποκλείστηκε μετά από αποτυχημένες προσπάθειες',
  'activity.kind.password_changed': 'Ο κωδικός άλλαξε',
  'activity.kind.mfa_enabled': 'Η επαλήθευση δύο βημάτων ενεργοποιήθηκε',
  'activity.kind.mfa_disabled': 'Η επαλήθευση δύο βημάτων απενεργοποιήθηκε',
  'activity.kind.recovery_codes': 'Νέοι κωδικοί ανάκτησης',
  'activity.kind.passkey_added': 'Προστέθηκε κλειδί πρόσβασης',
  'activity.kind.passkey_removed': 'Αφαιρέθηκε κλειδί πρόσβασης',
  'activity.kind.passkey_renamed': 'Μετονομάστηκε κλειδί πρόσβασης',
  'activity.kind.app_password_created': 'Δημιουργήθηκε κωδικός εφαρμογής',
  'activity.kind.app_password_revoked': 'Ανακλήθηκε κωδικός εφαρμογής',
  'activity.kind.sessions_closed': 'Κλείσιμο συνεδριών',
  'activity.kind.device_trusted': 'Η συσκευή σημειώθηκε ως αξιόπιστη',
  'activity.kind.device_removed': 'Η συσκευή ξεχάστηκε',
  'activity.kind.recovery_changed': 'Άλλαξαν οι επιλογές ανάκτησης',
  'activity.kind.username_changed': 'Το όνομα χρήστη άλλαξε',
  'activity.kind.other': 'Αλλαγή λογαριασμού',
};
