<script setup lang="ts">
const paths = {
    copy: 'M5.5 5.5h7v8h-7zM3.5 10.5v-8h7',
    close: 'M4 4l8 8M12 4l-8 8',
    plus: 'M8 3v10M3 8h10',
    'arrow-up-right': 'M5 11l6-6M6 5h5v5',
    chevron: 'M6 3.5L10.5 8 6 12.5',
}

defineProps<{ name: keyof typeof paths }>()
</script>

<template>
    <svg class="icon" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path :d="paths[name]" />
    </svg>
</template>

<style scoped>
.icon {
    flex: none;
    display: block;
}
</style>
