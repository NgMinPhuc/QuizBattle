const [token, channel, subToken] = process.argv.slice(2);
const ws = new WebSocket("ws://localhost:8000/connection/websocket");
const send = (o) => ws.send(JSON.stringify(o));

ws.onopen = () => send({ id: 1, connect: { token } });
ws.onmessage = (e) => {
  for (const line of e.data.split("\n").filter(Boolean)) {
    const m = JSON.parse(line);
    if (Object.keys(m).length === 0) { send({}); continue; } // ping -> pong
    console.log(line);
    if (m.id === 1 && m.connect) send({ id: 2, subscribe: { channel, token: subToken } });
  }
};
ws.onclose = (e) => console.log("đóng:", e.code, e.reason);
