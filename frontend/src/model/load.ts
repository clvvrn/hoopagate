import type { FollowJson, NodeJson, Operator, QueryJson, Scalar, Schema, StepJson, Where } from '../api/types'
import type { BuilderState, FilterRow, NodeState, StepState } from './state'
import { emptyState, orderField, PATH_LENGTH, uid } from './state'

function rowsOf(where: Where | undefined): FilterRow[] {
    const rows: FilterRow[] = []

    for (const [property, operand] of Object.entries(where ?? {})) {
        const operators: Partial<Record<Operator, Scalar | Scalar[]>> =
            typeof operand === 'object' && operand !== null ? operand : { eq: operand }

        for (const [op, value] of Object.entries(operators) as [Operator, Scalar | Scalar[]][]) {
            if (Array.isArray(value)) {
                rows.push({ uid: uid(), property, op, value: '', list: value.map(String) })
            } else {
                rows.push({ uid: uid(), property, op, value: String(value), list: [] })
            }
        }
    }

    return rows
}

function nodeOf(node: NodeJson): NodeState {
    return { label: node.label, filters: rowsOf(node.where) }
}

function stepOf(follow: FollowJson, target: NodeJson): StepState {
    return {
        uid: uid(),
        edge: follow.edge,
        direction: follow.direction,
        minHops: follow.min_hops ?? 1,
        maxHops: follow.max_hops,
        edgeFilters: rowsOf(follow.where),
        target: nodeOf(target),
    }
}

function stepJsons(query: QueryJson): StepJson[] {
    if (query.steps) {
        return query.steps
    }

    return query.follow && query.target ? [{ follow: query.follow, target: query.target }] : []
}

export function loadQuery(schema: Schema, query: QueryJson): BuilderState {
    const steps = stepJsons(query)

    if (steps.length === 0) {
        return emptyState(schema, query.from.label)
    }

    const flat = !query.steps
    const prefix = (index: number) => (flat ? '' : `steps[${index}].`)
    const state: BuilderState = {
        from: nodeOf(query.from),
        steps: steps.map((step) => stepOf(step.follow, step.target)),
        path: query.return.includes('path'),
        targets: steps.map((_, i) => query.return.includes(`${prefix(i)}target.properties`)),
        edges: steps.map((_, i) => query.return.includes(`${prefix(i)}edge.properties`)),
        order: [],
        limit: query.limit === undefined ? '' : String(query.limit),
    }

    for (const row of query.order_by ?? []) {
        const direction = row.direction ?? 'asc'

        if (row.field === PATH_LENGTH) {
            state.order.push({ uid: uid(), field: PATH_LENGTH, direction })
            continue
        }

        const match = /^(?:steps\[(\d+)\]\.)?target\.(.+)$/.exec(row.field)

        if (match) {
            state.order.push({ uid: uid(), field: orderField(match[1] === undefined ? 0 : Number(match[1]), match[2]), direction })
        }
    }

    return state
}
