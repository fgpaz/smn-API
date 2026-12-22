---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-06
kind: flow
status: active
title: "Sesión anónima, reintentos y renovación del JWT"
links:
  fulfills: [RS-SMN-03]
---

# Sesión anónima, reintentos y renovación del JWT

## Objetivo

Que cualquier consulta autenticada obtenga y mantenga la sesión anónima del SMN, tolere fallas transitorias y devuelva errores o ausencia de datos de forma predecible.

## Alcance

Cubre `Client.request`, `Client.send`, `ensureToken`, `invalidateToken`, `CreateUser`, `Authenticate`, `jwtExpiry`, las opciones del cliente y `APIError`. Toda llamada a un endpoint autenticado atraviesa este flujo.

## Actores

- Un programa Go que importa `github.com/fgpaz/smn-API` (package `smnapi`).
- La API móvil del SMN en `https://apimobilecloud.smn.gob.ar/api/`.

## Pre/postcondiciones

- **Pre:** cliente creado con `New(...)` (la API key se toma de `SMN_APP_TOKEN` o `WithAPIKey`); opcionalmente `WithToken`, `WithAttempts`, `WithBackoff`, `WithHTTPClient`, `WithDeviceType`.
- **Post:** se devuelve el resultado decodificado (`decoded=true`), o ausencia de datos (`decoded=false, err=nil`), o un error tipado.

## Secuencia

### P1 · Verificar la sesión

`request` llama a `ensureToken`. Si hay token y no vence en el próximo minuto (según el claim `exp` del JWT), se reutiliza.

### P2 · Crear usuario anónimo si hace falta

`createUser` exige la API key configurada (`ErrMissingAPIKey` si falta), serializa la creación con un mutex, hace `POST users/create` con `device_type` y `password` (valor = API key del SMN), y guarda `token`, `tokenExp` y `user`. Si la respuesta no trae token, devuelve `*APIError`.

### P3 · Enviar el pedido HTTP

`send` arma la petición con `Accept: application/json`, `User-Agent: smn-API/1.0 (+https://github.com/fgpaz/smn-API)`, `Content-Type: application/json` si hay cuerpo y `Authorization: Bearer <token>` si hay sesión.

### P4 · Reintentar en 5xx o error de red

Si hubo error de transporte, de lectura o status `>= 500`, espera `backoff × 2^intento` (base 500 ms, 4 intentos por defecto; `WithBackoff(0)` desactiva la espera) y repite. Si se agotan los intentos, devuelve un error que envuelve el último fallo.

### P5 · Manejar 401/403

Si una llamada autenticada recibe `401` o `403` y todavía no se refrescó en este pedido, invalida el token actual y repite una sola vez con un token nuevo. Si vuelve a fallar, devuelve `*APIError`.

### P6 · Resolver 404 y 200 sin cuerpo

`404` y `2xx` con cuerpo vacío se devuelven como `(false, nil)`: los métodos del cliente devuelven `nil, nil` (slices `nil`).

### P7 · Decodificar o fallar

Una respuesta `2xx` con cuerpo JSON se decodifica en el tipo pedido; un `4xx` distinto de los anteriores devuelve `*APIError{Method, Path, StatusCode, Body}` sin reintentar. Un JSON inválido devuelve un error con método y ruta.

```mermaid
sequenceDiagram
participant C as smnapi.Client
participant S as API SMN
C->>C: P1 ensureToken
alt sin token vigente
C->>S: P2 POST users/create
S-->>C: {token, role, username}
end
C->>S: P3 GET/POST endpoint (Bearer)
alt 5xx o error de red
C->>C: P4 espera backoff exponencial
C->>S: P3 reintento
end
alt 401/403
C->>C: P5 invalidar token
C->>S: P3 reintento con token nuevo
end
S-->>C: P6 404/vacío o JSON
C->>C: P7 decodificar o *APIError
```

## Restricciones ADR

- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): sesión anónima con JWT de `users/create`.
- [ADR-SMN-03](../03_architecture/ADR-SMN-03.md): política de reintentos, ausencia de datos y errores.
