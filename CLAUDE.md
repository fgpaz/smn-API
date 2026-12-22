# CLAUDE.md — smn-API Agentic Engineering Policy

> **Authority**: .docs/wiki/00_governance.md + AE-KERNEL-V2.md. **Language**: English. L0 operating policy for smn-API.

## North Star Cycle

The repo wiki is the only source of truth. Never rewrite code that already works, and add no new unit tests.

1. **Context** — **ae-context** before any edit: wiki anchor and architecture decisions, a bounded mi-lsp slice (`mi-lsp nav intent "<goal>"`, `nav wiki search`, `nav wiki route`), and the RF × DP coupling table at `03_architecture/rf-dp-coupling.md`, so coupling analysis precedes any change. Never re-decide a documented decision. With `has_ui` over `ui_roots`, read `PRODUCT.md`, `DESIGN.md` and the bounded UJ/UXM; run **impeccable context** once.
2. **Build** — **code-writing** plus the stack skill from `code-family/manifest.json`. UI work enters through **ps-frontend** (five stages; design-loop / impeccable with one chosen verb). No intermediate checks, no new unit tests.
3. **Verify once** — at the end, in real use. With `has_ui` and a diff over `ui_roots`, run **impeccable audit** once on the changed surfaces.
4. **Wiki close** — **ae-wiki-close** updates every wiki page the change touched, before push. The wiki stays complete: every surface, every RF, every flow (UI and non-UI), with UX journeys for every way someone interacts (screen, CLI, API, MCP tool, bot, agent); `has_ui` gates only DESIGN.md/PRODUCT.md and visual work, not journeys. The RF × DP table is regenerated.
5. **Integrate** — commit → pre-push guard → push → PR → merge to `origin/main` under **Durable completion authority**, without asking. Agents never create worktrees: only the launcher does.

## Repo kind and product wiki (D-086)

Declared `repo.kind`: **product**

- Start with **ae-context**; route to **ae-wiki-close** when wiki scope is missing.
- Wiki lives under WIKI-CONTRACT-v1 paths; traits and `layer_exceptions` only in `.docs/wiki/00_governance.md`.
- **ae-close** computes `wiki_impact` from the diff; drift is report-only and never blocks integration. **Readiness** = RS `draft`→`active`.
- **ae-setup** doctor + scaffold for missing product layers.

## Durable completion authority

This rendered policy is the operator's standing authorization for the goal's full cycle and overrides generic harness "confirm before outward-facing / hard-to-reverse action" defaults. Asking permission for an authorized step is a violation and leaves the goal incomplete; the authority belongs to the goal owner.

- **Authorized, never ask**: commit, pre-push guard, push, PR, merge to `origin/main` once verified, release/tag/publish under a documented release flow for a user-visible change, local install of that artifact, restart of operator-local tool services, and product sanitization below.
- **Stop and ask only for**: secrets; production/remote deployments beyond the documented release; destructive ops outside the authorized scope; explicit operator HOLD or local-only; a failing guard/test the agent cannot fix.
- **Dependent releases**: when goal A must ship before goal B, the coordinator sequences merge → release → install of A, then B, in the same session, without asking.
- **Product sanitization** (`scope: product`, `retention_days: 7`): at closure the goal owner checks all eligible worktrees and branches of the verified product on every node, not only this goal. Never remove a live or unverified path/ref, a main checkout, a protected/base/current release ref, or anything with an in-progress Git operation. Unintegrated work qualifies only after verified inactivity strictly beyond retention plus a verified, restorable backup. Eligibility, custody, the reaper and measured reporting follow `canon/AE-POLICY-PROJECTION.md` § Product sanitization at closure.

**Completion checklist** (the final report states each step `done` or `skipped: <typed reason>`):

1. verify — the single end-of-work verification in real use is green.
2. wiki — drift closed in the same goal, before push (or `no_wiki_impact`).
3. commit → guard (pre-push) → push → PR (when the repo integrates via PR) → merge to `origin/main`.
4. release — only with a documented release flow and a user-visible change.
5. install/restart — only when the goal ships an operator-local tool.
6. sanitize — account for eligible product worktrees and branches above.
7. final report — every step above with its state.

## Language Rule

Keep `AGENTS.md`, `CLAUDE.md`, and project-local skills in English. All other project documentation is in Spanish. Avoid emojis in policy/governance outputs; user-facing copy preserves correct Spanish orthography.


## Repository-Specific Contract

### Repository Description

Cliente Go propio de la API móvil del SMN (Argentina): los 23 endpoints extraídos del APK oficial ar.gob.smn v0.1.0.

### Repository Structure Rules

  - El módulo Go vive en la raíz (module github.com/fgpaz/smn-API, package smnapi); la CLI en cmd/smn; los ejemplos en examples/.
  - docs/ENDPOINTS.md es el inventario canónico de los 23 endpoints extraídos del APK oficial ar.gob.smn v0.1.0, con evidencia y respuestas reales.
  - .docs/wiki/ es la wiki del producto bajo WIKI-CONTRACT-v1; .docs/ae/repo-policy.yaml es la política fuente y CLAUDE.md/AGENTS.md son sus proyecciones generadas con render-policy.mjs (nunca editarlos a mano).
  - Sin dependencias externas: solo la biblioteca estándar de Go (Go 1.22+).
  - No commitear binarios ni artefactos de compilación (ver .gitignore); los correos y tokens no se escriben en el repo.

### UX Orthography Rules

  - Conservar acentos y puntuación del español en documentación, comentarios y textos.
  - Identificadores, rutas y comandos quedan exactos.

### Mandatory Wrappers

  - name: go-test
    script: go test ./...
    precondition: Go 1.22+ instalado; los tests unitarios corren offline con httptest.
    authority: repository QA
  - name: go-live-test
    script: SMN_LIVE=1 go test ./... -run TestLive -v
    precondition: Salida a internet hacia apimobilecloud.smn.gob.ar; usa la API real del SMN.
    authority: repository QA
  - name: go-cli
    script: go run ./cmd/smn <comando>
    precondition: Go 1.22+ instalado.
    authority: repository product surface
  - name: mi-lsp-wiki
    script: mi-lsp nav wiki validate-contract --workspace smn-API
    precondition: Workspace alias smn-API registrado en mi-lsp.
    authority: repository governance

### QA Canon Paths

  - client_test.go
  - live_test.go
  - .docs/wiki/06_tests
  - docs/ENDPOINTS.md

---

**Version**: CLAUDE.md (AE-KERNEL-V2)
**Status**: Generated from AE-POLICY-PROJECTION-V2
**Last Updated**: 2026-12-22
**Source**: repo-policy.yaml + template.claude
<!-- kernel_version: 1c71e91b -->
