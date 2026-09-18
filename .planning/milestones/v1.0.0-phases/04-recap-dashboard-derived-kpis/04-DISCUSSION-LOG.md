# Phase 4: Recap Dashboard & Derived KPIs - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-09-14
**Phase:** 4-Recap Dashboard & Derived KPIs
**Areas discussed:** Drill-down & layout, View switch & empty state, KPIs & precedence, Live refresh & staleness

---

## Drill-down & layout

### Quelle forme pour la navigation ?

| Option | Description | Selected |
|--------|-------------|----------|
| Niveaux plein-écran | Un niveau à la fois : Recap (phases + KPI) → Enter → Phase (plans groupés par wave) → Enter → Plan. Esc remonte, fil d'Ariane en tête | ✓ |
| Arbre dépliable sur place | Une seule vue scrollable, phases/waves/plans indentés ; Enter déplie-replie | |
| Split si large, niveaux sinon | Liste + détail au-delà d'un seuil de largeur, niveaux en dessous | |

**User's choice:** Niveaux plein-écran

### Dans une phase ouverte, comment les plans sont-ils groupés et présentés ?

| Option | Description | Selected |
|--------|-------------|----------|
| En-têtes non-sélectionnables | En-têtes visuels, le curseur saute par-dessus (précédent des raccords, Phase 2 D-01) | |
| Waves repliables | Enter sur un en-tête replie/déplie ; en-têtes sélectionnables | ✓ |
| Pas d'en-têtes, colonne wave | Flux unique trié par wave, marqueur `w1`/`w2` par ligne | |

**User's choice:** Waves repliables
**Notes:** Divergence assumée du précédent « raccords non sélectionnables » — l'en-tête de wave porte un état ouvert/fermé à mémoriser et tester.

### Le niveau plan : quelle fiche ?

| Option | Description | Selected |
|--------|-------------|----------|
| Fiche complète | status, wave, depends_on, autonomous + must_haves + summary (status, coverage, key files) | ✓ |
| Fiche essentielle | Quelques lignes : status/wave/deps/autonomous, compteurs, summary présent/absent | |
| Essentielle + must_haves détaillés | must_haves en clair, summary réduit à une ligne | |

**User's choice:** Fiche complète
**Notes:** C'est le détail que le miroir texte a délibérément laissé à cette phase (Phase 3 D-09).

### En pane étroite : wrap ou pan ?

| Option | Description | Selected |
|--------|-------------|----------|
| Wrap partout | viewport SoftWrap, aucun pan horizontal, rien de caché | ✓ |
| Pan comme le log | Une ligne par fait, h/l + compteur de position | |
| Wrap texte, pan structurel | Deux régimes de lecture | |

**User's choice:** Wrap partout

---

## View switch & empty state

### Quelle touche bascule entre Log et Recap ?

| Option | Description | Selected |
|--------|-------------|----------|
| v — bascule | Un seul hint, mnemonic « view » | |
| tab — cycle | log → recap → log ; extensible à une 3ᵉ vue | ✓ |
| 1 / 2 — accès direct | Un numéro par vue | |

**User's choice:** tab — cycle

### Quand on quitte une vue puis qu'on y revient : retrouve-t-on l'état exact ?

| Option | Description | Selected |
|--------|-------------|----------|
| Chaque vue garde son état | Niveau, curseur, scroll, waves pliées ; bascule sans perte | ✓ |
| Le recap repart à la racine | Réinitialisation à chaque entrée | |

**User's choice:** Chaque vue garde son état

### Hors projet GSD : quelle forme pour l'empty state ?

| Option | Description | Selected |
|--------|-------------|----------|
| Convention du log | heading + corps qui dit quoi faire, commandes GSD nommées | ✓ |
| Convention + chemin cherché | Idem + le root git où le .planning/ a été cherché | |
| Minimal une ligne | « no .planning/ - not a GSD project » | |

**User's choice:** Convention du log

### Où vit le hint de bascule ?

| Option | Description | Selected |
|--------|-------------|----------|
| Footer + overlay | Ladder propre à chaque vue + documenté dans `?` | ✓ |
| Overlay `?` uniquement | Le footer reste consacré à la vue courante | |

**User's choice:** Footer + overlay

---

## KPIs & precedence

### Quel nombre gagne quand STATE.md contredit le dérivé ?

| Option | Description | Selected |
|--------|-------------|----------|
| Dérivé gagne | L'artefact est la preuve ; l'écart est signalé | ✓ |
| STATE gagne | Le claim de l'agent est la narration officielle | |
| Les deux côte à côte | Aucun ne gagne, affichage double | |

**User's choice:** Dérivé gagne

### Où vivent les KPIs au niveau racine ?

| Option | Description | Selected |
|--------|-------------|----------|
| Rapport sectionné interactif | Position / Phases navigables / Attention — grammaire du miroir texte | ✓ |
| Bande KPI compacte + liste | Bande dense en tête puis liste | |
| Section KPI dédiée | Libellé + valeur + source par ligne | |

**User's choice:** Rapport sectionné interactif

### Quels chiffres exactement ?

| Option | Description | Selected |
|--------|-------------|----------|
| Tout, à la façon du miroir | Progression + 3 compteurs d'attention + parse problems (même à zéro) | ✓ |
| Tout, lignes vides omises | Quiet-by-default, silence = tout va bien | |
| Progression + attention seulement | Parse problems hors dashboard | |

**User's choice:** Tout, à la façon du miroir
**Notes:** Ajout demandé en séance — le nombre de lignes du projet (LOC) et la couverture. Traité ci-dessous.

### Comment les divergences s'affichent-elles ?

| Option | Description | Selected |
|--------|-------------|----------|
| Inline, en dim | Annotation à côté du chiffre contredit, seulement quand ça diffère | ✓ |
| Liste dans Attention | Récap groupé des divergences | |
| Les deux | Inline + récap | |

**User's choice:** Inline, en dim

### LOC et couverture de tests / fichiers (demande en séance)

**User's input:** « Could you added the number of lines of the project and the coverage ? » avec une image de carte « Coverage 100% · 1,248 / 1,248 files ».

**Resolution:**

- **LOC** (« number of lines of the project ») : reste en **Phase 5** (KPI-02, mesuré : `git ls-files` semantics, exclusions vendor/generated, cache par HEAD sha, hors thread UI). La Phase 4 réserve seulement l'emplacement de la section mesurée. Choix utilisateur : « ok pour la phase 5 ».
- **Couverture plans ↔ summaries** : **Phase 4** — dérivée, déjà dans le modèle (`Totals.Plans`/`Totals.Summaries`, `PlanCount`/`SummaryCount` par phase) ; rendue en ligne KPI `coverage 100% (16/16 plans)`.
- **Couverture de tests / de fichiers du repo** : mesurée, aucune phase ne la porte → **Deferred Idea** (candidate Phase 5 à côté de la commande build/test KPI-05, ou v2).

---

## Live refresh & staleness

### Quand le watcher .planning/ vit-il ?

| Option | Description | Selected |
|--------|-------------|----------|
| Pendant que la vue est visible | Watcher + parse naissent à l'entrée, meurent à la sortie ; parse frais en entrant | ✓ |
| Toujours actif | Symétrique au watcher git, modèle toujours frais | |
| Lazy puis persistant | Premier parse à la première visite, watcher maintenu ensuite | |

**User's choice:** Pendant que la vue est visible
**Notes:** Précision utilisateur : « Au pire on peut mettre une détection large et on peut raffraichir de suite avec un refresh 'r' » — la détection large est acceptée, `r` force un refresh immédiat.

### Écriture torn : que fait la vue ?

| Option | Description | Selected |
|--------|-------------|----------|
| Garder le dernier bon + badge | Le torn est jeté, le modèle précédent reste, badge discret | ✓ |
| Publier le torn + badge | Snapshot torn affiché tel quel | |

**User's choice:** Garder le dernier bon + badge
**Notes:** Précision utilisateur : « Il pourrait avoir un message en rouge: 'updating ...' si il y a une action en cours d'écriture si cela est possible » — repris en D-16.

### Où et dans quel registre : updating / stale ?

| Option | Description | Selected |
|--------|-------------|----------|
| Rouge updating + stale dim | « updating… » rouge pendant la rafale, « stale » dim ensuite ; précédence updating > stale | ✓ |
| Les deux en dim | Registre calme, rouge réservé au cassé | |
| Updating dans le corps, stale au footer | Transitoire dans la ligne de statut, durable au footer | |

**User's choice:** Rouge updating + stale dim

### Position pendant un refresh ?

| Option | Description | Selected |
|--------|-------------|----------|
| Préservée par identité | Niveau, entité, scroll conservés ; remontée au parent si l'entité disparaît | ✓ |
| Re-render simple | L'offset numérique du scroll est conservé | |

**User's choice:** Préservée par identité

---

## Claude's Discretion

- Glyphes, libellés et largeurs exactes des lignes KPI ; forme du fil d'Ariane ; position de `tab recap` dans chaque ladder ; groupes du `?` du recap.
- Corps du copy `no .planning/ found` ; premier frame avant le premier parse.
- Précédence exacte de la zone d'état (updating/stale vs `copied`, `filter:`, `searching...`).
- Sémantique d'échec du watcher .planning/ (loud, jamais silencieux — précédent Phase 1 D-12 / bannière Phase 2).
- Mécanique du débounce (précédent 100 ms) et politique de retry torn ; forme du watch set large.
- Lettres de navigation internes du recap ; croissance additive éventuelle du miroir texte (coverage / blocked UAT) ; contenu exact des lignes racine et phase ; ordre au sein d'une wave (base : `sortPhases`).

## Deferred Ideas

- **Couverture de tests / de fichiers du repo** (carte « 1,248 / 1,248 files ») — mesurée, aucune phase ne la porte : candidate Phase 5 près de KPI-05 (la commande on-demand peut la calculer en sous-produit), ou v2.
