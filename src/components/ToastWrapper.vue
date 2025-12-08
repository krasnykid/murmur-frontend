<template>
    <Toaster
        richColors
        position="bottom-center"
        :toastOptions="{
            style: {
                border: '2px solid black',
                background: 'white',
                borderRadius: '2px',
                boxShadow: '4px 4px 0px rgba(0, 0, 0, 1)',
            },
        }"
    />
</template>

<script lang="ts" setup>
import { Toaster } from "vue-sonner";
import "vue-sonner/style.css";
</script>
