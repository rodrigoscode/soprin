#pragma once

#include <QElapsedTimer>
#include <QKeySequence>
#include <QList>
#include <QObject>
#include <QString>
#include <QStringList>
#include <QTimer>

class QQuickWindow;

struct TourStep {
    enum Kind { Key, Type, End };
    int atMs = 0;
    Kind kind = End;
    QString arg;
};

struct Tour {
    QList<TourStep> steps;
    QString error;

    static Tour parse(const QString &script);
};

bool activateShortcut(QObject *root, const QKeySequence &key);

class TourPlayer : public QObject {
    Q_OBJECT

public:
    TourPlayer(QQuickWindow *window, Tour tour, QString framesDir, int fps, QObject *parent = nullptr);
    void start();

signals:
    void finished();

private:
    void run(const TourStep &step);
    void press(const QKeySequence &key);
    void type(const QString &text);
    void grab();
    void finish();

    QQuickWindow *m_window;
    Tour m_tour;
    QString m_dir;
    QTimer m_frames;
    QElapsedTimer m_clock;
    QStringList m_concat;
    qint64 m_lastMs = -1;
    QString m_lastFile;
    int m_count = 0;
};
