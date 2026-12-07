<script setup lang="ts">
import { ref } from "vue";

defineProps<{
  loading: boolean;
  errorMsg: string;
}>();

const emit = defineEmits<{
  (e: "import-url", url: string): void;
  (e: "import-file"): void;
  (e: "close"): void;
}>();

const specUrl = ref("");
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-box">
      <div class="modal-header">
        <span>IMPORT OPENAPI 3.X / SWAGGER 2.0</span>
        <button type="button" class="btn btn-ghost" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <div v-if="errorMsg" class="oa-err mono">{{ errorMsg }}</div>
        <label class="oa-label">SPEC URL (JSON)</label>
        <div class="oa-row">
          <input
            v-model="specUrl"
            type="text"
            class="oa-input mono"
            placeholder="https://petstore3.swagger.io/api/v3/openapi.json"
            :disabled="loading"
            @keyup.enter="specUrl.trim() && emit('import-url', specUrl.trim())"
          />
          <button
            type="button"
            class="btn btn-primary"
            :disabled="loading || !specUrl.trim()"
            @click="emit('import-url', specUrl.trim())"
          >
            {{ loading ? "FETCHING..." : "FETCH URL" }}
          </button>
        </div>

        <div class="oa-divider">OR IMPORT FROM LOCAL FILE</div>

        <button
          type="button"
          class="btn oa-file-btn"
          :disabled="loading"
          @click="emit('import-file')"
        >
          SELECT LOCAL OPENAPI / POSTMAN / VECTR JSON FILE...
        </button>
      </div>

      <div class="modal-footer">
        <button type="button" class="btn" @click="emit('close')">CLOSE</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.oa-label {
  display: block;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  margin-bottom: 6px;
}
.oa-row {
  display: flex;
  gap: 6px;
}
.oa-input {
  flex: 1;
  height: 32px;
  padding: 0 10px;
  background: var(--bg-input);
  font-size: 12px;
}
.oa-divider {
  margin: 16px 0 10px;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  text-align: center;
}
.oa-file-btn {
  width: 100%;
  height: 34px;
}
.oa-err {
  margin-bottom: 10px;
  padding: 8px 10px;
  background: var(--st-5xx-bg);
  color: var(--st-5xx-fg);
  border: 1px solid var(--st-5xx-fg);
  font-size: 11px;
}
</style>
