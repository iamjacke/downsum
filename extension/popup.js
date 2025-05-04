const IS_EXTENSION = window.location.protocol === "chrome-extension:";
let currentText = "";

async function fetchSubtitle() {
  const url = document.getElementById("videoUrl").value.trim();
  if (!url) return;
  await fetch(`/api/v1/fetch/${encodeURIComponent(url)}`);
  document.getElementById("videoUrl").value = "";
  loadList();
}

async function loadList() {
  const container = document.getElementById("list");
  container.innerHTML = "Загрузка...";

  try {
    const res = await fetch("/api/v1/list");
    const data = await res.json();
    container.innerHTML = "";

    for (const [videoID, files] of Object.entries(data)) {
      const box = document.createElement("div");
      box.className = "card";

      const titleEl = document.createElement("div");
      titleEl.className = "font-semibold text-sm text-gray-700";

      try {
        const metaRes = await fetch(`/api/v1/metadata/${videoID}`);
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
    container.innerHTML = "Ошибка загрузки.";
  }
}

function makeIconButton(icon, onClick) {
  const btn = document.createElement("button");
  btn.className = "icon-btn";
  btn.innerText = icon;
  btn.onclick = onClick;
  return btn;
}

async function showModal(videoID, type) {
  try {
    const res = await fetch(`/api/v1/view/${videoID}/${type}`);
    currentText = await res.text();
    document.getElementById("modal-content-text").innerText = currentText;
    document.getElementById("modal").classList.remove("hidden");
  } catch (err) {
    alert("Ошибка загрузки субтитров");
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

// Safe event binding for extensions
window.onload = () => {
  loadList();

  const fetchBtn = document.getElementById("fetchBtn");
  if (fetchBtn) fetchBtn.addEventListener("click", fetchSubtitle);

  const copyBtn = document.getElementById("copyBtn");
  if (copyBtn) copyBtn.addEventListener("click", copyFromModal);

  const closeBtn = document.getElementById("closeBtn");
  if (closeBtn) closeBtn.addEventListener("click", closeModal);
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

