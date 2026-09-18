# Phase 1: Headless Foundation - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-09-12
**Phase:** 1-Headless Foundation
**Areas discussed:** Graphe git, Format texte, Contrat JSON, Mode suivi

---

## Graphe git

### Q1 — Source du graphe

| Option | Description | Selected |
|--------|-------------|----------|
| Réutiliser git --graph (split à l'ingestion) | Le rendu ASCII de `git log --graph` est la source de vérité ; découpe {préfixe, corps} à l'ingestion | ✓ |
| Lanes calculées en Go | Topologie reconstruite depuis les parents, colonnes assignées par notre code | |
| Hybride : texte git, JSON à plat | Texte = graphe git tel quel ; JSON = commits sans graphe | |

**User's choice:** Réutiliser git --graph, split à l'ingestion.
**Notes:** Fidélité totale à lg1/gitlglive, zéro algorithme de lanes ; le split sert le pinning de Phase 2.

### Q2 — Continuité du graphe au-delà de la première fenêtre

| Option | Description | Selected |
|--------|-------------|----------|
| Continu depuis le début | Rejeu `git log --graph -n (offset+fenêtre)` + tail slice ; lanes de fond à leur colonne | ✓ |
| Page autonome | `--max-count` + `--skip` par page ; lanes de fond perdues, décalage au scroll | |

**User's choice:** Continu depuis le début.
**Notes:** Paging UI en Phase 2, mais le contrat de modèle est fixé maintenant.

### Q3 — Portée par défaut

| Option | Description | Selected |
|--------|-------------|----------|
| --all, toutes les refs | Identique à lg1/lg2/gitlglive : graphe complet décoré | ✓ |
| Branche courante | Défaut git classique, moins de bruit en pane étroit | |

**User's choice:** --all par défaut.
**Notes:** Un flag de restriction (branche courante) pourra venir plus tard.

---

## Format texte

### Q1 — Format de ligne

| Option | Description | Selected |
|--------|-------------|----------|
| Copie exacte de lg1 | `%h - (%ar) %s - %an %d`, --graph --abbrev-commit --decorate --all | ✓ |
| Oneline compact | hash court + sujet + décorations seulement | |
| Style lg2 (2 lignes) | Date absolue + relative, sujet/auteur sur deux lignes | |

**User's choice:** Copie exacte de lg1.
**Notes:** Rendu visuellement identique à lg1/gitlglive ; Phase 2 réutilise la même composition.

### Q2 — Politique de couleurs

| Option | Description | Selected |
|--------|-------------|----------|
| Auto + flag --color | Couleurs si TTY et NO_COLOR absent ; neutre si piped ; --color=always/never | ✓ |
| Jamais de couleur | Sortie neutre en Phase 1, couleurs réservées au TUI | |
| Toujours coloré | ANSI systématique comme gitlglive --color=always | |

**User's choice:** Auto + flag.
**Notes:** Même contenu logique dans tous les cas — un pipe reçoit la même structure sans ANSI.

---

## Contrat JSON

### Q1 — Forme de la sortie

| Option | Description | Selected |
|--------|-------------|----------|
| Enveloppe | {head, count, commits:[...]}, extensible, schéma versionné | ✓ |
| Tableau nu | [...] directement itérable, aucune métadonnée possible | |

**User's choice:** Enveloppe.
**Notes:** Les métadonnées futures (état watcher, diagnostics) s'ajoutent sans casser les consommateurs.

### Q2 — Champs par commit

| Option | Description | Selected |
|--------|-------------|----------|
| Riche + préfixe graphe | Miroir complet du modèle : hash long/court, parents[], refs[], sujet, auteur, dates, préfixe graphe | ✓ |
| Riche sans graphe | Commits purs sans chaînes de dessin | |
| Essentiel | Hash court + sujet + auteur seulement | |

**User's choice:** Riche + préfixe graphe.
**Notes:** Un agent pourrait redessiner le graphe depuis le JSON seul. Schéma documenté et stable.

### Q3 — Format des dates

| Option | Description | Selected |
|--------|-------------|----------|
| ISO 8601 strict | `2026-09-12T18:00:00+02:00` (--date=iso-strict) | ✓ |
| Unix epoch | Secondes, compact mais illisible | |
| Les deux | ISO + epoch en double | |

**User's choice:** ISO 8601 strict, un champ par date.

### Q4 — Flags de fenêtre

| Option | Description | Selected |
|--------|-------------|----------|
| --limit + --skip | Défaut 100 + offset dès Phase 1 ; paging testable headless | ✓ |
| --limit seulement | --skip arrive avec l'UI de Phase 2 | |
| Fenêtre fixe | Non paramétrable en Phase 1 | |

**User's choice:** --limit (défaut 100) + --skip.

### Q5 — Cas limites (défauts proposés, non contestés)

**User's choice:** Dépôt vide (HEAD non-né) → `--json` : enveloppe avec `head: null`, `commits: []`, exit 0 ; texte : rien, exit 0. Hors dépôt git → stderr + exit 1.

---

## Mode suivi

### Q1 — `--follow` dans le périmètre ?

| Option | Description | Selected |
|--------|-------------|----------|
| Oui, --follow inclus | Vérification à la main du critère « 1 refresh ≤ 1 s » ; primitive en pane | ✓ |
| One-shot seulement | Watcher prouvé par tests + harnais dev | |

**User's choice:** --follow inclus en Phase 1.

### Q2 — Forme du flux

| Option | Description | Selected |
|--------|-------------|----------|
| Repaint TTY + NDJSON en --json | Repaint complet en TTY ; NDJSON par refresh en --json ; erreur si texte sans TTY | ✓ |
| Append-only partout | Impression des nouveaux commits seulement, façon tail -f | |
| Repaint TTY seulement | Pas de streaming machine en Phase 1 | |

**User's choice:** Repaint TTY + NDJSON en `--json`.
**Notes:** Texte + --follow sans TTY → erreur claire « utilisez --json ».

### Q3 — Santé du watcher

| Option | Description | Selected |
|--------|-------------|----------|
| Message + exit non-zéro | Mort du watcher → stderr + exit ; objet d'erreur final en NDJSON ; resubscribe transparent sur rename | ✓ |
| Retry avec backoff | Ne meurt jamais, peut boucler silencieusement | |
| Mode dégradé silencieux | Vue figée présentée comme vivante | |

**User's choice:** Message + exit non-zéro (philosophie gitlglive : jamais de mensonge silencieux).

---

## Claude's Discretion

No explicit "you decide" was given. Left to research/planning (documented in CONTEXT.md): split-robustness mechanism (e.g. invisible separator token in our `--format`), fsnotify burst coalescing/debounce, and the ROADMAP research flags (~30 s watch spike, FSEvents fallback, HEAD.lock/rename event sequence).

## Deferred Ideas

None — no out-of-scope ideas were raised during the discussion.
