<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '../../api/types'
import { useBuilder } from '../../composables/useBuilder'
import { locate } from '../../model/errors'
import { runHint } from '../../model/format'
import { collapse } from '../ui/collapse'
import Icon from '../ui/Icon.vue'
import AdvancedBlock from './AdvancedBlock.vue'
import FromBlock from './FromBlock.vue'
import ScenarioPicker from './ScenarioPicker.vue'
import StepBlock from './StepBlock.vue'

const b = useBuilder()

const schema = computed(() => b.schema as Schema)
const failedFields = computed(() => Object.keys(b.fieldErrors).length > 0)

const status = computed(() => {
    const check = b.check

    if (check.status === 'pending') {
        return { kind: 'pending', text: 'Проверка…' }
    }

    if (check.status === 'ok') {
        return { kind: 'ok', text: `Запрос корректен · ${check.ms} мс` }
    }

    if (check.status === 'error' && check.error) {
        const located = check.error.status === 422 ? locate(check.error.detail) : null

        return { kind: 'error', text: located ? 'Исправьте отмеченное поле' : check.error.detail }
    }

    return { kind: 'idle', text: 'Соберите запрос' }
})

const canRun = computed(() => b.check.status === 'ok' && b.run.status !== 'pending')
</script>

<template>
    <div id="builder" class="builder" role="group" aria-label="Конструктор запроса">
        <header>
            <ScenarioPicker>
                <button class="btn ghost" type="button" title="Очистить конструктор" @click="b.reset()">Сбросить</button>
            </ScenarioPicker>
        </header>

        <FromBlock :schema="schema" :state="b.state" :errors="b.fieldErrors" />

        <TransitionGroup tag="div" v-bind="collapse">
            <StepBlock
                v-for="(step, index) in b.state.steps"
                :key="step.uid"
                :schema="schema"
                :state="b.state"
                :step="step"
                :index="index"
                :errors="b.fieldErrors"
                @remove="b.removeStep(index)"
            />
        </TransitionGroup>

        <div class="more">
            <button class="btn link" type="button" title="Следующий шаг начинается там, где закончился предыдущий" @click="b.appendStep()">
                <Icon name="plus" />
                Ещё шаг
            </button>
        </div>

        <AdvancedBlock :schema="schema" :state="b.state" :errors="b.fieldErrors" />

        <footer>
            <p class="status" :class="status.kind" role="status" :aria-busy="b.check.status === 'pending'">
                <span class="dot" :class="status.kind" aria-hidden="true"></span>
                <span>{{ status.text }}</span>
            </p>
            <p v-if="b.generalError && !failedFields" class="error-text" role="alert">{{ b.generalError }}</p>
            <button class="btn primary run" type="button" :disabled="!canRun" @click="b.runQuery()">
                <span v-if="b.run.status === 'pending'" class="spinner" aria-hidden="true"></span>
                {{ b.run.status === 'pending' ? 'Ищу…' : 'Найти' }}
                <span class="kbd" aria-hidden="true">{{ runHint }}</span>
            </button>
        </footer>
    </div>
</template>

<style scoped>
.builder {
    min-width: 0;
}

header {
    padding: var(--sp-12);
    border-bottom: 1px solid var(--line);
}

.more {
    padding: var(--sp-8) var(--sp-12);
    border-bottom: 1px solid var(--line);
}

footer {
    position: sticky;
    bottom: 0;
    display: grid;
    gap: var(--sp-8);
    padding: var(--sp-12);
    background: var(--surface);
    border-top: 1px solid var(--line);
}

.status {
    display: flex;
    gap: var(--sp-8);
    align-items: center;
    color: var(--text-2);
    font-size: 12px;
    line-height: 16px;
    transition: color var(--dur) var(--ease);
}

.status.error {
    color: var(--danger);
}

.run {
    position: relative;
    width: 100%;
    min-height: 36px;
}

.run .kbd {
    position: absolute;
    right: var(--sp-8);
}

.run:disabled .kbd {
    opacity: 0.7;
}

.spinner {
    width: 16px;
    height: 16px;
    border: 2px solid currentColor;
    border-right-color: transparent;
    border-radius: 50%;
    animation: spin 700ms linear infinite;
}

@keyframes spin {
    to {
        transform: rotate(360deg);
    }
}

@media (min-width: 960px) {
    .builder {
        height: 100%;
        overflow-y: auto;
    }

    header {
        position: sticky;
        top: 0;
        z-index: 1;
        background: var(--surface);
    }
}
</style>
