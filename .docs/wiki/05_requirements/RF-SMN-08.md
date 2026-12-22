---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-08
kind: requirement
status: active
title: "Sesión anónima del SMN y renovación del JWT"
links:
  implements: [FL-SMN-06]
  code:
    - path: session.go
      role: behavior
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Sesión anónima del SMN y renovación del JWT

## Propósito

Obtener, cachear y renovar automáticamente el JWT anónimo que exige la API móvil del SMN, sin que el llamador administre usuario, password ni expiración.

## Comportamiento ordenado

- `CreateUser(ctx)` hace `POST users/create` con `{"device_type": deviceType, "password": apiKey}` (`deviceType` por defecto `ANDROID`; `apiKey` es la API key propia del SMN, tomada de `SMN_APP_TOKEN` o de `WithAPIKey`; el repositorio no guarda la clave) y devuelve `*User{Token, Role, Username}`. Si falta la API key devuelve `ErrMissingAPIKey` sin hacer el pedido HTTP.
- Al crear usuario se guardan `token`, `tokenExp` (claim `exp` del JWT decodificado sin verificar firma) y `user`. La creación se serializa con un mutex.
- `ensureToken(ctx)` reutiliza el token si existe y no vence dentro del próximo minuto; si venció o no hay token, crea un usuario nuevo.
- `WithToken(token)` precarga un JWT (por ejemplo persistido por el consumidor) y calcula su expiración.
- `Token()` devuelve el JWT cacheado y `User()` una copia del usuario anónimo.
- En una llamada autenticada que recibe `401` o `403`, `request` invalida el token actual y repite una sola vez con un token nuevo.
- `Authenticate(ctx, username)` hace `POST authenticate` con `{"password": apiKey, "username": username}`; `204` sin cuerpo devuelve `nil, nil`; si devuelve token, lo cachea. Si falta la API key devuelve `ErrMissingAPIKey`.

## Superficies

- `api` — un programa Go que importa `smnapi` — usa métodos autenticados sin gestionar la sesión, o llamando a `CreateUser`/`Authenticate`/`Token`/`User` directamente.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `username string`, opciones `WithToken`, `WithDeviceType`, `WithAPIKey`; variable de entorno `SMN_APP_TOKEN`.
- Salida: `*User` (`token`, `role`, `username`), `string` (token), `error`.

```go
type User struct {
	Token    string `json:"token"`
	Role     string `json:"role"`
	Username string `json:"username"`
}
```

## Errores

### E1 · token_missing

«smnapi: POST users/create: HTTP 200: respuesta sin token»

Si `users/create` no devuelve un token, se devuelve `*APIError` con el cuerpo y no se cachea sesión.

### E2 · api_http_error

«smnapi: POST users/create failed after 4 attempts: ...»

Los `5xx` de `users/create` se reintentan; al agotarse se devuelve el error envuelto. Un `4xx` devuelve `*APIError`.

### E3 · missing_api_key

«smnapi: falta la API key del SMN: definí SMN_APP_TOKEN o usá WithAPIKey»

Sin API key configurada no se hace ningún pedido HTTP: `CreateUser`, `Authenticate` y las llamadas autenticadas devuelven `ErrMissingAPIKey`. Las rutas públicas siguen funcionando.

## Criterios de aceptación

1. El primer pedido autenticado crea un usuario anónimo con `device_type` y la API key del SMN como `password`, y las llamadas siguientes reutilizan el JWT.
2. Un JWT vencido (claim `exp` en el pasado), incluso precargado con `WithToken`, se renueva automáticamente.
3. Ante `401`/`403` en una llamada autenticada, se invalida el token y se reintenta una sola vez con un token nuevo.
4. `CreateUser` devuelve `User` con token, rol y username; `Token()` y `User()` exponen el estado cacheado.
5. `Authenticate` envía `{password, username}` y trata `204` como `(nil, nil)`.
6. Sin API key configurada, `CreateUser`, `Authenticate` y las llamadas autenticadas devuelven `ErrMissingAPIKey` sin hacer pedido HTTP.
