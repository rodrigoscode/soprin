#include "textfilter.h"

TextFilter::TextFilter(QAbstractItemModel *source, const QByteArray &role, QObject *parent)
    : QSortFilterProxyModel(parent) {
    setSourceModel(source);
    m_role = source->roleNames().key(role, -1);
    for (auto signal : {&QAbstractItemModel::rowsInserted, &QAbstractItemModel::rowsRemoved})
        connect(this, signal, this, &TextFilter::countChanged);
    connect(this, &QAbstractItemModel::modelReset, this, &TextFilter::countChanged);
    connect(this, &QAbstractItemModel::layoutChanged, this, &TextFilter::countChanged);
}

void TextFilter::setQuery(const QString &query) {
    if (query == m_query)
        return;
    m_query = query;
    beginFilterChange();
    endFilterChange();
    emit queryChanged();
    emit countChanged();
}

bool TextFilter::filterAcceptsRow(int row, const QModelIndex &parent) const {
    const QString needle = m_query.trimmed();
    if (needle.isEmpty())
        return true;
    const QString hay = sourceModel()->index(row, 0, parent).data(m_role).toString();
    return hay.contains(needle, Qt::CaseInsensitive);
}
