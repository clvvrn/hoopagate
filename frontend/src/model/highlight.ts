export interface Token {
    text: string
    kind: '' | 'kw' | 'param' | 'str' | 'num'
}

const patterns: Record<string, RegExp> = {
    code: /(\$p\d+)|('(?:[^']|'')*'|"(?:[^"\\]|\\.)*")|\b(MATCH|WHERE|WITH|RETURN|ORDER BY|LIMIT|AS|AND|OR|NOT|IN|DESC|ASC|SELECT|FROM|UNWIND|DISTINCT|NULL|TRUE|FALSE|CASE|WHEN|THEN|ELSE|END)\b|\b(\d+(?:\.\d+)?)\b/g,
    json: /("(?:[^"\\]|\\.)*")|\b(true|false|null)\b|(-?\b\d+(?:\.\d+)?\b)/g,
}

export function highlight(text: string, language: 'code' | 'json' | 'plain'): Token[] {
    if (language === 'plain') {
        return [{ text, kind: '' }]
    }

    const pattern = new RegExp(patterns[language].source, 'g')
    const tokens: Token[] = []

    let last = 0

    for (const match of text.matchAll(pattern)) {
        const index = match.index ?? 0

        if (index > last) {
            tokens.push({ text: text.slice(last, index), kind: '' })
        }

        let kind: Token['kind']

        if (language === 'code') {
            kind = match[1] ? 'param' : match[2] ? 'str' : match[3] ? 'kw' : 'num'
        } else {
            kind = match[1] ? 'str' : match[2] ? 'kw' : 'num'
        }

        tokens.push({ text: match[0], kind })
        last = index + match[0].length
    }

    if (last < text.length) {
        tokens.push({ text: text.slice(last), kind: '' })
    }

    return tokens
}
