<script setup lang="ts">
defineProps<{
    disabled?: boolean;
}>();
</script>

<template>
    <button
        :disabled="disabled"
        class="retro text-center justify-center items-center flex-1 retro-hover font-fancy text-lg retro-click bg-primary hover:bg-primary-hover active:bg-primary-press p-2 uppercase flex flex-col disabled:opacity-50 disabled:cursor-not-allowed"
    >
        <slot />
    </button>
</template>
