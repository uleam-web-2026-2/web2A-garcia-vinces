package asistente

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Modelo interface {
	Completar(context.Context, string) (string, error)
}

type Servicio struct{ modelo Modelo }

var ErrTema = errors.New("usa un tema de 1 a 100 caracteres")
var ErrNoDisponible = errors.New("no pudimos sugerir una descripción; puedes escribirla tú")

func Nuevo(modelo Modelo) *Servicio { return &Servicio{modelo: modelo} }

func (s *Servicio) Sugerir(ctx context.Context, tema string) (string, error) {
	tema = strings.TrimSpace(tema)
	if tema == "" || len([]rune(tema)) > 100 {
		return "", ErrTema
	}
	if s.modelo == nil {
		return "", ErrNoDisponible
	}
	ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	texto, err := s.modelo.Completar(ctx, "Sugiere una sola descripción breve en español para un álbum con este tema: "+tema)
	if err != nil || strings.TrimSpace(texto) == "" {
		return "", ErrNoDisponible
	}
	return texto, nil
}
