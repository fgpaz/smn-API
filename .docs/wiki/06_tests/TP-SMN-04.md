---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-04
kind: test
status: active
title: "Pruebas de áreas de alerta y alertas por área"
links:
  verifies: [RF-SMN-04]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de áreas de alerta y alertas por área

## Alcance

Verifica [RF-SMN-04](../05_requirements/RF-SMN-04.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestForecastMapAndAreasDecode` (área 3330 con niveles, provincias, departamentos y `MultiPolygon` decodificado); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveAreasAndAlerts` (más de 100 áreas, área 762 presente con `MultiPolygon`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestAlertsEndpoints` (`GET /alerts/762`, `reports`, `warnings` y niveles); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `live_test.go::TestLiveAreasAndAlerts` (`Alerts(ctx, 762)` real con `updated_date` y `warnings`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestAlertsEndpoints` (`GET /alerts/all/762` y desenvuelto de `{"alerts": ...}`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `live_test.go::TestLiveAreasAndAlerts` (`AllAlerts(ctx, 762)` coincide con `Alerts`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestNotFoundAndEmptyBodyReturnNil` (`/alerts/4864` y `/alerts/all/4864` con 404 devuelven `(nil, nil)`) y `live_test.go::TestLiveAreasAndAlerts` (id 4864 real → nil); resultado: pass — 2026-12-22 — smn-API@da7d848
