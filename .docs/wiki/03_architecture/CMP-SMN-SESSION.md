---
wiki_contract: WIKI-CONTRACT-v1
id: CMP-SMN-SESSION
kind: component
status: active
title: "Sesión anónima y orquestación de pedidos autenticados"
links:
  supports: [RF-SMN-08]
  depends_on: [CMP-SMN-HTTP]
  decided_by: [ADR-SMN-02, ADR-SMN-03]
  code:
    - path: session.go
      role: behavior
---

# Sesión anónima y orquestación de pedidos autenticados

## Responsabilidad

Mantener la sesión anónima del SMN (usuario, JWT y su vencimiento) y decidir, para cada pedido, si lleva token, si hay que renovarlo, si la respuesta significa «sin datos» o si es un error tipado.

## Diseño elegido

- `ensureToken(ctx)` reutiliza el JWT si existe y no vence dentro del próximo minuto (claim `exp` decodificado sin verificar firma en `jwtExpiry`); si no, llama a `createUser`.
- `createUser` exige la API key configurada (`ErrMissingAPIKey` si falta), serializa la creación con el mutex del cliente, hace `POST users/create` con `{"device_type": ..., "password": <API key del SMN>}` (el campo JSON del API se llama `password`) y guarda `token`, `tokenExp` y `user`. `CreateUser` es el método público equivalente.
- `request(ctx, method, path, body, auth, out)` orquesta:
  - agrega el token si `auth` es verdadero;
  - llama a `send` (componente `CMP-SMN-HTTP`);
  - `404` y `2xx` con cuerpo vacío → `(false, nil)`;
  - `401/403` con `auth` → invalida el token actual y repite una sola vez; si persiste, `*APIError`;
  - otro `4xx` → `*APIError`;
  - `2xx` con cuerpo → `json.Unmarshal` en `out`; error de decodificación con método y ruta.
- `Authenticate(ctx, username)` hace `POST authenticate` con `{"password": <API key del SMN>, "username": ...}`; `204` sin cuerpo → `(nil, nil)`; si devuelve token, lo cachea.
- `WithToken(token)` precarga un JWT; `Token()` y `User()` exponen el estado cacheado como copia.

## Dependencias

- `CMP-SMN-HTTP` — recibe `Client.send` para ejecutar los pedidos HTTP con reintentos.

## Restricciones

- Solo un usuario anónimo por `Client`; la creación de tokens se serializa para evitar sesiones duplicadas concurrentes.
- No persiste el token en disco: el consumidor decide si lo guarda y lo recarga con `WithToken`.
- El `exp` del JWT se lee sin validar la firma; si el token no es un JWT parseable, se usa tal cual (expiración desconocida).
