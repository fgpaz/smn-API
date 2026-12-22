---
wiki_contract: WIKI-CONTRACT-v1
id: RS-SMN-03
kind: outcome
status: active
title: "Consultas resilientes frente a la intermitencia y la sesión del SMN"
---

# Consultas resilientes frente a la intermitencia y la sesión del SMN

## Resultado observable

Una consulta al SMN sobrevive a los `502` intermitentes del servicio, a la expiración del JWT anónimo y a las respuestas sin datos (`404` o `200` vacío) sin que el llamador tenga que programar esa lógica; si el servicio falla de forma persistente, recibe un error tipado con método, ruta, código HTTP y cuerpo.

## Beneficiario

El programa Go que consume el cliente (y la persona que usa la CLI): no se ve obligado a reimplementar reintentos, sesión anónima ni interpretación de respuestas vacías.

## Criterios de éxito

- El primer pedido autenticado crea un usuario anónimo y reutiliza su JWT; el token vencido se renueva antes de usarse.
- Ante `401/403`, invalida el token y reintenta una sola vez.
- Ante `5xx` o error de red reintenta con backoff exponencial (4 intentos por defecto, base 500 ms) y, si se agotan, devuelve un error que envuelve la última falla.
- `404` y `200` sin cuerpo devuelven `(nil, nil)`.
- Otros `4xx` devuelven `*APIError` sin reintentar.

## Fuera de alcance del RS

- Circuit breakers, caché en disco o rate limiting propio.
- Cambios del lado del servidor del SMN o de la disponibilidad del servicio.
