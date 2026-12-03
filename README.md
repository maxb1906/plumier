# Plumier (nom provisoire)

**Diagnostic Office, Outlook, Teams et OneDrive d'un poste Windows** — outil de la suite de dépannage **Casse**. Lecture seule, GPL-3.0, FR/NL/EN.

- Office : Click-to-Run (version, canal, produits), mises à jour désactivées, installations multiples, licence d'abonnement de l'utilisateur, activation partagée.
- Outlook : profils, fichiers OST/PST (taille, PST sur le réseau, fichier introuvable), compléments (désactivés, **temps de chargement** de l'événement 45).
- OneDrive : comptes, client arrêté, déplacement des dossiers connus, **balayage des noms et chemins** (caractères interdits, noms réservés, chemins > 400 caractères, fichiers > 250 Go, fichiers verrou `~$`) sans ouvrir ni télécharger aucun fichier.
- Caches Teams et Office (renvoi vers Purge).

```bat
plumier check [--scan] --html rapport.html --ticket -
plumier scan "C:\Users\jean\OneDrive - Exemple"
plumier suite run --profile bilan|complet --out C:\t\o --data C:\t\d
```

Codes de sortie du contrat v2 : 0 OK · 1 avertissements · 2 problèmes · 3 erreur · 4 interrompu · 5 droits · 7 mauvaise utilisation. Données : `plumier-data\` à côté de l'exe.

Développement : `make all` (gofmt, vet Linux/Windows, tests dont conformité socle, lint, exe amd64/arm64), `make locales`. Recette : [docs/RECETTE.md](docs/RECETTE.md).

*EN — Office, Outlook, Teams and OneDrive troubleshooting (Casse suite), read-only. NL — Diagnose van Office, Outlook, Teams en OneDrive (Casse-suite), alleen lezen.*
