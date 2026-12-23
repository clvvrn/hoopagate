<script setup lang="ts">
import { computed } from 'vue'
import type { PropType, Schema } from '../../api/types'
import { filterReady } from '../../model/build'
import { operatorTitle } from '../../model/labels'
import type { FilterRow } from '../../model/state'
import { defaultValue, newFilter } from '../../model/state'
import { collapse } from '../ui/collapse'
import Icon from '../ui/Icon.vue'
import ValueInput from './ValueInput.vue'

const props = defineProps<{
    schema: Schema
    filters: FilterRow[]
    properties: Record<string, PropType>
    titleOf: (property: string) => string
    caption: string
    error?: string
}>()

const names = computed(() => Object.keys(props.properties))

function add() {
    const first = names.value.find((name) => !props.filters.some((row) => row.property === name)) ?? names.value[0]

    if (first) {
        props.filters.push(newFilter(first, props.properties[first]))
    }
}

function change(row: FilterRow) {
    const type = props.properties[row.property]

    row.op = 'eq'
    row.value = defaultValue(type)
    row.list = []
}

function changeOperator(row: FilterRow) {
    if (row.op !== 'in') {
        row.list = []
    }
}

function drop(index: number) {
    props.filters.splice(index, 1)
}

function operators(row: FilterRow) {
    const type = props.properties[row.property]

    return type ? props.schema.operators[type] : ['eq' as const]
}

function ready(row: FilterRow) {
    const type = props.properties[row.property]

    return !type || filterReady(type, row)
}
</script>

<template>
    <div v-if="names.length" class="filters">
        <TransitionGroup tag="ul" :aria-label="caption" v-bind="collapse">
            <li v-for="(row, index) in filters" :key="row.uid" class="row">
                <select v-model="row.property" class="control prop" :aria-label="`${caption}: свойство`" @change="change(row)">
                    <option v-for="name in names" :key="name" :value="name">{{ titleOf(name) }}</option>
                </select>
                <select v-model="row.op" class="control op" :aria-label="`${caption}: сравнение`" @change="changeOperator(row)">
                    <option v-for="op in operators(row)" :key="op" :value="op">{{ operatorTitle(op) }}</option>
                </select>
                <div class="value">
                    <ValueInput :type="properties[row.property] ?? 'string'" :row="row" :label="`${caption}: значение`" :invalid="Boolean(error)" />
                    <p v-if="!ready(row)" class="skipped">Пусто: условие пропущено</p>
                </div>
                <button class="btn icon drop" type="button" aria-label="Убрать условие" title="Убрать условие" @click="drop(index)">
                    <Icon name="close" />
                </button>
            </li>
        </TransitionGroup>

        <button class="btn link" type="button" :title="caption" @click="add">
            <Icon name="plus" />
            условие
        </button>

        <p v-if="error" class="error-text" role="alert">{{ error }}</p>
    </div>
</template>

<style scoped>
.filters {
    display: grid;
    gap: var(--sp-4);
    justify-items: start;
}

.filters > * {
    max-width: 100%;
}

ul {
    display: grid;
    gap: var(--sp-8);
    width: 100%;
}

ul:empty {
    display: none;
}

.row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--sp-4) var(--sp-8);
    align-items: flex-start;
    padding-left: var(--sp-8);
    border-left: 2px solid var(--line);
}

.prop {
    flex: 1 1 100px;
    min-width: 0;
}

.op {
    flex: 1 1 88px;
    min-width: 0;
}

.value {
    display: grid;
    flex: 2 1 120px;
    gap: var(--sp-4);
    min-width: 0;
}

.drop {
    flex: none;
}

@media (hover: hover) {
    .drop {
        opacity: 0;
        transition: opacity var(--dur) var(--ease);
    }

    .row:hover .drop,
    .row:focus-within .drop {
        opacity: 1;
    }
}

.skipped {
    color: var(--text-3);
    font-size: 12px;
    line-height: 16px;
}
</style>
