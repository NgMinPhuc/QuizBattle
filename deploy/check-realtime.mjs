// Proves Centrifugo does not lose, repeat or leak messages. Start the environment with `make test-up`.
// Restarts Centrifugo and Redis, so it only ever talks to the test environment.
import { execFile } from "node:child_process";
import { createHmac, randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as sleep } from "node:timers/promises";
import { promisify } from "node:util";

process.chdir(new URL("..", import.meta.url).pathname);
const env = Object.fromEntries(
  readFileSync("deploy/test.env", "utf8").split("\n").filter((l) => /^\w+=/.test(l))
    .map((l) => [l.slice(0, l.indexOf("=")), l.slice(l.indexOf("=") + 1)]),
);
const host = `127.0.0.1:${env.CENTRIFUGO_PORT}`;
const run = randomUUID().slice(0, 8); // new channels each run, so old history never matters

const compose = (...args) => promisify(execFile)("docker", [
  "compose", "-p", "quizbattle-test", "--env-file", "deploy/test.env", "-f", "deploy/docker-compose.dev.yml", ...args]);

function jwt(claims, key) {
  const part = (o) => Buffer.from(JSON.stringify(o)).toString("base64url");
  const body = `${part({ alg: "HS256", typ: "JWT" })}.${part({ exp: Math.floor(Date.now() / 1000) + 300, ...claims })}`;
  return `${body}.${createHmac("sha256", key).update(body).digest("base64url")}`;
}
const connectToken = (key = env.CENTRIFUGO_HMAC_SECRET) => jwt({ sub: "an" }, key);
const subToken = (channel, key = env.CENTRIFUGO_SUB_HMAC_SECRET) => jwt({ sub: "an", channel }, key);

function check(ok, message) {
  if (!ok) throw new Error(message);
}
const same = (got, want, what) =>
  check(JSON.stringify(got) === JSON.stringify(want), `${what}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);

async function publish(channel, n, extra = {}) {
  const res = await fetch(`http://${host}/api/publish`, {
    method: "POST",
    headers: { "X-API-Key": env.CENTRIFUGO_API_KEY, "Content-Type": "application/json" },
    body: JSON.stringify({ channel, data: { n }, ...extra }),
    signal: AbortSignal.timeout(5000),
  });
  const body = await res.json();
  check(res.ok && body.result, `publish failed: ${res.status} ${JSON.stringify(body)}`);
  return body.result;
}

class Client {
  got = []; // the n of every message, in arrival order
  #waiting = new Map();
  #id = 0;

  static async open(token = connectToken()) {
    const c = new Client();
    c.ws = new WebSocket(`ws://${host}/connection/websocket`);
    c.closed = new Promise((done) => c.ws.addEventListener("close", (e) => {
      for (const reply of c.#waiting.values()) reply({ error: { code: e.code, message: e.reason || "closed" } });
      done(e.code);
    }));
    c.ws.addEventListener("message", (e) => c.#read(e.data));
    await new Promise((ok, fail) => {
      c.ws.addEventListener("open", ok);
      c.ws.addEventListener("error", () => fail(new Error("cannot open the websocket")));
    });
    c.connected = await c.send({ connect: { token } });
    return c;
  }

  #read(text) {
    for (const line of text.split("\n").filter(Boolean)) {
      const m = JSON.parse(line);
      if (m.id) { this.#waiting.get(m.id)?.(m); this.#waiting.delete(m.id); }
      else if (m.push?.pub) this.got.push(m.push.pub.data.n);
      else if (!m.push) this.ws.send("{}"); // ping
    }
  }

  send(command) {
    const id = ++this.#id;
    return new Promise((done, fail) => {
      const timer = setTimeout(() => fail(new Error(`no reply to ${Object.keys(command)[0]}`)), 8000);
      this.#waiting.set(id, (m) => { clearTimeout(timer); done(m); });
      this.ws.send(JSON.stringify({ id, ...command }));
    });
  }

  // `from` is the last position the client saw: Centrifugo then replays what came after it.
  async subscribe(channel, from, token = subToken(channel)) {
    const reply = await this.send({ subscribe: { channel, token, ...(from && { recover: true, ...from }) } });
    if (!reply.subscribe) {
      throw Object.assign(new Error(`subscribe refused: ${JSON.stringify(reply.error)}`), { code: reply.error?.code });
    }
    if (from) check(reply.subscribe.recovered, "Centrifugo says the missed messages could not be recovered");
    const missed = (reply.subscribe.publications ?? []).map((p) => p.data.n);
    this.got.unshift(...missed);
    return { missed, position: { offset: reply.subscribe.offset ?? 0, epoch: reply.subscribe.epoch } };
  }

  close() {
    this.ws.close();
    return this.closed;
  }
}

async function until(done, what, seconds = 5) {
  const end = Date.now() + seconds * 1000;
  while (!(await done())) {
    check(Date.now() < end, `timed out: ${what}`);
    await sleep(50);
  }
}
const healthy = () => until(
  () => fetch(`http://${host}/health`, { signal: AbortSignal.timeout(1000) }).then((r) => r.ok, () => false),
  "Centrifugo is healthy again", 30);

const cases = {
  async "offline for 10 seconds: every missed message, in order"() {
    const channel = `quiz:offline.${run}`;
    const before = await Client.open();
    const { position } = await before.subscribe(channel);
    await publish(channel, 1);
    await until(() => before.got.length === 1, "first message");
    await before.close();

    for (let n = 2; n <= 21; n++) { await publish(channel, n); await sleep(500); }

    const after = await Client.open();
    const { missed } = await after.subscribe(channel, { ...position, offset: position.offset + 1 });
    same(missed, Array.from({ length: 20 }, (_, i) => i + 2), "missed messages");
    await publish(channel, 22);
    await until(() => after.got.length === 21, "live message after coming back");
    await after.close();
  },

  async "same idempotency_key twice: received once"() {
    const channel = `quiz:twice.${run}`;
    const client = await Client.open();
    await client.subscribe(channel);
    const key = { idempotency_key: randomUUID() };
    await publish(channel, 1, key);
    await publish(channel, 1, key);
    await publish(channel, 2); // arrives last, so nothing is still on its way
    await until(() => client.got.includes(2), "last message");
    same(client.got, [1, 2], "messages");
    await client.close();
  },

  async "wrong tokens are refused"() {
    const mine = `quiz:mine.${run}`;
    const refused = async (what, token) => {
      const client = await Client.open();
      const reply = await client.send({ subscribe: { channel: mine, ...(token && { token }) } });
      check(reply.error, `${what} was accepted`);
      await client.close();
    };
    const good = await Client.open();
    await good.subscribe(mine);
    await good.close();
    await Promise.all([
      refused("a token for another channel", subToken(`quiz:other.${run}`)),
      refused("a token signed with a wrong key", subToken(mine, "wrong-key")),
      refused("an expired token", jwt({ sub: "an", channel: mine, exp: 1 }, env.CENTRIFUGO_SUB_HMAC_SECRET)),
      refused("no token", undefined),
      Client.open(connectToken("wrong-key")).then((c) => {
        check(c.connected.error, "a connection signed with a wrong key was accepted");
        return c.close();
      }),
    ]);
  },

  async "players cannot publish game events"() {
    const channel = `quiz:cheat.${run}`;
    const client = await Client.open();
    await client.subscribe(channel);
    const reply = await client.send({ publish: { channel, data: { n: 1 } } });
    check(reply.error, "a player published to quiz:");
    await client.close();
  },

  async "chat goes through the gateway, and is refused without one"() {
    const channel = `chat:room.${run}`;
    const client = await Client.open();
    await client.subscribe(channel);
    const refused = await client.send({ publish: { channel, data: { n: 1 } } });
    check(refused.error, "chat was accepted with no gateway running");

    // A stand-in gateway that accepts everything: shows the refusal above came from the missing gateway.
    let calls = 0;
    const gateway = createServer((req, res) => {
      req.resume();
      calls++;
      res.setHeader("Content-Type", "application/json").end('{"result":{}}');
    });
    // Docker Desktop reaches 127.0.0.1; on Linux a container needs the host's other addresses.
    await new Promise((ok, fail) => gateway.once("error", fail)
      .listen(Number(env.GATEWAY_HTTP_PORT), process.platform === "linux" ? "0.0.0.0" : "127.0.0.1", ok));
    try {
      const accepted = await client.send({ publish: { channel, data: { n: 2 } } });
      check(accepted.publish, `chat refused with a gateway running: ${JSON.stringify(accepted.error)}`);
      await until(() => client.got.length > 0, "chat message");
      same(client.got, [2], "chat messages");
      same(calls, 1, "calls to the gateway");
    } finally {
      gateway.close();
      gateway.closeAllConnections();
      await client.close();
    }
  },
};

// Restarts disturb every other case, so this one runs alone, after them.
async function restarts(...services) {
  const channel = `quiz:restart-${services[0]}.${run}`;
  const client = await Client.open();
  const { position } = await client.subscribe(channel);
  for (const n of [1, 2, 3]) await publish(channel, n);
  await until(() => client.got.length === 3, "messages before the restart");
  await client.close();

  await compose("restart", ...services);
  await healthy();
  // Centrifugo answers /health before it has reconnected to Redis.
  let last;
  await until(() => publish(channel, 4).then((r) => (last = r), () => false), "publish works again", 30);
  same(last.offset, 4, "position after the restart");

  // Right after Redis returns, Centrifugo may drop a client with a code below 3500, which means
  // "connect again". The real SDK does so by itself; every other refusal still fails here.
  let back, missed;
  await until(async () => {
    back = await Client.open();
    try {
      ({ missed } = await back.subscribe(channel, { ...position, offset: position.offset + 1 }));
      return true;
    } catch (e) {
      await back.close();
      if (e.code >= 3000 && e.code < 3500) return false;
      throw e;
    }
  }, "subscribe works again", 15);
  same(missed, [2, 3, 4], "messages after the restart");
  await publish(channel, 5);
  await until(() => back.got.length === 4, "live message after the restart");
  await back.close();
}

const only = process.argv[2] ?? ""; // part of a case name, to run just that one
let failed = 0, ran = 0;
async function report(name, body) {
  if (!name.includes(only)) return;
  ran++;
  const start = Date.now();
  try {
    await body();
    console.log(`ok    ${name} (${((Date.now() - start) / 1000).toFixed(1)}s)`);
  } catch (e) {
    failed++;
    console.log(`FAIL  ${name}: ${e.message}`);
  }
}

await healthy();
await Promise.all(Object.entries(cases).map(([name, body]) => report(name, body)));
await report("Centrifugo restarts: history is intact", () => restarts("centrifugo"));
await report("Redis restarts: history is intact", () => restarts("redis-1", "redis-2")); // the channel may live in either one
if (!ran) failed++, console.log(`no case matches "${only}"`);
console.log(failed ? `${failed} realtime checks failed` : "realtime ok");
process.exit(failed ? 1 : 0);
