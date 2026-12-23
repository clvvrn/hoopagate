import type { Direction, Operator, PropType, Schema } from '../api/types'
import { links, targets } from './reach'

let counter = 0

export const uid = () => ++counter

export interface FilterRow {
    uid: number
    property: string
    op: Operator
    value: string
    list: string[]
}

export interface NodeState {
    label: string
    filters: FilterRow[]
}

export interface StepState {
    uid: number
    edge: string
    direction: Direction
    minHops: number
    maxHops: number
    edgeFilters: FilterRow[]
    target: NodeState
}

export interface OrderRow {
    uid: number
    field: string
    direction: 'asc' | 'desc'
}

export interface BuilderState {
    from: NodeState
    steps: StepState[]
    path: boolean
    targets: boolean[]
    edges: boolean[]
    order: OrderRow[]
    limit: string
}

export const PATH_LENGTH = 'path.length'

export const orderField = (step: number, property: string) => `target:${step}:${property}`

export function parseOrderField(field: string): { step: number; property: string } | null {
    const match = /^target:(\d+):(.+)$/.exec(field)

    return match ? { step: Number(match[1]), property: match[2] } : null
}

export function defaultValue(type: PropType): string {
    return type === 'bool' ? 'true' : ''
}

export function newFilter(property: string, type: PropType): FilterRow {
    return { uid: uid(), property, op: 'eq', value: defaultValue(type), list: [] }
}

export function newStep(schema: Schema, from: string): StepState | null {
    const [link] = links(schema, from)
    if (!link) {
        return null
    }

    const [target] = targets(schema, from, link, 1, 1).concat(targets(schema, from, link, 1, schema.max_hops))

    return {
        uid: uid(),
        edge: link.edge,
        direction: link.direction,
        minHops: 1,
        maxHops: 1,
        edgeFilters: [],
        target: { label: target?.label ?? from, filters: [] },
    }
}

export function startLabel(schema: Schema): string {
    const labels = Object.keys(schema.vertices)

    return labels.find((label) => links(schema, label).length > 0) ?? labels[0] ?? ''
}

export function emptyState(schema: Schema, label: string = startLabel(schema)): BuilderState {
    const step = newStep(schema, label)

    return {
        from: { label, filters: [] },
        steps: step ? [step] : [],
        path: true,
        targets: [true],
        edges: [false],
        order: [],
        limit: '',
    }
}

export function addStep(schema: Schema, state: BuilderState): void {
    const last = state.steps[state.steps.length - 1]
    const step = newStep(schema, last ? last.target.label : state.from.label)

    if (step) {
        state.steps.push(step)
        state.targets.push(true)
        state.edges.push(false)
    }
}

export function removeStep(state: BuilderState, index: number): void {
    if (state.steps.length < 2) {
        return
    }

    state.steps.splice(index, 1)
    state.targets.splice(index, 1)
    state.edges.splice(index, 1)

    state.order = state.order.filter((row) => parseOrderField(row.field)?.step !== index)

    for (const row of state.order) {
        const parsed = parseOrderField(row.field)

        if (parsed && parsed.step > index) {
            row.field = orderField(parsed.step - 1, parsed.property)
        }
    }
}
