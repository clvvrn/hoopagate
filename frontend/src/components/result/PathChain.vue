<script setup lang="ts">
import { computed } from 'vue'
import type { Properties, ResultRow, Schema } from '../../api/types'
import { useBuilder } from '../../composables/useBuilder'
import { useToast } from '../../composables/useToast'
import { formatCell, formatValue } from '../../model/format'
import { edgeTitle, propTitle, vertexTitle } from '../../model/labels'
import type { StepSpec } from '../../model/path'
import { rowParts, shapePath } from '../../model/path'
import Icon from '../ui/Icon.vue'

const props = defineProps<{ row: ResultRow; index: number; schema: Schema; specs: StepSpec[] }>()

const b = useBuilder()
const { copy } = useToast()

const shape = computed(() => (props.row.path ? shapePath(props.schema, props.specs, props.row.path) : null))

interface Block {
    key: string
    title: string
    entries: [string, string][]
}

function entriesOf(properties: Properties | Properties[] | undefined, name: (key: string) => string): [string, string][] {
    if (!properties) {
        return []
    }

    if (Array.isArray(properties)) {
        return properties.length === 0 ? [] : [['Рёбра', formatCell(properties)]]
    }

    return Object.entries(properties).map(([key, value]) => [name(key), formatValue(value)])
}

const blocks = computed<Block[]>(() => {
    const list: Block[] = []

    for (const item of rowParts(props.row)) {
        const prefix = item.index >= 0 ? `Шаг ${item.index + 1} · ` : ''

        if (item.target) {
            const label = item.target.label

            list.push({
                key: `t${item.index}`,
                title: `${prefix}${vertexTitle(props.schema, label)}`,
                entries: entriesOf(item.target.properties, (key) => propTitle(props.schema, label, key)),
            })
        }

        if (item.edge) {
            list.push({ key: `e${item.index}`, title: `${prefix}Связь`, entries: entriesOf(item.edge.properties, (key) => key) })
        }
    }

    return list.filter((block) => block.entries.length > 0)
})

function describe(hop: { edge: string; direction: string | null }): string {
    const title = edgeTitle(props.schema, hop.edge)

    if (hop.direction === 'outgoing') {
        return `${title}, ребро идёт вперёд`
    }

    return hop.direction === 'incoming' ? `${title}, ребро идёт назад` : title
}
</script>

<template>
    <article class="row">
        <header>
            <span class="heading">Строка {{ index + 1 }}</span>
            <span v-if="row.path" class="caption">связей: {{ row.path.length - 1 }}</span>
        </header>

        <ol v-if="row.path && shape" class="chain" aria-label="Путь">
            <template v-for="(entry, i) in row.path" :key="i">
                <li class="node" :class="{ start: i === 0, end: shape.ends.has(i) || (shape.ends.size === 0 && i === row.path.length - 1) }">
                    <span class="kind">{{ vertexTitle(schema, entry.label) }}</span>
                    <button class="id mono" type="button" title="Скопировать ID" @click="copy(formatValue(entry.id), 'ID')">{{ formatValue(entry.id) }}</button>
                    <button
                        class="btn icon from"
                        type="button"
                        :title="`Начать запрос с ${entry.label} ${formatValue(entry.id)}`"
                        :aria-label="`Начать отсюда: ${entry.label} ${formatValue(entry.id)}`"
                        @click="b.startFrom(entry.label, entry.id)"
                    >
                        <Icon name="arrow-up-right" />
                    </button>
                </li>
                <li v-if="i < shape.hops.length" class="hop" :title="shape.hops[i].edge">
                    <span class="edge">{{ edgeTitle(schema, shape.hops[i].edge) }}</span>
                    <svg viewBox="0 0 48 12" width="48" height="12" aria-hidden="true" :class="{ back: shape.hops[i].direction === 'incoming' }">
                        <path d="M0 6H47" />
                        <path v-if="shape.hops[i].direction" d="M43 3L47 6L43 9" />
                    </svg>
                    <span class="visually-hidden">{{ describe(shape.hops[i]) }}</span>
                </li>
            </template>
        </ol>

        <div v-if="blocks.length" class="blocks">
            <section v-for="block in blocks" :key="block.key">
                <h3>{{ block.title }}</h3>
                <dl>
                    <template v-for="[name, value] in block.entries" :key="name">
                        <dt>{{ name }}</dt>
                        <dd class="mono">{{ value }}</dd>
                    </template>
                </dl>
            </section>
        </div>
    </article>
</template>

<style scoped>
.row {
    display: grid;
    gap: var(--sp-12);
    padding: var(--sp-12) var(--sp-16);
    border-bottom: 1px solid var(--line);
}

header {
    display: flex;
    flex-wrap: wrap;
    gap: var(--sp-4) var(--sp-16);
}

.chain {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-8) var(--sp-4);
}

.node {
    position: relative;
    display: grid;
    min-width: 96px;
    padding: var(--sp-4) var(--sp-8);
    border: 1px solid transparent;
    border-radius: var(--r-sm);
    background: var(--fill);
}

.kind {
    color: var(--text-2);
    font-size: 12px;
    line-height: 16px;
}

.id {
    justify-self: start;
    padding: 0;
    border: 0;
    background: none;
    font-size: 12px;
    line-height: 20px;
    font-weight: 500;
    text-align: left;
    overflow-wrap: anywhere;
    transition: color var(--dur) var(--ease);
}

.id:hover {
    color: var(--accent);
}

.from {
    position: absolute;
    top: var(--sp-4);
    right: var(--sp-4);
    width: 20px;
    min-height: 20px;
    opacity: 0;
    transition:
        opacity var(--dur) var(--ease),
        color var(--dur) var(--ease);
}

.node:hover .from,
.from:focus-visible {
    opacity: 1;
}

@media (hover: none) {
    .from {
        opacity: 1;
    }
}

.node.start {
    border-color: var(--accent);
}

.node.end {
    background: var(--accent-soft);
}

.hop {
    display: grid;
    justify-items: center;
    min-width: 56px;
    max-width: 104px;
    color: var(--text-2);
}

.edge {
    font-size: 12px;
    line-height: 16px;
    text-align: center;
}

.hop svg {
    stroke: var(--text-3);
    stroke-width: 1;
    fill: none;
}

.hop svg.back {
    transform: scaleX(-1);
}

.blocks {
    display: flex;
    flex-wrap: wrap;
    gap: var(--sp-12) var(--sp-24);
}

h3 {
    margin-bottom: var(--sp-4);
}

dl {
    display: grid;
    grid-template-columns: minmax(80px, auto) minmax(0, 1fr);
    gap: var(--sp-4) var(--sp-16);
    min-width: 240px;
}

dt {
    color: var(--text-2);
    font-size: 12px;
    line-height: 20px;
}

dd {
    font-size: 12px;
    line-height: 20px;
    overflow-wrap: anywhere;
}
</style>
