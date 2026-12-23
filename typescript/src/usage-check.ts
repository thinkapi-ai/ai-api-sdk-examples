const apiRoot = (process.env.THINKAPI_API_ROOT ?? "").replace(/\/+$/, "");
const apiKey = process.env.THINKAPI_API_KEY ?? "";

if (!apiRoot || !apiKey) {
  throw new Error("Set THINKAPI_API_ROOT and THINKAPI_API_KEY.");
}

for (const path of ["/v1/usage", "/v1/models"]) {
  const res = await fetch(`${apiRoot}${path}`, {
    headers: { Authorization: `Bearer ${apiKey}` },
  });
  console.log(`=== GET ${path} (HTTP ${res.status}, X-Request-Id=${res.headers.get("x-request-id")}) ===`);
  console.log(JSON.stringify(await res.json(), null, 2));
}
