<script setup lang="ts">
import { computed, ref } from 'vue'
import { useBuilder } from '../../composables/useBuilder'
import { useToast } from '../../composables/useToast'
import Icon from '../ui/Icon.vue'
import Segmented from '../ui/Segmented.vue'
import CodeView from './CodeView.vue'

type Kind = 'cypher' | 'sql' | 'json'

const b = useBuilder()
const { copy } = useToast()
const kind = ref<Kind>('cypher')

const options: { value: Kind; label: string }[] = [
    { value: 'cypher', label: 'Cypher' },
    { value: 'sql', label: 'SQL' },
    { value: 'json', label: 'JSON' },
]

const queryJson = computed(() => (b.query ? JSON.stringify(b.query, null, 4) : ''))

const curl = computed(() => {
    if (!b.query) {
        return ''
    }

    const body = JSON.stringify(b.query, null, 4).replaceAll("'", "'\\''")

    return `curl -X POST ${location.origin}/graphs/${encodeURIComponent(b.graph)}/query \\\n    -H 'Content-Type: application/json' \\\n    -d '${body}'`
})

const code = computed(() => {
    if (kind.value === 'json') {
        return queryJson.value
    }

    return (kind.value === 'cypher' ? b.check.translation?.cypher : b.check.translation?.sql) ?? ''
})

const label = computed(() => options.find((item) => item.value === kind.value)?.label ?? '')

const paramLines = computed(() => {
    const params = b.check.translation?.params

    return params ? Object.entries(params).map(([key, value]) => `$${key} = ${JSON.stringify(value)}`).join('\n') : ''
})

const failed = computed(() => kind.value !== 'json' && b.check.status === 'error' && b.check.error)
const ready = computed(() => code.value !== '' && !failed.value)
const waiting = computed(() => code.value === '' && !failed.value)
</script>

<template>
    <div class="code-tab">
        <div class="toolbar">
            <Segmented v-model="kind" :options="options" label="Вид запроса" />

            <div class="copy">
                <button class="btn ghost" type="button" :disabled="!ready" :title="`Копировать ${label}`" @click="copy(code, label)">
                    <Icon name="copy" />
                    <span class="text">Копировать</span>
                </button>
                <button v-if="kind === 'json'" class="btn ghost" type="button" :disabled="!ready" title="Копировать как команду curl" @click="copy(curl, 'curl')">
                    <Icon name="copy" />
                    <span class="text">curl</span>
                </button>
            </div>
        </div>

        <div v-if="failed" class="notice error" role="alert">
            <p class="heading">Запрос не прошёл проверку</p>
            <p>{{ failed.detail }}</p>
        </div>

        <div v-else-if="waiting" class="skeletons" role="status">
            <div class="skeleton" style="height: 20px"></div>
            <div class="skeleton" style="height: 20px; width: 70%"></div>
            <div class="skeleton" style="height: 20px; width: 85%"></div>
            <span class="visually-hidden">{{ b.check.status === 'pending' ? 'Проверка…' : 'Запроса пока нет' }}</span>
        </div>

        <div v-else class="code" :class="{ updating: kind !== 'json' && b.check.status === 'pending' }">
            <CodeView :text="code" :language="kind === 'json' ? 'json' : 'code'" />
            <div v-if="kind === 'cypher' && paramLines" class="params">
                <p class="heading">Параметры</p>
                <pre class="mono">{{ paramLines }}</pre>
            </div>
        </div>
    </div>
</template>

<style scoped>
.code-tab {
    display: grid;
    gap: var(--sp-12);
    align-content: start;
    padding: var(--sp-12) var(--sp-16) var(--sp-16);
}

.toolbar {
    display: flex;
    flex-wrap: nowrap;
    gap: var(--sp-8);
    align-items: center;
    justify-content: space-between;
    min-height: 32px;
}

.copy {
    display: flex;
    flex: none;
    gap: var(--sp-4);
}

@media (max-width: 479px) {
    .copy .text {
        display: none;
    }

    .copy .btn {
        padding: 0 var(--sp-8);
    }
}

.code,
.skeletons {
    display: grid;
    gap: var(--sp-12);
    min-width: 0;
}

.code.updating {
    opacity: 0.5;
    transition: opacity var(--dur) var(--ease);
}

.params {
    display: grid;
    gap: var(--sp-8);
}

.params pre {
    margin: 0;
    padding: var(--sp-12);
    overflow: auto;
    border-radius: var(--r-sm);
    background: var(--fill);
    font-size: 12px;
    line-height: 20px;
}
</style>
