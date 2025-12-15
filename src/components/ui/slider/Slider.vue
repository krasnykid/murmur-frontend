<script setup lang="ts">
import type { SliderRootEmits, SliderRootProps } from "reka-ui";
import type { HTMLAttributes } from "vue";
import { reactiveOmit } from "@vueuse/core";
import {
    SliderRange,
    SliderRoot,
    SliderThumb,
    SliderTrack,
    useForwardPropsEmits,
} from "reka-ui";
import { cn } from "@/lib/utils";

const props = defineProps<
    SliderRootProps & { class?: HTMLAttributes["class"] }
>();
const emits = defineEmits<SliderRootEmits>();

const delegatedProps = reactiveOmit(props, "class");

const forwarded = useForwardPropsEmits(delegatedProps, emits);
</script>

<template>
    <SliderRoot
        v-slot="{ modelValue }"
        data-slot="slider"
        :class="
            cn(
                'group relative flex w-full touch-none items-center select-none data-disabled:opacity-50 data-[orientation=vertical]:h-full data-[orientation=vertical]:min-h-44 data-[orientation=vertical]:w-auto data-[orientation=vertical]:flex-col',
                props.class,
            )
        "
        v-bind="forwarded"
    >
        <SliderTrack
            data-slot="slider-track"
            class="bg-gray-200 shadow-[inset_4px_4px_0_rgba(0,0,0,1)] border-2 border-black relative grow overflow-hidden data-[orientation=horizontal]:h-3 data-[orientation=horizontal]:w-full data-[orientation=vertical]:h-full data-[orientation=vertical]:w-1.5"
        >
            <SliderRange
                data-slot="slider-range"
                class="bg-gray-200 shadow-[inset_4px_4px_0_rgba(0,0,0,1)] absolute data-[orientation=horizontal]:h-full data-[orientation=vertical]:w-full"
            />
        </SliderTrack>

        <SliderThumb
            v-for="(_, key) in modelValue"
            :key="key"
            data-slot="slider-thumb"
            class="bg-primary block retro ring-ring/50 size-8 shrink-0 border shadow-sm transition-[color,box-shadow] hover:ring-4 focus-visible:ring-4 focus-visible:outline-hidden group-data-[disabled]:pointer-events-none group-data-[disabled]:hidden"
        />
    </SliderRoot>
</template>
