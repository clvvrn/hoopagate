import type { Example, GraphInfo, QueryJson, QueryResponse, Schema, Translation } from './types'

export class ApiError extends Error {
    status: number
    detail: string

    constructor(status: number, detail: string) {
        super(detail)
        this.status = status
        this.detail = detail
    }
}

export const isAbort = (error: unknown) => error instanceof DOMException && error.name === 'AbortError'

export const asApiError = (error: unknown) => (error instanceof ApiError ? error : new ApiError(0, error instanceof Error ? error.message : 'Неизвестная ошибка'))

async function request<T>(path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
    let response: Response

    try {
        response = await fetch(path, {
            method: body === undefined ? 'GET' : 'POST',
            headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
            body: body === undefined ? undefined : JSON.stringify(body),
            signal,
        })
    } catch (error) {
        if (isAbort(error)) {
            throw error
        }

        throw new ApiError(0, 'Сервис не отвечает')
    }

    const text = await response.text()
    let data: unknown

    try {
        data = JSON.parse(text)
    } catch {
        if (response.ok) throw new ApiError(response.status, 'Сервис вернул некорректный JSON')
        data = null
    }

    if (!response.ok) {
        const detail = (data as { detail?: unknown } | null)?.detail

        throw new ApiError(response.status, typeof detail === 'string' ? detail : `Ответ ${response.status}`)
    }

    return data as T
}

const graphPath = (graph: string) => `/graphs/${encodeURIComponent(graph)}`

export const api = {
    graphs: () => request<GraphInfo[]>('/graphs'),
    schema: (graph: string) => request<Schema>(`${graphPath(graph)}/schema`),
    examples: (graph: string) => request<Example[]>(`${graphPath(graph)}/examples`),
    translate: (graph: string, query: QueryJson, signal?: AbortSignal) =>
        request<Translation>(`${graphPath(graph)}/translate`, query, signal),
    query: (graph: string, query: QueryJson, signal?: AbortSignal) =>
        request<QueryResponse>(`${graphPath(graph)}/query`, query, signal),
}
