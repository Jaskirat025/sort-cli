// S.O.R.T. Studio — Native Desktop Application Controller
// Bridges directly to in-memory Go Win32 bindings (zero HTTP/browser needed on Windows)
// with transparent fallback for headless unit tests and non-Windows systems.
(() => {
  "use strict";

  const hasNative = () => typeof window.nativeBootstrap === "function";

  const TEXT = {
    it: {
      navGroup: "STRUMENTI",
      navWelcome: "Guida & Avvio Rapido",
      navOrganize: "Organizza Cartella",
      navDuplicates: "Duplicati SHA-256",
      navSearch: "Ricerca Veloce",
      navHistory: "Cronologia & Undo",
      quickDirsLabel: "CARTELLE DEL PC",
      pickFolderBtn: "Scegli Cartella...",
      openOSBtn: "Esplora File",
      quickUndoBtn: "Annulla Ultima (Undo)",
      welcomeBadge: "APPLICAZIONE DESKTOP NATIVA • 100% OFFLINE",
      welcomeTitle: "Metti ordine nelle cartelle caotiche in totale sicurezza.",
      welcomeSub:
        "S.O.R.T. Studio protegge in automatico i tuoi progetti di codice (.git, Node, Python, Go), ti mostra sempre l'anteprima prima di muovere i file e annulla tutto in 1 clic.",
      tryDemoBtn: "Prova Ora su Cartella Demo Sicura (1 Clic)",
      welcomePickBtn: "Scegli una Tua Cartella...",
      g1Title: "Seleziona Cartella",
      g1Desc: "Usa il selettore nativo di Windows ('Scegli Cartella...') o clicca su Downloads / Desktop nella barra sinistra.",
      g2Title: "Controlla lo Scudo Verde",
      g2Desc: "I progetti con .git, package.json, go.mod o .venv vengono bloccati con lo scudo verde: 0 file toccati.",
      g3Title: "Scegli Cosa Spostare",
      g3Desc: "Vedi il grafico delle categorie e togli la spunta dai singoli file che preferisci lasciare dove sono.",
      g4Title: "Applica o Ripristina",
      g4Desc: "Clicca 'Ordina File Selezionati'. Con 'Annulla Ultima (Undo)' in alto riporti tutto com'era in 1 clic.",
      statMoves: "File pronti da riordinare",
      statProtected: "Progetti codice protetti",
      statProtectedSub: "0 file interni toccati",
      statDups: "Copie duplicate trovate",
      statSpeed: "Velocità analisi",
      statMode: "Anteprima Controllata",
      recursiveToggle: "Includi anche file nelle sottocartelle normali (spento = lascia intatte le tue sottocartelle personali)",
      catChartTitle: "ANTEPRIMA GRAFICA PER CATEGORIA",
      selectAll: "Seleziona tutti",
      filterList: "Filtra per nome file o categoria...",
      thFile: "File Attuale",
      thCat: "Categoria",
      thDest: "Destinazione Prevista",
      thSize: "Dimensione",
      dupStep1: "Scarta subito i file di dimensione unica (0 letture disco)",
      dupStep2: "Verifica crittografica SHA-256 solo sulle collisioni",
      dupStep3: "1 originale sempre intatto; copie in _SORT_Duplicates",
      dupSafeInfo: "Nessun file viene eliminato per sempre: le copie selezionate vanno in _SORT_Duplicates/ con Undo completo.",
      quarantineBtn: "Isola Duplicati Selezionati",
      searchHint: "Digita una parola da cercare nei nomi file o dentro il testo/codice...",
      searchBtn: "Cerca",
      histInfo: "Ogni riordino salva un registro JSON locale in .sort_history/: clicca Ripristina per rimettere i file dov'erano.",
      themeLight: "Tema Chiaro",
      themeDark: "Tema Scuro",
      emptyClean: "Questa cartella è già in perfetto ordine per il profilo selezionato (0 spostamenti necessari).",
      rootProtected: "Questa cartella è essa stessa un progetto di codice (.git / dev): S.O.R.T. la protegge lasciando intatti tutti i file.",
      noDups: "Nessun file duplicato identico rilevato in questa cartella.",
      noHistory: "Nessuna operazione registrata in .sort_history/ per questa cartella.",
      dockSelected: (n, size) => `${n} file selezionati (${size})`,
      applyBtn: (n) => (n > 0 ? `Ordina ${n} File Selezionati` : "Nessun File Selezionato"),
      presets: {
        "downloads-clean": ["Ordina Tutto Pulito", "Smista Documenti, Immagini, Archivi, Installer, Codice e Media in sottocartelle ordinate."],
        "dev-safe": ["Modalità Sviluppatore", "Lascia fermi .env, configurazioni e file sorgente; riordina solo documenti, media e archivi."],
        "dedup-only": ["Solo Duplicati", "Non sposta i file unici; isola solo le copie identiche SHA-256 in _SORT_Duplicates/."],
      },
    },
    en: {
      navGroup: "WORKSPACE",
      navWelcome: "Quick Start & Guide",
      navOrganize: "Organize Folder",
      navDuplicates: "SHA-256 Duplicates",
      navSearch: "Instant Search",
      navHistory: "History & Undo",
      quickDirsLabel: "QUICK FOLDERS",
      pickFolderBtn: "Choose Folder...",
      openOSBtn: "Open Explorer",
      quickUndoBtn: "Undo Last Run",
      welcomeBadge: "NATIVE DESKTOP APP • 100% OFFLINE",
      welcomeTitle: "Clean chaotic folders safely without breaking code.",
      welcomeSub:
        "S.O.R.T. Studio automatically shields developer projects (.git, Node, Python, Go), previews every move first, and reverses any run in one click.",
      tryDemoBtn: "Try Safe Demo Sandbox Folder (1 Click)",
      welcomePickBtn: "Choose Your Own Folder...",
      g1Title: "Pick a Folder",
      g1Desc: "Open the native Windows Folder Picker ('Choose Folder...') or select Downloads / Desktop on the left.",
      g2Title: "Verify the Green Shield",
      g2Desc: "Projects containing .git, package.json, go.mod, or .venv lock with a green shield: 0 files touched.",
      g3Title: "Review & Check Files",
      g3Desc: "Inspect the category chart and uncheck any individual file you prefer to keep in place.",
      g4Title: "Apply or Undo Anytime",
      g4Desc: "Click 'Organize Selected Files'. 'Undo Last Run' in the top bar restores every file in one click.",
      statMoves: "Files ready to organize",
      statProtected: "Protected code projects",
      statProtectedSub: "0 internal files touched",
      statDups: "Duplicate copies found",
      statSpeed: "Scan latency",
      statMode: "Safe Preview",
      recursiveToggle: "Also include files inside normal subfolders (off = keeps your personal subfolders intact)",
      catChartTitle: "VISUAL CATEGORY PREVIEW",
      selectAll: "Select all",
      filterList: "Filter by filename or category...",
      thFile: "Current File",
      thCat: "Category",
      thDest: "Planned Destination",
      thSize: "Size",
      dupStep1: "Skips unique file sizes instantly (0 disk reads)",
      dupStep2: "Full SHA-256 verification strictly on size collisions",
      dupStep3: "1 original always kept; copies moved to _SORT_Duplicates",
      dupSafeInfo: "Zero permanent deletion: selected copies move safely to _SORT_Duplicates/ with full Undo.",
      quarantineBtn: "Quarantine Selected Duplicates",
      searchHint: "Search filenames or text inside notes, documents, and code...",
      searchBtn: "Search",
      histInfo: "Every applied batch writes a local .sort_history/ JSON journal reversible in one click.",
      themeLight: "Light Theme",
      themeDark: "Dark Theme",
      emptyClean: "This folder is already clean under the selected preset (0 moves needed).",
      rootProtected: "This folder itself is a developer repository: Project-Aware Guard keeps 100% of files untouched.",
      noDups: "Zero byte-identical duplicate files found.",
      noHistory: "No undo sessions recorded yet for this folder.",
      dockSelected: (n, size) => `${n} files selected (${size})`,
      applyBtn: (n) => (n > 0 ? `Organize ${n} Selected Files` : "No Files Selected"),
      presets: {
        "downloads-clean": ["Downloads Clean", "Sorts loose files into Documents, Images, Archives, Installers, Code, Media, and Other."],
        "dev-safe": ["Developer Safe", "Keeps dotfiles, configs, and source scripts untouched; organizes non-code clutter."],
        "dedup-only": ["Deduplicate Only", "Leaves unique files untouched and isolates exact SHA-256 copies into _SORT_Duplicates/."],
      },
    },
  };

  const CAT_PALETTE = {
    Documents: "#3B82F6",
    Images: "#8B5CF6",
    Archives: "#F59E0B",
    Installers: "#EC4899",
    Code: "#10B981",
    Media: "#06B6D4",
    Other: "#64748B",
    _SORT_Duplicates: "#D97706",
  };

  const state = {
    lang: "it",
    theme: "dark",
    activeView: "welcome",
    csrfToken: "",
    currentPath: "",
    preset: "downloads-clean",
    recursive: false,
    quickFolders: [],
    presets: [],
    plan: null,
    catBytes: {},
    dedup: null,
    protectedAll: [],
    sessions: [],
    selectedMoves: new Set(),
    selectedDups: new Set(),
    filterText: "",
  };

  // Bridge layer (Native in-memory Go RPC on Windows, HTTP fallback elsewhere)
  const bridge = {
    async bootstrap() {
      if (hasNative()) return await window.nativeBootstrap();
      const r = await fetch("/api/bootstrap");
      return await r.json();
    },
    async pickFolder(cur) {
      if (hasNative()) return await window.nativePickFolder(cur || "");
      const typed = window.prompt("Inserisci il percorso della cartella:", cur || "");
      return typed || "";
    },
    async createDemo() {
      if (hasNative()) return await window.nativeCreateDemo();
      const r = await fetch("/api/create-demo", {
        method: "POST",
        headers: { "X-Sort-Token": state.csrfToken },
      });
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d.path;
    },
    async scanPlan(path, preset, recursive) {
      if (hasNative()) return await window.nativeScanPlan(path, preset, recursive);
      const r = await fetch(
        `/api/plan?path=${encodeURIComponent(path)}&preset=${encodeURIComponent(preset)}&recursive=${recursive}`
      );
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d;
    },
    async apply(path, preset, recursive, selected) {
      if (hasNative()) return await window.nativeApply(path, preset, recursive, selected);
      const r = await fetch("/api/apply", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sort-Token": state.csrfToken },
        body: JSON.stringify({ path, preset, recursive, selected_sources: selected }),
      });
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d;
    },
    async dedupApply(path, selected) {
      if (hasNative()) return await window.nativeDedupApply(path, selected);
      const r = await fetch("/api/dedup-apply", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sort-Token": state.csrfToken },
        body: JSON.stringify({ path, selected_sources: selected }),
      });
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d;
    },
    async search(path, query, ext) {
      if (hasNative()) return await window.nativeSearch(path, query, ext);
      const r = await fetch("/api/search", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sort-Token": state.csrfToken },
        body: JSON.stringify({ path, query, ext }),
      });
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d;
    },
    async undo(path, sessionID) {
      if (hasNative()) return await window.nativeUndo(path, sessionID);
      const r = await fetch("/api/undo", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sort-Token": state.csrfToken },
        body: JSON.stringify({ path, session_id: sessionID }),
      });
      const d = await r.json();
      if (!r.ok) throw new Error(d.error);
      return d;
    },
    async reveal(path) {
      if (hasNative()) return await window.nativeReveal(path);
      await fetch("/api/open", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sort-Token": state.csrfToken },
        body: JSON.stringify({ path }),
      });
    },
  };

  function t(k) {
    return TEXT[state.lang][k] || k;
  }

  function esc(s) {
    return String(s || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fmtBytes(b) {
    if (!b || b <= 0) return "0 B";
    const u = ["B", "KB", "MB", "GB", "TB"];
    let i = 0;
    let v = b;
    while (v >= 1024 && i < u.length - 1) {
      v /= 1024;
      i++;
    }
    return `${i === 0 ? v : v.toFixed(2)} ${u[i]}`;
  }

  let toastTimer = null;
  function notify(msg) {
    const el = document.getElementById("toast");
    el.textContent = msg;
    el.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      el.hidden = true;
    }, 3800);
  }

  function switchView(viewName) {
    state.activeView = viewName;
    document.querySelectorAll(".nav-item").forEach((btn) => {
      btn.classList.toggle("is-active", btn.getAttribute("data-view") === viewName);
    });
    ["welcome", "organize", "duplicates", "search", "history"].forEach((id) => {
      document.getElementById(`pane-${id}`).hidden = id !== viewName;
    });
    document.getElementById("organize-dock").hidden = viewName !== "organize";
  }

  function syncThemeAndLang() {
    document.documentElement.setAttribute("data-theme", state.theme);
    document.documentElement.lang = state.lang;
    document.getElementById("theme-label").textContent =
      state.theme === "dark" ? t("themeLight") : t("themeDark");

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (TEXT[state.lang][k]) el.textContent = TEXT[state.lang][k];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      const k = el.getAttribute("data-i18n-placeholder");
      if (TEXT[state.lang][k]) el.placeholder = TEXT[state.lang][k];
    });
    renderPresets();
    renderAll();
  }

  async function refreshFolder() {
    if (!state.currentPath) return;
    try {
      const data = await bridge.scanPlan(state.currentPath, state.preset, state.recursive);
      state.plan = data.plan;
      state.currentPath = data.plan.root;
      state.catBytes = data.category_bytes || {};
      state.dedup = data.dedup;
      state.protectedAll = data.protected_all || [];
      state.sessions = data.sessions || [];

      state.selectedMoves = new Set((state.plan.moves || []).map((m) => m.source));
      state.selectedDups = new Set();
      (state.dedup.groups || []).forEach((g) => {
        (g.duplicates || []).forEach((d) => state.selectedDups.add(d.path));
      });

      document.getElementById("folder-input").value = state.currentPath;
      renderQuickFolders();
      renderAll();
    } catch (err) {
      notify(String(err.message || err));
    }
  }

  function renderQuickFolders() {
    const el = document.getElementById("quick-folder-list");
    el.innerHTML = state.quickFolders
      .map(
        (qf) => `
        <button type="button" class="quick-btn ${qf.path === state.currentPath ? "is-active" : ""}" data-qpath="${esc(qf.path)}">
          <span>${esc(qf.label)}</span>
          <span class="mono" style="font-size:11px;opacity:0.6">&rarr;</span>
        </button>`
      )
      .join("");

    el.querySelectorAll("[data-qpath]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        state.currentPath = btn.getAttribute("data-qpath");
        await refreshFolder();
        if (state.activeView === "welcome") switchView("organize");
      });
    });
  }

  function renderPresets() {
    const el = document.getElementById("preset-cards");
    el.innerHTML = state.presets
      .map((p) => {
        const loc = TEXT[state.lang].presets[p.name] || [p.title, p.description];
        return `
          <button type="button" class="preset-card ${p.name === state.preset ? "is-active" : ""}" data-preset="${esc(p.name)}">
            <div class="preset-card__top">
              <span>${esc(loc[0])}</span>
              <span class="preset-card__code mono">${esc(p.name)}</span>
            </div>
            <p class="preset-card__desc">${esc(loc[1])}</p>
          </button>`;
      })
      .join("");

    el.querySelectorAll("[data-preset]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.preset = btn.getAttribute("data-preset");
        renderPresets();
        refreshFolder();
      });
    });
  }

  function renderAll() {
    if (!state.plan || !state.dedup) return;
    const moves = state.plan.moves || [];

    // Badges & Stats
    document.getElementById("badge-moves").textContent = moves.length;
    document.getElementById("badge-dups").textContent = state.dedup.duplicate_count;
    document.getElementById("badge-history").textContent = state.sessions.length;
    document.getElementById("btn-quick-undo").hidden = state.sessions.length === 0;

    document.getElementById("stat-moves").textContent = moves.length;
    document.getElementById("stat-moves-bytes").textContent = fmtBytes(state.plan.total_move_bytes);
    document.getElementById("stat-protected").textContent = state.protectedAll.length;
    document.getElementById("stat-dups").textContent = state.dedup.duplicate_count;
    document.getElementById("stat-dups-bytes").textContent = fmtBytes(state.dedup.total_reclaimable_bytes);
    document.getElementById("stat-speed").textContent = `${state.plan.duration_ms.toFixed(1)} ms`;

    document.getElementById("protected-pills").innerHTML = state.protectedAll
      .slice(0, 6)
      .map((p) => `<span class="shield-chip mono">[PROTECTED] ${esc(p.rel_path)} (${esc((p.markers || []).join(", "))})</span>`)
      .join("");

    renderCategoryChart(moves);
    renderMovesList(moves);
    renderDuplicatesView();
    renderHistoryView();
  }

  function renderCategoryChart(moves) {
    const bar = document.getElementById("cat-bar");
    const leg = document.getElementById("cat-legend");
    const sum = document.getElementById("chart-summary");
    sum.textContent = `${moves.length} file (${fmtBytes(state.plan.total_move_bytes)})`;

    if (moves.length === 0) {
      bar.innerHTML = "";
      leg.innerHTML = `<span class="muted-sm">${esc(t("emptyClean"))}</span>`;
      return;
    }

    const entries = Object.entries(state.plan.by_category || {}).sort((a, b) => b[1] - a[1]);
    bar.innerHTML = entries
      .map(([cat, cnt]) => {
        const pct = Math.max(2, (cnt / moves.length) * 100);
        const col = CAT_PALETTE[cat] || "#64748B";
        return `<div class="cat-seg" style="width:${pct}%;background:${col}"></div>`;
      })
      .join("");

    leg.innerHTML = entries
      .map(([cat, cnt]) => {
        const col = CAT_PALETTE[cat] || "#64748B";
        return `<span class="leg-pill"><span class="leg-dot" style="background:${col}"></span><strong>${esc(cat)}</strong> ${cnt} (${fmtBytes(state.catBytes[cat] || 0)})</span>`;
      })
      .join("");
  }

  function updateDockCounter() {
    const moves = (state.plan && state.plan.moves) || [];
    let count = 0;
    let bytes = 0;
    moves.forEach((m) => {
      if (state.selectedMoves.has(m.source)) {
        count++;
        bytes += m.size_bytes;
      }
    });
    document.getElementById("dock-summary").textContent = TEXT[state.lang].dockSelected(count, fmtBytes(bytes));
    document.getElementById("btn-apply-text").textContent = TEXT[state.lang].applyBtn(count);
    document.getElementById("btn-apply").disabled = count === 0;
  }

  function renderMovesList(moves) {
    const tbody = document.getElementById("moves-tbody");
    updateDockCounter();

    if (state.plan.root_protected) {
      tbody.innerHTML = `<tr><td colspan="5" class="empty-box">${esc(t("rootProtected"))}</td></tr>`;
      return;
    }
    if (moves.length === 0) {
      tbody.innerHTML = `<tr><td colspan="5" class="empty-box">${esc(t("emptyClean"))}</td></tr>`;
      return;
    }

    const q = state.filterText.trim().toLowerCase();
    const filtered = q
      ? moves.filter((m) => m.rel_source.toLowerCase().includes(q) || m.category.toLowerCase().includes(q))
      : moves;

    tbody.innerHTML = filtered
      .slice(0, 500)
      .map((m) => {
        const chk = state.selectedMoves.has(m.source) ? "checked" : "";
        return `
          <tr>
            <td><input type="checkbox" class="row-chk" data-src="${esc(m.source)}" ${chk} /></td>
            <td class="mono">${esc(m.rel_source)}</td>
            <td><span class="cat-tag">${esc(m.category)}</span></td>
            <td class="mono">${esc(m.rel_destination)}</td>
            <td class="mono" style="text-align:right">${fmtBytes(m.size_bytes)}</td>
          </tr>`;
      })
      .join("");

    tbody.querySelectorAll(".row-chk").forEach((el) => {
      el.addEventListener("change", () => {
        const s = el.getAttribute("data-src");
        if (el.checked) state.selectedMoves.add(s);
        else state.selectedMoves.delete(s);
        updateDockCounter();
      });
    });
  }

  function renderDuplicatesView() {
    document.getElementById("dup-total-files").textContent = `${state.dedup.total_input_files} file`;
    document.getElementById("dup-hashed-files").textContent = `${state.dedup.hashed_files} SHA-256`;
    document.getElementById("dup-reclaim").textContent = `${state.dedup.duplicate_count} (${fmtBytes(state.dedup.total_reclaimable_bytes)})`;

    const qBtn = document.getElementById("btn-quarantine");
    qBtn.disabled = state.selectedDups.size === 0;

    const box = document.getElementById("dup-list");
    const groups = state.dedup.groups || [];
    if (groups.length === 0) {
      box.innerHTML = `<div class="empty-box">${esc(t("noDups"))}</div>`;
      return;
    }

    box.innerHTML = groups
      .map((g) => {
        const copies = (g.duplicates || [])
          .map((d) => {
            const chk = state.selectedDups.has(d.path) ? "checked" : "";
            return `
              <div class="copy-row">
                <label class="toggle-control">
                  <input type="checkbox" class="dup-chk" data-dpath="${esc(d.path)}" ${chk} />
                  <span class="mono">${esc(d.rel_path)}</span>
                </label>
                <button type="button" class="btn btn--ghost btn--sm" data-reveal="${esc(d.path)}">Esplora File</button>
              </div>`;
          })
          .join("");

        return `
          <div class="item-card">
            <div class="item-card__head">
              <strong class="mono">SHA-256: ${esc(g.sha256.slice(0, 16))}...</strong>
              <span class="mono">${fmtBytes(g.reclaimable_bytes)}</span>
            </div>
            <div class="keep-badge">[ORIGINALE PROTETTO] ${esc(g.original.rel_path)}</div>
            ${copies}
          </div>`;
      })
      .join("");

    box.querySelectorAll(".dup-chk").forEach((el) => {
      el.addEventListener("change", () => {
        const p = el.getAttribute("data-dpath");
        if (el.checked) state.selectedDups.add(p);
        else state.selectedDups.delete(p);
        qBtn.disabled = state.selectedDups.size === 0;
      });
    });

    box.querySelectorAll("[data-reveal]").forEach((btn) => {
      btn.addEventListener("click", () => bridge.reveal(btn.getAttribute("data-reveal")).catch((e) => notify(e.message || e)));
    });
  }

  function renderHistoryView() {
    const box = document.getElementById("history-list");
    if (!state.sessions || state.sessions.length === 0) {
      box.innerHTML = `<div class="empty-box">${esc(t("noHistory"))}</div>`;
      return;
    }

    box.innerHTML = state.sessions
      .map(
        (s) => `
        <div class="item-card">
          <div class="item-card__head">
            <div>
              <strong class="mono">${esc(s.id)}</strong>
              <span class="cat-tag">${esc(s.command)}</span>
              ${s.preset ? `<span class="cat-tag">${esc(s.preset)}</span>` : ""}
            </div>
            <button type="button" class="btn btn--undo btn--sm" data-undo="${esc(s.id)}">
              Ripristina (${s.operation_count} file)
            </button>
          </div>
          <div class="mono muted-sm">${new Date(s.created_at).toLocaleString()} &bull; ${fmtBytes(s.total_bytes)}</div>
        </div>`
      )
      .join("");

    box.querySelectorAll("[data-undo]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        try {
          const rep = await bridge.undo(state.currentPath, btn.getAttribute("data-undo"));
          notify(`Undo completato: ${rep.restored_count} file riportati al percorso originale.`);
          await refreshFolder();
        } catch (err) {
          notify(String(err.message || err));
        }
      });
    });
  }

  async function executeSearch() {
    const q = document.getElementById("search-query").value.trim();
    const ext = document.getElementById("search-ext").value.trim();
    const sumEl = document.getElementById("search-summary");
    const resEl = document.getElementById("search-results");
    if (!q) {
      sumEl.textContent = "";
      resEl.innerHTML = "";
      return;
    }
    try {
      const res = await bridge.search(state.currentPath, q, ext);
      const hits = res.hits || [];
      sumEl.textContent = `${hits.length} risultati su ${res.scanned_files} file in ${res.duration_ms.toFixed(2)} ms`;
      resEl.innerHTML = hits
        .map(
          (h) => `
          <div class="item-card">
            <div class="item-card__head">
              <strong class="mono">${esc(h.rel_path)}${h.line ? ` : riga ${h.line}` : ""}</strong>
              <button type="button" class="btn btn--ghost btn--sm" data-reveal="${esc(h.path)}">Evidenzia File</button>
            </div>
            ${h.match_type === "content" ? `<div class="code-snippet">${esc(h.snippet)}</div>` : ""}
          </div>`
        )
        .join("");

      resEl.querySelectorAll("[data-reveal]").forEach((btn) => {
        btn.addEventListener("click", () => bridge.reveal(btn.getAttribute("data-reveal")).catch((e) => notify(e.message || e)));
      });
    } catch (err) {
      notify(String(err.message || err));
    }
  }

  async function handleNativePickFolder() {
    try {
      const chosen = await bridge.pickFolder(state.currentPath);
      if (chosen && chosen.trim() !== "") {
        state.currentPath = chosen.trim();
        await refreshFolder();
        switchView("organize");
      }
    } catch (err) {
      notify(String(err.message || err));
    }
  }

  document.addEventListener("DOMContentLoaded", async () => {
    // Native desktop polish: suppress browser context menu on UI chrome & reload keys
    document.addEventListener("contextmenu", (ev) => {
      if (ev.target.tagName !== "INPUT") ev.preventDefault();
    });
    document.addEventListener("keydown", (ev) => {
      if (ev.key === "F5" || ((ev.ctrlKey || ev.metaKey) && (ev.key === "r" || ev.key === "p" || ev.key === "u"))) {
        ev.preventDefault();
      }
    });

    // Sidebar navigation
    document.querySelectorAll(".nav-item").forEach((btn) => {
      btn.addEventListener("click", () => switchView(btn.getAttribute("data-view")));
    });

    // Theme & Language toggles
    document.getElementById("btn-theme").addEventListener("click", () => {
      state.theme = state.theme === "dark" ? "light" : "dark";
      syncThemeAndLang();
    });
    document.getElementById("btn-lang").addEventListener("click", () => {
      state.lang = state.lang === "it" ? "en" : "it";
      syncThemeAndLang();
    });

    // Folder selection & Demo sandbox
    document.getElementById("btn-pick-folder").addEventListener("click", handleNativePickFolder);
    document.getElementById("btn-welcome-pick").addEventListener("click", handleNativePickFolder);
    document.getElementById("folder-input").addEventListener("keydown", (ev) => {
      if (ev.key === "Enter") {
        state.currentPath = ev.target.value.trim();
        refreshFolder();
        switchView("organize");
      }
    });
    document.getElementById("btn-open-os").addEventListener("click", () => {
      bridge.reveal(state.currentPath).catch((e) => notify(String(e.message || e)));
    });

    document.getElementById("btn-create-demo").addEventListener("click", async () => {
      try {
        const demoDir = await bridge.createDemo();
        state.currentPath = demoDir;
        await refreshFolder();
        switchView("organize");
        notify(
          state.lang === "it"
            ? "Cartella Demo Sicura creata e caricata! Prova ora a ordinare e fare Undo."
            : "Safe Demo Sandbox created and loaded! Try organizing and Undo now."
        );
      } catch (err) {
        notify(String(err.message || err));
      }
    });

    // Organize controls
    document.getElementById("chk-recursive").addEventListener("change", (ev) => {
      state.recursive = ev.target.checked;
      refreshFolder();
    });
    document.getElementById("chk-all-moves").addEventListener("change", (ev) => {
      if (!state.plan) return;
      if (ev.target.checked) {
        state.selectedMoves = new Set((state.plan.moves || []).map((m) => m.source));
      } else {
        state.selectedMoves.clear();
      }
      renderMovesList(state.plan.moves || []);
    });
    document.getElementById("filter-moves").addEventListener("input", (ev) => {
      state.filterText = ev.target.value;
      if (state.plan) renderMovesList(state.plan.moves || []);
    });

    document.getElementById("btn-apply").addEventListener("click", async () => {
      try {
        const res = await bridge.apply(
          state.currentPath,
          state.preset,
          state.recursive,
          Array.from(state.selectedMoves)
        );
        notify(
          state.lang === "it"
            ? `Fatto! ${res.applied_count} file ordinati. Puoi annullare in 1 clic con Undo.`
            : `Done! ${res.applied_count} files organized. Undo is ready.`
        );
        await refreshFolder();
      } catch (err) {
        notify(String(err.message || err));
      }
    });

    document.getElementById("btn-quick-undo").addEventListener("click", async () => {
      try {
        const rep = await bridge.undo(state.currentPath, "latest");
        notify(
          state.lang === "it"
            ? `Undo eseguito: ${rep.restored_count} file riportati al posto originale!`
            : `Undo complete: ${rep.restored_count} files restored!`
        );
        await refreshFolder();
      } catch (err) {
        notify(String(err.message || err));
      }
    });

    // Duplicates quarantine
    document.getElementById("btn-quarantine").addEventListener("click", async () => {
      try {
        const res = await bridge.dedupApply(state.currentPath, Array.from(state.selectedDups));
        notify(
          state.lang === "it"
            ? `${res.quarantined_count} duplicati isolati in _SORT_Duplicates/ (Undo attivo).`
            : `${res.quarantined_count} duplicates isolated in _SORT_Duplicates/.`
        );
        await refreshFolder();
      } catch (err) {
        notify(String(err.message || err));
      }
    });

    // Search
    document.getElementById("btn-search-go").addEventListener("click", executeSearch);
    let searchTimer = null;
    document.getElementById("search-query").addEventListener("input", () => {
      clearTimeout(searchTimer);
      searchTimer = setTimeout(executeSearch, 180);
    });
    document.querySelectorAll(".chip-sm").forEach((chip) => {
      chip.addEventListener("click", () => {
        document.querySelectorAll(".chip-sm").forEach((c) => c.classList.remove("is-active"));
        chip.classList.add("is-active");
        document.getElementById("search-ext").value = chip.getAttribute("data-ext");
        executeSearch();
      });
    });

    // Bootstrap
    try {
      const boot = await bridge.bootstrap();
      state.csrfToken = boot.csrf_token || "";
      state.currentPath = boot.initial_path || "";
      state.quickFolders = boot.quick_folders || [];
      state.presets = boot.presets || [];
      document.getElementById("app-version").textContent = `v${boot.version || "1.2.0"} Desktop`;
      syncThemeAndLang();
      await refreshFolder();
    } catch (err) {
      notify(String(err.message || err));
    }
  });
})();
