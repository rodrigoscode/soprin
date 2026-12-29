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

function personTone(base, index) {
    if (index <= 0)
        return base
    const hue = base.hslHue < 0 ? 0 : base.hslHue
    return Qt.hsla((hue + index * 0.38) % 1, Math.max(base.hslSaturation, 0.45), base.hslLightness, 1)
}
