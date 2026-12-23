<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { TabId } from '../../composables/useBuilder'
import { useBuilder } from '../../composables/useBuilder'
import SchemaMap from '../SchemaMap.vue'
import { fade } from '../ui/collapse'
import CodeTab from './CodeTab.vue'
import ResultView from './ResultView.vue'

const b = useBuilder()

const root = ref<HTMLElement | null>(null)
const strip = ref<HTMLElement | null>(null)
const bar = ref({ x: 0, w: 0 })

const tabs: { id: TabId; title: string }[] = [
    { id: 'model', title: 'Модель' },
    { id: 'result', title: 'Результат' },
    { id: 'code', title: 'Запрос' },
]

const narrow = () => window.matchMedia('(max-width: 959px)').matches

const rows = computed(() => (b.run.status === 'ok' ? b.run.rows.length : null))

function measure() {
    const button = strip.value?.querySelector<HTMLElement>('[aria-selected="true"]')

    if (button) {
        bar.value = { x: button.offsetLeft, w: button.offsetWidth }
    }
}

watch(
    () => [b.tab, rows.value],
    () => nextTick(measure),
)

onMounted(() => {
    measure()
    window.addEventListener('resize', measure)
})

onBeforeUnmount(() => window.removeEventListener('resize', measure))

watch(
    () => b.run.status,
    (status) => {
        if (status === 'ok' || status === 'error') {
            b.tab = 'result'

            if (narrow()) {
                root.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
            }
        }
    },
)

watch(
    () => b.focusTick,
    () => {
        if (narrow()) {
            document.getElementById('builder')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
        }
    },
)

function onKey(event: KeyboardEvent, index: number) {
    const shift = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0

    if (shift === 0) {
        return
    }

    const next = tabs[(index + shift + tabs.length) % tabs.length]

    b.tab = next.id
    document.getElementById(`tab-${next.id}`)?.focus()
}
</script>

<template>
    <section id="result" ref="root" class="result" aria-label="Модель и результат">
        <div ref="strip" class="tabs" role="tablist" aria-label="Вид">
            <Transition name="fade">
                <div v-if="b.run.status === 'pending'" class="running" aria-hidden="true"></div>
            </Transition>

            <button
                v-for="(tab, index) in tabs"
                :id="`tab-${tab.id}`"
                :key="tab.id"
                class="tab"
                type="button"
                role="tab"
                aria-controls="panel"
                :aria-selected="b.tab === tab.id"
                :tabindex="b.tab === tab.id ? 0 : -1"
                @click="b.tab = tab.id"
                @keydown="onKey($event, index)"
            >
                {{ tab.title }}
                <span v-if="tab.id === 'result' && rows !== null" class="count mono">{{ rows }}</span>
                <span
                    v-else-if="tab.id === 'code' && b.check.status !== 'idle'"
                    class="dot"
                    :class="b.check.status"
                    :title="b.check.status === 'ok' ? 'Запрос проходит проверку' : b.check.status === 'error' ? 'Запрос не прошёл проверку' : 'Проверка…'"
                ></span>
            </button>

            <span class="indicator" aria-hidden="true" :style="{ width: `${bar.w}px`, transform: `translateX(${bar.x}px)` }"></span>
        </div>

        <div id="panel" class="content" role="tabpanel" :aria-labelledby="`tab-${b.tab}`">
            <Transition v-bind="fade">
                <SchemaMap v-if="b.tab === 'model'" />
                <ResultView v-else-if="b.tab === 'result'" />
                <CodeTab v-else />
            </Transition>
        </div>
    </section>
</template>

<style scoped>
.result {
    display: flex;
    flex-direction: column;
    overflow: clip;
    scroll-margin-top: var(--sp-8);
}

.tabs {
    position: relative;
    display: flex;
    flex: none;
    gap: var(--sp-4);
    padding: 0 var(--sp-8);
    overflow-x: auto;
    box-shadow: inset 0 -1px var(--line);
}

.tab {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: var(--sp-8);
    min-height: 40px;
    padding: 0 var(--sp-8);
    border: 0;
    background: transparent;
    color: var(--text-2);
    font-weight: 500;
    transition: color var(--dur) var(--ease);
}

.tab:hover,
.tab[aria-selected='true'] {
    color: var(--text);
}

.tab:focus-visible {
    outline-offset: -2px;
    border-radius: var(--r-sm);
}

.count {
    min-width: 24px;
    padding: 0 var(--sp-8);
    border-radius: 999px;
    background: var(--fill);
    color: var(--text-2);
    font-size: 12px;
    line-height: 20px;
    text-align: center;
}

.indicator {
    position: absolute;
    bottom: 0;
    left: 0;
    height: 2px;
    background: var(--accent);
    transition:
        transform var(--dur) var(--ease),
        width var(--dur) var(--ease);
}

.running {
    position: absolute;
    top: 0;
    right: 0;
    left: 0;
    height: 2px;
    overflow: hidden;
}

.fade-enter-active,
.fade-leave-active {
    transition: opacity var(--dur) var(--ease);
}

.fade-enter-from,
.fade-leave-to {
    opacity: 0;
}

.running::after {
    content: '';
    position: absolute;
    inset: 0 auto 0 0;
    width: 40%;
    background: var(--accent);
    animation: slide 1200ms linear infinite;
}

@keyframes slide {
    from {
        transform: translateX(-100%);
    }

    to {
        transform: translateX(250%);
    }
}

.content {
    display: flex;
    flex-direction: column;
    min-height: 240px;
}

@media (min-width: 960px) {
    .result {
        height: 100%;
        min-height: 0;
    }

    .content {
        flex: 1;
        min-height: 0;
        overflow: auto;
    }
}
</style>
