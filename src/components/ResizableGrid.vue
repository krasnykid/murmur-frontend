<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";

// Configuration
const MIN_WIDTH_PERCENT = 12;
const MOBILE_BREAKPOINT = 1024; // Tailwind's 'md' breakpoint

// State
const containerRef = ref<HTMLElement | null>(null);
const widths = ref<number[]>([33.33, 33.33, 33.33]); // Initial widths in %
const isDragging = ref(false);
let currentResizerIndex = -1;

// --- Responsive Logic ---
const isMobile = ref(false);
let mediaQuery: MediaQueryList | null = null;

const checkMobile = (e: MediaQueryListEvent | MediaQueryList) => {
    isMobile.value = e.matches;
};

onMounted(() => {
    // Setup media query listener for mobile breakpoint
    mediaQuery = window.matchMedia(`(max-width: ${MOBILE_BREAKPOINT}px)`);
    checkMobile(mediaQuery); // Initial check
    mediaQuery.addEventListener("change", checkMobile);
});

onUnmounted(() => {
    if (mediaQuery) {
        mediaQuery.removeEventListener("change", checkMobile);
    }
    // Cleanup drag listeners (from original component)
    document.removeEventListener("mousemove", onMouseMove);
    document.removeEventListener("mouseup", stopDrag);
});
// --------------------------

// Drag Logic (Unchanged from original implementation)
const startDrag = (index: number) => {
    if (isMobile.value) return; // Disable drag on mobile
    isDragging.value = true;
    currentResizerIndex = index;
    document.addEventListener("mousemove", onMouseMove);
    document.addEventListener("mouseup", stopDrag);
    document.body.style.userSelect = "none";
    document.body.style.cursor = "col-resize";
};

const onMouseMove = (e: MouseEvent) => {
    if (!containerRef.value || currentResizerIndex === -1 || isMobile.value)
        return;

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

// Computed style for the column wrapper
const colStyle = (index: number) => ({
    width: isMobile.value ? "100%" : `${widths.value[index]}%`,
    flexDirection: isMobile.value ? "column" : "row",
    minHeight: isMobile.value ? "200px" : "100%", // Add min-height for visibility in mobile view
});
</script>

<template>
    <div
        ref="containerRef"
        class="flex w-full h-full overflow-hidden transition-all duration-300"
        :class="{
            'flex-row': !isMobile, // Desktop: items side-by-side
            'flex-col': isMobile, // Mobile: items stacked
        }"
    >
        <div
            :style="colStyle(0)"
            class="relative shrink-0 transition-width duration-150"
        >
            <slot name="col-1" />
        </div>

        <template v-if="!isMobile">
            <div
                class="w-2 -mx-1 cursor-col-resize z-10 select-none shrink-0"
                @mousedown="startDrag(0)"
            ></div>
        </template>

        <div
            :style="colStyle(1)"
            class="relative shrink-0 transition-width duration-150"
        >
            <slot name="col-2" />
        </div>

        <template v-if="!isMobile">
            <div
                class="w-2 -mx-1 cursor-col-resize z-10 select-none shrink-0"
                @mousedown="startDrag(1)"
            ></div>
        </template>

        <div
            :style="colStyle(2)"
            class="relative shrink-0 transition-width duration-150"
        >
            <slot name="col-3" />
        </div>
    </div>
</template>
<style>
/*
   The transition-width class is needed because Tailwind doesn't have a utility
   for CSS custom properties or style object transitions by default.
*/
.transition-width {
    transition-property: width;
    transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
    transition-duration: 150ms;
}
</style>
