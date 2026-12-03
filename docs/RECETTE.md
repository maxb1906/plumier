# Recette Plumier sur poste Windows avec Microsoft 365

- [ ] `plumier suite info --json` : contrat 2, profils `bilan` et `complet`, domaine `bureautique`.
- [ ] `plumier suite run --profile complet --out C:\t\o --data C:\t\d --lang nl` : rien hors `C:\t` ; aucun fichier OneDrive « à la demande » téléchargé (icône nuage inchangée).
- [ ] `plumier check --nope` → code 7.
- [ ] Office : version et canal identiques à Fichier > Compte ; « Mises à jour désactivées » après `Désactiver les mises à jour`.
- [ ] Office 2010/2016 MSI installé à côté de M365 → « installations multiples ».
- [ ] Utilisateur déconnecté de son compte Office → constat licence (vérifier l'absence de faux positif quand connecté ; clé `LicensingNext`).
- [ ] Profil avec un PST sur `\\serveur\partage` → « PST sur le réseau » ; PST supprimé → « introuvable ».
- [ ] Complément COM lent (ou ajouté) → événement 45 lu, temps affiché ; texte de l'événement en français et en néerlandais (regex « (ms) »).
- [ ] Complément désactivé (Fichier > Options) → « complément désactivé ».
- [ ] OneDrive quitté → « OneDrive ne tourne pas » ; fichiers `a:b` impossibles sous Windows : créer `note .txt` via un Mac/SharePoint, `CON.txt` via `\\?\` → constats.
- [ ] Dossiers connus partiellement redirigés → constat.
- [ ] Cache du nouveau Teams mesuré.
