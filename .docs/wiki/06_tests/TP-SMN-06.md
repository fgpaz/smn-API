---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-06
kind: test
status: active
title: "Pruebas de imágenes de radares, satélites y WRF"
links:
  verifies: [RF-SMN-06]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de imágenes de radares, satélites y WRF

## Alcance

Verifica [RF-SMN-06](../05_requirements/RF-SMN-06.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestAllEndpointsMethodAndPath` (`GET /radars/all`, `GET /satellites/all`, `GET /wrf/all` con `Bearer`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveImages` (radares, satélites y WRF reales con identificadores y URLs prefirmadas); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestHelpers` (`SortFrames` con URLs prefirmadas y query; no modifica la entrada); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestHelpers` (`LatestFrame` devuelve el último y `""` con lista vacía) y `live_test.go::TestLiveImages` (`LatestFrame` real empieza con `https://`); resultado: pass — 2026-12-22 — smn-API@da7d848
