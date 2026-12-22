---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-01
kind: test
status: active
title: "Pruebas de búsqueda, ranking y lugar más cercano"
links:
  verifies: [RF-SMN-01]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de búsqueda, ranking y lugar más cercano

## Alcance

Verifica [RF-SMN-01](../05_requirements/RF-SMN-01.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestSearchEscapesAndRanks` (verifica `GET /api/locations/search/Buenos%20Aires`, `Accept: application/json` y ausencia de `Authorization`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLivePublicSearchAndCoord` (búsqueda real "Buenos Aires" y alias "Capital Federal"); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestNearestLocationQueryAndShape` (query `lat=-34.6&lon=-58.4` y decodificación de `LocationDetail`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestLocationDetailAcceptsObjectAndArray` (formas objeto y array); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `live_test.go::TestLivePublicSearchAndCoord` (coordenada real -34.6,-58.4 → id 4864, área 762); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestSearchEscapesAndRanks` (Ciudad Autónoma de Buenos Aires queda primera) y `client_test.go::TestHelpers` (Rosario exacto por encima de Rosario de la Frontera y Aeroparque Rosario, sin modificar la entrada); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestHelpers` (`BaseName`, `IsStation`, `ApplyAlias` para "Capital Federal", "CABA" y un texto sin alias); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 5 - disposición: automated; evidencia: `client_test.go::TestResolveWithTodaySkipsCandidatesWithoutData` (el primer candidato da 404 y cae al siguiente); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 5 - disposición: automated; evidencia: `live_test.go::TestLiveForecast` (`ResolveWithToday(ctx, "Bariloche")` → id 137); resultado: pass — 2026-12-22 — smn-API@da7d848
