const apiRoot = (process.env.THINKAPI_API_ROOT ?? "").replace(/\/+$/, "");
const apiKey = process.env.THINKAPI_API_KEY ?? "";
const model = process.env.THINKAPI_MODEL ?? "";

if (!apiRoot || !apiKey || !model) {
  throw new Error("Set THINKAPI_API_ROOT, THINKAPI_API_KEY, and THINKAPI_MODEL.");
}

const url = `${apiRoot}/v1beta/models/${encodeURIComponent(model)}:generateContent`;
const res = await fetch(url, {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "x-goog-api-key": apiKey,
  },
  body: JSON.stringify({
    contents: [{ parts: [{ text: "Explain unified AI API gateways in one sentence." }] }],
    generationConfig: { maxOutputTokens: 256 },
  }),
});

console.log("HTTP:", res.status, "| X-Request-Id:", res.headers.get("x-request-id"));
const body = await res.json();
console.log(JSON.stringify(body, null, 2));
