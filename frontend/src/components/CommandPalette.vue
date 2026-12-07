<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import {
  methodColorClass,
  shortMethod,
  type Collection,
  type Environment,
  type RequestSpec,
} from "../types";

export interface PaletteAction {
  id: string;
  kind: "request" | "env" | "action";
  label: string;
  meta: string;
  badge?: string;
  badgeClass?: string;
  request?: RequestSpec;
  envId?: string;
}

const props = defineProps<{
  collections: Collection[];
  environments: Environment[];
  activeEnvId: string;
}>();

const emit = defineEmits<{
  (e: "select-request", req: RequestSpec): void;
  (e: "select-env", envId: string): void;
  (e: "action", actionId: string): void;
  (e: "close"): void;
}>();

const query = ref("");
const activeIdx = ref(0);
const inputRef = ref<HTMLInputElement | null>(null);

const allItems = computed<PaletteAction[]>(() => {
  const list: PaletteAction[] = [];

  for (const col of props.collections) {
    for (const req of col.requests) {
      list.push({
        id: `req:${req.id}`,
        kind: "request",
        label: req.name || req.url,
        meta: req.folder
          ? `${col.name} / ${req.folder} · ${req.url}`
          : `${col.name} · ${req.url}`,
        badge: shortMethod(req.method),
        badgeClass: methodColorClass(req.method),
        request: req,
      });
    }
  }

  for (const env of props.environments) {
    list.push({
      id: `env:${env.id}`,
      kind: "env",
      label: `Switch Environment: ${env.name}`,
      meta: env.id === props.activeEnvId ? "ACTIVE" : `${env.variables.length} vars`,
      badge: "ENV",
      envId: env.id,
    });
  }

  const actions: Array<[string, string, string]> = [
    ["new-tab", "New Request Tab", "Ctrl+T"],
    ["send", "Send Active Request", "Ctrl+Enter"],
    ["bench", "Run Load Benchmark (BENCH)", "Load Test"],
    ["import-openapi", "Import OpenAPI / Swagger 3.x", "URL / File"],
    ["import-curl", "Import cURL Command", "Paste cURL"],
    ["export-curl", "Export Active Request as cURL", "Copy"],
    ["import-collections", "Import Collections (JSON)", "VECTR / Postman"],
    ["export-collections", "Export Collections (JSON)", "Backup"],
    ["manage-env", "Manage Environments & Variables", "Modal"],
    ["toggle-split", "Toggle Split Layout (H / V)", "View"],
    ["toggle-theme", "Cycle Theme (Dark / Light / Terminal / Coquette)", "Theme"],
  ];

  for (const [id, label, meta] of actions) {
    list.push({ id, kind: "action", label, meta, badge: "CMD" });
  }

  return list;
});

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return allItems.value.slice(0, 30);
  return allItems.value
    .filter(
      (item) =>
        item.label.toLowerCase().includes(q) ||
        item.meta.toLowerCase().includes(q) ||
        (item.badge && item.badge.toLowerCase().includes(q))
    )
    .slice(0, 30);
});

watch(filtered, () => {
  activeIdx.value = 0;
});

function execute(item: PaletteAction) {
  if (item.kind === "request" && item.request) {
    emit("select-request", item.request);
  } else if (item.kind === "env" && item.envId !== undefined) {
    emit("select-env", item.envId);
  } else {
    emit("action", item.id);
  }
  emit("close");
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === "ArrowDown") {
    e.preventDefault();
    if (filtered.value.length > 0) {
      activeIdx.value = (activeIdx.value + 1) % filtered.value.length;
    }
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    if (filtered.value.length > 0) {
      activeIdx.value =
        (activeIdx.value - 1 + filtered.value.length) % filtered.value.length;
    }
  } else if (e.key === "Enter") {
    e.preventDefault();
    const item = filtered.value[activeIdx.value];
    if (item) execute(item);
  } else if (e.key === "Escape") {
    e.preventDefault();
    emit("close");
  }
}

onMounted(async () => {
  await nextTick();
  inputRef.value?.focus();
});
</script>

<template>
  <div class="modal-backdrop palette-backdrop" @click.self="emit('close')">
    <div class="modal-box palette-box" @keydown="onKeydown">
      <div class="palette-input-row">
        <span class="palette-prompt mono">&gt;</span>
        <input
          ref="inputRef"
          v-model="query"
          type="text"
          class="palette-input mono"
          placeholder="Search requests, environments, or commands..."
        />
        <kbd class="palette-esc mono">ESC</kbd>
      </div>

      <div class="palette-list">
        <div v-if="filtered.length === 0" class="palette-empty mono">
          NO MATCHING COMMANDS
        </div>
        <button
          v-for="(item, idx) in filtered"
          :key="item.id"
          type="button"
          class="palette-item"
          :class="{ active: idx === activeIdx }"
          @mouseenter="activeIdx = idx"
          @click="execute(item)"
        >
          <span class="pal-badge mono" :class="item.badgeClass || 'pal-cmd'">
            {{ item.badge }}
          </span>
          <span class="pal-label">{{ item.label }}</span>
          <span class="pal-meta mono">{{ item.meta }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.palette-backdrop {
  align-items: flex-start;
  padding-top: 12vh;
}
.palette-box {
  width: min(620px, 92vw);
  max-height: 62vh;
}
.palette-input-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  height: 42px;
  background: var(--bg-input);
  border-bottom: 1px solid var(--border-strong);
}
.palette-prompt {
  color: var(--accent);
  font-weight: 700;
}
.palette-input {
  flex: 1;
  height: 100%;
  border: none;
  font-size: 13px;
}
.palette-esc {
  font-size: 10px;
  padding: 2px 5px;
  border: 1px solid var(--border);
  color: var(--text-muted);
}
.palette-list {
  overflow-y: auto;
  flex: 1;
}
.palette-empty {
  padding: 24px;
  text-align: center;
  font-size: 11px;
  color: var(--text-muted);
}
.palette-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  height: 34px;
  padding: 0 12px;
  border: none;
  border-bottom: 1px solid var(--border);
  text-align: left;
}
.palette-item.active {
  background: var(--bg-active);
  box-shadow: inset 3px 0 0 var(--accent);
}
.pal-badge {
  width: 40px;
  font-size: 10px;
  font-weight: 700;
  flex-shrink: 0;
}
.pal-cmd {
  color: var(--text-muted);
}
.pal-label {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
.pal-meta {
  margin-left: auto;
  font-size: 10px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 240px;
}
</style>
