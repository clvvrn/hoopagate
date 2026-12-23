import type { PropType, Schema } from '../api/types'
import { edgeProperties, vertexProperties } from './labels'
import { hasLink, links, targets } from './reach'
import type { BuilderState, FilterRow } from './state'
import { newStep, parseOrderField, PATH_LENGTH, startLabel } from './state'

function clamp(value: number, low: number, high: number): number {
    const whole = Number.isFinite(value) ? Math.trunc(value) : low

    return Math.min(Math.max(whole, low), high)
}

function fixFilters(schema: Schema, rows: FilterRow[], properties: Record<string, PropType>): void {
    for (let i = rows.length - 1; i >= 0; i--) {
        const row = rows[i]
        const type = properties[row.property]

        if (!type) {
            rows.splice(i, 1)
            continue
        }

        if (!schema.operators[type].includes(row.op)) {
            row.op = 'eq'
        }

        if (type === 'bool' && row.value !== 'true' && row.value !== 'false') {
            row.value = 'true'
        }
    }
}

export function normalize(schema: Schema, state: BuilderState): void {
    if (!schema.vertices[state.from.label]) {
        state.from.label = startLabel(schema)
    }

    fixFilters(schema, state.from.filters, vertexProperties(schema, state.from.label))

    if (state.steps.length === 0) {
        const step = newStep(schema, state.from.label)

        if (step) {
            state.steps.push(step)
        }
    }

    let current = state.from.label

    for (let i = 0; i < state.steps.length; i++) {
        const step = state.steps[i]
        const options = links(schema, current)

        if (options.length === 0) {
            state.steps.splice(i)
            break
        }

        if (!hasLink(options, step.edge, step.direction)) {
            step.edge = options[0].edge
            step.direction = options[0].direction
        }

        step.maxHops = clamp(step.maxHops, 1, schema.max_hops)
        step.minHops = clamp(step.minHops, 1, step.maxHops)

        const link = { edge: step.edge, direction: step.direction }

        let reachable = targets(schema, current, link, step.minHops, step.maxHops)

        if (reachable.length === 0) {
            step.minHops = 1
            reachable = targets(schema, current, link, 1, step.maxHops)
        }

        if (reachable.length === 0) {
            step.maxHops = schema.max_hops
            reachable = targets(schema, current, link, 1, step.maxHops)
        }

        if (!reachable.some((item) => item.label === step.target.label)) {
            step.target.label = reachable[0]?.label ?? step.target.label
        }

        fixFilters(schema, step.target.filters, vertexProperties(schema, step.target.label))
        fixFilters(schema, step.edgeFilters, edgeProperties(schema, step.edge))

        current = step.target.label
    }

    while (state.targets.length < state.steps.length) {
        state.targets.push(true)
    }

    while (state.edges.length < state.steps.length) {
        state.edges.push(false)
    }

    state.targets.length = state.steps.length
    state.edges.length = state.steps.length

    const order = state.order.filter((row) => {
        if (row.field === PATH_LENGTH) {
            return true
        }

        const parsed = parseOrderField(row.field)
        const step = parsed ? state.steps[parsed.step] : undefined

        return Boolean(parsed && step && vertexProperties(schema, step.target.label)[parsed.property])
    })

    if (order.length !== state.order.length) {
        state.order = order
    }
}
