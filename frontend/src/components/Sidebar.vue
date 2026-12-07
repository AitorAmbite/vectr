<script setup lang="ts">
import { computed, ref } from "vue";
import {
  methodColorClass,
  shortMethod,
  type Collection,
  type HistoryEntry,
  type RequestSpec,
} from "../types";
import { formatDuration, statusCategory } from "../utils/format";

const props = defineProps<{
  collections: Collection[];
  history: HistoryEntry[];
  activeRequestId: string;
}>();

const emit = defineEmits<{
  (e: "select-request", req: RequestSpec): void;
  (e: "new-collection", name: string): void;
  (e: "rename-collection", id: string, name: string): void;
  (e: "delete-collection", id: string): void;
  (e: "new-request", collectionId: string): void;
  (e: "duplicate-request", collectionId: string, requestId: string): void;
  (e: "delete-request", collectionId: string, requestId: string): void;
  (e: "import-collections"): void;
  (e: "export-collections", collectionId: string): void;
  (e: "clear-history"): void;
}>();

const mode = ref<"collections" | "history">("collections");
const query = ref("");
const collapsed = ref<Record<string, boolean>>({});
const folderExpanded = ref<Record<string, boolean>>({});
const addingCol = ref(false);
const newColName = ref("");
const renamingColId = ref<string | null>(null);
const renameColDraft = ref("");

interface FolderGroup {
  name: string;
  requests: RequestSpec[];
}

interface GroupedCollection {
  collection: Collection;
  rootRequests: RequestSpec[];
  folders: FolderGroup[];
  totalCount: number;
}

const groupedCollections = computed<GroupedCollection[]>(() => {
  const q = query.value.trim().toLowerCase();
  const out: GroupedCollection[] = [];

  for (const col of props.collections) {
    const colMatches = q !== "" && col.name.toLowerCase().includes(q);
    const matchingReqs = !q || colMatches
      ? col.requests
      : col.requests.filter(
          (r) =>
            r.name.toLowerCase().includes(q) ||
            r.url.toLowerCase().includes(q) ||
            r.method.toLowerCase().includes(q) ||
            (r.folder && r.folder.toLowerCase().includes(q))
        );

    if (q && !colMatches && matchingReqs.length === 0) continue;

    const rootRequests: RequestSpec[] = [];
    const byFolder = new Map<string, RequestSpec[]>();
    for (const r of matchingReqs) {
      const f = (r.folder || "").trim();
      if (!f) {
        rootRequests.push(r);
      } else {
        const list = byFolder.get(f);
        if (list) list.push(r);
        else byFolder.set(f, [r]);
      }
    }

    const folders: FolderGroup[] = Array.from(byFolder.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([name, requests]) => ({ name, requests }));

    out.push({
      collection: col,
      rootRequests,
      folders,
      totalCount: matchingReqs.length,
    });
  }
  return out;
});

function folderKey(colId: string, folderName: string): string {
  return `${colId}::${folderName}`;
}

function isFolderOpen(colId: string, folderName: string, totalInCol: number): boolean {
  if (query.value.trim() !== "") return true;
  const k = folderKey(colId, folderName);
  if (k in folderExpanded.value) return folderExpanded.value[k];
  // Auto-collapse folders for large specs (>20 endpoints) so the sidebar stays clean
  return totalInCol <= 20;
}

function toggleFolder(colId: string, folderName: string, totalInCol: number) {
  const k = folderKey(colId, folderName);
  folderExpanded.value[k] = !isFolderOpen(colId, folderName, totalInCol);
}

const filteredHistory = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return props.history;
  return props.history.filter(
    (h) =>
      h.url.toLowerCase().includes(q) ||
      h.method.toLowerCase().includes(q) ||
      String(h.statusCode).includes(q)
  );
});

function toggleCol(id: string) {
  collapsed.value[id] = !collapsed.value[id];
}

function submitNewCollection() {
  const name = newColName.value.trim();
  if (!name) return;
  emit("new-collection", name.toUpperCase());
  newColName.value = "";
  addingCol.value = false;
}

function startRenameCol(col: Collection) {
  renamingColId.value = col.id;
  renameColDraft.value = col.name;
}

function commitRenameCol() {
  if (!renamingColId.value) return;
  const trimmed = renameColDraft.value.trim();
  if (trimmed) {
    emit("rename-collection", renamingColId.value, trimmed.toUpperCase());
  }
  renamingColId.value = null;
}

function cancelRenameCol() {
  renamingColId.value = null;
}
</script>

<template>
  <aside class="sidebar">
    <div class="sb-tabs">
      <button
        type="button"
        class="sb-tab"
        :class="{ active: mode === 'collections' }"
        @click="mode = 'collections'"
      >
        COLLECTIONS
      </button>
      <button
        type="button"
        class="sb-tab"
        :class="{ active: mode === 'history' }"
        @click="mode = 'history'"
      >
        HISTORY ({{ history.length }})
      </button>
    </div>

    <div class="sb-search">
      <input
        v-model="query"
        type="text"
        class="sb-search-input mono"
        placeholder="FILTER..."
      />
      <button
        v-if="mode === 'history'"
        type="button"
        class="btn sb-add-btn"
        title="Clear History"
        :disabled="history.length === 0"
        @click="emit('clear-history')"
      >
        CLEAR
      </button>
    </div>

    <div v-if="mode === 'collections'" class="sb-col-actions">
      <button
        type="button"
        class="btn sb-col-btn"
        title="New Collection"
        @click="addingCol = !addingCol"
      >
        + COL
      </button>
      <button
        type="button"
        class="btn sb-col-btn"
        title="Import Collections (VECTR / Postman v2.1 JSON)"
        @click="emit('import-collections')"
      >
        IMPORT
      </button>
      <button
        type="button"
        class="btn sb-col-btn"
        title="Export All Collections (JSON)"
        :disabled="collections.length === 0"
        @click="emit('export-collections', '')"
      >
        EXPORT
      </button>
    </div>

    <div v-if="addingCol && mode === 'collections'" class="sb-new-col">
      <input
        v-model="newColName"
        type="text"
        class="sb-search-input mono"
        placeholder="COLLECTION NAME"
        @keyup.enter="submitNewCollection"
        @keyup.esc="addingCol = false"
      />
      <button type="button" class="btn btn-primary" @click="submitNewCollection">
        OK
      </button>
    </div>

    <div class="sb-list">
      <template v-if="mode === 'collections'">
        <div v-if="groupedCollections.length === 0" class="sb-empty">
          NO COLLECTIONS FOUND
        </div>
        <div
          v-for="entry in groupedCollections"
          :key="entry.collection.id"
          class="col-block"
        >
          <div class="col-header" @click="toggleCol(entry.collection.id)">
            <span class="col-caret mono">{{ collapsed[entry.collection.id] ? "+" : "-" }}</span>
            <input
              v-if="renamingColId === entry.collection.id"
              v-model="renameColDraft"
              type="text"
              class="col-rename-input mono"
              autofocus
              @click.stop
              @keyup.enter="commitRenameCol"
              @keyup.esc="cancelRenameCol"
              @blur="commitRenameCol"
            />
            <span
              v-else
              class="col-title"
              title="Double-click to rename"
              @dblclick.stop="startRenameCol(entry.collection)"
            >
              {{ entry.collection.name }}
            </span>
            <span class="col-count mono">{{ entry.totalCount }}</span>
            <button
              type="button"
              class="col-act"
              title="Rename Collection"
              @click.stop="startRenameCol(entry.collection)"
            >
              ✎
            </button>
            <button
              type="button"
              class="col-act"
              title="Add Request"
              @click.stop="emit('new-request', entry.collection.id)"
            >
              +
            </button>
            <button
              type="button"
              class="col-act col-del"
              title="Delete Collection"
              @click.stop="emit('delete-collection', entry.collection.id)"
            >
              ×
            </button>
          </div>
          <div v-if="!collapsed[entry.collection.id]" class="col-items">
            <!-- Ungrouped root requests -->
            <div
              v-for="req in entry.rootRequests"
              :key="req.id"
              class="req-row"
              :class="{ active: req.id === activeRequestId }"
              @click="emit('select-request', req)"
            >
              <span class="req-method mono" :class="methodColorClass(req.method)">
                {{ shortMethod(req.method) }}
              </span>
              <span class="req-name" :title="req.name">{{ req.name }}</span>
              <button
                type="button"
                class="req-act"
                title="Duplicate Request"
                @click.stop="emit('duplicate-request', entry.collection.id, req.id)"
              >
                ⧉
              </button>
              <button
                type="button"
                class="req-act req-del"
                title="Delete Request"
                @click.stop="emit('delete-request', entry.collection.id, req.id)"
              >
                ×
              </button>
            </div>

            <!-- Collapsible 1-level folders -->
            <div
              v-for="grp in entry.folders"
              :key="grp.name"
              class="folder-block"
            >
              <div
                class="folder-header"
                @click="toggleFolder(entry.collection.id, grp.name, entry.collection.requests.length)"
              >
                <span class="col-caret mono">
                  {{ isFolderOpen(entry.collection.id, grp.name, entry.collection.requests.length) ? "-" : "+" }}
                </span>
                <span class="folder-title mono">{{ grp.name }}</span>
                <span class="col-count mono">{{ grp.requests.length }}</span>
              </div>
              <div
                v-if="isFolderOpen(entry.collection.id, grp.name, entry.collection.requests.length)"
                class="folder-items"
              >
                <div
                  v-for="req in grp.requests"
                  :key="req.id"
                  class="req-row req-row-nested"
                  :class="{ active: req.id === activeRequestId }"
                  @click="emit('select-request', req)"
                >
                  <span class="req-method mono" :class="methodColorClass(req.method)">
                    {{ shortMethod(req.method) }}
                  </span>
                  <span class="req-name" :title="req.name">{{ req.name }}</span>
                  <button
                    type="button"
                    class="req-act"
                    title="Duplicate Request"
                    @click.stop="emit('duplicate-request', entry.collection.id, req.id)"
                  >
                    ⧉
                  </button>
                  <button
                    type="button"
                    class="req-act req-del"
                    title="Delete Request"
                    @click.stop="emit('delete-request', entry.collection.id, req.id)"
                  >
                    ×
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>

      <template v-else>
        <div v-if="filteredHistory.length === 0" class="sb-empty">
          NO HISTORY YET
        </div>
        <div
          v-for="item in filteredHistory"
          :key="item.id"
          class="hist-row"
          @click="emit('select-request', item.request)"
        >
          <div class="hist-top">
            <span class="req-method mono" :class="methodColorClass(item.method)">
              {{ item.method }}
            </span>
            <span
              v-if="item.statusCode > 0"
              class="hist-status mono"
              :class="statusCategory(item.statusCode)"
            >
              {{ item.statusCode }}
            </span>
            <span v-else class="hist-status mono st-err">ERR</span>
            <span class="hist-time mono">{{ formatDuration(item.durationMs) }}</span>
          </div>
          <div class="hist-url mono" :title="item.url">{{ item.url }}</div>
        </div>
      </template>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  width: var(--sidebar-width, 268px);
  min-width: 180px;
  max-width: 520px;
  flex-shrink: 0;
  background: var(--bg-panel);
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
}
.sb-tabs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.sb-tab {
  height: 32px;
  border: none;
  border-right: 1px solid var(--border);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}
.sb-tab:last-child {
  border-right: none;
}
.sb-tab.active {
  background: var(--bg-panel);
  color: var(--text-primary);
  box-shadow: inset 0 -2px 0 var(--accent);
}
.sb-search {
  display: flex;
  gap: 4px;
  padding: 6px;
  border-bottom: 1px solid var(--border);
}
.sb-search-input {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  background: var(--bg-input);
  font-size: 11px;
}
.sb-add-btn {
  padding: 0 8px;
}
.sb-col-actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  padding: 0 6px 6px;
  border-bottom: 1px solid var(--border);
}
.sb-col-btn {
  height: 24px;
  padding: 0 4px;
  font-size: 10px;
}
.col-rename-input {
  flex: 1;
  min-width: 0;
  height: 22px;
  padding: 0 6px;
  background: var(--bg-input);
  border: 1px solid var(--border-focus);
  font-size: 11px;
  font-weight: 700;
}
.sb-new-col {
  display: flex;
  gap: 4px;
  padding: 6px;
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
}
.sb-list {
  flex: 1;
  overflow-y: auto;
}
.sb-empty {
  padding: 24px 12px;
  text-align: center;
  font-size: 10px;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}
.col-block {
  border-bottom: 1px solid var(--border);
}
.col-header {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 6px 0 8px;
  background: var(--bg-elevated);
  cursor: pointer;
  user-select: none;
}
.col-header:hover {
  background: var(--bg-hover);
}
.col-caret {
  width: 12px;
  text-align: center;
  color: var(--text-muted);
}
.col-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
}
.col-count {
  font-size: 10px;
  color: var(--text-muted);
}
.col-act {
  width: 20px;
  height: 20px;
  border: none;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 1;
}
.col-act:hover {
  color: var(--text-primary);
  background: var(--bg-active);
}
.col-del:hover {
  color: var(--danger);
}
.req-row {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 30px;
  padding: 0 6px 0 12px;
  border-top: 1px solid var(--border);
  cursor: pointer;
}
.req-row-nested {
  padding-left: 22px;
}
.folder-header {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 27px;
  padding: 0 10px 0 14px;
  border-top: 1px solid var(--border);
  background: var(--bg-canvas);
  cursor: pointer;
  user-select: none;
}
.folder-header:hover {
  background: var(--bg-hover);
}
.folder-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--text-secondary);
}
.req-row:hover {
  background: var(--bg-hover);
}
.req-row.active {
  background: var(--bg-active);
  box-shadow: inset 3px 0 0 var(--accent);
}
.req-method {
  width: 38px;
  font-size: 10px;
  font-weight: 700;
  flex-shrink: 0;
}
.req-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
}
.req-act {
  opacity: 0;
  width: 20px;
  height: 20px;
  border: none;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 1;
}
.req-row:hover .req-act {
  opacity: 1;
}
.req-act:hover {
  color: var(--text-primary);
  background: var(--bg-active);
}
.req-del:hover {
  color: var(--danger);
}
.hist-row {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
}
.hist-row:hover {
  background: var(--bg-hover);
}
.hist-top {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 3px;
}
.hist-status {
  padding: 1px 5px;
  font-size: 10px;
  font-weight: 700;
  border: 1px solid transparent;
}
.hist-time {
  margin-left: auto;
  font-size: 10px;
  color: var(--text-muted);
}
.hist-url {
  font-size: 11px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
