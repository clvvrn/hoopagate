<script setup lang="ts">
import { computed, ref } from 'vue'
import type { PropType } from '../../api/types'
import type { FilterRow } from '../../model/state'
import Icon from '../ui/Icon.vue'
import Segmented from '../ui/Segmented.vue'

const props = defineProps<{ type: PropType; row: FilterRow; label: string; invalid?: boolean }>()

const draft = ref('')

const flag = computed({
    get: () => (props.row.value === 'false' ? 'false' : 'true'),
    set(value: 'true' | 'false') {
        props.row.value = value
    },
})

const inputType = computed(() => (props.type === 'number' ? 'number' : props.type === 'datetime' ? 'datetime-local' : 'text'))

const datetimeLocal = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2})?$/

const fits = (value: string) => props.type !== 'datetime' || value === '' || datetimeLocal.test(value)

const picker = computed(() => fits(props.row.value))

const draftPicker = computed(() => fits(draft.value))

function add() {
    const value = draft.value.trim()

    if (value !== '' && !props.row.list.includes(value)) {
        props.row.list.push(value)
    }

    draft.value = ''
}

function drop(index: number) {
    props.row.list.splice(index, 1)
}
</script>

<template>
    <div v-if="row.op === 'in'" class="list">
        <ul v-if="row.list.length" class="chips">
            <li v-for="(item, index) in row.list" :key="item" class="chip mono">
                <span>{{ item }}</span>
                <button type="button" :aria-label="`Убрать ${item}`" @click="drop(index)"><Icon name="close" /></button>
            </li>
        </ul>
        <div class="adder">
            <input
                :value="draft"
                class="control"
                :type="draftPicker ? inputType : 'text'"
                :step="type === 'number' ? 'any' : undefined"
                :aria-label="`${label}: добавить значение`"
                :aria-invalid="invalid"
                placeholder="значение"
                @input="draft = ($event.target as HTMLInputElement).value"
                @keydown.enter.prevent="add"
                @blur="add"
            />
            <button class="btn" type="button" @click="add">Добавить</button>
        </div>
    </div>

    <Segmented
        v-else-if="type === 'bool'"
        v-model="flag"
        class="block"
        :options="[
            { value: 'true', label: 'Да' },
            { value: 'false', label: 'Нет' },
        ]"
        :label="label"
    />

    <input
        v-else
        :value="row.value"
        class="control"
        :type="picker ? inputType : 'text'"
        :step="type === 'number' ? 'any' : undefined"
        :aria-label="label"
        :aria-invalid="invalid"
        :placeholder="type === 'datetime' ? '2026-10-01T13:05' : 'значение'"
        @input="row.value = ($event.target as HTMLInputElement).value"
    />
</template>

<style scoped>
.list {
    display: grid;
    gap: var(--sp-8);
}

.chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--sp-4);
}

.chip {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-4);
    padding: 0 0 0 var(--sp-8);
    border-radius: var(--r-sm);
    background: var(--fill);
    font-size: 12px;
    line-height: 24px;
}

.chip button {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border: 0;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-2);
}

.chip button:hover {
    background: var(--hover);
    color: var(--text);
}

.adder {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: var(--sp-8);
}
</style>
