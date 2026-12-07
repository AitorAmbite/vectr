<script setup lang="ts">
import { computed, ref } from "vue";
import {
  HTTP_METHODS,
  methodColorClass,
  type RequestSpec,
} from "../types";
import { tryPrettyJson } from "../utils/format";
import KeyValueGrid from "./KeyValueGrid.vue";
import MultipartGrid from "./MultipartGrid.vue";
import SharpSelect from "./SharpSelect.vue";

const methodOptions = HTTP_METHODS.map((m) => ({
  value: m,
  label: m,
  cls: methodColorClass(m),
}));

const authTypeOptions = [
  { value: "none", label: "NONE" },
  { value: "bearer", label: "BEARER TOKEN" },
  { value: "basic", label: "BASIC AUTH" },
  { value: "apikey", label: "API KEY" },
];

const apiKeyInOptions = [
  { value: "header", label: "HEADER" },
  { value: "query", label: "QUERY PARAM" },
];

const props = defineProps<{
  request: RequestSpec;
  loading: boolean;
  dirty: boolean;
}>();

const emit = defineEmits<{
  (e: "update:request", req: RequestSpec): void;
  (e: "send"): void;
  (e: "cancel"): void;
  (e: "save"): void;
  (e: "export-curl"): void;
  (e: "open-bench"): void;
}>();

const activeTab = ref<"params" | "headers" | "body" | "auth" | "options">(
  "params"
);

const enabledParamsCount = computed(
  () => props.request.params.filter((p) => p.enabled && p.key.trim()).length
);
const enabledHeadersCount = computed(
  () => props.request.headers.filter((h) => h.enabled && h.key.trim()).length
);

const jsonStatus = computed(() => {
  if (props.request.body.type !== "json" || !props.request.body.content.trim()) {
    return null;
  }
  return tryPrettyJson(props.request.body.content);
});

function patch(partial: Partial<RequestSpec>) {
  emit("update:request", { ...props.request, ...partial });
}

function formatJsonBody() {
  const res = tryPrettyJson(props.request.body.content);
  if (res.isJson) {
    patch({ body: { ...props.request.body, content: res.formatted } });
  }
}
</script>

<template>
  <section class="req-pane">
    <!-- Name & Action Header -->
    <div class="req-meta-bar">
      <input
        type="text"
        class="req-title-input"
        :value="request.name"
        placeholder="Request Name"
        @input="patch({ name: ($event.target as HTMLInputElement).value })"
      />
      <span v-if="dirty" class="dirty-badge mono">UNSAVED</span>
      <button type="button" class="btn" title="Load Test / Benchmark" @click="emit('open-bench')">
        BENCH
      </button>
      <button type="button" class="btn" title="Export as cURL" @click="emit('export-curl')">
        CURL
      </button>
      <button type="button" class="btn" title="Save (Ctrl+S)" @click="emit('save')">
        SAVE
      </button>
    </div>

    <!-- Unified Method + URL + Send Bar -->
    <div class="url-bar">
      <SharpSelect
        class="method-select-wrap"
        trigger-class="method-select-btn"
        :model-value="request.method"
        :options="methodOptions"
        @update:model-value="patch({ method: $event })"
      />
      <input
        type="text"
        class="url-input mono"
        :value="request.url"
        placeholder="https://api.example.com/v1/resource  (supports {{variables}})"
        @input="patch({ url: ($event.target as HTMLInputElement).value })"
        @keyup.enter="emit('send')"
      />
      <button
        v-if="!loading"
        type="button"
        class="btn btn-primary send-btn"
        title="Send Request (Ctrl+Enter)"
        @click="emit('send')"
      >
        SEND
      </button>
      <button
        v-else
        type="button"
        class="btn btn-danger send-btn"
        @click="emit('cancel')"
      >
        ABORT
      </button>
    </div>

    <!-- Request Sub-Tabs -->
    <div class="sub-tabs">
      <button
        type="button"
        class="sub-tab"
        :class="{ active: activeTab === 'params' }"
        @click="activeTab = 'params'"
      >
        PARAMS <span v-if="enabledParamsCount" class="tab-count mono">{{ enabledParamsCount }}</span>
      </button>
      <button
        type="button"
        class="sub-tab"
        :class="{ active: activeTab === 'headers' }"
        @click="activeTab = 'headers'"
      >
        HEADERS <span v-if="enabledHeadersCount" class="tab-count mono">{{ enabledHeadersCount }}</span>
      </button>
      <button
        type="button"
        class="sub-tab"
        :class="{ active: activeTab === 'body' }"
        @click="activeTab = 'body'"
      >
        BODY <span v-if="request.body.type !== 'none'" class="tab-dot">●</span>
      </button>
      <button
        type="button"
        class="sub-tab"
        :class="{ active: activeTab === 'auth' }"
        @click="activeTab = 'auth'"
      >
        AUTH <span v-if="request.auth.type !== 'none'" class="tab-dot">●</span>
      </button>
      <button
        type="button"
        class="sub-tab"
        :class="{ active: activeTab === 'options' }"
        @click="activeTab = 'options'"
      >
        OPTIONS
      </button>
    </div>

    <!-- Sub-Tab Body -->
    <div class="sub-content">
      <KeyValueGrid
        v-if="activeTab === 'params'"
        :model-value="request.params"
        key-placeholder="QUERY PARAM"
        value-placeholder="VALUE"
        empty-hint="No query parameters. Click + ADD ROW to append query parameters."
        @update:model-value="patch({ params: $event })"
      />

      <KeyValueGrid
        v-else-if="activeTab === 'headers'"
        :model-value="request.headers"
        key-placeholder="HEADER"
        value-placeholder="VALUE"
        empty-hint="No custom headers configured."
        @update:model-value="patch({ headers: $event })"
      />

      <div v-else-if="activeTab === 'body'" class="body-panel">
        <div class="body-toolbar">
          <div class="seg-group">
            <button
              v-for="bt in (['none', 'json', 'raw', 'urlencoded', 'multipart'] as const)"
              :key="bt"
              type="button"
              class="seg-btn"
              :class="{ active: request.body.type === bt }"
              @click="patch({ body: { ...request.body, type: bt } })"
            >
              {{ bt.toUpperCase() }}
            </button>
          </div>
          <div v-if="request.body.type === 'json'" class="body-json-tools">
            <span
              v-if="jsonStatus"
              class="json-badge mono"
              :class="jsonStatus.isJson ? 'ok' : 'bad'"
            >
              {{ jsonStatus.isJson ? "VALID JSON" : "INVALID JSON" }}
            </span>
            <button type="button" class="btn" @click="formatJsonBody">
              FORMAT
            </button>
          </div>
        </div>

        <div v-if="request.body.type === 'none'" class="pane-empty">
          NO REQUEST BODY
        </div>
        <textarea
          v-else-if="request.body.type === 'json' || request.body.type === 'raw'"
          class="body-editor mono"
          spellcheck="false"
          :value="request.body.content"
          :placeholder="
            request.body.type === 'json'
              ? '{\n  &quot;key&quot;: &quot;value&quot;\n}'
              : 'Raw payload...'
          "
          @input="
            patch({
              body: {
                ...request.body,
                content: ($event.target as HTMLTextAreaElement).value,
              },
            })
          "
        />
        <KeyValueGrid
          v-else-if="request.body.type === 'urlencoded'"
          :model-value="request.body.formParams"
          key-placeholder="FIELD"
          value-placeholder="VALUE"
          empty-hint="No URL-encoded form fields."
          @update:model-value="
            patch({ body: { ...request.body, formParams: $event } })
          "
        />

        <MultipartGrid
          v-else
          :model-value="request.body.multipart ?? []"
          @update:model-value="
            patch({ body: { ...request.body, multipart: $event } })
          "
        />
      </div>

      <div v-else-if="activeTab === 'auth'" class="form-panel">
        <div class="field-row">
          <label class="field-label">AUTH TYPE</label>
          <SharpSelect
            class="field-select-wrap"
            trigger-class="field-select-btn"
            :model-value="request.auth.type"
            :options="authTypeOptions"
            @update:model-value="
              patch({
                auth: {
                  ...request.auth,
                  type: $event as RequestSpec['auth']['type'],
                },
              })
            "
          />
        </div>

        <template v-if="request.auth.type === 'bearer'">
          <div class="field-row">
            <label class="field-label">TOKEN</label>
            <input
              type="text"
              class="field-control mono"
              placeholder="{{api_token}}"
              :value="request.auth.token"
              @input="
                patch({
                  auth: {
                    ...request.auth,
                    token: ($event.target as HTMLInputElement).value,
                  },
                })
              "
            />
          </div>
        </template>

        <template v-else-if="request.auth.type === 'basic'">
          <div class="field-row">
            <label class="field-label">USERNAME</label>
            <input
              type="text"
              class="field-control mono"
              :value="request.auth.username"
              @input="
                patch({
                  auth: {
                    ...request.auth,
                    username: ($event.target as HTMLInputElement).value,
                  },
                })
              "
            />
          </div>
          <div class="field-row">
            <label class="field-label">PASSWORD</label>
            <input
              type="password"
              class="field-control mono"
              :value="request.auth.password"
              @input="
                patch({
                  auth: {
                    ...request.auth,
                    password: ($event.target as HTMLInputElement).value,
                  },
                })
              "
            />
          </div>
        </template>

        <template v-else-if="request.auth.type === 'apikey'">
          <div class="field-row">
            <label class="field-label">KEY NAME</label>
            <input
              type="text"
              class="field-control mono"
              placeholder="X-API-Key"
              :value="request.auth.apiKeyName"
              @input="
                patch({
                  auth: {
                    ...request.auth,
                    apiKeyName: ($event.target as HTMLInputElement).value,
                  },
                })
              "
            />
          </div>
          <div class="field-row">
            <label class="field-label">KEY VALUE</label>
            <input
              type="text"
              class="field-control mono"
              placeholder="{{api_key}}"
              :value="request.auth.apiKeyValue"
              @input="
                patch({
                  auth: {
                    ...request.auth,
                    apiKeyValue: ($event.target as HTMLInputElement).value,
                  },
                })
              "
            />
          </div>
          <div class="field-row">
            <label class="field-label">LOCATION</label>
            <SharpSelect
              class="field-select-wrap"
              trigger-class="field-select-btn"
              :model-value="request.auth.apiKeyIn"
              :options="apiKeyInOptions"
              @update:model-value="
                patch({
                  auth: {
                    ...request.auth,
                    apiKeyIn: $event as 'header' | 'query',
                  },
                })
              "
            />
          </div>
        </template>
      </div>

      <div v-else class="form-panel">
        <div class="field-row">
          <label class="field-label">TIMEOUT (MS)</label>
          <input
            type="number"
            min="100"
            max="300000"
            step="500"
            class="field-control mono"
            :value="request.timeoutMs"
            @input="
              patch({
                timeoutMs: Number(($event.target as HTMLInputElement).value) || 15000,
              })
            "
          />
        </div>
        <div class="field-row check-row">
          <label class="check-label">
            <input
              type="checkbox"
              :checked="request.followRedirects"
              @change="
                patch({
                  followRedirects: ($event.target as HTMLInputElement).checked,
                })
              "
            />
            FOLLOW HTTP REDIRECTS (MAX 10)
          </label>
        </div>
        <div class="field-row check-row">
          <label class="check-label warn-text">
            <input
              type="checkbox"
              :checked="request.insecureTls"
              @change="
                patch({
                  insecureTls: ($event.target as HTMLInputElement).checked,
                })
              "
            />
            ALLOW INSECURE / SELF-SIGNED TLS CERTIFICATES (DEV ONLY)
          </label>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.req-pane {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  min-height: 0;
  background: var(--bg-panel);
}
.req-meta-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.req-title-input {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  border: 1px solid transparent;
  font-size: 12px;
  font-weight: 600;
}
.req-title-input:hover,
.req-title-input:focus {
  border-color: var(--border);
  background: var(--bg-input);
}
.dirty-badge {
  font-size: 10px;
  font-weight: 700;
  color: var(--m-post);
  padding: 2px 6px;
  border: 1px solid var(--m-post);
}
.url-bar {
  display: flex;
  border-bottom: 1px solid var(--border);
  background: var(--bg-input);
}
.method-select-wrap {
  width: 104px;
  flex-shrink: 0;
}
.method-select-wrap :deep(.method-select-btn) {
  height: 38px;
  padding: 0 10px;
  border: none;
  border-right: 1px solid var(--border);
  background: var(--bg-elevated);
  font-weight: 700;
  font-size: 12px;
}
.field-select-wrap {
  width: 100%;
}
.field-select-wrap :deep(.field-select-btn) {
  height: 30px;
}
.url-input {
  flex: 1;
  min-width: 0;
  height: 38px;
  padding: 0 12px;
  border: none;
  font-size: 13px;
}
.send-btn {
  width: 96px;
  height: 38px;
  border: none;
  border-left: 1px solid var(--border);
  font-size: 12px;
  letter-spacing: 0.08em;
}
.tab-dot {
  color: var(--accent);
  font-size: 8px;
}
.sub-content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.body-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.body-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.body-json-tools {
  display: flex;
  align-items: center;
  gap: 8px;
}
.json-badge {
  font-size: 10px;
  font-weight: 700;
  padding: 2px 6px;
  border: 1px solid;
}
.json-badge.ok {
  color: var(--st-2xx-fg);
  border-color: var(--st-2xx-fg);
}
.json-badge.bad {
  color: var(--st-5xx-fg);
  border-color: var(--st-5xx-fg);
}
.body-editor {
  flex: 1;
  width: 100%;
  resize: none;
  border: none;
  padding: 12px;
  background: var(--bg-input);
  font-size: 12px;
  line-height: 1.55;
}
.pane-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.form-panel {
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow: auto;
}
.field-row {
  display: grid;
  grid-template-columns: 140px 1fr;
  align-items: center;
  gap: 10px;
  max-width: 580px;
}
.field-label {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-secondary);
}
.field-control {
  height: 30px;
  padding: 0 8px;
  background-color: var(--bg-input);
  border: 1px solid var(--border);
}
.check-row {
  display: flex;
}
.check-label {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  cursor: pointer;
}
.warn-text {
  color: var(--m-post);
}
</style>
