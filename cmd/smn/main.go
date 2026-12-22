// Command smn is the command-line interface of the SMN mobile API client.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	smnapi "github.com/fgpaz/smn-API"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

type options struct {
	compact bool
	baseURL string
	token   string
}

func run(argv []string) int {
	opts, args := parseGlobalFlags(argv)
	if len(args) == 0 {
		usage()
		return 2
	}
	copts := []smnapi.Option{}
	if opts.baseURL != "" {
		copts = append(copts, smnapi.WithBaseURL(opts.baseURL))
	}
	if opts.token != "" {
		copts = append(copts, smnapi.WithToken(opts.token))
	}
	client := smnapi.New(copts...)
	ctx := context.Background()

	cmd, rest := args[0], args[1:]
	var out any
	var err error

	switch cmd {
	case "search":
		err = needArgs(rest, 1, "search <texto>")
		if err == nil {
			var res []smnapi.Location
			res, err = client.SearchLocations(ctx, rest[0])
			out = smnapi.RankLocations(res, rest[0])
		}
	case "nearest":
		err = needArgs(rest, 2, "nearest <lat> <lon>")
		if err == nil {
			lat, e1 := parseFloat(rest[0])
			lon, e2 := parseFloat(rest[1])
			if e1 != nil || e2 != nil {
				err = fmt.Errorf("lat/lon inválidos")
			} else {
				out, err = client.NearestLocation(ctx, lat, lon)
			}
		}
	case "resolve":
		err = needArgs(rest, 1, "resolve <lugar>")
		if err == nil {
			out, err = client.ResolveLocation(ctx, rest[0])
		}
	case "today":
		err = needArgs(rest, 1, "today <lugar>")
		if err == nil {
			var res *smnapi.ResolvedToday
			res, err = client.ResolveWithToday(ctx, rest[0])
			if err == nil {
				if res == nil {
					err = fmt.Errorf("sin observación activa para: %s", rest[0])
				} else {
					out = map[string]any{"location": res.Location.Place(), "today": res.Today}
				}
			}
		}
	case "weekly":
		err = needArgs(rest, 1, "weekly <lugar>")
		if err == nil {
			var loc *smnapi.Location
			loc, err = client.ResolveLocation(ctx, rest[0])
			if err == nil {
				if loc == nil {
					err = fmt.Errorf("no se encontró el lugar: %s", rest[0])
				} else {
					var wk *smnapi.Weekly
					wk, err = client.Weekly(ctx, loc.LocationSMNAPIID)
					out = map[string]any{"location": loc.Place(), "weekly": wk}
				}
			}
		}
	case "areas":
		out, err = client.AreaMap(ctx)
	case "alerts":
		err = needArgs(rest, 1, "alerts <lugar|area-id>")
		if err == nil {
			if id, ok := parseInt(rest[0]); ok {
				out, err = client.Alerts(ctx, id)
			} else {
				var loc *smnapi.Location
				loc, err = client.ResolveLocation(ctx, rest[0])
				if err == nil && loc == nil {
					err = fmt.Errorf("no se encontró el lugar: %s", rest[0])
				}
				if err == nil {
					var al *smnapi.Alerts
					al, err = client.Alerts(ctx, loc.AreaSMNAPIID)
					out = map[string]any{"location": loc.Place(), "alerts": al}
				}
			}
		}
	case "alerts-all":
		err = needArgs(rest, 1, "alerts-all <lugar|area-id>")
		if err == nil {
			if id, ok := parseInt(rest[0]); ok {
				out, err = client.AllAlerts(ctx, id)
			} else {
				var loc *smnapi.Location
				loc, err = client.ResolveLocation(ctx, rest[0])
				if err == nil && loc == nil {
					err = fmt.Errorf("no se encontró el lugar: %s", rest[0])
				}
				if err == nil {
					var al *smnapi.Alerts
					al, err = client.AllAlerts(ctx, loc.AreaSMNAPIID)
					out = map[string]any{"location": loc.Place(), "alerts": al}
				}
			}
		}
	case "short-term":
		err = needArgs(rest, 1, "short-term <lugar|location-id>")
		if err == nil {
			if id, ok := parseInt(rest[0]); ok {
				out, err = client.ShortTermAlert(ctx, id)
			} else {
				var loc *smnapi.Location
				loc, err = client.ResolveLocation(ctx, rest[0])
				if err == nil && loc == nil {
					err = fmt.Errorf("no se encontró el lugar: %s", rest[0])
				}
				if err == nil {
					var acp *smnapi.ShortTermAlert
					acp, err = client.ShortTermAlert(ctx, loc.LocationSMNAPIID)
					out = map[string]any{"location": loc.Place(), "short_term_alert": acp}
				}
			}
		}
	case "map":
		out, err = client.ForecastMap(ctx)
	case "updates":
		out, err = client.ForecastUpdates(ctx)
	case "radars":
		out, err = client.Radars(ctx)
	case "satellites":
		out, err = client.Satellites(ctx)
	case "wrf":
		out, err = client.WRF(ctx)
	case "favorites":
		err = needArgs(rest, 1, "favorites list|add|remove|pin|unpin [id]")
		if err == nil {
			action := rest[0]
			switch action {
			case "list":
				out, err = client.Favorites(ctx)
			case "add", "remove", "pin", "unpin":
				err = needArgs(rest, 2, "favorites "+action+" <id>")
				if err == nil {
					var id int
					id, err = strconv.Atoi(rest[1])
					if err == nil {
						switch action {
						case "add":
							err = client.AddFavorite(ctx, id)
						case "remove":
							err = client.RemoveFavorite(ctx, id)
						case "pin":
							err = client.PinFavorite(ctx, id)
						case "unpin":
							err = client.UnpinFavorite(ctx, id)
						}
						if err == nil {
							out = map[string]any{"ok": true, "action": action, "location_id": id}
						}
					}
				}
			default:
				err = fmt.Errorf("acción desconocida: %s", action)
			}
		}
	case "save-favorite":
		err = needArgs(rest, 1, "save-favorite <location-id>")
		if err == nil {
			var id int
			id, err = strconv.Atoi(rest[0])
			if err == nil {
				err = client.SaveFavoriteLocation(ctx, id)
				if err == nil {
					out = map[string]any{"ok": true, "smn_api_id": id}
				}
			}
		}
	case "save-last":
		err = needArgs(rest, 2, "save-last <lat> <lon>")
		if err == nil {
			lat, e1 := parseFloat(rest[0])
			lon, e2 := parseFloat(rest[1])
			if e1 != nil || e2 != nil {
				err = fmt.Errorf("lat/lon inválidos")
			} else {
				out, err = client.SaveLastLocation(ctx, lat, lon)
			}
		}
	case "save-notifications":
		err = needArgs(rest, 2, "save-notifications <push-token> <true|false>")
		if err == nil {
			var receive bool
			receive, err = strconv.ParseBool(rest[1])
			if err == nil {
				err = client.SaveNotifications(ctx, rest[0], receive)
				if err == nil {
					out = map[string]any{"ok": true, "push_token": rest[0], "receive_push": receive}
				}
			}
		}
	case "auth":
		out, err = client.CreateUser(ctx)
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		err = fmt.Errorf("comando desconocido: %s", cmd)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		var apiErr *smnapi.APIError
		if errors.As(err, &apiErr) && apiErr.Body != "" {
			fmt.Fprintln(os.Stderr, "respuesta:", apiErr.Body)
		}
		return 1
	}
	if err := printJSON(out, opts.compact); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}

func parseGlobalFlags(argv []string) (options, []string) {
	var opts options
	args := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		switch argv[i] {
		case "--compact":
			opts.compact = true
		case "--base-url":
			if i+1 < len(argv) {
				i++
				opts.baseURL = argv[i]
			}
		case "--token":
			if i+1 < len(argv) {
				i++
				opts.token = argv[i]
			}
		default:
			args = append(args, argv[i])
		}
	}
	return opts, args
}

func printJSON(v any, compact bool) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if !compact {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := os.Stdout.Write(buf.Bytes())
	return err
}

func needArgs(args []string, n int, usageLine string) error {
	if len(args) < n {
		return fmt.Errorf("faltan argumentos: uso `smn %s`", usageLine)
	}
	return nil
}

func parseFloat(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("número inválido: %q", s)
	}
	return v, nil
}

func parseInt(s string) (int, bool) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, false
	}
	return v, true
}

func usage() {
	fmt.Fprint(os.Stderr, `smn - cliente de la API móvil del SMN (Argentina)

Uso: smn [--compact] [--base-url URL] [--token JWT] <comando> [argumentos]

Entorno:
  SMN_APP_TOKEN   API key propia del SMN (entregada por el SMN; obligatoria para rutas protegidas)
  SMN_BASE_URL     URL base alternativa (por defecto https://apimobilecloud.smn.gob.ar/api/)

Búsqueda y lugares:
  search <texto>                  GET locations/search/{texto} (público)
  nearest <lat> <lon>             GET locations/coord (público)
  resolve <lugar>                 mejor coincidencia tras alias + ranking
  today <lugar>                   condiciones actuales (forecast/today/{id})
  weekly <lugar>                  pronóstico semanal (forecast/weekly/{id})

Alertas:
  areas                             GET locations/areas/map (~171 áreas)
  alerts <lugar|area-id>          GET alerts/{area_id}
  alerts-all <lugar|area-id>      GET alerts/all/{area_id}
  short-term <lugar|location-id>  GET alerts/short_term/{location_id} (ACP)
  map                               GET forecast/map (temperaturas + ACP)
  updates                           GET forecast/updates

Imágenes (URLs prefirmadas, ~60 h):
  radars                            GET radars/all
  satellites                       GET satellites/all
  wrf                               GET wrf/all

Favoritos y preferencias:
  favorites list                  GET locations/favorites
  favorites add <id>              POST locations/favorites/add      [id]
  favorites remove <id>           POST locations/favorites/remove   [id]
  favorites pin <id>              POST locations/favorites/pin      [id]
  favorites unpin <id>            POST locations/favorites/unpin    [id]
  save-favorite <id>              POST users/favorite_location/save {"smn_api_id":id}
  save-last <lat> <lon>           POST users/last_location/save     {"lat":..,"lon":..}
  save-notifications <token> <true|false>
                                    POST users/notifications/save     {"push_token":..,"receive_push":..}

Usuario:
  auth                              POST users/create (usuario anónimo + JWT)
`)
}
