<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";

const MIN_WIDTH_PERCENT = 12;
const MOBILE_BREAKPOINT = 1024;

const containerRef = ref<HTMLElement | null>(null);
const widths = ref<number[]>([33.33, 33.33, 33.33]);
const isDragging = ref(false);
const isMobile = ref(false);

let currentResizerIndex = -1;
let mediaQuery: MediaQueryList | null = null;

const checkMobile = (e: MediaQueryListEvent | MediaQueryList) => {
    isMobile.value = e.matches;
};

const colStyle = (index: number) => ({
    width: isMobile.value ? "100%" : `${widths.value[index]}%`,
    minHeight: isMobile.value ? "200px" : "100%",
});

const startDrag = (index: number) => {
    if (isMobile.value) return;

    isDragging.value = true;
    currentResizerIndex = index;

    document.addEventListener("mousemove", onMouseMove);
    document.addEventListener("mouseup", stopDrag);
    document.body.style.userSelect = "none";
    document.body.style.cursor = "col-resize";
};

const onMouseMove = (e: MouseEvent) => {
    if (!containerRef.value || currentResizerIndex === -1 || isMobile.value) {
        return;
    }

    const containerRect = containerRef.value.getBoundingClientRect();
    const totalWidth = containerRect.width;
    const deltaPercent = (e.movementX / totalWidth) * 100;

    const leftIndex = currentResizerIndex;
    const rightIndex = currentResizerIndex + 1;

    const newLeftWidth = widths.value[leftIndex] + deltaPercent;
    const newRightWidth = widths.value[rightIndex] - deltaPercent;

    if (newLeftWidth > MIN_WIDTH_PERCENT && newRightWidth > MIN_WIDTH_PERCENT) {
        widths.value[leftIndex] = newLeftWidth;
        widths.value[rightIndex] = newRightWidth;
    }
};

const stopDrag = () => {
    isDragging.value = false;
    currentResizerIndex = -1;

    document.removeEventListener("mousemove", onMouseMove);
    document.removeEventListener("mouseup", stopDrag);
    document.body.style.userSelect = "";
    document.body.style.cursor = "";
};

onMounted(() => {
    mediaQuery = window.matchMedia(`(max-width: ${MOBILE_BREAKPOINT}px)`);
    checkMobile(mediaQuery);
    mediaQuery.addEventListener("change", checkMobile);
});

onUnmounted(() => {
    if (mediaQuery) {
        mediaQuery.removeEventListener("change", checkMobile);
    }
    document.removeEventListener("mousemove", onMouseMove);
    document.removeEventListener("mouseup", stopDrag);
});
</script>

<template>
    <div
        ref="containerRef"
        class="flex w-full h-full overflow-hidden transition-all duration-300"
        :class="isMobile ? 'flex-col' : 'flex-row'"
    >
        <div :style="colStyle(0)" class="relative shrink-0 transition-width">
            <slot name="col-1" />
        </div>

        <div
            v-if="!isMobile"
            class="w-2 -mx-1 cursor-col-resize z-10 select-none shrink-0 hover:bg-primary/20 transition-colors"
            @mousedown="startDrag(0)"
        />

        <div :style="colStyle(1)" class="relative shrink-0 transition-width">
            <slot name="col-2" />
        </div>

        <div
            v-if="!isMobile"
            class="w-2 -mx-1 cursor-col-resize z-10 select-none shrink-0 hover:bg-primary/20 transition-colors"
            @mousedown="startDrag(1)"
        />

        <div :style="colStyle(2)" class="relative shrink-0 transition-width">
            <slot name="col-3" />
        </div>
    </div>
</template>

<style scoped>
.transition-width {
    transition-property: width;
    transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
    transition-duration: 150ms;
}
</style>
