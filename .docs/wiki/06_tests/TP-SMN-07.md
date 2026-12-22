---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-07
kind: test
status: active
title: "Pruebas de favoritos y preferencias del usuario SMN"
links:
  verifies: [RF-SMN-07]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de favoritos y preferencias del usuario SMN

## Alcance

Verifica [RF-SMN-07](../05_requirements/RF-SMN-07.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestFavoriteMutationsSendJSONArray` (cuerpos `[4864]` y `Content-Type: application/json` en add, pin, unpin y remove) y `client_test.go::TestEnvAndOptions` (cuerpo `[7]`); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestFavoriteMutationsSendJSONArray` (decodifica `Favorite` con `HasPin`) y `live_test.go::TestLiveFavoritesRoundTrip` (add → pin → unpin → remove contra la API real); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestUserPreferenceBodies` (`{"push_token":"push-1","receive_push":true}` y `{"smn_api_id":137}`) y `live_test.go::TestLiveUserPreferencesAndAuthenticate`; resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestUserPreferenceBodies` (`{"lat":-41.1335,"lon":-71.3103}` y `LocationDetail` con id 137 y área 832) y `live_test.go::TestLiveUserPreferencesAndAuthenticate` (id 4864, área 762); resultado: pass — 2026-12-22 — smn-API@da7d848
