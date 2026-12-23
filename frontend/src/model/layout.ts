import type { Schema } from '../api/types'
import type { MapLayout } from './grid'
import { gridLayout } from './grid'
import { vertexTitle } from './labels'

const COLUMNS = 4

function widthOf(title: string): number {
    return Math.max(88, Math.ceil(title.length * 6.6) + 32)
}

interface Link {
    edge: string
    a: string
    b: string
    both: boolean
}

function links(schema: Schema): Link[] {
    const result: Link[] = []

    for (const edge of Object.keys(schema.edges).sort()) {
        const seen = new Map<string, Link>()

        for (const [a, b] of schema.edges[edge].connects) {
            const reverse = seen.get(`${b}>${a}`)

            if (a !== b && reverse) {
                reverse.both = true
                continue
            }

            const link = { edge, a, b, both: false }

            seen.set(`${a}>${b}`, link)
            result.push(link)
        }
    }

    return result
}

function positions(schema: Schema, labels: string[]): Map<string, [number, number]> {
    if (labels.every((label) => schema.vertices[label].pos)) {
        return new Map(labels.map((label) => [label, schema.vertices[label].pos as [number, number]]))
    }

    return new Map(labels.map((label, index) => [label, [index % COLUMNS, Math.floor(index / COLUMNS)]]))
}

export function layoutSchema(schema: Schema): MapLayout {
    const labels = Object.keys(schema.vertices).sort()

    if (labels.length === 0) {
        return { width: 0, height: 0, nodes: [], edges: [] }
    }

    const connections = links(schema).filter((link) => schema.vertices[link.a] && schema.vertices[link.b])
    const titles = new Map(labels.map((label) => [label, vertexTitle(schema, label)]))
    const widths = new Map(labels.map((label) => [label, widthOf(titles.get(label) ?? label)]))

    return gridLayout(positions(schema, labels), titles, widths, connections)
}
