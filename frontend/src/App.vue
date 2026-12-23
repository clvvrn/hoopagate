<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, reactive } from 'vue'
import Builder from './components/builder/Builder.vue'
import ResultPanel from './components/result/ResultPanel.vue'
import Segmented from './components/ui/Segmented.vue'
import { builderKey, createBuilder } from './composables/useBuilder'
import { fade } from './components/ui/collapse'
import { useToast } from './composables/useToast'

const builder = reactive(createBuilder())
const { message } = useToast()

provide(builderKey, builder)

const graphOptions = computed(() => builder.graphs.map((item) => ({ value: item.graph, label: item.graph, title: item.description })))

const graph = computed({
    get: () => builder.graph,
    set(value: string) {
        if (value !== builder.graph) {
            void builder.selectGraph(value)
        }
    },
})

function onKey(event: KeyboardEvent) {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
        event.preventDefault()
        void builder.runQuery()
    }
}

onMounted(() => {
    window.addEventListener('keydown', onKey)
    void builder.init()
})

onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
    <div class="shell">
        <header class="topbar">
            <span class="brand">hoopagate</span>

            <Segmented v-if="builder.showGraphs" v-model="graph" :options="graphOptions" label="Граф" />
        </header>

        <Transition v-bind="fade">
            <main :key="builder.boot.status" class="workspace">
                <template v-if="builder.boot.status === 'ready' && builder.schema">
                    <Builder class="pane side" />
                    <ResultPanel class="pane main" />
                </template>

                <template v-else-if="builder.boot.status === 'loading'">
                    <section class="pane side skeletons" role="status" aria-busy="true">
                        <span class="visually-hidden">Загрузка модели графа…</span>
                        <div class="skeleton" style="height: 36px"></div>
                        <div class="skeleton" style="height: 96px"></div>
                        <div class="skeleton" style="height: 96px"></div>
                    </section>
                    <section class="pane main skeletons" aria-hidden="true">
                        <div class="skeleton big"></div>
                    </section>
                </template>

                <section v-else class="state" role="alert">
                    <p class="heading">Сервис недоступен</p>
                    <p class="caption">{{ builder.boot.error }}</p>
                    <button class="btn" type="button" @click="builder.init()">Повторить</button>
                </section>
            </main>
        </Transition>

        <Transition name="toast">
            <p v-if="message" class="toast" role="status">{{ message }}</p>
        </Transition>
    </div>
</template>

<style scoped>
.topbar {
    display: flex;
    align-items: center;
    gap: var(--sp-16);
    min-height: 48px;
    padding: 0 var(--sp-12) 0 var(--sp-16);
}

.brand {
    font-size: 14px;
    line-height: 20px;
    font-weight: 500;
    letter-spacing: -0.01em;
}

.workspace {
    display: grid;
    gap: var(--sp-8);
    padding: 0 var(--sp-8) var(--sp-8);
}

.pane {
    min-width: 0;
    border: 1px solid var(--line);
    border-radius: var(--r-md);
    background: var(--surface);
}

.state {
    display: grid;
    grid-column: 1 / -1;
    gap: var(--sp-8);
    place-content: center;
    justify-items: center;
    min-height: 50dvh;
    text-align: center;
}

.state .btn {
    margin-top: var(--sp-4);
}

.skeletons {
    display: grid;
    gap: var(--sp-12);
    align-content: start;
    padding: var(--sp-12);
}

.skeleton.big {
    min-height: 320px;
}

.toast {
    position: fixed;
    bottom: var(--sp-24);
    left: 50%;
    z-index: 10;
    padding: var(--sp-8) var(--sp-16);
    border-radius: var(--r-md);
    background: var(--surface);
    box-shadow: var(--shadow-pop);
    transform: translateX(-50%);
}

.toast-enter-active,
.toast-leave-active {
    transition:
        opacity var(--dur) var(--ease),
        transform var(--dur) var(--ease);
}

.toast-enter-from,
.toast-leave-to {
    opacity: 0;
    transform: translateX(-50%) translateY(8px);
}

@media (min-width: 960px) {
    .shell {
        display: grid;
        grid-template-rows: 48px minmax(0, 1fr);
        height: 100dvh;
        overflow: clip;
    }

    .workspace {
        grid-template-columns: minmax(340px, 400px) minmax(0, 1fr);
        min-height: 0;
        overflow: clip;
    }

    .side,
    .main {
        min-height: 0;
    }

    .main.skeletons {
        grid-template-rows: minmax(0, 1fr);
    }
}
</style>
