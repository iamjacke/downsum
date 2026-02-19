const API_BASE = "http://localhost:8080";
const IS_EXTENSION = window.location.protocol === "chrome-extension:";
let currentText = "";

async function fetchSubtitle() {
  const input = document.getElementById("videoUrl");
  const url = input.value.trim();
  if (!url) return;

  setLoading(true, "🔄 Fetching subtitles...");

  try {
    const res = await fetch(`${API_BASE}/api/v1/fetch/${encodeURIComponent(url)}`);

    if (!res.ok) {
      const text = await res.text();
      setLoading(false, `❌ Error: ${text}`);
      return;
    }

    input.value = "";
    setLoading(false, "✅ Subtitles loaded");
    loadList();
  } catch (err) {
    setLoading(false, "❌ Network error");
  }
}

function setLoading(state, message = "Loading...") {
  const fetchBtn = document.getElementById("fetchBtn");
  const pasteBtn = document.getElementById("pasteBtn");
  const input = document.getElementById("videoUrl");

  if (state) {
    fetchBtn.disabled = true;
    pasteBtn.disabled = true;
    input.disabled = true;
    fetchBtn.innerText = "⏳";
  } else {
    fetchBtn.disabled = false;
    pasteBtn.disabled = false;
    input.disabled = false;
    fetchBtn.innerText = "Download";
  }

  const status = document.getElementById("status");
  status.innerText = message;
}

async function loadList() {
  const container = document.getElementById("list");
  container.innerHTML = "Loading...";

  try {
    const res = await fetch(`${API_BASE}/api/v1/list`);
    const data = await res.json();
    container.innerHTML = "";

    for (const [videoID, files] of Object.entries(data)) {
      const box = document.createElement("div");
      box.className = "card";

      const titleEl = document.createElement("div");
      titleEl.className = "font-semibold text-sm text-gray-700";

      try {
        const metaRes = await fetch(`${API_BASE}/api/v1/metadata/${videoID}`);
        const meta = await metaRes.json();
        if (meta?.title && meta?.source_url) {
          const link = document.createElement("a");
          link.href = meta.source_url;
          link.target = "_blank";
          link.className = "text-indigo-600 hover:underline";
          link.innerText = meta.title;
          titleEl.appendChild(link);
        } else {
          titleEl.innerText = videoID;
        }
      } catch {
        titleEl.innerText = videoID;
      }

      const group = document.createElement("div");

      if (files.includes("subtitle.txt")) {
        group.appendChild(makeIconButton("📄", () => showModal(videoID, "txt")));
      }

      if (files.includes("subtitle.srt")) {
        group.appendChild(makeIconButton("🎬", () => showModal(videoID, "srt")));
      }

      box.appendChild(titleEl);
      box.appendChild(group);
      container.appendChild(box);
    }
  } catch (err) {
    container.innerHTML = "Failed to load.";
  }
}

function makeIconButton(icon, onClick) {
  const btn = document.createElement("button");
  btn.className = "icon-btn";
  btn.innerText = icon;
  btn.addEventListener("click", onClick);
  return btn;
}

async function showModal(videoID, type) {
  try {
    const res = await fetch(`${API_BASE}/api/v1/view/${videoID}/${type}`);
    currentText = await res.text();
    document.getElementById("modal-content-text").innerText = currentText;
    document.getElementById("modal").classList.remove("hidden");
  } catch (err) {
    alert("Failed to load subtitles");
  }
}

function closeModal() {
  currentText = "";
  document.getElementById("modal").classList.add("hidden");
}

async function copyFromModal() {
  if (!currentText) return;

  try {
    if (!IS_EXTENSION && navigator.clipboard) {
      await navigator.clipboard.writeText(currentText);
    } else {
      throw new Error("fallback");
    }
  } catch {
    const textarea = document.createElement("textarea");
    textarea.value = currentText;
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand("copy");
    document.body.removeChild(textarea);
  }

  closeModal();
}

window.onload = () => {
  loadList();

  const fetchBtn = document.getElementById("fetchBtn");
  if (fetchBtn) fetchBtn.addEventListener("click", fetchSubtitle);

  const copyBtn = document.getElementById("copyBtn");
  if (copyBtn) copyBtn.addEventListener("click", copyFromModal);

  const closeBtn = document.getElementById("closeBtn");
  if (closeBtn) closeBtn.addEventListener("click", closeModal);

  const YT_PATTERN = /https?:\/\/(www\.)?(youtube\.com|youtu\.be)\//i;
  document.getElementById("pasteBtn").addEventListener("click", async () => {
    try {
      const text = await navigator.clipboard.readText();
      if (YT_PATTERN.test(text)) {
        document.getElementById("videoUrl").value = text;
        setLoading(false, "📋 Pasted from clipboard");
      } else {
        setLoading(false, "⚠️ No YouTube link in clipboard");
      }
    } catch (err) {
      setLoading(false, "❌ Clipboard access error");
      console.error(err);
    }
  });  
};

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") closeModal();
});

document.addEventListener("click", (e) => {
  const modal = document.getElementById("modal");
  const box = document.querySelector(".modal-box");
  if (!modal.classList.contains("hidden") && !box.contains(e.target)) {
    closeModal();
  }
});

