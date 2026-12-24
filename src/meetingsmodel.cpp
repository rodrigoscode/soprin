#include "meetingsmodel.h"

#include <QJsonObject>

QVariant MeetingsModel::data(const QModelIndex &index, int role) const {
    if (!index.isValid() || index.row() >= m_items.size())
        return {};
    const Meeting &m = m_items[index.row()];
    switch (role) {
    case DirRole: return m.dir;
    case TitleRole: return m.title;
    case StartRole: return m.start;
    case DurationRole: return m.duration;
    case LinesRole: return m.lines;
    }
    return {};
}

QHash<int, QByteArray> MeetingsModel::roleNames() const {
    return {{DirRole, "dir"}, {TitleRole, "title"}, {StartRole, "start"}, {DurationRole, "duration"}, {LinesRole, "lines"}};
}

void MeetingsModel::reset(const QJsonArray &meetings) {
    beginResetModel();
    m_items.clear();
    for (const auto &value : meetings) {
        const QJsonObject o = value.toObject();
        m_items.append({o["dir"].toString(), o["title"].toString(),
                        QDateTime::fromString(o["start"].toString(), Qt::ISODateWithMs).toLocalTime(),
                        o["duration"].toDouble(), o["lines"].toInt()});
    }
    endResetModel();
    emit countChanged();
}

const MeetingsModel::Meeting *MeetingsModel::find(const QString &dir) const {
    for (const Meeting &m : m_items)
        if (m.dir == dir)
            return &m;
    return nullptr;
}
