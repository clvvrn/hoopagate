export function formatValue(value: unknown): string {
    if (value === null || value === undefined) {
        return '—'
    }

    if (typeof value === 'boolean') {
        return value ? 'да' : 'нет'
    }

    if (typeof value === 'object') {
        return JSON.stringify(value)
    }

    return String(value)
}

export function formatCell(value: unknown): string {
    if (Array.isArray(value)) {
        return value.map((item) => (typeof item === 'object' && item ? Object.values(item).map(formatValue).join(' / ') : formatValue(item))).join(', ')
    }

    return formatValue(value)
}

export function isNumeric(value: unknown): boolean {
    return typeof value === 'number'
}

export const runHint = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘↵' : 'Ctrl ↵'
