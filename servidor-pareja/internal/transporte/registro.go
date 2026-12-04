package transporte

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/go-chi/chi/v5/middleware"
)

// RegistroSeguro registra solo el path, sin consultas ni cabeceras.
type RegistroSeguro struct{}

func RegistroJSON(siguiente http.Handler) http.Handler {
	conRegistro := middleware.RequestLogger(RegistroSeguro{})(siguiente)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conRegistro.ServeHTTP(w, sesion.PrepararRegistro(r))
	})
}

func (RegistroSeguro) NewLogEntry(r *http.Request) middleware.LogEntry {
	return registroHTTP{r: r}
}

type registroHTTP struct{ r *http.Request }

func (l registroHTTP) Write(estado, bytes int, _ http.Header, duracion time.Duration, extra any) {
	if estado == 0 {
		estado = http.StatusOK
	}
	slog.InfoContext(l.r.Context(), "http", "metodo", l.r.Method, "ruta", l.r.URL.Path,
		"usuario_id", sesion.UsuarioDelRegistro(l.r), "estado", estado, "bytes", bytes, "duracion", duracion)
}

func (l registroHTTP) Panic(_ any, _ []byte) {
	slog.ErrorContext(l.r.Context(), "pánico HTTP", "ruta", l.r.URL.Path)
}
