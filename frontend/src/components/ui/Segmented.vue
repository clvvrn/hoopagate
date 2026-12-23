<script setup lang="ts" generic="T extends string">
import { computed, ref } from 'vue'

const props = defineProps<{ options: { value: T; label: string; title?: string }[]; label?: string }>()
const model = defineModel<T>({ required: true })

const root = ref<HTMLElement | null>(null)
const index = computed(() => Math.max(0, props.options.findIndex((option) => option.value === model.value)))

function onKey(event: KeyboardEvent) {
    const shift = event.key === 'ArrowRight' || event.key === 'ArrowDown' ? 1 : event.key === 'ArrowLeft' || event.key === 'ArrowUp' ? -1 : 0

    if (shift === 0) {
        return
    }

    event.preventDefault()

    const next = (index.value + shift + props.options.length) % props.options.length

    model.value = props.options[next].value
    root.value?.querySelectorAll('button')[next]?.focus()
}
</script>

<template>
    <div ref="root" class="seg" role="radiogroup" :aria-label="label" :style="{ '--n': options.length, '--i': index }" @keydown="onKey">
        <button
            v-for="option in options"
            :key="option.value"
            type="button"
            role="radio"
            :aria-checked="option.value === model"
            :tabindex="option.value === model ? 0 : -1"
            :title="option.title"
            @click="model = option.value"
        >
            {{ option.label }}
        </button>
    </div>
</template>
