<script setup lang="ts">
import { createKV, type KeyValue } from "../types";

const props = withDefaults(
  defineProps<{
    modelValue: KeyValue[];
    keyPlaceholder?: string;
    valuePlaceholder?: string;
    emptyHint?: string;
  }>(),
  {
    keyPlaceholder: "KEY",
    valuePlaceholder: "VALUE",
    emptyHint: "No entries configured.",
  }
);

const emit = defineEmits<{
  (e: "update:modelValue", value: KeyValue[]): void;
}>();

function updateRow(idx: number, patch: Partial<KeyValue>) {
  const next = props.modelValue.map((row, i) =>
    i === idx ? { ...row, ...patch } : row
  );
  emit("update:modelValue", next);
}

function addRow() {
  emit("update:modelValue", [...props.modelValue, createKV()]);
}

function removeRow(idx: number) {
  emit(
    "update:modelValue",
    props.modelValue.filter((_, i) => i !== idx)
  );
}
</script>

<template>
  <div class="kv-wrap">
    <table class="kv-table">
      <thead>
        <tr>
          <th class="col-chk">ON</th>
          <th>{{ keyPlaceholder }}</th>
          <th>{{ valuePlaceholder }}</th>
          <th class="col-act"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="modelValue.length === 0">
          <td colspan="4" class="kv-empty">{{ emptyHint }}</td>
        </tr>
        <tr v-for="(row, idx) in modelValue" :key="row.id" :class="{ muted: !row.enabled }">
          <td class="col-chk">
            <input
              type="checkbox"
              :checked="row.enabled"
              @change="updateRow(idx, { enabled: ($event.target as HTMLInputElement).checked })"
            />
          </td>
          <td>
            <input
              type="text"
              class="kv-input mono"
              :value="row.key"
              :placeholder="keyPlaceholder"
              @input="updateRow(idx, { key: ($event.target as HTMLInputElement).value })"
            />
          </td>
          <td>
            <input
              type="text"
              class="kv-input mono"
              :value="row.value"
              :placeholder="valuePlaceholder"
              @input="updateRow(idx, { value: ($event.target as HTMLInputElement).value })"
            />
          </td>
          <td class="col-act">
            <button
              type="button"
              class="kv-del"
              title="Remove row"
              @click="removeRow(idx)"
            >
              ×
            </button>
          </td>
        </tr>
      </tbody>
    </table>
    <div class="kv-footer">
      <button type="button" class="btn" @click="addRow">+ ADD ROW</button>
    </div>
  </div>
</template>

<style scoped>
.kv-wrap {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: auto;
}
.kv-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}
.kv-table th {
  text-align: left;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--text-muted);
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 6px 8px;
}
.kv-table th:last-child {
  border-right: none;
}
.kv-table td {
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 0;
  vertical-align: middle;
}
.kv-table td:last-child {
  border-right: none;
}
.kv-table tr.muted .kv-input {
  opacity: 0.45;
}
.col-chk {
  width: 38px;
  text-align: center;
}
.col-act {
  width: 32px;
  text-align: center;
}
.kv-input {
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border: none;
  background: transparent;
  font-size: 12px;
}
.kv-input:focus {
  background: var(--bg-input);
  box-shadow: inset 0 0 0 1px var(--border-focus);
}
.kv-del {
  width: 100%;
  height: 30px;
  border: none;
  color: var(--text-muted);
  font-size: 15px;
}
.kv-del:hover {
  color: var(--danger);
  background: var(--bg-hover);
}
.kv-empty {
  padding: 16px 10px !important;
  color: var(--text-muted);
  text-align: center;
  font-size: 11px;
}
.kv-footer {
  padding: 8px;
  border-top: 1px solid var(--border);
  background: var(--bg-panel);
}
</style>
