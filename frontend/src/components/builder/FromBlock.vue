<script setup lang="ts">
import type { Schema } from '../../api/types'
import { propTitle, vertexProperties, vertexTitle } from '../../model/labels'
import type { BuilderState } from '../../model/state'
import FilterList from './FilterList.vue'

defineProps<{ schema: Schema; state: BuilderState; errors: Record<string, string> }>()
</script>

<template>
    <section class="block" aria-label="Откуда">
        <div>
            <label class="label" for="from-label">Откуда начать</label>
            <select
                id="from-label"
                v-model="state.from.label"
                class="control"
                :title="state.from.label"
                :aria-invalid="Boolean(errors.from)"
            >
                <option v-for="(_, label) in schema.vertices" :key="label" :value="label">{{ vertexTitle(schema, label) }}</option>
            </select>
            <p v-if="errors.from" class="error-text" role="alert">{{ errors.from }}</p>
        </div>

        <FilterList
            :schema="schema"
            :filters="state.from.filters"
            :properties="vertexProperties(schema, state.from.label)"
            :title-of="(name) => propTitle(schema, state.from.label, name)"
            caption="Условия"
            :error="errors['from.where']"
        />
    </section>
</template>

<style scoped>
.block {
    display: grid;
    gap: var(--sp-8);
    padding: var(--sp-12);
    border-bottom: 1px solid var(--line);
}
</style>
