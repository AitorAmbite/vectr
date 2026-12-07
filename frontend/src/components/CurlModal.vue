<script setup lang="ts">
import { ref } from "vue";

const props = defineProps<{
  mode: "import" | "export";
  initialValue: string;
  errorMsg?: string;
}>();

const emit = defineEmits<{
  (e: "import", raw: string): void;
  (e: "close"): void;
}>();

const text = ref(props.initialValue);
const copied = ref(false);

async function copyCurl() {
  try {
    await navigator.clipboard.writeText(text.value);
    copied.value = true;
    setTimeout(() => (copied.value = false), 1400);
  } catch {
    // Clipboard unavailable
  }
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-box">
      <div class="modal-header">
        <span>{{ mode === "import" ? "IMPORT CURL COMMAND" : "EXPORT CURL COMMAND" }}</span>
        <button type="button" class="btn btn-ghost" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <div v-if="errorMsg" class="curl-err mono">{{ errorMsg }}</div>
        <textarea
          v-model="text"
          class="curl-area mono"
          :readonly="mode === 'export'"
          spellcheck="false"
          placeholder="curl -X POST 'https://api.example.com/v1/items' -H 'Authorization: Bearer token' -d '{&quot;name&quot;:&quot;test&quot;}'"
        />
      </div>

      <div class="modal-footer">
        <button type="button" class="btn" @click="emit('close')">CLOSE</button>
        <button
          v-if="mode === 'export'"
          type="button"
          class="btn btn-primary"
          @click="copyCurl"
        >
          {{ copied ? "COPIED" : "COPY COMMAND" }}
        </button>
        <button
          v-else
          type="button"
          class="btn btn-primary"
          :disabled="!text.trim()"
          @click="emit('import', text)"
        >
          IMPORT REQUEST
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.curl-area {
  width: 100%;
  height: 220px;
  resize: vertical;
  padding: 10px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 12px;
  line-height: 1.5;
}
.curl-err {
  margin-bottom: 10px;
  padding: 8px 10px;
  background: var(--st-5xx-bg);
  color: var(--st-5xx-fg);
  border: 1px solid var(--st-5xx-fg);
  font-size: 11px;
}
</style>
