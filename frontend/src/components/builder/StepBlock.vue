<script setup lang="ts">
import { computed } from 'vue'
import type { Direction, Schema } from '../../api/types'
import { stepKey } from '../../model/errors'
import { directionPhrase, edgeProperties, propTitle, vertexProperties, vertexTitle } from '../../model/labels'
import { links, targets } from '../../model/reach'
import type { BuilderState, StepState } from '../../model/state'
import Icon from '../ui/Icon.vue'
import FilterList from './FilterList.vue'

const props = defineProps<{ schema: Schema; state: BuilderState; step: StepState; index: number; errors: Record<string, string> }>()
const emit = defineEmits<{ remove: [] }>()

const origin = computed(() => props.state.steps[props.index - 1]?.target.label ?? props.state.from.label)
const options = computed(() => links(props.schema, origin.value))
const reachable = computed(() =>
    targets(props.schema, origin.value, { edge: props.step.edge, direction: props.step.direction }, props.step.minHops, props.step.maxHops),
)
const current = computed(() => reachable.value.find((item) => item.label === props.step.target.label))
const edgeProps = computed(() => edgeProperties(props.schema, props.step.edge))
const edgeFilterable = computed(() => props.step.maxHops === 1 && Object.keys(edgeProps.value).length > 0)

const link = computed({
    get: () => `${props.step.edge}|${props.step.direction}`,
    set(value: string) {
        const [edge, direction] = value.split('|')

        props.step.edge = edge
        props.step.direction = direction as Direction
    },
})

function number(event: Event, apply: (value: number) => void) {
    const value = (event.target as HTMLInputElement).valueAsNumber

    if (Number.isInteger(value)) {
        apply(value)
    }
}

function restore(event: Event, value: number) {
    ;(event.target as HTMLInputElement).value = String(value)
}

const id = computed(() => `step-${props.step.uid}`)
const err = (part: 'follow' | 'follow.where' | 'target' | 'target.where') => props.errors[stepKey(props.index, part)]

const depth = computed(() => {
    const item = current.value

    if (!item) {
        return ''
    }

    return item.lo === item.hi ? `достижима на глубине ${item.lo}` : `достижима на глубинах ${item.lo}–${item.hi}`
})

const targetHint = computed(() => [props.step.target.label, depth.value].filter(Boolean).join(' · '))
</script>

<template>
    <section class="block" :aria-labelledby="`${id}-title`">
        <header>
            <h2 :id="`${id}-title`">Шаг {{ index + 1 }}</h2>
            <span class="origin" :title="`от «${vertexTitle(schema, origin)}»`">от «{{ vertexTitle(schema, origin) }}»</span>
            <button
                v-if="state.steps.length > 1"
                class="btn icon remove"
                type="button"
                aria-label="Убрать шаг"
                title="Убрать шаг"
                @click="emit('remove')"
            >
                <Icon name="close" />
            </button>
        </header>

        <div>
            <select
                :id="`${id}-link`"
                v-model="link"
                class="control"
                aria-label="Как идти"
                :title="`${step.edge} · ${step.direction}`"
                :aria-invalid="Boolean(err('follow'))"
            >
                <option v-for="item in options" :key="`${item.edge}|${item.direction}`" :value="`${item.edge}|${item.direction}`">
                    {{ directionPhrase(schema, item.edge, item.direction) }}
                </option>
            </select>
            <p v-if="err('follow')" class="error-text" role="alert">{{ err('follow') }}</p>
        </div>

        <div>
            <div class="reach">
                <input
                    :id="`${id}-min`"
                    class="control num"
                    type="number"
                    min="1"
                    :max="step.maxHops"
                    :value="step.minHops"
                    aria-label="Глубина от"
                    title="Глубина от"
                    @input="number($event, (value) => (step.minHops = value))"
                    @blur="restore($event, step.minHops)"
                />
                <span aria-hidden="true">–</span>
                <input
                    :id="`${id}-max`"
                    class="control num"
                    type="number"
                    min="1"
                    :max="schema.max_hops"
                    :value="step.maxHops"
                    aria-label="Глубина до"
                    :title="`Глубина до, не больше ${schema.max_hops}`"
                    @input="number($event, (value) => (step.maxHops = value))"
                    @blur="restore($event, step.maxHops)"
                />
                <span aria-hidden="true">→</span>
                <select
                    :id="`${id}-target`"
                    v-model="step.target.label"
                    class="control"
                    aria-label="Куда прийти"
                    :title="targetHint"
                    :aria-invalid="Boolean(err('target'))"
                >
                    <option v-for="item in reachable" :key="item.label" :value="item.label">{{ vertexTitle(schema, item.label) }}</option>
                    <option v-if="reachable.length === 0" :value="step.target.label" disabled>на такой глубине цели нет</option>
                </select>
            </div>
            <p v-if="err('target')" class="error-text" role="alert">{{ err('target') }}</p>
        </div>

        <FilterList
            :schema="schema"
            :filters="step.target.filters"
            :properties="vertexProperties(schema, step.target.label)"
            :title-of="(name) => propTitle(schema, step.target.label, name)"
            caption="Условия на цель"
            :error="err('target.where')"
        />

        <FilterList
            v-if="edgeFilterable"
            :schema="schema"
            :filters="step.edgeFilters"
            :properties="edgeProps"
            :title-of="(name) => name"
            caption="Условия на связь"
            :error="err('follow.where')"
        />
        <p v-else-if="err('follow.where')" class="error-text" role="alert">{{ err('follow.where') }}</p>
    </section>
</template>

<style scoped>
.block {
    display: grid;
    gap: var(--sp-8);
    padding: var(--sp-12);
    border-bottom: 1px solid var(--line);
}

header {
    display: flex;
    align-items: center;
    gap: var(--sp-8);
    min-height: 32px;
}

.origin {
    min-width: 0;
    overflow: hidden;
    color: var(--text-2);
    font-size: 12px;
    line-height: 16px;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.remove {
    flex: none;
    margin-left: auto;
}

@media (hover: hover) {
    .remove {
        opacity: 0;
        transition: opacity var(--dur) var(--ease);
    }

    .block:hover .remove,
    .block:focus-within .remove {
        opacity: 1;
    }
}

.reach {
    display: grid;
    grid-template-columns: 52px auto 52px auto minmax(0, 1fr);
    gap: var(--sp-8);
    align-items: center;
    color: var(--text-2);
}

.reach .num {
    padding: 0 var(--sp-4);
    text-align: center;
}
</style>
