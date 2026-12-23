<script setup lang="ts">
import { computed } from 'vue'
import type { Properties, ResultRow, Schema } from '../../api/types'
import { formatCell, isNumeric } from '../../model/format'
import { propTitle, vertexTitle } from '../../model/labels'
import { rowParts } from '../../model/path'

const props = defineProps<{ rows: ResultRow[]; schema: Schema }>()

interface Column {
    id: string
    group: string
    title: string
    read: (row: ResultRow) => unknown
}

const columns = computed<Column[]>(() => {
    const result: Column[] = []
    const seen = new Set<string>()

    const add = (column: Column) => {
        if (!seen.has(column.id)) {
            seen.add(column.id)
            result.push(column)
        }
    }

    if (props.rows.some((row) => row.path)) {
        add({ id: 'length', group: 'Путь', title: 'Связей', read: (row) => (row.path ? row.path.length - 1 : null) })
    }

    for (const row of props.rows) {
        for (const part of rowParts(row)) {
            const prefix = part.index >= 0 ? `Шаг ${part.index + 1} · ` : ''

            if (part.target) {
                const label = part.target.label
                const group = `${prefix}${vertexTitle(props.schema, label)}`

                for (const key of Object.keys(part.target.properties ?? {})) {
                    add({
                        id: `t${part.index}.${key}`,
                        group,
                        title: propTitle(props.schema, label, key),
                        read: (candidate) => find(candidate, part.index)?.target?.properties?.[key],
                    })
                }
            }

            if (part.edge) {
                const group = `${prefix}Связь`

                if (Array.isArray(part.edge.properties)) {
                    add({
                        id: `e${part.index}`,
                        group,
                        title: 'Рёбра',
                        read: (candidate) => find(candidate, part.index)?.edge?.properties,
                    })
                } else {
                    for (const key of Object.keys(part.edge.properties ?? {})) {
                        add({
                            id: `e${part.index}.${key}`,
                            group,
                            title: key,
                            read: (candidate) => (find(candidate, part.index)?.edge?.properties as Properties | undefined)?.[key],
                        })
                    }
                }
            }
        }
    }

    return result
})

function find(row: ResultRow, index: number) {
    return rowParts(row).find((part) => part.index === index)
}

const groups = computed(() => {
    const list: { name: string; span: number }[] = []

    for (const column of columns.value) {
        const last = list[list.length - 1]

        if (last && last.name === column.group) {
            last.span++
        } else {
            list.push({ name: column.group, span: 1 })
        }
    }

    return list
})
</script>

<template>
    <div class="wrap" tabindex="0" role="region" aria-label="Таблица результата">
        <table>
            <thead>
                <tr class="groups">
                    <th scope="col">№</th>
                    <th v-for="group in groups" :key="group.name" :colspan="group.span" scope="colgroup">{{ group.name }}</th>
                </tr>
                <tr>
                    <th scope="col"></th>
                    <th v-for="column in columns" :key="column.id" scope="col">{{ column.title }}</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="(row, index) in rows" :key="index">
                    <th scope="row" class="mono">{{ index + 1 }}</th>
                    <td v-for="column in columns" :key="column.id" :class="{ num: isNumeric(column.read(row)) }">{{ formatCell(column.read(row)) }}</td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<style scoped>
.wrap {
    flex: 1 1 auto;
    min-height: 0;
    overflow: auto;
    border: 1px solid var(--line);
    border-radius: var(--r-md);
}

table {
    width: 100%;
    border-collapse: separate;
    border-spacing: 0;
}

th,
td {
    height: 36px;
    padding: 0 var(--sp-12);
    border-bottom: 1px solid var(--line);
    text-align: left;
    white-space: nowrap;
}

thead th {
    position: sticky;
    background: var(--surface);
    font-weight: 500;
}

.groups th {
    top: 0;
    z-index: 1;
    height: 28px;
    color: var(--text-2);
    font-size: 12px;
    line-height: 16px;
}

thead tr:nth-child(2) th {
    top: 28px;
    z-index: 1;
    box-shadow: 0 1px var(--line-strong);
    border-bottom-color: transparent;
}

tbody th {
    color: var(--text-3);
    font-weight: 400;
    font-size: 12px;
    line-height: 16px;
}

tbody tr:last-child th,
tbody tr:last-child td {
    border-bottom: 0;
}

td {
    font-family: var(--font-mono);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
}

td.num {
    text-align: right;
}

tbody tr:hover {
    background: var(--hover);
}

@media (max-width: 959px) {
    .wrap {
        max-height: 70dvh;
    }
}
</style>
