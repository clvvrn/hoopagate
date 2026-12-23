import type {
    FollowJson,
    NodeJson,
    OrderJson,
    PropType,
    QueryJson,
    Scalar,
    Schema,
    StepJson,
    Where,
    WhereValue,
} from '../api/types'
import { edgeProperties, vertexProperties } from './labels'
import type { BuilderState, FilterRow, StepState } from './state'
import { parseOrderField, PATH_LENGTH } from './state'

function scalar(type: PropType, text: string): Scalar | undefined {
    switch (type) {
        case 'number': {
            if (text.trim() === '') {
                return undefined
            }

            const value = Number(text)

            return Number.isFinite(value) ? value : undefined
        }
        case 'bool':
            return text === 'true'
        default:
            return text === '' ? undefined : text
    }
}

export function filterReady(type: PropType, row: FilterRow): boolean {
    if (row.op === 'in') {
        return row.list.some((item) => scalar(type, item) !== undefined)
    }

    return scalar(type, row.value) !== undefined
}

export function whereOf(rows: FilterRow[], properties: Record<string, PropType>): Where | undefined {
    const grouped = new Map<string, Partial<Record<FilterRow['op'], Scalar | Scalar[]>>>()

    for (const row of rows) {
        const type = properties[row.property]

        if (!type) {
            continue
        }

        let operand: Scalar | Scalar[] | undefined

        if (row.op === 'in') {
            const list = row.list.map((item) => scalar(type, item)).filter((item): item is Scalar => item !== undefined)

            operand = list.length > 0 ? list : undefined
        } else {
            operand = scalar(type, row.value)
        }

        if (operand === undefined) {
            continue
        }

        const operators = grouped.get(row.property) ?? {}

        if (!(row.op in operators)) {
            operators[row.op] = operand
        }

        grouped.set(row.property, operators)
    }

    if (grouped.size === 0) {
        return undefined
    }

    const where: Where = {}

    for (const [property, operators] of grouped) {
        const keys = Object.keys(operators)
        const only = operators[keys[0] as FilterRow['op']]

        where[property] = keys.length === 1 && keys[0] === 'eq' ? (only as WhereValue) : operators
    }

    return where
}

function nodeOf(label: string, rows: FilterRow[], properties: Record<string, PropType>): NodeJson {
    const where = whereOf(rows, properties)

    return where ? { label, where } : { label }
}

function followOf(schema: Schema, step: StepState): FollowJson {
    const follow: FollowJson =
        step.minHops > 1
            ? { edge: step.edge, direction: step.direction, min_hops: step.minHops, max_hops: step.maxHops }
            : { edge: step.edge, direction: step.direction, max_hops: step.maxHops }

    if (step.maxHops === 1) {
        const where = whereOf(step.edgeFilters, edgeProperties(schema, step.edge))

        if (where) {
            follow.where = where
        }
    }

    return follow
}

export function buildQuery(schema: Schema, state: BuilderState): QueryJson | null {
    if (!schema.vertices[state.from.label] || state.steps.length === 0) {
        return null
    }

    const flat = state.steps.length === 1

    const steps: StepJson[] = state.steps.map((step) => ({
        follow: followOf(schema, step),
        target: nodeOf(step.target.label, step.target.filters, vertexProperties(schema, step.target.label)),
    }))

    const returns: string[] = []

    state.steps.forEach((_, i) => {
        const prefix = flat ? '' : `steps[${i}].`

        if (state.targets[i]) {
            returns.push(`${prefix}target.properties`)
        }

        if (state.edges[i]) {
            returns.push(`${prefix}edge.properties`)
        }
    })

    if (state.path) {
        returns.push('path')
    }

    const query = {
        from: nodeOf(state.from.label, state.from.filters, vertexProperties(schema, state.from.label)),
    } as QueryJson

    if (flat) {
        query.follow = steps[0].follow
        query.target = steps[0].target
    } else {
        query.steps = steps
    }

    query.return = returns

    if (state.order.length > 0) {
        query.order_by = state.order.map((row): OrderJson => {
            const parsed = parseOrderField(row.field)
            const field = parsed ? `${flat ? '' : `steps[${parsed.step}].`}target.${parsed.property}` : PATH_LENGTH

            return row.direction === 'desc' ? { field, direction: 'desc' } : { field }
        })
    }

    const limit = String(state.limit).trim()

    if (limit !== '' && Number.isFinite(Number(limit))) {
        query.limit = Number(limit)
    }

    return query
}
