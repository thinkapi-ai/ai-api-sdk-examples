import OpenAI from "openai";

const apiRoot = (process.env.THINKAPI_API_ROOT ?? "").replace(/\/+$/, "");
const apiKey = process.env.THINKAPI_API_KEY ?? "";
const model = process.env.THINKAPI_MODEL ?? "";

if (!apiRoot || !apiKey || !model) {
  throw new Error("Set THINKAPI_API_ROOT, THINKAPI_API_KEY, and THINKAPI_MODEL.");
}

// OpenAI-compatible SDKs use <API_ROOT>/v1
const client = new OpenAI({
  apiKey,
  baseURL: `${apiRoot}/v1`,
});

const { data, response } = await client.responses
  .create({
    model,
    input: "Compute 19 + 23 and explain briefly.",
    max_output_tokens: 256,
  })
  .withResponse();

console.log("X-Request-Id:", response.headers.get("x-request-id"));
console.log(data.output_text);
