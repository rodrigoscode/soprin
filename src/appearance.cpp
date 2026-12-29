#include "appearance.h"

#include "theme.h"

#include <QFontDatabase>

QString Appearance::display() {
    static const QString family = [] {
        const QStringList families = QFontDatabase::applicationFontFamilies(QFontDatabase::addApplicationFont(":/fonts/EBGaramond.ttf"));
        return families.isEmpty() ? QStringLiteral("serif") : families.first();
    }();
    return family;
}

Appearance::Appearance(Theme *theme, QSettings *settings, QObject *parent)
    : QObject(parent), m_theme(theme), m_settings(settings),
      m_mode(settings->value("appearance/mode", "system").toString()) {
    display();
    connect(theme, &Theme::changed, this, &Appearance::changed);
}

void Appearance::setMode(const QString &mode) {
    const QString next = mode == "light" || mode == "dark" ? mode : QStringLiteral("system");
    if (next == m_mode)
        return;
    m_mode = next;
    m_settings->setValue("appearance/mode", m_mode);
    emit changed();
}

bool Appearance::light() const { return followsSystem() ? m_theme->light() : m_mode == "light"; }

QColor Appearance::bg() const {
    if (followsSystem())
        return m_theme->background();
    return light() ? QColor("#f6f7fb") : QColor("#101219");
}

QColor Appearance::text() const {
    if (followsSystem())
        return m_theme->foreground();
    return light() ? QColor("#1c2030") : QColor("#e4e7f2");
}

QColor Appearance::accent() const {
    if (followsSystem())
        return m_theme->accent();
    return light() ? QColor("#4c5fd7") : QColor("#7f9cff");
}

QColor Appearance::onAccent() const {
    if (followsSystem())
        return m_theme->accentForeground();
    return light() ? QColor("white") : QColor("#0b0d14");
}

// WHY: the built-in light and dark palettes have no theme colors behind them,
// and a palette color from the Omarchy theme can be unreadable on them.
QColor Appearance::named(const QString &key, const QColor &fallback) const {
    if (!followsSystem())
        return fallback;
    const QColor c = m_theme->colors().value(key).value<QColor>();
    return c.isValid() ? c : fallback;
}

// WHY: QML passes a palette color as dependsOn so its binding re-runs when the theme changes.
QVariantMap Appearance::preview(const QString &mode, const QColor &) const {
    Appearance other(m_theme, m_settings);
    other.m_mode = mode;
    return {{"bg", other.bg()},           {"sidebar", other.sidebar()}, {"surface", other.surface()},
            {"border", other.border()},   {"accent", other.accent()},   {"others", other.others()},
            {"text", other.text()}};
}

int Appearance::radius() const { return m_theme->radius(); }

QColor Appearance::mix(const QColor &a, const QColor &b, double t) {
    return QColor::fromRgbF(float(a.redF() + (b.redF() - a.redF()) * t), float(a.greenF() + (b.greenF() - a.greenF()) * t),
                            float(a.blueF() + (b.blueF() - a.blueF()) * t));
}
