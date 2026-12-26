// ==UserScript==
// @name         YouTube → Rekordbox
// @namespace    local.yt-rekordbox
// @version      1.0.0
// @description  One-click download of the current YouTube track into your Rekordbox folder.
// @match        https://www.youtube.com/*
// @match        https://music.youtube.com/*
// @grant        GM_xmlhttpRequest
// @connect      127.0.0.1
// @run-at       document-idle
// @noframes
// ==/UserScript==

(() => {
  "use strict";

  const SERVER = "http://127.0.0.1:8765";

  const BUTTON_ID = "yt-rekordbox-btn";
  const INLINE_ANCHOR = "ytd-watch-metadata #top-level-buttons-computed";

  const ICONS = {
    download: "M5 20h14v-2H5v2zM19 9h-4V3H9v6H5l7 7 7-7z",
    check: "M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z",
    error:
      "M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z",
  };

  // Per-video state, kept across YouTube's in-page navigation.
  // { state: "idle" | "busy" | "done" | "exists" | "error", detail?: string }
  const videos = new Map();

  function currentVideoId() {
    if (location.pathname === "/watch") {
      return new URLSearchParams(location.search).get("v");
    }
    const shorts = location.pathname.match(/^\/shorts\/([\w-]{11})/);
    return shorts ? shorts[1] : null;
  }

  function api(method, path, body) {
    return new Promise((resolve, reject) => {
      GM_xmlhttpRequest({
        method,
        url: SERVER + path,
        headers: { "Content-Type": "application/json", "X-Requested-By": "yt-rekordbox" },
        data: body ? JSON.stringify(body) : undefined,
        timeout: 11 * 60 * 1000,
        onload: (res) => {
          try {
            resolve(JSON.parse(res.responseText));
          } catch {
            reject(new Error(`Unexpected response (${res.status})`));
          }
        },
        onerror: () => reject(new Error("Local server is not running")),
        ontimeout: () => reject(new Error("Timed out")),
      });
    });
  }

  function icon(name) {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", ICONS[name]);
    svg.appendChild(path);
    return svg;
  }

  function render(btn) {
    const { state, detail } = videos.get(btn.dataset.videoId) || { state: "idle" };
    btn.classList.remove("busy", "done", "exists", "error");
    if (state !== "idle") btn.classList.add(state);
    btn.replaceChildren();

    switch (state) {
      case "busy": {
        const spinner = document.createElement("span");
        spinner.className = "yt-rekordbox-spinner";
        btn.appendChild(spinner);
        btn.title = "Downloading…";
        break;
      }
      case "done":
        btn.appendChild(icon("check"));
        btn.title = `Saved: ${detail}`;
        break;
      case "exists":
        btn.appendChild(icon("check"));
        btn.title = "Already in your Rekordbox folder";
        break;
      case "error":
        btn.appendChild(icon("error"));
        btn.title = `Failed: ${detail}\nClick to retry`;
        break;
      default:
        btn.appendChild(icon("download"));
        btn.title = "Download to Rekordbox folder";
    }
  }

  function setState(id, state, detail) {
    videos.set(id, { state, detail });
    const btn = document.getElementById(BUTTON_ID);
    if (btn && btn.dataset.videoId === id) render(btn);
  }

  async function download(id) {
    const current = videos.get(id)?.state;
    if (current === "busy" || current === "done" || current === "exists") return;

    setState(id, "busy");
    try {
      const res = await api("POST", "/download", { id });
      if (res.status === "done") setState(id, "done", res.file);
      else if (res.status === "exists") setState(id, "exists");
      else if (res.status === "busy") setState(id, "busy");
      else setState(id, "error", res.message || "Unknown error");
    } catch (err) {
      setState(id, "error", err.message);
    }
  }

  async function checkStatus(id) {
    try {
      const res = await api("GET", `/status?id=${id}`);
      if (res.downloaded && !videos.has(id)) setState(id, "exists");
    } catch (err) {
      if (!videos.has(id)) setState(id, "error", err.message);
    }
  }

  function createButton() {
    const btn = document.createElement("button");
    btn.id = BUTTON_ID;
    btn.type = "button";
    btn.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();
      download(btn.dataset.videoId);
    });
    return btn;
  }

  // YouTube re-renders its toolbar freely, so keep (re)attaching the button.
  function ensureButton() {
    const id = currentVideoId();
    let btn = document.getElementById(BUTTON_ID);
    if (!id) {
      btn?.remove();
      return;
    }
    btn ??= createButton();

    const anchor = location.hostname === "www.youtube.com" ? document.querySelector(INLINE_ANCHOR) : null;
    const parent = anchor || document.body;
    if (btn.parentElement !== parent) parent.appendChild(btn);
    btn.classList.toggle("floating", !anchor);

    if (btn.dataset.videoId !== id) {
      btn.dataset.videoId = id;
      render(btn);
      if (!videos.has(id)) checkStatus(id);
    }
  }

  const style = document.createElement("style");
  style.textContent = `
    #${BUTTON_ID} {
      display: inline-flex; align-items: center; justify-content: center; flex: none;
      width: 36px; height: 36px; margin-left: 8px; padding: 0;
      border: none; border-radius: 50%; cursor: pointer;
      background: var(--yt-spec-badge-chip-background, rgba(255, 255, 255, 0.1));
      color: var(--yt-spec-text-primary, #f1f1f1);
    }
    #${BUTTON_ID}:hover { background: var(--yt-spec-button-chip-background-hover, rgba(255, 255, 255, 0.2)); }
    #${BUTTON_ID} svg { width: 22px; height: 22px; fill: currentColor; }
    #${BUTTON_ID}.done, #${BUTTON_ID}.exists { color: #2ba640; cursor: default; }
    #${BUTTON_ID}.error { color: #ff4e45; }
    #${BUTTON_ID}.busy { cursor: progress; }
    #${BUTTON_ID}.floating {
      position: fixed; left: 20px; bottom: 20px; z-index: 9999; margin: 0;
      width: 44px; height: 44px; background: #212121; color: #f1f1f1;
      box-shadow: 0 2px 8px rgba(0, 0, 0, 0.4);
    }
    .yt-rekordbox-spinner {
      width: 16px; height: 16px; border-radius: 50%;
      border: 2px solid currentColor; border-right-color: transparent;
      animation: yt-rekordbox-spin 0.8s linear infinite;
    }
    @keyframes yt-rekordbox-spin { to { transform: rotate(360deg); } }
  `;
  document.head.appendChild(style);

  document.addEventListener("yt-navigate-finish", ensureButton);
  setInterval(ensureButton, 1000);
  ensureButton();
})();
