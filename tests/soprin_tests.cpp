#include <QDir>
#include <QFile>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLocalServer>
#include <QLocalSocket>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickItem>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QJsonArray>
#include <QSettings>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTimer>
#include <QtTest>

#include "appearance.h"
#include "assistantmodel.h"
#include "backend.h"
#include "democore.h"
#include "theme.h"
#include "tour.h"
#include "translator.h"

namespace {

bool write(const QString &path, const QByteArray &contents) {
    QFile file(path);
    return file.open(QIODevice::WriteOnly) && file.write(contents) == contents.size();
}

int lines(const QString &path) {
    QFile file(path);
    return file.open(QIODevice::ReadOnly) ? file.readAll().count('\n') : 0;
}

QQuickItem *item(QQuickItem *from, const QString &name) {
    for (auto *child : from->childItems()) {
        if (child->objectName() == name)
            return child;
        if (auto *found = item(child, name))
            return found;
    }
    return nullptr;
}

void scrollTo(QQuickItem *target) {
    for (QQuickItem *p = target->parentItem(); p; p = p->parentItem()) {
        if (!p->inherits("QQuickFlickable"))
            continue;
        auto *content = p->property("contentItem").value<QQuickItem *>();
        p->setProperty("contentY", std::max(0.0, target->mapToItem(content, QPointF(0, 0)).y() - 120));
        return;
    }
}

QString fakeHyprctl(const QString &directory) {
    const QString command = directory + "/hyprctl";
    write(command, "#!/bin/bash\necho >> '" + directory.toUtf8() + "/calls'\ncat '" + directory.toUtf8()
                       + "/response.json'\n");
    QFile::setPermissions(command, QFile::ReadOwner | QFile::WriteOwner | QFile::ExeOwner);
    return command;
}

QJsonObject readCatalog(const QString &path) {
    QFile file(path);
    return file.open(QIODevice::ReadOnly) ? QJsonDocument::fromJson(file.readAll()).object() : QJsonObject();
}

QStringList placeholders(const QString &text) {
    static const QRegularExpression placeholder("%L?(?:[1-9][0-9]?|n)");
    QStringList found;
    for (auto it = placeholder.globalMatch(text); it.hasNext();)
        found << it.next().captured();
    found.sort();
    return found;
}

QMap<QString, bool> translatables(const QString &folder, QStringList *problems) {
    QMap<QString, bool> found;
    for (const QFileInfo &info : QDir(folder).entryInfoList({"*.qml", "*.js", "*.cpp", "*.h"}, QDir::Files)) {
        QFile file(info.filePath());
        if (!file.open(QIODevice::ReadOnly))
            continue;
        const QString code = QString::fromUtf8(file.readAll());
        qsizetype i = 0;
        auto literal = [&](QString *text) {
            const QChar quote = code[i++];
            for (; i < code.size() && code[i] != quote; ++i) {
                if (code[i] == '\\' && i + 1 < code.size()) {
                    const QChar escaped = code[++i];
                    const int digits = escaped == 'u' ? 4 : escaped == 'x' ? 2 : 0;
                    bool hex = false;
                    const ushort unit = code.mid(i + 1, digits).toUShort(&hex, 16);
                    if (digits && hex) {
                        *text += QChar(unit);
                        i += digits;
                    } else {
                        *text += escaped == 'n' ? QChar('\n') : escaped == 't' ? QChar('\t') : escaped;
                    }
                } else {
                    *text += code[i];
                }
            }
            ++i;
        };
        auto skipSpace = [&] {
            while (i < code.size() && code[i].isSpace())
                ++i;
        };
        while (i < code.size()) {
            const QChar c = code[i];
            if (code.mid(i, 2) == "//") {
                i = code.indexOf('\n', i);
                if (i < 0)
                    break;
            } else if (code.mid(i, 2) == "/*") {
                i = code.indexOf("*/", i + 2);
                if (i < 0)
                    break;
                i += 2;
            } else if (c == '"' || c == '\'') {
                QString skipped;
                literal(&skipped);
            } else if (c.isLetter() || c == '_') {
                const qsizetype start = i;
                while (i < code.size() && (code[i].isLetterOrNumber() || code[i] == '_'))
                    ++i;
                const QString word = code.mid(start, i - start);
                skipSpace();
                if ((word != "qsTr" && word != "tr") || i >= code.size() || code[i] != '(')
                    continue;
                ++i;
                skipSpace();
                if (i >= code.size() || (code[i] != '"' && code[i] != '\'')) {
                    *problems << info.fileName() + ": not a literal: " + code.mid(start, 40);
                    continue;
                }
                QString text;
                do {
                    literal(&text);
                    skipSpace();
                } while (i < code.size() && code[i] == '"');
                int depth = 0, commas = 0;
                while (i < code.size()) {
                    const QChar d = code[i];
                    if (d == '"' || d == '\'') {
                        QString skipped;
                        literal(&skipped);
                        continue;
                    }
                    if (d == '(' || d == '[' || d == '{')
                        ++depth;
                    else if ((d == ')' || d == ']' || d == '}') && depth-- == 0)
                        break;
                    else if (d == ',' && depth == 0)
                        ++commas;
                    ++i;
                }
                found[text] = found.value(text) || commas >= 2;
            } else {
                ++i;
            }
        }
    }
    return found;
}

class FakeCore : public Core {
public:
    QList<QJsonObject> requests;
    QHash<QString, QJsonObject> replies;

    void request(const QJsonObject &request, Reply reply) override {
        requests << request;
        QJsonObject r = replies.value(request["cmd"].toString(), QJsonObject{{"v", 1}, {"ok", true}});
        QTimer::singleShot(0, this, [reply, r] { reply(r); });
    }
    void subscribe() override {}
    void runInTerminal(const QStringList &soprinArgs, Done done) override {
        terminal = soprinArgs;
        finishTerminal = done;
    }
    void send(const QJsonObject &e) { emit event(e); }
    QStringList terminal;
    Done finishTerminal;
    QStringList commands() const {
        QStringList out;
        for (const auto &r : requests)
            out << r["cmd"].toString();
        return out;
    }
};

QJsonObject utterance(const char *speaker, const char *label, const char *text, double start) {
    return {{"type", "utterance"},
            {"t", start + 2},
            {"utterance", QJsonObject{{"speaker", speaker}, {"label", label}, {"text", text}, {"start", start}}}};
}

}

class SoprinTests : public QObject {
    Q_OBJECT

private slots:
    void initTestCase() { QQuickStyle::setStyle("Material"); }

    void tourReadsStepsInTimeOrder() {
        const Tour tour = Tour::parse("# demo\n500 key Space\n\n900 type Qual a pauta?\n2500 end\n9000 key Q\n");
        QVERIFY2(tour.error.isEmpty(), qPrintable(tour.error));
        QCOMPARE(tour.steps.size(), 3);
        QCOMPARE(tour.steps[0].kind, TourStep::Key);
        QCOMPARE(tour.steps[0].arg, QString("Space"));
        QCOMPARE(tour.steps[1].kind, TourStep::Type);
        QCOMPARE(tour.steps[1].arg, QString("Qual a pauta?"));
        QCOMPARE(tour.steps[2].kind, TourStep::End);
        QCOMPARE(tour.steps[2].atMs, 2500);

        QVERIFY(Tour::parse("500 key Space\n").error.contains("end"));
        QVERIFY(Tour::parse("500 click Space\n900 end").error.startsWith("line 1"));
        QVERIFY(Tour::parse("500 key\n900 end").error.startsWith("line 1"));
        QVERIFY(Tour::parse("900 key Space\n500 end").error.contains("time order"));
        QVERIFY2(Tour::parse("500 type Qual a pauta?\n800 key Return\n2000 end").error.contains("time order"),
                 "Return would arrive before the typing finishes and send half the question");
    }

    void transcriptMarksTheQuestionOnItsLine() {
        TranscriptModel m;
        QVERIFY(m.apply(utterance("outros", "Outros", "Bom dia. Como foi o deploy?", 1)));
        QVERIFY(m.apply(utterance("voce", "Você", "Tranquilo.", 5)));
        QVERIFY(!m.apply({{"type", "audio.level"}}));
        QVERIFY(m.apply({{"type", "question.detected"},
                         {"question", QJsonObject{{"speaker", "outros"}, {"text", "Como foi o deploy?"}}}}));
        QCOMPARE(m.count(), 2);
        QVERIFY(m.index(0).data(TranscriptModel::QuestionRole).toBool());
        QVERIFY(!m.index(1).data(TranscriptModel::QuestionRole).toBool());
        QCOMPARE(m.plainText(), QString("[00:00:01] Outros: Bom dia. Como foi o deploy?\n[00:00:05] Você: Tranquilo."));
    }

    void transcriptWritesTheLineBeingSpokenWordByWord() {
        TranscriptModel m;
        auto partial = [](const char *speaker, const char *person, const char *text) {
            return QJsonObject{{"type", "utterance.partial"},
                               {"utterance", QJsonObject{{"speaker", speaker}, {"person", person}, {"label", "x"}, {"text", text}, {"start", 1}}}};
        };
        QVERIFY(m.apply(partial("voce", "", "Está func")));
        QVERIFY(m.apply(partial("voce", "", "Está funcionando")));
        QCOMPARE(m.count(), 1);
        QCOMPARE(m.index(0).data(TranscriptModel::KindRole).toString(), QString("partial"));
        QCOMPARE(m.index(0).data(TranscriptModel::TextRole).toString(), QString("Está funcionando"));
        QVERIFY(m.apply(partial("outros", "p1", "Oi")));
        QCOMPARE(m.count(), 2);
        QCOMPARE(m.writing(), QStringList({"voce", "outros"}));
        QVERIFY2(m.plainText().isEmpty(), "a line still being spoken is not part of the transcript yet");
        QVERIFY(m.apply(utterance("voce", "Você", "Está funcionando.", 1)));
        QCOMPARE(m.count(), 2);
        QCOMPARE(m.index(0).data(TranscriptModel::KindRole).toString(), QString("utterance"));
        QCOMPARE(m.index(0).data(TranscriptModel::TextRole).toString(), QString("Está funcionando."));
        QCOMPARE(m.index(0).data(TranscriptModel::GroupRole).toString(), QString("voce/"));
        QCOMPARE(m.index(1).data(TranscriptModel::GroupRole).toString(), QString("outros/p1"));
        QVERIFY(m.apply(partial("outros", "p1", "")));
        QCOMPARE(m.count(), 1);
        QCOMPARE(m.plainText(), QString("[00:00:01] Você: Está funcionando."));
    }

    void levelsMapRmsToAMeter() {
        QCOMPARE(Backend::levelFromRms(0), 0.0);
        QVERIFY(Backend::levelFromRms(30) < 0.05);
        QVERIFY(Backend::levelFromRms(3000) > 0.6);
        QCOMPARE(Backend::levelFromRms(40000), 1.0);
    }

    void backendStartsWithTheSavedSettings() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["start"] = {{"ok", true}, {"status", QJsonObject{{"recording", true}, {"title", "Daily"}, {"dir", "/r/daily"}}}};
        Backend backend(&core, &settings);
        backend.setPauseMs(350);
        backend.setSystemAudio(false);
        backend.start("  Daily ", "pauta");
        QVERIFY(backend.starting());
        QTRY_VERIFY(backend.recording());
        QVERIFY(!backend.starting());
        QCOMPARE(backend.title(), QString("Daily"));
        const QJsonObject opts = core.requests.last()["start"].toObject();
        QCOMPARE(opts["title"].toString(), QString("Daily"));
        QCOMPARE(opts["pause_ms"].toInt(), 350);
        QCOMPARE(opts["no_system"].toBool(), true);
        QCOMPARE(opts["agent"].toString(), QString("nenhum"));
        QCOMPARE(opts["mode"].toString(), QString("reuniao"));
        QCOMPARE(opts["manual"].toBool(), false);
        QVERIFY(!opts.contains("profile"));
        QVERIFY2(!opts.contains("context"), "without an assistant nobody reads the context");
        QCOMPARE(settings.value("record/pauseMs").toInt(), 350);
    }

    void backendStartsWithTheChosenAssistant() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        backend.setAgent("grok");
        backend.setMode("entrevista");
        backend.setAutoAnswer(false);
        backend.setProfile("~/cv.md\n\n  ~/vaga.md  \n");
        backend.start("Entrevista", "  Vaga de Go na Acme\n");
        const QJsonObject opts = core.requests.last()["start"].toObject();
        QCOMPARE(opts["context"].toString(), QString("Vaga de Go na Acme"));
        QCOMPARE(opts["agent"].toString(), QString("grok"));
        QCOMPARE(opts["mode"].toString(), QString("entrevista"));
        QCOMPARE(opts["manual"].toBool(), true);
        QCOMPARE(opts["profile"].toArray(), (QJsonArray{"~/cv.md", "~/vaga.md"}));
        QCOMPARE(settings.value("assist/mode").toString(), QString("entrevista"));
    }

    void backendSendsTheChosenModelOrTheRecommendedOne() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        const QJsonArray models{QJsonObject{{"id", "sonnet"}, {"label", "Sonnet"}, {"speed", "balanced"}},
                                QJsonObject{{"id", "haiku"}, {"label", "Haiku"}, {"speed", "fast"}, {"recommended", true}}};
        core.replies["agents"] = {{"ok", true},
                                  {"agents", QJsonArray{QJsonObject{{"name", "claude"}, {"label", "Claude"}, {"logged_in", true}, {"models", models}}}}};
        Backend backend(&core, &settings);
        QTRY_COMPARE(backend.agents().size(), 1);
        QCOMPARE(backend.agentModels()["claude"].toString(), QString("haiku"));
        backend.start("a");
        QCOMPARE(core.requests.last()["start"].toObject()["model"].toString(), QString("haiku"));

        QSignalSpy changed(&backend, &Backend::agentModelsChanged);
        backend.setAgentModel("claude", "sonnet");
        QCOMPARE(changed.count(), 1);
        QCOMPARE(settings.value("assist/model/claude").toString(), QString("sonnet"));
        QCOMPARE(backend.modelFor("claude"), QString("sonnet"));

        settings.setValue("assist/model/claude", "modelo-que-sumiu");
        QCOMPARE(backend.modelFor("claude"), QString("haiku"));
        QCOMPARE(backend.modelFor("nenhum"), QString());
    }

    void backendPicksTheFirstSignedInAgentUntilOneIsChosen() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["agents"] = {{"ok", true},
                                  {"agents", QJsonArray{QJsonObject{{"name", "claude"}, {"label", "Claude"}, {"logged_in", false}},
                                                        QJsonObject{{"name", "codex"}, {"label", "Codex"}, {"logged_in", true}}}}};
        Backend backend(&core, &settings);
        QCOMPARE(backend.agent(), QString("nenhum"));
        QSignalSpy changed(&backend, &Backend::agentChanged);
        QTRY_COMPARE(backend.agents().size(), 2);
        QCOMPARE(backend.agent(), QString("codex"));
        QCOMPARE(changed.count(), 1);
        QCOMPARE(backend.agentLabel("codex"), QString("Codex"));
        backend.setAgent("nenhum");
        backend.refreshAgents();
        QTRY_VERIFY(!backend.agentsLoading());
        QCOMPARE(backend.agent(), QString("nenhum"));
    }

    void backendSignsInThroughATerminal() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        QTRY_VERIFY(!backend.agentsLoading());
        backend.loginAgent("grok");
        QCOMPARE(core.terminal, (QStringList{"agents", "login", "-wait", "grok"}));
        QCOMPARE(backend.waitingFor(), QString("grok"));
        core.requests.clear();
        core.finishTerminal({});
        QCOMPARE(backend.waitingFor(), QString());
        QCOMPARE(core.commands(), QStringList{"agents"});
        QTRY_VERIFY(!backend.agentsLoading());
        backend.installAgent("copilot");
        QCOMPARE(core.terminal, (QStringList{"agents", "install", "-wait", "copilot"}));
        core.finishTerminal("sem terminal");
        QCOMPARE(backend.error(), QString("sem terminal"));
        backend.logoutAgent("claude");
        QTRY_VERIFY(core.commands().contains("logout"));
        for (const auto &r : core.requests)
            if (r["cmd"] == "logout")
                QCOMPARE(r["agent"].toString(), QString("claude"));
    }

    void backendKeepsAnswersInTheAssistantPanel() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send({{"type", "meeting.start"}, {"at", "2026-12-24T10:00:00Z"},
                   {"meeting", QJsonObject{{"title", "1:1"}, {"dir", "/r/1"}, {"agent", "claude"}, {"mode", "entrevista"}}}});
        QCOMPARE(backend.meetingAgent(), QString("claude"));
        QCOMPARE(backend.meetingMode(), QString("entrevista"));
        core.send(utterance("outros", "Outros", "Qual o prazo?", 3));
        core.send({{"type", "question.detected"}, {"question", QJsonObject{{"id", 1}, {"speaker", "outros"}, {"text", "Qual o prazo?"}}}});
        core.send({{"type", "assist.start"}, {"question", QJsonObject{{"id", 1}, {"text", "Qual o prazo?"}}}});
        QCOMPARE(backend.assistant()->thinking(), 1);
        core.send({{"type", "assist.answer"}, {"answer", QJsonObject{{"question_id", 1}, {"question", "Qual o prazo?"}, {"text", "- sexta"}, {"agent", "claude"}}}});
        QCOMPARE(backend.transcript()->count(), 1);
        QCOMPARE(backend.assistant()->count(), 1);
        QCOMPARE(backend.assistant()->cards().first().state, QString("answered"));
        QVERIFY(backend.error().isEmpty());
        core.send({{"type", "assist.error"}, {"error", QJsonObject{{"message", "claude sem login"}}}});
        QCOMPARE(backend.error(), QString("claude sem login"));
        core.requests.clear();
        backend.answer(1);
        backend.answer(0);
        backend.ask("  ");
        backend.ask(" Resuma ");
        QCOMPARE(core.commands(), (QStringList{"answer", "answer", "ask"}));
        QCOMPARE(core.requests[0]["question_id"].toInt(), 1);
        QVERIFY(!core.requests[1].contains("question_id"));
        QCOMPARE(core.requests[2]["text"].toString(), QString("Resuma"));
    }

    void assistantCardsFollowEachQuestion() {
        AssistantModel m;
        QVERIFY(m.apply({{"type", "question.detected"}, {"t", 4}, {"question", QJsonObject{{"id", 1}, {"text", "Qual o prazo?"}}}}));
        QVERIFY(m.apply({{"type", "question.detected"}, {"t", 9}, {"question", QJsonObject{{"id", 2}, {"text", "Quem faz o deploy?"}}}}));
        QCOMPARE(m.count(), 2);
        QCOMPARE(m.cards()[0].id, 2);
        QCOMPARE(m.cards()[1].state, QString("detected"));
        QVERIFY(m.apply({{"type", "assist.start"}, {"question", QJsonObject{{"id", 1}, {"text", "Qual o prazo?"}}}}));
        QCOMPARE(m.thinking(), 1);
        QVERIFY(m.apply({{"type", "assist.start"}, {"question", QJsonObject{{"id", 0}, {"text", "Resuma"}}}}));
        QCOMPARE(m.count(), 3);
        QVERIFY(m.cards()[0].mine);
        QVERIFY(m.apply({{"type", "assist.answer"}, {"answer", QJsonObject{{"question_id", 0}, {"question", "Resuma"}, {"text", "Tudo certo."}, {"agent", "grok"}, {"latency_ms", 1800}}}}));
        QCOMPARE(m.cards()[0].state, QString("answered"));
        QCOMPARE(m.cards()[0].latency, qint64(1800));
        QVERIFY(m.apply({{"type", "assist.error"}, {"error", QJsonObject{{"question_id", 1}, {"message", "timeout"}}}}));
        QCOMPARE(m.cards()[2].state, QString("failed"));
        QCOMPARE(m.cards()[2].error, QString("timeout"));
        QCOMPARE(m.thinking(), 0);
        QVERIFY2(!m.apply({{"type", "assist.error"}, {"error", QJsonObject{{"message", "sem pergunta"}}}}),
                 "an error that matches no card has to reach the window's error toast");
        QVERIFY(m.apply({{"type", "assist.answer"}, {"answer", QJsonObject{{"question_id", 2}, {"question", "Quem faz o deploy?"}, {"text", "Você."}}}}));
        QCOMPARE(m.plainText(), QString("> Quem faz o deploy?\nVocê.\n\n> Resuma\nTudo certo."));
    }

    void aDismissedCandidateLeavesNoCardAndTheAnswerShowsTheRewrittenQuestion() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send(utterance("outros", "Outros", "Como?", 3));
        core.send({{"type", "assist.start"}, {"question", QJsonObject{{"id", 1}, {"speaker", "outros"}, {"text", "Como?"}}}});
        QCOMPARE(backend.assistant()->thinking(), 1);
        core.send({{"type", "assist.dismissed"}, {"question", QJsonObject{{"id", 1}, {"speaker", "outros"}, {"text", "Como?"}}}});
        QCOMPARE(backend.assistant()->count(), 0);
        QCOMPARE(backend.assistant()->thinking(), 0);
        QCOMPARE(backend.questions(), 0);
        QVERIFY2(backend.error().isEmpty(), "a dismissed line is the assistant working, not an error");

        core.send(utterance("outros", "Outros", "nesse fluxo?", 6));
        core.send({{"type", "assist.start"}, {"question", QJsonObject{{"id", 2}, {"speaker", "outros"}, {"text", "nesse fluxo?"}}}});
        core.send({{"type", "question.detected"}, {"question", QJsonObject{{"id", 2}, {"speaker", "outros"}, {"text", "nesse fluxo?"}}}});
        core.send({{"type", "assist.answer"}, {"answer", QJsonObject{{"question_id", 2}, {"question", "Como garantir idempotência nesse fluxo?"}, {"text", "- id único"}}}});
        QCOMPARE(backend.questions(), 1);
        QCOMPARE(backend.assistant()->count(), 1);
        QCOMPARE(backend.assistant()->cards().first().question, QString("Como garantir idempotência nesse fluxo?"));
    }

    void answersBecomeSafeRichText() {
        QCOMPARE(AssistantModel::html("- use **id único**\n\n* <b>sem</b> html\n1. passo"),
                 QString("•&nbsp;&nbsp;use <b>id único</b><br>•&nbsp;&nbsp;&lt;b&gt;sem&lt;/b&gt; html<br>•&nbsp;&nbsp;passo"));
    }

    void backendKeepsTheSummaryAndWhatItRemembers() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send({{"type", "meeting.start"}, {"meeting", QJsonObject{{"title", "Sprint 42"}, {"dir", "/r/42"}, {"agent", "claude"}, {"previous", "Sprint 41 · 14/12"}}}});
        QCOMPARE(backend.previous(), QString("Sprint 41 · 14/12"));
        core.send({{"type", "summary.updated"}, {"summary", QJsonObject{{"text", "**Ações**\n- rollback"}, {"lines", 40}}}});
        QCOMPARE(backend.summary(), QString("**Ações**\n- rollback"));
        core.send({{"type", "meeting.stop"}});
        core.send({{"type", "meeting.start"}, {"meeting", QJsonObject{{"title", "Outra"}, {"dir", "/r/outra"}}}});
        QVERIFY2(backend.summary().isEmpty() && backend.previous().isEmpty(), "a new meeting starts with no summary and no memory of the last one");
    }

    void backendFollowsTheNotesWrittenAfterTheMeeting() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["meeting"] = {{"ok", true}, {"events", QJsonArray{}}, {"notes", "## Antigas"}, {"context", "pauta"}};
        Backend backend(&core, &settings);
        backend.openMeeting("/r/a");
        QTRY_COMPARE(backend.historyNotes(), QString("## Antigas"));
        QCOMPARE(backend.historyContext(), QString("pauta"));
        const QJsonObject meeting{{"title", "Daily"}, {"dir", "/r/a"}};
        core.send({{"type", "notes.start"}, {"meeting", meeting}, {"notes", QJsonObject{{"template", "geral"}}}});
        QCOMPARE(backend.notesState(), QString("writing"));
        QCOMPARE(backend.notesTitle(), QString("Daily"));
        core.send({{"type", "notes.ready"}, {"meeting", meeting}, {"notes", QJsonObject{{"template", "geral"}, {"text", "## Novas"}}}});
        QCOMPARE(backend.notesState(), QString("ready"));
        QCOMPARE(backend.historyNotes(), QString("## Novas"));
        core.send({{"type", "notes.error"}, {"meeting", meeting}, {"error", QJsonObject{{"message", "timeout"}}}});
        QCOMPARE(backend.notesState(), QString("failed"));

        backend.setAgent("grok");
        core.replies["notes"] = {{"ok", true}, {"notes", "## Daily"}};
        backend.writeNotes("/r/a", "daily");
        const QJsonObject req = core.requests.last();
        QCOMPARE(req["cmd"].toString(), QString("notes"));
        QCOMPARE(req["template"].toString(), QString("daily"));
        QCOMPARE(req["agent"].toString(), QString("grok"));
        QTRY_COMPARE(backend.historyNotes(), QString("## Daily"));
        QCOMPARE(backend.notesState(), QString("ready"));
    }

    void backendSendsTheNotesSettingsWhenItStarts() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        backend.start("a");
        QJsonObject opts = core.requests.last()["start"].toObject();
        QVERIFY2(!opts.contains("template") && !opts.contains("no_notes"), "by default the core picks the template from the mode and writes notes");
        backend.dismissError();
        Backend other(&core, &settings);
        other.setNotesTemplate("1-1");
        other.setAutoNotes(false);
        other.start("b");
        opts = core.requests.last()["start"].toObject();
        QCOMPARE(opts["template"].toString(), QString("1-1"));
        QCOMPARE(opts["no_notes"].toBool(), true);
    }

    void backendAsksAboutEveryMeeting() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["ask"] = {{"ok", true}, {"answer", QJsonObject{{"text", "- Na daily de 11/12"}}}};
        Backend backend(&core, &settings);
        backend.setAgent("claude");
        backend.recall("  quem cuida do banco?  ");
        const QJsonObject req = core.requests.last();
        QCOMPARE(req["scope"].toString(), QString("history"));
        QCOMPARE(req["text"].toString(), QString("quem cuida do banco?"));
        QVERIFY(backend.recalling());
        QTRY_COMPARE(backend.recallAnswer(), QString("- Na daily de 11/12"));
        QVERIFY(!backend.recalling());
        backend.clearRecall();
        QVERIFY(backend.recallQuestion().isEmpty());
    }

    void backendShowsWhoIsStillBeingTranscribed() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send({{"type", "meeting.start"}, {"meeting", QJsonObject{{"title", "x"}, {"dir", "/r/x"}}}});
        core.send({{"type", "audio.level"}, {"level", QJsonObject{{"speaker", "outros"}, {"rms", 8000}}}});
        QVERIFY(backend.pendingOthers());
        QVERIFY(!backend.pendingMe());
        core.send(utterance("outros", "Outros", "Tudo certo?", 1));
        QVERIFY2(!backend.pendingOthers(), "the sentence arrived, so nothing is pending for that speaker");
        core.send({{"type", "audio.level"}, {"level", QJsonObject{{"speaker", "voce"}, {"rms", 8000}}}});
        QVERIFY(backend.pendingMe());
        core.send({{"type", "meeting.stop"}});
        QVERIFY(!backend.pendingMe());
    }

    void backendTogglesTheCompactWindowFromTheSocket() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send({{"type", "ui.mini"}});
        QVERIFY(backend.mini());
        core.send({{"type", "ui.mini"}});
        QVERIFY(!backend.mini());
    }

    void transcriptMeasuresWhoTalked() {
        TranscriptModel m;
        QJsonObject me = utterance("voce", "Você", "um dois três quatro", 0);
        auto u = me["utterance"].toObject();
        u["end"] = 30;
        me["utterance"] = u;
        QJsonObject them = utterance("outros", "Outros", "Qual o prazo?", 30);
        u = them["utterance"].toObject();
        u["end"] = 40;
        them["utterance"] = u;
        m.apply(me);
        m.apply(them);
        m.apply({{"type", "question.detected"}, {"question", QJsonObject{{"id", 7}, {"speaker", "outros"}, {"text", "Qual o prazo?"}}}});
        QCOMPARE(m.meSeconds(), 30.0);
        QCOMPARE(m.othersSeconds(), 10.0);
        QCOMPARE(m.meWords(), 4);
        QCOMPARE(m.end(), 40.0);
        QCOMPARE(m.rowOfQuestion(7), 1);
        QCOMPARE(m.rowOfQuestion(8), -1);
    }

    void theNewestAnswerStaysFeatured() {
        AssistantModel m;
        m.apply({{"type", "question.detected"}, {"question", QJsonObject{{"id", 1}, {"text", "A?"}}}});
        QCOMPARE(m.featured(), 0);
        m.apply({{"type", "assist.answer"}, {"answer", QJsonObject{{"question_id", 1}, {"text", "a"}}}});
        m.apply({{"type", "question.detected"}, {"question", QJsonObject{{"id", 2}, {"text", "B?"}}}});
        QCOMPARE(m.featured(), 1);
        QCOMPARE(m.rowOf(2), 0);
        QCOMPARE(m.rowOf(0), -1);
    }

    void transcriptKnowsWhoSpoke() {
        TranscriptModel m;
        auto said = [&](const char *person, const char *label, double start, double end) {
            QJsonObject u{{"speaker", "outros"}, {"label", label}, {"text", "oi"}, {"start", start}, {"end", end}};
            if (*person)
                u["person"] = person;
            m.apply({{"type", "utterance"}, {"utterance", u}});
        };
        QSignalSpy people(&m, &TranscriptModel::peopleChanged);
        said("", "Outros", 0, 1);
        said("p2", "Ana", 1, 4);
        said("p1", "Pessoa 1", 4, 6);
        said("p2", "Ana", 6, 7);
        QVERIFY(people.count() >= 2);
        const QVariantList list = m.people();
        QCOMPARE(list.size(), 2);
        QCOMPARE(list[0].toMap()["id"].toString(), QString("p2"));
        QCOMPARE(list[0].toMap()["name"].toString(), QString("Ana"));
        QCOMPARE(list[0].toMap()["seconds"].toDouble(), 4.0);
        QVERIFY2(list[1].toMap()["name"].toString().isEmpty(), "\"Pessoa 1\" is the core's Portuguese placeholder; the window translates it");
        QCOMPARE(list[1].toMap()["number"].toInt(), 1);
        QCOMPARE(m.data(m.index(0), TranscriptModel::PersonIndexRole).toInt(), -1);
        QCOMPARE(m.data(m.index(2), TranscriptModel::PersonIndexRole).toInt(), 1);

        m.setName("p1", "Bruno");
        QCOMPARE(m.data(m.index(2), TranscriptModel::NameRole).toString(), QString("Bruno"));
        QVERIFY(m.plainText().contains("Bruno: oi"));
        m.setName("p2", "");
        QVERIFY2(m.data(m.index(1), TranscriptModel::NameRole).toString().isEmpty(), "clearing a name goes back to the number, even for a remembered voice");
        m.clear();
        QVERIFY(m.people().isEmpty());
    }

    void backendRenamesAPersonInTheMeetingShown() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        QJsonObject u{{"speaker", "outros"}, {"person", "p1"}, {"label", "Pessoa 1"}, {"text", "oi"}, {"start", 1}, {"end", 3}};
        core.replies["meeting"] = {{"v", 1}, {"ok", true}, {"events", QJsonArray{QJsonObject{{"type", "utterance"}, {"utterance", u}}}}, {"names", QJsonObject{{"p1", "Ana"}}}};
        core.replies["voices"] = {{"v", 1}, {"ok", true}, {"voices", QJsonObject{{"ready", true}, {"known", QJsonArray{"Ana"}}}}};
        Backend backend(&core, &settings);
        backend.openMeeting("/r/a");
        QTRY_COMPARE(backend.history()->people().size(), 1);
        QCOMPARE(backend.history()->people().first().toMap()["name"].toString(), QString("Ana"));
        QTRY_VERIFY(backend.voices()["ready"].toBool());

        backend.rename("/r/a", "p1", " Bia ");
        const QJsonObject sent = core.requests.last();
        QCOMPARE(sent["cmd"].toString(), QString("rename"));
        QCOMPARE(sent["dir"].toString(), QString("/r/a"));
        QCOMPARE(sent["person"].toString(), QString("p1"));
        QCOMPARE(sent["name"].toString(), QString("Bia"));
        QTRY_COMPARE(backend.history()->people().first().toMap()["name"].toString(), QString("Bia"));

        core.send({{"type", "person.named"}, {"meeting", QJsonObject{{"dir", "/r/a"}}}, {"person", QJsonObject{{"id", "p1"}, {"name", "Carla"}}}});
        QCOMPARE(backend.history()->people().first().toMap()["name"].toString(), QString("Carla"));
        core.send({{"type", "person.named"}, {"meeting", QJsonObject{{"dir", "/r/outra"}}}, {"person", QJsonObject{{"id", "p1"}, {"name", "Zé"}}}});
        QCOMPARE(backend.history()->people().first().toMap()["name"].toString(), QString("Carla"));

        QVERIFY(backend.separateVoices());
        backend.setSeparateVoices(false);
        backend.start("x");
        QCOMPARE(core.requests.last()["start"].toObject()["no_voices"].toBool(), true);
    }

    void backendFollowsTheEvents() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        Backend backend(&core, &settings);
        core.send({{"type", "soprin.connected"}});
        QVERIFY(backend.connected());
        core.send({{"type", "meeting.start"}, {"at", "2026-12-24T10:00:00Z"}, {"meeting", QJsonObject{{"title", "1:1"}, {"dir", "/r/1"}}}});
        QVERIFY(backend.recording());
        QCOMPARE(backend.dir(), QString("/r/1"));
        core.send(utterance("outros", "Outros", "Qual o prazo?", 3));
        core.send({{"type", "question.detected"}, {"question", QJsonObject{{"speaker", "outros"}, {"text", "Qual o prazo?"}}}});
        QCOMPARE(backend.transcript()->count(), 1);
        QCOMPARE(backend.questions(), 1);
        core.send({{"type", "audio.level"}, {"level", QJsonObject{{"speaker", "outros"}, {"rms", 5000}}}});
        QVERIFY(backend.othersLevel() > 0.5);
        QCOMPARE(backend.meLevel(), 0.0);
        QTRY_COMPARE(backend.othersLevel(), 0.0);
        backend.transcript()->setQuery("nada disso");
        QCOMPARE(backend.transcript()->count(), 0);
        backend.transcript()->setQuery("PRAZO");
        QCOMPARE(backend.transcript()->count(), 1);
        core.send({{"type", "chunk.error"}, {"error", QJsonObject{{"message", "sobrescrito"}}}});
        QCOMPARE(backend.error(), QString("sobrescrito"));
        core.requests.clear();
        core.send({{"type", "meeting.stop"}});
        QVERIFY(!backend.recording());
        QCOMPARE(core.commands(), QStringList{"meetings"});
        core.send({{"type", "soprin.disconnected"}});
        QVERIFY(!backend.connected());
    }

    void staleStatusDoesNotUndoAnEvent() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["status"] = {{"ok", true}, {"status", QJsonObject{{"recording", false}}}};
        Backend backend(&core, &settings);
        core.send({{"type", "meeting.start"}, {"meeting", QJsonObject{{"title", "x"}, {"dir", "/r/x"}}}});
        QTest::qWait(50);
        QVERIFY2(backend.recording(), "a status reply asked before meeting.start must not stop the recording");
    }

    void backendShowsTheRecorderError() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["start"] = {{"ok", false}, {"error", "já tem uma reunião gravando"}};
        Backend backend(&core, &settings);
        backend.start({});
        QTRY_COMPARE(backend.error(), QString("já tem uma reunião gravando"));
        QVERIFY(!backend.recording());
        QVERIFY(!backend.starting());
        backend.dismissError();
        QVERIFY(backend.error().isEmpty());
    }

    void backendJoinsAMeetingAlreadyRecording() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["status"] = {{"ok", true}, {"status", QJsonObject{{"recording", true}, {"title", "CLI"}, {"dir", "/r/cli"}, {"elapsed", 65}}}};
        core.replies["meeting"] = {{"ok", true}, {"events", QJsonArray{utterance("voce", "Você", "oi", 1), utterance("outros", "Outros", "olá", 2)}}};
        Backend backend(&core, &settings);
        QTRY_COMPARE(backend.transcript()->count(), 2);
        QVERIFY(backend.recording());
        QVERIFY(backend.elapsed() >= 65);
        QCOMPARE(core.requests.last()["dir"].toString(), QString("/r/cli"));
    }

    void backendOpensAMeetingFromHistory() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        FakeCore core;
        core.replies["meetings"] = {{"ok", true}, {"meetings", QJsonArray{QJsonObject{{"dir", "/r/a"}, {"title", "Planejamento"}, {"start", "2026-12-20T09:00:00Z"}, {"duration", 600}, {"lines", 4}},
                                                                           QJsonObject{{"dir", "/r/b"}, {"title", "Daily"}, {"start", "2026-12-19T09:00:00Z"}, {"duration", 300}, {"lines", 2}}}}};
        core.replies["meeting"] = {{"ok", true}, {"events", QJsonArray{
            QJsonObject{{"type", "meeting.start"}, {"at", "2026-12-20T09:00:00Z"}, {"t", 0}, {"meeting", QJsonObject{{"title", "Planejamento"}}}},
            utterance("outros", "Outros", "Vamos lá", 1),
            QJsonObject{{"type", "meeting.stop"}, {"t", 600}}}}};
        Backend backend(&core, &settings);
        QTRY_COMPARE(backend.meetings()->count(), 2);
        backend.meetings()->setQuery("dai");
        QCOMPARE(backend.meetings()->count(), 1);
        backend.openMeeting("/r/a");
        QTRY_COMPARE(backend.historyTitle(), QString("Planejamento"));
        QCOMPARE(backend.history()->count(), 1);
        QCOMPARE(backend.historyDuration(), 600.0);
        QVERIFY(backend.historyStart().isValid());
    }

    void demoStartsRecordingByItself() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        DemoCore core(true);
        Backend backend(&core, &settings);
        QTRY_VERIFY(backend.recording());
        QTRY_VERIFY(backend.transcript()->count() >= 6);
        QTRY_VERIFY(backend.questions() >= 2);
        QTest::qWait(300);
        QVERIFY(backend.recording());
        auto partialRows = [&] {
            const TranscriptModel &live = *qobject_cast<TranscriptModel *>(backend.transcript()->sourceModel());
            int n = 0;
            for (const auto &l : live.lines())
                n += l.kind == "partial";
            return n;
        };
        QTRY_VERIFY2_WITH_TIMEOUT(partialRows() == 1, "the demo writes the next line word by word, like Wispr Flow", 4000);
    }

    void appearanceSwitchesAndRemembers() {
        QTemporaryDir dir;
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        Theme theme(dir.path());
        {
            Appearance ui(&theme, &settings);
            QCOMPARE(ui.mode(), QString("system"));
            QCOMPARE(ui.bg(), theme.background());
            QCOMPARE(ui.accent(), theme.accent());
            QSignalSpy changed(&ui, &Appearance::changed);
            ui.setMode("light");
            QVERIFY(ui.light());
            QCOMPARE(changed.count(), 1);
            QVERIFY(ui.bg().lightnessF() > 0.9);
            QVERIFY(ui.text().lightnessF() < 0.3);
            QCOMPARE(ui.preview("dark")["bg"].value<QColor>(), QColor("#101219"));
            ui.setMode("nonsense");
            QCOMPARE(ui.mode(), QString("system"));
            ui.setMode("dark");
        }
        Appearance again(&theme, &settings);
        QCOMPARE(again.mode(), QString("dark"));
        QVERIFY(!again.light());
    }

    void themeFallsBack() {
        QTemporaryDir dir;
        Theme theme(dir.path());
        QCOMPARE(theme.accent(), QColor("#FFD60A"));
        QCOMPARE(theme.accentForeground(), QColor("black"));
        QVERIFY(!theme.light());
        QCOMPARE(theme.radius(), 0);
    }

    void themeReadsThePalette() {
        QTemporaryDir dir;
        QVERIFY(QDir(dir.path()).mkpath("theme"));
        QVERIFY(write(dir.path() + "/theme/colors.toml", "mode = \"light\"\n"
                                                         "theme_type = \"dark\"\n"
                                                         "accent = \"#112233\"\n"
                                                         "bg = #fafafa # paper\n"
                                                         "foreground = '#202020'\n"
                                                         "color1 = \"#aa0000\"\n"));

        Theme theme(dir.path());
        QCOMPARE(theme.accent(), QColor("#112233"));
        QCOMPARE(theme.accentForeground(), QColor("white"));
        QCOMPARE(theme.background(), QColor("#fafafa"));
        QCOMPARE(theme.foreground(), QColor("#202020"));
        QCOMPARE(theme.colors().value("red").value<QColor>(), QColor("#aa0000"));
        QVERIFY(theme.light());
    }

    void themeAsksHyprlandAgainOnlyWhenItReloads() {
        QTemporaryDir dir, hypr;
        const QString command = fakeHyprctl(hypr.path());
        QVERIFY(write(hypr.filePath("response.json"), "{\"int\":4}"));
        QLocalServer events;
        QVERIFY(events.listen(hypr.filePath("events.sock")));

        Theme theme(dir.path(), nullptr, command, events.fullServerName());
        QTRY_VERIFY(events.hasPendingConnections());
        QLocalSocket *hyprland = events.nextPendingConnection();
        QTRY_COMPARE(lines(hypr.filePath("calls")), 2);
        QTRY_COMPARE(theme.radius(), 4);

        QVERIFY(write(hypr.filePath("response.json"), "{\"int\":10}"));
        QTest::qWait(300);
        QCOMPARE(lines(hypr.filePath("calls")), 2);
        hyprland->write("activewindow>>kitty,~\nconfigrel");
        hyprland->flush();
        QTest::qWait(100);
        QCOMPARE(lines(hypr.filePath("calls")), 2);
        hyprland->write("oaded>>\n");
        QTRY_COMPARE(theme.radius(), 10);
        QCOMPARE(lines(hypr.filePath("calls")), 3);
    }

    void themeReachesHyprlandOnceItListens() {
        QTemporaryDir dir, hypr;
        const QString command = fakeHyprctl(hypr.path());
        QVERIFY(write(hypr.filePath("response.json"), "{\"int\":4}"));
        Theme theme(dir.path(), nullptr, command, hypr.filePath("events.sock"));
        QTRY_COMPARE(theme.radius(), 4);

        QVERIFY(write(hypr.filePath("response.json"), "{\"int\":8}"));
        QLocalServer events;
        QVERIFY(events.listen(hypr.filePath("events.sock")));
        QTRY_VERIFY_WITH_TIMEOUT(events.hasPendingConnections(), 5000);
        QTRY_COMPARE(theme.radius(), 8);
    }

    void translatorFallsBackToEnglish() {
        QTemporaryDir dir;
        Translator translator(dir.path() + "/language", dir.path());
        QCOMPARE(translator.language(), QString("en"));
        QVERIFY(translator.translate("Main", "Save").isNull());
    }

    void translatorFollowsTheLanguageFile() {
        QTemporaryDir dir;
        QVERIFY(write(dir.path() + "/language", "pt-BR\n"));
        QVERIFY(write(dir.path() + "/pt.json", R"({"Save": "Guardar", "Open": "Abrir"})"));
        QVERIFY(write(dir.path() + "/pt-BR.json", R"({"Save": "Salvar"})"));

        Translator translator(dir.path() + "/language", dir.path());
        QCOMPARE(translator.language(), QString("pt-BR"));
        QCOMPARE(translator.translate("Main", "Save"), QString("Salvar"));
        QCOMPARE(translator.translate("Main", "Open"), QString("Abrir"));
        QVERIFY(translator.translate("Main", "Quit").isNull());
    }

    void translatorSeesAFirstPick() {
        QTemporaryDir dir;
        QVERIFY(write(dir.path() + "/da.json", R"({"Save": "Gem"})"));
        Translator translator(dir.path() + "/omarchy/language", dir.path());
        QVERIFY(QDir(dir.path()).mkpath("omarchy"));
        QVERIFY(write(dir.path() + "/omarchy/language", "da\n"));
        QTRY_COMPARE(translator.translate("Main", "Save"), QString("Gem"));
    }

    void translatorPicksPluralForms() {
        QTemporaryDir dir;
        QVERIFY(write(dir.path() + "/language", "ru\n"));
        QVERIFY(write(dir.path() + "/en.json", R"({"%n clips": {"one": "%n clip", "other": "%n clips"},
                                                   "%n files": {"one": "%n file", "other": "%n files"}})"));
        QVERIFY(write(dir.path() + "/ru.json", R"({"%n clips": {"one": "%n клип", "few": "%n клипа", "many": "%n клипов", "other": "%n клипа"}})"));

        Translator translator(dir.path() + "/language", dir.path());
        QCOMPARE(translator.translate("Main", "%n clips", nullptr, 21), QString("%n клип"));
        QCOMPARE(translator.translate("Main", "%n clips", nullptr, 22), QString("%n клипа"));
        QCOMPARE(translator.translate("Main", "%n clips", nullptr, 25), QString("%n клипов"));
        QCOMPARE(translator.translate("Main", "%n files", nullptr, 21), QString("%n files"));
    }

    void englishCatalogListsEveryString() {
        const QString sources = QFileInfo(QFINDTESTDATA("../src/Main.qml")).absolutePath();
        QStringList problems;
        const QMap<QString, bool> used = translatables(sources, &problems);
        const QJsonObject english = readCatalog(sources + "/i18n/en.json");
        for (auto it = used.begin(); it != used.end(); ++it) {
            const QJsonValue value = english.value(it.key());
            if (value.isUndefined())
                problems << "missing from en.json: " + it.key();
            else if (it.value() && (value.toObject().keys() != QStringList{"one", "other"}
                                    || value.toObject().value("other").toString() != it.key()))
                problems << "counted, so needs its one and other forms: " + it.key();
            else if (!it.value() && value.toString() != it.key())
                problems << "should be itself: " + it.key();
        }
        for (const QString &key : english.keys())
            if (!used.contains(key))
                problems << "in en.json but no source translates it: " + key;
        QVERIFY2(problems.isEmpty(), qPrintable(problems.join('\n')));
    }

    void catalogsMatchTheEnglishOne() {
        const QString folder = QFileInfo(QFINDTESTDATA("../src/i18n/en.json")).absolutePath();
        const QJsonObject english = readCatalog(folder + "/en.json");
        QStringList problems;
        for (const QFileInfo &file : QDir(folder).entryInfoList({"*.json"}, QDir::Files)) {
            const QString code = file.completeBaseName();
            const QJsonObject catalog = readCatalog(file.filePath());
            if (catalog.isEmpty())
                problems << code + ": not a JSON object, or empty";
            QSet<QString> categories{"other", Translator::pluralCategory(code, 1000000)};
            for (long long n = 0; n <= 1000; ++n)
                categories << Translator::pluralCategory(code, n);
            for (auto it = catalog.begin(); it != catalog.end(); ++it) {
                const QString where = code + ": " + it.key() + ": ";
                const QJsonValue source = english.value(it.key());
                if (source.isUndefined()) {
                    problems << where + "not in en.json";
                } else if (source.isString()) {
                    if (!it.value().isString() || it.value().toString().isEmpty())
                        problems << where + "needs a translation";
                    else if (placeholders(it.value().toString()) != placeholders(it.key()))
                        problems << where + "has other placeholders than the English";
                } else {
                    const QJsonObject forms = it.value().toObject();
                    const QStringList wanted = placeholders(source.toObject().value("other").toString());
                    for (const QString &category : categories)
                        if (forms.value(category).toString().isEmpty())
                            problems << where + "needs its " + category + " form";
                    for (auto form = forms.begin(); form != forms.end(); ++form) {
                        const QStringList has = placeholders(form.value().toString());
                        QStringList needed = wanted;
                        if (form.key() != "other")
                            needed.removeIf([&](const QString &p) { return p.endsWith('n') && !has.contains(p); });
                        if (has != needed)
                            problems << where + form.key() + " has other placeholders than the English";
                    }
                }
            }
        }
        QVERIFY2(problems.isEmpty(), qPrintable(problems.join('\n')));
    }

    void windowRecordsAndNavigates() {
        QTemporaryDir dir;
        Translator translator(dir.path() + "/language");
        QCoreApplication::installTranslator(&translator);
        Theme theme(dir.path());
        QSettings settings(dir.filePath("s.ini"), QSettings::IniFormat);
        Appearance ui(&theme, &settings);
        DemoCore core(false);
        Backend backend(&core, &settings);

        QQmlApplicationEngine engine;
        QStringList warnings;
        connect(&engine, &QQmlEngine::warnings, this, [&](const QList<QQmlError> &errors) {
            for (const auto &error : errors)
                warnings << error.toString();
        });
        engine.rootContext()->setContextProperty("translator", &translator);
        engine.rootContext()->setContextProperty("theme", &theme);
        engine.rootContext()->setContextProperty("ui", &ui);
        engine.rootContext()->setContextProperty("backend", &backend);
        engine.load(QUrl("qrc:/Main.qml"));
        QVERIFY(!engine.rootObjects().isEmpty());
        auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().first());
        QVERIFY(window);
        QVERIFY(QTest::qWaitForWindowExposed(window));
        window->requestActivate();
        QVERIFY(QTest::qWaitForWindowActive(window));
        QTRY_VERIFY(backend.connected());
        QTRY_COMPARE(backend.meetings()->count(), 5);

        auto *title = item(window->contentItem(), "titleField");
        QVERIFY(title);
        title->forceActiveFocus();
        for (const char c : QByteArray("Kickoff"))
            QTest::keyClick(window, c);
        QTest::keyClick(window, Qt::Key_Space);
        QVERIFY(!backend.recording());
        auto *contextField = item(window->contentItem(), "contextField");
        QVERIFY(contextField);
        QVERIFY(contextField->isVisible());
        contextField->forceActiveFocus();
        for (const char c : QByteArray("Pauta Q3"))
            QTest::keyClick(window, c);
        QVERIFY2(!backend.recording(), "Space typed in the context field started the recording");
        QVERIFY2(!window->findChild<QObject *>("confirmQuit")->property("opened").toBool(), "Q typed in the context field opened the quit dialog");
        QCOMPARE(contextField->property("text").toString(), QString("Pauta Q3"));
        title->forceActiveFocus();
        QTest::keyClick(window, Qt::Key_Return);
        QTRY_VERIFY(backend.recording());
        QCOMPARE(backend.title(), QString("Kickoff"));
        QCOMPARE(item(window->contentItem(), "liveTitle")->property("text").toString(), QString("Kickoff"));
        QTRY_VERIFY(backend.transcript()->count() >= 1);
        QQuickItem *speaker = nullptr;
        QTRY_VERIFY2((speaker = item(window->contentItem(), "speakerName")), "the first transcript line never showed up");
        QVERIFY2(speaker->property("text").toString() == "Others",
                 "the core writes \"Outros\" in its events; the window names speakers by their id, in the window's language");

        QCOMPARE(backend.meetingAgent(), QString("claude"));
        auto *panel = item(window->contentItem(), "assistantPanel");
        QVERIFY(panel);
        QTRY_VERIFY(panel->isVisible());
        auto *askField = item(window->contentItem(), "askField");
        QVERIFY(askField);
        QTest::keyClick(window, 'k', Qt::ControlModifier);
        QTRY_VERIFY(askField->hasActiveFocus());
        for (const char c : QByteArray("Qual a pauta"))
            QTest::keyClick(window, c);
        QVERIFY2(backend.recording(), "Space typed in the ask field stopped the recording");
        QVERIFY2(!window->findChild<QObject *>("confirmQuit")->property("opened").toBool(), "Q typed in the ask field opened the quit dialog");
        QCOMPARE(askField->property("text").toString(), QString("Qual a pauta"));
        QTest::keyClick(window, Qt::Key_Return);
        QTRY_COMPARE(backend.assistant()->count(), 1);
        QCOMPARE(backend.assistant()->cards().first().question, QString("Qual a pauta"));
        QCOMPARE(askField->property("text").toString(), QString());
        QTRY_COMPARE(backend.assistant()->cards().first().state, QString("answered"));
        QTest::keyClick(window, Qt::Key_Escape);
        QVERIFY(!askField->hasActiveFocus());

        auto *confirm = window->findChild<QObject *>("confirmQuit");
        QVERIFY(confirm);
        QVERIFY2(!window->property("typing").toBool(), "the title field keeps the keyboard after recording starts, so Space and Q stop working");
        QTest::keyClick(window, Qt::Key_Q);
        QTRY_VERIFY(confirm->property("opened").toBool());
        QTest::keyClick(window, Qt::Key_Escape);
        QTRY_VERIFY(!confirm->property("visible").toBool());
        QVERIFY(backend.recording());

        QTest::keyClick(window, Qt::Key_S);
        QTRY_VERIFY(item(window->contentItem(), "summaryView")->isVisible());
        QTest::keyClick(window, Qt::Key_S);
        QTRY_VERIFY(!item(window->contentItem(), "summaryView")->isVisible());
        QVERIFY2(!item(window->contentItem(), "navLive")->property("text").toString().isEmpty(), "the nav keeps its label for the tooltip");
        QCOMPARE(item(window->contentItem(), "sidebar")->property("width").toReal() < 120, true);
        QTest::keyClick(window, Qt::Key_M);
        QTRY_VERIFY(backend.mini());
        QQuickWindow *mini = nullptr;
        for (QWindow *w : QGuiApplication::topLevelWindows())
            if (w->objectName() == "miniWindow")
                mini = qobject_cast<QQuickWindow *>(w);
        QVERIFY(mini);
        QTRY_VERIFY(mini->isVisible());
        QTRY_VERIFY(!item(mini->contentItem(), "miniAnswer")->property("text").toString().isEmpty());
        backend.setMini(false);
        QTRY_VERIFY(!mini->isVisible());
        window->requestActivate();
        QVERIFY(QTest::qWaitForWindowActive(window));

        QTest::keyClick(window, Qt::Key_Space);
        QTRY_VERIFY(!backend.recording());
        QCOMPARE(contextField->property("text").toString(), QString());

        QTest::keyClick(window, '2', Qt::ControlModifier);
        auto *list = item(window->contentItem(), "meetingList");
        QVERIFY(list);
        QTRY_VERIFY(list->isVisible());
        QTRY_COMPARE(backend.historyDir(), QString("/demo/Revisão da sprint 41"));
        backend.openMeeting("/demo/1:1 com a Marina");
        QTRY_COMPARE(item(window->contentItem(), "historyTitle")->property("text").toString(), QString("1:1 com a Marina"));

        QTest::keyClick(window, Qt::Key_T);
        QQuickItem *person = nullptr;
        QTRY_VERIFY((person = item(window->contentItem(), "person_p2")) && person->isVisible());
        QCOMPARE(backend.history()->people().first().toMap()["name"].toString(), QString("Marina"));
        QTest::mouseClick(window, Qt::LeftButton, {}, person->mapToScene(QPointF(person->width() / 2, person->height() / 2)).toPoint());
        auto *rename = window->findChild<QObject *>("historyRename");
        QVERIFY(rename);
        QTRY_VERIFY(rename->property("opened").toBool());
        for (const char c : QByteArray("Bia"))
            QTest::keyClick(window, c);
        QTest::keyClick(window, Qt::Key_Return);
        QTRY_VERIFY(!rename->property("visible").toBool());
        QTRY_COMPARE(backend.history()->people().at(1).toMap()["name"].toString(), QString("Bia"));
        QTRY_VERIFY(backend.voices()["known"].toStringList().contains("Bia"));

        QTest::keyClick(window, 't', Qt::ControlModifier);
        QCOMPARE(ui.mode(), QString("light"));
        QTest::keyClick(window, '3', Qt::ControlModifier);
        auto *dark = item(window->contentItem(), "appearance-dark");
        QVERIFY(dark);
        QTRY_VERIFY(dark->isVisible());
        QVERIFY2(QTest::qWaitFor([&] { return dark->width() > 150; }),
                 "the settings page is still laying out; a click now lands on whatever moves under it");
        QTest::mouseClick(window, Qt::LeftButton, {}, dark->mapToScene(QPointF(dark->width() / 2, dark->height() / 2)).toPoint());
        QCOMPARE(ui.mode(), QString("dark"));

        auto *help = window->findChild<QObject *>("help");
        QTest::keyClick(window, '?');
        QTRY_VERIFY(help->property("opened").toBool());
        QTest::keyClick(window, Qt::Key_Escape);
        QTRY_VERIFY(!help->property("visible").toBool());

        QTRY_VERIFY(item(window->contentItem(), "agentAction-copilot"));
        auto *signIn = item(window->contentItem(), "agentAction-copilot");
        QTRY_COMPARE(signIn->property("text").toString(), QString("Sign in"));
        auto *profile = item(window->contentItem(), "profileField");
        QVERIFY(profile);
        profile->forceActiveFocus();
        QVERIFY2(window->property("typing").toBool(), "a TextArea is typing too, or Q and Space fire while the user writes paths");
        QTest::keyClick(window, Qt::Key_Q);
        QVERIFY(!confirm->property("opened").toBool());
        window->contentItem()->forceActiveFocus();
        scrollTo(signIn);
        QTest::mouseClick(window, Qt::LeftButton, {}, signIn->mapToScene(QPointF(signIn->width() / 2, signIn->height() / 2)).toPoint());
        QCOMPARE(backend.waitingFor(), QString("copilot"));
        QTRY_VERIFY(backend.waitingFor().isEmpty());
        QTRY_VERIFY(!signIn->isVisible());

        QVERIFY2(warnings.isEmpty(), qPrintable(warnings.join('\n')));
        QCoreApplication::removeTranslator(&translator);
    }
};

QTEST_MAIN(SoprinTests)
#include "soprin_tests.moc"
