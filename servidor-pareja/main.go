package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Jeanvncs/myfirstgo/internal/altas"
	"github.com/Jeanvncs/myfirstgo/internal/asistente"
	"github.com/Jeanvncs/myfirstgo/internal/cobros"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Jeanvncs/myfirstgo/internal/latent"
	"github.com/Jeanvncs/myfirstgo/internal/sesion"
	"github.com/Jeanvncs/myfirstgo/internal/transporte"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	migrate := flag.Bool("migrate", false, "crea o actualiza el esquema y termina")
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía")
	flag.Parse()
	if *reset && !*migrate {
		log.Fatal("-reset solo se permite junto con -migrate")
	}

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = os.Getenv("PUERTO")
	}
	if puerto == "" {
		puerto = "8081"
	}

	dsn := os.Getenv("DATABASE_URL")
	if *migrate && os.Getenv("MIGRATION_DATABASE_URL") != "" {
		dsn = os.Getenv("MIGRATION_DATABASE_URL")
	}
	if dsn == "" {
		log.Fatal("falta DATABASE_URL (o MIGRATION_DATABASE_URL para migraciones)")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	if *migrate {
		if *reset {
			// Operación destructiva, solo con -migrate -reset y una cuenta de migración.
			if err := db.Migrator().DropTable(&latent.Foto{}, &latent.Invitado{}, &latent.Evento{}, &latent.Usuario{}, &sesion.Usuario{}); err != nil {
				log.Fatal(err)
			}
		}
		if err := db.AutoMigrate(&latent.Usuario{}, &latent.Evento{}, &latent.Invitado{}, &latent.Foto{}, &sesion.Usuario{}); err != nil {
			log.Fatal(err)
		}
		log.Println("migraciones completadas")
		return
	}

	origenFront := os.Getenv("ORIGEN_CLIENTE")
	if origenFront == "" && os.Getenv("RENDER") != "true" {
		origenFront = "http://localhost:5173"
	}
	origen, err := url.Parse(origenFront)
	if err != nil || origen.Hostname() == "" || origen.User != nil ||
		origenFront != origen.Scheme+"://"+origen.Host || strings.Contains(origen.Host, "*") ||
		(origen.Scheme != "https" && (origen.Scheme != "http" || os.Getenv("RENDER") == "true")) {
		log.Fatal("ORIGEN_CLIENTE debe ser el origen completo del cliente, sin barra final; en Render debe usar HTTPS")
	}

	// El secreto con el que se firman los tokens. Nunca va escrito en el código.
	secreto := os.Getenv("CLAVE_FIRMA")
	if len(secreto) < 32 {
		log.Fatal("CLAVE_FIRMA debe tener al menos 32 caracteres")
	}

	// Admin de prueba (id 1) del Hito 1
	db.FirstOrCreate(&latent.Usuario{ID: 1}, latent.Usuario{Nombre: "Admin", Rol: "admin"})

	// Las credenciales de ejemplo solo se crean cuando se habilita la demo.
	if strings.EqualFold(os.Getenv("MODO_DEMO"), "true") {
		if err := sesion.Sembrar(db); err != nil {
			log.Fatal(err)
		}
	} else {
		usuario := os.Getenv("ANFITRION_USUARIO")
		clave := os.Getenv("ANFITRION_CLAVE")
		if usuario == "" || clave == "" {
			log.Fatal("configure MODO_DEMO=true o ANFITRION_USUARIO y ANFITRION_CLAVE")
		}
		if err := sesion.SembrarAnfitrion(db, usuario, clave); err != nil {
			log.Fatal(err)
		}
		usuarioNegocio := os.Getenv("NEGOCIO_USUARIO")
		claveNegocio := os.Getenv("NEGOCIO_CLAVE")
		if usuarioNegocio != "" || claveNegocio != "" {
			if err := sesion.SembrarNegocio(db, usuarioNegocio, claveNegocio); err != nil {
				log.Fatal(err)
			}
		}
	}
	// Los eventos conservan una FK al usuario de dominio. En instalaciones
	// nuevas se crea la fila correspondiente a cada cuenta autenticada.
	var cuentas []sesion.Usuario
	if err := db.Find(&cuentas).Error; err != nil {
		log.Fatal(err)
	}
	for _, cuenta := range cuentas {
		usuario := latent.Usuario{ID: cuenta.ID}
		if err := db.Where("id = ?", cuenta.ID).Attrs(latent.Usuario{Nombre: cuenta.Nombre, Rol: cuenta.Rol}).FirstOrCreate(&usuario).Error; err != nil {
			log.Fatal(err)
		}
	}
	tokens := sesion.NuevosTokens(secreto)

	r := chi.NewRouter()
	// CORS se instala primero para responder las peticiones previas OPTIONS.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{origenFront},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(transporte.RegistroJSON)
	// La IP viene de RemoteAddr, no de una cabecera manipulable por el cliente.
	r.Use(middleware.ClientIPFromRemoteAddr)
	if os.Getenv("RENDER") == "true" {
		// Render termina TLS y entrega la petición desde su proxy local.
		r.Use(middleware.ClientIPFromHeader("CF-Connecting-IP", "127.0.0.0/8", "::1/128"))
	}

	login := transporte.NuevoLoginHTTP(sesion.NuevoRepositorioCuentas(db), tokens)
	// El límite es específico del login: cinco intentos por minuto y dirección IP.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)
	salud := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}` + "\n"))
	}
	r.Get("/salud", salud)
	r.Get("/healthz", salud)
	conexionSQL, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión SQL: ", err)
	}
	repoEventosGORM := latent.NuevoRepositorioEventos(db)
	repoEventos := latent.NuevoRepositorioEventosSQLC(repoEventosGORM, conexionSQL)
	servicioEventos := latent.NuevoServicioEventos(repoEventos)
	avisos := transporte.NuevosAvisosPrivados(tokens, origenFront)
	servicioEventos.AvisarCon(avisos)
	var planes *cobros.Servicio
	if os.Getenv("PAGOS_HABILITADOS") == "true" {
		planes = cobros.Nuevo(conexionSQL)
		planes.AvisarCon(avisos)
		servicioEventos.ConCanceladorPago(planes.CancelarEvento)
		transporte.RutasPlanes(r, tokens, planes)
		transporte.RutasAltas(r.With(httprate.LimitBy(15, time.Minute, porIP)), altas.Nuevo(conexionSQL))
		go recibirPagos(planes, avisos)
	}
	r.Get("/ws", avisos.Conectar)
	reportes, err := transporte.ReportesConPagos(servicioEventos, planes)
	if err != nil {
		log.Fatal("no se pudo preparar GraphQL: ", err)
	}
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolAnfitrion)).Post("/graphql", reportes)
	r.Handle("/mcp", transporte.Herramientas(servicioEventos, tokens))
	limiteIA := httprate.LimitBy(10, time.Hour, func(r *http.Request) (string, error) {
		usuario, _ := sesion.De(r)
		return strconv.FormatUint(uint64(usuario.UsuarioID), 10), nil
	})
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolAnfitrion), limiteIA).
		Post("/ia/descripcion", transporte.SugerirDescripcion(asistente.Nuevo(transporte.ModeloConfigurado())))
	servicioFotos := latent.NuevoServicioFotos(latent.NuevoRepositorioFotosSQLC(conexionSQL))
	transporte.NuevoEventosHTTP(servicioEventos, servicioFotos, latent.NuevoRepositorioAlbum(db)).Rutas(r, tokens)

	log.Println("Latent escuchando en :" + puerto)
	server := &http.Server{Addr: ":" + puerto, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func recibirPagos(planes *cobros.Servicio, avisos *transporte.Avisos) {
	reloj := time.NewTicker(time.Second)
	defer reloj.Stop()
	for range reloj.C {
		ctxVencimiento, cancelarVencimientos := context.WithTimeout(context.Background(), 5*time.Second)
		if err := planes.ExpirarPendientes(ctxVencimiento); err != nil {
			slog.Error("no se pudieron vencer pagos manuales")
		}
		cancelarVencimientos()
		for i := 0; i < 20; i++ {
			ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
			plan, usuario, err := planes.AplicarResultado(ctx)
			cancelar()
			if err != nil {
				slog.Error("no se pudo aplicar el resultado de un pago")
				break
			}
			if plan.ID == 0 {
				break
			}
			avisos.Enviar(usuario, latent.Aviso{Tipo: "pago_resuelto", ID: plan.EventoID, Estado: plan.Estado})
		}
	}
}

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}
