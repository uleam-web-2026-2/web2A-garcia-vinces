package main

import (
	"context"
	"testing"
)

type memoria struct {
	cobros   map[int64]resultado
	escritos int
}

func (a *memoria) guardarUnaVez(_ context.Context, id int64, r resultado) (resultado, error) {
	if anterior, ok := a.cobros[id]; ok {
		return anterior, nil
	}
	a.cobros[id] = r
	a.escritos++
	return r, nil
}

func TestCobroDuplicadoSeRegistraUnaVez(t *testing.T) {
	a := &memoria{cobros: make(map[int64]resultado)}
	s := solicitud{id: 7, intento: "aprobar", cupon: "LATENT10", monto: 1500}
	for i := 0; i < 2; i++ {
		r, err := procesar(context.Background(), a, s)
		if err != nil || r.estado != "aprobado" || r.total != 1350 {
			t.Fatalf("resultado inesperado: %+v, %v", r, err)
		}
	}
	if a.escritos != 1 {
		t.Fatalf("se esperó un cobro, llegaron %d", a.escritos)
	}
}
