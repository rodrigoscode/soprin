#include "assistantmodel.h"

#include <QRegularExpression>
#include <QStringList>

QVariant AssistantModel::data(const QModelIndex &index, int role) const {
    if (!index.isValid() || index.row() >= m_cards.size())
        return {};
    const Card &c = m_cards[index.row()];
    switch (role) {
    case IdRole: return c.id;
    case QuestionRole: return c.question;
    case AnswerRole: return c.answer;
    case HtmlRole: return html(c.answer);
    case AgentRole: return c.agent;
    case StateRole: return c.state;
    case ErrorRole: return c.error;
    case LatencyRole: return c.latency;
    case TimeRole: return c.t;
    case MineRole: return c.mine;
    }
    return {};
}

QHash<int, QByteArray> AssistantModel::roleNames() const {
    return {{IdRole, "questionId"}, {QuestionRole, "question"}, {AnswerRole, "answer"}, {HtmlRole, "html"},
            {AgentRole, "agent"},   {StateRole, "phase"},       {ErrorRole, "error"},   {LatencyRole, "latency"},
            {TimeRole, "time"},     {MineRole, "mine"}};
}

int AssistantModel::thinking() const {
    int n = 0;
    for (const Card &c : m_cards)
        n += c.state == "thinking";
    return n;
}

// WHY: the newest answer is what the user glances at; questions still waiting above it must not push it out of view.
int AssistantModel::featured() const {
    for (int i = 0; i < m_cards.size(); ++i)
        if (m_cards[i].state == "answered")
            return i;
    return 0;
}

int AssistantModel::find(int id) const {
    for (int i = 0; i < m_cards.size(); ++i)
        if (!m_cards[i].mine && m_cards[i].id == id)
            return i;
    return -1;
}

int AssistantModel::oldestOwnThinking(const QString &question) const {
    for (int i = int(m_cards.size()) - 1; i >= 0; --i) {
        const Card &c = m_cards[i];
        if (c.mine && c.state == "thinking" && (question.isEmpty() || c.question == question))
            return i;
    }
    return -1;
}

int AssistantModel::prepend(const Card &card) {
    beginInsertRows({}, 0, 0);
    m_cards.prepend(card);
    endInsertRows();
    emit countChanged();
    emit thinkingChanged();
    return 0;
}

void AssistantModel::changed(int row) {
    const QModelIndex at = index(row);
    emit dataChanged(at, at);
    emit thinkingChanged();
}

bool AssistantModel::apply(const QJsonObject &event) {
    const QString type = event["type"].toString();
    const double t = event["t"].toDouble();
    if (type == "question.detected") {
        const QJsonObject q = event["question"].toObject();
        if (find(q["id"].toInt()) >= 0)
            return true;
        prepend({q["id"].toInt(), q["text"].toString(), {}, {}, "detected", {}, 0, t, false});
        return true;
    }
    if (type == "assist.start") {
        const QJsonObject q = event["question"].toObject();
        const int id = q["id"].toInt();
        int row = id > 0 ? find(id) : -1;
        if (row < 0)
            row = prepend({id, q["text"].toString(), {}, {}, "thinking", {}, 0, t, id == 0});
        Card &c = m_cards[row];
        c.state = "thinking";
        c.error.clear();
        changed(row);
        return true;
    }
    if (type == "assist.answer") {
        const QJsonObject a = event["answer"].toObject();
        const int id = a["question_id"].toInt();
        int row = id > 0 ? find(id) : oldestOwnThinking(a["question"].toString());
        if (row < 0)
            row = prepend({id, a["question"].toString(), {}, {}, {}, {}, 0, t, id == 0});
        Card &c = m_cards[row];
        if (const QString rewritten = a["question"].toString(); !rewritten.isEmpty())
            c.question = rewritten;
        c.answer = a["text"].toString();
        c.agent = a["agent"].toString();
        c.latency = qint64(a["latency_ms"].toDouble());
        c.state = "answered";
        c.error.clear();
        changed(row);
        return true;
    }
    if (type == "assist.dismissed") {
        const int row = find(event["question"].toObject()["id"].toInt());
        if (row < 0)
            return true;
        beginRemoveRows({}, row, row);
        m_cards.removeAt(row);
        endRemoveRows();
        emit countChanged();
        emit thinkingChanged();
        return true;
    }
    if (type == "assist.error") {
        const QJsonObject e = event["error"].toObject();
        const int id = e["question_id"].toInt();
        const int row = id > 0 ? find(id) : oldestOwnThinking({});
        if (row < 0)
            return false;
        m_cards[row].state = "failed";
        m_cards[row].error = e["message"].toString();
        changed(row);
        return true;
    }
    return false;
}

void AssistantModel::clear() {
    if (m_cards.isEmpty())
        return;
    beginResetModel();
    m_cards.clear();
    endResetModel();
    emit countChanged();
    emit thinkingChanged();
}

QString AssistantModel::plainText() const {
    QStringList out;
    for (auto it = m_cards.crbegin(); it != m_cards.crend(); ++it) {
        if (it->answer.isEmpty())
            continue;
        out << QStringLiteral("> %1\n%2").arg(it->question, it->answer);
    }
    return out.join("\n\n");
}

QString AssistantModel::html(const QString &text) {
    static const QRegularExpression bold("\\*\\*(.+?)\\*\\*");
    static const QRegularExpression bullet("^\\s*(?:[-*•]|\\d+[.)])\\s+");
    QStringList lines;
    for (const QString &raw : text.split('\n')) {
        QString line = raw.trimmed().toHtmlEscaped();
        if (line.isEmpty())
            continue;
        if (bullet.match(line).hasMatch())
            line = QStringLiteral("•&nbsp;&nbsp;") + line.remove(bullet);
        line.replace(bold, "<b>\\1</b>");
        lines << line;
    }
    return lines.join("<br>");
}
