import { createServer } from "node:http";
import { readFile } from "node:fs/promises";

const assets = new Map([
  ["/", "index.html"],
  ["/archive", "archive.html"],
  ["/assets/app.js", "assets/app.js"],
  ["/assets/style.css", "assets/style.css"],
]);
const routes = new Map([
  ["/api/v1/folio/stories", "GET"],
  ["/api/v1/folio/archive", "GET"],
  ["/api/v1/folio/likes", "POST"],
]);

export function server(origin = process.env.WOLLY_API_ORIGIN || "http://127.0.0.1:8080") {
  return createServer(async (req, res) => {
    if (!req.url.startsWith("/") || req.url.startsWith("//")) return res.writeHead(400).end();
    res.setHeader("X-Content-Type-Options", "nosniff");
    res.setHeader("Cache-Control", "no-store");
    res.setHeader("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'");
    try {
      const { pathname, search } = new URL(req.url, "http://localhost");
      if (routes.get(pathname) === req.method) {
        const options = { method: req.method, signal: AbortSignal.timeout(10000), redirect: "error" };
        if (req.method === "POST") {
          if (req.headers.origin && new URL(req.headers.origin).host !== req.headers.host) {
            return res.writeHead(403).end();
          }
          if (req.headers["content-type"]?.split(";")[0] !== "application/json") {
            return res.writeHead(415).end();
          }
          const chunks = [];
          let size = 0;
          for await (const chunk of req) {
            size += chunk.length;
            if (size > 1024) return res.writeHead(413).end();
            chunks.push(chunk);
          }
          options.body = Buffer.concat(chunks);
          options.headers = { "Content-Type": "application/json" };
        }
        const upstream = await fetch(new URL(pathname + search, origin), options);
        const payload = Buffer.from(await upstream.arrayBuffer());
        res.writeHead(upstream.status, { "Content-Type": "application/json" });
        return res.end(payload);
      }
      const file = /^\/story\/\d{4}-\d{2}-\d{2}$/.test(pathname)
        ? "story-view.html" : assets.get(pathname);
      if (!file || !["GET", "HEAD"].includes(req.method)) return res.writeHead(404).end();
      const content = await readFile(new URL("./public/" + file, import.meta.url));
      const mime = { html: "text/html", css: "text/css", js: "text/javascript" };
      res.writeHead(200, { "Content-Type": mime[file.split(".").pop()] + "; charset=utf-8" });
      res.end(content);
    } catch {
      if (!res.headersSent) res.writeHead(502);
      res.end();
    }
  });
}

if (import.meta.main) {
  server().listen(Number(process.env.PORT || 3004), "127.0.0.1");
}
