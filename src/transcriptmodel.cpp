#include "transcriptmodel.h"

#include <QStringList>

QVariant TranscriptModel::data(const QModelIndex &index, int role) const {
    if (!index.isValid() || index.row() >= m_lines.size())
        return {};
    const Line &l = m_lines[index.row()];
    switch (role) {
    case KindRole: return l.kind;
    case SpeakerRole: return l.speaker;
    case LabelRole: return l.label;
    case TextRole: return l.text;
    case StartRole: return l.start;
    case QuestionRole: return l.question;
    case AgentRole: return l.agent;
    }
    return {};
}

QHash<int, QByteArray> TranscriptModel::roleNames() const {
    return {{KindRole, "kind"},   {SpeakerRole, "speaker"},   {LabelRole, "label"}, {TextRole, "text"},
            {StartRole, "start"}, {QuestionRole, "question"}, {AgentRole, "agent"}};
}

bool TranscriptModel::apply(const QJsonObject &event) {
    const QString type = event["type"].toString();
    if (type == "utterance") {
        const QJsonObject u = event["utterance"].toObject();
        append({"utterance", u["speaker"].toString(), u["label"].toString(), u["text"].toString(), {},
                u["start"].toDouble(), false});
        return true;
    }
    if (type == "question.detected") {
        const QJsonObject q = event["question"].toObject();
        for (qsizetype i = m_lines.size() - 1; i >= 0; --i) {
            Line &l = m_lines[i];
            if (l.kind == "utterance" && l.speaker == q["speaker"].toString() && l.text.contains(q["text"].toString())) {
                l.question = true;
                const QModelIndex at = index(int(i));
                emit dataChanged(at, at, {QuestionRole});
                return true;
            }
        }
        return false;
    }
    if (type == "assist.answer") {
        const QJsonObject a = event["answer"].toObject();
        append({"answer", {}, {}, a["text"].toString(), a["agent"].toString(), event["t"].toDouble(), false});
        return true;
    }
    return false;
}

void TranscriptModel::append(const Line &line) {
    beginInsertRows({}, int(m_lines.size()), int(m_lines.size()));
    m_lines.append(line);
    endInsertRows();
    emit countChanged();
}

void TranscriptModel::clear() {
    if (m_lines.isEmpty())
        return;
    beginResetModel();
    m_lines.clear();
    endResetModel();
    emit countChanged();
}

static QString clockText(double seconds) {
    const int s = int(seconds);
    return QStringLiteral("%1:%2:%3")
        .arg(s / 3600, 2, 10, QChar('0'))
        .arg(s % 3600 / 60, 2, 10, QChar('0'))
        .arg(s % 60, 2, 10, QChar('0'));
}

QString TranscriptModel::plainText() const {
    QStringList out;
    for (const Line &l : m_lines) {
        if (l.kind == "utterance")
            out << QStringLiteral("[%1] %2: %3").arg(clockText(l.start), l.label, l.text);
        else if (l.kind == "answer")
            out << QStringLiteral("  ↳ %1: %2").arg(l.agent, l.text);
    }
    return out.join('\n');
}
