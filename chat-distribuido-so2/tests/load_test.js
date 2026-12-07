import ws from 'k6/ws';
import { check } from 'k6';
import { Trend, Counter } from 'k6/metrics';

const messageLatency = new Trend('message_latency_ms');
const messagesProcessed = new Counter('messages_processed');

export const options = {
  insecureSkipTLSVerify: true,
  stages: [
    { duration: '10s', target: 50 },
    { duration: '20s', target: 100 },
    { duration: '10s', target: 0 },
  ],
};

export default function () {
  const url = 'wss://localhost:8443/ws?token=token-secreto-so2';
  const res = ws.connect(url, {}, function (socket) {
    socket.on('open', () => {
      socket.setInterval(() => {
        socket.send(JSON.stringify({ sentAt: Date.now(), text: 'Hola mundo' }));
      }, 1000);
    });
    socket.on('message', (data) => {
      const parsed = JSON.parse(data);
      messageLatency.add(Date.now() - parsed.sentAt);
      messagesProcessed.add(1);
    });
    socket.setTimeout(() => socket.close(), 15000);
  });
  check(res, { 'Conexion exitosa (101)': (r) => r && r.status === 101 });
}
