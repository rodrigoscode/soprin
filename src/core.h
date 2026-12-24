#pragma once

#include <QJsonObject>
#include <QObject>
#include <QStringList>
#include <functional>

class Core : public QObject {
    Q_OBJECT

public:
    using Reply = std::function<void(const QJsonObject &)>;
    using Done = std::function<void(const QString &error)>;

    explicit Core(QObject *parent = nullptr) : QObject(parent) {}

    virtual void request(const QJsonObject &request, Reply reply) = 0;
    virtual void subscribe() = 0;
    virtual void runInTerminal(const QStringList &soprinhoArgs, Done done) = 0;

signals:
    void event(const QJsonObject &event);
};
