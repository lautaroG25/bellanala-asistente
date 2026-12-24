// Los textos se insertan con textContent: nada de lo que responda el modelo se interpreta como HTML.
const chat = document.getElementById('chat');
const formulario = document.getElementById('formulario');
const entrada = document.getElementById('mensaje');
const boton = formulario.querySelector('button');
const saludo = 'Hola Bellanala! Les escribo desde el asistente.';

let numero = '';
let ruta = 'catalogo';
const historial = [];

const enlace = (texto) => `https://wa.me/${numero}?text=${encodeURIComponent(texto)}`;

function botonWhatsApp(caja) {
  const a = document.createElement('a');
  a.textContent = 'Escribir por WhatsApp';
  a.href = enlace(saludo);
  a.target = '_blank';
  a.rel = 'noopener noreferrer';
  a.className = 'contacto';
  caja.append(a);
  caja.scrollIntoView({ block: 'end' });
}

function burbuja(texto, clase = '') {
  const div = document.createElement('div');
  div.className = `burbuja ${clase}`;
  div.textContent = texto;
  chat.append(div);
  div.scrollIntoView({ block: 'end' });
  return div;
}

// El nombre se agrega aquí, en el navegador: nunca viaja al servidor ni al modelo.
function tarjetaPedido(pedido) {
  const caja = burbuja(pedido.mensaje, 'pedido');
  const nombre = document.createElement('input');
  nombre.placeholder = 'Tu nombre';
  nombre.setAttribute('aria-label', 'Tu nombre');
  const enviar = document.createElement('a');
  enviar.textContent = 'Enviar pedido por WhatsApp';
  enviar.target = '_blank';
  enviar.rel = 'noopener noreferrer';
  const actualizar = () => {
    enviar.href = enlace(`${saludo}\n\nSoy: ${nombre.value.trim()}\n${pedido.mensaje}`);
  };
  nombre.addEventListener('input', actualizar);
  actualizar();
  caja.append(nombre, enviar);
  caja.scrollIntoView({ block: 'end' });
}

formulario.addEventListener('submit', async (evento) => {
  evento.preventDefault();
  const mensaje = entrada.value.trim();
  if (!mensaje) return;
  burbuja(mensaje, 'cliente');
  entrada.value = '';
  boton.disabled = true;
  const espera = burbuja('Escribiendo…');
  try {
    const res = await fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mensaje, ruta, historial }),
    });
    const datos = await res.json();
    if (!res.ok) throw new Error(datos.error);
    espera.textContent = datos.texto;
    if (datos.ruta) ruta = datos.ruta;
    if (datos.derivar) botonWhatsApp(espera);
    if (datos.pedido) tarjetaPedido(datos.pedido);
    // Lo bloqueado no entra al historial; del resto se guarda la versión anonimizada.
    if (datos.mensaje_guardado) {
      const resumen = datos.pedido ? `\n[Pedido preparado]\n${datos.pedido.mensaje}` : '';
      historial.push({ rol: 'user', texto: datos.mensaje_guardado },
        { rol: 'assistant', texto: datos.texto + resumen });
      historial.splice(0, Math.max(0, historial.length - 10));
    }
  } catch (error) {
    espera.textContent = error.message || 'No pude responder. Probá de nuevo o escribinos por WhatsApp.';
  } finally {
    boton.disabled = false;
    entrada.focus();
  }
});

fetch('/api/config').then((r) => r.json()).then((config) => {
  numero = config.whatsapp;
  document.getElementById('humano').href = enlace(saludo);
});
burbuja('¡Hola! Preguntame por precios, cómo comprar o armá un pedido personalizado.');
