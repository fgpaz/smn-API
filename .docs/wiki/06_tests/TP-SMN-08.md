---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-08
kind: test
status: active
title: "Pruebas de la sesión anónima y renovación del JWT"
links:
  verifies: [RF-SMN-08]
  code:
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Pruebas de la sesión anónima y renovación del JWT

## Alcance

Verifica [RF-SMN-08](../05_requirements/RF-SMN-08.md) con `httptest` (offline) y contra la API real del SMN (`SMN_LIVE=1`).

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestTokenCachedAcrossCalls` (un solo `users/create` para tres llamadas; cuerpo con `device_type` y la API key como `password`; `Bearer` en cada llamada); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 1 - disposición: automated; evidencia: `live_test.go::TestLiveCreateUser` (usuario real con rol `USER_ANONYMOUS` y expiración futura); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestExpiredTokenIsRenewed` (`WithToken` con `exp` pasado dispara `users/create` y usa el token nuevo); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestReauthenticatesOnceOn403` (primer 403 → renueva y reintenta una vez); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestTokenCachedAcrossCalls` (`CreateUser` en vivo en `TestLiveCreateUser`; `Token()` y `User()` cacheados); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 5 - disposición: automated; evidencia: `client_test.go::TestAllEndpointsMethodAndPath` (`POST /authenticate` con 204 → nil) y `live_test.go::TestLiveUserPreferencesAndAuthenticate` (`Authenticate` real con el username del usuario anónimo); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 6 - disposición: automated; evidencia: `client_test.go::TestMissingAPIKey` (sin `SMN_APP_TOKEN` ni `WithAPIKey`, `CreateUser`, `Authenticate` y `Today` devuelven `ErrMissingAPIKey` sin hacer pedido HTTP; la búsqueda pública sigue funcionando); resultado: pass — 2026-12-22 — smn-API@da7d848
