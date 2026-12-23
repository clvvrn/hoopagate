import type { Direction, Schema } from '../api/types'

export interface Reach {
    label: string
    lo: number
    hi: number
}

export interface Link {
    edge: string
    direction: Direction
}

export function reach(schema: Schema, edge: string, from: string, direction: Direction, min: number, max: number): Reach[] {
    const connects = schema.edges[edge]?.connects ?? []
    const outgoing = direction === 'outgoing'
    const found = new Map<string, Reach>()

    let frontier = new Set([from])

    for (let depth = 1; depth <= max && frontier.size > 0; depth++) {
        const next = new Set<string>()

        for (const [first, second] of connects) {
            const head = outgoing ? first : second
            const tail = outgoing ? second : first

            if (frontier.has(head)) {
                next.add(tail)
            }
        }

        if (depth >= min) {
            for (const label of next) {
                const known = found.get(label)

                if (known) {
                    known.hi = depth
                } else {
                    found.set(label, { label, lo: depth, hi: depth })
                }
            }
        }

        frontier = next
    }

    return [...found.values()]
}

export function links(schema: Schema, from: string): Link[] {
    const result: Link[] = []

    for (const edge of Object.keys(schema.edges)) {
        for (const direction of ['outgoing', 'incoming'] as const) {
            if (reach(schema, edge, from, direction, 1, schema.max_hops).length > 0) {
                result.push({ edge, direction })
            }
        }
    }

    return result
}

export function targets(schema: Schema, from: string, link: Link, min: number, max: number): Reach[] {
    return reach(schema, link.edge, from, link.direction, min, max)
}

export function hasLink(options: Link[], edge: string, direction: Direction): boolean {
    return options.some((option) => option.edge === edge && option.direction === direction)
}

export function shortest(schema: Schema, from: string, label: string): { link: Link; depth: number } | null {
    let best: { link: Link; depth: number } | null = null

    for (const link of links(schema, from)) {
        const found = targets(schema, from, link, 1, schema.max_hops).find((item) => item.label === label)

        if (found && (!best || found.lo < best.depth)) {
            best = { link, depth: found.lo }
        }
    }

    return best
}
