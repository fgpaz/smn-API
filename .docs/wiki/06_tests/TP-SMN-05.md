---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-05
kind: test
status: active
title: "Pruebas del aviso a corto plazo (ACP)"
links:
  verifies: [RF-SMN-05]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas del aviso a corto plazo (ACP)

## Alcance

Verifica [RF-SMN-05](../05_requirements/RF-SMN-05.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestAlertsEndpoints` (`GET /alerts/short_term/2195` y decodificación de `ShortTermAlert` con `Polygon`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveAreasAndAlerts` (`ShortTermAlert(ctx, 2195)` real: si hay ACP valida título, fin y polígono); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestNotFoundAndEmptyBodyReturnNil` (`/alerts/short_term/137` con 200 y cuerpo vacío devuelve `(nil, nil)`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestAlertsEndpoints` (`Geometry.Polygon()` decodifica el anillo y devuelve error para una geometría `Point`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `live_test.go::TestLiveAreasAndAlerts` (`acp.Geometry.Polygon()` sobre la respuesta real); resultado: pass — 2026-12-22 — smn-API@da7d848
