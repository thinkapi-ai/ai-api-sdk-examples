import Anthropic from "@anthropic-ai/sdk";

// Important: Anthropic SDK appends /v1/messages automatically; use root URL WITHOUT /v1
const apiRoot = (process.env.THINKAPI_API_ROOT ?? "")
  .replace(/\/+$/, "")
  .replace(/\/v1$/, "");
const apiKey = process.env.THINKAPI_API_KEY ?? "";
const model = process.env.THINKAPI_MODEL ?? "";

if (!apiRoot || !apiKey || !model) {
  throw new Error("Set THINKAPI_API_ROOT, THINKAPI_API_KEY, and THINKAPI_MODEL.");
}

const client = new Anthropic({
  apiKey,
  baseURL: apiRoot,
});

const { data, response } = await client.messages
  .create({
    model,
    max_tokens: 256,
    messages: [{ role: "user", content: "Compute 19 + 23 and explain briefly." }],
  })
  .withResponse();

console.log("X-Request-Id:", response.headers.get("x-request-id"));
for (const block of data.content) {
  if (block.type === "text") {
    console.log(block.text);
  }
}
