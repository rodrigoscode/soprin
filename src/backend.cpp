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
        heard(m_heardMe, false);
        if (m_meLevel < 0.01 && m_othersLevel < 0.01) {
            m_meLevel = m_othersLevel = 0;
            if (!m_pendingMe && !m_pendingOthers)
                m_decay.stop();
        }
        emit levelsChanged();
    });
    core->subscribe();
    syncStatus();
    refreshMeetings();
    refreshAgents();
    refreshTemplates();
    refreshVoices();
}

// WHY: a sentence shows up only after the pause that closes it and the transcription; for that long the speaker counts as still being transcribed.
bool Backend::pending(const QDateTime &heard) {
    return heard.isValid() && heard.msecsTo(QDateTime::currentDateTimeUtc()) < 15000;
}

void Backend::heard(QDateTime &when, bool loud) {
    if (loud)
        when = QDateTime::currentDateTimeUtc();
    const bool me = pendingMe(), others = pendingOthers();
    if (me != m_pendingMe || others != m_pendingOthers) {
        m_pendingMe = me;
        m_pendingOthers = others;
        emit pendingChanged();
    }
}

void Backend::setMini(bool on) {
    if (on == m_mini)
        return;
    m_mini = on;
    emit miniChanged();
}

QString Backend::notesTemplate() const { return m_settings->value("notes/template").toString(); }
void Backend::setNotesTemplate(const QString &name) {
    if (name == notesTemplate())
        return;
    m_settings->setValue("notes/template", name);
    emit settingsChanged();
}
bool Backend::separateVoices() const { return m_settings->value("voices/separate", true).toBool(); }
void Backend::setSeparateVoices(bool on) {
    if (on == separateVoices())
        return;
    m_settings->setValue("voices/separate", on);
    emit settingsChanged();
}

void Backend::rename(const QString &dir, const QString &person, const QString &name) {
    const QString target = dir.isEmpty() ? m_dir : dir;
    m_core->request({{"v", 1}, {"cmd", "rename"}, {"dir", target}, {"person", person}, {"name", name.trimmed()}},
                    [this, target, person, name](const QJsonObject &r) {
                        if (failed(r))
                            return;
                        named(target, person, name.trimmed());
                        refreshVoices();
                    });
}

void Backend::named(const QString &dir, const QString &person, const QString &name) {
    if (m_recording && dir == m_dir)
        m_live.setName(person, name);
    if (dir == m_historyDir)
        m_history.setName(person, name);
}

void Backend::refreshVoices() { voicesRequest({}); }
void Backend::downloadVoices() { voicesRequest(QStringLiteral("download")); }
void Backend::forgetVoices() { voicesRequest(QStringLiteral("forget")); }

void Backend::voicesRequest(const QString &action) {
    QJsonObject req{{"v", 1}, {"cmd", "voices"}};
    if (!action.isEmpty()) {
        req["action"] = action;
        m_voicesBusy = true;
        emit voicesChanged();
    }
    m_core->request(req, [this, action](const QJsonObject &r) {
        m_voicesBusy = false;
        if (r["ok"].toBool())
            m_voices = r["voices"].toObject().toVariantMap();
        else if (!action.isEmpty())
            failed(r);
        emit voicesChanged();
    });
}

bool Backend::autoNotes() const { return m_settings->value("notes/auto", true).toBool(); }
void Backend::setAutoNotes(bool on) {
    if (on == autoNotes())
        return;
    m_settings->setValue("notes/auto", on);
    emit settingsChanged();
}

void Backend::refreshTemplates() {
    m_core->request({{"v", 1}, {"cmd", "templates"}}, [this](const QJsonObject &r) {
        if (!r["ok"].toBool())
            return;
        m_templates = r["templates"].toArray().toVariantList();
        emit templatesChanged();
    });
}

void Backend::writeNotes(const QString &dir, const QString &templateName) {
    if (dir.isEmpty() || m_notesState == "writing")
        return;
    QJsonObject req{{"v", 1}, {"cmd", "notes"}, {"dir", dir}, {"agent", agent()}};
    if (!templateName.isEmpty())
        req["template"] = templateName;
    if (const QString model = modelFor(agent()); !model.isEmpty())
        req["model"] = model;
    m_notesDir = dir;
    m_notesState = "writing";
    emit notesChanged();
    m_core->request(req, [this, dir](const QJsonObject &r) {
        if (dir != m_notesDir)
            return;
        if (failed(r)) {
            m_notesState = "failed";
            emit notesChanged();
            return;
        }
        m_notesState = "ready";
        emit notesChanged();
        if (dir == m_historyDir) {
            m_historyNotes = r["notes"].toString();
            emit historyChanged();
        }
    });
}

void Backend::recall(const QString &question) {
    const QString q = question.trimmed();
    if (q.isEmpty() || m_recalling)
        return;
    m_recallQuestion = q;
    m_recallAnswer.clear();
    m_recalling = true;
    emit recallChanged();
    QJsonObject req{{"v", 1}, {"cmd", "ask"}, {"text", q}, {"scope", "history"}, {"agent", agent()}};
    if (const QString model = modelFor(agent()); !model.isEmpty())
        req["model"] = model;
    m_core->request(req, [this, q](const QJsonObject &r) {
        if (q != m_recallQuestion)
            return;
        m_recalling = false;
        if (r["ok"].toBool())
            m_recallAnswer = r["answer"].toObject()["text"].toString();
        else
            m_recallAnswer = r["error"].toString(tr("The recorder did not answer"));
        emit recallChanged();
    });
}

void Backend::clearRecall() {
    m_recallQuestion.clear();
    m_recallAnswer.clear();
    m_recalling = false;
    emit recallChanged();
}

int Backend::liveRowOfQuestion(int questionId) const {
    const int row = m_live.rowOfQuestion(questionId);
    if (row < 0)
        return -1;
    return m_transcriptFilter.mapFromSource(m_live.index(row)).row();
}

void Backend::onNotesEvent(const QString &type, const QJsonObject &e) {
    const QJsonObject m = e["meeting"].toObject();
    m_notesDir = m["dir"].toString();
    m_notesTitle = m["title"].toString();
    if (type == "notes.start") {
        m_notesState = "writing";
    } else if (type == "notes.ready") {
        m_notesState = "ready";
        if (m_notesDir == m_historyDir) {
            m_historyNotes = e["notes"].toObject()["text"].toString();
            emit historyChanged();
        }
    } else {
        m_notesState = "failed";
    }
    emit notesChanged();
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

QString Backend::modelFor(const QString &name) const {
    QString recommended;
    bool known = false;
    const QString saved = m_settings->value("assist/model/" + name).toString();
    for (const QVariant &a : m_agents) {
        const QVariantMap agent = a.toMap();
        if (agent["name"].toString() != name)
            continue;
        for (const QVariant &m : agent["models"].toList()) {
            const QVariantMap model = m.toMap();
            known = known || model["id"].toString() == saved;
            if (model["recommended"].toBool())
                recommended = model["id"].toString();
        }
    }
    // WHY: a model the agent no longer lists would fail every answer; the host also
    // falls back to the recommended one when no model is sent.
    return known ? saved : recommended;
}
QVariantMap Backend::agentModels() const {
    QVariantMap out;
    for (const QVariant &a : m_agents) {
        const QString name = a.toMap()["name"].toString();
        out[name] = modelFor(name);
    }
    return out;
}
void Backend::setAgentModel(const QString &name, const QString &model) {
    if (model == modelFor(name) && m_settings->contains("assist/model/" + name))
        return;
    m_settings->setValue("assist/model/" + name, model);
    emit agentModelsChanged();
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
        emit agentModelsChanged();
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

void Backend::start(const QString &title, const QString &context) {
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
    if (!notesTemplate().isEmpty())
        opts["template"] = notesTemplate();
    if (!autoNotes())
        opts["no_notes"] = true;
    if (!separateVoices())
        opts["no_voices"] = true;
    if (const QString c = context.trimmed(); !c.isEmpty() && agent() != "nenhum")
        opts["context"] = c;
    if (const QString model = modelFor(agent()); !model.isEmpty())
        opts["model"] = model;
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
            m_previous = st["previous"].toString();
            emit recordingChanged();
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
        m_historyNotes = r["notes"].toString();
        m_historyContext = r["context"].toString();
        m_historyRefined = r["refined"].toBool();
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
        m_history.setNames(r["names"].toObject());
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
        m_previous.clear();
        if (!m_summary.isEmpty()) {
            m_summary.clear();
            emit summaryChanged();
        }
        m_questions = 0;
        emit questionsChanged();
        m_tick.start();
    } else {
        m_tick.stop();
    }
    m_recording = on;
    m_heardMe = m_heardOthers = {};
    heard(m_heardMe, false);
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
    if (type == "soprin.connected") {
        m_connected = true;
        emit connectedChanged();
        syncStatus();
        refreshMeetings();
        refreshAgents();
        refreshTemplates();
        refreshVoices();
        return;
    }
    if (type == "soprin.disconnected") {
        m_connected = false;
        emit connectedChanged();
        if (m_recording)
            setRecording(false, {}, {}, {});
        return;
    }
    if (type == "audio.level") {
        const QJsonObject l = e["level"].toObject();
        const double v = levelFromRms(l["rms"].toDouble());
        const bool me = l["speaker"].toString() == "voce";
        double &target = me ? m_meLevel : m_othersLevel;
        target = std::max(v, target);
        if (m_recording)
            heard(me ? m_heardMe : m_heardOthers, v > 0.35);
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
        if (m["previous"].toString() != m_previous) {
            m_previous = m["previous"].toString();
            emit recordingChanged();
        }
        return;
    }
    if (type == "summary.updated") {
        m_summary = e["summary"].toObject()["text"].toString();
        emit summaryChanged();
        return;
    }
    if (type.startsWith("notes.")) {
        onNotesEvent(type, e);
        return;
    }
    if (type == "ui.mini") {
        toggleMini();
        return;
    }
    if (type == "person.named") {
        const QJsonObject p = e["person"].toObject();
        named(e["meeting"].toObject()["dir"].toString(), p["id"].toString(), p["name"].toString());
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
    if (type == "utterance") {
        const bool me = e["utterance"].toObject()["speaker"].toString() == "voce";
        (me ? m_heardMe : m_heardOthers) = {};
        heard(m_heardMe, false);
    }
    if (type == "question.detected")
        m_assistant.apply(e);
    if (m_live.apply(e) && type == "question.detected") {
        ++m_questions;
        emit questionsChanged();
    }
}
