import type { InjectionKey, UnwrapNestedRefs } from 'vue'
import { computed, inject, reactive, ref, shallowRef, watch } from 'vue'
import { api, ApiError, asApiError, isAbort } from '../api/client'
import type { Example, GraphInfo, QueryJson, ResultRow, Schema, Translation } from '../api/types'
import { buildQuery } from '../model/build'
import { locate } from '../model/errors'
import { loadQuery } from '../model/load'
import { normalize } from '../model/normalize'
import { shortest } from '../model/reach'
import type { BuilderState } from '../model/state'
import { addStep, emptyState, removeStep, uid } from '../model/state'

export type TabId = 'model' | 'result' | 'code'
export type Status = 'idle' | 'pending' | 'ok' | 'error'

export interface CheckState {
    status: Status
    ms: number | null
    translation: Translation | null
    error: ApiError | null
}

export interface RunState {
    status: Status
    ms: number | null
    rows: ResultRow[]
    queryId: string
    error: ApiError | null
    query: QueryJson | null
    text: string
}

const DEBOUNCE = 300

const idleCheck = (): CheckState => ({ status: 'idle', ms: null, translation: null, error: null })
const idleRun = (): RunState => ({ status: 'idle', ms: null, rows: [], queryId: '', error: null, query: null, text: '' })

function shell(): BuilderState {
    return {
        from: { label: '', filters: [] },
        steps: [],
        path: true,
        targets: [],
        edges: [],
        order: [],
        limit: '',
    }
}

const elapsed = (started: number) => Math.round(performance.now() - started)

export function createBuilder() {
    const graphs = ref<GraphInfo[]>([])
    const graph = ref('')
    const schema = shallowRef<Schema | null>(null)
    const examples = ref<Example[]>([])
    const boot = reactive({ status: 'loading' as 'loading' | 'ready' | 'error', error: '' })
    const booted = ref(false)
    const state = reactive<BuilderState>(shell())
    const tab = ref<TabId>('model')
    const focusTick = ref(0)

    const check = ref<CheckState>(idleCheck())
    const run = ref<RunState>(idleRun())

    const loaded = reactive({ name: '', baseline: '' })
    const fresh = ref('')

    const query = computed(() => (schema.value ? buildQuery(schema.value, state) : null))
    const queryText = computed(() => (query.value ? JSON.stringify(query.value) : ''))

    const showGraphs = computed(() => booted.value && boot.status !== 'error' && graphs.value.length > 1)

    watch(
        () => [schema.value, JSON.stringify(state)] as const,
        () => {
            if (schema.value && state.from.label) {
                normalize(schema.value, state)
            }
        },
    )

    const activeExample = computed(() => (loaded.name !== '' && queryText.value === loaded.baseline ? loaded.name : ''))
    const stale = computed(() => run.value.status === 'ok' && run.value.text !== queryText.value)

    const failure = computed(() => (check.value.status === 'error' ? check.value.error : null))
    const located = computed(() => (failure.value?.status === 422 ? locate(failure.value.detail) : null))
    const fieldErrors = computed<Record<string, string>>(() => (located.value ? { [located.value.key]: located.value.message } : {}))
    const generalError = computed(() => (failure.value && !located.value ? failure.value.detail : ''))

    let timer: ReturnType<typeof setTimeout> | undefined
    let checkController: AbortController | undefined
    let runController: AbortController | undefined

    async function performCheck() {
        const current = query.value
        const name = graph.value

        if (!current || !name) {
            check.value = idleCheck()
            return
        }

        const controller = new AbortController()

        checkController = controller

        const started = performance.now()

        try {
            const translation = await api.translate(name, current, controller.signal)

            if (checkController === controller) {
                check.value = { status: 'ok', ms: elapsed(started), translation, error: null }
            }
        } catch (error) {
            if (isAbort(error) || checkController !== controller) {
                return
            }

            check.value = { status: 'error', ms: elapsed(started), translation: null, error: asApiError(error) }
        }
    }

    function scheduleCheck() {
        clearTimeout(timer)
        checkController?.abort()

        if (!query.value) {
            check.value = idleCheck()
            return
        }

        check.value = { ...check.value, status: 'pending' }
        timer = setTimeout(performCheck, DEBOUNCE)
    }

    watch(queryText, scheduleCheck)

    async function runQuery() {
        const current = query.value
        const text = queryText.value

        if (!current || check.value.status !== 'ok' || run.value.status === 'pending') {
            return
        }

        runController?.abort()

        const controller = new AbortController()

        runController = controller
        run.value = { ...run.value, status: 'pending' }

        const started = performance.now()

        try {
            const response = await api.query(graph.value, current, controller.signal)

            if (runController !== controller) {
                return
            }

            run.value = {
                status: 'ok',
                ms: elapsed(started),
                rows: response.results,
                queryId: response.query_id,
                error: null,
                query: current,
                text,
            }
        } catch (error) {
            if (isAbort(error) || runController !== controller) {
                return
            }

            run.value = { status: 'error', ms: elapsed(started), rows: [], queryId: '', error: asApiError(error), query: current, text }
        }
    }

    function replace(next: BuilderState) {
        Object.assign(state, next)
        scheduleCheck()
    }

    function loadExample(example: Example) {
        if (!schema.value) {
            return
        }

        const next = loadQuery(schema.value, example.query)

        fresh.value = ''
        loaded.name = example.name
        loaded.baseline = JSON.stringify(buildQuery(schema.value, next))
        replace(next)
    }

    function reset() {
        if (!schema.value) {
            return
        }

        loaded.name = ''
        replace(emptyState(schema.value))
        fresh.value = queryText.value
    }

    function begin(label: string, id?: unknown) {
        const current = schema.value
        const vertex = current?.vertices[label]

        if (!current || !vertex) {
            return
        }

        const next = emptyState(current, label)

        if (id !== undefined) {
            next.from.filters.push({ uid: uid(), property: vertex.id, op: 'eq', value: String(id), list: [] })
        }

        loaded.name = ''
        replace(next)
        fresh.value = queryText.value
        focusTick.value++
    }

    const startFrom = (label: string, id: unknown) => begin(label, id)
    const pickLabel = (label: string) => begin(label)

    function appendStep() {
        if (schema.value) {
            addStep(schema.value, state)
        }
    }

    const untouched = () => fresh.value !== '' && fresh.value === queryText.value

    function stepOrigin(): string {
        const last = state.steps[state.steps.length - 1]

        return last && !untouched() ? last.target.label : state.from.label
    }

    function canStepTo(label: string): boolean {
        return schema.value !== null && shortest(schema.value, stepOrigin(), label) !== null
    }

    function stepTo(label: string): boolean {
        const current = schema.value
        const plan = current ? shortest(current, stepOrigin(), label) : null

        if (!current || !plan) {
            return false
        }

        const dropFirst = untouched()

        addStep(current, state)

        if (dropFirst) {
            state.steps.splice(0, 1)
            state.targets.splice(0, 1)
            state.edges.splice(0, 1)
        }

        const step = state.steps[state.steps.length - 1]

        step.edge = plan.link.edge
        step.direction = plan.link.direction
        step.minHops = plan.depth
        step.maxHops = plan.depth
        step.target.label = label

        loaded.name = ''
        fresh.value = ''
        focusTick.value++

        return true
    }

    async function selectGraph(name: string) {
        graph.value = name
        schema.value = null
        examples.value = []

        if (boot.status !== 'error') {
            boot.status = 'loading'
        }

        clearTimeout(timer)
        checkController?.abort()
        runController?.abort()
        check.value = idleCheck()
        run.value = idleRun()
        loaded.name = ''
        loaded.baseline = ''

        try {
            const [loadedSchema, loadedExamples] = await Promise.all([api.schema(name), api.examples(name)])

            if (graph.value !== name) {
                return
            }

            schema.value = loadedSchema
            examples.value = loadedExamples

            if (loadedExamples.length > 0) {
                loadExample(loadedExamples[0])
            } else {
                replace(emptyState(loadedSchema))
            }

            booted.value = true
            boot.status = 'ready'
            boot.error = ''
        } catch (error) {
            if (graph.value === name) {
                fail(asApiError(error).detail)
            }
        }
    }

    function fail(detail: string) {
        boot.status = 'error'
        boot.error = detail
    }

    async function init() {
        booted.value = false
        graphs.value = []
        boot.status = 'loading'
        boot.error = ''

        try {
            const list = await api.graphs()

            graphs.value = list

            if (list.length === 0) {
                fail('Сервис не подключил ни одного графа')
                return
            }

            const size = (item: GraphInfo) => item.vertices.length + item.edges.length
            const chosen = list.find((item) => item.graph === graph.value) ?? [...list].sort((a, b) => size(b) - size(a))[0]

            await selectGraph(chosen.graph)
        } catch (error) {
            fail(asApiError(error).detail)
        }
    }

    return {
        graphs,
        graph,
        schema,
        examples,
        boot,
        showGraphs,
        state,
        tab,
        focusTick,
        check,
        run,
        query,
        activeExample,
        stale,
        fieldErrors,
        generalError,
        init,
        selectGraph,
        runQuery,
        loadExample,
        reset,
        startFrom,
        pickLabel,
        stepOrigin,
        canStepTo,
        stepTo,
        appendStep,
        removeStep: (index: number) => removeStep(state, index),
    }
}

export type Builder = UnwrapNestedRefs<ReturnType<typeof createBuilder>>

export const builderKey: InjectionKey<Builder> = Symbol('builder')

export function useBuilder(): Builder {
    const builder = inject(builderKey)

    if (!builder) {
        throw new Error('builder не предоставлен')
    }

    return builder
}
