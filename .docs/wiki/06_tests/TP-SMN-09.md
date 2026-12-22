---
wiki_contract: WIKI-CONTRACT-v1
id: TP-SMN-09
kind: test
status: active
title: "Pruebas del transporte HTTP y la semántica de errores"
links:
  verifies: [RF-SMN-09]
  code:
    - path: client_test.go
      role: test
---

# Pruebas del transporte HTTP y la semántica de errores

## Alcance

Verifica [RF-SMN-09](../05_requirements/RF-SMN-09.md) con `httptest`, sin red.

## Casos

- Criterio 1 - disposición: automated; evidencia: `client_test.go::TestRetriesOn5xx` (dos 502 con backoff de 1 ms y luego 200; exactamente 3 intentos); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 2 - disposición: automated; evidencia: `client_test.go::TestRetryExhaustionReturnsError` (3 intentos fallidos con `WithAttempts(3)` devuelven error); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 3 - disposición: automated; evidencia: `client_test.go::TestNotFoundAndEmptyBodyReturnNil` (404 y 200 sin cuerpo → `(nil, nil)` en today, alerts, alerts/all, short_term y favorites); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 4 - disposición: automated; evidencia: `client_test.go::TestClientErrorIsAPIErrorAndNotRetried` (400 → `*APIError{Method, Path, StatusCode, Body}` y un solo intento); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 5 - disposición: automated; evidencia: `client_test.go::TestDefaultConfig` (URL base, sin API key embebida, `ANDROID`, timeout 40 s, 4 intentos, backoff 500 ms), `client_test.go::TestEnvAndOptions` (`SMN_BASE_URL`, `SMN_APP_TOKEN`, `WithAPIKey`, `With*`) y `client_test.go::TestMissingAPIKey` (`ErrMissingAPIKey` sin pedido HTTP); resultado: pass — 2026-12-22 — smn-API@da7d848
- Criterio 6 - disposición: automated; evidencia: `client_test.go::TestDefaultConfig` (constantes de tiempo, intervalos de refresco, códigos HTTP y `PollIntervals`, sin API key embebida) y `client_test.go::TestHelpers` (`LocationAliases`/marcadores); resultado: pass — 2026-12-22 — smn-API@da7d848
