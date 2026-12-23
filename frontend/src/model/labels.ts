import type { Direction, Operator, PropType, Schema } from '../api/types'

export function vertexTitle(schema: Schema, label: string): string {
    return schema.vertices[label]?.title || label
}

export function propTitle(schema: Schema, label: string, property: string): string {
    return schema.vertices[label]?.titles?.[property] || property
}

export function edgeTitle(schema: Schema, edge: string): string {
    return schema.edges[edge]?.title || edge
}

export function directionPhrase(schema: Schema, edge: string, direction: Direction): string {
    const item = schema.edges[edge]
    const title = edgeTitle(schema, edge)

    if (direction === 'outgoing') {
        return item?.outgoing || `${title} →`
    }

    return item?.incoming || `← ${title}`
}

export function vertexProperties(schema: Schema, label: string): Record<string, PropType> {
    return schema.vertices[label]?.properties ?? {}
}

export function edgeProperties(schema: Schema, edge: string): Record<string, PropType> {
    return schema.edges[edge]?.properties ?? {}
}

const operatorTitles: Record<Operator, string> = {
    eq: 'равно',
    ne: 'не равно',
    gt: 'больше',
    gte: 'не меньше',
    lt: 'меньше',
    lte: 'не больше',
    in: 'одно из',
}

export function operatorTitle(operator: Operator): string {
    return operatorTitles[operator]
}
