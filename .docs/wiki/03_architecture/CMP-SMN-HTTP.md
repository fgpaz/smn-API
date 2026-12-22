---
wiki_contract: WIKI-CONTRACT-v1
id: CMP-SMN-HTTP
kind: component
status: active
title: "Transporte HTTP, opciones y errores tipados"
links:
  supports: [RF-SMN-09]
  decided_by: [ADR-SMN-03]
  code:
    - path: client.go
      role: behavior
    - path: config.go
      role: behavior
---

# Transporte HTTP, opciones y errores tipados

## Responsabilidad

Ejecutar cada pedido HTTP contra la API móvil del SMN con los encabezados correctos, reintentar ante fallas transitorias, y devolver status y cuerpo al resto del cliente sin interpretar autorización ni datos.

## Diseño elegido

- `Client` guarda configuración (`baseURL`, `http.Client`, `apiKey`, `deviceType`, `attempts`, `backoff`, `now`) y estado de sesión (`token`, `tokenExp`, `user`) protegido por un mutex.
- `New(opts...)` fija: URL base `https://apimobilecloud.smn.gob.ar/api/` (o `SMN_BASE_URL`), timeout 40 s, API key leída de `SMN_APP_TOKEN` (o `WithAPIKey`; sin valor embebido en el repositorio), `ANDROID`, 4 intentos y backoff base de 500 ms.
- La API key es propia y fue entregada directamente por el SMN. Sin clave, `CreateUser`/`Authenticate` y toda llamada autenticada devuelven `ErrMissingAPIKey` sin hacer el pedido HTTP; las rutas públicas siguen funcionando.
- `send` arma el pedido con `Accept: application/json`, `User-Agent: smn-API/1.0 (+https://github.com/fgpaz/smn-API)`, `Content-Type: application/json` si hay cuerpo y `Authorization: Bearer <token>` si se pasó token.
- Reintenta ante error de transporte, error de lectura o status `>= 500` esperando `backoff × 2^intento`; al agotar intentos envuelve el último fallo.
- Devuelve el status y el cuerpo tal cual para status `< 500`; la interpretación de `404`, `401/403`, otros `4xx` y JSON es responsabilidad de `CMP-SMN-SESSION`.
- `APIError` lleva `Method`, `Path`, `StatusCode` y `Body`.
- `config.go` concentra constantes: `DefaultBaseURL`, `EnvAPIKey` (`SMN_APP_TOKEN`), `EnvBaseURL` (`SMN_BASE_URL`), `DeviceTypeAndroid`, `DeviceTypeIOS`, `AppTimeout`, `RefetchInterval`, `WeatherForecastRefetchInterval`, `AlertsRefetchInterval`, `ShortTermAlertRefetchInterval`, `HTTPCodeOK`, `HTTPCodeNoContent`, `HTTPCodeUnauthorized`, `HTTPCodeNotFound`, `HTTPCodeError`, `LocationAliases`, `StationMarkers`, `PollIntervals` y `APIKey()`.

## Dependencias

- Ninguna: es la base del cliente y no importa otros componentes del repositorio.

## Restricciones

- Solo biblioteca estándar de Go (sin dependencias externas).
- Nunca reintenta `4xx`; el `backoff` respeta la cancelación del contexto.
- El token nunca se registra en logs ni se imprime.
