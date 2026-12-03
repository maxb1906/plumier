# Avancement — Plumier

- 2026-12-03 : v1 — Office (C2R, MSI, licence, mises à jour), Outlook (profils, OST/PST, compléments + événement 45), OneDrive (comptes, client, dossiers connus, balayage des noms), caches ; CLI `check`/`scan`, profils `bilan`/`complet`, GUI, FR/NL/EN, conformité verte. Collecte Windows validée par compilation → docs/RECETTE.md.

## Limites connues
- Licence lue dans le registre (au mieux) ; journaux OneDrive (.odl) non lus.
- PST distants non mesurés (aucun accès réseau pour la taille).
