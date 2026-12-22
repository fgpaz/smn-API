---
wiki_contract: WIKI-CONTRACT-v1
id: ADR-SMN-03
kind: decision
status: active
title: "Semántica de ausencia de datos, reintentos y errores tipados"
approved_by: "Gabriel Paz"
approved_at: "2026-12-22"
approval_evidence: "Instrucción de Gabriel en el hilo T3 8625d23f (2026-12-22) de integrar todo lo nuestro en las APIs internas de Clima en Go; decisión técnica derivada, documentada en la wiki."
links:
  affects: [FL-SMN-01, FL-SMN-06, RF-SMN-02, RF-SMN-07, RF-SMN-08, RF-SMN-09]
---

# Semántica de ausencia de datos, reintentos y errores tipados

## Contexto

La API móvil del SMN es intermitente: durante las pruebas devolvió `502 Bad Gateway` en ráfagas, responde `403` sin token, `404` o `200` con cuerpo vacío cuando no hay datos (por ejemplo ACP inactiva o un id inexistente), y el JWT anónimo vence a los 30 días. La app oficial interpreta `404`/`204`/cuerpo vacío como ausencia de datos.

## Decisión

- `404` y `2xx` con cuerpo vacío se traducen a `(nil, nil)` en todos los métodos del cliente (slices `nil`).
- Ante `5xx` o error de red se reintenta hasta 4 veces (configurable con `WithAttempts`) con backoff exponencial base 500 ms (`WithBackoff`), respetando la cancelación del contexto. Al agotarse se devuelve un error que envuelve la última falla.
- Ante `401`/`403` en una llamada autenticada se invalida el JWT y se repite una sola vez con un token nuevo; si persiste, `*APIError`.
- Cualquier otro `4xx` devuelve `*APIError{Method, Path, StatusCode, Body}` sin reintentar.
- El JWT vencido se detecta por el claim `exp` (sin verificar firma) y se renueva antes de usarlo; `WithToken` permite reutilizar uno persistido.
- Las mutaciones de favoritos usan cuerpo JSON `[id]`; el resto de los POST usan objetos JSON con los campos exactos que espera la app.

## Consecuencias

- El consumidor distingue «sin datos» (`nil, nil`) de error real (`err != nil`), sin inspeccionar códigos HTTP.
- Los `502` transitorios quedan absorbidos por los reintentos; una caída prolongada lanza un error con la cadena de causa.
- Los tests pueden fijar los códigos y cuerpos con `httptest` sin salir a internet.

## Alternativas descartadas

- **Tratar `404` como error**: rompería los casos normales de ACP inactiva o área sin alerta.
- **Reintentar todos los `4xx`**: no corrige la causa y multiplica pedidos.
- **Guardar el token en disco dentro de la librería**: acoplaría el cliente a un almacenamiento que no le corresponde; el consumidor puede persistirlo y pasarlo con `WithToken`.
- **Ignorar el `exp` y esperar un `403`**: duplicaría pedidos fallidos y agotaría la renovación única; leer `exp` evita el pedido fallido.

## Revisar si

- El SMN cambia la escala de errores o deja de devolver `404`/cuerpo vacío para «sin datos».
- Se decide persistir la sesión o compartirla entre procesos.
