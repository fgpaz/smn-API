---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-05
kind: journey
status: active
title: "Un programa Go atraviesa la intermitencia del SMN y la renovación del JWT"
surface: api
links:
  experiences: [RS-SMN-03]
  stages: [FL-SMN-06, FL-SMN-01, FL-SMN-02]
---

# Un programa Go atraviesa la intermitencia del SMN y la renovación del JWT

## Actor e intención

Un programa Go quiere seguir consultando el SMN aunque el servicio devuelva `502` en ráfagas, el JWT esté vencido o la API conteste `404`/vacío.

## Contexto y disparador

El programa corre consultas periódicas (por ejemplo, alertas cada 5 minutos) con un cliente `smnapi.Client` de larga vida.

## Etapas

1. **Sesión:** en el primer pedido autenticado se crea un usuario anónimo; el JWT se cachea y se reutiliza hasta cerca de su `exp`.
2. **Pedido:** cada llamada arma el request con `Accept: application/json`, `Bearer` y `Content-Type` si corresponde.
3. **Reintentos:** ante `5xx` o error de red reintenta con backoff exponencial (4 intentos por defecto, base 500 ms).
4. **Renovación:** ante `401`/`403` invalida el token y reintenta una sola vez.
5. **Sin datos vs. error:** `404` o `200` vacío → `nil, nil`; otro `4xx` → `*APIError`; reintentos agotados → error envuelto.
6. **Consulta útil:** con la sesión renovada continúa con los flujos de clima y alertas.

## Éxito percibido

El programa no se cae por un `502` aislado, no reprocesa un `404` como error y, cuando el servicio falla de forma persistente, recibe un error claro con método, ruta y código.

## Fuera del recorrido

- Circuit breakers o caché en disco.
- Disponibilidad del servicio del SMN.
