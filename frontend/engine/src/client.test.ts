import assert from "node:assert/strict";
import { test, type TestContext } from "node:test";
import { engineClient, ownHead } from "./client.js";

const origin = "https://cgl.example";
const session = { client: engineClient(origin), id: "s1" };

function answering(t: TestContext, answer: Response): string[] {
  const asked: string[] = [];
  t.mock.method(globalThis, "fetch", async (url: URL) => {
    asked.push(url.href);
    return answer;
  });
  return asked;
}

test("a game's own head is the bytes the session answers", async (t) => {
  const asked = answering(t, new Response(new Uint8Array([1, 2])));
  assert.deepEqual(new Uint8Array((await ownHead(session, origin))!), new Uint8Array([1, 2]));
  assert.deepEqual(asked, ["https://cgl.example/api/sessions/s1/avatars/character"]);
});

test("a game without a head of its own answers 404", async (t) => {
  answering(t, new Response(null, { status: 404 }));
  assert.equal(await ownHead(session, origin), null);
});

test("any other failure to get it is thrown", async (t) => {
  answering(t, new Response(null, { status: 500 }));
  await assert.rejects(ownHead(session, origin), /500/);
});
