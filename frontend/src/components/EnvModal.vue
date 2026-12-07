<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { createKV, uid, type Environment, type KeyValue } from "../types";
import KeyValueGrid from "./KeyValueGrid.vue";

const props = defineProps<{
  environments: Environment[];
  activeEnvId: string;
}>();

const emit = defineEmits<{
  (e: "save", envs: Environment[], activeEnvId: string): void;
  (e: "close"): void;
}>();

const draft = ref<Environment[]>(
  JSON.parse(JSON.stringify(props.environments)) as Environment[]
);
const selectedId = ref<string>(
  props.activeEnvId || draft.value[0]?.id || ""
);

watch(
  () => draft.value.length,
  () => {
    if (!draft.value.some((e) => e.id === selectedId.value)) {
      selectedId.value = draft.value[0]?.id || "";
    }
  }
);

const selectedEnv = computed(() =>
  draft.value.find((e) => e.id === selectedId.value)
);

function addEnv() {
  const created: Environment = {
    id: uid("env"),
    name: `ENV ${draft.value.length + 1}`,
    variables: [createKV("base_url", "https://api.example.com")],
  };
  draft.value.push(created);
  selectedId.value = created.id;
}

function removeEnv(id: string) {
  draft.value = draft.value.filter((e) => e.id !== id);
}

function updateVars(vars: KeyValue[]) {
  if (!selectedEnv.value) return;
  selectedEnv.value.variables = vars;
}

function handleSave() {
  emit("save", draft.value, selectedId.value);
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-box env-modal">
      <div class="modal-header">
        <span>ENVIRONMENTS // VARIABLES</span>
        <button type="button" class="btn btn-ghost" @click="emit('close')">×</button>
      </div>

      <div class="env-body">
        <div class="env-list">
          <button
            v-for="env in draft"
            :key="env.id"
            type="button"
            class="env-item"
            :class="{ active: env.id === selectedId }"
            @click="selectedId = env.id"
          >
            <span class="env-name">{{ env.name }}</span>
            <span
              class="env-del"
              title="Delete Environment"
              @click.stop="removeEnv(env.id)"
            >
              ×
            </span>
          </button>
          <button type="button" class="btn env-add" @click="addEnv">
            + NEW ENV
          </button>
        </div>

        <div class="env-editor">
          <template v-if="selectedEnv">
            <div class="env-name-bar">
              <label class="env-lbl">NAME</label>
              <input
                v-model="selectedEnv.name"
                type="text"
                class="env-name-input mono"
              />
            </div>
            <div class="env-grid">
              <KeyValueGrid
                :model-value="selectedEnv.variables"
                key-placeholder="VARIABLE"
                value-placeholder="VALUE"
                empty-hint="Define variables like base_url or api_token, then reference them as {{base_url}}."
                @update:model-value="updateVars"
              />
            </div>
          </template>
          <div v-else class="env-empty">
            NO ENVIRONMENT SELECTED
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button type="button" class="btn" @click="emit('close')">CANCEL</button>
        <button type="button" class="btn btn-primary" @click="handleSave">
          APPLY &amp; SAVE
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.env-modal {
  width: min(760px, 94vw);
  height: 520px;
}
.env-body {
  flex: 1;
  display: grid;
  grid-template-columns: 200px 1fr;
  min-height: 0;
  overflow: hidden;
}
.env-list {
  border-right: 1px solid var(--border);
  background: var(--bg-elevated);
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}
.env-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 34px;
  padding: 0 10px;
  border: none;
  border-bottom: 1px solid var(--border);
  text-align: left;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
}
.env-item:hover {
  background: var(--bg-hover);
}
.env-item.active {
  background: var(--bg-panel);
  box-shadow: inset 3px 0 0 var(--accent);
}
.env-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.env-del {
  color: var(--text-muted);
  padding: 0 4px;
}
.env-del:hover {
  color: var(--danger);
}
.env-add {
  margin: 8px;
}
.env-editor {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}
.env-name-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.env-lbl {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}
.env-name-input {
  flex: 1;
  height: 28px;
  padding: 0 8px;
  background: var(--bg-input);
}
.env-grid {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
.env-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  font-size: 11px;
}
</style>
