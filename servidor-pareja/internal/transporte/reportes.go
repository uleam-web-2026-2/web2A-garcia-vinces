package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/cobros"
	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
)

const profundidadMaxima = 8
const seleccionesMaximas = 40

type ConsultorPago interface {
	Consultar(context.Context, uint, uint) (cobros.Plan, error)
}

func Reportes(eventos *latent.ServicioEventos) (http.HandlerFunc, error) {
	return ReportesConPagos(eventos, nil)
}

func ReportesConPagos(eventos *latent.ServicioEventos, pagos ConsultorPago) (http.HandlerFunc, error) {
	campo := func(t graphql.Output) *graphql.Field { return &graphql.Field{Type: graphql.NewNonNull(t)} }
	estado := graphql.NewObject(graphql.ObjectConfig{Name: "ConteoEstado", Fields: graphql.Fields{
		"estado": campo(graphql.String), "cantidad": campo(graphql.Int),
	}})
	participacion := graphql.NewObject(graphql.ObjectConfig{Name: "Participacion", Fields: graphql.Fields{
		"invitados": campo(graphql.Int), "fotos": campo(graphql.Int),
	}})
	camposQuery := graphql.Fields{
		"eventosPorEstado": {
			Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(estado))),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				s, _ := sesion.DelContexto(p.Context)
				lista, err := eventos.Listar(p.Context, s.UsuarioID)
				if err != nil {
					return nil, errors.New("no se pudieron consultar los eventos")
				}
				estados := []string{latent.EstadoCreado, latent.EstadoActivo, latent.EstadoFinalizado, latent.EstadoCancelado}
				conteo := make(map[string]int)
				for _, e := range lista {
					conteo[e.Estado]++
				}
				salida := make([]map[string]any, 0, len(estados))
				for _, e := range estados {
					salida = append(salida, map[string]any{"estado": e, "cantidad": conteo[e]})
				}
				return salida, nil
			},
		},
		"participacionEvento": {
			Type: participacion,
			Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)}},
			Resolve: func(p graphql.ResolveParams) (any, error) {
				s, _ := sesion.DelContexto(p.Context)
				id := p.Args["id"].(int)
				if id < 1 {
					return nil, errors.New("el identificador debe ser positivo")
				}
				invitados, fotos, err := eventos.Participacion(p.Context, s.UsuarioID, uint(id))
				if err != nil {
					return nil, errors.New("no se pudo consultar ese evento")
				}
				return map[string]any{"invitados": invitados, "fotos": fotos}, nil
			},
		},
	}
	if pagos != nil {
		pagoEvento := graphql.NewObject(graphql.ObjectConfig{Name: "PagoEvento", Fields: graphql.Fields{
			"estado": campo(graphql.String), "medioPago": campo(graphql.String),
			"referencia": {Type: graphql.String}, "venceEn": {Type: graphql.String},
			"totalCentavos": {Type: graphql.Int},
		}})
		camposQuery["pagoEvento"] = &graphql.Field{
			Type: pagoEvento,
			Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)}},
			Resolve: func(p graphql.ResolveParams) (any, error) {
				s, _ := sesion.DelContexto(p.Context)
				id := p.Args["id"].(int)
				if id < 1 {
					return nil, errors.New("el identificador debe ser positivo")
				}
				plan, err := pagos.Consultar(p.Context, uint(id), s.UsuarioID)
				if err != nil {
					return nil, errors.New("no se pudo consultar ese pago")
				}
				var venceEn *string
				if plan.VenceEn != nil {
					valor := plan.VenceEn.UTC().Format(time.RFC3339)
					venceEn = &valor
				}
				return map[string]any{"estado": plan.Estado, "medioPago": plan.MedioPago,
					"referencia": plan.Referencia, "venceEn": venceEn, "totalCentavos": plan.Total}, nil
			},
		}
	}
	esquema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{
		Name: "Query", Fields: camposQuery,
	})})
	if err != nil {
		return nil, err
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var entrada struct {
			Query         string
			OperationName string
			Variables     map[string]any
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&entrada); err != nil {
			errorReporte(w, "consulta inválida")
			return
		}
		doc, err := parser.Parse(parser.ParseParams{Source: entrada.Query})
		if err != nil {
			errorReporte(w, "consulta inválida")
			return
		}
		if !dentroDelLimite(doc) {
			errorReporte(w, "consulta supera el límite de profundidad o selecciones")
			return
		}
		resultado := graphql.Do(graphql.Params{Schema: esquema, RequestString: entrada.Query,
			OperationName: entrada.OperationName, VariableValues: entrada.Variables, Context: r.Context()})
		_ = json.NewEncoder(w).Encode(resultado)
	}, nil
}

func errorReporte(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]string{{"message": msg}}})
}

func dentroDelLimite(doc *ast.Document) bool {
	fragmentos := make(map[string]*ast.SelectionSet)
	for _, d := range doc.Definitions {
		if f, ok := d.(*ast.FragmentDefinition); ok {
			fragmentos[f.Name.Value] = f.SelectionSet
		}
	}
	total := 0
	var recorrer func(*ast.SelectionSet, int) bool
	recorrer = func(set *ast.SelectionSet, profundidad int) bool {
		if set == nil {
			return true
		}
		if profundidad > profundidadMaxima {
			return false
		}
		for _, seleccion := range set.Selections {
			total++
			if total > seleccionesMaximas {
				return false
			}
			siguiente := seleccion.GetSelectionSet()
			if f, ok := seleccion.(*ast.FragmentSpread); ok {
				siguiente = fragmentos[f.Name.Value]
			}
			if !recorrer(siguiente, profundidad+1) {
				return false
			}
		}
		return true
	}
	for _, d := range doc.Definitions {
		if op, ok := d.(*ast.OperationDefinition); ok && !recorrer(op.SelectionSet, 1) {
			return false
		}
	}
	return true
}
