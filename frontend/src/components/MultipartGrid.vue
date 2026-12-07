<script setup lang="ts">
import { api } from "../api";
import { createMultipartPart, type MultipartPart } from "../types";
import SharpSelect from "./SharpSelect.vue";

const props = defineProps<{
  modelValue: MultipartPart[];
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: MultipartPart[]): void;
}>();

const typeOptions = [
  { value: "text", label: "TEXT" },
  { value: "file", label: "FILE" },
];

function updateRow(idx: number, diff: Partial<MultipartPart>) {
  emit(
    "update:modelValue",
    props.modelValue.map((row, i) => (i === idx ? { ...row, ...diff } : row))
  );
}

function addRow() {
  emit("update:modelValue", [...props.modelValue, createMultipartPart()]);
}

function removeRow(idx: number) {
  emit(
    "update:modelValue",
    props.modelValue.filter((_, i) => i !== idx)
  );
}

async function browseFile(idx: number) {
  try {
    const path = await api.pickFile();
    if (path) {
      updateRow(idx, { value: path, type: "file" });
    }
  } catch {
    // User cancelled or unavailable
  }
}
</script>

<template>
  <div class="mp-wrap">
    <table class="mp-table">
      <thead>
        <tr>
          <th class="col-chk">ON</th>
          <th>FIELD</th>
          <th class="col-type">TYPE</th>
          <th>VALUE / FILE</th>
          <th class="col-act"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="modelValue.length === 0">
          <td colspan="5" class="mp-empty">
            No multipart fields. Click + ADD FIELD to add text or file parts.
          </td>
        </tr>
        <tr
          v-for="(row, idx) in modelValue"
          :key="row.id"
          :class="{ muted: !row.enabled }"
        >
          <td class="col-chk">
            <input
              type="checkbox"
              :checked="row.enabled"
              @change="
                updateRow(idx, {
                  enabled: ($event.target as HTMLInputElement).checked,
                })
              "
            />
          </td>
          <td>
            <input
              type="text"
              class="mp-input mono"
              placeholder="field_name"
              :value="row.key"
              @input="
                updateRow(idx, {
                  key: ($event.target as HTMLInputElement).value,
                })
              "
            />
          </td>
          <td class="col-type">
            <SharpSelect
              class="mp-select-wrap"
              trigger-class="mp-select-btn"
              :model-value="row.type"
              :options="typeOptions"
              @update:model-value="
                updateRow(idx, { type: $event as 'text' | 'file', value: '' })
              "
            />
          </td>
          <td>
            <div v-if="row.type === 'file'" class="mp-file-cell">
              <input
                type="text"
                class="mp-input mono"
                placeholder="/path/to/file"
                :value="row.value"
                @input="
                  updateRow(idx, {
                    value: ($event.target as HTMLInputElement).value,
                  })
                "
              />
              <button
                type="button"
                class="btn mp-browse"
                @click="browseFile(idx)"
              >
                BROWSE
              </button>
            </div>
            <input
              v-else
              type="text"
              class="mp-input mono"
              placeholder="value"
              :value="row.value"
              @input="
                updateRow(idx, {
                  value: ($event.target as HTMLInputElement).value,
                })
              "
            />
          </td>
          <td class="col-act">
            <button
              type="button"
              class="mp-del"
              title="Remove field"
              @click="removeRow(idx)"
            >
              ×
            </button>
          </td>
        </tr>
      </tbody>
    </table>
    <div class="mp-footer">
      <button type="button" class="btn" @click="addRow">+ ADD FIELD</button>
    </div>
  </div>
</template>

<style scoped>
.mp-wrap {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: auto;
}
.mp-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}
.mp-table th {
  text-align: left;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 6px 8px;
}
.mp-table td {
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 0;
  vertical-align: middle;
}
.mp-table tr.muted .mp-input {
  opacity: 0.45;
}
.mp-table .col-chk {
  width: 38px;
  text-align: center;
}
.mp-table .col-type {
  width: 88px;
}
.mp-table .col-act {
  width: 32px;
  text-align: center;
}
.mp-input {
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border: none;
  background: transparent;
  font-size: 12px;
}
.mp-input:focus {
  background: var(--bg-input);
  box-shadow: inset 0 0 0 1px var(--border-focus);
}
.mp-select-wrap {
  width: 100%;
}
.mp-select-wrap :deep(.mp-select-btn) {
  height: 30px;
  border: none;
  background: var(--bg-elevated);
}
.mp-file-cell {
  display: flex;
  align-items: center;
}
.mp-browse {
  height: 30px;
  border: none;
  border-left: 1px solid var(--border);
  padding: 0 8px;
  font-size: 10px;
}
.mp-del {
  width: 100%;
  height: 30px;
  border: none;
  color: var(--text-muted);
  font-size: 15px;
}
.mp-del:hover {
  color: var(--danger);
  background: var(--bg-hover);
}
.mp-empty {
  padding: 16px 10px !important;
  color: var(--text-muted);
  text-align: center;
  font-size: 11px;
}
.mp-footer {
  padding: 8px;
  border-top: 1px solid var(--border);
  background: var(--bg-panel);
}
</style>
