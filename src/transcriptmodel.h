#pragma once

#include <QAbstractListModel>
#include <QJsonObject>
#include <QList>

class TranscriptModel : public QAbstractListModel {
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)

public:
    enum Role { KindRole = Qt::UserRole + 1, SpeakerRole, LabelRole, TextRole, StartRole, QuestionRole, AgentRole };

    struct Line {
        QString kind;
        QString speaker;
        QString label;
        QString text;
        QString agent;
        double start = 0;
        bool question = false;
    };

    explicit TranscriptModel(QObject *parent = nullptr) : QAbstractListModel(parent) {}

    int rowCount(const QModelIndex &parent = {}) const override { return parent.isValid() ? 0 : int(m_lines.size()); }
    QVariant data(const QModelIndex &index, int role) const override;
    QHash<int, QByteArray> roleNames() const override;
    int count() const { return int(m_lines.size()); }

    bool apply(const QJsonObject &event);
    void clear();
    QString plainText() const;
    const QList<Line> &lines() const { return m_lines; }

signals:
    void countChanged();

private:
    void append(const Line &line);
    QList<Line> m_lines;
};
