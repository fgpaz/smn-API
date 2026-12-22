---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-02
kind: test
status: active
title: "Pruebas de condiciones actuales y pronóstico semanal"
links:
  verifies: [RF-SMN-02]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de condiciones actuales y pronóstico semanal

## Alcance

Verifica [RF-SMN-02](../05_requirements/RF-SMN-02.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestTokenCachedAcrossCalls` (`GET /forecast/today/137` con `Authorization: Bearer <token>` y decodificación de `temperature`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (clima actual real de Bariloche: id 137, `updated_date`, `weather_icon_id`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestWeeklyAcceptsObjectAndArray` (respuesta objeto con `forecasts` y forma histórica de array); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (`Weekly(ctx, 137)` real con días y fechas); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestNotFoundAndEmptyBodyReturnNil` (`forecast/today/999` con 404 devuelve `(nil, nil)`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestResolveWithTodaySkipsCandidatesWithoutData` (`ResolvedToday{Location, Today}`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (`ResolveWithToday` real); resultado: pass — 2026-12-22 — smn-API@da7d848
