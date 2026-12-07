import { computed, onUnmounted, ref } from "vue";

export type SplitLayout = "horizontal" | "vertical";

/**
 * Manages draggable sidebar width and request/response split ratio,
 * persisted to localStorage with double-click reset support.
 */
export function useResizableLayout() {
  const splitLayout = ref<SplitLayout>("horizontal");
  const sidebarWidth = ref<number>(
    Number(localStorage.getItem("vectr.sidebarWidth")) || 268
  );
  const splitRatio = ref<number>(
    Number(localStorage.getItem("vectr.splitRatio")) || 50
  );
  const splitAreaRef = ref<HTMLElement | null>(null);
  const dragging = ref<"sidebar" | "split" | null>(null);

  function onDragMove(e: MouseEvent) {
    if (dragging.value === "sidebar") {
      sidebarWidth.value = Math.min(520, Math.max(180, Math.round(e.clientX)));
    } else if (dragging.value === "split" && splitAreaRef.value) {
      const rect = splitAreaRef.value.getBoundingClientRect();
      const pct =
        splitLayout.value === "horizontal"
          ? ((e.clientX - rect.left) / rect.width) * 100
          : ((e.clientY - rect.top) / rect.height) * 100;
      splitRatio.value = Math.min(78, Math.max(22, Math.round(pct * 10) / 10));
    }
  }

  function stopDrag() {
    if (!dragging.value) return;
    localStorage.setItem("vectr.sidebarWidth", String(sidebarWidth.value));
    localStorage.setItem("vectr.splitRatio", String(splitRatio.value));
    dragging.value = null;
    document.body.style.userSelect = "";
    document.body.style.cursor = "";
    window.removeEventListener("mousemove", onDragMove);
    window.removeEventListener("mouseup", stopDrag);
  }

  function startDrag(kind: "sidebar" | "split", e: MouseEvent) {
    e.preventDefault();
    dragging.value = kind;
    document.body.style.userSelect = "none";
    document.body.style.cursor =
      kind === "sidebar" || splitLayout.value === "horizontal"
        ? "col-resize"
        : "row-resize";
    window.addEventListener("mousemove", onDragMove);
    window.addEventListener("mouseup", stopDrag);
  }

  function resetSidebarWidth() {
    sidebarWidth.value = 268;
    localStorage.setItem("vectr.sidebarWidth", "268");
  }

  function resetSplitRatio() {
    splitRatio.value = 50;
    localStorage.setItem("vectr.splitRatio", "50");
  }

  function toggleSplitLayout() {
    splitLayout.value =
      splitLayout.value === "horizontal" ? "vertical" : "horizontal";
  }

  const splitGridStyle = computed(() =>
    splitLayout.value === "horizontal"
      ? { gridTemplateColumns: `${splitRatio.value}% 5px 1fr` }
      : { gridTemplateRows: `${splitRatio.value}% 5px 1fr` }
  );

  onUnmounted(stopDrag);

  return {
    splitLayout,
    sidebarWidth,
    splitAreaRef,
    dragging,
    splitGridStyle,
    startDrag,
    resetSidebarWidth,
    resetSplitRatio,
    toggleSplitLayout,
  };
}
