package transporte

import (
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// RegistroSeguro oculta la credencial de /ws solo en la copia que lee el logger.
type RegistroSeguro struct {
	middleware.LogFormatter
}

func (l RegistroSeguro) NewLogEntry(r *http.Request) middleware.LogEntry {
	if r.URL.Path == "/ws" && r.URL.RawQuery != "" {
		r = r.Clone(r.Context())
		r.URL.RawQuery = "token=BORRADO"
		r.RequestURI = r.URL.RequestURI()
	}
	return l.LogFormatter.NewLogEntry(r)
}
