<script setup lang="ts">
import RetroCard from "./RetroCard.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";

interface SocialLink {
    href: string;
    icon: string[];
    label: string;
}

const socialLinks: SocialLink[] = [
    {
        href: "https://github.com/krasnykid/thesis",
        icon: ["fab", "github"],
        label: "GitHub",
    },
    {
        href: "https://linkedin.com/",
        icon: ["fab", "linkedin"],
        label: "LinkedIn",
    },
    {
        href: "https://wikipedia.com",
        icon: ["fab", "wikipedia-w"],
        label: "Wikipedia",
    },
];
</script>

<template>
    <RetroCard class="flex flex-col md:flex-row justify-between">
        <div>
            <h1
                class="font-header text-4xl md:text-5xl text-center md:text-left font-bold text-primary select-none [-webkit-text-stroke:1px_black] drop-shadow-[4px_4px_0px_rgba(0,0,0,1)]"
            >
                mURMur
            </h1>
            <p class="pt-2 hidden md:block text-base font-fancy">
                unlimited register machine
            </p>
        </div>

        <div class="flex flex-col pt-4 flex-1">
            <div class="grow"></div>
            <div
                class="flex text-xs md:text-md flex-row gap-1 md:gap-2 justify-end"
            >
                <a
                    v-for="link in socialLinks"
                    :key="link.href"
                    :href="link.href"
                    :aria-label="link.label"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="hover:text-primary transition-colors"
                >
                    <FontAwesomeIcon
                        :icon="link.icon"
                        class="text-xl md:text-2xl"
                    />
                </a>
            </div>
        </div>
    </RetroCard>
</template>
