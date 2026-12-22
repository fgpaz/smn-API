---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-03
kind: test
status: active
title: "Pruebas del mapa de pronóstico y fechas de actualización"
links:
  verifies: [RF-SMN-03]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas del mapa de pronóstico y fechas de actualización

## Alcance

Verifica [RF-SMN-03](../05_requirements/RF-SMN-03.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestForecastMapAndAreasDecode` (`geojson` con `ForecastPoint` y `short_term_alerts` con `duration`, `title`, `zones`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (`ForecastMap` real con puntos `Point`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestRetriesOn5xx` (decodifica `day_part_update`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (`ForecastUpdates` real con `day_part_update` y `last_current_forecast_update`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestRetriesOn5xx` (dos 502 y luego 200) y `client_test.go::TestRetryExhaustionReturnsError` (tres intentos fallidos); resultado: pass — 2026-12-22 — smn-API@da7d848
