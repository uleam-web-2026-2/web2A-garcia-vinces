package transporte

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Herramientas(eventos *latent.ServicioEventos, tokens *sesion.Tokens) http.Handler {
	servidor := mcp.NewServer(&mcp.Implementation{Name: "latent", Version: "0.1.0"}, nil)
	registrar := func(nombre, descripcion string, operacion func(context.Context, sesion.Sesion, argumentosEvento) (any, error)) {
		mcp.AddTool(servidor, &mcp.Tool{Name: nombre, Description: descripcion},
			func(ctx context.Context, _ *mcp.CallToolRequest, args argumentosEvento) (*mcp.CallToolResult, any, error) {
				identidad, ok := sesion.DelContexto(ctx)
				resultado := "rechazado"
				defer func() {
					slog.InfoContext(ctx, "mcp", "herramienta", nombre, "usuario_id", identidad.UsuarioID, "resultado", resultado)
				}()
				if !ok || identidad.Rol != sesion.RolAnfitrion {
					return nil, nil, fmt.Errorf("esta herramienta requiere una cuenta de anfitrión")
				}
				salida, err := operacion(ctx, identidad, args)
				if err != nil {
					return nil, nil, fmt.Errorf("no se pudo realizar la operación con los datos indicados")
				}
				resultado = "ok"
				return nil, salida, nil
			})
	}
	registrar("listar_mis_eventos", "Lista los eventos de tu cuenta de anfitrión.", func(ctx context.Context, s sesion.Sesion, _ argumentosEvento) (any, error) {
		lista, err := eventos.Listar(ctx, s.UsuarioID)
		if err != nil {
			return nil, err
		}
		salida := make([]eventoMCP, 0, len(lista))
		for _, e := range lista {
			salida = append(salida, eventoMCP{e.ID, e.Nombre, e.Estado})
		}
		return map[string]any{"eventos": salida}, nil
	})
	registrar("ver_resumen_evento", "Consulta la participación en un evento propio. Indica id.", func(ctx context.Context, s sesion.Sesion, args argumentosEvento) (any, error) {
		invitados, fotos, err := eventos.Participacion(ctx, s.UsuarioID, args.ID)
		return map[string]any{"id": args.ID, "invitados": invitados, "fotos": fotos}, err
	})
	registrar("cambiar_estado_evento", "Cambia el estado de un evento propio. Indica id y estado solicitado.", func(ctx context.Context, s sesion.Sesion, args argumentosEvento) (any, error) {
		e, err := eventos.CambiarEstado(ctx, s.UsuarioID, args.ID, args.Estado)
		return eventoMCP{e.ID, e.Nombre, e.Estado}, err
	})

	// En Render el proxy reenvía las solicitudes a la app mediante loopback,
	// mientras conserva el Host público. La protección local del SDK rechaza
	// ese caso; la desactivamos solo si Render define su hostname y validamos
	// cada solicitud contra ese hostname.
	hostRender := strings.TrimSpace(os.Getenv("RENDER_EXTERNAL_HOSTNAME"))
	stream := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return servidor }, &mcp.StreamableHTTPOptions{
		Stateless:                  true,
		JSONResponse:               true,
		DisableLocalhostProtection: hostRender != "",
	})
	guardia := tokens.Autenticar(stream)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hostRender != "" && !strings.EqualFold(r.Host, hostRender) {
			http.Error(w, "Forbidden: invalid Host header", http.StatusForbidden)
			return
		}
		if token := r.URL.Query().Get("token"); token != "" && r.Header.Get("Authorization") == "" {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+token)
			r.URL.RawQuery = ""
			r.RequestURI = r.URL.RequestURI()
		}
		guardia.ServeHTTP(w, r)
	})
}

type argumentosEvento struct {
	ID     uint   `json:"id,omitempty" jsonschema:"Identificador del evento propio"`
	Estado string `json:"estado,omitempty" jsonschema:"Estado solicitado"`
}

type eventoMCP struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
	Estado string `json:"estado"`
}
