import { ref } from 'vue'

const message = ref('')

let timer: ReturnType<typeof setTimeout> | undefined

function toast(text: string) {
    message.value = text
    clearTimeout(timer)
    timer = setTimeout(() => (message.value = ''), 1800)
}

async function copy(text: string, label: string) {
    try {
        await navigator.clipboard.writeText(text)
        toast(`${label} скопирован`)
    } catch {
        toast('Не удалось скопировать')
    }
}

export function useToast() {
    return { message, toast, copy }
}
