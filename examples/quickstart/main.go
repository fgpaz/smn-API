// Quickstart: resuelve un lugar, muestra el clima actual, el pronóstico y las alertas.
//
// Requiere SMN_APP_TOKEN (API key propia entregada por el SMN).
//
//	go run ./examples/quickstart [lugar]
package main

import (
	"context"
	"fmt"
	"os"

	smnapi "github.com/fgpaz/smn-API"
)

func main() {
	place := "Bariloche"
	if len(os.Args) > 1 {
		place = os.Args[1]
	}

	ctx := context.Background()
	c := smnapi.New()

	res, err := c.ResolveWithToday(ctx, place)
	if err != nil {
		panic(err)
	}
	if res == nil {
		fmt.Println("sin observación activa para:", place)
		return
	}
	fmt.Printf("%s (%s) → %.1f °C, %s\n",
		res.Location.LocationName, res.Location.LocationProvince,
		res.Today.Temperature, res.Today.WeatherDescription)

	acp, err := c.ShortTermAlert(ctx, res.Location.LocationSMNAPIID)
	if err != nil {
		panic(err)
	}
	if acp != nil {
		fmt.Printf("ACP vigente hasta %s: %s\n", acp.EndDate, acp.Title)
	}

	alerts, err := c.Alerts(ctx, res.Location.AreaSMNAPIID)
	if err != nil {
		panic(err)
	}
	if alerts != nil && len(alerts.Reports) > 0 {
		for _, r := range alerts.Reports {
			fmt.Printf("Alerta %s: %s\n", r.EventType.Name, r.Levels[0].Level.Description)
		}
	} else {
		fmt.Println("Sin alertas para el área")
	}
}
