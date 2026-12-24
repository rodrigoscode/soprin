#include "tour.h"

#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QKeyEvent>
#include <QQuickWindow>

namespace {
constexpr int typingMs = 70;
}

Tour Tour::parse(const QString &script) {
    Tour tour;
    const QStringList lines = script.split('\n');
    for (int i = 0; i < lines.size(); ++i) {
        const QString line = lines[i].trimmed();
        if (line.isEmpty() || line.startsWith('#'))
            continue;
        const QString at = line.section(' ', 0, 0), verb = line.section(' ', 1, 1), arg = line.section(' ', 2).trimmed();
        bool ok = false;
        TourStep step;
        step.atMs = at.toInt(&ok);
        step.arg = arg;
        if (verb == "key")
            step.kind = TourStep::Key;
        else if (verb == "type")
            step.kind = TourStep::Type;
        else if (verb == "end")
            step.kind = TourStep::End;
        else
            ok = false;
        if (!ok || step.atMs < 0 || (step.kind != TourStep::End && arg.isEmpty())) {
            tour.error = QStringLiteral("line %1: expected \"<ms> key <keys>\", \"<ms> type <text>\" or \"<ms> end\"").arg(i + 1);
            return tour;
        }
        if (!tour.steps.isEmpty() && step.atMs < tour.steps.last().atMs + int(tour.steps.last().kind == TourStep::Type ? tour.steps.last().arg.size() * typingMs : 0)) {
            tour.error = QStringLiteral("line %1: steps must be in time order").arg(i + 1);
            return tour;
        }
        tour.steps.append(step);
        if (step.kind == TourStep::End)
            return tour;
    }
    tour.error = QStringLiteral("the tour needs an \"<ms> end\" step");
    return tour;
}

bool activateShortcut(QObject *root, const QKeySequence &key) {
    for (QObject *shortcut : root->findChildren<QObject *>()) {
        if (qstrcmp(shortcut->metaObject()->className(), "QQuickShortcut") == 0 && shortcut->property("enabled").toBool()
            && QKeySequence(shortcut->property("sequence").toString()) == key) {
            QMetaObject::invokeMethod(shortcut, "activated");
            return true;
        }
    }
    return false;
}

TourPlayer::TourPlayer(QQuickWindow *window, Tour tour, QString framesDir, int fps, QObject *parent)
    : QObject(parent), m_window(window), m_tour(std::move(tour)), m_dir(std::move(framesDir)) {
    m_frames.setInterval(1000 / qMax(1, fps));
    connect(&m_frames, &QTimer::timeout, this, &TourPlayer::grab);
}

void TourPlayer::start() {
    QDir().mkpath(m_dir);
    m_clock.start();
    for (const TourStep &step : m_tour.steps) {
        if (step.kind == TourStep::Type) {
            for (int i = 0; i < step.arg.size(); ++i)
                QTimer::singleShot(step.atMs + i * typingMs, this, [this, c = QString(step.arg[i])] { type(c); });
            continue;
        }
        QTimer::singleShot(step.atMs, this, [this, step] { run(step); });
    }
    grab();
    m_frames.start();
}

void TourPlayer::run(const TourStep &step) {
    switch (step.kind) {
    case TourStep::Key:
        press(QKeySequence(step.arg));
        break;
    case TourStep::Type:
        break;
    case TourStep::End:
        finish();
        break;
    }
}

void TourPlayer::press(const QKeySequence &key) {
    if (key.isEmpty() || activateShortcut(m_window, key))
        return;
    const QKeyCombination combo = key[0];
    QKeyEvent down(QEvent::KeyPress, combo.key(), combo.keyboardModifiers());
    QKeyEvent up(QEvent::KeyRelease, combo.key(), combo.keyboardModifiers());
    QCoreApplication::sendEvent(m_window, &down);
    QCoreApplication::sendEvent(m_window, &up);
}

void TourPlayer::type(const QString &text) {
    QKeyEvent down(QEvent::KeyPress, Qt::Key_unknown, Qt::NoModifier, text);
    QKeyEvent up(QEvent::KeyRelease, Qt::Key_unknown, Qt::NoModifier, text);
    QCoreApplication::sendEvent(m_window, &down);
    QCoreApplication::sendEvent(m_window, &up);
}

void TourPlayer::grab() {
    const qint64 now = m_clock.elapsed();
    if (!m_lastFile.isEmpty())
        m_concat << QStringLiteral("file '%1'\nduration %2").arg(m_lastFile).arg((now - m_lastMs) / 1000.0, 0, 'f', 3);
    m_lastFile = QStringLiteral("frame%1.png").arg(++m_count, 5, 10, QChar('0'));
    m_lastMs = now;
    m_window->grabWindow().save(m_dir + "/" + m_lastFile, "PNG", 95);
}

void TourPlayer::finish() {
    m_frames.stop();
    grab();
    m_concat << QStringLiteral("file '%1'").arg(m_lastFile);
    QFile list(m_dir + "/frames.txt");
    if (list.open(QIODevice::WriteOnly | QIODevice::Truncate))
        list.write(("ffconcat version 1.0\n" + m_concat.join('\n') + "\n").toUtf8());
    emit finished();
}
