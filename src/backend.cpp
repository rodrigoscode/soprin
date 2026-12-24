#include "backend.h"

#include <QClipboard>
#include <QDesktopServices>
#include <QGuiApplication>
#include <QJsonArray>
#include <QStringList>
#include <QUrl>
#include <cmath>

Backend::Backend(Core *core, QSettings *settings, QObject *parent)
    : QObject(parent), m_core(core), m_settings(settings), m_transcriptFilter(&m_live, "text"),
      m_meetingsFilter(&m_meetingsModel, "title") {
    connect(core, &Core::event, this, &Backend::onEvent);
    connect(&m_live, &TranscriptModel::countChanged, this, &Backend::utteranceAdded);
    m_tick.setInterval(1000);
    connect(&m_tick, &QTimer::timeout, this, &Backend::elapsedChanged);
    // WHY: levels arrive only while there is sound; without a decay the meters
    // would freeze at the last loud frame when a speaker goes quiet.
    m_decay.setInterval(50);
    connect(&m_decay, &QTimer::timeout, this, [this] {
        m_meLevel *= 0.82;
        m_othersLevel *= 0.82;
        if (m_meLevel < 0.01 && m_othersLevel < 0.01) {
            m_meLevel = m_othersLevel = 0;
            m_decay.stop();
        }
        emit levelsChanged();
    });
    core->subscribe();
    syncStatus();
    refreshMeetings();
    refreshAgents();
}

int Backend::elapsed() const { return m_recording && m_since.isValid() ? int(m_since.secsTo(QDateTime::currentDateTimeUtc())) : 0; }

int Backend::pauseMs() const { return m_settings->value("record/pauseMs", 500).toInt(); }
void Backend::setPauseMs(int ms) {
    if (ms == pauseMs())
        return;
    m_settings->setValue("record/pauseMs", ms);
    emit settingsChanged();
}
int Backend::maxChunkMs() const { return m_settings->value("record/maxChunkMs", 10000).toInt(); }
void Backend::setMaxChunkMs(int ms) {
    if (ms == maxChunkMs())
        return;
    m_settings->setValue("record/maxChunkMs", ms);
    emit settingsChanged();
}
bool Backend::systemAudio() const { return m_settings->value("record/systemAudio", true).toBool(); }
void Backend::setSystemAudio(bool on) {
    if (on == systemAudio())
        return;
    m_settings->setValue("record/systemAudio", on);
    emit settingsChanged();
}

QString Backend::agent() const {
    // WHY: until the user picks one, the first agent that is signed in is the
    // assistant, so the feature works without a visit to the settings.
    return m_settings->value("assist/agent", m_autoAgent.isEmpty() ? QStringLiteral("nenhum") : m_autoAgent).toString();
}
void Backend::setAgent(const QString &name) {
    if (name == agent() && m_settings->contains("assist/agent"))
        return;
    m_settings->setValue("assist/agent", name);
    emit agentChanged();
}
QString Backend::mode() const { return m_settings->value("assist/mode", "reuniao").toString(); }
void Backend::setMode(const QString &mode) {
    if (mode == this->mode())
        return;
    m_settings->setValue("assist/mode", mode);
    emit settingsChanged();
}
bool Backend::autoAnswer() const { return m_settings->value("assist/auto", true).toBool(); }
void Backend::setAutoAnswer(bool on) {
    if (on == autoAnswer())
        return;
    m_settings->setValue("assist/auto", on);
    emit settingsChanged();
}
QString Backend::profile() const { return m_settings->value("assist/profile").toString(); }
void Backend::setProfile(const QString &paths) {
    if (paths == profile())
        return;
    m_settings->setValue("assist/profile", paths);
    emit settingsChanged();
}

QString Backend::agentLabel(const QString &name) const {
    for (const QVariant &a : m_agents) {
        const QVariantMap m = a.toMap();
        if (m["name"].toString() == name)
            return m["label"].toString();
    }
    return name.isEmpty() ? QString() : name.left(1).toUpper() + name.mid(1);
}

void Backend::refreshAgents() {
    if (m_agentsLoading)
        return;
    m_agentsLoading = true;
    emit agentsChanged();
    m_core->request({{"v", 1}, {"cmd", "agents"}}, [this](const QJsonObject &r) {
        m_agentsLoading = false;
        if (r["ok"].toBool()) {
            m_agents = r["agents"].toArray().toVariantList();
            const QString before = agent();
            m_autoAgent.clear();
            for (const QVariant &a : m_agents)
                if (a.toMap()["logged_in"].toBool()) {
                    m_autoAgent = a.toMap()["name"].toString();
                    break;
                }
            if (agent() != before)
                emit agentChanged();
        }
        emit agentsChanged();
    });
}

void Backend::inTerminal(const QString &name, const QStringList &args) {
    m_waitingFor = name;
    emit agentsChanged();
    m_core->runInTerminal(args, [this](const QString &error) {
        m_waitingFor.clear();
        if (!error.isEmpty())
            setError(error);
        emit agentsChanged();
        refreshAgents();
    });
}

void Backend::loginAgent(const QString &name) { inTerminal(name, {"agents", "login", "-wait", name}); }
void Backend::installAgent(const QString &name) { inTerminal(name, {"agents", "install", "-wait", name}); }

void Backend::logoutAgent(const QString &name) {
    m_core->request({{"v", 1}, {"cmd", "logout"}, {"agent", name}}, [this](const QJsonObject &r) {
        failed(r);
        refreshAgents();
    });
}

void Backend::answer(int questionId) {
    QJsonObject req{{"v", 1}, {"cmd", "answer"}};
    if (questionId > 0)
        req["question_id"] = questionId;
    m_core->request(req, [this](const QJsonObject &r) { failed(r); });
}

void Backend::ask(const QString &text) {
    const QString question = text.trimmed();
    if (question.isEmpty())
        return;
    m_core->request({{"v", 1}, {"cmd", "ask"}, {"text", question}}, [this](const QJsonObject &r) {
        // WHY: when the agent fails the host also sends assist.error, which the card shows.
        if (!r["ok"].toBool() && m_assistant.thinking() == 0)
            failed(r);
    });
}

void Backend::copyText(const QString &text) const { QGuiApplication::clipboard()->setText(text); }

void Backend::setMeetingAgent(const QString &agent, const QString &mode) {
    if (agent == m_meetingAgent && mode == m_meetingMode)
        return;
    m_meetingAgent = agent;
    m_meetingMode = mode;
    emit recordingChanged();
}

double Backend::levelFromRms(double rms) {
    if (rms <= 1)
        return 0;
    const double db = 20 * std::log10(rms / 32768.0);
    return std::clamp((db + 60) / 50, 0.0, 1.0);
}

bool Backend::failed(const QJsonObject &response) {
    if (response["ok"].toBool())
        return false;
    setError(response["error"].toString(tr("The recorder did not answer")));
    return true;
}

void Backend::start(const QString &title) {
    if (m_recording || m_starting)
        return;
    m_starting = true;
    emit startingChanged();
    QJsonArray profiles;
    for (const QString &path : profile().split('\n', Qt::SkipEmptyParts))
        if (!path.trimmed().isEmpty())
            profiles.append(path.trimmed());
    QJsonObject opts{{"title", title.trimmed()},
                     {"agent", agent()},
                     {"mode", mode()},
                     {"manual", !autoAnswer()},
                     {"pause_ms", pauseMs()},
                     {"max_chunk_ms", maxChunkMs()},
                     {"no_system", !systemAudio()}};
    if (!profiles.isEmpty())
        opts["profile"] = profiles;
    m_core->request({{"v", 1}, {"cmd", "start"}, {"start", opts}}, [this](const QJsonObject &r) {
        m_starting = false;
        emit startingChanged();
        if (failed(r))
            return;
        const QJsonObject st = r["status"].toObject();
        if (m_recording)
            return;
        setMeetingAgent(st["agent"].toString(), st["mode"].toString());
        setRecording(true, st["title"].toString(), st["dir"].toString(),
                         QDateTime::currentDateTimeUtc().addSecs(-qint64(st["elapsed"].toDouble())));
    });
}

void Backend::stop() {
    if (!m_recording)
        return;
    m_core->request({{"v", 1}, {"cmd", "stop"}}, [this](const QJsonObject &r) { failed(r); });
}

void Backend::syncStatus() {
    const quint64 asked = m_lifecycle;
    m_core->request({{"v", 1}, {"cmd", "status"}}, [this, asked](const QJsonObject &r) {
        if (!r["ok"].toBool() || asked != m_lifecycle)
            return;
        const QJsonObject st = r["status"].toObject();
        if (st["recording"].toBool() && !m_recording) {
            setMeetingAgent(st["agent"].toString(), st["mode"].toString());
            setRecording(true, st["title"].toString(), st["dir"].toString(),
                         QDateTime::currentDateTimeUtc().addSecs(-qint64(st["elapsed"].toDouble())));
            const QString dir = st["dir"].toString();
            m_core->request({{"v", 1}, {"cmd", "meeting"}, {"dir", dir}}, [this, dir](const QJsonObject &m) {
                if (!m["ok"].toBool() || dir != m_dir)
                    return;
                for (const auto &e : m["events"].toArray())
                    onEvent(e.toObject());
            });
        } else if (!st["recording"].toBool() && m_recording) {
            setRecording(false, {}, {}, {});
        }
    });
}

void Backend::refreshMeetings() {
    m_core->request({{"v", 1}, {"cmd", "meetings"}}, [this](const QJsonObject &r) {
        if (r["ok"].toBool())
            m_meetingsModel.reset(r["meetings"].toArray());
    });
}

void Backend::openMeeting(const QString &dir) {
    m_core->request({{"v", 1}, {"cmd", "meeting"}, {"dir", dir}}, [this, dir](const QJsonObject &r) {
        if (failed(r))
            return;
        m_history.clear();
        m_historyDir = dir;
        m_historyTitle.clear();
        m_historyStart = {};
        m_historyDuration = 0;
        for (const auto &value : r["events"].toArray()) {
            const QJsonObject e = value.toObject();
            m_history.apply(e);
            m_historyDuration = std::max(m_historyDuration, e["t"].toDouble());
            if (e["type"].toString() == "meeting.start") {
                m_historyTitle = e["meeting"].toObject()["title"].toString();
                m_historyStart = QDateTime::fromString(e["at"].toString(), Qt::ISODateWithMs).toLocalTime();
            }
        }
        emit historyChanged();
    });
}

void Backend::openLatest() {
    if (m_historyDir.isEmpty() && m_meetingsModel.count() > 0)
        openMeeting(m_meetingsModel.index(0).data(MeetingsModel::DirRole).toString());
}

void Backend::copyLive() const { QGuiApplication::clipboard()->setText(m_live.plainText()); }
void Backend::copyHistory() const { QGuiApplication::clipboard()->setText(m_history.plainText()); }
void Backend::openFolder(const QString &dir) const { QDesktopServices::openUrl(QUrl::fromLocalFile(dir)); }

void Backend::dismissError() { setError({}); }

void Backend::setError(const QString &message) {
    if (message == m_error)
        return;
    m_error = message;
    emit errorChanged();
}

void Backend::setRecording(bool on, const QString &title, const QString &dir, const QDateTime &since) {
    ++m_lifecycle;
    if (on) {
        m_live.clear();
        m_assistant.clear();
        m_questions = 0;
        emit questionsChanged();
        m_tick.start();
    } else {
        m_tick.stop();
    }
    m_recording = on;
    if (on) {
        m_title = title;
        m_dir = dir;
        m_since = since;
    }
    emit recordingChanged();
    emit elapsedChanged();
}

void Backend::onEvent(const QJsonObject &e) {
    const QString type = e["type"].toString();
    if (type == "soprinho.connected") {
        m_connected = true;
        emit connectedChanged();
        syncStatus();
        refreshMeetings();
        refreshAgents();
        return;
    }
    if (type == "soprinho.disconnected") {
        m_connected = false;
        emit connectedChanged();
        if (m_recording)
            setRecording(false, {}, {}, {});
        return;
    }
    if (type == "audio.level") {
        const QJsonObject l = e["level"].toObject();
        const double v = levelFromRms(l["rms"].toDouble());
        double &target = l["speaker"].toString() == "voce" ? m_meLevel : m_othersLevel;
        target = std::max(v, target);
        if (!m_decay.isActive())
            m_decay.start();
        emit levelsChanged();
        return;
    }
    if (type == "meeting.start") {
        const QJsonObject m = e["meeting"].toObject();
        setMeetingAgent(m["agent"].toString(), m["mode"].toString());
        if (m["dir"].toString() != m_dir || !m_recording)
            setRecording(true, m["title"].toString(), m["dir"].toString(),
                         QDateTime::fromString(e["at"].toString(), Qt::ISODateWithMs));
        return;
    }
    if (type == "meeting.stop") {
        setRecording(false, {}, {}, {});
        refreshMeetings();
        return;
    }
    if (type == "chunk.error") {
        setError(e["error"].toObject()["message"].toString());
        return;
    }
    if (type.startsWith("assist.")) {
        if (!m_assistant.apply(e) && type == "assist.error")
            setError(e["error"].toObject()["message"].toString());
        return;
    }
    if (type == "question.detected")
        m_assistant.apply(e);
    if (m_live.apply(e) && type == "question.detected") {
        ++m_questions;
        emit questionsChanged();
    }
}
