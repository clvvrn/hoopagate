<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { Schema } from '../api/types'
import { useBuilder } from '../composables/useBuilder'
import { edgeTitle, vertexTitle } from '../model/labels'
import type { MapLayout } from '../model/grid'
import { layoutSchema } from '../model/layout'

interface Popover {
    label: string
    x: number
    y: number
    above: boolean
}

const b = useBuilder()
const hot = ref('')
const hotNode = ref('')
const pop = ref<Popover | null>(null)
const popover = ref<HTMLElement | null>(null)

const schema = computed(() => b.schema as Schema)
const layout = computed(() => layoutSchema(schema.value))

let trigger: Element | null = null

watch(schema, () => {
    pop.value = null
})

const route = computed(() => ({
    vertices: new Set([b.state.from.label, ...b.state.steps.map((step) => step.target.label)]),
    edges: new Set(b.state.steps.map((step) => step.edge)),
}))

type Link = MapLayout['edges'][number]

const near = computed(() => {
    const found = new Set<string>()

    for (const edge of layout.value.edges) {
        if (hotNode.value !== '' && (edge.from === hotNode.value || edge.to === hotNode.value)) {
            found.add(hotNode.value).add(edge.from).add(edge.to)
        } else if (hot.value === edge.key) {
            found.add(edge.from).add(edge.to)
        }
    }

    return found
})

const dimEdge = (edge: Link) => (hotNode.value !== '' ? edge.from !== hotNode.value && edge.to !== hotNode.value : hot.value !== '' && hot.value !== edge.key)

const lit = (edge: Link) => hot.value === edge.key || (hotNode.value !== '' && (edge.from === hotNode.value || edge.to === hotNode.value))

const onRoute = (edge: Link) => route.value.edges.has(edge.edge) && route.value.vertices.has(edge.from) && route.value.vertices.has(edge.to)

const origin = computed(() => vertexTitle(schema.value, b.stepOrigin()))
const reachable = computed(() => (pop.value ? b.canStepTo(pop.value.label) : false))

function close(restore = false) {
    pop.value = null

    if (restore && trigger instanceof SVGElement) {
        trigger.focus()
    }
}

const dismiss = () => close()

async function open(label: string, event: Event) {
    const target = event.currentTarget as Element

    if (pop.value?.label === label) {
        close()
        return
    }

    const rect = target.getBoundingClientRect()
    const above = rect.bottom + 140 > window.innerHeight

    trigger = target
    pop.value = {
        label,
        x: Math.min(Math.max(rect.left + rect.width / 2, 120), window.innerWidth - 120),
        y: above ? rect.top - 6 : rect.bottom + 6,
        above,
    }

    if (event instanceof KeyboardEvent) {
        await nextTick()
        popover.value?.querySelector('button')?.focus()
    }
}

function begin() {
    if (pop.value) {
        b.pickLabel(pop.value.label)
        close()
    }
}

function step() {
    if (pop.value && b.stepTo(pop.value.label)) {
        close()
    }
}

function onKey(event: KeyboardEvent) {
    if (event.key === 'Escape' && pop.value) {
        close(true)
    }
}

function onPointer(event: PointerEvent) {
    const target = event.target as Element

    if (pop.value && !popover.value?.contains(target) && !target.closest('.node')) {
        close()
    }
}

onMounted(() => {
    window.addEventListener('keydown', onKey)
    window.addEventListener('pointerdown', onPointer)
    window.addEventListener('resize', dismiss)
    window.addEventListener('scroll', dismiss, true)
})

onBeforeUnmount(() => {
    window.removeEventListener('keydown', onKey)
    window.removeEventListener('pointerdown', onPointer)
    window.removeEventListener('resize', dismiss)
    window.removeEventListener('scroll', dismiss, true)
})
</script>

<template>
    <div class="map">
        <div class="scroll">
            <svg
                :viewBox="`0 0 ${layout.width} ${layout.height}`"
                :style="{
                    aspectRatio: `${layout.width} / ${layout.height}`,
                    minWidth: `${Math.round(layout.width * 0.85)}px`,
                    maxWidth: `${layout.width * 1.25}px`,
                }"
                preserveAspectRatio="xMidYMid meet"
                role="group"
                :aria-label="`Карта меток и рёбер: ${schema.graph}`"
            >
                <defs>
                    <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                        <path d="M0,0 L10,5 L0,10 z" class="arrow" />
                    </marker>
                    <marker id="arrow-on" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto-start-reverse">
                        <path d="M0,0 L10,5 L0,10 z" class="arrow on" />
                    </marker>
                </defs>

                <g
                    v-for="edge in layout.edges"
                    :key="edge.key"
                    class="edge"
                    :class="{ hot: lit(edge), on: onRoute(edge), dim: dimEdge(edge) }"
                    @mouseenter="hot = edge.key"
                    @mouseleave="hot = ''"
                >
                    <title>{{ edgeTitle(schema, edge.edge) }}</title>
                    <path
                        :d="edge.d"
                        fill="none"
                        :marker-end="lit(edge) || onRoute(edge) ? 'url(#arrow-on)' : 'url(#arrow)'"
                        :marker-start="edge.both ? (lit(edge) || onRoute(edge) ? 'url(#arrow-on)' : 'url(#arrow)') : undefined"
                    />
                    <text v-if="edge.lw > 0" :x="edge.lx" :y="edge.ly" text-anchor="middle">{{ edge.edge }}</text>
                </g>

                <g
                    v-for="node in layout.nodes"
                    :key="node.label"
                    class="node"
                    :class="{
                        current: route.vertices.has(node.label),
                        origin: node.label === b.state.from.label,
                        dim: near.size > 0 && !near.has(node.label),
                    }"
                    role="button"
                    tabindex="0"
                    aria-haspopup="true"
                    :aria-expanded="pop?.label === node.label"
                    :aria-label="`Действия для «${node.title}»`"
                    @click="open(node.label, $event)"
                    @keydown.enter.prevent="open(node.label, $event)"
                    @keydown.space.prevent="open(node.label, $event)"
                    @mouseenter="hotNode = node.label"
                    @mouseleave="hotNode = ''"
                    @focus="hotNode = node.label"
                    @blur="hotNode = ''"
                >
                    <title>{{ node.title }} ({{ node.label }})</title>
                    <rect :x="node.x" :y="node.y" :width="node.w" :height="node.h" rx="6" />
                    <text :x="node.x + node.w / 2" :y="node.y + node.h / 2" text-anchor="middle">{{ node.title }}</text>
                </g>
            </svg>
        </div>

        <p class="hint caption">Нажмите на метку: начать или продолжить запрос</p>

        <div
            v-if="pop"
            ref="popover"
            class="popover"
            :class="{ above: pop.above }"
            :style="{ left: `${pop.x}px`, top: `${pop.y}px` }"
            role="dialog"
            :aria-label="`Действия для «${vertexTitle(schema, pop.label)}»`"
        >
            <p class="heading">
                {{ vertexTitle(schema, pop.label) }}
                <span class="caption mono">{{ pop.label }}</span>
            </p>
            <button class="btn" type="button" @click="begin">Начать отсюда</button>
            <button class="btn" type="button" :disabled="!reachable" :title="reachable ? 'Добавить шаг до этой метки' : `недостижима от «${origin}»`" @click="step">
                Шаг сюда
            </button>
            <p v-if="!reachable" class="caption">недостижима от «{{ origin }}»</p>
        </div>
    </div>
</template>

<style scoped>
.map {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
}

.scroll {
    display: grid;
    flex: 1;
    align-content: center;
    padding: var(--sp-16);
    overflow-x: auto;
}

svg {
    display: block;
    width: 100%;
    height: auto;
    margin: 0 auto;
}

.hint {
    padding: 0 var(--sp-16) var(--sp-12);
}

.node {
    cursor: pointer;
    transition: opacity var(--dur) var(--ease);
}

.node rect {
    fill: var(--surface);
    stroke: var(--line-strong);
    stroke-width: 1;
    transition:
        fill var(--dur) var(--ease),
        stroke var(--dur) var(--ease);
}

.node text {
    fill: var(--text);
    font-family: var(--font-text);
    font-size: 12px;
    font-weight: 500;
    dominant-baseline: central;
    pointer-events: none;
}

.node:hover rect {
    stroke: var(--accent);
}

.node:focus-visible {
    outline: none;
}

.node:focus-visible rect {
    stroke: var(--accent);
    stroke-width: 2;
}

.node.current rect {
    fill: var(--accent-soft);
    stroke: var(--accent);
}

.node.origin rect {
    fill: var(--accent);
}

.node.origin text {
    fill: var(--on-accent);
}

.node.dim,
.edge.dim {
    opacity: 0.35;
}

.edge {
    transition: opacity var(--dur) var(--ease);
}

.edge path {
    stroke: var(--text-3);
    stroke-width: 1;
}

.edge text {
    fill: var(--text-2);
    font-family: var(--font-mono);
    font-size: 10px;
    dominant-baseline: central;
    paint-order: stroke;
    stroke: var(--surface);
    stroke-width: 4px;
    stroke-linejoin: round;
}

.edge.on path,
.edge.hot path {
    stroke: var(--accent);
    stroke-width: 2;
}

.edge.on text,
.edge.hot text {
    fill: var(--text);
}

.arrow {
    fill: var(--text-3);
}

.arrow.on {
    fill: var(--accent);
}

.popover {
    position: fixed;
    z-index: 5;
    display: grid;
    gap: var(--sp-8);
    width: 224px;
    padding: var(--sp-12);
    border-radius: var(--r-md);
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    transform: translateX(-50%);
    animation: pop var(--dur) var(--ease);
}

.popover.above {
    transform: translate(-50%, -100%);
}

.popover .heading {
    display: grid;
}

@keyframes pop {
    from {
        opacity: 0;
    }
}

@media (min-width: 960px) {
    svg {
        max-height: calc(100dvh - 48px - 8px - 41px - 2 * var(--sp-16) - 32px);
    }
}
</style>
