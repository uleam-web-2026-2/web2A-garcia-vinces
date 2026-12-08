import { api } from "./config.js";

const sesion = document.querySelector("#sesion");
const panel = document.querySelector("#panel");
const crear = document.querySelector("#crear");
const estado = document.querySelector("#estado");
const eventos = document.querySelector("#eventos");
const actualizar = document.querySelector("#actualizar");
const navegacionVistas = document.querySelector("#navegacion-vistas");
const sesionNegocio = document.querySelector("#sesion-negocio");
const panelNegocio = document.querySelector("#panel-negocio");
document.querySelectorAll("[data-password-toggle]").forEach((boton) => {
  boton.addEventListener("click", () => {
    const entrada = boton.closest(".campo-clave").querySelector("input");
    const mostrar = entrada.type === "password";
    entrada.type = mostrar ? "text" : "password";
    boton.setAttribute("aria-pressed", String(mostrar));
    boton.setAttribute("aria-label", mostrar ? "Ocultar contraseña" : "Mostrar contraseña");
  });
});
document.querySelector("#mostrar-registro").addEventListener("click", () => {
  sesion.hidden = true;
  registro.hidden = false;
  estado.textContent = "";
});
document.querySelector("#mostrar-login").addEventListener("click", () => {
  registro.hidden = true;
  sesion.hidden = false;
  estado.textContent = "";
});
const vistas = {
  anfitrion: document.querySelector("#vista-anfitrion"),
  invitado: document.querySelector("#vista-invitado"),
  negocio: document.querySelector("#vista-negocio"),
};
let token = "";
let tokenNegocio = "";
let socket;
let temporizadorAvisoPago;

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
      409: ruta.includes("/pago")
        ? "El pago venció, ya fue confirmado o el evento está cancelado. Actualiza el estado antes de continuar."
        : "Ya existe un registro o la operación está en curso.",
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

const motivoPagoPorEvento = new Map();
const numerosTarjetaPrueba = {
  aprobada: "4242 4242 4242 4242",
  rechazada: "4000 0000 0000 0002",
  fondos_insuficientes: "4000 0000 0000 9995",
};

function mostrarEstadoPago(salida, estadoPago, texto) {
  salida.dataset.estado = estadoPago;
  salida.textContent = texto;
}

function mostrarPagoAprobadoFlotante() {
  const aviso = document.querySelector("#aviso");
  aviso.textContent = "Pago aprobado";
  aviso.classList.add("aviso-flotante", "aviso-pago-aprobado");
  clearTimeout(temporizadorAvisoPago);
  temporizadorAvisoPago = setTimeout(() => {
    aviso.classList.remove("aviso-flotante", "aviso-pago-aprobado");
    aviso.textContent = "";
  }, 5000);
}

function limpiarAvisoFlotante() {
  clearTimeout(temporizadorAvisoPago);
  document.querySelector("#aviso").classList.remove("aviso-flotante", "aviso-pago-aprobado");
}

async function copiarTexto(texto) {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(texto);
    return;
  }
  const auxiliar = document.createElement("textarea");
  auxiliar.value = texto;
  auxiliar.setAttribute("readonly", "");
  auxiliar.style.position = "fixed";
  auxiliar.style.opacity = "0";
  document.body.append(auxiliar);
  auxiliar.select();
  const copiado = document.execCommand("copy");
  auxiliar.remove();
  if (!copiado) throw new Error("No pudimos copiar el código. Selecciónalo y cópialo manualmente.");
}

function configurarSimulacionPago(formulario, eventoId, salidaEstado) {
  const escenario = formulario.elements.resultado_simulacion;
  const numero = formulario.elements.numero_prueba;
  const medio = formulario.elements.medio_pago;
  const camposTarjeta = formulario.querySelector("[data-campos-tarjeta]");
  const campoCupon = formulario.querySelector("[data-campo-cupon]");
  const actualizarNumero = () => { numero.value = numerosTarjetaPrueba[escenario.value]; };
  const actualizarMedio = () => {
    const usaTarjeta = medio.value === "tarjeta";
    camposTarjeta.hidden = !usaTarjeta;
    campoCupon.hidden = !usaTarjeta;
    for (const entrada of camposTarjeta.querySelectorAll("input, select")) entrada.required = usaTarjeta;
  };
  escenario.addEventListener("change", actualizarNumero);
  medio.addEventListener("change", actualizarMedio);
  actualizarNumero();
  actualizarMedio();
  formulario.addEventListener("submit", async (e) => {
    e.preventDefault();
    const metodo = medio.value;
    const datos = {medio_pago: metodo};
    if (metodo === "tarjeta") {
      const resultadoSimulacion = escenario.value;
      const motivo = resultadoSimulacion === "fondos_insuficientes" ? "fondos insuficientes" : resultadoSimulacion === "rechazada" ? "rechazo simulado" : "";
      motivoPagoPorEvento.set(String(eventoId), motivo);
      datos.resultado_simulacion = resultadoSimulacion;
      datos.cupon = formulario.elements.cupon.value.trim();
    }
    await solicitarPagoDesdeFormulario(formulario, eventoId, salidaEstado, datos);
  });

  const estadoActual = formulario.querySelector("[data-consultar-pago]");
  estadoActual.addEventListener("click", () => gestionarPago(eventoId, salidaEstado));
}

async function solicitarPagoDesdeFormulario(formulario, eventoId, salidaEstado, datos) {
  const enviar = formulario.querySelector("[data-enviar-pago]");
  enviar.disabled = true;
  mostrarEstadoPago(salidaEstado, "procesando", "Registrando la solicitud de pago…");
  try {
    await gestionarPago(eventoId, salidaEstado, datos);
  } finally {
    enviar.disabled = false;
  }
}

function mostrarEventos(lista) {
  eventos.replaceChildren(...lista.map((evento) => {
    const fila = document.createElement("li");
    fila.className = "tarjeta-evento";
    fila.dataset.eventoId = String(evento.id);
    fila.dataset.maxInvitado = String(evento.max_invitado);
    const encabezado = document.createElement("div");
    encabezado.className = "encabezado-evento";
    const titulo = document.createElement("p");
    titulo.className = "titulo-evento";
    titulo.textContent = evento.nombre;
    const estadoEvento = document.createElement("span");
    estadoEvento.className = `insignia estado-${evento.estado}`;
    estadoEvento.textContent = evento.estado;
    encabezado.append(titulo, estadoEvento);

    const resumen = document.createElement("div");
    resumen.className = "resumen-evento";
    const codigo = document.createElement("div");
    codigo.className = "codigo-evento";
    const etiquetaCodigo = document.createElement("span");
    etiquetaCodigo.textContent = "CÓDIGO DE ACCESO";
    const valorCodigo = document.createElement("strong");
    valorCodigo.textContent = evento.codigo_acceso;
    const codigoContenido = document.createElement("div");
    codigoContenido.className = "codigo-contenido";
    const copiarCodigo = document.createElement("button");
    copiarCodigo.type = "button";
    copiarCodigo.className = "copiar-codigo";
    copiarCodigo.setAttribute("aria-label", "Copiar código de acceso");
    copiarCodigo.title = "Copiar código de acceso";
    copiarCodigo.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="8" y="7" width="12" height="14" rx="2"/><path d="M16 7V5a1 1 0 0 0-1-1H6a2 2 0 0 0-2 2v11a1 1 0 0 0 1 1h3"/></svg>';
    copiarCodigo.addEventListener("click", async () => {
      try {
        await copiarTexto(evento.codigo_acceso);
        copiarCodigo.classList.add("copiado");
        copiarCodigo.setAttribute("aria-label", "Código copiado");
        copiarCodigo.title = "Código copiado";
        setTimeout(() => {
          copiarCodigo.classList.remove("copiado");
          copiarCodigo.setAttribute("aria-label", "Copiar código de acceso");
          copiarCodigo.title = "Copiar código de acceso";
        }, 1600);
      } catch (error) {
        estado.textContent = mensaje(error);
      }
    });
    codigoContenido.append(valorCodigo, copiarCodigo);
    codigo.append(etiquetaCodigo, codigoContenido);
    const compartir = document.createElement("button");
    compartir.type = "button";
    compartir.className = "compartir-evento";
    compartir.textContent = "Compartir";
    compartir.addEventListener("click", async () => {
      const textoCompartir = `${evento.nombre} · Código de acceso: ${evento.codigo_acceso}\n${location.origin}`;
      try {
        if (navigator.share) await navigator.share({title: evento.nombre, text: textoCompartir, url: location.origin});
        else if (navigator.clipboard?.writeText) {
          await navigator.clipboard.writeText(textoCompartir);
          compartir.textContent = "Código copiado";
          setTimeout(() => { compartir.textContent = "Compartir"; }, 1800);
        } else throw new Error("Tu navegador no permite compartir desde esta página.");
      } catch (error) {
        if (error.name !== "AbortError") estado.textContent = mensaje(error);
      }
    });
    resumen.append(codigo, compartir);

    const participacionEvento = document.createElement("div");
    participacionEvento.className = "participacion-evento";
    const capacidad = document.createElement("p");
    capacidad.textContent = `Cupo para ${evento.max_invitado} invitados · ${evento.disparo_por_invitado} fotos por invitado`;
    const verDetalle = document.createElement("button");
    verDetalle.type = "button";
    verDetalle.className = "ver-detalle";
    verDetalle.textContent = "Ver detalle";
    const detalleParticipacion = document.createElement("p");
    detalleParticipacion.className = "detalle-participacion";
    detalleParticipacion.hidden = true;
    verDetalle.addEventListener("click", async () => {
      await cargarDetalleParticipacion(evento.id, evento.max_invitado, detalleParticipacion, verDetalle);
    });
    participacionEvento.append(capacidad, verDetalle, detalleParticipacion);

    const gestionar = document.createElement("details");
    gestionar.className = "gestionar-evento";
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
    const pagoPlegable = document.createElement("details");
    pagoPlegable.className = "pago-plegable";
    pagoPlegable.innerHTML = '<summary>Pago de prueba</summary>';
    const pago = document.createElement("form");
    pago.className = "form-pago";
    pago.innerHTML = `
      <div class="checkout-form">
      <div class="checkout-fields">
      <p class="sobrelinea">FINALIZAR PAGO</p>
      <p class="etiqueta-modo-prueba"><span aria-hidden="true">●</span> MODO PRUEBA · No se realizan cargos reales</p>
      <label>Medio de pago
        <select name="medio_pago">
          <option value="tarjeta">Tarjeta simulada</option>
          <option value="efectivo">Efectivo</option>
          <option value="deuna">DeUna</option>
        </select>
      </label>
      <div data-campos-tarjeta>
      <label>Resultado de simulación
        <select name="resultado_simulacion">
          <option value="aprobada">Aprobada (4242)</option>
          <option value="rechazada">Rechazada (0002)</option>
          <option value="fondos_insuficientes">Fondos insuficientes</option>
        </select>
      </label>
      <label>Número de tarjeta de prueba
        <input name="numero_prueba" type="text" readonly aria-describedby="ayuda-numero-prueba">
        <small id="ayuda-numero-prueba">Solo demostración local; este número no se envía a la API.</small>
      </label>
      <div class="campos-tarjeta-prueba">
        <label>Vencimiento
          <input name="vencimiento_prueba" type="text" value="12/30" inputmode="numeric" maxlength="5" placeholder="MM/AA" autocomplete="off" required>
        </label>
        <label>Código de seguridad
          <input name="cvv_prueba" type="password" value="123" inputmode="numeric" maxlength="4" placeholder="•••" autocomplete="off" required>
        </label>
      </div>
      <small class="aviso-datos-prueba">Datos ficticios solo para la demostración; no se guardan ni se envían.</small>
      </div>
      <label data-campo-cupon>Cupón
        <input name="cupon" maxlength="40" placeholder="Código de cupón">
        <small>Se valida al solicitar el pago.</small>
      </label>
      </div>
      <aside class="checkout-summary" aria-label="Resumen del pago">
        <p class="sobrelinea">RESUMEN</p>
        <strong class="checkout-event-name"></strong>
        <p>El pago se procesa en modo de prueba. No se realizan cargos reales.</p>
        <span class="checkout-status">Evento · ${evento.estado}</span>
      </aside>
      </div>
      <div class="acciones-pago">
        <button type="submit" data-enviar-pago>Solicitar pago</button>
        <button type="button" class="consultar-pago" data-consultar-pago>Ver estado del pago</button>
      </div>
      `;
    pago.querySelector(".checkout-event-name").textContent = evento.nombre;
    if (cuponVisible) pago.elements.cupon.value = "LATENT10";
    const resultado = document.createElement("p");
    resultado.className = "estado-pago";
    resultado.setAttribute("role", "status");
    configurarSimulacionPago(pago, evento.id, resultado);
    pagoPlegable.append(pago, resultado);
    const eventoResumen = document.createElement("div");
    eventoResumen.className = "event-primary";
    eventoResumen.append(encabezado, resumen, participacionEvento);
    const eventoAcciones = document.createElement("div");
    eventoAcciones.className = "event-actions";
    eventoAcciones.append(gestionar, pagoPlegable);
    fila.append(eventoResumen, eventoAcciones);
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
  mostrarEstadoPago(salida, datos ? "procesando" : "pendiente", datos ? "Procesando la solicitud…" : "Consultando el estado del pago…");
  try {
    let pago = await peticion(`/eventos/${id}/pago`, token, datos);
    if (datos && pago.estado === "pendiente") {
      for (let intento = 0; intento < 8 && pago.estado === "pendiente"; intento += 1) {
        await new Promise((resolver) => setTimeout(resolver, 800));
        pago = await peticion(`/eventos/${id}/pago`, token);
      }
    }
    const estadosVisuales = {pendiente: "pendiente", por_confirmar: "pendiente", aprobado: "aprobado", rechazado: "rechazado", vencido: "vencido", cancelado: "cancelado", procesando: "procesando"};
    const estadoPago = estadosVisuales[pago.estado] || "pendiente";
    const motivo = motivoPagoPorEvento.get(String(id));
    const detalle = estadoPago === "rechazado" && motivo ? ` · ${motivo}` : "";
    const monto = pago.total_centavos == null ? "" : ` · USD ${(pago.total_centavos / 100).toFixed(2)}`;
    const vencimiento = pago.vence_en ? ` · Vence ${new Date(pago.vence_en).toLocaleString()}` : "";
    const texto = pago.estado === "sin_pago" ? "Aún no hay un pago para este evento."
      : pago.estado === "por_confirmar" && pago.medio_pago === "efectivo" ? `Pago en efectivo pendiente de confirmación por negocio${vencimiento}.`
        : pago.estado === "por_confirmar" && pago.medio_pago === "deuna" ? `Pago DeUna pendiente de confirmación · Referencia ${pago.referencia}${vencimiento}.`
          : pago.estado === "vencido" ? "Pago vencido. Ya puedes volver a solicitarlo."
            : pago.estado === "cancelado" ? "Pago cancelado junto con el evento. No puede confirmarse después."
              : pago.estado === "aprobado" ? `Pago aprobado${monto}.`
                : pago.estado === "rechazado" ? `Pago rechazado${detalle}.`
                  : `Pago ${pago.estado}.`;
    mostrarEstadoPago(salida, estadoPago, texto);
  } catch (error) {
		mostrarEstadoPago(salida, "error", mensaje(error));
  }
}

const consultaEstados = "query { eventosPorEstado { estado cantidad } }";
const consultaParticipacion = "query Participacion($id: Int!) { participacionEvento(id: $id) { invitados fotos } }";

async function cargarDetalleParticipacion(id, maxInvitados, detalle, boton) {
  const revision = String((Number(detalle.dataset.revision) || 0) + 1);
  detalle.dataset.revision = revision;
  boton.disabled = true;
  boton.textContent = "Consultando…";
  try {
    const datos = await peticion("/graphql", token, {query: consultaParticipacion, variables: {id}});
    const participacion = datos?.participacionEvento;
    if (!participacion) throw new Error("No pudimos consultar la participación.");
    if (!detalle.isConnected || detalle.dataset.revision !== revision) return participacion;
    detalle.textContent = `${participacion.invitados} de ${maxInvitados} invitados · ${participacion.fotos} fotos`;
    detalle.hidden = false;
    boton.textContent = "Actualizar detalle";
    return participacion;
  } catch (error) {
    if (detalle.isConnected && detalle.dataset.revision === revision) {
      detalle.textContent = mensaje(error);
      detalle.hidden = false;
      boton.textContent = "Reintentar";
    }
    return null;
  } finally {
    if (boton.isConnected && detalle.dataset.revision === revision) boton.disabled = false;
  }
}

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
  conexion.onmessage = async ({data}) => {
    if (socket !== conexion) return;
    let aviso;
    try {
      aviso = JSON.parse(data);
    } catch {
      return;
    }
    const {tipo, id, estado} = aviso;
    const salida = document.querySelector("#aviso");
    limpiarAvisoFlotante();
    salida.textContent = tipo === "foto_subida"
      ? `Nueva foto en el evento ${id}; actualizando participación…`
      : `Evento ${id} · ${tipo.replaceAll("_", " ")} · ${estado}`;
    if (tipo === "foto_subida") {
      const tarjeta = [...eventos.querySelectorAll(".tarjeta-evento")]
        .find((elemento) => elemento.dataset.eventoId === String(id));
      if (!tarjeta) return;
      const boton = tarjeta.querySelector(".ver-detalle");
      const detalle = tarjeta.querySelector(".detalle-participacion");
      const participacion = await cargarDetalleParticipacion(id, Number(tarjeta.dataset.maxInvitado), detalle, boton);
      if (participacion) {
        salida.textContent = `Evento ${id} · nueva foto · ${participacion.invitados} invitados · ${participacion.fotos} fotos`;
      }
    }
    if (tipo === "pago_resuelto" || tipo === "estado_cambiado" && estado === "cancelado") {
      const tarjeta = [...eventos.querySelectorAll(".tarjeta-evento")]
        .find((elemento) => elemento.dataset.eventoId === String(id));
      const estadoPago = tarjeta?.querySelector(".estado-pago");
      if (estadoPago) await gestionarPago(id, estadoPago);
      if (tipo === "pago_resuelto" && estado === "aprobado") mostrarPagoAprobadoFlotante();
    }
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

const pagosPendientes = document.querySelector("#pagos-pendientes");
const estadoNegocio = document.querySelector("#estado-negocio");

function mostrarPagosPendientes(lista) {
  pagosPendientes.replaceChildren();
  if (!lista.length) {
    const vacio = document.createElement("li");
    vacio.className = "pago-negocio-vacio";
    vacio.textContent = "No hay pagos pendientes de confirmación.";
    pagosPendientes.append(vacio);
    return;
  }
  for (const pago of lista) {
    const elemento = document.createElement("li");
    elemento.className = "pago-negocio-item";
    const resumen = document.createElement("div");
    const titulo = document.createElement("h3");
    titulo.textContent = pago.evento_nombre || `Evento ${pago.evento_id}`;
    const metodo = document.createElement("p");
    metodo.textContent = `Pago ${pago.medio_pago === "deuna" ? "DeUna" : "en efectivo"}`;
    const referencia = document.createElement("p");
    referencia.textContent = pago.medio_pago === "deuna" ? `Referencia: ${pago.referencia}` : "Confirma cuando recibas el efectivo; no requiere comprobante.";
    const vence = document.createElement("small");
    vence.textContent = pago.vence_en ? `Vence ${new Date(pago.vence_en).toLocaleString()}` : "";
    resumen.append(titulo, metodo, referencia, vence);

    const formulario = document.createElement("form");
    formulario.className = "confirmar-pago-negocio";
    if (pago.medio_pago === "deuna") {
      const etiqueta = document.createElement("label");
      etiqueta.textContent = "Número de comprobante";
      const comprobante = document.createElement("input");
      comprobante.name = "comprobante";
      comprobante.minLength = 4;
      comprobante.maxLength = 80;
      comprobante.required = true;
      etiqueta.append(comprobante);
      formulario.append(etiqueta);
    }
    const confirmar = document.createElement("button");
    confirmar.type = "submit";
    confirmar.textContent = "Confirmar pago recibido";
    const resultado = document.createElement("p");
    resultado.className = "estado-confirmacion";
    resultado.setAttribute("role", "status");
    formulario.append(confirmar, resultado);
    formulario.addEventListener("submit", async (evento) => {
      evento.preventDefault();
      confirmar.disabled = true;
      resultado.textContent = "Confirmando…";
      try {
        const comprobante = formulario.elements.comprobante?.value.trim() || "";
        await peticion(`/eventos/${pago.evento_id}/pago/confirmar`, tokenNegocio, {comprobante});
        resultado.textContent = "Pago confirmado.";
        await cargarPagosPendientes();
      } catch (error) {
        resultado.textContent = mensaje(error);
      } finally {
        confirmar.disabled = false;
      }
    });
    elemento.append(resumen, formulario);
    pagosPendientes.append(elemento);
  }
}

async function cargarPagosPendientes() {
  const credencial = tokenNegocio;
  document.querySelector("#actualizar-pendientes").disabled = true;
  estadoNegocio.textContent = "Consultando pagos pendientes…";
  try {
    const lista = await peticion("/pagos/pendientes", credencial);
    if (tokenNegocio !== credencial) return;
    mostrarPagosPendientes(lista);
    estadoNegocio.textContent = "";
  } catch (error) {
    if (tokenNegocio === credencial) estadoNegocio.textContent = mensaje(error);
  } finally {
    document.querySelector("#actualizar-pendientes").disabled = false;
  }
}

function mensaje(error) {
  return error instanceof TypeError ? "No pudimos conectar con Latent. Intenta más tarde." : error.message;
}

sesion.addEventListener("submit", async (e) => {
  e.preventDefault();
  sesion.querySelector('button[type="submit"]').disabled = true;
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
    panel.hidden = false;
    mostrarEventos(lista);
  } catch (error) {
    estado.textContent = mensaje(error);
  } finally {
    sesion.querySelector('button[type="submit"]').disabled = false;
  }
});

sesionNegocio.addEventListener("submit", async (evento) => {
  evento.preventDefault();
  const boton = sesionNegocio.querySelector('button[type="submit"]');
  boton.disabled = true;
  estadoNegocio.textContent = "Iniciando sesión…";
  try {
    const acceso = await peticion("/login", "", Object.fromEntries(new FormData(sesionNegocio)));
    tokenNegocio = acceso.token;
    sesionNegocio.reset();
    sesionNegocio.hidden = true;
    panelNegocio.hidden = false;
    await cargarPagosPendientes();
  } catch (error) {
    estadoNegocio.textContent = mensaje(error);
  } finally {
    boton.disabled = false;
  }
});

document.querySelector("#actualizar-pendientes").addEventListener("click", cargarPagosPendientes);
document.querySelector("#salir-negocio").addEventListener("click", () => {
  tokenNegocio = "";
  pagosPendientes.replaceChildren();
  panelNegocio.hidden = true;
  sesionNegocio.hidden = false;
  estadoNegocio.textContent = "Sesión cerrada.";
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
  const aviso = document.querySelector("#aviso");
  limpiarAvisoFlotante();
  aviso.textContent = "";
  token = "";
  eventos.replaceChildren();
  crear.reset();
  panel.hidden = true;
  sesion.hidden = false;
  registro.hidden = true;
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
    registro.hidden = true;
    sesion.hidden = false;
    estado.textContent = "Ya puedes iniciar sesión con tu cuenta.";
  } catch (error) {
    estado.textContent = mensaje(error);
  }
});

const unirse = document.querySelector("#unirse");
const subir = document.querySelector("#subir");
const estadoInvitado = document.querySelector("#estado-invitado");
let invitado;

const fotoDispositivo = subir.elements.foto;
const fotoCamara = subir.elements.foto_camara;
const vistaPrevia = document.querySelector("#vista-previa");
const textoVisor = document.querySelector("#texto-visor");
let urlPrevia = "";

function mostrarPrevia(foto) {
  if (urlPrevia) URL.revokeObjectURL(urlPrevia);
  urlPrevia = "";
  if (!foto) {
    vistaPrevia.hidden = true;
    vistaPrevia.removeAttribute("src");
    textoVisor.hidden = false;
    return;
  }
  urlPrevia = URL.createObjectURL(foto);
  vistaPrevia.src = urlPrevia;
  vistaPrevia.hidden = false;
  textoVisor.hidden = true;
}

fotoDispositivo.addEventListener("change", () => {
  if (fotoDispositivo.files.length) fotoCamara.value = "";
  mostrarPrevia(fotoDispositivo.files[0] || fotoCamara.files[0]);
});
fotoCamara.addEventListener("change", () => {
  if (fotoCamara.files.length) fotoDispositivo.value = "";
  mostrarPrevia(fotoCamara.files[0] || fotoDispositivo.files[0]);
});
document.querySelector("#tomar-foto").addEventListener("click", () => fotoCamara.click());
document.querySelector("#elegir-foto").addEventListener("click", () => fotoDispositivo.click());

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

document.querySelector("#salir-camara").addEventListener("click", () => {
  invitado = undefined;
  subir.reset();
  mostrarPrevia(null);
  document.querySelector("#album").replaceChildren();
  subir.hidden = true;
  unirse.hidden = false;
  estadoInvitado.textContent = "Saliste de la cámara. Puedes unirte a otro evento.";
  unirse.elements.codigo_acceso.focus();
});

subir.addEventListener("submit", async (e) => {
  e.preventDefault();
  const foto = fotoDispositivo.files[0] || fotoCamara.files[0];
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
      mostrarPrevia(null);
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
    // Los proveedores a veces envuelven la respuesta en Markdown (por ejemplo, **texto**).
    // La mostramos como texto plano porque esta vista no interpreta Markdown.
    salida.textContent = descripcion.trim()
      .replace(/(\*\*|__)([\s\S]*?)\1/g, "$2")
      .replace(/^["“]([\s\S]*?)["”]$/, "$1")
      .trim();
  } catch (error) {
    salida.textContent = mensaje(error);
  }
});
