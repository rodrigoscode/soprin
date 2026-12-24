#pragma once

#include <QDateTime>
#include <QJsonObject>
#include <QObject>
#include <QSettings>
#include <QTimer>

#include "assistantmodel.h"
#include "core.h"
#include "meetingsmodel.h"
#include "textfilter.h"
#include "transcriptmodel.h"

class Backend : public QObject {
    Q_OBJECT
    Q_PROPERTY(bool connected READ connected NOTIFY connectedChanged)
    Q_PROPERTY(bool recording READ recording NOTIFY recordingChanged)
    Q_PROPERTY(bool starting READ starting NOTIFY startingChanged)
    Q_PROPERTY(QString title READ title NOTIFY recordingChanged)
    Q_PROPERTY(QString dir READ dir NOTIFY recordingChanged)
    Q_PROPERTY(int elapsed READ elapsed NOTIFY elapsedChanged)
    Q_PROPERTY(double meLevel READ meLevel NOTIFY levelsChanged)
    Q_PROPERTY(double othersLevel READ othersLevel NOTIFY levelsChanged)
    Q_PROPERTY(int questions READ questions NOTIFY questionsChanged)
    Q_PROPERTY(QString error READ error NOTIFY errorChanged)
    Q_PROPERTY(TextFilter *transcript READ transcript CONSTANT)
    Q_PROPERTY(TextFilter *meetings READ meetings CONSTANT)
    Q_PROPERTY(TranscriptModel *history READ history CONSTANT)
    Q_PROPERTY(QString historyDir READ historyDir NOTIFY historyChanged)
    Q_PROPERTY(QString historyTitle READ historyTitle NOTIFY historyChanged)
    Q_PROPERTY(QDateTime historyStart READ historyStart NOTIFY historyChanged)
    Q_PROPERTY(double historyDuration READ historyDuration NOTIFY historyChanged)
    Q_PROPERTY(int pauseMs READ pauseMs WRITE setPauseMs NOTIFY settingsChanged)
    Q_PROPERTY(int maxChunkMs READ maxChunkMs WRITE setMaxChunkMs NOTIFY settingsChanged)
    Q_PROPERTY(bool systemAudio READ systemAudio WRITE setSystemAudio NOTIFY settingsChanged)
    Q_PROPERTY(QString agent READ agent WRITE setAgent NOTIFY agentChanged)
    Q_PROPERTY(QString mode READ mode WRITE setMode NOTIFY settingsChanged)
    Q_PROPERTY(bool autoAnswer READ autoAnswer WRITE setAutoAnswer NOTIFY settingsChanged)
    Q_PROPERTY(QString profile READ profile WRITE setProfile NOTIFY settingsChanged)
    Q_PROPERTY(QVariantList agents READ agents NOTIFY agentsChanged)
    Q_PROPERTY(bool agentsLoading READ agentsLoading NOTIFY agentsChanged)
    Q_PROPERTY(QString waitingFor READ waitingFor NOTIFY agentsChanged)
    Q_PROPERTY(QString meetingAgent READ meetingAgent NOTIFY recordingChanged)
    Q_PROPERTY(QString meetingMode READ meetingMode NOTIFY recordingChanged)
    Q_PROPERTY(AssistantModel *assistant READ assistant CONSTANT)

public:
    Backend(Core *core, QSettings *settings, QObject *parent = nullptr);

    bool connected() const { return m_connected; }
    bool recording() const { return m_recording; }
    bool starting() const { return m_starting; }
    QString title() const { return m_title; }
    QString dir() const { return m_dir; }
    int elapsed() const;
    double meLevel() const { return m_meLevel; }
    double othersLevel() const { return m_othersLevel; }
    int questions() const { return m_questions; }
    QString error() const { return m_error; }
    TextFilter *transcript() { return &m_transcriptFilter; }
    TextFilter *meetings() { return &m_meetingsFilter; }
    TranscriptModel *history() { return &m_history; }
    QString historyDir() const { return m_historyDir; }
    QString historyTitle() const { return m_historyTitle; }
    QDateTime historyStart() const { return m_historyStart; }
    double historyDuration() const { return m_historyDuration; }
    int pauseMs() const;
    void setPauseMs(int ms);
    int maxChunkMs() const;
    void setMaxChunkMs(int ms);
    bool systemAudio() const;
    void setSystemAudio(bool on);
    TranscriptModel *liveModel() { return &m_live; }
    QString agent() const;
    void setAgent(const QString &name);
    QString mode() const;
    void setMode(const QString &mode);
    bool autoAnswer() const;
    void setAutoAnswer(bool on);
    QString profile() const;
    void setProfile(const QString &paths);
    QVariantList agents() const { return m_agents; }
    bool agentsLoading() const { return m_agentsLoading; }
    QString waitingFor() const { return m_waitingFor; }
    QString meetingAgent() const { return m_meetingAgent; }
    QString meetingMode() const { return m_meetingMode; }
    AssistantModel *assistant() { return &m_assistant; }

    static double levelFromRms(double rms);

    Q_INVOKABLE void start(const QString &title);
    Q_INVOKABLE void stop();
    Q_INVOKABLE void refreshMeetings();
    Q_INVOKABLE void openMeeting(const QString &dir);
    Q_INVOKABLE void openLatest();
    Q_INVOKABLE void copyLive() const;
    Q_INVOKABLE void copyHistory() const;
    Q_INVOKABLE void openFolder(const QString &dir) const;
    Q_INVOKABLE void dismissError();
    Q_INVOKABLE void refreshAgents();
    Q_INVOKABLE void loginAgent(const QString &name);
    Q_INVOKABLE void logoutAgent(const QString &name);
    Q_INVOKABLE void installAgent(const QString &name);
    Q_INVOKABLE QString agentLabel(const QString &name) const;
    Q_INVOKABLE void answer(int questionId);
    Q_INVOKABLE void ask(const QString &text);
    Q_INVOKABLE void copyText(const QString &text) const;

signals:
    void connectedChanged();
    void recordingChanged();
    void startingChanged();
    void elapsedChanged();
    void levelsChanged();
    void questionsChanged();
    void errorChanged();
    void historyChanged();
    void settingsChanged();
    void agentChanged();
    void agentsChanged();
    void utteranceAdded();

private:
    void onEvent(const QJsonObject &event);
    void setRecording(bool on, const QString &title, const QString &dir, const QDateTime &since);
    void setMeetingAgent(const QString &agent, const QString &mode);
    void inTerminal(const QString &name, const QStringList &args);
    void setError(const QString &message);
    void syncStatus();
    bool failed(const QJsonObject &response);

    Core *m_core;
    QSettings *m_settings;
    TranscriptModel m_live;
    TextFilter m_transcriptFilter;
    MeetingsModel m_meetingsModel;
    TextFilter m_meetingsFilter;
    TranscriptModel m_history;
    AssistantModel m_assistant;
    QVariantList m_agents;
    bool m_agentsLoading = false;
    QString m_autoAgent;
    QString m_waitingFor;
    QString m_meetingAgent;
    QString m_meetingMode;
    bool m_connected = false;
    bool m_recording = false;
    bool m_starting = false;
    quint64 m_lifecycle = 0;
    QString m_title;
    QString m_dir;
    QDateTime m_since;
    QTimer m_tick;
    QTimer m_decay;
    double m_meLevel = 0;
    double m_othersLevel = 0;
    int m_questions = 0;
    QString m_error;
    QString m_historyDir;
    QString m_historyTitle;
    QDateTime m_historyStart;
    double m_historyDuration = 0;
};
