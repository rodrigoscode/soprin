#include "democore.h"

#include <QRandomGenerator>
#include <array>
#include <cmath>

struct DemoLine {
    const char *speaker;
    const char *text;
    const char *answer;
};

struct DemoScript {
    std::array<DemoLine, 8> lines;
    const char *summary;
    const char *you, *others, *untitled, *autoTitle, *noAssistant, *busy;
    std::array<const char *, 5> past;
};

namespace {

const DemoScript portuguese{
    {{{"outros", "Bom dia, pessoal. Vamos começar pela revisão da sprint.", nullptr},
      {"voce", "Bom dia! Fechamos o fluxo de pagamento e a tela de onboarding.", nullptr},
      {"outros", "Ótimo. E os testes de carga, já rodaram no ambiente novo?",
       "- **Sim**, rodaram ontem à noite no ambiente novo\n- Aguentou **3 mil requisições por segundo** sem erro\n- Ofereça mandar o relatório com os gráficos"},
      {"voce", "Rodaram ontem à noite, aguentou três mil requisições por segundo.", nullptr},
      {"outros", "Perfeito. Qual é o próximo risco que você enxerga para o lançamento?",
       "- O maior risco é a **migração do banco**\n- Proponha um **ensaio com uma cópia de produção**\n- Cite o plano de **rollback** como rede de segurança"},
      {"voce", "A migração do banco. Quero ensaiar com uma cópia de produção antes.", nullptr},
      {"outros", "Faz sentido. Pode me mandar o plano de rollback até sexta?",
       "- Confirme: **mando até sexta**\n- Inclua os **tempos estimados** de cada etapa\n- Sugira revisar juntos na segunda"},
      {"voce", "Mando sim, com os tempos estimados de cada etapa.", nullptr}}},
    "- Até agora: sprint revisada e **testes de carga ok**\n- Risco principal: **migração do banco**\n- Pendência sua: **plano de rollback até sexta**",
    "Você",
    "Outros",
    "Reunião de demonstração",
    "Revisão da sprint 42",
    "reunião sem assistente: escolha um agente de IA antes de começar a gravar",
    "já tem uma reunião gravando",
    {"Revisão da sprint 41", "Entrevista: engenharia de dados", "1:1 com a Marina", "Planejamento do trimestre", "Daily do time de pagamentos"},
};

const DemoScript english{
    {{{"outros", "Morning, everyone. Let's start with the sprint review.", nullptr},
      {"voce", "Morning! We shipped the checkout flow and the onboarding screen.", nullptr},
      {"outros", "Great. Did the load tests run on the new environment yet?",
       "- **Yes**, they ran last night on the new environment\n- It held **3,000 requests per second** with no errors\n- Offer to send the report with the charts"},
      {"voce", "They ran last night, it held three thousand requests per second.", nullptr},
      {"outros", "Perfect. What's the next risk you see for the launch?",
       "- The biggest risk is the **database migration**\n- Propose a **dry run on a copy of production**\n- Mention the **rollback plan** as the safety net"},
      {"voce", "The database migration. I want a dry run on a copy of production first.", nullptr},
      {"outros", "Makes sense. Can you send me the rollback plan by Friday?",
       "- Confirm: **I'll send it by Friday**\n- Include the **estimated time** for each step\n- Suggest going over it together on Monday"},
      {"voce", "Sure, with the estimated time for each step.", nullptr}}},
    "- So far: sprint reviewed and **load tests passed**\n- Main risk: **database migration**\n- On you: **rollback plan by Friday**",
    "You",
    "Others",
    "Demo meeting",
    "Sprint 42 review",
    "no assistant in this meeting: pick an AI agent before you start recording",
    "a meeting is already recording",
    {"Sprint 41 review", "Interview: data engineering", "1:1 with Marina", "Quarterly planning", "Payments team standup"},
};

const DemoScript &scriptFor(const QString &language) { return language.startsWith("pt") ? portuguese : english; }

enum AgentState { Missing, LoggedOut, LoggedIn };

const struct {
    const char *name, *label, *detail;
} demoAgents[] = {{"claude", "Claude", "assinatura max"}, {"codex", "Codex", "Logged in using ChatGPT"},
                  {"copilot", "GitHub Copilot", "@voce"},     {"grok", "Grok", "voce@exemplo.com"}};

}

DemoCore::DemoCore(bool recording, const QString &language, QObject *parent)
    : Core(parent), m_script(scriptFor(language)), m_autoStart(recording), m_start(QDateTime::currentDateTimeUtc().addDays(-7)),
      m_agentState{{"claude", LoggedIn}, {"codex", LoggedIn}, {"copilot", LoggedOut}, {"grok", Missing}} {
    m_lines.setInterval(2600);
    connect(&m_lines, &QTimer::timeout, this, &DemoCore::step);
    m_levels.setInterval(110);
    connect(&m_levels, &QTimer::timeout, this, [this] {
        auto *rng = QRandomGenerator::global();
        const bool meTalking = m_next < int(m_script.lines.size()) && qstrcmp(m_script.lines[m_next].speaker, "voce") == 0;
        for (const char *sp : {"voce", "outros"}) {
            const bool talking = (qstrcmp(sp, "voce") == 0) == meTalking;
            const double rms = talking ? 1500 + rng->bounded(6000) : 40 + rng->bounded(120);
            QJsonObject e = event("audio.level", m_t);
            e["level"] = QJsonObject{{"speaker", sp}, {"rms", rms}};
            emit Core::event(e);
        }
    });
}

QString DemoCore::label(const char *speaker) const {
    return QString::fromUtf8(qstrcmp(speaker, "voce") == 0 ? m_script.you : m_script.others);
}

QString DemoCore::answerFor(const QString &question) const {
    for (const DemoLine &l : m_script.lines)
        if (l.answer && question == QString::fromUtf8(l.text))
            return QString::fromUtf8(l.answer);
    return QString::fromUtf8(m_script.summary);
}

QJsonObject DemoCore::event(const QString &type, double t) const {
    return {{"v", 1}, {"type", type}, {"at", m_start.addMSecs(qint64(t * 1000)).toString(Qt::ISODateWithMs)}, {"t", t}};
}

QJsonArray DemoCore::agents() const {
    QJsonArray out;
    for (const auto &a : demoAgents) {
        const int state = m_agentState.value(a.name);
        QJsonObject info{{"name", a.name}, {"label", a.label}, {"installed", state != Missing}, {"logged_in", state == LoggedIn},
                         {"can_logout", qstrcmp(a.name, "copilot") != 0}, {"installable", true}};
        if (state == LoggedIn)
            info["detail"] = a.detail;
        out.append(info);
    }
    return out;
}

void DemoCore::runInTerminal(const QStringList &soprinhoArgs, Done done) {
    const QString name = soprinhoArgs.value(soprinhoArgs.size() - 1);
    QTimer::singleShot(900, this, [this, name, verb = soprinhoArgs.value(1), done] {
        m_agentState[name] = verb == "install" ? LoggedOut : LoggedIn;
        done({});
    });
}

void DemoCore::think(int id, const QString &question, int delayMs) {
    QTimer::singleShot(delayMs, this, [this, id, question] {
        if (!m_recording)
            return;
        QJsonObject s = event("assist.start", m_t);
        s["question"] = QJsonObject{{"id", id}, {"speaker", id ? "outros" : "voce"}, {"label", id ? m_script.others : m_script.you}, {"text", question}};
        m_events.append(s);
        emit Core::event(s);
        QTimer::singleShot(2400, this, [this, id, question] { reply(id, question); });
    });
}

void DemoCore::reply(int id, const QString &question) {
    if (!m_recording)
        return;
    QJsonObject a = event("assist.answer", m_t);
    a["answer"] = QJsonObject{{"question_id", id}, {"question", question}, {"text", answerFor(question)}, {"agent", m_agent},
                              {"mode", "reuniao"}, {"latency_ms", 2400}};
    m_events.append(a);
    emit Core::event(a);
}

void DemoCore::subscribe() {
    QTimer::singleShot(0, this, [this] {
        emit Core::event({{"type", "soprinho.connected"}});
        if (m_autoStart) {
            m_agent = "claude";
            m_auto = false;
            beginMeeting(m_script.autoTitle);
            for (int i = 0; i < 6; ++i)
                step();
            const auto first = m_questions.value(0);
            QJsonObject s = event("assist.start", m_t);
            s["question"] = QJsonObject{{"id", first.first}, {"speaker", "outros"}, {"label", m_script.others}, {"text", first.second}};
            emit Core::event(s);
            reply(first.first, first.second);
            m_auto = true;
            think(m_questions.value(1).first, m_questions.value(1).second, 0);
        }
    });
}

void DemoCore::beginMeeting(const QString &title) {
    m_recording = true;
    m_title = title.isEmpty() ? QString::fromUtf8(m_script.untitled) : title;
    m_start = QDateTime::currentDateTimeUtc().addSecs(-754);
    m_next = 0;
    m_t = 3;
    m_events = {};
    QJsonObject e = event("meeting.start", 0);
    QJsonObject meeting{{"title", m_title}, {"dir", "/demo/" + m_title}};
    if (!m_agent.isEmpty()) {
        meeting["agent"] = m_agent;
        meeting["mode"] = "reuniao";
    }
    e["meeting"] = meeting;
    m_questions.clear();
    m_events.append(e);
    emit Core::event(e);
    m_lines.start();
    m_levels.start();
}

void DemoCore::step() {
    if (m_next >= int(m_script.lines.size())) {
        m_lines.stop();
        return;
    }
    const DemoLine &l = m_script.lines[m_next++];
    const double start = m_t;
    m_t += 4 + std::strlen(l.text) / 18.0;
    QJsonObject u = event("utterance", m_t);
    u["utterance"] = QJsonObject{{"speaker", l.speaker}, {"label", label(l.speaker)}, {"start", start}, {"end", m_t}, {"text", l.text}};
    m_events.append(u);
    emit Core::event(u);
    if (l.answer) {
        QJsonObject q = event("question.detected", m_t);
        q["question"] = QJsonObject{{"id", m_next}, {"speaker", l.speaker}, {"label", label(l.speaker)}, {"text", l.text}};
        m_events.append(q);
        emit Core::event(q);
        m_questions.append({m_next, l.text});
        if (!m_agent.isEmpty() && m_auto)
            think(m_next, l.text, 700);
    }
}

void DemoCore::stopMeeting() {
    m_lines.stop();
    m_levels.stop();
    m_recording = false;
    QJsonObject e = event("meeting.stop", m_t);
    e["meeting"] = QJsonObject{{"title", m_title}, {"dir", "/demo/" + m_title}, {"duration", m_t}};
    emit Core::event(e);
}

void DemoCore::request(const QJsonObject &request, Reply reply) {
    const QString cmd = request["cmd"].toString();
    QJsonObject r{{"v", 1}, {"ok", true}};
    if (cmd == "start") {
        if (m_recording) {
            r = {{"v", 1}, {"ok", false}, {"error", m_script.busy}};
        } else {
            const QJsonObject opts = request["start"].toObject();
            const QString wanted = opts["agent"].toString();
            m_agent = m_agentState.value(wanted) == LoggedIn ? wanted : QString();
            m_auto = !opts["manual"].toBool();
            beginMeeting(opts["title"].toString());
        }
    } else if (cmd == "stop") {
        stopMeeting();
    } else if (cmd == "meetings") {
        const QDateTime now = QDateTime::currentDateTimeUtc();
        const struct {
            int daysAgo, minutes, lines;
        } past[] = {{7, 38, 112}, {9, 52, 164}, {12, 27, 71}, {16, 84, 249}, {17, 14, 39}};
        QJsonArray list;
        for (int i = 0; i < int(std::size(past)); ++i) {
            const auto &p = past[i];
            const QString title = QString::fromUtf8(m_script.past[i]);
            list.append(QJsonObject{{"dir", QStringLiteral("/demo/%1").arg(title)},
                                    {"title", title},
                                    {"start", now.addDays(-p.daysAgo).toString(Qt::ISODateWithMs)},
                                    {"duration", p.minutes * 60},
                                    {"lines", p.lines}});
        }
        r["meetings"] = list;
    } else if (cmd == "meeting") {
        QJsonArray evs;
        QJsonObject s = event("meeting.start", 0);
        s["meeting"] = QJsonObject{{"title", request["dir"].toString().section('/', -1)}, {"dir", request["dir"].toString()}};
        evs.append(s);
        double t = 2;
        int id = 0;
        for (const DemoLine &l : m_script.lines) {
            const double start = t;
            t += 4 + std::strlen(l.text) / 18.0;
            QJsonObject u = event("utterance", t);
            u["utterance"] = QJsonObject{{"speaker", l.speaker}, {"label", label(l.speaker)}, {"start", start}, {"end", t}, {"text", l.text}};
            evs.append(u);
            if (l.answer) {
                QJsonObject q = event("question.detected", t);
                q["question"] = QJsonObject{{"id", ++id}, {"speaker", l.speaker}, {"label", label(l.speaker)}, {"text", l.text}};
                evs.append(q);
            }
        }
        r["events"] = evs;
    } else if (cmd == "agents") {
        r["agents"] = agents();
    } else if (cmd == "logout") {
        m_agentState[request["agent"].toString()] = LoggedOut;
    } else if (cmd == "answer" || cmd == "ask") {
        if (!m_recording || m_agent.isEmpty()) {
            r = {{"v", 1}, {"ok", false}, {"error", m_script.noAssistant}};
        } else if (cmd == "ask") {
            think(0, request["text"].toString(), 0);
        } else {
            const int id = request["question_id"].toInt();
            for (auto it = m_questions.crbegin(); it != m_questions.crend(); ++it)
                if (id == 0 || it->first == id) {
                    think(it->first, it->second, 0);
                    r["question"] = QJsonObject{{"id", it->first}, {"text", it->second}};
                    break;
                }
        }
    } else if (cmd == "status") {
        r["status"] = QJsonObject{{"v", 1}, {"recording", m_recording}, {"title", m_title}, {"dir", "/demo/" + m_title},
                                  {"elapsed", m_recording ? double(m_start.secsTo(QDateTime::currentDateTimeUtc())) : 0.0},
                                  {"agent", m_agent}, {"mode", m_agent.isEmpty() ? "" : "reuniao"}};
    }
    QTimer::singleShot(0, this, [reply, r] { reply(r); });
}
