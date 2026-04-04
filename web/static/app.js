const state = {
  roomId: "",
  playerId: "",
  socket: null,
  hand: [],
  opponentId: "",
};

const els = {
  roomId: document.getElementById("roomId"),
  playerName: document.getElementById("playerName"),
  heroId: document.getElementById("heroId"),
  playerId: document.getElementById("playerId"),
  roomStatus: document.getElementById("roomStatus"),
  currentTurn: document.getElementById("currentTurn"),
  phase: document.getElementById("phase"),
  selfState: document.getElementById("selfState"),
  opponentState: document.getElementById("opponentState"),
  handCards: document.getElementById("handCards"),
  logs: document.getElementById("logs"),
};

document.getElementById("createRoomBtn").addEventListener("click", async () => {
  const res = await fetch("/room/create", { method: "POST" });
  const data = await res.json();
  state.roomId = data.room_id;
  els.roomId.value = data.room_id;
});

document.getElementById("joinRoomBtn").addEventListener("click", async () => {
  const roomId = els.roomId.value.trim();
  const name = els.playerName.value.trim();
  const heroId = els.heroId.value.trim();
  const url = `/room/join?room_id=${encodeURIComponent(roomId)}&name=${encodeURIComponent(name)}&hero_id=${encodeURIComponent(heroId)}`;
  const res = await fetch(url, { method: "POST" });
  const data = await res.json();
  if (!res.ok) {
    alert(data.error || "join failed");
    return;
  }
  state.roomId = data.room_id;
  state.playerId = data.player_id;
  els.playerId.textContent = data.player_id;
  els.roomStatus.textContent = data.status;
});

document.getElementById("connectWsBtn").addEventListener("click", () => {
  if (!state.roomId || !state.playerId) {
    alert("请先创建/加入房间");
    return;
  }
  if (state.socket) {
    state.socket.close();
  }
  const protocol = location.protocol === "https:" ? "wss:" : "ws:";
  const ws = new WebSocket(`${protocol}//${location.host}/ws?room_id=${encodeURIComponent(state.roomId)}&player_id=${encodeURIComponent(state.playerId)}`);
  ws.onmessage = (event) => {
    const msg = JSON.parse(event.data);
    if (msg.type === "state") {
      renderState(msg.data);
    }
    if (msg.type === "error") {
      alert(msg.data.message);
    }
  };
  state.socket = ws;
});

document.getElementById("endPlayBtn").addEventListener("click", () => {
  sendAction({ action: "end_play" });
});

function renderState(payload) {
  state.hand = payload.hand || [];
  state.opponentId = payload.opponent?.id || "";
  state.phase = payload.phase || "";
  els.roomStatus.textContent = payload.room_status;
  els.currentTurn.textContent = payload.current_turn || "-";
  els.phase.textContent = payload.phase || "-";
  els.selfState.textContent = JSON.stringify(payload.self, null, 2);
  els.opponentState.textContent = JSON.stringify(payload.opponent || {}, null, 2);
  renderHand();
  renderLogs(payload.logs || []);

  if (payload.winner_id) {
    alert(payload.winner_id === state.playerId ? "你赢了" : "你输了");
  }
}

function renderHand() {
  els.handCards.innerHTML = "";
  state.hand.forEach((card) => {
    const div = document.createElement("div");
    div.className = "card";
    div.innerHTML = `
      <strong>${card.name}</strong>
      <div>${card.suit} ${card.rank}</div>
      <button>打出</button>
    `;
    div.querySelector("button").addEventListener("click", () => {
      sendAction({
        action: state.phase === "discard" ? "discard_card" : "play_card",
        card_id: card.id,
        target_id: state.opponentId,
      });
    });
    els.handCards.appendChild(div);
  });
}

function renderLogs(logs) {
  els.logs.innerHTML = "";
  logs.slice().reverse().forEach((item) => {
    const li = document.createElement("li");
    li.textContent = item;
    els.logs.appendChild(li);
  });
}

function sendAction(payload) {
  if (!state.socket || state.socket.readyState !== WebSocket.OPEN) {
    alert("WebSocket 未连接");
    return;
  }
  payload.action = payload.action || "play_card";
  payload.target_id = payload.target_id || state.opponentId;
  state.socket.send(JSON.stringify(payload));
}
