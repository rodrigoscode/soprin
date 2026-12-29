#pragma once

#include <QAbstractListModel>
#include <QJsonObject>
#include <QHash>
#include <QList>
#include <QStringList>
#include <QVariantList>

class TranscriptModel : public QAbstractListModel {
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)
    Q_PROPERTY(double meSeconds READ meSeconds NOTIFY countChanged)
    Q_PROPERTY(double othersSeconds READ othersSeconds NOTIFY countChanged)
    Q_PROPERTY(int meWords READ meWords NOTIFY countChanged)
    Q_PROPERTY(double end READ end NOTIFY countChanged)
    Q_PROPERTY(QVariantList people READ people NOTIFY peopleChanged)
    Q_PROPERTY(QStringList writing READ writing NOTIFY countChanged)

public:
    enum Role { KindRole = Qt::UserRole + 1, SpeakerRole, LabelRole, TextRole, StartRole, QuestionRole, AgentRole, EndRole, QuestionIdRole, PersonRole, NameRole, PersonIndexRole, GroupRole };

    struct Line {
        QString kind;
        QString speaker;
        QString label;
        QString text;
        QString agent;
        double start = 0;
        bool question = false;
        double end = 0;
        int questionId = 0;
        QString person;
    };

    explicit TranscriptModel(QObject *parent = nullptr) : QAbstractListModel(parent) {}

    int rowCount(const QModelIndex &parent = {}) const override { return parent.isValid() ? 0 : int(m_lines.size()); }
    QVariant data(const QModelIndex &index, int role) const override;
    QHash<int, QByteArray> roleNames() const override;
    int count() const { return int(m_lines.size()); }
    double meSeconds() const { return seconds("voce"); }
    double othersSeconds() const { return seconds("outros"); }
    int meWords() const;
    double end() const;
    Q_INVOKABLE int rowOfQuestion(int id) const;
    Q_INVOKABLE void setName(const QString &person, const QString &name);
    void setNames(const QJsonObject &names);
    QVariantList people() const;
    QStringList writing() const;
    QString nameOf(const QString &person, const QString &label) const;

    bool apply(const QJsonObject &event);
    void clear();
    QString plainText() const;
    const QList<Line> &lines() const { return m_lines; }

signals:
    void countChanged();
    void peopleChanged();

private:
    void append(const Line &line);
    int partialRow(const QString &speaker, const QString &person) const;
    double seconds(const QString &speaker) const;
    QList<Line> m_lines;
    QHash<QString, QString> m_names;
    QStringList m_people;
};
