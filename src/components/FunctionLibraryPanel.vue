<script setup lang="ts">
import type { URMFunctionLibrary } from "../types/urm.types";
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import RetroSeparator from "./RetroSeparator.vue";

interface Props {
    functions: URMFunctionLibrary;
}

const props = defineProps<Props>();
</script>

<template>
    <RetroCard>
        <h2 class="select-none text-lg uppercase font-fancy font-bold">
            Function Library
        </h2>
        <RetroSeparator />

        <RetroItem class="flex flex-col">
            <template v-if="Object.keys(props.functions).length > 0">
                <div
                    v-for="(func, name, index) in props.functions"
                    :key="name"
                    :class="['p-2', index % 2 === 1 ? 'bg-gray-200' : '']"
                >
                    <div class="font-sans font-bold">{{ name }}</div>
                    <pre class="text-sm">{{ func.body }}</pre>
                </div>
            </template>

            <div v-else class="retro p-2 font-sans italic">
                No functions saved yet
            </div>
        </RetroItem>
    </RetroCard>
</template>
