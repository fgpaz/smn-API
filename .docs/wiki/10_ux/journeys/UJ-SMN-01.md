---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-01
kind: journey
status: active
title: "Un programa Go consulta el clima actual y el pronóstico de un lugar"
surface: api
links:
  experiences: [RS-SMN-01]
  stages: [FL-SMN-01, FL-SMN-06]
---

# Un programa Go consulta el clima actual y el pronóstico de un lugar

## Actor e intención

Un programa Go (por ejemplo el backend `fgpaz/clima`) quiere obtener el clima actual y el pronóstico semanal de una localidad sin gestionar autenticación ni reintentos.

## Contexto y disparador

El programa importa `github.com/fgpaz/smn-API`, crea un cliente con `smnapi.New()` y recibe un nombre de lugar (por ejemplo "Bariloche") o coordenadas. Necesita datos oficiales del SMN para mostrarlos o procesarlos.

## Etapas

1. **Crear el cliente:** `New()` configura la URL base, la API key del SMN (desde `SMN_APP_TOKEN` o `WithAPIKey`), el tipo de dispositivo, timeout y reintentos.
2. **Resolver el lugar:** `ResolveWithToday(ctx, "Bariloche")` aplica alias, busca, rankea y obtiene la localidad con clima actual.
3. **Obtener sesión:** el primer pedido autenticado crea el usuario anónimo y adjunta el JWT.
4. **Consultar clima actual:** `Today` devuelve temperatura, descripción, viento, humedad, presión, estación y visibilidad.
5. **Consultar pronóstico:** `Weekly` devuelve los días con mínima/máxima y los períodos mañana/tarde/noche.
6. **Manejar el resultado:** si hay datos recibe objetos tipados; si no hay observación, `nil`; ante falla persistente, un error con detalle.

## Éxito percibido

El programa obtiene `ResolvedToday.Location` y `ResolvedToday.Today` (y luego `Weekly`) sin escribir lógica de autenticación ni de reintentos, con solo la biblioteca estándar de Go.

## Fuera del recorrido

- Alertas, imágenes y favoritos (otros flujos y journeys).
- Persistencia o presentación de los datos.
