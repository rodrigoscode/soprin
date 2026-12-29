#pragma once

#include <QDateTime>
#include <QHash>
#include <QJsonArray>
#include <QTimer>

#include "core.h"

struct DemoScript;

class DemoCore : public Core {
    Q_OBJECT

public:
    explicit DemoCore(bool recording, const QString &language = "pt-BR", QObject *parent = nullptr);

    void request(const QJsonObject &request, Reply reply) override;
    void subscribe() override;
    void runInTerminal(const QStringList &soprinArgs, Done done) override;

private:
    QJsonObject event(const QString &type, double t) const;
    QString label(const char *speaker) const;
    QJsonObject utterance(int index, double start, double end) const;
    QString answerFor(const QString &question) const;
    void beginMeeting(const QString &title);
    void step();
    void stopMeeting();
    void think(int id, const QString &question, int delayMs);
    void reply(int id, const QString &question);
    QJsonArray agents() const;

    const DemoScript &m_script;
    bool m_autoStart;
    bool m_recording = false;
    QString m_title;
    QDateTime m_start;
    int m_next = 0;
    double m_t = 0;
    QTimer m_lines;
    QTimer m_levels;
    QTimer m_typing;
    int m_typed = 0;
    QJsonArray m_events;
    QString m_agent;
    bool m_auto = true;
    QHash<QString, int> m_agentState;
    QList<QPair<int, QString>> m_questions;
    QStringList m_known{QStringLiteral("Marina")};
};
