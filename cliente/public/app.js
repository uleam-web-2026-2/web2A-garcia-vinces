import { api } from "./config.js";

const sesion = document.querySelector("#sesion");
const panel = document.querySelector("#panel");
const crear = document.querySelector("#crear");
const estado = document.querySelector("#estado");
const eventos = document.querySelector("#eventos");
const actualizar = document.querySelector("#actualizar");
const navegacionVistas = document.querySelector("#navegacion-vistas");
const vistas = {
  anfitrion: document.querySelector("#vista-anfitrion"),
  invitado: document.querySelector("#vista-invitado"),
};
let token = "";
let socket;

navegacionVistas.addEventListener("click", (evento) => {
  const boton = evento.target.closest("[data-vista]");
  if (!boton) return;

  const vistaActiva = boton.dataset.vista;
  for (const [nombre, vista] of Object.entries(vistas)) {
    vista.hidden = nombre !== vistaActiva;
  }
  for (const opcion of navegacionVistas.querySelectorAll("[data-vista]")) {
    opcion.setAttribute("aria-pressed", String(opcion === boton));
  }
});

const cuponVisible = new URLSearchParams(location.search).has("ref");
document.querySelector("#cupon").hidden = !cuponVisible;
const origen = new URLSearchParams(location.search).get("ref") || "";
const registro = document.querySelector("#registro");
const invitacion = document.querySelector("#invitacion");
const visita = origen ? sessionStorage.getItem("latent-visita") || crypto.randomUUID() : "";
let llegada = Promise.resolve();
if (visita) {
  sessionStorage.setItem("latent-visita", visita);
  llegada = peticion("/embudo/llegada", "", {visita, origen}).catch(() => {});
}

async function peticion(ruta, credencial, datos, metodo = datos ? "POST" : "GET") {
  const headers = {};
  if (credencial) headers.Authorization = `Bearer ${credencial}`;
  if (datos) headers["Content-Type"] = "application/json";
  const respuesta = await fetch(api + ruta, {
    method: metodo,
    headers,
    body: datos ? JSON.stringify(datos) : undefined,
  });
  if (!respuesta.ok) {
    let codigo = "";
    let detalle = "";
    try {
      const cuerpo = await respuesta.json();
      codigo = cuerpo.error?.codigo || "";
      detalle = cuerpo.error?.mensaje || "";
    } catch {
      // Algunas respuestas de error no incluyen JSON.
    }
    const errores = {
      no_autenticado: "La sesión venció o se cerró. Vuelve a entrar al evento con el código y tu PIN.",
      rol_no_permitido: ruta === "/fotos"
        ? "Para subir una foto debes entrar como invitado, no con la cuenta de anfitrión."
        : "Tu rol no permite realizar esta operación.",
      invitado_no_coincide: "La sesión no corresponde a este invitado. Vuelve a entrar al evento.",
      evento_no_activo: "El anfitrión todavía no ha activado el evento; aún no se pueden subir fotos.",
      limite_alcanzado: "Ya alcanzaste el límite de fotos para este evento.",
      foto_no_pertenece: "Esta foto pertenece a otra sesión de invitado.",
    };
    const mensajes = {
      401: "Revisa tus datos o vuelve a iniciar sesión.",
      403: "Tu cuenta no tiene permiso para realizar esta operación.",
      404: "No encontramos lo que solicitaste.",
      409: "Ya existe un registro o la operación está en curso.",
      422: "Revisa los datos del evento.",
      429: "Espera un momento e inténtalo de nuevo.",
    };
    throw new Error(errores[codigo] || detalle || mensajes[respuesta.status] || "No pudimos completar la operación.");
  }
  if (respuesta.status === 204) return;
  const cuerpo = await respuesta.json();
  if (ruta === "/graphql") {
    if (cuerpo.errors?.length) {
      throw new Error(cuerpo.errors.map(({message: detalle}) => detalle).join(" · ") || "No pudimos consultar ese reporte.");
    }
    return cuerpo.data;
  }
  return cuerpo.datos;
}

function mostrarEventos(lista) {
  eventos.replaceChildren(...lista.map((evento) => {
    const fila = document.createElement("li");
    const titulo = document.createElement("p");
    titulo.textContent = `${evento.nombre} · ${evento.estado} · Código: ${evento.codigo_acceso}`;
    const gestionar = document.createElement("details");
    gestionar.innerHTML = '<summary>Gestionar evento</summary><form><label>Nombre <input name="nombre" maxlength="100" required></label><label>Fotos por invitado <input name="disparo_por_invitado" type="number" min="1" max="20" required></label><label>Cupo <input name="max_invitado" type="number" min="1" max="500" required></label><button>Guardar cambios</button></form><div></div>';
    const formulario = gestionar.querySelector("form");
    formulario.hidden = evento.estado !== "creado";
    for (const campo of ["nombre", "disparo_por_invitado", "max_invitado"]) formulario.elements[campo].value = evento[campo];
    formulario.addEventListener("submit", async (e) => {
      e.preventDefault();
      const datos = Object.fromEntries(new FormData(formulario));
      datos.disparo_por_invitado = Number(datos.disparo_por_invitado);
      datos.max_invitado = Number(datos.max_invitado);
      await operarEvento(evento.id, "PUT", datos);
    });
    const opciones = gestionar.querySelector("div");
    const siguientes = {creado: ["activo"], activo: ["finalizado", "cancelado"]};
    for (const siguiente of siguientes[evento.estado] || []) {
      const boton = document.createElement("button");
      boton.textContent = `Pasar a ${siguiente}`;
      boton.addEventListener("click", () => operarEvento(evento.id, "PATCH", {estado: siguiente}));
      opciones.append(boton);
    }
    if (["creado", "cancelado"].includes(evento.estado)) {
      const eliminar = document.createElement("button");
      eliminar.textContent = "Eliminar evento";
      eliminar.addEventListener("click", () => {
        if (confirm(`¿Eliminar ${evento.nombre}?`)) operarEvento(evento.id, "DELETE");
      });
      opciones.append(eliminar);
    }
    const participacion = document.createElement("button");
    participacion.textContent = "Consultar participación";
    participacion.addEventListener("click", () => consultarReporte(consultaParticipacion, { id: evento.id }));
    const pago = document.createElement("form");
    pago.innerHTML = '<strong>Pago de prueba</strong><label>Tarjeta de simulación <select name="tarjeta"><option value="4242424242424242">Aprobada (4242)</option><option value="4000000000000002">Rechazada (0002)</option></select></label><label>Cupón <input name="cupon" maxlength="40"></label><button>Solicitar pago</button>';
    if (cuponVisible) pago.elements.cupon.value = "LATENT10";
    const resultado = document.createElement("p");
    resultado.setAttribute("role", "status");
    const actualizarPago = document.createElement("button");
    actualizarPago.type = "button";
    actualizarPago.textContent = "Consultar estado del pago";
    actualizarPago.addEventListener("click", () => gestionarPago(evento.id, resultado));
    pago.addEventListener("submit", async (e) => {
      e.preventDefault();
      pago.querySelector("button").disabled = true;
      try {
        await gestionarPago(evento.id, resultado, Object.fromEntries(new FormData(pago)));
      } finally {
        pago.querySelector("button").disabled = false;
      }
    });
    fila.append(titulo, gestionar, participacion, pago, actualizarPago, resultado);
    return fila;
  }));
  estado.textContent = lista.length ? "" : "Todavía no tienes eventos.";
}

async function operarEvento(id, metodo, datos) {
  estado.textContent = "Actualizando el evento…";
  try {
    await peticion(`/eventos/${id}`, token, datos, metodo);
    await cargarEventos();
  } catch (error) {
    estado.textContent = mensaje(error);
  }
}

async function gestionarPago(id, salida, datos) {
  salida.textContent = "Consultando pago…";
  try {
    const pago = await peticion(`/eventos/${id}/pago`, token, datos);
    const monto = pago.total_centavos === null ? "" : ` · USD ${(pago.total_centavos / 100).toFixed(2)}`;
    salida.textContent = `Pago ${pago.estado}${monto}`;
  } catch (error) {
    salida.textContent = mensaje(error);
  }
}

const consultaEstados = "query { eventosPorEstado { estado cantidad } }";
const consultaParticipacion = "query Participacion($id: Int!) { participacionEvento(id: $id) { invitados fotos } }";

async function consultarReporte(query, variables) {
  const salida = document.querySelector("#resultado-reporte");
  salida.textContent = "Cargando reporte…";
  try {
    const datos = await peticion("/graphql", token, {query, variables});
    if (!datos) throw new Error("No pudimos consultar ese reporte.");
    salida.textContent = datos.eventosPorEstado
      ? datos.eventosPorEstado.map(({estado, cantidad}) => `${estado}: ${cantidad}`).join(" · ")
      : `Invitados: ${datos.participacionEvento.invitados} · Fotos: ${datos.participacionEvento.fotos}`;
  } catch (error) {
    salida.textContent = mensaje(error);
  }
}

function recibirAvisos(credencial) {
  const url = new URL("/ws", api);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  url.searchParams.set("token", credencial);
  const conexion = new WebSocket(url);
  socket = conexion;
  conexion.onmessage = ({data}) => {
    if (socket !== conexion) return;
    const {tipo, id, estado} = JSON.parse(data);
    document.querySelector("#aviso").textContent = `Evento ${id} · ${tipo.replaceAll("_", " ")} · ${estado}`;
  };
}

async function cargarEventos() {
  const credencial = token;
  actualizar.disabled = true;
  estado.textContent = "Cargando tus eventos…";
  try {
    const lista = await peticion("/eventos", credencial);
    if (token === credencial) mostrarEventos(lista);
  } catch (error) {
    if (token === credencial) estado.textContent = mensaje(error);
  } finally {
    actualizar.disabled = false;
  }
}

function mensaje(error) {
  return error instanceof TypeError ? "No pudimos conectar con Latent. Intenta más tarde." : error.message;
}

sesion.addEventListener("submit", async (e) => {
  e.preventDefault();
  sesion.querySelector("button").disabled = true;
  estado.textContent = "Iniciando sesión…";
  try {
    const datos = Object.fromEntries(new FormData(sesion));
    const acceso = await peticion("/login", "", datos);
    const lista = await peticion("/eventos", acceso.token);
    token = acceso.token;
    recibirAvisos(token);
    sesion.reset();
    sesion.hidden = true;
    registro.hidden = true;
    invitacion.hidden = true;
    panel.hidden = false;
    mostrarEventos(lista);
  } catch (error) {
    estado.textContent = mensaje(error);
  } finally {
    sesion.querySelector("button").disabled = false;
  }
});

crear.addEventListener("submit", async (e) => {
  e.preventDefault();
  const credencial = token;
  const datos = Object.fromEntries(new FormData(crear));
  datos.disparo_por_invitado = Number(datos.disparo_por_invitado);
  datos.max_invitado = Number(datos.max_invitado);
  crear.querySelector("button").disabled = true;
  estado.textContent = "Guardando el evento…";
  try {
    await peticion("/eventos", credencial, datos);
    if (token !== credencial) return;
    crear.reset();
    await cargarEventos();
  } catch (error) {
    if (token === credencial) estado.textContent = mensaje(error);
  } finally {
    crear.querySelector("button").disabled = false;
  }
});

actualizar.addEventListener("click", cargarEventos);
document.querySelector("#salir").addEventListener("click", () => {
  socket?.close();
  socket = undefined;
  document.querySelector("#aviso").textContent = "";
  token = "";
  eventos.replaceChildren();
  crear.reset();
  panel.hidden = true;
  sesion.hidden = false;
  registro.hidden = false;
  invitacion.hidden = false;
  estado.textContent = "Sesión cerrada.";
});

registro.addEventListener("submit", async (e) => {
  e.preventDefault();
  estado.textContent = "Creando tu cuenta…";
  const datos = Object.fromEntries(new FormData(registro));
  try {
    await llegada;
    await peticion("/registro", "", {...datos, visita});
    sesion.elements.usuario.value = datos.usuario;
    registro.reset();
    estado.textContent = "Ya puedes iniciar sesión con tu cuenta.";
  } catch (error) {
    estado.textContent = mensaje(error);
  }
});

const unirse = document.querySelector("#unirse");
const subir = document.querySelector("#subir");
const estadoInvitado = document.querySelector("#estado-invitado");
let invitado;

unirse.addEventListener("submit", async (e) => {
  e.preventDefault();
  estadoInvitado.textContent = "Abriendo el evento…";
  try {
    invitado = await peticion("/eventos/unirse", "", Object.fromEntries(new FormData(unirse)));
    unirse.reset();
    subir.hidden = false;
    const evento = await peticion(`/eventos/${invitado.invitado.evento_id}/resumen`, invitado.token);
    estadoInvitado.textContent = evento?.estado ? `Estado del evento: ${evento.estado}.` : "Ya puedes subir tus fotos.";
  } catch (error) {
    estadoInvitado.textContent = mensaje(error);
  }
});

subir.addEventListener("submit", async (e) => {
  e.preventDefault();
  const foto = subir.elements.foto.files[0];
  if (!foto || foto.size > 3 * 1024 * 1024) {
    estadoInvitado.textContent = "Elige una imagen de hasta 3 MiB.";
    return;
  }
  estadoInvitado.textContent = "Guardando la foto…";
  const lector = new FileReader();
  lector.onerror = () => { estadoInvitado.textContent = "No pudimos leer la imagen."; };
  lector.onload = async () => {
    try {
      await peticion("/fotos", invitado.token, {uuid: crypto.randomUUID(), url_archivo: lector.result, invitado_id: invitado.invitado.id});
      subir.reset();
      estadoInvitado.textContent = "Foto guardada.";
    } catch (error) {
      estadoInvitado.textContent = mensaje(error);
    }
  };
  lector.readAsDataURL(foto);
});

document.querySelector("#galeria").addEventListener("click", async () => {
  estadoInvitado.textContent = "Cargando el álbum…";
  const album = document.querySelector("#album");
  try {
    const lista = await peticion(`/eventos/${invitado.invitado.evento_id}/fotos`, invitado.token);
    const fotos = Array.isArray(lista) ? lista : lista.fotos || [];
    album.replaceChildren(...fotos.map((foto) => {
      const fila = document.createElement("li");
      const imagen = document.createElement("img");
      imagen.src = foto.url_archivo;
      imagen.alt = "Foto del evento";
      imagen.width = 160;
      fila.append(imagen);
      return fila;
    }));
    estadoInvitado.textContent = fotos.length ? "" : "Todavía no hay fotos disponibles.";
  } catch (error) {
    estadoInvitado.textContent = mensaje(error);
  }
});

document.querySelector("#reporte").addEventListener("click", () => consultarReporte(consultaEstados));
document.querySelector("#descripcion").addEventListener("submit", async (e) => {
  e.preventDefault();
  const salida = document.querySelector("#resultado-ia");
  salida.textContent = "Preparando una sugerencia…";
  try {
    const datos = Object.fromEntries(new FormData(e.currentTarget));
    const {descripcion} = await peticion("/ia/descripcion", token, datos);
    salida.textContent = descripcion;
  } catch (error) {
    salida.textContent = mensaje(error);
  }
});
