import test from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";
import { server } from "./server.js";

test("reader pages and restricted proxy", async (t) => {
  async function listen(app) {
    app.listen(0, "127.0.0.1");
    t.after(() => app.close());
    await once(app, "listening");
    return "http://127.0.0.1:" + app.address().port;
  }
  const api = await listen(createServer((req, res) => {
    res.end(JSON.stringify({ data: [req.url, req.method] }));
  }));
  const base = await listen(server(api));
  for (const [path, page] of [["/", "latest"], ["/archive", "archive"], ["/story/2026-12-01", "story"]]) {
    const html = await (await fetch(base + path)).text();
    assert.ok(html.includes(`data-page="${page}"`));
  }
  const path = "/api/v1/folio/stories?date=2026-12-01";
  assert.deepEqual(await (await fetch(base + path)).json(), { data: [path, "GET"] });
  assert.equal((await fetch(base + "/api/v1/staff")).status, 404);
  const like = { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" };
  const url = base + "/api/v1/folio/likes";
  assert.equal((await fetch(url, like)).status, 200);
  assert.equal((await fetch(url, { ...like, headers: { ...like.headers, Origin: "https://other.example" } })).status, 403);
});
