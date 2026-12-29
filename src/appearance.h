#pragma once

#include <QColor>
#include <QObject>
#include <QSettings>
#include <QVariantMap>

class Theme;

class Appearance : public QObject {
    Q_OBJECT
    Q_PROPERTY(QString mode READ mode WRITE setMode NOTIFY changed)
    Q_PROPERTY(bool light READ light NOTIFY changed)
    Q_PROPERTY(QColor bg READ bg NOTIFY changed)
    Q_PROPERTY(QColor sidebar READ sidebar NOTIFY changed)
    Q_PROPERTY(QColor surface READ surface NOTIFY changed)
    Q_PROPERTY(QColor raised READ raised NOTIFY changed)
    Q_PROPERTY(QColor border READ border NOTIFY changed)
    Q_PROPERTY(QColor text READ text NOTIFY changed)
    Q_PROPERTY(QColor muted READ muted NOTIFY changed)
    Q_PROPERTY(QColor faint READ faint NOTIFY changed)
    Q_PROPERTY(QColor accent READ accent NOTIFY changed)
    Q_PROPERTY(QColor onAccent READ onAccent NOTIFY changed)
    Q_PROPERTY(QColor me READ me NOTIFY changed)
    Q_PROPERTY(QColor others READ others NOTIFY changed)
    Q_PROPERTY(QColor warn READ warn NOTIFY changed)
    Q_PROPERTY(QColor danger READ danger NOTIFY changed)
    Q_PROPERTY(QColor success READ success NOTIFY changed)
    Q_PROPERTY(int radius READ radius NOTIFY changed)
    Q_PROPERTY(QString display READ display CONSTANT)

public:
    Appearance(Theme *theme, QSettings *settings, QObject *parent = nullptr);

    QString mode() const { return m_mode; }
    void setMode(const QString &mode);
    bool light() const;
    QColor bg() const;
    QColor sidebar() const { return mix(bg(), text(), light() ? 0.035 : 0.025); }
    QColor surface() const { return mix(bg(), text(), light() ? 0.045 : 0.05); }
    QColor raised() const { return mix(bg(), text(), light() ? 0.08 : 0.09); }
    QColor border() const { return mix(bg(), text(), light() ? 0.12 : 0.13); }
    QColor text() const;
    QColor muted() const { return mix(bg(), text(), 0.62); }
    QColor faint() const { return mix(bg(), text(), 0.38); }
    QColor accent() const;
    QColor onAccent() const;
    QColor me() const { return accent(); }
    QColor others() const { return named("magenta", light() ? "#9854f1" : "#bb9af7"); }
    QColor warn() const { return named("yellow", light() ? "#b26a00" : "#e0af68"); }
    QColor danger() const { return named("red", light() ? "#d20f39" : "#f7768e"); }
    QColor success() const { return named("green", light() ? "#2f8a3e" : "#9ece6a"); }
    int radius() const;
    static QString display();

    Q_INVOKABLE QVariantMap preview(const QString &mode, const QColor &dependsOn = {}) const;

    static QColor mix(const QColor &a, const QColor &b, double t);

signals:
    void changed();

private:
    bool followsSystem() const { return m_mode != "light" && m_mode != "dark"; }
    QColor named(const QString &key, const QColor &fallback) const;

    Theme *m_theme;
    QSettings *m_settings;
    QString m_mode;
};
