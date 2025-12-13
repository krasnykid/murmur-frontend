<script setup lang="ts">
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import RetroSeparator from "./RetroSeparator.vue";
import RetroButton from "./RetroButton.vue";

interface Props {
    statusText: string;
    statusClass: string;
    resultValue: string;
    stepCount: string;
    registerOutput: string;
}

const props = defineProps<Props>();

const emit = defineEmits<{
    clear: [];
    copy: [];
    export: [];
}>();
</script>

<template>
    <RetroCard>
        <h2 class="uppercase select-none text-lg font-fancy font-bold">
            Execution Results
        </h2>
        <RetroSeparator />

        <div class="flex flex-col gap-4">
            <RetroItem label="Status">
                <p
                    class="retro font-sans whitespace-pre-line overflow-wrap bg-gray-100 p-2"
                    :class="props.statusClass"
                >
                    {{ props.statusText }}
                </p>
            </RetroItem>

            <div class="flex flex-wrap gap-4">
                <RetroItem label="Result">
                    <p class="retro font-sans p-2 bg-gray-100">
                        {{ props.resultValue }}
                    </p>
                </RetroItem>
                <RetroItem label="Steps Taken">
                    <p class="retro font-sans p-2 bg-gray-100">
                        {{ props.stepCount }}
                    </p>
                </RetroItem>
            </div>

            <RetroItem label="Register State">
                <pre
                    class="retro p-2 mb-2 overflow-auto whitespace-pre-wrap bg-gray-100"
                    >{{ props.registerOutput }}</pre
                >
            </RetroItem>

            <div class="flex flex-wrap gap-4 mt-2">
                <RetroButton @click="emit('clear')">Clear</RetroButton>
                <RetroButton @click="emit('copy')">Copy</RetroButton>
                <RetroButton @click="emit('export')">Export</RetroButton>
            </div>
        </div>
    </RetroCard>
</template>
