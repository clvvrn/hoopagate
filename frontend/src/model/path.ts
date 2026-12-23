import type { Direction, EdgeResult, PathEntry, QueryJson, ResultRow, Schema, TargetResult } from '../api/types'

export interface StepSpec {
    edge: string
    direction: Direction
    min: number
    max: number
    target: string
}

export interface Hop {
    edge: string
    direction: Direction | null
}

export interface PathShape {
    hops: Hop[]
    ends: Set<number>
}

export interface RowPart {
    index: number
    target?: TargetResult
    edge?: EdgeResult
}

export function rowParts(row: ResultRow): RowPart[] {
    if (row.steps) {
        return row.steps.map((step) => ({ index: step.step, target: step.target, edge: step.edge }))
    }

    return [{ index: -1, target: row.target, edge: row.edge }]
}

export function stepSpecs(query: QueryJson): StepSpec[] {
    const steps = query.steps ?? (query.follow && query.target ? [{ follow: query.follow, target: query.target }] : [])

    return steps.map((step) => ({
        edge: step.follow.edge,
        direction: step.follow.direction,
        min: step.follow.min_hops ?? 1,
        max: step.follow.max_hops,
        target: step.target.label,
    }))
}

function fits(schema: Schema, spec: StepSpec, from: PathEntry, to: PathEntry): boolean {
    if (from.edge_to_next !== spec.edge) {
        return false
    }

    const pair: [string, string] = spec.direction === 'outgoing' ? [from.label, to.label] : [to.label, from.label]

    return (schema.edges[spec.edge]?.connects ?? []).some(([a, b]) => a === pair[0] && b === pair[1])
}

function assign(schema: Schema, specs: StepSpec[], path: PathEntry[], k: number, position: number): number[] | null {
    if (k === specs.length) {
        return position === path.length - 1 ? [] : null
    }

    const spec = specs[k]

    for (let length = 1; position + length < path.length && length <= spec.max; length++) {
        if (!fits(schema, spec, path[position + length - 1], path[position + length])) {
            break
        }

        if (length < spec.min || path[position + length].label !== spec.target) {
            continue
        }

        const rest = assign(schema, specs, path, k + 1, position + length)

        if (rest) {
            return [length, ...rest]
        }
    }

    return null
}

export function shapePath(schema: Schema, specs: StepSpec[], path: PathEntry[]): PathShape {
    const lengths = path.length > 1 ? assign(schema, specs, path, 0, 0) : null

    if (!lengths) {
        return {
            hops: path.slice(0, -1).map((entry) => ({ edge: entry.edge_to_next ?? '', direction: null })),
            ends: new Set(),
        }
    }

    const hops: Hop[] = []
    const ends = new Set<number>()

    let position = 0

    lengths.forEach((length, k) => {
        for (let i = 0; i < length; i++) {
            hops.push({ edge: specs[k].edge, direction: specs[k].direction })
        }

        position += length
        ends.add(position)
    })

    return { hops, ends }
}
