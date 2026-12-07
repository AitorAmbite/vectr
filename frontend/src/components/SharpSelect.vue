<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";

export interface SelectOption {
  value: string;
  label: string;
  cls?: string;
}

const props = withDefaults(
  defineProps<{
    modelValue: string;
    options: SelectOption[];
    align?: "left" | "right";
    triggerClass?: string;
    title?: string;
  }>(),
  {
    align: "left",
    triggerClass: "",
    title: "",
  }
);

const emit = defineEmits<{
  (e: "update:modelValue", value: string): void;
}>();

const open = ref(false);
const rootRef = ref<HTMLElement | null>(null);

const selected = computed(
  () => props.options.find((o) => o.value === props.modelValue) ?? props.options[0]
);

function pick(val: string) {
  emit("update:modelValue", val);
  open.value = false;
}

function onDocClick(e: MouseEvent) {
  if (open.value && rootRef.value && !rootRef.value.contains(e.target as Node)) {
    open.value = false;
  }
}

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape" && open.value) {
    open.value = false;
  }
}

onMounted(() => {
  document.addEventListener("mousedown", onDocClick);
  window.addEventListener("keydown", onKey);
});

onUnmounted(() => {
  document.removeEventListener("mousedown", onDocClick);
  window.removeEventListener("keydown", onKey);
});
</script>

<template>
  <div ref="rootRef" class="ss-root">
    <button
      type="button"
      class="ss-trigger mono"
      :class="[triggerClass, selected?.cls, { open }]"
      :title="title"
      @click="open = !open"
    >
      <span class="ss-label">{{ selected?.label ?? "" }}</span>
      <span class="ss-caret">▾</span>
    </button>

    <div v-if="open" class="ss-menu" :class="`align-${align}`">
      <button
        v-for="opt in options"
        :key="opt.value"
        type="button"
        class="ss-option mono"
        :class="[opt.cls, { active: opt.value === modelValue }]"
        @click="pick(opt.value)"
      >
        {{ opt.label }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.ss-root {
  position: relative;
  display: inline-flex;
}
.ss-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 28px;
  padding: 0 8px;
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 11px;
  font-weight: 600;
  text-align: left;
  white-space: nowrap;
}
.ss-trigger:hover,
.ss-trigger.open {
  border-color: var(--border-strong);
  background: var(--bg-hover);
}
.ss-trigger.open {
  border-color: var(--border-focus);
}
.ss-label {
  overflow: hidden;
  text-overflow: ellipsis;
}
.ss-caret {
  font-size: 10px;
  color: var(--text-muted);
  flex-shrink: 0;
}
.ss-menu {
  position: absolute;
  top: 100%;
  min-width: 100%;
  width: max-content;
  max-height: 260px;
  overflow-y: auto;
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  border-top: none;
  z-index: 200;
  display: flex;
  flex-direction: column;
}
.ss-menu.align-left {
  left: 0;
}
.ss-menu.align-right {
  right: 0;
}
.ss-option {
  width: 100%;
  height: 28px;
  padding: 0 10px;
  border: none;
  border-bottom: 1px solid var(--border);
  text-align: left;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
  background: var(--bg-panel);
}
.ss-option:last-child {
  border-bottom: none;
}
.ss-option:hover {
  background: var(--bg-hover);
}
.ss-option.active {
  background: var(--bg-active);
  box-shadow: inset 3px 0 0 var(--accent);
}
</style>
