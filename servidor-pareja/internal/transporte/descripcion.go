package transporte

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/asistente"
	"github.com/Jeanvncs/myfirstgo/internal/respuesta"
)

type Gemini struct{ clave, modelo string }
type Groq struct{ clave, modelo string }

func ModeloConfigurado() asistente.Modelo {
	switch os.Getenv("IA_PROVEEDOR") {
	case "gemini":
		return Gemini{os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODELO")}
	case "groq":
		return Groq{os.Getenv("GROQ_API_KEY"), os.Getenv("GROQ_MODELO")}
	}
	return nil
}

func (g Gemini) Completar(ctx context.Context, texto string) (string, error) {
	var salida struct {
		Candidates []struct {
			Content struct{ Parts []struct{ Text string } }
		}
	}
	cuerpo := map[string]any{"contents": []any{map[string]any{"parts": []any{map[string]string{"text": texto}}}}}
	err := consultarModelo(ctx, "https://generativelanguage.googleapis.com/v1beta/models/"+url.PathEscape(g.modelo)+":generateContent", "x-goog-api-key", g.clave, g.modelo, cuerpo, &salida)
	if err != nil {
		return "", err
	}
	if len(salida.Candidates) == 0 || len(salida.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("respuesta vacía")
	}
	return strings.TrimSpace(salida.Candidates[0].Content.Parts[0].Text), nil
}

func (g Groq) Completar(ctx context.Context, texto string) (string, error) {
	var salida struct {
		Choices []struct{ Message struct{ Content string } }
	}
	cuerpo := map[string]any{"model": g.modelo, "messages": []any{map[string]string{"role": "user", "content": texto}}}
	valor := ""
	if g.clave != "" {
		valor = "Bearer " + g.clave
	}
	if err := consultarModelo(ctx, "https://api.groq.com/openai/v1/chat/completions", "Authorization", valor, g.modelo, cuerpo, &salida); err != nil {
		return "", err
	}
	if len(salida.Choices) == 0 {
		return "", errors.New("respuesta vacía")
	}
	return strings.TrimSpace(salida.Choices[0].Message.Content), nil
}

var clienteModelo = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func consultarModelo(ctx context.Context, destino, cabecera, clave, modelo string, cuerpo, salida any) error {
	if clave == "" || modelo == "" {
		return errors.New("proveedor sin configurar")
	}
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destino, bytes.NewReader(datos))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(cabecera, clave)
	res, err := clienteModelo.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("proveedor no disponible")
	}
	return json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(salida)
}

func SugerirDescripcion(servicio *asistente.Servicio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Tema string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&in); err != nil {
			respuesta.Error(w, http.StatusBadRequest, "tema_invalido", "Escribe un tema para el álbum.")
			return
		}
		texto, err := servicio.Sugerir(r.Context(), in.Tema)
		switch {
		case err == nil:
			respuesta.Exito(w, http.StatusOK, map[string]string{"descripcion": texto})
		case errors.Is(err, asistente.ErrTema):
			respuesta.Error(w, http.StatusUnprocessableEntity, "tema_invalido", "Usa un tema de 1 a 100 caracteres.")
		default:
			respuesta.Error(w, http.StatusServiceUnavailable, "sugerencia_no_disponible", "No pudimos sugerir una descripción. Puedes escribirla tú.")
		}
	}
}
