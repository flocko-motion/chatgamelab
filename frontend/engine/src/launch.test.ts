import assert from "node:assert/strict";
import { test } from "node:test";
import type { EngineClient } from "./client.js";
import { create, opening, transientMemory } from "./launch.js";

/** A client whose create answers the session id, recording each request. */
function creating(id: string): { client: EngineClient; onces: string[] } {
  const onces: string[] = [];
  const client = {
    postApiEngineSessions: async (body: { once?: string }) => {
      onces.push(body.once ?? "");
      return { data: { id } };
    },
  } as unknown as EngineClient;
  return { client, onces };
}

test("a session id opens that session", () => {
  assert.deepEqual(opening(new URLSearchParams("session=s1")), { kind: "resume", id: "s1" });
});

test("new with a game or a share token creates a session for it", () => {
  assert.deepEqual(opening(new URLSearchParams("new&game=g1")), {
    kind: "new",
    selector: { kind: "game", id: "g1" },
  });
  assert.deepEqual(opening(new URLSearchParams("new&share=t1")), {
    kind: "new",
    selector: { kind: "share", id: "t1" },
  });
  assert.deepEqual(opening(new URLSearchParams("")), { kind: "nothing" });
});

test("a share embedded on a verified page carries the host's player and request ids", () => {
  assert.deepEqual(opening(new URLSearchParams("new&share=t1&player=p1&request=r1")), {
    kind: "new",
    selector: { kind: "share", id: "t1", player: "p1", request: "r1" },
  });
});

test("creating from an embedded share sends the host's ids along", async () => {
  const bodies: unknown[] = [];
  const client = {
    postApiEngineSessions: async (body: unknown) => {
      bodies.push(body);
      return { data: { id: "s1" } };
    },
  } as unknown as EngineClient;

  await create(client, { kind: "share", id: "t1", player: "p1", request: "r1" }, "en", transientMemory(), "k1");

  assert.deepEqual(bodies, [{ share: "t1", player: "p1", request: "r1", language: "en", once: "k1" }]);
});

test("creating keeps no session memory, and lets the one-time key go once created", async () => {
  const pending = transientMemory();
  const { client } = creating("s1");

  const created = await create(client, { kind: "game", id: "g1" }, "en", pending);

  assert.deepEqual(created, { id: "s1" });
  assert.deepEqual(pending.keys(), []);
});

test("a creation cut short repeats its one-time key", async () => {
  const pending = transientMemory();
  const { client, onces } = creating("s1");
  pending.set("cgl.once.game:g1", "k1");

  await create(client, { kind: "game", id: "g1" }, "en", pending);

  assert.deepEqual(onces, ["k1"]);
});

test("an embed may name live or rounds", () => {
  assert.deepEqual(opening(new URLSearchParams("new&share=t1&mode=rounds")), {
    kind: "new",
    selector: { kind: "share", id: "t1", mode: "rounds" },
  });
  assert.deepEqual(opening(new URLSearchParams("new&game=g1&mode=live")), {
    kind: "new",
    selector: { kind: "game", id: "g1", mode: "live" },
  });
  // Anything else is no mode: the default half plays.
  assert.deepEqual(opening(new URLSearchParams("new&game=g1&mode=loud")), {
    kind: "new",
    selector: { kind: "game", id: "g1" },
  });
});

test("an embed may wish for a tier, images and sound, each on or off", () => {
  assert.deepEqual(opening(new URLSearchParams("new&share=t1&tier=high&images=off&sound=on")), {
    kind: "new",
    selector: { kind: "share", id: "t1", wish: { tier: "high", images: false, sound: true } },
  });
  // What is not a wish is left out, and the default holds for it.
  assert.deepEqual(opening(new URLSearchParams("new&share=t1&tier=luxurious&images=maybe&sound=off")), {
    kind: "new",
    selector: { kind: "share", id: "t1", wish: { sound: false } },
  });
});

test("creating sends the wishes along", async () => {
  const bodies: unknown[] = [];
  const client = {
    postApiEngineSessions: async (body: unknown) => {
      bodies.push(body);
      return { data: { id: "s1" } };
    },
  } as unknown as EngineClient;

  await create(client, { kind: "share", id: "t1", mode: "live", wish: { tier: "low", images: false } }, "en", transientMemory(), "k1");

  assert.deepEqual(bodies, [{ share: "t1", language: "en", once: "k1", mode: "live", wish: { tier: "low", images: false } }]);
});

test("an embed may set the text length and style, each on its own", () => {
  const selector = (query: string) => {
    const opened = opening(new URLSearchParams(`new&share=t1&${query}`));
    return opened.kind === "new" ? opened.selector.text : null;
  };
  assert.deepEqual(selector("text-length=short&text-style=simple"), { length: "short", style: "simple" });
  assert.deepEqual(selector("text-style=literary"), { style: "literary" });
  assert.deepEqual(selector("text-length=auto&text-style=simple"), { style: "simple" }, "auto leaves it to the workshop");
  assert.equal(selector("text-length=huge&text-style=loud"), undefined, "one there is none of is left out");
});

test("what a page sets goes along as what holds without a choice of the player's", async () => {
  const bodies: unknown[] = [];
  const client = {
    postApiEngineSessions: async (body: unknown) => {
      bodies.push(body);
      return { data: { id: "s1" } };
    },
  } as unknown as EngineClient;

  await create(client, { kind: "share", id: "t1", text: { length: "short" } }, "en", transientMemory(), "k1");

  assert.deepEqual(bodies, [{ share: "t1", language: "en", once: "k1", textDefault: { length: "short" } }]);
});
