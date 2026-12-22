<!-- RF×DP: Generated — do not edit by hand -->
<!-- rf_digest: sha256:b621ae34a2f29f673defbe0bb837a626fec7e47afba55abf7bdd1520924809df -->

# Incidencia RF × DP

## Matriz de diseño por componente

Fila: lo que un componente debe cumplir. Columna: el diseño de un componente. Una marca quiere decir que, si cambia el diseño de la columna, hay que revisar lo que cumple la fila.

Veredicto: **desacoplada**: hay un orden que funciona: se construye y se cambia en ese orden. 1 independientes, 3 desacoplados, 0 dentro de un lazo.

### En orden de construcción

| N.º | Componente | Estado | Necesita primero | Lo altera sin ser su dependencia | Si cambia, revisar |
| --- | --- | --- | --- | --- | --- |
| 1 | `CMP-SMN-HTTP` | independiente | — | — | `CMP-SMN-CLI`, `CMP-SMN-ENDPOINTS`, `CMP-SMN-SESSION` |
| 2 | `CMP-SMN-SESSION` | desacoplada | `CMP-SMN-HTTP` | — | `CMP-SMN-CLI`, `CMP-SMN-ENDPOINTS` |
| 3 | `CMP-SMN-ENDPOINTS` | desacoplada | `CMP-SMN-HTTP`, `CMP-SMN-SESSION` | — | `CMP-SMN-CLI` |
| 4 | `CMP-SMN-CLI` | desacoplada | `CMP-SMN-ENDPOINTS`, `CMP-SMN-HTTP`, `CMP-SMN-SESSION` | — | — |

```text
                    1 2 3 4
1 CMP-SMN-HTTP      ■ · · ·
2 CMP-SMN-SESSION   X ■ · ·
3 CMP-SMN-ENDPOINTS X X ■ ·
4 CMP-SMN-CLI       X X X ■
```

`■` su propio diseño · `X` dependencia declarada · `u` uso en el código sin declarar · `A` la columna lo altera, declarado en `altered_by` · `W` la columna escribe una tabla de la fila · `S` mismo requisito.
Una celda vacía dice que no se encontró relación, no que se haya probado que no existe.

## Qué componente decide cada requisito

Incidencia declarada; una celda ausente no prueba independencia.

Cobertura: 10/10 RF con mapa.

## Columnas DP

1. `component:fgpaz/smn-api#CMP-SMN-CLI`
2. `component:fgpaz/smn-api#CMP-SMN-ENDPOINTS`
3. `component:fgpaz/smn-api#CMP-SMN-HTTP`
4. `component:fgpaz/smn-api#CMP-SMN-SESSION`

## Filas RF (columnas con 1)

- `fgpaz/smn-api#RF-SMN-01`: 2
- `fgpaz/smn-api#RF-SMN-02`: 2
- `fgpaz/smn-api#RF-SMN-03`: 2
- `fgpaz/smn-api#RF-SMN-04`: 2
- `fgpaz/smn-api#RF-SMN-05`: 2
- `fgpaz/smn-api#RF-SMN-06`: 2
- `fgpaz/smn-api#RF-SMN-07`: 2
- `fgpaz/smn-api#RF-SMN-08`: 4
- `fgpaz/smn-api#RF-SMN-09`: 3
- `fgpaz/smn-api#RF-SMN-10`: 1

## Restricciones

