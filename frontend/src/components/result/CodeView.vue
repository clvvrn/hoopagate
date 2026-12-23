<script setup lang="ts">
import { computed } from 'vue'
import { highlight } from '../../model/highlight'

const props = withDefaults(defineProps<{ text: string; language?: 'code' | 'json' | 'plain' }>(), { language: 'code' })

const tokens = computed(() => highlight(props.text, props.language))
</script>

<template>
    <pre tabindex="0"><code><span v-for="(token, index) in tokens" :key="index" :class="token.kind">{{ token.text }}</span></code></pre>
</template>

<style scoped>
pre {
    margin: 0;
    padding: var(--sp-12);
    overflow: auto;
    border-radius: var(--r-sm);
    background: var(--fill);
    font-family: var(--font-mono);
    font-size: 12px;
    line-height: 20px;
    tab-size: 4;
}

.kw {
    color: var(--code-kw);
}

.param {
    color: var(--code-param);
}

.str {
    color: var(--code-str);
}

.num {
    color: var(--code-num);
}
</style>
