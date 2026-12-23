<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Schema } from '../../api/types'
import { useBuilder } from '../../composables/useBuilder'
import { runHint } from '../../model/format'
import { stepSpecs } from '../../model/path'
import { collapse, fade } from '../ui/collapse'
import Segmented from '../ui/Segmented.vue'
import PathChain from './PathChain.vue'
import ResultTable from './ResultTable.vue'

type View = 'path' | 'table'

const b = useBuilder()

const schema = computed(() => b.schema as Schema)
const specs = computed(() => (b.run.query ? stepSpecs(b.run.query) : []))
const hasPath = computed(() => b.run.rows.some((row) => row.path))

const choice = ref<View | null>(null)
const shown = ref(50)

const view = computed<View>({
    get: () => choice.value ?? (hasPath.value ? 'path' : 'table'),
    set: (value) => (choice.value = value),
})

const options: { value: View; label: string }[] = [
    { value: 'path', label: 'Путь' },
    { value: 'table', label: 'Таблица' },
]

watch(
    () => b.run.status,
    (status) => {
        if (status === 'ok') {
            shown.value = 50
        }
    },
)

const retrying = computed(() => b.run.status === 'pending' && b.run.error !== null)

const settled = computed(() => b.run.queryId !== '')
const showResult = computed(() => b.run.status === 'ok' || (b.run.status === 'pending' && settled.value))

const failure = computed(() => {
    const error = b.run.error

    if (!error) {
        return null
    }

    switch (error.status) {
        case 0:
            return { title: 'Сервис недоступен', text: 'Страница не достучалась до сервиса. Проверьте, что он запущен, и повторите.' }
        case 404:
            return { title: 'Граф не найден', text: error.detail }
        case 422:
            return { title: 'Запрос не принят', text: error.detail }
        case 504:
            return { title: 'База не уложилась в отведённое время', text: 'Сузьте глубину обхода или добавьте условия на цель. ' + error.detail }
        case 502:
            return { title: 'База не выполнила запрос', text: error.detail }
        default:
            return { title: `Ошибка ${error.status}`, text: error.detail }
    }
})

const truncated = computed(() => b.run.status === 'ok' && b.run.query?.limit !== undefined && b.run.rows.length >= b.run.query.limit)
</script>

<template>
    <div class="view">
        <Transition v-bind="fade">
            <div v-if="(b.run.status === 'error' || retrying) && failure" class="pad">
                <div class="notice error" role="alert">
                    <p class="heading">{{ failure.title }}</p>
                    <p>{{ failure.text }}</p>
                    <button class="btn" type="button" :disabled="retrying || b.check.status !== 'ok'" @click="b.runQuery()">
                        {{ retrying ? 'Ищу…' : 'Повторить' }}
                    </button>
                </div>
            </div>

            <div v-else-if="showResult" class="result">
                <div class="toolbar">
                    <Segmented v-model="view" :options="options" label="Вид результата" />
                    <span class="meta mono">
                        {{ b.run.rows.length }} строк · {{ b.run.ms }} мс
                        <span v-if="b.run.queryId" :title="b.run.queryId">{{ b.run.queryId.slice(0, 8) }}</span>
                    </span>
                </div>

                <div class="body" :class="{ dim: b.run.status === 'pending', fit: view === 'table' && b.run.rows.length > 0 }">
                    <Transition v-bind="collapse">
                        <p v-if="b.stale" class="notice warning stale" role="status">
                            Запрос изменён
                            <button class="btn" type="button" :disabled="b.check.status !== 'ok'" @click="b.runQuery()">Обновить</button>
                        </p>
                    </Transition>
                    <p v-if="truncated" class="notice warning" role="status">Ровно {{ b.run.query?.limit }} строк: возможно, обрезано по лимиту.</p>

                    <div v-if="b.run.rows.length === 0" class="empty">
                        <p class="heading">Ничего не найдено</p>
                        <p class="caption">Проверьте номер, ослабьте условия или увеличьте глубину обхода.</p>
                    </div>

                    <template v-else-if="view === 'path'">
                        <div class="rows">
                            <PathChain v-for="(row, index) in b.run.rows.slice(0, shown)" :key="index" :row="row" :index="index" :schema="schema" :specs="specs" />
                        </div>
                        <button v-if="shown < b.run.rows.length" class="btn more" type="button" @click="shown += 50">
                            Показать ещё {{ Math.min(50, b.run.rows.length - shown) }}
                        </button>
                    </template>

                    <ResultTable v-else :rows="b.run.rows" :schema="schema" />
                </div>
            </div>

            <div v-else-if="b.run.status === 'pending'" class="pad skeletons" role="status">
                <div class="skeleton" style="height: 72px"></div>
                <div class="skeleton" style="height: 72px"></div>
                <div class="skeleton" style="height: 72px"></div>
                <span class="visually-hidden">Идёт запрос к базе…</span>
            </div>

            <div v-else class="empty hint">
                <p class="heading">Результата пока нет</p>
                <p v-if="b.check.status === 'error'" class="caption">Запрос не прошёл проверку по модели. Исправьте отмеченное в конструкторе.</p>
                <p v-else class="caption">Соберите запрос и нажмите «Найти» <span class="kbd">{{ runHint }}</span></p>
            </div>
        </Transition>
    </div>
</template>

<style scoped>
.view {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
}

.result {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
}

.pad {
    padding: var(--sp-12) var(--sp-16);
}

.skeletons {
    display: grid;
    gap: var(--sp-8);
}

.toolbar {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    gap: var(--sp-8) var(--sp-16);
    align-items: center;
    justify-content: space-between;
    padding: var(--sp-8) var(--sp-16);
}

.meta {
    display: inline-flex;
    gap: var(--sp-8);
    color: var(--text-2);
    font-size: 12px;
}

.body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--sp-12);
    min-height: 0;
    padding: 0 var(--sp-16) var(--sp-16);
    transition: opacity var(--dur) var(--ease);
}

.body.dim {
    opacity: 0.45;
    pointer-events: none;
}

.stale {
    flex: none;
    grid-auto-flow: column;
    align-items: center;
    justify-content: space-between;
}

.rows {
    flex: none;
    border: 1px solid var(--line);
    border-radius: var(--r-md);
}

.rows > :last-child {
    border-bottom: 0;
}

.more {
    flex: none;
    align-self: flex-start;
}

.empty {
    display: grid;
    flex: none;
    gap: var(--sp-4);
    justify-items: start;
    padding: var(--sp-16);
    border-radius: var(--r-md);
    background: var(--fill);
}

.empty.hint {
    margin: var(--sp-16);
    padding: var(--sp-24);
}

@media (min-width: 960px) {
    .body {
        overflow: auto;
    }

    .body.fit {
        overflow: clip;
    }
}
</style>
