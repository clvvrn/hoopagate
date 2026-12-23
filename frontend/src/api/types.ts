export type PropType = 'string' | 'number' | 'bool' | 'datetime'
export type Direction = 'outgoing' | 'incoming'
export type Operator = 'eq' | 'ne' | 'gt' | 'gte' | 'lt' | 'lte' | 'in'

export interface GraphInfo {
    graph: string
    description: string
    max_hops: number
    vertices: string[]
    edges: string[]
}

export interface Vertex {
    id: string
    title?: string
    titles?: Record<string, string>
    pos?: [number, number]
    properties: Record<string, PropType>
}

export interface Edge {
    title?: string
    outgoing?: string
    incoming?: string
    properties: Record<string, PropType> | null
    connects: [string, string][]
}

export interface Schema {
    graph: string
    description: string
    max_hops: number
    vertices: Record<string, Vertex>
    edges: Record<string, Edge>
    operators: Record<PropType, Operator[]>
    order_by: string[]
}

export type Scalar = string | number | boolean
export type WhereValue = Scalar | Partial<Record<Operator, Scalar | Scalar[]>>
export type Where = Record<string, WhereValue>

export interface NodeJson {
    label: string
    where?: Where
}

export interface FollowJson {
    edge: string
    direction: Direction
    min_hops?: number
    max_hops: number
    where?: Where
}

export interface StepJson {
    follow: FollowJson
    target: NodeJson
}

export interface OrderJson {
    field: string
    direction?: 'asc' | 'desc'
}

export interface QueryJson {
    from: NodeJson
    follow?: FollowJson
    target?: NodeJson
    steps?: StepJson[]
    return: string[]
    order_by?: OrderJson[]
    limit?: number
}

export interface Example {
    name: string
    title: string
    query: QueryJson
}

export interface Translation {
    cypher: string
    sql: string
    params: Record<string, unknown> | null
}

export type Properties = Record<string, unknown>

export interface TargetResult {
    label: string
    properties: Properties
}

export interface EdgeResult {
    properties: Properties | Properties[]
}

export interface PathEntry {
    label: string
    id: unknown
    edge_to_next: string | null
}

export interface StepResult {
    step: number
    target?: TargetResult
    edge?: EdgeResult
}

export interface ResultRow {
    target?: TargetResult
    edge?: EdgeResult
    path?: PathEntry[]
    steps?: StepResult[]
}

export interface QueryResponse {
    query_id: string
    results: ResultRow[]
}
