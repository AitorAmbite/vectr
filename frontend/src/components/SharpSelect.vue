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
const menuRef = ref<HTMLElement | null>(null);
const menuStyle = ref<Record<string, string>>({});

function toggle() {
  if (open.value) {
    open.value = false;
    return;
  }
  const rect = rootRef.value?.getBoundingClientRect();
  if (!rect) return;
  const below = Math.max(0, window.innerHeight - rect.bottom - 8);
  const above = Math.max(0, rect.top - 8);
  const upwards = below < Math.min(260, props.options.length * 28) && above > below;
  menuStyle.value = {
    ...(upwards
      ? { bottom: `${window.innerHeight - rect.top}px` }
      : { top: `${rect.bottom}px` }),
    ...(props.align === "right"
      ? { right: `${Math.max(8, window.innerWidth - rect.right)}px` }
      : { left: `${Math.max(8, rect.left)}px` }),
    minWidth: `${Math.min(rect.width, window.innerWidth - 16)}px`,
    maxWidth: "calc(100vw - 16px)",
    maxHeight: `${Math.min(260, upwards ? above : below)}px`,
  };
  open.value = true;
}

function closeOnLayoutChange(e: Event) {
  if (e.target instanceof Node && menuRef.value?.contains(e.target)) return;
  open.value = false;
}

const selected = computed(
  () => props.options.find((o) => o.value === props.modelValue) ?? props.options[0]
);

function pick(val: string) {
  emit("update:modelValue", val);
  open.value = false;
}

function onDocClick(e: MouseEvent) {
  if (open.value && !rootRef.value?.contains(e.target as Node) && !menuRef.value?.contains(e.target as Node)) {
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
  window.addEventListener("resize", closeOnLayoutChange);
  document.addEventListener("scroll", closeOnLayoutChange, true);
});

onUnmounted(() => {
  document.removeEventListener("mousedown", onDocClick);
  window.removeEventListener("keydown", onKey);
  window.removeEventListener("resize", closeOnLayoutChange);
  document.removeEventListener("scroll", closeOnLayoutChange, true);
});
</script>

<template>
  <div ref="rootRef" class="ss-root">
    <button
      type="button"
      class="ss-trigger mono"
      :class="[triggerClass, selected?.cls, { open }]"
      :title="title"
      :aria-expanded="open"
      @click="toggle"
    >
      <span class="ss-label">{{ selected?.label ?? "" }}</span>
      <span class="ss-caret">▾</span>
    </button>

    <Teleport to="body">
      <div v-if="open" ref="menuRef" class="ss-menu" :style="menuStyle">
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
    </Teleport>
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
  position: fixed;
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
.ss-option {
  flex-shrink: 0;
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
