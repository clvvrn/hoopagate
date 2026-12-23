<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Schema } from '../../api/types'
import { orderKey } from '../../model/errors'
import { edgeProperties, propTitle, vertexProperties, vertexTitle } from '../../model/labels'
import type { BuilderState } from '../../model/state'
import { orderField, PATH_LENGTH, uid } from '../../model/state'
import { collapse } from '../ui/collapse'
import Icon from '../ui/Icon.vue'

const props = defineProps<{ schema: Schema; state: BuilderState; errors: Record<string, string> }>()

const open = ref(false)

const hasError = computed(() => ['return', 'order', 'limit'].some((key) => props.errors[key]) || props.state.order.some((_, i) => props.errors[orderKey(i)]))

watch(hasError, (value) => {
    if (value) {
        open.value = true
    }
})

const multiple = computed(() => props.state.steps.length > 1)

const fields = computed(() => {
    const list = [{ value: PATH_LENGTH, text: 'Длина пути' }]

    props.state.steps.forEach((step, index) => {
        const prefix = multiple.value ? `Шаг ${index + 1} · ` : ''

        for (const name of Object.keys(vertexProperties(props.schema, step.target.label))) {
            list.push({
                value: orderField(index, name),
                text: `${prefix}${vertexTitle(props.schema, step.target.label)}: ${propTitle(props.schema, step.target.label, name)}`,
            })
        }
    })

    return list
})

function addOrder() {
    const used = new Set(props.state.order.map((row) => row.field))
    const free = fields.value.find((item) => !used.has(item.value)) ?? fields.value[0]

    props.state.order.push({ uid: uid(), field: free.value, direction: 'asc' })
}

function dropOrder(index: number) {
    props.state.order.splice(index, 1)
}

function hasEdgeProps(index: number) {
    return Object.keys(edgeProperties(props.schema, props.state.steps[index].edge)).length > 0 || props.state.edges[index]
}
</script>

<template>
    <details class="block" :open="open" @toggle="open = ($event.target as HTMLDetailsElement).open">
        <summary>
            <Icon class="chevron" name="chevron" />
            <span class="heading">Дополнительно</span>
            <span class="caption">вывод, порядок, лимит</span>
        </summary>

        <div class="body">
            <fieldset>
                <legend class="heading">Что вернуть</legend>
                <label class="check">
                    <input v-model="state.path" type="checkbox" />
                    <span>Путь: цепочка вершин и рёбер</span>
                </label>
                <template v-for="(step, index) in state.steps" :key="step.uid">
                    <label class="check">
                        <input v-model="state.targets[index]" type="checkbox" />
                        <span>
                            Свойства цели<template v-if="multiple"> шага {{ index + 1 }}</template>:
                            {{ vertexTitle(schema, step.target.label) }}
                        </span>
                    </label>
                    <label v-if="hasEdgeProps(index)" class="check">
                        <input v-model="state.edges[index]" type="checkbox" />
                        <span>Свойства связи<template v-if="multiple"> шага {{ index + 1 }}</template></span>
                    </label>
                </template>
                <p v-if="errors.return" class="error-text" role="alert">{{ errors.return }}</p>
            </fieldset>

            <fieldset>
                <legend class="heading">Порядок строк</legend>
                <TransitionGroup tag="ul" v-bind="collapse">
                    <li v-for="(row, index) in state.order" :key="row.uid" class="order">
                        <select v-model="row.field" class="control" aria-label="Поле порядка" :aria-invalid="Boolean(errors[orderKey(index)])">
                            <option v-for="item in fields" :key="item.value" :value="item.value">{{ item.text }}</option>
                        </select>
                        <select v-model="row.direction" class="control" aria-label="Направление порядка">
                            <option value="asc">по возрастанию</option>
                            <option value="desc">по убыванию</option>
                        </select>
                        <button class="btn icon drop" type="button" aria-label="Убрать порядок" title="Убрать порядок" @click="dropOrder(index)">
                            <Icon name="close" />
                        </button>
                        <p v-if="errors[orderKey(index)]" class="error-text full" role="alert">{{ errors[orderKey(index)] }}</p>
                    </li>
                </TransitionGroup>
                <button class="btn link add" type="button" @click="addOrder">
                    <Icon name="plus" />
                    Порядок
                </button>
                <p v-if="errors.order" class="error-text" role="alert">{{ errors.order }}</p>
                <p class="caption">Без порядка строки идут по ключу цели последнего шага.</p>
            </fieldset>

            <fieldset>
                <legend class="heading">Лимит</legend>
                <label class="label" for="limit">Сколько строк вернуть</label>
                <input
                    id="limit"
                    :value="state.limit"
                    class="control"
                    type="number"
                    min="1"
                    placeholder="по умолчанию"
                    :aria-invalid="Boolean(errors.limit)"
                    @input="state.limit = ($event.target as HTMLInputElement).value"
                />
                <p v-if="errors.limit" class="error-text" role="alert">{{ errors.limit }}</p>
            </fieldset>
        </div>
    </details>
</template>

<style scoped>
.block {
    border-bottom: 1px solid var(--line);
}

summary {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-8);
    min-height: 40px;
    padding: var(--sp-8) var(--sp-12);
    cursor: pointer;
    user-select: none;
    list-style: none;
}

summary:hover {
    background: var(--hover);
}

summary:focus-visible {
    outline-offset: -2px;
}

summary::-webkit-details-marker {
    display: none;
}

.chevron {
    color: var(--text-2);
    transition: transform var(--dur) var(--ease);
}

details[open] .chevron {
    transform: rotate(90deg);
}

@supports (interpolate-size: allow-keywords) {
    .block {
        interpolate-size: allow-keywords;
    }

    .block::details-content {
        block-size: 0;
        overflow: clip;
        transition:
            block-size var(--dur-slow) var(--ease),
            content-visibility var(--dur-slow) var(--ease) allow-discrete;
    }

    .block[open]::details-content {
        block-size: auto;
    }
}

.body {
    display: grid;
    gap: var(--sp-16);
    padding: var(--sp-4) var(--sp-12) var(--sp-12);
}

fieldset {
    display: grid;
    gap: var(--sp-8);
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
}

legend {
    margin-bottom: var(--sp-8);
    padding: 0;
}

.check {
    display: flex;
    gap: var(--sp-8);
    align-items: flex-start;
    min-height: 32px;
    padding: var(--sp-4) 0;
}

.check span {
    line-height: 24px;
}

.check input {
    flex: none;
    width: 16px;
    height: 16px;
    margin: var(--sp-4) 0;
    accent-color: var(--accent);
}

ul {
    display: grid;
    gap: var(--sp-8);
}

ul:empty {
    display: none;
}

.order {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 28px;
    gap: var(--sp-8);
    align-items: center;
}

.order .full {
    grid-column: 1 / -1;
}

.order select:nth-of-type(2) {
    grid-column: 1;
    grid-row: 2;
}

.drop {
    grid-column: 2;
    grid-row: 1;
}

@media (hover: hover) {
    .drop {
        opacity: 0;
        transition: opacity var(--dur) var(--ease);
    }

    .order:hover .drop,
    .order:focus-within .drop {
        opacity: 1;
    }
}

.add {
    justify-self: start;
}
</style>
