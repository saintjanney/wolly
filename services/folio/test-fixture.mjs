// Simulate the two external HTTP boundaries for the Go integration test.
globalThis.fetch = async (url, options) => {
  if (String(url).endsWith("/chat/completions")) {
    const prompt = JSON.parse(options.body).messages[1].content;
    const repeats = prompt.includes("kids edition") ? 35 : 85;
    const story = {
      title: "The quiet market",
      body: "The traders shared their baskets by the river. ".repeat(repeats).trim(),
      themes: ["sharing", "work", "friendship"],
    };
    return Response.json({ choices: [{ message: { content: JSON.stringify(story) } }] });
  }
  const items = Array.from({ length: 16 }, (_, i) => `
    <item><title>Market traders share fruit baskets ${i}</title>
    <link>https://example.org/news/${i}</link>
    <pubDate>${new Date(Date.now() - 3600000).toUTCString()}</pubDate>
    <description>Ripe fruit arrives at the market.</description></item>`).join("");
  return new Response(`<rss version="2.0"><channel>${items}</channel></rss>`, {
    headers: { ETag: "fixture" },
  });
};
await import("./process.ts");
