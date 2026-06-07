import { check, sleep } from 'k6';
import ws from 'k6/ws';

export const options = {
  stages: [
    { duration: '30s', target: 100 },
    { duration: '1m', target: 500 },
    { duration: '30s', target: 1000 },
    { duration: '1m', target: 2000 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    ws_sessions: ['count>100'],
    ws_sending_rate: ['rate>10'],
  },
};

const BASE_URL = 'ws://localhost:8080/ws';

export default function () {
  const url = BASE_URL;
  const response = ws.connect(url, function (socket) {
    socket.on('open', function () {
      socket.send(JSON.stringify({
        type: 'set_username',
        username: `player_${__VU}`,
      }));
    });

    socket.on('message', function (data) {
      const msg = JSON.parse(data);
      if (msg.type === 'session_init') {
        socket.send(JSON.stringify({ type: 'find_match' }));
      }
      if (msg.type === 'match_start') {
        const myMark = msg.your_mark;
        socket.on('message', function (moveData) {
          const moveMsg = JSON.parse(moveData);
          if (moveMsg.type === 'board_update' && moveMsg.turn === myMark) {
            for (let r = 0; r < 3; r++) {
              for (let c = 0; c < 3; c++) {
                if (moveMsg.board[r][c] === '') {
                  socket.send(JSON.stringify({
                    type: 'move',
                    row: r,
                    col: c,
                  }));
                  return;
                }
              }
            }
          }
        });
      }
    });

    socket.on('error', function (e) {
      console.error('WebSocket error:', e);
    });

    sleep(30);
  });

  check(response, {
    'connected successfully': (r) => r && r.status === 101,
  });
}
