package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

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

const origenFront = "http://localhost:5173"

func main() {
	migrate := flag.Bool("migrate", false, "crea o actualiza el esquema y termina")
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía")
	flag.Parse()
	if *reset && !*migrate {
		log.Fatal("-reset solo se permite junto con -migrate")
	}

	puerto := os.Getenv("PUERTO")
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
	r.Use(middleware.RequestLogger(transporte.RegistroSeguro{LogFormatter: &middleware.DefaultLogFormatter{Logger: log.Default()}}))
	// La IP viene de RemoteAddr, no de una cabecera manipulable por el cliente.
	r.Use(middleware.ClientIPFromRemoteAddr)

	login := &sesion.Manejador{DB: db, Tokens: tokens}
	// El límite es específico del login: cinco intentos por minuto y dirección IP.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}` + "\n"))
	})
	conexionSQL, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión SQL: ", err)
	}
	repoEventosGORM := latent.NuevoRepositorioEventos(db)
	repoEventos := latent.NuevoRepositorioEventosSQLC(repoEventosGORM, conexionSQL)
	servicioEventos := latent.NuevoServicioEventos(repoEventos)
	avisos := transporte.NuevosAvisos(tokens, origenFront)
	servicioEventos.AvisarCon(avisos)
	r.Get("/ws", avisos.Conectar)
	servicioFotos := latent.NuevoServicioFotos(latent.NuevoRepositorioFotosSQLC(conexionSQL))
	(&latent.Manejador{DB: db, Tokens: tokens, Eventos: servicioEventos, Fotos: servicioFotos}).Rutas(r, tokens)

	log.Println("Latent escuchando en :" + puerto)
	server := &http.Server{Addr: ":" + puerto, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}
