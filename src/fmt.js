.pragma library

function pad(n) {
    return (n < 10 ? "0" : "") + n
}

function clock(seconds) {
    const s = Math.max(0, Math.floor(seconds))
    const h = Math.floor(s / 3600)
    const m = Math.floor(s % 3600 / 60)
    return (h > 0 ? h + ":" + pad(m) : pad(m)) + ":" + pad(s % 60)
}
