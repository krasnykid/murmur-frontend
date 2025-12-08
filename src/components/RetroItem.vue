<script setup>
const props = defineProps({
    label: {
        type: String,
        required: false,
    },
});
</script>

<template>
    <div class="flex flex-1 flex-col gap-1">
        <label
            v-if="props.label"
            class="block select-none font-bold font-fancy whitespace-nowrap"
        >
            {{ props.label }}</label
        >
        <slot />
    </div>
</template>
