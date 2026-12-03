# CLAUDE.md — Plumier

Outil de diagnostic Office/Outlook/OneDrive de la suite **Casse**. Lecture seule stricte.

- Squelette `socle/app` (GUI wailsgui + CLI + `suite info/run`, contrat v2), module `github.com/maxb1906/plumier`, Go pur, `CGO_ENABLED=0`, GPL-3.0.
- Collecte : `internal/collect` (registre via `winutil.Registry`, faux `MemRegistry` dans les tests ; WMI/services dans `sys_windows.go`). Analyse pure : `internal/analyze`.
- Textes FR/NL/EN : `i18n/tool.py` → `make locales` ; aucune chaîne utilisateur en dur.
- Ce qui n'est vérifiable que sous Windows va dans `docs/RECETTE.md`.
- Avant chaque commit : `make all`.
