export interface Point {
    x: number
    y: number
}

export interface MapNode {
    label: string
    title: string
    x: number
    y: number
    w: number
    h: number
}

export interface MapEdge {
    key: string
    edge: string
    from: string
    to: string
    both: boolean
    d: string
    lx: number
    ly: number
    lw: number
    lh: number
    loop: boolean
    points: Point[]
}

export interface MapLayout {
    width: number
    height: number
    nodes: MapNode[]
    edges: MapEdge[]
}

const CORNER = 4

function rounded(points: Point[]): string {
    const f = (value: number) => Number(value.toFixed(1))

    let d = `M${f(points[0].x)},${f(points[0].y)}`

    for (let i = 1; i < points.length - 1; i++) {
        const prev = points[i - 1]
        const point = points[i]
        const next = points[i + 1]

        const before = Math.hypot(point.x - prev.x, point.y - prev.y)
        const after = Math.hypot(next.x - point.x, next.y - point.y)
        const radius = Math.min(CORNER, before / 2, after / 2)

        if (radius === 0) {
            d += ` L${f(point.x)},${f(point.y)}`
            continue
        }

        const ax = point.x + ((prev.x - point.x) / before) * radius
        const ay = point.y + ((prev.y - point.y) / before) * radius
        const bx = point.x + ((next.x - point.x) / after) * radius
        const by = point.y + ((next.y - point.y) / after) * radius

        d += ` L${f(ax)},${f(ay)} Q${f(point.x)},${f(point.y)} ${f(bx)},${f(by)}`
    }

    const last = points[points.length - 1]

    return `${d} L${f(last.x)},${f(last.y)}`
}


export interface GridLink {
    edge: string
    a: string
    b: string
    both: boolean
}

interface Cell extends MapNode {
    col: number
    row: number
    cx: number
    cy: number
}

const NODE_HEIGHT = 36
const PAD_X = 24
const PAD_Y = 36
const COL_GAP = 128
const ROW_GAP = 84
const LABEL_HEIGHT = 14
const LABEL_CHAR = 7
const LOOP = 12

interface Route {
    link: GridLink
    points: Point[]
}

const horizontal = (p: Point, q: Point) => p.y === q.y

function segments(points: Point[]): [Point, Point][] {
    return points.slice(1).map((point, i) => [points[i], point])
}

function length(points: Point[]): number {
    return segments(points).reduce((sum, [p, q]) => sum + Math.abs(p.x - q.x) + Math.abs(p.y - q.y), 0)
}

function inside(p: Point, q: Point, cell: Cell): boolean {
    const x1 = Math.min(p.x, q.x)
    const x2 = Math.max(p.x, q.x)
    const y1 = Math.min(p.y, q.y)
    const y2 = Math.max(p.y, q.y)

    return x1 < cell.x + cell.w - 1 && x2 > cell.x + 1 && y1 < cell.y + cell.h - 1 && y2 > cell.y + 1
}

function overlap(p: Point, q: Point, r: Point, s: Point): boolean {
    if (horizontal(p, q) && horizontal(r, s) && p.y === r.y) {
        return Math.min(Math.max(p.x, q.x), Math.max(r.x, s.x)) - Math.max(Math.min(p.x, q.x), Math.min(r.x, s.x)) > 1
    }

    if (!horizontal(p, q) && !horizontal(r, s) && p.x === r.x) {
        return Math.min(Math.max(p.y, q.y), Math.max(r.y, s.y)) - Math.max(Math.min(p.y, q.y), Math.min(r.y, s.y)) > 1
    }

    return false
}

function cross(p: Point, q: Point, r: Point, s: Point): boolean {
    if (horizontal(p, q) === horizontal(r, s)) {
        return false
    }

    const [h1, h2, v1, v2] = horizontal(p, q) ? [p, q, r, s] : [r, s, p, q]

    return v1.x > Math.min(h1.x, h2.x) + 1 && v1.x < Math.max(h1.x, h2.x) - 1 && h1.y > Math.min(v1.y, v2.y) + 1 && h1.y < Math.max(v1.y, v2.y) - 1
}

export function gridLayout(
    positions: Map<string, [number, number]>,
    titles: Map<string, string>,
    widths: Map<string, number>,
    links: GridLink[],
): MapLayout {
    const cols = Math.max(...[...positions.values()].map(([col]) => col)) + 1
    const rows = Math.max(...[...positions.values()].map(([, row]) => row)) + 1

    const colWidth = Array.from({ length: cols }, () => 0)

    for (const [label, [col]] of positions) {
        colWidth[col] = Math.max(colWidth[col], widths.get(label) ?? 88)
    }

    const colLeft = colWidth.map((_, col) => PAD_X + colWidth.slice(0, col).reduce((sum, w) => sum + w + COL_GAP, 0))
    const rowTop = (row: number) => PAD_Y + row * (NODE_HEIGHT + ROW_GAP)

    const cells = new Map<string, Cell>()

    for (const [label, [col, row]] of positions) {
        const w = widths.get(label) ?? 88
        const x = colLeft[col] + (colWidth[col] - w) / 2
        const y = rowTop(row)

        cells.set(label, { label, title: titles.get(label) ?? label, x, y, w, h: NODE_HEIGHT, col, row, cx: x + w / 2, cy: y + NODE_HEIGHT / 2 })
    }

    const width = PAD_X * 2 + colWidth.reduce((sum, w) => sum + w, 0) + COL_GAP * (cols - 1)
    const height = PAD_Y * 2 + rows * NODE_HEIGHT + ROW_GAP * (rows - 1)

    const gapY = (row: number) => rowTop(row) + NODE_HEIGHT + ROW_GAP / 2
    const gapX = (col: number) => colLeft[col] + colWidth[col] + COL_GAP / 2

    function candidates(link: GridLink): Point[][] {
        const a = cells.get(link.a) as Cell
        const b = cells.get(link.b) as Cell

        const right = b.cx > a.cx
        const down = b.cy > a.cy
        const side = (cell: Cell, toRight: boolean) => (toRight ? cell.x + cell.w : cell.x)
        const edge = (cell: Cell, toBottom: boolean) => (toBottom ? cell.y + cell.h : cell.y)

        if (a.row === b.row) {
            const straight = [
                { x: side(a, right), y: a.cy },
                { x: side(b, !right), y: b.cy },
            ]

            const below = gapY(a.row)
            const above = rowTop(a.row) - ROW_GAP / 2

            return [
                straight,
                [{ x: a.cx, y: edge(a, true) }, { x: a.cx, y: below }, { x: b.cx, y: below }, { x: b.cx, y: edge(b, true) }],
                [{ x: a.cx, y: edge(a, false) }, { x: a.cx, y: above }, { x: b.cx, y: above }, { x: b.cx, y: edge(b, false) }],
            ]
        }

        if (a.col === b.col) {
            const straight = [
                { x: a.cx, y: edge(a, down) },
                { x: b.cx, y: edge(b, !down) },
            ]

            const after = gapX(a.col)
            const before = colLeft[a.col] - COL_GAP / 2

            return [
                straight,
                [{ x: side(a, true), y: a.cy }, { x: after, y: a.cy }, { x: after, y: b.cy }, { x: side(b, true), y: b.cy }],
                [{ x: side(a, false), y: a.cy }, { x: before, y: a.cy }, { x: before, y: b.cy }, { x: side(b, false), y: b.cy }],
            ]
        }

        const channel = down ? gapY(a.row) : rowTop(a.row) - ROW_GAP / 2

        return [
            [{ x: side(a, right), y: a.cy }, { x: b.cx, y: a.cy }, { x: b.cx, y: edge(b, !down) }],
            [{ x: a.cx, y: edge(a, down) }, { x: a.cx, y: b.cy }, { x: side(b, !right), y: b.cy }],
            [{ x: a.cx, y: edge(a, down) }, { x: a.cx, y: channel }, { x: b.cx, y: channel }, { x: b.cx, y: edge(b, !down) }],
        ]
    }

    const routes: Route[] = []

    const bus = (one: GridLink, two: GridLink) => one.edge === two.edge && (one.b === two.b || one.a === two.a)

    function cost(link: GridLink, points: Point[]): number {
        let total = (points.length - 2) * 10 + length(points) / 100

        for (const [p, q] of segments(points)) {
            for (const cell of cells.values()) {
                if (inside(p, q, cell)) {
                    total += 1000
                }
            }

            for (const route of routes) {
                for (const [r, s] of segments(route.points)) {
                    if (overlap(p, q, r, s)) {
                        total += bus(link, route.link) ? 0 : 500
                    } else if (cross(p, q, r, s)) {
                        total += 5
                    }
                }
            }
        }

        return total
    }

    const plain = links.filter((link) => link.a !== link.b)
    const aligned = (link: GridLink) => cells.get(link.a)?.row === cells.get(link.b)?.row || cells.get(link.a)?.col === cells.get(link.b)?.col

    for (const link of [...plain.filter(aligned), ...plain.filter((item) => !aligned(item))]) {
        const options = candidates(link)
        const best = options.map((points) => ({ points, cost: cost(link, points) })).sort((x, y) => x.cost - y.cost)[0]

        routes.push({ link, points: best.points })
    }

    const placed: MapEdge[] = []
    const labelled = new Set<string>()

    function label(link: GridLink, points: Point[], loop: boolean): Pick<MapEdge, 'lx' | 'ly' | 'lw' | 'lh'> {
        const lw = link.edge.length * LABEL_CHAR

        if (loop) {
            const cell = cells.get(link.a) as Cell

            return { lx: cell.x + cell.w * 0.75, ly: cell.y - LOOP - LABEL_HEIGHT / 2 - 3, lw, lh: LABEL_HEIGHT }
        }

        const [p, q] = segments(points).sort(([a, b], [c, d]) => Math.abs(c.x - d.x) + Math.abs(c.y - d.y) - (Math.abs(a.x - b.x) + Math.abs(a.y - b.y)))[0]

        return { lx: (p.x + q.x) / 2, ly: (p.y + q.y) / 2, lw, lh: LABEL_HEIGHT }
    }

    const ordered = [...routes].sort((x, y) => length(y.points) - length(x.points))

    for (const link of links) {
        const route = routes.find((item) => item.link === link)
        const loop = link.a === link.b

        let points: Point[]

        if (loop) {
            const cell = cells.get(link.a) as Cell
            const left = cell.x + cell.w * 0.62
            const right = cell.x + cell.w * 0.88

            points = [
                { x: left, y: cell.y },
                { x: left, y: cell.y - LOOP },
                { x: right, y: cell.y - LOOP },
                { x: right, y: cell.y },
            ]
        } else if (route) {
            points = route.points
        } else {
            continue
        }

        const group = `${link.edge}>${link.b}`
        const first = loop || ordered.find((item) => `${item.link.edge}>${item.link.b}` === group)?.link === link
        const shown = first && !labelled.has(group)

        labelled.add(group)

        const text = label(link, points, loop)

        placed.push({
            key: `${link.edge}:${link.a}>${link.b}`,
            edge: link.edge,
            from: link.a,
            to: link.b,
            both: link.both,
            d: rounded(points),
            ...text,
            lw: shown ? text.lw : 0,
            loop,
            points,
        })
    }

    return { width, height, nodes: [...cells.values()].map(({ label: name, title, x, y, w, h }) => ({ label: name, title, x, y, w, h })), edges: placed }
}
