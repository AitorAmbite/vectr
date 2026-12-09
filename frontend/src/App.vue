<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { api } from "./api";
import { useResizableLayout } from "./composables/useResizableLayout";
import BenchModal from "./components/BenchModal.vue";
import CommandPalette from "./components/CommandPalette.vue";
import CurlModal from "./components/CurlModal.vue";
import EnvModal from "./components/EnvModal.vue";
import OpenAPIModal from "./components/OpenAPIModal.vue";
import RequestPane from "./components/RequestPane.vue";
import ResponsePane from "./components/ResponsePane.vue";
import SharpSelect from "./components/SharpSelect.vue";
import Sidebar from "./components/Sidebar.vue";
import {
  cloneRequest,
  createBlankRequest,
  methodColorClass,
  uid,
  type Environment,
  type RequestSpec,
  type RequestTab,
  type WorkspaceData,
} from "./types";

const workspace = ref<WorkspaceData>({
  collections: [],
  environments: [],
  activeEnvId: "",
  history: [],
});

const tabs = ref<RequestTab[]>([]);
const activeTabId = ref<string>("");
type ThemeId = "dark" | "light" | "terminal" | "coquette";
const THEMES: Array<{ id: ThemeId; label: string }> = [
  { id: "dark", label: "DARK" },
  { id: "light", label: "LIGHT" },
  { id: "terminal", label: "TERMINAL" },
  { id: "coquette", label: "COQUETTE 🎀" },
];

const sidebarOpen = ref(true);
const {
  splitLayout,
  sidebarWidth,
  splitAreaRef,
  dragging,
  splitGridStyle,
  startDrag,
  resetSidebarWidth,
  resetSplitRatio,
  toggleSplitLayout,
} = useResizableLayout();

const savedTheme = localStorage.getItem("vectr.theme") as ThemeId | null;
const theme = ref<ThemeId>(
  THEMES.some((t) => t.id === savedTheme) ? (savedTheme as ThemeId) : "dark"
);
const statusMsg = ref<string>("READY");

const showEnvModal = ref(false);
const showBenchModal = ref(false);
const showPalette = ref(false);
const openAPIModal = ref({ open: false, loading: false, error: "" });
const curlModal = ref<{
  open: boolean;
  mode: "import" | "export";
  text: string;
  error: string;
}>({ open: false, mode: "import", text: "", error: "" });

const activeTab = computed(
  () => tabs.value.find((t) => t.tabId === activeTabId.value) ?? tabs.value[0]
);

const envOptions = computed(() => [
  { value: "", label: "NO ENV" },
  ...workspace.value.environments.map((e) => ({
    value: e.id,
    label: `ENV: ${e.name}`,
  })),
]);

const themeOptions = THEMES.map((t) => ({
  value: t.id,
  label: `THEME: ${t.label}`,
}));

function setFlash(msg: string) {
  statusMsg.value = msg;
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = "READY";
  }, 2400);
}

async function persist() {
  try {
    await api.saveWorkspace(workspace.value);
  } catch (err) {
    setFlash(`SAVE ERR: ${err instanceof Error ? err.message : "unknown"}`);
  }
}

function openRequestInTab(req: RequestSpec) {
  const existing = tabs.value.find((t) => t.request.id === req.id);
  if (existing) {
    activeTabId.value = existing.tabId;
    return;
  }
  const tab: RequestTab = {
    tabId: uid("tab"),
    request: cloneRequest(req),
    response: null,
    loading: false,
    dirty: false,
  };
  tabs.value.push(tab);
  activeTabId.value = tab.tabId;
}

function openNewTab(collectionId = "") {
  const tab: RequestTab = {
    tabId: uid("tab"),
    request: createBlankRequest(
      collectionId || workspace.value.collections[0]?.id || ""
    ),
    response: null,
    loading: false,
    dirty: true,
  };
  tabs.value.push(tab);
  activeTabId.value = tab.tabId;
}

function closeTab(tabId: string) {
  const idx = tabs.value.findIndex((t) => t.tabId === tabId);
  if (idx === -1) return;
  tabs.value.splice(idx, 1);
  if (tabs.value.length === 0) {
    openNewTab();
  } else if (activeTabId.value === tabId) {
    activeTabId.value = tabs.value[Math.max(0, idx - 1)].tabId;
  }
}

function updateActiveRequest(req: RequestSpec) {
  if (!activeTab.value) return;
  activeTab.value.request = req;
  activeTab.value.dirty = true;
}

async function sendActiveRequest() {
  const tab = activeTab.value;
  if (!tab || tab.loading) return;
  tab.loading = true;
  statusMsg.value = `SENDING ${tab.request.method}...`;
  try {
    const res = await api.sendRequest(
      tab.request,
      workspace.value.activeEnvId
    );
    tab.response = res;
    if (res.error) {
      setFlash("REQUEST ERROR");
    } else {
      setFlash(`${res.statusCode} ${res.statusText} (${res.durationMs}ms)`);
    }
    // Refresh history from backend store
    const latest = await api.loadWorkspace();
    workspace.value.history = latest.history;
  } catch (err) {
    tab.response = {
      statusCode: 0,
      statusText: "",
      proto: "",
      body: "",
      contentType: "",
      headers: [],
      durationMs: 0,
      sizeBytes: 0,
      truncated: false,
      error: err instanceof Error ? err.message : "Failed to send request",
      resolvedUrl: tab.request.url,
      timestamp: Date.now(),
    };
    setFlash("EXECUTION FAILED");
  } finally {
    tab.loading = false;
  }
}

async function cancelActiveRequest() {
  const tab = activeTab.value;
  if (!tab || !tab.loading) return;
  await api.cancelRequest(tab.request.id);
}

async function saveActiveRequest() {
  const tab = activeTab.value;
  if (!tab) return;

  if (workspace.value.collections.length === 0) {
    workspace.value.collections.push({
      id: uid("col"),
      name: "DEFAULT",
      requests: [],
    });
  }

  let targetCol = workspace.value.collections.find(
    (c) => c.id === tab.request.collectionId
  );
  if (!targetCol) {
    targetCol = workspace.value.collections[0];
    tab.request.collectionId = targetCol.id;
  }

  const existingIdx = targetCol.requests.findIndex(
    (r) => r.id === tab.request.id
  );
  const snapshot = cloneRequest(tab.request);
  if (existingIdx >= 0) {
    targetCol.requests[existingIdx] = snapshot;
  } else {
    targetCol.requests.push(snapshot);
  }
  tab.dirty = false;
  await persist();
  setFlash(`SAVED "${tab.request.name}"`);
}

async function createCollection(name: string) {
  workspace.value.collections.push({
    id: uid("col"),
    name,
    requests: [],
  });
  await persist();
}

async function renameCollection(id: string, name: string) {
  const col = workspace.value.collections.find((c) => c.id === id);
  if (!col) return;
  col.name = name;
  await persist();
  setFlash(`RENAMED → ${name}`);
}

async function deleteCollection(id: string) {
  workspace.value.collections = workspace.value.collections.filter(
    (c) => c.id !== id
  );
  await persist();
}

async function addRequestToCollection(collectionId: string) {
  const col = workspace.value.collections.find((c) => c.id === collectionId);
  if (!col) return;
  const req = createBlankRequest(collectionId);
  col.requests.push(req);
  openRequestInTab(req);
  await persist();
}

async function duplicateRequest(collectionId: string, requestId: string) {
  const col = workspace.value.collections.find((c) => c.id === collectionId);
  if (!col) return;
  const idx = col.requests.findIndex((r) => r.id === requestId);
  if (idx === -1) return;
  const copy = cloneRequest(col.requests[idx]);
  copy.id = uid("req");
  copy.name = `${copy.name} (Copy)`;
  col.requests.splice(idx + 1, 0, copy);
  openRequestInTab(copy);
  await persist();
  setFlash(`DUPLICATED "${col.requests[idx].name}"`);
}

async function deleteRequestFromCollection(
  collectionId: string,
  requestId: string
) {
  const col = workspace.value.collections.find((c) => c.id === collectionId);
  if (!col) return;
  col.requests = col.requests.filter((r) => r.id !== requestId);
  await persist();
}

async function clearHistory() {
  workspace.value.history = [];
  await persist();
  setFlash("HISTORY CLEARED");
}

async function importCollections() {
  try {
    const before = workspace.value.collections.length;
    const updated = await api.importCollections();
    workspace.value = updated;
    const added = updated.collections.length - before;
    if (added > 0) {
      setFlash(`IMPORTED ${added} COLLECTION${added > 1 ? "S" : ""}`);
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : "unknown";
    if (msg !== "cancelled") {
      setFlash(`IMPORT ERR: ${msg}`);
    }
  }
}

async function exportCollections(collectionId = "") {
  try {
    const savedPath = await api.exportCollections(collectionId);
    if (savedPath) {
      const name = savedPath.split(/[\\/]/).pop() || savedPath;
      setFlash(`EXPORTED → ${name}`);
    }
  } catch (err) {
    setFlash(
      `EXPORT ERR: ${err instanceof Error ? err.message : "unknown"}`
    );
  }
}

async function saveResponseBody(content: string, suggestedName: string) {
  try {
    const savedPath = await api.saveResponseBody(content, suggestedName);
    if (savedPath) {
      const name = savedPath.split(/[\\/]/).pop() || savedPath;
      setFlash(`SAVED → ${name}`);
    }
  } catch (err) {
    setFlash(`SAVE ERR: ${err instanceof Error ? err.message : "unknown"}`);
  }
}

async function handleEnvSave(envs: Environment[], activeId: string) {
  workspace.value.environments = envs;
  workspace.value.activeEnvId = activeId;
  showEnvModal.value = false;
  await persist();
  setFlash("ENVIRONMENTS SAVED");
}

async function handleEnvSelect(envId: string) {
  workspace.value.activeEnvId = envId;
  await persist();
}

async function openExportCurl() {
  if (!activeTab.value) return;
  try {
    const cmd = await api.exportCurl(
      activeTab.value.request,
      workspace.value.activeEnvId
    );
    curlModal.value = { open: true, mode: "export", text: cmd, error: "" };
  } catch (err) {
    setFlash(err instanceof Error ? err.message : "Export failed");
  }
}

function openImportCurl() {
  curlModal.value = { open: true, mode: "import", text: "", error: "" };
}

async function handleImportCurl(raw: string) {
  try {
    const spec = await api.importCurl(raw);
    spec.id = uid("req");
    spec.collectionId = workspace.value.collections[0]?.id || "";
    openRequestInTab(spec);
    if (activeTab.value) activeTab.value.dirty = true;
    curlModal.value.open = false;
    setFlash("CURL IMPORTED");
  } catch (err) {
    curlModal.value.error =
      err instanceof Error ? err.message : "Failed to parse cURL";
  }
}

function applyTheme(next: ThemeId) {
  theme.value = next;
  document.documentElement.setAttribute("data-theme", next);
  localStorage.setItem("vectr.theme", next);
}

function toggleTheme() {
  const idx = THEMES.findIndex((t) => t.id === theme.value);
  applyTheme(THEMES[(idx + 1) % THEMES.length].id);
}

async function handleImportOpenAPIURL(url: string) {
  openAPIModal.value.loading = true;
  openAPIModal.value.error = "";
  try {
    const before = workspace.value.collections.length;
    const updated = await api.importOpenAPIURL(url);
    workspace.value = updated;
    openAPIModal.value.open = false;
    const added = updated.collections.length - before;
    setFlash(`OPENAPI IMPORTED (+${added} COL)`);
  } catch (err) {
    openAPIModal.value.error =
      err instanceof Error ? err.message : "Failed to import OpenAPI";
  } finally {
    openAPIModal.value.loading = false;
  }
}

async function handleImportOpenAPIFile() {
  openAPIModal.value.open = false;
  await importCollections();
}

function handlePaletteAction(actionId: string) {
  switch (actionId) {
    case "new-tab":
      openNewTab();
      break;
    case "send":
      sendActiveRequest();
      break;
    case "bench":
      showBenchModal.value = true;
      break;
    case "import-openapi":
      openAPIModal.value = { open: true, loading: false, error: "" };
      break;
    case "import-curl":
      openImportCurl();
      break;
    case "export-curl":
      openExportCurl();
      break;
    case "import-collections":
      importCollections();
      break;
    case "export-collections":
      exportCollections();
      break;
    case "manage-env":
      showEnvModal.value = true;
      break;
    case "toggle-split":
      toggleSplitLayout();
      break;
    case "toggle-theme":
      toggleTheme();
      break;
  }
}

function onKeydown(e: KeyboardEvent) {
  const mod = e.ctrlKey || e.metaKey;
  if (!mod) return;
  if (e.key.toLowerCase() === "k") {
    e.preventDefault();
    showPalette.value = !showPalette.value;
  } else if (e.key === "Enter") {
    e.preventDefault();
    sendActiveRequest();
  } else if (e.key.toLowerCase() === "s") {
    e.preventDefault();
    saveActiveRequest();
  } else if (e.key.toLowerCase() === "t") {
    e.preventDefault();
    openNewTab();
  } else if (e.key.toLowerCase() === "w") {
    e.preventDefault();
    if (activeTab.value) closeTab(activeTab.value.tabId);
  }
}

onMounted(async () => {
  document.documentElement.setAttribute("data-theme", theme.value);
  window.addEventListener("keydown", onKeydown);
  try {
    const data = await api.loadWorkspace();
    workspace.value = data;
    const firstReq = data.collections[0]?.requests[0];
    if (firstReq) {
      openRequestInTab(firstReq);
    } else {
      openNewTab();
    }
  } catch (err) {
    openNewTab();
    setFlash(err instanceof Error ? err.message : "Failed to load workspace");
  }
});

onUnmounted(() => {
  window.removeEventListener("keydown", onKeydown);
});
</script>

<template>
  <div class="shell">
    <!-- Top Utility Bar -->
    <header class="topbar">
      <div class="tb-left">
        <button
          type="button"
          class="btn tb-icon-btn"
          title="Toggle Sidebar"
          @click="sidebarOpen = !sidebarOpen"
        >
          {{ sidebarOpen ? "◧" : "◨" }}
        </button>
        <div class="brand mono">
          <span class="brand-mark">■</span> VECTR <span class="brand-sub">// HTTP</span>
        </div>
      </div>

      <div class="tb-right">
        <span class="status-readout mono">{{ statusMsg }}</span>

        <button
          type="button"
          class="btn"
          title="Command Palette (Ctrl+K)"
          @click="showPalette = true"
        >
          CTRL+K
        </button>

        <button
          type="button"
          class="btn"
          title="Import OpenAPI / Swagger 3.x"
          @click="openAPIModal = { open: true, loading: false, error: '' }"
        >
          OPENAPI
        </button>

        <button type="button" class="btn" @click="openImportCurl">
          CURL
        </button>

        <div class="env-picker">
          <SharpSelect
            :model-value="workspace.activeEnvId"
            :options="envOptions"
            align="right"
            trigger-class="env-select-btn"
            title="Active Environment"
            @update:model-value="handleEnvSelect"
          />
          <button type="button" class="btn" @click="showEnvModal = true">
            MANAGE
          </button>
        </div>

        <button
          type="button"
          class="btn"
          title="Toggle Split Orientation"
          @click="toggleSplitLayout"
        >
          SPLIT: {{ splitLayout === "horizontal" ? "H" : "V" }}
        </button>

        <SharpSelect
          :model-value="theme"
          :options="themeOptions"
          align="right"
          title="Switch Theme"
          @update:model-value="applyTheme($event as ThemeId)"
        />
      </div>
    </header>

    <!-- Main Workbench -->
    <div class="workbench" :style="{ '--sidebar-width': `${sidebarWidth}px` }">
      <Sidebar
        v-if="sidebarOpen"
        :collections="workspace.collections"
        :history="workspace.history"
        :active-request-id="activeTab?.request.id || ''"
        @select-request="openRequestInTab"
        @new-collection="createCollection"
        @rename-collection="renameCollection"
        @delete-collection="deleteCollection"
        @new-request="addRequestToCollection"
        @duplicate-request="duplicateRequest"
        @delete-request="deleteRequestFromCollection"
        @import-collections="importCollections"
        @export-collections="exportCollections"
        @clear-history="clearHistory"
      />
      <div
        v-if="sidebarOpen"
        class="resizer resizer-v"
        :class="{ active: dragging === 'sidebar' }"
        title="Drag to resize sidebar (double-click to reset)"
        @mousedown="startDrag('sidebar', $event)"
        @dblclick="resetSidebarWidth"
      />

      <main class="main-col">
        <!-- Request Tabs Strip -->
        <div class="tab-strip">
          <div
            v-for="tab in tabs"
            :key="tab.tabId"
            class="req-tab"
            :class="{ active: tab.tabId === activeTab?.tabId }"
            @click="activeTabId = tab.tabId"
            @mousedown.middle.prevent
            @auxclick.middle.prevent.stop="closeTab(tab.tabId)"
          >
            <span class="tab-method mono" :class="methodColorClass(tab.request.method)">
              {{ tab.request.method }}
            </span>
            <span class="tab-title">{{ tab.request.name || "Untitled" }}</span>
            <span v-if="tab.dirty" class="tab-dirty" title="Unsaved changes">●</span>
            <button
              type="button"
              class="tab-close"
              title="Close Tab"
              @click.stop="closeTab(tab.tabId)"
            >
              ×
            </button>
          </div>
          <button
            type="button"
            class="tab-new"
            title="New Request Tab (Ctrl+T)"
            @click="openNewTab()"
          >
            +
          </button>
        </div>

        <!-- Request / Response Split -->
        <div
          v-if="activeTab"
          ref="splitAreaRef"
          class="split-area"
          :class="splitLayout"
          :style="splitGridStyle"
        >
          <RequestPane
            class="split-pane"
            :request="activeTab.request"
            :loading="activeTab.loading"
            :dirty="activeTab.dirty"
            @update:request="updateActiveRequest"
            @send="sendActiveRequest"
            @cancel="cancelActiveRequest"
            @save="saveActiveRequest"
            @export-curl="openExportCurl"
            @open-bench="showBenchModal = true"
          />
          <div
            class="resizer"
            :class="[
              splitLayout === 'horizontal' ? 'resizer-v' : 'resizer-h',
              { active: dragging === 'split' },
            ]"
            title="Drag to resize panes (double-click to reset 50/50)"
            @mousedown="startDrag('split', $event)"
            @dblclick="resetSplitRatio"
          />
          <ResponsePane
            class="split-pane"
            :response="activeTab.response"
            :loading="activeTab.loading"
            @save-body="saveResponseBody"
          />
        </div>
      </main>
    </div>

    <!-- Modals -->
    <EnvModal
      v-if="showEnvModal"
      :environments="workspace.environments"
      :active-env-id="workspace.activeEnvId"
      @save="handleEnvSave"
      @close="showEnvModal = false"
    />

    <CurlModal
      v-if="curlModal.open"
      :mode="curlModal.mode"
      :initial-value="curlModal.text"
      :error-msg="curlModal.error"
      @import="handleImportCurl"
      @close="curlModal.open = false"
    />

    <BenchModal
      v-if="showBenchModal && activeTab"
      :request="activeTab.request"
      :env-id="workspace.activeEnvId"
      @close="showBenchModal = false"
    />

    <OpenAPIModal
      v-if="openAPIModal.open"
      :loading="openAPIModal.loading"
      :error-msg="openAPIModal.error"
      @import-url="handleImportOpenAPIURL"
      @import-file="handleImportOpenAPIFile"
      @close="openAPIModal.open = false"
    />

    <CommandPalette
      v-if="showPalette"
      :collections="workspace.collections"
      :environments="workspace.environments"
      :active-env-id="workspace.activeEnvId"
      @select-request="openRequestInTab"
      @select-env="handleEnvSelect"
      @action="handlePaletteAction"
      @close="showPalette = false"
    />
  </div>
</template>

<style scoped>
.shell {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  overflow: hidden;
}
.topbar {
  height: 38px;
  min-height: 38px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px;
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
}
.tb-left,
.tb-right {
  display: flex;
  align-items: center;
  gap: 6px;
}
.tb-icon-btn {
  width: 28px;
  padding: 0;
  font-size: 14px;
}
.brand {
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.14em;
  padding-left: 4px;
}
.brand-mark {
  color: var(--accent);
}
.brand-sub {
  color: var(--text-muted);
  font-weight: 500;
}
.status-readout {
  font-size: 10px;
  color: var(--text-muted);
  padding: 0 8px;
  border-right: 1px solid var(--border);
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.env-picker {
  display: inline-flex;
}
.env-picker :deep(.env-select-btn) {
  border-right: none;
}
.workbench {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}
.main-col {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.tab-strip {
  height: 32px;
  min-height: 32px;
  display: flex;
  align-items: stretch;
  background: var(--bg-canvas);
  border-bottom: 1px solid var(--border);
  overflow-x: auto;
}
.req-tab {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px 0 10px;
  min-width: 120px;
  max-width: 220px;
  background: var(--bg-elevated);
  border-right: 1px solid var(--border);
  cursor: pointer;
  user-select: none;
}
.req-tab:hover {
  background: var(--bg-hover);
}
.req-tab.active {
  background: var(--bg-panel);
  box-shadow: inset 0 2px 0 var(--accent);
}
.tab-method {
  font-size: 10px;
  font-weight: 700;
}
.tab-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11px;
}
.tab-dirty {
  color: var(--m-post);
  font-size: 8px;
}
.tab-close {
  width: 18px;
  height: 18px;
  border: none;
  color: var(--text-muted);
  font-size: 13px;
  line-height: 1;
}
.tab-close:hover {
  color: var(--text-primary);
  background: var(--bg-active);
}
.tab-new {
  width: 32px;
  border: none;
  border-right: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 16px;
}
.tab-new:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}
.split-area {
  flex: 1;
  min-height: 0;
  display: grid;
  overflow: hidden;
}
.split-pane {
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}
.resizer {
  position: relative;
  background: var(--border);
  flex-shrink: 0;
  transition: background-color 0.1s ease;
}
.resizer-v {
  width: 5px;
  cursor: col-resize;
  border-left: 2px solid var(--bg-canvas);
  border-right: 2px solid var(--bg-canvas);
}
.resizer-h {
  height: 5px;
  cursor: row-resize;
  border-top: 2px solid var(--bg-canvas);
  border-bottom: 2px solid var(--bg-canvas);
}
.resizer:hover,
.resizer.active {
  background: var(--accent);
}
</style>
