// Proves that the deploy file (compose.yaml) survives losing one Centrifugo, both primary Redis, the standby Redis or the game Redis.
// Run it with `make failover-check`. It uses its own project, ports, volumes and fake keys.
import { execFileSync } from "node:child_process";
import { createHmac } from "node:crypto";
import { readFileSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";

process.chdir(new URL("../..", import.meta.url).pathname);
const env = Object.fromEntries(readFileSync("infra/test.env", "utf8").split("\n")
  .filter((l) => /^\w+=/.test(l)).map((l) => [l.slice(0, l.indexOf("=")), l.slice(l.indexOf("=") + 1)]));
const players = "127.0.0.1:28080"; // through Traefik, like a browser
const apis = ["127.0.0.1:28001", "127.0.0.1:28002"]; // one per Centrifugo, like the gateway
const core = ["traefik", "centrifugo-1", "centrifugo-2", "redis-1", "redis-2", "redis-standby", "redis-game", "sentinel-1", "sentinel-2", "sentinel-3"];

// The server API is never open in the deploy file, so only this check opens it
const ports = JSON.stringify({ services: Object.fromEntries(apis.map((a, i) => [`centrifugo-${i + 1}`, { ports: [`${a}:8000`] }])) });
const compose = (...args) => execFileSync("docker", ["compose", "-p", "quizbattle-failover", "--env-file", "infra/test.env",
  "-f", "compose.yaml", "-f", "compose-draft.yml", "-f", "-", ...args],
{ encoding: "utf8", input: ports, stdio: ["pipe", "pipe", "pipe"], env: { ...process.env, APP_URL: "http://localhost", HTTP_PORT: "28080" } }).trim();
const sentinels = ["sentinel-1", "sentinel-2", "sentinel-3"];
const askSentinel = (node, ...args) => compose("exec", "-T", node, "redis-cli", "-p", "26379", "sentinel", ...args);
const sentinel = (...args) => askSentinel(sentinels[0], ...args);
const pairs = ["quizbattle", "quizbattle-2"]; // Sentinel's name for each primary and the standby process that copies it
const primary = (pair) => sentinel("get-master-addr-by-name", pair).split("\n").join(":"); // "redis-standby:6380"
const cli = (node, ...args) => compose("exec", "-T", node.split(":")[0], "redis-cli", "-p", node.split(":")[1], ...args);
const role = (node) => cli(node, "info", "replication").match(/role:(\w+)/)[1];

async function until(seconds, what, check) {
  const end = Date.now() + seconds * 1000;
  while (Date.now() < end) {
    if (await Promise.resolve().then(check).catch(() => false)) return;
    await sleep(300);
  }
  throw new Error(`timed out: ${what}`);
}
const sentinelsReady = () => until(60, "Sentinels see each other and both standby processes", () => pairs.every((pair) =>
  sentinels.every((node) => askSentinel(node, "ckquorum", pair).startsWith("OK 3")) && /flags\nslave\n/.test(sentinel("replicas", pair))));

function jwt(claims, key) {
  const part = (o) => Buffer.from(JSON.stringify(o)).toString("base64url");
  const body = `${part({ alg: "HS256", typ: "JWT" })}.${part({ exp: Math.floor(Date.now() / 1000) + 600, ...claims })}`;
  return `${body}.${createHmac("sha256", key).update(body).digest("base64url")}`;
}

// Reconnects and asks for missed messages like the real SDK does
function player(sub, channel) {
  const p = { channel, got: [], connected: false, stop: false };
  let position = null;
  p.done = (async () => {
    while (!p.stop) {
      const ws = new WebSocket(`ws://${players}/connection/websocket`);
      const timer = setInterval(() => p.stop && ws.close(), 100);
      await new Promise((closed) => {
        ws.onerror = ws.onclose = closed;
        ws.onopen = () => ws.send(JSON.stringify({ id: 1, connect: { token: jwt({ sub }, env.CENTRIFUGO_HMAC_SECRET) } }));
        ws.onmessage = ({ data }) => {
          for (const m of data.split("\n").filter(Boolean).map((l) => JSON.parse(l))) {
            if (m.error || m.push?.unsubscribe) { ws.close(); continue; }
            if (m.id === 1) {
              ws.send(JSON.stringify({ id: 2, subscribe: { channel, token: jwt({ sub, channel }, env.CENTRIFUGO_SUB_HMAC_SECRET), ...(position && { recover: true, ...position }) } }));
            } else if (m.id === 2) {
              p.connected = true;
              for (const pub of m.subscribe.publications ?? []) p.got.push(pub.data.n);
              position = { epoch: m.subscribe.epoch, offset: m.subscribe.offset ?? 0 };
            } else if (m.push?.pub) {
              p.got.push(m.push.pub.data.n);
              position.offset = m.push.pub.offset;
            } else if (!m.id && !m.push) ws.send("{}");
          }
        };
      });
      clearInterval(timer);
      p.connected = false;
      await sleep(200);
    }
  })();
  return p;
}

let n = 0;
// Same rule as the gateway: one Centrifugo per message, the other one only when the first fails
async function publish(channel) {
  const id = ++n;
  for (const api of apis) {
    const ok = await fetch(`http://${api}/api/publish`, {
      method: "POST", signal: AbortSignal.timeout(1000),
      headers: { "X-API-Key": env.CENTRIFUGO_API_KEY, "Content-Type": "application/json" },
      body: JSON.stringify({ channel, data: { n: id }, idempotency_key: `${channel}-${id}` }),
    }).then((r) => r.json()).then((b) => Boolean(b.result), () => false);
    if (ok) return id;
  }
  return 0;
}
const connections = async (api) => (await (await fetch(`http://${api}/metrics`)).text()).split("\n")
  .filter((l) => l.startsWith("centrifugo_client_connections_inflight{")).reduce((sum, l) => sum + Number(l.split(" ").at(-1)), 0);
const everyoneHas = (all, id) => all.every((p) => p.got.includes(id));
const delivered = (all, channel, seconds, what) => until(seconds, what, async () => {
  const id = await publish(channel);
  await sleep(200);
  return id && everyoneHas(all, id);
});

// Centrifugo picks the primary from the channel name, so try names until each one holds one channel
async function channelPerPair() {
  const found = {};
  for (let i = 0; i < 40 && Object.keys(found).length < 2; i++) {
    const channel = `quiz:failover.${Date.now()}.${i}`;
    if (!await publish(channel)) throw new Error("cannot publish");
    const holders = pairs.filter((pair) => cli(primary(pair), "--scan", "--pattern", `*${channel}*`));
    if (holders.length !== 1) throw new Error(`${channel} is in ${holders.length} primary Redis, expected 1`);
    found[holders[0]] ??= channel;
  }
  if (Object.keys(found).length < 2) throw new Error("every channel went to the same primary Redis");
  return pairs.map((pair) => found[pair]);
}

let all = [];
const began = Date.now();
const ok = (text) => console.log(`ok    ${text} [${Math.round((Date.now() - began) / 1000)}s]`);
try {
  compose("up", "-d", "--wait", ...core);
  await sentinelsReady();
  const channels = await channelPerPair();
  ok("Kênh được chia vào cả hai Redis chính, mỗi kênh chỉ nằm ở một con");
  all = channels.flatMap((channel, c) => Array.from({ length: 6 }, (_, i) => player(`player-${c}-${i}`, channel)));
  const rooms = channels.map((channel) => all.filter((p) => p.channel === channel));
  for (const [i, channel] of channels.entries()) await delivered(rooms[i], channel, 20, "first message reaches everyone");
  const counts = await Promise.all(apis.map(connections));
  if (counts.includes(0)) throw new Error(`players per Centrifugo: ${counts}, expected both to have some`);
  ok("12 người chơi ở hai phòng chia vào hai Centrifugo, gửi vào một bản thì cả hai bên đều nhận");

  const sent = channels.map(() => []);
  let running = true;
  const sending = channels.map(async (channel, i) => { while (running) { sent[i].push(await publish(channel)); await sleep(50); } });
  await sleep(500);
  compose("kill", "centrifugo-1");
  await sleep(4000);
  running = false;
  await Promise.all(sending);
  await until(20, "everyone reconnects to the other Centrifugo", () =>
    rooms.every((room, i) => everyoneHas(room, sent[i].at(-1))) && all.every((p) => p.connected));
  if (sent.flat().includes(0)) throw new Error("a message was refused by both Centrifugo");
  for (const [i, room] of rooms.entries()) for (const p of room) {
    const mine = p.got.filter((id) => id >= sent[i][0]);
    if (mine.join() !== sent[i].join()) throw new Error(`a player got ${mine.length} of ${sent[i].length} messages, or out of order`);
  }
  ok(`Tắt Centrifugo 1 khi đang gửi: cả 12 người nhận đủ ${sent[0].length} và ${sent[1].length} tin, đúng thứ tự, không trùng`);
  compose("up", "-d", "--wait", "centrifugo-1");

  const bothRooms = (seconds, what) => Promise.all(channels.map((channel, i) => delivered(rooms[i], channel, seconds, what)));
  const seconds = (ms) => (ms / 1000).toFixed(1).replace(".", ",");
  const originals = pairs.map(primary);
  // Both primaries die one after the other and stay dead, so the standby must carry everything
  const promoted = [];
  for (const [i, pair] of pairs.entries()) {
    const other = 1 - i, before = originals[i], start = Date.now();
    compose("kill", before.split(":")[0]);
    // The other primary must not notice: measure its worst gap until this one is back
    let watching = true, worst = 0;
    const neighbour = (async () => { while (watching) { const t = Date.now(); await delivered(rooms[other], channels[other], 45, "messages in the other room"); worst = Math.max(worst, Date.now() - t); } })();
    neighbour.catch(() => {});
    try { await delivered(rooms[i], channels[i], 45, "messages after the primary Redis died"); } finally { watching = false; }
    const pause = Date.now() - start;
    await neighbour;
    promoted[i] = primary(pair);
    if (promoted[i] === before) throw new Error("Sentinel still points at the dead Redis");
    ok(`Tắt ${before}: ${promoted[i]} lên thay, tin tới lại sau ${seconds(pause)} giây; phòng kia chờ lâu nhất ${seconds(worst)} giây`);
  }
  compose("start", ...originals.map((node) => node.split(":")[0]));
  await until(60, "both old primaries become replicas", () => originals.every((node) => role(node) === "slave") && promoted.every((node) => role(node) === "master"));
  await sentinelsReady();
  ok("Hai Redis cũ bật lại, đều thành Redis phụ");

  // One container now holds both primaries: the worst single failure
  const start = Date.now(), holders = [...new Set(promoted.map((node) => node.split(":")[0]))];
  compose("kill", ...holders);
  await bothRooms(60, "messages after the standby died while it was primary");
  if (pairs.some((pair, i) => primary(pair) === promoted[i])) throw new Error("Sentinel still points at the dead standby");
  ok(`Tắt ${holders.join(", ")} lúc nó đang làm chính cho cả hai: hai con kia lên thay, tin tới lại sau ${seconds(Date.now() - start)} giây`);
  compose("start", ...holders);
  await until(60, "the standby copies both primaries again", () => promoted.every((node) => role(node) === "slave"));
  await sentinelsReady();

  // The game's Redis has no replica: realtime must not notice, and its data must come back from disk
  const saved = `${Date.now()}`, game = "redis-game:6379";
  cli(game, "set", "failover-check", saved);
  cli(game, "waitaof", "1", "0", "3000");
  compose("kill", "redis-game");
  await bothRooms(5, "messages while the game's Redis is down");
  compose("up", "-d", "--wait", "redis-game");
  if (cli(game, "get", "failover-check") !== saved) throw new Error("the game's Redis lost data");
  ok("Tắt Redis của game: realtime vẫn gửi nhận, bật lại thì dữ liệu còn nguyên");

  // The system must remember which Redis is the primary, or it would start from the older data.
  // Message history is dropped on purpose (detect_lost_writes), so check a plain key like a chat permission.
  const primaries = pairs.map(primary);
  for (const node of primaries) {
    cli(node, "set", "failover-check", saved);
    cli(node, "waitaof", "1", "1", "3000");
  }
  compose("down");
  compose("up", "-d", "--wait", ...core);
  for (const [i, node] of primaries.entries()) if (primary(pairs[i]) !== node || role(node) !== "master") throw new Error("the Redis roles changed after a full restart");
  for (const node of [...primaries, game]) if (cli(node, "get", "failover-check") !== saved) throw new Error(`${node} lost data after a full restart`);
  await bothRooms(30, "messages after a full restart");
  await sentinelsReady(); // containers may get new IPs, and a Sentinel must not count an old one twice
  ok("Tắt hết rồi bật lại: nhớ đúng Redis chính, dữ liệu còn nguyên, tin lại tới đủ người");
} catch (e) {
  console.log(`FAIL  ${e.message}\n${e.stderr ?? ""}`);
  process.exitCode = 1;
}
for (const p of all) p.stop = true;
await Promise.all(all.map((p) => p.done));
compose("down"); // ten containers are heavy for a laptop; the volumes stay
