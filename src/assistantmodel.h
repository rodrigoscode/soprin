#pragma once

#include <QAbstractListModel>
#include <QJsonObject>
#include <QList>

class AssistantModel : public QAbstractListModel {
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)
    Q_PROPERTY(int thinking READ thinking NOTIFY thinkingChanged)
    Q_PROPERTY(int featured READ featured NOTIFY thinkingChanged)

public:
    enum Role { IdRole = Qt::UserRole + 1, QuestionRole, AnswerRole, HtmlRole, AgentRole, StateRole, ErrorRole, LatencyRole, TimeRole, MineRole };

    struct Card {
        int id = 0;
        QString question;
        QString answer;
        QString agent;
        QString state;
        QString error;
        qint64 latency = 0;
        double t = 0;
        bool mine = false;
    };

    explicit AssistantModel(QObject *parent = nullptr) : QAbstractListModel(parent) {}

    int rowCount(const QModelIndex &parent = {}) const override { return parent.isValid() ? 0 : int(m_cards.size()); }
    QVariant data(const QModelIndex &index, int role) const override;
    QHash<int, QByteArray> roleNames() const override;
    int count() const { return int(m_cards.size()); }
    int thinking() const;
    int featured() const;
    const QList<Card> &cards() const { return m_cards; }

    bool apply(const QJsonObject &event);
    void clear();
    Q_INVOKABLE QString plainText() const;
    Q_INVOKABLE int rowOf(int questionId) const { return questionId > 0 ? find(questionId) : -1; }

    static QString html(const QString &text);

signals:
    void countChanged();
    void thinkingChanged();

private:
    int find(int id) const;
    int oldestOwnThinking(const QString &question) const;
    int prepend(const Card &card);
    void changed(int row);

    QList<Card> m_cards;
};
