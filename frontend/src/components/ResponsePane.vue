<script setup lang="ts">
import { computed, ref } from "vue";
import type { ResponseResult } from "../types";
import {
  formatBytes,
  formatDuration,
  statusCategory,
  tokenizeJsonLine,
  tryPrettyJson,
} from "../utils/format";

const props = defineProps<{
  response: ResponseResult | null;
  loading: boolean;
}>();

const emit = defineEmits<{
  (e: "save-body", content: string, suggestedName: string): void;
}>();

const activeTab = ref<"body" | "headers">("body");
const viewMode = ref<"pretty" | "raw">("pretty");
const search = ref("");
const copied = ref(false);

const parsedBody = computed(() => {
  if (!props.response?.body) return { formatted: "", isJson: false };
  return tryPrettyJson(props.response.body);
});

const displayLines = computed(() => {
  if (!props.response?.body) return [];
  const text =
    viewMode.value === "pretty" && parsedBody.value.isJson
      ? parsedBody.value.formatted
      : props.response.body;
  const all = text.split("\n");
  const q = search.value.trim().toLowerCase();
  if (!q) {
    return all.map((line, idx) => ({ num: idx + 1, line }));
  }
  return all
    .map((line, idx) => ({ num: idx + 1, line }))
    .filter((entry) => entry.line.toLowerCase().includes(q));
});

const useJsonHighlight = computed(
  () => viewMode.value === "pretty" && parsedBody.value.isJson && displayLines.value.length <= 3000
);

const timingSegs = computed(() => {
  const t = props.response?.timing;
  if (!t || props.response?.error) return [];
  const total = Math.max(t.totalMs, t.dnsMs + t.connectMs + t.tlsMs + t.ttfbMs + t.downloadMs, 1);
  return [
    { key: "DNS", ms: t.dnsMs, cls: "t-dns", pct: (t.dnsMs / total) * 100 },
    { key: "TCP", ms: t.connectMs, cls: "t-tcp", pct: (t.connectMs / total) * 100 },
    { key: "TLS", ms: t.tlsMs, cls: "t-tls", pct: (t.tlsMs / total) * 100 },
    { key: "TTFB", ms: t.ttfbMs, cls: "t-ttfb", pct: (t.ttfbMs / total) * 100 },
    { key: "DL", ms: t.downloadMs, cls: "t-dl", pct: (t.downloadMs / total) * 100 },
  ];
});

async function copyBody() {
  if (!props.response?.body) return;
  const text =
    viewMode.value === "pretty" && parsedBody.value.isJson
      ? parsedBody.value.formatted
      : props.response.body;
  try {
    await navigator.clipboard.writeText(text);
    copied.value = true;
    setTimeout(() => (copied.value = false), 1400);
  } catch {
    // Clipboard unavailable in headless context
  }
}

function saveBody() {
  if (!props.response?.body) return;
  const text =
    viewMode.value === "pretty" && parsedBody.value.isJson
      ? parsedBody.value.formatted
      : props.response.body;
  const ct = (props.response.contentType || "").toLowerCase();
  let ext = "txt";
  if (ct.includes("json") || parsedBody.value.isJson) ext = "json";
  else if (ct.includes("html")) ext = "html";
  else if (ct.includes("xml")) ext = "xml";
  else if (ct.includes("csv")) ext = "csv";
  emit("save-body", text, `response.${ext}`);
}
</script>

<template>
  <section class="resp-pane">
    <!-- Loading State -->
    <div v-if="loading" class="resp-state">
      <div class="state-title mono">EXECUTING REQUEST...</div>
      <div class="state-sub">Awaiting upstream response</div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!response" class="resp-state">
      <div class="state-title mono">READY // VECTR ENGINE</div>
      <div class="shortcuts">
        <div class="sc-item"><kbd class="mono">CTRL+ENTER</kbd><span>Send Request</span></div>
        <div class="sc-item"><kbd class="mono">CTRL+K</kbd><span>Command Palette</span></div>
        <div class="sc-item"><kbd class="mono">CTRL+S</kbd><span>Save to Collection</span></div>
        <div class="sc-item"><kbd class="mono">CTRL+T</kbd><span>New Tab</span></div>
      </div>
    </div>

    <!-- Response View -->
    <template v-else>
      <div class="resp-status-bar">
        <span
          v-if="response.error"
          class="status-pill mono st-err"
        >
          ERROR
        </span>
        <span
          v-else
          class="status-pill mono"
          :class="statusCategory(response.statusCode)"
        >
          {{ response.statusCode }} {{ response.statusText }}
        </span>

        <span class="metric mono">{{ formatDuration(response.durationMs) }}</span>
        <span class="metric mono">{{ formatBytes(response.sizeBytes) }}</span>
        <span v-if="response.proto" class="metric mono muted">{{ response.proto }}</span>
        <span v-if="response.truncated" class="trunc-badge mono">TRUNCATED 10MB</span>

        <div class="resp-actions">
          <div v-if="activeTab === 'body' && !response.error" class="seg-group">
            <button
              type="button"
              class="seg-btn"
              :class="{ active: viewMode === 'pretty' }"
              @click="viewMode = 'pretty'"
            >
              PRETTY
            </button>
            <button
              type="button"
              class="seg-btn"
              :class="{ active: viewMode === 'raw' }"
              @click="viewMode = 'raw'"
            >
              RAW
            </button>
          </div>
          <button
            v-if="!response.error && response.body"
            type="button"
            class="btn"
            @click="copyBody"
          >
            {{ copied ? "COPIED" : "COPY" }}
          </button>
          <button
            v-if="!response.error && response.body"
            type="button"
            class="btn"
            title="Save response body to disk"
            @click="saveBody"
          >
            SAVE
          </button>
        </div>
      </div>

      <div v-if="response.error" class="resp-error mono">
        <div class="err-head">REQUEST FAILED</div>
        <div class="err-msg">{{ response.error }}</div>
        <div v-if="response.resolvedUrl" class="err-url">
          TARGET: {{ response.resolvedUrl }}
        </div>
      </div>

      <template v-else>
        <!-- Minimal httptrace Timing Strip -->
        <div v-if="response.timing" class="timing-strip mono">
          <div class="timing-bar">
            <span
              v-for="seg in timingSegs"
              :key="seg.key"
              class="t-seg"
              :class="seg.cls"
              :style="{ width: `${Math.max(seg.pct, seg.ms > 0 ? 2 : 0)}%` }"
              :title="`${seg.key}: ${seg.ms}ms`"
            />
          </div>
          <div class="timing-nums">
            <span v-for="seg in timingSegs" :key="seg.key" class="t-item">
              <i class="t-dot" :class="seg.cls" />{{ seg.key }} <b>{{ seg.ms }}ms</b>
            </span>
            <span v-if="response.timing.reusedConn" class="t-reused">POOLED</span>
          </div>
        </div>
        <div class="sub-tabs">
          <button
            type="button"
            class="sub-tab"
            :class="{ active: activeTab === 'body' }"
            @click="activeTab = 'body'"
          >
            BODY
          </button>
          <button
            type="button"
            class="sub-tab"
            :class="{ active: activeTab === 'headers' }"
            @click="activeTab = 'headers'"
          >
            HEADERS <span class="tab-count mono">{{ response.headers.length }}</span>
          </button>
          <input
            v-if="activeTab === 'body'"
            v-model="search"
            type="text"
            class="resp-filter mono"
            placeholder="FILTER LINES..."
          />
        </div>

        <div v-if="activeTab === 'body'" class="code-viewer mono">
          <div v-if="displayLines.length === 0" class="empty-body">
            {{ search ? "NO MATCHING LINES" : "EMPTY RESPONSE BODY" }}
          </div>
          <div v-else class="code-lines">
            <div v-for="entry in displayLines" :key="entry.num" class="code-row">
              <span class="line-no">{{ entry.num }}</span>
              <span class="line-text">
                <template v-if="useJsonHighlight">
                  <span
                    v-for="(tok, i) in tokenizeJsonLine(entry.line)"
                    :key="i"
                    :class="tok.cls"
                  >{{ tok.text }}</span>
                </template>
                <template v-else>{{ entry.line }}</template>
              </span>
            </div>
          </div>
        </div>

        <div v-else class="headers-viewer">
          <table class="hdr-table">
            <thead>
              <tr>
                <th>HEADER</th>
                <th>VALUE</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="h in response.headers" :key="h.id">
                <td class="hdr-k mono">{{ h.key }}</td>
                <td class="hdr-v mono">{{ h.value }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </template>
  </section>
</template>

<style scoped>
.resp-pane {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  min-height: 0;
  background: var(--bg-panel);
}
.resp-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  color: var(--text-muted);
}
.state-title {
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.12em;
  color: var(--text-secondary);
}
.state-sub {
  font-size: 11px;
}
.shortcuts {
  display: grid;
  grid-template-columns: repeat(2, auto);
  gap: 8px 20px;
  border: 1px solid var(--border);
  padding: 12px 16px;
  background: var(--bg-elevated);
}
.sc-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
}
.sc-item kbd {
  padding: 2px 6px;
  border: 1px solid var(--border-strong);
  background: var(--bg-panel);
  color: var(--text-primary);
  font-size: 10px;
}
.resp-status-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 10px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.status-pill {
  padding: 3px 8px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid;
}
.metric {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-primary);
}
.metric.muted {
  color: var(--text-muted);
}
.trunc-badge {
  font-size: 10px;
  padding: 2px 6px;
  background: var(--st-4xx-bg);
  color: var(--st-4xx-fg);
  border: 1px solid var(--st-4xx-fg);
}
.resp-actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 6px;
}
.resp-filter {
  margin-left: auto;
  margin-right: 8px;
  width: 180px;
  height: 24px;
  padding: 0 8px;
  background: var(--bg-input);
  font-size: 11px;
}
.resp-error {
  padding: 16px;
  background: var(--st-5xx-bg);
  color: var(--st-5xx-fg);
  border-bottom: 1px solid var(--st-5xx-fg);
}
.err-head {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.08em;
  margin-bottom: 6px;
}
.err-msg {
  font-size: 12px;
  word-break: break-word;
}
.err-url {
  margin-top: 8px;
  font-size: 11px;
  opacity: 0.85;
}
.code-viewer {
  flex: 1;
  overflow: auto;
  background: var(--bg-input);
  padding: 8px 0;
  font-size: 12px;
  line-height: 1.55;
}
.empty-body {
  padding: 24px;
  text-align: center;
  color: var(--text-muted);
  font-size: 11px;
}
.code-lines {
  display: table;
  width: 100%;
}
.code-row {
  display: table-row;
}
.code-row:hover {
  background: var(--bg-hover);
}
.line-no {
  display: table-cell;
  width: 44px;
  padding: 0 10px 0 8px;
  text-align: right;
  color: var(--text-muted);
  user-select: none;
  border-right: 1px solid var(--border);
}
.line-text {
  display: table-cell;
  padding: 0 12px;
  white-space: pre;
}
.headers-viewer {
  flex: 1;
  overflow: auto;
}
.hdr-table {
  width: 100%;
  border-collapse: collapse;
}
.hdr-table th {
  text-align: left;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 6px 10px;
}
.hdr-table td {
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  font-size: 11px;
  word-break: break-all;
}
.hdr-k {
  width: 34%;
  color: var(--jt-key);
  font-weight: 600;
}
.timing-strip {
  padding: 5px 10px 6px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.timing-bar {
  display: flex;
  height: 4px;
  width: 100%;
  background: var(--bg-elevated);
  overflow: hidden;
}
.t-seg {
  display: block;
  height: 100%;
}
.timing-nums {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 10px;
  color: var(--text-muted);
}
.t-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.t-item b {
  color: var(--text-secondary);
  font-weight: 600;
}
.t-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
}
.t-dns { background: #38bdf8; }
.t-tcp { background: #f59e0b; }
.t-tls { background: #a855f7; }
.t-ttfb { background: #10b981; }
.t-dl { background: #3b82f6; }
.t-reused {
  margin-left: auto;
  padding: 0 5px;
  border: 1px solid var(--border-strong);
  color: var(--st-2xx-fg);
  font-size: 9px;
  font-weight: 700;
}
</style>
