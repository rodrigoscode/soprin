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
    Q_PROPERTY(TranscriptModel *liveTranscript READ liveModel CONSTANT)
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
    Q_PROPERTY(QVariantMap agentModels READ agentModels NOTIFY agentModelsChanged)
    Q_PROPERTY(bool agentsLoading READ agentsLoading NOTIFY agentsChanged)
    Q_PROPERTY(QString waitingFor READ waitingFor NOTIFY agentsChanged)
    Q_PROPERTY(QString meetingAgent READ meetingAgent NOTIFY recordingChanged)
    Q_PROPERTY(QString meetingMode READ meetingMode NOTIFY recordingChanged)
    Q_PROPERTY(AssistantModel *assistant READ assistant CONSTANT)
    Q_PROPERTY(QString summary READ summary NOTIFY summaryChanged)
    Q_PROPERTY(QString previous READ previous NOTIFY recordingChanged)
    Q_PROPERTY(bool pendingMe READ pendingMe NOTIFY pendingChanged)
    Q_PROPERTY(bool pendingOthers READ pendingOthers NOTIFY pendingChanged)
    Q_PROPERTY(bool mini READ mini WRITE setMini NOTIFY miniChanged)
    Q_PROPERTY(QString historyNotes READ historyNotes NOTIFY historyChanged)
    Q_PROPERTY(QString historyContext READ historyContext NOTIFY historyChanged)
    Q_PROPERTY(bool historyRefined READ historyRefined NOTIFY historyChanged)
    Q_PROPERTY(QString notesDir READ notesDir NOTIFY notesChanged)
    Q_PROPERTY(QString notesTitle READ notesTitle NOTIFY notesChanged)
    Q_PROPERTY(QString notesState READ notesState NOTIFY notesChanged)
    Q_PROPERTY(QVariantList templates READ templates NOTIFY templatesChanged)
    Q_PROPERTY(QString notesTemplate READ notesTemplate WRITE setNotesTemplate NOTIFY settingsChanged)
    Q_PROPERTY(bool autoNotes READ autoNotes WRITE setAutoNotes NOTIFY settingsChanged)
    Q_PROPERTY(QString recallQuestion READ recallQuestion NOTIFY recallChanged)
    Q_PROPERTY(QString recallAnswer READ recallAnswer NOTIFY recallChanged)
    Q_PROPERTY(bool recalling READ recalling NOTIFY recallChanged)
    Q_PROPERTY(QVariantMap voices READ voices NOTIFY voicesChanged)
    Q_PROPERTY(bool voicesBusy READ voicesBusy NOTIFY voicesChanged)
    Q_PROPERTY(bool separateVoices READ separateVoices WRITE setSeparateVoices NOTIFY settingsChanged)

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
    QVariantMap agentModels() const;
    QString modelFor(const QString &name) const;
    bool agentsLoading() const { return m_agentsLoading; }
    QString waitingFor() const { return m_waitingFor; }
    QString meetingAgent() const { return m_meetingAgent; }
    QString meetingMode() const { return m_meetingMode; }
    AssistantModel *assistant() { return &m_assistant; }
    QString summary() const { return m_summary; }
    QString previous() const { return m_previous; }
    bool pendingMe() const { return pending(m_heardMe); }
    bool pendingOthers() const { return pending(m_heardOthers); }
    bool mini() const { return m_mini; }
    void setMini(bool on);
    QString historyNotes() const { return m_historyNotes; }
    QString historyContext() const { return m_historyContext; }
    bool historyRefined() const { return m_historyRefined; }
    QString notesDir() const { return m_notesDir; }
    QString notesTitle() const { return m_notesTitle; }
    QString notesState() const { return m_notesState; }
    QVariantList templates() const { return m_templates; }
    QString notesTemplate() const;
    void setNotesTemplate(const QString &name);
    bool autoNotes() const;
    void setAutoNotes(bool on);
    QString recallQuestion() const { return m_recallQuestion; }
    QString recallAnswer() const { return m_recallAnswer; }
    bool recalling() const { return m_recalling; }
    QVariantMap voices() const { return m_voices; }
    bool voicesBusy() const { return m_voicesBusy; }
    bool separateVoices() const;
    void setSeparateVoices(bool on);

    static double levelFromRms(double rms);

    Q_INVOKABLE void start(const QString &title, const QString &context = {});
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
    Q_INVOKABLE void setAgentModel(const QString &name, const QString &model);
    Q_INVOKABLE void answer(int questionId);
    Q_INVOKABLE void ask(const QString &text);
    Q_INVOKABLE void copyText(const QString &text) const;
    Q_INVOKABLE void toggleMini() { setMini(!m_mini); }
    Q_INVOKABLE void writeNotes(const QString &dir, const QString &templateName);
    Q_INVOKABLE void recall(const QString &question);
    Q_INVOKABLE void clearRecall();
    Q_INVOKABLE void refreshTemplates();
    Q_INVOKABLE int liveRowOfQuestion(int questionId) const;
    Q_INVOKABLE void rename(const QString &dir, const QString &person, const QString &name);
    Q_INVOKABLE void refreshVoices();
    Q_INVOKABLE void downloadVoices();
    Q_INVOKABLE void forgetVoices();
    Q_INVOKABLE static QString html(const QString &text) { return AssistantModel::html(text); }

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
    void agentModelsChanged();
    void utteranceAdded();
    void summaryChanged();
    void pendingChanged();
    void miniChanged();
    void notesChanged();
    void templatesChanged();
    void recallChanged();
    void voicesChanged();

private:
    void onEvent(const QJsonObject &event);
    void setRecording(bool on, const QString &title, const QString &dir, const QDateTime &since);
    void setMeetingAgent(const QString &agent, const QString &mode);
    void inTerminal(const QString &name, const QStringList &args);
    void setError(const QString &message);
    void syncStatus();
    bool failed(const QJsonObject &response);
    void onNotesEvent(const QString &type, const QJsonObject &event);
    void heard(QDateTime &when, bool loud);
    void named(const QString &dir, const QString &person, const QString &name);
    void voicesRequest(const QString &action);
    static bool pending(const QDateTime &heard);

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
    QString m_historyNotes;
    QString m_historyContext;
    bool m_historyRefined = false;
    QString m_summary;
    QString m_previous;
    QDateTime m_heardMe;
    QDateTime m_heardOthers;
    bool m_pendingMe = false;
    bool m_pendingOthers = false;
    bool m_mini = false;
    QString m_notesDir;
    QString m_notesTitle;
    QString m_notesState;
    QVariantList m_templates;
    QString m_recallQuestion;
    QString m_recallAnswer;
    bool m_recalling = false;
    QVariantMap m_voices;
    bool m_voicesBusy = false;
};
