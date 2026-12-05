// S.O.R.T. Studio — Intuitive Local Desktop App Controller (Zero Dependencies)
(() => {
  "use strict";

  const I18N = {
    it: {
      appSubtitle: "Organizzatore visuale sicuro, anti-duplicati e ricerca istantanea",
      quickUndo: "Annulla Ultima Azione (Undo)",
      guideBtn: "Tutorial Visuale",
      tutEyebrow: "GUIDA VISUALE PASSO-PASSO",
      tutTitle: "Come riordinare una cartella in sicurezza totale in 4 passi",
      tutHide: "Nascondi Guida",
      tut1Title: "Scegli la cartella",
      tut1Desc: "Clicca sui pulsanti rapidi (Downloads, Desktop, Documenti) o usa Sfoglia Cartelle senza terminale.",
      tut2Title: "Scudo Progetti Attivo",
      tut2Desc: "Le cartelle di codice (.git, package.json, go.mod, .venv) sono bloccate e protette in automatico.",
      tut3Title: "Controlla l'Anteprima",
      tut3Desc: "Nulla viene spostato da solo: vedi prima Da -> A e scegli con le spunte quali file ordinare.",
      tut4Title: "Applica o Ripristina",
      tut4Desc: "Conferma con 1 clic. Se cambi idea, Annulla (Undo) riporta ogni file al percorso esatto di partenza.",
      activeFolderLabel: "CARTELLA ATTIVA",
      browseBtn: "Sfoglia Cartelle...",
      openExplorerBtn: "Apri Cartella",
      scanNowBtn: "Analizza Ora",
      kpiMoves: "File pronti da ordinare",
      kpiProtected: "Progetti codice protetti",
      kpiProtectedSub: "Scudo automatico attivo",
      kpiDups: "Duplicati identici (SHA-256)",
      kpiUndo: "Sessioni Undo salvate",
      tabOrganize: "1. Organizza Cartella",
      tabDuplicates: "2. Duplicati SHA-256",
      tabSearch: "3. Cerca Testo e File",
      tabHistory: "4. Cronologia & Ripristino (Undo)",
      recursiveLabel: "Includi anche file dentro sottocartelle normali (spento di default per non toccare le tue cartelle personali)",
      chartTitle: "DISTRIBUZIONE VISUALE PER CATEGORIA (ANTEPRIMA SICURA)",
      selectAllLabel: "Seleziona tutti",
      filterPlaceholder: "Filtra per nome file o categoria...",
      colFrom: "Percorso Attuale",
      colCategory: "Categoria",
      colTo: "Nuova Destinazione",
      colSize: "Dimensione",
      pipe1Desc: "Confronto istantaneo dimensione esatta in byte",
      pipe2Desc: "Impronta SHA-256 calcolata solo sulle collisioni",
      pipe3Desc: "1 originale sempre protetto; copie in _SORT_Duplicates",
      dupToolbarNote: "S.O.R.T. non cancella mai i file: isola i duplicati in _SORT_Duplicates/ con ripristino Undo completo.",
      quarantineBtn: "Isola Duplicati Selezionati",
      searchPlaceholder: "Cerca una parola nei nomi file o dentro testo/codice/appunti...",
      searchBtn: "Cerca Ora",
      historyNote: "Ogni operazione salva un journal JSON locale in .sort_history/ reversibile in 1 clic.",
      modalTitle: "Scegli una Cartella",
      upBtn: "Livello Superiore",
      cancelBtn: "Annulla",
      chooseFolderBtn: "Usa Questa Cartella",
      applyBtnFmt: (n) => (n > 0 ? `Applica ${n} Spostamenti` : "Nessun File Selezionato"),
      emptyClean: "Questa cartella è già ordinata per il profilo selezionato (0 file da spostare).",
      rootProtectedMsg: "Questa cartella è essa stessa un progetto di sviluppo (.git / codice): S.O.R.T. la protegge lasciando intatti tutti i file.",
      noDups: "Nessun file duplicato identico trovato in questa cartella.",
      noHistory: "Nessuna sessione salvata in .sort_history/ per questa cartella.",
      presetTitles: {
        "downloads-clean": ["Ordina Tutto Pulito", "Smista PDF/Documenti, Immagini, Archivi, Installer, Codice e Media in cartelle chiare."],
        "dev-safe": ["Sicuro per Sviluppatori", "Lascia fermi .env, file di configurazione e script di codice; ordina solo documenti, media e archivi."],
        "dedup-only": ["Solo Anti-Duplicati", "Non sposta i file unici; isola solo le copie identiche SHA-256 in _SORT_Duplicates/."],
      },
    },
    en: {
      appSubtitle: "Safe visual file organizer, deduplicator, and instant search",
      quickUndo: "Undo Last Action",
      guideBtn: "Visual Guide",
      tutEyebrow: "STEP-BY-STEP VISUAL GUIDE",
      tutTitle: "Clean any chaotic folder safely in 4 simple steps",
      tutHide: "Hide Guide",
      tut1Title: "Pick a folder",
      tut1Desc: "Click quick folders (Downloads, Desktop, Documents) or Browse Folders visually.",
      tut2Title: "Code Shield Active",
      tut2Desc: "Developer repositories (.git, package.json, go.mod, .venv) are automatically locked and skipped.",
      tut3Title: "Review Safe Preview",
      tut3Desc: "Nothing moves automatically: inspect From -> To paths and check/uncheck individual files.",
      tut4Title: "Apply or Undo in 1 Click",
      tut4Desc: "Apply with one click. Changed your mind? Undo restores every file back to its original path.",
      activeFolderLabel: "ACTIVE FOLDER",
      browseBtn: "Browse Folders...",
      openExplorerBtn: "Open in File Manager",
      scanNowBtn: "Scan Folder",
      kpiMoves: "Files ready to organize",
      kpiProtected: "Protected code projects",
      kpiProtectedSub: "Project-Aware Guard active",
      kpiDups: "Exact SHA-256 duplicates",
      kpiUndo: "Saved Undo sessions",
      tabOrganize: "1. Organize Folder",
      tabDuplicates: "2. SHA-256 Duplicates",
      tabSearch: "3. Search Files & Text",
      tabHistory: "4. History & Undo",
      recursiveLabel: "Include files inside normal subfolders (off by default to keep your personal folders intact)",
      chartTitle: "VISUAL CATEGORY BREAKDOWN (SAFE DRY-RUN PREVIEW)",
      selectAllLabel: "Select all",
      filterPlaceholder: "Filter by filename or category...",
      colFrom: "Current Path",
      colCategory: "Category",
      colTo: "Planned Destination",
      colSize: "Size",
      pipe1Desc: "Instant exact byte-size filter",
      pipe2Desc: "Streaming SHA-256 only on size collisions",
      pipe3Desc: "1 original always kept; copies moved to _SORT_Duplicates",
      dupToolbarNote: "S.O.R.T. never permanently deletes files: duplicates are isolated in _SORT_Duplicates/ with full Undo.",
      quarantineBtn: "Quarantine Selected Duplicates",
      searchPlaceholder: "Search filenames or text inside notes, configs, and source files...",
      searchBtn: "Search Now",
      historyNote: "Every applied operation writes a local .sort_history/ JSON journal reversible in one click.",
      modalTitle: "Choose Target Folder",
      upBtn: "Parent Folder",
      cancelBtn: "Cancel",
      chooseFolderBtn: "Select This Folder",
      applyBtnFmt: (n) => (n > 0 ? `Apply ${n} Selected Moves` : "No Files Selected"),
      emptyClean: "This folder is already clean under the selected preset (0 moves needed).",
      rootProtectedMsg: "This directory itself is a developer repository: Project-Aware Guard keeps 100% of files untouched.",
      noDups: "Zero byte-identical duplicate files detected.",
      noHistory: "No undo sessions recorded yet in .sort_history/ for this folder.",
      presetTitles: {
        "downloads-clean": ["Downloads Clean", "Organizes loose files into Documents, Images, Archives, Installers, Code, Media, and Other."],
        "dev-safe": ["Developer Safe", "Preserves dotfiles, configs, and source scripts in place; organizes non-code clutter."],
        "dedup-only": ["Deduplicate Only", "Leaves unique files untouched and isolates exact SHA-256 copies into _SORT_Duplicates/."],
      },
    },
  };

  const CAT_COLORS = {
    Documents: "var(--cat-doc)",
    Images: "var(--cat-img)",
    Archives: "var(--cat-arc)",
    Installers: "var(--cat-ins)",
    Code: "var(--cat-cod)",
    Media: "var(--cat-med)",
    Other: "var(--cat-oth)",
    _SORT_Duplicates: "var(--amber-600)",
  };

  let state = {
    lang: (navigator.language || "it").toLowerCase().startsWith("it") ? "it" : "en",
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
    modalPath: "",
    modalParent: "",
  };

  function t(key) {
    return I18N[state.lang][key] || key;
  }

  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return "0 B";
    const units = ["B", "KB", "MB", "GB", "TB"];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
      val /= 1024;
      i++;
    }
    return `${i === 0 ? val : val.toFixed(2)} ${units[i]}`;
  }

  function esc(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  let toastTimer = null;
  function showToast(msg) {
    const el = document.getElementById("toast");
    if (!el) return;
    el.textContent = msg;
    el.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      el.hidden = true;
    }, 4000);
  }

  async function apiGet(url) {
    const res = await fetch(url);
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || "Request failed");
    return data;
  }

  async function apiPost(url, body) {
    const res = await fetch(url, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Sort-Token": state.csrfToken,
      },
      body: JSON.stringify(body),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || "Action failed");
    return data;
  }

  function applyTranslations() {
    document.documentElement.lang = state.lang;
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (I18N[state.lang][k]) el.textContent = I18N[state.lang][k];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      const k = el.getAttribute("data-i18n-placeholder");
      if (I18N[state.lang][k]) el.placeholder = I18N[state.lang][k];
    });
    renderPresets();
    renderAll();
  }

  async function loadPlan() {
    try {
      const url = `/api/plan?path=${encodeURIComponent(state.currentPath)}&preset=${encodeURIComponent(state.preset)}&recursive=${state.recursive}`;
      const data = await apiGet(url);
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
      showToast(err.message);
    }
  }

  function renderQuickFolders() {
    const box = document.getElementById("quick-folder-chips");
    box.innerHTML = state.quickFolders
      .map(
        (qf) =>
          `<button type="button" class="chip ${qf.path === state.currentPath ? "is-active" : ""}" data-qpath="${esc(qf.path)}">${esc(qf.label)}</button>`
      )
      .join("");
    box.querySelectorAll("[data-qpath]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.currentPath = btn.getAttribute("data-qpath");
        loadPlan();
      });
    });
  }

  function renderPresets() {
    const box = document.getElementById("preset-cards");
    if (!box) return;
    box.innerHTML = state.presets
      .map((p) => {
        const active = p.name === state.preset;
        const localized = I18N[state.lang].presetTitles[p.name] || [p.title, p.description];
        return `
          <button type="button" class="preset-card ${active ? "is-active" : ""}" data-preset="${esc(p.name)}">
            <div class="preset-card__name">
              <span>${esc(localized[0])}</span>
              <span class="preset-card__badge">${esc(p.name)}</span>
            </div>
            <p class="preset-card__desc">${esc(localized[1])}</p>
          </button>`;
      })
      .join("");

    box.querySelectorAll("[data-preset]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.preset = btn.getAttribute("data-preset");
        renderPresets();
        loadPlan();
      });
    });
  }

  function renderAll() {
    if (!state.plan || !state.dedup) return;

    // KPIs
    const moves = state.plan.moves || [];
    document.getElementById("kpi-moves").textContent = moves.length;
    document.getElementById("kpi-moves-size").textContent = formatBytes(state.plan.total_move_bytes);
    document.getElementById("kpi-protected").textContent = state.protectedAll.length;
    document.getElementById("kpi-dups").textContent = state.dedup.duplicate_count;
    document.getElementById("kpi-dups-reclaim").textContent = formatBytes(state.dedup.total_reclaimable_bytes);
    document.getElementById("kpi-sessions").textContent = state.sessions.length;
    document.getElementById("kpi-latency").textContent = `${state.plan.duration_ms.toFixed(1)} ms`;

    // Quick Undo button in header
    const quickUndoBtn = document.getElementById("btn-quick-undo");
    quickUndoBtn.hidden = state.sessions.length === 0;

    // Protected project pills
    const pillsEl = document.getElementById("protected-pills");
    pillsEl.innerHTML = state.protectedAll
      .slice(0, 6)
      .map((p) => `<span class="shield-pill">[PROTECTED] ${esc(p.rel_path)} (${esc((p.markers || []).join(", "))})</span>`)
      .join("");

    renderChart(moves);
    renderMovesTable(moves);
    renderDuplicates();
    renderHistory();
  }

  function renderChart(moves) {
    const bar = document.getElementById("stacked-bar");
    const legend = document.getElementById("chart-legend");
    const meta = document.getElementById("chart-meta");
    const byCat = state.plan.by_category || {};
    const totalCount = moves.length;
    meta.textContent = `${totalCount} files (${formatBytes(state.plan.total_move_bytes)})`;

    if (totalCount === 0) {
      bar.innerHTML = "";
      legend.innerHTML = `<span class="legend-item">${esc(t("emptyClean"))}</span>`;
      return;
    }

    const entries = Object.entries(byCat).sort((a, b) => b[1] - a[1]);
    bar.innerHTML = entries
      .map(([cat, count]) => {
        const pct = Math.max(2, (count / totalCount) * 100);
        const color = CAT_COLORS[cat] || "var(--cat-oth)";
        return `<div class="stacked-seg" style="width:${pct}%;background:${color}" title="${esc(cat)}: ${count}"></div>`;
      })
      .join("");

    legend.innerHTML = entries
      .map(([cat, count]) => {
        const color = CAT_COLORS[cat] || "var(--cat-oth)";
        const b = state.catBytes[cat] || 0;
        return `<span class="legend-item"><span class="legend-dot" style="background:${color}"></span><strong>${esc(cat)}</strong>: ${count} (${formatBytes(b)})</span>`;
      })
      .join("");
  }

  function renderMovesTable(moves) {
    const tbody = document.getElementById("moves-tbody");
    const applyBtn = document.getElementById("btn-apply-moves");
    const applyLbl = document.getElementById("btn-apply-label");

    const selectedCount = moves.filter((m) => state.selectedMoves.has(m.source)).length;
    applyLbl.textContent = I18N[state.lang].applyBtnFmt(selectedCount);
    applyBtn.disabled = selectedCount === 0;

    if (state.plan.root_protected) {
      tbody.innerHTML = `<tr><td colspan="5" class="empty-state">${esc(t("rootProtectedMsg"))}</td></tr>`;
      return;
    }
    if (moves.length === 0) {
      tbody.innerHTML = `<tr><td colspan="5" class="empty-state">${esc(t("emptyClean"))}</td></tr>`;
      return;
    }

    const needle = state.filterText.trim().toLowerCase();
    const visible = needle
      ? moves.filter(
          (m) => m.rel_source.toLowerCase().includes(needle) || m.category.toLowerCase().includes(needle)
        )
      : moves;

    tbody.innerHTML = visible
      .slice(0, 400)
      .map((m) => {
        const checked = state.selectedMoves.has(m.source) ? "checked" : "";
        return `
          <tr>
            <td><input type="checkbox" class="move-chk" data-src="${esc(m.source)}" ${checked} /></td>
            <td class="mono">${esc(m.rel_source)}</td>
            <td><span class="cat-badge">${esc(m.category)}</span></td>
            <td class="mono">${esc(m.rel_destination)}</td>
            <td class="mono" style="text-align:right">${formatBytes(m.size_bytes)}</td>
          </tr>`;
      })
      .join("");

    tbody.querySelectorAll(".move-chk").forEach((chk) => {
      chk.addEventListener("change", () => {
        const src = chk.getAttribute("data-src");
        if (chk.checked) state.selectedMoves.add(src);
        else state.selectedMoves.delete(src);
        const count = (state.plan.moves || []).filter((m) => state.selectedMoves.has(m.source)).length;
        applyLbl.textContent = I18N[state.lang].applyBtnFmt(count);
        applyBtn.disabled = count === 0;
      });
    });
  }

  function renderDuplicates() {
    document.getElementById("pipe-total").textContent = `${state.dedup.total_input_files} files`;
    document.getElementById("pipe-hashed").textContent = `${state.dedup.hashed_files} SHA-256`;
    document.getElementById("pipe-dups").textContent = `${state.dedup.duplicate_count} (${formatBytes(state.dedup.total_reclaimable_bytes)})`;

    const listEl = document.getElementById("dup-groups-list");
    const qBtn = document.getElementById("btn-quarantine-dups");
    const groups = state.dedup.groups || [];
    qBtn.disabled = state.selectedDups.size === 0;

    if (groups.length === 0) {
      listEl.innerHTML = `<div class="empty-state">${esc(t("noDups"))}</div>`;
      return;
    }

    listEl.innerHTML = groups
      .map((g) => {
        const copiesHTML = (g.duplicates || [])
          .map((d) => {
            const checked = state.selectedDups.has(d.path) ? "checked" : "";
            return `
              <div class="dup-copy-row">
                <label class="checkbox-label">
                  <input type="checkbox" class="dup-chk" data-dpath="${esc(d.path)}" ${checked} />
                  <span class="mono">${esc(d.rel_path)}</span>
                </label>
                <button type="button" class="btn btn--sm btn--outline" data-reveal="${esc(d.path)}">Explorer</button>
              </div>`;
          })
          .join("");

        return `
          <div class="dup-group">
            <div class="dup-group__head">
              <strong class="mono">SHA-256: ${esc(g.sha256.slice(0, 16))}...</strong>
              <span class="mono">${formatBytes(g.reclaimable_bytes)}</span>
            </div>
            <div class="keep-row">[KEEP ORIGINAL] ${esc(g.original.rel_path)}</div>
            ${copiesHTML}
          </div>`;
      })
      .join("");

    listEl.querySelectorAll(".dup-chk").forEach((chk) => {
      chk.addEventListener("change", () => {
        const p = chk.getAttribute("data-dpath");
        if (chk.checked) state.selectedDups.add(p);
        else state.selectedDups.delete(p);
        qBtn.disabled = state.selectedDups.size === 0;
      });
    });

    listEl.querySelectorAll("[data-reveal]").forEach((btn) => {
      btn.addEventListener("click", () => {
        apiPost("/api/open", { path: btn.getAttribute("data-reveal") }).catch((e) => showToast(e.message));
      });
    });
  }

  function renderHistory() {
    const box = document.getElementById("history-list");
    if (!state.sessions || state.sessions.length === 0) {
      box.innerHTML = `<div class="empty-state">${esc(t("noHistory"))}</div>`;
      return;
    }

    box.innerHTML = state.sessions
      .map(
        (s) => `
        <div class="history-item">
          <div class="history-item__head">
            <div>
              <strong class="mono">${esc(s.id)}</strong>
              <span class="cat-badge">${esc(s.command)}</span>
              ${s.preset ? `<span class="cat-badge">${esc(s.preset)}</span>` : ""}
            </div>
            <button type="button" class="btn btn--primary btn--sm" data-undo-id="${esc(s.id)}">Undo (${s.operation_count} files)</button>
          </div>
          <div class="mono" style="font-size:0.8rem;color:var(--ink-500)">
            ${new Date(s.created_at).toLocaleString()} &middot; ${formatBytes(s.total_bytes)}
          </div>
        </div>`
      )
      .join("");

    box.querySelectorAll("[data-undo-id]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        try {
          const rep = await apiPost("/api/undo", {
            path: state.currentPath,
            session_id: btn.getAttribute("data-undo-id"),
          });
          showToast(`Undo OK: ${rep.restored_count} files restored.`);
          await loadPlan();
        } catch (err) {
          showToast(err.message);
        }
      });
    });
  }

  async function runSearch() {
    const q = document.getElementById("live-search-input").value.trim();
    const ext = document.getElementById("live-search-ext").value.trim();
    const metaEl = document.getElementById("search-meta");
    const resEl = document.getElementById("search-results");
    if (!q) {
      metaEl.textContent = "";
      resEl.innerHTML = "";
      return;
    }
    try {
      const res = await apiPost("/api/search", { path: state.currentPath, query: q, ext });
      metaEl.textContent = `${res.hits.length} hits across ${res.scanned_files} files in ${res.duration_ms.toFixed(2)} ms`;
      resEl.innerHTML = (res.hits || [])
        .map(
          (h) => `
          <div class="search-hit">
            <div class="search-hit__head">
              <strong class="mono">${esc(h.rel_path)} ${h.line ? `(L${h.line})` : ""}</strong>
              <button type="button" class="btn btn--sm btn--outline" data-reveal="${esc(h.path)}">Explorer</button>
            </div>
            ${h.match_type === "content" ? `<div class="snippet-box">${esc(h.snippet)}</div>` : ""}
          </div>`
        )
        .join("");

      resEl.querySelectorAll("[data-reveal]").forEach((btn) => {
        btn.addEventListener("click", () => {
          apiPost("/api/open", { path: btn.getAttribute("data-reveal") }).catch((e) => showToast(e.message));
        });
      });
    } catch (err) {
      showToast(err.message);
    }
  }

  async function openFolderModal(targetPath) {
    const modal = document.getElementById("folder-modal");
    try {
      const data = await apiGet(`/api/folders?path=${encodeURIComponent(targetPath || state.currentPath)}`);
      state.modalPath = data.current;
      state.modalParent = data.parent || "";
      document.getElementById("modal-current-path").textContent = data.current;
      document.getElementById("btn-modal-up").disabled = !state.modalParent;

      const listEl = document.getElementById("modal-folder-list");
      listEl.innerHTML = (data.folders || [])
        .map(
          (f) => `
          <button type="button" class="folder-item" data-fpath="${esc(f.path)}">
            <span><strong>${esc(f.name)}</strong></span>
            ${f.protected ? `<span class="shield-pill">[PROTECTED]</span>` : ""}
          </button>`
        )
        .join("");

      listEl.querySelectorAll("[data-fpath]").forEach((btn) => {
        btn.addEventListener("click", () => {
          openFolderModal(btn.getAttribute("data-fpath"));
        });
      });

      modal.hidden = false;
    } catch (err) {
      showToast(err.message);
    }
  }

  document.addEventListener("DOMContentLoaded", async () => {
    // Tutorial visibility state
    const banner = document.getElementById("tutorial-banner");
    if (localStorage.getItem("sort_hide_guide") === "1") {
      banner.hidden = true;
    }
    document.getElementById("btn-close-guide").addEventListener("click", () => {
      banner.hidden = true;
      localStorage.setItem("sort_hide_guide", "1");
    });
    document.getElementById("btn-toggle-guide").addEventListener("click", () => {
      banner.hidden = !banner.hidden;
      localStorage.setItem("sort_hide_guide", banner.hidden ? "1" : "0");
    });

    // Language switch
    document.getElementById("btn-lang-toggle").addEventListener("click", () => {
      state.lang = state.lang === "it" ? "en" : "it";
      applyTranslations();
    });

    // Workspace tabs
    document.querySelectorAll(".studio-tab").forEach((btn) => {
      btn.addEventListener("click", () => {
        const target = btn.getAttribute("data-tab");
        document.querySelectorAll(".studio-tab").forEach((b) => {
          const active = b === btn;
          b.classList.toggle("is-active", active);
          b.setAttribute("aria-selected", String(active));
        });
        ["organize", "duplicates", "search", "history"].forEach((id) => {
          document.getElementById(`view-${id}`).hidden = id !== target;
        });
      });
    });

    // Folder controls
    document.getElementById("btn-rescan").addEventListener("click", () => {
      state.currentPath = document.getElementById("folder-input").value.trim();
      loadPlan();
    });
    document.getElementById("folder-input").addEventListener("keydown", (ev) => {
      if (ev.key === "Enter") {
        state.currentPath = ev.target.value.trim();
        loadPlan();
      }
    });
    document.getElementById("btn-open-explorer").addEventListener("click", () => {
      apiPost("/api/open", { path: state.currentPath }).catch((e) => showToast(e.message));
    });

    // Folder browser modal
    document.getElementById("btn-browse-folder").addEventListener("click", () => openFolderModal(state.currentPath));
    document.getElementById("btn-modal-up").addEventListener("click", () => {
      if (state.modalParent) openFolderModal(state.modalParent);
    });
    document.getElementById("btn-close-modal").addEventListener("click", () => {
      document.getElementById("folder-modal").hidden = true;
    });
    document.getElementById("btn-cancel-modal").addEventListener("click", () => {
      document.getElementById("folder-modal").hidden = true;
    });
    document.getElementById("btn-confirm-modal").addEventListener("click", () => {
      if (state.modalPath && state.modalPath !== "Computer") {
        state.currentPath = state.modalPath;
        document.getElementById("folder-modal").hidden = true;
        loadPlan();
      }
    });

    // Organize controls
    document.getElementById("chk-recursive").addEventListener("change", (ev) => {
      state.recursive = ev.target.checked;
      loadPlan();
    });
    document.getElementById("chk-select-all").addEventListener("change", (ev) => {
      if (!state.plan) return;
      if (ev.target.checked) {
        state.selectedMoves = new Set((state.plan.moves || []).map((m) => m.source));
      } else {
        state.selectedMoves.clear();
      }
      renderMovesTable(state.plan.moves || []);
    });
    document.getElementById("move-filter").addEventListener("input", (ev) => {
      state.filterText = ev.target.value;
      if (state.plan) renderMovesTable(state.plan.moves || []);
    });
    document.getElementById("btn-apply-moves").addEventListener("click", async () => {
      try {
        const res = await apiPost("/api/apply", {
          path: state.currentPath,
          preset: state.preset,
          recursive: state.recursive,
          selected_sources: Array.from(state.selectedMoves),
        });
        showToast(
          state.lang === "it"
            ? `Completato: ${res.applied_count} file ordinati (Undo pronto).`
            : `Applied ${res.applied_count} file moves (Undo ready).`
        );
        await loadPlan();
      } catch (err) {
        showToast(err.message);
      }
    });

    // Quick Undo in top bar
    document.getElementById("btn-quick-undo").addEventListener("click", async () => {
      try {
        const rep = await apiPost("/api/undo", { path: state.currentPath, session_id: "latest" });
        showToast(
          state.lang === "it"
            ? `Ripristinati ${rep.restored_count} file al percorso originale.`
            : `Restored ${rep.restored_count} files to original paths.`
        );
        await loadPlan();
      } catch (err) {
        showToast(err.message);
      }
    });

    // Quarantine duplicates
    document.getElementById("btn-quarantine-dups").addEventListener("click", async () => {
      try {
        const res = await apiPost("/api/dedup-apply", {
          path: state.currentPath,
          selected_sources: Array.from(state.selectedDups),
        });
        showToast(
          state.lang === "it"
            ? `${res.quarantined_count} duplicati isolati in _SORT_Duplicates/.`
            : `Quarantined ${res.quarantined_count} duplicates into _SORT_Duplicates/.`
        );
        await loadPlan();
      } catch (err) {
        showToast(err.message);
      }
    });

    // Search
    document.getElementById("btn-run-search").addEventListener("click", runSearch);
    let searchDebounce = null;
    document.getElementById("live-search-input").addEventListener("input", () => {
      clearTimeout(searchDebounce);
      searchDebounce = setTimeout(runSearch, 180);
    });

    // Bootstrap session
    try {
      const boot = await apiGet("/api/bootstrap");
      state.csrfToken = boot.csrf_token;
      state.currentPath = boot.initial_path;
      state.quickFolders = boot.quick_folders || [];
      state.presets = boot.presets || [];
      document.getElementById("app-version").textContent = "v" + boot.version;
      applyTranslations();
      await loadPlan();
    } catch (err) {
      showToast(err.message);
    }
  });
})();
