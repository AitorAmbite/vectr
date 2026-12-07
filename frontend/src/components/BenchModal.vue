<script setup lang="ts">
import { ref } from "vue";
import { api } from "../api";
import type { BenchmarkResult, RequestSpec } from "../types";

const props = defineProps<{
  request: RequestSpec;
  envId: string;
}>();

const emit = defineEmits<{
  (e: "close"): void;
}>();

const requests = ref(100);
const concurrency = ref(10);
const running = ref(false);
const result = ref<BenchmarkResult | null>(null);

async function run() {
  if (running.value) return;
  running.value = true;
  result.value = null;
  try {
    result.value = await api.runBenchmark(props.request, props.envId, {
      requests: requests.value,
      concurrency: concurrency.value,
    });
  } catch (err) {
    result.value = {
      totalRequests: 0,
      succeeded: 0,
      failed: 0,
      durationMs: 0,
      rps: 0,
      minMs: 0,
      avgMs: 0,
      p50Ms: 0,
      p95Ms: 0,
      p99Ms: 0,
      maxMs: 0,
      statusCounts: {},
      resolvedUrl: props.request.url,
      error: err instanceof Error ? err.message : "Benchmark failed",
    };
  } finally {
    running.value = false;
  }
}

async function abort() {
  await api.cancelBenchmark(props.request.id);
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-box bench-modal">
      <div class="modal-header">
        <span>BENCHMARK // LOAD RUNNER</span>
        <button type="button" class="btn btn-ghost" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <div class="bench-target mono">
          <span class="bench-method">{{ request.method }}</span>
          <span class="bench-url">{{ request.url || "(no URL)" }}</span>
        </div>

        <div class="bench-controls">
          <label class="bench-field">
            <span>REQUESTS (1–5000)</span>
            <input
              v-model.number="requests"
              type="number"
              min="1"
              max="5000"
              class="mono"
              :disabled="running"
            />
          </label>
          <label class="bench-field">
            <span>CONCURRENCY (1–100)</span>
            <input
              v-model.number="concurrency"
              type="number"
              min="1"
              max="100"
              class="mono"
              :disabled="running"
            />
          </label>
          <button
            v-if="!running"
            type="button"
            class="btn btn-primary bench-go"
            @click="run"
          >
            RUN BENCH
          </button>
          <button
            v-else
            type="button"
            class="btn btn-danger bench-go"
            @click="abort"
          >
            ABORT
          </button>
        </div>

        <div v-if="running" class="bench-loading mono">
          EXECUTING {{ requests }} REQUESTS @ {{ concurrency }} WORKERS...
        </div>

        <div v-else-if="result?.error" class="bench-err mono">
          {{ result.error }}
        </div>

        <div v-else-if="result" class="bench-results">
          <div class="kpi-grid">
            <div class="kpi-card">
              <div class="kpi-lbl">THROUGHPUT</div>
              <div class="kpi-val accent mono">{{ result.rps }} <small>req/s</small></div>
            </div>
            <div class="kpi-card">
              <div class="kpi-lbl">AVG LATENCY</div>
              <div class="kpi-val mono">{{ result.avgMs }} <small>ms</small></div>
            </div>
            <div class="kpi-card">
              <div class="kpi-lbl">P50 / P95 / P99</div>
              <div class="kpi-val mono">
                {{ result.p50Ms }} / {{ result.p95Ms }} / {{ result.p99Ms }} <small>ms</small>
              </div>
            </div>
            <div class="kpi-card">
              <div class="kpi-lbl">MIN / MAX</div>
              <div class="kpi-val mono">{{ result.minMs }} / {{ result.maxMs }} <small>ms</small></div>
            </div>
            <div class="kpi-card">
              <div class="kpi-lbl">COMPLETED</div>
              <div class="kpi-val mono">
                <span class="m-get">{{ result.succeeded }} OK</span>
                <span v-if="result.failed > 0" class="m-delete"> · {{ result.failed }} ERR</span>
              </div>
            </div>
            <div class="kpi-card">
              <div class="kpi-lbl">TOTAL TIME</div>
              <div class="kpi-val mono">{{ result.durationMs }} <small>ms</small></div>
            </div>
          </div>

          <div v-if="Object.keys(result.statusCounts).length" class="status-dist">
            <div class="dist-title">STATUS DISTRIBUTION</div>
            <div class="dist-list">
              <div
                v-for="(count, code) in result.statusCounts"
                :key="code"
                class="dist-item mono"
              >
                <span class="dist-code">HTTP {{ code }}</span>
                <span class="dist-cnt">{{ count }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button type="button" class="btn" @click="emit('close')">CLOSE</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bench-modal {
  width: min(700px, 94vw);
}
.bench-target {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  margin-bottom: 12px;
  font-size: 12px;
}
.bench-method {
  font-weight: 700;
  color: var(--accent);
}
.bench-url {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-secondary);
}
.bench-controls {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 8px;
  align-items: end;
  margin-bottom: 14px;
}
.bench-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}
.bench-field input {
  height: 32px;
  padding: 0 8px;
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 12px;
}
.bench-go {
  height: 32px;
  padding: 0 16px;
}
.bench-loading {
  padding: 20px;
  text-align: center;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-secondary);
  font-size: 11px;
}
.bench-err {
  padding: 10px 12px;
  background: var(--st-5xx-bg);
  color: var(--st-5xx-fg);
  border: 1px solid var(--st-5xx-fg);
  font-size: 11px;
}
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin-bottom: 12px;
}
.kpi-card {
  padding: 10px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
}
.kpi-lbl {
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  margin-bottom: 4px;
}
.kpi-val {
  font-size: 14px;
  font-weight: 700;
}
.kpi-val.accent {
  color: var(--accent);
}
.kpi-val small {
  font-size: 10px;
  font-weight: 500;
  color: var(--text-muted);
}
.status-dist {
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  padding: 10px;
}
.dist-title {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  margin-bottom: 8px;
}
.dist-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.dist-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px;
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  font-size: 11px;
}
.dist-code {
  font-weight: 700;
}
.dist-cnt {
  color: var(--text-secondary);
}
</style>
