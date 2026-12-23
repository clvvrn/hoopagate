export interface FieldError {
    key: string
    message: string
}

const knownPrefix = /^(?:query|from|steps\[\d+\]|order_by(?:\[\d+\])?|return|limit)(?:\.[^:\s]*)?$/

export const FROM = 'from'
export const FROM_WHERE = 'from.where'

export function stepKey(step: number, part: 'follow' | 'follow.where' | 'target' | 'target.where'): string {
    return `steps.${step}.${part}`
}

export function orderKey(index: number | null): string {
    return index === null ? 'order' : `order.${index}`
}

export function locate(detail: string): FieldError | null {
    const cut = detail.indexOf(': ')
    if (cut < 0) {
        return null
    }

    const prefix = detail.slice(0, cut)
    const rest = detail.slice(cut + 2)

    if (!knownPrefix.test(prefix)) {
        return null
    }

    const [head, ...tail] = prefix.split('.')
    const section = tail[0]

    if (head === 'from') {
        if (section === 'where') {
            return { key: FROM_WHERE, message: tail.length > 1 ? detail : rest }
        }

        return { key: FROM, message: rest }
    }

    if (head === 'query' || head.startsWith('steps[')) {
        const step = head === 'query' ? 0 : Number(/\d+/.exec(head)?.[0])

        if (section === 'follow' || section === 'target') {
            const where = tail[1] === 'where'
            const extra = tail.length > (where ? 2 : 1)

            return { key: stepKey(step, where ? `${section}.where` : section), message: extra ? detail : rest }
        }

        return null
    }

    if (head.startsWith('order_by')) {
        const index = /\[(\d+)\]/.exec(head)?.[1]

        return { key: orderKey(index === undefined ? null : Number(index)), message: rest }
    }

    if (head === 'return' || head === 'limit') {
        return { key: head, message: rest }
    }

    return null
}
