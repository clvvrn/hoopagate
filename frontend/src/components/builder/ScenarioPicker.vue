<script setup lang="ts">
import { useBuilder } from '../../composables/useBuilder'

const b = useBuilder()

function pick(event: Event) {
    const example = b.examples.find((item) => item.name === (event.target as HTMLSelectElement).value)

    if (example) {
        b.loadExample(example)
    }
}
</script>

<template>
    <div v-if="b.examples.length" class="picker">
        <label class="label" for="scenario">Сценарий</label>
        <div class="row">
            <select id="scenario" class="control" :value="b.activeExample" @change="pick">
                <option value="" disabled>Свой запрос</option>
                <option v-for="example in b.examples" :key="example.name" :value="example.name">{{ example.title }}</option>
            </select>
            <slot />
        </div>
    </div>
    <div v-else class="picker">
        <div class="row">
            <slot />
        </div>
    </div>
</template>

<style scoped>
.picker {
    display: grid;
    gap: 0;
    min-width: 0;
}

.row {
    display: flex;
    gap: var(--sp-8);
    align-items: center;
    justify-content: flex-end;
}

.row select {
    flex: 1;
    min-width: 0;
}
</style>
