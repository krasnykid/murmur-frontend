<script setup>
import { defineProps } from "vue";

const props = defineProps({
    label: {
        type: String,
        required: true,
    },
});
</script>

<template>
    <div class="flex flex-col gap-1">
        <label
            v-if="props.label"
            class="block font-bold font-fancy whitespace-nowrap"
        >
            {{ props.label }}</label
        >
        <slot />
    </div>
</template>
