const DURATION = 180
const EASING = 'cubic-bezier(0.2, 0.7, 0.3, 1)'

const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches

function shut(el: HTMLElement) {
    const parent = el.parentElement
    const gap = parent && parent.children.length > 1 ? parseFloat(getComputedStyle(parent).rowGap) || 0 : 0

    return {
        height: '0px',
        opacity: 0,
        paddingTop: '0px',
        paddingBottom: '0px',
        borderTopWidth: '0px',
        borderBottomWidth: '0px',
        marginBottom: `${-gap}px`,
        overflow: 'hidden',
    }
}

function play(el: HTMLElement, frames: Keyframe[], done: () => void, fill: FillMode = 'none') {
    if (reduced()) {
        done()
        return
    }

    const animation = el.animate(frames, { duration: DURATION, easing: EASING, fill })

    animation.onfinish = done
    animation.oncancel = done
}

export const collapse = {
    css: false,

    onEnter(el: Element, done: () => void) {
        const node = el as HTMLElement
        const full = { height: `${node.offsetHeight}px`, overflow: 'hidden' }

        play(node, [shut(node), full], done)
    },

    onLeave(el: Element, done: () => void) {
        const node = el as HTMLElement
        const full = { height: `${node.offsetHeight}px`, overflow: 'hidden' }

        play(node, [full, shut(node)], done, 'forwards')
    },
}

export const fade = {
    css: false,

    onEnter(el: Element, done: () => void) {
        play(el as HTMLElement, [{ opacity: 0 }, { opacity: 1 }], done)
    },

    onLeave(_: Element, done: () => void) {
        done()
    },
}
