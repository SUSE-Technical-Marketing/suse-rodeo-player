// Stand-ins for Harvester and Rancher. They do what makes the real ones hard to
// put in a tab: a certificate nobody trusts, no framing allowed (each says so in
// another way), absolute links made from the Host header, and a websocket.
const out = process.env["OUT"]!;
const tls = { cert: Bun.file(`${out}/product.crt`), key: Bun.file(`${out}/product.key`) };

const page = (name: string, host: string | null) => `<!doctype html><title>${name}</title><h1>${name}</h1>
<p id="host">${host}</p><p id="api"></p><p id="ws"></p>
<script>
  fetch("https://${host}/v1/x").then((r) => (api.textContent = r.status));
  const socket = new WebSocket("wss://${host}/ws");
  socket.onopen = () => socket.send("ping");
  socket.onmessage = (e) => (ws.textContent = e.data);
</script>`;

function product(name: string, hostname: string, port: number, refusal: Record<string, string>): void {
  Bun.serve({
    hostname,
    port,
    tls,
    fetch(req, server) {
      if (new URL(req.url).pathname === "/ws")
        return server.upgrade(req) ? undefined : new Response("not a websocket", { status: 400 });
      if (new URL(req.url).pathname === "/frames-rancher")
        return new Response('<iframe src="https://rancher.127-0-0-1.sslip.io/"></iframe>', { headers: { "content-type": "text/html" } });
      return new Response(page(name, req.headers.get("host")), {
        headers: { "content-type": "text/html", ...refusal, "set-cookie": "R_SESS=1; Path=/; Secure; HttpOnly" },
      });
    },
    websocket: { message: (socket, text) => void socket.send(`echo ${text}`) },
  });
}

product("Harvester", "192.168.122.10", 443, { "x-frame-options": "DENY" });
product("Rancher", "192.168.122.9", 30002, { "content-security-policy": "object-src 'none'; frame-ancestors https://*.instruqt.com;" });
