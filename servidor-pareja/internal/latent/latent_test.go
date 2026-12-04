package latent_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/transporte"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/Jeanvncs/myfirstgo/internal/sesion"
)

// ---------------------------------------------------------------------------
// ÚNICA parte que depende de internal/sesion/tokens.go.
// Ajusta estas dos funciones a lo que ofrezca tu paquete.
// ---------------------------------------------------------------------------

// nuevosTokens construye el emisor/validador de tokens para las pruebas.
func nuevosTokens() *sesion.Tokens {
	return sesion.NuevosTokens("clave-de-prueba-con-longitud-suficiente")
}

// tokenPara emite un token válido para el rol e ID indicados.
func tokenPara(tk *sesion.Tokens, rol string, id uint) string {
	var (
		token string
		err   error
	)
	if rol == sesion.RolInvitado {
		token, err = tk.EmitirInvitado(id, 1, "Invitado de prueba")
	} else {
		token, err = tk.Emitir(sesion.Usuario{ID: id, Nombre: "Anfitrión de prueba", Rol: rol})
	}
	if err != nil {
		panic(err)
	}
	return token
}

// ---------------------------------------------------------------------------
// Ayudantes de prueba (no dependen de tokens.go)
// ---------------------------------------------------------------------------

type servidorPrueba struct {
	DB     *gorm.DB
	router chi.Router
	tokens *sesion.Tokens
}

func nuevoServidor(t *testing.T) *servidorPrueba {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&latent.Usuario{}, &latent.Evento{}, &latent.Invitado{}, &latent.Foto{}); err != nil {
		t.Fatal(err)
	}

	tk := nuevosTokens()
	r := chi.NewRouter()
	transporte.NuevoEventosHTTP(latent.NuevoServicioEventos(latent.NuevoRepositorioEventos(db)), latent.NuevoServicioFotos(latent.NuevoRepositorioFotosGORM(db)), latent.NuevoRepositorioAlbum(db)).Rutas(r, tk)
	return &servidorPrueba{DB: db, router: r, tokens: tk}
}

// llamar envía la petición sin token (para rutas públicas).
func llamar(s *servidorPrueba, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	return enviar(s, "", metodo, ruta, cuerpo)
}

// llamarComo envía la petición con un token del rol y el ID indicados.
func llamarComo(s *servidorPrueba, rol string, id uint, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	return enviar(s, tokenPara(s.tokens, rol, id), metodo, ruta, cuerpo)
}

func enviar(s *servidorPrueba, token, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)
	return rec
}

func esperar(t *testing.T, rec *httptest.ResponseRecorder, codigo int) {
	t.Helper()
	if rec.Code != codigo {
		t.Fatalf("esperaba %d, llegó %d: %s", codigo, rec.Code, rec.Body.String())
	}
}

func crear(t *testing.T, db *gorm.DB, valor any) {
	t.Helper()
	if err := db.Create(valor).Error; err != nil {
		t.Fatal(err)
	}
}

// ---------------------------------------------------------------------------
// Pruebas (mismas comprobaciones que antes)
// ---------------------------------------------------------------------------

func TestEventoInvalido(t *testing.T) {
	s := nuevoServidor(t)
	rec := llamarComo(s, sesion.RolAnfitrion, 1, "POST", "/eventos",
		`{"disparo_por_invitado":3,"max_invitado":50}`)
	esperar(t, rec, http.StatusBadRequest)
}

func TestIDConTextoSQLResponde400(t *testing.T) {
	s := nuevoServidor(t)
	rec := llamarComo(s, sesion.RolAnfitrion, 1, http.MethodGet, "/eventos/1%20OR%201=1", "")
	esperar(t, rec, http.StatusBadRequest)
}

func TestCodigoInexistente(t *testing.T) {
	s := nuevoServidor(t)
	rec := llamar(s, "POST", "/eventos/unirse",
		`{"codigo_acceso":"NO-EXISTE","nombre":"Carlos","pin":"0427"}`)
	esperar(t, rec, http.StatusNotFound)
}

func TestCuotaAgotada(t *testing.T) {
	s := nuevoServidor(t)
	ev := latent.Evento{Nombre: "Boda", CodigoAcceso: "T-1", DisparoPorInvitado: 3, MaxInvitado: 10, Estado: latent.EstadoActivo, UsuarioID: 1}
	crear(t, s.DB, &ev)
	inv := latent.Invitado{Nombre: "Carlos", Pin: "0427", FotosTomadas: 3, EventoID: ev.ID}
	crear(t, s.DB, &inv)

	cuerpo := fmt.Sprintf(`{"uuid":"u-1","url_archivo":"/archivos/1.jpg","invitado_id":%d}`, inv.ID)
	rec := llamarComo(s, sesion.RolInvitado, inv.ID, "POST", "/fotos", cuerpo)
	esperar(t, rec, http.StatusForbidden)
}

func TestEstadoDesconocido(t *testing.T) {
	s := nuevoServidor(t)
	ev := latent.Evento{Nombre: "Boda", CodigoAcceso: "T-2", DisparoPorInvitado: 3, MaxInvitado: 10, Estado: latent.EstadoCreado, UsuarioID: 1}
	crear(t, s.DB, &ev)

	ruta := fmt.Sprintf("/eventos/%d/estado", ev.ID)
	rec := llamarComo(s, sesion.RolAnfitrion, 1, "PATCH", ruta, `{"estado":"volando"}`)
	esperar(t, rec, http.StatusUnprocessableEntity)
}

func TestTransicionProhibida(t *testing.T) {
	s := nuevoServidor(t)
	ev := latent.Evento{Nombre: "Boda", CodigoAcceso: "T-3", DisparoPorInvitado: 3, MaxInvitado: 10, Estado: latent.EstadoFinalizado, UsuarioID: 1}
	crear(t, s.DB, &ev)

	ruta := fmt.Sprintf("/eventos/%d/estado", ev.ID)
	rec := llamarComo(s, sesion.RolAnfitrion, 1, "PATCH", ruta, `{"estado":"activo"}`)
	esperar(t, rec, http.StatusUnprocessableEntity)

	var despues latent.Evento
	if err := s.DB.First(&despues, ev.ID).Error; err != nil {
		t.Fatal(err)
	}
	if despues.Estado != latent.EstadoFinalizado {
		t.Fatalf("el estado cambió a %s y debía seguir finalizado", despues.Estado)
	}
}

func TestSinTokenLasRutasProtegidasResponden401(t *testing.T) {
	s := nuevoServidor(t)
	rec := llamar(s, "GET", "/eventos", "")
	esperar(t, rec, http.StatusUnauthorized)
}

func TestEventoCRUD(t *testing.T) {
	s := nuevoServidor(t)
	creado := llamarComo(s, sesion.RolAnfitrion, 1, http.MethodPost, "/eventos",
		`{"id":77,"estado":"finalizado","nombre":"Cumpleaños","disparo_por_invitado":3,"max_invitado":30}`)
	esperar(t, creado, http.StatusCreated)
	var envoltura struct {
		Datos transporte.EventoSalida `json:"datos"`
	}
	if err := json.Unmarshal(creado.Body.Bytes(), &envoltura); err != nil {
		t.Fatal(err)
	}
	id := envoltura.Datos.ID
	if id == 0 || id == 77 || envoltura.Datos.Estado != latent.EstadoCreado || envoltura.Datos.CodigoAcceso == "" {
		t.Fatalf("el cliente alteró el id o el estado inicial: %+v", envoltura.Datos)
	}

	ruta := fmt.Sprintf("/eventos/%d", id)
	actualizado := llamarComo(s, sesion.RolAnfitrion, 1, http.MethodPut, ruta,
		`{"nombre":"Cumpleaños de Ana","disparo_por_invitado":4,"max_invitado":35}`)
	esperar(t, actualizado, http.StatusOK)
	verificado := llamarComo(s, sesion.RolAnfitrion, 1, http.MethodGet, ruta, "")
	esperar(t, verificado, http.StatusOK)

	eliminado := llamarComo(s, sesion.RolAnfitrion, 1, http.MethodDelete, ruta, "")
	esperar(t, eliminado, http.StatusNoContent)
	esperar(t, llamarComo(s, sesion.RolAnfitrion, 1, http.MethodGet, ruta, ""), http.StatusNotFound)
}

func TestDemoHito2RespuestasDeRolesYTransicion(t *testing.T) {
	s := nuevoServidor(t)
	if err := s.DB.AutoMigrate(&sesion.Usuario{}); err != nil {
		t.Fatal(err)
	}
	if err := sesion.Sembrar(s.DB); err != nil {
		t.Fatal(err)
	}
	usuario := latent.Usuario{ID: 2, Nombre: "luis", Rol: sesion.RolAnfitrion}
	crear(t, s.DB, &usuario)

	finalizado := latent.Evento{Nombre: "Boda revelada", CodigoAcceso: "EVT-DEMO1", DisparoPorInvitado: 3, MaxInvitado: 50, Estado: latent.EstadoFinalizado, UsuarioID: 2}
	creado := latent.Evento{Nombre: "Fiesta de demostración", CodigoAcceso: "EVT-DEMO2", DisparoPorInvitado: 3, MaxInvitado: 50, Estado: latent.EstadoCreado, UsuarioID: 2}
	crear(t, s.DB, &finalizado)
	crear(t, s.DB, &creado)

	r := chi.NewRouter()
	r.Post("/login", transporte.NuevoLoginHTTP(sesion.NuevoRepositorioCuentas(s.DB), s.tokens).Login)
	transporte.NuevoEventosHTTP(latent.NuevoServicioEventos(latent.NuevoRepositorioEventos(s.DB)), latent.NuevoServicioFotos(latent.NuevoRepositorioFotosGORM(s.DB)), latent.NuevoRepositorioAlbum(s.DB)).Rutas(r, s.tokens)
	s.router = r

	// Petición 1: ruta protegida sin token.
	sinToken := llamar(s, "GET", "/eventos/2/fotos", "")
	esperar(t, sinToken, http.StatusUnauthorized)
	t.Logf("CAPTURA 1 | GET /eventos/2/fotos sin token | HTTP %d | %s", sinToken.Code, strings.TrimSpace(sinToken.Body.String()))

	// Preparación: el invitado entra con código, nombre y PIN, y recibe un
	// token vinculado a su registro y a ese evento.
	union := llamar(s, http.MethodPost, "/eventos/unirse",
		`{"codigo_acceso":"EVT-DEMO2","nombre":"Carlos","pin":"0427"}`)
	esperar(t, union, http.StatusOK)
	t.Logf("CAPTURA 0 | POST /eventos/unirse | HTTP %d | token omitido", union.Code)
	var respuestaUnion struct {
		Datos struct {
			Token string `json:"token"`
		} `json:"datos"`
	}
	if err := json.Unmarshal(union.Body.Bytes(), &respuestaUnion); err != nil {
		t.Fatal(err)
	}
	invitadoToken := respuestaUnion.Datos.Token

	// Petición 2: el anfitrión inicia sesión y obtiene su token.
	login := llamar(s, http.MethodPost, "/login", `{"usuario":"luis","clave":"luis-2026"}`)
	esperar(t, login, http.StatusOK)
	t.Logf("CAPTURA 2 | POST /login | HTTP %d | JWT emitido (valor omitido)", login.Code)
	var cuerpoLogin struct {
		Datos struct {
			Token string `json:"token"`
		} `json:"datos"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &cuerpoLogin); err != nil {
		t.Fatal(err)
	}
	luis := cuerpoLogin.Datos.Token

	// Petición 3: la solicitante puede ver la galería del evento.
	galeria := enviar(s, invitadoToken, "GET", "/eventos/2/fotos", "")
	esperar(t, galeria, http.StatusOK)
	t.Logf("CAPTURA 3 | GET /eventos/2/fotos como invitado | HTTP %d | %s", galeria.Code, strings.TrimSpace(galeria.Body.String()))

	// Petición 4: la solicitante no puede administrar estados.
	rolIncorrecto := enviar(s, invitadoToken, "PATCH", "/eventos/2", `{"estado":"activo"}`)
	esperar(t, rolIncorrecto, http.StatusForbidden)
	t.Logf("CAPTURA 4 | PATCH /eventos/2 como invitado | HTTP %d | %s", rolIncorrecto.Code, strings.TrimSpace(rolIncorrecto.Body.String()))

	// Petición 5: el anfitrión puede iniciar un evento creado.
	rolCorrecto := enviar(s, luis, "PATCH", "/eventos/2", `{"estado":"activo"}`)
	esperar(t, rolCorrecto, http.StatusOK)
	t.Logf("CAPTURA 5 | PATCH /eventos/2 como anfitrión | HTTP %d | %s", rolCorrecto.Code, strings.TrimSpace(rolCorrecto.Body.String()))

	// Petición 6: un evento revelado no puede reactivarse.
	transicion := enviar(s, luis, "PATCH", "/eventos/1", `{"estado":"activo"}`)
	esperar(t, transicion, http.StatusUnprocessableEntity)
	t.Logf("CAPTURA 6 | PATCH /eventos/1 (finalizado → activo) | HTTP %d | %s", transicion.Code, strings.TrimSpace(transicion.Body.String()))
}

func loginDePrueba(t *testing.T, s *servidorPrueba, usuario, clave string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(fmt.Sprintf(`{"usuario":%q,"clave":%q}`, usuario, clave)))
	res := httptest.NewRecorder()
	transporte.NuevoLoginHTTP(sesion.NuevoRepositorioCuentas(s.DB), s.tokens).Login(res, req)
	esperar(t, res, http.StatusOK)
	var cuerpo struct {
		Datos struct {
			Token string `json:"token"`
		} `json:"datos"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &cuerpo); err != nil {
		t.Fatal(err)
	}
	return cuerpo.Datos.Token
}

type repositorioFotosFalso struct {
	llamado bool
	err     error
}

func (r *repositorioFotosFalso) GuardarFoto(_ context.Context, _ *latent.Foto) error {
	r.llamado = true
	return r.err
}

func TestServicioFotosUsaRepositorioFalso(t *testing.T) {
	repo := &repositorioFotosFalso{}
	servicio := latent.NuevoServicioFotos(repo)
	if err := servicio.Guardar(context.Background(), &latent.Foto{}); err != nil {
		t.Fatal(err)
	}
	if !repo.llamado {
		t.Fatal("el servicio no delegó la operación en el repositorio")
	}
}

func TestGuardarFotoGORMRevierteCuotaSiFallaInsercion(t *testing.T) {
	s := nuevoServidor(t)
	ev := latent.Evento{Nombre: "Boda", CodigoAcceso: "ROLLBACK-GORM", DisparoPorInvitado: 3, MaxInvitado: 10, Estado: latent.EstadoActivo, UsuarioID: 1}
	crear(t, s.DB, &ev)
	inv := latent.Invitado{Nombre: "Rollback GORM", Pin: "0427", EventoID: ev.ID}
	crear(t, s.DB, &inv)
	existente := latent.Foto{UUID: "duplicada-gorm", URLArchivo: "/archivos/existente.jpg", Sincronizado: true, EventoID: ev.ID, InvitadoID: inv.ID}
	crear(t, s.DB, &existente)

	err := latent.NuevoServicioFotos(latent.NuevoRepositorioFotosGORM(s.DB)).Guardar(context.Background(), &latent.Foto{
		UUID: existente.UUID, URLArchivo: "/archivos/repetida.jpg", Sincronizado: true, InvitadoID: inv.ID,
	})
	if err == nil {
		t.Fatal("se esperaba un error por UUID duplicado")
	}
	var despues latent.Invitado
	if err := s.DB.First(&despues, inv.ID).Error; err != nil {
		t.Fatal(err)
	}
	if despues.FotosTomadas != 0 {
		t.Fatalf("la cuota quedó incrementada tras el fallo: %d", despues.FotosTomadas)
	}
	var fotos int64
	if err := s.DB.Model(&latent.Foto{}).Where("invitado_id = ?", inv.ID).Count(&fotos).Error; err != nil {
		t.Fatal(err)
	}
	if fotos != 1 {
		t.Fatalf("quedó un número inesperado de fotos: %d", fotos)
	}
}

func TestGuardarFotoSQLCRevierteCuotaSiFallaInsercion(t *testing.T) {
	s := nuevoServidor(t)
	conexion, err := s.DB.DB()
	if err != nil {
		t.Fatal(err)
	}
	ev := latent.Evento{Nombre: "Boda", CodigoAcceso: "ROLLBACK-SQLC", DisparoPorInvitado: 3, MaxInvitado: 10, Estado: latent.EstadoActivo, UsuarioID: 1}
	crear(t, s.DB, &ev)
	inv := latent.Invitado{Nombre: "Rollback SQLC", Pin: "0427", EventoID: ev.ID}
	crear(t, s.DB, &inv)
	existente := latent.Foto{UUID: "duplicada-sqlc", URLArchivo: "/archivos/existente.jpg", Sincronizado: true, EventoID: ev.ID, InvitadoID: inv.ID}
	crear(t, s.DB, &existente)

	err = latent.NuevoServicioFotos(latent.NuevoRepositorioFotosSQLC(conexion)).Guardar(context.Background(), &latent.Foto{
		UUID: existente.UUID, URLArchivo: "/archivos/repetida.jpg", Sincronizado: true, InvitadoID: inv.ID,
	})
	if err == nil {
		t.Fatal("se esperaba un error por UUID duplicado")
	}
	var despues latent.Invitado
	if err := s.DB.First(&despues, inv.ID).Error; err != nil {
		t.Fatal(err)
	}
	if despues.FotosTomadas != 0 {
		t.Fatalf("la cuota quedó incrementada tras el fallo SQLC: %d", despues.FotosTomadas)
	}
	var fotos int64
	if err := s.DB.Model(&latent.Foto{}).Where("invitado_id = ?", inv.ID).Count(&fotos).Error; err != nil {
		t.Fatal(err)
	}
	if fotos != 1 {
		t.Fatalf("quedó un número inesperado de fotos: %d", fotos)
	}
}

func TestRepositorioEventosSQLCConsultaYGuarda(t *testing.T) {
	s := nuevoServidor(t)
	ev := latent.Evento{Nombre: "Evento SQLC", CodigoAcceso: "SQLC-TEST", DisparoPorInvitado: 3, MaxInvitado: 20, Estado: latent.EstadoCreado, UsuarioID: 1}
	crear(t, s.DB, &ev)
	conexion, err := s.DB.DB()
	if err != nil {
		t.Fatal(err)
	}
	repo := latent.NuevoRepositorioEventosSQLC(latent.NuevoRepositorioEventos(s.DB), conexion)

	encontrado, err := repo.Buscar(context.Background(), ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if encontrado.ID != ev.ID || encontrado.Nombre != ev.Nombre || encontrado.FechaRevelado != nil {
		t.Fatalf("la fila convertida no coincide: %+v", encontrado)
	}
	encontrado.Nombre = "Evento SQLC actualizado"
	if err := repo.Guardar(context.Background(), &encontrado); err != nil {
		t.Fatal(err)
	}
	verificado, err := repo.Buscar(context.Background(), ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verificado.Nombre != encontrado.Nombre {
		t.Fatalf("no se guardaron los cambios: %+v", verificado)
	}
	if _, err := repo.Buscar(context.Background(), 999999); err != latent.ErrEventoNoEncontrado {
		t.Fatalf("Buscar debía traducir fila ausente; recibió %v", err)
	}
	if err := repo.Guardar(context.Background(), &latent.Evento{ID: 999999, Nombre: "ausente"}); err != latent.ErrEventoNoEncontrado {
		t.Fatalf("Guardar debía traducir cero filas; recibió %v", err)
	}
}
