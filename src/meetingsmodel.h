#pragma once

#include <QAbstractListModel>
#include <QDateTime>
#include <QJsonArray>
#include <QList>

class MeetingsModel : public QAbstractListModel {
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)

public:
    enum Role { DirRole = Qt::UserRole + 1, TitleRole, StartRole, DurationRole, LinesRole };

    struct Meeting {
        QString dir;
        QString title;
        QDateTime start;
        double duration = 0;
        int lines = 0;
    };

    explicit MeetingsModel(QObject *parent = nullptr) : QAbstractListModel(parent) {}

    int rowCount(const QModelIndex &parent = {}) const override { return parent.isValid() ? 0 : int(m_items.size()); }
    QVariant data(const QModelIndex &index, int role) const override;
    QHash<int, QByteArray> roleNames() const override;
    int count() const { return int(m_items.size()); }

    void reset(const QJsonArray &meetings);
    const Meeting *find(const QString &dir) const;

signals:
    void countChanged();

private:
    QList<Meeting> m_items;
};
