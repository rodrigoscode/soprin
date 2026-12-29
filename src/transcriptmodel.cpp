#include "transcriptmodel.h"

#include <QStringList>
#include <algorithm>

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
    case EndRole: return l.end;
    case QuestionIdRole: return l.questionId;
    case PersonRole: return l.person;
    case NameRole: return nameOf(l.person, l.label);
    case PersonIndexRole: return int(m_people.indexOf(l.person));
    case GroupRole: return l.kind == "answer" ? QStringLiteral("answer/%1").arg(l.questionId) : l.speaker + "/" + l.person;
    }
    return {};
}

QHash<int, QByteArray> TranscriptModel::roleNames() const {
    return {{KindRole, "kind"},   {SpeakerRole, "speaker"},   {LabelRole, "label"}, {TextRole, "text"},
            {StartRole, "start"}, {QuestionRole, "question"}, {AgentRole, "agent"}, {EndRole, "end"}, {QuestionIdRole, "questionId"},
            {PersonRole, "person"}, {NameRole, "name"},     {PersonIndexRole, "personIndex"}, {GroupRole, "group"}};
}

QStringList TranscriptModel::writing() const {
    QStringList speakers;
    for (const Line &l : m_lines)
        if (l.kind == "partial" && !speakers.contains(l.speaker))
            speakers << l.speaker;
    return speakers;
}

int TranscriptModel::partialRow(const QString &speaker, const QString &person) const {
    for (qsizetype i = m_lines.size() - 1; i >= 0; --i)
        if (m_lines[i].kind == "partial" && m_lines[i].speaker == speaker && m_lines[i].person == person)
            return int(i);
    return -1;
}

bool TranscriptModel::apply(const QJsonObject &event) {
    const QString type = event["type"].toString();
    if (type == "utterance" || type == "utterance.partial") {
        const QJsonObject u = event["utterance"].toObject();
        const QString speaker = u["speaker"].toString();
        const QString person = u["person"].toString();
        const QString text = u["text"].toString();
        const bool partial = type == "utterance.partial";
        const int row = partialRow(speaker, person);
        if (partial && text.isEmpty()) {
            if (row >= 0) {
                beginRemoveRows({}, row, row);
                m_lines.removeAt(row);
                endRemoveRows();
                emit countChanged();
            }
            return true;
        }
        const bool first = !person.isEmpty() && !m_people.contains(person);
        if (first)
            m_people << person;
        // WHY: the line being spoken becomes the said line in place, so its bubble grows word by word and never jumps.
        if (row >= 0) {
            Line &l = m_lines[row];
            l.kind = partial ? "partial" : "utterance";
            l.label = u["label"].toString();
            l.text = text;
            l.start = u["start"].toDouble();
            l.end = u["end"].toDouble();
            const QModelIndex at = index(row);
            emit dataChanged(at, at, {KindRole, LabelRole, TextRole, StartRole, EndRole, NameRole});
            if (!partial)
                emit countChanged();
        } else {
            append({partial ? "partial" : "utterance", speaker, u["label"].toString(), text, {}, u["start"].toDouble(), false, u["end"].toDouble(), 0, person});
        }
        if (first)
            emit peopleChanged();
        return true;
    }
    if (type == "question.detected") {
        const QJsonObject q = event["question"].toObject();
        for (qsizetype i = m_lines.size() - 1; i >= 0; --i) {
            Line &l = m_lines[i];
            if (l.kind == "utterance" && l.speaker == q["speaker"].toString() && l.text.contains(q["text"].toString())) {
                l.question = true;
                l.questionId = q["id"].toInt();
                const QModelIndex at = index(int(i));
                emit dataChanged(at, at, {QuestionRole, QuestionIdRole});
                return true;
            }
        }
        return false;
    }
    if (type == "assist.answer") {
        const QJsonObject a = event["answer"].toObject();
        append({"answer", {}, {}, a["text"].toString(), a["agent"].toString(), event["t"].toDouble(), false, event["t"].toDouble(), a["question_id"].toInt(), {}});
        return true;
    }
    return false;
}

double TranscriptModel::seconds(const QString &speaker) const {
    double total = 0;
    for (const Line &l : m_lines)
        if (l.kind == "utterance" && l.speaker == speaker)
            total += std::max(0.0, l.end - l.start);
    return total;
}

int TranscriptModel::meWords() const {
    int words = 0;
    for (const Line &l : m_lines)
        if (l.kind == "utterance" && l.speaker == "voce")
            words += int(l.text.split(' ', Qt::SkipEmptyParts).size());
    return words;
}

double TranscriptModel::end() const {
    double last = 0;
    for (const Line &l : m_lines)
        last = std::max(last, l.end);
    return last;
}

int TranscriptModel::rowOfQuestion(int id) const {
    for (int i = 0; i < m_lines.size(); ++i)
        if (m_lines[i].kind == "utterance" && m_lines[i].questionId == id)
            return i;
    return -1;
}

void TranscriptModel::append(const Line &line) {
    beginInsertRows({}, int(m_lines.size()), int(m_lines.size()));
    m_lines.append(line);
    endInsertRows();
    emit countChanged();
}

void TranscriptModel::clear() {
    m_names.clear();
    if (m_lines.isEmpty() && m_people.isEmpty())
        return;
    beginResetModel();
    m_lines.clear();
    m_people.clear();
    endResetModel();
    emit countChanged();
    emit peopleChanged();
}

// WHY: the core labels an unnamed voice "Pessoa N" in Portuguese; the window shows its own translation, so only a real name counts here.
QString TranscriptModel::nameOf(const QString &person, const QString &label) const {
    if (person.isEmpty())
        return {};
    const QString chosen = m_names.value(person);
    if (!chosen.isEmpty())
        return chosen;
    if (m_names.contains(person) || label.startsWith(QStringLiteral("Pessoa ")))
        return {};
    return label;
}

void TranscriptModel::setName(const QString &person, const QString &name) {
    m_names[person] = name.trimmed();
    for (int i = 0; i < m_lines.size(); ++i)
        if (m_lines[i].person == person) {
            const QModelIndex at = index(i);
            emit dataChanged(at, at, {NameRole});
        }
    emit peopleChanged();
}

void TranscriptModel::setNames(const QJsonObject &names) {
    for (auto it = names.begin(); it != names.end(); ++it)
        setName(it.key(), it.value().toString());
}

QVariantList TranscriptModel::people() const {
    QVariantList out;
    for (int i = 0; i < m_people.size(); ++i) {
        const QString &id = m_people[i];
        double seconds = 0;
        QString label;
        for (const Line &l : m_lines)
            if (l.kind == "utterance" && l.person == id) {
                seconds += std::max(0.0, l.end - l.start);
                label = l.label;
            }
        out << QVariantMap{{"id", id}, {"name", nameOf(id, label)}, {"number", id.mid(1).toInt()}, {"index", i}, {"seconds", seconds}};
    }
    return out;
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
            out << QStringLiteral("[%1] %2: %3").arg(clockText(l.start), l.person.isEmpty() || nameOf(l.person, l.label).isEmpty() ? l.label : nameOf(l.person, l.label), l.text);
        else if (l.kind == "answer")
            out << QStringLiteral("  ↳ %1: %2").arg(l.agent, l.text);
    }
    return out.join('\n');
}
