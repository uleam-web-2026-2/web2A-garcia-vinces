import { cp, readFile, writeFile } from "node:fs/promises";

if (!process.env.API_PUBLICA && process.env.RENDER) {
  throw new Error("Configura API_PUBLICA con el origen HTTPS de Latent.");
}
const api = new URL(process.env.API_PUBLICA || "http://localhost:8081");
if (api.username || api.password || api.href !== api.origin + "/" ||
    (api.protocol !== "https:" && !(api.protocol === "http:" && api.hostname === "localhost" && !process.env.RENDER))) {
  throw new Error("API_PUBLICA debe ser el origen HTTPS de la API, sin ruta ni credenciales.");
}
await cp("public", "dist", { recursive: true });
await cp("../docs/api.html", "dist/api.html");
await writeFile("dist/config.js", `export const api = ${JSON.stringify(api.origin)};\n`);
let pagina = await readFile("dist/index.html", "utf8");
const sitio = process.env.SITIO_PUBLICO || process.env.RENDER_EXTERNAL_URL;
if (sitio) {
  const origen = new URL(sitio);
  if (origen.protocol !== "https:" || origen.href !== origen.origin + "/") throw new Error("SITIO_PUBLICO debe ser un origen HTTPS.");
  pagina = pagina.replace('content="./portada.png"', `content="${origen.origin}/portada.png"`);
}
const analitica = process.env.CLOUDFLARE_ANALYTICS_TOKEN;
if (analitica) {
  if (!/^[a-f0-9]{32}$/i.test(analitica)) throw new Error("Token público de Cloudflare Web Analytics inválido.");
  pagina = pagina.replace("</body>", `<script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token":"${analitica}"}'></script>\n</body>`);
}
await writeFile("dist/index.html", pagina);
