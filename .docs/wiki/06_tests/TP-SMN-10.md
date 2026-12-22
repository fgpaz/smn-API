---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-10
kind: test
status: active
title: "Pruebas de la CLI smn"
links:
  verifies: [RF-SMN-10]
  code:
    - path: cmd/smn/main.go
      role: behavior
---

# Pruebas de la CLI smn

## Alcance

Verifica [RF-SMN-10](../05_requirements/RF-SMN-10.md) ejecutando el binario `smn` compilado contra la API real del SMN el 2026-12-22. No hay tests automatizados para la CLI; la evidencia es la ejecución real de cada comando.

## Casos

- Criterio 1 - disposición: manual; evidencia: `smn search "Buenos Aires"`, `smn nearest -34.6 -58.4` y `smn resolve "Rosario"` (salida JSON, exit 0); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: manual; evidencia: `smn today "Bariloche"` (imprime `{location, today}`) y `smn weekly "Bariloche"` (imprime `{location, weekly}`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: manual; evidencia: `smn areas`, `smn alerts 762`, `smn alerts-all 762`, `smn short-term "Santa Fe"`, `smn map` y `smn updates` (todos exit 0, JSON); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: manual; evidencia: `smn radars`, `smn satellites` y `smn wrf` (listas JSON, exit 0); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 5 - disposición: manual; evidencia: `smn favorites list|add 137|pin 137|unpin 137|remove 137`, `smn save-favorite 137`, `smn save-last -34.6 -58.4`, `smn save-notifications smn-api-cli-test false` y `smn auth` (todos exit 0); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 6 - disposición: manual; evidencia: `smn --compact today "Bariloche"` (una línea), `smn --base-url https://apimobilecloud.smn.gob.ar/api/ resolve "Rosario"`, `smn --compact --token <jwt> nearest -34.6 -58.4` (exit 0) y `smn today "NoExisteXYZ123"` (`error: sin observación activa para: NoExisteXYZ123` en stderr, exit 1); resultado: pass — 2026-12-22 — smn-API@da7d848
